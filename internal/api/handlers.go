package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"mtproto-panel/internal/auth"
	"mtproto-panel/internal/config"
	"mtproto-panel/internal/db"
	"mtproto-panel/internal/haproxy"
	"mtproto-panel/internal/models"
	"mtproto-panel/internal/setup"
	"mtproto-panel/internal/terminal"
)

var boot = time.Now()

// Handler holds shared dependencies.
type Handler struct {
	DB   *db.DB
	Sess *auth.Sessions
	Cfg  *config.Config
}

func New(d *db.DB, s *auth.Sessions, c *config.Config) *Handler {
	return &Handler{DB: d, Sess: s, Cfg: c}
}

// ── Auth ──────────────────────────────────────────────────────

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct{ Username, Password string }
	if !Decode(w, r, &req) { return }
	if req.Username != h.Cfg.PanelUser || req.Password != h.Cfg.PanelPass {
		Err(w, "invalid credentials", 401)
		return
	}
	tok := h.Sess.Create()
	auth.SetCookie(w, tok, 43200)
	h.DB.AddLog("info", "login: "+req.Username, "")
	JSON(w, map[string]string{"session": tok, "user": req.Username})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	h.Sess.Delete(auth.FromRequest(r))
	auth.SetCookie(w, "", -1)
	JSON(w, map[string]string{"status": "ok"})
}

// ── Nodes ─────────────────────────────────────────────────────

func (h *Handler) Nodes(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := h.DB.GetNodes()
		if err != nil { Err(w, err.Error(), 500); return }
		JSON(w, list)

	case http.MethodPost:
		var n models.Node
		if !Decode(w, r, &n) { return }
		if n.IP == "" || n.NodeType == "" {
			Err(w, "ip and type required", 400)
			return
		}
		if err := h.DB.InsertNode(&n); err != nil {
			Err(w, err.Error(), 500)
			return
		}
		h.DB.AddLog("info", fmt.Sprintf("node added: %s (%s)", n.Label, n.IP), n.ID)
		JSON(w, n)

	default:
		w.WriteHeader(405)
	}
}

// NodeByID dispatches /api/nodes/{id} and /api/nodes/{id}/token.
func (h *Handler) NodeByID(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if strings.HasSuffix(path, "/token") && r.Method == http.MethodPost {
		h.nodeToken(w, r, strings.TrimSuffix(strings.TrimPrefix(path, "/api/nodes/"), "/token"))
		return
	}
	if r.Method != http.MethodDelete { w.WriteHeader(405); return }
	id := strings.TrimPrefix(path, "/api/nodes/")
	label, err := h.DB.DeleteNode(id)
	if err != nil {
		if err.Error() == "not found" { Err(w, "not found", 404); return }
		Err(w, err.Error(), 500)
		return
	}
	h.DB.AddLog("warn", "node deleted: "+label, id)
	JSON(w, map[string]string{"status": "deleted", "id": id})
}

// nodeToken: POST /api/nodes/{id}/token — create or refresh per-node token.
// Also returns the ready-to-paste one-liner install command.
func (h *Handler) nodeToken(w http.ResponseWriter, r *http.Request, id string) {
	tok, err := h.DB.GenerateNodeToken(id)
	if err != nil { Err(w, err.Error(), 500); return }

	n, err := h.DB.GetNode(id)
	if err != nil { Err(w, "node not found", 404); return }

	// Build one-liner based on node type
	panelURL := fmt.Sprintf("http://%s", r.Host)
	var installCmd string
	if n.NodeType == models.TypeCore {
		installCmd = fmt.Sprintf(
			"PANEL_URL=%q \\\nNODE_TOKEN=%q \\\n"+
				"SECRET=\"$(head -c16 /dev/urandom|xxd -p|tr -d '\\n')\" \\\n"+
				"TLS_DOMAIN=\"petrovich.ru\" PROXY_PORT=443 MODE=tls \\\n"+
				"bash <(curl -fsSL %q/scripts/install-core.sh)",
			panelURL, tok, panelURL,
		)
	} else {
		installCmd = fmt.Sprintf(
			"PANEL_URL=%q NODE_TOKEN=%q \\\n"+
				"bash <(curl -fsSL %q/scripts/agent.sh) --install",
			panelURL, tok, panelURL,
		)
	}

	h.DB.AddLog("info", fmt.Sprintf("token generated for %s", n.Label), id)
	JSON(w, models.NodeTokenResponse{
		NodeID:     id,
		NodeLabel:  n.Label,
		NodeIP:     n.IP,
		NodeToken:  tok,
		InstallCmd: installCmd,
	})
}

// ── Heartbeat ─────────────────────────────────────────────────

func (h *Handler) Heartbeat(w http.ResponseWriter, r *http.Request) {
	var hb models.HeartbeatPayload
	if !Decode(w, r, &hb) { return }

	if tok := r.Header.Get("X-Node-Token"); tok != "" {
		ip := h.DB.UpdateHeartbeatByToken(tok, hb.CPU, hb.RAM, hb.Connections, hb.RxBytes, hb.TxBytes)
		if ip == "" { Err(w, "invalid node token", 401); return }
		JSON(w, map[string]string{"status": "ok", "ip": ip})
		return
	}
	h.DB.UpdateHeartbeat(hb.IP, hb.CPU, hb.RAM, hb.Connections, hb.RxBytes, hb.TxBytes)
	JSON(w, map[string]string{"status": "ok"})
}

// ── Stats & Traffic ───────────────────────────────────────────

func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	st, err := h.DB.GetStats()
	if err != nil { Err(w, err.Error(), 500); return }
	JSON(w, st)
}

