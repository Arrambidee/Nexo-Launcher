<script lang="ts">
  import { onMount } from 'svelte'
  import { t } from '../lib/i18n'
  import { goText } from '../lib/gotext'
  import { bytes, dateTime } from '../lib/format'
  import { ask, refreshInstances, toast } from '../lib/state.svelte'
  import { ListBackups, RestoreBackup } from '../../wailsjs/go/main/App'
  import type { content, instance } from '../../wailsjs/go/models'
  import Modal from './Modal.svelte'

  let { inst, onclose }: { inst: instance.Instance; onclose: () => void } = $props()
  let backups: content.BackupInfo[] = $state([])

  async function restore(b: content.BackupInfo) {
    if (!(await ask(t('updates.restoreConfirm', { date: dateTime(b.created) })))) return
    try {
      await RestoreBackup(inst.id, b.name)
      await refreshInstances()
      toast(t('updates.restored'), 'ok')
      onclose()
    } catch (e) {
      toast(goText(e), 'err')
    }
  }

  onMount(async () => (backups = (await ListBackups(inst.id)) ?? []))
</script>

<Modal title={t('updates.backups') + ' · ' + inst.name} {onclose} width={560}>
  <p class="muted hint">{t('updates.backupNote')}</p>
  {#if backups.length === 0}
    <p class="muted">{t('updates.noBackups')}</p>
  {:else}
    <div class="list">
      {#each backups as b (b.name)}
        <div class="row">
          <div class="main">
            <div class="title">{dateTime(b.created)}</div>
            <div class="faint ver">{bytes(b.size)}</div>
          </div>
          <button class="btn small" onclick={() => restore(b)}>{t('updates.restore')}</button>
        </div>
      {/each}
    </div>
  {/if}
</Modal>

<style>
  .hint { font-size: 13px; line-height: 1.5; margin: 0 0 14px; }
  .list { display: flex; flex-direction: column; background: rgba(0, 0, 0, 0.2); max-height: 44vh; overflow: auto; }
  .row { display: flex; gap: 12px; align-items: center; padding: 9px 12px; border-bottom: 1px solid var(--border-subtle); }
  .row:last-child { border-bottom: none; }
  .main { flex: 1; min-width: 0; }
  .title { font-size: 13.5px; }
  .ver { font-size: 12px; }
</style>
