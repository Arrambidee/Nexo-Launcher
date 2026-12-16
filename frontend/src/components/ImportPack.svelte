<script lang="ts">
  import { t, type StringKey } from '../lib/i18n'
  import { loaderLabel } from '../lib/format'
  import { refreshInstances, toast, ui } from '../lib/state.svelte'
  import { ImportPack, PickPackFile, PickPackFolder, PreviewCode, PreviewPack } from '../../wailsjs/go/main/App'
  import type { modpack } from '../../wailsjs/go/models'
  import Modal from './Modal.svelte'

  let { onclose }: { onclose: () => void } = $props()

  let path = $state('')
  let pack: modpack.Pack | null = $state(null)
  let name = $state('')
  let busy = $state(false)
  let code = $state('')
  let reading = $state(false)
  let kind = $state('')

  async function readCode() {
    if (!code.trim()) return
    reading = true
    try {
      const prev = await PreviewCode(code)
      path = prev.path
      pack = prev.pack ?? null
      name = prev.pack?.name || ''
      kind = prev.kind
    } catch (e) {
      pack = null
      toast(String(e), 'err')
    } finally {
      reading = false
    }
  }

  async function pick(folder: boolean) {
    try {
      const p = folder ? await PickPackFolder() : await PickPackFile()
      if (!p) return
      path = p
      kind = ''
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

  <div class="or"><span>{t('share.or')}</span></div>
  <div class="code-row">
    <input class="input mono" placeholder={t('share.pastePlaceholder')} bind:value={code} onkeydown={(e) => e.key === 'Enter' && readCode()} />
    <button class="btn" disabled={reading || !code.trim()} onclick={readCode}>{reading ? t('share.reading') : t('share.read')}</button>
  </div>
  <p class="faint hint">{t('share.pasteHint')}</p>

  {#if pack}
    <div class="preview card">
      <div class="row"><span class="label">{t('pack.format')}</span><span>{kind ? t(`share.kind.${kind}` as StringKey) : t(`pack.format.${pack.format}` as StringKey)}</span></div>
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
  .or { display: flex; align-items: center; gap: 10px; margin: 16px 0 12px; font-size: 11px; color: var(--text-faint); text-transform: uppercase; letter-spacing: 0.06em; }
  .or::before, .or::after { content: ''; flex: 1; height: 1px; background: var(--border-subtle); }
  .code-row { display: flex; gap: 8px; }
  .code-row .input { flex: 1; min-width: 0; }
  .mono { font-family: var(--font-mono); font-size: 12px; }
  .preview { margin-top: 16px; padding: 12px 14px; display: flex; flex-direction: column; gap: 6px; }
  .row { display: flex; justify-content: space-between; font-size: 13px; }
  .row .label { font-size: 10px; color: var(--text-faint); }
  .field { display: flex; flex-direction: column; gap: 6px; margin-top: 14px; }
  .field .label { font-size: 10px; }
  .actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 18px; }
</style>
