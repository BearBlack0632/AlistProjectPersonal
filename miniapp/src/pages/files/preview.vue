<template>
  <view class="bk-page">
    <view class="preview-header">
      <text class="file-name">{{ fileName }}</text>
      <text class="file-size">{{ formatSize(fileSize) }}</text>
    </view>

    <!-- 图片预览 -->
    <view v-if="isImage" class="preview-image">
      <image
        :src="proxyUrl"
        mode="widthFix"
        style="width: 100%;"
        @click="previewFullImage"
      />
    </view>

    <!-- 视频预览 -->
    <view v-else-if="isVideo" class="preview-video">
      <video
        :src="proxyUrl"
        :controls="true"
        :autoplay="false"
        :show-center-play-btn="true"
        style="width: 100%;"
        object-fit="contain"
      />
    </view>

    <!-- 音频预览 -->
    <view v-else-if="isAudio" class="preview-audio">
      <view class="audio-icon">&#127925;</view>
      <text class="audio-name">{{ fileName }}</text>
      <audio
        :src="proxyUrl"
        :controls="true"
        :autoplay="false"
        style="width: 100%; margin-top: 24rpx;"
      />
    </view>

    <!-- 其他文件 -->
    <view v-else class="preview-other">
      <text class="other-icon">&#128196;</text>
      <text class="other-name">{{ fileName }}</text>
      <text class="other-hint">此文件类型暂不支持预览</text>
      <button class="bk-btn-primary download-btn" @click="downloadFile">
        下载文件
      </button>
    </view>

    <!-- 底部操作栏 -->
    <view class="action-bar">
      <button class="bk-btn-secondary action-btn" @click="downloadFile">下载</button>
      <button class="bk-btn-secondary action-btn" @click="copyLink">复制链接</button>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { buildProxyUrl } from '@/api/request'

const folderId = ref(0)
const filePath = ref('')
const fileName = ref('')
const fileSize = ref(0)

const proxyUrl = computed(() => buildProxyUrl(folderId.value, filePath.value))

const isImage = computed(() => {
  const ext = fileName.value.split('.').pop()?.toLowerCase() || ''
  return ['jpg', 'jpeg', 'png', 'gif', 'webp', 'bmp'].includes(ext)
})

const isVideo = computed(() => {
  const ext = fileName.value.split('.').pop()?.toLowerCase() || ''
  return ['mp4', 'mkv', 'avi', 'mov', 'wmv', 'flv'].includes(ext)
})

const isAudio = computed(() => {
  const ext = fileName.value.split('.').pop()?.toLowerCase() || ''
  return ['mp3', 'flac', 'wav', 'aac', 'ogg'].includes(ext)
})

function previewFullImage() {
  uni.previewImage({
    urls: [proxyUrl.value],
    current: proxyUrl.value,
  })
}

async function downloadFile() {
  uni.showLoading({ title: '准备下载...' })
  try {
    // 始终通过自己的服务器代理下载，不暴露网盘直链给微信
    const url = buildProxyUrl(folderId.value, filePath.value, true)
    uni.downloadFile({
      url,
      success: (res) => {
        if (res.statusCode === 200) {
          uni.saveFile({
            tempFilePath: res.tempFilePath,
            success: () => uni.showToast({ title: '保存成功', icon: 'success' }),
            fail: () => uni.showToast({ title: '保存失败', icon: 'none' }),
          })
        }
      },
      fail: () => uni.showToast({ title: '下载失败', icon: 'none' }),
    })
  } finally {
    uni.hideLoading()
  }
}

function copyLink() {
  uni.setClipboardData({
    data: proxyUrl.value,
    success: () => uni.showToast({ title: '链接已复制', icon: 'success' }),
  })
}

function formatSize(bytes: number): string {
  if (!bytes) return ''
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return (bytes / Math.pow(1024, i)).toFixed(1) + ' ' + units[i]
}

onLoad((query) => {
  folderId.value = Number(query?.folder_id || 0)
  filePath.value = decodeURIComponent(query?.path || '')
  fileName.value = decodeURIComponent(query?.name || '')
  fileSize.value = Number(query?.size || 0)
  uni.setNavigationBarTitle({ title: fileName.value })
})
</script>

<style scoped>
.preview-header {
  margin-bottom: 32rpx;
}

.file-name {
  display: block;
  font-size: 32rpx;
  font-weight: 600;
  color: #f0f0f0;
  word-break: break-all;
}

.file-size {
  display: block;
  font-size: 24rpx;
  color: #aaaaaa;
  margin-top: 8rpx;
}

.preview-image {
  border-radius: 16rpx;
  overflow: hidden;
  margin-bottom: 32rpx;
}

.preview-video {
  border-radius: 16rpx;
  overflow: hidden;
  margin-bottom: 32rpx;
}

.preview-audio {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 60rpx 32rpx;
  background: rgba(30, 30, 30, 0.85);
  border-radius: 24rpx;
  margin-bottom: 32rpx;
}

.audio-icon {
  font-size: 80rpx;
  margin-bottom: 24rpx;
}

.audio-name {
  font-size: 28rpx;
  color: #f0f0f0;
  text-align: center;
}

.preview-other {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 80rpx 32rpx;
  background: rgba(30, 30, 30, 0.85);
  border-radius: 24rpx;
  margin-bottom: 32rpx;
}

.other-icon {
  font-size: 100rpx;
  margin-bottom: 24rpx;
}

.other-name {
  font-size: 28rpx;
  color: #f0f0f0;
  text-align: center;
  margin-bottom: 16rpx;
}

.other-hint {
  font-size: 24rpx;
  color: #666666;
  margin-bottom: 40rpx;
}

.download-btn {
  width: 400rpx;
}

.action-bar {
  display: flex;
  gap: 24rpx;
  margin-top: 32rpx;
  padding-bottom: 60rpx;
}

.action-btn {
  flex: 1;
  height: 80rpx;
  line-height: 80rpx;
  font-size: 28rpx;
}
</style>
