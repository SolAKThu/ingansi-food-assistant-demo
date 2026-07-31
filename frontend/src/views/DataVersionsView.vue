<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { foodApi } from '@/api/food'
import type { DataVersion } from '@/types/api'

const loading = ref(false)
const errorMessage = ref('')
const versions = ref<DataVersion[]>([])
const status = ref<'all' | NonNullable<DataVersion['status']>>('all')

async function load(): Promise<void> {
  loading.value = true
  errorMessage.value = ''
  try {
    versions.value = (await foodApi.listDataVersions(status.value === 'all' ? undefined : status.value, 100)).items
  } catch {
    errorMessage.value = '无法获取数据版本列表。'
  } finally {
    loading.value = false
  }
}

onMounted(() => void load())
</script>

<template>
  <section class="admin-page">
    <div class="version-heading"><div><h1 class="section-title">数据版本</h1><p class="muted">每次双 CSV 导入都会创建可追溯的数据版本。</p></div><el-select v-model="status" style="width: 140px" @change="load"><el-option label="全部状态" value="all" /><el-option label="生效中" value="active" /><el-option label="导入中" value="importing" /><el-option label="已归档" value="archived" /><el-option label="导入失败" value="failed" /></el-select></div>
    <section class="table-panel"><el-alert v-if="errorMessage" :title="errorMessage" type="error" :closable="false" /><el-table v-loading="loading" :data="versions" empty-text="暂无符合条件的数据版本"><el-table-column prop="display_name" label="版本名称" min-width="180" /><el-table-column prop="version_code" label="版本编码" min-width="150" /><el-table-column label="状态" width="110"><template #default="scope"><el-tag size="small" :type="scope.row.status === 'active' ? 'success' : scope.row.status === 'failed' ? 'danger' : 'info'">{{ scope.row.status || '未知' }}</el-tag></template></el-table-column><el-table-column label="门店" width="100"><template #default="scope">{{ scope.row.restaurant_count ?? '—' }}</template></el-table-column><el-table-column label="主题摘要" width="120"><template #default="scope">{{ scope.row.review_summary_count ?? '—' }}</template></el-table-column><el-table-column label="演示数据" width="105"><template #default="scope"><el-tag size="small" :type="scope.row.is_demo ? 'warning' : 'success'">{{ scope.row.is_demo ? '是' : '否' }}</el-tag></template></el-table-column><el-table-column label="更新时间" min-width="180"><template #default="scope">{{ new Date(scope.row.updated_at).toLocaleString('zh-CN') }}</template></el-table-column></el-table></section>
  </section>
</template>

<style scoped>
.version-heading { display: flex; align-items: start; justify-content: space-between; gap: 16px; }.version-heading p { margin: 7px 0 0; }.table-panel { margin-top: 18px; padding: 18px; border: 1px solid #e4eaf1; border-radius: 11px; background: #fff; }.table-panel :deep(.el-alert) { margin-bottom: 14px; }
</style>
