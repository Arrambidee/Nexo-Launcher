<script lang="ts">
  import { onDestroy } from 'svelte'
  import { t } from '../lib/i18n'

  /**
   * A 3D player built with CSS from the account's skin texture. It turns slowly, can be
   * dragged around, and plays a small idle pose with a wave now and then.
   */
  let { url, slim = false, scale = 7 }: { url: string; slim?: boolean; scale?: number } = $props()

  // Old 64x32 skins have no separate left arm/leg: those mirror the right ones.
  let legacy = $state(false)
  $effect(() => {
    const img = new Image()
    img.onload = () => (legacy = img.naturalHeight === 32)
    img.src = url
  })

  type UV = [number, number] // texture origin of a cuboid's unwrapped faces
  interface Part {
    id: string
    x: number // position in skin pixels inside the 16 x 32 figure
    y: number
    w: number
    h: number
    d: number
    uv: UV
    over?: UV // second layer (hat, jacket, sleeves, pants)
    mirror?: boolean
    pivot?: string
  }

  const armW = $derived(slim ? 3 : 4)
  const parts = $derived<Part[]>([
    { id: 'head', x: 4, y: 0, w: 8, h: 8, d: 8, uv: [0, 0], over: [32, 0], pivot: '50% 100%' },
    { id: 'body', x: 4, y: 8, w: 8, h: 12, d: 4, uv: [16, 16], over: legacy ? undefined : [16, 32] },
    { id: 'arm-r', x: 4 - armW, y: 8, w: armW, h: 12, d: 4, uv: [40, 16], over: legacy ? undefined : [40, 32], pivot: '50% 2px' },
    legacy
      ? { id: 'arm-l', x: 12, y: 8, w: armW, h: 12, d: 4, uv: [40, 16], mirror: true, pivot: '50% 2px' }
      : { id: 'arm-l', x: 12, y: 8, w: armW, h: 12, d: 4, uv: [32, 48], over: [48, 48], pivot: '50% 2px' },
    { id: 'leg-r', x: 4, y: 20, w: 4, h: 12, d: 4, uv: [0, 16], over: legacy ? undefined : [0, 32], pivot: '50% 0' },
    legacy
      ? { id: 'leg-l', x: 8, y: 20, w: 4, h: 12, d: 4, uv: [0, 16], mirror: true, pivot: '50% 0' }
      : { id: 'leg-l', x: 8, y: 20, w: 4, h: 12, d: 4, uv: [16, 48], over: [0, 48], pivot: '50% 0' },
  ])

  /** The six faces of a w x h x d box whose texture starts at (u, v). */
  function faces(w: number, h: number, d: number, [u, v]: UV) {
    const s = scale
    return [
      { n: 'front', fw: w, fh: h, tu: u + d, tv: v + d, t: `translateZ(${(d * s) / 2}px)` },
      { n: 'back', fw: w, fh: h, tu: u + 2 * d + w, tv: v + d, t: `rotateY(180deg) translateZ(${(d * s) / 2}px)` },
      { n: 'right', fw: d, fh: h, tu: u, tv: v + d, t: `rotateY(-90deg) translateZ(${(w * s) / 2}px)` },
      { n: 'left', fw: d, fh: h, tu: u + d + w, tv: v + d, t: `rotateY(90deg) translateZ(${(w * s) / 2}px)` },
      { n: 'top', fw: w, fh: d, tu: u + d, tv: v, t: `rotateX(90deg) translateZ(${(h * s) / 2}px)` },
      { n: 'bottom', fw: w, fh: d, tu: u + d + w, tv: v, t: `rotateX(-90deg) translateZ(${(h * s) / 2}px)` },
    ]
  }

  // Turning: slow spin until the user drags, then it stays where they leave it.
  let angle = $state(-28)
  let spinning = $state(true)
  let dragging = $state(false)
  let lastX = 0
  let raf = 0
  let last = performance.now()
  function tick(now: number) {
    if (spinning && !dragging) angle += ((now - last) / 1000) * 22
    last = now
    raf = requestAnimationFrame(tick)
  }
  raf = requestAnimationFrame(tick)
  onDestroy(() => cancelAnimationFrame(raf))

  function down(e: PointerEvent) {
    dragging = true
    spinning = false
    lastX = e.clientX
    ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
  }
  function move(e: PointerEvent) {
    if (!dragging) return
    angle += (e.clientX - lastX) * 0.6
    lastX = e.clientX
  }
  function up() {
    dragging = false
  }

  /** Turns to face the front (0) or the back (180) by the shortest way. */
  export function face(target: 0 | 180) {
    spinning = false
    const cur = ((angle % 360) + 360) % 360
    let diff = target - cur
    if (diff > 180) diff -= 360
    if (diff < -180) diff += 360
    angle += diff
  }
  export function spin() {
    spinning = true
  }
</script>

