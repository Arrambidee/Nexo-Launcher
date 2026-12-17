<script lang="ts">
  import { t } from '../lib/i18n'
  import { ClipboardGetText, ClipboardSetText } from '../../wailsjs/runtime/runtime'

  /**
   * Right-click menu for text: Cut / Copy / Paste / Select all on text fields, Copy on
   * selected text elsewhere. The browser menu stays off (Wails hides it in builds).
   */
  type Field = HTMLInputElement | HTMLTextAreaElement
  type Menu = { x: number; y: number; field: Field | null; editable: boolean; selected: string }
  let menu: Menu | null = $state(null)

  const textTypes = ['text', 'search', 'url', 'email', 'number', 'password', 'tel', '']

  function asField(el: EventTarget | null): Field | null {
    if (el instanceof HTMLTextAreaElement) return el
    if (el instanceof HTMLInputElement && textTypes.includes(el.type)) return el
    return null
  }

  function fieldSelection(f: Field): string {
    if (f.selectionStart == null || f.selectionEnd == null) return ''
    return f.value.slice(f.selectionStart, f.selectionEnd)
  }

  function oncontextmenu(e: MouseEvent) {
    const field = asField(e.target)
    const selected = field ? fieldSelection(field) : (window.getSelection()?.toString() ?? '')
    if (!field && !selected) {
      menu = null
      return
    }
    e.preventDefault()
    field?.focus()
    menu = {
      x: Math.min(e.clientX, innerWidth - 190),
      y: Math.min(e.clientY, innerHeight - 170),
      field,
      editable: !!field && !field.readOnly && !field.disabled,
      selected,
    }
  }


  async function copy(m: Menu) {
    if (m.selected) await ClipboardSetText(m.selected)
  }

  async function cut(m: Menu) {
    if (!m.field || !m.selected) return
    await ClipboardSetText(m.selected)
    m.field.focus()
    // execCommand keeps undo and fires the input event Svelte listens to.
    document.execCommand('delete')
  }

  async function paste(m: Menu) {
    if (!m.field) return
    const text = await ClipboardGetText()
    m.field.focus()
    if (text) document.execCommand('insertText', false, text)
  }

  function selectAll(m: Menu) {
    m.field?.focus()
    m.field?.select()
  }

  function run(fn: (m: Menu) => unknown) {
    const m = menu
    menu = null
    if (m) fn(m)
  }
</script>

<svelte:window
  {oncontextmenu}
  onclick={() => (menu = null)}
  onkeydown={(e) => { if (e.key === 'Escape') menu = null }}
  onblur={() => (menu = null)}
  onresize={() => (menu = null)}
/>

{#if menu}
  {@const m = menu}
  <div class="tmenu pop" style="left:{m.x}px; top:{m.y}px" role="menu">
    {#if m.editable}
      <button role="menuitem" disabled={!m.selected} onclick={() => run(cut)}>{t('text.cut')}<span class="mono">Ctrl+X</span></button>
    {/if}
    <button role="menuitem" disabled={!m.selected} onclick={() => run(copy)}>{t('text.copy')}<span class="mono">Ctrl+C</span></button>
    {#if m.editable}
      <button role="menuitem" onclick={() => run(paste)}>{t('text.paste')}<span class="mono">Ctrl+V</span></button>
    {/if}
    {#if m.field}
      <div class="sep"></div>
      <button role="menuitem" onclick={() => run(selectAll)}>{t('text.selectAll')}<span class="mono">Ctrl+A</span></button>
    {/if}
  </div>
{/if}

<style>
  .tmenu {
    position: fixed; z-index: 200; min-width: 180px; display: flex; flex-direction: column; padding: 5px;
    background: var(--bg-elevated); border: 1px solid var(--border-default); border-radius: var(--radius); box-shadow: var(--shadow-toast);
  }
  button {
    display: flex; justify-content: space-between; align-items: center; gap: 18px; background: none; border: none;
    padding: 8px 12px; border-radius: var(--radius-sm); cursor: pointer; font-size: 13px; color: var(--text); text-align: left;
  }
  button:hover:not(:disabled) { background: var(--bg-surface-hover); }
  button:disabled { color: var(--text-faint); cursor: default; }
  .mono { font-size: 11px; color: var(--text-faint); }
  .sep { height: 1px; background: var(--border-subtle); margin: 4px 6px; }
</style>
