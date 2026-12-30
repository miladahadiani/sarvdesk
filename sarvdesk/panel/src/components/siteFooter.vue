<template>
  <footer>
    <span>© <bdi>{{ new Date().getFullYear() }}</bdi> {{ L('Sarvsepid Company') }}</span>
    <span>{{ L('Based on RustDesk') }}</span>
    <a href="https://github.com/miladahadiani/sarvdesk" target="_blank" rel="noopener">{{ L('Source code') }}</a>
  </footer>
</template>

<script setup>
  import { L } from '@/utils/i18n'
</script>

<style scoped lang="scss">
footer { display: flex; flex-wrap: wrap; gap: 4px 20px; padding-block: 28px 4px; color: var(--ink-2); font-size: 12.5px; line-height: 1.6; }
a { color: inherit; text-decoration: none; }
a:hover, a:focus-visible { color: var(--action); text-decoration: underline; text-underline-offset: 3px; }
</style>
