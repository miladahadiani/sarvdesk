<template>
  <footer>
    <span>© <bdi>{{ new Date().getFullYear() }}</bdi> {{ L('Sarvsepid Company') }}</span>
    <span>{{ L('Sarvdesk is a product of Sarvsepid Company and is based on RustDesk.') }}</span>
    <span>{{ L('Source code:') }} <a href="https://github.com/miladahadiani/sarvdesk" target="_blank" rel="noopener" dir="ltr">github.com/miladahadiani/sarvdesk</a></span>
  </footer>
</template>

<script setup>
  import { L } from '@/utils/i18n'
</script>

<style scoped lang="scss">
footer { display: flex; flex-wrap: wrap; gap: 4px 18px; padding-block: 28px 4px; color: var(--ink-2); font-size: 12.5px; line-height: 1.6; }
a { color: inherit; overflow-wrap: anywhere; }
a:hover { color: var(--action); }
</style>
