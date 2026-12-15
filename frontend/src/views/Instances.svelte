<script lang="ts">
  import { onMount } from 'svelte'
  import { t } from '../lib/i18n'
  import { loaderLabel } from '../lib/format'
  import { ui, refreshInstances, jobFor } from '../lib/state.svelte'
  import CreateInstance from '../components/CreateInstance.svelte'
  import InstanceDetail from '../components/InstanceDetail.svelte'
  import Progress from '../components/Progress.svelte'
  import ImportPack from '../components/ImportPack.svelte'

  let creating = $state(false)
  let importing = $state(false)
  const current = $derived(ui.instances.find((i) => i.id === ui.selected))

  onMount(refreshInstances)
</script>

{#if current}
  <InstanceDetail inst={current} onback={() => (ui.selected = '')} />
{:else}
  <section class="page">
    <header>
      <h1 class="heading">{t('instances.title')}</h1>
      <div class="head-actions">
        <button class="btn" onclick={() => (importing = true)}>{t('pack.import')}</button>
        <button class="btn primary" onclick={() => (creating = true)}>+ {t('instances.new')}</button>
      </div>
    </header>

    {#if ui.instances.length === 0}
      <div class="empty card">
        <p>{t('instances.empty')}</p>
        <p class="muted">{t('instances.emptyHint')}</p>
        <button class="btn primary" onclick={() => (creating = true)}>+ {t('instances.new')}</button>
      </div>
    {:else}
      <div class="grid">
        {#each ui.instances as inst (inst.id)}
          {@const job = jobFor(inst.id)}
          <button class="tile card" onclick={() => (ui.selected = inst.id)}>
            <div class="cube" aria-hidden="true"><i></i><i></i><i></i></div>
            <div class="name">{inst.name}</div>
            <div class="meta">
              <span>{inst.gameVersion}</span>
              <span class="dot">·</span>
              <span>{loaderLabel(inst.loader)}{inst.loaderVersion ? ` ${inst.loaderVersion}` : ''}</span>
            </div>
            {#if job}
              <Progress {job} />
            {:else}
              <div class="status">
                <span class="label" class:ok={inst.ready}>{inst.ready ? t('instances.ready') : t('instances.notReady')}</span>
                <span class="faint">{t('instances.items', { n: inst.content?.length ?? 0 })}</span>
              </div>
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
  header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; }
  .head-actions { display: flex; gap: 8px; }
  .empty { padding: 40px; text-align: center; display: flex; flex-direction: column; align-items: center; gap: 6px; }
  .empty p { margin: 0; }
  .empty .btn { margin-top: 14px; }
  .grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(230px, 1fr)); gap: 12px; }
  .tile {
    display: flex; flex-direction: column; gap: 8px; padding: 16px; text-align: left; cursor: pointer;
    transition: border-color 0.12s, transform 0.12s;
  }
  .tile:hover { border-color: rgba(154, 99, 255, 0.5); transform: translateY(-1px); }
  .cube { display: grid; grid-template-columns: 14px 14px; gap: 3px; margin-bottom: 4px; }
  .cube i { width: 14px; height: 14px; background: var(--violet); opacity: 0.85; }
  .cube i:nth-child(2) { background: var(--violet-hi); opacity: 0.5; }
  .cube i:nth-child(3) { background: #3a12a0; }
  .name { font-weight: 600; font-size: 15px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .meta { color: var(--text-dim); font-size: 12.5px; display: flex; gap: 6px; }
  .dot { color: var(--text-faint); }
  .status { display: flex; justify-content: space-between; align-items: center; font-size: 12px; margin-top: 2px; }
  .status .label { font-size: 9.5px; color: var(--text-faint); }
  .status .label.ok { color: var(--modrinth); }
</style>
