import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import AdminLayout from '@/layouts/AdminLayout.vue'
import ChatView from '@/views/ChatView.vue'
import LoginView from '@/views/LoginView.vue'
import NotFoundView from '@/views/NotFoundView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'chat', component: ChatView, meta: { title: '美食问答' } },
    { path: '/admin/login', name: 'admin-login', component: LoginView, meta: { title: '管理员登录' } },
    {
      path: '/admin',
      component: AdminLayout,
      meta: { requiresAuth: true },
      redirect: '/admin/overview',
      children: [
        { path: 'overview', name: 'admin-overview', component: () => import('@/views/AdminOverviewView.vue'), meta: { title: '工作台' } },
        { path: 'versions', name: 'admin-versions', component: () => import('@/views/DataVersionsView.vue'), meta: { title: '数据版本' } },
        { path: 'imports', name: 'admin-imports', component: () => import('@/views/ImportsView.vue'), meta: { title: '数据导入' } },
        { path: 'restaurants', name: 'admin-restaurants', component: () => import('@/views/RestaurantsView.vue'), meta: { title: '门店与主题' } },
      ],
    },
    { path: '/:pathMatch(.*)*', name: 'not-found', component: NotFoundView, meta: { title: '页面未找到' } },
  ],
})

router.beforeEach((to) => {
  if (to.meta.requiresAuth) {
    const auth = useAuthStore()
    if (!auth.isAuthenticated) return { name: 'admin-login', query: { redirect: to.fullPath } }
  }
  return true
})

export default router
