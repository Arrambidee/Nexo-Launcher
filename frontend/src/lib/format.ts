import { getLanguage, locale, t, type StringKey } from './i18n'

/** 1234567 → "1.2M" (Spanish: "1.2 M") */
export function compact(n: number): string {
  return new Intl.NumberFormat(locale(), { notation: 'compact', maximumFractionDigits: 1 }).format(n)
}

/** Bytes → "12.3 MB" */
export function bytes(n: number): string {
  if (n >= 1 << 30) return (n / (1 << 30)).toFixed(1) + ' GB'
  if (n >= 1 << 20) return (n / (1 << 20)).toFixed(1) + ' MB'
  if (n >= 1 << 10) return (n / (1 << 10)).toFixed(0) + ' KB'
  return n + ' B'
}

/** Full date and time in the app's language (not Windows's). */
export function dateTime(d: string | number | Date): string {
  return new Date(d).toLocaleString(locale(), { dateStyle: 'medium', timeStyle: 'short' })
}

/** Mojang's version type (snapshot, old_beta…) in words. */
export function versionType(type: string): string {
  const key = `version.${type}`
  return ['snapshot', 'old_beta', 'old_alpha'].includes(type) ? t(key as StringKey) : type.replace('_', ' ')
}

// Modrinth and CurseForge name their categories in English.
const categoriesEs: Record<string, string> = {
  adventure: 'aventura', cursed: 'raro', decoration: 'decoración', economy: 'economía', equipment: 'equipamiento', food: 'comida',
  'game mechanics': 'mecánicas del juego', library: 'biblioteca', magic: 'magia', management: 'gestión', minigame: 'minijuego', mobs: 'criaturas',
  optimization: 'optimización', social: 'social', storage: 'almacenamiento', technology: 'tecnología', transportation: 'transporte', utility: 'utilidad',
  'world generation': 'generación de mundos', worldgen: 'generación de mundos', challenging: 'desafío', combat: 'combate', 'kitchen sink': 'de todo un poco', lightweight: 'ligero', multiplayer: 'multijugador', quests: 'misiones',
  performance: 'rendimiento', cosmetic: 'cosmético', redstone: 'redstone', 'map and information': 'mapas e información', 'api and library': 'API y bibliotecas', 'utility & qol': 'utilidad y comodidad',
  'adventure and rpg': 'aventura y rol', 'armor, tools, and weapons': 'armaduras, herramientas y armas', cosmetics: 'cosméticos', structures: 'estructuras', biomes: 'biomas', dimensions: 'dimensiones', 'server utility': 'utilidad para servidores',
  realistic: 'realista', simplistic: 'simple', themed: 'temático', tweaks: 'ajustes', audio: 'sonido', blocks: 'bloques', entities: 'entidades', environment: 'entorno', fonts: 'fuentes', gui: 'interfaz', items: 'objetos', locale: 'idiomas', models: 'modelos',
  atmosphere: 'atmósfera', cartoon: 'caricatura', fantasy: 'fantasía', 'semi realistic': 'semirrealista', 'vanilla like': 'estilo vanilla', shadows: 'sombras', reflections: 'reflejos', foliage: 'vegetación', 'colored lighting': 'luces de color',
}

/** A project category in the app's language. */
export function category(c: string): string {
  const name = c.replace(/-/g, ' ')
  const s = (getLanguage() === 'es' && categoriesEs[name.toLowerCase()]) || name
  return s.charAt(0).toUpperCase() + s.slice(1)
}

export const LOADERS = ['vanilla', 'fabric', 'quilt', 'forge', 'neoforge'] as const

export function loaderLabel(l: string): string {
  switch (l) {
    case 'neoforge': return 'NeoForge'
    case 'vanilla': return 'Vanilla'
    case '': return ''
    default: return l.charAt(0).toUpperCase() + l.slice(1)
  }
}

/** "2 days ago" / "hace 2 días" in the app's language. */
export function ago(ms: number, lang: string): string {
  if (!ms) return ''
  const s = (ms - Date.now()) / 1000
  const rtf = new Intl.RelativeTimeFormat(lang, { numeric: 'auto' })
  const steps: [Intl.RelativeTimeFormatUnit, number][] = [['year', 31536000], ['month', 2592000], ['week', 604800], ['day', 86400], ['hour', 3600], ['minute', 60]]
  for (const [unit, size] of steps) {
    if (Math.abs(s) >= size) return rtf.format(Math.round(s / size), unit)
  }
  return rtf.format(0, 'minute')
}
