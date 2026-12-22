import { defineStore } from 'pinia'
import { ref } from 'vue'

type Mode = 'light' | 'dark'

const STORAGE_KEY = 'suiji-theme'

export const useThemeStore = defineStore('theme', () => {
  const dark = ref(typeof document !== 'undefined' && document.documentElement.dataset.theme === 'dark')
  let systemBound = false

  function writeDataset() {
    const target = dark.value ? 'dark' : 'light'
    document.documentElement.classList.add('theme-lock')
    document.documentElement.dataset.theme = target
    requestAnimationFrame(() => {
      requestAnimationFrame(() => document.documentElement.classList.remove('theme-lock'))
    })
  }

  function init() {
    const saved = localStorage.getItem(STORAGE_KEY) as Mode | null
    if (saved === 'dark' || saved === 'light') {
      dark.value = saved === 'dark'
    } else {
      dark.value = window.matchMedia('(prefers-color-scheme: dark)').matches
    }
    writeDataset()

    if (!systemBound) {
      systemBound = true
      window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', (event) => {
        const explicit = localStorage.getItem(STORAGE_KEY)
        if (explicit === 'dark' || explicit === 'light') return
        dark.value = event.matches
        writeDataset()
      })
    }
  }

  function toggle() {
    dark.value = !dark.value
    localStorage.setItem(STORAGE_KEY, dark.value ? 'dark' : 'light')
    writeDataset()
  }

  return { dark, init, toggle }
})
