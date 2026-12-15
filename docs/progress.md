# Nexo — progress log

Read this first at the start of every session.

## Dev setup (Esteban's PC)
- Go 1.27.5 in `F:\Dev\go`, `GOPATH=F:\Dev\gopath`, `GOCACHE=F:\Dev\gocache` (user env vars).
- Wails CLI v2.17.2 in `F:\Dev\gopath\bin`. Node 24, npm cache `F:\npm-cache`.
- Build: `wails build` → `build/bin/Nexo.exe`. Dev mode: `wails dev`.
- Checks: `go vet ./...`, `go test ./...`, `cd frontend && npm run check`.
- Live API tests: `NEXO_LIVE=1 go test ./internal/search -run Live -v` (add `NEXO_CF_KEY` for CurseForge; never commit it).

## Done
- **M1 Skeleton**: Wails v2 + Svelte 5 + Vite 8 + TS. Dark violet theme, local fonts
  (Michroma, Orbitron, Inter via @fontsource), sidebar (Instances / Browse / Settings).
  Config in `%APPDATA%\Nexo\config.json` (`internal/config`), atomic writes, broken
  file is kept as `config.json.broken`. All UI strings in `frontend/src/lib/i18n.ts`.
- **M2 Universal search**: `internal/modrinth`, `internal/curseforge` clients, `internal/search`
  runs both in parallel and merges (match by slug, then by normalized title) with tags
  Modrinth / CurseForge / Both. Filters: type, MC version (Mojang manifest, cached on disk), loader.
  Results credit the author and link to the original pages; CurseForge projects with
  third-party downloads disabled show a warning.

- **M3 Instances**: `internal/instance` (instance.json + own game folder under
  `%APPDATA%\\Nexo\\instances\\<id>\\minecraft`), `internal/minecraft` (version JSON, rules,
  inheritance merge, libraries, assets), `internal/java` (Mojang runtimes into `%APPDATA%\\Nexo\\java`),
  `internal/loader` (Fabric/Quilt meta, Forge/NeoForge official installers run headless with
  `--installClient` into the shared cache), `internal/game.Prepare`, `internal/content` (install with
  required deps, skips projects already present from the other platform, respects CurseForge
  distribution). Shared cache = `%APPDATA%\\Nexo\\cache` laid out like .minecraft. Assets are only
  downloaded for direct launch (M8). Live tests: `NEXO_LIVE_DIR=... go test ./internal/game -run Live`.

- **M4 Bridge mode**: `internal/bridge` installs the loader into the official launcher folder
  (`%APPDATA%\\.minecraft` or Settings override), writes a `nexo-<id>` profile in
  `launcher_profiles.json` (+ the Microsoft Store copy if present) with `gameDir` = instance folder and
  `lastUsed` = now, keeps a `.nexo-backup` of the original file, then opens the launcher (classic exe or
  Store app). Refuses while the official launcher is running. Profile removed when the instance is deleted.

- **M5 Installed mods**: `internal/hashing` (SHA1/SHA512 + CurseForge murmur2 fingerprint, checked against
  an independent implementation), `content.Sync` (folder ↔ instance.json, reads fabric/quilt/forge/neoforge
  metadata for manual jars), enable/disable via `.disabled`, delete, drag-and-drop (Wails OnFileDrop),
  `content.Identify` (Modrinth by SHA1, then CurseForge by fingerprint). Styled confirm dialog replaces
  window.confirm.

- **M6 Modpacks**: `internal/modpack` reads/writes Modrinth `.mrpack` (download hosts whitelisted, sha1
  checked, client-unsupported files skipped) and CurseForge `.zip` (manifest + modlist.html credits; files
  with distribution off go to a "get these by hand" list). Mods from the other platform travel in
  `nexo-external.json`. Exports never contain jars (overrides = config folders + options.txt only);
  plain-folder export is a full local backup with `nexo-instance.json`. Folder import also reads the
  CurseForge app's `minecraftinstance.json`. Browse can install packs directly. Tested live with
  Fabulously Optimized (51 files) and re-exported to .mrpack.

- **M7 Updates**: `content.CheckUpdates` (Modrinth `version_files/update` by SHA1, never moves a stable
  install to a beta; CurseForge newest file per project) plus cross-platform notices (same mod newer on the
  other site by 48h+, matched by name). `ApplyUpdates` keeps disabled mods disabled and sends
  distribution-blocked files to the "get by hand" list. Before every update `content.Backup` zips
  mods/resourcepacks/shaderpacks + the content list into `<instance>\\backups` (last 5 kept), restorable
  from the Updates dialog. Tested live: 27 updates on Fabulously Optimized, then restored.

## Next
- M8 Microsoft login + direct launch, then skins and capes.

## Known issues
- CurseForge pack import/export only tested with fakes (needs the key).
- CurseForge fingerprint lookup not tried live yet (needs the key).
- Bridge mode not tried end-to-end on Esteban's PC: the official launcher is not installed there.
  Loader install + profile writing were tested live against a fake .minecraft folder.
- CurseForge search is unit-tested but not yet tried live (needs Esteban's key in Settings).
