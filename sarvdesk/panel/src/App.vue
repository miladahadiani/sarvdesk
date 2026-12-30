<template>
  <router-view/>
  <!-- Pages inside the panel and the sign-in page have their own footer. -->
  <site-footer v-if="route.name && route.name !== 'Login' && !route.matched.some(r => r.components?.default === Layout)" class="outside"/>
</template>

<script setup>
  import { useRoute } from 'vue-router'
  import SiteFooter from '@/components/siteFooter.vue'
  import Layout from '@/layout/index.vue'

  const route = useRoute()
</script>

<style>
.outside { box-sizing: border-box; min-height: 56px; padding: 16px 24px; justify-content: center; background: var(--surface); }
</style>
