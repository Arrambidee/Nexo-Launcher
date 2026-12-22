<script lang="ts">
  import { onMount } from 'svelte'
  import { t } from '../lib/i18n'
  import { goText } from '../lib/gotext'
  import { toast } from '../lib/state.svelte'
  import { ShareCode } from '../../wailsjs/go/main/App'
  import type { main } from '../../wailsjs/go/models'
  import Modal from './Modal.svelte'

  let { id, name, onclose }: { id: string; name: string; onclose: () => void } = $props()

  let res: main.ShareResult | null = $state(null)
  let copied = $state(false)

  onMount(async () => {
    try {
      res = await ShareCode(id)
    } catch (e) {
      toast(goText(e), 'err')
      onclose()
    }
  })

  async function copy() {
    if (!res) return
    await navigator.clipboard.writeText(res.code)
    copied = true
    toast(t('share.copied'), 'ok')
    setTimeout(() => (copied = false), 2000)
  }

  function select(e: Event) {
    ;(e.currentTarget as HTMLTextAreaElement).select()
  }
</script>

<Modal title={t('share.title') + ' · ' + name} {onclose} width={540}>
  <p class="muted hint">{t('share.hint')}</p>
  {#if res}
    <textarea class="input code" readonly rows="5" onfocus={select}>{res.code}</textarea>
    <div class="meta">
      <span class="faint">{t('share.count', { n: String(res.count), chars: String(res.code.length) })}</span>
      <button class="btn primary" onclick={copy}>{copied ? t('share.copiedShort') : t('share.copy')}</button>
    </div>
    {#if res.skipped?.length}
      <p class="warn">{t('share.skipped', { names: res.skipped.join(', ') })}</p>
    {/if}
    <p class="faint small">{t('share.noConfigs')}</p>
  {:else}
    <p class="faint">…</p>
  {/if}
</Modal>

<style>
  .hint { margin: 0 0 12px; font-size: 13px; }
  .code { width: 100%; height: auto; min-height: 132px; padding: 10px 12px; resize: none; font-family: var(--font-mono); font-size: 12px; line-height: 1.5; word-break: break-all; }
  .meta { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-top: 10px; font-size: 12px; }
  .warn { margin: 12px 0 0; font-size: 12px; color: var(--warning); }
  .small { margin: 10px 0 0; font-size: 12px; }
</style>
