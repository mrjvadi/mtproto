package db

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	"mtproto-panel/internal/models"
	_ "github.com/mattn/go-sqlite3"
)

// DB wraps *sql.DB and exposes all persistence operations.
type DB struct {
	sql *sql.DB
}

// Open creates the data directory, opens SQLite with WAL mode, runs migrations and seeds.
func Open(path string) (*DB, error) {
	os.MkdirAll("./data", 0o755)
	conn, err := sql.Open("sqlite3", path+"?_journal=WAL&_timeout=5000&_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("sqlite open: %w", err)
	}
	d := &DB{sql: conn}
	if err := d.migrate(); err != nil {
		return nil, err
	}
	d.seed()
	log.Println("[db] ready:", path)
	return d, nil
}

func (d *DB) Raw() *sql.DB { return d.sql }

func (d *DB) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS nodes (
			id          TEXT PRIMARY KEY,
			ip          TEXT NOT NULL UNIQUE,
			label       TEXT NOT NULL DEFAULT '',
			location    TEXT NOT NULL DEFAULT '',
			node_type   TEXT NOT NULL DEFAULT 'core',
			lat         REAL NOT NULL DEFAULT 0,
			lon         REAL NOT NULL DEFAULT 0,
			ssh_port    INTEGER NOT NULL DEFAULT 22,
			ssh_user    TEXT NOT NULL DEFAULT 'root',
			core_port   INTEGER NOT NULL DEFAULT 443,
			node_token  TEXT    NOT NULL DEFAULT '',
			cpu         INTEGER NOT NULL DEFAULT 0,
			ram         INTEGER NOT NULL DEFAULT 0,
			connections INTEGER NOT NULL DEFAULT 0,
			rx_bytes    INTEGER NOT NULL DEFAULT 0,
			tx_bytes    INTEGER NOT NULL DEFAULT 0,
			status      TEXT    NOT NULL DEFAULT 'offline',
			last_seen   INTEGER NOT NULL DEFAULT 0,
			created_at  INTEGER NOT NULL DEFAULT 0
		)`,
		`ALTER TABLE nodes ADD COLUMN core_port  INTEGER NOT NULL DEFAULT 443`,
		`ALTER TABLE nodes ADD COLUMN node_token TEXT    NOT NULL DEFAULT ''`,

		`CREATE INDEX IF NOT EXISTS idx_nodes_type   ON nodes(node_type)`,
		`CREATE INDEX IF NOT EXISTS idx_nodes_status ON nodes(status)`,

		`CREATE TABLE IF NOT EXISTS haproxy_config (
			id              INTEGER PRIMARY KEY CHECK(id = 1),
			balance         TEXT    NOT NULL DEFAULT 'roundrobin',
			ext_port        INTEGER NOT NULL DEFAULT 443,
			stats_port      INTEGER NOT NULL DEFAULT 8404,
			stats_pass      TEXT    NOT NULL DEFAULT 'changeme',
			maxconn         INTEGER NOT NULL DEFAULT 50000,
			ddos_enabled    INTEGER NOT NULL DEFAULT 1,
			rate_limit      INTEGER NOT NULL DEFAULT 100,
			max_conn_per_ip INTEGER NOT NULL DEFAULT 50,
			ban_duration    INTEGER NOT NULL DEFAULT 300
		)`,
		`INSERT OR IGNORE INTO haproxy_config(id) VALUES(1)`,

		`CREATE TABLE IF NOT EXISTS logs (
			id        INTEGER PRIMARY KEY AUTOINCREMENT,
			timestamp INTEGER NOT NULL,
			level     TEXT    NOT NULL DEFAULT 'info',
			message   TEXT    NOT NULL DEFAULT '',
			node_id   TEXT    NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS idx_logs_ts ON logs(timestamp DESC)`,

		`CREATE TABLE IF NOT EXISTS traffic (
			t  INTEGER PRIMARY KEY,
			rx INTEGER NOT NULL DEFAULT 0,
			tx INTEGER NOT NULL DEFAULT 0,
			cn INTEGER NOT NULL DEFAULT 0
		)`,
	}
	for _, s := range stmts {
		if _, err := d.sql.Exec(s); err != nil {
			// ALTER TABLE fails if column already exists — ignore that specific error
			if !isAlreadyExists(err) {
				return fmt.Errorf("migrate: %w\n%s", err, s)
			}
		}
	}
	return nil
}

func isAlreadyExists(err error) bool {
	if err == nil { return false }
	msg := err.Error()
	return contains(msg, "duplicate column") || contains(msg, "already exists")
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && containsStr(s, sub))
}
func containsStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub { return true }
	}
	return false
}

func (d *DB) seed() {
	var count int
	d.sql.QueryRow("SELECT COUNT(*) FROM nodes").Scan(&count)
	if count > 0 { return }

	now := time.Now().Unix()
	demos := []models.Node{
		{ID:"lb-de-1",   IP:"95.216.14.22",  Label:"LB-DE-1",   Location:"Frankfurt", NodeType:"lb",   Lat:50.11, Lon:8.68,   SSHPort:22, SSHUser:"root", CorePort:443, CPU:18, RAM:32, Status:"online",  LastSeen:now, CreatedAt:now},
		{ID:"lb-fi-1",   IP:"37.27.101.55",  Label:"LB-FI-1",   Location:"Helsinki",  NodeType:"lb",   Lat:60.17, Lon:24.94,  SSHPort:22, SSHUser:"root", CorePort:443, CPU:12, RAM:28, Status:"online",  LastSeen:now, CreatedAt:now},
		{ID:"core-de-1", IP:"185.252.86.71", Label:"Core-DE-1", Location:"Frankfurt", NodeType:"core", Lat:50.11, Lon:8.68,   SSHPort:22, SSHUser:"root", CorePort:443, CPU:64, RAM:71, Connections:18420, Status:"online",  LastSeen:now, CreatedAt:now},
		{ID:"core-de-2", IP:"91.107.12.43",  Label:"Core-DE-2", Location:"Nuremberg", NodeType:"core", Lat:49.45, Lon:11.08,  SSHPort:22, SSHUser:"root", CorePort:443, CPU:48, RAM:55, Connections:12300, Status:"online",  LastSeen:now, CreatedAt:now},
		{ID:"core-fi-1", IP:"94.130.22.18",  Label:"Core-FI-1", Location:"Helsinki",  NodeType:"core", Lat:60.17, Lon:24.94,  SSHPort:22, SSHUser:"root", CorePort:443, CPU:0,  RAM:0,  Connections:0,     Status:"offline", LastSeen:now-300, CreatedAt:now},
		{ID:"core-us-1", IP:"65.109.55.21",  Label:"Core-US-1", Location:"New York",  NodeType:"core", Lat:40.71, Lon:-74.01, SSHPort:22, SSHUser:"root", CorePort:443, CPU:31, RAM:44, Connections:9100,  Status:"online",  LastSeen:now, CreatedAt:now},
		{ID:"core-nl-1", IP:"178.63.44.12",  Label:"Core-NL-1", Location:"Amsterdam", NodeType:"core", Lat:52.37, Lon:4.90,   SSHPort:22, SSHUser:"root", CorePort:443, CPU:72, RAM:80, Connections:22100, Status:"online",  LastSeen:now, CreatedAt:now},
	}
	tx, _ := d.sql.Begin()
	for _, n := range demos {
		tx.Exec(`INSERT OR IGNORE INTO nodes
			(id,ip,label,location,node_type,lat,lon,ssh_port,ssh_user,core_port,cpu,ram,connections,rx_bytes,tx_bytes,status,last_seen,created_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			n.ID,n.IP,n.Label,n.Location,n.NodeType,n.Lat,n.Lon,n.SSHPort,n.SSHUser,n.CorePort,
			n.CPU,n.RAM,n.Connections,n.RxBytes,n.TxBytes,n.Status,n.LastSeen,n.CreatedAt)
	}
	tx.Commit()
	d.AddLog("info", fmt.Sprintf("Seeded %d demo nodes", len(demos)), "")
}

