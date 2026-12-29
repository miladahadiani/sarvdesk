<template>
  <aside class="rail" :class="{ open: appStore.setting.menuOpen }">
    <router-link to="/" class="brand">
      <span class="mark"><tree/></span>
      <span class="name">{{ T('Brand') }}</span>
    </router-link>
    <nav>
      <section v-for="group in groups" :key="group.title">
        <h2 v-if="group.title">{{ T(group.title) }}</h2>
        <router-link v-for="r in group.items" :key="r.name" :to="{ name: r.name }" class="link" :title="T(r.meta.title)">
          <el-icon :size="17"><component :is="`el-icon-${r.meta.icon}`"/></el-icon>
          <span>{{ T(r.meta.title) }}</span>
          <b v-if="r.name === 'Messages' && waiting.open" class="count">{{ waiting.open }}</b>
        </router-link>
      </section>
    </nav>
  </aside>
</template>

<script setup>
  import { computed, onUnmounted, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { checkWaiting, waiting } from '@/utils/waiting'
  import { useRouteStore } from '@/store/router'
  import { useAppStore } from '@/store/app'
  import { T } from '@/utils/i18n'
  import Tree from '@/components/brand/tree.vue'

  const layout = [
    { title: '', names: ['Overview', 'Messages', 'Apps', 'Help'] },
    { title: 'NavComputers', names: ['Peer', 'DeviceGroup', 'UserAddressBook', 'UserAddressBookName', 'UserTag'] },
    { title: 'NavPeople', names: ['UserList', 'UserGroup', 'UserToken', 'Oauth'] },
    { title: 'NavActivity', names: ['AuditConn', 'AuditFile', 'LoginLog', 'ShareRecord'] },
    { title: 'NavServer', names: ['EmailAlerts', 'Backup', 'ServerCmd'] },
    { title: 'NavMine', names: ['MyInfo', 'MyPeer', 'MyAddressBookList', 'MyAddressBookCollection', 'MyTagList', 'MyShareRecordList', 'MyLoginLog'] },
  ]
  const appStore = useAppStore()
  const route = useRoute()
  const router = useRouter()
  const check = () => checkWaiting(() => router.push({ name: 'Messages' }))
  watch(() => route.path, check, { immediate: true })
  const timer = setInterval(check, 15000)
  onUnmounted(() => clearInterval(timer))
  const groups = computed(() => {
    const all = useRouteStore().routes.flatMap(r => r.children || [])
    const webClient = appStore.setting.appConfig.web_client
    return layout.map(g => ({
      title: g.title,
      items: g.names.map(n => all.find(r => r.name === n))
        .filter(r => r && (webClient || !r.name.includes('ShareRecord'))),
    })).filter(g => g.items.length)
  })
</script>

<style lang="scss" scoped>
.rail {
  position: sticky;
  top: 0;
  height: 100vh;
  box-sizing: border-box;
  overflow-y: auto;
  scrollbar-width: none;
  padding: 18px 12px 24px;
  background: var(--rail);
  color: var(--rail-ink);
}

.count { margin-inline-start: auto; padding: 1px 8px; border-radius: 99px; background: var(--rail-ink); color: var(--cypress); font-size: 12px; font-weight: 650; }

.brand {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 2px 12px 18px;
  color: #fff;
  text-decoration: none;
  font-size: 18px;
  font-weight: 620;
  letter-spacing: -.01em;

  .mark { height: 34px; }
}

h2 {
  margin: 20px 12px 6px;
  font-size: 12px;
  font-weight: 500;
  color: color-mix(in srgb, var(--rail-ink) 62%, var(--rail));
}

.link {
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 8px 12px;
  border-radius: 9px;
  color: inherit;
  text-decoration: none;
  white-space: nowrap;

  &:hover { background: rgba(255, 255, 255, .06); }
  &.router-link-exact-active { background: var(--rail-active); color: #fff; font-weight: 550; }
  &:focus-visible { outline-color: #fff; outline-offset: -2px; }
}

@media (min-width: 821px) {
  .slim .rail {
    .brand { padding: 2px 13px 18px; }
    .name, .link span { display: none; }
    h2 { height: 1px; margin: 12px; background: rgba(255, 255, 255, .14); font-size: 0; }
    .link { justify-content: center; padding: 10px 0; }
  }
}

@media (max-width: 820px) {
  .rail {
    position: fixed;
    z-index: 30;
    width: min(280px, 84vw);
    height: 100dvh;
    visibility: hidden;
    transform: translateX(-100%);
    transition: transform .22s ease, visibility .22s;
  }
  .rail.open { visibility: visible; transform: none; }
  .link { padding-block: 11px; }
}
@media (prefers-reduced-motion: reduce) { .rail { transition: none; } }
</style>
