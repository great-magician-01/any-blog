import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const routes: RouteRecordRaw[] = [
  { path: '/login', name: 'login', component: () => import('../views/LoginView.vue'), meta: { public: true } },
  { path: '/', name: 'home', component: () => import('../views/FeedView.vue') },
  { path: '/category/:slug', name: 'category', component: () => import('../views/FeedView.vue') },
  { path: '/tag/:slug', name: 'tag', component: () => import('../views/FeedView.vue') },
  { path: '/search', name: 'search', component: () => import('../views/FeedView.vue') },
  { path: '/posts/:slug', name: 'post', component: () => import('../views/PostView.vue') },
  { path: '/editor/:slug?', name: 'editor', component: () => import('../views/EditorView.vue') },
  { path: '/drafts', name: 'drafts', component: () => import('../views/DraftsView.vue') },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 }),
})

// 所有页面都需要登录：只放行 /login。
router.beforeEach(async (to) => {
  const auth = useAuthStore()
  if (!auth.ready) await auth.fetchMe()
  if (to.meta.public) {
    if (to.name === 'login' && auth.user) return { name: 'home' }
    return true
  }
  if (!auth.user) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  return true
})

export default router
