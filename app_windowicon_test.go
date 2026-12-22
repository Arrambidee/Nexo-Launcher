package main

import (
	"image/color"
	"testing"

	"github.com/Arrambidee/nexo-launcher/internal/config"
)

func TestDrawLogo(t *testing.T) {
	letter := map[string]color.NRGBA{
		config.ThemeWorkshop: {0xf2, 0xbd, 0x4a, 255},
		config.ThemeDark:     {0xf2, 0xbd, 0x4a, 255},
		config.ThemeBSide:    {0, 0, 0, 255},
	}
	for theme, want := range letter {
		for _, size := range []int{16, 20, 24, 32, 48} {
			img, err := drawLogo(theme, size)
			if err != nil {
				t.Fatal(err)
			}
			if img.Bounds().Dx() != size || img.Bounds().Dy() != size {
				t.Errorf("%s: size %v, want %d", theme, img.Bounds(), size)
			}
		}
		img, _ := drawLogo(theme, 32)
		if got := img.NRGBAAt(4*2, 7*2); got != want {
			t.Errorf("%s: the N is %v, want %v", theme, got, want)
		}
	}
	if img, _ := drawLogo(config.ThemeBSide, 32); img.NRGBAAt(0, 0) != (color.NRGBA{255, 255, 255, 255}) {
		t.Error("the B-side tile should be white up to the corner")
	}
	if img, _ := drawLogo(config.ThemeWorkshop, 32); img.NRGBAAt(0, 0).A != 0 {
		t.Error("the wooden tile should have cut corners")
	}
}
