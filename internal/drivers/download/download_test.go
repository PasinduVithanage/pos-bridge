package download

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDownloaderStreamsAndVerifies(t *testing.T) {
	payload := []byte("trusted driver test package")
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(payload) }))
	defer server.Close()
	destination := filepath.Join(t.TempDir(), "driver.inf")
	sum := sha256.Sum256(payload)
	downloader := NewDownloader()
	downloader.Client = server.Client()
	if err := downloader.Download(context.Background(), DownloadRequest{URL: server.URL, SHA256: hex.EncodeToString(sum[:]), Destination: destination, MaxBytes: 1024}); err != nil {
		t.Fatal(err)
	}
	actual, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if string(actual) != string(payload) {
		t.Fatalf("payload=%q", actual)
	}
}

func TestDownloaderRemovesHashMismatch(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("bad")) }))
	defer server.Close()
	destination := filepath.Join(t.TempDir(), "driver.inf")
	downloader := NewDownloader()
	downloader.Client = server.Client()
	err := downloader.Download(context.Background(), DownloadRequest{URL: server.URL, SHA256: string(make([]byte, 64)), Destination: destination, MaxBytes: 1024})
	if err == nil {
		t.Fatal("hash mismatch accepted")
	}
	if _, statErr := os.Stat(destination); !os.IsNotExist(statErr) {
		t.Fatal("mismatched package was retained")
	}
}
