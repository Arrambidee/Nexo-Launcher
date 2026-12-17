<script lang="ts">
  import { onDestroy, onMount } from 'svelte'
  import { t, type StringKey } from '../lib/i18n'
  import { bytes } from '../lib/format'
  import { refreshInstances, toast, ask, ui } from '../lib/state.svelte'
  import { AddContentFiles, DetectSides, IdentifyContent, OpenURL, RemoveContent, SetContentEnabled, SyncInstance } from '../../wailsjs/go/main/App'
  import { OnFileDrop, OnFileDropOff } from '../../wailsjs/runtime/runtime'
  import type { content, instance } from '../../wailsjs/go/models'
  import SourceBadge from './SourceBadge.svelte'
  import LogsView from './LogsView.svelte'
  import ConsoleView from './ConsoleView.svelte'
  import WorldsView from './WorldsView.svelte'

  let {
    inst,
    updates = {},
    busy: jobBusy = false,
    onupdate,
    onadd,
    tab = $bindable('mod'),
  }: {
    inst: instance.Instance
    updates?: Record<string, content.Update>
    busy?: boolean
    onupdate?: (list: content.Update[]) => void
    onadd?: (type: string) => void
    tab?: string
  } = $props()

  const updateFor = (c: instance.Content) => updates[c.type + '|' + c.fileName.toLowerCase()]
  const pending = $derived(Object.values(updates).filter((u) => u.allowed))

  const tabs = ['mod', 'resourcepack', 'shader'] as const
  const running = $derived(ui.running.includes(inst.id))
  const isLogs = $derived(tab === 'logs' || tab === 'console' || tab === 'worlds')
  let filter = $state('')
  let busy = $state(false)
  let dragging = $state(false)

  const all = $derived(inst.content ?? [])
  const count = (ty: string) => all.filter((c) => c.type === ty).length
  const manualCount = $derived(all.filter((c) => c.source === 'manual').length)
  /** Quick filter chips above the list. */
  type Show = 'all' | 'update' | 'enabled' | 'disabled' | 'client' | 'server' | 'both'
  let show: Show = $state('all')
  const inTab = $derived(all.filter((c) => c.type === tab))
  const matches = (c: instance.Content, s: Show) =>
    s === 'all'
      ? true
      : s === 'update'
        ? !!updateFor(c)
        : s === 'enabled'
          ? c.enabled
          : s === 'disabled'
            ? !c.enabled
            : c.side === s
  const showCount = (s: Show) => inTab.filter((c) => matches(c, s)).length
  const chips = $derived(
    tab === 'mod'
      ? (['all', 'update', 'enabled', 'disabled', 'client', 'server', 'both'] as Show[])
      : (['all', 'update', 'enabled', 'disabled'] as Show[]),
  )
  let filterOpen = $state(false)
  const isMods = $derived(tab === 'mod')
  $effect(() => {
    tab
    show = 'all'
  })

  /** Click a column title to sort by it; click again to flip the order. */
  type SortKey = 'name' | 'action' | 'env' | 'active'
  let sortKey: SortKey = $state('name')
  let sortDesc = $state(false)
  function sortBy(k: SortKey) {
    if (sortKey === k) sortDesc = !sortDesc
    else {
      sortKey = k
      sortDesc = false
    }
  }
  const envRank: Record<string, number> = { client: 0, both: 1, server: 2 }
  function rank(c: instance.Content): number {
    switch (sortKey) {
      case 'action':
        return updateFor(c) ? 0 : 1 // with an update first
      case 'env':
        return envRank[c.side ?? ''] ?? 3 // unknown last
      case 'active':
        return c.enabled ? 0 : 1
      default:
        return 0
    }
  }

  const items = $derived(
    inTab
      .filter((c) => matches(c, show))
      .filter((c) => !filter || c.title.toLowerCase().includes(filter.toLowerCase()) || c.fileName.toLowerCase().includes(filter.toLowerCase()))
      .sort((a, b) => {
        const d = rank(a) - rank(b)
        if (d !== 0) return sortDesc ? -d : d
        const n = a.title.localeCompare(b.title)
        return sortKey === 'name' && sortDesc ? -n : n
      }),
  )

  async function run(fn: () => Promise<unknown>) {
    busy = true
    try {
      await fn()
      await refreshInstances()
    } catch (e) {
      toast(String(e), 'err')
    } finally {
      busy = false
    }
  }

  function toggle(c: instance.Content) {
    run(() => SetContentEnabled(inst.id, c.type, c.fileName, !c.enabled))
  }

  async function remove(c: instance.Content) {
    if (!(await ask(t('content.removeConfirm', { name: c.title })))) return
    run(() => RemoveContent(inst.id, c.type, c.fileName))
  }

  function identify() {
    run(async () => {
      const n = await IdentifyContent(inst.id)
      toast(t('content.identified', { n }), n > 0 ? 'ok' : 'info')
    })
  }

  function open(url: string, e: Event) {
    e.preventDefault()
    OpenURL(url)
  }

  /** "Just Enough Items" -> "JE", "Sodium" -> "So": shown when a mod has no icon. */
  function initials(title: string): string {
    const words = title.replace(/[^\p{L}\p{N} ]/gu, ' ').split(/\s+/).filter(Boolean)
    if (words.length >= 2) return (words[0][0] + words[1][0]).toUpperCase()
    const w = words[0] ?? '?'
    return w.slice(0, 1).toUpperCase() + w.slice(1, 2).toLowerCase()
  }

  onMount(() => {
    SyncInstance(inst.id)
      .then(refreshInstances)
      .then(() => DetectSides(inst.id))
      .then(refreshInstances)
      .catch(() => {})
    OnFileDrop((_x: number, _y: number, paths: string[]) => {
      dragging = false
      run(async () => {
        const res = await AddContentFiles(inst.id, paths)
        if (res.added > 0) toast(t('content.added', { n: res.added, id: res.identified }), 'ok')
        if (res.errors.length > 0) toast(res.errors.join(' · '), 'err')
      })
    }, false)
  })
  onDestroy(() => OnFileDropOff())
