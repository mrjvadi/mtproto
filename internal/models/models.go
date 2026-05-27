package models

// NodeType
const (
	TypeLB   = "lb"
	TypeCore = "core"
)

// Node represents a registered server.
type Node struct {
	ID          string  `json:"id"`
	IP          string  `json:"ip"`
	Label       string  `json:"label"`
	Location    string  `json:"location"`
	NodeType    string  `json:"type"`
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
	SSHPort     int     `json:"ssh_port"`
	SSHUser     string  `json:"ssh_user"`
	CorePort    int     `json:"core_port"`
	NodeToken   string  `json:"node_token"`
	CPU         int     `json:"cpu"`
	RAM         int     `json:"ram"`
	Connections int     `json:"connections"`
	RxBytes     int64   `json:"rx_bytes"`
	TxBytes     int64   `json:"tx_bytes"`
	Status      string  `json:"status"`
	LastSeen    int64   `json:"last_seen"`
	SeenAgo     string  `json:"seen_ago"`
	CreatedAt   int64   `json:"created_at"`
}

// HeartbeatPayload is sent by each node agent.
type HeartbeatPayload struct {
	IP          string `json:"ip"`
	CPU         int    `json:"cpu"`
	RAM         int    `json:"ram"`
	Connections int    `json:"connections"`
	RxBytes     int64  `json:"rx_bytes"`
	TxBytes     int64  `json:"tx_bytes"`
}

// Stats is the aggregated cluster summary.
type Stats struct {
	LBOnline         int   `json:"lb_online"`
	LBOffline        int   `json:"lb_offline"`
	CoreOnline       int   `json:"core_online"`
	CoreOffline      int   `json:"core_offline"`
	TotalConnections int   `json:"total_connections"`
	TotalRxBytes     int64 `json:"total_rx_bytes"`
	TotalTxBytes     int64 `json:"total_tx_bytes"`
	HealthScore      int   `json:"health_score"`
}

// TrafficPoint is one sample of aggregate traffic.
type TrafficPoint struct {
	T  int64 `json:"t"`
	RX int   `json:"rx"`
	TX int   `json:"tx"`
	CN int   `json:"cn"`
}

// LogEntry is one system log record.
type LogEntry struct {
	ID        int64  `json:"id"`
	Timestamp int64  `json:"timestamp"`
	Level     string `json:"level"`
	Message   string `json:"message"`
	NodeID    string `json:"node_id"`
}

// PresetCommand is a one-click terminal command.
type PresetCommand struct {
	Icon  string `json:"icon"`
	Label string `json:"label"`
	Cmd   string `json:"cmd"`
}

// NodeTokenResponse is returned by POST /api/nodes/{id}/token.
type NodeTokenResponse struct {
	NodeID     string `json:"node_id"`
	NodeLabel  string `json:"node_label"`
	NodeIP     string `json:"node_ip"`
	NodeToken  string `json:"node_token"`
	InstallCmd string `json:"install_cmd"` // ready-to-paste one-liner
}
