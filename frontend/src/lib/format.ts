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
