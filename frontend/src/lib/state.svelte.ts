import { EventsOn } from '../../wailsjs/runtime/runtime'
import { loadGameArt } from './look.svelte'
import { GetBlockTextures, GetInstanceIcon, ListInstances, RunningInstances } from '../../wailsjs/go/main/App'
import { ALL_TEXTURES } from './blocks'
import type { content, instance } from '../../wailsjs/go/models'
import { t, tx } from './i18n'
import { goText, jobText } from './gotext'

/** Mirrors JobEvent in app_instances.go (sent as the "job" event). */
export interface JobEvent {
  id: string
  instanceId: string
  title: string
  stage: string
  done: number
  total: number
  state: 'running' | 'done' | 'error'
  error?: string
}

export type View = 'instances' | 'browse' | 'account' | 'settings'

/** Shared app state (Svelte 5 runes). */
export const ui = $state({
  view: 'instances' as View,
  /** Instance opened in the Instances view and used as Browse's install target. */
  selected: '' as string,
  /** Instance to go back to from Browse (set by "Add content"). */
  returnTo: '' as string,
  /** Content type Browse opens on (set when coming from an instance's tab). */
  browseType: '' as string,
  /** Text Browse searches for when it opens (from a crash help link). */
  browseQuery: '' as string,
  /** World Browse installs data packs into (folder name in saves/). */
  browseWorld: '' as string,
  /** Bumped when the account changes, so pages showing it reload. */
  accountRev: 0,
  /** Ask the Account page to start adding another account. */
  addAccount: false,
  /** Last content tab opened in each instance, so coming back from Browse lands on it. */
  tabs: {} as Record<string, string>,
  /** Custom instance pictures as data URLs, keyed by "<id>:<icon file>". */
  icons: {} as Record<string, string>,
  instances: [] as instance.Instance[],
  /** Running/finished background jobs by id. */
  jobs: {} as Record<string, JobEvent>,
  /** Instances whose game Nexo started and is still open. */
  running: [] as string[],
  /** Real block textures (data URLs) read from the user's downloaded game. */
  textures: {} as Record<string, string>,
  toast: null as null | { text: string; kind: 'ok' | 'err' | 'info' },
  manual: null as null | { instanceId: string; title: string; items: content.Manual[] },
  /** Blocked CurseForge files picked up from Downloads: 'done' or an error, by blockedKey(). */
  blocked: {} as Record<string, string>,
  confirm: null as null | { text: string; danger: boolean; resolve: (ok: boolean) => void },
})

/** Styled replacement for window.confirm(). */
export function ask(text: string, danger = true): Promise<boolean> {
  return new Promise((resolve) => {
    ui.confirm = {
      text,
      danger,
      resolve: (ok) => {
        ui.confirm = null
        resolve(ok)
      },
    }
  })
}

export async function refreshInstances() {
  ui.instances = (await ListInstances()) ?? []
  if (ui.selected && !ui.instances.some((i) => i.id === ui.selected)) ui.selected = ''
}

const iconLoads = new Set<string>()

/** Loads an instance's custom picture once; read it from ui.icons. */
export function loadIcon(id: string, icon: string) {
  const key = id + ':' + icon
  if (!icon || iconLoads.has(key)) return
  iconLoads.add(key)
  GetInstanceIcon(id)
    .then((url) => (ui.icons[key] = url))
    .catch(() => iconLoads.delete(key))
}

/** Opens an instance's page (or the list when id is empty). */
export function openInstance(id: string) {
  ui.selected = id
  ui.returnTo = ''
  ui.view = 'instances'
}

let toastTimer: ReturnType<typeof setTimeout>
export function toast(text: string, kind: 'ok' | 'err' | 'info' = 'info') {
  ui.toast = { text, kind }
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => (ui.toast = null), kind === 'err' ? 8000 : 4000)
}

/** Key of a blocked file being watched for in Downloads (mirrors blockedKey in app_blocked.go). */
export function blockedKey(instanceId: string, fileName: string): string {
  return instanceId + '\u0000' + fileName
}

/** The running job of an instance, if any. */
export function jobFor(instanceId: string): JobEvent | undefined {
  return Object.values(ui.jobs).find((j) => j.instanceId === instanceId && j.state === 'running')
}

export function startEvents() {
  EventsOn('manual', (ev: { instanceId: string; title: string; items: content.Manual[] }) => {
    ui.manual = ev
  })
  EventsOn('blocked', (ev: { instanceId: string; fileName: string; title: string; error?: string }) => {
    ui.blocked[blockedKey(ev.instanceId, ev.fileName)] = ev.error ? goText(ev.error) : 'done'
    refreshInstances()
    if (ev.error) toast(`${ev.title}: ${goText(ev.error)}`, 'err')
    else toast(t('blocked.installed', { name: ev.title }), 'ok')
  })
  RunningInstances().then((ids) => (ui.running = ids ?? [])).catch(() => {})
  EventsOn('game', (ev: { instanceId: string; name: string; state: 'started' | 'closed'; error?: string; reason?: string; reasonKey?: string }) => {
    if (ev.state === 'started') {
      if (!ui.running.includes(ev.instanceId)) ui.running = [...ui.running, ev.instanceId]
      return
    }
    ui.running = ui.running.filter((id) => id !== ev.instanceId)
    if (ev.reason) toast(t('crash.toast', { name: ev.name, reason: tx(`crash.${ev.reasonKey}.title`, ev.reason) }), 'err')
    else if (ev.error) toast(`${ev.name}: ${goText(ev.error)}`, 'err')
    else toast(t('play.closed', { name: ev.name }), 'info')
  })
  EventsOn('job', (ev: JobEvent) => {
    ui.jobs[ev.id] = ev
    if (ev.state !== 'running') {
      refreshInstances()
      loadGameArt()
      loadTextures() // a finished download may have brought the game's textures
      if (ev.state === 'error') toast(`${jobText(ev.title, 'fail')}: ${goText(ev.error)}`, 'err')
      else toast(jobText(ev.title, 'done'), 'ok')
      setTimeout(() => delete ui.jobs[ev.id], 4000)
    }
  })
}

let texturesLoaded = false
/** Reads the block textures once (again after a download while some are missing). */
export function loadTextures() {
  if (texturesLoaded) return
  texturesLoaded = true
  GetBlockTextures(ALL_TEXTURES)
    .then((m) => {
      ui.textures = m ?? {}
      if (ALL_TEXTURES.some((n) => !ui.textures[n])) texturesLoaded = false
    })
    .catch(() => (texturesLoaded = false))
}
