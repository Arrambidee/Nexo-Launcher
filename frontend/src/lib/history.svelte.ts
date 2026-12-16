// Back/forward between screens, for the mouse side buttons and Alt+Left/Right.
import { ui } from './state.svelte'

type Loc = { view: typeof ui.view; selected: string; returnTo: string }

const back: Loc[] = []
const forward: Loc[] = []
let current: Loc | null = null
const MAX = 50

const same = (a: Loc, b: Loc) => a.view === b.view && a.selected === b.selected && a.returnTo === b.returnTo

/** Records where the user is now; call it from an effect that reads the screen state. */
export function trackNav() {
  const loc: Loc = { view: ui.view, selected: ui.selected, returnTo: ui.returnTo }
  if (current && same(current, loc)) return
  if (current) {
    back.push(current)
    if (back.length > MAX) back.shift()
    forward.length = 0
  }
  current = loc
}

function go(l: Loc) {
  current = l // set first, so trackNav sees no change
  ui.selected = l.selected
  ui.returnTo = l.returnTo
  ui.view = l.view
}

export function goBack() {
  const l = back.pop()
  if (!l || !current) return
  forward.push(current)
  go(l)
}

export function goForward() {
  const l = forward.pop()
  if (!l || !current) return
  back.push(current)
  go(l)
}

/** Mouse buttons 3 and 4 are the side buttons (back, forward). */
export function onMouseNav(e: MouseEvent) {
  if (e.button !== 3 && e.button !== 4) return
  e.preventDefault() // keep the WebView from doing its own page navigation
  if (e.type !== 'mouseup') return
  if (e.button === 3) goBack()
  else goForward()
}

export function onKeyNav(e: KeyboardEvent) {
  if (!e.altKey || e.ctrlKey || e.shiftKey) return
  if (e.key === 'ArrowLeft') {
    e.preventDefault()
    goBack()
  } else if (e.key === 'ArrowRight') {
    e.preventDefault()
    goForward()
  }
}
