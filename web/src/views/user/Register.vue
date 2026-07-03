<template>
  <div class="register-page">
    <div class="register-bg-effects">
      <div class="bg-circle circle-1"></div>
      <div class="bg-circle circle-2"></div>
    </div>
    <el-card class="register-card">
      <h2 class="title">{{ $t('auth.registerTitle') }}</h2>
      <el-form :model="form" :rules="rules" ref="formRef" @submit.prevent="handleRegister">
        <el-form-item prop="username">
          <el-input v-model="form.username" :placeholder="$t('auth.username')" prefix-icon="User" size="large" />
        </el-form-item>
        <el-form-item prop="password">
          <el-input v-model="form.password" type="password" :placeholder="$t('auth.password')" prefix-icon="Lock" size="large" show-password />
        </el-form-item>
        <el-form-item prop="confirmPassword">
          <el-input v-model="form.confirmPassword" type="password" :placeholder="$t('auth.confirmPassword')" prefix-icon="Lock" size="large" show-password />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" size="large" :loading="loading" @click="handleRegister" class="register-btn">{{ $t('auth.register') }}</el-button>
        </el-form-item>
      </el-form>
      <div class="footer">
        {{ $t('auth.hasAccount') }} <router-link to="/login">{{ $t('auth.login') }}</router-link>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { authApi } from '@/api/auth'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import type { FormInstance } from 'element-plus'

const router = useRouter()
const { t } = useI18n()
const formRef = ref<FormInstance>()
const loading = ref(false)

const form = reactive({ username: '', password: '', confirmPassword: '' })

const validateConfirmPassword = (rule: any, value: string, callback: any) => {
  if (value !== form.password) {
    callback(new Error(t('auth.passwordMismatch')))
  } else {
    callback()
  }
}

const rules = {
  username: [
    { required: true, message: t('auth.usernameRequired'), trigger: 'blur' },
    { min: 3, max: 64, message: t('auth.usernameLength'), trigger: 'blur' },
  ],
  password: [
    { required: true, message: t('auth.passwordRequired'), trigger: 'blur' },
    { min: 6, message: t('auth.passwordLength'), trigger: 'blur' },
  ],
  confirmPassword: [
    { required: true, message: t('auth.confirmRequired'), trigger: 'blur' },
    { validator: validateConfirmPassword, trigger: 'blur' },
  ],
}

async function handleRegister() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    await authApi.register(form.username, form.password)
    ElMessage.success(t('auth.registerSuccess'))
    router.push('/login')
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || t('auth.registerFailed'))
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.register-page {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  position: relative;
  overflow: hidden;
}

.register-bg-effects {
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
  width: 350px;
  height: 350px;
  background: var(--color-primary, #e63946);
  top: -80px;
  left: -80px;
  animation: pulse-glow 7s ease-in-out infinite;
}

.circle-2 {
  width: 250px;
  height: 250px;
  background: var(--color-primary-dark, #b71c1c);
  bottom: -60px;
  right: -60px;
  animation: pulse-glow 6s ease-in-out infinite 2s;
}

.register-card {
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
  margin: 0 0 32px;
  font-size: 28px;
  font-weight: 900;
  letter-spacing: 2px;
  background: linear-gradient(135deg, var(--text-color, #fff) 0%, var(--color-primary, #e63946) 50%, var(--text-color, #fff) 100%);
  background-size: 200% auto;
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  animation: shimmer 4s linear infinite;
}

.register-btn {
  width: 100%;
  background: linear-gradient(135deg, var(--color-primary, #e63946), var(--color-primary-dark, #b71c1c)) !important;
  border: none !important;
  font-weight: bold;
  letter-spacing: 2px;
  transition: all 0.3s ease;
}

.register-btn:hover {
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
body.theme-light-cyan .register-card {
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.06), inset 0 1px 0 rgba(255, 255, 255, 0.5) !important;
}

body.theme-light-cyan .register-btn:hover {
  box-shadow: 0 0 20px rgba(0, 172, 193, 0.4), 0 0 40px rgba(0, 172, 193, 0.2) !important;
}
</style>
