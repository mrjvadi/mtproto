package terminal

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"time"

	"mtproto-panel/internal/models"
)

// ExecResult holds the output of a remote command.
type ExecResult struct {
	Output    string `json:"output"`
	Simulated bool   `json:"simulated"`
	Node      string `json:"node"`
}

// Exec runs cmd on node via SSH. Falls back to simulation if SSH is unavailable.
func Exec(n *models.Node, cmd string) *ExecResult {
	port := n.SSHPort
	if port == 0 { port = 22 }
	user := n.SSHUser
	if user == "" { user = "root" }

	sshCmd := exec.Command("ssh",
		"-o", "StrictHostKeyChecking=no",
		"-o", "ConnectTimeout=6",
		"-o", "BatchMode=yes",
		"-p", fmt.Sprintf("%d", port),
		fmt.Sprintf("%s@%s", user, n.IP),
		cmd,
	)
	out, err := sshCmd.CombinedOutput()
	if err != nil {
		return &ExecResult{Output: Simulate(cmd, n), Simulated: true, Node: n.Label}
	}
	return &ExecResult{Output: string(out), Simulated: false, Node: n.Label}
}

// Stream runs cmd via SSH and writes output as SSE events to w.
// Falls back to simulation if SSH is unavailable.
func Stream(w http.ResponseWriter, r *http.Request, n *models.Node, cmd string) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, _ := w.(http.Flusher)
	send := func(line string) {
		fmt.Fprintf(w, "data: %s\n\n", strings.ReplaceAll(line, "\n", "↵"))
		if flusher != nil { flusher.Flush() }
	}

	port := n.SSHPort; if port == 0 { port = 22 }
	user := n.SSHUser; if user == "" { user = "root" }

	send(fmt.Sprintf("[%s] Connecting to %s@%s:%d…", time.Now().Format("15:04:05"), user, n.IP, port))

	sshCmd := exec.CommandContext(r.Context(), "ssh",
		"-o", "StrictHostKeyChecking=no",
		"-o", "ConnectTimeout=6",
		"-o", "BatchMode=yes",
		"-p", fmt.Sprintf("%d", port),
		fmt.Sprintf("%s@%s", user, n.IP),
		cmd,
	)
	stdout, _ := sshCmd.StdoutPipe()
	stderr, _ := sshCmd.StderrPipe()

	if err := sshCmd.Start(); err != nil {
		send("[demo] SSH unavailable — simulating…")
		time.Sleep(150 * time.Millisecond)
		for _, line := range strings.Split(Simulate(cmd, n), "\n") {
			send(line)
			time.Sleep(35 * time.Millisecond)
		}
		send("[DONE]")
		return
	}

	done := make(chan struct{})
	go func() {
		sc := bufio.NewScanner(io.MultiReader(stdout, stderr))
		for sc.Scan() { send(sc.Text()) }
		close(done)
	}()
	select {
	case <-done:
	case <-r.Context().Done():
		sshCmd.Process.Kill()
	}
	sshCmd.Wait()
	send("[DONE]")
}

