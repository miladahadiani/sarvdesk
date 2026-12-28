<template>
  <el-config-provider :locale="appStore.setting.locale.value">
    <div class="shell" :class="{ slim: appStore.setting.sideIsCollapse }">
      <g-aside/>
      <div class="page">
        <g-header/>
        <main class="app-main">
          <router-view v-slot="{ Component }">
            <keep-alive :include="cachedTags">
              <component :is="Component"/>
            </keep-alive>
          </router-view>
        </main>
      </div>
    </div>
  </el-config-provider>
</template>

<script setup>
  import { useAppStore } from '@/store/app'
  import { useTagsStore } from '@/store/tags'
  import { ref } from 'vue'
  import GAside from '@/layout/components/aside.vue'
  import GHeader from '@/layout/components/header.vue'

  const appStore = useAppStore()
  const cachedTags = ref(useTagsStore().cached)
</script>

<style lang="scss" scoped>
.shell {
  display: grid;
  grid-template-columns: 236px minmax(0, 1fr);
  min-height: 100vh;

  &.slim { grid-template-columns: 68px minmax(0, 1fr); }
}

.page { min-width: 0; padding: 0 32px 40px; }

@media (max-width: 820px) {
  .shell, .shell.slim { grid-template-columns: 60px minmax(0, 1fr); }
  .page { padding: 0 16px 32px; }
}
</style>
