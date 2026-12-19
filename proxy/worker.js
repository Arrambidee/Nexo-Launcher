// Nexo's CurseForge proxy (Cloudflare Worker).
//
// Builds shared with friends carry no CurseForge key: they call this Worker, which adds
// the key (stored as the encrypted Worker secret CF_API_KEY, never in this file) and
// forwards only the read-only requests Nexo makes. Anyone can find this Worker's address
// in the .exe, so it allows nothing else, limits requests per person and caches answers.

const API = 'https://api.curseforge.com'
const MAX_BODY = 64 * 1024 // POST bodies are short lists of ids or fingerprints

// [method, path] pairs Nexo uses. Everything else is refused.
const ALLOWED = [
  ['GET', /^\/v1\/mods\/search$/],
  ['GET', /^\/v1\/mods\/\d{1,10}$/],
  ['GET', /^\/v1\/mods\/\d{1,10}\/description$/],
  ['GET', /^\/v1\/mods\/\d{1,10}\/files$/],
  ['GET', /^\/v1\/mods\/\d{1,10}\/files\/\d{1,10}$/],
  ['POST', /^\/v1\/mods$/],
  ['POST', /^\/v1\/mods\/files$/],
  ['POST', /^\/v1\/fingerprints\/432$/],
]

const json = (status, message) =>
  new Response(JSON.stringify({ error: message }), { status, headers: { 'Content-Type': 'application/json' } })

export function allowed(method, path) {
  return ALLOWED.some(([m, re]) => m === method && re.test(path))
}

export default {
  async fetch(req, env, ctx) {
    const url = new URL(req.url)
    if (!allowed(req.method, url.pathname)) return json(404, 'not allowed')
    // Search only Minecraft.
    if (url.pathname === '/v1/mods/search' && url.searchParams.get('gameId') !== '432') return json(400, 'minecraft only')
    if (!env.CF_API_KEY) return json(503, 'proxy has no key')

    if (env.LIMITER) {
      const who = req.headers.get('cf-connecting-ip') || 'unknown'
      const { success } = await env.LIMITER.limit({ key: who })
      if (!success) return json(429, 'too many requests, wait a minute')
    }

    let body
    if (req.method === 'POST') {
      body = await req.text()
      if (body.length > MAX_BODY) return json(413, 'too large')
      try {
        JSON.parse(body)
      } catch {
        return json(400, 'bad json')
      }
    }

    // Same answers for everyone: keep GETs for 10 minutes to save the key's quota.
    const cache = caches.default
    const cacheKey = new Request(url.toString(), { method: 'GET' })
    if (req.method === 'GET') {
      const hit = await cache.match(cacheKey)
      if (hit) return hit
    }

    const headers = { 'x-api-key': env.CF_API_KEY, Accept: 'application/json' }
    if (body !== undefined) headers['Content-Type'] = 'application/json'
    const up = await fetch(API + url.pathname + url.search, { method: req.method, headers, body })
    const resp = new Response(up.body, {
      status: up.status,
      headers: {
        'Content-Type': up.headers.get('Content-Type') || 'application/json',
        'Cache-Control': up.ok && req.method === 'GET' ? 'public, max-age=600' : 'no-store',
      },
    })
    if (req.method === 'GET' && up.ok) ctx.waitUntil(cache.put(cacheKey, resp.clone()))
    return resp
  },
}
