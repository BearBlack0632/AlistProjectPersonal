<template>
  <view class="bk-page">
    <!-- 面包屑导航 -->
    <view class="breadcrumb">
      <text class="breadcrumb-item" @click="navigateTo('/')">根目录</text>
      <text v-for="(seg, idx) in pathSegments" :key="idx">
        <text class="breadcrumb-sep"> / </text>
        <text class="breadcrumb-item" @click="navigateTo(buildPath(idx))">{{ seg }}</text>
      </text>
    </view>

    <!-- 文件列表 -->
    <view v-if="files.length > 0" class="file-list">
      <view
        v-for="file in files"
        :key="file.name"
        class="bk-card file-item"
        @click="handleFileClick(file)"
        @longpress="showFileActions(file)"
      >
        <view class="file-icon">
          <text class="icon-text">{{ file.is_dir ? '&#128193;' : getFileIcon(file.name) }}</text>
        </view>
        <view class="file-info">
          <text class="file-name">{{ file.name }}</text>
          <text class="file-meta">
            {{ file.is_dir ? '文件夹' : formatSize(file.size) }}
            <text v-if="file.modified" class="bk-text-muted"> · {{ formatDate(file.modified) }}</text>
          </text>
        </view>
      </view>
    </view>

    <view v-else-if="loading" class="bk-loading">
      <text>加载中...</text>
    </view>

    <view v-else-if="loadError" class="bk-empty">
      <text class="bk-empty-icon">&#9888;</text>
      <text>{{ loadError }}</text>
      <button class="bk-btn-secondary retry-btn" @click="loadFiles">重试</button>
    </view>

    <view v-else class="bk-empty">
      <text class="bk-empty-icon">&#128194;</text>
      <text>此文件夹为空</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { onLoad, onPullDownRefresh } from '@dcloudio/uni-app'
import { filesApi, type AlistFile } from '@/api/files'
import { buildProxyUrl } from '@/api/request'

const folderId = ref(0)
const folderName = ref('')
const currentPath = ref('/')
const files = ref<AlistFile[]>([])
const loading = ref(false)
const loadError = ref('')

const pathSegments = computed(() => {
  const parts = currentPath.value.split('/').filter(Boolean)
  return parts
})

function buildPath(idx: number) {
  const parts = currentPath.value.split('/').filter(Boolean)
  return '/' + parts.slice(0, idx + 1).join('/') + '/'
}

function navigateTo(path: string) {
  currentPath.value = path
  loadFiles()
}

async function loadFiles() {
  loading.value = true
  loadError.value = ''
  try {
    console.log('[Browser] loadFiles: folder_id=%d, path=%s', folderId.value, currentPath.value)
    const result = await filesApi.listFiles(folderId.value, currentPath.value)
    console.log('[Browser] result:', JSON.stringify(result).substring(0, 200))
    files.value = result?.content || []
    console.log('[Browser] files count:', files.value.length)
  } catch (e: any) {
    console.error('[Browser] loadFiles failed:', e?.message || e)
    loadError.value = '加载失败: ' + (e?.message || '网络错误')
  } finally {
    loading.value = false
  }
}

function handleFileClick(file: AlistFile) {
  if (file.is_dir) {
    const newPath = currentPath.value === '/'
      ? `/${file.name}/`
      : currentPath.value + file.name + '/'
    navigateTo(newPath)
  } else {
    // Navigate to preview page
    const filePath = currentPath.value === '/'
      ? `/${file.name}`
      : currentPath.value + file.name
    uni.navigateTo({
      url: `/pages/files/preview?folder_id=${folderId.value}&path=${encodeURIComponent(filePath)}&name=${encodeURIComponent(file.name)}&size=${file.size}`,
    })
  }
}

