<script setup lang="ts">
import type { UploadFile } from 'element-plus'
import { Download, UploadFilled } from '@element-plus/icons-vue'
import { computed, ref } from 'vue'
import { failedImportJobFromDetails } from '@/api/import-job'
import { ApiError } from '@/api/http'
import { foodApi } from '@/api/food'
import type { ImportJob } from '@/types/api'

const versionCode = ref('')
const displayName = ref('')
const restaurantsFile = ref<File | null>(null)
const summariesFile = ref<File | null>(null)
const submitting = ref(false)
const errorMessage = ref('')
const job = ref<ImportJob | null>(null)
const canSubmit = computed(() => Boolean(versionCode.value.trim() && displayName.value.trim() && restaurantsFile.value && summariesFile.value))

function setFile(file: UploadFile, type: 'restaurants' | 'summaries'): void {
  if (!file.name.toLowerCase().endsWith('.csv') || !file.raw) {
    errorMessage.value = '请上传 UTF-8 编码的 CSV 文件。'
    return
  }
  errorMessage.value = ''
  if (type === 'restaurants') restaurantsFile.value = file.raw
  else summariesFile.value = file.raw
}

function removeFile(_file: UploadFile, type: 'restaurants' | 'summaries'): void {
  if (type === 'restaurants') restaurantsFile.value = null
  else summariesFile.value = null
}

async function submit(): Promise<void> {
  if (!canSubmit.value || !restaurantsFile.value || !summariesFile.value) return
  submitting.value = true
  errorMessage.value = ''
  try {
    const response = await foodApi.createImport(versionCode.value.trim(), displayName.value.trim(), restaurantsFile.value, summariesFile.value)
    job.value = response.job
  } catch (error: unknown) {
    if (error instanceof ApiError) {
      job.value = failedImportJobFromDetails(error.details)
      errorMessage.value = error.message
    } else {
      errorMessage.value = '导入请求失败，请稍后重试。'
    }
  } finally {
    submitting.value = false
  }
}

async function downloadErrors(): Promise<void> {
  if (!job.value) return
  try {
    const blob = await foodApi.downloadImportErrors(job.value.id)
    const url = URL.createObjectURL(blob)
    const anchor = document.createElement('a')
    anchor.href = url
    anchor.download = `import-${job.value.id}-errors.csv`
    document.body.append(anchor)
    anchor.click()
    anchor.remove()
    URL.revokeObjectURL(url)
  } catch (error: unknown) {
    errorMessage.value = error instanceof ApiError ? error.message : '错误 CSV 暂不可下载。'
  }
}
</script>

<template>
  <section class="admin-page">
    <h1 class="section-title">数据导入</h1><p class="muted">一次导入须同时上传门店 CSV 与评论主题摘要 CSV；原始评论、用户信息和图片不被接受。</p>
    <el-alert class="import-notice" title="导入成功后由后端创建数据版本并记录审计日志。请先确认数据已获得授权或已完成虚构/脱敏处理。" type="warning" :closable="false" show-icon />
    <section class="import-panel"><el-form label-position="top" class="import-form"><div class="form-row"><el-form-item label="版本编码" required><el-input v-model="versionCode" maxlength="64" placeholder="例如 demo-jingansi-v1" /></el-form-item><el-form-item label="展示名称" required><el-input v-model="displayName" maxlength="128" placeholder="例如 静安寺演示数据 V1" /></el-form-item></div><div class="upload-grid"><el-form-item label="门店 CSV" required><el-upload drag accept=".csv,text/csv" :auto-upload="false" :limit="1" :on-change="(file: UploadFile) => setFile(file, 'restaurants')" :on-remove="(file: UploadFile) => removeFile(file, 'restaurants')"><el-icon class="upload-icon"><UploadFilled /></el-icon><div class="el-upload__text">拖入门店 CSV，或<em>点击选择</em></div><template #tip><div class="el-upload__tip">须包含门店名称、菜系、坐标、评分等字段。</div></template></el-upload></el-form-item><el-form-item label="评论主题摘要 CSV" required><el-upload drag accept=".csv,text/csv" :auto-upload="false" :limit="1" :on-change="(file: UploadFile) => setFile(file, 'summaries')" :on-remove="(file: UploadFile) => removeFile(file, 'summaries')"><el-icon class="upload-icon"><UploadFilled /></el-icon><div class="el-upload__text">拖入主题摘要 CSV，或<em>点击选择</em></div><template #tip><div class="el-upload__tip">仅上传主题、情感、提及数和短摘要。</div></template></el-upload></el-form-item></div><el-button type="primary" :disabled="!canSubmit" :loading="submitting" @click="submit">开始导入</el-button></el-form></section>
    <el-alert v-if="errorMessage" class="feedback-alert" :title="errorMessage" type="error" :closable="false" show-icon />
    <section v-if="job" class="result-panel"><div><h2>导入任务 #{{ job.id }}</h2><p class="muted">状态由后端校验与处理流程更新。</p></div><el-tag :type="job.status === 'completed' ? 'success' : job.status === 'failed' ? 'danger' : 'warning'">{{ job.status }}</el-tag><div class="job-stats"><span>门店：{{ job.restaurant_rows_imported }} / {{ job.restaurant_rows_total }}</span><span>主题：{{ job.review_summary_rows_imported }} / {{ job.review_summary_rows_total }}</span><span>错误：{{ job.error_count }}</span></div><el-button v-if="job.status === 'failed' || job.error_count" :icon="Download" @click="downloadErrors">下载失败行报告</el-button></section>
  </section>
</template>

<style scoped>
.import-notice { margin-top: 17px; }.import-panel, .result-panel { margin-top: 18px; padding: 20px; border: 1px solid #e4eaf1; border-radius: 11px; background: #fff; }.form-row, .upload-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 18px; }.upload-grid :deep(.el-upload), .upload-grid :deep(.el-upload-dragger) { width: 100%; }.upload-icon { color: #409eff; font-size: 38px; }.feedback-alert { margin-top: 16px; }.result-panel { display: grid; grid-template-columns: 1fr auto; gap: 10px; align-items: start; }.result-panel h2 { margin: 0; font-size: 17px; }.result-panel p { margin: 5px 0 0; }.job-stats { grid-column: 1 / -1; display: flex; flex-wrap: wrap; gap: 20px; color: #536273; font-size: 13px; } @media (max-width: 720px) { .form-row, .upload-grid { grid-template-columns: 1fr; } }
</style>
