<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { useThemeStore } from '../stores/theme'
import { useMetaStore } from '../stores/meta'
import { NButton, NInput, NModal, useMessage } from 'naive-ui'
import { useAuthStore } from '../stores/auth'
import { errorMessage } from '../api/client'

const theme = useThemeStore()
const meta = useMetaStore()
const auth = useAuthStore()
const router = useRouter()
const route = useRoute()

const menuOpen = ref(false)
const keyword = ref(typeof route.query.q === 'string' ? route.query.q : '')
const profileOpen = ref(false)
const displayName = ref('')
const profileSaving = ref(false)
const oldPassword = ref('')
const newPassword = ref('')
const confirmPassword = ref('')
const passwordSaving = ref(false)
const message = useMessage()

const isHome = computed(() => route.name === 'home')
const accountName = computed(() => auth.user?.display_name || auth.user?.username || '账号')
const currentCategory = computed(() =>
  route.name === 'category' ? String(route.params.slug) : '',
)

onMounted(() => {
  meta.load().catch(() => undefined)
})

function submitSearch() {
  const q = keyword.value.trim()
  if (!q) return
  menuOpen.value = false
  router.push({ name: 'search', query: { q } })
}

function openProfile() {
  menuOpen.value = false
  displayName.value = auth.user?.display_name || ''
  oldPassword.value = ''
  newPassword.value = ''
  confirmPassword.value = ''
  profileOpen.value = true
}

function countDisplayNameCharacters(value: string) {
  return Array.from(value).length
}

async function saveDisplayName() {
  const name = displayName.value.trim()
  if (!name || countDisplayNameCharacters(name) > 50) {
    message.warning('显示名称需为 1～50 个字符')
    return
  }
  profileSaving.value = true
  try {
    await auth.updateDisplayName(name)
    profileOpen.value = false
    message.success('显示名称已更新')
  } catch (error) {
    message.error(errorMessage(error, '修改显示名称失败'))
  } finally {
    profileSaving.value = false
  }
}

async function changePassword() {
  if (passwordSaving.value) return
  if (!oldPassword.value || !newPassword.value) {
    message.warning('请输入当前密码和新密码')
    return
  }
  if (Array.from(newPassword.value).length < 12) {
    message.warning('新密码至少需要 12 个字符')
    return
  }
  if (new TextEncoder().encode(newPassword.value).length > 72) {
    message.warning('新密码过长（最多 72 字节）')
    return
  }
  if (newPassword.value !== confirmPassword.value) {
    message.warning('两次输入的新密码不一致')
    return
  }
  if (newPassword.value === oldPassword.value) {
    message.warning('新密码不能与当前密码相同')
    return
  }
  passwordSaving.value = true
  try {
    await auth.changePassword(oldPassword.value, newPassword.value)
    oldPassword.value = ''
    newPassword.value = ''
    confirmPassword.value = ''
    message.success('密码已修改，其他设备已退出登录')
  } catch (error) {
    message.error(errorMessage(error, '修改密码失败'))
  } finally {
    passwordSaving.value = false
  }
}

async function logout() {
  profileOpen.value = false
  menuOpen.value = false
  await auth.logout()
  router.replace({ name: 'login' })
}
</script>

