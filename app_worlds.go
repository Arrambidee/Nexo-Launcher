package main

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/Arrambidee/nexo-launcher/internal/content"
	"github.com/Arrambidee/nexo-launcher/internal/launch"
	"github.com/Arrambidee/nexo-launcher/internal/worlds"
)

// ErrQuickNeedsSignIn: going straight into a world or server only works with Nexo's own launch.
var ErrQuickNeedsSignIn = errors.New("sign in with Microsoft in Nexo to open a world or server directly")

func (a *App) datapackMeta(id string) string {
	return filepath.Join(a.instances.Dir(id), worlds.MetaFile)
}

// ListWorlds lists the instance's single-player worlds with their data packs, newest first.
func (a *App) ListWorlds(id string) ([]worlds.World, error) {
	if _, err := a.instances.Get(id); err != nil {
		return nil, err
	}
	return worlds.List(a.instances.GameDir(id), a.datapackMeta(id))
}

// ListServers lists the servers saved in the game's multiplayer screen.
func (a *App) ListServers(id string) ([]worlds.Server, error) {
	if _, err := a.instances.Get(id); err != nil {
		return nil, err
	}
	return worlds.Servers(a.instances.GameDir(id)), nil
}

func (a *App) quickPlay(id string, qp launch.QuickPlay) (string, error) {
	in, err := a.instances.Get(id)
	if err != nil {
		return "", err
	}
	if !a.canLaunchDirect() {
		return "", ErrQuickNeedsSignIn
	}
	return a.launchDirect(in, qp)
}

// PlayWorld starts the game and opens a single-player world (Minecraft 1.20+).
func (a *App) PlayWorld(id, world string) (string, error) {
	if _, err := worlds.WorldDir(a.instances.GameDir(id), world); err != nil {
		return "", err
	}
	return a.quickPlay(id, launch.QuickPlay{World: world})
}

// JoinServer starts the game and connects to a server ("host" or "host:port").
func (a *App) JoinServer(id, address string) (string, error) {
	address = strings.TrimSpace(address)
	if address == "" || strings.ContainsAny(address, " \t\r\n") {
		return "", errors.New("write a server address, like play.example.net or play.example.net:25565")
	}
	return a.quickPlay(id, launch.QuickPlay{Server: address})
}

// InstallDatapack downloads a data pack from Modrinth or CurseForge into one world.
func (a *App) InstallDatapack(id, world, source, projectID string) (*content.Datapack, error) {
	in, err := a.instances.Get(id)
	if err != nil {
		return nil, err
	}
	gameDir := a.instances.GameDir(id)
	dir, err := worlds.DatapackDir(gameDir, world)
	if err != nil {
		return nil, err
	}
	if worlds.HasProject(a.datapackMeta(id), gameDir, world, source, projectID) {
		return nil, errors.New("already in this world")
	}
	var cf content.CurseForgeAPI
	if c := a.curseforge(); c != nil {
		cf = c
	}
	d, err := content.InstallDatapack(a.ctx, content.LiveModrinth, cf, source, projectID, in.GameVersion, dir)
	if err != nil {
		return nil, err
	}
	if d.Manual == nil {
		err = worlds.AddDatapack(a.datapackMeta(id), world, worlds.Datapack{
			FileName: d.FileName, Title: d.Title, Author: d.Author, PageURL: d.PageURL, IconURL: d.IconURL,
			Source: d.Source, ProjectID: d.ProjectID, VersionNumber: d.VersionNumber,
		})
	}
	return &d, err
}

// RemoveDatapack deletes a data pack from a world.
func (a *App) RemoveDatapack(id, world, file string) error {
	if _, err := a.instances.Get(id); err != nil {
		return err
	}
	return worlds.RemoveDatapack(a.instances.GameDir(id), a.datapackMeta(id), world, file)
}

// OpenWorldFolder opens a world's datapacks folder in Explorer.
func (a *App) OpenWorldFolder(id, world string) error {
	dir, err := worlds.DatapackDir(a.instances.GameDir(id), world)
	if err != nil {
		return err
	}
	return openInExplorer(dir)
}
