<script setup lang="ts">
function toTop() {
  window.scrollTo({ top: 0, behavior: 'smooth' })
}
</script>

<template>
  <footer class="site-foot">
    <span>© 2026 随记</span>
    <span class="foot-note"><slot>一个只有自己看的角落 · 文字与时间都慢慢留下</slot></span>
    <button type="button" class="foot-top border-0 bg-transparent cursor-pointer" @click="toTop">回到顶部 ↑</button>
  </footer>
</template>
