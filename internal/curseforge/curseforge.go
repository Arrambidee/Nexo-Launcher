// Package curseforge talks to the CurseForge API v1 (https://docs.curseforge.com).
// The API key comes from the user's settings and is never logged.
package curseforge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/httpx"
)

// BaseURL can be changed in tests.
var BaseURL = "https://api.curseforge.com/v1"

// Minecraft constants.
const (
	GameID            = 432
	ClassMods         = 6
	ClassModpacks     = 4471
	ClassResourcePack = 12
	ClassShaders      = 6552
	ClassDatapacks    = 6945
)

// Relation types of file dependencies.
const (
	RelEmbeddedLibrary    = 1
	RelOptionalDependency = 2
	RelRequiredDependency = 3
	RelTool               = 4
	RelIncompatible       = 5
	RelInclude            = 6
)

// ErrNoKey is returned when no API key is configured.
var ErrNoKey = errors.New("no CurseForge API key configured")

// ClassIDFor maps a Nexo project type to a CurseForge class id.
func ClassIDFor(projectType string) int {
	switch projectType {
	case "modpack":
		return ClassModpacks
	case "resourcepack":
		return ClassResourcePack
	case "shader":
		return ClassShaders
	case "datapack":
		return ClassDatapacks
	default:
		return ClassMods
	}
}

// ProjectTypeFor maps a class id back to a Nexo project type.
func ProjectTypeFor(classID int) string {
	switch classID {
	case ClassModpacks:
		return "modpack"
	case ClassResourcePack:
		return "resourcepack"
	case ClassShaders:
		return "shader"
	case ClassDatapacks:
		return "datapack"
	default:
		return "mod"
	}
}

// LoaderType maps a loader name to CurseForge's modLoaderType (0 = any).
func LoaderType(loader string) int {
	switch strings.ToLower(loader) {
	case "forge":
		return 1
	case "fabric":
		return 4
	case "quilt":
		return 5
	case "neoforge":
		return 6
	default:
		return 0
	}
}

// LoaderName maps a modLoaderType back to a loader name.
func LoaderName(t int) string {
	switch t {
	case 1:
		return "forge"
	case 4:
		return "fabric"
	case 5:
		return "quilt"
	case 6:
		return "neoforge"
	default:
		return ""
	}
}

// Client is a CurseForge client bound to one key, or to a proxy that adds the key
// itself (then Key is empty and the key never ships in Nexo).
type Client struct {
	Key  string
	Base string // API base URL; empty means BaseURL
}

// NewProxy returns a client that sends requests, without any key, to a proxy
// (Nexo's Cloudflare Worker, see proxy/) that forwards them with the key.
func NewProxy(base string) *Client {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if !strings.HasPrefix(base, "https://") && !strings.HasPrefix(base, "http://127.0.0.1") && !strings.HasPrefix(base, "http://localhost") {
		return nil
	}
	return &Client{Base: base}
}

func (c *Client) base() string {
	if c.Base != "" {
		return c.Base
	}
	return BaseURL
}

// New returns a client, or nil when there is no key.
func New(key string) *Client {
	if strings.TrimSpace(key) == "" {
		return nil
	}
	return &Client{Key: strings.TrimSpace(key)}
}

func (c *Client) headers() map[string]string {
	if c.Key == "" {
		return nil // proxy mode: the proxy adds the key
	}
	return map[string]string{"x-api-key": c.Key}
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	if c == nil {
		return ErrNoKey
	}
	return httpx.GetJSON(ctx, c.base()+path, c.headers(), out)
}

func (c *Client) post(ctx context.Context, path string, payload, out any) error {
	if c == nil {
		return ErrNoKey
	}
	body, _ := json.Marshal(payload)
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base()+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Key != "" {
		req.Header.Set("x-api-key", c.Key)
	}
	return httpx.Do(req, out)
}

// Author of a mod.
type Author struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

// FileIndex is a short pointer to a recent file.
type FileIndex struct {
	GameVersion string `json:"gameVersion"`
	FileID      int    `json:"fileId"`
	Filename    string `json:"filename"`
	ReleaseType int    `json:"releaseType"`
	ModLoader   *int   `json:"modLoader"`
}

// Mod is a CurseForge project.
type Mod struct {
	ID                   int     `json:"id"`
	Name                 string  `json:"name"`
	Slug                 string  `json:"slug"`
	Summary              string  `json:"summary"`
	DownloadCount        float64 `json:"downloadCount"`
	ClassID              int     `json:"classId"`
	AllowModDistribution *bool   `json:"allowModDistribution"`
	Links                struct {
		WebsiteURL string `json:"websiteUrl"`
		WikiURL    string `json:"wikiUrl"`
		IssuesURL  string `json:"issuesUrl"`
		SourceURL  string `json:"sourceUrl"`
	} `json:"links"`
	Logo *struct {
		ThumbnailURL string `json:"thumbnailUrl"`
		URL          string `json:"url"`
	} `json:"logo"`
	Authors            []Author    `json:"authors"`
	LatestFilesIndexes []FileIndex `json:"latestFilesIndexes"`
	// Extra fields used by the in-app project page.
	Screenshots []struct {
		Title        string `json:"title"`
		Description  string `json:"description"`
		URL          string `json:"url"`
		ThumbnailURL string `json:"thumbnailUrl"`
	} `json:"screenshots"`
	Categories []struct {
		Name string `json:"name"`
	} `json:"categories"`
	DateModified  time.Time `json:"dateModified"`
	ThumbsUpCount int       `json:"thumbsUpCount"`
}

