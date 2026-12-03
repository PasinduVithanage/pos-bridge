package events

import (
	"github.com/terracode/pos-device-bridge/internal/device"
	"time"
)

type DeviceEvent struct {
	ID            string      `json:"id"`
	DeviceID      string      `json:"deviceId,omitempty"`
	DeviceType    device.Type `json:"deviceType,omitempty"`
	EventType     string      `json:"eventType"`
	CorrelationID string      `json:"correlationId,omitempty"`
	Data          any         `json:"data,omitempty"`
	Timestamp     time.Time   `json:"timestamp"`
}
