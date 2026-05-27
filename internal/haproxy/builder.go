package haproxy

import (
	"fmt"
	"strings"

	"mtproto-panel/internal/models"
)

// Settings holds HAProxy generation parameters.
type Settings struct {
	Balance      string `json:"balance"`
	ExtPort      int    `json:"ext_port"`
	StatsPort    int    `json:"stats_port"`
	StatsPass    string `json:"stats_pass"`
	MaxConn      int    `json:"maxconn"`
	DDoSEnabled  bool   `json:"ddos_enabled"`
	RateLimit    int    `json:"rate_limit"`
	MaxConnPerIP int    `json:"max_conn_per_ip"`
	BanDuration  int    `json:"ban_duration"`
}

// Defaults returns safe defaults for a new edge server.
func Defaults() Settings {
	return Settings{
		Balance: "roundrobin", ExtPort: 443, StatsPort: 8404,
		StatsPass: "changeme", MaxConn: 50000, DDoSEnabled: true,
		RateLimit: 100, MaxConnPerIP: 50, BanDuration: 300,
	}
}

// Build generates the complete haproxy.cfg content.
// cores = online Core nodes that will be added as backends.
func Build(s Settings, cores []*models.Node) string {
	var b strings.Builder

	// ── global ────────────────────────────────────────────────
	fmt.Fprintf(&b, "global\n"+
		"    ulimit-n 1048576\n"+
		"    maxconn  %d\n"+
		"    log /dev/log local0\n"+
		"    stats socket /run/haproxy/admin.sock mode 660 level admin\n\n", s.MaxConn)

	// ── defaults (Telegram-safe timeouts) ─────────────────────
	b.WriteString("defaults\n" +
		"    mode    tcp\n" +
		"    option  tcplog\n" +
		"    option  dontlognull\n" +
		"    option  tcpka\n" +
		"    retries 3\n" +
		"    timeout connect 10s\n" +
		"    timeout client  4h\n" +
		"    timeout server  4h\n" +
		"    timeout tunnel  1d\n\n")

	// ── frontend ──────────────────────────────────────────────
	if s.DDoSEnabled {
		fmt.Fprintf(&b,
			"# DDoS protection via stick-table\n"+
				"frontend telemt_front\n"+
				"    bind *:%d\n"+
				"    stick-table type ip size 2m expire %ds"+
				" store conn_cur,conn_rate(10s)\n"+
				"    tcp-request connection track-sc0 src\n"+
				"    tcp-request connection reject if { sc_conn_cur(0)  gt %d }\n"+
				"    tcp-request connection reject if { sc_conn_rate(0) gt %d }\n"+
				"    default_backend telemt_back\n\n",
			s.ExtPort, s.BanDuration, s.MaxConnPerIP, s.RateLimit)
	} else {
		fmt.Fprintf(&b,
			"frontend telemt_front\n"+
				"    bind *:%d\n"+
				"    default_backend telemt_back\n\n",
			s.ExtPort)
	}

	// ── backend ───────────────────────────────────────────────
	fmt.Fprintf(&b, "backend telemt_back\n    balance %s\n\n", s.Balance)

	if len(cores) == 0 {
		b.WriteString("    # No online core nodes\n\n")
	} else {
		for _, c := range cores {
			port := c.CorePort
			if port == 0 {
				port = 443
			}
			fmt.Fprintf(&b,
				"    server %s %s:%d send-proxy-v2 check inter 10s fall 3 rise 2\n",
				c.Label, c.IP, port)
		}
		b.WriteString("\n")
	}

	// ── stats ──────────────────────────────────────────────────
	fmt.Fprintf(&b,
		"frontend stats\n"+
			"    bind *:%d\n"+
			"    mode http\n"+
			"    stats enable\n"+
			"    stats uri /stats\n"+
			"    stats refresh 5s\n"+
			"    stats auth admin:%s\n"+
			"    stats show-legends\n"+
			"    stats show-node\n",
		s.StatsPort, s.StatsPass)

	return b.String()
}
