<script lang="ts">
  import { onMount } from 'svelte'
  import { t } from '../lib/i18n'
  import { loaderLabel } from '../lib/format'
  import { ui, refreshInstances, jobFor, toast, ask } from '../lib/state.svelte'
  import Progress from './Progress.svelte'
  import ContentList from './ContentList.svelte'
  import Modal from './Modal.svelte'
  import Backups from './Backups.svelte'
  import InstanceArt from './InstanceArt.svelte'
  import CreateInstance from './CreateInstance.svelte'
  import ShareCode from './ShareCode.svelte'
  import {
    ApplyUpdates, CheckUpdates, GetAccount, DeleteInstance, ExportInstance, RevealFile, OpenInstanceFolder,
    OpenURL, PickInstanceIcon, PlayInstance, PrepareInstance, ResetInstanceIcon, StopInstance,
  } from '../../wailsjs/go/main/App'
  import type { content, instance } from '../../wailsjs/go/models'

  let { inst, onback }: { inst: instance.Instance; onback: () => void } = $props()
  const job = $derived(jobFor(inst.id))

  async function prepare() {
    try {
      await PrepareInstance(inst.id)
    } catch (e) {
      toast(String(e), 'err')
    }
  }

  async function remove() {
    if (!(await ask(t('instances.deleteConfirm', { name: inst.name })))) return
    try {
      await DeleteInstance(inst.id)
      ui.selected = ''
      await refreshInstances()
    } catch (e) {
      toast(String(e), 'err')
    }
  }

  let launcherMissing = $state(false)

  async function play() {
    try {
      await PlayInstance(inst.id)
      // Direct launch needs a signed-in account; otherwise Nexo used the official launcher.
      const acc = await GetAccount()
      toast(t(acc.direct && acc.signedIn ? 'play.starting' : 'play.hint'), 'info')
    } catch (e) {
      const msg = String(e)
      if (msg.includes('not found')) launcherMissing = true
      else toast(msg, 'err')
    }
  }

  // The game Nexo started for this instance is open: Play becomes Close.
  const isRunning = $derived(ui.running.includes(inst.id))

  async function stop() {
    try {
      await StopInstance(inst.id)
    } catch (e) {
      toast(String(e), 'err')
    }
  }

  // Picture
  let picMenu = $state(false)
  let moreMenu = $state(false)
  let configuring = $state(false)
  let sharing = $state(false)
  const savedTab = () => ui.tabs[inst.id] ?? 'mod'
  let contentTab = $state(savedTab())
  $effect(() => {
    ui.tabs[inst.id] = contentTab
  })
  async function changeImage() {
    picMenu = false
    try {
      if (await PickInstanceIcon(inst.id)) await refreshInstances()
    } catch (e) {
      toast(String(e), 'err')
    }
  }
  async function defaultImage() {
    picMenu = false
    try {
      await ResetInstanceIcon(inst.id)
      await refreshInstances()
    } catch (e) {
      toast(String(e), 'err')
    }
  }

  // Updates: checked in the background, shown as a button on each item that has one.
  let updates: Record<string, content.Update> = $state({})
  const updateKey = (type: string, fileName: string) => type + '|' + fileName.toLowerCase()

  async function checkUpdates() {
    try {
      const ups = (await CheckUpdates(inst.id)) ?? []
      const m: Record<string, content.Update> = {}
      for (const u of ups) if (!u.cross) m[updateKey(u.type, u.fileName)] = u
      updates = m
      await refreshInstances()
    } catch {
      // Offline or an API hiccup: just show no update buttons.
    }
  }

  async function applyUpdates(list: content.Update[]) {
    const ok = list.filter((u) => u.allowed)
    if (ok.length === 0) return
    try {
      await ApplyUpdates(inst.id, ok)
      for (const u of ok) delete updates[updateKey(u.type, u.fileName)]
      toast(ok.length === 1 ? t('updates.started', { name: ok[0].title }) : t('updates.startedAll', { n: ok.length }), 'info')
    } catch (e) {
      toast(String(e), 'err')
    }
  }

  // Check again once a job on this instance (install, update, restore) finishes.
  let hadJob = false
  $effect(() => {
    const running = !!job
    if (hadJob && !running) checkUpdates()
    hadJob = running
  })

  onMount(checkUpdates)

  let exporting = $state(false)
  let showBackups = $state(false)
  let exportBusy = $state(false)

  async function doExport(format: string) {
    exportBusy = true
    try {
      const res = await ExportInstance(inst.id, format)
      if (!res) return
      exporting = false
      if (format === 'folder') toast(t('pack.backupDone'), 'ok')
      else toast(t('pack.exported', { ref: res.referenced, ext: res.external }), 'ok')
      if (res.left.length > 0) toast(t('pack.left', { names: res.left.join(', ') }), 'info')
      RevealFile(res.path)
    } catch (e) {
      toast(String(e), 'err')
    } finally {
      exportBusy = false
    }
  }

  function browse(type = 'mod') {
    ui.browseType = type === 'logs' || type === 'console' ? 'mod' : type
    ui.returnTo = inst.id
    ui.selected = inst.id
    ui.view = 'browse'
  }
