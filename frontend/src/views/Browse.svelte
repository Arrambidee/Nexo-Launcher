<script lang="ts">
  import { onMount } from 'svelte'
  import { t, type StringKey } from '../lib/i18n'
  import { compact, loaderLabel } from '../lib/format'
  import { GetMinecraftVersions, OpenURL, Search } from '../../wailsjs/go/main/App'
  import type { main, search } from '../../wailsjs/go/models'

  const types = ['mod', 'modpack', 'resourcepack', 'shader'] as const
  const loaders = ['fabric', 'forge', 'neoforge', 'quilt']

  let text = $state('')
  let projectType: string = $state('mod')
  let gameVersion = $state('')
  let loader = $state('')
  let showSnapshots = $state(false)
  let versions: main.GameVersion[] = $state([])

  let results: search.Result[] = $state([])
  let page = $state(0)
  let hasMore = $state(false)
  let loading = $state(false)
  let mrError = $state('')
  let cfError = $state('')
  let cfOff = $state(false)
  let seq = 0

  async function loadVersions() {
    try {
      versions = await GetMinecraftVersions(showSnapshots)
    } catch {
      versions = []
    }
  }

  async function run(reset = true) {
    const mine = ++seq
    loading = true
    if (reset) page = 0
    try {
      const resp = await Search({ text, projectType, gameVersion, loader, page } as search.Query)
      if (mine !== seq) return
      results = reset ? resp.results ?? [] : [...results, ...(resp.results ?? [])]
      hasMore = resp.hasMore
      mrError = resp.modrinthError ?? ''
      cfError = resp.curseforgeError ?? ''
      cfOff = resp.curseforgeOff
    } finally {
      if (mine === seq) loading = false
    }
  }

  let timer: ReturnType<typeof setTimeout>
  function onType() {
    clearTimeout(timer)
    timer = setTimeout(() => run(), 350)
  }

  function more() {
    page += 1
    run(false)
  }

  function open(url: string, e: Event) {
    e.preventDefault()
    OpenURL(url)
  }

  onMount(() => {
    loadVersions()
    run()
  })
</script>

