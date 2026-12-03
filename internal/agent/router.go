package agent

import (
	"context"
	"errors"
	"github.com/terracode/pos-device-bridge/internal/adapters"
	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/device"
	"sync"
	"time"
)

type Router struct {
	mu       sync.RWMutex
	adapters map[string]adapters.Adapter
	registry *device.Registry
}

func NewRouter(reg *device.Registry) *Router {
	return &Router{adapters: make(map[string]adapters.Adapter), registry: reg}
}
func (r *Router) Register(a adapters.Adapter) {
	r.mu.Lock()
	defer r.mu.Unlock()
	d := a.Device()
	if previous, ok := r.adapters[d.ID]; ok {
		_ = previous.Close()
	}
	r.adapters[d.ID] = a
	r.registry.Upsert(d)
}
func (r *Router) Get(id string) (adapters.Adapter, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.adapters[id]
	return a, ok
}
func (r *Router) Unregister(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if current, ok := r.adapters[id]; ok {
		_ = current.Close()
		delete(r.adapters, id)
	}
}
func (r *Router) Remove(id string) {
	r.Unregister(id)
	r.registry.Remove(id)
}
func (r *Router) Execute(parent context.Context, c command.DeviceCommand, browser bool) (command.Result, error) {
	r.mu.RLock()
	a, ok := r.adapters[c.DeviceID]
	r.mu.RUnlock()
	if !ok {
		return command.Result{}, errors.New("device not found")
	}
	d, exists := r.registry.Get(c.DeviceID)
	if !exists {
		return command.Result{}, errors.New("device not found")
	}
	if browser && !d.ExposeToWebsite {
		return command.Result{}, errors.New("device is not exposed to websites")
	}
	if !d.HasCapability(c.Capability) {
		return command.Result{}, errors.New("capability not supported")
	}
	timeout := c.Timeout
	if timeout <= 0 || timeout > 90*time.Second {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	return a.Execute(ctx, c)
}
func (r *Router) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, a := range r.adapters {
		_ = a.Close()
	}
}
