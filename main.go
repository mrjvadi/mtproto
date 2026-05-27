package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

var (
	MASTER_TOKEN = getenv("MASTER_TOKEN", "admin1234")
	PANEL_USER   = getenv("PANEL_USER", "admin")
	PANEL_PASS   = getenv("PANEL_PASS", "admin1234")
	LISTEN_ADDR  = getenv("LISTEN_ADDR", ":8084")
)

func getenv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

type NodeType string

const (
	TypeLB   NodeType = "lb"
	TypeCore NodeType = "core"
)

type Node struct {
	ID          string   `json:"id"`
	IP          string   `json:"ip"`
	Label       string   `json:"label"`
	Location    string   `json:"location"`
	Type        NodeType `json:"type"`
	Lat         float64  `json:"lat"`
	Lon         float64  `json:"lon"`
	CPU         int      `json:"cpu"`
	RAM         int      `json:"ram"`
	Connections int      `json:"connections"`
	RxBytes     int64    `json:"rx_bytes"`
	TxBytes     int64    `json:"tx_bytes"`
	Status      string   `json:"status"`
	LastSeen    int64    `json:"last_seen"`
	SeenAgo     string   `json:"seen_ago"`
}

type TrafficPoint struct {
	T  int64 `json:"t"`
	RX int   `json:"rx"`
	TX int   `json:"tx"`
	CN int   `json:"cn"`
}

type HAProxyConfig struct {
	Balance string `json:"balance"`
	Port    int    `json:"port"`
	MaxConn int    `json:"maxconn"`
	Inter   int    `json:"inter"`
	SSL     bool   `json:"ssl"`
	TCPKa   bool   `json:"tcpka"`
	CheckHC bool   `json:"check"`
}

// Session store (in-memory, simple)
type Sessions struct {
	mu   sync.RWMutex
	data map[string]int64 // token -> expiry unix
}

func newSessions() *Sessions { return &Sessions{data: make(map[string]int64)} }

func (s *Sessions) create() string {
	tok := fmt.Sprintf("%x", rand.Int63())
	s.mu.Lock()
	s.data[tok] = time.Now().Add(12 * time.Hour).Unix()
	s.mu.Unlock()
	return tok
}

func (s *Sessions) valid(tok string) bool {
	s.mu.RLock()
	exp, ok := s.data[tok]
	s.mu.RUnlock()
	return ok && time.Now().Unix() < exp
}

func (s *Sessions) delete(tok string) {
	s.mu.Lock()
	delete(s.data, tok)
	s.mu.Unlock()
}

type Store struct {
	mu      sync.RWMutex
	nodes   map[string]*Node
	traffic []TrafficPoint
	hapCfg  HAProxyConfig
	sess    *Sessions
}

func newStore() *Store {
	s := &Store{
		nodes:  make(map[string]*Node),
		hapCfg: HAProxyConfig{Balance: "leastconn", Port: 443, MaxConn: 250000, Inter: 2000, TCPKa: true, CheckHC: true},
		sess:   newSessions(),
	}
	s.seed()
	return s
}

func (s *Store) seed() {
	list := []Node{
		{ID: "lb-de-1", IP: "95.216.14.22", Label: "LB-DE-1", Location: "Frankfurt", Type: TypeLB, Lat: 50.11, Lon: 8.68, CPU: 18, RAM: 32, Status: "online", LastSeen: time.Now().Unix()},
		{ID: "lb-fi-1", IP: "37.27.101.55", Label: "LB-FI-1", Location: "Helsinki", Type: TypeLB, Lat: 60.17, Lon: 24.94, CPU: 12, RAM: 28, Status: "online", LastSeen: time.Now().Unix()},
		{ID: "core-de-1", IP: "185.252.86.71", Label: "Core-DE-1", Location: "Frankfurt", Type: TypeCore, Lat: 50.11, Lon: 8.68, CPU: 64, RAM: 71, Connections: 18420, Status: "online", LastSeen: time.Now().Unix()},
		{ID: "core-de-2", IP: "91.107.12.43", Label: "Core-DE-2", Location: "Nuremberg", Type: TypeCore, Lat: 49.45, Lon: 11.08, CPU: 48, RAM: 55, Connections: 12300, Status: "online", LastSeen: time.Now().Unix()},
		{ID: "core-fi-1", IP: "94.130.22.18", Label: "Core-FI-1", Location: "Helsinki", Type: TypeCore, Lat: 60.17, Lon: 24.94, CPU: 0, RAM: 0, Connections: 0, Status: "offline", LastSeen: time.Now().Unix() - 300},
		{ID: "core-us-1", IP: "65.109.55.21", Label: "Core-US-1", Location: "New York", Type: TypeCore, Lat: 40.71, Lon: -74.01, CPU: 31, RAM: 44, Connections: 9100, Status: "online", LastSeen: time.Now().Unix()},
		{ID: "core-nl-1", IP: "178.63.44.12", Label: "Core-NL-1", Location: "Amsterdam", Type: TypeCore, Lat: 52.37, Lon: 4.90, CPU: 72, RAM: 80, Connections: 22100, Status: "online", LastSeen: time.Now().Unix()},
	}
	for i := range list {
		s.nodes[list[i].ID] = &list[i]
	}
}

