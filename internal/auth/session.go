package auth

import (
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

// Sessions manages in-memory login sessions.
type Sessions struct {
	mu   sync.RWMutex
	data map[string]int64
}

func New() *Sessions { return &Sessions{data: make(map[string]int64)} }

func (s *Sessions) Create() string {
	tok := fmt.Sprintf("%x%x", rand.Int63(), rand.Int63())
	s.mu.Lock()
	s.data[tok] = time.Now().Add(12 * time.Hour).Unix()
	s.mu.Unlock()
	return tok
}

func (s *Sessions) Valid(tok string) bool {
	s.mu.RLock()
	exp, ok := s.data[tok]
	s.mu.RUnlock()
	return ok && time.Now().Unix() < exp
}

func (s *Sessions) Delete(tok string) {
	s.mu.Lock()
	delete(s.data, tok)
	s.mu.Unlock()
}

func FromRequest(r *http.Request) string {
	if tok := r.Header.Get("X-Session"); tok != "" {
		return tok
	}
	if c, err := r.Cookie("session"); err == nil {
		return c.Value
	}
	return ""
}

func SetCookie(w http.ResponseWriter, val string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: "session", Value: val, Path: "/",
		MaxAge: maxAge, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}
