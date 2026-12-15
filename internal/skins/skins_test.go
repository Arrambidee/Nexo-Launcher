package skins

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
)

func skinPNG(t *testing.T, w, h int, c uint8) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.NRGBA{c, c, c, 255})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestLibrary(t *testing.T) {
	l := New(t.TempDir())
	if list, err := l.List(); err != nil || len(list) != 0 {
		t.Fatalf("empty library: %v %v", list, err)
	}

	a, err := l.Add(skinPNG(t, 64, 64, 1), "  My   skin ", "SLIM", "")
	if err != nil {
		t.Fatal(err)
	}
	if a.Name != "My skin" || a.Variant != "slim" || len(a.ID) != 16 {
		t.Fatalf("added = %+v", a)
	}
	// The same image again gives the same entry and records the URL.
	again, err := l.Add(skinPNG(t, 64, 64, 1), "other", "classic", "http://textures/x")
	if err != nil || again.ID != a.ID || again.Name != "My skin" || again.URL != "http://textures/x" {
		t.Fatalf("dedupe = %+v, %v", again, err)
	}
	b, err := l.Add(skinPNG(t, 64, 32, 2), "", "", "")
	if err != nil || b.Name != "Skin" || b.Variant != "classic" {
		t.Fatalf("second = %+v, %v", b, err)
	}
	if _, err := l.Add(skinPNG(t, 32, 32, 3), "bad", "", ""); err == nil {
		t.Fatal("a 32x32 image should be refused")
	}
	if _, err := l.Add([]byte("not a png"), "bad", "", ""); err == nil {
		t.Fatal("a non-PNG should be refused")
	}

	list, _ := l.List()
	if len(list) != 2 || list[0].ID != a.ID || list[1].ID != b.ID {
		t.Fatalf("list = %+v", list)
	}

	// Changing the model forgets the URL; renaming keeps it.
	if err := l.Update(a.ID, "Renamed", "slim"); err != nil {
		t.Fatal(err)
	}
	if s, _ := l.Get(a.ID); s.Name != "Renamed" || s.URL != "http://textures/x" {
		t.Fatalf("rename = %+v", s)
	}
	if err := l.Update(a.ID, "Renamed", "classic"); err != nil {
		t.Fatal(err)
	}
	if s, _ := l.Get(a.ID); s.Variant != "classic" || s.URL != "" {
		t.Fatalf("variant change = %+v", s)
	}
	if err := l.SetURL(b.ID, "http://textures/y"); err != nil {
		t.Fatal(err)
	}

	if err := l.Remove(a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(l.Path(a.ID)); !os.IsNotExist(err) {
		t.Fatal("PNG should be deleted")
	}
	if err := l.Remove(a.ID); err == nil {
		t.Fatal("removing twice should fail")
	}
	if list, _ := l.List(); len(list) != 1 || list[0].URL != "http://textures/y" {
		t.Fatalf("after remove = %+v", list)
	}

	// A missing PNG hides the entry.
	os.Remove(l.Path(b.ID))
	if list, _ := l.List(); len(list) != 0 {
		t.Fatalf("missing file should hide it: %+v", list)
	}
}
