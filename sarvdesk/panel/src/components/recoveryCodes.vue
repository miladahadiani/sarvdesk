<template>
  <div>
    <p class="note">{{ T('RecoveryNote') }}</p>
    <ul>
      <li v-for="c in codes" :key="c">{{ c }}</li>
    </ul>
    <el-button @click="download">{{ T('Download') }}</el-button>
    <el-button @click="handleClipboard(text, $event)">{{ T('Copy') }}</el-button>
  </div>
</template>

<script setup>
  import { computed } from 'vue'
  import { T } from '@/utils/i18n'
  import { handleClipboard } from '@/utils/clipboard'

  const props = defineProps({ codes: { type: Array, required: true } })
  const text = computed(() => props.codes.join('\n'))
  const download = () => {
    const url = URL.createObjectURL(new Blob([`Sarvdesk recovery codes\nEach code works once.\n\n${text.value}\n`], { type: 'text/plain' }))
    Object.assign(document.createElement('a'), { href: url, download: 'sarvdesk-recovery-codes.txt' }).click()
    URL.revokeObjectURL(url)
  }
</script>

<style scoped lang="scss">
.note { margin: 0 0 16px; color: var(--ink-2); line-height: 1.5; }
ul {
  display: grid;
  gap: 8px;
  margin: 0 0 16px;
  padding: 16px 20px;
  list-style: none;
  border-radius: 9px;
  background: var(--action-soft);
  font-size: 16px;
  font-variant-numeric: tabular-nums;
  letter-spacing: .02em;
}
</style>