func (s *Store) simulateLive() {
	t := time.NewTicker(5 * time.Second)
	for range t.C {
		s.mu.Lock()
		for _, n := range s.nodes {
			if n.Status != "online" {
				continue
			}
			n.CPU = clamp(n.CPU+rdelta(8), 5, 95)
			n.RAM = clamp(n.RAM+rdelta(5), 10, 95)
			if n.Type == TypeCore {
				n.Connections = imax(0, n.Connections+rdelta(1200))
				n.RxBytes += int64(rand.Intn(5_000_000))
				n.TxBytes += int64(rand.Intn(2_000_000))
			}
			n.LastSeen = time.Now().Unix()
		}
		pt := TrafficPoint{T: time.Now().Unix(), RX: 150 + rand.Intn(450), TX: 60 + rand.Intn(200)}
		for _, n := range s.nodes {
			if n.Status == "online" && n.Type == TypeCore {
				pt.CN += n.Connections
			}
		}
		s.traffic = append(s.traffic, pt)
		if len(s.traffic) > 60 {
			s.traffic = s.traffic[len(s.traffic)-60:]
		}
		s.mu.Unlock()
	}
}

func rdelta(m int) int { return rand.Intn(m*2+1) - m }
func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
func imax(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func seenAgo(ts int64) string {
	d := time.Now().Unix() - ts
	if d < 60 {
		return fmt.Sprintf("%ds ago", d)
	}
	if d < 3600 {
		return fmt.Sprintf("%dm ago", d/60)
	}
	return ">1h ago"
}

func cors(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type,X-Panel-Token,X-Session")
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		h(w, r)
	}
}

func jsonOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func jsonErr(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	fmt.Fprintf(w, `{"error":%q}`, msg)
}

// session auth for panel APIs
func (s *Store) sessionAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tok := r.Header.Get("X-Session")
		if tok == "" {
			// also check cookie
			if c, err := r.Cookie("session"); err == nil {
				tok = c.Value
			}
		}
		if !s.sess.valid(tok) {
			jsonErr(w, "unauthorized", 401)
			return
		}
		next(w, r)
	}
}

// node token auth for heartbeat
func nodeAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Panel-Token") != MASTER_TOKEN {
			jsonErr(w, "unauthorized", 401)
			return
		}
		next(w, r)
	}
}

// POST /api/auth/login
func (s *Store) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct{ Username, Password string }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, "invalid json", 400)
		return
	}
	if req.Username != PANEL_USER || req.Password != PANEL_PASS {
		jsonErr(w, "invalid credentials", 401)
		return
	}
	tok := s.sess.create()
	http.SetCookie(w, &http.Cookie{Name: "session", Value: tok, Path: "/", MaxAge: 43200, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	jsonOK(w, map[string]string{"session": tok, "user": req.Username})
}

// POST /api/auth/logout
func (s *Store) handleLogout(w http.ResponseWriter, r *http.Request) {
	tok := r.Header.Get("X-Session")
	if c, err := r.Cookie("session"); err == nil && tok == "" {
		tok = c.Value
	}
	s.sess.delete(tok)
	http.SetCookie(w, &http.Cookie{Name: "session", Value: "", Path: "/", MaxAge: -1})
	jsonOK(w, map[string]string{"status": "ok"})
}

// GET /api/nodes
func (s *Store) handleNodes(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*Node, 0, len(s.nodes))
	for _, n := range s.nodes {
		n.SeenAgo = seenAgo(n.LastSeen)
		if time.Now().Unix()-n.LastSeen > 30 && n.Status == "online" {
			n.Status = "offline"
		}
		list = append(list, n)
	}
	jsonOK(w, list)
}

// POST /api/nodes
func (s *Store) handleAddNode(w http.ResponseWriter, r *http.Request) {
	var n Node
	if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
		jsonErr(w, "invalid json", 400)
		return
	}
	if n.IP == "" || n.Type == "" {
		jsonErr(w, "ip and type required", 400)
		return
	}
	n.ID = fmt.Sprintf("%s-%d", n.Type, time.Now().UnixNano())
	n.Status = "offline"
	n.LastSeen = time.Now().Unix() - 999
	s.mu.Lock()
	s.nodes[n.ID] = &n
	s.mu.Unlock()
	log.Printf("[ADD] %s %s (%s)", n.Type, n.IP, n.Label)
	jsonOK(w, n)
}

// DELETE /api/nodes/{id}
func (s *Store) handleDeleteNode(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/nodes/")
	s.mu.Lock()
	_, ok := s.nodes[id]
	delete(s.nodes, id)
	s.mu.Unlock()
	if !ok {
		jsonErr(w, "not found", 404)
		return
	}
	jsonOK(w, map[string]string{"status": "deleted", "id": id})
}

