<script lang="ts">
  import { onMount } from 'svelte'
  import { t, type StringKey } from '../lib/i18n'
  import { loaderLabel } from '../lib/format'
  import { ui, refreshInstances, jobFor } from '../lib/state.svelte'
  import CreateInstance from '../components/CreateInstance.svelte'
  import InstanceDetail from '../components/InstanceDetail.svelte'
  import ImportPack from '../components/ImportPack.svelte'
  import ShareCode from '../components/ShareCode.svelte'
  import { exportInstance } from '../lib/export'
  import InstanceArt from '../components/InstanceArt.svelte'
  import { ask, toast } from '../lib/state.svelte'
  import { DeleteInstance, OpenInstanceFolder } from '../../wailsjs/go/main/App'
  import type { instance } from '../../wailsjs/go/models'

  let creating = $state(false)
  let importing = $state(false)
  let configuring: instance.Instance | null = $state(null)
  let sharing: instance.Instance | null = $state(null)
  /** Right-click menu on an instance card. */
  let menu: { inst: instance.Instance; x: number; y: number } | null = $state(null)
  const current = $derived(ui.instances.find((i) => i.id === ui.selected))

  async function remove(inst: instance.Instance) {
    menu = null
    if (!(await ask(t('instances.deleteConfirm', { name: inst.name })))) return
    try {
      await DeleteInstance(inst.id)
      await refreshInstances()
    } catch (e) {
      toast(String(e), 'err')
    }
  }

  onMount(refreshInstances)
</script>

