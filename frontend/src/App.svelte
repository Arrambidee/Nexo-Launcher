<script lang="ts">
  import logo from './assets/logo.svg'
  import logoDark from './assets/logo-dark.svg'
  import logoBside from './assets/logo-bside.svg'
  import { t, type StringKey } from './lib/i18n'
  import { jobText } from './lib/gotext'
  import Instances from './views/Instances.svelte'
  import Browse from './views/Browse.svelte'
  import Settings from './views/Settings.svelte'
  import Account from './views/Account.svelte'
  import { onMount } from 'svelte'
  import { fade, fly } from 'svelte/transition'
  import { backOut } from 'svelte/easing'
  import { loadGameArt, look, ms } from './lib/look.svelte'
  import Tip from './components/Tip.svelte'
  import Modal from './components/Modal.svelte'
  import AccountSwitcher from './components/AccountSwitcher.svelte'
  import TextMenu from './components/TextMenu.svelte'
  import BlockedList from './components/BlockedList.svelte'
  import { GetAccount, GetAppInfo, OpenURL } from '../wailsjs/go/main/App'
  import type { main } from '../wailsjs/go/models'
  import { ui, startEvents, refreshInstances, openInstance, type View } from './lib/state.svelte'
  import { onKeyNav, onMouseNav, trackNav } from './lib/history.svelte'

  let acc = $state<main.AccountInfo | null>(null)
  let version = $state('')

  onMount(() => {
    startEvents()
    loadGameArt()
    GetAppInfo().then((i) => (version = i.version)).catch(() => {})
    refreshInstances()
  })

  // Remember each screen for the mouse back/forward buttons.
  $effect(trackNav)

  // Refresh the profile card whenever the page changes (sign-in happens on the Account page).
  $effect(() => {
    void ui.view
    void ui.accountRev
    GetAccount().then((a) => (acc = a)).catch(() => {})
  })

  /** First running job, shown as a small card at the bottom of the sidebar. */
  const running = $derived(Object.values(ui.jobs).find((j) => j.state === 'running'))
  const runningPct = $derived(running && running.total > 0 ? Math.round((running.done / running.total) * 100) : null)
  const runningName = $derived(running ? (ui.instances.find((i) => i.id === running.instanceId)?.name ?? running.title) : '')

  const nav: { id: View; key: 'nav.instances' | 'nav.browse' | 'nav.account' | 'nav.settings'; icon: string }[] = [
    { id: 'instances', key: 'nav.instances', icon: 'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z' },
    { id: 'browse', key: 'nav.browse', icon: 'M10 3a7 7 0 1 1 0 14a7 7 0 0 1 0-14zM15.5 15.5L21 21' },
    { id: 'account', key: 'nav.account', icon: 'M12 3a4 4 0 1 1 0 8a4 4 0 0 1 0-8zM4 21c0-4 4-6 8-6s8 2 8 6' },
    { id: 'settings', key: 'nav.settings', icon: 'M4 6h10M18 6h2M4 12h4M12 12h8M4 18h12M20 18h0M14 4v4M8 10v4M16 16v4' },
  ]
</script>

