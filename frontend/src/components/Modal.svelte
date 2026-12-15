<script lang="ts">
  import type { Snippet } from 'svelte'
  import { fade, scale } from 'svelte/transition'
  import { backOut, cubicIn } from 'svelte/easing'

  let { title, onclose, children, width = 520 }: { title: string; onclose: () => void; children: Snippet; width?: number } = $props()

  function key(e: KeyboardEvent) {
    if (e.key === 'Escape') onclose()
  }
</script>

<svelte:window onkeydown={key} />

<div class="backdrop" role="presentation" transition:fade|global={{ duration: 180 }} onclick={(e) => e.target === e.currentTarget && onclose()}>
  <div class="modal card" in:scale|global={{ start: 0.9, duration: 340, easing: backOut }} out:scale|global={{ start: 0.96, duration: 140, easing: cubicIn }} role="dialog" aria-modal="true" aria-label={title} style:width="{width}px">
    <header>
      <h2 class="heading small">{title}</h2>
      <button class="x" onclick={onclose} aria-label="Close">×</button>
    </header>
    {@render children()}
  </div>
</div>

<style>
  .backdrop {
    position: fixed; inset: 0; z-index: 50;
    background: rgba(0, 0, 0, 0.62);
    display: grid; place-items: center;
    backdrop-filter: blur(10px);
    -webkit-backdrop-filter: blur(10px);
  }
  .modal {
    max-width: calc(100vw - 48px); max-height: calc(100vh - 48px); overflow: auto;
    padding: 22px 24px; background: var(--popup); border-radius: 22px;
    box-shadow: 0 1px 0 rgba(255, 255, 255, 0.06) inset, 0 30px 80px rgba(0, 0, 0, 0.6);
  }
  header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
  .small { font-size: 18px; font-weight: 700; }
  .x {
    width: 28px; height: 28px; border-radius: 50%; border: none; background: var(--glass-fill);
    font-size: 17px; color: var(--text-dim); cursor: pointer; line-height: 1; display: grid; place-items: center;
  }
  .x:hover { color: var(--text); background: var(--glass-fill-hi); }
</style>
