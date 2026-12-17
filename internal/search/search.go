// Package search runs one query against Modrinth and CurseForge in parallel
// and merges the answers into one list.
package search

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
)

// Sources.
const (
	SourceModrinth   = "modrinth"
	SourceCurseForge = "curseforge"
	SourceBoth       = "both"
)

// Query is what the UI sends.
type Query struct {
	Text        string `json:"text"`
	ProjectType string `json:"projectType"`
	GameVersion string `json:"gameVersion"`
	Loader      string `json:"loader"`
	Page        int    `json:"page"`
}

// SourceRef points to the project on one platform.
type SourceRef struct {
	ID                  string `json:"id"`
	Slug                string `json:"slug"`
	URL                 string `json:"url"`
	Author              string `json:"author"`
	Downloads           int64  `json:"downloads"`
	DistributionAllowed bool   `json:"distributionAllowed"`
}

// Result is one merged entry.
type Result struct {
	Key         string     `json:"key"`
	Title       string     `json:"title"`
	Summary     string     `json:"summary"`
	Author      string     `json:"author"`
	IconURL     string     `json:"iconUrl"`
	Downloads   int64      `json:"downloads"`
	ProjectType string     `json:"projectType"`
	Source      string     `json:"source"`
	Modrinth    *SourceRef `json:"modrinth,omitempty"`
	CurseForge  *SourceRef `json:"curseforge,omitempty"`
	rank        int
}

// Response is the merged answer plus per-source problems.
type Response struct {
	Results         []Result `json:"results"`
	ModrinthError   string   `json:"modrinthError,omitempty"`
	CurseForgeError string   `json:"curseforgeError,omitempty"`
	CurseForgeOff   bool     `json:"curseforgeOff"`
	HasMore         bool     `json:"hasMore"`
}

// PageSize is the number of results asked from each site per page.
const PageSize = 20

// Run sends the query to both platforms at once. cf may be nil (no key).
func Run(ctx context.Context, q Query, cf *curseforge.Client) Response {
	if q.ProjectType == "" {
		q.ProjectType = "mod"
	}
	var (
		wg           sync.WaitGroup
		mr           *modrinth.SearchResult
		cr           *curseforge.SearchResult
		mrErr, cfErr error
	)
	offset := q.Page * PageSize

	wg.Add(1)
	go func() {
		defer wg.Done()
		mr, mrErr = modrinth.Search(ctx, modrinth.SearchParams{
			Query: q.Text, ProjectType: q.ProjectType, GameVersion: q.GameVersion,
			Loader: q.Loader, Offset: offset, Limit: PageSize,
		})
	}()
	if cf != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cr, cfErr = cf.Search(ctx, curseforge.SearchParams{
				Query: q.Text, ProjectType: q.ProjectType, GameVersion: q.GameVersion,
				Loader: q.Loader, Offset: offset, Limit: PageSize,
			})
		}()
	}
	wg.Wait()

	resp := Response{CurseForgeOff: cf == nil}
	var mrHits []modrinth.Hit
	var cfMods []curseforge.Mod
	if mrErr != nil {
		resp.ModrinthError = mrErr.Error()
	} else if mr != nil {
		mrHits = mr.Hits
		resp.HasMore = mr.Offset+len(mr.Hits) < mr.TotalHits
	}
	if cfErr != nil {
		resp.CurseForgeError = cfErr.Error()
	} else if cr != nil {
		cfMods = cr.Data
		if cr.Pagination.Index+cr.Pagination.ResultCount < cr.Pagination.TotalCount {
			resp.HasMore = true
		}
	}
	resp.Results = Merge(mrHits, cfMods, q.ProjectType)
	return resp
}

// Normalize makes a name comparable across sites: lowercase letters and digits only.
func Normalize(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Merge combines both lists. A project found on both sites becomes one "both" entry.
// Order follows the best position the project had on either site.
func Merge(mr []modrinth.Hit, cf []curseforge.Mod, projectType string) []Result {
	out := make([]Result, 0, len(mr)+len(cf))
	bySlug := map[string]int{}
	byTitle := map[string]int{}

	for i, h := range mr {
		pt := h.ProjectType
		if pt == "" || projectType == "datapack" {
			pt = projectType
		}
		r := Result{
			Key: "mr:" + h.ProjectID, Title: h.Title, Summary: h.Description, Author: h.Author,
			IconURL: h.IconURL, Downloads: h.Downloads, ProjectType: pt, Source: SourceModrinth,
			Modrinth: &SourceRef{
				ID: h.ProjectID, Slug: h.Slug, URL: modrinth.ProjectURL(pt, h.Slug),
				Author: h.Author, Downloads: h.Downloads, DistributionAllowed: true,
			},
			rank: i,
		}
		out = append(out, r)
		if k := Normalize(h.Slug); k != "" {
			if _, ok := bySlug[k]; !ok {
				bySlug[k] = len(out) - 1
			}
		}
		if k := Normalize(h.Title); k != "" {
			if _, ok := byTitle[k]; !ok {
				byTitle[k] = len(out) - 1
			}
		}
	}

	for j, m := range cf {
		ref := &SourceRef{
			ID: strconv.Itoa(m.ID), Slug: m.Slug, URL: m.PageURL(), Author: m.AuthorNames(),
			Downloads: int64(m.DownloadCount), DistributionAllowed: m.DistributionAllowed(),
		}
		idx, ok := bySlug[Normalize(m.Slug)]
		if !ok {
			idx, ok = byTitle[Normalize(m.Name)]
		}
		if ok && out[idx].CurseForge == nil {
			r := &out[idx]
			r.CurseForge = ref
			r.Source = SourceBoth
			r.Downloads += ref.Downloads
			if j < r.rank {
				r.rank = j
			}
			if r.IconURL == "" {
				r.IconURL = m.IconURL()
			}
			continue
		}
		out = append(out, Result{
			Key: "cf:" + ref.ID, Title: m.Name, Summary: m.Summary, Author: ref.Author,
			IconURL: m.IconURL(), Downloads: ref.Downloads,
			ProjectType: curseforge.ProjectTypeFor(m.ClassID), Source: SourceCurseForge,
			CurseForge: ref, rank: j,
		})
	}

	sort.SliceStable(out, func(a, b int) bool {
		if out[a].rank != out[b].rank {
			return out[a].rank < out[b].rank
		}
		// Same position: the one on both sites first, then more downloads.
		if (out[a].Source == SourceBoth) != (out[b].Source == SourceBoth) {
			return out[a].Source == SourceBoth
		}
		return out[a].Downloads > out[b].Downloads
	})
	return out
}
