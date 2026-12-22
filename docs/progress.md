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

- **M8 Microsoft login + direct launch, skins and capes**: `internal/auth` (device-code MSA with the Azure
  client ID from config → Xbox Live → XSTS with plain-language errors → Minecraft login → entitlements →
  profile; skin upload/reset, cape show/hide). The session is stored in `%APPDATA%\\Nexo\\account.dat`,
  encrypted with Windows DPAPI; tokens never go into errors or logs. `internal/launch` builds the Java
  command (rules, features, classpath, natives, legacy assets) and starts javaw; output in
  `<instance>\\minecraft\\logs\\nexo-launch.log`. Account page in the UI. Bridge stays the default.
  - The Microsoft part cannot be tested until Mojang approves the Azure app (minecraftservices refuses the
    login until then). Tested with fakes only.
  - Direct launch itself was verified with the hidden `devOfflineLaunch` option: Fabulously Optimized
    (Minecraft 26.2, 49 mods) reached the title screen. Option restored to off afterwards.

- **UI round after Esteban's first try**: the Instances sidebar item always opens the list; instance
  pictures (pixel cube tinted by loader, or your own image, stored as `icon-*.png` in the instance folder);
  Modrinth/CurseForge logos (from Simple Icons, CC0, rendered to PNG) instead of text tags; one Install
  button that tries Modrinth first and falls back to CurseForge (both already filtered to the instance's
  version and loader); "Add content" opens Browse locked to the instance with a back button; updates
  show as a button on each item that has one, plus "Update all"; Backups moved to their own button;
  darker backgrounds and brighter text.

- **Bridge fix + black glass redesign**: the Forge/NeoForge/Fabric/Quilt installers add their own launcher
  profile (e.g. "forge") that uses the shared .minecraft folder; if it is picked, the game starts without
  the instance's mods. Nexo now removes those installer profiles before writing its own. New look: black
  background, frosted-glass panels, iOS-style buttons, segmented controls and switches.

## Redesign (Dec 2026)
- New look from the Gemini mockup Esteban picked: obsidian slate surfaces, violet #7C5CFF, Plus Jakarta Sans + JetBrains Mono.
- Sidebar with active bar, running-job card and profile card (face cut from the account skin, no outside service).
- Instance cards with loader-colored banners and status pills; instance page with a hero panel and green Play.
- Mod rows as cards with source tags and violet switches; Browse with a filter panel on the left.
- Account shows a front view of the player built from the skin texture; Settings uses rows and a RAM slider.
- Direct launch is now the default (falls back to bridge mode when nobody is signed in).
- Round 2 (2026-12-15): default instance pictures are a real Minecraft block on a tiled block background, with textures read at runtime from the client jar already on the PC (`app_textures.go`, nothing bundled); a plain cube is the fallback. Account has a 3D skin viewer (front/back, drag to turn, idle pose with a wave). Play turns into a red Close while that instance's game runs (`app_running.go`). Sidebar shows only the player name and face. The drop hint is a small tip plus an overlay while dragging. Azure client ID moved under a folded "Advanced" section. Skin upload sends a proper image/png part, checks the size and shows Mojang's error text. New logo (pillars + bridge N) and GitHub banner.

