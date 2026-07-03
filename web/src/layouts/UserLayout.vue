<template>
  <el-container class="user-layout">
    <el-header class="header">
      <div class="header-left">
        <h2 class="logo">BKsoftware</h2>
        <el-menu
          :default-active="activeMenu"
          mode="horizontal"
          router
          class="nav-menu"
        >
          <el-menu-item index="/files">{{ $t('nav.files') }}</el-menu-item>
          <el-menu-item index="/access">{{ $t('nav.accessCode') }}</el-menu-item>
          <el-menu-item index="/my-logs">{{ $t('nav.myLogs') }}</el-menu-item>
        </el-menu>
      </div>
      <div class="header-right">
        <el-tooltip :content="isDarkTheme ? $t('nav.switchToLight') : $t('nav.switchToDark')" placement="bottom">
          <el-icon class="theme-toggle" @click="toggleTheme" :size="18">
            <Moon v-if="isDarkTheme" />
            <Sunny v-else />
          </el-icon>
        </el-tooltip>
        <el-switch v-model="isZh" active-text="中" inactive-text="EN" @change="switchLang" style="margin:0 16px" />
        <el-dropdown @command="handleCommand">
          <span class="user-info">
            <el-icon><UserFilled /></el-icon>
            <span>{{ authStore.username }}</span>
          </span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="profile">{{ $t('nav.profile') }}</el-dropdown-item>
              <el-dropdown-item v-if="authStore.isAdmin" command="admin">{{ $t('nav.adminPanel') }}</el-dropdown-item>
              <el-dropdown-item command="logout" divided>{{ $t('nav.logout') }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </el-header>

    <el-main class="main-content">
      <router-view />
    </el-main>
  </el-container>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useI18n } from 'vue-i18n'
import { UserFilled, Moon, Sunny } from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const { locale } = useI18n()
const isZh = ref(locale.value === 'zh')
const isDarkTheme = ref(!document.body.classList.contains('theme-light-cyan'))

const activeMenu = computed(() => route.path)

function switchLang(val: string | number | boolean) {
  const lang = val ? 'zh' : 'en'
  locale.value = lang
  localStorage.setItem('locale', lang)
}

function toggleTheme() {
  if (isDarkTheme.value) {
    document.body.classList.add('theme-light-cyan')
    localStorage.setItem('theme', 'light-cyan')
  } else {
    document.body.classList.remove('theme-light-cyan')
    localStorage.setItem('theme', 'dark')
  }
  isDarkTheme.value = !isDarkTheme.value
}

function handleCommand(command: string) {
  if (command === 'logout') {
    authStore.logout()
    router.push('/login')
  } else if (command === 'profile') {
    router.push('/profile')
  } else if (command === 'admin') {
    router.push('/admin/dashboard')
  }
}
</script>

<style scoped>
.user-layout {
  height: 100vh;
  position: relative;
  z-index: 1;
  background: transparent;
}

.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-bottom: 1px solid var(--glass-border, rgba(255, 255, 255, 0.12));
  background: var(--bg-color-header, rgba(0, 0, 0, 0.2));
  -webkit-backdrop-filter: blur(var(--glass-blur, 20px));
  backdrop-filter: blur(var(--glass-blur, 20px));
  box-shadow: inset 0 -1px 0 var(--glass-highlight, rgba(255, 255, 255, 0.04));
}

.header-left {
  display: flex;
  align-items: center;
  gap: 24px;
}

.logo {
  margin: 0;
  font-size: 22px;
  font-weight: 900;
  letter-spacing: 2px;
  background: linear-gradient(135deg, var(--text-color, #fff) 0%, var(--color-primary, #e63946) 50%, var(--text-color, #fff) 100%);
  background-size: 200% auto;
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  animation: shimmer 4s linear infinite;
}

.nav-menu {
  border-bottom: none;
  background: transparent;
}

:deep(.el-menu--horizontal .el-menu-item) {
  color: var(--text-color-secondary, #b0b0b0);
  border-bottom: 2px solid transparent;
  transition: all 0.3s ease;
}

:deep(.el-menu--horizontal .el-menu-item:hover) {
  color: var(--color-primary, #e63946) !important;
  background: transparent !important;
}

:deep(.el-menu--horizontal .el-menu-item.is-active) {
  color: var(--color-primary, #e63946) !important;
  border-bottom-color: var(--color-primary, #e63946);
}

.header-right {
  display: flex;
  align-items: center;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  color: var(--text-color, #f5f5f5);
  transition: color 0.3s;
}

.user-info:hover {
  color: var(--color-primary, #e63946);
}

.theme-toggle {
  cursor: pointer;
  color: var(--text-color-secondary, #b0b0b0);
  transition: color 0.3s;
}

.theme-toggle:hover {
  color: var(--color-primary, #e63946);
}

.main-content {
  background: transparent;
  position: relative;
  z-index: 1;
}
</style>

<style>
/* theme-light-cyan overrides for UserLayout (non-scoped) */
body.theme-light-cyan .user-layout .logo {
  background: linear-gradient(135deg, #1a1a2e 0%, #00acc1 50%, #1a1a2e 100%) !important;
  background-size: 200% auto !important;
  -webkit-background-clip: text !important;
  background-clip: text !important;
  -webkit-text-fill-color: transparent !important;
  animation: shimmer 4s linear infinite;
}

body.theme-light-cyan .user-layout .el-menu--horizontal .el-menu-item:hover {
  color: var(--color-primary, #00acc1) !important;
}

body.theme-light-cyan .user-layout .el-menu--horizontal .el-menu-item.is-active {
  color: var(--color-primary, #00acc1) !important;
  border-bottom-color: var(--color-primary, #00acc1);
}
</style>