<section class="page">
  <header>
    <h1 class="heading">{t('browse.title')}</h1>
  </header>

  <div class="controls">
    <div class="searchbox">
      <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 3a7 7 0 1 1 0 14a7 7 0 0 1 0-14zM15.5 15.5L21 21" /></svg>
      <input class="input" placeholder={t('browse.placeholder')} bind:value={text} oninput={onType} spellcheck="false" />
    </div>

    <div class="row">
      <div class="tabs">
        {#each types as ty}
          <button class="tab" class:active={projectType === ty} onclick={() => { projectType = ty; run() }}>
            {t(`browse.type.${ty}` as StringKey)}
          </button>
        {/each}
      </div>

      <select class="input sel" bind:value={gameVersion} onchange={() => run()}>
        <option value="">{t('browse.anyVersion')}</option>
        {#each versions as v}
          <option value={v.id}>{v.id}{v.type !== 'release' ? ` (${v.type})` : ''}</option>
        {/each}
      </select>

      <select class="input sel" bind:value={loader} onchange={() => run()} disabled={projectType === 'resourcepack' || projectType === 'shader'}>
        <option value="">{t('browse.anyLoader')}</option>
        {#each loaders as l}<option value={l}>{loaderLabel(l)}</option>{/each}
      </select>

      <label class="check">
        <input type="checkbox" bind:checked={showSnapshots} onchange={loadVersions} />
        <span>{t('browse.snapshots')}</span>
      </label>
    </div>
  </div>

  {#if cfOff}<div class="notice">{t('browse.cfOff')}</div>{/if}
  {#if mrError}<div class="notice err">{t('browse.mrError', { msg: mrError })}</div>{/if}
  {#if cfError}<div class="notice err">{t('browse.cfError', { msg: cfError })}</div>{/if}

  <div class="list">
    {#each results as r (r.key)}
      <article class="item card">
        {#if r.iconUrl}
          <img class="icon" src={r.iconUrl} alt="" loading="lazy" />
        {:else}
          <div class="icon blank"></div>
        {/if}
        <div class="body">
          <div class="title-row">
            <span class="title">{r.title}</span>
            <span class="faint by">{t('common.by')} {r.author}</span>
            <span class="tag {r.source}">{t(`browse.tag.${r.source}` as StringKey)}</span>
          </div>
          <p class="summary muted">{r.summary}</p>
          <div class="meta">
            <span class="faint">{t('browse.downloads', { n: compact(r.downloads) })}</span>
            {#if r.modrinth}
              <a href={r.modrinth.url} onclick={(e) => open(r.modrinth!.url, e)} class="src mr">Modrinth ↗</a>
            {/if}
            {#if r.curseforge}
              <a href={r.curseforge.url} onclick={(e) => open(r.curseforge!.url, e)} class="src cf">CurseForge ↗</a>
              {#if !r.curseforge.distributionAllowed}
                <span class="warn" title={t('browse.noDistribution')}>⚠ {t('browse.noDistribution')}</span>
              {/if}
            {/if}
          </div>
        </div>
      </article>
    {/each}

    {#if !loading && results.length === 0}
      <p class="muted empty">{t('browse.noResults')}</p>
    {/if}
    {#if loading}
      <p class="muted empty">{t('common.loading')}</p>
    {:else if hasMore}
      <button class="btn more" onclick={more}>{t('browse.loadMore')}</button>
    {/if}
  </div>
</section>

<style>
  .page { padding: 28px 32px; }
  header { margin-bottom: 18px; }
  .controls { display: flex; flex-direction: column; gap: 12px; margin-bottom: 16px; }
  .searchbox { position: relative; }
  .searchbox svg { position: absolute; left: 12px; top: 50%; transform: translateY(-50%); color: var(--text-faint); }
  .searchbox .input { padding: 11px 12px 11px 36px; font-size: 15px; }
  .row { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; }
  .tabs { display: flex; border: 1px solid var(--line-strong); border-radius: var(--radius); overflow: hidden; }
  .tab {
    padding: 8px 14px; background: var(--bg-1); border: none; border-right: 1px solid var(--line);
    font-family: var(--font-label); font-size: 10px; letter-spacing: 0.12em; text-transform: uppercase;
    color: var(--text-dim); cursor: pointer;
  }
  .tab:last-child { border-right: none; }
  .tab.active { background: var(--violet); color: #fff; }
  .tab:hover:not(.active) { color: var(--text); background: var(--bg-2); }
  .sel { width: auto; min-width: 140px; padding: 7px 10px; }
  .check { display: flex; gap: 6px; align-items: center; color: var(--text-dim); font-size: 13px; cursor: pointer; }

  .notice { padding: 9px 12px; border: 1px solid var(--line-strong); border-radius: var(--radius); margin-bottom: 10px; font-size: 13px; color: var(--text-dim); background: var(--bg-1); }
  .notice.err { border-color: rgba(255, 85, 119, 0.4); color: #ffb3c2; }

  .list { display: flex; flex-direction: column; gap: 8px; }
  .item { display: flex; gap: 14px; padding: 12px 14px; }
  .icon { width: 56px; height: 56px; border-radius: 6px; object-fit: cover; flex-shrink: 0; background: var(--bg-3); image-rendering: auto; }
  .icon.blank { background: repeating-linear-gradient(45deg, var(--bg-3) 0 6px, var(--bg-2) 6px 12px); }
  .body { min-width: 0; flex: 1; }
  .title-row { display: flex; align-items: baseline; gap: 8px; flex-wrap: wrap; }
  .title { font-weight: 600; font-size: 15px; }
  .by { font-size: 12.5px; }
  .summary { margin: 3px 0 6px; font-size: 13px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .meta { display: flex; gap: 14px; font-size: 12px; align-items: center; flex-wrap: wrap; }
  .src.mr { color: var(--modrinth); }
  .src.cf { color: var(--curseforge); }
  .warn { color: #ffcf66; }
  .empty { text-align: center; padding: 24px; }
  .more { align-self: center; margin: 10px 0 20px; }
</style>
