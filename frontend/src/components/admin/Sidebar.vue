<script setup lang="ts">
import { Collection, DataAnalysis, DocumentAdd, Food, Grid, Shop, Tickets } from '@element-plus/icons-vue'

defineProps<{ collapsed: boolean; activePath: string }>()
const emit = defineEmits<{ toggle: []; select: [path: string] }>()
</script>

<template>
  <aside class="sidebar" :class="{ collapsed }">
    <button class="sidebar-brand" type="button" aria-label="切换侧边栏" @click="emit('toggle')">
      <el-icon><Shop /></el-icon>
      <span v-show="!collapsed">食在静安</span>
    </button>
    <el-menu :default-active="activePath" :collapse="collapsed" :collapse-transition="false" :unique-opened="true" class="sidebar-menu" @select="(index: string) => emit('select', index)">
      <el-menu-item index="/admin/overview"><el-icon><Grid /></el-icon><template #title>工作台</template></el-menu-item>
      <el-sub-menu index="data">
        <template #title><el-icon><DataAnalysis /></el-icon><span>数据管理</span></template>
        <el-menu-item index="/admin/versions"><el-icon><Collection /></el-icon><template #title>数据版本</template></el-menu-item>
        <el-menu-item index="/admin/imports"><el-icon><DocumentAdd /></el-icon><template #title>数据导入</template></el-menu-item>
        <el-menu-item index="/admin/restaurants"><el-icon><Food /></el-icon><template #title>门店与主题</template></el-menu-item>
      </el-sub-menu>
      <el-menu-item index="/"><el-icon><Tickets /></el-icon><template #title>回到问答</template></el-menu-item>
    </el-menu>
  </aside>
</template>

<style scoped>
.sidebar { display: flex; flex: 0 0 165px; flex-direction: column; width: 165px; min-height: 100vh; overflow: hidden; background: #18222d; transition: width .2s ease, flex-basis .2s ease; }.sidebar.collapsed { flex-basis: 48px; width: 48px; }.sidebar-brand { display: flex; align-items: center; gap: 9px; height: 58px; padding: 0 14px; overflow: hidden; border: 0; color: #f8fafc; background: transparent; cursor: pointer; font-size: 16px; font-weight: 700; white-space: nowrap; }.sidebar-brand .el-icon { flex: 0 0 20px; color: #f7b955; font-size: 21px; }.sidebar.collapsed .sidebar-brand { justify-content: center; padding: 0; }.sidebar-menu { flex: 1; border-right: 0; --el-menu-bg-color: #18222d; --el-menu-text-color: #b6c3d1; --el-menu-active-color: #409eff; --el-menu-hover-bg-color: #1f2d3d; --el-menu-base-level-padding: 17px; }.sidebar-menu:not(.el-menu--collapse) { width: 165px; }.sidebar-menu :deep(.el-menu-item), .sidebar-menu :deep(.el-sub-menu__title) { min-width: 48px; }.sidebar-menu :deep(.el-menu-item.is-active) { background: rgb(64 158 255 / 14%); }.sidebar-menu :deep(.el-sub-menu .el-menu-item) { min-width: 165px; background: #15202c; }.sidebar-menu :deep(.el-sub-menu .el-menu-item:hover) { background: #1f2d3d; }
</style>
