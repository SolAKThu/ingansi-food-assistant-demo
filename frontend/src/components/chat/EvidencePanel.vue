<script setup lang="ts">
import type { Evidence, Topic } from '@/types/api'

defineProps<{ evidence: Evidence[] }>()

const categories: { key: 'positive_topics' | 'negative_topics' | 'neutral_topics'; label: string; className: string }[] = [
  { key: 'positive_topics', label: '好评主题', className: 'positive' },
  { key: 'negative_topics', label: '留意主题', className: 'negative' },
  { key: 'neutral_topics', label: '中性信息', className: 'neutral' },
]

function topicsFor(item: Evidence, key: 'positive_topics' | 'negative_topics' | 'neutral_topics'): Topic[] {
  return item[key]
}
</script>

<template>
  <section v-if="evidence.length" class="evidence-panel">
    <div class="panel-heading">
      <div>
        <h2>回答依据</h2>
        <p>以下为汇总主题，不展示或存储原始用户评论。</p>
      </div>
    </div>
    <el-collapse accordion>
      <el-collapse-item v-for="item in evidence" :key="item.restaurant_id" :title="item.restaurant_name">
        <div v-for="category in categories" :key="category.key" class="evidence-group">
          <h3 :class="category.className">{{ category.label }}</h3>
          <p v-if="!topicsFor(item, category.key).length" class="empty-topic">暂无可用主题</p>
          <div v-for="topic in topicsFor(item, category.key)" :key="`${item.restaurant_id}-${category.key}-${topic.topic}`" class="topic-item">
            <strong>{{ topic.topic }} <small>提及 {{ topic.mention_count }} 次</small></strong>
            <span>{{ topic.summary }}</span>
          </div>
        </div>
      </el-collapse-item>
    </el-collapse>
  </section>
</template>

<style scoped>
.evidence-panel { margin-top: 18px; padding: 18px; border-radius: 14px; background: #fff; border: 1px solid #e5eaf0; }
.panel-heading h2 { margin: 0; font-size: 17px; }.panel-heading p { margin: 5px 0 14px; font-size: 13px; color: #718096; }
.evidence-group { padding: 8px 0; }.evidence-group h3 { margin: 0 0 6px; font-size: 13px; }.positive { color: #3f9e6a; }.negative { color: #c05621; }.neutral { color: #4a69a7; }
.topic-item { display: grid; grid-template-columns: 150px 1fr; gap: 8px; padding: 6px 0; font-size: 13px; color: #536273; }.topic-item strong { color: #334155; }.topic-item small { font-weight: 400; color: #94a3b8; }.empty-topic { margin: 0; color: #a0aec0; font-size: 13px; }
@media (max-width: 560px) { .topic-item { grid-template-columns: 1fr; gap: 2px; } }
</style>