function showFileActions(file: AlistFile) {
  if (file.is_dir) return
  const filePath = currentPath.value === '/'
    ? `/${file.name}`
    : currentPath.value + file.name

  uni.showActionSheet({
    itemList: ['预览', '下载', '复制链接'],
    success: (res) => {
      if (res.tapIndex === 0) {
        uni.navigateTo({
          url: `/pages/files/preview?folder_id=${folderId.value}&path=${encodeURIComponent(filePath)}&name=${encodeURIComponent(file.name)}&size=${file.size}`,
        })
      } else if (res.tapIndex === 1) {
        downloadFile(filePath, file.name)
      } else if (res.tapIndex === 2) {
        const url = filesApi.getProxyUrl(folderId.value, filePath)
        uni.setClipboardData({ data: url })
      }
    },
  })
}

async function downloadFile(path: string, name: string) {
  uni.showLoading({ title: '准备下载...' })
  try {
    // 始终通过自己的服务器代理下载，不暴露网盘直链给微信
    const url = buildProxyUrl(folderId.value, path, true)
    uni.downloadFile({
      url,
      success: (res) => {
        if (res.statusCode === 200) {
          uni.saveFile({
            tempFilePath: res.tempFilePath,
            success: () => {
              uni.showToast({ title: '保存成功', icon: 'success' })
            },
            fail: () => {
              uni.showToast({ title: '保存失败', icon: 'none' })
            },
          })
        }
      },
      fail: () => {
        uni.showToast({ title: '下载失败', icon: 'none' })
      },
    })
  } finally {
    uni.hideLoading()
  }
}

function getFileIcon(name: string): string {
  const ext = name.split('.').pop()?.toLowerCase() || ''
  const icons: Record<string, string> = {
    pdf: '&#128196;', doc: '&#128196;', docx: '&#128196;',
    xls: '&#128202;', xlsx: '&#128202;',
    ppt: '&#128202;', pptx: '&#128202;',
    jpg: '&#127748;', jpeg: '&#127748;', png: '&#127748;', gif: '&#127748;',
    mp4: '&#127909;', mkv: '&#127909;', avi: '&#127909;',
    mp3: '&#127925;', flac: '&#127925;', wav: '&#127925;',
    zip: '&#128230;', rar: '&#128230;', '7z': '&#128230;',
    txt: '&#128196;', md: '&#128196;',
  }
  return icons[ext] || '&#128196;'
}

function formatSize(bytes: number): string {
  if (bytes === 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return (bytes / Math.pow(1024, i)).toFixed(1) + ' ' + units[i]
}

function formatDate(dateStr: string): string {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

onLoad((query) => {
  folderId.value = Number(query?.folder_id || 0)
  folderName.value = decodeURIComponent(query?.folder_name || '')
  currentPath.value = query?.path || '/'
  if (folderName.value) {
    uni.setNavigationBarTitle({ title: folderName.value })
  }
  loadFiles()
})

onPullDownRefresh(() => {
  loadFiles().finally(() => uni.stopPullDownRefresh())
})
</script>

<style scoped>
.breadcrumb {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  padding: 16rpx 0;
  margin-bottom: 16rpx;
  font-size: 24rpx;
  color: #aaaaaa;
}

.breadcrumb-item {
  color: #e63946;
}

.breadcrumb-sep {
  color: #666666;
  margin: 0 4rpx;
}

.file-list {
  display: flex;
  flex-direction: column;
  gap: 12rpx;
}

.file-item {
  display: flex;
  align-items: center;
  padding: 24rpx 28rpx;
}

.file-icon {
  margin-right: 20rpx;
}

.icon-text {
  font-size: 40rpx;
}

.file-info {
  flex: 1;
  min-width: 0;
}

.file-name {
  display: block;
  font-size: 28rpx;
  color: #f0f0f0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-meta {
  display: block;
  font-size: 22rpx;
  color: #aaaaaa;
  margin-top: 4rpx;
}

.retry-btn {
  margin-top: 24rpx;
  padding: 12rpx 40rpx;
  font-size: 26rpx;
}
</style>
