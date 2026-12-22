<script lang="ts">
  import { xpFill } from '../lib/motion'

  /** A download's progress as an experience bar. `pct` is null while the total is unknown. */
  let { pct }: { pct: number | null } = $props()
</script>

<div class="xp" class:wait={pct === null} role="progressbar" aria-valuemin="0" aria-valuemax="100" aria-valuenow={pct ?? undefined}>
  {#if pct === null}<i><b></b></i>{:else}<i use:xpFill={pct}><b></b></i>{/if}
</div>
