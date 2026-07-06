<template>
  <div class="file-preview">
    <el-card>
      <template #header>
        <div class="card-header">
          <el-button @click="goBack">{{ $t('common.back') }}</el-button>
          <span class="file-name">{{ fileName }}</span>
          <el-button type="primary" @click="download">{{ $t('files.download') }}</el-button>
        </div>
      </template>

      <div v-loading="loading" class="preview-content">
        <template v-if="previewUrl">
          <img v-if="isImage" :src="previewUrl" class="preview-image"
               @load="onMediaLoad" @error="onMediaError" />
          <video v-else-if="isVideo" :src="previewUrl" controls preload="metadata" class="preview-video"
                 @loadedmetadata="onMediaLoad" @error="onMediaError" />
          <audio v-else-if="isAudio" :src="previewUrl" controls preload="metadata" class="preview-audio"
                 @loadedmetadata="onMediaLoad" @error="onMediaError" />
          <iframe v-else-if="isPdf" :src="previewUrl" class="preview-pdf" @load="onMediaLoad" />
          <div v-else class="no-preview">
            <el-icon :size="64" color="var(--text-color-secondary, #cccccc)"><Document /></el-icon>
            <p>{{ $t('files.previewNotAvailable') }}</p>
            <el-button type="primary" @click="download">{{ $t('files.downloadFile') }}</el-button>
          </div>
        </template>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { filesApi } from '@/api/files'
import { getFileExtension, isImageFile, isVideoFile, isAudioFile } from '@/utils/format'
import { Document } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const loading = ref(false)
const previewUrl = ref('')
const mediaLoaded = ref(false)
const mediaError = ref(false)

function onMediaLoad() {
  mediaLoaded.value = true
  loading.value = false
}

function onMediaError() {
  mediaError.value = true
  loading.value = false
  ElMessage.error(t('files.loadPreviewFailed'))
}

const fileName = computed(() => {
  const path = route.query.path as string
  return path ? path.split('/').pop() || '' : ''
})

const fileExt = computed(() => getFileExtension(fileName.value))
const isImage = computed(() => isImageFile(fileName.value))
const isVideo = computed(() => isVideoFile(fileName.value))
const isAudio = computed(() => isAudioFile(fileName.value))
const isPdf = computed(() => fileExt.value === 'pdf')

async function loadPreview() {
  const folderId = Number(route.query.folder_id)
  const path = route.query.path as string

  if (!folderId || !path) return

  loading.value = true
  try {
    // Use proxy URL that streams through the Gateway (works for video/image/audio)
    previewUrl.value = filesApi.getProxyUrl(folderId, path)
  } catch {
    ElMessage.error(t('files.loadPreviewFailed'))
  } finally {
    loading.value = false
  }
}

async function download() {
  const folderId = Number(route.query.folder_id)
  const path = route.query.path as string

  if (!folderId || !path) return

  try {
    // Use proxy URL with download=1 to trigger file download through Gateway
    const url = filesApi.getProxyUrl(folderId, path, true)
    window.open(url, '_blank')
  } catch {
    ElMessage.error(t('files.downloadFailed'))
  }
}

function goBack() {
  const folderId = route.query.folder_id
  const path = route.query.path as string
  if (folderId && path) {
    // Navigate back to the parent directory of the current file
    const segments = path.split('/').filter(Boolean)
    segments.pop() // remove the file name
    const parentPath = '/' + segments.join('/')
    router.push({ path: '/files', query: { folder_id: folderId, path: parentPath } })
  } else if (folderId) {
    router.push({ path: '/files', query: { folder_id: folderId } })
  } else {
    router.back()
  }
}

onMounted(loadPreview)
</script>

<style scoped>
.file-preview {
  padding: 0;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 16px;
}

.file-name {
  flex: 1;
  font-weight: 500;
}

.preview-content {
  min-height: 400px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.preview-image {
  max-width: 100%;
  max-height: 80vh;
  object-fit: contain;
}

.preview-video {
  max-width: 100%;
  max-height: 80vh;
}

.preview-audio {
  width: 100%;
  max-width: 500px;
}

.preview-pdf {
  width: 100%;
  height: 80vh;
  border: none;
}

.no-preview {
  text-align: center;
  color: var(--text-color-secondary, #cccccc);
}

.no-preview p {
  margin: 16px 0;
}
</style>
