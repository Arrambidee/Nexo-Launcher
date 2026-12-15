<script lang="ts">
  import { onDestroy, onMount } from 'svelte'
  import { t } from '../lib/i18n'
  import { ask, toast, ui } from '../lib/state.svelte'
  import {
    CancelLogin, GetAccount, Logout, OpenURL, PickSkinFile, RefreshProfile, ResetSkin, SetCape, StartLogin, UploadSkin,
  } from '../../wailsjs/go/main/App'
  import { EventsOff, EventsOn } from '../../wailsjs/runtime/runtime'
  import type { auth, main } from '../../wailsjs/go/models'

  let acc = $state<main.AccountInfo | null>(null)
  let code = $state<auth.DeviceCode | null>(null)
  let busy = $state(false)
  let variant = $state('classic')

  const activeSkin = $derived(acc?.skins.find((s) => s.state === 'ACTIVE'))
  const activeCape = $derived(acc?.capes.find((c) => c.state === 'ACTIVE'))

  async function load() {
    acc = await GetAccount()
    if (activeSkin) variant = activeSkin.variant.toLowerCase()
  }

  async function run(fn: () => Promise<main.AccountInfo | void>, ok?: string) {
    busy = true
    try {
      const res = await fn()
      if (res) acc = res
      if (ok) toast(ok, 'ok')
    } catch (e) {
      toast(String(e), 'err')
    } finally {
      busy = false
    }
  }

  async function login() {
    try {
      code = await StartLogin()
    } catch (e) {
      toast(String(e), 'err')
    }
  }

  function cancel() {
    CancelLogin()
    code = null
  }

  async function logout() {
    if (!(await ask(t('account.logoutConfirm')))) return
    await Logout()
    await load()
  }

  async function uploadSkin() {
    const path = await PickSkinFile()
    if (!path) return
    run(() => UploadSkin(path, variant), t('account.skinDone'))
  }

  onMount(() => {
    load()
    EventsOn('login', (ev: { state: string; error?: string; name?: string }) => {
      code = null
      if (ev.state === 'done') toast(t('account.welcome', { name: ev.name ?? '' }), 'ok')
      else toast(ev.error ?? 'error', 'err')
      load()
    })
  })
  onDestroy(() => EventsOff('login'))
</script>

<section class="page">
  <h1 class="heading">{t('account.title')}</h1>

  <div class="notice card">{t('account.pending')}</div>

  {#if acc && !acc.hasClientId}
    <div class="card box">
      <p class="muted">{t('account.noClientId')}</p>
      <button class="btn" onclick={() => (ui.view = 'settings')}>{t('nav.settings')}</button>
    </div>
  {:else if acc && !acc.signedIn}
    <div class="card box">
      {#if code}
        <p class="muted">{t('account.codeHint')}</p>
        <div class="code">{code.userCode}</div>
        <div class="row">
          <button class="btn primary" onclick={() => OpenURL(code!.verificationUri)}>{t('account.openPage')}</button>
          <button class="btn" onclick={cancel}>{t('common.cancel')}</button>
        </div>
        <p class="faint small">{t('account.waiting')}</p>
      {:else}
        <p class="muted">{t('account.signInHint')}</p>
        <button class="btn primary" onclick={login}>{t('account.signIn')}</button>
      {/if}
    </div>
  {:else if acc}
    <div class="card box player">
      <div class="who">
        <div class="name">{acc.name}</div>
        <div class="faint small mono">{acc.uuid}</div>
        {#if !acc.direct}<p class="faint small">{t('account.bridgeNote')}</p>{/if}
      </div>
      <div class="row">
        <button class="btn" disabled={busy} onclick={() => run(RefreshProfile)}>{t('account.refresh')}</button>
        <button class="btn danger" onclick={logout}>{t('account.signOut')}</button>
      </div>
    </div>

    <div class="grid">
      <div class="card box">
        <h2 class="label">{t('account.skin')}</h2>
        {#if activeSkin}
          <img class="skin" src={activeSkin.url} alt={t('account.skin')} />
        {:else}
          <p class="faint">{t('account.defaultSkin')}</p>
        {/if}
        <div class="row">
          <label class="radio"><input type="radio" bind:group={variant} value="classic" /> {t('account.classic')}</label>
          <label class="radio"><input type="radio" bind:group={variant} value="slim" /> {t('account.slim')}</label>
        </div>
        <div class="row">
          <button class="btn primary" disabled={busy} onclick={uploadSkin}>{t('account.uploadSkin')}</button>
          <button class="btn" disabled={busy} onclick={() => run(ResetSkin, t('account.skinDone'))}>{t('account.resetSkin')}</button>
        </div>
      </div>

      <div class="card box">
        <h2 class="label">{t('account.capes')}</h2>
        {#if acc.capes.length === 0}
          <p class="faint">{t('account.noCapes')}</p>
        {:else}
          <div class="capes">
            <button class="cape" class:on={!activeCape} disabled={busy} onclick={() => run(() => SetCape(''))}>{t('account.noCape')}</button>
            {#each acc.capes as c (c.id)}
              <button class="cape" class:on={c.state === 'ACTIVE'} disabled={busy} onclick={() => run(() => SetCape(c.id))} title={c.alias}>
                <img src={c.url} alt={c.alias} />
                <span>{c.alias}</span>
              </button>
            {/each}
          </div>
        {/if}
      </div>
    </div>
  {/if}
</section>

<style>
  .page { padding: 28px 32px; display: flex; flex-direction: column; gap: 14px; max-width: 900px; }
  .notice { padding: 12px 16px; font-size: 13px; color: var(--text-dim); border-color: rgba(241, 100, 54, 0.35); }
  .box { padding: 18px 20px; display: flex; flex-direction: column; gap: 12px; align-items: flex-start; }
  .box p { margin: 0; }
  .row { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; }
  .code { font-family: var(--font-heading); font-size: 30px; letter-spacing: 0.2em; color: var(--text); user-select: all; }
  .small { font-size: 12px; }
  .mono { font-family: ui-monospace, monospace; }
  .player { flex-direction: row; justify-content: space-between; align-items: center; }
  .name { font-family: var(--font-heading); font-size: 20px; }
  .grid { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }
  .skin { width: 192px; height: auto; image-rendering: pixelated; background: var(--bg-3); border-radius: 6px; }
  .radio { display: flex; gap: 6px; align-items: center; font-size: 13px; color: var(--text-dim); cursor: pointer; }
  .capes { display: flex; flex-wrap: wrap; gap: 8px; }
  .cape {
    display: flex; flex-direction: column; align-items: center; gap: 4px; padding: 8px; min-width: 70px;
    background: var(--bg-1); border: 1px solid var(--line-strong); border-radius: var(--radius); color: var(--text-dim);
    font-size: 11px; cursor: pointer;
  }
  .cape.on { border-color: var(--violet-hi); color: var(--text); background: var(--violet-soft); }
  .cape img { width: 44px; image-rendering: pixelated; }
  h2.label { font-size: 11px; margin: 0; }
</style>
