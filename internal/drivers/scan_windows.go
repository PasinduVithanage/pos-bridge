//go:build windows

package drivers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
)

type pnpDevice struct {
	Name                   string `json:"Name"`
	Manufacturer           string `json:"Manufacturer"`
	PNPClass               string `json:"PNPClass"`
	DeviceID               string `json:"DeviceID"`
	Status                 string `json:"Status"`
	ConfigManagerErrorCode int    `json:"ConfigManagerErrorCode"`
}

func scanPlatform(ctx context.Context) ([]DeviceDriver, error) {
	const script = `[Console]::OutputEncoding=[System.Text.Encoding]::UTF8; Get-CimInstance Win32_PnPEntity | Where-Object { $_.ConfigManagerErrorCode -ne 0 -or $_.PNPClass -in @('Printer','Ports','USB','HIDClass','Bluetooth','POSPrinter','BarcodeScanner') } | Select-Object -First 200 Name,Manufacturer,PNPClass,DeviceID,Status,ConfigManagerErrorCode | ConvertTo-Json -Compress`
	command := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("scan Windows device drivers: %w", err)
	}
	output = bytes.TrimSpace(output)
	if len(output) == 0 || bytes.Equal(output, []byte("null")) {
		return []DeviceDriver{}, nil
	}
	var values []pnpDevice
	if output[0] == '{' {
		var single pnpDevice
		if err = json.Unmarshal(output, &single); err != nil {
			return nil, fmt.Errorf("read Windows driver result: %w", err)
		}
		values = []pnpDevice{single}
	} else if err = json.Unmarshal(output, &values); err != nil {
		return nil, fmt.Errorf("read Windows driver results: %w", err)
	}
	result := make([]DeviceDriver, 0, len(values))
	for _, value := range values {
		name := strings.TrimSpace(value.Name)
		if name == "" {
			name = "Unknown Windows device"
		}
		issue := "Driver ready"
		switch value.ConfigManagerErrorCode {
		case 0:
		case 28:
			issue = "Driver missing"
		default:
			issue = fmt.Sprintf("Needs attention (Windows code %d)", value.ConfigManagerErrorCode)
		}
		result = append(result, DeviceDriver{
			Name: name, Manufacturer: strings.TrimSpace(value.Manufacturer), Class: strings.TrimSpace(value.PNPClass),
			DeviceID: strings.TrimSpace(value.DeviceID), Status: strings.TrimSpace(value.Status),
			ProblemCode: value.ConfigManagerErrorCode, Issue: issue,
		})
	}
	return result, nil
}
