<script lang="ts">
  import { onMount } from 'svelte'
  import { t, type StringKey } from '../lib/i18n'
  import { ask, refreshInstances, toast } from '../lib/state.svelte'
  import { ApplyUpdates, CheckUpdates, ListBackups, OpenURL, RestoreBackup } from '../../wailsjs/go/main/App'
  import type { content, instance } from '../../wailsjs/go/models'
  import Modal from './Modal.svelte'

  let { inst, onclose }: { inst: instance.Instance; onclose: () => void } = $props()

  let loading = $state(true)
  let ups: content.Update[] = $state([])
  let picked: Record<string, boolean> = $state({})
  let backups: content.BackupInfo[] = $state([])
  let tab: 'updates' | 'backups' = $state('updates')

  const key = (u: content.Update) => u.type + '|' + u.fileName + '|' + u.platform
  const same = $derived(ups.filter((u) => !u.cross))
  const cross = $derived(ups.filter((u) => u.cross))
  const chosen = $derived(ups.filter((u) => picked[key(u)]))

  async function load() {
    loading = true
    try {
      ups = await CheckUpdates(inst.id)
      picked = {}
      for (const u of ups) if (!u.cross && u.allowed) picked[key(u)] = true
    } catch (e) {
      toast(String(e), 'err')
    } finally {
      loading = false
    }
    backups = await ListBackups(inst.id)
  }

  async function apply() {
    try {
      await ApplyUpdates(inst.id, chosen)
      onclose()
    } catch (e) {
      toast(String(e), 'err')
    }
  }

  async function restore(b: content.BackupInfo) {
    if (!(await ask(t('updates.restoreConfirm', { date: new Date(b.created).toLocaleString() })))) return
    try {
      await RestoreBackup(inst.id, b.name)
      await refreshInstances()
      toast(t('updates.restored'), 'ok')
      onclose()
    } catch (e) {
      toast(String(e), 'err')
    }
  }

  function open(url: string, e: Event) {
    e.preventDefault()
    if (url) OpenURL(url)
  }

  onMount(load)
</script>

<Modal title={t('updates.title') + ' · ' + inst.name} {onclose} width={640}>
  <div class="tabs">
    <button class="tab" class:active={tab === 'updates'} onclick={() => (tab = 'updates')}>{t('updates.tab')}</button>
    <button class="tab" class:active={tab === 'backups'} onclick={() => (tab = 'backups')}>{t('updates.backups')} <span class="n">{backups.length}</span></button>
  </div>

  {#if tab === 'updates'}
    {#if loading}
      <p class="muted">{t('updates.checking')}</p>
    {:else if ups.length === 0}
      <p class="muted">{t('updates.none')}</p>
    {:else}
      {#if same.length > 0}
        <div class="list">
          {#each same as u (key(u))}
            <label class="row" class:blocked={!u.allowed}>
              <input type="checkbox" bind:checked={picked[key(u)]} disabled={!u.allowed} />
              <div class="main">
                <div class="title"><a href={u.pageUrl} onclick={(e) => open(u.pageUrl, e)}>{u.title}</a> <span class="tag {u.platform}">{t(`browse.tag.${u.platform}` as StringKey)}</span></div>
                <div class="faint ver">{u.fromVersion || '?'} → <b>{u.toVersion}</b>{#if !u.allowed} · {t('updates.blocked')}{/if}</div>
              </div>
            </label>
          {/each}
        </div>
      {/if}
      {#if cross.length > 0}
        <h3 class="label">{t('updates.crossTitle')}</h3>
        <p class="faint small">{t('updates.crossHint')}</p>
        <div class="list">
          {#each cross as u (key(u))}
            <label class="row" class:blocked={!u.allowed}>
              <input type="checkbox" bind:checked={picked[key(u)]} disabled={!u.allowed} />
              <div class="main">
                <div class="title">{u.title} <span class="tag {u.source}">{t(`browse.tag.${u.source}` as StringKey)}</span> → <a href={u.pageUrl} onclick={(e) => open(u.pageUrl, e)}><span class="tag {u.platform}">{t(`browse.tag.${u.platform}` as StringKey)} ↗</span></a></div>
                <div class="faint ver">{u.fromVersion || '?'} → <b>{u.toVersion}</b>{#if !u.allowed} · {t('updates.blocked')}{/if}</div>
              </div>
            </label>
          {/each}
        </div>
      {/if}
      <p class="faint small">{t('updates.backupNote')}</p>
      <div class="actions">
        <button class="btn" onclick={load}>{t('updates.recheck')}</button>
        <button class="btn primary" onclick={apply} disabled={chosen.length === 0}>{t('updates.apply', { n: chosen.length })}</button>
      </div>
    {/if}
  {:else}
    {#if backups.length === 0}
      <p class="muted">{t('updates.noBackups')}</p>
    {:else}
      <div class="list">
        {#each backups as b (b.name)}
          <div class="row">
            <div class="main">
              <div class="title">{new Date(b.created).toLocaleString()}</div>
              <div class="faint ver">{(b.size / 1048576).toFixed(1)} MB</div>
            </div>
            <button class="btn small" onclick={() => restore(b)}>{t('updates.restore')}</button>
          </div>
        {/each}
      </div>
    {/if}
  {/if}
</Modal>

<style>
  .tabs { display: flex; gap: 6px; margin-bottom: 14px; }
  .tab {
    padding: 6px 12px; background: var(--bg-1); border: 1px solid var(--line-strong); border-radius: var(--radius);
    font-family: var(--font-label); font-size: 10px; letter-spacing: 0.12em; text-transform: uppercase; color: var(--text-dim); cursor: pointer;
  }
  .tab.active { background: var(--violet); color: #fff; border-color: var(--violet); }
  .n { opacity: 0.7; }
  .list { display: flex; flex-direction: column; border: 1px solid var(--line); border-radius: var(--radius); max-height: 44vh; overflow: auto; }
  .row { display: flex; gap: 12px; align-items: center; padding: 9px 12px; border-bottom: 1px solid var(--line); cursor: pointer; }
  .row:last-child { border-bottom: none; }
  .row.blocked { opacity: 0.6; }
  .main { flex: 1; min-width: 0; }
  .title { font-size: 13.5px; display: flex; gap: 6px; align-items: center; flex-wrap: wrap; }
  .title a { color: var(--text); font-weight: 600; }
  .ver { font-size: 12px; }
  h3.label { font-size: 11px; margin: 18px 0 4px; }
  .small { font-size: 12px; margin: 4px 0 10px; }
  .actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 12px; }
</style>
