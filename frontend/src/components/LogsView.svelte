<script lang="ts">
  import { onDestroy, onMount } from 'svelte'
  import { t } from '../lib/i18n'
  import { bytes } from '../lib/format'
  import { toast, ui } from '../lib/state.svelte'
  import { DiagnoseLog, ListLogs, OpenLogsFolder, ReadLog } from '../../wailsjs/go/main/App'
  import { EventsOn } from '../../wailsjs/runtime/runtime'
  import type { gamelogs, instance } from '../../wailsjs/go/models'
  import CrashHelp from './CrashHelp.svelte'

  /** The instance's game logs and crash reports, with a simple viewer. */
  let { inst }: { inst: instance.Instance } = $props()

  let files: gamelogs.File[] = $state([])
  let current = $state('')
  let text = $state('')
  let loading = $state(false)
  let find = $state('')
  let onlyProblems = $state(false)
  let viewer: HTMLPreElement | undefined = $state()
  let findings: gamelogs.Finding[] = $state([])

  const running = $derived(ui.running.includes(inst.id))
  const crashes = $derived(files.filter((f) => f.kind === 'crash'))
  const logs = $derived(files.filter((f) => f.kind === 'log'))

  async function refresh(pick = false) {
    files = (await ListLogs(inst.id)) ?? []
    if (pick || !files.some((f) => f.name === current)) {
      const latest = files.find((f) => f.name === 'logs/latest.log')
      await open((latest ?? files[0])?.name ?? '')
    } else if (current) {
      await open(current, true)
    }
  }

  async function open(name: string, keepScroll = false) {
    current = name
    if (!name) {
      text = ''
      return
    }
    loading = !keepScroll
    if (!keepScroll) {
      const isCrash = files.find((f) => f.name === name)?.kind === 'crash'
      findings = isCrash ? ((await DiagnoseLog(inst.id, name).catch(() => [])) ?? []) : []
    }
    try {
      text = await ReadLog(inst.id, name)
    } catch (e) {
      text = ''
      toast(String(e), 'err')
    } finally {
      loading = false
    }
    if (!keepScroll) requestAnimationFrame(() => viewer && (viewer.scrollTop = viewer.scrollHeight))
  }

  type Line = { n: number; text: string; level: 'error' | 'warn' | '' }
  const lines = $derived.by<Line[]>(() => {
    const out: Line[] = []
    const q = find.trim().toLowerCase()
    text.split(/\r?\n/).forEach((l, i) => {
      const level = /\b(ERROR|FATAL|SEVERE)\b|Exception|Caused by:|^\s+at |---- Minecraft Crash Report/.test(l)
        ? 'error'
        : /\bWARN(ING)?\b/.test(l)
          ? 'warn'
          : ''
      if (onlyProblems && !level) return
      if (q && !l.toLowerCase().includes(q)) return
      out.push({ n: i + 1, text: l, level })
    })
    return out.length > 4000 ? out.slice(-4000) : out
  })

  function when(ms: number): string {
    return new Date(ms).toLocaleString(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
  }
  function label(name: string): string {
    return name.split('/').pop() ?? name
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(text)
      toast(t('logs.copied'), 'ok')
    } catch (e) {
      toast(String(e), 'err')
    }
  }

  // While the game runs, follow latest.log; refresh once it closes.
  let timer: ReturnType<typeof setInterval> | undefined
  $effect(() => {
    clearInterval(timer)
    if (running) timer = setInterval(() => current === 'logs/latest.log' && open(current, true), 3000)
    return () => clearInterval(timer)
  })

  let offGame: (() => void) | undefined
  onMount(() => {
    refresh(true)
    offGame = EventsOn('game', (ev: { instanceId: string; state: string; crashed?: boolean }) => {
      if (ev.instanceId !== inst.id || ev.state !== 'closed') return
      setTimeout(async () => {
        files = (await ListLogs(inst.id)) ?? []
        if (ev.crashed && crashes.length > 0) open(crashes[0].name)
        else refresh()
      }, 600)
    })
  })
  onDestroy(() => offGame?.())
</script>

