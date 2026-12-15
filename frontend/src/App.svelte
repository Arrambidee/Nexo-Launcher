<script lang="ts">
  import logo from './assets/logo.svg'
  import { t } from './lib/i18n'
  import Instances from './views/Instances.svelte'
  import Browse from './views/Browse.svelte'
  import Settings from './views/Settings.svelte'
  import Account from './views/Account.svelte'
  import { onMount } from 'svelte'
  import { fade, fly } from 'svelte/transition'
  import { backOut } from 'svelte/easing'
  import Modal from './components/Modal.svelte'
  import { OpenURL } from '../wailsjs/go/main/App'
  import { ui, startEvents, refreshInstances, openInstance, type View } from './lib/state.svelte'

  onMount(() => {
    startEvents()
    refreshInstances()
  })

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
      <img src={logo} alt="" width="34" height="34" />
      <span class="wordmark">NEXO</span>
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

    <div class="blocks" aria-hidden="true">
      <i></i><i></i><i class="g"></i><i></i><i class="o"></i>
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
  <Modal title={t('common.confirm')} onclose={() => c.resolve(false)} width={440}>
    <p class="confirm-text">{c.text}</p>
    <div class="confirm-actions">
      <button class="btn" onclick={() => c.resolve(false)}>{t('common.cancel')}</button>
      <button class="btn primary" class:danger-fill={c.danger} onclick={() => c.resolve(true)}>{t('common.ok')}</button>
    </div>
  </Modal>
{/if}

{#if ui.toast}
  {#key ui.toast}
    <div class="toast {ui.toast.kind}" role="status" in:fly|global={{ y: 24, duration: 320, easing: backOut }} out:fade|global={{ duration: 160 }}>{ui.toast.text}</div>
  {/key}
{/if}

<style>
  .shell {
    display: grid;
    grid-template-columns: 220px 1fr;
    height: 100%;
    gap: 0;
    position: relative;
    background: #000;
  }
  /* Soft color light behind the glass so the blur has something to show. */
  .shell::before {
    content: '';
    position: fixed;
    inset: 0;
    pointer-events: none;
    background:
      radial-gradient(600px 420px at 85% -5%, rgba(123, 47, 247, 0.22), transparent 70%),
      radial-gradient(520px 380px at 10% 105%, rgba(80, 40, 200, 0.14), transparent 70%),
      radial-gradient(400px 300px at 55% 60%, rgba(123, 47, 247, 0.05), transparent 70%);
  }

  .sidebar {
    position: relative;
    z-index: 1;
    display: flex;
    flex-direction: column;
    margin: 10px 0 10px 10px;
    padding: 16px 10px;
    border-radius: 20px;
    border: 1px solid var(--line);
    background: rgba(22, 22, 28, 0.55);
    backdrop-filter: var(--blur);
    -webkit-backdrop-filter: var(--blur);
  }

  .brand {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 4px 10px 22px;
  }
  .wordmark {
    font-family: var(--font-brand);
    font-size: 18px;
    letter-spacing: 0.22em;
  }

  nav { display: flex; flex-direction: column; gap: 3px; }

  .nav-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 9px 12px;
    border: none;
    border-radius: 11px;
    background: none;
    color: var(--text-dim);
    font-size: 14px;
    font-weight: 600;
    text-align: left;
    cursor: pointer;
    transition: background 0.15s, color 0.15s;
  }
  .nav-item:hover { color: var(--text); background: rgba(255, 255, 255, 0.06); }
  .nav-item.active {
    color: #fff;
    background: rgba(255, 255, 255, 0.12);
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.3);
  }
  .nav-item svg { transition: transform 0.3s var(--ease-spring), color 0.2s; }
  .nav-item:hover svg { transform: scale(1.08); }
  .nav-item.active svg { color: var(--violet-hi); transform: scale(1.1); }
  .nav-item:active { transform: scale(0.97); }

  .blocks {
    margin-top: auto;
    display: flex;
    gap: 4px;
    padding: 0 10px;
    opacity: 0.5;
  }
  .blocks i { width: 7px; height: 7px; border-radius: 2px; background: #2a2a33; }
  .blocks i.g { background: var(--modrinth); opacity: 0.6; }
  .blocks i.o { background: var(--curseforge); opacity: 0.6; }

  .content {
    position: relative;
    z-index: 1;
    overflow: auto;
  }
  .toast {
    position: fixed; right: 20px; bottom: 20px; z-index: 60; max-width: 440px;
    padding: 12px 16px; border-radius: 14px;
    background: var(--popup); backdrop-filter: var(--blur); -webkit-backdrop-filter: var(--blur);
    border: 1px solid var(--line-strong); box-shadow: 0 14px 40px rgba(0,0,0,.55); font-size: 13.5px;
    user-select: text;
  }
  .confirm-text { margin: 0 0 18px; color: var(--text-dim); line-height: 1.5; }
  .manual-list { margin: 0; padding-left: 18px; display: flex; flex-direction: column; gap: 10px; max-height: 50vh; overflow: auto; }
  .manual-list .faint { font-size: 12px; }
  .confirm-actions { display: flex; justify-content: flex-end; gap: 10px; }
  :global(.btn.primary.danger-fill) { background: #e0284f; box-shadow: 0 4px 18px rgba(224, 40, 79, 0.35); }
  .toast.ok { border-color: rgba(27, 217, 106, 0.45); }
  .toast.err { border-color: rgba(255, 92, 122, 0.55); }
</style>
