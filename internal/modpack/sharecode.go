package modpack

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/Arrambidee/nexo-launcher/internal/httpx"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
)

// ---------- Nexo share codes ----------
//
// A Nexo share code is the instance's list of mods written as references (Modrinth version
// ids, CurseForge file ids) and squeezed into one line of text. Nothing is uploaded anywhere
// and no mod files are inside, so it respects every author's distribution choice: whoever
// pastes it downloads each mod from Modrinth or CurseForge. Settings/config files are not
// included (too big for a code); use Export for those.

// SharePrefix starts every Nexo share code.
const SharePrefix = "NEXO-"

// ShareItem is one mod, resource pack or shader in a share code.
type ShareItem struct {
	Source    string // instance.SourceModrinth or instance.SourceCurseForge
	ProjectID string
	VersionID string // Modrinth version id or CurseForge file id
	Type      string // mod, resourcepack, shader
}

// Share is what a share code carries.
type Share struct {
	Name          string
	GameVersion   string
	Loader        string
	LoaderVersion string
	Items         []ShareItem
}

// wire is the compact JSON inside the code.
type wireShare struct {
	V  int        `json:"v"`
	N  string     `json:"n,omitempty"`
	MC string     `json:"mc"`
	L  string     `json:"l,omitempty"`
	LV string     `json:"lv,omitempty"`
	M  [][]string `json:"m,omitempty"` // Modrinth: [project, version] or [project, version, type]
	C  [][]string `json:"c,omitempty"` // CurseForge: [project, file] or [project, file, type]
}

var (
	ErrBadShareCode = errors.New("this is not a valid share code")
	reShareID       = regexp.MustCompile(`^[A-Za-z0-9]{1,32}$`)
	reCFCode        = regexp.MustCompile(`^[A-Za-z0-9_-]{4,40}$`)
)

// ShareFromInstance lists what an instance can share. Files added by hand (not from Modrinth
// or CurseForge) can't go in a code: their titles come back in skipped.
func ShareFromInstance(in *instance.Instance) (s Share, skipped []string) {
	s = Share{Name: in.Name, GameVersion: in.GameVersion, Loader: in.Loader, LoaderVersion: in.LoaderVersion}
	for _, c := range sortedContent(in) {
		if !c.Enabled {
			continue
		}
		if (c.Source == instance.SourceModrinth || c.Source == instance.SourceCurseForge) &&
			reShareID.MatchString(c.ProjectID) && reShareID.MatchString(c.VersionID) {
			s.Items = append(s.Items, ShareItem{Source: c.Source, ProjectID: c.ProjectID, VersionID: c.VersionID, Type: c.Type})
			continue
		}
		name := c.Title
		if name == "" {
			name = c.FileName
		}
		skipped = append(skipped, name)
	}
	return s, skipped
}

func typeTag(t string) []string {
	switch t {
	case "resourcepack":
		return []string{"r"}
	case "shader":
		return []string{"s"}
	}
	return nil
}

func tagType(tag string) string {
	switch tag {
	case "r":
		return "resourcepack"
	case "s":
		return "shader"
	}
	return "mod"
}

// EncodeShare turns a Share into a code like "NEXO-xxxx".
func EncodeShare(s Share) (string, error) {
	w := wireShare{V: 1, N: s.Name, MC: s.GameVersion, LV: s.LoaderVersion}
	if s.Loader != "" && s.Loader != "vanilla" {
		w.L = s.Loader
	}
	for _, it := range s.Items {
		row := append([]string{it.ProjectID, it.VersionID}, typeTag(it.Type)...)
		if it.Source == instance.SourceCurseForge {
			w.C = append(w.C, row)
		} else {
			w.M = append(w.M, row)
		}
	}
	raw, err := json.Marshal(w)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	fw, _ := flate.NewWriter(&buf, flate.BestCompression)
	fw.Write(raw)
	if err := fw.Close(); err != nil {
		return "", err
	}
	return SharePrefix + base64.RawURLEncoding.EncodeToString(buf.Bytes()), nil
}

// IsNexoCode reports whether text looks like a Nexo share code.
func IsNexoCode(text string) bool {
	return strings.HasPrefix(strings.ToUpper(cleanCode(text)), SharePrefix)
}

// cleanCode drops spaces and line breaks that chat apps add when pasting.
func cleanCode(text string) string {
	return strings.Join(strings.Fields(text), "")
}

// DecodeShare reads a Nexo share code.
func DecodeShare(code string) (Share, error) {
	code = cleanCode(code)
	if !IsNexoCode(code) {
		return Share{}, ErrBadShareCode
	}
	data, err := base64.RawURLEncoding.DecodeString(code[len(SharePrefix):])
	if err != nil {
		return Share{}, fmt.Errorf("%w (it may be cut off: copy the whole code)", ErrBadShareCode)
	}
	raw, err := io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(data)), 1<<20))
	if err != nil {
		return Share{}, fmt.Errorf("%w (it may be cut off: copy the whole code)", ErrBadShareCode)
	}
	var w wireShare
	if err := json.Unmarshal(raw, &w); err != nil || w.MC == "" {
		return Share{}, ErrBadShareCode
	}
	if w.V != 1 {
		return Share{}, errors.New("this code was made by a newer Nexo: update Nexo to open it")
	}
	s := Share{Name: w.N, GameVersion: w.MC, Loader: w.L, LoaderVersion: w.LV}
	if s.Loader == "" {
		s.Loader = "vanilla"
	}
	add := func(rows [][]string, source string) error {
		for _, r := range rows {
			if len(r) < 2 || !reShareID.MatchString(r[0]) || !reShareID.MatchString(r[1]) {
				return ErrBadShareCode
			}
			tag := ""
			if len(r) > 2 {
				tag = r[2]
			}
			s.Items = append(s.Items, ShareItem{Source: source, ProjectID: r[0], VersionID: r[1], Type: tagType(tag)})
		}
		return nil
	}
	if err := add(w.M, instance.SourceModrinth); err != nil {
		return Share{}, err
	}
	if err := add(w.C, instance.SourceCurseForge); err != nil {
		return Share{}, err
	}
	return s, nil
}

