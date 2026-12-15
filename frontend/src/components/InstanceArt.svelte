<script lang="ts">
  import { ui, loadIcon } from '../lib/state.svelte'
  import type { instance } from '../../wailsjs/go/models'

  /** The instance's picture: the user's own image, or a pixel cube tinted by loader. */
  let { inst, size = 0 }: { inst: instance.Instance; size?: number } = $props()

  $effect(() => {
    if (inst.icon) loadIcon(inst.id, inst.icon)
  })
  const custom = $derived(inst.icon ? (ui.icons[inst.id + ':' + inst.icon] ?? '') : '')

  // [top, sides] colors per loader.
  const palettes: Record<string, [string, string]> = {
    vanilla: ['#5aa83c', '#8a5a36'],
    fabric: ['#e0d2ad', '#b39c72'],
    quilt: ['#a27bff', '#6c43c9'],
    forge: ['#7d8aa3', '#4f5a70'],
    neoforge: ['#f08a3c', '#b8561f'],
  }

  function hash(s: string): number {
    let h = 2166136261
    for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 16777619)
    return h >>> 0
  }

  function shade(hex: string, f: number): string {
    const n = parseInt(hex.slice(1), 16)
    const c = (v: number) => Math.max(0, Math.min(255, Math.round(v * f)))
    return `rgb(${c(n >> 16)},${c((n >> 8) & 255)},${c(n & 255)})`
  }

  type Cell = { pts: string; fill: string }

  /** Isometric cube; each face is a 4x4 grid of slightly different shades. */
  const cells = $derived.by(() => {
    const [top, side] = palettes[inst.loader] ?? palettes.vanilla
    let seed = hash(inst.id)
    const rnd = () => {
      seed = Math.imul(seed ^ (seed >>> 15), 2246822507) >>> 0
      return (seed % 1000) / 1000
    }
    const faces: { o: number[]; u: number[]; v: number[]; color: string; light: number }[] = [
      { o: [50, 8], u: [40, 20], v: [-40, 20], color: top, light: 1 },
      { o: [10, 28], u: [40, 20], v: [0, 45], color: side, light: 0.82 },
      { o: [50, 48], u: [40, -20], v: [0, 45], color: side, light: 0.62 },
    ]
    const out: Cell[] = []
    const N = 4
    for (const f of faces) {
      for (let i = 0; i < N; i++)
        for (let j = 0; j < N; j++) {
          const p = (a: number, b: number) =>
            `${(f.o[0] + (f.u[0] * a + f.v[0] * b) / N).toFixed(2)},${(f.o[1] + (f.u[1] * a + f.v[1] * b) / N).toFixed(2)}`
          out.push({
            pts: [p(i, j), p(i + 1, j), p(i + 1, j + 1), p(i, j + 1)].join(' '),
            fill: shade(f.color, f.light * (0.86 + rnd() * 0.24)),
          })
        }
    }
    return out
  })
</script>

<div class="art" class:fixed={size > 0} style={size > 0 ? `width:${size}px;height:${size}px` : ''}>
  {#if custom}
    <img src={custom} alt="" />
  {:else}
    <svg viewBox="0 0 100 100" aria-hidden="true">
      {#each cells as c}<polygon points={c.pts} fill={c.fill} />{/each}
    </svg>
  {/if}
</div>

<style>
  .art {
    position: relative; overflow: hidden; display: grid; place-items: center;
    background: radial-gradient(circle at 50% 38%, rgba(123, 47, 247, 0.28), rgba(10, 10, 14, 0.9) 70%);
    width: 100%; height: 100%;
  }
  .art.fixed { border-radius: 20px; border: 1px solid var(--line); flex-shrink: 0; }
  img { width: 100%; height: 100%; object-fit: cover; display: block; }
  svg { width: 62%; height: 62%; filter: drop-shadow(0 6px 14px rgba(0, 0, 0, 0.55)); shape-rendering: crispEdges; }
  .art:not(.fixed) svg { width: auto; height: 70%; }
</style>
