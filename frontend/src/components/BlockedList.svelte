<script lang="ts">
  import { onMount } from 'svelte'
  import { t } from '../lib/i18n'
  import { ui, blockedKey } from '../lib/state.svelte'
  import { OpenDownloadsFolder, OpenURL, WatchBlocked } from '../../wailsjs/go/main/App'
  import type { content } from '../../wailsjs/go/models'

  /**
   * Files Nexo could not download itself. For CurseForge files whose author only allows
   * downloads on CurseForge, "Download" opens that exact file there, and Nexo installs it
   * by itself when it shows up in the Downloads folder (checked by its fingerprint).
   */
  let { items, instanceId }: { items: content.Manual[]; instanceId: string } = $props()

  const watchable = (m: content.Manual) => !!m.fileName && !!m.entry && !!instanceId
  const statusOf = (m: content.Manual) => (m.fileName ? ui.blocked[blockedKey(instanceId, m.fileName)] : undefined)
  const anyWatch = $derived(items.some(watchable))
  const left = $derived(items.filter((m) => watchable(m) && statusOf(m) !== 'done').length)
  let clicked: Record<string, boolean> = $state({})

  function download(m: content.Manual) {
    clicked[m.fileName ?? ''] = true
    OpenURL(m.downloadPage || m.url)
  }

  function open(url: string, e: Event) {
    e.preventDefault()
    if (url) OpenURL(url)
  }

  onMount(() => {
    if (instanceId && anyWatch) WatchBlocked(instanceId, items).catch(() => {})
  })
</script>

{#if anyWatch}
  <p class="hint">{t('blocked.hint')}</p>
{/if}

<ul class="list">
  {#each items as m, i (m.fileName || m.title + i)}
    {@const st = statusOf(m)}
    <li class:done={st === 'done'}>
      <span class="dot" class:ok={st === 'done'} class:err={st && st !== 'done'} class:wait={watchable(m) && !st}>
        {#if st === 'done'}✓{:else if st}!{:else if watchable(m)}<span class="spin"></span>{:else}·{/if}
      </span>
      <div class="info">
        <a href={m.url} onclick={(e) => open(m.url, e)} class="name">{m.title} ↗</a>
        <span class="sub">
          {#if st === 'done'}{t('blocked.done')}
          {:else if st}{st}
          {:else if watchable(m)}<span class="mono">{m.fileName}</span> · {clicked[m.fileName ?? ''] ? t('blocked.waiting') : t('blocked.ready')}
          {:else}{m.reason}{/if}
        </span>
      </div>
      {#if watchable(m) && st !== 'done'}
        <button class="btn small primary" onclick={() => download(m)}>{t('blocked.download')}</button>
      {:else if !watchable(m) && m.url}
        <button class="btn small" onclick={() => OpenURL(m.url)}>{t('blocked.openPage')}</button>
      {/if}
    </li>
  {/each}
</ul>

{#if anyWatch}
  <div class="foot">
    {#if left > 0}
      <span class="watching"><span class="pulse"></span>{t('blocked.watching', { n: left })}</span>
    {:else}
      <span class="all">✓ {t('blocked.allDone')}</span>
    {/if}
    <button class="link" onclick={() => OpenDownloadsFolder()}>{t('blocked.openDownloads')}</button>
  </div>
{/if}

<style>
  .hint { margin: 0 0 12px; font-size: 13px; color: var(--text-dim); line-height: 1.5; }
  .list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 6px; max-height: 50vh; overflow: auto; }
  li { display: flex; align-items: center; gap: 12px; padding: 10px 12px; border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); background: var(--bg-surface); transition: border-color 0.2s, background 0.2s; }
  li.done { border-color: rgba(34, 197, 94, 0.35); background: rgba(34, 197, 94, 0.06); }
  .dot { width: 22px; height: 22px; border-radius: 50%; display: grid; place-items: center; flex-shrink: 0; font-size: 12px; font-weight: 800; color: var(--text-faint); background: var(--bg-elevated); }
  .dot.ok { background: rgba(34, 197, 94, 0.18); color: #4ade80; }
  .dot.err { background: rgba(239, 68, 68, 0.18); color: #f87171; }
  .spin { width: 10px; height: 10px; border-radius: 50%; border: 2px solid var(--text-faint); border-top-color: var(--brand-hover); animation: spin 0.9s linear infinite; }
  .info { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 2px; }
  .name { font-size: 13px; font-weight: 600; color: var(--text); }
  .name:hover { color: var(--brand-hover); }
  .sub { font-size: 11px; color: var(--text-faint); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .btn.small { height: 28px; padding: 0 12px; font-size: 12px; flex-shrink: 0; }
  .foot { display: flex; justify-content: space-between; align-items: center; margin-top: 12px; font-size: 12px; }
  .watching { display: inline-flex; align-items: center; gap: 8px; color: var(--text-dim); }
  .pulse { width: 8px; height: 8px; border-radius: 50%; background: var(--brand); animation: pulse 1.6s ease-in-out infinite; }
  .all { color: var(--success); font-weight: 600; }
  .link { background: none; border: none; padding: 0; color: var(--brand-hover); cursor: pointer; font: inherit; }
  .link:hover { text-decoration: underline; }
  @keyframes spin { to { transform: rotate(360deg); } }
  @keyframes pulse { 50% { opacity: 0.3; } }
</style>
