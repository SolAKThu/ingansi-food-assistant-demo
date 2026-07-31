<script setup lang="ts">
import { Calendar, DataAnalysis, Food, UploadFilled } from '@element-plus/icons-vue'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { foodApi } from '@/api/food'
import type { DataVersion } from '@/types/api'

const router = useRouter()
const versions = ref<DataVersion[]>([])
const loading = ref(false)
const errorMessage = ref('')

async function load(): Promise<void> {
  loading.value = true
  errorMessage.value = ''
  try {
    versions.value = (await foodApi.listDataVersions(undefined, 5)).items
  } catch {
    errorMessage.value = '暂时无法读取数据版本。'
  } finally {
    loading.value = false
  }
}

onMounted(() => void load())
</script>

<template>
  <section class="admin-page">
    <div class="overview-heading"><div><h1 class="section-title">工作台</h1><p class="muted">管理静安寺本地美食问答助手的脱敏演示数据。</p></div><el-button type="primary" :icon="UploadFilled" @click="router.push('/admin/imports')">导入数据</el-button></div>
    <el-alert class="demo-notice overview-alert" title="仅允许导入已获授权或虚构/脱敏的门店资料与评论主题摘要，禁止导入评论原文、用户信息、图片。" type="warning" :closable="false" show-icon />
    <div class="metric-grid">
      <article class="metric-card"><el-icon><DataAnalysis /></el-icon><div><strong>{{ versions.length }}</strong><span>已读取数据版本</span></div></article>
      <article class="metric-card"><el-icon><Food /></el-icon><div><strong>{{ versions.reduce((sum, item) => sum + (item.restaurant_count || 0), 0) }}</strong><span>门店记录</span></div></article>
      <article class="metric-card"><el-icon><Calendar /></el-icon><div><strong>静安寺</strong><span>默认检索中心</span></div></article>
    </div>
    <section class="data-section"><div class="section-toolbar"><div><h2>最近数据版本</h2><p>导入成功的数据将由后端按状态和版本控制是否参与问答。</p></div><el-button text type="primary" @click="router.push('/admin/versions')">查看全部</el-button></div>
      <el-alert v-if="errorMessage" :title="errorMessage" type="error" :closable="false" />
      <el-skeleton v-else-if="loading" :rows="4" animated />
      <el-empty v-else-if="!versions.length" description="还没有可展示的数据版本" />
      <el-table v-else :data="versions"><el-table-column prop="display_name" label="版本名称" min-width="180" /><el-table-column prop="version_code" label="版本编码" min-width="130" /><el-table-column label="演示数据" width="100"><template #default="scope"><el-tag :type="scope.row.is_demo ? 'warning' : 'success'" size="small">{{ scope.row.is_demo ? '是' : '否' }}</el-tag></template></el-table-column><el-table-column label="更新时间" min-width="180"><template #default="scope">{{ new Date(scope.row.updated_at).toLocaleString('zh-CN') }}</template></el-table-column></el-table>
    </section>
  </section>
</template>

<style scoped>
.overview-heading, .section-toolbar { display: flex; justify-content: space-between; align-items: flex-start; gap: 16px; }.overview-heading p, .section-toolbar p { margin: 7px 0 0; }.overview-alert { margin-top: 20px; }.metric-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 14px; margin-top: 18px; }.metric-card { display: flex; gap: 13px; align-items: center; padding: 19px; border: 1px solid #e4eaf1; border-radius: 11px; background: #fff; }.metric-card .el-icon { padding: 9px; border-radius: 9px; color: #409eff; background: #ecf5ff; font-size: 24px; }.metric-card div { display: grid; gap: 3px; }.metric-card strong { font-size: 22px; }.metric-card span { color: #718096; font-size: 13px; }.data-section { margin-top: 18px; padding: 18px; border: 1px solid #e4eaf1; border-radius: 11px; background: #fff; }.section-toolbar h2 { margin: 0; font-size: 16px; }.section-toolbar p { color: #718096; font-size: 13px; }.data-section :deep(.el-table) { margin-top: 16px; } @media (max-width: 760px) { .metric-grid { grid-template-columns: 1fr; } }
</style>