// AuthorNames joins the author names.
func (m Mod) AuthorNames() string {
	names := make([]string, 0, len(m.Authors))
	for _, a := range m.Authors {
		names = append(names, a.Name)
	}
	return strings.Join(names, ", ")
}

// IconURL returns the thumbnail.
func (m Mod) IconURL() string {
	if m.Logo == nil {
		return ""
	}
	if m.Logo.ThumbnailURL != "" {
		return m.Logo.ThumbnailURL
	}
	return m.Logo.URL
}

// PageURL is the public project page.
func (m Mod) PageURL() string {
	if m.Links.WebsiteURL != "" {
		return m.Links.WebsiteURL
	}
	return "https://www.curseforge.com/minecraft/" + classPath(m.ClassID) + "/" + m.Slug
}

func classPath(classID int) string {
	switch classID {
	case ClassModpacks:
		return "modpacks"
	case ClassResourcePack:
		return "texture-packs"
	case ClassShaders:
		return "shaders"
	case ClassDatapacks:
		return "data-packs"
	default:
		return "mc-mods"
	}
}

// DistributionAllowed reports whether third-party apps may download this mod's files.
// A missing value is treated as allowed; the per-file downloadUrl is checked too.
func (m Mod) DistributionAllowed() bool {
	return m.AllowModDistribution == nil || *m.AllowModDistribution
}

// SearchParams filters a search.
type SearchParams struct {
	Query       string
	ProjectType string
	GameVersion string
	Loader      string
	Offset      int
	Limit       int
}

// SearchPath builds the /mods/search path with query string.
func SearchPath(p SearchParams) string {
	q := url.Values{}
	q.Set("gameId", strconv.Itoa(GameID))
	q.Set("classId", strconv.Itoa(ClassIDFor(p.ProjectType)))
	if p.Query != "" {
		q.Set("searchFilter", p.Query)
	}
	if p.GameVersion != "" {
		q.Set("gameVersion", p.GameVersion)
	}
	if lt := LoaderType(p.Loader); lt != 0 && (p.ProjectType == "mod" || p.ProjectType == "modpack" || p.ProjectType == "") {
		q.Set("modLoaderType", strconv.Itoa(lt))
	}
	limit := p.Limit
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	q.Set("pageSize", strconv.Itoa(limit))
	if p.Offset > 0 {
		q.Set("index", strconv.Itoa(p.Offset))
	}
	q.Set("sortField", "2") // popularity
	q.Set("sortOrder", "desc")
	return "/mods/search?" + q.Encode()
}

// SearchResult is the search response.
type SearchResult struct {
	Data       []Mod `json:"data"`
	Pagination struct {
		Index       int `json:"index"`
		PageSize    int `json:"pageSize"`
		ResultCount int `json:"resultCount"`
		TotalCount  int `json:"totalCount"`
	} `json:"pagination"`
}

// Search runs a mod search.
func (c *Client) Search(ctx context.Context, p SearchParams) (*SearchResult, error) {
	var res SearchResult
	if err := c.get(ctx, SearchPath(p), &res); err != nil {
		return nil, fmt.Errorf("curseforge search: %w", err)
	}
	return &res, nil
}

// GetMod fetches one mod.
func (c *Client) GetMod(ctx context.Context, id int) (*Mod, error) {
	var res struct {
		Data Mod `json:"data"`
	}
	if err := c.get(ctx, "/mods/"+strconv.Itoa(id), &res); err != nil {
		return nil, err
	}
	return &res.Data, nil
}

// GetMods fetches many mods at once.
func (c *Client) GetMods(ctx context.Context, ids []int) ([]Mod, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var res struct {
		Data []Mod `json:"data"`
	}
	err := c.post(ctx, "/mods", map[string]any{"modIds": ids}, &res)
	return res.Data, err
}

// FileHash is a file hash (algo 1 = sha1, 2 = md5).
type FileHash struct {
	Value string `json:"value"`
	Algo  int    `json:"algo"`
}

// FileDependency of a file.
type FileDependency struct {
	ModID        int `json:"modId"`
	RelationType int `json:"relationType"`
}

