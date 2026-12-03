//go:build !windows

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/terracode/pos-device-bridge/internal/config"
)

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
	if !agentReady(cfg.Address) {
		if err = launchAgent(); err != nil {
			fatal(err)
		}
		if !waitForAgent(cfg.Address, 5*time.Second) {
			fatal(fmt.Errorf("local device service did not start"))
		}
	}
	ticket, err := requestUITicket(cfg)
	if err != nil {
		fatal(err)
	}
	url := "http://" + cfg.Address + "/ui/bootstrap?ticket=" + ticket
	command := "xdg-open"
	if runtime.GOOS == "darwin" {
		command = "open"
	}
	cmd := exec.Command(command, url)
	if err = cmd.Start(); err != nil {
		fatal(err)
	}
	_ = cmd.Process.Release()
}
func launchAgent() error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	path := filepath.Join(filepath.Dir(executable), "posbridge-agent")
	cmd := exec.Command(path)
	if err = cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
func agentReady(address string) bool {
	client := &http.Client{Timeout: 300 * time.Millisecond}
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
		time.Sleep(100 * time.Millisecond)
	}
	return false
}
func requestUITicket(cfg config.Config) (string, error) {
	request, err := http.NewRequest(http.MethodPost, "http://"+cfg.Address+"/internal/v1/ui-ticket", bytes.NewReader(nil))
	if err != nil {
		return "", err
	}
	request.Header.Set("X-POSBridge-Admin", cfg.AdminToken)
	response, err := (&http.Client{Timeout: 2 * time.Second}).Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("dashboard service returned %s", response.Status)
	}
	var result struct {
		Ticket string `json:"ticket"`
	}
	if err = json.NewDecoder(response.Body).Decode(&result); err != nil || result.Ticket == "" {
		return "", fmt.Errorf("invalid dashboard ticket response")
	}
	return result.Ticket, nil
}
func fatal(err error) { fmt.Fprintln(os.Stderr, "posbridge-ui:", err); os.Exit(1) }
