<template>
  <el-container class="admin-layout">
    <el-aside :width="isCollapsed ? '64px' : '220px'" class="sidebar">
      <div class="logo">
        <div class="logo-glow"></div>
        <h1 v-if="!isCollapsed" class="logo-text">BKsoftware</h1>
        <h1 v-else class="logo-text">BK</h1>
      </div>
      <el-menu
        :default-active="activeMenu"
        :collapse="isCollapsed"
        router
        class="sidebar-menu"
      >
        <!-- 文件管理 -->
        <el-sub-menu index="group-files">
          <template #title>
            <el-icon><FolderOpened /></el-icon>
            <span>{{ $t('nav.groupFiles') }}</span>
          </template>
          <el-menu-item index="/admin/dashboard">
            <el-icon><DataBoard /></el-icon>
            <span>{{ $t('nav.dashboard') }}</span>
          </el-menu-item>
          <el-menu-item index="/admin/folders">
            <el-icon><Folder /></el-icon>
            <span>{{ $t('nav.folders') }}</span>
          </el-menu-item>
          <el-menu-item index="/admin/codes">
            <el-icon><Key /></el-icon>
            <span>{{ $t('nav.codes') }}</span>
          </el-menu-item>
        </el-sub-menu>

        <!-- 用户中心 -->
        <el-sub-menu index="group-users">
          <template #title>
            <el-icon><UserFilled /></el-icon>
            <span>{{ $t('nav.groupUsers') }}</span>
          </template>
          <el-menu-item index="/admin/users">
            <el-icon><User /></el-icon>
            <span>{{ $t('nav.users') }}</span>
          </el-menu-item>
          <el-menu-item index="/admin/logs">
            <el-icon><Document /></el-icon>
            <span>{{ $t('nav.logs') }}</span>
          </el-menu-item>
        </el-sub-menu>

        <!-- 系统运维 -->
        <el-sub-menu index="group-system">
          <template #title>
            <el-icon><Setting /></el-icon>
            <span>{{ $t('nav.groupSystem') }}</span>
          </template>
          <el-menu-item index="/admin/storages">
            <el-icon><Box /></el-icon>
            <span>{{ $t('nav.storages') }}</span>
          </el-menu-item>
          <el-menu-item index="/admin/monitor">
            <el-icon><DataLine /></el-icon>
            <span>{{ $t('nav.monitor') }}</span>
          </el-menu-item>
          <el-menu-item index="/admin/settings">
            <el-icon><Tools /></el-icon>
            <span>{{ $t('nav.settings') }}</span>
          </el-menu-item>
        </el-sub-menu>

        <!-- 问卷调查 (顶级菜单) -->
        <el-menu-item index="/admin/surveys">
          <el-icon><List /></el-icon>
          <span>{{ $t('nav.surveys') }}</span>
        </el-menu-item>

        <!-- 反馈管理 (顶级菜单) -->
        <el-menu-item index="/admin/feedbacks">
          <el-icon><ChatDotRound /></el-icon>
          <span>{{ $t('nav.feedbacks') }}</span>
        </el-menu-item>
      </el-menu>
    </el-aside>

    <el-container>
      <el-header class="header">
        <div class="header-left">
          <el-icon class="collapse-btn" @click="toggleCollapse">
            <Fold v-if="!isCollapsed" />
            <Expand v-else />
          </el-icon>
          <el-breadcrumb separator="/">
            <el-breadcrumb-item :to="{ path: '/admin/dashboard' }">Admin</el-breadcrumb-item>
            <el-breadcrumb-item>{{ currentPageName }}</el-breadcrumb-item>
          </el-breadcrumb>
        </div>
        <div class="header-right">
          <el-button size="small" @click="router.push('/files')" style="margin-right:12px">
            <el-icon><Back /></el-icon>
            {{ $t('nav.backToFront') }}
          </el-button>
          <el-switch v-model="isZh" active-text="中" inactive-text="EN" @change="switchLang" style="margin:0 16px" />
          <el-dropdown @command="handleCommand">
            <span class="user-info">
              <el-icon><UserFilled /></el-icon>
              <span>{{ authStore.username }}</span>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">{{ $t('nav.profile') }}</el-dropdown-item>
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
  </el-container>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useI18n } from 'vue-i18n'
import {
  DataBoard, User, Folder, Key, Box, Document, Setting,
  Fold, Expand, UserFilled, DataLine, Back,
  FolderOpened, List, Tools, ChatDotRound
} from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const { locale, t } = useI18n()
const isCollapsed = ref(false)
const isZh = ref(locale.value === 'zh')

