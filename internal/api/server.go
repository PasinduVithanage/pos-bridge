package api

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/terracode/pos-device-bridge/internal/auth"
	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/drivers"
	"github.com/terracode/pos-device-bridge/internal/events"
	"github.com/terracode/pos-device-bridge/internal/permissions"
	"github.com/terracode/pos-device-bridge/internal/signing"
	"github.com/terracode/pos-device-bridge/internal/support"
	ws "github.com/terracode/pos-device-bridge/internal/websocket"
	"io"
	"log"
	"net"
	"net/http"
	"runtime"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/terracode/pos-device-bridge/internal/config"
)

type CommandExecutor interface {
	Execute(context.Context, command.DeviceCommand, bool) (command.Result, error)
}

type Server struct {
	http                  *http.Server
	registry              *device.Registry
	router                CommandExecutor
	bus                   *events.Bus
	sessions              *auth.Store
	permissions           *permissions.Checker
	logger                *log.Logger
	started               time.Time
	browserSessions       atomic.Int64
	limiter               *rateLimiter
	adminToken            string
	persistPermissions    func(config.PermissionMode, []string) error
	persistVisibility     func(string, bool) error
	discoverDevices       func()
	getSerialDevices      func() []config.SerialDevice
	setSerialDevices      func([]config.SerialDevice) error
	getHIDDevices         func() []config.HIDDevice
	setHIDDevices         func([]config.HIDDevice) error
	getUSBDevices         func() []config.USBDevice
	setUSBDevices         func([]config.USBDevice) error
	requireSignedCommands bool
	originPublicKeys      map[string]string
	uiAccess              *uiAccessStore
}

