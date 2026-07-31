<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowRight, ChatDotRound, Delete, InfoFilled, MagicStick, Position, WarningFilled } from '@element-plus/icons-vue'
import { ApiError } from '@/api/http'
import { foodApi } from '@/api/food'
import EvidencePanel from '@/components/chat/EvidencePanel.vue'
import RestaurantCard from '@/components/chat/RestaurantCard.vue'
import { useChatStore } from '@/stores/chat'
import type { ChatResponse, Evidence, RestaurantDetail } from '@/types/api'

const router = useRouter()
const chat = useChatStore()
const input = ref('')
const useJingAnCenter = ref(true)
const errorMessage = ref('')
const detailVisible = ref(false)
const detailLoading = ref(false)
const selectedDetail = ref<RestaurantDetail | null>(null)

const examples = ['推荐几家静安寺附近日料', '静安寺附近适合约会的餐厅', '山海亭好吃吗？', '预算 200 元，在静安寺吃什么？']
const latest = computed<ChatResponse | null>(() => chat.latest)
const detailEvidence = computed<Evidence[]>(() => {
  if (!selectedDetail.value) return []
  return [{
    restaurant_id: selectedDetail.value.id,
    restaurant_name: selectedDetail.value.name,
    positive_topics: selectedDetail.value.positive_topics,
    negative_topics: selectedDetail.value.negative_topics,
    neutral_topics: selectedDetail.value.neutral_topics,
  }]
})

function useExample(example: string): void {
  input.value = example
}

async function submit(): Promise<void> {
  if (!input.value.trim() || chat.loading) return
  errorMessage.value = ''
  try {
    await chat.ask(
      input.value,
      useJingAnCenter.value ? { latitude: 31.22436, longitude: 121.44527, label: '静安寺' } : undefined,
    )
    input.value = ''
  } catch (error: unknown) {
    errorMessage.value = error instanceof ApiError ? error.message : '服务暂不可用，请稍后重试。'
  }
}

async function showDetail(id: number): Promise<void> {
  detailVisible.value = true
  detailLoading.value = true
  selectedDetail.value = null
  try {
    selectedDetail.value = await foodApi.getRestaurant(id)
  } catch (error: unknown) {
    errorMessage.value = error instanceof ApiError ? error.message : '门店详情暂不可用。'
    detailVisible.value = false
  } finally {
    detailLoading.value = false
  }
}
</script>

