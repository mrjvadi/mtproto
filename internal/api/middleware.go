package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"mtproto-panel/internal/auth"
)

func CORS(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type,X-Session,X-Panel-Token,X-Node-Token")
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		h(w, r)
	}
}

func SessionAuth(sess *auth.Sessions, h http.HandlerFunc) http.HandlerFunc {
	return CORS(func(w http.ResponseWriter, r *http.Request) {
		if !sess.Valid(auth.FromRequest(r)) {
			Err(w, "unauthorized", 401)
			return
		}
		h(w, r)
	})
}

// NodeAuth allows master token OR per-node token (per-node verified in handler).
func NodeAuth(masterToken string, h http.HandlerFunc) http.HandlerFunc {
	return CORS(func(w http.ResponseWriter, r *http.Request) {
		hasMaster := r.Header.Get("X-Panel-Token") == masterToken
		hasNode   := r.Header.Get("X-Node-Token") != ""
		if !hasMaster && !hasNode {
			Err(w, "unauthorized", 401)
			return
		}
		h(w, r)
	})
}

func JSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
}

func Err(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	fmt.Fprintf(w, `{"error":%q}`, msg)
}

func Decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		Err(w, "invalid JSON: "+err.Error(), 400)
		return false
	}
	return true
}
