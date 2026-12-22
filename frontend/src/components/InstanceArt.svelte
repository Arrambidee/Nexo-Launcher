<script lang="ts">
  import { ui, loadIcon, loadTextures } from '../lib/state.svelte'
  import { backgroundFor, blockFor, hash, isLightCover } from '../lib/blocks'
  import { look } from '../lib/look.svelte'
  import type { instance } from '../../wailsjs/go/models'

  /**
   * The instance's picture: the user's own image, or a real Minecraft block that follows the theme (textures read
   * from the user's downloaded game) on a tiled block background. Before any game is
   * downloaded it falls back to a plain pixel cube.
   */
  let { inst, size = 0 }: { inst: instance.Instance; size?: number } = $props()

  $effect(() => {
    if (inst.icon) loadIcon(inst.id, inst.icon)
  })
  $effect(() => loadTextures())

  const custom = $derived(inst.icon ? (ui.icons[inst.id + ':' + inst.icon] ?? '') : '')
  const faceSet = (theme: typeof look.theme) => {
    const b = blockFor(inst.id, theme)
    return { top: ui.textures[b.top], left: ui.textures[b.left], right: ui.textures[b.right] }
  }
  // An older game may not have a theme's block yet: then the Workshop one is used.
  const tex = $derived.by(() => {
    const own = faceSet(look.theme)
    return own.top && own.left && own.right ? own : faceSet('workshop')
  })
  const textured = $derived(!!(tex.top && tex.left && tex.right))
  const bg = $derived(
    look.theme === 'bside'
      ? ''
      : (ui.textures[backgroundFor(inst.loader, look.theme)] ?? ui.textures[backgroundFor(inst.loader, 'workshop')] ?? ui.textures['dirt'] ?? ''),
  )

  // Isometric faces: origin, then where the texture's x and y axes go (16 px texture -> these units).
  const faces = [
    { key: 'top', o: [50, 8], u: [40, 20], v: [-40, 20], shade: 0 },
    { key: 'left', o: [10, 28], u: [40, 20], v: [0, 45], shade: 0.22 },
    { key: 'right', o: [50, 48], u: [40, -20], v: [0, 45], shade: 0.42 },
  ] as const
  const matrix = (f: (typeof faces)[number]) =>
    `matrix(${f.u[0] / 16} ${f.u[1] / 16} ${f.v[0] / 16} ${f.v[1] / 16} ${f.o[0]} ${f.o[1]})`
  const outline = (f: (typeof faces)[number]) =>
    [
      [f.o[0], f.o[1]],
      [f.o[0] + f.u[0], f.o[1] + f.u[1]],
      [f.o[0] + f.u[0] + f.v[0], f.o[1] + f.u[1] + f.v[1]],
      [f.o[0] + f.v[0], f.o[1] + f.v[1]],
    ]
      .map((p) => p.join(','))
      .join(' ')

  // Fallback cube (no game downloaded yet): grass-like shades.
  const fallback = $derived.by(() => {
    let seed = hash(inst.id)
    const rnd = () => {
      seed = Math.imul(seed ^ (seed >>> 15), 2246822507) >>> 0
      return (seed % 1000) / 1000
    }
    const colors = ['#6aa84f', '#8a5a36', '#8a5a36']
    const out: { pts: string; fill: string }[] = []
    faces.forEach((f, fi) => {
      for (let i = 0; i < 4; i++)
        for (let j = 0; j < 4; j++) {
          const p = (a: number, b: number) =>
            `${(f.o[0] + (f.u[0] * a + f.v[0] * b) / 4).toFixed(2)},${(f.o[1] + (f.u[1] * a + f.v[1] * b) / 4).toFixed(2)}`
          const n = parseInt(colors[fi].slice(1), 16)
          const k = (1 - f.shade) * (0.86 + rnd() * 0.24)
          const c = (v: number) => Math.min(255, Math.round(v * k))
          out.push({ pts: [p(i, j), p(i + 1, j), p(i + 1, j + 1), p(i, j + 1)].join(' '), fill: `rgb(${c(n >> 16)},${c((n >> 8) & 255)},${c(n & 255)})` })
        }
    })
    return out
  })
</script>

<div class="art" class:light={isLightCover(inst.id)} class:fixed={size > 0} style:width={size > 0 ? `${size}px` : null} style:height={size > 0 ? `${size}px` : null}>
  {#if custom}
    <img src={custom} alt="" />
  {:else}
    {#if bg}<div class="tiles" style="background-image:url({bg})"></div>{/if}
    <svg viewBox="0 0 100 100" aria-hidden="true">
      {#if textured}
        {#each faces as f}
          <image href={tex[f.key]} width="16" height="16" transform={matrix(f)} preserveAspectRatio="none" />
          {#if f.shade > 0}<polygon points={outline(f)} fill="#000" fill-opacity={f.shade} />{/if}
        {/each}
      {:else}
        {#each fallback as c}<polygon points={c.pts} fill={c.fill} />{/each}
      {/if}
    </svg>
  {/if}
</div>

<style>
  .art {
    position: relative; overflow: hidden; display: grid; place-items: center;
    background: var(--art-bg);
    width: 100%; height: 100%;
  }
  /* Tiled block texture, darkened like the game's old menu background. */
  .tiles {
    position: absolute; inset: 0;
    background-size: 48px 48px; background-repeat: repeat;
    image-rendering: pixelated;
  }
  .tiles::after {
    content: ''; position: absolute; inset: 0;
    background: radial-gradient(circle at 50% 45%, rgba(var(--art-shade), 0.12), rgba(var(--art-shade), 0.58) 85%);
  }
  .art.light { background: var(--art-bg-light); }
  .art.fixed { box-shadow: var(--frame); flex-shrink: 0; }
  .art.fixed .tiles { background-size: 24px 24px; }
  img, svg { position: relative; }
  img { width: 100%; height: 100%; object-fit: cover; display: block; }
  svg { width: 62%; height: 62%; filter: var(--art-filter); shape-rendering: crispEdges; }
  svg image { image-rendering: pixelated; }
  .art:not(.fixed) svg { width: auto; height: 70%; }
</style>