</script>

<svelte:window onclick={() => (filterOpen = false)} onkeydown={(e) => { if (e.key === 'Escape') filterOpen = false }} ondragenter={() => (dragging = true)} ondragleave={(e) => { if (!e.relatedTarget) dragging = false }} />

<div class="bar">
  <div class="tabs">
    {#each tabs as ty}
      <button class="tab" class:active={tab === ty} onclick={() => (tab = ty)}>
        {t(`browse.type.${ty}` as StringKey)} <span class="n">{count(ty)}</span>
      </button>
    {/each}
    <button class="tab" class:active={tab === 'worlds'} onclick={() => (tab = 'worlds')}>
      <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9" /><path d="M3 12h18M12 3c3 3.3 3 14.7 0 18M12 3c-3 3.3-3 14.7 0 18" /></svg>
      {t('worlds.tab')}
    </button>
    <button class="tab" class:active={tab === 'console'} onclick={() => (tab = 'console')}>
      <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 5h16v14H4zM8 10l3 2-3 2M13 15h3" /></svg>
      {t('console.tab')}
      {#if running}<span class="live-dot"></span>{/if}
    </button>
    <button class="tab" class:active={tab === 'logs'} onclick={() => (tab = 'logs')}>
      <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M5 4h14v16H5zM9 9h6M9 13h6M9 17h3" /></svg>
      {t('logs.tab')}
    </button>
  </div>
  {#if !isLogs}
  <div class="bar-actions">
    <div class="search">
      <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 3a7 7 0 1 1 0 14a7 7 0 0 1 0-14zM15.5 15.5L21 21" /></svg>
      <input class="input" placeholder={t('content.filter')} bind:value={filter} />
    </div>
    <div class="filter-wrap">
      <button class="icon-tool" class:on={show !== 'all'} class:open={filterOpen} onclick={(e) => { e.stopPropagation(); filterOpen = !filterOpen }} data-tip={filterOpen ? undefined : t('content.filterBy')} aria-label={t('content.filterBy')}>
        <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M3 4h18l-7 8.5V19l-4 2v-8.5z" /></svg>
        {#if show !== 'all'}<span class="tool-dot"></span>{/if}
      </button>
      {#if filterOpen}
        <div class="fmenu pop" role="menu">
          {#each chips as s}
            <button role="menuitemradio" aria-checked={show === s} class:active={show === s} onclick={() => { show = s; filterOpen = false }}>
              <span class="fm-ico {s}">
                {#if s === 'all'}
                  <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M4 6h16M4 12h16M4 18h16" /></svg>
                {:else if s === 'update'}
                  <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M12 19V5M6 11l6-6 6 6" /></svg>
                {:else if s === 'enabled' || s === 'disabled'}
                  <span class="mini-switch" class:on={s === 'enabled'}></span>
                {:else}
                  {@render sideIcon(s)}
                {/if}
              </span>
              <span class="fm-label">{t(`content.show.${s}` as StringKey)}</span>
              <span class="fm-n mono">{showCount(s)}</span>
              <span class="fm-check">{show === s ? '✓' : ''}</span>
            </button>
          {/each}
        </div>
      {/if}
    </div>
    {#if manualCount > 0}
      <button class="btn" onclick={identify} disabled={busy} title={t('content.identifyHint')}>{t('content.identify', { n: manualCount })}</button>
    {/if}
    {#if pending.length > 1 && !jobBusy}
      <button class="btn upd-all" onclick={() => onupdate?.(pending)}>
        <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M20 12a8 8 0 1 1-2.3-5.6M20 4v5h-5" /></svg>
        {t('updates.allShort')}
        <span class="badge mono">{pending.length}</span>
      </button>
    {/if}
    {#if onadd}
      <button class="btn primary" onclick={() => onadd?.(tab)}>+ {t('instances.browseFor')}</button>
    {/if}
  </div>
  {/if}
</div>

{#snippet sideIcon(side: string)}
  {#if side === 'client'}
    <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="12" rx="2" /><path d="M8 20h8M12 16v4" /></svg>
  {:else if side === 'server'}
    <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><rect x="4" y="3" width="16" height="7" rx="1.5" /><rect x="4" y="14" width="16" height="7" rx="1.5" /><path d="M8 6.5h.01M8 17.5h.01" /></svg>
  {:else}
    <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="4" width="12" height="9" rx="1.5" /><path d="M5 17h6M8 13v4" /><rect x="16" y="5" width="6" height="15" rx="1" /><path d="M19 9h.01M19 13h.01" /></svg>
  {/if}
{/snippet}

{#if dragging}
  <!-- Only shows up while files are dragged over Nexo. -->
  <div class="drop-overlay">
    <div class="drop-box">
      <svg viewBox="0 0 24 24" width="28" height="28" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 15V4M7 9l5-5 5 5M5 20h14" /></svg>
      <span>{t('content.dropHint')}</span>
    </div>
  </div>
{/if}

{#if tab === 'worlds'}
  <WorldsView {inst} />
{:else if tab === 'console'}
  <ConsoleView {inst} />
{:else if tab === 'logs'}
  <LogsView {inst} />
{:else if items.length === 0 && show !== 'all'}
  <div class="card empty-state">
    <p>{t('content.noMatch')}</p>
  </div>
{:else if items.length === 0}
  <div class="card empty-state">
    <p>{t('instances.noContent')}</p>
  </div>
{:else}
  <div class="list" class:busy class:mods={isMods}>
    <div class="head-row">
      <button class="sort" class:on={sortKey === 'name'} onclick={() => sortBy('name')}>
        {t('content.col.name')} <span class="arrow">{sortKey === 'name' ? (sortDesc ? '▼' : '▲') : ''}</span>
      </button>
      <button class="sort col-action" class:on={sortKey === 'action'} onclick={() => sortBy('action')}>
        {t('content.col.action')} <span class="arrow">{sortKey === 'action' ? (sortDesc ? '▼' : '▲') : ''}</span>
      </button>
      {#if isMods}
        <button class="sort col-env" class:on={sortKey === 'env'} onclick={() => sortBy('env')}>
          {t('content.col.env')} <span class="arrow">{sortKey === 'env' ? (sortDesc ? '▼' : '▲') : ''}</span>
        </button>
      {/if}
      <button class="sort col-active" class:on={sortKey === 'active'} onclick={() => sortBy('active')}>
        {t('content.col.active')} <span class="arrow">{sortKey === 'active' ? (sortDesc ? '▼' : '▲') : ''}</span>
      </button>
      <span></span>
    </div>
    {#each items as c, idx (c.type + c.fileName)}
      <div class="row rise" style="--i:{idx}" class:off={!c.enabled}>
        <div class="main-wrap">
          {#if c.iconUrl}<img class="ico" src={c.iconUrl} alt="" loading="lazy" />{:else}<div class="ico ph">{initials(c.title)}</div>{/if}
          <div class="main">
            <div class="title">
              {#if c.pageUrl}<a class="tname" href={c.pageUrl} onclick={(e) => open(c.pageUrl!, e)}>{c.title}</a>{:else}<span class="tname">{c.title}</span>{/if}
              <SourceBadge source={c.source} size={14} labeled />
              {#if c.dependency}<span class="dep">{t('instances.dependency')}</span>{/if}
            </div>
            <div class="sub">
              {#if c.author}
                {#if c.pageUrl}<a class="author" href={c.pageUrl} onclick={(e) => open(c.pageUrl!, e)}>{t('common.by')} {c.author} ↗</a>{:else}<span>{t('common.by')} {c.author}</span>{/if}
                <span class="dot">·</span>
              {/if}
              <span class="mono file">{c.versionNumber || c.fileName}{c.size ? ` · ${bytes(c.size)}` : ''}</span>
            </div>
          </div>
        </div>
        <div class="cell-action">
  {#if updateFor(c) && !jobBusy}
            {@const u = updateFor(c)}
            {#if u.allowed}
              <button class="btn small primary upd" onclick={() => onupdate?.([u])} title={t('updates.versionHint', { from: u.fromVersion || '?', to: u.toVersion })}>↑ {t('updates.one')}</button>
            {:else}
              <a class="btn small upd" href={u.pageUrl} onclick={(e) => open(u.pageUrl, e)} title={t('updates.manualHint')}>{t('updates.getManual')}</a>
            {/if}
          {/if}
        </div>
        {#if isMods}
          <div class="cell-env">
            {#if c.side === 'client' || c.side === 'server' || c.side === 'both'}
              <span class="side {c.side}" data-tip={t(`content.side.${c.side}` as StringKey)}>{@render sideIcon(c.side)}</span>
            {:else}
              <span class="side none" data-tip={t('content.side.unknown')}>–</span>
            {/if}
          </div>
        {/if}
        <div class="cell-active">
            <button class="switch" class:on={c.enabled} onclick={() => toggle(c)} aria-label={c.enabled ? t('content.disable') : t('content.enable')} title={c.enabled ? t('content.disable') : t('content.enable')}>
            <span></span>
          </button>
        </div>
          <button class="icon-btn" onclick={() => remove(c)} title={t('content.remove')} aria-label={t('content.remove')}>
            <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13" /></svg>
          </button>
      </div>
    {/each}
  </div>
{/if}

{#if !isLogs}<p class="tip">{t('content.dropTip')}</p>{/if}

<style>
  .bar {
    display: flex; justify-content: space-between; align-items: center; gap: 12px; flex-wrap: wrap;
    padding-bottom: 12px; border-bottom: 1px solid var(--border-default); margin-bottom: 14px;
  }
  .tabs { display: flex; gap: 8px; }
  .side { display: inline-grid; place-items: center; width: 22px; height: 20px; border-radius: 6px; }
  .side.client { color: #60a5fa; background: rgba(96, 165, 250, 0.12); }
  .side.server { color: #f59e0b; background: rgba(245, 158, 11, 0.12); }
  .side.both { color: #a78bfa; background: rgba(167, 139, 250, 0.14); }
  .tab {
    display: flex; align-items: center; gap: 8px; padding: 8px 14px; border: none; border-radius: var(--radius-sm);
    background: none; color: var(--text-dim); font-size: 13px; font-weight: 600; cursor: pointer;
    transition: background 150ms, color 150ms;
  }
  .tab:hover:not(.active) { color: var(--text); }
  .tab.active { background: var(--bg-elevated); color: var(--text); }
  .live-dot { width: 7px; height: 7px; border-radius: 50%; background: var(--success); box-shadow: 0 0 0 3px rgba(34, 197, 94, 0.2); }
  .n { font-family: var(--font-mono); font-size: 11px; background: rgba(255, 255, 255, 0.08); padding: 1px 7px; border-radius: 999px; }
  .bar-actions { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; }
  .search { position: relative; width: 190px; }
  .search svg { position: absolute; left: 11px; top: 50%; transform: translateY(-50%); color: var(--text-faint); }
  .search .input { height: 38px; padding-left: 32px; font-size: 13px; }
  .drop-overlay {
    position: fixed; inset: 0; z-index: 40; display: grid; place-items: center; pointer-events: none;
    background: rgba(7, 8, 11, 0.6); animation: page-in 0.18s var(--ease-out) backwards;
  }
  .drop-box {
    display: flex; flex-direction: column; align-items: center; gap: 10px; padding: 32px 48px;
    border: 2px dashed var(--brand); border-radius: var(--radius-lg); background: var(--bg-surface);
    color: var(--brand-light); font-size: 13px; font-weight: 600; box-shadow: var(--shadow-modal);
  }
  .tip { margin: 14px 0 0; text-align: center; font-size: 11.5px; color: var(--text-faint); }
  .empty-state { padding: 28px; }

  .list { display: flex; flex-direction: column; gap: 8px; }
  .list.busy { opacity: 0.7; pointer-events: none; }
  .row, .head-row {
    display: grid; grid-template-columns: minmax(0, 1fr) 118px 58px 30px; align-items: center; gap: 14px;
  }
  .list.mods .row, .list.mods .head-row { grid-template-columns: minmax(0, 1fr) 118px 48px 58px 30px; }
  .row {
    padding: 12px 16px; border-radius: var(--radius);
    background: var(--bg-surface); border: 1px solid var(--border-subtle);
    transition: background 150ms, opacity 250ms;
  }
  .row:hover { background: var(--bg-surface-hover); }
  .row.off { opacity: 0.55; }
  .main-wrap { display: flex; align-items: center; gap: 14px; min-width: 0; flex: 1; }
  .ico { width: 40px; height: 40px; border-radius: var(--radius-sm); flex-shrink: 0; background: var(--bg-elevated); object-fit: cover; }
  .ph { display: grid; place-items: center; font-weight: 700; font-size: 15px; color: var(--brand-hover); }
  .main { min-width: 0; }
  .title { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
  .tname { color: var(--text); font-weight: 600; font-size: 14px; }
  a.tname:hover { color: var(--brand-hover); text-decoration: none; }
  .dep { font-size: 11px; color: var(--text-faint); font-style: italic; }
  .sub { display: flex; gap: 6px; align-items: center; font-size: 12px; color: var(--text-dim); min-width: 0; margin-top: 1px; }
  .author { color: var(--text-dim); white-space: nowrap; }
  .author:hover { color: var(--brand-hover); }
  .dot { color: var(--text-faint); }
  .file { font-size: 11px; color: var(--text-faint); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .cell-action { display: flex; justify-content: flex-end; }
  .cell-env, .cell-active { display: flex; justify-content: center; }
  .head-row { padding: 0 16px 2px; font-size: 11px; font-weight: 700; color: var(--text-faint); text-transform: uppercase; letter-spacing: 0.05em; }
  .head-row .col-action { justify-self: end; }
  .head-row .col-env, .head-row .col-active { justify-self: center; }
  .sort.on { color: var(--text); }
  .sort .arrow:empty { display: none; }
  .sort { justify-self: start; display: inline-flex; gap: 6px; align-items: center; background: none; border: none; padding: 0; cursor: pointer; font: inherit; color: inherit; text-transform: inherit; letter-spacing: inherit; }
  .sort:hover { color: var(--text); }
  .sort .arrow { font-size: 8px; }
  .side.none { color: var(--text-faint); background: none; font-size: 12px; }
  .filter-wrap { position: relative; }
  .icon-tool { position: relative; display: grid; place-items: center; width: 38px; height: 38px; border-radius: var(--radius-sm); background: var(--bg-surface); border: 1px solid var(--border-default); color: var(--text-dim); cursor: pointer; }
  .icon-tool:hover, .icon-tool.open { color: var(--text); background: var(--bg-surface-hover); }
  .icon-tool.on { color: var(--brand-light, #a78bfa); border-color: rgba(124, 92, 255, 0.55); }
  .tool-dot { position: absolute; top: 6px; right: 6px; width: 6px; height: 6px; border-radius: 50%; background: var(--brand); }
  .fmenu { position: absolute; top: calc(100% + 6px); right: 0; z-index: 30; min-width: 230px; display: flex; flex-direction: column; padding: 5px; background: var(--bg-elevated); border: 1px solid var(--border-default); border-radius: var(--radius); box-shadow: var(--shadow-toast); }
  .fmenu button { display: grid; grid-template-columns: 22px 1fr auto 14px; align-items: center; gap: 8px; background: none; border: none; padding: 8px 10px; border-radius: var(--radius-sm); cursor: pointer; font-size: 13px; color: var(--text); text-align: left; }
  .fmenu button:hover { background: var(--bg-surface-hover); }
  .fmenu button.active { background: rgba(124, 92, 255, 0.14); }
  .fm-ico { display: grid; place-items: center; color: var(--text-dim); }
  .fm-ico.client { color: #60a5fa; } .fm-ico.server { color: #f59e0b; } .fm-ico.both { color: #a78bfa; } .fm-ico.update { color: var(--success); }
  .fm-n { font-size: 11px; color: var(--text-faint); }
  .mini-switch { position: relative; width: 18px; height: 10px; border-radius: 999px; background: rgba(255, 255, 255, 0.18); }
  .mini-switch::after { content: ''; position: absolute; top: 2px; left: 2px; width: 6px; height: 6px; border-radius: 50%; background: #fff; }
  .mini-switch.on { background: var(--brand); }
  .mini-switch.on::after { left: 10px; }
  .fm-check { color: var(--brand-light, #a78bfa); font-size: 12px; }
  .upd-all { position: relative; }
  .badge { position: absolute; top: -8px; right: -8px; min-width: 20px; height: 20px; padding: 0 6px; display: grid; place-items: center; border-radius: 999px; background: var(--brand); color: #fff; font-size: 11px; font-weight: 700; box-shadow: 0 0 0 2px var(--bg-app, #0c0e14); }

  .switch {
    width: 38px; height: 22px; border-radius: 999px; border: 1px solid var(--border-default);
    background: var(--bg-canvas); position: relative; cursor: pointer; flex-shrink: 0; padding: 0;
    transition: background 220ms, border-color 220ms;
  }
  .switch span {
    position: absolute; top: 2px; left: 2px; width: 16px; height: 16px; border-radius: 50%; background: var(--text-dim);
    transition: left 300ms var(--ease-spring), width 200ms var(--ease-out), background 200ms;
  }
  .switch:active span { width: 20px; }
  .switch.on { background: var(--brand); border-color: var(--brand); }
  .switch.on span { left: 18px; background: #fff; }
  .switch.on:active span { left: 14px; }
  .upd { animation: glow 2.4s ease-in-out infinite; }
  .icon-btn { background: none; border: none; color: var(--text-faint); cursor: pointer; padding: 6px; border-radius: var(--radius-sm); display: grid; }
  .icon-btn:hover { color: var(--danger-text); background: var(--danger-bg); }
</style>
