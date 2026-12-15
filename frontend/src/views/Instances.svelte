<script lang="ts">
  import { onMount } from 'svelte'
  import { t, type StringKey } from '../lib/i18n'
  import { loaderLabel } from '../lib/format'
  import { ui, refreshInstances, jobFor } from '../lib/state.svelte'
  import CreateInstance from '../components/CreateInstance.svelte'
  import InstanceDetail from '../components/InstanceDetail.svelte'
  import ImportPack from '../components/ImportPack.svelte'
  import InstanceArt from '../components/InstanceArt.svelte'

  let creating = $state(false)
  let importing = $state(false)
  const current = $derived(ui.instances.find((i) => i.id === ui.selected))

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
          <button class="tile card rise" style="--i:{idx}" onclick={() => (ui.selected = inst.id)}>
            <div class="pic">
              <InstanceArt {inst} />
              <span class="pill status" class:ok={!job && inst.ready} class:busy={!!job || ui.running.includes(inst.id)}>
                {#if ui.running.includes(inst.id)}
                  {t('instances.playing')}
                {:else if job}
                  {job.stage ? t(`stage.${job.stage}` as StringKey) : job.title}{pct !== null ? ` ${pct}%` : ''}
                {:else}
                  {inst.ready ? t('instances.ready') : t('instances.notReady')}
                {/if}
              </span>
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