func (d *DB) AddLog(level, message, nodeID string) {
	d.sql.Exec("INSERT INTO logs(timestamp,level,message,node_id) VALUES(?,?,?,?)",
		time.Now().Unix(), level, message, nodeID)
}

// ── Node queries ─────────────────────────────────────────────

const nodeSelect = `SELECT id,ip,label,location,node_type,lat,lon,ssh_port,ssh_user,core_port,node_token,
	cpu,ram,connections,rx_bytes,tx_bytes,status,last_seen,created_at FROM nodes`

func scanNode(row interface{ Scan(...any) error }) (*models.Node, error) {
	var n models.Node
	err := row.Scan(&n.ID,&n.IP,&n.Label,&n.Location,&n.NodeType,
		&n.Lat,&n.Lon,&n.SSHPort,&n.SSHUser,&n.CorePort,&n.NodeToken,
		&n.CPU,&n.RAM,&n.Connections,&n.RxBytes,&n.TxBytes,
		&n.Status,&n.LastSeen,&n.CreatedAt)
	return &n, err
}

func (d *DB) GetNodes() ([]*models.Node, error) {
	rows, err := d.sql.Query(nodeSelect + " ORDER BY created_at ASC")
	if err != nil { return nil, err }
	defer rows.Close()
	var list []*models.Node
	for rows.Next() {
		n, err := scanNode(rows)
		if err != nil { continue }
		if time.Now().Unix()-n.LastSeen > 30 && n.Status == "online" {
			n.Status = "offline"
		}
		n.SeenAgo = seenAgo(n.LastSeen)
		list = append(list, n)
	}
	return list, nil
}

