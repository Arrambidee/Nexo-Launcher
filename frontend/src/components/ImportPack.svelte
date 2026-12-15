<script lang="ts">
  import { t, type StringKey } from '../lib/i18n'
  import { loaderLabel } from '../lib/format'
  import { refreshInstances, toast, ui } from '../lib/state.svelte'
  import { ImportPack, PickPackFile, PickPackFolder, PreviewPack } from '../../wailsjs/go/main/App'
  import type { modpack } from '../../wailsjs/go/models'
  import Modal from './Modal.svelte'

  let { onclose }: { onclose: () => void } = $props()

  let path = $state('')
  let pack: modpack.Pack | null = $state(null)
  let name = $state('')
  let busy = $state(false)

  async function pick(folder: boolean) {
    try {
      const p = folder ? await PickPackFolder() : await PickPackFile()
      if (!p) return
      path = p
      pack = await PreviewPack(p)
      name = pack.name
    } catch (e) {
      pack = null
      toast(String(e), 'err')
    }
  }

  async function go() {
    if (!pack) return
    busy = true
    try {
      const inst = await ImportPack(path, name)
      await refreshInstances()
      ui.selected = inst.id
      onclose()
    } catch (e) {
      toast(String(e), 'err')
    } finally {
      busy = false
    }
  }
</script>

<Modal title={t('pack.importTitle')} {onclose} width={520}>
  <div class="pickers">
    <button class="btn" onclick={() => pick(false)}>{t('pack.pickFile')}</button>
    <button class="btn" onclick={() => pick(true)}>{t('pack.pickFolder')}</button>
  </div>
  <p class="faint hint">{t('pack.importHint')}</p>

  {#if pack}
    <div class="preview card">
      <div class="row"><span class="label">{t('pack.format')}</span><span>{t(`pack.format.${pack.format}` as StringKey)}</span></div>
      <div class="row"><span class="label">Minecraft</span><span>{pack.gameVersion}</span></div>
      <div class="row"><span class="label">{t('instances.loader')}</span><span>{loaderLabel(pack.loader)} {pack.loaderVersion}</span></div>
      {#if pack.modCount}<div class="row"><span class="label">{t('pack.mods')}</span><span>{pack.modCount}</span></div>{/if}
      {#if pack.author}<div class="row"><span class="label">{t('pack.author')}</span><span>{pack.author}</span></div>{/if}
    </div>
    <label class="field">
      <span class="label">{t('instances.name')}</span>
      <input class="input" bind:value={name} />
    </label>
    <div class="actions">
      <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
      <button class="btn primary" onclick={go} disabled={busy}>{t('pack.import')}</button>
    </div>
  {/if}
</Modal>

<style>
  .pickers { display: flex; gap: 10px; }
  .hint { font-size: 12px; margin: 10px 0 0; }
  .preview { margin-top: 16px; padding: 12px 14px; display: flex; flex-direction: column; gap: 6px; }
  .row { display: flex; justify-content: space-between; font-size: 13px; }
  .row .label { font-size: 10px; color: var(--text-faint); }
  .field { display: flex; flex-direction: column; gap: 6px; margin-top: 14px; }
  .field .label { font-size: 10px; }
  .actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 18px; }
</style>
