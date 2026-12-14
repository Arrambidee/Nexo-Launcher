// Package httpx has the shared HTTP client and JSON helpers used by every API client.
package httpx

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/config"
)

// UserAgent is sent on every request (Modrinth requires a descriptive one).
var UserAgent = "Arrambidee/nexo-launcher/" + config.AppVersion

// Client is the shared HTTP client. Downloads use their own context deadlines.
var Client = &http.Client{
	Timeout: 0, // per-request deadlines come from contexts
	Transport: &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		MaxIdleConnsPerHost: 8,
		IdleConnTimeout:     60 * time.Second,
		TLSHandshakeTimeout: 15 * time.Second,
	},
}

// StatusError is returned for non-2xx responses.
type StatusError struct {
	URL    string
	Status int
	Body   string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("%s: HTTP %d %s", e.URL, e.Status, e.Body)
}

// Do sends req with the Nexo User-Agent and decodes a JSON response into out (if non-nil).
func Do(req *http.Request, out any) error {
	req.Header.Set("User-Agent", UserAgent)
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json")
	}
	resp, err := Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		// Strip the query so keys or long filters never end up in error messages.
		u := *req.URL
		u.RawQuery = ""
		return &StatusError{URL: u.String(), Status: resp.StatusCode, Body: string(b)}
	}
	if out == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// GetJSON is a GET request with a default 30s timeout.
func GetJSON(ctx context.Context, url string, headers map[string]string, out any) error {
	ctx, cancel := withDefaultTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return Do(req, out)
}

func withDefaultTimeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	if _, ok := ctx.Deadline(); ok {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, d)
}
