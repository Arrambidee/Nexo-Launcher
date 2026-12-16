<script lang="ts">
  import { onDestroy, onMount, tick } from 'svelte'
  import { t } from '../lib/i18n'
  import { toast, ui } from '../lib/state.svelte'
  import { DiagnoseLog, ListLogs, ReadConsole, StopInstance } from '../../wailsjs/go/main/App'
  import { EventsOn } from '../../wailsjs/runtime/runtime'
  import type { gamelogs, instance } from '../../wailsjs/go/models'
  import CrashHelp from './CrashHelp.svelte'

  /** The game's console output, live while it runs (direct launch only). */
  let { inst }: { inst: instance.Instance } = $props()

  const MAX_LINES = 5000
  let lines: string[] = $state([])
  let partial = '' // a line still being written
  let offset = 0
  let follow = $state(true)
  let find = $state('')
  let findings: gamelogs.Finding[] = $state([])
  let box: HTMLPreElement | undefined = $state()

  const running = $derived(ui.running.includes(inst.id))

  async function pull() {
    try {
      const c = await ReadConsole(inst.id, offset)
      if (c.reset) {
        lines = []
        partial = ''
        findings = []
      }
      offset = c.offset
      if (!c.text) return
      const parts = (partial + c.text).split(/\r?\n/)
      partial = parts.pop() ?? ''
      let next = lines.concat(parts)
      if (next.length > MAX_LINES) next = next.slice(-MAX_LINES)
      lines = next
      if (follow) {
        await tick()
        box && (box.scrollTop = box.scrollHeight)
      }
    } catch {
      /* the file can be busy for a moment */
    }
  }

  async function diagnose() {
    try {
      findings = (await DiagnoseLog(inst.id, 'logs/nexo-launch.log')) ?? []
    } catch {
      findings = []
    }
  }

  /** The last start crashed if Nexo kept a crash copy of its output right after it. */
  async function lastRunCrashed(): Promise<boolean> {
    const files = (await ListLogs(inst.id)) ?? []
    const out = files.find((f) => f.name === 'logs/nexo-launch.log')
    const copy = files.find((f) => f.name.startsWith('crash-reports/nexo-crash-'))
    return !!out && !!copy && copy.modified >= out.modified - 2000
  }

  function level(l: string): string {
    if (/\b(ERROR|FATAL|SEVERE)\b|Exception|Caused by:|^\s+at /.test(l)) return 'error'
    if (/\bWARN(ING)?\b/.test(l)) return 'warn'
    return ''
  }
  const shown = $derived(find.trim() ? lines.filter((l) => l.toLowerCase().includes(find.trim().toLowerCase())) : lines)

  function onScroll() {
    if (!box) return
    follow = box.scrollHeight - box.scrollTop - box.clientHeight < 40
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(lines.join('\n'))
      toast(t('logs.copied'), 'ok')
    } catch (e) {
      toast(String(e), 'err')
    }
  }

  let timer: ReturnType<typeof setInterval> | undefined
  $effect(() => {
    clearInterval(timer)
    if (running) {
      findings = []
      timer = setInterval(pull, 700)
    }
    return () => clearInterval(timer)
  })

  let offGame: (() => void) | undefined
  onMount(async () => {
    await pull()
    if (!running && lines.length > 0 && (await lastRunCrashed())) diagnose()
    offGame = EventsOn('game', async (ev: { instanceId: string; state: string; crashed?: boolean }) => {
      if (ev.instanceId !== inst.id) return
      if (ev.state === 'started') {
        offset = 0
        lines = []
        partial = ''
        findings = []
        follow = true
      } else if (ev.state === 'closed') {
        await pull()
        if (partial) {
          lines = [...lines, partial]
          partial = ''
        }
        if (ev.crashed) diagnose()
      }
    })
  })
  onDestroy(() => {
    clearInterval(timer)
    offGame?.()
  })
</script>

<CrashHelp {findings} instanceId={inst.id} />

<div class="card console">
  <div class="cbar">
    <span class="status" class:on={running}>
      <i></i>{running ? t('console.running') : t('console.stopped')}
    </span>
    <div class="tools">
      <input class="input small" placeholder={t('logs.find')} bind:value={find} />
      <button class="btn small" class:on={follow} onclick={() => { follow = !follow; if (follow && box) box.scrollTop = box.scrollHeight }}>{t('console.follow')}</button>
      <button class="btn small" onclick={copy} disabled={lines.length === 0}>{t('logs.copy')}</button>
      <button class="btn small" onclick={() => (lines = [])} disabled={lines.length === 0}>{t('console.clear')}</button>
      {#if running}
        <button class="btn small danger" onclick={() => StopInstance(inst.id).catch((e) => toast(String(e), 'err'))}>{t('play.close')}</button>
      {/if}
    </div>
  </div>
  <pre class="out mono" bind:this={box} onscroll={onScroll}>{#each shown as l, i (i)}<span class="ln {level(l)}">{l}
</span>{/each}{#if shown.length === 0}<span class="ln empty">{running ? t('console.waiting') : t('console.empty')}</span>{/if}</pre>
</div>

<style>
  .console { display: flex; flex-direction: column; overflow: hidden; height: calc(100vh - 320px); min-height: 380px; }
  .cbar {
    display: flex; justify-content: space-between; align-items: center; gap: 10px; flex-wrap: wrap;
    padding: 10px 12px; border-bottom: 1px solid var(--border-subtle);
  }
  .status { display: flex; align-items: center; gap: 8px; font-size: 12px; font-weight: 600; color: var(--text-dim); }
  .status i { width: 8px; height: 8px; border-radius: 50%; background: var(--text-faint); }
  .status.on { color: var(--success); }
  .status.on i { background: var(--success); box-shadow: 0 0 0 4px rgba(34, 197, 94, 0.18); animation: blink 1.6s ease-in-out infinite; }
  @keyframes blink { 50% { opacity: 0.4; } }
  .tools { display: flex; gap: 6px; align-items: center; flex-wrap: wrap; }
  .tools .input.small { height: 30px; width: 150px; font-size: 12px; padding: 0 10px; }
  .btn.small.on { border-color: var(--brand); color: var(--brand-light); }
  .out {
    flex: 1; margin: 0; padding: 10px 14px; overflow: auto; font-size: 11.5px; line-height: 1.55;
    background: #090b10; color: #c9ccd6; white-space: pre-wrap; word-break: break-all; user-select: text;
  }
  .ln { display: block; }
  .ln.error { color: #fca5a5; }
  .ln.warn { color: #fcd34d; }
  .ln.empty { color: var(--text-faint); }
</style>