// Simulate returns plausible demo output for well-known commands.
func Simulate(cmd string, n *models.Node) string {
	c := strings.ToLower(strings.TrimSpace(cmd))
	now := time.Now()

	switch {
	case c == "uptime":
		return fmt.Sprintf(" %s up 47 days, 3:22,  1 user,  load average: %.2f, %.2f, %.2f",
			now.Format("15:04:05"), float64(n.CPU)/25, float64(n.CPU)/26, float64(n.CPU)/28)

	case c == "free -h" || c == "free -m":
		used := n.RAM * 16 / 100
		return fmt.Sprintf("              total  used  free\nMem:          16Gi   %dGi   %dGi\nSwap:         2Gi    0Gi   2Gi", used, 16-used)

	case strings.HasPrefix(c, "df"):
		return "/dev/sda1   100G  42G  54G  44% /"

	case strings.HasPrefix(c, "top") || strings.HasPrefix(c, "htop"):
		return fmt.Sprintf("top - %s up 47 days\nTasks: 142 total\n%%Cpu(s): %d.0 us\nMiB Mem: 16384  used: %d",
			now.Format("15:04:05"), n.CPU, n.RAM*164)

	case strings.HasPrefix(c, "systemctl status"):
		svc := strings.TrimPrefix(c, "systemctl status ")
		return fmt.Sprintf("● %s.service\n   Active: active (running) since 47 days ago\n   PID: 1234\n   Memory: %dM",
			svc, n.RAM*20)

	case strings.HasPrefix(c, "systemctl restart"), strings.HasPrefix(c, "systemctl reload"):
		return "● Service restarted successfully."

	case strings.HasPrefix(c, "systemctl stop"), strings.HasPrefix(c, "systemctl start"):
		return "● Done."

	case strings.HasPrefix(c, "ps"):
		return fmt.Sprintf("root  1234  %d.0  %d.0 /usr/local/bin/mtproto-proxy --port 8443", n.CPU, n.RAM)

	case c == "ss -tlnp", c == "netstat -tlnp":
		return "Netid  State   Local Address\ntcp    LISTEN  0.0.0.0:8443\ntcp    LISTEN  0.0.0.0:22"

	case c == "ss -s":
		return fmt.Sprintf("Total: %d\nTCP: %d (estab %d)", n.Connections+50, n.Connections+30, n.Connections)

	case strings.HasPrefix(c, "journalctl"):
		return fmt.Sprintf("[%s] mtproto-proxy[1234]: Started\n[%s] mtproto-proxy[1234]: Connections: %d\n[%s] CPU: %d%%",
			now.Add(-5*time.Minute).Format("Jan 2 15:04:05"),
			now.Add(-2*time.Minute).Format("Jan 2 15:04:05"), n.Connections,
			now.Format("Jan 2 15:04:05"), n.CPU)

	case c == "haproxy -c -f /etc/haproxy/haproxy.cfg":
		return "Configuration file is valid"

	case strings.HasPrefix(c, "systemctl reload haproxy"):
		return "● HAProxy reloaded."

	case strings.HasPrefix(c, "iptables"):
		return "Chain INPUT (policy ACCEPT)\nACCEPT  tcp  0.0.0.0/0  tcp dpt:8443\nACCEPT  tcp  0.0.0.0/0  tcp dpt:22"

	case c == "whoami":
		return n.SSHUser

	case c == "hostname":
		return strings.ToLower(strings.ReplaceAll(n.Label, "-", ".")) + ".mtproto.net"

	case c == "date":
		return now.Format("Mon Jan  2 15:04:05 UTC 2006")

	case c == "who":
		return fmt.Sprintf("%s   pts/0  %s (panel)", n.SSHUser, now.Format("Jan 2 15:04"))

	case strings.HasPrefix(c, "echo"):
		return strings.TrimPrefix(cmd, "echo ")

	default:
		return fmt.Sprintf("[%s] %s: executed (demo — configure SSH key for live access)",
			now.Format("15:04:05"), cmd)
	}
}

// Presets returns the list of one-click commands shown in the UI.
func Presets() []models.PresetCommand {
	return []models.PresetCommand{
		{"◉", "وضعیت سرویس",    "systemctl status mtproto-proxy"},
		{"↻", "ری‌استارت",       "systemctl restart mtproto-proxy"},
		{"▶", "شروع سرویس",     "systemctl start mtproto-proxy"},
		{"■", "توقف سرویس",     "systemctl stop mtproto-proxy"},
		{"⏱", "آپتایم",          "uptime"},
		{"⚡", "CPU / Load",      "top -bn1 | head -20"},
		{"💾", "RAM",             "free -h"},
		{"💿", "دیسک",            "df -h /"},
		{"🌐", "پورت‌های باز",   "ss -tlnp"},
		{"🔗", "اتصالات فعال",   "ss -s"},
		{"📋", "لاگ سرویس",      "journalctl -u mtproto-proxy -n 50 --no-pager"},
		{"⚙",  "Reload HAProxy", "systemctl reload haproxy"},
		{"✓",  "Test HAProxy",   "haproxy -c -f /etc/haproxy/haproxy.cfg"},
		{"🔒", "فایروال",         "iptables -L -n --line-numbers"},
		{"📊", "ترافیک شبکه",    "cat /proc/net/dev"},
		{"👤", "کاربران آنلاین", "who"},
		{"🖥",  "هاست‌نیم",       "hostname"},
		{"📅", "تاریخ سرور",     "date"},
		{"🔄", "آپدیت سیستم",    "apt-get update && apt-get upgrade -y"},
		{"📦", "نصب MTProto",     "bash <(curl -Ls https://git.io/mtproto)"},
	}
}
