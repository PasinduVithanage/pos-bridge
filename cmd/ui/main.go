//go:build windows

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"github.com/terracode/pos-device-bridge/internal/config"
)

var errStaleAgent = errors.New("outdated dashboard service")

const dashboardProtocolVersion = "7"

func main() {
	path, err := config.Path()
	if err != nil {
		fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		fatal(err)
	}
	if err = config.EnsureAdminToken(&cfg); err != nil {
		fatal(err)
	}
	if err = config.Save(path, cfg); err != nil {
		fatal(err)
	}

	// The dashboard is a short-lived launcher. The agent owns the tray and local
	// API; the dashboard runs in an Edge app window and can be reopened safely.
	if !agentReady(cfg.Address) {
		if err = launchAgent(); err != nil {
			fatal(err)
		}
		if !waitForAgent(cfg.Address, 3*time.Second) {
			fatal(fmt.Errorf("local device service did not start"))
		}
	}
	ticket, err := requestUITicket(cfg)
	if errors.Is(err, errStaleAgent) {
		if err = restartAgent(cfg.Address); err != nil {
			fatal(err)
		}
		ticket, err = requestUITicket(cfg)
	}
	if err != nil {
		fatal(err)
	}
	address := "http://" + cfg.Address + "/ui/bootstrap?ticket=" + ticket
	if err = openDashboard(address); err != nil {
		fatal(err)
	}
}

func restartAgent(address string) error {
	// A healthy service without the ticket endpoint is an older installed
	// version. Stop that product process and replace it with the agent shipped
	// beside this launcher so the UI and API always use matching versions.
	command := exec.Command("taskkill.exe", "/IM", "posbridge-agent.exe", "/F")
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	_ = command.Run() // taskkill also returns an error when no matching process exists.

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if !agentReady(address) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if agentReady(address) {
		return fmt.Errorf("outdated POS Bridge background service could not be stopped")
	}
	if err := launchAgent(); err != nil {
		return err
	}
	if !waitForAgent(address, 4*time.Second) {
		return fmt.Errorf("updated POS Bridge background service did not start")
	}
	return nil
}

func launchAgent() error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	agentPath := filepath.Join(filepath.Dir(executable), "posbridge-agent.exe")
	if _, err = os.Stat(agentPath); err != nil {
		return fmt.Errorf("background service not found beside the dashboard: %w", err)
	}
	command := exec.Command(agentPath)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if err = command.Start(); err != nil {
		return fmt.Errorf("start background service: %w", err)
	}
	return command.Process.Release()
}

func requestUITicket(cfg config.Config) (string, error) {
	request, err := http.NewRequest(http.MethodPost, "http://"+cfg.Address+"/internal/v1/ui-ticket", bytes.NewReader(nil))
	if err != nil {
		return "", err
	}
	request.Header.Set("X-POSBridge-Admin", cfg.AdminToken)
	client := &http.Client{Timeout: 2 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("connect to dashboard service: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		if response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusUnauthorized {
			return "", fmt.Errorf("%w: %s", errStaleAgent, response.Status)
		}
		return "", fmt.Errorf("dashboard service returned %s", response.Status)
	}
	var result struct {
		Ticket            string `json:"ticket"`
		DashboardProtocol string `json:"dashboardProtocol"`
	}
	if err = json.NewDecoder(response.Body).Decode(&result); err != nil || result.Ticket == "" {
		return "", fmt.Errorf("invalid dashboard ticket response")
	}
	if result.DashboardProtocol != dashboardProtocolVersion {
		return "", fmt.Errorf("%w: dashboard protocol %q", errStaleAgent, result.DashboardProtocol)
	}
	return result.Ticket, nil
}

func openDashboard(address string) error {
	if runtime.GOOS != "windows" {
		return fmt.Errorf("dashboard is available on Windows only")
	}
	for _, candidate := range edgeCandidates() {
		if candidate == "" {
			continue
		}
		if _, err := os.Stat(candidate); err != nil {
			continue
		}
		command := exec.Command(candidate, "--app="+address, "--start-maximized", "--disable-features=msEdgeSidebarV2")
		if err := command.Start(); err == nil {
			return command.Process.Release()
		}
	}
	command := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", address)
	if err := command.Start(); err != nil {
		return fmt.Errorf("open dashboard: %w", err)
	}
	return command.Process.Release()
}

func edgeCandidates() []string {
	values := []string{}
	if path, err := exec.LookPath("msedge.exe"); err == nil {
		values = append(values, path)
	}
	values = append(values,
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Edge", "Application", "msedge.exe"),
	)
	return values
}

func agentReady(address string) bool {
	client := &http.Client{Timeout: 250 * time.Millisecond}
	response, err := client.Get("http://" + address + "/v1/health")
	if err != nil {
		return false
	}
	_ = response.Body.Close()
	return response.StatusCode == http.StatusOK
}

func waitForAgent(address string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if agentReady(address) {
			return true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}
func fatal(err error) {
	message := "POS Device Bridge could not open.\n\n" + err.Error() + "\n\nTry reopening it from the tray."
	user32 := syscall.NewLazyDLL("user32.dll")
	messageBox := user32.NewProc("MessageBoxW")
	text, _ := syscall.UTF16PtrFromString(message)
	title, _ := syscall.UTF16PtrFromString("POS Device Bridge")
	messageBox.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x10)
	fmt.Fprintln(os.Stderr, "posbridge-ui:", err)
	os.Exit(1)
}
