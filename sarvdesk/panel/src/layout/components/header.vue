<template>
  <header class="bar">
    <button class="fold" type="button" :aria-label="T('ToggleMenu')" @click="appStore.sideCollapse()">
      <el-icon :size="18"><el-icon-expand v-if="appStore.setting.sideIsCollapse || !wide"/><el-icon-fold v-else/></el-icon>
    </button>
    <h1>{{ T(route.meta?.title) }}</h1>
    <bell/>
    <setting/>
  </header>
</template>

<script setup>
  import { useRoute } from 'vue-router'
  import { useMediaQuery } from '@vueuse/core'
  import Bell from '@/layout/components/bell.vue'
  import Setting from '@/layout/components/setting/index.vue'
  import { useAppStore } from '@/store/app'
  import { T } from '@/utils/i18n'

  const route = useRoute()
  const appStore = useAppStore()
  const wide = useMediaQuery('(min-width: 821px)')
</script>

<style lang="scss" scoped>
.bar {
  position: sticky;
  top: 0;
  z-index: 20;
  display: flex;
  align-items: center;
  gap: 12px;
  height: 76px;
  background: color-mix(in srgb, var(--page) 86%, transparent);
  backdrop-filter: blur(14px);
}

h1 { margin: 0; margin-inline-end: auto; font-size: 24px; font-weight: 620; letter-spacing: -.02em; white-space: nowrap; }

.fold {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  margin-left: -8px;
  border: 0;
  border-radius: 9px;
  background: none;
  color: var(--ink-2);
  cursor: pointer;

  &:hover { background: var(--action-soft); color: var(--action); }
}
@media (max-width: 820px) {
  .bar { height: 64px; gap: 8px; }
  .fold { width: 44px; height: 44px; margin-left: -12px; }
  h1 { overflow: hidden; font-size: 20px; text-overflow: ellipsis; }
}
</style>