func (h *Handler) Traffic(w http.ResponseWriter, r *http.Request) {
	pts, err := h.DB.GetTraffic()
	if err != nil { Err(w, err.Error(), 500); return }
	JSON(w, pts)
}

func (h *Handler) Logs(w http.ResponseWriter, r *http.Request) {
	list, err := h.DB.GetLogs()
	if err != nil { Err(w, err.Error(), 500); return }
	JSON(w, list)
}

// ── HAProxy ───────────────────────────────────────────────────

func (h *Handler) HAProxy(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s := h.DB.GetHAPSettings()
		nodes, _ := h.DB.GetNodes()
		var cores []*models.Node
		for _, n := range nodes {
			if n.NodeType == models.TypeCore && n.Status == "online" {
				cores = append(cores, n)
			}
		}
		JSON(w, map[string]any{
			"settings":  s,
			"generated": haproxy.Build(hapFromDB(s), cores),
		})

	case http.MethodPut:
		var s db.HAPSettings
		if !Decode(w, r, &s) { return }
		if err := h.DB.SaveHAPSettings(s); err != nil {
			Err(w, err.Error(), 500)
			return
		}
		h.DB.AddLog("info", "haproxy settings updated", "")
		JSON(w, map[string]string{"status": "ok"})

	default:
		w.WriteHeader(405)
	}
}

func hapFromDB(s db.HAPSettings) haproxy.Settings {
	return haproxy.Settings{
		Balance:      s.Balance,
		ExtPort:      s.ExtPort,
		StatsPort:    s.StatsPort,
		StatsPass:    s.StatsPass,
		MaxConn:      s.MaxConn,
		DDoSEnabled:  s.DDoSEnabled,
		RateLimit:    s.RateLimit,
		MaxConnPerIP: s.MaxConnPerIP,
		BanDuration:  s.BanDuration,
	}
}

// ── Terminal ──────────────────────────────────────────────────

func (h *Handler) TermExec(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NodeID  string `json:"node_id"`
		Command string `json:"command"`
	}
	if !Decode(w, r, &req) { return }
	if req.NodeID == "" || req.Command == "" {
		Err(w, "node_id and command required", 400)
		return
	}
	n, err := h.DB.GetNode(req.NodeID)
	if err != nil { Err(w, "node not found", 404); return }
	result := terminal.Exec(n, req.Command)
	h.DB.AddLog("info", fmt.Sprintf("[%s] %s", n.Label, req.Command), req.NodeID)
	JSON(w, result)
}

func (h *Handler) TermStream(w http.ResponseWriter, r *http.Request) {
	n, err := h.DB.GetNode(r.URL.Query().Get("node"))
	if err != nil { http.Error(w, "not found", 404); return }
	cmd := r.URL.Query().Get("cmd")
	h.DB.AddLog("info", fmt.Sprintf("[stream][%s] %s", n.Label, cmd), n.ID)
	terminal.Stream(w, r, n, cmd)
}

func (h *Handler) Presets(w http.ResponseWriter, _ *http.Request) {
	JSON(w, terminal.Presets())
}

// ── Setup ─────────────────────────────────────────────────────

func (h *Handler) CoreSetup(w http.ResponseWriter, r *http.Request) {
	var req setup.CoreReq
	if !Decode(w, r, &req) { return }
	if req.NodeID == "" { Err(w, "node_id required", 400); return }

	n, err := h.DB.GetNode(req.NodeID)
	if err != nil { Err(w, "node not found", 404); return }

	// auto-generate or refresh per-node token for this install
	tok, _ := h.DB.GenerateNodeToken(n.ID)

	panelURL := fmt.Sprintf("http://%s", r.Host)
	result := setup.GenerateCore(n, req, panelURL, tok)
	h.DB.AddLog("info", "core setup generated for "+n.Label, n.ID)
	JSON(w, result)
}

func (h *Handler) LBSetup(w http.ResponseWriter, r *http.Request) {
	var req setup.LBReq
	if !Decode(w, r, &req) { return }
	if req.NodeID == "" { Err(w, "node_id required", 400); return }

	n, err := h.DB.GetNode(req.NodeID)
	if err != nil { Err(w, "node not found", 404); return }

	allNodes, _ := h.DB.GetNodes()
	var cores []*models.Node
	for _, nd := range allNodes {
		if nd.NodeType == models.TypeCore && nd.Status == "online" {
			cores = append(cores, nd)
		}
	}

	tok, _ := h.DB.GenerateNodeToken(n.ID)
	panelURL := fmt.Sprintf("http://%s", r.Host)
	result := setup.GenerateLB(n, req, cores, panelURL, tok)
	h.DB.AddLog("info", "lb setup generated for "+n.Label, n.ID)
	JSON(w, result)
}

// ── DB Info ───────────────────────────────────────────────────

func (h *Handler) DBInfo(w http.ResponseWriter, _ *http.Request) {
	var nodes, logs, traffic int
	h.DB.Raw().QueryRow("SELECT COUNT(*) FROM nodes").Scan(&nodes)
	h.DB.Raw().QueryRow("SELECT COUNT(*) FROM logs").Scan(&logs)
	h.DB.Raw().QueryRow("SELECT COUNT(*) FROM traffic").Scan(&traffic)
	JSON(w, map[string]any{
		"engine":  "SQLite (mattn/go-sqlite3)",
		"nodes":   nodes,
		"logs":    logs,
		"traffic": traffic,
		"uptime":  time.Since(boot).Round(time.Second).String(),
	})
}