<div class="shell">
  <div class="grass" aria-hidden="true"></div>
  <aside class="sidebar">
    <div class="brand">
      <img src={{ workshop: logo, dark: logoDark, bside: logoBside }[look.theme]} alt="" width="48" height="48" />
      <span class="wordmark">Nexo</span>
    </div>

    <nav>
      {#each nav as item}
        <button class="nav-item" class:active={ui.view === item.id} onclick={() => (item.id === 'instances' ? openInstance('') : (ui.view = item.id))}>
          <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
            <path d={item.icon} />
          </svg>
          <span>{t(item.key)}</span>
        </button>
      {/each}
    </nav>

    <div class="bottom">
      {#if running}
        <button class="task" in:fly|global={{ y: 10, duration: ms(260) }} onclick={() => running && openInstance(running.instanceId)}>
          <div class="task-head">
            <span class="task-name">{runningName}</span>
            {#if runningPct !== null}<span class="mono pct">{runningPct}%</span>{/if}
          </div>
          <div class="task-stage">{running.stage ? t(`stage.${running.stage}` as StringKey) : jobText(running.title)}</div>
          <div class="xp" class:wait={runningPct === null}><i style:width={runningPct === null ? null : `${runningPct}%`}></i></div>
        </button>
      {/if}

      <AccountSwitcher {acc} />
      {#if version}<span class="ver mono" title="Nexo v{version}">v{version}</span>{/if}
    </div>
  </aside>

  <main class="content">
    {#key ui.view}
    <div class="enter">
    {#if ui.view === 'instances'}
      <Instances />
    {:else if ui.view === 'browse'}
      <Browse />
    {:else if ui.view === 'account'}
      <Account />
    {:else}
      <Settings />
    {/if}
    </div>
    {/key}
  </main>
</div>

<svelte:window onmousedown={onMouseNav} onmouseup={onMouseNav} onkeydown={onKeyNav} />

{#if ui.manual}
  {@const m = ui.manual}
  <Modal title={t('pack.manualTitle', { name: m.title })} onclose={() => (ui.manual = null)}>
    <BlockedList items={m.items} instanceId={m.instanceId} />
  </Modal>
{/if}

{#if ui.confirm}
  {@const c = ui.confirm}
  <Modal title={t('common.confirm')} onclose={() => c.resolve(false)} width={440} danger={c.danger}>
    <p class="confirm-text">{c.text}</p>
    <div class="confirm-actions">
      <button class="btn" onclick={() => c.resolve(false)}>{t('common.cancel')}</button>
      <button class="btn" class:primary={!c.danger} class:danger={c.danger} onclick={() => c.resolve(true)}>{t('common.ok')}</button>
    </div>
  </Modal>
{/if}

{#if ui.toast}
  {#key ui.toast}
    <div class="toast {ui.toast.kind}" role="status" in:fly|global={{ x: 60, duration: ms(340), easing: backOut }} out:fade|global={{ duration: ms(160) }}>
      <span class="ticon">
        {#if ui.toast.kind === 'ok'}<svg viewBox="0 0 24 24" width="17" height="17" fill="none" stroke="currentColor" stroke-width="3.4"><path d="M5 12.5l4.5 4.5L19 7.5" /></svg>
        {:else}{ui.toast.kind === 'err' ? '!' : 'i'}{/if}
      </span>
      <span>{ui.toast.text}</span>
    </div>
  {/key}
{/if}

<TextMenu />
<Tip />

<style>
  .shell { position: relative; display: grid; grid-template-columns: 228px 1fr; height: 100%; background: var(--ground); background-color: var(--bg-app); image-rendering: pixelated; }

  .sidebar { display: flex; flex-direction: column; min-height: 0; padding: 30px 14px 14px; background: var(--wall); background-color: var(--bg-sidebar); box-shadow: inset -2px 0 0 var(--edge), inset -4px 0 0 rgba(var(--tint), 0.07); }

  .brand { display: flex; align-items: center; gap: 12px; padding: 0 4px 22px; }
  .wordmark { font-family: var(--font-title); font-size: 38px; font-weight: 400; line-height: 1; text-shadow: var(--title-shadow); }

  nav { display: flex; flex-direction: column; gap: 8px; }

  .nav-item { display: flex; align-items: center; gap: 12px; min-height: 42px; padding: 6px 12px; border: none; background: rgba(var(--nav-shade), 0.62); box-shadow: var(--slot); color: var(--text-dim); font-size: 14.5px; font-weight: 500; text-align: left; cursor: pointer; transition: background 140ms, color 140ms, padding 200ms var(--ease-spring); }
  .nav-item:hover { color: var(--text); background: rgba(var(--nav-shade), 0.8); padding-left: 16px; }
  .nav-item.active { color: var(--text); background: var(--bg-canvas); box-shadow: var(--frame-gold); animation: settle 0.24s var(--ease-spring); }
  .nav-item svg { flex-shrink: 0; transition: transform 200ms var(--ease-spring); }
  .nav-item.active svg { color: var(--brand); }
  .nav-item:active { transform: scale(0.98); }

  .bottom { margin-top: auto; display: flex; flex-direction: column; gap: 14px; }
  .ver { margin: -6px 0 -4px 2px; font-size: 12px; color: var(--text-dim); opacity: 0.8; }

  .task { text-align: left; cursor: pointer; border: none; background: var(--bg-surface); box-shadow: var(--frame), var(--bevel); padding: 12px; display: flex; flex-direction: column; gap: 6px; }
  .task:hover { background: var(--bg-surface-hover); }
  .task-head { display: flex; justify-content: space-between; gap: 8px; font-size: 12px; font-weight: 600; }
  .task-name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .pct { color: var(--success); }
  .task-stage { font-size: 12px; color: var(--text-faint); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .content { overflow: auto; min-width: 0; scrollbar-gutter: stable; }

  .toast { position: fixed; right: 26px; bottom: 24px; z-index: 60; max-width: 460px; display: flex; align-items: center; gap: 14px; padding: 12px 18px 13px 12px; background: var(--bg-canvas); box-shadow: var(--frame), inset 0 0 0 2px var(--line), var(--drop); font-size: 13.5px; user-select: text; }
  .ticon { display: grid; place-items: center; width: 30px; height: 30px; flex-shrink: 0; background: var(--bg-elevated); box-shadow: var(--slot); font-family: var(--font-title); font-weight: 400; font-size: 23px; color: var(--brand-light); }
  .toast.ok .ticon { color: var(--success); }
  .toast.err { box-shadow: var(--frame), inset 0 0 0 2px var(--danger), var(--drop); }
  .toast.err .ticon { color: var(--danger-text); }

  .confirm-text { margin: 0 0 20px; color: var(--text-dim); line-height: 1.55; font-size: 14px; }
  .confirm-actions { display: flex; justify-content: flex-end; gap: 10px; }
  .grass { position: absolute; inset: 0 0 auto; height: 18px; z-index: 5; pointer-events: none; background: var(--fringe); image-rendering: pixelated; }
  .nav-item:hover svg { transform: scale(1.14); }
  :global([data-theme='dark']) .grass { filter: grayscale(1) brightness(0.36); }
</style>