const activeMenu = computed(() => route.path)
const currentPageName = computed(() => {
  const names: Record<string, string> = {
    '/admin/dashboard': t('nav.dashboard'),
    '/admin/users': t('nav.users'),
    '/admin/folders': t('nav.folders'),
    '/admin/codes': t('nav.codes'),
    '/admin/storages': t('nav.storages'),
    '/admin/monitor': t('nav.monitor'),
    '/admin/logs': t('nav.logs'),
    '/admin/settings': t('nav.settings'),
    '/admin/surveys': t('nav.surveys'),
    '/admin/feedbacks': t('nav.feedbacks'),
    '/admin/profile': t('nav.profile'),
  }
  return names[route.path] || ''
})

function toggleCollapse() {
  isCollapsed.value = !isCollapsed.value
}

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
    router.push('/admin/profile')
  }
}
</script>

<style scoped>
.admin-layout {
  height: 100vh;
  position: relative;
  z-index: 1;
  background: transparent;
}

.sidebar {
  background: var(--bg-color-sidebar, rgba(10, 10, 10, 0.8));
  -webkit-backdrop-filter: blur(var(--glass-blur, 20px));
  backdrop-filter: blur(var(--glass-blur, 20px));
  border-right: 1px solid var(--glass-border, rgba(255, 255, 255, 0.15));
  transition: width 0.3s ease;
  overflow: hidden;
  position: relative;
  box-shadow: inset -1px 0 0 var(--glass-highlight, rgba(255, 255, 255, 0.08));
}

.sidebar::after {
  content: '';
  position: absolute;
  top: 0;
  right: 0;
  width: 1px;
  height: 100%;
  background: linear-gradient(180deg, transparent, var(--color-primary, #e63946), transparent);
  opacity: 0.4;
}

.logo {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  border-bottom: 1px solid var(--glass-border, rgba(255, 255, 255, 0.15));
}

.logo-glow {
  position: absolute;
  width: 80%;
  height: 2px;
  bottom: 0;
  background: linear-gradient(90deg, transparent, var(--color-primary, #e63946), transparent);
  animation: shimmer 3s ease-in-out infinite;
  background-size: 200% 100%;
}

.logo-text {
  color: var(--text-color, #ffffff);
  font-size: 20px;
  font-weight: 900;
  letter-spacing: 2px;
  background: linear-gradient(135deg, var(--text-color, #ffffff) 0%, var(--color-primary, #e63946) 50%, var(--text-color, #ffffff) 100%);
  background-size: 200% auto;
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  animation: shimmer 4s linear infinite;
}

.sidebar-menu {
  border-right: none;
  background: transparent;
}

:deep(.el-menu-item) {
  color: var(--text-color-secondary, #cccccc);
  transition: all 0.3s ease;
  margin: 4px 8px;
  border-radius: 8px;
}

:deep(.el-sub-menu__title) {
  color: var(--text-color-secondary, #cccccc) !important;
  transition: all 0.3s ease;
  margin: 4px 8px;
  border-radius: 8px;
}

:deep(.el-sub-menu__title:hover) {
  color: var(--text-color, #ffffff) !important;
  background: rgba(230, 57, 70, 0.08) !important;
}

:deep(.el-sub-menu .el-menu) {
  background: transparent !important;
}

:deep(.el-menu-item:hover) {
  color: var(--text-color, #ffffff) !important;
  background: rgba(230, 57, 70, 0.12) !important;
}

:deep(.el-menu-item.is-active) {
  color: var(--text-color, #ffffff) !important;
  background: rgba(230, 57, 70, 0.2) !important;
  box-shadow: inset 0 0 20px rgba(230, 57, 70, 0.1), 0 0 10px rgba(230, 57, 70, 0.15);
  position: relative;
}

:deep(.el-menu-item.is-active::before) {
  content: '';
  position: absolute;
  left: 0;
  top: 50%;
  transform: translateY(-50%);
  width: 3px;
  height: 60%;
  background: var(--color-primary, #e63946);
  border-radius: 0 2px 2px 0;
  box-shadow: 0 0 8px var(--color-primary, #e63946);
}

.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-bottom: 1px solid var(--glass-border, rgba(255, 255, 255, 0.15));
  background: var(--bg-color-header, rgba(10, 10, 10, 0.7));
  -webkit-backdrop-filter: blur(var(--glass-blur, 20px));
  backdrop-filter: blur(var(--glass-blur, 20px));
  height: var(--header-height, 60px);
  box-shadow: inset 0 -1px 0 var(--glass-highlight, rgba(255, 255, 255, 0.08));
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.collapse-btn {
  font-size: 20px;
  cursor: pointer;
  color: var(--text-color-secondary, #cccccc);
  transition: color 0.3s;
}

.collapse-btn:hover {
  color: var(--color-primary, #e63946);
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

:deep(.el-breadcrumb__inner) {
  color: var(--text-color-secondary, #cccccc) !important;
}

:deep(.el-breadcrumb__item:last-child .el-breadcrumb__inner) {
  color: var(--color-primary, #e63946) !important;
}
</style>

