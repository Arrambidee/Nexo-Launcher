// Package game prepares instances (Java, loader, libraries) and launches them.
package game

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/Arrambidee/nexo-launcher/internal/instance"
	"github.com/Arrambidee/nexo-launcher/internal/java"
	"github.com/Arrambidee/nexo-launcher/internal/loader"
	"github.com/Arrambidee/nexo-launcher/internal/minecraft"
)

// Env holds the shared folders.
type Env struct {
	Cache     minecraft.GameDir // shared versions/libraries/assets
	Java      java.Manager
	Manifests *minecraft.ManifestCache
	WorkDir   string // scratch space for installers
}

// Progress reports a human stage plus counts.
type Progress func(stage string, done, total int)

// Prepared is what Prepare found out.
type Prepared struct {
	VersionID     string
	LoaderVersion string
	JavaComponent string
	JavaExe       string
	Version       *minecraft.Version // merged
}

// Prepare makes an instance ready: vanilla metadata, Java, loader and libraries
// all land in the shared cache, so instances never duplicate them.
func Prepare(ctx context.Context, env Env, in *instance.Instance, progress Progress) (*Prepared, error) {
	if progress == nil {
		progress = func(string, int, int) {}
	}
	progress("metadata", 0, 0)
	m, err := env.Manifests.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("version list: %w", err)
	}
	van, err := env.Cache.FetchVanilla(ctx, m, in.GameVersion)
	if err != nil {
		return nil, err
	}

	component := van.JavaComponent()
	progress("java", 0, 0)
	javaExe, err := env.Java.Ensure(ctx, component, func(d, t int) { progress("java", d, t) })
	if err != nil {
		return nil, fmt.Errorf("java: %w", err)
	}

	lv := in.LoaderVersion
	if in.Loader != loader.Vanilla && in.Loader != "" && lv == "" {
		progress("loader", 0, 0)
		vs, err := loader.List(ctx, in.Loader, in.GameVersion)
		if err != nil {
			return nil, fmt.Errorf("%s versions: %w", in.Loader, err)
		}
		best, ok := loader.Best(vs)
		if !ok {
			return nil, fmt.Errorf("%s has no version for Minecraft %s", in.Loader, in.GameVersion)
		}
		lv = best.Version
	}
	progress("loader", 0, 0)
	versionID, err := loader.Install(ctx, in.Loader, in.GameVersion, lv, env.Cache, javaExe, filepath.Join(env.WorkDir, "installers"))
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", in.Loader, lv, err)
	}

	merged, err := env.Cache.Resolve(ctx, m, versionID)
	if err != nil {
		return nil, err
	}
	if c := merged.JavaComponent(); c != component {
		component = c
		javaExe, err = env.Java.Ensure(ctx, component, func(d, t int) { progress("java", d, t) })
		if err != nil {
			return nil, fmt.Errorf("java: %w", err)
		}
	}
	if err := env.Cache.InstallClient(ctx, merged, minecraft.CurrentEnv(), func(s string, d, t int) { progress(s, d, t) }); err != nil {
		return nil, err
	}
	return &Prepared{VersionID: versionID, LoaderVersion: lv, JavaComponent: component, JavaExe: javaExe, Version: merged}, nil
}
