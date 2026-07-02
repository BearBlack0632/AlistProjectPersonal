<template>
  <el-container class="user-layout">
    <el-header class="header">
      <div class="header-left">
        <h2 class="logo">Alist Gateway</h2>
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
        <el-switch v-model="isZh" active-text="中" inactive-text="EN" @change="switchLang" style="margin-right:16px" />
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
.user-layout { height: 100vh; }
.header { display: flex; align-items: center; justify-content: space-between; border-bottom: 1px solid #e4e7ed; background: #fff; }
.header-left { display: flex; align-items: center; gap: 24px; }
.logo { margin: 0; font-size: 20px; color: #409eff; }
.nav-menu { border-bottom: none; }
.header-right { display: flex; align-items: center; }
.user-info { display: flex; align-items: center; gap: 8px; cursor: pointer; }
.main-content { background: #f5f7fa; }
</style>
