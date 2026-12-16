<script lang="ts">
  import { t } from '../lib/i18n'
  import { toast, ui } from '../lib/state.svelte'
  import { ListAccounts, SwitchAccount } from '../../wailsjs/go/main/App'
  import type { main } from '../../wailsjs/go/models'

  /** Bottom-left account card: shows who plays, and switches between saved accounts. */
  let { acc }: { acc: main.AccountInfo | null } = $props()

  let open = $state(false)
  let accounts: main.AccountSummary[] = $state([])
  let switching = $state('')

  const activeSkin = $derived(acc?.skins.find((s) => s.state === 'ACTIVE')?.url ?? '')

  async function toggle() {
    if (!acc?.signedIn) {
      ui.view = 'account'
      return
    }
    open = !open
    if (open) accounts = (await ListAccounts()) ?? []
  }

  async function pick(a: main.AccountSummary) {
    if (a.active) {
      open = false
      return
    }
    switching = a.uuid
    try {
      await SwitchAccount(a.uuid)
      ui.accountRev++
      toast(t('account.switched', { name: a.name }), 'ok')
      open = false
    } catch (e) {
      toast(String(e), 'err')
    } finally {
      switching = ''
    }
  }

  function addAccount() {
    open = false
    ui.addAccount = true
    ui.view = 'account'
    ui.accountRev++
  }

  function manage() {
    open = false
    ui.view = 'account'
  }
</script>

<div class="switcher">
  {#if open}
    <div class="pop-menu pop" role="menu">
      <div class="menu-title">{t('account.accounts')}</div>
      {#each accounts as a (a.uuid)}
        <button class="acc" class:active={a.active} role="menuitem" disabled={!!switching} onclick={() => pick(a)}>
          {#if a.skinUrl}
            <div class="head face" style:background-image="url({a.skinUrl})"></div>
          {:else}
            <div class="head blank" aria-hidden="true"><i></i></div>
          {/if}
          <span class="aname">{a.name}</span>
          {#if a.active}
            <svg class="tick" viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12.5l4.5 4.5L19 7.5" /></svg>
          {:else if switching === a.uuid}
            <span class="spin"></span>
          {/if}
        </button>
      {/each}
      <div class="sep"></div>
      <button class="item" role="menuitem" onclick={addAccount}>
        <span class="plus">+</span>{t('account.addAccount')}
      </button>
      <button class="item" role="menuitem" onclick={manage}>
        <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="8" r="4" /><path d="M4 21c1.5-4 4.5-6 8-6s6.5 2 8 6" /></svg>
        {t('account.manage')}
      </button>
    </div>
  {/if}

  <button class="profile" class:open onclick={toggle} aria-haspopup={acc?.signedIn ? 'menu' : undefined} aria-expanded={open}>
    {#if acc?.signedIn}
      {#if activeSkin}
        <!-- The face is the 8x8 square at (8,8) of the 64x64 skin, scaled 4x. -->
        <div class="head face" style:background-image="url({activeSkin})"></div>
      {:else}
        <div class="head blank" aria-hidden="true"><i></i></div>
      {/if}
      <div class="who"><span class="pname">{acc.name}</span></div>
      <svg class="chev" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M7 14l5-5 5 5" /></svg>
    {:else}
      <div class="head blank" aria-hidden="true"><i></i></div>
      <div class="who">
        <span class="pname">{t('account.guest')}</span>
        <span class="pstate">{t('account.signInShort')}</span>
      </div>
    {/if}
  </button>
</div>

<svelte:window onclick={(e) => { if (open && !(e.target as HTMLElement).closest('.switcher')) open = false }} onkeydown={(e) => { if (e.key === 'Escape') open = false }} />

<style>
  .switcher { position: relative; }
  .profile {
    width: 100%; display: flex; align-items: center; gap: 10px; padding: 10px; text-align: left; cursor: pointer;
    background: var(--bg-surface); border: 1px solid var(--border-subtle); border-radius: var(--radius); color: var(--text);
    transition: border-color 150ms, background 150ms;
  }
  .profile:hover, .profile.open { border-color: var(--border-default); background: var(--bg-surface-hover); }
  .chev { margin-left: auto; color: var(--text-faint); transition: transform 200ms var(--ease-out); flex-shrink: 0; }
  .profile.open .chev { transform: rotate(180deg); }
  .head { width: 32px; height: 32px; border-radius: 6px; image-rendering: pixelated; flex-shrink: 0; }
  .head.face { background-size: 256px 256px; background-position: -32px -32px; background-repeat: no-repeat; }
  .head.blank { position: relative; overflow: hidden; background: #e0a986; }
  .head.blank::before { content: ''; position: absolute; top: 0; left: 0; right: 0; height: 9px; background: #2c221e; }
  .head.blank i { position: absolute; top: 14px; left: 6px; width: 5px; height: 5px; background: #1e1b4b; box-shadow: 15px 0 0 #1e1b4b; }
  .who { display: flex; flex-direction: column; min-width: 0; line-height: 1.3; }
  .pname { font-size: 13px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .pstate { font-size: 11px; color: var(--brand-light); }

  .pop-menu {
    position: absolute; bottom: calc(100% + 8px); left: 0; right: 0; z-index: 50; display: flex; flex-direction: column;
    padding: 5px; background: var(--bg-elevated); border: 1px solid var(--border-default); border-radius: var(--radius);
    box-shadow: var(--shadow-modal);
  }
  .menu-title { padding: 7px 10px 5px; font-size: 10.5px; font-weight: 700; text-transform: uppercase; letter-spacing: 0.06em; color: var(--text-faint); }
  .acc, .item {
    display: flex; align-items: center; gap: 10px; padding: 7px 8px; border: none; background: none; border-radius: var(--radius-sm);
    cursor: pointer; text-align: left; color: var(--text); font-size: 13px;
  }
  .acc:hover:not(:disabled), .item:hover { background: var(--bg-surface-hover); }
  .acc .head { width: 26px; height: 26px; border-radius: 5px; }
  .acc .head.face { background-size: 208px 208px; background-position: -26px -26px; }
  .acc .head.blank i { top: 11px; left: 5px; width: 4px; height: 4px; box-shadow: 12px 0 0 #1e1b4b; }
  .acc .head.blank::before { height: 7px; }
  .aname { flex: 1; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .acc.active .aname { color: var(--text); }
  .tick { color: var(--success); flex-shrink: 0; }
  .item { color: var(--text-dim); font-weight: 600; font-size: 12.5px; padding: 8px 10px; }
  .item:hover { color: var(--text); }
  .plus { width: 14px; text-align: center; font-size: 16px; line-height: 1; color: var(--brand-light); }
  .sep { height: 1px; background: var(--border-subtle); margin: 4px 6px; }
  .spin { width: 13px; height: 13px; border-radius: 50%; border: 2px solid var(--border-strong); border-top-color: var(--brand); animation: spin 0.8s linear infinite; }
  @keyframes spin { to { transform: rotate(360deg); } }
</style>
