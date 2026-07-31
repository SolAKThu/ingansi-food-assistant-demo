<script setup lang="ts">
import { computed } from 'vue'
import { Location, Star, Wallet } from '@element-plus/icons-vue'
import type { RestaurantCard as RestaurantCardModel } from '@/types/api'

const props = defineProps<{ restaurant: RestaurantCardModel }>()
defineEmits<{ detail: [id: number] }>()

const distance = computed(() => {
  if (props.restaurant.distance_m === null) return '距离待确认'
  return props.restaurant.distance_m >= 1000
    ? `${(props.restaurant.distance_m / 1000).toFixed(1)} km`
    : `${Math.round(props.restaurant.distance_m)} m`
})

const price = computed(() => (props.restaurant.avg_price === null ? '人均待确认' : `人均 ¥${props.restaurant.avg_price}`))
</script>

<template>
  <article class="restaurant-card">
    <div class="restaurant-card__head">
      <div>
        <h3>{{ restaurant.name }}</h3>
        <p>{{ restaurant.cuisine }}</p>
      </div>
      <el-button text type="primary" @click="$emit('detail', restaurant.id)">查看证据</el-button>
    </div>
    <div class="restaurant-card__meta">
      <span><el-icon><Star /></el-icon>{{ restaurant.rating.toFixed(1) }} · {{ restaurant.review_count }} 条摘要</span>
      <span><el-icon><Wallet /></el-icon>{{ price }}</span>
      <span><el-icon><Location /></el-icon>{{ distance }}</span>
    </div>
    <p class="restaurant-card__address">{{ restaurant.address }}</p>
    <div v-if="restaurant.highlights.length" class="topic-row">
      <span class="topic-label good">推荐</span>
      <el-tag v-for="topic in restaurant.highlights" :key="topic" type="success" effect="plain" size="small">{{ topic }}</el-tag>
    </div>
    <div v-if="restaurant.cautions.length" class="topic-row">
      <span class="topic-label warn">注意</span>
      <el-tag v-for="topic in restaurant.cautions" :key="topic" type="warning" effect="plain" size="small">{{ topic }}</el-tag>
    </div>
  </article>
</template>

<style scoped>
.restaurant-card { border: 1px solid #e5eaf0; border-radius: 12px; padding: 16px; background: #fff; box-shadow: 0 3px 12px rgb(31 45 61 / 4%); }
.restaurant-card__head { display: flex; justify-content: space-between; gap: 12px; align-items: start; }
h3 { margin: 0; color: #18222d; font-size: 16px; }
.restaurant-card__head p, .restaurant-card__address { margin: 5px 0 0; color: #718096; font-size: 13px; }
.restaurant-card__meta { display: flex; flex-wrap: wrap; gap: 10px; margin-top: 12px; color: #536273; font-size: 13px; }
.restaurant-card__meta span { display: inline-flex; align-items: center; gap: 3px; }
.restaurant-card__address { line-height: 1.5; }
.topic-row { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; margin-top: 10px; }
.topic-label { font-size: 12px; font-weight: 600; }
.good { color: #3f9e6a; }.warn { color: #b7791f; }
</style>
