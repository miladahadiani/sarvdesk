<template>
  <el-config-provider :locale="appStore.setting.locale.value">
    <div class="shell" :class="{ slim: appStore.setting.sideIsCollapse }">
      <g-aside/>
      <div v-if="appStore.setting.menuOpen" class="shade" @click="appStore.setting.menuOpen = false"></div>
      <div class="page">
        <g-header/>
        <main class="app-main">
          <router-view v-slot="{ Component }">
            <keep-alive :include="cachedTags">
              <component :is="Component"/>
            </keep-alive>
          </router-view>
        </main>
        <site-footer/>
      </div>
    </div>
  </el-config-provider>
</template>

<script setup>
  import { useAppStore } from '@/store/app'
  import { useTagsStore } from '@/store/tags'
  import { onMounted, onUnmounted, ref, watch } from 'vue'
  import { useRoute } from 'vue-router'
  import SiteFooter from '@/components/siteFooter.vue'
  import GAside from '@/layout/components/aside.vue'
  import GHeader from '@/layout/components/header.vue'

  const appStore = useAppStore()
  const cachedTags = ref(useTagsStore().cached)
  const closeMenu = () => { appStore.setting.menuOpen = false }
  const onKey = e => { if (e.key === 'Escape') closeMenu() }
  watch(useRoute(), closeMenu)
  onMounted(() => addEventListener('keydown', onKey))
  onUnmounted(() => removeEventListener('keydown', onKey))
</script>

<style lang="scss" scoped>
.shell {
  display: grid;
  grid-template-columns: 236px minmax(0, 1fr);
  min-height: 100vh;

  &.slim { grid-template-columns: 68px minmax(0, 1fr); }
}

.page { display: flex; flex-direction: column; box-sizing: border-box; min-width: 0; min-height: 100vh; padding: 0 32px 24px; }
.app-main { flex: 1; }

@media (max-width: 820px) {
  .shell, .shell.slim { grid-template-columns: minmax(0, 1fr); }
  .page { padding: 0 16px 20px; }
  .shade { position: fixed; inset: 0; z-index: 29; background: rgba(6, 18, 15, .5); }
}
</style>
