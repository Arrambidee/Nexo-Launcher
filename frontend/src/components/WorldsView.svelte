<script lang="ts">
  import { onMount } from 'svelte'
  import { t, getLanguage, type StringKey } from '../lib/i18n'
  import { ago } from '../lib/format'
  import { ui, toast, ask, jobFor } from '../lib/state.svelte'
  import SourceBadge from './SourceBadge.svelte'
  import { JoinServer, ListServers, ListWorlds, OpenURL, OpenWorldFolder, PlayWorld, RemoveDatapack } from '../../wailsjs/go/main/App'
  import type { instance, worlds } from '../../wailsjs/go/models'

  let { inst }: { inst: instance.Instance } = $props()

  let list: worlds.World[] = $state([])
  let servers: worlds.Server[] = $state([])
  let loaded = $state(false)
  let address = $state('')
  /** World whose data packs are unfolded. */
  let open: string = $state('')

  const busy = $derived(!!jobFor(inst.id))
  const playing = $derived(ui.running.includes(inst.id))

  async function load() {
    try {
      ;[list, servers] = await Promise.all([ListWorlds(inst.id), ListServers(inst.id)])
      list ??= []
      servers ??= []
    } catch (e) {
      toast(String(e), 'err')
    } finally {
      loaded = true
    }
  }

  async function playWorld(w: worlds.World) {
    try {
      await PlayWorld(inst.id, w.folder)
      toast(t('worlds.starting', { name: w.name }), 'info')
    } catch (e) {
      toast(String(e), 'err')
    }
  }

  async function join(addr: string, name = addr) {
    if (!addr.trim()) return
    try {
      await JoinServer(inst.id, addr.trim())
      toast(t('worlds.joining', { name }), 'info')
    } catch (e) {
      toast(String(e), 'err')
    }
  }

  async function remove(w: worlds.World, d: worlds.Datapack) {
    if (!(await ask(t('worlds.removeConfirm', { name: d.title, world: w.name })))) return
    try {
      await RemoveDatapack(inst.id, w.folder, d.fileName)
      await load()
    } catch (e) {
      toast(String(e), 'err')
    }
  }

  function addDatapacks(w: worlds.World) {
    ui.browseType = 'datapack'
    ui.browseWorld = w.folder
    ui.returnTo = inst.id
    ui.selected = inst.id
    ui.view = 'browse'
  }

  function link(url: string, e: Event) {
    e.preventDefault()
    OpenURL(url)
  }

  onMount(load)
</script>

