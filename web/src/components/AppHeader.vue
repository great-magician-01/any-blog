<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { NButton, NDrawer, NDrawerContent, NInput, NModal, useMessage } from 'naive-ui'
import { useThemeStore } from '../stores/theme'
import { useMetaStore } from '../stores/meta'
import { useAuthStore } from '../stores/auth'
import { errorMessage } from '../api/client'
import AppIcon from './AppIcon.vue'

const theme = useThemeStore()
const meta = useMetaStore()
const auth = useAuthStore()
const router = useRouter()
const route = useRoute()

const menuOpen = ref(false)
const accountOpen = ref(false)
const mobileSearchOpen = ref(false)
const accountRoot = ref<HTMLElement | null>(null)
const desktopSearchInput = ref<HTMLInputElement | null>(null)
const mobileSearchInput = ref<HTMLInputElement | null>(null)
const keyword = ref('')

const profileOpen = ref(false)
const profileTab = ref<'profile' | 'password'>('profile')
const displayName = ref('')
const profileSaving = ref(false)
const oldPassword = ref('')
const newPassword = ref('')
const confirmPassword = ref('')
const passwordSaving = ref(false)
const message = useMessage()

const accountName = computed(() => auth.user?.display_name || auth.user?.username || '账号')
const avatarText = computed(() => Array.from(accountName.value.trim())[0]?.toUpperCase() || '随')
const isArticleSection = computed(() => ['home', 'category', 'tag', 'search'].includes(String(route.name)))
const isHome = computed(() => route.name === 'home')
const isDrafts = computed(() => route.name === 'drafts')
const activeTagSlug = computed(() => (route.name === 'tag' ? String(route.params.slug || '') : ''))

watch(
  () => route.query.q,
  (val) => { keyword.value = typeof val === 'string' ? val : '' },
  { immediate: true },
)

watch(
  () => route.fullPath,
  () => {
    menuOpen.value = false
    accountOpen.value = false
    mobileSearchOpen.value = false
  },
)

onMounted(() => {
  meta.load().catch(() => undefined)
  document.addEventListener('click', onDocumentClick)
  window.addEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', onDocumentClick)
  window.removeEventListener('keydown', onKeydown)
})

function onDocumentClick(event: MouseEvent) {
  const target = event.target as Node | null
  if (target && accountRoot.value && !accountRoot.value.contains(target)) {
    accountOpen.value = false
  }
}

function onKeydown(event: KeyboardEvent) {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    const input = desktopSearchInput.value
    if (input && input.offsetParent !== null) {
      input.focus()
      input.select()
    } else {
      mobileSearchOpen.value = true
      void nextTick(() => mobileSearchInput.value?.focus())
    }
    return
  }
  if (event.key === 'Escape') {
    menuOpen.value = false
    accountOpen.value = false
    mobileSearchOpen.value = false
  }
}

function submitSearch() {
  const q = keyword.value.trim()
  menuOpen.value = false
  mobileSearchOpen.value = false
  if (!q) {
    if (route.name === 'search') void router.push({ name: 'home' })
    return
  }
  void router.push({ name: 'search', query: { q } })
}

function clearSearch() {
  keyword.value = ''
  if (route.name === 'search') void router.push({ name: 'home' })
  desktopSearchInput.value?.focus()
}

function toggleMobileSearch() {
  mobileSearchOpen.value = !mobileSearchOpen.value
  if (mobileSearchOpen.value) void nextTick(() => mobileSearchInput.value?.focus())
}

function openProfile() {
  accountOpen.value = false
  menuOpen.value = false
  displayName.value = auth.user?.display_name || ''
  oldPassword.value = ''
  newPassword.value = ''
  confirmPassword.value = ''
  profileTab.value = 'profile'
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
  accountOpen.value = false
  profileOpen.value = false
  menuOpen.value = false
  await auth.logout()
  void router.replace({ name: 'login' })
}
</script>

