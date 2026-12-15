<script lang="ts">
  import logo from './assets/logo.svg'
  import { t } from './lib/i18n'
  import Instances from './views/Instances.svelte'
  import Browse from './views/Browse.svelte'
  import Settings from './views/Settings.svelte'
  import Account from './views/Account.svelte'
  import { onMount } from 'svelte'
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
          <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="square">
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
    {#if ui.view === 'instances'}
      <Instances />
    {:else if ui.view === 'browse'}
      <Browse />
    {:else if ui.view === 'account'}
      <Account />
    {:else}
      <Settings />
    {/if}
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
  <div class="toast {ui.toast.kind}" role="status">{ui.toast.text}</div>
{/if}

<style>
  .shell {
    display: grid;
    grid-template-columns: 210px 1fr;
    height: 100%;
  }

  .sidebar {
    display: flex;
    flex-direction: column;
    background: linear-gradient(180deg, #0c0330, #05010f);
    border-right: 1px solid var(--line);
    padding: 18px 12px;
  }

  .brand {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 4px 8px 22px;
  }
  .wordmark {
    font-family: var(--font-brand);
    font-size: 19px;
    letter-spacing: 0.22em;
  }

  nav { display: flex; flex-direction: column; gap: 4px; }

  .nav-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 12px;
    border: 1px solid transparent;
    border-radius: var(--radius);
    background: none;
    color: var(--text-dim);
    font-family: var(--font-label);
    font-size: 11.5px;
    font-weight: 600;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    text-align: left;
    cursor: pointer;
    position: relative;
  }
  .nav-item:hover { color: var(--text); background: rgba(123, 47, 247, 0.08); }
  .nav-item.active {
    color: var(--text);
    background: var(--violet-soft);
    border-color: rgba(154, 99, 255, 0.35);
  }
  .nav-item.active::before {
    content: '';
    position: absolute;
    left: -12px;
    top: 9px;
    bottom: 9px;
    width: 3px;
    background: var(--violet);
  }

  .blocks {
    margin-top: auto;
    display: flex;
    gap: 4px;
    padding: 0 8px;
    opacity: 0.6;
  }
  .blocks i { width: 8px; height: 8px; background: #2c1475; }
  .blocks i.g { background: var(--modrinth); opacity: 0.6; }
  .blocks i.o { background: var(--curseforge); opacity: 0.6; }

  .content {
    position: relative;
    overflow: auto;
    background:
      linear-gradient(rgba(255, 255, 255, 0.012) 1px, transparent 1px) 0 0 / 32px 32px,
      linear-gradient(90deg, rgba(255, 255, 255, 0.012) 1px, transparent 1px) 0 0 / 32px 32px,
      radial-gradient(ellipse at 70% -10%, rgba(123, 47, 247, 0.12), transparent 55%),
      var(--bg-0);
  }
  .toast {
    position: fixed; right: 20px; bottom: 20px; z-index: 60; max-width: 440px;
    padding: 11px 16px; border-radius: var(--radius); background: var(--bg-3);
    border: 1px solid var(--line-strong); box-shadow: 0 10px 30px rgba(0,0,0,.45); font-size: 13px;
    user-select: text;
  }
  .confirm-text { margin: 0 0 18px; color: var(--text-dim); line-height: 1.5; }
  .manual-list { margin: 0; padding-left: 18px; display: flex; flex-direction: column; gap: 10px; max-height: 50vh; overflow: auto; }
  .manual-list .faint { font-size: 12px; }
  .confirm-actions { display: flex; justify-content: flex-end; gap: 10px; }
  :global(.btn.primary.danger-fill) { background: #c4234a; border-color: #c4234a; }
  .toast.ok { border-color: rgba(27, 217, 106, 0.5); }
  .toast.err { border-color: rgba(255, 85, 119, 0.6); }
</style>
