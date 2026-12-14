# Nexo — progress log

Read this first at the start of every session.

## Dev setup (Esteban's PC)
- Go 1.27.5 in `F:\Dev\go`, `GOPATH=F:\Dev\gopath`, `GOCACHE=F:\Dev\gocache` (user env vars).
- Wails CLI v2.17.2 in `F:\Dev\gopath\bin`. Node 24, npm cache `F:\npm-cache`.
- Build: `wails build` → `build/bin/Nexo.exe`. Dev mode: `wails dev`.
- Checks: `go vet ./...`, `go test ./...`, `cd frontend && npm run check`.

## Done
- **M1 Skeleton**: Wails v2 + Svelte 5 + Vite 8 + TS. Dark violet theme, local fonts
  (Michroma, Orbitron, Inter via @fontsource), sidebar (Instances / Browse / Settings).
  Config in `%APPDATA%\Nexo\config.json` (`internal/config`), atomic writes, broken
  file is kept as `config.json.broken`. All UI strings in `frontend/src/lib/i18n.ts`.

## Next
- M2 Universal search.

## Known issues
- None yet.