func New(address string, registry *device.Registry, router CommandExecutor, bus *events.Bus, sessions *auth.Store, p *permissions.Checker, logger *log.Logger, adminToken string, persistPermissions func(config.PermissionMode, []string) error, persistVisibility func(string, bool) error) *Server {
	s := &Server{registry: registry, router: router, bus: bus, sessions: sessions, permissions: p, logger: logger, started: time.Now(), limiter: newRateLimiter(120, 30, 256), adminToken: adminToken, persistPermissions: persistPermissions, persistVisibility: persistVisibility, uiAccess: newUIAccessStore()}
	m := http.NewServeMux()
	m.HandleFunc("GET /v1/health", s.health)
	m.HandleFunc("GET /v1/info", s.authorized(s.info))
	m.HandleFunc("POST /v1/session", s.session)
	m.HandleFunc("GET /v1/devices", s.authorized(s.devices))
	m.HandleFunc("GET /v1/devices/{id}", s.authorized(s.device))
	m.HandleFunc("POST /v1/devices/discover", s.authorized(s.discover))
	m.HandleFunc("POST /v1/commands", s.authorized(s.commands))
	m.HandleFunc("GET /v1/permissions", s.authorized(s.permissionInfo))
	m.HandleFunc("GET /v1/support", s.authorized(s.supportStatus))
	m.HandleFunc("GET /v1/events", s.events)
	m.HandleFunc("GET /internal/v1/devices", s.adminAuthorized(s.adminDevices))
	m.HandleFunc("POST /internal/v1/devices/discover", s.adminAuthorized(s.adminDiscover))
	m.HandleFunc("GET /internal/v1/drivers", s.adminAuthorized(s.adminDrivers))
	m.HandleFunc("POST /internal/v1/devices/{id}/visibility", s.adminAuthorized(s.adminVisibility))
	m.HandleFunc("GET /internal/v1/diagnostics", s.adminAuthorized(s.adminDiagnostics))
	m.HandleFunc("GET /internal/v1/permissions", s.adminAuthorized(s.adminPermissions))
	m.HandleFunc("PUT /internal/v1/permissions", s.adminAuthorized(s.adminPermissions))
	m.HandleFunc("POST /internal/v1/access/{id}/approve", s.adminAuthorized(s.adminAccessApprove))
	m.HandleFunc("POST /internal/v1/access/{id}/deny", s.adminAuthorized(s.adminAccessDeny))
	m.HandleFunc("POST /internal/v1/commands", s.adminAuthorized(s.adminCommands))
	m.HandleFunc("GET /internal/v1/activity", s.adminAuthorized(s.adminActivity))
	m.HandleFunc("GET /internal/v1/support", s.adminAuthorized(s.supportStatus))
	m.HandleFunc("GET /internal/v1/config/serial", s.adminAuthorized(s.adminSerialDevices))
	m.HandleFunc("PUT /internal/v1/config/serial", s.adminAuthorized(s.adminSerialDevices))
	m.HandleFunc("GET /internal/v1/config/hid", s.adminAuthorized(s.adminHIDDevices))
	m.HandleFunc("PUT /internal/v1/config/hid", s.adminAuthorized(s.adminHIDDevices))
	m.HandleFunc("GET /internal/v1/config/usb", s.adminAuthorized(s.adminUSBDevices))
	m.HandleFunc("PUT /internal/v1/config/usb", s.adminAuthorized(s.adminUSBDevices))
	m.HandleFunc("POST /internal/v1/ui-ticket", s.adminAuthorized(s.adminUITicket))
	m.HandleFunc("GET /ui/bootstrap", s.uiBootstrap)
	m.HandleFunc("GET /ui/logo.png", s.uiLogo)
	m.Handle("GET /ui/", s.uiFiles())
	s.http = &http.Server{Addr: address, Handler: s.rateLimit(s.securityHeaders(http.MaxBytesHandler(m, 24<<20))), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 90 * time.Second, IdleTimeout: 60 * time.Second}
	return s
}
func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		origin := s.origin(r)
		if origin != "" && s.permissions.Allowed(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-POSBridge-Timestamp, X-POSBridge-Signature")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		} else if r.Method == http.MethodOptions {
			errOut(w, http.StatusForbidden, "origin is not approved")
			return
		}
		next.ServeHTTP(w, r)
	})
}
func (s *Server) ListenAndServe() error {
	ln, err := net.Listen("tcp", s.http.Addr)
	if err != nil {
		return err
	}
	return s.http.Serve(ln)
}
func (s *Server) Handler() http.Handler              { return s.http.Handler }
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }
func jsonOut(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func errOut(w http.ResponseWriter, status int, msg string) {
	jsonOut(w, status, map[string]string{"error": msg})
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	jsonOut(w, 200, map[string]string{"app": "POS Device Bridge", "status": "ready", "apiVersion": "1"})
}
func (s *Server) origin(r *http.Request) string {
	return strings.TrimRight(r.Header.Get("Origin"), "/")
}
func (s *Server) session(w http.ResponseWriter, r *http.Request) {
	origin := s.origin(r)
	if !s.permissions.Allowed(origin) {
		errOut(w, 403, "origin is not approved")
		return
	}
	if !s.permissions.SessionAllowed(origin) {
		if request, ok := s.permissions.Request(origin); ok {
			jsonOut(w, http.StatusForbidden, map[string]any{"error": "approval required", "requestId": request.ID, "expiresAt": request.ExpiresAt})
			return
		}
		errOut(w, http.StatusForbidden, "origin is not approved")
		return
	}
	v, err := s.sessions.Create(origin)
	if err != nil {
		errOut(w, 500, "session creation failed")
		return
	}
	jsonOut(w, 201, map[string]any{"token": v.Token, "expiresAt": v.ExpiresAt})
}
func token(r *http.Request) string {
	v := r.Header.Get("Authorization")
	if strings.HasPrefix(v, "Bearer ") {
		return strings.TrimPrefix(v, "Bearer ")
	}
	return r.URL.Query().Get("token")
}
func (s *Server) authorized(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.sessions.Validate(token(r), s.origin(r)) {
			errOut(w, 401, "valid session required")
			return
		}
		next(w, r)
	}
}
func (s *Server) adminAuthorized(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		provided := r.Header.Get("X-POSBridge-Admin")
		headerValid := len(s.adminToken) >= 32 && len(provided) == len(s.adminToken) && subtle.ConstantTimeCompare([]byte(provided), []byte(s.adminToken)) == 1
		cookie, _ := r.Cookie(uiSessionCookie)
		cookieValid := cookie != nil && s.uiAccess.validSession(cookie.Value)
		if !headerValid && !cookieValid {
			errOut(w, http.StatusUnauthorized, "local administrator token required")
			return
		}
		next(w, r)
	}
}
func (s *Server) info(w http.ResponseWriter, r *http.Request) {
	jsonOut(w, 200, map[string]any{"app": "POS Device Bridge", "apiVersion": "1", "uptimeSeconds": int64(time.Since(s.started).Seconds())})
}
func (s *Server) devices(w http.ResponseWriter, r *http.Request) {
	jsonOut(w, 200, map[string]any{"devices": s.registry.List(true)})
}
func (s *Server) device(w http.ResponseWriter, r *http.Request) {
	d, ok := s.registry.Get(r.PathValue("id"))
	if !ok || !d.ExposeToWebsite {
		errOut(w, 404, "device not found")
		return
	}
	jsonOut(w, 200, d)
}
func (s *Server) discover(w http.ResponseWriter, r *http.Request) {
	s.bus.Publish(events.DeviceEvent{ID: fmt.Sprintf("evt-%d", time.Now().UnixNano()), EventType: "device.discovery_requested", Timestamp: time.Now().UTC()})
	jsonOut(w, 202, map[string]string{"status": "scheduled"})
}
func (s *Server) commands(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		errOut(w, http.StatusBadRequest, "command body could not be read")
		return
	}
	if s.requireSignedCommands {
		key := s.originPublicKeys[s.origin(r)]
		if key == "" {
			errOut(w, http.StatusForbidden, "no command signing key is configured for this origin")
			return
		}
		if err = signing.Verify(key, r.Header.Get("X-POSBridge-Timestamp"), r.Method, r.URL.Path, r.Header.Get("X-POSBridge-Signature"), body, time.Now()); err != nil {
			errOut(w, http.StatusUnauthorized, err.Error())
			return
		}
	}
	var c command.DeviceCommand
	if err = json.NewDecoder(bytes.NewReader(body)).Decode(&c); err != nil {
		errOut(w, 400, "invalid command")
		return
	}
	if c.ID == "" {
		c.ID = fmt.Sprintf("cmd-%d", time.Now().UnixNano())
	}
	res, err := s.router.Execute(r.Context(), c, true)
	if err != nil {
		errOut(w, 400, err.Error())
		return
	}
	jsonOut(w, 202, res)
}
func (s *Server) permissionInfo(w http.ResponseWriter, r *http.Request) {
	jsonOut(w, 200, map[string]any{"mode": s.permissions.Mode()})
}
func (s *Server) supportStatus(w http.ResponseWriter, _ *http.Request) {
	jsonOut(w, http.StatusOK, map[string]any{"capabilities": support.Matrix(), "summary": support.Summary(), "comparisonTarget": "QZ Tray 2.3.0", "verifiedAt": "2026-11-22"})
}
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	if !s.sessions.Validate(token(r), s.origin(r)) {
		errOut(w, 401, "valid session required")
		return
	}
	c, err := ws.Upgrade(w, r)
	if err != nil {
		return
	}
	defer c.Close()
	s.browserSessions.Add(1)
	defer s.browserSessions.Add(-1)
	sub := s.bus.Subscribe(128)
	defer s.bus.Unsubscribe(sub.ID)
	done := make(chan error, 1)
	go func() { done <- c.WaitForClose() }()
	ready, _ := json.Marshal(events.DeviceEvent{ID: fmt.Sprintf("evt-%d", time.Now().UnixNano()), EventType: "bridge.ready", Timestamp: time.Now().UTC()})
	if err = c.WriteJSON(ready); err != nil {
		return
	}
	for {
		select {
		case e := <-sub.Queue.C():
			b, _ := json.Marshal(e)
			if err = c.WriteJSON(b); err != nil {
				return
			}
		case <-done:
			return
		case <-r.Context().Done():
			return
		}
	}
}
func (s *Server) BrowserSessions() int64 { return s.browserSessions.Load() }

