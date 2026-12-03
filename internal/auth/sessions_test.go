package auth

import (
	"testing"
	"time"
)

func TestSessionBoundToOrigin(t *testing.T) {
	s := NewStore(time.Minute, 2)
	v, err := s.Create("http://localhost")
	if err != nil {
		t.Fatal(err)
	}
	if !s.Validate(v.Token, "http://localhost") {
		t.Fatal("valid session rejected")
	}
	if s.Validate(v.Token, "http://evil.invalid") {
		t.Fatal("session accepted for wrong origin")
	}
}
