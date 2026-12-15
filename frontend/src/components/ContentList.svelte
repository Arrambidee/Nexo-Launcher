<script lang="ts">
  import { t, type StringKey } from '../lib/i18n'
  import { OpenURL } from '../../wailsjs/go/main/App'
  import type { instance } from '../../wailsjs/go/models'

  let { inst }: { inst: instance.Instance } = $props()
  const items = $derived([...(inst.content ?? [])].sort((a, b) => a.title.localeCompare(b.title)))

  function open(url: string, e: Event) {
    e.preventDefault()
    OpenURL(url)
  }
</script>

{#if items.length === 0}
  <p class="muted empty card">{t('instances.noContent')}</p>
{:else}
  <div class="list card">
    {#each items as c (c.type + c.fileName)}
      <div class="row" class:off={!c.enabled}>
        {#if c.iconUrl}<img src={c.iconUrl} alt="" loading="lazy" />{:else}<div class="ph"></div>{/if}
        <div class="main">
          <div class="title">
            {#if c.pageUrl}<a href={c.pageUrl} onclick={(e) => open(c.pageUrl!, e)}>{c.title}</a>{:else}{c.title}{/if}
            {#if c.author}<span class="faint">{t('common.by')} {c.author}</span>{/if}
            {#if c.dependency}<span class="faint dep">{t('instances.dependency')}</span>{/if}
          </div>
          <div class="faint file">{c.fileName}{c.versionNumber ? ` · ${c.versionNumber}` : ''}</div>
        </div>
        <span class="tag {c.source}">{t(`browse.tag.${c.source === 'manual' ? 'manual' : c.source}` as StringKey)}</span>
      </div>
    {/each}
  </div>
{/if}

<style>
  .empty { padding: 24px; text-align: center; margin: 0; }
  .list { display: flex; flex-direction: column; }
  .row { display: flex; gap: 12px; align-items: center; padding: 9px 14px; border-bottom: 1px solid var(--line); }
  .row:last-child { border-bottom: none; }
  .row.off { opacity: 0.5; }
  img, .ph { width: 32px; height: 32px; border-radius: 4px; flex-shrink: 0; background: var(--bg-3); object-fit: cover; }
  .main { flex: 1; min-width: 0; }
  .title { display: flex; gap: 8px; align-items: baseline; font-size: 13.5px; }
  .title a { color: var(--text); font-weight: 600; }
  .title span { font-size: 12px; }
  .dep { font-style: italic; }
  .file { font-size: 11.5px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
</style>
