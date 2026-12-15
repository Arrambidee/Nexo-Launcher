package auth

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func pngOf(w, h int) []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, w, h)))
	return b.Bytes()
}

func TestCheckSkin(t *testing.T) {
	if err := CheckSkin(pngOf(64, 64)); err != nil {
		t.Errorf("64x64 rejected: %v", err)
	}
	if err := CheckSkin(pngOf(64, 32)); err != nil {
		t.Errorf("64x32 rejected: %v", err)
	}
	if err := CheckSkin(pngOf(128, 128)); err == nil {
		t.Error("128x128 accepted")
	}
	if err := CheckSkin([]byte("not a png at all")); err == nil {
		t.Error("non-PNG accepted")
	}
}
