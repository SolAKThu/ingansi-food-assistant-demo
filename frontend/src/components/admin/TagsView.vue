<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useTagsStore } from '@/stores/tags'

const router = useRouter()
const tags = useTagsStore()

function activate(path: string): void {
  tags.open(tags.tags.find((tag) => tag.path === path) || { title: '工作台', path, closable: path !== '/admin/overview' })
  void router.push(path)
}

function close(path: string): void {
  const nextPath = tags.close(path)
  if (path === tags.activePath || path === router.currentRoute.value.path) void router.push(nextPath)
}

function closeOthers(path: string): void {
  const nextPath = tags.closeOthers(path)
  void router.push(nextPath)
}
</script>

<template>
  <nav class="tags-view" aria-label="页面标签">
    <el-scrollbar>
      <div class="tags-row">
        <el-dropdown v-for="tag in tags.tags" :key="tag.path" trigger="contextmenu" @command="(command: string) => command === 'close' ? close(tag.path) : closeOthers(tag.path)">
          <el-tag :type="tags.activePath === tag.path ? 'primary' : 'info'" :effect="tags.activePath === tag.path ? 'dark' : 'plain'" :closable="tag.closable" class="page-tag" @click="activate(tag.path)" @close="close(tag.path)">{{ tag.title }}</el-tag>
          <template #dropdown><el-dropdown-menu><el-dropdown-item :disabled="!tag.closable" command="close">关闭当前</el-dropdown-item><el-dropdown-item command="others">关闭其他</el-dropdown-item></el-dropdown-menu></template>
        </el-dropdown>
      </div>
    </el-scrollbar>
  </nav>
</template>

<style scoped>
.tags-view { height: 44px; padding: 7px 14px; background: #fff; border-bottom: 1px solid #e8edf3; }.tags-row { display: flex; width: max-content; gap: 7px; }.page-tag { height: 28px; cursor: pointer; user-select: none; }
</style>
