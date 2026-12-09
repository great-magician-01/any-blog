<script setup lang="ts">
import { computed } from 'vue'
import { RouterView } from 'vue-router'
import {
  NConfigProvider,
  NMessageProvider,
  darkTheme,
  dateZhCN,
  zhCN,
  type GlobalThemeOverrides,
} from 'naive-ui'
import { useThemeStore } from './stores/theme'

const theme = useThemeStore()
theme.init()

const fontFamily =
  '"Segoe UI Variable Text", "Segoe UI", "PingFang SC", "Microsoft YaHei", system-ui, sans-serif'

const lightOverrides: GlobalThemeOverrides = {
  common: {
    primaryColor: '#5f7078',
    primaryColorHover: '#6c7d85',
    primaryColorPressed: '#53636b',
    primaryColorSuppl: '#6c7d85',
    borderRadius: '8px',
    fontFamily,
  },
}

const darkOverrides: GlobalThemeOverrides = {
  common: {
    primaryColor: '#93a6ae',
    primaryColorHover: '#a6b8bf',
    primaryColorPressed: '#82959d',
    primaryColorSuppl: '#a6b8bf',
    borderRadius: '8px',
    fontFamily,
  },
}

const overrides = computed(() => (theme.dark ? darkOverrides : lightOverrides))
const naiveTheme = computed(() => (theme.dark ? darkTheme : null))
</script>

<template>
  <NConfigProvider
    :theme="naiveTheme"
    :theme-overrides="overrides"
    :locale="zhCN"
    :date-locale="dateZhCN"
  >
    <NMessageProvider>
      <RouterView />
    </NMessageProvider>
  </NConfigProvider>
</template>
