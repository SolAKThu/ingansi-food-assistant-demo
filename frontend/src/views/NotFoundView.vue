<script setup lang="ts">
import { useRouter } from 'vue-router'

const router = useRouter()
</script>

<template>
  <main class="not-found"><el-result icon="warning" title="页面未找到" sub-title="这个地址不存在，或已被移动。"><template #extra><el-button type="primary" @click="router.push('/')">回到美食问答</el-button></template></el-result></main>
</template>

<style scoped>.not-found { display: grid; min-height: 100vh; place-items: center; }</style>