func (s *Server) SetDeviceDiscovery(discover func()) { s.discoverDevices = discover }

func (s *Server) SetSerialConfiguration(get func() []config.SerialDevice, set func([]config.SerialDevice) error) {
	s.getSerialDevices, s.setSerialDevices = get, set
}

func (s *Server) SetHIDConfiguration(get func() []config.HIDDevice, set func([]config.HIDDevice) error) {
	s.getHIDDevices, s.setHIDDevices = get, set
}

func (s *Server) SetUSBConfiguration(get func() []config.USBDevice, set func([]config.USBDevice) error) {
	s.getUSBDevices, s.setUSBDevices = get, set
}

func (s *Server) SetCommandSigning(required bool, keys map[string]string) {
	s.requireSignedCommands = required
	s.originPublicKeys = make(map[string]string, len(keys))
	for origin, key := range keys {
		s.originPublicKeys[strings.TrimRight(origin, "/")] = key
	}
}

func (s *Server) SetPermissionMode(mode config.PermissionMode) error {
	_, origins := s.permissions.Snapshot()
	if s.persistPermissions != nil {
		if err := s.persistPermissions(mode, origins); err != nil {
			return err
		}
	}
	s.permissions.Update(mode, origins)
	return nil
}

func (s *Server) adminDevices(w http.ResponseWriter, r *http.Request) {
	jsonOut(w, http.StatusOK, map[string]any{"devices": s.registry.List(false)})
}

