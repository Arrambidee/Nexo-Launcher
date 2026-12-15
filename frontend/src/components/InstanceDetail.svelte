<script lang="ts">
  import { t, type StringKey } from '../lib/i18n'
  import { loaderLabel } from '../lib/format'
  import { ui, refreshInstances, jobFor, toast } from '../lib/state.svelte'
  import Progress from './Progress.svelte'
  import ContentList from './ContentList.svelte'
  import { DeleteInstance, OpenInstanceFolder, PrepareInstance } from '../../wailsjs/go/main/App'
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
    if (!confirm(t('instances.deleteConfirm', { name: inst.name }))) return
    try {
      await DeleteInstance(inst.id)
      ui.selected = ''
      await refreshInstances()
    } catch (e) {
      toast(String(e), 'err')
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
        {#if !inst.ready}
          <button class="btn primary" onclick={prepare}>{t('instances.prepare')}</button>
        {/if}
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
</style>
