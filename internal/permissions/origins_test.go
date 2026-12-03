package permissions

import (
	"github.com/terracode/pos-device-bridge/internal/config"
	"testing"
)

func TestApprovedOrigins(t *testing.T) {
	c := New(config.AskEveryTime, []string{"https://pos.example"})
	if !c.Allowed("https://pos.example") {
		t.Fatal("approved origin rejected")
	}
	if c.Allowed("https://evil.example") {
		t.Fatal("unknown origin accepted")
	}
}

func TestAskEveryTimeConsumesOneApproval(t *testing.T) {
	origin := "https://pos.example"
	c := New(config.AskEveryTime, []string{origin})
	if c.SessionAllowed(origin) {
		t.Fatal("session was allowed before approval")
	}
	request, ok := c.Request(origin)
	if !ok || request.ID == "" {
		t.Fatal("approval request was not created")
	}
	if !c.Approve(request.ID) {
		t.Fatal("approval failed")
	}
	if !c.SessionAllowed(origin) {
		t.Fatal("one-time approval was not accepted")
	}
	if c.SessionAllowed(origin) {
		t.Fatal("one-time approval was reused")
	}
}

func TestAllowAllTimeRequiresExplicitOrigin(t *testing.T) {
	c := New(config.AllowAllTime, []string{"https://pos.example"})
	if c.SessionAllowed("http://localhost:9999") {
		t.Fatal("unapproved loopback origin was accepted")
	}
}
