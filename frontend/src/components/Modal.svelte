<script lang="ts">
  import type { Snippet } from 'svelte'

  let { title, onclose, children, width = 520 }: { title: string; onclose: () => void; children: Snippet; width?: number } = $props()

  function key(e: KeyboardEvent) {
    if (e.key === 'Escape') onclose()
  }
</script>

<svelte:window onkeydown={key} />

<div class="backdrop" role="presentation" onclick={(e) => e.target === e.currentTarget && onclose()}>
  <div class="modal card" role="dialog" aria-modal="true" aria-label={title} style:width="{width}px">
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
    background: rgba(6, 2, 18, 0.72);
    display: grid; place-items: center;
    backdrop-filter: blur(2px);
  }
  .modal {
    max-width: calc(100vw - 48px); max-height: calc(100vh - 48px); overflow: auto;
    padding: 20px 22px; background: var(--bg-2);
    box-shadow: 0 20px 60px rgba(0, 0, 0, 0.5);
  }
  header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
  .small { font-size: 15px; }
  .x { background: none; border: none; font-size: 22px; color: var(--text-dim); cursor: pointer; line-height: 1; }
  .x:hover { color: var(--text); }
</style>
