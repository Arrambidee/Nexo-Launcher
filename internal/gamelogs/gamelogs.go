// Package gamelogs lists and reads an instance's game logs and crash reports.
package gamelogs

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// File is one log or crash report inside an instance's game folder.
type File struct {
	Name     string `json:"name"` // path relative to the game folder, with forward slashes
	Kind     string `json:"kind"` // "log" or "crash"
	Size     int64  `json:"size"`
	Modified int64  `json:"modified"` // unix milliseconds
}

// MaxRead is the most a single log read returns: the end of the file, where errors are.
const MaxRead = 1 << 20

// List finds logs (logs/*.log, *.log.gz, *.txt) and crash reports (crash-reports/*, JVM
// hs_err_pid*.log), newest first.
func List(gameDir string) []File {
	var out []File
	add := func(rel, kind string) {
		st, err := os.Stat(filepath.Join(gameDir, filepath.FromSlash(rel)))
		if err != nil || st.IsDir() {
			return
		}
		out = append(out, File{Name: rel, Kind: kind, Size: st.Size(), Modified: st.ModTime().UnixMilli()})
	}
	scan := func(dir, kind string, ok func(string) bool) {
		entries, _ := os.ReadDir(filepath.Join(gameDir, dir))
		for _, e := range entries {
			if !e.IsDir() && ok(strings.ToLower(e.Name())) {
				rel := e.Name()
				if dir != "" {
					rel = dir + "/" + e.Name()
				}
				add(rel, kind)
			}
		}
	}
	isLog := func(n string) bool {
		return strings.HasSuffix(n, ".log") || strings.HasSuffix(n, ".log.gz") || strings.HasSuffix(n, ".txt")
	}
	scan("logs", "log", isLog)
	scan("crash-reports", "crash", isLog)
	scan("", "crash", func(n string) bool { return strings.HasPrefix(n, "hs_err_pid") && strings.HasSuffix(n, ".log") })
	sort.SliceStable(out, func(i, j int) bool { return out[i].Modified > out[j].Modified })
	return out
}

// Read returns a log's text (unzipped if needed). Only files List can find are readable.
// Long logs are cut to their last MaxRead bytes.
func Read(gameDir, name string) (string, error) {
	if !allowed(name) {
		return "", errors.New("not a log file")
	}
	f, err := os.Open(filepath.Join(gameDir, filepath.FromSlash(name)))
	if err != nil {
		return "", err
	}
	defer f.Close()
	var r io.Reader = f
	if strings.HasSuffix(strings.ToLower(name), ".gz") {
		gz, err := gzip.NewReader(f)
		if err != nil {
			return "", err
		}
		defer gz.Close()
		r = gz
	}
	data, err := tail(r, MaxRead)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// allowed keeps reads inside logs/, crash-reports/ or a JVM crash file at the top.
func allowed(name string) bool {
	if name == "" || strings.Contains(name, "..") || strings.Contains(name, "\\") || strings.HasPrefix(name, "/") || strings.Contains(name, ":") {
		return false
	}
	dir, base := "", name
	if i := strings.LastIndex(name, "/"); i >= 0 {
		dir, base = name[:i], name[i+1:]
	}
	b := strings.ToLower(base)
	switch dir {
	case "logs", "crash-reports":
		return strings.HasSuffix(b, ".log") || strings.HasSuffix(b, ".log.gz") || strings.HasSuffix(b, ".txt")
	case "":
		return strings.HasPrefix(b, "hs_err_pid") && strings.HasSuffix(b, ".log")
	}
	return false
}

// tail reads everything but keeps only the last max bytes.
func tail(r io.Reader, max int) ([]byte, error) {
	buf := make([]byte, 0, 64*1024)
	chunk := make([]byte, 64*1024)
	cut := false
	for {
		n, err := r.Read(chunk)
		buf = append(buf, chunk[:n]...)
		if len(buf) > 2*max {
			buf = append(buf[:0], buf[len(buf)-max:]...)
			cut = true
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	if len(buf) > max {
		buf = buf[len(buf)-max:]
		cut = true
	}
	if cut {
		if i := strings.IndexByte(string(buf[:min(len(buf), 4096)]), '\n'); i >= 0 {
			buf = buf[i+1:]
		}
		buf = append([]byte("[... start of the log cut, showing the end ...]\n"), buf...)
	}
	return buf, nil
}

// KeepLaunchLog copies logs/nexo-launch.log (the game's console output, rewritten on every
// start) to crash-reports/ so an early crash is not lost on the next launch. It returns the
// new file's name relative to the game folder. notes (from FormatNotes) go at the top.
func KeepLaunchLog(gameDir string, now time.Time, notes string) (string, error) {
	src := filepath.Join(gameDir, "logs", "nexo-launch.log")
	data, err := os.ReadFile(src)
	if err != nil {
		return "", err
	}
	if len(data) == 0 {
		return "", errors.New("empty launch log")
	}
	dir := filepath.Join(gameDir, "crash-reports")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	base := fmt.Sprintf("nexo-crash-%s.log", now.Format("2006-01-02_15.04.05"))
	if notes != "" {
		data = append([]byte(notes), data...)
	}
	if err := os.WriteFile(filepath.Join(dir, base), data, 0o644); err != nil {
		return "", err
	}
	return "crash-reports/" + base, nil
}
