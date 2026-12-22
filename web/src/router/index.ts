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

router.afterEach((to) => {
  const titles: Record<string, string> = {
    login: '登录 · 随记',
    home: '随记',
    category: '分类 · 随记',
    tag: '标签 · 随记',
    search: '搜索 · 随记',
    post: '文章 · 随记',
    editor: '编辑文章 · 随记',
    drafts: '草稿箱 · 随记',
  }
  document.title = titles[String(to.name)] || '随记'
})

export default router
