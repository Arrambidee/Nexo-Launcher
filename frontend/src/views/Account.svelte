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
  <header>
    <div>
      <h1 class="heading">{t('account.title')}</h1>
      <p class="subheading">{t('account.subtitle')}</p>
    </div>
    {#if acc?.signedIn}
      <div class="head-actions">
        <button class="btn" disabled={busy} onclick={() => run(RefreshProfile)}>{t('account.refresh')}</button>
        <button class="btn" onclick={logout}>{t('account.signOut')}</button>
      </div>
    {/if}
  </header>

  {#if acc && !acc.hasClientId}
    <div class="card box">
      <p class="muted">{t('account.noClientId')}</p>
      <button class="btn primary" onclick={() => (ui.view = 'settings')}>{t('nav.settings')}</button>
    </div>
  {:else if acc && !acc.signedIn}
    <div class="card box signin">
      <div class="ms" aria-hidden="true"><i></i><i></i><i></i><i></i></div>
      {#if code}
        <p class="muted">{t('account.codeHint')}</p>
        <div class="code mono">{code.userCode}</div>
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
    <div class="grid">
      <div class="card viewer">
        <div class="who">
          <div class="name">{acc.name}</div>
          <div class="mono uuid">{acc.uuid.slice(0, 8)}…{acc.uuid.slice(-4)}</div>
        </div>

        {#if activeSkin}
          <div class="figure" class:slim={variant === 'slim'} style="--skin:url({activeSkin.url})" aria-label={t('account.skin')}>
            <div class="p head"></div>
            <div class="torso">
              <div class="p arm r"></div>
              <div class="p body"></div>
              <div class="p arm l"></div>
            </div>
            <div class="legs">
              <div class="p leg r"></div>
              <div class="p leg l"></div>
            </div>
          </div>
        {:else}
          <p class="faint">{t('account.defaultSkin')}</p>
        {/if}

        <div class="seg">
          <button class="seg-item" class:active={variant === 'classic'} onclick={() => (variant = 'classic')}>{t('account.classic')}</button>
          <button class="seg-item" class:active={variant === 'slim'} onclick={() => (variant = 'slim')}>{t('account.slim')}</button>
        </div>
        <div class="skin-actions">
          <button class="btn primary wide" disabled={busy} onclick={uploadSkin}>{t('account.uploadSkin')}</button>
          <button class="btn" disabled={busy} onclick={() => run(ResetSkin, t('account.skinDone'))}>{t('account.resetSkin')}</button>
        </div>
      </div>

      <div class="card side">
        <div class="linked">
          <div>
            <h3>{t('account.linked')}</h3>
            <p class="muted small">{acc.direct ? t('account.directNote') : t('account.bridgeNote')}</p>
          </div>
          <span class="tag ok">✓ {t('account.verified')}</span>
        </div>

        <div class="capes-head">
          <h3>{t('account.capes')}</h3>
          <p class="muted small">{acc.capes.length ? t('account.capesHint') : t('account.noCapes')}</p>
        </div>
        {#if acc.capes.length > 0}
          <div class="capes">
            {#each acc.capes as c (c.id)}
              <button class="cape" class:on={c.state === 'ACTIVE'} disabled={busy} onclick={() => run(() => SetCape(c.id))} title={c.alias}>
                <div class="cape-art" style="--cape:url({c.url})"></div>
                <span>{c.alias}</span>
              </button>
            {/each}
            <button class="cape" class:on={!activeCape} disabled={busy} onclick={() => run(() => SetCape(''))}>
              <div class="cape-art none"></div>
              <span>{t('account.noCape')}</span>
            </button>
          </div>
        {/if}
      </div>
    </div>
  {/if}
</section>

<style>
  .page { padding: 28px 32px; display: flex; flex-direction: column; gap: 24px; }
  header { display: flex; justify-content: space-between; align-items: center; gap: 16px; }
  .head-actions { display: flex; gap: 10px; }
  .box { padding: 24px; display: flex; flex-direction: column; gap: 14px; align-items: flex-start; max-width: 620px; border-radius: var(--radius-lg); }
  .box p { margin: 0; line-height: 1.55; }
  .signin { align-items: center; text-align: center; margin: 20px auto 0; }
  .ms { display: grid; grid-template-columns: 14px 14px; gap: 3px; margin-bottom: 4px; }
  .ms i { width: 14px; height: 14px; }
  .ms i:nth-child(1) { background: #f25022; }
  .ms i:nth-child(2) { background: #7fba00; }
  .ms i:nth-child(3) { background: #00a4ef; }
  .ms i:nth-child(4) { background: #ffb900; }
  .row { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; }
  .code { font-size: 30px; font-weight: 600; letter-spacing: 0.2em; color: var(--text); user-select: all; }
  .small { font-size: 12.5px; }

  .grid { display: grid; grid-template-columns: 320px 1fr; gap: 24px; align-items: start; }
  .viewer {
    padding: 24px; border-radius: var(--radius-lg); display: flex; flex-direction: column; align-items: center; gap: 16px;
    background-image: radial-gradient(circle at 50% 40%, rgba(124, 92, 255, 0.16), transparent 70%);
  }
  .who { text-align: center; }
  .name { font-size: 18px; font-weight: 700; }
  .uuid { font-size: 11px; color: var(--text-faint); }

  /* Front view of the player built from the skin texture (64x64), drawn 6x. */
  .figure {
    --s: 6px; display: flex; flex-direction: column; align-items: center; gap: 2px; margin: 8px 0;
    filter: drop-shadow(0 18px 20px rgba(0, 0, 0, 0.5));
    animation: idle 3.2s ease-in-out infinite;
  }
  @keyframes idle { 0%, 100% { transform: translateY(0); } 50% { transform: translateY(-4px); } }
  .p { background-image: var(--skin); background-size: calc(64 * var(--s)) calc(64 * var(--s)); image-rendering: pixelated; }
  .head { width: calc(8 * var(--s)); height: calc(8 * var(--s)); background-position: calc(-8 * var(--s)) calc(-8 * var(--s)); }
  .torso, .legs { display: flex; gap: 2px; }
  .body { width: calc(8 * var(--s)); height: calc(12 * var(--s)); background-position: calc(-20 * var(--s)) calc(-20 * var(--s)); }
  .arm { width: calc(4 * var(--s)); height: calc(12 * var(--s)); background-position: calc(-44 * var(--s)) calc(-20 * var(--s)); }
  .slim .arm { width: calc(3 * var(--s)); }
  .arm.l, .leg.l { transform: scaleX(-1); }
  .leg { width: calc(4 * var(--s)); height: calc(12 * var(--s)); background-position: calc(-4 * var(--s)) calc(-20 * var(--s)); }

  .skin-actions { display: flex; gap: 8px; width: 100%; }
  .wide { flex: 1; }

  .side { padding: 24px; border-radius: var(--radius-lg); display: flex; flex-direction: column; gap: 6px; }
  .side h3 { font-size: 15px; font-weight: 700; }
  .side p { margin: 2px 0 0; }
  .linked { display: flex; justify-content: space-between; align-items: flex-start; gap: 12px; padding-bottom: 20px; margin-bottom: 14px; border-bottom: 1px solid var(--border-default); }
  .capes { display: grid; grid-template-columns: repeat(auto-fill, minmax(120px, 1fr)); gap: 12px; margin-top: 12px; }
  .cape {
    display: flex; flex-direction: column; align-items: center; gap: 10px; padding: 14px;
    background: var(--bg-app); border: 1px solid var(--border-default); border-radius: var(--radius);
    font-size: 12px; font-weight: 600; color: var(--text-dim); cursor: pointer;
    transition: border-color 150ms, background 150ms, transform 200ms var(--ease-spring);
  }
  .cape:hover:not(:disabled) { border-color: var(--border-strong); transform: translateY(-2px); }
  .cape.on { border-color: var(--brand); background: var(--brand-subtle); color: var(--text); }
  .cape span { text-align: center; }
  /* The cape's back is the 10x16 area at (1,1) of the 64x32 texture, drawn 3.5x. */
  .cape-art {
    width: 35px; height: 56px; border-radius: 3px; image-rendering: pixelated;
    background-image: var(--cape); background-size: 224px 112px; background-position: -3.5px -3.5px;
  }
  .cape-art.none { border: 1px dashed var(--border-strong); background: none; }
</style>