func (d *DB) GetNode(id string) (*models.Node, error) {
	return scanNode(d.sql.QueryRow(nodeSelect+" WHERE id=?", id))
}

func (d *DB) InsertNode(n *models.Node) error {
	n.ID = fmt.Sprintf("%s-%d", n.NodeType, time.Now().UnixNano())
	n.Status = "offline"
	n.LastSeen = time.Now().Unix() - 999
	n.CreatedAt = time.Now().Unix()
	if n.SSHPort == 0  { n.SSHPort = 22 }
	if n.SSHUser == "" { n.SSHUser = "root" }
	if n.CorePort == 0 { n.CorePort = 443 }
	_, err := d.sql.Exec(`INSERT INTO nodes
		(id,ip,label,location,node_type,lat,lon,ssh_port,ssh_user,core_port,node_token,status,last_seen,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		n.ID,n.IP,n.Label,n.Location,n.NodeType,n.Lat,n.Lon,n.SSHPort,n.SSHUser,n.CorePort,n.NodeToken,
		n.Status,n.LastSeen,n.CreatedAt)
	return err
}

func (d *DB) DeleteNode(id string) (string, error) {
	var label string
	d.sql.QueryRow("SELECT label FROM nodes WHERE id=?", id).Scan(&label)
	res, err := d.sql.Exec("DELETE FROM nodes WHERE id=?", id)
	if err != nil { return label, err }
	n, _ := res.RowsAffected()
	if n == 0 { return label, fmt.Errorf("not found") }
	return label, nil
}

func (d *DB) UpdateHeartbeat(ip string, cpu, ram, conns int, rx, tx int64) {
	d.sql.Exec(`UPDATE nodes SET cpu=?,ram=?,connections=?,rx_bytes=?,tx_bytes=?,status='online',last_seen=? WHERE ip=?`,
		cpu,ram,conns,rx,tx,time.Now().Unix(),ip)
}

// UpdateHeartbeatByToken finds the node by its per-node token and updates stats.
// Returns the node IP or "" if token not found.
func (d *DB) UpdateHeartbeatByToken(token string, cpu, ram, conns int, rx, tx int64) string {
	var ip string
	d.sql.QueryRow("SELECT ip FROM nodes WHERE node_token=?", token).Scan(&ip)
	if ip == "" { return "" }
	d.sql.Exec(`UPDATE nodes SET cpu=?,ram=?,connections=?,rx_bytes=?,tx_bytes=?,status='online',last_seen=? WHERE node_token=?`,
		cpu,ram,conns,rx,tx,time.Now().Unix(),token)
	return ip
}

// GenerateNodeToken creates a unique per-node token and stores it.
func (d *DB) GenerateNodeToken(nodeID string) (string, error) {
	b := make([]byte, 24)
	for i := range b { b[i] = byte(rand.Intn(256)) }
	tok := fmt.Sprintf("%x", b)
	_, err := d.sql.Exec("UPDATE nodes SET node_token=? WHERE id=?", tok, nodeID)
	return tok, err
}

func (d *DB) UpdateLiveStats(id string, cpu, ram, conns int, rx, tx int64) {
	d.sql.Exec(`UPDATE nodes SET cpu=?,ram=?,connections=?,rx_bytes=?,tx_bytes=?,last_seen=? WHERE id=?`,
		cpu,ram,conns,rx,tx,time.Now().Unix(),id)
}

func (d *DB) GetLiveRows() ([]struct {
	ID, Status, NodeType  string
	CPU, RAM, Connections int
	RxBytes, TxBytes      int64
}, error) {
	rows, err := d.sql.Query("SELECT id,status,node_type,cpu,ram,connections,rx_bytes,tx_bytes FROM nodes")
	if err != nil { return nil, err }
	defer rows.Close()
	type Row = struct {
		ID, Status, NodeType  string
		CPU, RAM, Connections int
		RxBytes, TxBytes      int64
	}
	var out []Row
	for rows.Next() {
		var r Row
		rows.Scan(&r.ID,&r.Status,&r.NodeType,&r.CPU,&r.RAM,&r.Connections,&r.RxBytes,&r.TxBytes)
		out = append(out, r)
	}
	return out, nil
}

// ── Stats ─────────────────────────────────────────────────────

func (d *DB) GetStats() (*models.Stats, error) {
	var s models.Stats
	err := d.sql.QueryRow(`SELECT
		COALESCE(SUM(CASE WHEN node_type='lb'   AND status='online'  THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN node_type='lb'   AND status='offline' THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN node_type='core' AND status='online'  THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN node_type='core' AND status='offline' THEN 1 ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN node_type='core' AND status='online'  THEN connections ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN node_type='core' AND status='online'  THEN rx_bytes    ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN node_type='core' AND status='online'  THEN tx_bytes    ELSE 0 END),0)
		FROM nodes`).Scan(&s.LBOnline,&s.LBOffline,&s.CoreOnline,&s.CoreOffline,
		&s.TotalConnections,&s.TotalRxBytes,&s.TotalTxBytes)
	if err != nil { return nil, err }
	total := s.LBOnline+s.LBOffline+s.CoreOnline+s.CoreOffline
	s.HealthScore = 100
	if total > 0 { s.HealthScore = (s.LBOnline+s.CoreOnline)*100/total }
	return &s, nil
}

// ── Traffic ───────────────────────────────────────────────────

func (d *DB) InsertTraffic(rx, tx, cn int) {
	d.sql.Exec("INSERT OR REPLACE INTO traffic(t,rx,tx,cn) VALUES(?,?,?,?)", time.Now().Unix(), rx, tx, cn)
	d.sql.Exec("DELETE FROM traffic WHERE t < ?", time.Now().Unix()-3600)
}

func (d *DB) GetTraffic() ([]models.TrafficPoint, error) {
	rows, err := d.sql.Query("SELECT t,rx,tx,cn FROM traffic ORDER BY t DESC LIMIT 60")
	if err != nil { return nil, err }
	defer rows.Close()
	var pts []models.TrafficPoint
	for rows.Next() {
		var p models.TrafficPoint
		rows.Scan(&p.T,&p.RX,&p.TX,&p.CN)
		pts = append(pts, p)
	}
	for i,j := 0,len(pts)-1; i<j; i,j=i+1,j-1 { pts[i],pts[j]=pts[j],pts[i] }
	return pts, nil
}

// ── Logs ──────────────────────────────────────────────────────

func (d *DB) GetLogs() ([]models.LogEntry, error) {
	rows, err := d.sql.Query("SELECT id,timestamp,level,message,node_id FROM logs ORDER BY id DESC LIMIT 200")
	if err != nil { return nil, err }
	defer rows.Close()
	var list []models.LogEntry
	for rows.Next() {
		var l models.LogEntry
		rows.Scan(&l.ID,&l.Timestamp,&l.Level,&l.Message,&l.NodeID)
		list = append(list, l)
	}
	return list, nil
}

// ── HAProxy Config ────────────────────────────────────────────

type HAPSettings struct {
	Balance      string
	ExtPort      int
	StatsPort    int
	StatsPass    string
	MaxConn      int
	DDoSEnabled  bool
	RateLimit    int
	MaxConnPerIP int
	BanDuration  int
}

func (d *DB) GetHAPSettings() HAPSettings {
	var s HAPSettings
	var ddos int
	d.sql.QueryRow(`SELECT balance,ext_port,stats_port,stats_pass,maxconn,
		ddos_enabled,rate_limit,max_conn_per_ip,ban_duration FROM haproxy_config WHERE id=1`).
		Scan(&s.Balance,&s.ExtPort,&s.StatsPort,&s.StatsPass,&s.MaxConn,
			&ddos,&s.RateLimit,&s.MaxConnPerIP,&s.BanDuration)
	s.DDoSEnabled = ddos==1
	if s.Balance==""  { s.Balance="roundrobin" }
	if s.ExtPort==0   { s.ExtPort=443 }
	if s.StatsPort==0 { s.StatsPort=8404 }
	if s.StatsPass=="" { s.StatsPass="changeme" }
	if s.MaxConn==0   { s.MaxConn=50000 }
	if s.RateLimit==0 { s.RateLimit=100 }
	if s.MaxConnPerIP==0 { s.MaxConnPerIP=50 }
	if s.BanDuration==0  { s.BanDuration=300 }
	return s
}

func (d *DB) SaveHAPSettings(s HAPSettings) error {
	ddos := 0; if s.DDoSEnabled { ddos=1 }
	_, err := d.sql.Exec(`UPDATE haproxy_config SET
		balance=?,ext_port=?,stats_port=?,stats_pass=?,maxconn=?,
		ddos_enabled=?,rate_limit=?,max_conn_per_ip=?,ban_duration=? WHERE id=1`,
		s.Balance,s.ExtPort,s.StatsPort,s.StatsPass,s.MaxConn,
		ddos,s.RateLimit,s.MaxConnPerIP,s.BanDuration)
	return err
}

// ── Simulation ────────────────────────────────────────────────

func (d *DB) SimulateLive(onTick func(rx, tx, cn int)) {
	ticker := time.NewTicker(5 * time.Second)
	for range ticker.C {
		rows, err := d.GetLiveRows()
		if err != nil { continue }
		var totalCN int
		for _, r := range rows {
			if r.Status != "online" { continue }
			newCPU  := clamp(r.CPU+rdelta(8), 5, 95)
			newRAM  := clamp(r.RAM+rdelta(5), 10, 95)
			newConns, newRx, newTx := r.Connections, r.RxBytes, r.TxBytes
			if r.NodeType == "core" {
				newConns = imax(0, r.Connections+rdelta(1200))
				newRx   += int64(rand.Intn(5_000_000))
				newTx   += int64(rand.Intn(2_000_000))
				totalCN += newConns
			}
			d.UpdateLiveStats(r.ID, newCPU, newRAM, newConns, newRx, newTx)
		}
		rx := 150+rand.Intn(450)
		tx := 60+rand.Intn(200)
		d.InsertTraffic(rx, tx, totalCN)
		if onTick != nil { onTick(rx, tx, totalCN) }
	}
}

func rdelta(m int) int        { return rand.Intn(m*2+1) - m }
func clamp(v, lo, hi int) int { if v<lo{return lo}; if v>hi{return hi}; return v }
func imax(a, b int) int       { if a>b{return a}; return b }
func seenAgo(ts int64) string {
	d := time.Now().Unix()-ts
	if d<60   { return fmt.Sprintf("%ds",d) }
	if d<3600 { return fmt.Sprintf("%dm",d/60) }
	return ">1h"
}
