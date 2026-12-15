<script lang="ts">
  /** A flat front view of a player, cut from a skin texture (for the skin library cards). */
  let { url, slim = false, scale = 3 }: { url: string; slim?: boolean; scale?: number } = $props()

  // Old 64x32 skins have no left arm/leg or second layer below the head.
  let legacy = $state(false)
  $effect(() => {
    const img = new Image()
    img.onload = () => (legacy = img.naturalHeight === 32)
    img.src = url
  })

  type P = { x: number; y: number; w: number; h: number; u: number; v: number; flip?: boolean }
  const aw = $derived(slim ? 3 : 4)
  const parts = $derived.by<P[]>(() => {
    const base: P[] = [
      { x: 4, y: 0, w: 8, h: 8, u: 8, v: 8 },
      { x: 4, y: 8, w: 8, h: 12, u: 20, v: 20 },
      { x: 4 - aw, y: 8, w: aw, h: 12, u: 44, v: 20 },
      legacy ? { x: 12, y: 8, w: aw, h: 12, u: 44, v: 20, flip: true } : { x: 12, y: 8, w: aw, h: 12, u: 36, v: 52 },
      { x: 4, y: 20, w: 4, h: 12, u: 4, v: 20 },
      legacy ? { x: 8, y: 20, w: 4, h: 12, u: 4, v: 20, flip: true } : { x: 8, y: 20, w: 4, h: 12, u: 20, v: 52 },
      { x: 4, y: 0, w: 8, h: 8, u: 40, v: 8 }, // hat
    ]
    if (!legacy)
      base.push(
        { x: 4, y: 8, w: 8, h: 12, u: 20, v: 36 },
        { x: 4 - aw, y: 8, w: aw, h: 12, u: 44, v: 36 },
        { x: 12, y: 8, w: aw, h: 12, u: 52, v: 52 },
        { x: 4, y: 20, w: 4, h: 12, u: 4, v: 36 },
        { x: 8, y: 20, w: 4, h: 12, u: 4, v: 52 },
      )
    return base
  })
</script>

<div class="thumb" style="width:{16 * scale}px; height:{32 * scale}px" aria-hidden="true">
  {#each parts as p}
    <i
      class:flip={p.flip}
      style="left:{p.x * scale}px; top:{p.y * scale}px; width:{p.w * scale}px; height:{p.h * scale}px;
        background-image:url({url}); background-size:{64 * scale}px {(legacy ? 32 : 64) * scale}px;
        background-position:{-p.u * scale}px {-p.v * scale}px"
    ></i>
  {/each}
</div>

<style>
  .thumb { position: relative; flex-shrink: 0; filter: drop-shadow(0 6px 8px rgba(0, 0, 0, 0.45)); }
  i { position: absolute; image-rendering: pixelated; }
  i.flip { transform: scaleX(-1); }
</style>
