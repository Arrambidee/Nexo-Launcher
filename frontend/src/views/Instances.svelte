<script lang="ts">
  import { onMount } from 'svelte'
  import { t } from '../lib/i18n'
  import { loaderLabel } from '../lib/format'
  import { ui, refreshInstances, jobFor } from '../lib/state.svelte'
  import CreateInstance from '../components/CreateInstance.svelte'
  import InstanceDetail from '../components/InstanceDetail.svelte'
  import Progress from '../components/Progress.svelte'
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
            <div class="pic"><InstanceArt {inst} /></div>
            <div class="info">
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
            </div>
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
    display: flex; flex-direction: column; padding: 0; overflow: hidden; text-align: left; cursor: pointer;
    transition: border-color 0.12s, transform 0.12s, box-shadow 0.12s;
  }
  .tile:hover { border-color: rgba(154, 99, 255, 0.6); transform: translateY(-2px); box-shadow: 0 10px 26px rgba(0, 0, 0, 0.5); }
  .pic { height: 132px; border-bottom: 1px solid var(--line); }
  .info { display: flex; flex-direction: column; gap: 6px; padding: 12px 14px 14px; }
  .name { font-weight: 600; font-size: 15px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .meta { color: var(--text-dim); font-size: 12.5px; display: flex; gap: 6px; }
  .dot { color: var(--text-faint); }
  .status { display: flex; justify-content: space-between; align-items: center; font-size: 12px; margin-top: 2px; }
  .status .label { font-size: 10px; color: var(--text-faint); }
  .status .label.ok { color: var(--modrinth); }
</style>
