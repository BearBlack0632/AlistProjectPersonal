<template>
  <view class="bk-page">
    <!-- 解锁访问码 -->
    <view class="unlock-section">
      <text class="section-title">解锁访问码</text>
      <view class="unlock-form">
        <input
          class="bk-input unlock-input"
          v-model="accessCode"
          placeholder="请输入访问码"
          placeholder-style="color: #666"
          @confirm="handleUnlock"
        />
        <button class="bk-btn-primary unlock-btn" @click="handleUnlock" :loading="unlocking">
          解锁
        </button>
      </view>
    </view>

    <view class="bk-divider"></view>

    <!-- 已解锁的文件夹 -->
    <view class="section">
      <text class="section-title">已解锁的文件夹</text>
      <view v-if="loading" class="bk-loading">
        <text>加载中...</text>
      </view>
      <view v-else-if="loadError" class="bk-empty">
        <text class="bk-empty-icon">&#9888;</text>
        <text>{{ loadError }}</text>
        <button class="bk-btn-secondary retry-btn" @click="loadUnlocked">重试</button>
      </view>
      <view v-else-if="unlockedFolders.length > 0" class="folder-list">
        <view
          v-for="item in unlockedFolders"
          :key="item.folder_id"
          class="bk-card folder-item"
          @click="openFolder(item)"
        >
          <text class="folder-icon">&#128193;</text>
          <view class="folder-info">
            <text class="folder-name">{{ item.folder_name || '文件夹 #' + item.folder_id }}</text>
            <text class="folder-code bk-text-muted">ID: {{ item.access_code_id }} · 文件夹: {{ item.folder_id }}</text>
          </view>
        </view>
      </view>
      <view v-else class="bk-empty">
        <text class="bk-empty-icon">&#128274;</text>
        <text>暂无已解锁的文件夹</text>
        <text class="bk-text-muted empty-hint">请输入访问码解锁文件夹</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { accessApi, userApi } from '@/api/files'

const accessCode = ref('')
const unlocking = ref(false)
const unlockedFolders = ref<any[]>([])
const loading = ref(false)
const loadError = ref('')

async function handleUnlock() {
  if (!accessCode.value) {
    uni.showToast({ title: '请输入访问码', icon: 'none' })
    return
  }
  unlocking.value = true
  try {
    await accessApi.unlock(accessCode.value)
    uni.showToast({ title: '解锁成功', icon: 'success' })
    accessCode.value = ''
    loadUnlocked()
  } catch {
    // handled by interceptor
  } finally {
    unlocking.value = false
  }
}

async function loadUnlocked() {
  loading.value = true
  loadError.value = ''
  try {
    const token = uni.getStorageSync('token')
    console.log('[Access] token:', token ? token.substring(0, 20) + '...' : 'EMPTY')
    if (!token) {
      loadError.value = '请先登录'
      return
    }
    const codes = await userApi.getMyAccessCodes()
    console.log('[Access] loaded codes:', JSON.stringify(codes))
    unlockedFolders.value = Array.isArray(codes) ? codes : []
    console.log('[Access] unlockedFolders count:', unlockedFolders.value.length)
  } catch (e: any) {
    console.error('[Access] loadUnlocked failed:', e?.message || e)
    loadError.value = '加载失败: ' + (e?.message || '网络错误')
  } finally {
    loading.value = false
  }
}

function openFolder(item: any) {
  if (item.folder_id) {
    uni.navigateTo({
      url: `/pages/files/browser?folder_id=${item.folder_id}&folder_name=${encodeURIComponent(item.folder_name || '')}&path=/`,
    })
  }
}

onShow(() => {
  loadUnlocked()
})
</script>

<style scoped>
.section-title {
  display: block;
  font-size: 32rpx;
  font-weight: 600;
  color: #f0f0f0;
  margin-bottom: 24rpx;
}

.unlock-form {
  display: flex;
  gap: 16rpx;
}

.unlock-input {
  flex: 1;
}

.unlock-btn {
  width: 200rpx;
  height: 80rpx;
  line-height: 80rpx;
  font-size: 28rpx;
}

.section {
  margin-top: 24rpx;
}

.folder-list {
  display: flex;
  flex-direction: column;
  gap: 12rpx;
}

.folder-item {
  display: flex;
  align-items: center;
  padding: 24rpx 28rpx;
}

.folder-icon {
  font-size: 40rpx;
  margin-right: 20rpx;
}

.folder-info {
  flex: 1;
}

.folder-name {
  display: block;
  font-size: 28rpx;
  color: #f0f0f0;
  font-weight: 500;
}

.folder-code {
  display: block;
  font-size: 22rpx;
  margin-top: 4rpx;
}

.retry-btn {
  margin-top: 24rpx;
  padding: 12rpx 40rpx;
  font-size: 26rpx;
}

.empty-hint {
  margin-top: 12rpx;
  font-size: 24rpx;
}
</style>
