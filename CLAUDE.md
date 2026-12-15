# Nexo Launcher — guide for Claude Code

Nexo is a lightweight Minecraft: Java Edition launcher for Windows that unifies **Modrinth** and **CurseForge** in one search, manages instances, and launches the game. Personal, non-commercial, open source. The owner (Esteban, GitHub `Arrambidee`) is not a professional programmer: explain what you're doing in plain Spanish, keep steps small, and leave the app runnable after every change.

## Stack (decided)

- **Go + Wails v2**: Go backend, web frontend shown in the WebView2 that ships with Windows. Small .exe, low RAM. Do not switch to Electron.
- **Frontend:** Vite + TypeScript + Svelte, no heavy UI libraries.
- **Target:** Windows 10/11 x64. Build with `wails build` → `build/bin/Nexo.exe`.
- **Data folder:** `%APPDATA%\Nexo\` (config, instances, shared cache for libraries/assets/Java).

## Hard rules

1. **Never commit secrets.** The CurseForge API key is entered by the user in Settings and stored in `%APPDATA%\Nexo\config.json`. No keys in code, tests, logs or commits. The Azure client ID is not secret but lives in config too.
2. **No offline/cracked play.** Only official Microsoft accounts that own the game. An offline launch exists only as a hidden dev/test option.
3. **Never redistribute mods.** Exported packs contain references (CurseForge project/file IDs, Modrinth version URLs), never the .jar files of CurseForge/Modrinth projects. Plain-folder export is a local backup only.
4. **Respect CurseForge distribution settings.** If a file has `allowModDistribution == false` or no `downloadUrl`, don't download it; open the project page instead.
5. **Always credit authors:** show project name, author and a link to the original page.
6. **No auto-clicking** the official launcher's Play button (dropped as unstable).
7. Each user brings their own CurseForge key until the official third-party key is approved. Without a key, Nexo works with Modrinth only.

## APIs

**Modrinth** (`https://api.modrinth.com/v2`, no key): always send `User-Agent: Arrambidee/nexo-launcher/<version>`. Search: `GET /search?query=&facets=[["project_type:mod"],["versions:<mc>"],["categories:<loader>"]]`. Versions: `GET /project/{id}/version?loaders=["<loader>"]&game_versions=["<mc>"]`. Identify files: `POST /version_files` with SHA1/SHA512 hashes.

**CurseForge** (`https://api.curseforge.com/v1`, header `x-api-key`): Minecraft `gameId=432`, mods `classId=6`, modpacks `4471`, resource packs `12`, shaders `6552`. Search: `GET /mods/search?gameId=432&classId=6&searchFilter=&gameVersion=&modLoaderType=` (1 Forge, 4 Fabric, 5 Quilt, 6 NeoForge). Files: `GET /mods/{id}/files`. Fingerprints: `POST /fingerprints/432` (murmur2). Also send the API key when downloading from the CDN (`edge.forgecdn.net`).

**Minecraft / Mojang:** versions from `https://piston-meta.mojang.com/mc/game/version_manifest_v2.json`; Java runtimes from Mojang's runtime manifest. Fabric/Quilt via their meta APIs; Forge/NeoForge by running their official installer headless.

**Microsoft login:** Azure app is registered and **approved by Mojang (2026-12-15)**. Flow: MSA (auth code + PKCE on `http://localhost`, or device code) → Xbox Live → XSTS → `api.minecraftservices.com` login → entitlements → profile. **Bridge mode** stays available as a fallback: install the loader into the official launcher's folder, write a profile in `launcher_profiles.json` pointing to the instance's game dir, mark it as most recent, open the official launcher; the user presses Play.

## Design

- **Palette:** "obsidian" dark slate (app `#0C0E14`, sidebar `#0F1219`, surfaces `#141822`, elevated `#22283A`), thin white borders, violet accent `#7C5CFF`, text `#F3F4F8` / `#9CA3AF`. Green `#22C55E` for Play and Ready. Accents only: Modrinth green `#1BD96A`, CurseForge orange `#F16436` (shown as their logos and small tags).
- **Fonts:** Plus Jakarta Sans for the UI, JetBrains Mono for versions, sizes and numbers, Silkscreen for rare pixel touches. All OFL; bundled locally with @fontsource, no CDN.
- **Style:** dark and minimal, solid panels (no glass), 8–16 px corners, mono tags for version and loader, violet switches, default instance pictures show a real Minecraft block on a tiled block background. Those textures are read at runtime from the client jar already downloaded on the user's PC (`app_textures.go`); never commit, bundle or redistribute Mojang files, and no Mojang logos. Theme variables live in `frontend/src/app.css`. The layout follows the Gemini mockup Esteban chose (Dec 2026).
- **Logo:** `assets/logo.svg`: two violet pillars joined by a light diagonal bridge forming an N (Modrinth and CurseForge connected), drawn as thick slabs on a dark rounded tile. `assets/logo.png` and `build/appicon.png` are 512 px renders of it. Banner: `assets/banner.png`, made from `assets/banner.html`.
- **UI language:** English first, with every string in one place so Spanish can be added later.

## Milestones (do them in order)

1. **Skeleton:** Wails project, window with the Nexo look, sidebar (Instances, Browse, Settings), config read/write in `%APPDATA%\Nexo`.
2. **Universal search:** Modrinth + CurseForge in parallel, merged list with Modrinth / CurseForge / Both tags, filters by version and loader.
3. **Instances:** create one with any version and loader, Java download, shared cache, install mods with required dependencies.
4. **Bridge mode** launch through the official launcher.
5. **Installed mods:** list with source, enable/disable, delete, drag-and-drop manual .jar, identify by hash/fingerprint.
6. **Modpacks:** import/export CurseForge `.zip`, Modrinth `.mrpack`, plain folder (rules above).
7. **Updates** with cross-platform notices and a backup before updating.
8. **Microsoft login + direct launch** (after Mojang approval), then **skins and capes**.

Keep `README.md` (EN + ES sections) roadmap checkboxes in sync when a milestone is done.

## Working mode

- Work through the milestones in order without waiting for approval between them. Stop and ask only for something only Esteban can do or decide (installing a tool, entering his CurseForge key in Settings, signing in, a choice that changes the plan).
- After each milestone: make sure `wails build` succeeds, run `go vet ./...` and the tests, commit with a clear message, push to `main`, tick the roadmap in both README sections, and give Esteban a short summary in Spanish with how to try it.
- Write Go tests for the logic that doesn't need the UI (API parsing, merging results, version/loader matching, pack import/export, the Modrinth hash and CurseForge fingerprint helpers).
- Milestone 8: Mojang approved the app on 2026-12-15. Sign-in and direct launch were tested for real on 2026-12-15; skin upload was tested for real on 2026-12-15; cape change still needs a real test. Direct launch is now the default and bridge mode is used automatically when nobody is signed in.
- Keep a short `docs/progress.md` log: what's done, what's next, known issues. Read it first at the start of every session.
