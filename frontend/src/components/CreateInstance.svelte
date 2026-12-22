<script lang="ts">
  import { onMount } from 'svelte'
  import Modal from './Modal.svelte'
  import { t } from '../lib/i18n'
  import { goText } from '../lib/gotext'
  import { LOADERS, loaderLabel, versionType } from '../lib/format'
  import { toast, ui } from '../lib/state.svelte'
  import { ConfigureInstance, CreateInstance, GetConfig, GetLoaderVersions, GetMinecraftVersions, HasEssential } from '../../wailsjs/go/main/App'
  import type { instance, loader as ld, main } from '../../wailsjs/go/models'

  /**
   * New instance, or (with `edit`) the Configure dialog of an existing one: name, Minecraft
   * version, loader, memory and the Essential switch.
   */
  let {
    onclose,
    oncreated,
    edit = null,
  }: { onclose: () => void; oncreated: (i: instance.Instance) => void; edit?: instance.Instance | null } = $props()

  // First values: the dialog doesn't follow later changes to the instance.
  const initial = () => edit
  const start = initial()
  const editing = !!start

  let name = $state(start?.name ?? '')
  let versions: main.GameVersion[] = $state([])
  let allVersions = $state(false)
  let gameVersion = $state(start?.gameVersion ?? '')
  let loader = $state(start?.loader ?? 'fabric')
  let loaderVersions: ld.Version[] = $state([])
  let loaderVersion = $state(start?.loaderVersion ?? '')
  let loadingLoaders = $state(false)
  let essential = $state(false)
  let customMemory = $state(!!start?.memoryMb)
  let memory = $state(start?.memoryMb || 4096)
  let globalMemory = $state(4096)
  let busy = $state(false)
  let error = $state('')

  const running = $derived(!!start && ui.running.includes(start.id))
  const changesGame = $derived(
    !!start && (gameVersion !== start.gameVersion || loader !== start.loader || (!!loaderVersion && loaderVersion !== start.loaderVersion)),
  )

  async function loadVersions() {
    try {
      versions = (await GetMinecraftVersions(allVersions)) ?? []
      // An instance on an old or snapshot version keeps it in the list.
      if (gameVersion && !versions.some((v) => v.id === gameVersion)) {
        versions = [{ id: gameVersion, type: 'release' } as main.GameVersion, ...versions]
      }
      if (!gameVersion) gameVersion = versions[0]?.id ?? ''
      loadLoaders(true)
    } catch (e) {
      error = goText(e)
    }
  }

  let seq = 0
  async function loadLoaders(keep = false) {
    if (!keep) loaderVersion = ''
    loaderVersions = []
    if (loader === 'vanilla' || !gameVersion) return
    const mine = ++seq
    loadingLoaders = true
    try {
      const vs = (await GetLoaderVersions(loader, gameVersion)) ?? []
      if (mine === seq) {
        loaderVersions = vs
        if (loaderVersion && !vs.some((v) => v.version === loaderVersion)) loaderVersion = ''
      }
    } catch {
      if (mine === seq) loaderVersions = []
    } finally {
      if (mine === seq) loadingLoaders = false
    }
  }

  const noBuilds = $derived(loader !== 'vanilla' && !loadingLoaders && loaderVersions.length === 0 && !!gameVersion)

  async function save() {
    busy = true
    error = ''
    try {
      if (editing && start) {
        const inst = await ConfigureInstance({
          id: start.id, name, gameVersion, loader, loaderVersion,
          memoryMb: customMemory ? memory : 0,
          essential: essential && loader !== 'vanilla',
        } as main.InstanceConfig)
        toast(changesGame ? t('configure.savedPrepare', { name: inst.name }) : t('configure.saved'), 'ok')
        oncreated(inst)
      } else {
        const inst = await CreateInstance({ name, gameVersion, loader, loaderVersion, essential: essential && loader !== 'vanilla' } as main.NewInstance)
        toast(t('instances.created', { name: inst.name }), 'ok')
        oncreated(inst)
      }
    } catch (e) {
      error = goText(e)
    } finally {
      busy = false
    }
  }

  onMount(async () => {
    loadVersions()
    try {
      globalMemory = (await GetConfig()).memoryMb || 4096
      if (!customMemory) memory = globalMemory
    } catch {
      /* keep the default */
    }
    if (start) essential = await HasEssential(start.id)
  })
</script>

