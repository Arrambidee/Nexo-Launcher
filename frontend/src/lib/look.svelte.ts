import { GetGameArt } from '../../wailsjs/go/main/App'
import type { Theme } from './blocks'

/** The page's look: theme, color-blind colors, and the game's own textures. */

/** Mojang's own copy of the Steve skin, for when no game is downloaded on this PC yet. */
const STEVE_URL = 'https://textures.minecraft.net/texture/31f477eb1a7beee631c2ca64d06f8f68fa93a3386d04452ab27f43acdf1b60cb'

export const look = $state<{ steve: string; theme: Theme }>({ steve: STEVE_URL, theme: 'workshop' })

export function applyLook(cfg: { theme?: string; colorBlind?: boolean }) {
  const root = document.documentElement
  look.theme = cfg.theme === 'dark' || cfg.theme === 'bside' ? cfg.theme : 'workshop'
  root.dataset.theme = look.theme
  root.classList.toggle('cb', !!cfg.colorBlind)
}

let loaded = false
/**
 * Swaps Nexo's drawings for the real textures, read from the game on this PC (nothing from
 * the game ships with Nexo). Tried again after each download until a game has them all
 * (old versions lack some).
 */
export async function loadGameArt() {
  if (loaded) return
  loaded = true
  try {
    const art = (await GetGameArt()) ?? {}
    if (art.steve) look.steve = art.steve
    const root = document.documentElement
    for (const [key, url] of Object.entries(art)) if (key !== 'steve') root.style.setProperty(`--art-${key}`, `url(${url})`)
    const has = (...keys: string[]) => keys.every((k) => art[k])
    root.classList.toggle('real', has('dirt', 'planks', 'deepslate', 'bricks', 'grass'))
    root.classList.toggle('real-xp', has('xp', 'xpEmpty'))
    loaded = !!art.steve && root.classList.contains('real') && root.classList.contains('real-xp')
  } catch {
    loaded = false
  }
}

const calm = window.matchMedia('(prefers-reduced-motion: reduce)')
/** A transition's length, or 0 when Windows asks for less motion. */
export const ms = (n: number) => (calm.matches ? 0 : n)
