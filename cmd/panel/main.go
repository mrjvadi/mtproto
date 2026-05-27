package main

import (
	"log"
	"net/http"
	"strings"

	"mtproto-panel/internal/api"
	"mtproto-panel/internal/auth"
	"mtproto-panel/internal/config"
	"mtproto-panel/internal/db"
)

func main() {
	cfg := config.Load()
	log.Printf("[panel] addr=%s db=%s user=%s", cfg.ListenAddr, cfg.DBPath, cfg.PanelUser)

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatal("[db] ", err)
	}
	go database.SimulateLive(nil)

	sessions := auth.New()
	h := api.New(database, sessions, cfg)
	mux := http.NewServeMux()

	// Static assets & scripts (served from filesystem)
	mux.Handle("/static/",  http.StripPrefix("/static/",  http.FileServer(http.Dir("./static"))))
	mux.Handle("/scripts/", http.StripPrefix("/scripts/", http.FileServer(http.Dir("./scripts"))))

	// HTML pages — served from embedded Go strings (no external files needed)
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(api.LoginPage))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(api.IndexPage))
	})

	// ── Public API ───────────────────────────────────────────
	mux.HandleFunc("/api/auth/login",  api.CORS(h.Login))
	mux.HandleFunc("/api/auth/logout", api.CORS(h.Logout))
	mux.HandleFunc("/api/heartbeat",   api.NodeAuth(cfg.MasterToken, h.Heartbeat))

	// ── Session-protected API ─────────────────────────────────
	protect := func(path string, handler http.HandlerFunc) {
		mux.HandleFunc(path, api.SessionAuth(sessions, handler))
	}

	protect("/api/nodes",  h.Nodes)
	protect("/api/nodes/", func(w http.ResponseWriter, r *http.Request) {
		// /api/nodes/{id}          DELETE
		// /api/nodes/{id}/token    POST
		h.NodeByID(w, r)
	})

	protect("/api/stats",           h.Stats)
	protect("/api/traffic",         h.Traffic)
	protect("/api/logs",            h.Logs)
	protect("/api/haproxy/config",  h.HAProxy)
	protect("/api/terminal/exec",   h.TermExec)
	protect("/api/terminal/stream", h.TermStream)
	protect("/api/preset-commands", h.Presets)
	protect("/api/core/setup",      h.CoreSetup)
	protect("/api/lb/setup",        h.LBSetup)
	protect("/api/db/info",         h.DBInfo)

	log.Printf("[panel] listening on %s", cfg.ListenAddr)
	if err := http.ListenAndServe(cfg.ListenAddr, withLogger(mux)); err != nil {
		log.Fatal(err)
	}
}

// withLogger logs every request method+path.
func withLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/static") {
			log.Printf("%s %s", r.Method, r.URL.Path)
		}
		next.ServeHTTP(w, r)
	})
}
