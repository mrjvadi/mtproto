package setup

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"mtproto-panel/internal/haproxy"
	"mtproto-panel/internal/models"
)

// ─────────────────────────────────────────────────────────────
//  Core (telemt)
// ─────────────────────────────────────────────────────────────

type CoreReq struct {
	NodeID     string `json:"node_id"`
	Secret     string `json:"secret"`
	Port       int    `json:"port"`
	TLSDomain  string `json:"tls_domain"`
	Mode       string `json:"mode"`        // tls | secure | classic
	AdTag      string `json:"ad_tag"`
	ProxyProto bool   `json:"proxy_protocol"`
}

type CoreResult struct {
	ConfigTOML  string `json:"config_toml"`
	InstallSH   string `json:"install_sh"`
	Secret      string `json:"secret"`
	Port        int    `json:"port"`
	Node        string `json:"node"`
	IP          string `json:"ip"`
	ConnectLink string `json:"connect_link"`
	SSHCmd      string `json:"ssh_cmd"`
}

func randHex(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(rand.Intn(256))
	}
	return fmt.Sprintf("%x", b)
}

func GenerateCore(n *models.Node, req CoreReq, panelURL, nodeToken string) *CoreResult {
	if req.Port == 0       { req.Port = 443 }
	if req.Secret == ""    { req.Secret = randHex(16) }
	if req.Mode == ""      { req.Mode = "tls" }
	if req.TLSDomain == "" { req.TLSDomain = "petrovich.ru" }

	// mode flags for config.toml
	modeMap := map[string]string{
		"classic": "classic = true\nsecure  = false\ntls     = false",
		"secure":  "classic = false\nsecure  = true\ntls     = false",
		"tls":     "classic = false\nsecure  = false\ntls     = true",
	}
	modeLines, ok := modeMap[req.Mode]
	if !ok {
		modeLines = modeMap["tls"]
	}

	adTagLine := ""
	if req.AdTag != "" {
		adTagLine = fmt.Sprintf("ad_tag = %q\n", req.AdTag)
	}
	proxyLine := ""
	if req.ProxyProto {
		proxyLine = "proxy_protocol = true"
	}

	cfgTOML := fmt.Sprintf(
		"# telemt — %s (%s)\n"+
			"# Generated: %s\n\n"+
			"[general]\n"+
			"use_middle_proxy = false\n"+
			"log_level        = \"normal\"\n"+
			"%s\n"+
			"[general.modes]\n"+
			"%s\n\n"+
			"[general.links]\n"+
			"show        = \"*\"\n"+
			"public_host = %q\n"+
			"public_port = %d\n\n"+
			"[server]\n"+
			"port = %d\n"+
			"%s\n\n"+
			"[server.api]\n"+
			"enabled   = true\n"+
			"listen    = \"0.0.0.0:9091\"\n"+
			"whitelist = [\"127.0.0.0/8\"]\n\n"+
			"[[server.listeners]]\n"+
			"ip = \"0.0.0.0\"\n\n"+
			"[censorship]\n"+
			"tls_domain    = %q\n"+
			"mask          = true\n"+
			"tls_emulation = true\n"+
			"tls_front_dir = \"/var/lib/telemt/tlsfront\"\n\n"+
			"[access.users]\n"+
			"proxy = %q\n",
		n.Label, n.IP,
		time.Now().Format("2006-01-02 15:04:05"),
		adTagLine,
		modeLines,
		n.IP, req.Port,
		req.Port,
		proxyLine,
		req.TLSDomain,
		req.Secret,
	)

	sysdUnit := fmt.Sprintf(
		"[Unit]\n"+
			"Description=Telemt MTProxy (%s)\n"+
			"After=network-online.target\n\n"+
			"[Service]\n"+
			"Type=simple\n"+
			"ExecStart=/usr/local/bin/telemt /etc/telemt/config.toml\n"+
			"Restart=always\n"+
			"RestartSec=5\n"+
			"LimitNOFILE=1048576\n"+
			"WorkingDirectory=/var/lib/telemt\n\n"+
			"[Install]\n"+
			"WantedBy=multi-user.target\n",
		n.Label)

	agentBlock := ""
	if panelURL != "" && nodeToken != "" {
		agentBlock = fmt.Sprintf(
			"\n"+
				"echo '--- Installing Panel Agent ---'\n"+
				"curl -fsSL %q/scripts/agent.sh -o /usr/local/bin/mtproto-agent\n"+
				"chmod +x /usr/local/bin/mtproto-agent\n"+
				"cat > /etc/systemd/system/mtproto-agent.service << 'AGENTSVC'\n"+
				"[Unit]\n"+
				"Description=MTProto Panel Agent\n"+
				"After=network-online.target telemt.service\n\n"+
				"[Service]\n"+
				"Type=simple\n"+
				"ExecStart=/usr/local/bin/mtproto-agent --run\n"+
				"Environment=PANEL_URL=%s\n"+
				"Environment=NODE_TOKEN=%s\n"+
				"Environment=INTERVAL=15\n"+
				"Restart=always\n"+
				"RestartSec=15\n"+
				"StandardOutput=append:/var/log/mtproto-agent.log\n"+
				"StandardError=append:/var/log/mtproto-agent.log\n\n"+
				"[Install]\n"+
				"WantedBy=multi-user.target\n"+
				"AGENTSVC\n"+
				"systemctl daemon-reload\n"+
				"systemctl enable --now mtproto-agent\n"+
				"echo 'Agent started'\n",
			panelURL, panelURL, nodeToken,
		)
	}

	installSH := fmt.Sprintf(
		"#!/usr/bin/env bash\n"+
			"# telemt Core Setup — %s (%s)\n"+
			"# %s\n"+
			"set -euo pipefail\n"+
			"export DEBIAN_FRONTEND=noninteractive\n\n"+
			"apt-get update -qq\n"+
			"apt-get install -y curl wget ca-certificates git xxd\n\n"+
			"if ! command -v cargo &>/dev/null; then\n"+
			"  curl -fsSL https://sh.rustup.rs | sh -s -- -y --profile minimal\n"+
			"  source \"$HOME/.cargo/env\"\n"+
			"fi\n"+
			"source \"$HOME/.cargo/env\" 2>/dev/null || true\n\n"+
			"cd /tmp && rm -rf telemt\n"+
			"git clone --depth=1 https://github.com/telemt/telemt.git\n"+
			"cd telemt && cargo build --release\n"+
			"install -m755 target/release/telemt /usr/local/bin/telemt\n\n"+
			"mkdir -p /etc/telemt /var/lib/telemt/tlsfront\n\n"+
			"cat > /etc/telemt/config.toml << 'TOMLEOF'\n"+
			"%s\n"+
			"TOMLEOF\n\n"+
			"cat > /etc/systemd/system/telemt.service << 'SVCEOF'\n"+
			"%s\n"+
			"SVCEOF\n\n"+
			"systemctl daemon-reload\n"+
			"systemctl enable --now telemt\n"+
			"sleep 2\n"+
			"systemctl is-active --quiet telemt && echo '+ telemt OK' || { journalctl -u telemt -n 20; exit 1; }\n"+
			"%s\n"+
			"echo ''\n"+
			"echo '=== Core Ready ==='\n"+
			"echo 'IP     : %s'\n"+
			"echo 'Port   : %d'\n"+
			"echo 'Secret : %s'\n"+
			"echo 'Link   : %s'\n",
		n.Label, n.IP, time.Now().Format("2006-01-02 15:04:05"),
		cfgTOML, sysdUnit,
		agentBlock,
		n.IP, req.Port, req.Secret, connectLink(n.IP, req.Port, req.Secret, req.Mode, req.TLSDomain),
	)

	return &CoreResult{
		ConfigTOML:  cfgTOML,
		InstallSH:   installSH,
		Secret:      req.Secret,
		Port:        req.Port,
		Node:        n.Label,
		IP:          n.IP,
		ConnectLink: connectLink(n.IP, req.Port, req.Secret, req.Mode, req.TLSDomain),
		SSHCmd:      fmt.Sprintf("ssh -p %d %s@%s 'bash -s' < install_core_%s.sh", n.SSHPort, n.SSHUser, n.IP, n.Label),
	}
}