// POST /api/heartbeat
func (s *Store) handleHeartbeat(w http.ResponseWriter, r *http.Request) {
	var hb struct {
		IP                    string
		CPU, RAM, Connections int
		RxBytes, TxBytes      int64
	}
	if err := json.NewDecoder(r.Body).Decode(&hb); err != nil {
		jsonErr(w, "bad json", 400)
		return
	}
	s.mu.Lock()
	for _, n := range s.nodes {
		if n.IP == hb.IP {
			n.CPU = hb.CPU
			n.RAM = hb.RAM
			n.Connections = hb.Connections
			n.RxBytes = hb.RxBytes
			n.TxBytes = hb.TxBytes
			n.Status = "online"
			n.LastSeen = time.Now().Unix()
			break
		}
	}
	s.mu.Unlock()
	jsonOK(w, map[string]string{"status": "ok"})
}

// GET /api/traffic
func (s *Store) handleTraffic(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	jsonOK(w, s.traffic)
}

// GET /api/stats
func (s *Store) handleStats(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var lbOn, lbOff, cOn, cOff, conns int
	var rx, tx int64
	for _, n := range s.nodes {
		alive := n.Status == "online" && time.Now().Unix()-n.LastSeen <= 30
		switch n.Type {
		case TypeLB:
			if alive {
				lbOn++
			} else {
				lbOff++
			}
		case TypeCore:
			if alive {
				cOn++
				conns += n.Connections
				rx += n.RxBytes
				tx += n.TxBytes
			} else {
				cOff++
			}
		}
	}
	total := lbOn + lbOff + cOn + cOff
	health := 100
	if total > 0 {
		health = (lbOn + cOn) * 100 / total
	}
	jsonOK(w, map[string]any{
		"lb_online": lbOn, "lb_offline": lbOff, "core_online": cOn, "core_offline": cOff,
		"total_connections": conns, "total_rx_bytes": rx, "total_tx_bytes": tx, "health_score": health,
	})
}

// GET/PUT /api/haproxy/config
func buildHAP(cfg HAProxyConfig, nodes map[string]*Node) string {
	ka := ""
	if cfg.TCPKa {
		ka = "\n    option tcpka"
	}
	ssl := ""
	if cfg.SSL {
		ssl = " ssl crt /etc/ssl/mtproto.pem"
	}
	out := fmt.Sprintf("global\n    maxconn 1000000\n    nbthread 4\n    user haproxy\n    group haproxy\n\ndefaults\n    mode tcp\n    timeout connect 5s\n    timeout client  300s\n    timeout server  300s%s\n\nfrontend mtproto_front\n    bind *:%d%s\n    maxconn 500000\n    default_backend mtproto_cores\n\nbackend mtproto_cores\n    balance %s\n", ka, cfg.Port, ssl, cfg.Balance)
	added := false
	for _, n := range nodes {
		if n.Type != TypeCore || n.Status != "online" {
			continue
		}
		chk := ""
		if cfg.CheckHC {
			chk = fmt.Sprintf(" check inter %d rise 2 fall 3", cfg.Inter)
		}
		out += fmt.Sprintf("    server %s %s:8443 maxconn %d%s\n", n.Label, n.IP, cfg.MaxConn, chk)
		added = true
	}
	if !added {
		out += "    # No online core nodes!\n"
	}
	return out
}

func (s *Store) handleHAP(w http.ResponseWriter, r *http.Request) {
	if r.Method == "PUT" {
		var cfg HAProxyConfig
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			jsonErr(w, "bad json", 400)
			return
		}
		s.mu.Lock()
		s.hapCfg = cfg
		nodes := s.nodes
		s.mu.Unlock()
		jsonOK(w, map[string]any{"status": "ok", "generated": buildHAP(cfg, nodes)})
		return
	}
	s.mu.RLock()
	cfg := s.hapCfg
	nodes := s.nodes
	s.mu.RUnlock()
	jsonOK(w, map[string]any{"config": cfg, "generated": buildHAP(cfg, nodes)})
}

func main() {
	store := newStore()
	go store.simulateLive()
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "./templates/login.html") })
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "./templates/index.html") })
	mux.HandleFunc("/api/auth/login", cors(store.handleLogin))
	mux.HandleFunc("/api/auth/logout", cors(store.handleLogout))
	mux.HandleFunc("/api/heartbeat", cors(nodeAuth(store.handleHeartbeat)))
	mux.HandleFunc("/api/nodes", cors(store.sessionAuth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			store.handleNodes(w, r)
		} else if r.Method == "POST" {
			store.handleAddNode(w, r)
		} else {
			w.WriteHeader(405)
		}
	})))
	mux.HandleFunc("/api/nodes/", cors(store.sessionAuth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "DELETE" {
			store.handleDeleteNode(w, r)
		} else {
			w.WriteHeader(405)
		}
	})))
	mux.HandleFunc("/api/traffic", cors(store.sessionAuth(store.handleTraffic)))
	mux.HandleFunc("/api/stats", cors(store.sessionAuth(store.handleStats)))
	mux.HandleFunc("/api/haproxy/config", cors(store.sessionAuth(store.handleHAP)))
	log.Printf("MTProto Panel on %s  user=%s", LISTEN_ADDR, PANEL_USER)
	if err := http.ListenAndServe(LISTEN_ADDR, mux); err != nil {
		log.Fatal(err)
	}
}
