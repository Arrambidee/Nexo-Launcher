package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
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
