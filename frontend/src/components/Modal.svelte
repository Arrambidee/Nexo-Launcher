<script lang="ts">
  import type { Snippet } from 'svelte'
  import { fade, scale } from 'svelte/transition'
  import { backOut, cubicIn } from 'svelte/easing'

  let {
    title,
    onclose,
    children,
    width = 500,
    danger = false,
  }: { title: string; onclose: () => void; children: Snippet; width?: number; danger?: boolean } = $props()

  function key(e: KeyboardEvent) {
    if (e.key === 'Escape') onclose()
  }
</script>

<svelte:window onkeydown={key} />

<div class="backdrop" role="presentation" transition:fade|global={{ duration: 180 }} onclick={(e) => e.target === e.currentTarget && onclose()}>
  <div class="modal" class:danger in:scale|global={{ start: 0.96, duration: 300, easing: backOut }} out:scale|global={{ start: 0.97, duration: 140, easing: cubicIn }} role="dialog" aria-modal="true" aria-label={title} style:width="{width}px">
    <header>
      <h2>{title}</h2>
      <button class="x" onclick={onclose} aria-label="Close">
        <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18" /></svg>
      </button>
    </header>
    {@render children()}
  </div>
</div>

<style>
  .backdrop {
    position: fixed; inset: 0; z-index: 50;
    background: rgba(5, 6, 10, 0.72);
    display: grid; place-items: center;
    backdrop-filter: blur(6px);
    -webkit-backdrop-filter: blur(6px);
  }
  .modal {
    max-width: calc(100vw - 48px); max-height: calc(100vh - 48px); overflow: auto;
    padding: 24px; background: var(--bg-surface); border-radius: var(--radius-lg);
    box-shadow: var(--shadow-modal);
  }
  .modal.danger { box-shadow: 0 24px 48px rgba(0, 0, 0, 0.75), 0 0 0 1px rgba(239, 68, 68, 0.35); }
  .modal.danger h2 { color: var(--danger-text); }
  header { display: flex; justify-content: space-between; align-items: center; gap: 12px; margin-bottom: 18px; }
  h2 { font-size: 20px; font-weight: 700; letter-spacing: -0.01em; }
  .x {
    width: 30px; height: 30px; border-radius: var(--radius-sm); border: none; background: transparent;
    color: var(--text-faint); cursor: pointer; display: grid; place-items: center; flex-shrink: 0;
    transition: background 150ms, color 150ms;
  }
  .x:hover { color: var(--text); background: var(--bg-surface-hover); }
</style>