{#if current}
  {#key current.id}
    <InstanceDetail inst={current} onback={() => (ui.selected = '')} />
  {/key}
{:else}
  <section class="page enter">
    <header>
      <div>
        <h1 class="heading">{t('instances.title')}</h1>
        {#if ui.instances.length > 0}<p class="subheading">{t('instances.subtitle', { n: ui.instances.length })}</p>{/if}
      </div>
      <div class="head-actions">
        <button class="btn" onclick={() => (importing = true)}>
          <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 4v11M7 10l5 5 5-5M5 20h14" /></svg>
          {t('pack.import')}
        </button>
        <button class="btn primary" onclick={() => (creating = true)}>+ {t('instances.new')}</button>
      </div>
    </header>

    {#if ui.instances.length === 0}
      <div class="card empty-state">
        <div class="ring">
          <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z" /></svg>
        </div>
        <h3>{t('instances.empty')}</h3>
        <p>{t('instances.emptyHint')}</p>
        <button class="btn primary" onclick={() => (creating = true)}>+ {t('instances.new')}</button>
      </div>
    {:else}
      <div class="grid">
        {#each ui.instances as inst, idx (inst.id)}
          {@const job = jobFor(inst.id)}
          {@const pct = job && job.total > 0 ? Math.round((job.done / job.total) * 100) : null}
          {@const playing = ui.running.includes(inst.id)}
          <button
            class="tile card rise"
            style="--i:{idx}"
            onclick={() => (ui.selected = inst.id)}
            oncontextmenu={(e) => { e.preventDefault(); menu = { inst, x: e.clientX, y: e.clientY } }}
          >
            <div class="pic">
              <InstanceArt {inst} />
              <span
                class="status-dot status"
                class:play={playing}
                class:work={!playing && !!job}
                class:ok={!playing && !job && inst.ready}
                data-tip={playing
                  ? t('instances.playing')
                  : job
                    ? `${job.stage ? t(`stage.${job.stage}` as StringKey) : job.title}${pct !== null ? ` · ${pct}%` : ''}`
                    : inst.ready
                      ? t('instances.ready')
                      : t('instances.notReady')}
              ></span>
            </div>
            <div class="info">
              <div class="name">{inst.name}</div>
              <div class="meta">
                <div class="tags">
                  <span class="tag version">{inst.gameVersion}</span>
                  <span class="tag loader">{loaderLabel(inst.loader)}</span>
                </div>
                <span class="mono count">{t('instances.items', { n: inst.content?.length ?? 0 })}</span>
              </div>
            </div>
            {#if job}
              <div class="bar"><div class="fill" class:indeterminate={pct === null} style:width={pct === null ? '35%' : `${pct}%`}></div></div>
            {/if}
          </button>
        {/each}
      </div>
    {/if}
  </section>
{/if}

{#if importing}
  <ImportPack onclose={() => (importing = false)} />
{/if}

{#if creating}
  <CreateInstance onclose={() => (creating = false)} oncreated={async (i) => { creating = false; await refreshInstances(); ui.selected = i.id }} />
{/if}

{#if configuring}
  <CreateInstance edit={configuring} onclose={() => (configuring = null)} oncreated={async () => { configuring = null; await refreshInstances() }} />
{/if}

{#if sharing}
  <ShareCode id={sharing.id} name={sharing.name} onclose={() => (sharing = null)} />
{/if}

{#if menu}
  {@const m = menu}
  <div class="ctx pop" style="left:{Math.min(m.x, innerWidth - 230)}px; top:{Math.max(8, Math.min(m.y, innerHeight - 400))}px" role="menu">
    <div class="ctx-title">{m.inst.name}</div>
    <button role="menuitem" onclick={() => { ui.selected = m.inst.id; menu = null }}>
      <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M5 12h14M13 6l6 6-6 6" /></svg>
      {t('instances.open')}
    </button>
    <button role="menuitem" onclick={() => { configuring = m.inst; menu = null }}>
      <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6h10M18 6h2M4 12h4M12 12h8M4 18h12M20 18h0" /><circle cx="16" cy="6" r="2" /><circle cx="10" cy="12" r="2" /><circle cx="18" cy="18" r="2" /></svg>
      {t('instances.configure')}
    </button>
    <button role="menuitem" onclick={() => { OpenInstanceFolder(m.inst.id); menu = null }}>
      <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><path d="M3 6a1 1 0 0 1 1-1h5l2 2h9a1 1 0 0 1 1 1v10a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1z" /></svg>
      {t('instances.openFolder')}
    </button>
    <div class="ctx-sep"></div>
    <div class="ctx-sub">{t('pack.export')}</div>
    <button role="menuitem" onclick={() => { sharing = m.inst; menu = null }}>
      <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1" /></svg>
      {t('share.menu')}
    </button>
    <button role="menuitem" onclick={() => { exportInstance(m.inst.id, 'curseforge'); menu = null }}>
      <span class="ctx-dot cf"></span>
      {t('pack.exportCf')}
    </button>
    <button role="menuitem" onclick={() => { exportInstance(m.inst.id, 'mrpack'); menu = null }}>
      <span class="ctx-dot mr"></span>
      {t('pack.exportMr')}
    </button>
    <button role="menuitem" onclick={() => { exportInstance(m.inst.id, 'folder'); menu = null }}>
      <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 4v11M7 10l5 5 5-5M5 20h14" /></svg>
      {t('pack.exportFolder')}
    </button>
    <div class="ctx-sep"></div>
    <button role="menuitem" class="danger" onclick={() => remove(m.inst)}>
      <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13" /></svg>
      {t('instances.delete')}
    </button>
  </div>
{/if}

<svelte:window
  onclick={() => (menu = null)}
  onkeydown={(e) => { if (e.key === 'Escape') menu = null }}
  onblur={() => (menu = null)}
  onresize={() => (menu = null)}
/>

<style>
  .page { padding: 28px 32px; }
  header { display: flex; justify-content: space-between; align-items: center; gap: 16px; margin-bottom: 24px; }
  .head-actions { display: flex; gap: 10px; }
  .empty-state .btn { margin-top: 6px; }
  .grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)); gap: 20px; }
  .tile {
    position: relative; display: flex; flex-direction: column; padding: 0; overflow: hidden; text-align: left; cursor: pointer;
  }
  .tile:hover { transform: translateY(-3px); border-color: rgba(124, 92, 255, 0.45); box-shadow: 0 12px 28px rgba(0, 0, 0, 0.4); }
  .tile:active { transform: scale(0.98); }
  .pic { position: relative; height: 124px; overflow: hidden; }
  .pic :global(svg), .pic :global(img) { transition: transform 0.45s var(--ease-spring); }
  .tile:hover .pic :global(svg) { transform: translateY(-7px) rotate(-3deg) scale(1.06); }
  .tile:hover .pic :global(img) { transform: scale(1.06); }
  .status { position: absolute; top: 12px; left: 12px; }
  .ctx {
    position: fixed; z-index: 60; min-width: 210px; display: flex; flex-direction: column; padding: 5px;
    background: var(--bg-elevated); border: 1px solid var(--border-default); border-radius: var(--radius); box-shadow: var(--shadow-toast);
  }
  .ctx-title { padding: 7px 12px 6px; font-size: 11px; font-weight: 700; color: var(--text-faint); text-transform: uppercase; letter-spacing: 0.05em; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .ctx button {
    display: flex; align-items: center; gap: 10px; background: none; border: none; text-align: left;
    padding: 9px 12px; border-radius: var(--radius-sm); cursor: pointer; font-size: 13px; color: var(--text);
  }
  .ctx button svg { color: var(--text-dim); }
  .ctx button:hover { background: var(--bg-surface-hover); }
  .ctx button.danger, .ctx button.danger svg { color: var(--danger-text); }
  .ctx button.danger:hover { background: rgba(239, 68, 68, 0.12); }
  .ctx-sep { height: 1px; background: var(--border-subtle); margin: 4px 6px; }
  .ctx-sub { padding: 6px 12px 3px; font-size: 11px; font-weight: 700; color: var(--text-faint); text-transform: uppercase; letter-spacing: 0.05em; }
  .ctx-dot { width: 15px; display: grid; place-items: center; }
  .ctx-dot::after { content: ''; width: 8px; height: 8px; border-radius: 2px; background: currentColor; }
  .ctx-dot.cf { color: #f16436; }
  .ctx-dot.mr { color: #1bd96a; }
  .info { display: flex; flex-direction: column; gap: 12px; padding: 16px; }
  .name { font-weight: 700; font-size: 16px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .meta { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
  .tags { display: flex; gap: 6px; min-width: 0; }
  .count { font-size: 12px; color: var(--text-dim); white-space: nowrap; }
  .bar { position: absolute; left: 0; right: 0; bottom: 0; height: 3px; background: var(--bg-canvas); overflow: hidden; }
  .fill { height: 100%; background: linear-gradient(90deg, var(--brand), #a78bfa); transition: width 0.35s var(--ease-out); }
  .fill.indeterminate { animation: slide 1.2s ease-in-out infinite; }
  @keyframes slide { 0% { margin-left: -35%; } 100% { margin-left: 100%; } }
</style>