func connectLink(ip string, port int, secret, mode, domain string) string {
	switch mode {
	case "secure":
		return fmt.Sprintf("tg://proxy?server=%s&port=%d&secret=dd%s", ip, port, secret)
	case "tls":
		hex := fmt.Sprintf("%x", []byte(domain))
		return fmt.Sprintf("tg://proxy?server=%s&port=%d&secret=ee%s%s", ip, port, secret, hex)
	default:
		return fmt.Sprintf("tg://proxy?server=%s&port=%d&secret=%s", ip, port, secret)
	}
}

// ─────────────────────────────────────────────────────────────
//  LB / Edge (HAProxy)
// ─────────────────────────────────────────────────────────────

type LBReq struct {
	NodeID string `json:"node_id"`
	haproxy.Settings
}

type LBResult struct {
	HAPCfg    string `json:"haproxy_cfg"`
	InstallSH string `json:"install_sh"`
	StatsURL  string `json:"stats_url"`
	StatsPass string `json:"stats_pass"`
	Node      string `json:"node"`
	SSHCmd    string `json:"ssh_cmd"`
}

func GenerateLB(n *models.Node, req LBReq, cores []*models.Node, panelURL, nodeToken string) *LBResult {
	s := req.Settings
	if s.ExtPort == 0     { s.ExtPort = 443 }
	if s.StatsPort == 0   { s.StatsPort = 8404 }
	if s.StatsPass == ""  { s.StatsPass = randHex(6) }
	if s.Balance == ""    { s.Balance = "roundrobin" }
	if s.MaxConn == 0     { s.MaxConn = 50000 }
	if s.RateLimit == 0   { s.RateLimit = 100 }
	if s.MaxConnPerIP == 0 { s.MaxConnPerIP = 50 }
	if s.BanDuration == 0 { s.BanDuration = 300 }

	hapCfg := haproxy.Build(s, cores)

	agentBlock := ""
	if panelURL != "" && nodeToken != "" {
		agentBlock = fmt.Sprintf(
			"\n"+
				"echo '--- Installing Panel Agent ---'\n"+
				"curl -fsSL %q/scripts/agent.sh -o /usr/local/bin/mtproto-agent\n"+
				"chmod +x /usr/local/bin/mtproto-agent\n"+
				"PANEL_URL=%q NODE_TOKEN=%q bash /usr/local/bin/mtproto-agent --install\n",
			panelURL, panelURL, nodeToken,
		)
	}

	installSH := fmt.Sprintf(
		"#!/usr/bin/env bash\n"+
			"# HAProxy Edge Setup — %s (%s)\n"+
			"# %s\n"+
			"set -euo pipefail\n"+
			"export DEBIAN_FRONTEND=noninteractive\n\n"+
			"apt-get update -qq\n"+
			"apt-get install -y haproxy curl\n\n"+
			"[ -f /etc/haproxy/haproxy.cfg ] && "+
			"cp /etc/haproxy/haproxy.cfg /etc/haproxy/haproxy.cfg.bak.$(date +%%s)\n\n"+
			"cat > /etc/haproxy/haproxy.cfg << 'HAPCFG'\n"+
			"%s\n"+
			"HAPCFG\n\n"+
			"haproxy -c -f /etc/haproxy/haproxy.cfg || { echo 'Config invalid!'; exit 1; }\n"+
			"systemctl enable --now haproxy\n"+
			"systemctl restart haproxy\n"+
			"sleep 1\n"+
			"systemctl is-active --quiet haproxy && echo '+ HAProxy OK' || { journalctl -u haproxy -n 20; exit 1; }\n"+
			"%s\n"+
			"echo '=== Edge Ready ==='\n"+
			"echo 'Port  : %d'\n"+
			"echo 'Stats : http://%s:%d/stats  (admin / %s)'\n"+
			"echo 'Cores : %d backend(s)'\n",
		n.Label, n.IP, time.Now().Format("2006-01-02 15:04:05"),
		hapCfg,
		agentBlock,
		s.ExtPort,
		n.IP, s.StatsPort, s.StatsPass,
		len(cores),
	)

	// format: only online cores listed
	var coreList []string
	for _, c := range cores {
		coreList = append(coreList, fmt.Sprintf("%s(%s)", c.Label, c.IP))
	}
	_ = strings.Join(coreList, ", ")

	return &LBResult{
		HAPCfg:    hapCfg,
		InstallSH: installSH,
		StatsURL:  fmt.Sprintf("http://%s:%d/stats", n.IP, s.StatsPort),
		StatsPass: s.StatsPass,
		Node:      n.Label,
		SSHCmd:    fmt.Sprintf("ssh -p %d %s@%s 'bash -s' < install_lb_%s.sh", n.SSHPort, n.SSHUser, n.IP, n.Label),
	}
}
