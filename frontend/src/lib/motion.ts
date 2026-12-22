import { animate } from 'motion/mini'

/**
 * Motion is used in three places only: search results, tabs and the download bar.
 * The rules live here: 120-200 ms, only transform and opacity, nothing when Windows asks for
 * less motion or the window is hidden, and nothing left running afterwards. The mini version
 * uses the browser's own animations, so there is no loop working while Nexo is idle.
 */

const calm = window.matchMedia('(prefers-reduced-motion: reduce)')
const still = () => calm.matches || document.hidden

type Playing = ReturnType<typeof animate>
const EASE_OUT: [number, number, number, number] = [0.16, 1, 0.3, 1]

// ---- Search results: each new card rises a little. The whole group ends within 200 ms.
let batch: HTMLElement[] = []

function playBatch() {
  const cards = batch.filter((el) => el.isConnected && el.getBoundingClientRect().top < window.innerHeight)
  batch = []
  if (still()) return
  cards.forEach((el, i) => {
    animate(
      el,
      { opacity: [0, 1], transform: ['translateY(10px)', 'translateY(0px)'] },
      { duration: 0.15, delay: Math.min(i, 5) * 0.01, ease: EASE_OUT },
    ).then(() => {
      el.style.removeProperty('transform')
      el.style.removeProperty('opacity')
    })
  })
}

/** On a result card. Plays only for cards a search brought (not when coming back from a mod's page). */
export function arrive(el: HTMLElement, search: { fresh: boolean }) {
  if (!search.fresh) return
  if (batch.length === 0) queueMicrotask(playBatch)
  batch.push(el)
}

// ---- Tabs: the frame of the chosen tab (its ::before) slides over from the previous one.
/** On a group of tabs (.seg or .tabs). */
export function slideTabs(group: HTMLElement) {
  const chosen = () => group.querySelector<HTMLElement>(':scope > .active')
  let last = chosen()
  let playing: Playing | undefined
  const watch = new MutationObserver(() => {
    const now = chosen()
    if (!now || now === last) return
    const from = last
    last = now
    playing?.cancel()
    if (!from?.isConnected || still()) return
    const a = from.getBoundingClientRect()
    const b = now.getBoundingClientRect()
    const x = a.left + a.width / 2 - (b.left + b.width / 2)
    const y = a.top - b.top
    const run = animate(
      now,
      { transform: [`translate(${x}px, ${y}px)`, 'translate(0px, 0px)'] },
      // pseudoElement works in the mini version but is missing from its types.
      { duration: 0.18, ease: EASE_OUT, pseudoElement: '::before', onComplete: () => run.cancel() } as Parameters<typeof animate>[2],
    )
    playing = run
  })
  watch.observe(group, { subtree: true, attributes: true, attributeFilter: ['class'] })
  return {
    destroy() {
      watch.disconnect()
      playing?.cancel()
    },
  }
}

// ---- Download bar
/**
 * Moves the bar to the real percentage. The fill slides (`clip`) while its picture slides back
 * the same amount (`paint`), so the drawing stays in place and only transform changes.
 */
export function xpFill(clip: HTMLElement, pct: number) {
  const paint = clip.firstElementChild as HTMLElement
  const at = (p: number) => 100 - Math.max(0, Math.min(100, p))
  const LENGTH = 160 // ms
  let shown = pct
  let from = at(pct)
  let since = 0
  let playing: Playing[] = []

  const place = () => {
    playing.forEach((p) => p.cancel())
    playing = []
    from = at(shown)
    clip.style.transform = `translateX(${-at(shown)}%)`
    paint.style.transform = `translateX(${at(shown)}%)`
  }
  place()

  return {
    update(next: number) {
      if (next === shown) return
      const back = next < shown // a new step starting over
      // Where the bar is by the clock, not by what got drawn: news arrive every 100 ms, and on a
      // slow PC reading the screen would start over each time and never move.
      const now = from + (at(shown) - from) * Math.min(1, (performance.now() - since) / LENGTH)
      shown = next
      if (back || still()) return place()
      from = now
      since = performance.now()
      const opts = { duration: LENGTH / 1000, ease: 'linear' as const }
      playing = [
        animate(clip, { transform: [`translateX(${-now}%)`, `translateX(${-at(next)}%)`] }, opts),
        animate(paint, { transform: [`translateX(${now}%)`, `translateX(${at(next)}%)`] }, opts),
      ]
    },
    destroy() {
      playing.forEach((p) => p.cancel())
    },
  }
}
