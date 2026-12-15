<script lang="ts">
  import { t, type StringKey } from '../lib/i18n'
  import { loaderLabel } from '../lib/format'
  import { ui, refreshInstances, jobFor, toast, ask } from '../lib/state.svelte'
  import Progress from './Progress.svelte'
  import ContentList from './ContentList.svelte'
  import Modal from './Modal.svelte'
  import Updates from './Updates.svelte'
  import { GetConfig, DeleteInstance, ExportInstance, RevealFile, OpenInstanceFolder, OpenURL, PlayInstance, PrepareInstance } from '../../wailsjs/go/main/App'
  import type { instance } from '../../wailsjs/go/models'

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

  let exporting = $state(false)
  let updating = $state(false)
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
    ui.view = 'browse'
  }
</script>

<section class="page">
  <button class="back" onclick={onback}>← {t('instances.back')}</button>

  <header class="card">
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
        <button class="btn" onclick={() => (updating = true)}>{t('updates.button')}</button>
        <button class="btn" onclick={() => (exporting = true)}>{t('pack.export')}</button>
        <button class="btn" onclick={() => OpenInstanceFolder(inst.id)}>{t('instances.openFolder')}</button>
        <button class="btn danger" onclick={remove}>{t('instances.delete')}</button>
      {/if}
    </div>
  </header>

  <div class="section-head">
    <h2 class="label">{t('instances.content')}</h2>
    <button class="btn small" onclick={browse}>+ {t('instances.browseFor')}</button>
  </div>
  <ContentList {inst} />
</section>

{#if updating}
  <Updates {inst} onclose={() => (updating = false)} />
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
  header { display: flex; justify-content: space-between; align-items: center; gap: 20px; padding: 20px 22px; margin-bottom: 22px; flex-wrap: wrap; }
  .meta { display: flex; gap: 16px; margin-top: 8px; }
  .meta .ok { color: var(--modrinth); }
  .actions { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
  .section-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px; }
  h2.label { font-size: 12px; }
  .play { padding: 10px 22px; font-size: 12px; }
  .export-hint { font-size: 13px; line-height: 1.5; margin: 0 0 16px; }
  .export-options { display: flex; flex-direction: column; gap: 8px; }
  .modal-actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 16px; }
</style>
