package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Block textures for the default instance pictures. They are read at runtime from the
// Minecraft client jar the user already downloaded (Nexo's cache or the official launcher's
// folder), so Nexo itself never ships or redistributes any Mojang file.

var (
	texMu    sync.Mutex
	texCache = map[string]string{} // name -> data URL
)

// textureTint colors grayscale textures the way the game does for plains biomes.
var textureTint = map[string]color.NRGBA{
	"grass_block_top": {0x91, 0xbd, 0x59, 0xff},
	"oak_leaves":      {0x77, 0xab, 0x2f, 0xff},
}

// GetBlockTextures returns PNG data URLs for the requested block textures
// (names like "crafting_table_front"). Missing ones are left out; an empty map means
// no Minecraft jar is downloaded yet.
func (a *App) GetBlockTextures(names []string) map[string]string {
	out := map[string]string{}
	texMu.Lock()
	defer texMu.Unlock()
	var missing []string
	for _, n := range names {
		if v, ok := texCache[n]; ok {
			out[n] = v
			continue
		}
		missing = append(missing, n)
	}
	if len(missing) == 0 {
		return out
	}
	jar := a.findClientJar()
	if jar == "" {
		return out // try again later, once a game is downloaded
	}
	zr, err := zip.OpenReader(jar)
	if err != nil {
		return out
	}
	defer zr.Close()
	files := map[string]*zip.File{}
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, "assets/minecraft/textures/block/") {
			files[strings.TrimSuffix(filepath.Base(f.Name), ".png")] = f
		}
	}
	for _, n := range missing {
		url := ""
		if f := files[n]; f != nil {
			url = readTexture(f, n)
		}
		if url != "" { // what this game lacks is looked for again after the next download
			texCache[n] = url
			out[n] = url
		}
	}
	return out
}

// readTexture loads one 16x16 frame (animated textures are vertical strips) as a data URL.
func readTexture(f *zip.File, name string) string {
	rc, err := f.Open()
	if err != nil {
		return ""
	}
	defer rc.Close()
	b, err := io.ReadAll(io.LimitReader(rc, 1<<20))
	if err != nil {
		return ""
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return ""
	}
	w := img.Bounds().Dx()
	if w == 0 || w > 64 {
		return ""
	}
	frame := image.NewNRGBA(image.Rect(0, 0, w, w))
	tint, tinted := textureTint[name]
	for y := 0; y < w; y++ {
		for x := 0; x < w; x++ {
			c := color.NRGBAModel.Convert(img.At(img.Bounds().Min.X+x, img.Bounds().Min.Y+y)).(color.NRGBA)
			if tinted {
				c.R = uint8(int(c.R) * int(tint.R) / 255)
				c.G = uint8(int(c.G) * int(tint.G) / 255)
				c.B = uint8(int(c.B) * int(tint.B) / 255)
			}
			frame.SetNRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, frame); err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// findClientJar picks the vanilla client jar on this PC that has the most of the textures Nexo
// uses (see bestJar).
func (a *App) findClientJar() string {
	type cand struct {
		path string
		mod  int64
	}
	var cands []cand
	for _, root := range []string{a.cfg.CacheDir(), a.launcherDir()} {
		if root == "" {
			continue
		}
		matches, _ := filepath.Glob(filepath.Join(root, "versions", "*", "*.jar"))
		for _, m := range matches {
			st, err := os.Stat(m)
			// Loader "versions" have no real jar; the vanilla client is well over 5 MB.
			if err != nil || st.Size() < 5<<20 {
				continue
			}
			cands = append(cands, cand{m, st.ModTime().UnixNano()})
		}
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].mod > cands[j].mod })
	paths := make([]string, len(cands))
	for i, c := range cands {
		paths[i] = c.path
	}
	return bestJar(paths)
}

// bestJar returns the jar with the most of the textures in gameArt, the first one on a tie:
// an old Minecraft has no deepslate, for example. Jars without block textures don't count.
func bestJar(paths []string) string {
	best, most := "", -1
	for _, path := range paths {
		zr, err := zip.OpenReader(path)
		if err != nil {
			continue
		}
		has := map[string]bool{}
		for _, f := range zr.File {
			if name, ok := strings.CutPrefix(f.Name, "assets/minecraft/textures/"); ok {
				has[name] = true
			}
		}
		zr.Close()
		if !has["block/stone.png"] {
			continue
		}
		n := 0
		for _, options := range gameArt {
			for _, p := range options {
				if has[p] {
					n++
					break
				}
			}
		}
		if n > most {
			best, most = path, n
		}
		if n == len(gameArt) {
			break
		}
	}
	return best
}
