<script lang="ts">
  import mrLogo from '../assets/modrinth.png'
  import cfLogo from '../assets/curseforge.png'
  import { OpenURL } from '../../wailsjs/go/main/App'
  import { t } from '../lib/i18n'

  /** Modrinth / CurseForge logos instead of text tags. Pass URLs to make them links to the project pages. */
  let {
    source,
    size = 18,
    mrUrl = '',
    cfUrl = '',
  }: { source: string; size?: number; mrUrl?: string; cfUrl?: string } = $props()

  const showMr = $derived(source === 'modrinth' || source === 'both')
  const showCf = $derived(source === 'curseforge' || source === 'both')

  function open(url: string, e: Event) {
    e.preventDefault()
    e.stopPropagation()
    OpenURL(url)
  }
</script>

<span class="badge">
  {#if showMr}
    {#if mrUrl}
      <a href={mrUrl} onclick={(e) => open(mrUrl, e)} title={t('source.openOn', { src: 'Modrinth' })}><img src={mrLogo} alt="Modrinth" width={size} height={size} /></a>
    {:else}
      <img src={mrLogo} alt="Modrinth" title="Modrinth" width={size} height={size} />
    {/if}
  {/if}
  {#if showCf}
    {#if cfUrl}
      <a href={cfUrl} onclick={(e) => open(cfUrl, e)} title={t('source.openOn', { src: 'CurseForge' })}><img src={cfLogo} alt="CurseForge" width={size} height={size} /></a>
    {:else}
      <img src={cfLogo} alt="CurseForge" title="CurseForge" width={size} height={size} />
    {/if}
  {/if}
  {#if source === 'manual'}
    <span class="manual" title={t('source.manualHint')}>{t('browse.tag.manual')}</span>
  {/if}
</span>

<style>
  .badge { display: inline-flex; align-items: center; gap: 6px; flex-shrink: 0; }
  img { display: block; object-fit: contain; }
  a { display: inline-flex; border-radius: 4px; padding: 2px; margin: -2px; transition: background 0.12s; }
  a:hover { background: rgba(255, 255, 255, 0.08); text-decoration: none; }
  .manual {
    font-family: var(--font-label); font-size: 10px; letter-spacing: 0.12em; text-transform: uppercase;
    color: var(--text-dim); border: 1px solid var(--line-strong); border-radius: 3px; padding: 1px 6px;
  }
</style>
