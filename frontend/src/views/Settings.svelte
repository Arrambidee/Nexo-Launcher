<script lang="ts">
  import { onMount } from 'svelte'
  import { getLanguage, languageNames, t } from '../lib/i18n'
  import { GetAppInfo, GetConfig, GetLauncherStatus, OpenDataFolder, OpenURL, SaveConfig } from '../../wailsjs/go/main/App'
  import type { config, main } from '../../wailsjs/go/models'

  let cfg: config.Config | null = $state(null)
  let info: main.AppInfo | null = $state(null)
  let launcher: main.LauncherStatus | null = $state(null)
  let showKey = $state(false)
  let showAdvanced = $state(false)
  let status = $state('')
  let error = $state('')

  onMount(async () => {
    cfg = await GetConfig()
    info = await GetAppInfo()
    launcher = await GetLauncherStatus()
  })

  // The language is saved at once and the window reloads to redraw every text.
  async function pickLanguage(lang: string) {
    if (lang === getLanguage()) return
    try {
      const fresh = await GetConfig()
      await SaveConfig({ ...fresh, language: lang } as config.Config)
      sessionStorage.setItem('nexo.view', 'settings')
      window.location.reload()
    } catch (e) {
      error = String(e)
    }
  }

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
  <header>
    <div>
      <h1 class="heading">{t('settings.title')}</h1>
      <p class="subheading">{t('settings.subtitle')}</p>
    </div>
    {#if cfg}
      <div class="save">
        {#if status}<span class="ok">{status}</span>{/if}
        <button class="btn primary" onclick={save}>{t('common.save')}</button>
      </div>
    {/if}
  </header>

  {#if error}<div class="notice err">{error}</div>{/if}

  {#if cfg}
    <div class="card panel">
      <div class="setting">
        <div class="info">
          <h4>{t('settings.curseforge')}</h4>
          <p>
            {t('settings.curseforgeHint')}
            <a href={'#'} onclick={(e) => { e.preventDefault(); OpenURL('https://console.curseforge.com') }}>{t('settings.curseforgeGet')}</a>
          </p>
        </div>
        <div class="control row">
          <input class="input mono" type={showKey ? 'text' : 'password'} bind:value={cfg.curseforgeApiKey} spellcheck="false" autocomplete="off" />
          <button class="btn" type="button" onclick={() => (showKey = !showKey)}>{showKey ? t('settings.hide') : t('settings.show')}</button>
        </div>
      </div>

      <div class="setting">
        <div class="info">
          <h4>{t('settings.memory')}</h4>
          <p>{t('settings.memoryHint')}</p>
        </div>
        <div class="control row">
          <input class="range" type="range" min="1024" max="16384" step="512" bind:value={cfg.memoryMb} style="--p:{((cfg.memoryMb - 1024) / (16384 - 1024)) * 100}%" />
          <span class="tag loader ram">{cfg.memoryMb} MB</span>
        </div>
      </div>

      <div class="setting">
        <div class="info">
          <h4>{t('settings.launchMode')}</h4>
          <p>{t('settings.launchHint')}</p>
        </div>
        <div class="control">
          <div class="seg">
            <button class="seg-item" class:active={cfg.launchMode === 'direct'} onclick={() => cfg && (cfg.launchMode = 'direct')}>{t('settings.launchDirect')}</button>
            <button class="seg-item" class:active={cfg.launchMode === 'bridge'} onclick={() => cfg && (cfg.launchMode = 'bridge')}>{t('settings.launchBridge')}</button>
          </div>
        </div>
      </div>

      <div class="setting">
        <div class="info">
          <h4>{t('settings.language')}</h4>
          <p>{t('settings.languageHint')}</p>
        </div>
        <div class="control">
          <div class="seg">
            {#each Object.entries(languageNames) as [code, label] (code)}
              <button class="seg-item" class:active={getLanguage() === code} onclick={() => pickLanguage(code)}>{label}</button>
            {/each}
          </div>
        </div>
      </div>
      <div class="setting">
        <div class="info">
          <h4>{t('settings.discord')}</h4>
          <p>{t('settings.discordHint')}</p>
        </div>
        <div class="control end">
          <button
            class="switch"
            class:on={!cfg.hideDiscordActivity}
            role="switch"
            aria-checked={!cfg.hideDiscordActivity}
            aria-label={t('settings.discord')}
            onclick={() => (cfg!.hideDiscordActivity = !cfg!.hideDiscordActivity)}><span></span></button>
        </div>
      </div>
    </div>

    <h2 class="label group">{t('settings.officialLauncher')}</h2>
    <div class="card panel">
      <div class="setting">
        <div class="info">
          <h4>{t('settings.launcherDir')}</h4>
          <p>{t('settings.launcherDirHint')}</p>
        </div>
        <div class="control">
          <input class="input mono" bind:value={cfg.officialLauncherDir} spellcheck="false" placeholder="%APPDATA%\.minecraft" />
        </div>
      </div>

      <div class="setting">
        <div class="info">
          <h4>{t('settings.launcherExe')}</h4>
          <p>
            {t('settings.launcherExeHint')}
            {#if launcher}
              <span class:found={launcher.found} class:missing={!launcher.found}>
                {launcher.found ? t('settings.launcherFound', { path: launcher.path }) : t('settings.launcherNotFound')}
              </span>
            {/if}
          </p>
        </div>
        <div class="control">
          <input class="input mono" bind:value={cfg.officialLauncherExe} spellcheck="false" placeholder="C:\Program Files (x86)\Minecraft Launcher\MinecraftLauncher.exe" />
        </div>
      </div>
    </div>

    {#if info}
      <h2 class="label group">{t('settings.data')}</h2>
      <div class="card panel">
        <div class="setting">
          <div class="info">
            <h4>{t('settings.data')}</h4>
            <p class="mono path">{info.dataDir}</p>
          </div>
          <div class="control end">
            <button class="btn" onclick={() => OpenDataFolder()}>{t('settings.openFolder')}</button>
          </div>
        </div>
        <div class="setting">
          <div class="info">
            <h4>Nexo <span class="mono ver">v{info.version}</span></h4>
            <p>{t('settings.about')}</p>
          </div>
        </div>
      </div>
    {/if}

    <!-- Developer settings stay folded away. -->
    <button class="advanced-toggle" onclick={() => (showAdvanced = !showAdvanced)} aria-expanded={showAdvanced}>
      <svg class:open={showAdvanced} viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round"><path d="M9 6l6 6-6 6" /></svg>
      {t('settings.advanced')}
    </button>
    {#if showAdvanced}
      <div class="card panel pop">
        <div class="setting">
          <div class="info">
            <h4>{t('settings.azure')}</h4>
            <p>{t('settings.azureHint')}</p>
          </div>
          <div class="control">
            <input class="input mono" bind:value={cfg.azureClientId} spellcheck="false" placeholder="00000000-0000-0000-0000-000000000000" />
          </div>
        </div>
        <div class="setting">
          <div class="info">
            <h4>{t('settings.discordId')}</h4>
            <p>{t('settings.discordIdHint')}</p>
          </div>
          <div class="control">
            <input class="input mono" bind:value={cfg.discordClientId} spellcheck="false" placeholder="000000000000000000" />
          </div>
        </div>
      </div>
    {/if}
  {:else}
    <p class="muted">{t('common.loading')}</p>
  {/if}
</section>

<style>
  .page { padding: 28px 32px; max-width: 980px; display: flex; flex-direction: column; gap: 16px; }
  header { display: flex; justify-content: space-between; align-items: center; gap: 16px; margin-bottom: 8px; }
  .save { display: flex; align-items: center; gap: 12px; }
  .ok { color: var(--success); font-size: 13px; font-weight: 600; }
  .switch { width: 38px; height: 22px; border-radius: 999px; border: 1px solid var(--border-default); background: var(--bg-canvas); position: relative; cursor: pointer; flex-shrink: 0; padding: 0; transition: background 220ms, border-color 220ms; }
  .switch span { position: absolute; top: 2px; left: 2px; width: 16px; height: 16px; border-radius: 50%; background: var(--text-dim); transition: left 300ms var(--ease-spring), background 200ms; }
  .switch.on { background: var(--brand); border-color: var(--brand); }
  .switch.on span { left: 18px; background: #fff; }
  .notice { padding: 10px 14px; border-radius: var(--radius); font-size: 13px; }
  .notice.err { border: 1px solid rgba(239, 68, 68, 0.35); color: var(--danger-text); background: var(--danger-bg); }
  .group { margin-top: 10px; }
  .panel { padding: 4px 24px; border-radius: var(--radius-lg); }
  .setting {
    display: flex; justify-content: space-between; align-items: center; gap: 24px;
    padding: 20px 0; border-bottom: 1px solid var(--border-subtle);
  }
  .setting:last-child { border-bottom: none; }
  .info { flex: 1; min-width: 0; }
  .info h4 { margin: 0; font-size: 15px; font-weight: 600; }
  .info p { margin: 2px 0 0; font-size: 13px; color: var(--text-dim); line-height: 1.5; }
  .control { width: 360px; flex-shrink: 0; }
  .control.end { display: flex; justify-content: flex-end; }
  .row { display: flex; gap: 8px; align-items: center; }
  .input.mono { font-size: 12.5px; }
  .path { font-size: 12px !important; word-break: break-all; user-select: text; }
  .ver { font-size: 12px; color: var(--brand-hover); font-weight: 500; margin-left: 4px; }
  .found { color: var(--success); }
  .missing { color: var(--warning); }

  .range {
    flex: 1; -webkit-appearance: none; appearance: none; height: 6px; border-radius: 999px; outline: none; cursor: pointer;
    background: linear-gradient(90deg, var(--brand) var(--p), var(--bg-app) var(--p));
  }
  .range::-webkit-slider-thumb {
    -webkit-appearance: none; width: 18px; height: 18px; border-radius: 50%;
    background: #fff; border: 3px solid var(--brand); box-shadow: 0 2px 6px rgba(0, 0, 0, 0.4);
    transition: transform 200ms var(--ease-spring);
  }
  .range:hover::-webkit-slider-thumb { transform: scale(1.15); }
  .advanced-toggle { display: flex; align-items: center; gap: 6px; align-self: flex-start; margin-top: 8px; background: none; border: none; padding: 4px 0; color: var(--text-faint); font-size: 12px; font-weight: 600; cursor: pointer; }
  .advanced-toggle:hover { color: var(--text-dim); }
  .advanced-toggle svg { transition: transform 200ms var(--ease-out); }
  .advanced-toggle svg.open { transform: rotate(90deg); }
  .ram { font-size: 12px; padding: 5px 9px; min-width: 82px; justify-content: center; }
</style>
