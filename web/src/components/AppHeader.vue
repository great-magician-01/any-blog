<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { useThemeStore } from '../stores/theme'

const theme = useThemeStore()
</script>

<template>
  <header class="header-blur sticky top-0 z-30 border-b border-line backdrop-blur-md">
    <div class="mx-auto flex h-16 max-w-[1280px] items-center gap-6 px-5 lg:px-6">
      <RouterLink to="/" class="flex flex-none items-center gap-2.5">
        <span
          class="grid h-[30px] w-[30px] place-items-center rounded-full bg-ink font-serif text-sm text-paper"
        >随</span>
        <span class="flex flex-col leading-none">
          <span class="text-[15.5px] font-semibold tracking-wide text-ink">随记</span>
          <span class="mt-1 font-mono text-[9px] uppercase tracking-[.2em] text-muted">Suiji Notes</span>
        </span>
      </RouterLink>

      <nav class="flex items-center gap-1">
        <RouterLink
          to="/"
          class="rounded-[7px] px-2.5 py-1.5 text-[13.2px] text-ink-2 transition hover:bg-surface-2 hover:text-ink"
        >首页</RouterLink>
        <span class="rounded-[7px] px-2.5 py-1.5 text-[13.2px] text-muted/60">分类接入中</span>
      </nav>

      <div class="ml-auto flex items-center gap-2">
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
      </div>
    </div>
  </header>
</template>
