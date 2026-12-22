<script setup lang="ts">
import { computed } from 'vue'
import { RouterView } from 'vue-router'
import {
  NConfigProvider,
  NDialogProvider,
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
  '"Segoe UI Variable Text", "Segoe UI", "PingFang SC", "HarmonyOS Sans SC", "Microsoft YaHei UI", "Microsoft YaHei", system-ui, sans-serif'
const fontFamilyMono =
  '"Cascadia Mono", "Consolas", "SF Mono", ui-monospace, "Microsoft YaHei UI", "PingFang SC", monospace'

const lightOverrides: GlobalThemeOverrides = {
  common: {
    primaryColor: '#536a73',
    primaryColorHover: '#485e66',
    primaryColorPressed: '#3f545c',
    primaryColorSuppl: '#536a73',
    successColor: '#4f7663',
    warningColor: '#b07d38',
    errorColor: '#a44e46',
    bodyColor: '#f4f3ef',
    baseColor: '#ffffff',
    cardColor: '#ffffff',
    modalColor: '#ffffff',
    popoverColor: '#ffffff',
    tableColor: '#ffffff',
    inputColor: '#ffffff',
    actionColor: '#f8f7f4',
    borderColor: 'rgba(36, 40, 42, 0.16)',
    textColorBase: '#24282a',
    textColor1: '#24282a',
    textColor2: '#4f565a',
    textColor3: '#646b6f',
    textColorDisabled: '#8b9194',
    placeholderColor: '#737a7e',
    borderRadius: '8px',
    borderRadiusSmall: '6px',
    fontFamily,
    fontFamilyMono,
    fontSize: '13.5px',
    fontSizeMedium: '13.5px',
    heightSmall: '32px',
    heightMedium: '36px',
    heightLarge: '42px',
    boxShadow1: '0 1px 2px rgba(30, 34, 36, 0.03), 0 8px 20px -14px rgba(30, 34, 36, 0.13)',
    boxShadow2: '0 3px 8px rgba(30, 34, 36, 0.05), 0 22px 38px -22px rgba(30, 34, 36, 0.22)',
  },
  Button: {
    textColorPrimary: '#ffffff',
    textColorHoverPrimary: '#ffffff',
    textColorPressedPrimary: '#ffffff',
    textColorFocusPrimary: '#ffffff',
    borderRadiusSmall: '7px',
    borderRadiusMedium: '8px',
  },
  Input: {
    borderRadius: '8px',
  },
  Card: {
    borderRadius: '12px',
  },
  Modal: {
    borderRadius: '12px',
  },
  Tag: {
    borderRadius: '6px',
  },
}

const darkOverrides: GlobalThemeOverrides = {
  common: {
    primaryColor: '#9fb4bc',
    primaryColorHover: '#b3c5cc',
    primaryColorPressed: '#8aa1a9',
    primaryColorSuppl: '#9fb4bc',
    successColor: '#8eb9a4',
    warningColor: '#d5a45e',
    errorColor: '#e08b82',
    bodyColor: '#141718',
    baseColor: '#1b1f20',
    cardColor: '#1b1f20',
    modalColor: '#202526',
    popoverColor: '#202526',
    tableColor: '#1b1f20',
    inputColor: '#212627',
    actionColor: '#212627',
    borderColor: 'rgba(230, 232, 229, 0.16)',
    textColorBase: '#e6e8e5',
    textColor1: '#e6e8e5',
    textColor2: '#b3babd',
    textColor3: '#919a9e',
    textColorDisabled: '#727b7f',
    placeholderColor: '#8f979b',
    borderRadius: '8px',
    borderRadiusSmall: '6px',
    fontFamily,
    fontFamilyMono,
    fontSize: '13.5px',
    fontSizeMedium: '13.5px',
    heightSmall: '32px',
    heightMedium: '36px',
    heightLarge: '42px',
    boxShadow1: '0 1px 2px rgba(0, 0, 0, 0.28)',
    boxShadow2: '0 14px 32px -18px rgba(0, 0, 0, 0.65)',
  },
  Button: {
    textColorPrimary: '#142024',
    textColorHoverPrimary: '#142024',
    textColorPressedPrimary: '#142024',
    textColorFocusPrimary: '#142024',
    borderRadiusSmall: '7px',
    borderRadiusMedium: '8px',
  },
  Input: {
    borderRadius: '8px',
  },
  Card: {
    borderRadius: '12px',
  },
  Modal: {
    borderRadius: '12px',
  },
  Tag: {
    borderRadius: '6px',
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
    <NDialogProvider>
      <NMessageProvider>
        <RouterView />
      </NMessageProvider>
    </NDialogProvider>
  </NConfigProvider>
</template>
