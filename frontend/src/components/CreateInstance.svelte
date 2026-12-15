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
  .form { display: flex; flex-direction: column; gap: 20px; }
  .field { display: flex; flex-direction: column; gap: 8px; }
  /* Form labels here are normal-case, like the design. */
  .field :global(.label) { text-transform: none; letter-spacing: 0; font-size: 13px; font-weight: 600; color: var(--text-dim); }
  .field select { font-family: var(--font-mono); font-size: 13px; }
  .check { display: flex; gap: 6px; align-items: center; color: var(--text-dim); font-size: 12.5px; cursor: pointer; }
  .check input { accent-color: var(--brand); }
  .loaders { display: flex; gap: 8px; flex-wrap: wrap; }
  .chip {
    padding: 8px 14px; border: 1px solid var(--border-default); border-radius: var(--radius-sm);
    background: var(--bg-app); cursor: pointer; font-size: 13px; font-weight: 600; color: var(--text-dim);
    transition: border-color 150ms, background 150ms, color 150ms, transform 150ms var(--ease-spring);
  }
  .chip:hover { color: var(--text); border-color: var(--border-strong); }
  .chip:active { transform: scale(0.96); }
  .chip.active { border-color: var(--brand); background: var(--brand-subtle); color: var(--text); }
  .actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 4px; }
  .err { color: var(--danger-text); font-size: 12.5px; margin: 0; }
</style>
