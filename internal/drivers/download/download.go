package download

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type DownloadRequest struct {
	URL         string
	SHA256      string
	Destination string
	MaxBytes    int64
}

type Downloader struct{ Client *http.Client }

func NewDownloader() *Downloader {
	return &Downloader{Client: &http.Client{Timeout: 10 * time.Minute, CheckRedirect: func(request *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many redirects")
		}
		if request.URL.Scheme != "https" {
			return errors.New("driver redirect must use HTTPS")
		}
		return nil
	}}}
}

func (d *Downloader) Download(ctx context.Context, request DownloadRequest) error {
	parsed, err := url.Parse(request.URL)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" {
		return errors.New("driver source must be a valid HTTPS URL")
	}
	if len(request.SHA256) != 64 {
		return errors.New("expected SHA-256 is required")
	}
	if request.MaxBytes <= 0 {
		request.MaxBytes = 512 << 20
	}
	if err := os.MkdirAll(filepath.Dir(request.Destination), 0700); err != nil {
		return err
	}
	temporary := request.Destination + ".download"
	_ = os.Remove(temporary)
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, request.URL, nil)
	if err != nil {
		return err
	}
	response, err := d.Client.Do(httpRequest)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("driver download returned %s", response.Status)
	}
	if response.ContentLength > request.MaxBytes {
		return errors.New("driver package exceeds configured size limit")
	}
	file, err := os.OpenFile(temporary, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	hash := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(file, hash), io.LimitReader(response.Body, request.MaxBytes+1))
	closeErr := file.Close()
	if copyErr != nil || closeErr != nil || written > request.MaxBytes {
		_ = os.Remove(temporary)
		if written > request.MaxBytes {
			return errors.New("driver package exceeds configured size limit")
		}
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	}
	actual := hex.EncodeToString(hash.Sum(nil))
	if !strings.EqualFold(actual, request.SHA256) {
		_ = os.Remove(temporary)
		return errors.New("driver package SHA-256 mismatch")
	}
	if err := os.Rename(temporary, request.Destination); err != nil {
		_ = os.Remove(temporary)
		return err
	}
	return nil
}
