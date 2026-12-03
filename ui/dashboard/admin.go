package dashboard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/terracode/pos-device-bridge/internal/config"
)

type adminDevice struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Type            string `json:"type"`
	Transport       string `json:"transport"`
	Connected       bool   `json:"connected"`
	ExposeToWebsite bool   `json:"exposeToWebsite"`
	Virtual         bool   `json:"virtual"`
	Status          string `json:"status"`
}

type diagnostics struct {
	UptimeSeconds     int64  `json:"uptimeSeconds"`
	MemoryAllocBytes  uint64 `json:"memoryAllocBytes"`
	Goroutines        int    `json:"goroutines"`
	ConnectedDevices  int    `json:"connectedDevices"`
	RegisteredDevices int    `json:"registeredDevices"`
	BrowserSessions   int64  `json:"browserSessions"`
	EventSubscribers  int    `json:"eventSubscribers"`
}

type permissionSnapshot struct {
	Mode            config.PermissionMode `json:"mode"`
	ApprovedOrigins []string              `json:"approvedOrigins"`
	PendingRequests []accessRequest       `json:"pendingRequests"`
}

type accessRequest struct {
	ID     string `json:"id"`
	Origin string `json:"origin"`
}

type activityEvent struct {
	DeviceID  string    `json:"deviceId"`
	EventType string    `json:"eventType"`
	Timestamp time.Time `json:"timestamp"`
}

type adminClient struct {
	base   string
	token  string
	client *http.Client
}

func newAdminClient(cfg config.Config) *adminClient {
	return &adminClient{base: "http://" + cfg.Address, token: cfg.AdminToken, client: &http.Client{Timeout: 2 * time.Second}}
}

func (c *adminClient) request(method, path string, body any, target any) error {
	var data []byte
	var err error
	if body != nil {
		data, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	request, err := http.NewRequest(method, c.base+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	request.Header.Set("X-POSBridge-Admin", c.token)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := c.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		var failure struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(response.Body).Decode(&failure)
		if failure.Error == "" {
			failure.Error = response.Status
		}
		return fmt.Errorf("%s", failure.Error)
	}
	if target != nil {
		return json.NewDecoder(response.Body).Decode(target)
	}
	return nil
}

func (c *adminClient) devices() ([]adminDevice, error) {
	var response struct {
		Devices []adminDevice `json:"devices"`
	}
	err := c.request(http.MethodGet, "/internal/v1/devices", nil, &response)
	return response.Devices, err
}

func (c *adminClient) setVisibility(id string, visible bool) error {
	return c.request(http.MethodPost, "/internal/v1/devices/"+url.PathEscape(id)+"/visibility", map[string]bool{"visible": visible}, nil)
}

func (c *adminClient) diagnostics() (diagnostics, error) {
	var response diagnostics
	err := c.request(http.MethodGet, "/internal/v1/diagnostics", nil, &response)
	return response, err
}

func (c *adminClient) permissions() (permissionSnapshot, error) {
	var response permissionSnapshot
	err := c.request(http.MethodGet, "/internal/v1/permissions", nil, &response)
	return response, err
}

func (c *adminClient) approveAccess(id string) error {
	return c.request(http.MethodPost, "/internal/v1/access/"+url.PathEscape(id)+"/approve", nil, nil)
}

func (c *adminClient) updatePermissions(value permissionSnapshot) error {
	return c.request(http.MethodPut, "/internal/v1/permissions", map[string]any{"mode": value.Mode, "approvedOrigins": value.ApprovedOrigins}, nil)
}

func (c *adminClient) execute(deviceID, capability, action string, payload any) error {
	return c.request(http.MethodPost, "/internal/v1/commands", map[string]any{"deviceId": deviceID, "capability": capability, "action": action, "payload": payload}, nil)
}

func (c *adminClient) activity() ([]activityEvent, error) {
	var response struct {
		Events []activityEvent `json:"events"`
	}
	err := c.request(http.MethodGet, "/internal/v1/activity", nil, &response)
	return response.Events, err
}

func formatActivity(events []activityEvent) string {
	if len(events) == 0 {
		return "No activity yet. Test a virtual device to create an event."
	}
	lines := make([]string, 0, len(events))
	for i := len(events) - 1; i >= 0; i-- {
		current := events[i]
		lines = append(lines, fmt.Sprintf("%s  %s  %s", current.Timestamp.Local().Format("15:04:05"), current.EventType, current.DeviceID))
	}
	return strings.Join(lines, "\r\n")
}

func formatDiagnostics(value diagnostics) string {
	return fmt.Sprintf("Agent uptime: %s\r\nAllocated Go memory: %.2f MB\r\nGoroutines: %d\r\nConnected devices: %d of %d\r\nBrowser sessions: %d\r\nEvent subscribers: %d\r\n\r\nDiagnostics are sampled only when this page is opened.", (time.Duration(value.UptimeSeconds) * time.Second).Round(time.Second), float64(value.MemoryAllocBytes)/(1024*1024), value.Goroutines, value.ConnectedDevices, value.RegisteredDevices, value.BrowserSessions, value.EventSubscribers)
}

func formatPermissions(value permissionSnapshot) string {
	origins := "None"
	if len(value.ApprovedOrigins) > 0 {
		origins = strings.Join(value.ApprovedOrigins, "\r\n")
	}
	pending := "None"
	if len(value.PendingRequests) > 0 {
		lines := make([]string, 0, len(value.PendingRequests))
		for _, request := range value.PendingRequests {
			lines = append(lines, request.Origin)
		}
		pending = strings.Join(lines, "\r\n")
	}
	return fmt.Sprintf("Permission mode: %s\r\n\r\nApproved origins:\r\n%s\r\n\r\nPending one-time requests:\r\n%s\r\n\r\nOnly explicitly approved origins receive sessions. Allow All the Time never means every website.", friendlyMode(value.Mode), origins, pending)
}

func friendlyMode(mode config.PermissionMode) string {
	switch mode {
	case config.AllowAllTime:
		return "Allow all the time"
	case config.Denied:
		return "Denied"
	default:
		return "Ask every time"
	}
}
