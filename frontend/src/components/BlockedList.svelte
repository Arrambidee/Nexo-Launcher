<script lang="ts">
  import { onMount } from 'svelte'
  import { t } from '../lib/i18n'
  import { goText } from '../lib/gotext'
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
        {#if st === 'done'}<svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="3.4"><path d="M5 12.5l4.5 4.5L19 7.5" /></svg>{:else if st}!{:else if watchable(m)}<span class="spin"></span>{:else}·{/if}
      </span>
      <div class="info">
        <a href={m.url} onclick={(e) => open(m.url, e)} class="name">{m.title} ↗</a>
        <span class="sub">
          {#if st === 'done'}{t('blocked.done')}
          {:else if st}{st}
          {:else if watchable(m)}<span class="mono">{m.fileName}</span> · {clicked[m.fileName ?? ''] ? t('blocked.waiting') : t('blocked.ready')}
          {:else}{goText(m.reason)}{/if}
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
      <span class="all">{t('blocked.allDone')}</span>
    {/if}
    <button class="link" onclick={() => OpenDownloadsFolder()}>{t('blocked.openDownloads')}</button>
  </div>
{/if}

<style>
  .hint { margin: 0 0 12px; font-size: 13px; color: var(--text-dim); line-height: 1.5; }
  .list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 6px; max-height: 50vh; overflow: auto; }
  li { display: flex; align-items: center; gap: 12px; padding: 10px 12px; background: rgba(0, 0, 0, 0.2); }
  li.done { background: var(--success-bg); }
  .dot { width: 22px; height: 22px; display: grid; place-items: center; flex-shrink: 0; font-size: 12px; font-weight: 600; color: var(--text-faint); background: var(--bg-elevated); }
  .dot.ok { background: var(--success-bg); color: var(--success); }
  .dot.err { background: var(--danger-bg); color: var(--danger-text); }
  .info { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 2px; }
  .name { font-size: 13px; font-weight: 600; color: var(--text); }
  .name:hover { color: var(--brand-hover); }
  .sub { font-size: 12.5px; line-height: 1.45; color: var(--text-dim); overflow-wrap: anywhere; }
  .foot { display: flex; justify-content: space-between; align-items: center; margin-top: 12px; font-size: 12px; }
  .watching { display: inline-flex; align-items: center; gap: 8px; color: var(--text-dim); }
  .pulse { width: 8px; height: 8px; background: var(--brand); animation: blink 1.4s steps(2) infinite; }
  .all { color: var(--success); font-weight: 600; }
  .link { background: none; border: none; padding: 0; color: var(--brand-hover); cursor: pointer; font: inherit; }
  .link:hover { text-decoration: underline; }
</style>
