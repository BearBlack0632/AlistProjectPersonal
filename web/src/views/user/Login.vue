<template>
  <div class="login-page">
    <div class="login-bg-effects">
      <div class="bg-circle circle-1"></div>
      <div class="bg-circle circle-2"></div>
      <div class="bg-circle circle-3"></div>
    </div>
    <el-card class="login-card">
      <h2 class="title">BKsoftware</h2>
      <p class="subtitle">{{ $t('auth.loginSubtitle') }}</p>
      <el-form :model="form" :rules="rules" ref="formRef" @submit.prevent="handleLogin">
        <el-form-item prop="username">
          <el-input v-model="form.username" :placeholder="$t('auth.username')" prefix-icon="User" size="large" />
        </el-form-item>
        <el-form-item prop="password">
          <el-input v-model="form.password" type="password" :placeholder="$t('auth.password')" prefix-icon="Lock" size="large" show-password />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" size="large" :loading="loading" @click="handleLogin" class="login-btn">{{ $t('auth.login') }}</el-button>
        </el-form-item>
      </el-form>
      <div class="footer">
        {{ $t('auth.noAccount') }} <router-link to="/register">{{ $t('auth.register') }}</router-link>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { authApi } from '@/api/auth'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import type { FormInstance } from 'element-plus'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const { t } = useI18n()
const formRef = ref<FormInstance>()
const loading = ref(false)

const form = reactive({ username: '', password: '' })
const rules = {
  username: [{ required: true, message: () => t('auth.usernameRequired'), trigger: 'blur' }],
  password: [{ required: true, message: () => t('auth.passwordRequired'), trigger: 'blur' }],
}

async function handleLogin() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    const res = await authApi.login(form.username, form.password)
    if (res.code === 0) {
      authStore.login(res.data.user, res.data.token)
      ElMessage.success(t('auth.loginSuccess'))
      const redirect = (route.query.redirect as string) || '/'
      router.push(redirect)
    }
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || t('auth.loginFailed'))
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  position: relative;
  overflow: hidden;
}

.login-bg-effects {
  position: absolute;
  width: 100%;
  height: 100%;
  pointer-events: none;
}

.bg-circle {
  position: absolute;
  border-radius: 50%;
  filter: blur(80px);
  opacity: 0.3;
}

.circle-1 {
  width: 400px;
  height: 400px;
  background: var(--color-primary, #e63946);
  top: -100px;
  right: -100px;
  animation: pulse-glow 6s ease-in-out infinite;
}

.circle-2 {
  width: 300px;
  height: 300px;
  background: var(--color-primary-dark, #b71c1c);
  bottom: -80px;
  left: -80px;
  animation: pulse-glow 8s ease-in-out infinite 2s;
}

.circle-3 {
  width: 200px;
  height: 200px;
  background: var(--color-primary-light, #ff6b6b);
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  animation: pulse-glow 5s ease-in-out infinite 1s;
}

.login-card {
  width: 420px;
  padding: 24px;
  position: relative;
  z-index: 1;
  background: var(--bg-color-overlay) !important;
  -webkit-backdrop-filter: blur(20px) !important;
  backdrop-filter: blur(20px) !important;
  border: 1px solid var(--glass-border, rgba(255, 255, 255, 0.12)) !important;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2), inset 0 1px 0 var(--glass-highlight, rgba(255, 255, 255, 0.06)) !important;
}

.title {
  text-align: center;
  margin: 0 0 8px;
  font-size: 32px;
  font-weight: 900;
  letter-spacing: 3px;
  background: linear-gradient(135deg, var(--text-color, #fff) 0%, var(--color-primary, #e63946) 50%, var(--text-color, #fff) 100%);
  background-size: 200% auto;
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  animation: shimmer 4s linear infinite;
}

.subtitle {
  text-align: center;
  color: var(--text-color-secondary, #b0b0b0);
  margin-bottom: 32px;
}

.login-btn {
  width: 100%;
  background: linear-gradient(135deg, var(--color-primary, #e63946), var(--color-primary-dark, #b71c1c)) !important;
  border: none !important;
  font-weight: bold;
  letter-spacing: 2px;
  transition: all 0.3s ease;
}

.login-btn:hover {
  box-shadow: 0 0 20px rgba(230, 57, 70, 0.4), 0 0 40px rgba(230, 57, 70, 0.2) !important;
  transform: translateY(-1px);
}

.footer {
  text-align: center;
  margin-top: 16px;
  color: var(--text-color-secondary, #b0b0b0);
}

.footer a {
  color: var(--color-primary, #e63946);
  font-weight: bold;
}

.footer a:hover {
  text-decoration: underline;
}
</style>

<style>
body.theme-light-cyan .login-card {
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.06), inset 0 1px 0 rgba(255, 255, 255, 0.5) !important;
}

body.theme-light-cyan .login-btn:hover {
  box-shadow: 0 0 20px rgba(0, 172, 193, 0.4), 0 0 40px rgba(0, 172, 193, 0.2) !important;
}
</style>

