<script setup lang="ts">
import AppHeader from '../components/AppHeader.vue'

const skeletons = 6
</script>

<template>
  <div class="min-h-dvh">
    <AppHeader />

    <main
      class="mx-auto grid max-w-[1280px] grid-cols-1 gap-6 px-5 pt-6 lg:grid-cols-[200px_minmax(0,1fr)_152px] lg:gap-7 lg:px-6"
    >
      <aside class="hidden lg:block">
        <p class="mb-3 px-2.5 font-mono text-[10px] uppercase tracking-[.14em] text-muted">分类</p>
        <div class="space-y-1">
          <div v-for="i in 5" :key="i" class="h-9 rounded-lg bg-surface-2" />
        </div>
      </aside>

      <section class="min-w-0">
        <div class="mb-4 flex items-end justify-between">
          <div>
            <h1 class="text-xl font-semibold tracking-tight text-ink">最新文章</h1>
            <p class="mt-1 text-[11.5px] text-muted">正在接入接口…</p>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-4 md:grid-cols-3">
          <article
            v-for="i in skeletons"
            :key="i"
            class="overflow-hidden rounded-[13px] border border-line bg-surface"
          >
            <div class="h-[168px] bg-surface-2" />
            <div class="space-y-2 p-4">
              <div class="h-2 w-2/5 rounded bg-surface-2" />
              <div class="h-2 w-11/12 rounded bg-surface-2" />
              <div class="h-2 w-2/3 rounded bg-surface-2" />
            </div>
          </article>
        </div>
      </section>

      <aside class="hidden lg:block">
        <div class="rounded-[13px] border border-line bg-surface p-3.5">
          <p class="mb-2 font-mono text-[10px] uppercase tracking-[.14em] text-muted">创作</p>
          <button
            type="button"
            class="h-10 w-full cursor-not-allowed rounded-lg bg-accent text-[13px] font-semibold text-white opacity-40"
            disabled
          >发布文章</button>
          <p class="mt-2 text-[10.5px] leading-relaxed text-muted">登录后可用</p>
        </div>
      </aside>
    </main>

    <footer class="mx-auto mt-12 max-w-[1280px] border-t border-line px-6 py-6 text-[11px] text-muted">
      © 2026 随记
    </footer>
  </div>
</template>
