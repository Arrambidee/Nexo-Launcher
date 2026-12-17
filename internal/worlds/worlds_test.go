package worlds

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// Small NBT writer for tests.
type w struct{ bytes.Buffer }

func (b *w) name(tag byte, n string) {
	b.WriteByte(tag)
	binary.Write(b, binary.BigEndian, uint16(len(n)))
	b.WriteString(n)
}
func (b *w) str(n, v string) {
	b.name(8, n)
	binary.Write(b, binary.BigEndian, uint16(len(v)))
	b.WriteString(v)
}
func (b *w) long(n string, v int64) { b.name(4, n); binary.Write(b, binary.BigEndian, v) }
func (b *w) int(n string, v int32)  { b.name(3, n); binary.Write(b, binary.BigEndian, v) }
func (b *w) byte(n string, v int8)  { b.name(1, n); b.WriteByte(byte(v)) }
func (b *w) end()                   { b.WriteByte(0) }

func levelDat(t *testing.T, dir, name string, played int64) {
	var b w
	b.name(10, "")
	b.name(10, "Data")
	b.str("LevelName", name)
	b.long("LastPlayed", played)
	b.int("GameType", 1)
	b.byte("hardcore", 0)
	b.name(7, "Junk")
	binary.Write(&b, binary.BigEndian, int32(3))
	b.Write([]byte{1, 2, 3})
	b.name(10, "Version")
	b.str("Name", "1.21.1")
	b.end()
	b.end()
	b.end()
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	zw.Write(b.Bytes())
	zw.Close()
	os.MkdirAll(dir, 0o755)
	if err := os.WriteFile(filepath.Join(dir, "level.dat"), gz.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestListWorldsAndDatapacks(t *testing.T) {
	game := t.TempDir()
	metaPath := filepath.Join(t.TempDir(), MetaFile)
	levelDat(t, filepath.Join(game, "saves", "old"), "Old world", 1000)
	levelDat(t, filepath.Join(game, "saves", "New World (1)"), "Castle", 5000)
	os.MkdirAll(filepath.Join(game, "saves", "not a world"), 0o755)

	dp, err := DatapackDir(game, "New World (1)")
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dp, "terralith.zip"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dp, "hand.zip"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dp, "notes.txt"), []byte("x"), 0o644)
	os.MkdirAll(filepath.Join(dp, "folderpack"), 0o755)
	if err := AddDatapack(metaPath, "New World (1)", Datapack{FileName: "terralith.zip", Title: "Terralith", Author: "Stardust", Source: "modrinth", ProjectID: "abc"}); err != nil {
		t.Fatal(err)
	}

	ws, err := List(game, metaPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(ws) != 2 || ws[0].Name != "Castle" || ws[0].Folder != "New World (1)" || ws[1].Name != "Old world" {
		t.Fatalf("worlds = %+v", ws)
	}
	if ws[0].Mode != 1 || ws[0].Version != "1.21.1" || ws[0].LastPlayed != 5000 {
		t.Fatalf("world info = %+v", ws[0])
	}
	got := ws[0].Datapacks
	if len(got) != 3 || got[0].Title != "folderpack" || got[1].Title != "hand" || got[2].Author != "Stardust" {
		t.Fatalf("datapacks = %+v", got)
	}
	if !HasProject(metaPath, game, "New World (1)", "modrinth", "abc") {
		t.Fatal("HasProject = false")
	}
	if err := RemoveDatapack(game, metaPath, "New World (1)", "terralith.zip"); err != nil {
		t.Fatal(err)
	}
	if HasProject(metaPath, game, "New World (1)", "modrinth", "abc") {
		t.Fatal("still there after remove")
	}
	for _, bad := range []string{"", "..", `..\x`, "a/b", "missing"} {
		if _, err := DatapackDir(game, bad); err == nil {
			t.Errorf("world %q accepted", bad)
		}
	}
	if err := RemoveDatapack(game, metaPath, "old", `..\level.dat`); err == nil {
		t.Fatal("path escape accepted")
	}
}

func TestServers(t *testing.T) {
	game := t.TempDir()
	var b w
	b.name(10, "")
	b.name(9, "servers")
	b.WriteByte(10)
	binary.Write(&b, binary.BigEndian, int32(2))
	b.str("name", "Friends")
	b.str("ip", "mc.example.net:25570")
	b.end()
	b.str("name", "Broken")
	b.end()
	b.end()
	os.WriteFile(filepath.Join(game, "servers.dat"), b.Bytes(), 0o644)
	s := Servers(game)
	if len(s) != 1 || s[0].Name != "Friends" || s[0].Address != "mc.example.net:25570" {
		t.Fatalf("servers = %+v", s)
	}
	if len(Servers(t.TempDir())) != 0 {
		t.Fatal("servers without file")
	}
}

func TestBadNBT(t *testing.T) {
	for _, data := range [][]byte{nil, {10}, {8, 0, 0}, {10, 0, 0, 9, 0, 1, 'x', 10, 0x7f, 0xff, 0xff, 0xff}} {
		if _, err := ReadNBT(bytes.NewReader(data)); err == nil {
			t.Errorf("%v accepted", data)
		}
	}
}
