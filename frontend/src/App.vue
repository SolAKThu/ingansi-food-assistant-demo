<script setup lang="ts">
import { watch } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()

watch(
  () => route.meta.title,
  (title) => {
    document.title = title ? `${String(title)} · 食在静安` : '食在静安'
  },
  { immediate: true },
)
</script>

<template>
  <RouterView />
</template>
