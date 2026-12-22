<script lang="ts">
  import type { Snippet } from 'svelte'
  import { t } from '../lib/i18n'
  import { ms } from '../lib/look.svelte'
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

<div class="backdrop" role="presentation" transition:fade|global={{ duration: ms(180) }} onclick={(e) => e.target === e.currentTarget && onclose()}>
  <div class="modal" class:danger in:scale|global={{ start: 0.88, duration: ms(280), easing: backOut }} out:scale|global={{ start: 0.94, duration: ms(140), easing: cubicIn }} role="dialog" aria-modal="true" aria-label={title} style:width="{width}px">
    <header>
      <h2>{title}</h2>
      <button class="x" onclick={onclose} aria-label={t('common.close')}>
        <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18" /></svg>
      </button>
    </header>
    {@render children()}
  </div>
</div>

<style>
  .backdrop {
    position: fixed; inset: 0; z-index: 50;
    background: rgba(16, 9, 5, 0.74);
    display: grid; place-items: center;
  }
  .modal { max-width: calc(100vw - 48px); max-height: calc(100vh - 56px); overflow: auto; padding: 0 24px 24px; background: var(--bg-surface); box-shadow: var(--shadow-modal); }
  .modal.danger { box-shadow: var(--frame), inset 0 0 0 2px var(--danger), var(--drop); }
  .modal.danger h2 { color: var(--danger-text); }
  header { position: sticky; top: 0; z-index: 3; display: flex; justify-content: space-between; align-items: center; gap: 12px; margin: 0 -24px 20px; padding: 13px 18px 14px 24px; background: var(--wall); background-color: var(--bg-sidebar); image-rendering: pixelated; box-shadow: inset 0 2px 0 rgba(var(--tint), 0.14), 0 2px 0 var(--edge); }
  h2 { font-family: var(--font-title); font-size: 28px; font-weight: 400; line-height: 1.2; overflow-wrap: anywhere; text-shadow: 0 2px 0 rgba(0, 0, 0, 0.5); }
  .x {
    width: 30px; height: 30px; border: none; background: transparent;
    color: var(--text-dim); cursor: pointer; display: grid; place-items: center; flex-shrink: 0;
    transition: background 150ms, color 150ms;
  }
  .x:hover { color: var(--text); background: rgba(var(--nav-shade), 0.6); }
  .x svg { transition: transform 240ms var(--ease-spring); }
  .x:hover svg { transform: rotate(90deg); }
</style>
