<template>
  <el-container class="admin-layout">
    <el-aside :width="isCollapsed ? '64px' : '220px'" class="sidebar">
      <div class="logo">
        <h1 v-if="!isCollapsed">Alist Gateway</h1>
        <h1 v-else>AG</h1>
      </div>
      <el-menu
        :default-active="activeMenu"
        :collapse="isCollapsed"
        router
        class="sidebar-menu"
      >
        <el-menu-item index="/admin/dashboard">
          <el-icon><DataBoard /></el-icon>
          <span>{{ $t('nav.dashboard') }}</span>
        </el-menu-item>
        <el-menu-item index="/admin/users">
          <el-icon><User /></el-icon>
          <span>{{ $t('nav.users') }}</span>
        </el-menu-item>
        <el-menu-item index="/admin/folders">
          <el-icon><Folder /></el-icon>
          <span>{{ $t('nav.folders') }}</span>
        </el-menu-item>
        <el-menu-item index="/admin/codes">
          <el-icon><Key /></el-icon>
          <span>{{ $t('nav.codes') }}</span>
        </el-menu-item>
        <el-menu-item index="/admin/storages">
          <el-icon><Box /></el-icon>
          <span>{{ $t('nav.storages') }}</span>
        </el-menu-item>
        <el-menu-item index="/admin/logs">
          <el-icon><Document /></el-icon>
          <span>{{ $t('nav.logs') }}</span>
        </el-menu-item>
        <el-menu-item index="/admin/settings">
          <el-icon><Setting /></el-icon>
          <span>{{ $t('nav.settings') }}</span>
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
          <el-switch v-model="isZh" active-text="中" inactive-text="EN" @change="switchLang" style="margin-right:16px" />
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
  Fold, Expand, UserFilled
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
    '/admin/logs': t('nav.logs'),
    '/admin/settings': t('nav.settings'),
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
.admin-layout { height: 100vh; }
.sidebar { background: #304156; transition: width 0.3s; overflow: hidden; }
.logo { height: 60px; display: flex; align-items: center; justify-content: center; color: #fff; font-size: 18px; font-weight: bold; border-bottom: 1px solid rgba(255,255,255,0.1); }
.sidebar-menu { border-right: none; background: #304156; }
:deep(.el-menu-item) { color: #bfcbd9; }
:deep(.el-menu-item:hover), :deep(.el-menu-item.is-active) { color: #fff; background: #263445 !important; }
.header { display: flex; align-items: center; justify-content: space-between; border-bottom: 1px solid #e4e7ed; background: #fff; }
.header-left { display: flex; align-items: center; gap: 16px; }
.collapse-btn { font-size: 20px; cursor: pointer; }
.header-right { display: flex; align-items: center; }
.user-info { display: flex; align-items: center; gap: 8px; cursor: pointer; }
.main-content { background: #f5f7fa; }
</style>