// File is one file of a mod.
type File struct {
	ID              int              `json:"id"`
	ModID           int              `json:"modId"`
	DisplayName     string           `json:"displayName"`
	FileName        string           `json:"fileName"`
	ReleaseType     int              `json:"releaseType"` // 1 release, 2 beta, 3 alpha
	FileDate        time.Time        `json:"fileDate"`
	FileLength      int64            `json:"fileLength"`
	DownloadURL     string           `json:"downloadUrl"`
	GameVersions    []string         `json:"gameVersions"`
	Dependencies    []FileDependency `json:"dependencies"`
	Hashes          []FileHash       `json:"hashes"`
	FileFingerprint uint32           `json:"fileFingerprint"`
	IsAvailable     bool             `json:"isAvailable"`
}

// SHA1 returns the file's sha1, if listed.
func (f File) SHA1() string {
	for _, h := range f.Hashes {
		if h.Algo == 1 {
			return h.Value
		}
	}
	return ""
}

// Downloadable reports whether Nexo may download this file directly.
func (f File) Downloadable() bool { return f.DownloadURL != "" }

// Supports reports whether the file lists the game version and loader.
// CurseForge mixes versions and loader names in gameVersions.
func (f File) Supports(gameVersion, loader string) bool {
	return fileSupports(f.GameVersions, gameVersion, loader)
}

func fileSupports(tags []string, gameVersion, loader string) bool {
	okVersion := gameVersion == ""
	okLoader := loader == "" || loader == "vanilla"
	for _, t := range tags {
		if gameVersion != "" && t == gameVersion {
			okVersion = true
		}
		if !okLoader && strings.EqualFold(t, loader) {
			okLoader = true
		}
	}
	return okVersion && okLoader
}

// FilesPath builds the files listing path.
func FilesPath(modID int, gameVersion, loader string, index int) string {
	q := url.Values{}
	if gameVersion != "" {
		q.Set("gameVersion", gameVersion)
	}
	if lt := LoaderType(loader); lt != 0 {
		q.Set("modLoaderType", strconv.Itoa(lt))
	}
	q.Set("pageSize", "50")
	if index > 0 {
		q.Set("index", strconv.Itoa(index))
	}
	return "/mods/" + strconv.Itoa(modID) + "/files?" + q.Encode()
}

// GetFiles lists files of a mod (newest first) for a game version and loader.
func (c *Client) GetFiles(ctx context.Context, modID int, gameVersion, loader string) ([]File, error) {
	var res struct {
		Data []File `json:"data"`
	}
	if err := c.get(ctx, FilesPath(modID, gameVersion, loader, 0), &res); err != nil {
		return nil, fmt.Errorf("curseforge files: %w", err)
	}
	return res.Data, nil
}

// GetFile fetches one file.
func (c *Client) GetFile(ctx context.Context, modID, fileID int) (*File, error) {
	var res struct {
		Data File `json:"data"`
	}
	if err := c.get(ctx, fmt.Sprintf("/mods/%d/files/%d", modID, fileID), &res); err != nil {
		return nil, err
	}
	return &res.Data, nil
}

// GetFilesByID fetches many files at once.
func (c *Client) GetFilesByID(ctx context.Context, fileIDs []int) ([]File, error) {
	if len(fileIDs) == 0 {
		return nil, nil
	}
	var res struct {
		Data []File `json:"data"`
	}
	err := c.post(ctx, "/mods/files", map[string]any{"fileIds": fileIDs}, &res)
	return res.Data, err
}

// FingerprintMatch is one exact match from the fingerprint lookup.
type FingerprintMatch struct {
	ID          int    `json:"id"`
	File        File   `json:"file"`
	LatestFiles []File `json:"latestFiles"`
}

// MatchFingerprints identifies files by their murmur2 fingerprint.
func (c *Client) MatchFingerprints(ctx context.Context, fps []uint32) ([]FingerprintMatch, error) {
	if len(fps) == 0 {
		return nil, nil
	}
	var res struct {
		Data struct {
			ExactMatches []FingerprintMatch `json:"exactMatches"`
		} `json:"data"`
	}
	if err := c.post(ctx, "/fingerprints/"+strconv.Itoa(GameID), map[string]any{"fingerprints": fps}, &res); err != nil {
		return nil, fmt.Errorf("curseforge fingerprints: %w", err)
	}
	return res.Data.ExactMatches, nil
}

// PickLatest returns the newest file matching version and loader, preferring releases.
func PickLatest(files []File, gameVersion, loader string) (File, bool) {
	var best File
	found := false
	for _, f := range files {
		if !f.Supports(gameVersion, loader) {
			continue
		}
		if !found || better(f, best) {
			best, found = f, true
		}
	}
	return best, found
}

func better(a, b File) bool {
	ra, rb := a.ReleaseType == 1, b.ReleaseType == 1
	if ra != rb {
		return ra
	}
	return a.FileDate.After(b.FileDate)
}

// GetDescription returns the mod's full description (HTML written by the author).
func (c *Client) GetDescription(ctx context.Context, id int) (string, error) {
	var res struct {
		Data string `json:"data"`
	}
	if err := c.get(ctx, "/mods/"+strconv.Itoa(id)+"/description", &res); err != nil {
		return "", fmt.Errorf("curseforge description: %w", err)
	}
	return res.Data, nil
}
