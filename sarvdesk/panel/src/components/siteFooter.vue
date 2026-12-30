<template>
  <footer>
    <span>© <bdi>{{ new Date().getFullYear() }}</bdi> {{ L('Sarvsepid Company') }}</span>
    <span>{{ L('Based on RustDesk') }}</span>
  </footer>
</template>

<script setup>
  import { L } from '@/utils/i18n'
</script>

<style scoped lang="scss">
footer { display: flex; flex-wrap: wrap; gap: 4px 20px; padding-block: 28px 4px; color: var(--ink-2); font-size: 12.5px; line-height: 1.6; }
</style>
