package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func zipped(t *testing.T, img image.Image) *zip.File {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("bar.png")
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(w, img); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	return zr.File[0]
}

func TestBarPieces(t *testing.T) {
	bar := image.NewNRGBA(image.Rect(0, 0, 182, 5))
	for x := 0; x < 182; x++ {
		for y := 0; y < 5; y++ {
			bar.SetNRGBA(x, y, color.NRGBA{uint8(x), 0, 0, 255})
		}
	}
	notches, edge := barPieces(zipped(t, bar))
	for _, c := range []struct {
		url          string
		width, first int
	}{{notches, 30, 1}, {edge, 1, 0}} {
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(c.url, "data:image/png;base64,"))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if r, _, _, _ := img.At(0, 0).RGBA(); img.Bounds().Dx() != c.width || int(r>>8) != c.first {
			t.Errorf("got width %d starting at %d, want %d at %d", img.Bounds().Dx(), r>>8, c.width, c.first)
		}
	}
	// A bar with another shape is left alone: the page keeps Nexo's own drawing.
	if n, e := barPieces(zipped(t, image.NewNRGBA(image.Rect(0, 0, 100, 5)))); n != "" || e != "" {
		t.Error("an unknown bar size should be skipped")
	}
}

func TestBestJar(t *testing.T) {
	dir := t.TempDir()
	jar := func(name string, textures ...string) string {
		path := filepath.Join(dir, name)
		out, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer out.Close()
		zw := zip.NewWriter(out)
		for _, tx := range textures {
			if _, err := zw.Create("assets/minecraft/textures/" + tx); err != nil {
				t.Fatal(err)
			}
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return path
	}
	full := []string{"block/stone.png"}
	for _, options := range gameArt {
		full = append(full, options[0])
	}
	old := jar("old.jar", "block/stone.png", "block/dirt.png")
	newest, older := jar("newest.jar", full...), jar("older.jar", full...)
	server := jar("server.jar", "block/dirt.png")
	missing := filepath.Join(dir, "missing.jar")

	for _, c := range []struct {
		name  string
		paths []string
		want  string
	}{
		{"an old game downloaded last", []string{old, newest}, newest},
		{"a tie goes to the first", []string{newest, older}, newest},
		{"only an old game", []string{missing, old}, old},
		{"no game", []string{server, missing}, ""},
	} {
		if got := bestJar(c.paths); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
