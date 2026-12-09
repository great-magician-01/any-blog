<script setup lang="ts">
import { ref } from 'vue'
import { NButton, NInput, useMessage } from 'naive-ui'

const username = ref('')
const password = ref('')
const message = useMessage()

function submit() {
  message.info('登录接口将在下一步接入')
}
</script>

<template>
  <div class="grid min-h-dvh place-items-center bg-paper px-6">
    <div class="w-full max-w-[360px] rounded-2xl border border-line bg-surface p-7">
      <div class="flex items-center gap-2.5">
        <span
          class="grid h-9 w-9 place-items-center rounded-full bg-ink font-serif text-[15px] text-paper"
        >随</span>
        <span class="flex flex-col leading-none">
          <span class="text-[15px] font-semibold text-ink">随记</span>
          <span class="mt-1 font-mono text-[9px] uppercase tracking-[.2em] text-muted">Suiji Notes</span>
        </span>
      </div>

      <h1 class="mt-7 text-lg font-semibold text-ink">登录</h1>
      <p class="mt-1 text-xs text-muted">所有页面都需要登录后访问</p>

      <form class="mt-6 space-y-3" @submit.prevent="submit">
        <NInput v-model:value="username" size="large" placeholder="用户名" />
        <NInput
          v-model:value="password"
          size="large"
          type="password"
          show-password-on="click"
          placeholder="密码"
        />
        <NButton attr-type="submit" type="primary" size="large" block>登录</NButton>
      </form>

      <p class="mt-4 text-[10.5px] leading-relaxed text-muted">
        没有注册入口，账号由管理员初始化。
      </p>
    </div>
  </div>
</template>
