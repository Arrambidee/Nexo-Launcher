<script lang="ts">
  import { t, type StringKey } from '../lib/i18n'
  import type { JobEvent } from '../lib/state.svelte'

  let { job }: { job: JobEvent } = $props()
  const pct = $derived(job.total > 0 ? Math.round((job.done / job.total) * 100) : null)
</script>

<div class="progress">
  <div class="line">
    <span class="label">{job.stage ? t(`stage.${job.stage}` as StringKey) : job.title}</span>
    {#if job.total > 0}<span class="faint">{job.done} / {job.total}</span>{/if}
  </div>
  <div class="bar" class:indeterminate={pct === null}>
    <div class="fill" style:width={pct === null ? '35%' : `${pct}%`}></div>
  </div>
</div>

<style>
  .progress { display: flex; flex-direction: column; gap: 6px; min-width: 220px; }
  .line { display: flex; justify-content: space-between; font-size: 12px; gap: 10px; }
  .bar { height: 6px; background: rgba(255, 255, 255, 0.08); border-radius: 3px; overflow: hidden; }
  .fill { height: 100%; border-radius: 3px; background: linear-gradient(90deg, var(--violet), var(--violet-hi)); transition: width 0.35s var(--ease-out); }
  .fill { position: relative; overflow: hidden; }
  .fill::after {
    content: ''; position: absolute; inset: 0;
    background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.35), transparent);
    animation: shimmer 1.4s linear infinite;
  }
  @keyframes shimmer { from { transform: translateX(-100%); } to { transform: translateX(100%); } }
  .indeterminate .fill { animation: slide 1.2s ease-in-out infinite; }
  @keyframes slide { 0% { margin-left: -35%; } 100% { margin-left: 100%; } }
</style>
