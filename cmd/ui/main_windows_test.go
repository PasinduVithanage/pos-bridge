//go:build windows

package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/terracode/pos-device-bridge/internal/config"
)

func TestRequestUITicketDetectsStaleAgent(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusUnauthorized} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
				response.WriteHeader(status)
			}))
			defer server.Close()

			_, err := requestUITicket(config.Config{
				Address:    strings.TrimPrefix(server.URL, "http://"),
				AdminToken: "test-token",
			})
			if !errors.Is(err, errStaleAgent) {
				t.Fatalf("requestUITicket() error = %v, want errStaleAgent", err)
			}
		})
	}
}

func TestRequestUITicketDoesNotMisclassifyServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		response.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	_, err := requestUITicket(config.Config{
		Address:    strings.TrimPrefix(server.URL, "http://"),
		AdminToken: "test-token",
	})
	if err == nil || errors.Is(err, errStaleAgent) {
		t.Fatalf("requestUITicket() error = %v, want non-stale error", err)
	}
}

func TestRequestUITicketDetectsOlderDashboardProtocol(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		response.Header().Set("Content-Type", "application/json")
		response.WriteHeader(http.StatusCreated)
		_, _ = response.Write([]byte(`{"ticket":"old-agent-ticket"}`))
	}))
	defer server.Close()

	_, err := requestUITicket(config.Config{
		Address:    strings.TrimPrefix(server.URL, "http://"),
		AdminToken: "test-token",
	})
	if !errors.Is(err, errStaleAgent) {
		t.Fatalf("requestUITicket() error = %v, want errStaleAgent", err)
	}
}
