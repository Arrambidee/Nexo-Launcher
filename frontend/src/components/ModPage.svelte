<script lang="ts">
  import { onMount } from 'svelte'
  import { marked } from 'marked'
  import DOMPurify from 'dompurify'
  import { t, getLanguage, type StringKey } from '../lib/i18n'
  import { ago, compact, loaderLabel } from '../lib/format'
  import SourceBadge from './SourceBadge.svelte'
  import { GetProjectPage, OpenURL } from '../../wailsjs/go/main/App'
  import type { instance, projectpage, search } from '../../wailsjs/go/models'

  /**
   * The in-app page of one project (like CurseForge's app): description, gallery,
   * versions and details. The author and the original pages are always credited.
   */
  let {
    result,
    target,
    projectType,
    installing,
    installed,
    canInstall,
    oninstall,
    onversion,
    onclose,
  }: {
    result: search.Result
    target: instance.Instance | undefined
    projectType: string
    installing: boolean
    installed: boolean
    canInstall: boolean
    oninstall: () => void
    onversion: ((v: projectpage.Version) => void) | null
    onclose: () => void
  } = $props()

  let page = $state<projectpage.Page | null>(null)
  let error = $state('')
  let tab: 'description' | 'gallery' | 'versions' = $state('description')
  let onlyCompatible = $state(true)
  let source: 'all' | 'modrinth' | 'curseforge' = $state('all')
  let shown = $state<number | null>(null) // open gallery picture

  const mainUrl = $derived(result.modrinth?.url ?? result.curseforge?.url ?? '')

  // Authors write the description; clean it so nothing in it can run inside Nexo.
  const body = $derived.by(() => {
    if (!page) return ''
    const raw = page.markdown ? (marked.parse(page.markdown, { async: false, gfm: true }) as string) : page.html
    return DOMPurify.sanitize(raw, {
      FORBID_TAGS: ['style', 'form', 'input', 'button', 'textarea', 'select', 'iframe', 'object', 'embed'],
      FORBID_ATTR: ['style'],
    })
  })

  function compatible(v: projectpage.Version): boolean {
    if (!target) return true
    if (!(v.gameVersions ?? []).includes(target.gameVersion)) return false
    if (projectType !== 'mod' || target.loader === 'vanilla' || (v.loaders ?? []).length === 0) return true
    return (v.loaders ?? []).includes(target.loader)
  }

  const hasBoth = $derived(!!page && (page.versions ?? []).some((v) => v.source === 'modrinth') && (page.versions ?? []).some((v) => v.source === 'curseforge'))
  const versions = $derived(
    (page?.versions ?? []).filter((v) => (source === 'all' || v.source === source) && (!onlyCompatible || compatible(v))),
  )

  function gameRange(v: projectpage.Version): string {
    const g = v.gameVersions ?? []
    if (g.length <= 3) return g.join(', ')
    return `${g.slice(0, 3).join(', ')} +${g.length - 3}`
  }

  function open(url: string, e?: Event) {
    e?.preventDefault()
    if (/^https?:\/\//i.test(url)) OpenURL(url)
  }

  /** Links inside the description open in the browser, never inside Nexo. */
  function bodyClick(e: MouseEvent) {
    const a = (e.target as HTMLElement).closest('a')
    if (!a) return
    e.preventDefault()
    open(a.getAttribute('href') ?? '')
  }

  function sideLabel(s: string): string {
    return s ? t(`page.side.${s}` as StringKey) : ''
  }

  function key(e: KeyboardEvent) {
    if (shown === null || !page) return
    const n = (page.gallery ?? []).length
    if (e.key === 'Escape') shown = null
    else if (e.key === 'ArrowRight') shown = (shown + 1) % n
    else if (e.key === 'ArrowLeft') shown = (shown - 1 + n) % n
  }

  onMount(async () => {
    try {
      page = await GetProjectPage(result.modrinth?.id ?? '', result.curseforge?.id ?? '')
      if (!target) onlyCompatible = false
    } catch (e) {
      error = String(e)
    }
  })
</script>

<svelte:window onkeydown={key} />

<div class="mp">
  <button class="back" onclick={onclose}>← {t('page.back')}</button>

  <header class="card head">
    {#if result.iconUrl}
      <img class="icon" src={result.iconUrl} alt="" />
    {:else}
      <div class="icon blank">{result.title.slice(0, 2)}</div>
    {/if}
    <div class="info">
      <h1>{result.title}</h1>
      <a class="by" href={mainUrl} onclick={(e) => open(mainUrl, e)}>{t('common.by')} {result.author} ↗</a>
      <p class="summary">{result.summary}</p>
      <div class="stats">
        <span class="mono">⬇ {compact(result.downloads)}</span>
        {#if page?.followers}<span class="mono">♥ {compact(page.followers)}</span>{/if}
        {#if page?.updated && !String(page.updated).startsWith('0001')}
          <span>{t('page.updated')} {ago(new Date(page.updated).getTime(), getLanguage())}</span>
        {/if}
        <SourceBadge source={result.source} size={12} labeled mrUrl={result.modrinth?.url ?? ''} cfUrl={result.curseforge?.url ?? ''} />
      </div>
    </div>
    <div class="cta">
      {#if installing}
        <span class="faint">{t('browse.installing')}</span>
      {:else if installed}
        <span class="tag ok">✓ {t('browse.alreadyInstalled')}</span>
      {:else}
        <button class="btn primary big" onclick={oninstall} disabled={!canInstall} title={canInstall ? '' : t('browse.needTarget')}>
          {projectType === 'modpack' ? t('browse.installPack') : t('browse.install')}
        </button>
      {/if}
      {#if target && projectType !== 'modpack'}
        <span class="for">{t('page.into', { name: target.name })}</span>
      {/if}
    </div>
  </header>

  <div class="tabs">
    <button class="tab" class:active={tab === 'description'} onclick={() => (tab = 'description')}>{t('page.description')}</button>
    {#if (page?.gallery ?? []).length > 0}
      <button class="tab" class:active={tab === 'gallery'} onclick={() => (tab = 'gallery')}>
        {t('page.gallery')} <span class="n">{page!.gallery.length}</span>
      </button>
    {/if}
    <button class="tab" class:active={tab === 'versions'} onclick={() => (tab = 'versions')}>
      {t('page.versions')}{#if page}<span class="n">{(page.versions ?? []).length}</span>{/if}
    </button>
  </div>

  <div class="layout">
    <div class="main">
      {#if error}
        <div class="card notice err">{t('page.error', { msg: error })}</div>
      {:else if !page}
        <p class="muted">{t('common.loading')}</p>
      {:else if tab === 'description'}
        {#if body}
          <!-- Cleaned with DOMPurify above. -->
          <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions, a11y_no_noninteractive_element_interactions -->
          <article class="card md" onclick={bodyClick}>{@html body}</article>
          <p class="credit">
            {t('page.descFrom', { site: page.bodySource === 'modrinth' ? 'Modrinth' : 'CurseForge' })}
            <a href={page.bodySource === 'modrinth' ? page.modrinthUrl : page.curseforgeUrl} onclick={(e) => open(page!.bodySource === 'modrinth' ? page!.modrinthUrl : page!.curseforgeUrl, e)}>↗</a>
          </p>
        {:else}
          <div class="card notice">{t('page.noDescription')}</div>
        {/if}
      {:else if tab === 'gallery'}
        <div class="gallery">
          {#each page.gallery ?? [] as g, i (g.url + i)}
            <button class="shot" onclick={() => (shown = i)}>
              <img src={g.thumb || g.url} alt={g.title} loading="lazy" />
              {#if g.title}<span>{g.title}</span>{/if}
            </button>
          {/each}
        </div>
      {:else}
        <div class="vbar">
          {#if target}
            <label class="check">
              <input type="checkbox" bind:checked={onlyCompatible} />
              <span class="box"></span>
              <span>{t('page.onlyCompatible', { version: target.gameVersion, loader: projectType === 'mod' ? loaderLabel(target.loader) : '' })}</span>
            </label>
          {/if}
          {#if hasBoth}
            <div class="seg small">
              {#each ['all', 'modrinth', 'curseforge'] as const as s}
                <button class="seg-item" class:active={source === s} onclick={() => (source = s)}>
                  {s === 'all' ? t('page.allSources') : s === 'modrinth' ? 'Modrinth' : 'CurseForge'}
                </button>
              {/each}
            </div>
          {/if}
        </div>
        <div class="card vlist">
          {#each versions as v (v.source + v.id)}
            <div class="vrow">
              <span class="vt {v.type}" title={t(`page.type.${v.type}` as StringKey)}>{v.type.slice(0, 1).toUpperCase()}</span>
              <div class="vname">
                <span class="nm">{v.name || v.number}</span>
                <span class="sub mono">{gameRange(v)}{#if (v.loaders ?? []).length} · {(v.loaders ?? []).map(loaderLabel).join(', ')}{/if}</span>
              </div>
              <span class="date">{ago(new Date(v.date).getTime(), getLanguage())}</span>
              <SourceBadge source={v.source} size={14} />
              {#if onversion && (v.allowed || projectType !== 'modpack')}
                <button class="btn small" onclick={() => onversion!(v)} disabled={!target || installing || !compatible(v)} title={!compatible(v) ? t('page.notCompatible') : ''}>
                  {t('browse.install')}
                </button>
              {:else if !v.allowed}
                <button class="btn small ghost" onclick={() => open(v.source === 'modrinth' ? page!.modrinthUrl : page!.curseforgeUrl)} title={t('browse.noDistribution')}>
                  {t('page.openSite')} ↗
                </button>
              {/if}
            </div>
          {:else}
            <p class="muted pad">{t('page.noVersions')}</p>
          {/each}
        </div>
      {/if}
    </div>

    <aside class="side">
      {#if page}
        <div class="card box-side">
          <h4 class="label">{t('page.details')}</h4>
          <dl>
            <dt>{t('page.author')}</dt>
            <dd><a href={mainUrl} onclick={(e) => open(mainUrl, e)}>{result.author}</a></dd>
            {#if page.license}<dt>{t('page.license')}</dt><dd>{page.license}</dd>{/if}
            {#if page.clientSide}<dt>{t('page.client')}</dt><dd>{sideLabel(page.clientSide)}</dd>{/if}
            {#if page.serverSide}<dt>{t('page.server')}</dt><dd>{sideLabel(page.serverSide)}</dd>{/if}
          </dl>
        </div>
        {#if (page.categories ?? []).length > 0}
          <div class="card box-side">
            <h4 class="label">{t('page.categories')}</h4>
            <div class="cats">
              {#each page.categories as c}<span class="tag">{c.replace(/-/g, ' ')}</span>{/each}
            </div>
          </div>
        {/if}
        <div class="card box-side">
          <h4 class="label">{t('page.links')}</h4>
          <div class="links">
            {#if page.modrinthUrl}<a href={page.modrinthUrl} onclick={(e) => open(page!.modrinthUrl, e)}>{t('page.openOn', { site: 'Modrinth' })} ↗</a>{/if}
            {#if page.curseforgeUrl}<a href={page.curseforgeUrl} onclick={(e) => open(page!.curseforgeUrl, e)}>{t('page.openOn', { site: 'CurseForge' })} ↗</a>{/if}
            {#each page.links ?? [] as l (l.url)}
              <a href={l.url} onclick={(e) => open(l.url, e)}>{t(`page.link.${l.kind}` as StringKey)} ↗</a>
            {/each}
          </div>
        </div>
      {/if}
    </aside>
  </div>
</div>

{#if shown !== null && page}
  {@const g = page.gallery[shown]}
  <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions, a11y_no_noninteractive_element_interactions -->
  <div class="lightbox" onclick={() => (shown = null)}>
    <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions, a11y_no_noninteractive_element_interactions -->
    <figure onclick={(e) => e.stopPropagation()}>
      <img src={g.url} alt={g.title} />
      {#if g.title || g.description}<figcaption><strong>{g.title}</strong> {g.description}</figcaption>{/if}
    </figure>
    {#if page.gallery.length > 1}
      <button class="nav prev" aria-label="previous" onclick={(e) => { e.stopPropagation(); shown = (shown! - 1 + page!.gallery.length) % page!.gallery.length }}>‹</button>
      <button class="nav next" aria-label="next" onclick={(e) => { e.stopPropagation(); shown = (shown! + 1) % page!.gallery.length }}>›</button>
    {/if}
  </div>
{/if}

<style>
  .mp { display: flex; flex-direction: column; gap: 16px; }
  .back { align-self: flex-start; background: none; border: none; color: var(--brand-hover); cursor: pointer; padding: 0; font-size: 13px; font-weight: 600; }
  .back:hover { text-decoration: underline; }

  .head { display: flex; gap: 20px; padding: 20px; align-items: flex-start; }
  .icon { width: 96px; height: 96px; border-radius: 14px; object-fit: cover; background: var(--bg-elevated); flex-shrink: 0; }
  .icon.blank { display: grid; place-items: center; font-size: 28px; font-weight: 700; color: var(--brand-hover); text-transform: capitalize; }
  .info { flex: 1; min-width: 0; }
  h1 { margin: 0; font-size: 24px; font-weight: 800; letter-spacing: -0.01em; }
  .by { font-size: 13px; color: var(--text-dim); }
  .by:hover { color: var(--brand-hover); }
  .summary { margin: 8px 0 10px; color: var(--text-dim); font-size: 14px; line-height: 1.5; }
  .stats { display: flex; gap: 14px; align-items: center; flex-wrap: wrap; font-size: 12px; color: var(--text-faint); }
  .cta { display: flex; flex-direction: column; align-items: flex-end; gap: 6px; flex-shrink: 0; }
  .big { height: 40px; padding: 0 22px; font-size: 14px; }
  .for { font-size: 11px; color: var(--text-faint); max-width: 180px; text-align: right; }

  .tabs { display: flex; gap: 4px; border-bottom: 1px solid var(--border-subtle); }
  .tab { background: none; border: none; color: var(--text-dim); font: inherit; font-size: 13px; font-weight: 600; padding: 10px 14px; cursor: pointer; border-bottom: 2px solid transparent; margin-bottom: -1px; display: inline-flex; gap: 6px; align-items: center; }
  .tab:hover { color: var(--text); }
  .tab.active { color: var(--text); border-bottom-color: var(--brand); }
  .n { font-family: var(--font-mono, monospace); font-size: 10px; background: var(--bg-elevated); color: var(--text-dim); padding: 1px 6px; border-radius: 999px; }

  .layout { display: grid; grid-template-columns: minmax(0, 1fr) 240px; gap: 20px; align-items: start; }
  .notice { padding: 12px 14px; font-size: 13px; color: var(--text-dim); }
  .notice.err { color: var(--danger-text); border-color: rgba(239, 68, 68, 0.35); }

  .md { padding: 22px 26px; font-size: 14px; line-height: 1.65; color: var(--text); overflow-wrap: anywhere; overflow-x: auto; }
  .md :global(img) { max-width: 100%; height: auto; border-radius: 6px; }
  .md :global(h1), .md :global(h2), .md :global(h3) { margin: 1.2em 0 0.5em; line-height: 1.3; }
  .md :global(h1) { font-size: 22px; }
  .md :global(h2) { font-size: 18px; }
  .md :global(h3) { font-size: 15px; }
  .md :global(a) { color: var(--brand-hover); }
  .md :global(code) { font-family: var(--font-mono, monospace); font-size: 12px; background: var(--bg-elevated); padding: 1px 5px; border-radius: 4px; }
  .md :global(pre) { background: var(--bg-canvas); padding: 12px; border-radius: 8px; overflow-x: auto; }
  .md :global(pre code) { background: none; padding: 0; }
  .md :global(blockquote) { margin: 0.8em 0; padding: 4px 14px; border-left: 3px solid var(--brand); color: var(--text-dim); }
  .md :global(table) { border-collapse: collapse; margin: 0.8em 0; }
  .md :global(th), .md :global(td) { border: 1px solid var(--border-subtle); padding: 6px 10px; }
  .md :global(hr) { border: none; border-top: 1px solid var(--border-subtle); margin: 1.4em 0; }
  .md :global(> :first-child) { margin-top: 0; }
  .credit { margin: 6px 2px 0; font-size: 11px; color: var(--text-faint); }
  .credit a { color: var(--text-dim); }

  .gallery { display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 12px; }
  .shot { padding: 0; border: 1px solid var(--border-subtle); border-radius: var(--radius); overflow: hidden; background: var(--bg-surface); cursor: zoom-in; display: flex; flex-direction: column; text-align: left; color: var(--text-dim); font: inherit; font-size: 12px; }
  .shot img { width: 100%; aspect-ratio: 16 / 9; object-fit: cover; transition: transform 0.3s var(--ease-out); }
  .shot:hover img { transform: scale(1.04); }
  .shot span { padding: 8px 10px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }

  .vbar { display: flex; justify-content: space-between; align-items: center; gap: 12px; margin-bottom: 10px; flex-wrap: wrap; }
  .check { display: flex; align-items: center; gap: 8px; font-size: 13px; color: var(--text-dim); cursor: pointer; }
  .check input { position: absolute; opacity: 0; pointer-events: none; }
  .box { width: 16px; height: 16px; border-radius: 4px; border: 1px solid var(--border-default); display: grid; place-items: center; }
  .check input:checked + .box { background: var(--brand); border-color: var(--brand); }
  .check input:checked + .box::after { content: '✓'; color: #fff; font-size: 11px; line-height: 1; }
  .seg.small .seg-item { font-size: 12px; padding: 4px 10px; }
  .vlist { padding: 4px 0; }
  .vrow { display: grid; grid-template-columns: 24px minmax(0, 1fr) auto auto 84px; gap: 12px; align-items: center; padding: 10px 16px; border-bottom: 1px solid var(--border-subtle); }
  .vrow:last-child { border-bottom: none; }
  .vt { width: 22px; height: 22px; border-radius: 6px; display: grid; place-items: center; font-size: 11px; font-weight: 800; font-family: var(--font-mono, monospace); }
  .vt.release { background: rgba(34, 197, 94, 0.15); color: #4ade80; }
  .vt.beta { background: rgba(245, 158, 11, 0.15); color: #fbbf24; }
  .vt.alpha { background: rgba(239, 68, 68, 0.15); color: #f87171; }
  .vname { min-width: 0; display: flex; flex-direction: column; gap: 2px; }
  .nm { font-size: 13px; font-weight: 600; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .sub { font-size: 11px; color: var(--text-faint); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .date { font-size: 11px; color: var(--text-faint); white-space: nowrap; }
  .btn.small { height: 28px; padding: 0 12px; font-size: 12px; }
  .btn.ghost { background: none; }
  .pad { padding: 14px 16px; margin: 0; }

  .side { display: flex; flex-direction: column; gap: 12px; position: sticky; top: 0; }
  .box-side { padding: 14px 16px; }
  .box-side .label { margin: 0 0 10px; }
  dl { margin: 0; display: grid; grid-template-columns: auto 1fr; gap: 6px 12px; font-size: 12px; }
  dt { color: var(--text-faint); }
  dd { margin: 0; color: var(--text); text-align: right; overflow-wrap: anywhere; }
  dd a { color: var(--brand-hover); }
  .cats { display: flex; flex-wrap: wrap; gap: 6px; }
  .cats .tag { text-transform: capitalize; }
  .links { display: flex; flex-direction: column; gap: 8px; font-size: 13px; }
  .links a { color: var(--text-dim); }
  .links a:hover { color: var(--brand-hover); }

  .lightbox { position: fixed; inset: 0; z-index: 100; background: rgba(5, 6, 10, 0.88); display: grid; place-items: center; cursor: zoom-out; animation: fade 0.15s ease-out; }
  figure { margin: 0; max-width: 88vw; max-height: 86vh; display: flex; flex-direction: column; gap: 10px; cursor: default; }
  figure img { max-width: 88vw; max-height: 78vh; object-fit: contain; border-radius: 8px; }
  figcaption { color: var(--text-dim); font-size: 13px; text-align: center; }
  .nav { position: fixed; top: 50%; transform: translateY(-50%); width: 44px; height: 44px; border-radius: 50%; border: 1px solid var(--border-default); background: var(--bg-elevated); color: var(--text); font-size: 26px; line-height: 1; cursor: pointer; }
  .prev { left: 24px; }
  .next { right: 24px; }
  @keyframes fade { from { opacity: 0; } }
</style>
