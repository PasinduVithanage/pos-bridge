package auth

import (
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"
)

type Session struct {
	Token     string
	Origin    string
	ExpiresAt time.Time
}
type Store struct {
	mu       sync.RWMutex
	ttl      time.Duration
	max      int
	sessions map[string]Session
}

func NewStore(ttl time.Duration, max int) *Store {
	return &Store{ttl: ttl, max: max, sessions: make(map[string]Session)}
}
func (s *Store) Create(origin string) (Session, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return Session{}, err
	}
	now := time.Now()
	v := Session{base64.RawURLEncoding.EncodeToString(b), origin, now.Add(s.ttl)}
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, x := range s.sessions {
		if now.After(x.ExpiresAt) {
			delete(s.sessions, k)
		}
	}
	if len(s.sessions) >= s.max {
		var oldest string
		var t time.Time
		for k, x := range s.sessions {
			if oldest == "" || x.ExpiresAt.Before(t) {
				oldest = k
				t = x.ExpiresAt
			}
		}
		delete(s.sessions, oldest)
	}
	s.sessions[v.Token] = v
	return v, nil
}
func (s *Store) Validate(token, origin string) bool {
	s.mu.RLock()
	v, ok := s.sessions[token]
	s.mu.RUnlock()
	return ok && v.Origin == origin && time.Now().Before(v.ExpiresAt)
}
func (s *Store) Count() int { s.mu.RLock(); defer s.mu.RUnlock(); return len(s.sessions) }