- Round 3 (2026-12-15): Logs tab in each instance (logs/ and crash-reports/, follows latest.log while playing; a crash keeps nexo-launch.log as crash-reports/nexo-crash-*.log). Instance page has a visible "All instances" back button on top and a ⋯ menu (View logs, Open folder, Delete). "Add content" opens Browse on the tab's type (mods, resource packs or shaders) with the instance's version filter, and coming back lands on the same tab. Account has a named skin library (%APPDATA%\Nexo\skins, skins.json + PNGs): click to wear, hover to preview, edit name and arm model; the current skin is saved automatically the first time.
- Round 4 (2026-12-15): Console tab between Shaders and Logs (tails logs/nexo-launch.log with ReadConsole while the game runs). Crash diagnosis in `internal/gamelogs/diagnose.go` (pattern-based, tested): shown above the console after a crash and above crash files in Logs; the crash toast names the reason. Mouse side buttons and Alt+Left/Right go back/forward between screens (`lib/history.svelte.ts`). Alt+arrows tested; the mouse buttons still need a try with a real mouse.
- Round 5 (2026-12-15): "Installed" instead of "Already installed"; status labels became small dots/icons with hover text (green ready, yellow preparing, violet playing, grey not prepared). Account switcher in the sidebar: several Microsoft accounts (active in account.dat, others in accounts/<uuid>.dat, DPAPI). Right-click an instance (or ⋯ → Configure) to change name, version, loader, loader version, RAM and Essential; a version/loader change prepares the instance again. Essential switch when creating/configuring. Fixed a console window flashing when Settings checks whether the official launcher is running (tasklist now hidden). Not tried for real yet: adding a second account, a version change, Essential install.
- Round 6 (2026-12-15): status dot is now a plain small dot (no dark circle). Fixed old Forge (1.17–1.20) crashing at start with "Modules _1._19._3 and minecraft export package": Forge's -DignoreList expects the game jar named after the Forge version; Nexo now adds the shared vanilla jar's name too (tested for real with a 1.19.3 Forge pack, it loads). Crash diagnosis: new checks for that and for two mods with the same code; when no rule matches it still shows the main error line with general steps; the saved crash copy (crash-reports/nexo-crash-*.log) now starts with Nexo's notes (why + how to fix).
- Round 7 (2026-12-15): share codes. "NEXO-…" codes (Export → Share code, or ⋯ → Share code) carry version, loader and Modrinth/CurseForge references, deflate + base64url, no server, no expiry; pasted in Import they become a small .mrpack + nexo-external.json and go through the normal import. Manual files and configs are not included. CurseForge app profile codes also import: GET api.curseforge.com/v1/shared-profile/{code} answers 302 to a zip on *.forgecdn.net (404/410 = wrong or expired, codes last 7 days); making CurseForge codes is not possible (internal, needs a CurseForge login). Tested for real: share code of a 12-mod Forge 1.19.3 instance (Modrinth + CurseForge) re-imported fine. CurseForge code import only tested with a fake server (needs a real code). Spanish UI added.
- Round 8 (2026-12-17): search no longer shows a project twice when Modrinth and CurseForge rank it on different pages (pages are merged in the UI, `lib/merge.ts`). Right-click on an instance has an Export section (share code, CurseForge .zip, .mrpack, folder backup). Own right-click menu for text (Cut/Copy/Paste/Select all, `TextMenu.svelte`): Wails hides the browser menu in builds, and WebView2's own menu showed odd items. Worlds tab: worlds (level.dat via a small NBT reader in `internal/worlds`) and servers.dat, Play a world / Join a server with quick play (1.20+ features is_quick_play_singleplayer/multiplayer; older versions get --server/--port). Data packs per world from Modrinth (loader "datapack") and CurseForge (class 6945); author info kept in the instance folder (datapacks.json), not in instance.Content. Tested for real: world opened directly on 26.4, CurseForge data pack installed and removed, copy/paste, right-click export menu. Not tried live: joining a server.
- Round 9 (2026-12-17): mods list has filter chips (all, updates, client, server, client + server) and a side icon per mod. Side comes from Modrinth client_side/server_side, CurseForge file tags Client/Server, or fabric/quilt "environment" in the jar; stored in Content.Side ("unknown" when nothing says; "" = not checked, retried when a site was down). DetectSides runs when the content list opens. Worlds tab: the "join a server" box is gone; saved servers (servers.dat) show only when there are some. Tested for real on the 26.4 instance (15 client, 2 server, 33 both, 4 updates).
- Round 9b: filters moved into a funnel menu next to the search; "Update all" shows a count badge; mods list has a header row (Name sortable, Action, Env, Active) and rows are a grid so the env icon lines up on the right.
- Round 9c: every column title sorts (Action = with update first, Env = client, both, server, unknown; Active = on first), click again to flip; filter menu also has Enabled / Disabled.
- Round 10: Discord Rich Presence (internal/discord, local pipe, no deps). Shown on direct launch, cleared on close, switch in Settings, app ID from Settings or -X main.builtInDiscordClientID. Logo comes from the repo raw URL, so no Discord assets needed. Needs a Discord application ID from Esteban. Bridge mode can not show it (the official launcher owns the game).
- Round 10b: in-app project page (internal/projectpage, ModPage.svelte). Modrinth body (marked) or CurseForge description HTML, both cleaned with DOMPurify (no style attr, no iframes/forms); links open in the browser. Gallery with lightbox, versions from both sites with compatible-only filter and per-version install; CurseForge files the author keeps to CurseForge show "Open page".
- Round 10c: CurseForge proxy (proxy/, Cloudflare Worker) so shared builds carry no key. Allowlisted read-only paths, gameId 432 only, 120 req/min per IP, 10 min cache, key as Worker secret. Nexo uses it when there is no user or built-in key (-X main.builtInCurseForgeProxy=https://.../v1). Tested locally with wrangler dev and a clean APPDATA (search, project page, files via proxy). CDN downloads need no key. Next: Esteban deploys it (Cloudflare account + wrangler login), then rotate the old CurseForge key that went out in earlier test builds.
- Round 10d: proxy deployed at https://nexo-cf-proxy.nexo-launcher.workers.dev (Esteban's Cloudflare account, key as Worker secret). Shared test builds now use -X main.builtInCurseForgeProxy=https://nexo-cf-proxy.nexo-launcher.workers.dev/v1 and carry no CurseForge key (checked: 0 matches in the exe). Tested from a clean APPDATA: search, project page and a CurseForge-only install with its dependency. To do: rotate the old CurseForge key and update the Worker secret.
- Beta 0.2.0 (2026-12-18): version 0.2.0-beta (AppVersion; wails.json/package.json 0.2.0), shown small and faint under the account card. Old CurseForge key deleted by Esteban; the new one is in his config and in the Worker. Beta exe: proxy + Azure ID, no key, no Microsoft session.
- Discord Rich Presence removed for now (2026-12-18, Esteban's call); it lives in commit a20900f if wanted back.
- Release v0.2.0-beta published on GitHub (pre-release, Nexo-0.2.0-beta.exe, sha256 7d827725...). Built WITHOUT zz_local_cf_override.go (public build respects CurseForge distribution settings); proxy + Azure ID, no key. README status links to releases/latest.
- 0.2.1-beta: blocked CurseForge files (allowModDistribution false) are reported with fileName/sha1/size/downloadPage (curseforge.com/.../download/<fileId>) and the entry to record. BlockedList shows Download buttons; WatchBlocked polls the Downloads folder (KnownFolder) every 2 s for 30 min, matches by SHA-1 (name+size when no hash, "name (1).jar" copies ok), copies into the instance and records it with credit; updates replace the old file. Browse no longer short-circuits blocked mods to the page. Datapacks and modpack zips still open the page. Tested live with Sodium/Embeddium Extras.
- 0.3.0-beta (2026-12-22): new look "workshop by torchlight" (grass, soil, planks, inventory slots, XP bars; Rubik + Jersey 15; green title bar; new logo, icon and banner), replacing the dark violet one. See the Design section of CLAUDE.md. Spanish reviewed line by line; plurals (`{n:one|many}`), dates/numbers in the app's language, Go errors and job titles translated in `frontend/src/lib/gotext.ts`, Windows dialogs via `a.tr`. Checked every page in EN and ES at 940x600 with an overflow check. Account, worlds and servers were checked with sample data.
- 0.4.0-beta (2026-12-22): one-colour logo; Dark theme and color-blind mode in Settings (`theme`, `colorBlind` in config.json, applied at once, title bar included); real game textures read from the user's client jar; Steve's face when signed out; soft animations for buttons, tabs, menus and windows; tooltips are one floating box (`Tip.svelte`) that never leaves the window. Not published as a release yet (public one is 0.2.1).
- 0.4.1-beta: Dark theme details: slate title bar and fringe instead of grass, moss green buttons, logo on a slate tile (`logo-dark.svg`), and the red frame of delete windows goes all the way round.
- 0.4.2-beta: gold main buttons in the Dark theme (slate with gold text in lists); Play is one flat colour in every theme.
- 0.5.0-beta: third theme, B-side (flat black and white), and the default block and background of each instance change with the theme (`lib/blocks.ts`).
- 0.5.1-beta: the Dark theme is now called Deepslate / Pizarra, and the window icon changes with the theme (`app_windowicon.go`).
- Release v0.5.1-beta published on GitHub (normal release marked latest, sha256 3413ad50...), built without zz_local_cf_override.go. Tried first with an empty profile: 1.21.1 Fabric instance, one Modrinth and one CurseForge mod (with dependencies) through the proxy.
- Same day: v0.5.1-beta was replaced on GitHub at Esteban's request by a newer build with the same number (sha256 98e51aed...). It adds Motion (`lib/motion.ts`) in search results, tabs (the frame slides) and the download bar (`XpBar.svelte`, follows the real percentage; dim and still while the total is unknown). Endless animations pause when Nexo is not the window in front.
- Replaced once more the same way (sha256 529ab745...): the download bar in Workshop and Deepslate is made of whole notches with an edge at each end (`barPieces` in `app_look.go`); before, it was cut at the end.
- After that build (not released yet): the game textures come from the downloaded version that has the most of them (`bestJar`), not just the last one; an old one such as 1.16.5 made the look fall back to Nexo's own drawings.

## Next
- 2026-12-15: Microsoft sign-in + direct launch tested for real with Esteban's account (Forge 1.21.1 started as "Arrambide", mods loaded). Skin upload tested for real and working (2026-12-15, after fixing the upload request). Cape change still to try.
- Try CurseForge features with Esteban's key (search, install, packs, fingerprints, updates).
- Try bridge mode with the official launcher installed.
- Spanish UI: done 2026-12-15 (Settings → Language; crash help translated by finding key). Go error messages and job titles are still English.
- **Essential (done 2026-12-15, from Modrinth project k2ZPuTBm):** optional, **off by default**. A "Play with friends (Essential)" switch when creating an instance and the same switch in each instance's settings (on = install Essential from Modrinth/CurseForge for the instance's version and loader, no bundling; off = remove it). If Essential isn't available for that version/loader, show the switch disabled with a short note. Reason: its in-game menu is invasive, it adds load time/RAM, and it's only needed to open single-player worlds to friends (not for real servers).

- Test builds for friends: `wails build -ldflags "-X main.builtInCurseForgeKey=<key> -X main.builtInAzureClientID=<id>"` (keys only on the command line, never in git or config.json; the user's own Settings values win). Move `zz_local_cf_override.go` out before building one so testers keep the CurseForge distribution rule. Output copied to build/test/Nexo-prueba.exe (ignored by git).

## Known issues
- A Nexo started from inside the Claude app saves settings, sign-in and new instances in the app's redirected folder
  (`%LOCALAPPDATA%\Packages\Claude_*\LocalCache\Roaming\Nexo`), not the real %APPDATA%. Start Nexo from a normal
  terminal or by double-click when testing with real data.
- When Nexo is started from inside the Claude desktop app, Windows redirects %APPDATA% to the app's
  package folder; Fabric then sees two different paths for the same jars and crashes on mixins. Starting
  Nexo.exe normally (double-click) is not affected.
- CurseForge pack import/export only tested with fakes (needs the key).
- CurseForge fingerprint lookup not tried live yet (needs the key).
- Bridge mode not tried end-to-end on Esteban's PC: the official launcher is not installed there.
  Loader install + profile writing were tested live against a fake .minecraft folder.
- CurseForge search is unit-tested but not yet tried live (needs Esteban's key in Settings).
