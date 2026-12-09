import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// 开发时前后端分离：Vite 跑 5173，/api 与 /uploads 代理到 Go(16890)。
// 生产由 Go 托管 web/dist（见根目录 Dockerfile）。
export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://127.0.0.1:16890',
      '/uploads': 'http://127.0.0.1:16890',
    },
  },
})
