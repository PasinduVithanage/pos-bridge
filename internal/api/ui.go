package api

import (
	"crypto/rand"
	"embed"
	"encoding/base64"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const uiSessionCookie = "posbridge_ui_session"
const dashboardProtocolVersion = "7"

//go:embed web/*
var uiContent embed.FS

type uiAccessStore struct {
	mu       sync.Mutex
	tickets  map[string]time.Time
	sessions map[string]time.Time
}

func newUIAccessStore() *uiAccessStore {
	return &uiAccessStore{tickets: make(map[string]time.Time), sessions: make(map[string]time.Time)}
}

func randomToken() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func (u *uiAccessStore) mintTicket() (string, error) {
	value, err := randomToken()
	if err != nil {
		return "", err
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.cleanupLocked(time.Now())
	u.tickets[value] = time.Now().Add(30 * time.Second)
	return value, nil
}

func (u *uiAccessStore) consumeTicket(value string) (string, bool) {
	now := time.Now()
	u.mu.Lock()
	defer u.mu.Unlock()
	u.cleanupLocked(now)
	expires, ok := u.tickets[value]
	if !ok || now.After(expires) {
		return "", false
	}
	delete(u.tickets, value)
	session, err := randomToken()
	if err != nil {
		return "", false
	}
	u.sessions[session] = now.Add(12 * time.Hour)
	return session, true
}

func (u *uiAccessStore) validSession(value string) bool {
	now := time.Now()
	u.mu.Lock()
	defer u.mu.Unlock()
	u.cleanupLocked(now)
	expires, ok := u.sessions[value]
	return ok && now.Before(expires)
}

func (u *uiAccessStore) cleanupLocked(now time.Time) {
	for key, expires := range u.tickets {
		if now.After(expires) {
			delete(u.tickets, key)
		}
	}
	for key, expires := range u.sessions {
		if now.After(expires) {
			delete(u.sessions, key)
		}
	}
}

func (s *Server) adminUITicket(w http.ResponseWriter, _ *http.Request) {
	ticket, err := s.uiAccess.mintTicket()
	if err != nil {
		errOut(w, http.StatusInternalServerError, "dashboard ticket could not be created")
		return
	}
	jsonOut(w, http.StatusCreated, map[string]string{"ticket": ticket, "dashboardProtocol": dashboardProtocolVersion})
}

func (s *Server) uiBootstrap(w http.ResponseWriter, r *http.Request) {
	session, ok := s.uiAccess.consumeTicket(r.URL.Query().Get("ticket"))
	if !ok {
		http.Error(w, "This dashboard link has expired. Open POS Device Bridge again from the tray.", http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: uiSessionCookie, Value: session, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: int((12 * time.Hour).Seconds())})
	http.Redirect(w, r, "/ui/", http.StatusSeeOther)
}

func (s *Server) uiFiles() http.Handler {
	content, err := fs.Sub(uiContent, "web")
	if err != nil {
		panic(err)
	}
	files := http.StripPrefix("/ui/", http.FileServerFS(content))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cookie, err := r.Cookie(uiSessionCookie); err != nil || !s.uiAccess.validSession(cookie.Value) {
			http.Error(w, "Dashboard session expired. Reopen POS Device Bridge from the tray.", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'")
		files.ServeHTTP(w, r)
	})
}

func (s *Server) uiLogo(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(uiSessionCookie); err != nil || !s.uiAccess.validSession(cookie.Value) {
		http.Error(w, "Dashboard session expired.", http.StatusUnauthorized)
		return
	}
	executable, err := os.Executable()
	if err != nil {
		http.Error(w, "Logo unavailable.", http.StatusNotFound)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	http.ServeFile(w, r, filepath.Join(filepath.Dir(executable), "posbridge-logo.png"))
}
