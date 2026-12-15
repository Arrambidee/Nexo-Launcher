// Package download fetches files safely: temp file + rename, optional SHA1 check,
// skip when the file is already there, and parallel batches with progress.
package download

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/httpx"
)

// Job is one file to fetch.
type Job struct {
	URL     string
	Dest    string
	SHA1    string // optional, lowercase hex
	Size    int64  // optional, used for quick skip when no SHA1
	Headers map[string]string
}

// CurseForgeKey, when set, is sent to CurseForge CDN hosts.
var CurseForgeKey func() string

func isCurseForgeCDN(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return strings.HasSuffix(h, "forgecdn.net") || strings.HasSuffix(h, "curseforge.com")
}

// FileSHA1 hashes a file.
func FileSHA1(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha1.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Present reports whether dest already holds the expected file.
func Present(j Job) bool {
	st, err := os.Stat(j.Dest)
	if err != nil || st.IsDir() {
		return false
	}
	if j.SHA1 != "" {
		sum, err := FileSHA1(j.Dest)
		return err == nil && strings.EqualFold(sum, j.SHA1)
	}
	if j.Size > 0 {
		return st.Size() == j.Size
	}
	return st.Size() > 0
}

// File downloads one job (skipped if already present). Retries twice on network errors.
func File(ctx context.Context, j Job) error {
	if Present(j) {
		return nil
	}
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * time.Second):
			}
		}
		err = fetch(ctx, j)
		if err == nil {
			return nil
		}
		var se *httpx.StatusError
		if errors.As(err, &se) && se.Status >= 400 && se.Status < 500 && se.Status != 429 {
			return err // not worth retrying
		}
		if errors.Is(err, errHashMismatch) {
			continue
		}
	}
	return err
}

var errHashMismatch = errors.New("hash mismatch")

func fetch(ctx context.Context, j Job) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, j.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", httpx.UserAgent)
	for k, v := range j.Headers {
		req.Header.Set(k, v)
	}
	if CurseForgeKey != nil && isCurseForgeCDN(j.URL) {
		if k := CurseForgeKey(); k != "" {
			req.Header.Set("x-api-key", k)
		}
	}
	resp, err := httpx.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		u := *req.URL
		u.RawQuery = ""
		return &httpx.StatusError{URL: u.String(), Status: resp.StatusCode}
	}
	if err := os.MkdirAll(filepath.Dir(j.Dest), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(j.Dest), ".part-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	h := sha1.New()
	if _, err := io.Copy(io.MultiWriter(tmp, h), resp.Body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if j.SHA1 != "" && !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), j.SHA1) {
		return fmt.Errorf("%s: %w", filepath.Base(j.Dest), errHashMismatch)
	}
	_ = os.Remove(j.Dest)
	return os.Rename(tmp.Name(), j.Dest)
}

// Progress is called after each finished job.
type Progress func(done, total int)

// Many downloads jobs with n workers. It stops at the first error.
func Many(ctx context.Context, jobs []Job, workers int, progress Progress) error {
	if workers <= 0 {
		workers = 8
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ch := make(chan Job)
	var (
		wg       sync.WaitGroup
		done     atomic.Int64
		firstErr error
		once     sync.Once
	)
	total := len(jobs)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range ch {
				if err := File(ctx, j); err != nil {
					once.Do(func() { firstErr = err; cancel() })
					continue
				}
				n := done.Add(1)
				if progress != nil {
					progress(int(n), total)
				}
			}
		}()
	}
loop:
	for _, j := range jobs {
		select {
		case ch <- j:
		case <-ctx.Done():
			break loop
		}
	}
	close(ch)
	wg.Wait()
	if firstErr != nil {
		return firstErr
	}
	return ctx.Err()
}
