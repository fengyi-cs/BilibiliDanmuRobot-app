<script setup lang="ts">
import { RouterView } from 'vue-router'
import { NConfigProvider, NDialogProvider, NMessageProvider, NGlobalStyle, darkTheme } from 'naive-ui'
import { useLocale } from './composables/useLocale'
import { useTheme } from './composables/useTheme'

const { naiveLocale } = useLocale()
const { isDark, themeOverrides } = useTheme()
</script>

<template>
  <n-config-provider :locale="naiveLocale" :theme="isDark ? darkTheme : null" :theme-overrides="themeOverrides">
    <n-global-style />
    <n-message-provider>
      <n-dialog-provider>
        <router-view />
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>

<style>
/* Global styles can be added here or in style.css */
</style>
