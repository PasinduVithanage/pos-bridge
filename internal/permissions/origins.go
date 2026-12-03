package permissions

import (
	"crypto/rand"
	"encoding/base64"
	"github.com/terracode/pos-device-bridge/internal/config"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

type AccessRequest struct {
	ID        string    `json:"id"`
	Origin    string    `json:"origin"`
	CreatedAt time.Time `json:"createdAt"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type Checker struct {
	mu       sync.RWMutex
	mode     config.PermissionMode
	approved map[string]struct{}
	pending  map[string]AccessRequest
	grants   map[string]int
}

func New(mode config.PermissionMode, origins []string) *Checker {
	m := make(map[string]struct{}, len(origins))
	for _, o := range origins {
		m[strings.TrimRight(o, "/")] = struct{}{}
	}
	return &Checker{mode: mode, approved: m, pending: make(map[string]AccessRequest), grants: make(map[string]int)}
}
func (c *Checker) Allowed(origin string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.mode == config.Denied {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return false
	}
	_, ok := c.approved[strings.TrimRight(origin, "/")]
	if ok {
		return true
	}
	return false
}

func (c *Checker) SessionAllowed(origin string) bool {
	origin = strings.TrimRight(origin, "/")
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.mode == config.Denied {
		return false
	}
	if _, ok := c.approved[origin]; !ok {
		return false
	}
	if c.mode == config.AllowAllTime {
		return true
	}
	if c.grants[origin] > 0 {
		c.grants[origin]--
		return true
	}
	return false
}

func (c *Checker) Request(origin string) (AccessRequest, bool) {
	origin = strings.TrimRight(origin, "/")
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.mode != config.AskEveryTime {
		return AccessRequest{}, false
	}
	if _, ok := c.approved[origin]; !ok {
		return AccessRequest{}, false
	}
	now := time.Now().UTC()
	for id, request := range c.pending {
		if now.After(request.ExpiresAt) {
			delete(c.pending, id)
			continue
		}
		if request.Origin == origin {
			return request, true
		}
	}
	if len(c.pending) >= 64 {
		var oldestID string
		var oldest time.Time
		for id, request := range c.pending {
			if oldestID == "" || request.CreatedAt.Before(oldest) {
				oldestID, oldest = id, request.CreatedAt
			}
		}
		delete(c.pending, oldestID)
	}
	b := make([]byte, 18)
	if _, err := rand.Read(b); err != nil {
		return AccessRequest{}, false
	}
	request := AccessRequest{ID: base64.RawURLEncoding.EncodeToString(b), Origin: origin, CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
	c.pending[request.ID] = request
	return request, true
}

func (c *Checker) Pending() []AccessRequest {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now().UTC()
	out := make([]AccessRequest, 0, len(c.pending))
	for id, request := range c.pending {
		if now.After(request.ExpiresAt) {
			delete(c.pending, id)
			continue
		}
		out = append(out, request)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}

func (c *Checker) Approve(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	request, ok := c.pending[id]
	if !ok || time.Now().After(request.ExpiresAt) {
		delete(c.pending, id)
		return false
	}
	delete(c.pending, id)
	c.grants[request.Origin]++
	return true
}

func (c *Checker) Deny(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.pending[id]; !ok {
		return false
	}
	delete(c.pending, id)
	return true
}
func (c *Checker) Mode() config.PermissionMode {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.mode
}
func (c *Checker) Snapshot() (config.PermissionMode, []string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	origins := make([]string, 0, len(c.approved))
	for origin := range c.approved {
		origins = append(origins, origin)
	}
	return c.mode, origins
}
func (c *Checker) Update(mode config.PermissionMode, origins []string) {
	approved := make(map[string]struct{}, len(origins))
	for _, origin := range origins {
		approved[strings.TrimRight(origin, "/")] = struct{}{}
	}
	c.mu.Lock()
	c.mode, c.approved = mode, approved
	c.pending = make(map[string]AccessRequest)
	c.grants = make(map[string]int)
	c.mu.Unlock()
}
