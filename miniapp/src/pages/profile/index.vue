<template>
  <view class="bk-page">
    <!-- 用户信息 -->
    <view class="bk-card user-card">
      <view class="user-avatar">
        <text class="avatar-text">{{ avatarText }}</text>
      </view>
      <view class="user-info">
        <text class="user-name">{{ authStore.username || '未登录' }}</text>
        <text class="user-role bk-tag bk-tag-info">{{ authStore.user?.role === 'admin' ? '管理员' : '普通用户' }}</text>
      </view>
    </view>

    <!-- 功能菜单 -->
    <view class="menu-list">
      <view class="bk-card menu-item" @click="navigateTo('/pages/feedback/index')">
        <text class="menu-icon">&#128172;</text>
        <text class="menu-text">意见反馈</text>
        <text class="menu-arrow">></text>
      </view>
      <view class="bk-card menu-item" @click="showChangePassword = true">
        <text class="menu-icon">&#128274;</text>
        <text class="menu-text">修改密码</text>
        <text class="menu-arrow">></text>
      </view>
      <view class="bk-card menu-item" @click="loadLogs">
        <text class="menu-icon">&#128196;</text>
        <text class="menu-text">访问日志</text>
        <text class="menu-arrow">></text>
      </view>
    </view>

    <!-- 登出按钮 -->
    <view class="logout-area">
      <button class="bk-btn-secondary logout-btn" @click="handleLogout">退出登录</button>
    </view>

    <!-- 修改密码弹窗 -->
    <view v-if="showChangePassword" class="modal-mask" @click="showChangePassword = false">
      <view class="modal-content bk-card" @click.stop>
        <text class="modal-title">修改密码</text>
        <view class="form-item">
          <input class="bk-input" v-model="pwdForm.old_password" type="password" placeholder="当前密码" placeholder-style="color: #666" />
        </view>
        <view class="form-item">
          <input class="bk-input" v-model="pwdForm.new_password" type="password" placeholder="新密码 (至少8位)" placeholder-style="color: #666" />
        </view>
        <view class="modal-actions">
          <button class="bk-btn-secondary modal-btn" @click="showChangePassword = false">取消</button>
          <button class="bk-btn-primary modal-btn" @click="handleChangePassword" :loading="changingPwd">确认</button>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { userApi } from '@/api/files'

const authStore = useAuthStore()
const showChangePassword = ref(false)
const changingPwd = ref(false)
const pwdForm = ref({ old_password: '', new_password: '' })

const avatarText = computed(() => {
  const name = authStore.username
  return name ? name.charAt(0).toUpperCase() : '?'
})

function navigateTo(url: string) {
  uni.navigateTo({ url })
}

async function handleChangePassword() {
  if (!pwdForm.value.old_password || !pwdForm.value.new_password) {
    uni.showToast({ title: '请填写完整', icon: 'none' })
    return
  }
  if (pwdForm.value.new_password.length < 8) {
    uni.showToast({ title: '新密码至少8位', icon: 'none' })
    return
  }
  changingPwd.value = true
  try {
    await userApi.changePassword(pwdForm.value)
    uni.showToast({ title: '密码修改成功', icon: 'success' })
    showChangePassword.value = false
    pwdForm.value = { old_password: '', new_password: '' }
  } catch {
    // handled
  } finally {
    changingPwd.value = false
  }
}

async function loadLogs() {
  try {
    const logs = await userApi.getMyLogs({ page: 1, page_size: 20 })
    if (!logs || (Array.isArray(logs) && logs.length === 0)) {
      uni.showToast({ title: '暂无访问日志', icon: 'none' })
      return
    }
    // Show logs in a modal
    const logArr = Array.isArray(logs) ? logs : []
    const items = logArr.map((l: any) => `${l.action} - ${l.file_path || '-'} (${l.created_at})`)
    uni.showModal({
      title: '最近访问日志',
      content: items.slice(0, 10).join('\n'),
      showCancel: false,
    })
  } catch {
    // handled
  }
}

async function handleLogout() {
  uni.showModal({
    title: '确认退出',
    content: '确定要退出登录吗？',
    success: async (res) => {
      if (res.confirm) {
        await authStore.logout()
        uni.reLaunch({ url: '/pages/login/index' })
      }
    },
  })
}
</script>

<style scoped>
.user-card {
  display: flex;
  align-items: center;
  padding: 32rpx;
  margin-bottom: 32rpx;
}

.user-avatar {
  width: 96rpx;
  height: 96rpx;
  border-radius: 50%;
  background: #e63946;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 24rpx;
}

.avatar-text {
  font-size: 40rpx;
  font-weight: 700;
  color: #ffffff;
}

.user-info {
  flex: 1;
}

.user-name {
  display: block;
  font-size: 34rpx;
  font-weight: 600;
  color: #f0f0f0;
  margin-bottom: 8rpx;
}

.menu-list {
  display: flex;
  flex-direction: column;
  gap: 12rpx;
  margin-bottom: 48rpx;
}

.menu-item {
  display: flex;
  align-items: center;
  padding: 28rpx 32rpx;
}

.menu-icon {
  font-size: 36rpx;
  margin-right: 20rpx;
}

.menu-text {
  flex: 1;
  font-size: 30rpx;
  color: #f0f0f0;
}

.menu-arrow {
  color: #666666;
  font-size: 28rpx;
}

.logout-area {
  padding: 0 0 60rpx;
}

.logout-btn {
  width: 100%;
  height: 88rpx;
  line-height: 88rpx;
  font-size: 30rpx;
  color: #e63946;
  border-color: rgba(230, 57, 70, 0.3);
}

/* Modal */
.modal-mask {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.7);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 999;
}

.modal-content {
  width: 600rpx;
  padding: 40rpx;
}

.modal-title {
  display: block;
  font-size: 34rpx;
  font-weight: 600;
  color: #f0f0f0;
  margin-bottom: 32rpx;
  text-align: center;
}

.form-item {
  margin-bottom: 24rpx;
}

.modal-actions {
  display: flex;
  gap: 24rpx;
  margin-top: 32rpx;
}

.modal-btn {
  flex: 1;
  height: 80rpx;
  line-height: 80rpx;
  font-size: 28rpx;
}
</style>
