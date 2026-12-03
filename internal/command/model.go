package command

import (
	"encoding/json"
	"github.com/terracode/pos-device-bridge/internal/device"
	"time"
)

type DeviceCommand struct {
	ID            string            `json:"id"`
	DeviceID      string            `json:"deviceId"`
	Capability    device.Capability `json:"capability"`
	Action        string            `json:"action"`
	Payload       json.RawMessage   `json:"payload,omitempty"`
	CorrelationID string            `json:"correlationId,omitempty"`
	Timeout       time.Duration     `json:"timeout,omitempty"`
}

type Result struct {
	CommandID string `json:"commandId"`
	Status    string `json:"status"`
	Message   string `json:"message,omitempty"`
}
