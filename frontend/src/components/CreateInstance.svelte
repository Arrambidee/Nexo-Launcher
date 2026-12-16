<script lang="ts">
  import { onMount } from 'svelte'
  import Modal from './Modal.svelte'
  import { t } from '../lib/i18n'
  import { LOADERS, loaderLabel } from '../lib/format'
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
      error = String(e)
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
      error = String(e)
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
  .row-head { display: flex; justify-content: space-between; align-items: center; gap: 10px; }
  .mem { display: flex; align-items: center; gap: 12px; }
  .ram { min-width: 76px; text-align: center; }
  .range {
    flex: 1; -webkit-appearance: none; appearance: none; height: 6px; border-radius: 999px; outline: none; cursor: pointer;
    background: linear-gradient(90deg, var(--brand) var(--p), var(--bg-app) var(--p));
  }
  .range::-webkit-slider-thumb {
    -webkit-appearance: none; width: 18px; height: 18px; border-radius: 50%;
    background: #fff; border: 3px solid var(--brand); box-shadow: 0 2px 6px rgba(0, 0, 0, 0.4);
  }
  .hint { font-size: 12px; color: var(--text-faint); line-height: 1.45; }
  .toggle-row {
    display: flex; justify-content: space-between; align-items: center; gap: 16px;
    padding: 12px 14px; border: 1px solid var(--border-default); border-radius: var(--radius); background: var(--bg-app);
  }
  .toggle-row.disabled { opacity: 0.6; }
  .toggle-title { font-size: 13px; font-weight: 600; margin-bottom: 2px; }
  .switch {
    width: 38px; height: 22px; border-radius: 999px; border: 1px solid var(--border-default);
    background: var(--bg-canvas); position: relative; cursor: pointer; flex-shrink: 0; padding: 0;
    transition: background 220ms, border-color 220ms;
  }
  .switch:disabled { cursor: not-allowed; }
  .switch span {
    position: absolute; top: 2px; left: 2px; width: 16px; height: 16px; border-radius: 50%; background: var(--text-dim);
    transition: left 300ms var(--ease-spring), background 200ms;
  }
  .switch.on { background: var(--brand); border-color: var(--brand); }
  .switch.on span { left: 18px; background: #fff; }
  .warn { margin: 0; font-size: 12.5px; line-height: 1.5; color: #fcd34d; background: rgba(250, 204, 21, 0.08); border: 1px solid rgba(250, 204, 21, 0.25); padding: 10px 12px; border-radius: var(--radius-sm); }
  .actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 4px; }
  .err { color: var(--danger-text); font-size: 12.5px; margin: 0; }
</style>
