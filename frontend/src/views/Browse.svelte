<script lang="ts">
  import { onMount } from 'svelte'
  import { t, type StringKey } from '../lib/i18n'
  import { compact, loaderLabel } from '../lib/format'
  import { ui, refreshInstances, toast, openInstance } from '../lib/state.svelte'
  import Modal from '../components/Modal.svelte'
  import { appendPage } from '../lib/merge'
  import SourceBadge from '../components/SourceBadge.svelte'
  import ModPage from '../components/ModPage.svelte'
  import BlockedList from '../components/BlockedList.svelte'
  import { tick } from 'svelte'
  import { GetMinecraftVersions, InstallContent, InstallDatapack, InstallModpack, ListWorlds, OpenURL, Search } from '../../wailsjs/go/main/App'
  import type { content, main, projectpage, search, worlds } from '../../wailsjs/go/models'

  const types = ['mod', 'modpack', 'resourcepack', 'shader', 'datapack'] as const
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

  let installing: Record<string, boolean> = $state({})
  let manual: content.Manual[] = $state([])
  // Instance the blocked files go into (the target when they were reported).
  let manualFor = $state('')

  const target = $derived(ui.instances.find((i) => i.id === ui.selected))
  const isPack = $derived(projectType === 'modpack')
  const isDatapack = $derived(projectType === 'datapack')

  // Data packs go into one world of the target instance.
  let worldList: worlds.World[] = $state([])
  let world = $state('')
  const currentWorld = $derived(worldList.find((w) => w.folder === world))

  async function loadWorlds() {
    if (!target || !isDatapack) {
      worldList = []
      return
    }
    try {
      worldList = (await ListWorlds(target.id)) ?? []
    } catch {
      worldList = []
    }
    if (!worldList.some((w) => w.folder === world)) world = worldList[0]?.folder ?? ''
  }

  async function loadVersions() {
    try {
      versions = (await GetMinecraftVersions(showSnapshots)) ?? []
    } catch {
      versions = []
    }
  }

  /** Match filters to the target instance so only compatible results show. */
  function applyTarget() {
    if (target && !isPack) {
      gameVersion = target.gameVersion
      loader = target.loader === 'vanilla' ? '' : target.loader
      if (!versions.some((v) => v.id === gameVersion)) {
        versions = [{ id: gameVersion, type: 'release' } as main.GameVersion, ...versions]
      }
    }
  }

  async function run(reset = true) {
    const mine = ++seq
    loading = true
    if (reset) page = 0
    try {
      const resp = await Search({ text, projectType, gameVersion, loader, page } as search.Query)
      if (mine !== seq) return
      results = reset ? appendPage([], resp.results ?? []) : appendPage(results, resp.results ?? [])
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

  function installedFrom(r: search.Result): boolean {
    if (!target) return false
    if (isDatapack) {
      return (currentWorld?.datapacks ?? []).some(
        (d) =>
          (r.modrinth && d.source === 'modrinth' && d.projectId === r.modrinth.id) ||
          (r.curseforge && d.source === 'curseforge' && d.projectId === r.curseforge.id),
      )
    }
    return (target.content ?? []).some(
      (c) =>
        (r.modrinth && c.source === 'modrinth' && c.projectId === r.modrinth.id) ||
        (r.curseforge && c.source === 'curseforge' && c.projectId === r.curseforge.id),
    )
  }

  const backTo = $derived(ui.instances.find((i) => i.id === ui.returnTo))

  /**
   * Sources to try, best first. Both sites already filter files to the instance's exact
   * Minecraft version and loader, so the first one with a compatible file wins. Modrinth goes
   * first because it never blocks downloads; CurseForge is the fallback.
   */
  function order(r: search.Result): ('modrinth' | 'curseforge')[] {
    const out: ('modrinth' | 'curseforge')[] = []
    if (r.modrinth) out.push('modrinth')
    if (r.curseforge && !cfOff) out.push('curseforge')
    return out
  }

  /**
   * blockedOk: the install reports files the author keeps to CurseForge (Nexo then offers
   * to pick them up from Downloads), so blocked CurseForge projects go through it too.
   */
  async function bestSource<T>(r: search.Result, fn: (source: 'modrinth' | 'curseforge', id: string) => Promise<T>, blockedOk = false): Promise<T | undefined> {
    let lastErr: unknown = null
    for (const source of order(r)) {
      const ref = source === 'modrinth' ? r.modrinth! : r.curseforge!
      if (source === 'curseforge' && !ref.distributionAllowed && !blockedOk) {
        // Rule: the author only allows downloads from CurseForge itself.
        toast(t('browse.noDistribution'), 'info')
        OpenURL(ref.url)
        return undefined
      }
      try {
        return await fn(source, ref.id)
      } catch (e) {
        lastErr = e
      }
    }
    if (lastErr) throw lastErr
    return undefined
  }

  async function install(r: search.Result) {
    if (!target) {
      toast(t('browse.needTarget'), 'err')
      return
    }
    if (isDatapack) return installDatapack(r)
    installing[r.key] = true
    try {
      const res = await bestSource(
        r,
        (source, projectId) => InstallContent({ instanceId: target.id, source, projectId, versionId: '' } as main.InstallRequest),
        true,
      )
      await refreshInstances()
      if (!res) return
      if (res.installed.length > 0) toast(t('browse.installed', { n: res.installed.length }), 'ok')
      else if (res.skipped.length > 0) toast(t('browse.alreadyInstalled'), 'info')
      if (res.manual.length > 0) { manualFor = target?.id ?? ''; manual = res.manual }
    } catch (e) {
      toast(String(e), 'err')
    } finally {
      installing[r.key] = false
    }
  }

  async function installDatapack(r: search.Result) {
    if (!target || !currentWorld) {
      toast(t('browse.pickWorld'), 'err')
      return
    }
    const w = currentWorld
    installing[r.key] = true
    try {
      const d = await bestSource(r, (source, projectId) => InstallDatapack(target.id, w.folder, source, projectId))
      if (!d) return
      if (d.manual) { manualFor = ''; manual = [d.manual] }
      else toast(t('browse.datapackDone', { name: d.title, world: w.name }), 'ok')
      await loadWorlds()
    } catch (e) {
      toast(String(e), 'err')
    } finally {
      installing[r.key] = false
    }
  }

  async function installPack(r: search.Result) {
    installing[r.key] = true
    try {
      const inst = await bestSource(r, (source, projectId) =>
        InstallModpack({ source, projectId, versionId: '', title: r.title } as main.PackRequest),
      )
      if (!inst) return
      await refreshInstances()
      openInstance(inst.id)
    } catch (e) {
      toast(String(e), 'err')
    } finally {
      installing[r.key] = false
    }
  }


  // The project page opened from a result (null = the result list).
  let detail: search.Result | null = $state(null)
  let savedScroll = 0
  const scroller = () => document.querySelector('main.content') as HTMLElement | null

  function openDetail(r: search.Result, e: MouseEvent) {
    // Buttons and links inside the card keep doing their own thing.
    if ((e.target as HTMLElement).closest('button, a, select, input')) return
    savedScroll = scroller()?.scrollTop ?? 0
    detail = r
    scroller()?.scrollTo({ top: 0 })
  }

  async function closeDetail() {
    detail = null
    await tick()
    scroller()?.scrollTo({ top: savedScroll })
  }

  /** Install one exact version picked on the project page. */
  async function installVersion(r: search.Result, v: projectpage.Version) {
    if (!target && !isPack) {
      toast(t('browse.needTarget'), 'err')
      return
    }
    const projectId = v.source === 'modrinth' ? r.modrinth!.id : r.curseforge!.id
    installing[r.key] = true
    try {
      if (isPack) {
        const inst = await InstallModpack({ source: v.source, projectId, versionId: v.id, title: r.title } as main.PackRequest)
        await refreshInstances()
        openInstance(inst.id)
        return
      }
      const res = await InstallContent({ instanceId: target!.id, source: v.source, projectId, versionId: v.id } as main.InstallRequest)
      await refreshInstances()
      if (res.installed.length > 0) toast(t('browse.installed', { n: res.installed.length }), 'ok')
      else if (res.skipped.length > 0) toast(t('browse.alreadyInstalled'), 'info')
      if (res.manual.length > 0) { manualFor = target?.id ?? ''; manual = res.manual }
    } catch (e) {
      toast(String(e), 'err')
    } finally {
      installing[r.key] = false
    }
  }
  function onTargetChange() {
    applyTarget()
    loadWorlds()
    run()
  }

  onMount(async () => {
    if (ui.browseType) {
      projectType = ui.browseType
      ui.browseType = ''
    }
    if (ui.browseQuery) {
      text = ui.browseQuery
      ui.browseQuery = ''
    }
    if (ui.browseWorld) {
      world = ui.browseWorld
      ui.browseWorld = ''
    }
    await loadVersions()
    applyTarget()
    loadWorlds()
    run()
  })
</script>

<section class="page">
  {#if detail}
    {@const d = detail}
    <ModPage
      result={d}
      {target}
      {projectType}
      installing={!!installing[d.key]}
      installed={!isPack && installedFrom(d)}
      canInstall={isPack || (!!target && (!isDatapack || !!currentWorld))}
      oninstall={() => (isPack ? installPack(d) : install(d))}
      onversion={isDatapack ? null : (v) => installVersion(d, v)}
      onclose={closeDetail}
    />
  {:else}
  <div class="top">
    {#if backTo}
      <button class="back" onclick={() => openInstance(backTo.id)}>← {t('browse.backTo', { name: backTo.name })}</button>
    {:else}
      <div>
        <h1 class="heading">{t('browse.title')}</h1>
        <p class="subheading">{t('browse.subtitle')}</p>
      </div>
    {/if}
    <div class="seg">
      {#each types as ty}
        <button class="seg-item" class:active={projectType === ty} onclick={() => { projectType = ty; applyTarget(); loadWorlds(); run() }}>
          {t(`browse.type.${ty}` as StringKey)}
        </button>
      {/each}
    </div>
  </div>

  <div class="searchbox">
    <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 3a7 7 0 1 1 0 14a7 7 0 0 1 0-14zM15.5 15.5L21 21" /></svg>
    <input class="input" placeholder={t('browse.placeholder')} bind:value={text} oninput={onType} spellcheck="false" />
  </div>

  <div class="layout">
    <aside class="filters card">
      {#if !isPack}
        <div class="fgroup">
          <div class="label">{t('browse.target')}</div>
          <select class="input sel" bind:value={ui.selected} onchange={onTargetChange}>
            <option value="">{t('browse.noTarget')}</option>
            {#each ui.instances as i}
              <option value={i.id}>{i.name}</option>
            {/each}
          </select>
        </div>
        {#if isDatapack && target && worldList.length > 0}
          <div class="fgroup">
            <div class="label">{t('browse.world')}</div>
            <select class="input sel" bind:value={world}>
              {#each worldList as w (w.folder)}
                <option value={w.folder}>{w.name}</option>
              {/each}
            </select>
          </div>
        {/if}
      {/if}

      <div class="fgroup">
        <div class="label">{t('browse.version')}</div>
        <select class="input sel mono" bind:value={gameVersion} onchange={() => run()}>
          <option value="">{t('browse.anyVersion')}</option>
          {#each versions as v}
            <option value={v.id}>{v.id}{v.type !== 'release' ? ` (${v.type})` : ''}</option>
          {/each}
        </select>
        <label class="check">
          <input type="checkbox" bind:checked={showSnapshots} onchange={loadVersions} />
          <span class="box"></span>
          <span>{t('browse.snapshots')}</span>
        </label>
      </div>

      {#if projectType !== 'resourcepack' && projectType !== 'shader' && projectType !== 'datapack'}
        <div class="fgroup">
          <div class="label">{t('browse.loader')}</div>
          {#each ['', ...loaders] as l}
            <label class="check">
              <input type="radio" name="loader" value={l} bind:group={loader} onchange={() => run()} />
              <span class="box"></span>
              <span>{l ? loaderLabel(l) : t('browse.anyLoader')}</span>
            </label>
          {/each}
        </div>
      {/if}

      {#if target && !isPack && gameVersion === target.gameVersion}
        <p class="lock">{t('browse.lockedHint', { version: target.gameVersion, loader: projectType === 'mod' ? loaderLabel(target.loader) : '' })}</p>
      {/if}
    </aside>

    <div class="results">
      {#if cfOff}<div class="notice">{t('browse.cfOff')}</div>{/if}
      {#if isPack}<div class="notice">{t('browse.packHint')}</div>{/if}
      {#if isDatapack && !target}<div class="notice">{t('browse.pickWorld')}</div>{/if}
      {#if isDatapack && target && worldList.length === 0}<div class="notice">{t('browse.noWorlds')}</div>{/if}
      {#if mrError}<div class="notice err">{t('browse.mrError', { msg: mrError })}</div>{/if}
      {#if cfError}<div class="notice err">{t('browse.cfError', { msg: cfError })}</div>{/if}

      {#each results as r, idx (r.key)}
        <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions, a11y_no_noninteractive_element_interactions -->
        <article class="item card rise" style="--i:{idx % 20}" onclick={(e) => openDetail(r, e)}>
          {#if r.iconUrl}
            <img class="icon" src={r.iconUrl} alt="" loading="lazy" />
          {:else}
            <div class="icon blank">{r.title.slice(0, 2)}</div>
          {/if}
          <div class="body">
            <div class="title-row">
              <span class="title">{r.title}</span>
              <a class="by" href={r.modrinth?.url ?? r.curseforge?.url ?? ''} onclick={(e) => open(r.modrinth?.url ?? r.curseforge?.url ?? '', e)}>{t('common.by')} {r.author} ↗</a>
            </div>
            <p class="summary">{r.summary}</p>
            <div class="meta">
              <span class="dl">
                <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M12 4v12M7 11l5 5 5-5M5 20h14" /></svg>
                {t('browse.downloads', { n: compact(r.downloads) })}
              </span>
              <SourceBadge source={r.source} size={12} labeled mrUrl={r.modrinth?.url ?? ''} cfUrl={r.curseforge?.url ?? ''} />
              {#if r.curseforge && !r.modrinth && !r.curseforge.distributionAllowed}
                <span class="warn" title={t('browse.noDistribution')}>⚠ {t('browse.noDistribution')}</span>
              {/if}
            </div>
          </div>
          <div class="install">
            {#if isPack}
              {#if installing[r.key]}
                <span class="faint">{t('pack.installing')}</span>
              {:else}
                <button class="btn primary" onclick={() => installPack(r)}>{t('browse.installPack')}</button>
              {/if}
            {:else if installing[r.key]}
              <span class="faint">{t('browse.installing')}</span>
            {:else if installedFrom(r)}
              <span class="tag ok">✓ {t('browse.alreadyInstalled')}</span>
            {:else}
              <button class="btn primary" onclick={() => install(r)} disabled={!target || (isDatapack && !currentWorld)} title={target ? '' : t('browse.needTarget')}>{t('browse.install')}</button>
            {/if}
          </div>
        </article>
      {/each}

      {#if !loading && results.length === 0}
        <div class="card empty-state">
          <div class="ring">
            <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2"><path d="M10 3a7 7 0 1 1 0 14a7 7 0 0 1 0-14zM15.5 15.5L21 21" /></svg>
          </div>
          <p>{t('browse.noResults')}</p>
          {#if gameVersion || loader}
            <button class="btn" onclick={() => { gameVersion = ''; loader = ''; run() }}>{t('browse.clearFilters')}</button>
          {/if}
        </div>
      {/if}
      {#if loading}
        <p class="muted center">{t('common.loading')}</p>
      {:else if hasMore}
        <button class="btn more" onclick={more}>{t('browse.loadMore')}</button>
      {/if}
    </div>
  </div>
  {/if}
</section>

{#if manual.length > 0}
  <Modal title={t('browse.manualTitle')} onclose={() => (manual = [])}>
    <BlockedList items={manual} instanceId={manualFor} />
  </Modal>
{/if}

<style>
  .page { padding: 28px 32px; display: flex; flex-direction: column; gap: 20px; }
  .top { display: flex; justify-content: space-between; align-items: center; gap: 16px; flex-wrap: wrap; }
  .back { background: none; border: none; color: var(--brand-hover); cursor: pointer; padding: 0; font-size: 13px; font-weight: 600; }
  .back:hover { text-decoration: underline; }
  .searchbox { position: relative; }
  .searchbox svg { position: absolute; left: 14px; top: 50%; transform: translateY(-50%); color: var(--text-faint); }
  .searchbox .input { height: 44px; padding-left: 40px; font-size: 15px; background: var(--bg-surface); border-radius: var(--radius); }

  .layout { display: grid; grid-template-columns: 220px 1fr; gap: 24px; align-items: start; }
  .filters { padding: 16px; display: flex; flex-direction: column; gap: 18px; position: sticky; top: 0; }
  .fgroup { display: flex; flex-direction: column; gap: 6px; }
  .fgroup .label { margin-bottom: 4px; }
  .sel { height: 36px; font-size: 13px; }
  .check { display: flex; align-items: center; gap: 8px; font-size: 13px; color: var(--text-dim); padding: 3px 0; cursor: pointer; }
  .check:hover { color: var(--text); }
  .check input { position: absolute; opacity: 0; pointer-events: none; }
  .box {
    width: 16px; height: 16px; border-radius: 4px; border: 1px solid var(--border-default); flex-shrink: 0;
    display: grid; place-items: center; transition: background 150ms, border-color 150ms;
  }
  .check input[type='radio'] + .box { border-radius: 50%; }
  .check input:checked + .box { background: var(--brand); border-color: var(--brand); }
  .check input[type='checkbox']:checked + .box::after { content: '✓'; color: #fff; font-size: 11px; line-height: 1; }
  .check input[type='radio']:checked + .box::after { content: ''; width: 6px; height: 6px; border-radius: 50%; background: #fff; }
  .check input:checked ~ span:last-child { color: var(--text); }
  .check input:focus-visible + .box { box-shadow: 0 0 0 3px var(--brand-subtle); }
  .lock { margin: 0; font-size: 12px; color: var(--brand-light); line-height: 1.45; }

  .results { display: flex; flex-direction: column; gap: 12px; min-width: 0; }
  .notice { padding: 10px 14px; border: 1px solid var(--border-subtle); border-radius: var(--radius); font-size: 13px; color: var(--text-dim); background: var(--bg-surface); }
  .notice.err { border-color: rgba(239, 68, 68, 0.35); color: var(--danger-text); }

  .item { display: flex; gap: 16px; padding: 16px; align-items: center; }
  .item { cursor: pointer; }
  .item:hover { background: var(--bg-surface-hover); border-color: var(--border-default); }
  .icon { width: 52px; height: 52px; border-radius: var(--radius); object-fit: cover; flex-shrink: 0; background: var(--bg-elevated); align-self: flex-start; transition: transform 0.35s var(--ease-spring); }
  .item:hover .icon { transform: scale(1.06) rotate(-2deg); }
  .icon.blank { display: grid; place-items: center; font-weight: 700; color: var(--brand-hover); text-transform: capitalize; }
  .body { min-width: 0; flex: 1; }
  .title-row { display: flex; align-items: baseline; gap: 8px; flex-wrap: wrap; }
  .title { font-weight: 700; font-size: 15px; }
  .by { font-size: 12px; color: var(--text-dim); }
  .by:hover { color: var(--brand-hover); }
  .summary {
    margin: 4px 0 8px; font-size: 13px; color: var(--text-dim);
    display: -webkit-box; -webkit-line-clamp: 2; line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden;
  }
  .meta { display: flex; gap: 12px; font-size: 12px; align-items: center; flex-wrap: wrap; color: var(--text-faint); }
  .dl { display: inline-flex; align-items: center; gap: 4px; }
  .warn { color: var(--warning); }
  .install { flex-shrink: 0; }
  .center { text-align: center; }
  .more { align-self: center; margin: 6px 0 16px; }
</style>
