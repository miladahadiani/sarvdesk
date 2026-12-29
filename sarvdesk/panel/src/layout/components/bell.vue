<template>
  <el-popover v-if="isAdmin" v-model:visible="open" trigger="click" :width="360" placement="bottom-end" popper-class="alerts" @hide="markAlertsSeen">
    <template #reference>
      <button class="bell" type="button" :aria-label="waiting.unseen ? L('New alerts: {0}', [waiting.unseen]) : L('Alerts')">
        <el-icon :size="21"><el-icon-bell/></el-icon>
        <b v-if="waiting.unseen">{{ waiting.unseen }}</b>
      </button>
    </template>
    <h2>{{ L('Alerts') }}</h2>
    <p v-if="!waiting.alerts.length">{{ L('No alerts yet.') }}</p>
    <ul v-else>
      <li v-for="a in waiting.alerts" :key="a.id" :class="{ fresh: a.id > before }">
        <strong>{{ P(a.subject) }}</strong>
        <p>{{ P(a.text) }}</p>
        <time>{{ showDate(a.at, true) }}</time>
      </li>
    </ul>
    <button v-if="waiting.alerts.length" class="all" type="button" @click="showAll">{{ L('See all alerts') }}</button>
  </el-popover>
</template>

<script setup>
  import { computed, onUnmounted, ref, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useUserStore } from '@/store/user'
  import { L, P, showDate } from '@/utils/i18n'
  import { checkWaiting, markAlertsSeen, waiting } from '@/utils/waiting'

  const route = useRoute()
  const router = useRouter()
  const isAdmin = computed(() => useUserStore().route_names.includes('*'))
  const open = ref(false)
  const before = ref(0)
  watch(open, now => { if (now) before.value = Number(localStorage.getItem('alert_seen')) || 0 })

  const showAll = () => { open.value = false; router.push({ name: 'Alerts' }) }
  const check = () => checkWaiting(() => router.push({ name: 'Messages' }), () => { open.value = true })
  watch(() => route.path, check, { immediate: true })
  const timer = setInterval(check, 15000)
  onUnmounted(() => clearInterval(timer))
</script>

<style lang="scss" scoped>
.bell {
  position: relative;
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border: 0;
  border-radius: 9px;
  background: none;
  color: var(--ink);
  cursor: pointer;

  &:hover { background: var(--action-soft); color: var(--action); }
  b {
    position: absolute;
    top: 0;
    inset-inline-end: -2px;
    min-width: 18px;
    box-sizing: border-box;
    padding: 0 5px;
    border-radius: 99px;
    background: var(--alert);
    color: var(--surface);
    font-size: 11px;
    line-height: 18px;
  }
}
h2 { margin: 2px 0 6px; font-size: 16px; font-weight: 620; color: var(--ink); }
ul { max-height: min(60vh, 480px); margin: 0 -12px; padding: 0; overflow-y: auto; list-style: none; }
li { padding: 12px; border-top: 1px solid var(--line); }
li.fresh { background: var(--action-soft); }
strong { color: var(--ink); font-weight: 600; }
strong::first-letter { text-transform: uppercase; }
p { margin: 3px 0 5px; color: var(--ink-2); line-height: 1.5; overflow-wrap: anywhere; }
.all {
  display: block;
  width: calc(100% + 24px);
  margin: 0 -12px -12px;
  padding: 12px;
  border: 0;
  border-top: 1px solid var(--line);
  border-radius: 0 0 14px 14px;
  background: none;
  color: var(--action);
  font: inherit;
  font-weight: 550;
  cursor: pointer;
  &:hover { background: var(--action-soft); }
}
time { color: var(--ink-2); font-size: 12px; }
</style>
