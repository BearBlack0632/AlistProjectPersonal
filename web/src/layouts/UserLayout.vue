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
          <!-- 访问码 (一级菜单) -->
          <el-menu-item index="/access">{{ $t('nav.accessCode') }}</el-menu-item>
          <!-- 问卷调查 (一级菜单) -->
          <el-menu-item index="/surveys">{{ $t('nav.surveys') }}</el-menu-item>
          <!-- 我的日志 (一级菜单) -->
          <el-menu-item index="/my-logs">{{ $t('nav.myLogs') }}</el-menu-item>
          <!-- 提交反馈 (一级菜单) -->
          <el-menu-item index="/feedback">{{ $t('nav.feedback') }}</el-menu-item>
        </el-menu>
      </div>
      <div class="header-right">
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
import { UserFilled } from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const { locale } = useI18n()
const isZh = ref(locale.value === 'zh')

const activeMenu = computed(() => route.path)

function switchLang(val: string | number | boolean) {
  const lang = val ? 'zh' : 'en'
  locale.value = lang
  localStorage.setItem('locale', lang)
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
  border-bottom: 1px solid var(--glass-border, rgba(255, 255, 255, 0.15));
  background: var(--bg-color-header, rgba(10, 10, 10, 0.7));
  -webkit-backdrop-filter: blur(var(--glass-blur, 20px));
  backdrop-filter: blur(var(--glass-blur, 20px));
  box-shadow: inset 0 -1px 0 var(--glass-highlight, rgba(255, 255, 255, 0.08));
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
  background: linear-gradient(135deg, var(--text-color, #ffffff) 0%, var(--color-primary, #e63946) 50%, var(--text-color, #ffffff) 100%);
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
  color: var(--text-color-secondary, #cccccc);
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

/* Horizontal sub-menu trigger (dropdown title) */
:deep(.el-menu--horizontal .el-sub-menu__title) {
  color: var(--text-color-secondary, #cccccc) !important;
  border-bottom: 2px solid transparent;
  transition: all 0.3s ease;
}

:deep(.el-menu--horizontal .el-sub-menu__title:hover) {
  color: var(--color-primary, #e63946) !important;
  background: transparent !important;
}

:deep(.el-menu--horizontal .el-sub-menu.is-active .el-sub-menu__title) {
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
  color: var(--text-color, #ffffff);
  transition: color 0.3s;
}

.user-info:hover {
  color: var(--color-primary, #e63946);
}

.main-content {
  background: transparent !important;
  position: relative;
  z-index: 1;
  color: var(--text-color, #ffffff);
}
</style>

