<template>
  <header class="bar">
    <button class="fold" type="button" :aria-label="T('ToggleMenu')" @click="appStore.sideCollapse()">
      <el-icon :size="18"><el-icon-expand v-if="appStore.setting.sideIsCollapse"/><el-icon-fold v-else/></el-icon>
    </button>
    <h1>{{ T(route.meta?.title) }}</h1>
    <setting/>
  </header>
</template>

<script setup>
  import { useRoute } from 'vue-router'
  import Setting from '@/layout/components/setting/index.vue'
  import { useAppStore } from '@/store/app'
  import { T } from '@/utils/i18n'

  const route = useRoute()
  const appStore = useAppStore()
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

h1 { margin: 0; font-size: 24px; font-weight: 620; letter-spacing: -.02em; white-space: nowrap; }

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
@media (max-width: 820px) { .fold { display: none; } h1 { font-size: 20px; } }
</style>
