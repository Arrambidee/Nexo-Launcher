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
  import {
    ApplyUpdates, CheckUpdates, GetConfig, DeleteInstance, ExportInstance, RevealFile, OpenInstanceFolder,
    OpenURL, PickInstanceIcon, PlayInstance, PrepareInstance, ResetInstanceIcon,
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
      const cfg = await GetConfig()
      toast(t(cfg.launchMode === 'direct' ? 'play.starting' : 'play.hint'), 'info')
    } catch (e) {
      const msg = String(e)
      if (msg.includes('not found')) launcherMissing = true
      else toast(msg, 'err')
    }
  }

  // Picture
  let picMenu = $state(false)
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

  function browse() {
    ui.returnTo = inst.id
    ui.selected = inst.id
    ui.view = 'browse'
  }
</script>

<section class="page enter">
  <button class="back" onclick={onback}>← {t('instances.back')}</button>

  <header class="card">
    <div class="pic">
      <button class="pic-btn" onclick={() => (inst.icon ? (picMenu = !picMenu) : changeImage())} title={t('instances.changeImage')}>
        <InstanceArt {inst} size={92} />
        <span class="pic-hint">{t('instances.changeImage')}</span>
      </button>
      {#if picMenu}
        <div class="pic-menu card pop">
          <button onclick={changeImage}>{t('instances.changeImage')}</button>
          <button onclick={defaultImage}>{t('instances.defaultImage')}</button>
        </div>
      {/if}
    </div>
    <div class="info">
      <h1 class="heading">{inst.name}</h1>
      <div class="meta">
        <span class="label">Minecraft {inst.gameVersion}</span>
        <span class="label">{loaderLabel(inst.loader)}{inst.loaderVersion ? ` ${inst.loaderVersion}` : ''}</span>
        <span class="label" class:ok={inst.ready}>{inst.ready ? t('instances.ready') : t('instances.notReady')}</span>
      </div>
    </div>
    <div class="actions">
      {#if job}
        <Progress {job} />
      {:else}
        <button class="btn primary play" onclick={play}>▶ {t('play.button')}</button>
        {#if !inst.ready}
          <button class="btn" onclick={prepare}>{t('instances.prepare')}</button>
        {/if}
        <button class="btn" onclick={() => (exporting = true)}>{t('pack.export')}</button>
        <button class="btn" onclick={() => (showBackups = true)}>{t('updates.backups')}</button>
        <button class="btn" onclick={() => OpenInstanceFolder(inst.id)}>{t('instances.openFolder')}</button>
        <button class="btn danger" onclick={remove}>{t('instances.delete')}</button>
      {/if}
    </div>
  </header>

  <div class="section-head">
    <h2 class="label">{t('instances.content')}</h2>
    <button class="btn small primary" onclick={browse}>+ {t('instances.browseFor')}</button>
  </div>
  <ContentList {inst} {updates} busy={!!job} onupdate={applyUpdates} />
</section>

<svelte:window onclick={(e) => { if (picMenu && !(e.target as HTMLElement).closest('.pic')) picMenu = false }} />

{#if showBackups}
  <Backups {inst} onclose={() => (showBackups = false)} />
{/if}

{#if exporting}
  <Modal title={t('pack.export') + ' · ' + inst.name} onclose={() => (exporting = false)}>
    <p class="muted export-hint">{t('pack.exportHint')}</p>
    <div class="export-options">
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
  .page { padding: 20px 32px 28px; }
  .back { background: none; border: none; color: var(--text-dim); cursor: pointer; padding: 4px 0; margin-bottom: 10px; font-size: 13px; }
  .back:hover { color: var(--text); }
  header { display: flex; align-items: center; gap: 20px; padding: 18px 20px; margin-bottom: 24px; flex-wrap: wrap; border-radius: 24px; }
  .info { flex: 1; min-width: 200px; }
  .meta { display: flex; gap: 16px; margin-top: 8px; flex-wrap: wrap; }
  .meta .ok { color: var(--modrinth); }
  .actions { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
  .pic { position: relative; }
  .pic-btn { position: relative; padding: 0; border: none; background: none; cursor: pointer; display: block; border-radius: 20px; }
  .pic-hint {
    position: absolute; inset: 0; display: grid; place-items: center; text-align: center; padding: 6px;
    background: rgba(0, 0, 0, 0.6); backdrop-filter: blur(6px); color: #fff; border-radius: 20px;
    font-size: 12px; font-weight: 600;
    opacity: 0; transition: opacity 0.12s;
  }
  .pic-btn:hover .pic-hint { opacity: 1; }
  .pic-btn :global(svg), .pic-btn :global(img) { transition: transform 0.45s var(--ease-spring); }
  .pic-btn:hover :global(svg) { transform: translateY(-4px) rotate(-3deg) scale(1.05); }
  .pic-menu { position: absolute; top: 100%; left: 0; margin-top: 8px; z-index: 20; display: flex; flex-direction: column; padding: 5px; min-width: 200px; background: var(--popup); border-radius: 14px; }
  .pic-menu button { background: none; border: none; text-align: left; padding: 9px 12px; border-radius: 9px; cursor: pointer; font-size: 13.5px; }
  .pic-menu button:hover { background: var(--glass-fill-hi); }
  .section-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px; }
  h2.label { font-size: 12px; }
  .play { padding: 10px 26px; font-size: 14px; }
  .export-hint { font-size: 13px; line-height: 1.5; margin: 0 0 16px; }
  .export-options { display: flex; flex-direction: column; gap: 8px; }
  .modal-actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 16px; }
</style>
