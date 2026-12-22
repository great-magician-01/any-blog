<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useThemeStore } from '../stores/theme'
import { errorMessage } from '../api/client'
import AppIcon from '../components/AppIcon.vue'

const username = ref('')
const password = ref('')
const showPassword = ref(false)
const loading = ref(false)
const errorMsg = ref('')
const usernameInput = ref<HTMLInputElement | null>(null)
const passwordInput = ref<HTMLInputElement | null>(null)
const auth = useAuthStore()
const theme = useThemeStore()
const router = useRouter()
const route = useRoute()

onMounted(() => {
  usernameInput.value?.focus()
})

async function submit() {
  if (loading.value) return
  const name = username.value.trim()
  if (!name || !password.value) {
    errorMsg.value = !name ? '请输入用户名' : '请输入密码'
    if (!name) usernameInput.value?.focus()
    else passwordInput.value?.focus()
    return
  }
  loading.value = true
  errorMsg.value = ''
  let ok = false
  try {
    await auth.login(name, password.value)
    ok = true
  } catch (error) {
    errorMsg.value = errorMessage(error, '登录失败，请检查用户名和密码')
  } finally {
    loading.value = false
  }
  if (!ok) return
  const raw = route.query.redirect
  const target = typeof raw === 'string' && raw.startsWith('/') && !raw.startsWith('//') ? raw : '/'
  await router.replace(target)
}
</script>

<template>
  <div class="login-screen">
    <button type="button" class="icon-btn login-theme-btn" aria-label="切换深浅色" @click="theme.toggle()">
      <AppIcon :name="theme.dark ? 'sun' : 'moon'" :size="17" />
    </button>

    <div class="login-card">
      <div class="brand">
        <span class="brand-mark login-mark">随</span>
        <span class="brand-text">
          <span class="brand-name">随记</span>
          <span class="brand-sub">SUIJI NOTES</span>
        </span>
      </div>

      <h1 class="login-title">回到随记</h1>
      <p class="login-sub">你的私人写作空间，只有你能看到。</p>

      <form novalidate @submit.prevent="submit">
        <div v-if="errorMsg" class="login-error" role="alert">
          <AppIcon name="alert" :size="15" />
          <span>{{ errorMsg }}</span>
        </div>

        <label class="login-field" for="login-username">
          <span>用户名</span>
          <input
            id="login-username"
            ref="usernameInput"
            v-model="username"
            class="login-input"
            type="text"
            autocomplete="username"
            placeholder="输入用户名"
            :disabled="loading"
            @input="errorMsg = ''"
          >
        </label>

        <label class="login-field" for="login-password">
          <span>密码</span>
          <div class="login-input-wrap">
            <input
              id="login-password"
              ref="passwordInput"
              v-model="password"
              class="login-input"
              :type="showPassword ? 'text' : 'password'"
              autocomplete="current-password"
              placeholder="输入密码"
              :disabled="loading"
              style="padding-right: 42px"
              @input="errorMsg = ''"
            >
            <button
              type="button"
              class="pw-eye"
              :aria-label="showPassword ? '隐藏密码' : '显示密码'"
              @click="showPassword = !showPassword"
            >
              <AppIcon :name="showPassword ? 'eye' : 'eye-off'" :size="16" />
            </button>
          </div>
        </label>

        <button type="submit" class="btn btn-primary login-submit" :disabled="loading">
          {{ loading ? '正在登录…' : '登录' }}
        </button>
      </form>

      <p class="login-note">
        <AppIcon name="lock" :size="13" />
        私人空间 · 仅限本人访问
      </p>
    </div>
  </div>
</template>