<template>
  <header class="app-header header-blur backdrop-blur-md">
    <div class="app-header-inner">
      <RouterLink to="/" class="brand" aria-label="随记首页">
        <span class="brand-mark">随</span>
        <span class="brand-text">
          <span class="brand-name">随记</span>
          <span class="brand-sub">SUIJI NOTES</span>
        </span>
      </RouterLink>

      <nav class="top-nav" aria-label="主导航">
        <RouterLink to="/" :class="{ on: isArticleSection }" :aria-current="isArticleSection ? 'page' : undefined">文章</RouterLink>
        <RouterLink to="/drafts" :class="{ on: isDrafts }" :aria-current="isDrafts ? 'page' : undefined">草稿箱</RouterLink>
      </nav>

      <div class="head-right">
        <form class="header-search" role="search" @submit.prevent="submitSearch">
          <AppIcon name="search" :size="15" />
          <input
            ref="desktopSearchInput"
            v-model="keyword"
            type="search"
            placeholder="搜索文章…"
            aria-label="搜索文章"
          >
          <button v-if="keyword" type="button" class="search-clear" aria-label="清空搜索" @click="clearSearch">
            <AppIcon name="x" :size="13" />
          </button>
          <kbd v-else>Ctrl K</kbd>
        </form>

        <button
          type="button"
          class="icon-btn search-trigger"
          aria-label="搜索"
          :aria-expanded="mobileSearchOpen"
          @click="toggleMobileSearch"
        >
          <AppIcon name="search" :size="17" />
        </button>

        <button type="button" class="icon-btn" aria-label="切换深浅色" @click="theme.toggle()">
          <AppIcon :name="theme.dark ? 'sun' : 'moon'" :size="16" />
        </button>

        <RouterLink to="/editor" class="btn btn-primary head-write">
          <AppIcon name="plus" :size="15" />
          写新文章
        </RouterLink>

        <div ref="accountRoot" class="account-wrap">
          <button
            type="button"
            class="account-btn"
            :class="{ open: accountOpen }"
            :aria-expanded="accountOpen"
            aria-haspopup="menu"
            title="账号菜单"
            @click.stop="accountOpen = !accountOpen"
          >
            <span class="avatar-dot">{{ avatarText }}</span>
            <span class="name">{{ accountName }}</span>
            <AppIcon name="chevron-down" :size="13" />
          </button>
          <div v-if="accountOpen" class="menu-pop" role="menu">
            <button type="button" role="menuitem" @click="openProfile">
              <AppIcon name="settings" :size="15" />
              账号设置
            </button>
            <button type="button" role="menuitem" @click="accountOpen = false; router.push('/drafts')">
              <AppIcon name="file" :size="15" />
              草稿箱
            </button>
            <div class="mp-sep" />
            <button type="button" role="menuitem" class="danger" @click="logout">
              <AppIcon name="logout" :size="15" />
              退出登录
            </button>
          </div>
        </div>

        <button
          type="button"
          class="icon-btn mobile-menu-btn"
          aria-label="菜单"
          :aria-expanded="menuOpen"
          @click="menuOpen = !menuOpen"
        >
          <AppIcon name="menu" :size="18" />
        </button>
      </div>
    </div>

    <div v-if="mobileSearchOpen" class="mobile-search-bar">
      <form class="header-search mobile-search-form" role="search" @submit.prevent="submitSearch">
        <AppIcon name="search" :size="15" />
        <input
          ref="mobileSearchInput"
          v-model="keyword"
          type="search"
          placeholder="输入关键词后回车搜索…"
          aria-label="搜索文章"
        >
        <button type="button" class="search-clear" aria-label="关闭搜索栏" @click="mobileSearchOpen = false">
          <AppIcon name="x" :size="13" />
        </button>
      </form>
    </div>
  </header>

  <NDrawer v-model:show="menuOpen" placement="right" :width="320">
    <NDrawerContent title="导航与标签" closable>
      <form class="header-search mb-4" style="width: 100%; display: flex" role="search" @submit.prevent="submitSearch">
        <AppIcon name="search" :size="15" />
        <input v-model="keyword" type="search" placeholder="搜索文章…" aria-label="搜索文章">
      </form>

      <p class="drawer-sec-title">页面</p>
      <div class="drawer-links">
        <button type="button" :style="isHome ? 'background: var(--accent-soft); color: var(--accent-ink); font-weight: 600' : ''" @click="menuOpen = false; router.push('/')">
          <AppIcon name="file" :size="16" />
          全部文章
        </button>
        <button type="button" :style="isDrafts ? 'background: var(--accent-soft); color: var(--accent-ink); font-weight: 600' : ''" @click="menuOpen = false; router.push('/drafts')">
          <AppIcon name="edit" :size="16" />
          草稿箱{{ meta.draftCount !== null ? '（' + meta.draftCount + '）' : '' }}
        </button>
      </div>

      <template v-if="meta.tags.length">
        <p class="drawer-sec-title">标签</p>
        <div class="tag-cloud">
          <RouterLink
            v-for="tag in meta.tags"
            :key="tag.id"
            :to="{ name: 'tag', params: { slug: tag.slug } }"
            class="chip-tag"
            :class="{ on: activeTagSlug === tag.slug }"
            @click="menuOpen = false"
          >{{ tag.name }}</RouterLink>
        </div>
      </template>

      <div class="drawer-divider" />
      <div class="drawer-links">
        <button type="button" @click="openProfile">
          <AppIcon name="user" :size="16" />
          账号设置（{{ accountName }}）
        </button>
        <button type="button" style="color: var(--danger)" @click="logout">
          <AppIcon name="logout" :size="16" />
          退出登录
        </button>
      </div>
    </NDrawerContent>
  </NDrawer>

  <NModal
    v-model:show="profileOpen"
    preset="card"
    title="账号设置"
    :style="{ width: '440px', maxWidth: '92vw' }"
    :closable="!profileSaving && !passwordSaving"
    :mask-closable="!profileSaving && !passwordSaving"
    :close-on-esc="!profileSaving && !passwordSaving"
  >
    <div class="seg-tabs account-tabs" role="tablist" aria-label="账号设置选项">
      <button type="button" role="tab" :class="{ on: profileTab === 'profile' }" :aria-selected="profileTab === 'profile'" @click="profileTab = 'profile'">个人资料</button>
      <button type="button" role="tab" :class="{ on: profileTab === 'password' }" :aria-selected="profileTab === 'password'" @click="profileTab = 'password'">修改密码</button>
    </div>

    <form v-show="profileTab === 'profile'" class="account-pane" @submit.prevent="saveDisplayName">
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
      <div class="flex justify-end gap-2 pt-1">
        <NButton :disabled="profileSaving || passwordSaving" @click="profileOpen = false">取消</NButton>
        <NButton attr-type="submit" type="primary" :loading="profileSaving">保存</NButton>
      </div>
    </form>

    <form v-show="profileTab === 'password'" class="account-pane" @submit.prevent="changePassword">
      <label class="block">
        <span class="mb-1.5 block text-[13px] text-ink-2">当前密码</span>
        <NInput v-model:value="oldPassword" type="password" show-password-on="click" placeholder="请输入当前密码" :disabled="passwordSaving" />
      </label>
      <label class="block">
        <span class="mb-1.5 block text-[13px] text-ink-2">新密码</span>
        <NInput v-model:value="newPassword" type="password" show-password-on="click" placeholder="至少 12 个字符" :disabled="passwordSaving" />
        <span class="mt-1.5 block text-[11.5px] leading-relaxed text-muted">至少 12 个字符，最多 72 字节。</span>
      </label>
      <label class="block">
        <span class="mb-1.5 block text-[13px] text-ink-2">确认新密码</span>
        <NInput v-model:value="confirmPassword" type="password" show-password-on="click" placeholder="再次输入新密码" :disabled="passwordSaving" />
      </label>
      <div class="info-box">
        <AppIcon name="info" :size="15" />
        <span>修改成功后，其他设备上的登录会话会全部失效，当前设备保持登录。</span>
      </div>
      <div class="flex justify-end gap-2 pt-1">
        <NButton :disabled="profileSaving || passwordSaving" @click="profileOpen = false">关闭</NButton>
        <NButton attr-type="submit" type="primary" :loading="passwordSaving" :disabled="profileSaving">确认修改</NButton>
      </div>
    </form>
  </NModal>
</template>
