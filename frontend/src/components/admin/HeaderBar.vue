<script setup lang="ts">
import { Expand, Fold, SwitchButton } from '@element-plus/icons-vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

defineProps<{ collapsed: boolean }>()
const emit = defineEmits<{ toggle: [] }>()
const router = useRouter()
const auth = useAuthStore()

function logout(): void {
  auth.logout()
  void router.replace('/admin/login')
}
</script>

<template>
  <header class="header-bar">
    <el-button text class="collapse-button" :icon="collapsed ? Expand : Fold" aria-label="切换侧边栏" @click="emit('toggle')" />
    <div class="header-right">
      <el-tag size="small" type="warning" effect="plain">演示数据</el-tag>
      <el-dropdown @command="logout">
        <button class="account-button" type="button">{{ auth.admin?.username || '管理员' }} <el-icon><SwitchButton /></el-icon></button>
        <template #dropdown><el-dropdown-menu><el-dropdown-item command="logout">退出登录</el-dropdown-item></el-dropdown-menu></template>
      </el-dropdown>
    </div>
  </header>
</template>

<style scoped>
.header-bar { display: flex; height: 54px; align-items: center; justify-content: space-between; padding: 0 18px; background: #fff; border-bottom: 1px solid #e8edf3; }.collapse-button { color: #536273; font-size: 19px; }.header-right { display: flex; align-items: center; gap: 13px; }.account-button { display: inline-flex; align-items: center; gap: 5px; border: 0; color: #334155; background: transparent; cursor: pointer; }
</style>