<div class="wrap">
  <section class="card server">
    <div class="head">
      <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><rect x="3" y="4" width="18" height="7" rx="2" /><rect x="3" y="13" width="18" height="7" rx="2" /><path d="M7 7.5h.01M7 16.5h.01" /></svg>
      <h3>{t('worlds.server')}</h3>
    </div>
    <form class="join" onsubmit={(e) => { e.preventDefault(); join(address) }}>
      <input class="input mono" placeholder={t('worlds.serverPlaceholder')} bind:value={address} spellcheck="false" />
      <button class="btn primary" type="submit" disabled={busy || playing || !address.trim()}>{t('worlds.join')}</button>
    </form>
    {#if servers.length > 0}
      <div class="label">{t('worlds.saved')}</div>
      <div class="servers">
        {#each servers as s}
          <div class="srv">
            {#if s.icon}<img src={s.icon} alt="" />{:else}<div class="ph">{(s.name || s.address).slice(0, 1)}</div>{/if}
            <div class="srv-text">
              <div class="name">{s.name || s.address}</div>
              <div class="mono faint">{s.address}</div>
            </div>
            <button class="btn small" disabled={busy || playing} onclick={() => join(s.address, s.name || s.address)}>{t('worlds.join')}</button>
          </div>
        {/each}
      </div>
    {/if}
  </section>

  <div class="label big">{t('worlds.worlds')}</div>
  {#if loaded && list.length === 0}
    <div class="card empty-state"><p>{t('worlds.none')}</p></div>
  {/if}
  <div class="worlds">
    {#each list as w, idx (w.folder)}
      <div class="card world rise" style="--i:{idx}">
        <div class="row">
          {#if w.icon}<img class="icon" src={w.icon} alt="" />{:else}<div class="icon ph">{w.name.slice(0, 1)}</div>{/if}
          <div class="text">
            <div class="name">{w.name}</div>
            <div class="meta">
              <span class="tag">{w.hardcore ? t('worlds.hardcore') : t(`worlds.mode.${w.mode}` as StringKey)}</span>
              {#if w.version}<span class="tag version">{w.version}</span>{/if}
              {#if w.lastPlayed}<span class="faint">{t('worlds.lastPlayed', { when: ago(w.lastPlayed, getLanguage()) })}</span>{/if}
            </div>
          </div>
          <div class="actions">
            <button class="btn" class:active={open === w.folder} onclick={() => (open = open === w.folder ? '' : w.folder)}>
              {t('worlds.datapacks')} <span class="n">{w.datapacks.length}</span>
            </button>
            <button class="btn play" disabled={busy || playing} onclick={() => playWorld(w)}>
              <svg viewBox="0 0 24 24" width="13" height="13" fill="currentColor"><path d="M7 4.5v15l13-7.5z" /></svg>
              {t('worlds.play')}
            </button>
          </div>
        </div>
        {#if open === w.folder}
          <div class="packs">
            {#if w.datapacks.length === 0}
              <p class="faint">{t('worlds.noDatapacks')}</p>
            {/if}
            {#each w.datapacks as d (d.fileName)}
              <div class="pack">
                {#if d.iconUrl}<img src={d.iconUrl} alt="" loading="lazy" />{:else}<div class="ph small">{d.title.slice(0, 1)}</div>{/if}
                <div class="pack-text">
                  {#if d.pageUrl}<a href={d.pageUrl} onclick={(e) => link(d.pageUrl!, e)}>{d.title}</a>{:else}<span>{d.title}</span>{/if}
                  {#if d.source !== 'manual'}<SourceBadge source={d.source} size={12} labeled />{/if}
                  <span class="faint">
                    {#if d.author}{t('common.by')} {d.author}{:else if d.source === 'manual'}{t('worlds.manual')}{/if}
                  </span>
                </div>
                <button class="icon-btn" onclick={() => remove(w, d)} title={t('content.remove')} aria-label={t('content.remove')}>
                  <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13" /></svg>
                </button>
              </div>
            {/each}
            <div class="pack-actions">
              <button class="btn small primary" onclick={() => addDatapacks(w)}>+ {t('worlds.addDatapacks')}</button>
              <button class="btn small ghost" onclick={() => OpenWorldFolder(inst.id, w.folder)}>{t('worlds.openFolder')}</button>
            </div>
          </div>
        {/if}
      </div>
    {/each}
  </div>
  <p class="tip">{t('worlds.quickHint')}</p>
</div>

<style>
  .wrap { display: flex; flex-direction: column; gap: 14px; }
  .server { padding: 16px; display: flex; flex-direction: column; gap: 12px; }
  .head { display: flex; align-items: center; gap: 8px; color: var(--text-dim); }
  .head h3 { margin: 0; font-size: 14px; color: var(--text); }
  .join { display: flex; gap: 8px; }
  .join .input { flex: 1; }
  .label { font-size: 11px; font-weight: 700; color: var(--text-faint); text-transform: uppercase; letter-spacing: 0.05em; }
  .label.big { margin-top: 6px; }
  .servers { display: flex; flex-direction: column; gap: 6px; }
  .srv { display: flex; align-items: center; gap: 10px; padding: 6px 8px; border-radius: var(--radius-sm); }
  .srv:hover { background: var(--bg-surface-hover); }
  .srv img, .srv .ph { width: 28px; height: 28px; border-radius: 6px; image-rendering: pixelated; }
  .srv-text { flex: 1; min-width: 0; }
  .srv-text .mono { font-size: 11px; }
  .ph { display: grid; place-items: center; background: var(--bg-elevated); color: var(--text-dim); font-weight: 700; text-transform: uppercase; }
  .worlds { display: flex; flex-direction: column; gap: 8px; }
  .world { padding: 12px 14px; }
  .row { display: flex; align-items: center; gap: 14px; }
  .icon { width: 48px; height: 48px; border-radius: 8px; image-rendering: pixelated; flex-shrink: 0; }
  .text { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 6px; }
  .name { font-weight: 700; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .meta { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; font-size: 12px; }
  .actions { display: flex; gap: 8px; flex-shrink: 0; }
  .actions .btn.active { border-color: rgba(124, 92, 255, 0.5); }
  .n { font-family: var(--font-mono); font-size: 11px; color: var(--text-dim); margin-left: 2px; }
  .play { background: var(--success); border-color: transparent; color: #06240f; font-weight: 700; }
  .play:hover:not(:disabled) { filter: brightness(1.08); }
  .packs { margin-top: 12px; padding-top: 10px; border-top: 1px solid var(--border-subtle); display: flex; flex-direction: column; gap: 4px; }
  .pack { display: flex; align-items: center; gap: 10px; padding: 5px 6px; border-radius: var(--radius-sm); }
  .pack:hover { background: var(--bg-surface-hover); }
  .pack img, .ph.small { width: 24px; height: 24px; border-radius: 5px; font-size: 11px; }
  .pack-text { flex: 1; min-width: 0; display: flex; align-items: center; gap: 8px; flex-wrap: wrap; font-size: 13px; }
  .pack-text a { color: var(--text); text-decoration: none; font-weight: 600; }
  .pack-text a:hover { color: var(--brand-hover); }
  .pack-text .faint { font-size: 12px; }
  .pack-actions { display: flex; gap: 8px; margin-top: 8px; }
  .icon-btn { background: none; border: none; color: var(--text-faint); cursor: pointer; padding: 6px; border-radius: var(--radius-sm); display: grid; }
  .icon-btn:hover { color: var(--danger-text); background: var(--danger-bg); }
  .empty-state { padding: 24px; }
  .tip { font-size: 12px; color: var(--text-faint); margin: 4px 0 0; }
</style>
