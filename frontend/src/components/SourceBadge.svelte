<script lang="ts">
  import mrLogo from '../assets/modrinth.png'
  import cfLogo from '../assets/curseforge.png'
  import { OpenURL } from '../../wailsjs/go/main/App'
  import { t } from '../lib/i18n'

  /**
   * Modrinth / CurseForge logos. `labeled` shows them as small tags with the site's name.
   * Pass URLs to make them links to the project pages.
   */
  let {
    source,
    size = 18,
    mrUrl = '',
    cfUrl = '',
    labeled = false,
  }: { source: string; size?: number; mrUrl?: string; cfUrl?: string; labeled?: boolean } = $props()

  const showMr = $derived(source === 'modrinth' || source === 'both')
  const showCf = $derived(source === 'curseforge' || source === 'both')

  function open(url: string, e: Event) {
    e.preventDefault()
    e.stopPropagation()
    OpenURL(url)
  }
</script>

{#snippet item(logo: string, name: string, cls: string, url: string)}
  {#if url}
    <a class="src {cls}" class:labeled href={url} onclick={(e) => open(url, e)} title={t('source.openOn', { src: name })}>
      <img src={logo} alt={name} width={size} height={size} />{#if labeled}<span>{name}</span>{/if}
    </a>
  {:else}
    <span class="src {cls}" class:labeled title={name}>
      <img src={logo} alt={name} width={size} height={size} />{#if labeled}<span>{name}</span>{/if}
    </span>
  {/if}
{/snippet}

<span class="badge">
  {#if showMr}{@render item(mrLogo, 'Modrinth', 'mr', mrUrl)}{/if}
  {#if showCf}{@render item(cfLogo, 'CurseForge', 'cf', cfUrl)}{/if}
  {#if source === 'manual'}
    <span class="manual" title={t('source.manualHint')}>{t('browse.tag.manual')}</span>
  {/if}
</span>

<style>
  .badge { display: inline-flex; align-items: center; gap: 6px; flex-shrink: 0; }
  img { display: block; object-fit: contain; }
  .src { display: inline-flex; align-items: center; border-radius: var(--radius-xs); transition: background 150ms, filter 150ms; }
  a.src:hover { text-decoration: none; filter: brightness(1.2); }
  .src:not(.labeled) { padding: 2px; margin: -2px; }
  .src.labeled { gap: 5px; padding: 3px 8px; font-family: var(--font-mono); font-size: 11px; font-weight: 600; line-height: 1.3; }
  .src.labeled.mr { background: var(--modrinth-bg); color: var(--modrinth); }
  .src.labeled.cf { background: var(--curseforge-bg); color: var(--curseforge); }
  .manual {
    font-family: var(--font-mono); font-size: 11px; font-weight: 600;
    color: var(--text-dim); background: var(--bg-elevated); border-radius: var(--radius-xs); padding: 3px 8px;
  }
</style>
