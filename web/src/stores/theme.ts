import { defineStore } from 'pinia'
import { ref } from 'vue'

type Mode = 'light' | 'dark'

const STORAGE_KEY = 'suiji-theme'

export const useThemeStore = defineStore('theme', () => {
  const dark = ref(false)

  function apply() {
    document.documentElement.dataset.theme = dark.value ? 'dark' : 'light'
    localStorage.setItem(STORAGE_KEY, dark.value ? 'dark' : 'light')
  }

  function init() {
    const saved = localStorage.getItem(STORAGE_KEY) as Mode | null
    if (saved === 'dark' || saved === 'light') {
      dark.value = saved === 'dark'
    } else {
      dark.value = window.matchMedia('(prefers-color-scheme: dark)').matches
    }
    apply()
  }

  function toggle() {
    dark.value = !dark.value
    apply()
  }

  return { dark, init, toggle }
})