<template>
  <main class="chat-page">
    <header class="chat-header">
      <div class="page-shell header-content">
        <RouterLink class="brand" to="/"><el-icon><MagicStick /></el-icon><span>食在静安</span></RouterLink>
        <div class="header-actions">
          <span class="header-note">基于授权/演示数据的本地美食助手</span>
          <el-button plain @click="router.push('/admin/login')">管理后台</el-button>
        </div>
      </div>
    </header>

    <section class="hero page-shell">
      <div class="hero-copy">
        <el-tag type="warning" effect="light" round>静安寺演示版</el-tag>
        <h1>在上海，吃得更对胃</h1>
        <p>告诉我菜系、预算、场景或店名。我会结合门店资料与评论主题摘要给出可追溯的建议。</p>
      </div>
      <div class="hero-orb" aria-hidden="true">食</div>
    </section>

    <section class="page-shell chat-grid">
      <div class="conversation-panel">
        <el-alert class="demo-notice" :closable="false" title="当前是非实时演示数据，不抓取、不展示大众点评页面、评论原文或图片。" type="warning" show-icon />

        <div v-if="!chat.conversation.length" class="welcome">
          <el-icon class="welcome-icon"><ChatDotRound /></el-icon>
          <h2>今天想吃点什么？</h2>
          <p>可直接问菜系、附近推荐，或输入一家店名了解它的优点和留意事项。</p>
          <div class="example-list">
            <el-button v-for="example in examples" :key="example" round @click="useExample(example)">{{ example }}</el-button>
          </div>
        </div>

        <div v-else class="message-list" aria-live="polite">
          <article v-for="(item, index) in chat.conversation" :key="`${item.role}-${index}-${item.content}`" class="message" :class="item.role">
            <span class="message-label">{{ item.role === 'user' ? '你' : '食在静安' }}</span>
            <p>{{ item.content }}</p>
          </article>
        </div>

        <div v-if="errorMessage" class="error-line"><el-icon><WarningFilled /></el-icon>{{ errorMessage }}</div>

        <div v-if="latest" class="answer-detail">
          <div v-if="latest.notices.length" class="notice-list">
            <el-alert v-for="notice in latest.notices" :key="notice" :title="notice" type="info" :closable="false" show-icon />
          </div>
          <el-alert v-if="latest.used_fallback" title="本次回答使用了基于门店资料的降级策略；请以到店实际信息为准。" type="warning" :closable="false" show-icon />
          <section v-if="latest.recommendations.length" class="recommendation-list">
            <div class="result-heading"><h2>推荐门店</h2><span>最多展示 5 家</span></div>
            <RestaurantCard v-for="restaurant in latest.recommendations" :key="restaurant.id" :restaurant="restaurant" @detail="showDetail" />
          </section>
          <EvidencePanel :evidence="latest.evidence" />
          <div v-if="latest.data_version" class="version-source"><el-icon><InfoFilled /></el-icon>数据版本：{{ latest.data_version.display_name }} · 更新于 {{ new Date(latest.data_version.updated_at).toLocaleString('zh-CN') }}</div>
        </div>

        <form class="ask-box" @submit.prevent="submit">
          <el-input v-model="input" type="textarea" :autosize="{ minRows: 2, maxRows: 5 }" maxlength="500" show-word-limit placeholder="例如：推荐几家静安寺附近日料" @keydown.enter.exact.prevent="submit" />
          <div class="ask-footer">
            <el-checkbox v-model="useJingAnCenter"><el-icon><Position /></el-icon>以静安寺为中心</el-checkbox>
            <div class="ask-actions">
              <el-button text :icon="Delete" @click="chat.clear">清空会话</el-button>
              <el-button type="primary" native-type="submit" :loading="chat.loading" :icon="ArrowRight">开始问答</el-button>
            </div>
          </div>
        </form>
      </div>
      <aside class="tips-panel">
        <h2>回答范围</h2>
        <ul>
          <li>门店评分、人均、地址和距离</li>
          <li>评论主题的正面、负面和中性汇总</li>
          <li>数据版本与生成时的限制说明</li>
        </ul>
        <div class="privacy-card"><strong>隐私友好</strong><span>匿名对话只保存在当前浏览器会话，最多保留 6 轮。</span></div>
      </aside>
    </section>

    <el-drawer v-model="detailVisible" :title="selectedDetail?.name || '门店证据'" size="min(560px, 92vw)">
      <el-skeleton v-if="detailLoading" :rows="10" animated />
      <template v-else-if="selectedDetail">
        <p class="detail-description">{{ selectedDetail.description }}</p>
        <RestaurantCard :restaurant="selectedDetail" />
        <EvidencePanel :evidence="detailEvidence" />
      </template>
    </el-drawer>
  </main>
</template>

