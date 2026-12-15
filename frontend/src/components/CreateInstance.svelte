<script lang="ts">
  import { onMount } from 'svelte'
  import Modal from './Modal.svelte'
  import { t } from '../lib/i18n'
  import { LOADERS, loaderLabel } from '../lib/format'
  import { toast } from '../lib/state.svelte'
  import { CreateInstance, GetLoaderVersions, GetMinecraftVersions } from '../../wailsjs/go/main/App'
  import type { instance, loader as ld, main } from '../../wailsjs/go/models'

  let { onclose, oncreated }: { onclose: () => void; oncreated: (i: instance.Instance) => void } = $props()

  let name = $state('')
  let versions: main.GameVersion[] = $state([])
  let allVersions = $state(false)
  let gameVersion = $state('')
  let loader = $state('fabric')
  let loaderVersions: ld.Version[] = $state([])
  let loaderVersion = $state('')
  let loadingLoaders = $state(false)
  let busy = $state(false)
  let error = $state('')

  async function loadVersions() {
    try {
      versions = (await GetMinecraftVersions(allVersions)) ?? []
      if (!versions.some((v) => v.id === gameVersion)) gameVersion = versions[0]?.id ?? ''
      loadLoaders()
    } catch (e) {
      error = String(e)
    }
  }

  let seq = 0
  async function loadLoaders() {
    loaderVersion = ''
    loaderVersions = []
    if (loader === 'vanilla' || !gameVersion) return
    const mine = ++seq
    loadingLoaders = true
    try {
      const vs = (await GetLoaderVersions(loader, gameVersion)) ?? []
      if (mine === seq) loaderVersions = vs
    } catch {
      if (mine === seq) loaderVersions = []
    } finally {
      if (mine === seq) loadingLoaders = false
    }
  }

  const noBuilds = $derived(loader !== 'vanilla' && !loadingLoaders && loaderVersions.length === 0 && !!gameVersion)

  async function create() {
    busy = true
    error = ''
    try {
      const inst = await CreateInstance({ name, gameVersion, loader, loaderVersion } as main.NewInstance)
      toast(t('instances.created', { name: inst.name }), 'ok')
      oncreated(inst)
    } catch (e) {
      error = String(e)
    } finally {
      busy = false
    }
  }

  onMount(loadVersions)
</script>

<Modal title={t('instances.new')} {onclose}>
  <div class="form">
    <label class="field">
      <span class="label">{t('instances.name')}</span>
      <input class="input" bind:value={name} placeholder={t('instances.namePlaceholder')} />
    </label>

    <label class="field">
      <span class="label">{t('instances.version')}</span>
      <select class="input" bind:value={gameVersion} onchange={loadLoaders}>
        {#each versions as v}
          <option value={v.id}>{v.id}{v.type !== 'release' ? ` (${v.type.replace('_', ' ')})` : ''}</option>
        {/each}
      </select>
      <label class="check">
        <input type="checkbox" bind:checked={allVersions} onchange={loadVersions} />
        <span>{t('instances.allVersions')}</span>
      </label>
    </label>

    <div class="field">
      <span class="label">{t('instances.loader')}</span>
      <div class="loaders">
        {#each LOADERS as l}
          <button class="chip" class:active={loader === l} onclick={() => { loader = l; loadLoaders() }}>{loaderLabel(l)}</button>
        {/each}
      </div>
    </div>

    {#if loader !== 'vanilla'}
      <label class="field">
        <span class="label">{t('instances.loaderVersion')}</span>
        <select class="input" bind:value={loaderVersion} disabled={loadingLoaders || noBuilds}>
          <option value="">{loadingLoaders ? t('common.loading') : t('instances.loaderLatest')}</option>
          {#each loaderVersions as v}
            <option value={v.version}>{v.version}{v.recommended ? ' ★' : ''}{!v.stable ? ' (beta)' : ''}</option>
          {/each}
        </select>
        {#if noBuilds}<span class="err">{t('instances.noLoaderVersions')}</span>{/if}
      </label>
    {/if}

    {#if error}<p class="err">{error}</p>{/if}

    <div class="actions">
      <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
      <button class="btn primary" onclick={create} disabled={busy || !gameVersion || noBuilds}>{t('instances.create')}</button>
    </div>
  </div>
</Modal>

<style>
  .form { display: flex; flex-direction: column; gap: 16px; }
  .field { display: flex; flex-direction: column; gap: 7px; }
  .check { display: flex; gap: 6px; align-items: center; color: var(--text-dim); font-size: 12.5px; cursor: pointer; }
  .loaders { display: flex; gap: 6px; flex-wrap: wrap; }
  .chip {
    padding: 7px 14px; border: 1px solid var(--line); border-radius: 10px;
    background: var(--glass-fill); cursor: pointer; font-size: 13px; font-weight: 600; color: var(--text-dim);
  }
  .chip:hover { color: var(--text); }
  .chip.active { border-color: rgba(162, 116, 255, 0.6); background: var(--violet-soft); color: #fff; }
  .actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 6px; }
  .err { color: var(--danger); font-size: 12.5px; margin: 0; }
</style>
