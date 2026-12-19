# Nexo CurseForge proxy

A tiny Cloudflare Worker that holds the CurseForge API key so builds shared with
friends carry **no key**. Nexo sends its CurseForge requests here; the Worker adds the
key and forwards only the read-only requests Nexo uses (search, mod, files, description,
fingerprints). It limits each IP to 120 requests a minute and caches answers for 10 minutes.

Downloads don't go through it: CurseForge's CDN (`edge.forgecdn.net`) needs no key.

## Deploy (free plan is enough)

1. Make a free account at https://dash.cloudflare.com/sign-up
2. In this folder:
   ```
   npx wrangler login
   npx wrangler secret put CF_API_KEY      (paste the key when it asks; it is stored encrypted)
   npx wrangler deploy
   ```
3. It prints the address, like `https://nexo-cf-proxy.<you>.workers.dev`.
   Build Nexo with:
   ```
   wails build -ldflags "-X 'main.builtInCurseForgeProxy=https://nexo-cf-proxy.<you>.workers.dev/v1'"
   ```

If the key ever leaks or is abused, make a new one on console.curseforge.com and run
`npx wrangler secret put CF_API_KEY` again: no new Nexo build is needed.

## Local test

Put `CF_API_KEY=...` in `proxy/.dev.vars` (ignored by git), run `npx wrangler dev`,
and build with `-X 'main.builtInCurseForgeProxy=http://127.0.0.1:8787/v1'`.