<style scoped>
.chat-page { min-height: 100vh; background: linear-gradient(180deg, #fff 0, #f5f7fa 52%); }.chat-header { height: 64px; background: rgb(255 255 255 / 85%); border-bottom: 1px solid #edf0f4; backdrop-filter: blur(10px); }.header-content { display: flex; height: 100%; align-items: center; justify-content: space-between; }.brand { display: inline-flex; align-items: center; gap: 8px; color: #18222d; text-decoration: none; font-size: 18px; font-weight: 700; }.brand .el-icon { color: #f59e0b; font-size: 22px; }.header-actions { display: flex; align-items: center; gap: 12px; }.header-note { color: #718096; font-size: 13px; }
.hero { display: flex; justify-content: space-between; align-items: center; gap: 24px; padding-top: 54px; padding-bottom: 34px; }.hero h1 { margin: 13px 0 12px; color: #18222d; font-size: clamp(32px, 5vw, 46px); line-height: 1.12; }.hero p { max-width: 660px; margin: 0; color: #536273; font-size: 16px; line-height: 1.8; }.hero-orb { display: grid; flex: 0 0 100px; width: 100px; height: 100px; place-items: center; border-radius: 50%; color: #fff; background: radial-gradient(circle at 30% 30%, #f8c561, #df7b39); box-shadow: 0 12px 28px rgb(223 123 57 / 27%); font-family: serif; font-size: 44px; }
.chat-grid { display: grid; grid-template-columns: minmax(0, 1fr) 270px; gap: 20px; padding-bottom: 40px; }.conversation-panel { min-width: 0; padding: 18px; background: #fff; border: 1px solid #e8edf3; border-radius: 16px; box-shadow: 0 8px 30px rgb(31 45 61 / 5%); }.welcome { padding: 50px 18px 38px; text-align: center; }.welcome-icon { color: #409eff; font-size: 42px; }.welcome h2 { margin: 14px 0 8px; font-size: 22px; }.welcome p { margin: 0; color: #718096; }.example-list { display: flex; flex-wrap: wrap; justify-content: center; gap: 10px; margin: 22px auto 0; max-width: 670px; }.message-list { display: flex; flex-direction: column; gap: 13px; min-height: 210px; padding: 20px 3px; }.message { max-width: 88%; }.message.user { align-self: flex-end; }.message.assistant { align-self: flex-start; }.message-label { display: block; margin-bottom: 4px; color: #718096; font-size: 12px; }.message.user .message-label { text-align: right; }.message p { margin: 0; padding: 11px 13px; border-radius: 12px; color: #2d3748; background: #f3f6fa; white-space: pre-wrap; line-height: 1.65; }.message.user p { color: #fff; background: #409eff; }.error-line { display: flex; align-items: center; gap: 6px; margin: 12px 0; color: #d14343; font-size: 13px; }.answer-detail { margin-top: 12px; }.notice-list { display: grid; gap: 8px; }.recommendation-list { display: grid; gap: 10px; margin-top: 18px; }.result-heading { display: flex; justify-content: space-between; align-items: baseline; }.result-heading h2 { margin: 0; font-size: 17px; }.result-heading span, .version-source { color: #718096; font-size: 12px; }.version-source { display: flex; align-items: center; gap: 5px; margin-top: 14px; }.ask-box { margin-top: 20px; padding-top: 16px; border-top: 1px solid #edf0f4; }.ask-footer { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-top: 10px; }.ask-actions { display: flex; gap: 8px; }.tips-panel { align-self: start; padding: 20px; background: #18222d; border-radius: 16px; color: #f8fafc; }.tips-panel h2 { margin: 0; font-size: 16px; }.tips-panel ul { margin: 13px 0; padding-left: 18px; color: #d7e0ea; font-size: 13px; line-height: 1.8; }.privacy-card { display: grid; gap: 5px; padding: 12px; border-radius: 9px; background: rgb(255 255 255 / 9%); font-size: 13px; }.privacy-card span { color: #c4d0dc; line-height: 1.6; }.detail-description { color: #536273; line-height: 1.7; }
@media (max-width: 800px) { .chat-grid { grid-template-columns: 1fr; }.tips-panel { display: none; } }.chat-header .page-shell { padding: 0 16px; } @media (max-width: 540px) { .header-note { display: none; }.hero { padding-top: 35px; }.hero-orb { display: none; }.ask-footer { align-items: end; flex-direction: column; }.ask-actions { width: 100%; justify-content: flex-end; } }
</style>
