package signing

import (
	"crypto/ed25519"
	"encoding/base64"
	"strconv"
	"testing"
	"time"
)

func TestVerify(t *testing.T) {
	pub, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1800000000, 0)
	timestamp := strconv.FormatInt(now.Unix(), 10)
	body := []byte(`{"deviceId":"printer"}`)
	sig := ed25519.Sign(private, []byte(Canonical(timestamp, "POST", "/v1/commands", body)))
	if err = Verify(base64.StdEncoding.EncodeToString(pub), timestamp, "POST", "/v1/commands", base64.StdEncoding.EncodeToString(sig), body, now); err != nil {
		t.Fatal(err)
	}
	if err = Verify(base64.StdEncoding.EncodeToString(pub), timestamp, "POST", "/v1/commands", base64.StdEncoding.EncodeToString(sig), []byte("changed"), now); err == nil {
		t.Fatal("modified body accepted")
	}
}
