<script lang="ts">
  import { t } from '../lib/i18n'
</script>

<section class="page">
  <header><h1 class="heading">{t('instances.title')}</h1></header>
  <div class="empty card">
    <p>{t('instances.empty')}</p>
    <p class="muted">{t('instances.emptyHint')}</p>
  </div>
</section>

<style>
  .page { padding: 28px 32px; }
  header { margin-bottom: 20px; }
  .empty { padding: 40px; text-align: center; }
  .empty p { margin: 4px 0; }
</style>