func (s *Server) adminDiscover(w http.ResponseWriter, r *http.Request) {
	if s.discoverDevices == nil {
		errOut(w, http.StatusServiceUnavailable, "device discovery is unavailable")
		return
	}
	s.bus.Publish(events.DeviceEvent{ID: fmt.Sprintf("evt-%d", time.Now().UnixNano()), EventType: "device.discovery_requested", Timestamp: time.Now().UTC()})
	s.discoverDevices()
	jsonOut(w, http.StatusOK, map[string]any{"status": "complete", "devices": s.registry.List(false)})
}

func (s *Server) adminDrivers(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	values, err := drivers.Scan(ctx)
	if err != nil {
		errOut(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOut(w, http.StatusOK, map[string]any{"drivers": values})
}

func (s *Server) adminSerialDevices(w http.ResponseWriter, r *http.Request) {
	if s.getSerialDevices == nil || s.setSerialDevices == nil {
		errOut(w, http.StatusServiceUnavailable, "serial configuration is unavailable")
		return
	}
	if r.Method == http.MethodGet {
		jsonOut(w, http.StatusOK, map[string]any{"devices": s.getSerialDevices()})
		return
	}
	var request struct {
		Devices []config.SerialDevice `json:"devices"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		errOut(w, http.StatusBadRequest, "invalid serial configuration")
		return
	}
	if len(request.Devices) > 64 {
		errOut(w, http.StatusBadRequest, "no more than 64 serial devices may be configured")
		return
	}
	if err := s.setSerialDevices(request.Devices); err != nil {
		errOut(w, http.StatusBadRequest, err.Error())
		return
	}
	jsonOut(w, http.StatusOK, map[string]any{"devices": s.getSerialDevices()})
}

func (s *Server) adminHIDDevices(w http.ResponseWriter, r *http.Request) {
	if s.getHIDDevices == nil || s.setHIDDevices == nil {
		errOut(w, http.StatusServiceUnavailable, "HID configuration is unavailable")
		return
	}
	if r.Method == http.MethodGet {
		jsonOut(w, http.StatusOK, map[string]any{"devices": s.getHIDDevices()})
		return
	}
	var request struct {
		Devices []config.HIDDevice `json:"devices"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		errOut(w, http.StatusBadRequest, "invalid HID configuration")
		return
	}
	if len(request.Devices) > 64 {
		errOut(w, http.StatusBadRequest, "no more than 64 HID devices may be configured")
		return
	}
	if err := s.setHIDDevices(request.Devices); err != nil {
		errOut(w, http.StatusBadRequest, err.Error())
		return
	}
	jsonOut(w, http.StatusOK, map[string]any{"devices": s.getHIDDevices()})
}

func (s *Server) adminUSBDevices(w http.ResponseWriter, r *http.Request) {
	if s.getUSBDevices == nil || s.setUSBDevices == nil {
		errOut(w, http.StatusServiceUnavailable, "USB configuration is unavailable")
		return
	}
	if r.Method == http.MethodGet {
		jsonOut(w, http.StatusOK, map[string]any{"devices": s.getUSBDevices()})
		return
	}
	var request struct {
		Devices []config.USBDevice `json:"devices"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		errOut(w, http.StatusBadRequest, "invalid USB configuration")
		return
	}
	if len(request.Devices) > 64 {
		errOut(w, http.StatusBadRequest, "no more than 64 USB devices may be configured")
		return
	}
	if err := s.setUSBDevices(request.Devices); err != nil {
		errOut(w, http.StatusBadRequest, err.Error())
		return
	}
	jsonOut(w, http.StatusOK, map[string]any{"devices": s.getUSBDevices()})
}

func (s *Server) adminVisibility(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Visible bool `json:"visible"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		errOut(w, http.StatusBadRequest, "invalid visibility request")
		return
	}
	id := r.PathValue("id")
	if _, ok := s.registry.Get(id); !ok {
		errOut(w, http.StatusNotFound, "device not found")
		return
	}
	if s.persistVisibility != nil {
		if err := s.persistVisibility(id, request.Visible); err != nil {
			errOut(w, http.StatusInternalServerError, "visibility setting could not be saved")
			return
		}
	}
	_ = s.registry.SetVisibility(id, request.Visible)
	jsonOut(w, http.StatusOK, map[string]any{"id": id, "exposeToWebsite": request.Visible})
}

func (s *Server) adminDiagnostics(w http.ResponseWriter, r *http.Request) {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	all := s.registry.List(false)
	connected := 0
	for _, current := range all {
		if current.Connected {
			connected++
		}
	}
	jsonOut(w, http.StatusOK, map[string]any{"uptimeSeconds": int64(time.Since(s.started).Seconds()), "memoryAllocBytes": memory.Alloc, "goroutines": runtime.NumGoroutine(), "connectedDevices": connected, "registeredDevices": len(all), "browserSessions": s.browserSessions.Load(), "eventSubscribers": s.bus.Subscribers()})
}

func (s *Server) adminPermissions(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		mode, origins := s.permissions.Snapshot()
		sort.Strings(origins)
		jsonOut(w, http.StatusOK, map[string]any{"mode": mode, "approvedOrigins": origins, "pendingRequests": s.permissions.Pending()})
		return
	}
	var request struct {
		Mode            config.PermissionMode `json:"mode"`
		ApprovedOrigins []string              `json:"approvedOrigins"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		errOut(w, http.StatusBadRequest, "invalid permission request")
		return
	}
	if request.Mode != config.AllowAllTime && request.Mode != config.AskEveryTime && request.Mode != config.Denied {
		errOut(w, http.StatusBadRequest, "invalid permission mode")
		return
	}
	if s.persistPermissions != nil {
		if err := s.persistPermissions(request.Mode, request.ApprovedOrigins); err != nil {
			errOut(w, http.StatusInternalServerError, "permission settings could not be saved")
			return
		}
	}
	s.permissions.Update(request.Mode, request.ApprovedOrigins)
	jsonOut(w, http.StatusOK, map[string]any{"mode": request.Mode, "approvedOrigins": request.ApprovedOrigins})
}

func (s *Server) adminAccessApprove(w http.ResponseWriter, r *http.Request) {
	if !s.permissions.Approve(r.PathValue("id")) {
		errOut(w, http.StatusNotFound, "access request not found or expired")
		return
	}
	jsonOut(w, http.StatusOK, map[string]string{"status": "approved_once"})
}

func (s *Server) adminAccessDeny(w http.ResponseWriter, r *http.Request) {
	if !s.permissions.Deny(r.PathValue("id")) {
		errOut(w, http.StatusNotFound, "access request not found or expired")
		return
	}
	jsonOut(w, http.StatusOK, map[string]string{"status": "denied"})
}

func (s *Server) adminCommands(w http.ResponseWriter, r *http.Request) {
	var c command.DeviceCommand
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		errOut(w, http.StatusBadRequest, "invalid command")
		return
	}
	if c.ID == "" {
		c.ID = fmt.Sprintf("admin-cmd-%d", time.Now().UnixNano())
	}
	result, err := s.router.Execute(r.Context(), c, false)
	if err != nil {
		errOut(w, http.StatusBadRequest, err.Error())
		return
	}
	jsonOut(w, http.StatusAccepted, result)
}

func (s *Server) adminActivity(w http.ResponseWriter, r *http.Request) {
	jsonOut(w, http.StatusOK, map[string]any{"events": s.bus.History(200)})
}

var _ = errors.New
