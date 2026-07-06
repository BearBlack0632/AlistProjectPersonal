<template>
  <view class="login-page">
    <!-- 背景光晕 -->
    <view class="glow-circle glow-1"></view>
    <view class="glow-circle glow-2"></view>
    <view class="glow-circle glow-3"></view>

    <!-- 登录卡片 -->
    <view class="login-card">
      <view class="login-header">
        <text class="login-title">BKsoftware</text>
        <text class="login-subtitle">welcome</text>
      </view>

      <!-- 微信一键登录 -->
      <view class="wx-login-section">
        <button class="bk-btn-primary wx-login-btn" @click="handleWxLogin" :loading="wxLoading">
          微信一键登录
        </button>
      </view>

      <view class="login-divider">
        <view class="divider-line"></view>
        <text class="divider-text">或使用账号登录</text>
        <view class="divider-line"></view>
      </view>

      <!-- 账号密码登录/注册 -->
      <view class="login-form">
        <view class="form-item">
          <input
            class="bk-input"
            v-model="username"
            :placeholder="isRegister ? '用户名（至少3位）' : '用户名'"
            placeholder-style="color: #888888"
            @confirm="isRegister ? handleRegister() : handleLogin()"
          />
        </view>
        <view class="form-item">
          <input
            class="bk-input"
            v-model="password"
            type="password"
            :placeholder="isRegister ? '密码（至少8位，含大小写/数字）' : '密码'"
            placeholder-style="color: #888888"
            @confirm="isRegister ? handleRegister() : handleLogin()"
          />
        </view>
        <button class="bk-btn-primary login-btn" @click="isRegister ? handleRegister() : handleLogin()" :loading="loading">
          {{ isRegister ? '注册' : '登录' }}
        </button>
        <view class="toggle-mode" @click="isRegister = !isRegister">
          <text class="bk-text-muted">{{ isRegister ? '已有账号？去登录' : '没有账号？去注册' }}</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { useAuthStore } from '@/stores/auth'
import { authApi } from '@/api/auth'

const authStore = useAuthStore()
const username = ref('')
const password = ref('')
const loading = ref(false)
const wxLoading = ref(false)
const isRegister = ref(false)

// Check if already logged in with a valid token
onShow(() => {
  if (authStore.isLoggedIn) {
    uni.switchTab({ url: '/pages/index/index' })
  }
})

async function handleLogin() {
  if (!username.value || !password.value) {
    uni.showToast({ title: '请输入用户名和密码', icon: 'none' })
    return
  }
  loading.value = true
  try {
    await authStore.login(username.value, password.value)
    uni.showToast({ title: '登录成功', icon: 'success' })
    setTimeout(() => {
      uni.switchTab({ url: '/pages/index/index' })
    }, 1000)
  } catch (err: any) {
    // error toast already shown by request interceptor for login endpoint
  } finally {
    loading.value = false
  }
}

async function handleRegister() {
  if (!username.value || !password.value) {
    uni.showToast({ title: '请输入用户名和密码', icon: 'none' })
    return
  }
  loading.value = true
  try {
    await authApi.register(username.value, password.value)
    uni.showToast({ title: '注册成功，请登录', icon: 'success' })
    isRegister.value = false
    // Keep username, clear password for login
    password.value = ''
  } catch (err: any) {
    // error toast shown by request interceptor
  } finally {
    loading.value = false
  }
}

async function handleWxLogin() {
  wxLoading.value = true
  try {
    await authStore.wxLogin()
    uni.showToast({ title: '登录成功', icon: 'success' })
    setTimeout(() => {
      uni.switchTab({ url: '/pages/index/index' })
    }, 1000)
  } catch (err: any) {
    const msg = err?.message || '微信登录失败'
    uni.showToast({ title: msg, icon: 'none', duration: 3000 })
  } finally {
    wxLoading.value = false
  }
}
</script>

<style scoped>
/* === 登录页 (协议 8.3) === */
.login-page {
  min-height: 100vh;
  background: #000000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 48rpx;
  position: relative;
  overflow: hidden;
}

/* === 背景光晕 === */
.glow-circle {
  position: fixed;
  border-radius: 50%;
  opacity: 0.3;
  z-index: 0;
}

.glow-1 {
  width: 400rpx;
  height: 400rpx;
  background: #e63946;
  top: -100rpx;
  right: -100rpx;
  animation: pulse-glow 6s ease-in-out infinite;
}

.glow-2 {
  width: 300rpx;
  height: 300rpx;
  background: #b71c1c;
  bottom: -50rpx;
  left: -80rpx;
  animation: pulse-glow 8s ease-in-out infinite;
}

.glow-3 {
  width: 200rpx;
  height: 200rpx;
  background: #ff6b6b;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  animation: pulse-glow 5s ease-in-out infinite;
}

@keyframes pulse-glow {
  0%, 100% { opacity: 0.2; transform: scale(1); }
  50% { opacity: 0.4; transform: scale(1.1); }
}

/* === 登录卡片 === */
.login-card {
  width: 100%;
  max-width: 680rpx;
  background: rgba(18, 18, 18, 0.95);
  border: 1rpx solid rgba(255, 255, 255, 0.15);
  border-radius: 24rpx;
  padding: 64rpx 48rpx;
  box-shadow: 0 8rpx 60rpx rgba(0, 0, 0, 0.3);
  position: relative;
  z-index: 1;
}

/* === 品牌标题 (协议 3.3) === */
.login-header {
  text-align: center;
  margin-bottom: 64rpx;
}

.login-title {
  display: block;
  font-size: 64rpx;
  font-weight: 900;
  letter-spacing: 6rpx;
  background: linear-gradient(135deg, #ffffff 0%, #e63946 50%, #ffffff 100%);
  background-size: 200% auto;
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  animation: bk-shimmer 4s linear infinite;
}

.login-subtitle {
  display: block;
  font-size: 26rpx;
  font-weight: 400;
  color: #cccccc;
  letter-spacing: 8rpx;
  margin-top: 12rpx;
}

/* === 微信登录 === */
.wx-login-section {
  margin-bottom: 48rpx;
}

.wx-login-btn {
  width: 100%;
  height: 96rpx;
  line-height: 96rpx;
  font-size: 32rpx;
}

/* === 分割线 === */
.login-divider {
  display: flex;
  align-items: center;
  margin-bottom: 48rpx;
}

.divider-line {
  flex: 1;
  height: 1rpx;
  background: rgba(255, 255, 255, 0.12);
}

.divider-text {
  padding: 0 24rpx;
  font-size: 24rpx;
  font-weight: 400;
  color: #888888;
}

/* === 登录表单 === */
.login-form {
  display: flex;
  flex-direction: column;
  gap: 24rpx;
}

.form-item {
  width: 100%;
}

.login-btn {
  width: 100%;
  height: 96rpx;
  line-height: 96rpx;
  font-size: 32rpx;
  margin-top: 16rpx;
  letter-spacing: 4rpx;
}

.toggle-mode {
  text-align: center;
  padding: 16rpx 0;
}
</style>
