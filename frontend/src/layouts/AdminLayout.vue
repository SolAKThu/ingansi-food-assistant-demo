<script setup lang="ts">
import { watch, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import HeaderBar from '@/components/admin/HeaderBar.vue'
import Sidebar from '@/components/admin/Sidebar.vue'
import TagsView from '@/components/admin/TagsView.vue'
import { useTagsStore } from '@/stores/tags'

const route = useRoute()
const router = useRouter()
const tags = useTagsStore()
const collapsed = ref(false)

watch(
  () => route.fullPath,
  () => {
    const title = typeof route.meta.title === 'string' ? route.meta.title : '工作台'
    tags.open({ title, path: route.path, closable: route.path !== '/admin/overview' })
  },
  { immediate: true },
)

function navigate(path: string): void {
  void router.push(path)
}
</script>

<template>
  <div class="admin-layout">
    <Sidebar :collapsed="collapsed" :active-path="route.path" @toggle="collapsed = !collapsed" @select="navigate" />
    <div class="admin-main">
      <HeaderBar :collapsed="collapsed" @toggle="collapsed = !collapsed" />
      <TagsView />
      <main class="admin-content"><RouterView /></main>
    </div>
  </div>
</template>

<style scoped>
.admin-layout { display: flex; min-height: 100vh; background: #f5f7fa; }.admin-main { display: flex; flex: 1; flex-direction: column; min-width: 0; }.admin-content { flex: 1; min-width: 0; }
</style>
