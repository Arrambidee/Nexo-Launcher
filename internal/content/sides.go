package content

import (
	"archive/zip"
	"context"
	"encoding/json"
	"io"
	"path/filepath"
	"strconv"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
)

// Where a mod runs.
const (
	SideClient  = "client"
	SideServer  = "server"
	SideBoth    = "both"
	SideUnknown = "unknown"
)

// SideFromModrinth reads a project's client_side/server_side.
func SideFromModrinth(client, server string) string {
	switch {
	case client == "" && server == "":
		return ""
	case server == "unsupported" && client != "unsupported":
		return SideClient
	case client == "unsupported" && server != "unsupported":
		return SideServer
	default:
		return SideBoth
	}
}

// SideFromCurseForge reads the "Client"/"Server" tags newer CurseForge files carry.
func SideFromCurseForge(tags []string) string {
	c, s := false, false
	for _, t := range tags {
		switch t {
		case "Client":
			c = true
		case "Server":
			s = true
		}
	}
	switch {
	case c && s:
		return SideBoth
	case c:
		return SideClient
	case s:
		return SideServer
	}
	return ""
}

// SideFromJar reads the environment a Fabric or Quilt mod declares. "*" says nothing
// useful (most mods write it), so only "client" or "server" count.
func SideFromJar(path string) string {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return ""
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name != "fabric.mod.json" && f.Name != "quilt.mod.json" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return ""
		}
		b, _ := io.ReadAll(io.LimitReader(rc, 1<<20))
		rc.Close()
		var m struct {
			Environment string `json:"environment"`
			Minecraft   struct {
				Environment string `json:"environment"`
			} `json:"minecraft"`
		}
		if json.Unmarshal(b, &m) != nil {
			return ""
		}
		env := m.Environment
		if env == "" {
			env = m.Minecraft.Environment
		}
		switch env {
		case "client", "*client":
			return SideClient
		case "server", "dedicated_server", "*server":
			return SideServer
		}
		return ""
	}
	return ""
}

// SideAPI looks sides up online. FilesByID may be nil (no CurseForge key).
type SideAPI struct {
	Projects  func(ctx context.Context, ids []string) ([]modrinth.Project, error)
	FilesByID func(ctx context.Context, ids []int) ([]curseforge.File, error)
}

// LiveSides uses the real APIs.
func LiveSides(cf *curseforge.Client) SideAPI {
	api := SideAPI{Projects: modrinth.GetProjects}
	if cf != nil {
		api.FilesByID = cf.GetFilesByID
	}
	return api
}

// DetectSides fills Side for mods that weren't checked yet and returns how many changed.
// A failed lookup leaves the mod unchecked, so it is tried again next time.
func DetectSides(ctx context.Context, gameDir string, in *instance.Instance, api SideAPI) int {
	var mrIDs []string
	var cfIDs []int
	var todo []int
	for i, c := range in.Content {
		if c.Type != "mod" || c.Side != "" {
			continue
		}
		todo = append(todo, i)
		switch c.Source {
		case instance.SourceModrinth:
			if c.ProjectID != "" {
				mrIDs = append(mrIDs, c.ProjectID)
			}
		case instance.SourceCurseForge:
			if id, err := strconv.Atoi(c.VersionID); err == nil {
				cfIDs = append(cfIDs, id)
			}
		}
	}
	if len(todo) == 0 {
		return 0
	}
	mr := map[string]string{}
	mrOK := len(mrIDs) == 0
	if !mrOK && api.Projects != nil {
		if ps, err := api.Projects(ctx, mrIDs); err == nil {
			mrOK = true
			for _, p := range ps {
				mr[p.ID] = SideFromModrinth(p.ClientSide, p.ServerSide)
			}
		}
	}
	cf := map[string]string{}
	cfOK := len(cfIDs) == 0 || api.FilesByID == nil // no key: can't ask, fall back to the jar
	if len(cfIDs) > 0 && api.FilesByID != nil {
		if fs, err := api.FilesByID(ctx, cfIDs); err == nil {
			cfOK = true
			for _, f := range fs {
				cf[strconv.Itoa(f.ID)] = SideFromCurseForge(f.GameVersions)
			}
		}
	}
	changed := 0
	for _, i := range todo {
		c := &in.Content[i]
		side := ""
		ok := true
		switch c.Source {
		case instance.SourceModrinth:
			side, ok = mr[c.ProjectID], mrOK
		case instance.SourceCurseForge:
			side, ok = cf[c.VersionID], cfOK
		}
		if side == "" {
			name := c.FileName
			if !c.Enabled {
				name += instance.DisabledSuffix
			}
			side = SideFromJar(filepath.Join(gameDir, instance.Folder(c.Type), name))
		}
		if side == "" {
			if !ok {
				continue // try again when the site answers
			}
			side = SideUnknown
		}
		c.Side = side
		changed++
	}
	return changed
}

func modSide(contentType, side string) string {
	if contentType != "mod" {
		return ""
	}
	return side
}
