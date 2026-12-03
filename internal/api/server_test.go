package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/terracode/pos-device-bridge/internal/auth"
	"github.com/terracode/pos-device-bridge/internal/command"
	"github.com/terracode/pos-device-bridge/internal/config"
	"github.com/terracode/pos-device-bridge/internal/device"
	"github.com/terracode/pos-device-bridge/internal/events"
	"github.com/terracode/pos-device-bridge/internal/permissions"
)

type testExecutor struct{}

func (testExecutor) Execute(context.Context, command.DeviceCommand, bool) (command.Result, error) {
	return command.Result{Status: "accepted"}, nil
}

func TestHealthAndWebSocketReady(t *testing.T) {
	registry := device.NewRegistry()
	bus := events.NewBus()
	sessions := auth.NewStore(time.Minute, 4)
	origin := "http://localhost"
	checker := permissions.New(config.AskEveryTime, []string{origin})
	s := New("127.0.0.1:0", registry, testExecutor{}, bus, sessions, checker, log.New(io.Discard, "", 0), "test-admin-token-012345678901234567890", nil, nil)
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	resp, err := ts.Client().Get(ts.URL + "/v1/health")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("health=%d", resp.StatusCode)
	}
	resp.Body.Close()
	session, err := sessions.Create(origin)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(ts.URL)
	conn, err := net.Dial("tcp", u.Host)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef"))
	request := fmt.Sprintf("GET /v1/events?token=%s HTTP/1.1\r\nHost: %s\r\nOrigin: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: %s\r\n\r\n", session.Token, u.Host, origin, key)
	if _, err = io.WriteString(conn, request); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(conn)
	status, err := reader.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(status, "101") {
		t.Fatalf("upgrade status=%q", status)
	}
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if line == "\r\n" {
			break
		}
	}
	header := make([]byte, 2)
	if _, err = io.ReadFull(reader, header); err != nil {
		t.Fatal(err)
	}
	if header[0]&0x0f != 1 {
		t.Fatalf("opcode=%d", header[0]&0x0f)
	}
	n := int(header[1] & 0x7f)
	payload := make([]byte, n)
	if _, err = io.ReadFull(reader, payload); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), "bridge.ready") {
		t.Fatalf("payload=%s", payload)
	}
}

func TestAdminVisibilityRequiresToken(t *testing.T) {
	registry := device.NewRegistry()
	registry.Upsert(device.Device{ID: "hidden", Name: "Hidden", ExposeToWebsite: false})
	bus := events.NewBus()
	sessions := auth.NewStore(time.Minute, 4)
	checker := permissions.New(config.AskEveryTime, []string{"http://localhost"})
	adminToken := "test-admin-token-012345678901234567890"
	s := New("127.0.0.1:0", registry, testExecutor{}, bus, sessions, checker, log.New(io.Discard, "", 0), adminToken, nil, nil)
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	response, err := ts.Client().Get(ts.URL + "/internal/v1/devices")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 401 {
		t.Fatalf("unauthorized status=%d", response.StatusCode)
	}
	request, err := http.NewRequest(http.MethodPost, ts.URL+"/internal/v1/devices/hidden/visibility", bytes.NewBufferString(`{"visible":true}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-POSBridge-Admin", adminToken)
	request.Header.Set("Content-Type", "application/json")
	response, err = ts.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatalf("authorized status=%d", response.StatusCode)
	}
	updated, _ := registry.Get("hidden")
	if !updated.ExposeToWebsite {
		t.Fatal("visibility was not updated")
	}
}

func TestDashboardTicketCreatesAuthenticatedSession(t *testing.T) {
	registry := device.NewRegistry()
	bus := events.NewBus()
	sessions := auth.NewStore(time.Minute, 4)
	checker := permissions.New(config.AskEveryTime, []string{"http://localhost"})
	adminToken := "test-admin-token-012345678901234567890"
	s := New("127.0.0.1:0", registry, testExecutor{}, bus, sessions, checker, log.New(io.Discard, "", 0), adminToken, nil, nil)
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	request, err := http.NewRequest(http.MethodPost, ts.URL+"/internal/v1/ui-ticket", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-POSBridge-Admin", adminToken)
	response, err := ts.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	var ticket struct {
		Ticket            string `json:"ticket"`
		DashboardProtocol string `json:"dashboardProtocol"`
	}
	if err = json.NewDecoder(response.Body).Decode(&ticket); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusCreated || ticket.Ticket == "" || ticket.DashboardProtocol != dashboardProtocolVersion {
		t.Fatalf("ticket status=%d value=%q protocol=%q", response.StatusCode, ticket.Ticket, ticket.DashboardProtocol)
	}

	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err = client.Get(ts.URL + "/ui/bootstrap?ticket=" + url.QueryEscape(ticket.Ticket))
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusSeeOther || len(response.Cookies()) != 1 {
		t.Fatalf("bootstrap status=%d cookies=%d", response.StatusCode, len(response.Cookies()))
	}
	cookie := response.Cookies()[0]

	request, _ = http.NewRequest(http.MethodGet, ts.URL+"/ui/", nil)
	request.AddCookie(cookie)
	response, err = ts.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != http.StatusOK || !bytes.Contains(page, []byte("POS Device Bridge")) {
		t.Fatalf("dashboard status=%d", response.StatusCode)
	}

	request, _ = http.NewRequest(http.MethodGet, ts.URL+"/internal/v1/devices", nil)
	request.AddCookie(cookie)
	response, err = ts.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("cookie admin status=%d", response.StatusCode)
	}
}

func TestAdminDeviceDiscoveryRunsConfiguredFinder(t *testing.T) {
	registry := device.NewRegistry()
	bus := events.NewBus()
	sessions := auth.NewStore(time.Minute, 4)
	checker := permissions.New(config.AskEveryTime, []string{"http://localhost"})
	adminToken := "test-admin-token-012345678901234567890"
	s := New("127.0.0.1:0", registry, testExecutor{}, bus, sessions, checker, log.New(io.Discard, "", 0), adminToken, nil, nil)
	s.SetDeviceDiscovery(func() {
		registry.Upsert(device.Device{ID: "found-printer", Name: "Found Printer", Type: device.TypePrinter, Connected: true})
	})
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	request, err := http.NewRequest(http.MethodPost, ts.URL+"/internal/v1/devices/discover", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-POSBridge-Admin", adminToken)
	response, err := ts.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("discovery status=%d", response.StatusCode)
	}
	if _, ok := registry.Get("found-printer"); !ok {
		t.Fatal("configured device finder was not run")
	}
}
