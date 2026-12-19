<script lang="ts">
  import logo from './assets/logo.svg'
  import { t, type StringKey } from './lib/i18n'
  import Instances from './views/Instances.svelte'
  import Browse from './views/Browse.svelte'
  import Settings from './views/Settings.svelte'
  import Account from './views/Account.svelte'
  import { onMount } from 'svelte'
  import { fade, fly } from 'svelte/transition'
  import { backOut } from 'svelte/easing'
  import Modal from './components/Modal.svelte'
  import AccountSwitcher from './components/AccountSwitcher.svelte'
  import TextMenu from './components/TextMenu.svelte'
  import { GetAccount, GetAppInfo, OpenURL } from '../wailsjs/go/main/App'
  import type { main } from '../wailsjs/go/models'
  import { ui, startEvents, refreshInstances, openInstance, type View } from './lib/state.svelte'
  import { onKeyNav, onMouseNav, trackNav } from './lib/history.svelte'

  let acc = $state<main.AccountInfo | null>(null)
  let version = $state('')

  onMount(() => {
    startEvents()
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
  <aside class="sidebar">
    <div class="brand">
      <img src={logo} alt="" width="30" height="30" />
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
        <button class="task" in:fly|global={{ y: 10, duration: 260 }} onclick={() => running && openInstance(running.instanceId)}>
          <div class="task-head">
            <span class="task-name">{runningName}</span>
            {#if runningPct !== null}<span class="mono pct">{runningPct}%</span>{/if}
          </div>
          <div class="task-stage">{running.stage ? t(`stage.${running.stage}` as StringKey) : running.title}</div>
          <div class="track" class:indeterminate={runningPct === null}>
            <div class="fill" style:width={runningPct === null ? '35%' : `${runningPct}%`}></div>
          </div>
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
    <p class="confirm-text">{t('pack.manualHint')}</p>
    <ul class="manual-list">
      {#each m.items as it}
        <li>
          {#if it.url}<a href={it.url} onclick={(e) => { e.preventDefault(); OpenURL(it.url) }}>{it.title} ↗</a>{:else}<b>{it.title}</b>{/if}
          <div class="faint">{it.reason}</div>
        </li>
      {/each}
    </ul>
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
    <div class="toast {ui.toast.kind}" role="status" in:fly|global={{ y: 24, duration: 320, easing: backOut }} out:fade|global={{ duration: 160 }}>
      <span class="ticon">{ui.toast.kind === 'ok' ? '✓' : ui.toast.kind === 'err' ? '!' : 'i'}</span>
      <span>{ui.toast.text}</span>
    </div>
  {/key}
{/if}

<TextMenu />

<style>
  .shell {
    display: grid;
    grid-template-columns: 224px 1fr;
    height: 100%;
    background: var(--bg-app);
  }

  .sidebar {
    display: flex;
    flex-direction: column;
    padding: 16px 12px;
    background: var(--bg-sidebar);
    border-right: 1px solid var(--border-subtle);
    min-height: 0;
  }

  .brand { display: flex; align-items: center; gap: 10px; padding: 4px 8px 22px; }
  .wordmark { font-size: 19px; font-weight: 800; letter-spacing: -0.02em; }

  nav { display: flex; flex-direction: column; gap: 4px; }

  .nav-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 12px;
    border: none;
    border-radius: var(--radius-sm);
    background: none;
    color: var(--text-dim);
    font-size: 14px;
    font-weight: 500;
    text-align: left;
    cursor: pointer;
    transition: background 150ms var(--ease-out), color 150ms, box-shadow 200ms var(--ease-out);
  }
  .nav-item:hover { color: var(--text); background: var(--bg-surface); }
  .nav-item.active {
    color: var(--text);
    font-weight: 600;
    background: var(--brand-subtle);
    box-shadow: inset 3px 0 0 var(--brand);
  }
  .nav-item svg { transition: transform 0.3s var(--ease-spring), color 0.2s; }
  .nav-item:hover svg { transform: scale(1.08); }
  .nav-item.active svg { color: var(--brand-hover); }
  .nav-item:active { transform: scale(0.97); }

  .bottom { margin-top: auto; display: flex; flex-direction: column; gap: 12px; }
  .ver { margin: -6px 0 -6px 10px; font-size: 10px; color: var(--text-faint); opacity: 0.55; letter-spacing: 0.02em; user-select: none; }

  .task {
    text-align: left; cursor: pointer;
    background: var(--bg-surface); border: 1px solid var(--border-default); border-radius: var(--radius);
    padding: 12px; display: flex; flex-direction: column; gap: 4px;
  }
  .task:hover { border-color: var(--border-strong); }
  .task-head { display: flex; justify-content: space-between; gap: 8px; font-size: 12px; font-weight: 600; }
  .task-name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .pct { color: var(--brand-hover); font-size: 11px; }
  .task-stage { font-size: 11px; color: var(--text-faint); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .track { height: 6px; background: var(--bg-canvas); border-radius: 999px; overflow: hidden; margin-top: 4px; }
  .fill {
    height: 100%; border-radius: 999px; position: relative; overflow: hidden;
    background: linear-gradient(90deg, var(--brand), #a78bfa); transition: width 0.35s var(--ease-out);
  }
  .fill::after {
    content: ''; position: absolute; inset: 0;
    background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.35), transparent);
    animation: shimmer 1.6s linear infinite;
  }
  .indeterminate .fill { animation: slide 1.2s ease-in-out infinite; }
  @keyframes shimmer { from { transform: translateX(-100%); } to { transform: translateX(100%); } }
  @keyframes slide { 0% { margin-left: -35%; } 100% { margin-left: 100%; } }


  .content { overflow: auto; min-width: 0; }

  .toast {
    position: fixed; right: 24px; bottom: 20px; z-index: 60; max-width: 460px;
    display: flex; align-items: center; gap: 12px;
    padding: 12px 16px; border-radius: var(--radius);
    background: var(--bg-elevated); border: 1px solid var(--border-default); border-left: 4px solid var(--brand);
    box-shadow: var(--shadow-toast); font-size: 13px; user-select: text;
  }
  .ticon { font-weight: 800; font-size: 13px; color: var(--brand-hover); width: 14px; text-align: center; flex-shrink: 0; }
  .toast.ok { border-left-color: var(--success); }
  .toast.ok .ticon { color: var(--success); }
  .toast.err { border-left-color: var(--danger); }
  .toast.err .ticon { color: var(--danger); }

  .confirm-text { margin: 0 0 20px; color: var(--text-dim); line-height: 1.55; font-size: 13.5px; }
  .manual-list { margin: 0; padding-left: 18px; display: flex; flex-direction: column; gap: 10px; max-height: 50vh; overflow: auto; }
  .manual-list .faint { font-size: 12px; }
  .confirm-actions { display: flex; justify-content: flex-end; gap: 10px; }
</style>
