<script setup lang="ts">
import { Food, Lock, User } from '@element-plus/icons-vue'
import type { FormInstance, FormRules } from 'element-plus'
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ApiError } from '@/api/http'
import { useAuthStore } from '@/stores/auth'

interface LoginForm {
  username: string
  password: string
}

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const formRef = ref<FormInstance>()
const errorMessage = ref('')
const form = reactive<LoginForm>({ username: '', password: '' })
const rules: FormRules<LoginForm> = {
  username: [{ required: true, message: '请输入管理员账号', trigger: 'blur' }],
  password: [{ required: true, message: '请输入登录密码', trigger: 'blur' }],
}

async function submit(): Promise<void> {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return
  errorMessage.value = ''
  try {
    await auth.login(form.username, form.password)
    const redirect = typeof route.query.redirect === 'string' && route.query.redirect.startsWith('/admin') ? route.query.redirect : '/admin/overview'
    await router.replace(redirect)
  } catch (error: unknown) {
    errorMessage.value = error instanceof ApiError ? error.message : '登录失败，请稍后重试。'
  }
}
</script>

<template>
  <main class="login-page">
    <RouterLink class="login-brand" to="/"><el-icon><Food /></el-icon>食在静安</RouterLink>
    <section class="login-card">
      <el-tag type="warning" effect="plain">管理后台</el-tag>
      <h1>管理员登录</h1>
      <p>登录后可管理演示数据版本和 CSV 导入记录。</p>
      <el-alert v-if="errorMessage" :title="errorMessage" type="error" :closable="false" show-icon />
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top" @submit.prevent="submit">
        <el-form-item label="账号" prop="username"><el-input v-model="form.username" autocomplete="username" :prefix-icon="User" placeholder="请输入账号" /></el-form-item>
        <el-form-item label="密码" prop="password"><el-input v-model="form.password" type="password" show-password autocomplete="current-password" :prefix-icon="Lock" placeholder="请输入密码" @keyup.enter="submit" /></el-form-item>
        <el-button class="login-submit" type="primary" native-type="submit" :loading="auth.submitting">登录</el-button>
      </el-form>
      <div class="login-foot">账号凭据仅由后端校验；浏览器不会保存密码。</div>
    </section>
  </main>
</template>

<style scoped>
.login-page { display: grid; min-height: 100vh; place-items: center; padding: 24px; background: radial-gradient(circle at 15% 18%, #e9f3ff, transparent 30%), linear-gradient(135deg, #f8fafc, #edf3f9); }.login-brand { position: absolute; top: 26px; left: 32px; display: inline-flex; align-items: center; gap: 7px; color: #18222d; text-decoration: none; font-size: 18px; font-weight: 700; }.login-brand .el-icon { color: #f59e0b; }.login-card { width: min(410px, 100%); padding: 34px; border: 1px solid #e5eaf0; border-radius: 16px; background: #fff; box-shadow: 0 18px 52px rgb(31 45 61 / 10%); }.login-card h1 { margin: 13px 0 8px; font-size: 26px; }.login-card > p { margin: 0 0 24px; color: #718096; font-size: 14px; line-height: 1.7; }.login-card :deep(.el-alert) { margin-bottom: 16px; }.login-submit { width: 100%; margin-top: 8px; }.login-foot { margin-top: 18px; color: #a0aec0; font-size: 12px; text-align: center; }
</style>
