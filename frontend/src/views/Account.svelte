<script lang="ts">
  import { onDestroy, onMount, untrack } from 'svelte'
  import { t } from '../lib/i18n'
  import { ask, toast, ui } from '../lib/state.svelte'
  import SkinViewer from '../components/SkinViewer.svelte'
  import SkinThumb from '../components/SkinThumb.svelte'
  import Modal from '../components/Modal.svelte'
  import {
    AddSkinFile, CancelLogin, DeleteSkin, GetAccount, ListSkins, Logout, OpenURL, RefreshProfile, ResetSkin, SaveCurrentSkin,
    SetCape, StartLogin, UpdateSkin, UseSkin,
  } from '../../wailsjs/go/main/App'
  import { EventsOff, EventsOn } from '../../wailsjs/runtime/runtime'
  import type { auth, main } from '../../wailsjs/go/models'

  let acc = $state<main.AccountInfo | null>(null)
  let code = $state<auth.DeviceCode | null>(null)
  let busy = $state(false)
  let adding = $state(false)
  let viewer: SkinViewer | undefined = $state()

  const activeSkin = $derived(acc?.skins.find((s) => s.state === 'ACTIVE'))
  const activeCape = $derived(acc?.capes.find((c) => c.state === 'ACTIVE'))

  // Skin library: saved skins with a name and model; click one to wear it.
  let library: main.SkinEntry[] = $state([])
  let hovered = $state<main.SkinEntry | null>(null)
  let wearing = $state('') // id being uploaded
  let editing = $state<{ id: string; name: string; variant: string; isNew: boolean } | null>(null)
  let savedCurrent = false

  /** The big viewer shows the skin under the mouse, else the one worn now. */
  const preview = $derived(
    hovered
      ? { url: hovered.image, slim: hovered.variant === 'slim' }
      : activeSkin
        ? { url: activeSkin.url, slim: activeSkin.variant.toLowerCase() === 'slim' }
        : null,
  )

  async function load() {
    acc = await GetAccount()
    await loadLibrary()
  }

  async function loadLibrary() {
    if (!acc?.signedIn) return
    library = (await ListSkins()) ?? []
    // First visit: keep the skin worn now in the library so there is a way back to it.
    if (library.length === 0 && activeSkin && !savedCurrent) {
      savedCurrent = true
      try {
        await SaveCurrentSkin(t('account.currentSkin'))
        library = (await ListSkins()) ?? []
      } catch {
        /* offline: the library just starts empty */
      }
    }
  }

  async function wear(s: main.SkinEntry) {
    if (s.active || wearing) return
    wearing = s.id
    busy = true
    try {
      acc = await UseSkin(s.id)
      library = (await ListSkins()) ?? []
      toast(t('account.wearing', { name: s.name }), 'ok')
    } catch (e) {
      toast(String(e), 'err')
    } finally {
      wearing = ''
      busy = false
    }
  }

  async function addSkin() {
    try {
      const id = await AddSkinFile('classic')
      if (!id) return
      library = (await ListSkins()) ?? []
      const s = library.find((x) => x.id === id)
      if (s) editing = { id: s.id, name: s.name, variant: s.variant, isNew: true }
    } catch (e) {
      toast(String(e), 'err')
    }
  }

  async function saveEdit() {
    if (!editing) return
    const e = editing
    try {
      await UpdateSkin(e.id, e.name, e.variant)
      editing = null
      library = (await ListSkins()) ?? []
    } catch (err) {
      toast(String(err), 'err')
    }
  }

  async function deleteSkin() {
    if (!editing) return
    const e = editing
    if (!(await ask(t('account.deleteSkinConfirm', { name: e.name }), true))) return
    try {
      await DeleteSkin(e.id)
      editing = null
      library = (await ListSkins()) ?? []
    } catch (err) {
      toast(String(err), 'err')
    }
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
    adding = false
  }

  /** Signs in one more account; the one in use stays saved for the switcher. */
  function addAccount() {
    adding = true
    login()
  }

  async function logout() {
    if (!(await ask(t('account.logoutConfirm')))) return
    await Logout()
    ui.accountRev++
  }

  // Reload when the account changes (switcher in the sidebar), and start adding one if asked.
  $effect(() => {
    void ui.accountRev
    untrack(() => {
      load()
      if (ui.addAccount) {
        ui.addAccount = false
        addAccount()
      }
    })
  })

  onMount(() => {
    EventsOn('login', (ev: { state: string; error?: string; name?: string }) => {
      code = null
      adding = false
      if (ev.state === 'done') ui.accountRev++
      if (ev.state === 'done') toast(t('account.welcome', { name: ev.name ?? '' }), 'ok')
      else toast(ev.error ?? 'error', 'err')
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
        <button class="btn" disabled={busy || adding} onclick={addAccount}>+ {t('account.addAccount')}</button>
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
  {:else if acc && (!acc.signedIn || adding)}
    <div class="card box signin">
      {#if adding}<h3 class="adding">{t('account.addAccount')}</h3><p class="muted small">{t('account.addHint')}</p>{/if}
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

        {#if preview}
          <SkinViewer bind:this={viewer} url={preview.url} slim={preview.slim} scale={7} />
          <div class="view-btns">
            <button class="btn small ghost" onclick={() => viewer?.face(0)}>{t('account.front')}</button>
            <button class="btn small ghost" onclick={() => viewer?.face(180)}>{t('account.back')}</button>
            <button class="btn small ghost" onclick={() => viewer?.spin()}>{t('account.spin')}</button>
          </div>
          <p class="faint drag-hint">{t('account.dragHint')}</p>
        {:else}
          <p class="faint">{t('account.defaultSkin')}</p>
        {/if}

        <button class="btn small ghost reset" disabled={busy} onclick={() => run(ResetSkin, t('account.skinDone')).then(loadLibrary)}>{t('account.resetSkin')}</button>
      </div>

      <div class="card side">
        <div class="linked">
          <div>
            <h3>{t('account.linked')}</h3>
            <p class="muted small">{acc.direct ? t('account.directNote') : t('account.bridgeNote')}</p>
          </div>
          <span class="check-badge tip-left" data-tip={t('account.verifiedHint')}><svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12.5l4.5 4.5L19 7.5" /></svg></span>
        </div>

        <div class="section-head">
          <h3>{t('account.skins')}</h3>
          <p class="muted small">{t('account.skinsHint')}</p>
        </div>
        <div class="skins">
          {#each library as s (s.id)}
            <div class="skin" class:on={s.active} class:loading={wearing === s.id} role="group" onmouseenter={() => (hovered = s)} onmouseleave={() => (hovered = null)}>
              {#if s.active}<span class="check-badge in-use" data-tip={t('account.inUse')}><svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12.5l4.5 4.5L19 7.5" /></svg></span>{/if}
              <button class="skin-main" disabled={busy && wearing !== s.id} onclick={() => wear(s)} title={s.active ? t('account.inUse') : t('account.wearHint', { name: s.name })}>
                <SkinThumb url={s.image} slim={s.variant === 'slim'} scale={3} />
                <span class="sname">{s.name}</span>
                <span class="smeta">
                  <span class="mono">{s.variant === 'slim' ? t('account.slim') : t('account.classic')}</span>

                </span>
              </button>
              <button class="edit" onclick={() => (editing = { id: s.id, name: s.name, variant: s.variant, isNew: false })} title={t('account.editSkin')} aria-label={t('account.editSkin')}>
                <svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 20h4L19 9l-4-4L4 16zM14 6l4 4" /></svg>
              </button>
            </div>
          {/each}
          <button class="skin add" disabled={busy} onclick={addSkin}>
            <span class="plus">+</span>
            <span class="sname">{t('account.addSkin')}</span>
            <span class="smeta">PNG 64×64</span>
          </button>
        </div>

        <div class="divider"></div>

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

{#if editing}
  <Modal title={editing.isNew ? t('account.newSkin') : t('account.editSkin')} onclose={() => (editing = null)}>
    <form class="edit-form" onsubmit={(e) => { e.preventDefault(); saveEdit() }}>
      {#if library.find((x) => x.id === editing?.id)}
        {@const s = library.find((x) => x.id === editing?.id)!}
        <div class="edit-preview"><SkinThumb url={s.image} slim={editing.variant === 'slim'} scale={4} /></div>
      {/if}
      <label class="field">
        <span>{t('account.skinName')}</span>
        <!-- svelte-ignore a11y_autofocus -->
        <input class="input" bind:value={editing.name} maxlength="40" autofocus />
      </label>
      <div class="field">
        <span>{t('account.model')}</span>
        <div class="seg">
          <button type="button" class="seg-item" class:active={editing.variant === 'classic'} onclick={() => editing && (editing.variant = 'classic')}>{t('account.classic')}</button>
          <button type="button" class="seg-item" class:active={editing.variant === 'slim'} onclick={() => editing && (editing.variant = 'slim')}>{t('account.slim')}</button>
        </div>
      </div>
      <div class="edit-actions">
        <button type="button" class="btn danger" onclick={deleteSkin}>{t('account.deleteSkin')}</button>
        <span class="grow"></span>
        <button type="button" class="btn" onclick={() => (editing = null)}>{t('common.cancel')}</button>
        <button type="submit" class="btn primary">{t('common.save')}</button>
      </div>
    </form>
  </Modal>
{/if}

<style>
  .page { padding: 28px 32px; display: flex; flex-direction: column; gap: 24px; }
  header { display: flex; justify-content: space-between; align-items: center; gap: 16px; }
  .head-actions { display: flex; gap: 10px; }
  .box { padding: 24px; display: flex; flex-direction: column; gap: 14px; align-items: flex-start; max-width: 620px; border-radius: var(--radius-lg); }
  .box p { margin: 0; line-height: 1.55; }
  .signin { align-items: center; text-align: center; margin: 20px auto 0; }
  .adding { margin: 0; font-size: 15px; font-weight: 700; }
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

  .view-btns { display: flex; gap: 4px; margin-top: -6px; }
  .drag-hint { font-size: 11px; margin: -10px 0 0; }

  .reset { margin-top: -4px; color: var(--text-faint); }

  .section-head { margin-bottom: 4px; }
  .skins { display: grid; grid-template-columns: repeat(auto-fill, minmax(118px, 1fr)); gap: 12px; margin-top: 12px; }
  .skin { position: relative; }
  .skin-main, .skin.add {
    width: 100%; height: 100%; display: flex; flex-direction: column; align-items: center; gap: 8px; padding: 14px 10px 12px;
    background: var(--bg-app); border: 1px solid var(--border-default); border-radius: var(--radius);
    color: var(--text); cursor: pointer; transition: border-color 150ms, background 150ms, transform 200ms var(--ease-spring);
  }
  .skin-main:hover:not(:disabled), .skin.add:hover:not(:disabled) { border-color: var(--border-strong); transform: translateY(-2px); }
  .skin.on .skin-main { border-color: var(--brand); background: var(--brand-subtle); cursor: default; }
  .skin.loading .skin-main { animation: pulse 1s ease-in-out infinite; }
  @keyframes pulse { 50% { opacity: 0.55; } }
  .sname { font-size: 12.5px; font-weight: 600; text-align: center; max-width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .smeta { display: flex; gap: 6px; align-items: center; font-size: 10.5px; color: var(--text-faint); }
  .in-use { position: absolute; top: 6px; left: 6px; z-index: 2; width: 22px; height: 22px; }
  .edit {
    position: absolute; top: 6px; right: 6px; width: 26px; height: 26px; display: grid; place-items: center;
    border: 1px solid var(--border-default); border-radius: 7px; background: var(--bg-elevated); color: var(--text-dim);
    cursor: pointer; opacity: 0; transition: opacity 150ms;
  }
  .skin:hover .edit, .edit:focus-visible { opacity: 1; }
  .edit:hover { color: var(--text); border-color: var(--border-strong); }
  .skin.add { border-style: dashed; justify-content: center; color: var(--text-dim); min-height: 150px; }
  .plus { font-size: 30px; font-weight: 300; line-height: 1; color: var(--brand-light); }
  .divider { height: 1px; background: var(--border-default); margin: 22px 0 14px; }

  .edit-form { display: flex; flex-direction: column; gap: 16px; min-width: 340px; }
  .edit-preview { display: grid; place-items: center; padding: 14px; background: var(--bg-app); border-radius: var(--radius); }
  .field { display: flex; flex-direction: column; gap: 6px; font-size: 12px; font-weight: 600; color: var(--text-dim); }
  .edit-actions { display: flex; gap: 8px; align-items: center; margin-top: 4px; }
  .grow { flex: 1; }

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
