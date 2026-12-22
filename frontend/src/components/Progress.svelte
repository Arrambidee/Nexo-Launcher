<script lang="ts">
  import { t, type StringKey } from '../lib/i18n'
  import { jobText } from '../lib/gotext'
  import type { JobEvent } from '../lib/state.svelte'

  let { job }: { job: JobEvent } = $props()
  const pct = $derived(job.total > 0 ? Math.round((job.done / job.total) * 100) : null)
</script>

<div class="progress">
  <div class="line">
    <span class="label">{job.stage ? t(`stage.${job.stage}` as StringKey) : jobText(job.title)}</span>
    {#if job.total > 0}<span class="faint">{job.done} / {job.total}</span>{/if}
  </div>
  <div class="xp" class:wait={pct === null}><i style:width={pct === null ? null : `${pct}%`}></i></div>
</div>

<style>
  .progress { display: flex; flex-direction: column; gap: 6px; min-width: 220px; }
  .line { display: flex; justify-content: space-between; font-size: 13px; gap: 10px; }
</style>