// WriteSharePack writes a share as a small .mrpack (no files, everything as references in
// nexo-external.json) so the normal pack import installs it.
func WriteSharePack(s Share, dest string) error {
	deps := map[string]string{"minecraft": s.GameVersion}
	if key, ok := mrLoaderKeys[s.Loader]; ok && s.LoaderVersion != "" {
		deps[key] = s.LoaderVersion
	}
	ix := MrIndex{FormatVersion: 1, Game: "minecraft", VersionID: "shared", Name: s.Name, Files: []MrFile{}, Dependencies: deps}
	var ext []External
	for _, it := range s.Items {
		e := External{Source: it.Source, ProjectID: it.ProjectID, VersionID: it.VersionID, Type: it.Type}
		if it.Source == instance.SourceCurseForge {
			e.Title, e.URL = "CurseForge project "+it.ProjectID, "https://www.curseforge.com/projects/"+it.ProjectID
		} else {
			e.Title, e.URL = "Modrinth project "+it.ProjectID, "https://modrinth.com/project/"+it.ProjectID
		}
		ext = append(ext, e)
	}
	return writeZip(dest, func(zw *zip.Writer) error {
		if err := writeJSON(zw, "modrinth.index.json", ix); err != nil {
			return err
		}
		return writeJSON(zw, ExternalName, ExternalList{Note: "From a Nexo share code", Items: ext})
	})
}

// ---------- CurseForge app profile codes ----------

// ErrCFCodeNotFound means CurseForge doesn't know the code (wrong, or older than 7 days).
var ErrCFCodeNotFound = errors.New("CurseForge doesn't know this code: check it, or ask for a new one (codes last 7 days)")

// LooksLikeCFCode reports whether text could be a CurseForge app profile code.
func LooksLikeCFCode(text string) bool {
	text = cleanCode(text)
	return !IsNexoCode(text) && reCFCode.MatchString(text)
}

// cfShareBase is where CurseForge resolves profile codes (a variable for tests).
var cfShareBase = "https://api.curseforge.com/v1/shared-profile/"

// ResolveCFCode asks CurseForge where the profile of a code is. CurseForge answers with a
// redirect to a .zip (a normal CurseForge modpack export) on its CDN.
func ResolveCFCode(ctx context.Context, code string) (string, error) {
	code = cleanCode(code)
	if !reCFCode.MatchString(code) {
		return "", ErrBadShareCode
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cfShareBase+url.PathEscape(code), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", httpx.UserAgent)
	client := &http.Client{Timeout: httpx.Client.Timeout, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
		return "", ErrCFCodeNotFound
	case resp.StatusCode < 300 || resp.StatusCode >= 400:
		return "", fmt.Errorf("CurseForge answered HTTP %d for this code", resp.StatusCode)
	}
	loc, err := resp.Request.URL.Parse(resp.Header.Get("Location"))
	if err != nil || resp.Header.Get("Location") == "" {
		return "", errors.New("CurseForge did not say where the profile is")
	}
	if !CFShareHost(loc.String()) {
		return "", fmt.Errorf("unexpected download address from CurseForge: %s", loc.Hostname())
	}
	return loc.String(), nil
}

// CFShareHost reports whether a shared profile may be downloaded from this URL.
func CFShareHost(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return h == "forgecdn.net" || strings.HasSuffix(h, ".forgecdn.net")
}

// DownloadCFShare downloads a shared CurseForge profile to dest (at most 300 MB) and makes
// sure manifest.json sits at the top of the zip.
func DownloadCFShare(ctx context.Context, link, dest string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", httpx.UserAgent)
	resp, err := httpx.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("downloading the shared profile: HTTP %d", resp.StatusCode)
	}
	const limit = 300 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return err
	}
	if len(data) > limit {
		return errors.New("the shared profile is too big")
	}
	data, err = FlattenManifest(data)
	if err != nil {
		return err
	}
	return os.WriteFile(dest, data, 0o644)
}

// FlattenManifest moves a zip's contents up one folder when manifest.json is not at the top
// but inside a single folder ("My pack/manifest.json").
func FlattenManifest(data []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("the shared profile is not a zip: %w", err)
	}
	prefix := ""
	found := 0
	for _, f := range zr.File {
		n := strings.ReplaceAll(f.Name, `\`, "/")
		if n == "manifest.json" {
			return data, nil
		}
		if strings.HasSuffix(n, "/manifest.json") && strings.Count(n, "/") == 1 {
			prefix = strings.TrimSuffix(n, "manifest.json")
			found++
		}
	}
	if found != 1 {
		return nil, errors.New("the shared profile has no manifest.json")
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range zr.File {
		n := strings.ReplaceAll(f.Name, `\`, "/")
		if !strings.HasPrefix(n, prefix) || n == prefix {
			continue
		}
		w, err := zw.CreateHeader(&zip.FileHeader{Name: strings.TrimPrefix(n, prefix), Method: zip.Deflate, Modified: f.Modified})
		if err != nil {
			return nil, err
		}
		if f.FileInfo().IsDir() {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return nil, err
		}
		_, err = io.Copy(w, r)
		r.Close()
		if err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
