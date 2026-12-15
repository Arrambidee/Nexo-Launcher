<script lang="ts">
  import { onMount } from 'svelte'
  import { t } from '../lib/i18n'
  import { GetAppInfo, GetConfig, GetLauncherStatus, OpenDataFolder, OpenURL, SaveConfig } from '../../wailsjs/go/main/App'
  import type { config, main } from '../../wailsjs/go/models'

  let cfg: config.Config | null = $state(null)
  let info: main.AppInfo | null = $state(null)
  let launcher: main.LauncherStatus | null = $state(null)
  let showKey = $state(false)
  let status = $state('')
  let error = $state('')

  onMount(async () => {
    cfg = await GetConfig()
    info = await GetAppInfo()
    launcher = await GetLauncherStatus()
  })

  async function save() {
    if (!cfg) return
    error = ''
    try {
      cfg = await SaveConfig({ ...cfg, curseforgeApiKey: cfg.curseforgeApiKey.trim() } as config.Config)
      launcher = await GetLauncherStatus()
      status = t('common.saved')
      setTimeout(() => (status = ''), 2000)
    } catch (e) {
      error = String(e)
    }
  }
</script>

<section class="page">
  <header><h1 class="heading">{t('settings.title')}</h1></header>

  {#if cfg}
    <div class="card form">
      <label class="field">
        <span class="label">{t('settings.curseforge')}</span>
        <div class="row">
          <input class="input" type={showKey ? 'text' : 'password'} bind:value={cfg.curseforgeApiKey} spellcheck="false" autocomplete="off" />
          <button class="btn small" type="button" onclick={() => (showKey = !showKey)}>
            {showKey ? t('settings.hide') : t('settings.show')}
          </button>
        </div>
        <span class="hint">
          {t('settings.curseforgeHint')}
          <a href={'#'} onclick={(e) => { e.preventDefault(); OpenURL('https://console.curseforge.com') }}>{t('settings.curseforgeGet')}</a>
        </span>
      </label>

      <label class="field">
        <span class="label">{t('settings.memory')}</span>
        <input class="input narrow" type="number" min="512" max="65536" step="512" bind:value={cfg.memoryMb} />
        <span class="hint">{t('settings.memoryHint')}</span>
      </label>

      <label class="field">
        <span class="label">{t('settings.launchMode')}</span>
        <select class="input narrow" bind:value={cfg.launchMode}>
          <option value="bridge">{t('settings.launchBridge')}</option>
          <option value="direct">{t('settings.launchDirect')}</option>
        </select>
        <span class="hint">{t('settings.launchHint')}</span>
      </label>

      <label class="field">
        <span class="label">{t('settings.launcherDir')}</span>
        <input class="input" bind:value={cfg.officialLauncherDir} spellcheck="false" placeholder="%APPDATA%\.minecraft" />
        <span class="hint">{t('settings.launcherDirHint')}</span>
      </label>

      <label class="field">
        <span class="label">{t('settings.launcherExe')}</span>
        <input class="input" bind:value={cfg.officialLauncherExe} spellcheck="false" placeholder="C:\Program Files (x86)\Minecraft Launcher\MinecraftLauncher.exe" />
        <span class="hint">
          {t('settings.launcherExeHint')}
          {#if launcher}
            <span class:found={launcher.found} class:missing={!launcher.found}>
              {launcher.found ? t('settings.launcherFound', { path: launcher.path }) : t('settings.launcherNotFound')}
            </span>
          {/if}
        </span>
      </label>

      <label class="field">
        <span class="label">{t('settings.azure')}</span>
        <input class="input" bind:value={cfg.azureClientId} spellcheck="false" />
        <span class="hint">{t('settings.azureHint')}</span>
      </label>

      <div class="actions">
        <button class="btn primary" onclick={save}>{t('common.save')}</button>
        {#if status}<span class="ok">{status}</span>{/if}
        {#if error}<span class="err">{error}</span>{/if}
      </div>
    </div>

    {#if info}
      <div class="card form meta">
        <div class="field">
          <span class="label">{t('settings.data')}</span>
          <div class="row">
            <code>{info.dataDir}</code>
            <button class="btn small" onclick={() => OpenDataFolder()}>{t('settings.openFolder')}</button>
          </div>
        </div>
        <div class="field">
          <span class="label">{t('settings.version')}</span>
          <span>{info.version}</span>
        </div>
        <p class="faint about">{t('settings.about')}</p>
      </div>
    {/if}
  {:else}
    <p class="muted">{t('common.loading')}</p>
  {/if}
</section>

<style>
  .page { padding: 28px 32px; max-width: 760px; }
  header { margin-bottom: 20px; }
  .form { padding: 22px; display: flex; flex-direction: column; gap: 20px; margin-bottom: 16px; }
  .field { display: flex; flex-direction: column; gap: 7px; }
  .row { display: flex; gap: 8px; align-items: center; }
  .narrow { max-width: 320px; }
  .hint { color: var(--text-faint); font-size: 12.5px; }
  .actions { display: flex; align-items: center; gap: 14px; }
  .ok { color: var(--modrinth); font-size: 13px; }
  .err { color: var(--danger); font-size: 13px; }
  code { font-size: 12.5px; color: var(--text-dim); user-select: text; flex: 1; word-break: break-all; }
  .about { font-size: 12px; margin: 0; }
  .found { color: var(--modrinth); }
  .missing { color: #ffcf66; }
</style>