<Modal title={editing ? t('configure.title', { name: start?.name ?? '' }) : t('instances.new')} {onclose}>
  <div class="form">
    <label class="field">
      <span class="label">{t('instances.name')}</span>
      <input class="input" bind:value={name} placeholder={t('instances.namePlaceholder')} />
    </label>

    <label class="field">
      <span class="label">{t('instances.version')}</span>
      <select class="input" bind:value={gameVersion} onchange={() => loadLoaders()}>
        {#each versions as v}
          <option value={v.id}>{v.id}{v.type !== 'release' ? ` (${versionType(v.type)})` : ''}</option>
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
            <option value={v.version}>{v.version}{v.recommended ? ' ★' : ''}{!v.stable ? ` (${t('version.unstable')})` : ''}</option>
          {/each}
        </select>
        {#if noBuilds}<span class="err">{t('instances.noLoaderVersions')}</span>{/if}
      </label>
    {/if}

    {#if editing}
      <div class="field">
        <div class="row-head">
          <span class="label">{t('configure.memory')}</span>
          <label class="check">
            <input type="checkbox" bind:checked={customMemory} />
            <span>{t('configure.customMemory')}</span>
          </label>
        </div>
        {#if customMemory}
          <div class="mem">
            <input class="range" type="range" min="1024" max="16384" step="512" bind:value={memory} style="--p:{((memory - 1024) / (16384 - 1024)) * 100}%" />
            <span class="tag loader ram">{memory} MB</span>
          </div>
        {:else}
          <span class="hint">{t('configure.globalMemory', { mb: globalMemory })}</span>
        {/if}
      </div>
    {/if}

    <div class="toggle-row" class:disabled={loader === 'vanilla'}>
      <div>
        <div class="toggle-title">{t('essential.title')}</div>
        <div class="hint">{loader === 'vanilla' ? t('essential.needsLoader') : t('essential.hint')}</div>
      </div>
      <button
        class="switch"
        class:on={essential && loader !== 'vanilla'}
        disabled={loader === 'vanilla'}
        onclick={() => (essential = !essential)}
        aria-label={t('essential.title')}
        aria-pressed={essential}
      ><span></span></button>
    </div>

    {#if editing && changesGame}
      <p class="warn">{t('configure.changeWarning')}</p>
    {/if}
    {#if running}<p class="err">{t('configure.running')}</p>{/if}
    {#if error}<p class="err">{error}</p>{/if}

    <div class="actions">
      <button class="btn" onclick={onclose}>{t('common.cancel')}</button>
      <button class="btn primary" onclick={save} disabled={busy || !gameVersion || noBuilds || running}>
        {editing ? t('common.save') : t('instances.create')}
      </button>
    </div>
  </div>
</Modal>

<style>
  .form { display: flex; flex-direction: column; gap: 20px; min-width: 420px; }
  .field { display: flex; flex-direction: column; gap: 8px; }
  /* Form labels here are normal-case, like the design. */
  .field select { font-size: 13px; }
  .check { display: flex; gap: 6px; align-items: center; color: var(--text-dim); font-size: 12.5px; cursor: pointer; }
  .check input { accent-color: var(--action); width: 16px; height: 16px; margin: 0; }
  .loaders { display: flex; gap: 8px; flex-wrap: wrap; }
  .chip { padding: 8px 14px; border: none; background: var(--bg-canvas); box-shadow: var(--slot); cursor: pointer; font-size: 13.5px; font-weight: 500; color: var(--text-dim); }
  .chip:hover { color: var(--text); }
  .chip.active { background: var(--bg-elevated); box-shadow: var(--frame-gold); color: var(--text); }
  .row-head { display: flex; justify-content: space-between; align-items: center; gap: 10px; }
  .mem { display: flex; align-items: center; gap: 12px; }
  .ram { min-width: 76px; text-align: center; }
  .hint { font-size: 12px; color: var(--text-faint); line-height: 1.45; }
  .toggle-row { display: flex; justify-content: space-between; align-items: center; gap: 16px; padding: 12px 14px; background: rgba(0, 0, 0, 0.2); }
  .toggle-row.disabled { opacity: 0.6; }
  .toggle-title { font-size: 13px; font-weight: 600; margin-bottom: 2px; }
  .warn { margin: 0; font-size: 13px; line-height: 1.5; color: var(--warning); background: var(--warning-bg); padding: 10px 12px; }
  .actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 4px; }
  .err { color: var(--danger-text); font-size: 12.5px; margin: 0; }
</style>
