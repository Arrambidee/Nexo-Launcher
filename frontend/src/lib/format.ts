/** 1234567 → "1.2M" */
export function compact(n: number): string {
  if (n >= 1e9) return (n / 1e9).toFixed(1).replace(/\.0$/, '') + 'B'
  if (n >= 1e6) return (n / 1e6).toFixed(1).replace(/\.0$/, '') + 'M'
  if (n >= 1e3) return (n / 1e3).toFixed(1).replace(/\.0$/, '') + 'K'
  return String(n)
}

/** Bytes → "12.3 MB" */
export function bytes(n: number): string {
  if (n >= 1 << 30) return (n / (1 << 30)).toFixed(1) + ' GB'
  if (n >= 1 << 20) return (n / (1 << 20)).toFixed(1) + ' MB'
  if (n >= 1 << 10) return (n / (1 << 10)).toFixed(0) + ' KB'
  return n + ' B'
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