<div
  class="scene"
  style="--s:{scale}px; --skin:url({url}); --sh:{legacy ? 32 : 64}"
  onpointerdown={down}
  onpointermove={move}
  onpointerup={up}
  onpointercancel={up}
  role="img"
  aria-label={t('account.skinPreview')}
>
  <div class="figure" class:snap={!spinning && !dragging} style="transform: rotateX(-12deg) rotateY({angle}deg)">
    {#each parts as p (p.id)}
      <div
        class="part {p.id}"
        style="left:{p.x * scale}px; top:{p.y * scale}px; width:{p.w * scale}px; height:{p.h * scale}px; transform-origin:{p.pivot ?? '50% 50%'}"
      >
        <div class="body" class:mirror={p.mirror}>
          {#each faces(p.w, p.h, p.d, p.uv) as f}
            <div
              class="face {f.n}"
              style="width:{f.fw * scale}px; height:{f.fh * scale}px; left:{((p.w - f.fw) * scale) / 2}px; top:{((p.h - f.fh) * scale) / 2}px; background-position:{-f.tu * scale}px {-f.tv * scale}px; transform:{f.t}"
            ></div>
          {/each}
        </div>
        {#if p.over}
          <div class="body over">
            {#each faces(p.w, p.h, p.d, p.over) as f}
              <div
                class="face {f.n}"
                style="width:{f.fw * scale}px; height:{f.fh * scale}px; left:{((p.w - f.fw) * scale) / 2}px; top:{((p.h - f.fh) * scale) / 2}px; background-position:{-f.tu * scale}px {-f.tv * scale}px; transform:{f.t}"
              ></div>
            {/each}
          </div>
        {/if}
      </div>
    {/each}
  </div>
  <div class="shadow"></div>
</div>

<style>
  .scene {
    position: relative; width: calc(16 * var(--s) + 80px); height: calc(32 * var(--s) + 40px);
    perspective: 900px; cursor: grab; touch-action: none; display: grid; place-items: center;
  }
  .scene:active { cursor: grabbing; }
  .figure {
    position: relative; width: calc(16 * var(--s)); height: calc(32 * var(--s));
    transform-style: preserve-3d;
    animation: breathe 3.4s ease-in-out infinite;
  }
  .figure.snap { transition: transform 0.6s var(--ease-out); }
  .part { position: absolute; transform-style: preserve-3d; }
  .body { position: absolute; inset: 0; transform-style: preserve-3d; }
  .body.mirror { transform: scaleX(-1); }
  /* The second layer sits a little outside the first, like in the game. */
  .body.over { transform: scale3d(1.12, 1.07, 1.12); }
  .head .body.over { transform: scale3d(1.13, 1.13, 1.13); }
  .face {
    position: absolute; backface-visibility: hidden;
    background-image: var(--skin);
    background-size: calc(64 * var(--s)) calc(var(--sh) * var(--s));
    image-rendering: pixelated;
  }
  /* Light from the front-left, so the sides read as 3D. */
  .face.left::after, .face.right::after, .face.top::after, .face.bottom::after, .face.back::after {
    content: ''; position: absolute; inset: 0; pointer-events: none; background: #000;
  }
  .face.right::after { opacity: 0.12; }
  .face.left::after { opacity: 0.28; }
  .face.top::after { opacity: 0; }
  .face.bottom::after { opacity: 0.4; }
  .face.back::after { opacity: 0.18; }

  /* Idle pose: breathing, arms swinging softly, a look around and a wave now and then. */
  .head { animation: look 9s ease-in-out infinite; }
  .arm-r { animation: wave 9s ease-in-out infinite; }
  .arm-l { animation: sway 3.4s ease-in-out infinite; }
  .leg-r { animation: none; }
  @keyframes breathe { 0%, 100% { translate: 0 0; } 50% { translate: 0 -3px; } }
  @keyframes sway { 0%, 100% { transform: rotateX(4deg) rotateZ(-3deg); } 50% { transform: rotateX(-4deg) rotateZ(-5deg); } }
  @keyframes look {
    0%, 30%, 100% { transform: rotateY(0) rotateX(0); }
    40%, 52% { transform: rotateY(-22deg) rotateX(-6deg); }
    62%, 74% { transform: rotateY(16deg) rotateX(4deg); }
  }
  @keyframes wave {
    0%, 55%, 100% { transform: rotateX(-4deg) rotateZ(3deg); }
    62% { transform: rotateX(0) rotateZ(160deg); }
    66% { transform: rotateX(0) rotateZ(135deg); }
    70% { transform: rotateX(0) rotateZ(165deg); }
    74% { transform: rotateX(0) rotateZ(135deg); }
    78% { transform: rotateX(0) rotateZ(160deg); }
    86% { transform: rotateX(-4deg) rotateZ(3deg); }
  }
  .shadow {
    position: absolute; bottom: 10px; left: 50%; width: calc(12 * var(--s)); height: 14px; translate: -50% 0;
    background: radial-gradient(ellipse, rgba(0, 0, 0, 0.55), transparent 70%); pointer-events: none;
  }
</style>