{#if files.length === 0}
  <div class="card empty-state">
    <p>{t('logs.none')}</p>
  </div>
{:else}
  <CrashHelp {findings} instanceId={inst.id} />
  <div class="logs">
    <aside class="card side">
      {#if crashes.length > 0}
        <div class="group crash">{t('logs.crashes')} <span class="n">{crashes.length}</span></div>
        {#each crashes as f (f.name)}
          <button class="file crash" class:active={current === f.name} onclick={() => open(f.name)} title={f.name}>
            <span class="fname">{label(f.name)}</span>
            <span class="mono fmeta">{when(f.modified)} · {bytes(f.size)}</span>
          </button>
        {/each}
      {/if}
      <div class="group">{t('logs.logs')} <span class="n">{logs.length}</span></div>
      {#each logs as f (f.name)}
        <button class="file" class:active={current === f.name} onclick={() => open(f.name)} title={f.name}>
          <span class="fname">
            {label(f.name)}
            {#if f.name === 'logs/latest.log' && running}<span class="live">{t('logs.live')}</span>{/if}
          </span>
          <span class="mono fmeta">{when(f.modified)} · {bytes(f.size)}</span>
        </button>
      {/each}
    </aside>

    <div class="card viewer-card">
      <div class="vbar">
        <span class="mono cur">{current}</span>
        <div class="vtools">
          <input class="input small" placeholder={t('logs.find')} bind:value={find} />
          <button class="btn small" class:on={onlyProblems} onclick={() => (onlyProblems = !onlyProblems)}>{t('logs.problems')}</button>
          <button class="btn small" onclick={copy} disabled={!text}>{t('logs.copy')}</button>
          <button class="btn small" onclick={() => refresh()}>{t('logs.refresh')}</button>
          <button class="btn small" onclick={() => OpenLogsFolder(inst.id, current.startsWith('crash-reports/'))}>{t('instances.openFolder')}</button>
        </div>
      </div>
      <pre class="viewer mono" bind:this={viewer} class:dim={loading}>{#each lines as l (l.n)}<span class="ln {l.level}"><i>{l.n}</i>{l.text}
</span>{/each}{#if lines.length === 0}<span class="ln empty">{text ? t('logs.noMatch') : t('logs.empty')}</span>{/if}</pre>
    </div>
  </div>
{/if}

<style>
  .logs { display: grid; grid-template-columns: 240px 1fr; gap: 14px; min-height: 420px; height: calc(100vh - 320px); }
  .side { padding: 8px; overflow: auto; display: flex; flex-direction: column; gap: 2px; }
  .group {
    display: flex; align-items: center; gap: 6px; padding: 10px 8px 6px;
    font-size: 11px; font-weight: 700; text-transform: uppercase; letter-spacing: 0.06em; color: var(--text-faint);
  }
  .group.crash { color: var(--danger-text); }
  .n { font-family: var(--font-mono); font-size: 10.5px; background: rgba(255, 255, 255, 0.08); padding: 0 6px; border-radius: 999px; }
  .file {
    display: flex; flex-direction: column; align-items: flex-start; gap: 2px; text-align: left;
    padding: 8px 10px; border: none; border-radius: var(--radius-sm); background: none; cursor: pointer; color: var(--text);
  }
  .file:hover { background: var(--bg-surface-hover); }
  .file.active { background: var(--bg-elevated); box-shadow: inset 3px 0 0 var(--brand); }
  .file.crash.active { box-shadow: inset 3px 0 0 var(--danger); }
  .fname { font-size: 12.5px; font-weight: 600; display: flex; align-items: center; gap: 6px; word-break: break-all; }
  .file.crash .fname { color: var(--danger-text); }
  .fmeta { font-size: 10.5px; color: var(--text-faint); }
  .live {
    font-family: var(--font-mono); font-size: 9.5px; font-weight: 700; padding: 1px 6px; border-radius: 999px;
    background: rgba(34, 197, 94, 0.15); color: var(--success);
  }
  .viewer-card { display: flex; flex-direction: column; min-width: 0; overflow: hidden; }
  .vbar {
    display: flex; justify-content: space-between; align-items: center; gap: 10px; flex-wrap: wrap;
    padding: 10px 12px; border-bottom: 1px solid var(--border-subtle);
  }
  .cur { font-size: 11.5px; color: var(--text-dim); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .vtools { display: flex; gap: 6px; align-items: center; flex-wrap: wrap; }
  .vtools .input.small { height: 30px; width: 150px; font-size: 12px; padding: 0 10px; }
  .btn.small.on { border-color: var(--danger); color: var(--danger-text); }
  .viewer {
    flex: 1; margin: 0; padding: 10px 0; overflow: auto; font-size: 11.5px; line-height: 1.55;
    background: #090b10; color: #c9ccd6; white-space: pre; user-select: text;
  }
  .viewer.dim { opacity: 0.5; }
  .ln { display: block; padding: 0 14px 0 0; }
  .ln i { display: inline-block; width: 52px; padding-right: 12px; text-align: right; font-style: normal; color: #4b5263; user-select: none; }
  .ln.error { color: #fca5a5; background: rgba(239, 68, 68, 0.08); }
  .ln.warn { color: #fcd34d; }
  .ln.empty { color: var(--text-faint); padding-left: 16px; }
  .empty-state { padding: 28px; }
</style>
