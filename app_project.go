package main

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"time"

	"github.com/Arrambidee/nexo-launcher/internal/curseforge"
	"github.com/Arrambidee/nexo-launcher/internal/modrinth"
	"github.com/Arrambidee/nexo-launcher/internal/projectpage"
)

// GetProjectPage loads the in-app page of a project from Modrinth and/or CurseForge
// (either id may be empty). One site failing is fine as long as the other answers.
func (a *App) GetProjectPage(modrinthID, curseforgeID string) (*projectpage.Page, error) {
	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()
	var (
		in           projectpage.Input
		wg           sync.WaitGroup
		mrErr, cfErr error
	)
	if modrinthID != "" {
		wg.Add(2)
		go func() {
			defer wg.Done()
			in.MR, mrErr = modrinth.GetProject(ctx, modrinthID)
		}()
		go func() {
			defer wg.Done()
			in.MRVersions, _ = modrinth.GetVersions(ctx, modrinthID, "", "")
		}()
	}
	if cf := a.curseforge(); curseforgeID != "" && cf != nil {
		id, err := strconv.Atoi(curseforgeID)
		if err != nil {
			return nil, errors.New("bad CurseForge id")
		}
		wg.Add(3)
		go func() {
			defer wg.Done()
			in.CF, cfErr = cf.GetMod(ctx, id)
		}()
		go func() {
			defer wg.Done()
			in.CFHTML, _ = cf.GetDescription(ctx, id)
		}()
		go func() {
			defer wg.Done()
			in.CFFiles, _ = cf.GetFiles(ctx, id, "", "")
		}()
	} else if curseforgeID != "" && modrinthID == "" {
		return nil, curseforge.ErrNoKey
	}
	wg.Wait()
	if in.MR == nil && in.CF == nil {
		if mrErr != nil {
			return nil, mrErr
		}
		if cfErr != nil {
			return nil, cfErr
		}
		return nil, errors.New("project not found")
	}
	p := projectpage.Build(in)
	return &p, nil
}
