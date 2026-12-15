<script lang="ts">
  import { onDestroy, onMount } from 'svelte'
  import { t, type StringKey } from '../lib/i18n'
  import { bytes } from '../lib/format'
  import { refreshInstances, toast, ask } from '../lib/state.svelte'
  import { AddContentFiles, IdentifyContent, OpenURL, RemoveContent, SetContentEnabled, SyncInstance } from '../../wailsjs/go/main/App'
  import { OnFileDrop, OnFileDropOff } from '../../wailsjs/runtime/runtime'
  import type { content, instance } from '../../wailsjs/go/models'
  import SourceBadge from './SourceBadge.svelte'

  let {
    inst,
    updates = {},
    busy: jobBusy = false,
    onupdate,
  }: {
    inst: instance.Instance
    updates?: Record<string, content.Update>
    busy?: boolean
    onupdate?: (list: content.Update[]) => void
  } = $props()

  const updateFor = (c: instance.Content) => updates[c.type + '|' + c.fileName.toLowerCase()]
  const pending = $derived(Object.values(updates).filter((u) => u.allowed))

  const tabs = ['mod', 'resourcepack', 'shader'] as const
  let tab: (typeof tabs)[number] = $state('mod')
  let filter = $state('')
  let busy = $state(false)
  let dragging = $state(false)

  const all = $derived(inst.content ?? [])
  const count = (ty: string) => all.filter((c) => c.type === ty).length
  const manualCount = $derived(all.filter((c) => c.source === 'manual').length)
  const items = $derived(
    all
      .filter((c) => c.type === tab)
      .filter((c) => !filter || c.title.toLowerCase().includes(filter.toLowerCase()) || c.fileName.toLowerCase().includes(filter.toLowerCase()))
      .sort((a, b) => a.title.localeCompare(b.title)),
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

  onMount(() => {
    SyncInstance(inst.id).then(refreshInstances).catch(() => {})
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

<svelte:window ondragenter={() => (dragging = true)} ondragleave={(e) => { if (!e.relatedTarget) dragging = false }} />

<div class="bar">
  <div class="tabs">
    {#each tabs as ty}
      <button class="tab" class:active={tab === ty} onclick={() => (tab = ty)}>
        {t(`browse.type.${ty}` as StringKey)} <span class="n">{count(ty)}</span>
      </button>
    {/each}
  </div>
  <input class="input search" placeholder={t('content.filter')} bind:value={filter} />
  {#if pending.length > 1 && !jobBusy}
    <button class="btn small upd-all" onclick={() => onupdate?.(pending)}>↑ {t('updates.all', { n: pending.length })}</button>
  {/if}
  {#if manualCount > 0}
    <button class="btn small" onclick={identify} disabled={busy} title={t('content.identifyHint')}>{t('content.identify', { n: manualCount })}</button>
  {/if}
</div>

<div class="drop" class:dragging>{t('content.dropHint')}</div>

{#if items.length === 0}
  <p class="muted empty card">{t('instances.noContent')}</p>
{:else}
  <div class="list card" class:busy>
    {#each items as c (c.type + c.fileName)}
      <div class="row" class:off={!c.enabled}>
        <button class="switch" class:on={c.enabled} onclick={() => toggle(c)} aria-label={c.enabled ? t('content.disable') : t('content.enable')} title={c.enabled ? t('content.disable') : t('content.enable')}>
          <span></span>
        </button>
        {#if c.iconUrl}<img src={c.iconUrl} alt="" loading="lazy" />{:else}<div class="ph"></div>{/if}
        <div class="main">
          <div class="title">
            {#if c.pageUrl}<a href={c.pageUrl} onclick={(e) => open(c.pageUrl!, e)}>{c.title}</a>{:else}<span class="plain">{c.title}</span>{/if}
            {#if c.author}<span class="faint">{t('common.by')} {c.author}</span>{/if}
            {#if c.dependency}<span class="faint dep">{t('instances.dependency')}</span>{/if}
          </div>
          <div class="faint file">{c.fileName}{c.versionNumber ? ` · ${c.versionNumber}` : ''}{c.size ? ` · ${bytes(c.size)}` : ''}</div>
        </div>
        {#if updateFor(c) && !jobBusy}
          {@const u = updateFor(c)}
          {#if u.allowed}
            <button class="btn small upd" onclick={() => onupdate?.([u])} title={t('updates.versionHint', { from: u.fromVersion || '?', to: u.toVersion })}>↑ {t('updates.one')}</button>
          {:else}
            <a class="btn small upd" href={u.pageUrl} onclick={(e) => open(u.pageUrl, e)} title={t('updates.manualHint')}>{t('updates.getManual')}</a>
          {/if}
        {/if}
        <SourceBadge source={c.source} />
        <button class="icon-btn" onclick={() => remove(c)} title={t('content.remove')} aria-label={t('content.remove')}>
          <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13" /></svg>
        </button>
      </div>
    {/each}
  </div>
{/if}

<style>
  .bar { display: flex; gap: 10px; align-items: center; margin-bottom: 10px; flex-wrap: wrap; }
  .tabs { display: flex; border: 1px solid var(--line-strong); border-radius: var(--radius); overflow: hidden; }
  .tab {
    padding: 7px 12px; background: var(--bg-1); border: none; border-right: 1px solid var(--line);
    font-family: var(--font-label); font-size: 10px; letter-spacing: 0.12em; text-transform: uppercase;
    color: var(--text-dim); cursor: pointer;
  }
  .tab:last-child { border-right: none; }
  .tab.active { background: var(--violet); color: #fff; }
  .n { opacity: 0.7; margin-left: 4px; }
  .search { width: 180px; padding: 6px 10px; flex: 0 1 180px; }
  .drop {
    border: 1px dashed var(--line-strong); border-radius: var(--radius); padding: 8px; text-align: center;
    color: var(--text-faint); font-size: 12px; margin-bottom: 10px; transition: all 0.12s;
  }
  .drop.dragging { border-color: var(--violet-hi); background: var(--violet-soft); color: var(--text); padding: 22px; }
  .empty { padding: 24px; text-align: center; margin: 0; }
  .list { display: flex; flex-direction: column; }
  .list.busy { opacity: 0.7; pointer-events: none; }
  .row { display: flex; gap: 12px; align-items: center; padding: 8px 14px; border-bottom: 1px solid var(--line); }
  .row:last-child { border-bottom: none; }
  .row.off .main, .row.off img, .row.off .ph { opacity: 0.45; }
  img, .ph { width: 32px; height: 32px; border-radius: 4px; flex-shrink: 0; background: var(--bg-3); object-fit: cover; }
  .main { flex: 1; min-width: 0; }
  .title { display: flex; gap: 8px; align-items: baseline; font-size: 13.5px; }
  .title a, .plain { color: var(--text); font-weight: 600; }
  .title span { font-size: 12px; }
  .dep { font-style: italic; }
  .file { font-size: 12px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .switch {
    width: 32px; height: 18px; border-radius: 9px; border: 1px solid var(--line-strong);
    background: var(--bg-1); position: relative; cursor: pointer; flex-shrink: 0; padding: 0;
  }
  .switch span { position: absolute; top: 2px; left: 2px; width: 12px; height: 12px; border-radius: 2px; background: var(--text-faint); transition: left 0.12s; }
  .switch.on { background: var(--violet); border-color: var(--violet); }
  .switch.on span { left: 16px; background: #fff; }
  .upd { border-color: rgba(27, 217, 106, 0.55); color: #8ff0b8; background: rgba(27, 217, 106, 0.08); text-decoration: none; }
  .upd:hover:not(:disabled) { border-color: var(--modrinth) !important; background: rgba(27, 217, 106, 0.16) !important; text-decoration: none; }
  .upd-all { border-color: rgba(27, 217, 106, 0.55); color: #8ff0b8; }
  .icon-btn { background: none; border: none; color: var(--text-faint); cursor: pointer; padding: 4px; }
  .icon-btn:hover { color: var(--danger); }
</style>
