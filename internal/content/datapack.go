package content

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/download"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
)

// Datapack is what InstallDatapack put into a world (or why it couldn't).
type Datapack struct {
	FileName      string  `json:"fileName"`
	Title         string  `json:"title"`
	Author        string  `json:"author"`
	PageURL       string  `json:"pageUrl"`
	IconURL       string  `json:"iconUrl"`
	Source        string  `json:"source"`
	ProjectID     string  `json:"projectId"`
	VersionNumber string  `json:"versionNumber"`
	Manual        *Manual `json:"manual,omitempty"` // set when the file must be fetched by hand
}

// InstallDatapack downloads the newest data pack file of a project for gameVersion into
// destDir (a world's datapacks folder). Data packs have no dependencies.
func InstallDatapack(ctx context.Context, mr ModrinthAPI, cf CurseForgeAPI, source, projectID, gameVersion, destDir string) (Datapack, error) {
	switch source {
	case instance.SourceModrinth:
		p, err := mr.GetProject(ctx, projectID)
		if err != nil {
			return Datapack{}, err
		}
		// Projects that are both a mod and a data pack publish the data pack under the
		// "datapack" loader.
		vs, err := mr.GetVersions(ctx, p.ID, "datapack", gameVersion)
		if err != nil {
			return Datapack{}, err
		}
		v, ok := pickModrinth(vs)
		if !ok {
			return Datapack{}, fmt.Errorf("%s: %w", p.Title, ErrNoCompatible)
		}
		f, ok := v.PrimaryFile()
		if !ok {
			return Datapack{}, fmt.Errorf("%s has no files", p.Title)
		}
		if err := safeName(f.Filename); err != nil {
			return Datapack{}, err
		}
		if err := Fetch(ctx, download.Job{URL: f.URL, Dest: filepath.Join(destDir, f.Filename), SHA1: f.Hashes["sha1"], Size: f.Size}); err != nil {
			return Datapack{}, fmt.Errorf("%s: %w", p.Title, err)
		}
		author := ""
		if members, err := mr.GetTeam(ctx, p.Team); err == nil {
			author = teamOwner(members)
		}
		return Datapack{
			FileName: f.Filename, Title: p.Title, Author: author, PageURL: modrinth.ProjectURL("datapack", p.Slug),
			IconURL: p.IconURL, Source: source, ProjectID: p.ID, VersionNumber: v.VersionNumber,
		}, nil

	case instance.SourceCurseForge:
		if cf == nil {
			return Datapack{}, curseforge.ErrNoKey
		}
		id, err := strconv.Atoi(projectID)
		if err != nil {
			return Datapack{}, fmt.Errorf("bad CurseForge id %q", projectID)
		}
		m, err := cf.GetMod(ctx, id)
		if err != nil {
			return Datapack{}, err
		}
		d := Datapack{Title: m.Name, Author: m.AuthorNames(), PageURL: m.PageURL(), IconURL: m.IconURL(), Source: source, ProjectID: strconv.Itoa(m.ID)}
		files, err := cf.GetFiles(ctx, m.ID, gameVersion, "")
		if err != nil {
			return Datapack{}, err
		}
		f, ok := curseforge.PickLatest(files, gameVersion, "")
		if !ok {
			return Datapack{}, fmt.Errorf("%s: %w", m.Name, ErrNoCompatible)
		}
		// Rule: respect the author's distribution setting.
		if !m.DistributionAllowed() || !f.Downloadable() {
			d.Manual = &Manual{Title: m.Name, URL: m.PageURL(), Reason: "the author does not allow downloads from other apps; get it from the project page"}
			return d, nil
		}
		if err := safeName(f.FileName); err != nil {
			return Datapack{}, err
		}
		if err := Fetch(ctx, download.Job{URL: f.DownloadURL, Dest: filepath.Join(destDir, f.FileName), SHA1: f.SHA1(), Size: f.FileLength}); err != nil {
			return Datapack{}, fmt.Errorf("%s: %w", m.Name, err)
		}
		d.FileName, d.VersionNumber = f.FileName, f.DisplayName
		return d, nil
	}
	return Datapack{}, fmt.Errorf("unknown source %q", source)
}
