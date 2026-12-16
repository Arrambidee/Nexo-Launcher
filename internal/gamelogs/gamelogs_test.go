package gamelogs

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, dir, rel string, data []byte, mod time.Time) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, mod, mod); err != nil {
		t.Fatal(err)
	}
}

func TestListAndRead(t *testing.T) {
	dir := t.TempDir()
	base := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	write(t, dir, "logs/latest.log", []byte("hello\n"), base.Add(3*time.Hour))
	var gz bytes.Buffer
	w := gzip.NewWriter(&gz)
	w.Write([]byte("old log\n"))
	w.Close()
	write(t, dir, "logs/2026-12-14-1.log.gz", gz.Bytes(), base)
	write(t, dir, "crash-reports/crash-2026-12-15.txt", []byte("---- Minecraft Crash Report ----\n"), base.Add(2*time.Hour))
	write(t, dir, "hs_err_pid123.log", []byte("jvm\n"), base.Add(time.Hour))
	write(t, dir, "mods/notes.txt", []byte("not a log"), base)
	write(t, dir, "options.txt", []byte("not a log"), base)

	got := List(dir)
	var names []string
	for _, f := range got {
		names = append(names, f.Kind+":"+f.Name)
	}
	want := "log:logs/latest.log crash:crash-reports/crash-2026-12-15.txt crash:hs_err_pid123.log log:logs/2026-12-14-1.log.gz"
	if strings.Join(names, " ") != want {
		t.Fatalf("List = %v\nwant  %v", names, want)
	}

	if s, err := Read(dir, "logs/2026-12-14-1.log.gz"); err != nil || s != "old log\n" {
		t.Fatalf("gz read = %q, %v", s, err)
	}
	if s, err := Read(dir, "logs/latest.log"); err != nil || s != "hello\n" {
		t.Fatalf("read = %q, %v", s, err)
	}
	for _, bad := range []string{"options.txt", "mods/notes.txt", "logs/../options.txt", "../x.log", `logs\latest.log`, "C:/x/logs/a.log", ""} {
		if _, err := Read(dir, bad); err == nil {
			t.Errorf("Read(%q) should be refused", bad)
		}
	}
}

func TestReadKeepsTheEnd(t *testing.T) {
	dir := t.TempDir()
	var b strings.Builder
	for b.Len() < 3*MaxRead {
		b.WriteString("line of a long log file\n")
	}
	b.WriteString("THE ERROR\n")
	write(t, dir, "logs/latest.log", []byte(b.String()), time.Now())
	s, err := Read(dir, "logs/latest.log")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(s, "THE ERROR\n") || !strings.HasPrefix(s, "[... start") || len(s) > MaxRead+100 {
		t.Fatalf("tail wrong: len %d, end %q", len(s), s[len(s)-20:])
	}
}

func TestKeepLaunchLog(t *testing.T) {
	dir := t.TempDir()
	if _, err := KeepLaunchLog(dir, time.Now(), ""); err == nil {
		t.Fatal("no launch log should be an error")
	}
	write(t, dir, "logs/nexo-launch.log", []byte("Exception in thread main\n"), time.Now())
	name, err := KeepLaunchLog(dir, time.Date(2026, 12, 15, 18, 5, 9, 0, time.Local), "")
	if err != nil {
		t.Fatal(err)
	}
	if name != "crash-reports/nexo-crash-2026-12-15_18.05.09.log" {
		t.Fatalf("name = %q", name)
	}
	if s, _ := Read(dir, name); s != "Exception in thread main\n" {
		t.Fatalf("copy = %q", s)
	}
}
