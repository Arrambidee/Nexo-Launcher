// Package projectpage builds the in-app page of a Modrinth and/or CurseForge project:
// description, gallery, details, links and versions, always crediting the original page.
package projectpage

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
)

// MaxVersions is how many versions per site the page lists (newest first).
const MaxVersions = 60

// Image is one gallery picture.
type Image struct {
	URL         string `json:"url"`
	Thumb       string `json:"thumb"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Link is a labeled outside link (source code, issues, wiki, Discord).
type Link struct {
	Kind string `json:"kind"` // source, issues, wiki, discord, website
	URL  string `json:"url"`
}

// Version is one installable file of the project.
type Version struct {
	ID           string    `json:"id"` // Modrinth version id or CurseForge file id
	Source       string    `json:"source"`
	Name         string    `json:"name"`
	Number       string    `json:"number"`
	Type         string    `json:"type"` // release, beta, alpha
	Date         time.Time `json:"date"`
	GameVersions []string  `json:"gameVersions"`
	Loaders      []string  `json:"loaders"`
	// Allowed is false for CurseForge files the author keeps to CurseForge's own site.
	Allowed bool `json:"allowed"`
}

// Page is everything the project page shows.
type Page struct {
	// Description: Markdown from Modrinth, or HTML from CurseForge (the UI cleans both).
	Markdown      string    `json:"markdown"`
	HTML          string    `json:"html"`
	BodySource    string    `json:"bodySource"`
	Gallery       []Image   `json:"gallery"`
	Links         []Link    `json:"links"`
	Categories    []string  `json:"categories"`
	License       string    `json:"license"`
	Followers     int       `json:"followers"`
	Updated       time.Time `json:"updated"`
	ClientSide    string    `json:"clientSide"` // required, optional, unsupported, or ""
	ServerSide    string    `json:"serverSide"`
	Versions      []Version `json:"versions"`
	ModrinthURL   string    `json:"modrinthUrl"`
	CurseForgeURL string    `json:"curseforgeUrl"`
}

// Input is what was fetched; any part may be missing.
type Input struct {
	MR         *modrinth.Project
	MRVersions []modrinth.Version
	CF         *curseforge.Mod
	CFHTML     string
	CFFiles    []curseforge.File
}

var mcVersion = regexp.MustCompile(`^\d+(\.\d+)*(-(pre|rc)\d+)?$|^\d\dw\d\d[a-z]$`)

// cfTags splits CurseForge's mixed gameVersions list into Minecraft versions and loaders.
func cfTags(tags []string) (versions, loaders []string) {
	for _, t := range tags {
		switch l := strings.ToLower(strings.ReplaceAll(t, " ", "")); l {
		case "fabric", "forge", "neoforge", "quilt":
			loaders = append(loaders, l)
		default:
			if mcVersion.MatchString(t) {
				versions = append(versions, t)
			}
		}
	}
	return versions, loaders
}

func cfType(rt int) string {
	switch rt {
	case 2:
		return "beta"
	case 3:
		return "alpha"
	}
	return "release"
}

func addLink(out []Link, kind, u string) []Link {
	if strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") {
		for _, l := range out {
			if l.URL == u {
				return out
			}
		}
		out = append(out, Link{Kind: kind, URL: u})
	}
	return out
}

// Build merges what each site gave. Modrinth's text and details win when both exist.
func Build(in Input) Page {
	var p Page
	cats := map[string]bool{}
	addCat := func(c string) {
		c = strings.TrimSpace(c)
		if c != "" && !cats[strings.ToLower(c)] {
			cats[strings.ToLower(c)] = true
			p.Categories = append(p.Categories, c)
		}
	}
	if m := in.MR; m != nil {
		p.ModrinthURL = modrinth.ProjectURL(m.ProjectType, m.Slug)
		p.Markdown = m.Body
		if m.Body != "" {
			p.BodySource = "modrinth"
		}
		gal := append([]modrinth.GalleryImage(nil), m.Gallery...)
		sort.SliceStable(gal, func(i, j int) bool {
			if gal[i].Featured != gal[j].Featured {
				return gal[i].Featured
			}
			return gal[i].Ordering < gal[j].Ordering
		})
		for _, g := range gal {
			p.Gallery = append(p.Gallery, Image{URL: g.URL, Thumb: g.URL, Title: g.Title, Description: g.Description})
		}
		for _, c := range m.Categories {
			addCat(c)
		}
		if m.License != nil {
			p.License = m.License.Name
			if p.License == "" {
				p.License = m.License.ID
			}
		}
		p.Followers, p.Updated = m.Followers, m.Updated
		p.ClientSide, p.ServerSide = m.ClientSide, m.ServerSide
		p.Links = addLink(p.Links, "source", m.SourceURL)
		p.Links = addLink(p.Links, "issues", m.IssuesURL)
		p.Links = addLink(p.Links, "wiki", m.WikiURL)
		p.Links = addLink(p.Links, "discord", m.DiscordURL)
		for i, v := range in.MRVersions {
			if i >= MaxVersions {
				break
			}
			p.Versions = append(p.Versions, Version{
				ID: v.ID, Source: "modrinth", Name: v.Name, Number: v.VersionNumber, Type: v.VersionType,
				Date: v.DatePublished, GameVersions: v.GameVersions, Loaders: v.Loaders, Allowed: true,
			})
		}
	}
	if m := in.CF; m != nil {
		p.CurseForgeURL = m.PageURL()
		if p.BodySource == "" && in.CFHTML != "" {
			p.HTML, p.BodySource = in.CFHTML, "curseforge"
		}
		if len(p.Gallery) == 0 {
			for _, s := range m.Screenshots {
				p.Gallery = append(p.Gallery, Image{URL: s.URL, Thumb: s.ThumbnailURL, Title: s.Title, Description: s.Description})
			}
		}
		for _, c := range m.Categories {
			addCat(c.Name)
		}
		if p.Updated.IsZero() {
			p.Updated = m.DateModified
		}
		p.Links = addLink(p.Links, "source", m.Links.SourceURL)
		p.Links = addLink(p.Links, "issues", m.Links.IssuesURL)
		p.Links = addLink(p.Links, "wiki", m.Links.WikiURL)
		allowed := m.DistributionAllowed()
		for i, f := range in.CFFiles {
			if i >= MaxVersions {
				break
			}
			vs, ls := cfTags(f.GameVersions)
			p.Versions = append(p.Versions, Version{
				ID: strconv.Itoa(f.ID), Source: "curseforge", Name: f.DisplayName, Number: f.FileName, Type: cfType(f.ReleaseType),
				Date: f.FileDate, GameVersions: vs, Loaders: ls, Allowed: allowed && f.Downloadable(),
			})
		}
	}
	sort.SliceStable(p.Versions, func(i, j int) bool { return p.Versions[i].Date.After(p.Versions[j].Date) })
	return p
}
