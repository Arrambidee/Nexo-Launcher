<script lang="ts">
  import { t, tx } from '../lib/i18n'
  import { ui } from '../lib/state.svelte'
  import type { gamelogs } from '../../wailsjs/go/models'

  /** Plain-language reasons for a crash, with what to do and quick searches for the mods named. */
  let { findings, instanceId }: { findings: gamelogs.Finding[]; instanceId: string } = $props()

  // Go sends English; show the current language's text for this finding when there is one.
  function text(f: gamelogs.Finding, part: 'title' | 'detail' | 'fix'): string {
    return tx(`crash.${f.key || f.id}.${part}`, f[part], f.vars ?? undefined)
  }

  function search(name: string) {
    ui.browseType = 'mod'
    ui.browseQuery = name
    ui.returnTo = instanceId
    ui.selected = instanceId
    ui.view = 'browse'
  }
</script>

{#if findings.length > 0}
  <div class="help pop">
    <div class="head">
      <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l10 18H2zM12 10v5M12 18h.01" /></svg>
      <h4>{t('crash.title')}</h4>
    </div>
    {#each findings as f, i (f.id)}
      <div class="finding" class:first={i === 0}>
        <div class="ftitle">{text(f, 'title')}</div>
        <p>{text(f, 'detail')}</p>
        {#if f.mods?.length}
          <div class="mods">
            {#each f.mods as m}
              {#if f.id === 'missing-dependency' || f.id === 'wrong-dependency-version'}
                <button class="mod link" onclick={() => search(m)} title={t('crash.searchHint', { name: m })}>{m} ↗</button>
              {:else}
                <span class="mod mono">{m}</span>
              {/if}
            {/each}
          </div>
        {/if}
        <p class="fix"><b>{t('crash.fix')}</b> {text(f, 'fix')}</p>
      </div>
    {/each}
    <p class="note">{t('crash.note')}</p>
  </div>
{/if}

<style>
  .help { padding: 14px 16px; margin-bottom: 4px; display: flex; flex-direction: column; gap: 10px; background: var(--danger-panel); box-shadow: var(--frame), inset 0 0 0 2px var(--danger-line); }
  .head { display: flex; align-items: center; gap: 8px; color: var(--danger-text); }
  .head h4 { margin: 0; font-size: 14px; font-weight: 600; color: var(--text); }
  .finding { padding-top: 10px; border-top: 1px solid var(--border-subtle); }
  .finding.first { border-top: none; padding-top: 0; }
  .ftitle { font-size: 13.5px; font-weight: 600; }
  .finding p { margin: 4px 0 0; font-size: 12.5px; line-height: 1.5; color: var(--text-dim); }
  .finding p.fix { color: var(--text); }
  .fix b { color: var(--success); font-weight: 600; }
  .mods { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 8px; }
  .mod {
    font-size: 12px; padding: 3px 9px; background: var(--bg-elevated);
    border: 1px solid var(--border-default); color: var(--text);
  }
  .mod.link { cursor: pointer; font-weight: 600; color: var(--brand-light); border-color: var(--brand-line); }
  .mod.link:hover { background: var(--brand-subtle); }
  .note { margin: 0; font-size: 12px; color: var(--text-faint); }
</style>