<template>
  <header class="header-blur sticky top-0 z-30 border-b border-line backdrop-blur-md">
    <div class="mx-auto flex h-16 max-w-[1280px] items-center gap-5 px-5 lg:gap-7 lg:px-6">
      <RouterLink to="/" class="flex flex-none items-center gap-2.5" @click="menuOpen = false">
        <span class="grid h-[30px] w-[30px] place-items-center rounded-full bg-ink font-serif text-sm text-paper">随</span>
        <span class="flex flex-col leading-none">
          <span class="text-[15.5px] font-semibold tracking-wide text-ink">随记</span>
          <span class="mt-1 font-mono text-[9px] uppercase tracking-[.2em] text-muted">Suiji Notes</span>
        </span>
      </RouterLink>

      <nav class="hidden min-w-0 items-center gap-1 lg:flex">
        <RouterLink
          to="/"
          class="whitespace-nowrap rounded-[7px] px-2.5 py-1.5 text-[13.2px] transition"
          :class="isHome ? 'bg-accent-soft font-semibold text-accent' : 'text-ink-2 hover:bg-surface-2 hover:text-ink'"
        >首页</RouterLink>
        <RouterLink
          v-for="category in meta.categories"
          :key="category.id"
          :to="{ name: 'category', params: { slug: category.slug } }"
          class="whitespace-nowrap rounded-[7px] px-2.5 py-1.5 text-[13.2px] transition"
          :class="currentCategory === category.slug ? 'bg-accent-soft font-semibold text-accent' : 'text-ink-2 hover:bg-surface-2 hover:text-ink'"
        >{{ category.name }}</RouterLink>
      </nav>

      <div class="ml-auto flex items-center gap-2">
        <form class="hidden lg:block" @submit.prevent="submitSearch">
          <label class="flex h-[34px] w-[200px] items-center gap-2 rounded-lg border border-line bg-surface px-2.5 text-muted transition focus-within:border-accent">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round">
              <circle cx="11" cy="11" r="7" /><path d="m20 20-3.2-3.2" />
            </svg>
            <input
              v-model="keyword"
              type="search"
              placeholder="搜索文章…"
              class="min-w-0 flex-1 bg-transparent text-[12.5px] text-ink outline-none placeholder:text-muted"
            >
          </label>
        </form>

        <button
          type="button"
          class="grid h-[34px] w-[34px] place-items-center rounded-lg border border-transparent text-ink-2 transition hover:border-line hover:bg-surface hover:text-ink"
          aria-label="切换深浅色"
          @click="theme.toggle()"
        >
          <svg v-if="!theme.dark" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
            <path d="M21 12.8A8.5 8.5 0 1 1 11.2 3a6.6 6.6 0 0 0 9.8 9.8Z" />
          </svg>
          <svg v-else width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round">
            <circle cx="12" cy="12" r="4" />
            <path d="M12 2v2M12 20v2M2 12h2M20 12h2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M19.1 4.9l-1.4 1.4M6.3 17.7l-1.4 1.4" />
          </svg>
        </button>

        <button
          type="button"
          class="hidden h-[34px] max-w-[180px] items-center gap-1.5 rounded-lg border border-transparent px-2.5 text-[12px] text-ink-2 transition hover:border-line hover:bg-surface hover:text-ink lg:flex"
          title="修改显示名称"
          @click="openProfile"
        >
          <svg class="flex-none" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
            <circle cx="12" cy="8" r="3.5" /><path d="M5 20c.7-4 3.1-6 7-6s6.3 2 7 6" />
          </svg>
          <span class="truncate">{{ accountName }}</span>
        </button>

        <button
          type="button"
          class="hidden h-[34px] items-center gap-1.5 rounded-lg border border-transparent px-2.5 text-[12px] text-ink-2 transition hover:border-line hover:bg-surface hover:text-ink lg:flex"
          @click="logout"
        >
          退出
        </button>

        <button
          type="button"
          class="grid h-[34px] w-[34px] place-items-center rounded-lg border border-transparent text-ink-2 transition hover:border-line hover:bg-surface hover:text-ink lg:hidden"
          aria-label="菜单"
          @click="menuOpen = !menuOpen"
        >
          <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round">
            <path d="M4 7h16M4 12h16M4 17h10" />
          </svg>
        </button>
      </div>
    </div>

    <div v-if="menuOpen" class="border-t border-line px-4 pb-4 lg:hidden">
      <form class="py-3" @submit.prevent="submitSearch">
        <input
          v-model="keyword"
          type="search"
          placeholder="搜索文章…"
          class="h-10 w-full rounded-lg border border-line bg-surface px-3 text-[13px] text-ink outline-none placeholder:text-muted focus:border-accent"
        >
      </form>
      <div class="flex flex-wrap gap-1.5">
        <RouterLink
          to="/"
          class="rounded-lg px-3 py-2 text-[13px]"
          :class="isHome ? 'bg-accent-soft font-semibold text-accent' : 'bg-surface-2 text-ink-2'"
          @click="menuOpen = false"
        >首页</RouterLink>
        <RouterLink
          v-for="category in meta.categories"
          :key="category.id"
          :to="{ name: 'category', params: { slug: category.slug } }"
          class="rounded-lg px-3 py-2 text-[13px]"
          :class="currentCategory === category.slug ? 'bg-accent-soft font-semibold text-accent' : 'bg-surface-2 text-ink-2'"
          @click="menuOpen = false"
        >{{ category.name }}</RouterLink>
      </div>
      <div class="mt-3 flex items-center gap-4">
        <button type="button" class="max-w-[220px] truncate text-[12px] text-muted" @click="openProfile">账号设置（{{ accountName }}）</button>
        <button type="button" class="text-[12px] text-muted" @click="logout">退出登录</button>
      </div>
    </div>
  </header>

  <NModal
    v-model:show="profileOpen"
    preset="card"
    title="账号设置"
    :style="{ width: '400px', maxWidth: '92vw' }"
    :closable="!profileSaving && !passwordSaving"
    :mask-closable="!profileSaving && !passwordSaving"
    :close-on-esc="!profileSaving && !passwordSaving"
  >
    <div class="max-h-[76vh] space-y-6 overflow-y-auto pr-1">
      <form class="space-y-5" @submit.prevent="saveDisplayName">
      <label class="block">
        <span class="mb-2 block text-[13px] text-ink-2">用户名</span>
        <NInput :value="auth.user?.username" disabled />
      </label>
      <label class="block">
        <span class="mb-2 block text-[13px] text-ink-2">显示名称</span>
        <NInput
          v-model:value="displayName"
          placeholder="请输入显示名称"
          maxlength="50"
          :count-graphemes="countDisplayNameCharacters"
          show-count
          autofocus
          :disabled="profileSaving"
        />
      </label>
      <div class="flex justify-end gap-2">
        <NButton :disabled="profileSaving || passwordSaving" @click="profileOpen = false">取消</NButton>
        <NButton attr-type="submit" type="primary" :loading="profileSaving">保存</NButton>
      </div>
      </form>

      <div class="border-t border-line" />

      <form class="space-y-4" @submit.prevent="changePassword">
        <p class="text-[13px] font-medium text-ink">修改密码</p>
        <label class="block">
          <span class="mb-2 block text-[13px] text-ink-2">当前密码</span>
          <NInput
            v-model:value="oldPassword"
            type="password"
            show-password-on="click"
            placeholder="请输入当前密码"
            :disabled="passwordSaving"
          />
        </label>
        <label class="block">
          <span class="mb-2 block text-[13px] text-ink-2">新密码</span>
          <NInput
            v-model:value="newPassword"
            type="password"
            show-password-on="click"
            placeholder="至少 12 个字符"
            :disabled="passwordSaving"
          />
        </label>
        <label class="block">
          <span class="mb-2 block text-[13px] text-ink-2">确认新密码</span>
          <NInput
            v-model:value="confirmPassword"
            type="password"
            show-password-on="click"
            placeholder="再次输入新密码"
            :disabled="passwordSaving"
          />
        </label>
        <p class="text-[11px] leading-relaxed text-muted">
          修改成功后，其他设备上的登录会话会全部失效。
        </p>
        <div class="flex justify-end">
          <NButton attr-type="submit" type="primary" :loading="passwordSaving">修改密码</NButton>
        </div>
      </form>
    </div>
  </NModal>
</template>
