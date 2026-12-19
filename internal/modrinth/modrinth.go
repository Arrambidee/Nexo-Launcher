// Package modrinth talks to the Modrinth API v2 (https://docs.modrinth.com).
package modrinth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/httpx"
)

// BaseURL can be changed in tests.
var BaseURL = "https://api.modrinth.com/v2"

// SearchParams filters a search. Empty fields are not filtered.
type SearchParams struct {
	Query       string
	ProjectType string // mod, modpack, resourcepack, shader
	GameVersion string
	Loader      string // fabric, forge, quilt, neoforge
	Offset      int
	Limit       int
}

// Hit is one search result.
type Hit struct {
	ProjectID   string   `json:"project_id"`
	Slug        string   `json:"slug"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Author      string   `json:"author"`
	Downloads   int64    `json:"downloads"`
	IconURL     string   `json:"icon_url"`
	ProjectType string   `json:"project_type"`
	Categories  []string `json:"categories"`
	Versions    []string `json:"versions"`
}

// URL is the public page of the project.
func (h Hit) URL() string { return ProjectURL(h.ProjectType, h.Slug) }

// ProjectURL builds https://modrinth.com/<type>/<slug>.
func ProjectURL(projectType, slug string) string {
	if projectType == "" {
		projectType = "project"
	}
	return "https://modrinth.com/" + projectType + "/" + slug
}

// SearchResult is the search response.
type SearchResult struct {
	Hits      []Hit `json:"hits"`
	Offset    int   `json:"offset"`
	Limit     int   `json:"limit"`
	TotalHits int   `json:"total_hits"`
}

// Facets builds the facets JSON: AND of OR-groups.
func Facets(p SearchParams) string {
	var groups [][]string
	if p.ProjectType != "" {
		groups = append(groups, []string{"project_type:" + p.ProjectType})
	}
	if p.GameVersion != "" {
		groups = append(groups, []string{"versions:" + p.GameVersion})
	}
	// Loaders only make sense for mods and modpacks.
	if p.Loader != "" && p.Loader != "vanilla" && (p.ProjectType == "mod" || p.ProjectType == "modpack" || p.ProjectType == "") {
		groups = append(groups, []string{"categories:" + p.Loader})
	}
	if len(groups) == 0 {
		return ""
	}
	b, _ := json.Marshal(groups)
	return string(b)
}

// SearchURL builds the full search URL.
func SearchURL(p SearchParams) string {
	q := url.Values{}
	q.Set("query", p.Query)
	if f := Facets(p); f != "" {
		q.Set("facets", f)
	}
	limit := p.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	q.Set("limit", strconv.Itoa(limit))
	if p.Offset > 0 {
		q.Set("offset", strconv.Itoa(p.Offset))
	}
	if p.Query == "" {
		q.Set("index", "downloads")
	}
	return BaseURL + "/search?" + q.Encode()
}

// Search runs a project search.
func Search(ctx context.Context, p SearchParams) (*SearchResult, error) {
	var res SearchResult
	if err := httpx.GetJSON(ctx, SearchURL(p), nil, &res); err != nil {
		return nil, fmt.Errorf("modrinth search: %w", err)
	}
	return &res, nil
}

// Project is the full project record.
type Project struct {
	ID           string   `json:"id"`
	Slug         string   `json:"slug"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	ProjectType  string   `json:"project_type"`
	IconURL      string   `json:"icon_url"`
	Downloads    int64    `json:"downloads"`
	Team         string   `json:"team"`
	Loaders      []string `json:"loaders"`
	GameVersions []string `json:"game_versions"`
	ClientSide   string   `json:"client_side"` // required, optional or unsupported
	ServerSide   string   `json:"server_side"`
	// Extra fields used by the in-app project page.
	Body       string    `json:"body"`
	Categories []string  `json:"categories"`
	Followers  int       `json:"followers"`
	Updated    time.Time `json:"updated"`
	License    *struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"license"`
	IssuesURL  string         `json:"issues_url"`
	SourceURL  string         `json:"source_url"`
	WikiURL    string         `json:"wiki_url"`
	DiscordURL string         `json:"discord_url"`
	Gallery    []GalleryImage `json:"gallery"`
}

// GetProject fetches a project by id or slug.
func GetProject(ctx context.Context, idOrSlug string) (*Project, error) {
	var p Project
	if err := httpx.GetJSON(ctx, BaseURL+"/project/"+url.PathEscape(idOrSlug), nil, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// GetProjects fetches many projects at once.
func GetProjects(ctx context.Context, ids []string) ([]Project, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	b, _ := json.Marshal(ids)
	var out []Project
	err := httpx.GetJSON(ctx, BaseURL+"/projects?ids="+url.QueryEscape(string(b)), nil, &out)
	return out, err
}

// File is one downloadable file of a version.
type File struct {
	URL      string            `json:"url"`
	Filename string            `json:"filename"`
	Primary  bool              `json:"primary"`
	Size     int64             `json:"size"`
	Hashes   map[string]string `json:"hashes"` // sha1, sha512
}

// Dependency of a version.
type Dependency struct {
	VersionID      string `json:"version_id"`
	ProjectID      string `json:"project_id"`
	FileName       string `json:"file_name"`
	DependencyType string `json:"dependency_type"` // required, optional, incompatible, embedded
}

// Version is one release of a project.
type Version struct {
	ID            string       `json:"id"`
	ProjectID     string       `json:"project_id"`
	Name          string       `json:"name"`
	VersionNumber string       `json:"version_number"`
	VersionType   string       `json:"version_type"` // release, beta, alpha
	GameVersions  []string     `json:"game_versions"`
	Loaders       []string     `json:"loaders"`
	DatePublished time.Time    `json:"date_published"`
	Files         []File       `json:"files"`
	Dependencies  []Dependency `json:"dependencies"`
}

// PrimaryFile returns the primary file (or the first one).
func (v Version) PrimaryFile() (File, bool) {
	for _, f := range v.Files {
		if f.Primary {
			return f, true
		}
	}
	if len(v.Files) > 0 {
		return v.Files[0], true
	}
	return File{}, false
}

// VersionsURL builds the URL listing versions filtered by loader and game version.
func VersionsURL(projectID, loader, gameVersion string) string {
	q := url.Values{}
	if loader != "" && loader != "vanilla" {
		b, _ := json.Marshal([]string{loader})
		q.Set("loaders", string(b))
	}
	if gameVersion != "" {
		b, _ := json.Marshal([]string{gameVersion})
		q.Set("game_versions", string(b))
	}
	u := BaseURL + "/project/" + url.PathEscape(projectID) + "/version"
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	return u
}

// GetVersions lists a project's versions (newest first) matching loader and game version.
func GetVersions(ctx context.Context, projectID, loader, gameVersion string) ([]Version, error) {
	var out []Version
	if err := httpx.GetJSON(ctx, VersionsURL(projectID, loader, gameVersion), nil, &out); err != nil {
		return nil, fmt.Errorf("modrinth versions: %w", err)
	}
	return out, nil
}

// GetVersion fetches one version by id.
func GetVersion(ctx context.Context, id string) (*Version, error) {
	var v Version
	if err := httpx.GetJSON(ctx, BaseURL+"/version/"+url.PathEscape(id), nil, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// VersionsFromHashes identifies files by hash (sha1 or sha512).
// The result maps each found hash to its version.
func VersionsFromHashes(ctx context.Context, hashes []string, algorithm string) (map[string]Version, error) {
	if len(hashes) == 0 {
		return map[string]Version{}, nil
	}
	body, _ := json.Marshal(map[string]any{"hashes": hashes, "algorithm": algorithm})
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, BaseURL+"/version_files", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	out := map[string]Version{}
	if err := httpx.Do(req, &out); err != nil {
		return nil, fmt.Errorf("modrinth version_files: %w", err)
	}
	return out, nil
}

// LatestVersionsFromHashes asks for the newest compatible version of each file (for updates).
func LatestVersionsFromHashes(ctx context.Context, hashes []string, algorithm, loader, gameVersion string) (map[string]Version, error) {
	if len(hashes) == 0 {
		return map[string]Version{}, nil
	}
	payload := map[string]any{"hashes": hashes, "algorithm": algorithm}
	if loader != "" && loader != "vanilla" {
		payload["loaders"] = []string{loader}
	}
	if gameVersion != "" {
		payload["game_versions"] = []string{gameVersion}
	}
	body, _ := json.Marshal(payload)
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, BaseURL+"/version_files/update", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	out := map[string]Version{}
	if err := httpx.Do(req, &out); err != nil {
		return nil, fmt.Errorf("modrinth version_files/update: %w", err)
	}
	return out, nil
}

// TeamMember of a project team.
type TeamMember struct {
	User struct {
		Username string `json:"username"`
	} `json:"user"`
	Role string `json:"role"`
}

// GetTeam lists the members of a team.
func GetTeam(ctx context.Context, teamID string) ([]TeamMember, error) {
	var out []TeamMember
	err := httpx.GetJSON(ctx, BaseURL+"/team/"+url.PathEscape(teamID)+"/members", nil, &out)
	return out, err
}

// GalleryImage is one picture of a project's gallery.
type GalleryImage struct {
	URL         string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Featured    bool   `json:"featured"`
	Ordering    int    `json:"ordering"`
}
