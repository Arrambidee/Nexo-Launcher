package main

import "github.com/Arrambidee/nexo-launcher/internal/search"

// Search sends one query to Modrinth and CurseForge in parallel.
func (a *App) Search(q search.Query) search.Response {
	return search.Run(a.ctx, q, a.curseforge())
}

// GameVersion is a Minecraft version for pickers.
type GameVersion struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

// GetMinecraftVersions lists versions, newest first. Snapshots and old versions are optional.
func (a *App) GetMinecraftVersions(includeAll bool) ([]GameVersion, error) {
	m, err := a.manifests.Get(a.ctx)
	if err != nil {
		return nil, err
	}
	out := make([]GameVersion, 0, len(m.Versions))
	for _, v := range m.Versions {
		if includeAll || v.Type == "release" {
			out = append(out, GameVersion{ID: v.ID, Type: v.Type})
		}
	}
	return out, nil
}
