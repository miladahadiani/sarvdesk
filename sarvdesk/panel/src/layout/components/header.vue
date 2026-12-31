<template>
  <header class="bar">
    <button class="fold" type="button" :aria-label="T('ToggleMenu')" @click="appStore.sideCollapse()">
      <el-icon :size="18"><el-icon-expand v-if="appStore.setting.sideIsCollapse || !wide"/><el-icon-fold v-else/></el-icon>
    </button>
    <h1>{{ T(route.meta?.title) }}</h1>
    <div class="end">
      <router-link v-if="topic" class="about" :to="{ name: 'Help', query: { topic } }" :title="L('Help with this page')" :aria-label="L('Help with this page')"><el-icon :size="20"><el-icon-question-filled/></el-icon></router-link>
      <bell/>
      <setting/>
    </div>
  </header>
</template>

<script setup>
  import { computed } from 'vue'
  import { useRoute } from 'vue-router'
  import { useMediaQuery } from '@vueuse/core'
  import Bell from '@/layout/components/bell.vue'
  import Setting from '@/layout/components/setting/index.vue'
  import { useAppStore } from '@/store/app'
  import { L, T } from '@/utils/i18n'

  // Where the help explains each page.
  const TOPICS = {
    Overview: 'overview', Map: 'map', Messages: 'requests', Alerts: 'alerts', Apps: 'apps', Peer: 'all-computers', DeviceGroup: 'access', CustomerAccess: 'customer-access',
    UserAddressBook: 'books', UserAddressBookName: 'books', UserTag: 'books', UserList: 'team-pages', UserAdd: 'team-pages', UserEdit: 'team-pages', UserGroup: 'team-pages', UserToken: 'team-pages', Oauth: 'team-pages',
    Report: 'report', AuditConn: 'activity-pages', AuditFile: 'activity-pages', LoginLog: 'activity-pages', ServerStatus: 'status', UbuntuUpdates: 'updates', EmailAlerts: 'alerts', Backup: 'backup', ServerCmd: 'server-tools',
    MyInfo: 'my-pages', MyPeer: 'my-pages', MyAddressBookList: 'my-pages', MyAddressBookCollection: 'my-pages', MyTagList: 'my-pages', MyLoginLog: 'my-pages',
  }
  const route = useRoute()
  const topic = computed(() => TOPICS[route.name])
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

h1 { margin: 0; font-size: 24px; font-weight: 620; letter-spacing: -.02em; white-space: nowrap; }

.about { display: grid; place-items: center; width: 36px; height: 36px; border-radius: 9px; color: var(--ink-2); }
.about:hover { background: var(--action-soft); color: var(--action); }
.end { display: flex; align-items: center; gap: 12px; margin-inline-start: auto; }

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
  .end { gap: 0; }
  .fold { width: 44px; height: 44px; margin-left: -12px; }
  .about { width: 34px; height: 44px; }
  h1 { overflow: hidden; font-size: 20px; text-overflow: ellipsis; }
}
</style>