</script>

<section class="page enter">
  <nav class="crumbs">
    <button class="btn ghost small back" onclick={onback}>
      <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M15 6l-6 6 6 6" /></svg>
      {t('instances.back')}
    </button>
    <span class="sep">/</span>
    <span class="here">{inst.name}</span>
  </nav>

  <header class="card hero">
    <div class="pic">
      <button class="pic-btn" onclick={() => (inst.icon ? (picMenu = !picMenu) : changeImage())} title={t('instances.changeImage')}>
        <InstanceArt {inst} size={88} />
        <span class="pic-hint">{t('instances.changeImage')}</span>
      </button>
      {#if picMenu}
        <div class="pic-menu pop">
          <button onclick={changeImage}>{t('instances.changeImage')}</button>
          <button onclick={defaultImage}>{t('instances.defaultImage')}</button>
        </div>
      {/if}
    </div>
    <div class="info">
      <h1 class="name">{inst.name}</h1>
      <div class="meta">
        <span class="tag version">{inst.gameVersion}</span>
        <span class="tag loader">{loaderLabel(inst.loader)}{inst.loaderVersion ? ` ${inst.loaderVersion}` : ''}</span>
        {#if !inst.ready}<span class="status-dot" class:work={!!job} data-tip={job ? job.title : t('instances.notReady')}></span>{/if}
      </div>
    </div>
    <div class="actions">
      {#if job}
        <Progress {job} />
      {:else}
        <button class="btn" onclick={() => (showBackups = true)}>
          <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M3 12a9 9 0 1 0 3-6.7L3 8M3 3v5h5M12 7v5l3 2" /></svg>
          {t('updates.backups')}
        </button>
        <button class="btn" onclick={() => (exporting = true)}>
          <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M7 17L17 7M8 7h9v9" /></svg>
          {t('pack.export')}
        </button>
        <div class="more">
          <button class="btn icon" class:open={moreMenu} onclick={() => (moreMenu = !moreMenu)} title={t('instances.more')} aria-label={t('instances.more')} aria-expanded={moreMenu}>
            <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><circle cx="5" cy="12" r="1.9" /><circle cx="12" cy="12" r="1.9" /><circle cx="19" cy="12" r="1.9" /></svg>
          </button>
          {#if moreMenu}
            <div class="menu pop">
              <button onclick={() => { configuring = true; moreMenu = false }}>
                <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6h10M18 6h2M4 12h4M12 12h8M4 18h12" /><circle cx="16" cy="6" r="2" /><circle cx="10" cy="12" r="2" /><circle cx="18" cy="18" r="2" /></svg>
                {t('instances.configure')}
              </button>
              <button onclick={() => { sharing = true; moreMenu = false }}>
                <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="18" cy="5" r="2.5" /><circle cx="6" cy="12" r="2.5" /><circle cx="18" cy="19" r="2.5" /><path d="M8.2 10.8l7.6-4.4M8.2 13.2l7.6 4.4" /></svg>
                {t('share.menu')}
              </button>
              <button onclick={() => { contentTab = 'logs'; moreMenu = false }}>
                <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M5 4h14v16H5zM9 9h6M9 13h6M9 17h3" /></svg>
                {t('logs.view')}
              </button>
              <button onclick={() => { OpenInstanceFolder(inst.id); moreMenu = false }}>
                <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><path d="M3 6a1 1 0 0 1 1-1h5l2 2h9a1 1 0 0 1 1 1v10a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1z" /></svg>
                {t('instances.openFolder')}
              </button>
              <div class="menu-sep"></div>
              <button class="danger" onclick={() => { moreMenu = false; remove() }}>
                <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13" /></svg>
                {t('instances.delete')}
              </button>
            </div>
          {/if}
        </div>
        {#if !inst.ready}
          <button class="btn primary" onclick={prepare}>{t('instances.prepare')}</button>
        {/if}
        {#if isRunning}
          <button class="btn play stop" onclick={stop}>
            <svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor"><rect x="6" y="6" width="12" height="12" rx="2" /></svg>
            {t('play.close')}
          </button>
        {:else}
          <button class="btn play" onclick={play}>
            <svg viewBox="0 0 24 24" width="15" height="15" fill="currentColor"><path d="M7 4.5v15l12.5-7.5z" /></svg>
            {t('play.button')}
          </button>
        {/if}
      {/if}
    </div>
  </header>

  <ContentList {inst} {updates} busy={!!job} onupdate={applyUpdates} onadd={browse} bind:tab={contentTab} />
</section>

<svelte:window onclick={(e) => {
  const el = e.target as HTMLElement
  if (picMenu && !el.closest('.pic')) picMenu = false
  if (moreMenu && !el.closest('.more')) moreMenu = false
}} />

{#if configuring}
  <CreateInstance edit={inst} onclose={() => (configuring = false)} oncreated={async () => { configuring = false; await refreshInstances() }} />
{/if}

{#if showBackups}
  <Backups {inst} onclose={() => (showBackups = false)} />
{/if}

{#if sharing}
  <ShareCode id={inst.id} name={inst.name} onclose={() => (sharing = false)} />
{/if}

{#if exporting}
  <Modal title={t('pack.export') + ' · ' + inst.name} onclose={() => (exporting = false)}>
    <p class="muted export-hint">{t('pack.exportHint')}</p>
    <div class="export-options">
      <button class="btn primary" disabled={exportBusy} onclick={() => { exporting = false; sharing = true }}>{t('share.menu')}</button>
      <button class="btn" disabled={exportBusy} onclick={() => doExport('mrpack')}>{t('pack.exportMr')}</button>
      <button class="btn" disabled={exportBusy} onclick={() => doExport('curseforge')}>{t('pack.exportCf')}</button>
      <button class="btn" disabled={exportBusy} onclick={() => doExport('folder')}>{t('pack.exportFolder')}</button>
    </div>
  </Modal>
{/if}

{#if launcherMissing}
  <Modal title={t('play.noLauncherTitle')} onclose={() => (launcherMissing = false)}>
    <p class="muted">{t('play.noLauncher')}</p>
    <div class="modal-actions">
      <button class="btn" onclick={() => { launcherMissing = false; ui.view = 'settings' }}>{t('nav.settings')}</button>
      <button class="btn primary" onclick={() => OpenURL('https://www.minecraft.net/download')}>{t('play.getLauncher')}</button>
    </div>
  </Modal>
{/if}

<style>
  .page { padding: 28px 32px; display: flex; flex-direction: column; gap: 24px; }
  .hero { display: flex; align-items: center; gap: 20px; padding: 20px; border-radius: var(--radius-lg); flex-wrap: wrap; }
  .info { flex: 1; min-width: 200px; display: flex; flex-direction: column; align-items: flex-start; }
  .crumbs { display: flex; align-items: center; gap: 8px; margin: -8px 0 -10px; font-size: 13px; }
  .crumbs .back { padding-left: 8px; color: var(--text-dim); }
  .crumbs .back:hover { color: var(--text); }
  .sep { color: var(--text-faint); }
  .here { color: var(--text); font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .more { position: relative; }
  .more .btn.open { background: var(--bg-elevated); }
  .menu {
    position: absolute; top: 100%; right: 0; margin-top: 8px; z-index: 20; display: flex; flex-direction: column;
    padding: 5px; min-width: 210px; background: var(--bg-elevated); border: 1px solid var(--border-default);
    border-radius: var(--radius); box-shadow: var(--shadow-toast);
  }
  .menu button {
    display: flex; align-items: center; gap: 10px; background: none; border: none; text-align: left;
    padding: 9px 12px; border-radius: var(--radius-sm); cursor: pointer; font-size: 13px; color: var(--text);
  }
  .menu button svg { color: var(--text-dim); }
  .menu button:hover { background: var(--bg-surface-hover); }
  .menu button.danger, .menu button.danger svg { color: var(--danger-text); }
  .menu button.danger:hover { background: rgba(239, 68, 68, 0.12); }
  .menu-sep { height: 1px; background: var(--border-subtle); margin: 4px 6px; }
  .name { font-size: 24px; font-weight: 700; letter-spacing: -0.02em; line-height: 1.25; }
  .meta { display: flex; gap: 6px; margin-top: 10px; flex-wrap: wrap; }
  .actions { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; }
  .pic { position: relative; }
  .pic-btn { position: relative; padding: 0; border: none; background: none; cursor: pointer; display: block; border-radius: var(--radius); }
  .pic-hint {
    position: absolute; inset: 0; display: grid; place-items: center; text-align: center; padding: 6px;
    background: rgba(0, 0, 0, 0.6); color: #fff; border-radius: var(--radius);
    font-size: 11px; font-weight: 600;
    opacity: 0; transition: opacity 150ms;
  }
  .pic-btn:hover .pic-hint { opacity: 1; }
  .pic-btn :global(svg), .pic-btn :global(img) { transition: transform 0.45s var(--ease-spring); }
  .pic-btn:hover :global(svg) { transform: translateY(-4px) rotate(-3deg) scale(1.05); }
  .pic-menu {
    position: absolute; top: 100%; left: 0; margin-top: 8px; z-index: 20; display: flex; flex-direction: column;
    padding: 5px; min-width: 200px; background: var(--bg-elevated); border: 1px solid var(--border-default);
    border-radius: var(--radius); box-shadow: var(--shadow-toast);
  }
  .pic-menu button { background: none; border: none; text-align: left; padding: 9px 12px; border-radius: var(--radius-sm); cursor: pointer; font-size: 13px; }
  .pic-menu button:hover { background: var(--bg-surface-hover); }
  .export-hint { font-size: 13px; line-height: 1.5; margin: 0 0 16px; }
  .export-options { display: flex; flex-direction: column; gap: 8px; }
  .modal-actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 16px; }
</style>
