package main

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"image/png"
	"os"
	"regexp"
	"strconv"
	"time"
	"unsafe"

	"github.com/Arrambidee/nexo-launcher/internal/config"
	"golang.org/x/sys/windows"
)

// The window's icon (title bar, taskbar, Alt+Tab) follows the theme, like the logo in the
// sidebar. The .exe file's own icon is always the gold N on wood: Windows reads it from disk.

//go:embed frontend/src/assets/logo.svg frontend/src/assets/logo-dark.svg frontend/src/assets/logo-bside.svg
var logoFiles embed.FS

// logoFile is the logo drawing of a theme.
func logoFile(theme string) string {
	switch theme {
	case config.ThemeDark:
		return "logo-dark.svg"
	case config.ThemeBSide:
		return "logo-bside.svg"
	}
	return "logo.svg"
}

var (
	svgRect = regexp.MustCompile(`<rect ([^>]*)/>`)
	svgAttr = regexp.MustCompile(`([a-z-]+)="([^"]*)"`)
)

// drawLogo paints one of our logos (plain rectangles on a 16x16 grid) at size x size pixels.
func drawLogo(theme string, size int) (*image.NRGBA, error) {
	svg, err := logoFiles.ReadFile("frontend/src/assets/" + logoFile(theme))
	if err != nil {
		return nil, err
	}
	// The colours of the 16x16 grid, painted in order.
	var grid [16][16][4]float64 // r, g, b (0-255), alpha (0-1)
	for _, m := range svgRect.FindAllSubmatch(svg, -1) {
		at := map[string]string{"fill-opacity": "1"}
		for _, a := range svgAttr.FindAllSubmatch(m[1], -1) {
			at[string(a[1])] = string(a[2])
		}
		num := func(k string) int { n, _ := strconv.Atoi(at[k]); return n }
		alpha, _ := strconv.ParseFloat(at["fill-opacity"], 64)
		c := hexColour(at["fill"])
		for y := num("y"); y < min(num("y")+num("height"), 16); y++ {
			for x := num("x"); x < min(num("x")+num("width"), 16); x++ {
				p := &grid[y][x]
				out := alpha + p[3]*(1-alpha)
				for i, v := range [3]uint8{c.R, c.G, c.B} {
					p[i] = (float64(v)*alpha + p[i]*p[3]*(1-alpha)) / out
				}
				p[3] = out
			}
		}
	}
	// Each pixel is the average of 16x16 points, so sizes like 20 or 24 stay even.
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			var sum [4]float64
			for i := range 256 {
				p := grid[(y*16+i/16)/size][(x*16+i%16)/size]
				for k := range 3 {
					sum[k] += p[k] * p[3]
				}
				sum[3] += p[3]
			}
			if sum[3] == 0 {
				continue
			}
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(sum[0]/sum[3] + 0.5), G: uint8(sum[1]/sum[3] + 0.5), B: uint8(sum[2]/sum[3] + 0.5),
				A: uint8(sum[3]/256*255 + 0.5),
			})
		}
	}
	return img, nil
}

// hexColour reads "#rgb" or "#rrggbb".
func hexColour(s string) color.NRGBA {
	if len(s) == 4 {
		s = string([]byte{'#', s[1], s[1], s[2], s[2], s[3], s[3]})
	}
	if len(s) != 7 {
		return color.NRGBA{A: 255}
	}
	n, _ := strconv.ParseUint(s[1:], 16, 32)
	return color.NRGBA{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n), A: 255}
}

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	procFindWindowEx = user32.NewProc("FindWindowExW")
	procGetDpi       = user32.NewProc("GetDpiForWindow")
	procCreateIcon   = user32.NewProc("CreateIconFromResourceEx")
	procSendMessage  = user32.NewProc("SendMessageW")
)

// nexoWindow finds this process's own window (0 until Wails has made it).
func nexoWindow() uintptr {
	class, _ := windows.UTF16PtrFromString("wailsWindow")
	var h uintptr
	for {
		h, _, _ = procFindWindowEx.Call(0, h, uintptr(unsafe.Pointer(class)), 0)
		if h == 0 {
			return 0
		}
		var pid uint32
		windows.GetWindowThreadProcessId(windows.HWND(h), &pid)
		if int(pid) == os.Getpid() {
			return h
		}
	}
}

// setWindowIcon puts the theme's logo on the window. It only changes the look, so on any
// problem the window just keeps the icon it had.
func setWindowIcon(theme string) {
	hwnd := nexoWindow()
	for range 40 {
		if hwnd != 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
		hwnd = nexoWindow()
	}
	if hwnd == 0 {
		return
	}
	dpi := 96
	if procGetDpi.Find() == nil {
		if d, _, _ := procGetDpi.Call(hwnd); d != 0 {
			dpi = int(d)
		}
	}
	const wmSetIcon = 0x0080
	for kind, base := range []int{16, 32} { // ICON_SMALL, ICON_BIG
		size := base * dpi / 96
		img, err := drawLogo(theme, size)
		if err != nil {
			return
		}
		var buf bytes.Buffer
		if png.Encode(&buf, img) != nil {
			return
		}
		b := buf.Bytes()
		icon, _, _ := procCreateIcon.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 1, 0x00030000, uintptr(size), uintptr(size), 0)
		if icon != 0 {
			// The icon it replaces is a few KB and may belong to Wails, so it is left alone.
			procSendMessage.Call(hwnd, wmSetIcon, uintptr(kind), icon)
		}
	}
}
