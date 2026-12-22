<script lang="ts">
  import { tick } from 'svelte'

  /**
   * The hover text for every [data-tip] element. One floating box for the whole window, placed
   * so it never leaves the screen or gets cut by the panel its element is in.
   */
  let text = $state('')
  let box: HTMLDivElement | undefined = $state()
  let x = $state(0)
  let y = $state(0)
  let from: Element | null = null

  async function show(el: Element | null) {
    if (el === from) return
    from = el
    text = el?.getAttribute('data-tip') ?? ''
    if (!el || !text) return
    await tick()
    if (!box || from !== el) return
    const r = el.getBoundingClientRect()
    const w = box.offsetWidth
    const h = box.offsetHeight
    x = Math.round(Math.max(10, Math.min(r.left + r.width / 2 - w / 2, window.innerWidth - w - 10)))
    y = Math.round(r.bottom + 10 + h > window.innerHeight - 8 ? r.top - h - 10 : r.bottom + 10)
  }
  const find = (e: Event) => (e.target instanceof Element ? e.target.closest('[data-tip]') : null)
</script>

<svelte:window
  onpointerover={(e) => show(find(e))}
  onpointerdown={() => show(null)}
  onfocusin={(e) => e.target instanceof Element && e.target.matches(':focus-visible') && show(find(e))}
  onfocusout={() => show(null)}
  onscrollcapture={() => show(null)}
  onblur={() => show(null)}
/>

{#if text}
  {#key text}<div class="tip" role="tooltip" bind:this={box} style:left="{x}px" style:top="{y}px">{text}</div>{/key}
{/if}

<style>
  .tip {
    position: fixed; z-index: 300; width: max-content; max-width: 270px; padding: 7px 11px; pointer-events: none;
    background: var(--bg-canvas); box-shadow: var(--frame), inset 0 0 0 2px var(--brand-line), var(--drop);
    font-size: 12.5px; line-height: 1.4; color: var(--text); animation: pop-in 0.16s var(--ease-spring) backwards;
  }
</style>
