<script setup lang="ts">
import { Search } from '@element-plus/icons-vue'
import { computed, onMounted, ref, watch } from 'vue'
import { foodApi } from '@/api/food'
import EvidencePanel from '@/components/chat/EvidencePanel.vue'
import RestaurantCard from '@/components/chat/RestaurantCard.vue'
import type { DataVersion, Evidence, VersionRestaurantDetail } from '@/types/api'

const versions = ref<DataVersion[]>([])
const selectedVersionId = ref<number | null>(null)
const restaurants = ref<VersionRestaurantDetail[]>([])
const total = ref(0)
const query = ref('')
const offset = ref(0)
const limit = 20
const loading = ref(false)
const errorMessage = ref('')
const drawerVisible = ref(false)
const detailLoading = ref(false)
const detail = ref<VersionRestaurantDetail | null>(null)

const currentPage = computed(() => Math.floor(offset.value / limit) + 1)
const detailEvidence = computed<Evidence[]>(() => detail.value ? [{ restaurant_id: detail.value.id, restaurant_name: detail.value.name, positive_topics: detail.value.positive_topics, negative_topics: detail.value.negative_topics, neutral_topics: detail.value.neutral_topics }] : [])

async function loadVersions(): Promise<void> {
  try {
    versions.value = (await foodApi.listDataVersions(undefined, 100)).items
    const preferred = versions.value.find((item) => item.status === 'active') || versions.value[0]
    selectedVersionId.value = preferred?.id || null
  } catch {
    errorMessage.value = '无法加载数据版本。'
  }
}

async function loadRestaurants(): Promise<void> {
  if (!selectedVersionId.value) { restaurants.value = []; total.value = 0; return }
  loading.value = true
  errorMessage.value = ''
  try {
    const response = await foodApi.listVersionRestaurants(selectedVersionId.value, { q: query.value.trim() || undefined, limit, offset: offset.value })
    restaurants.value = response.items
    total.value = response.total
  } catch {
    errorMessage.value = '无法加载门店列表。'
  } finally {
    loading.value = false
  }
}

async function search(): Promise<void> { offset.value = 0; await loadRestaurants() }
function showDetail(id: number): void {
  const selected = restaurants.value.find((item) => item.id === id)
  if (!selected) {
    errorMessage.value = '当前版本未返回该门店的主题摘要。'
    return
  }
  drawerVisible.value = true
  detailLoading.value = false
  detail.value = selected
}

watch(selectedVersionId, () => { offset.value = 0; void loadRestaurants() })
onMounted(async () => { await loadVersions(); await loadRestaurants() })
</script>

<template>
  <section class="admin-page">
    <h1 class="section-title">门店与主题</h1><p class="muted">查看已导入版本中的门店卡片与评论主题摘要；不展示原始评论。</p>
    <section class="filter-panel"><el-select v-model="selectedVersionId" placeholder="选择数据版本" style="width: min(300px, 100%)"><el-option v-for="version in versions" :key="version.id" :label="`${version.display_name} (${version.version_code})`" :value="version.id" /></el-select><el-input v-model="query" clearable placeholder="搜索门店名称、别名或菜系" :prefix-icon="Search" @keyup.enter="search"><template #append><el-button :icon="Search" @click="search">搜索</el-button></template></el-input></section>
    <el-alert v-if="errorMessage" class="restaurants-error" :title="errorMessage" type="error" :closable="false" />
    <section class="restaurant-table"><el-table v-loading="loading" :data="restaurants" empty-text="此版本中暂无门店"><el-table-column prop="name" label="门店名称" min-width="170" /><el-table-column prop="cuisine" label="菜系" width="120" /><el-table-column label="评分" width="100"><template #default="scope">{{ scope.row.rating.toFixed(1) }}</template></el-table-column><el-table-column label="评论摘要" width="125"><template #default="scope">{{ scope.row.review_count }} 条</template></el-table-column><el-table-column prop="address" label="地址" min-width="230" show-overflow-tooltip /><el-table-column label="操作" width="100" fixed="right"><template #default="scope"><el-button text type="primary" @click="showDetail(scope.row.id)">查看主题</el-button></template></el-table-column></el-table><div class="pagination"><el-pagination background layout="total, prev, pager, next" :total="total" :page-size="limit" :current-page="currentPage" @current-change="(page: number) => { offset = (page - 1) * limit; void loadRestaurants() }" /></div></section>
    <el-drawer v-model="drawerVisible" :title="detail?.name || '门店主题摘要'" size="min(580px, 94vw)"><el-skeleton v-if="detailLoading" :rows="9" animated /><template v-else-if="detail"><p v-if="detail.description" class="drawer-description">{{ detail.description }}</p><RestaurantCard :restaurant="detail" /><EvidencePanel :evidence="detailEvidence" /></template></el-drawer>
  </section>
</template>

<style scoped>
.filter-panel { display: flex; gap: 12px; margin-top: 18px; padding: 16px; border: 1px solid #e4eaf1; border-radius: 11px; background: #fff; }.filter-panel > .el-input { max-width: 430px; }.restaurants-error { margin-top: 14px; }.restaurant-table { margin-top: 16px; padding: 18px; border: 1px solid #e4eaf1; border-radius: 11px; background: #fff; }.pagination { display: flex; justify-content: flex-end; margin-top: 16px; }.drawer-description { color: #536273; line-height: 1.7; } @media (max-width: 680px) { .filter-panel { flex-direction: column; }.filter-panel > .el-input { max-width: none; } }
</style>
