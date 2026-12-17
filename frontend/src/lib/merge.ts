import type { search } from '../../wailsjs/go/models'

/** Same rule as Go's search.Normalize: lowercase letters and digits only. */
export function normalize(s: string): string {
  return (s ?? '').toLowerCase().replace(/[^\p{L}\p{N}]/gu, '')
}

/**
 * Adds the next page of results to what is already shown. Modrinth and CurseForge rank
 * projects differently, so a project can be on page 1 of one site and page 2 of the other.
 * Without this it would show twice; here the second half joins the first entry ("Both").
 */
export function appendPage(prev: search.Result[], next: search.Result[]): search.Result[] {
  const out = prev.map((r) => ({ ...r }) as search.Result)
  const byMr = new Map<string, number>()
  const byCf = new Map<string, number>()
  const byName = new Map<string, number>()
  const index = (r: search.Result, i: number) => {
    if (r.modrinth) byMr.set(r.modrinth.id, i)
    if (r.curseforge) byCf.set(r.curseforge.id, i)
    for (const k of [normalize(r.title), normalize(r.modrinth?.slug ?? ''), normalize(r.curseforge?.slug ?? '')]) {
      if (k && !byName.has(k)) byName.set(k, i)
    }
  }
  out.forEach(index)

  for (const n of next) {
    let i = n.modrinth ? byMr.get(n.modrinth.id) : undefined
    if (i === undefined && n.curseforge) i = byCf.get(n.curseforge.id)
    if (i === undefined) {
      // Same name, and the shown entry lacks the site this one comes from.
      for (const k of [normalize(n.title), normalize(n.modrinth?.slug ?? ''), normalize(n.curseforge?.slug ?? '')]) {
        const j = k ? byName.get(k) : undefined
        if (j === undefined) continue
        const e = out[j]
        if ((n.modrinth && !e.modrinth) || (n.curseforge && !e.curseforge)) {
          i = j
          break
        }
      }
    }
    if (i === undefined) {
      out.push(n)
      index(n, out.length - 1)
      continue
    }
    const e = out[i]
    let joined = false
    if (n.modrinth && !e.modrinth) {
      e.modrinth = n.modrinth
      joined = true
    }
    if (n.curseforge && !e.curseforge) {
      e.curseforge = n.curseforge
      joined = true
    }
    if (joined) {
      e.source = 'both'
      e.downloads = (e.modrinth?.downloads ?? 0) + (e.curseforge?.downloads ?? 0)
      if (!e.iconUrl) e.iconUrl = n.iconUrl
      index(e, i)
    }
  }
  return out
}
