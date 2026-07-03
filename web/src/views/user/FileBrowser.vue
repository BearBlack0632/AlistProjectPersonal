<template>
  <div class="file-browser">
    <el-card>
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <el-button-group>
              <el-button :type="viewMode === 'list' ? 'primary' : ''" @click="viewMode = 'list'" size="small">
                <el-icon><List /></el-icon>
              </el-button>
              <el-button :type="viewMode === 'grid' ? 'primary' : ''" @click="viewMode = 'grid'" size="small">
                <el-icon><Grid /></el-icon>
              </el-button>
            </el-button-group>
            <el-breadcrumb separator="/">
              <el-breadcrumb-item @click="navigateTo('/')">{{ $t('files.root') }}</el-breadcrumb-item>
              <el-breadcrumb-item v-for="(part, idx) in pathParts" :key="idx" @click="navigateTo(pathUpTo(idx))">
                {{ part }}
              </el-breadcrumb-item>
            </el-breadcrumb>
          </div>
          <div class="header-right">
            <el-input v-model="search" :placeholder="$t('files.searchFiles')" clearable style="width: 200px" size="small" />
          </div>
        </div>
      </template>

      <div v-loading="loading">
        <template v-if="viewMode === 'list'">
          <el-table :data="filteredFiles" @row-click="handleRowClick" style="width: 100%" stripe>
            <el-table-column :label="$t('files.name')" min-width="300">
              <template #default="{ row }">
                <div class="file-name">
                  <el-icon :size="18" :color="row.is_dir ? 'var(--color-primary, #e63946)' : 'var(--text-color-secondary, #b0b0b0)'">
                    <Folder v-if="row.is_dir" />
                    <Document v-else />
                  </el-icon>
                  <span>{{ row.name }}</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column :label="$t('files.size')" width="120">
              <template #default="{ row }">
                {{ row.is_dir ? '-' : formatFileSize(row.size) }}
              </template>
            </el-table-column>
            <el-table-column :label="$t('files.modified')" width="180">
              <template #default="{ row }">
                {{ formatDate(row.modified) }}
              </template>
            </el-table-column>
            <el-table-column :label="$t('files.actions')" width="120">
              <template #default="{ row }">
                <el-button v-if="!row.is_dir" type="primary" link size="small" @click.stop="downloadFile(row as AlistFile)">{{ $t('files.download') }}</el-button>
              </template>
            </el-table-column>
          </el-table>
        </template>

        <template v-else>
          <div class="grid-view">
            <div v-for="file in filteredFiles" :key="file.name" class="grid-item" @click="handleFileClick(file)">
              <el-icon :size="48" :color="file.is_dir ? 'var(--color-primary, #e63946)' : 'var(--text-color-secondary, #b0b0b0)'">
                <Folder v-if="file.is_dir" />
                <Document v-else />
              </el-icon>
              <span class="grid-file-name">{{ file.name }}</span>
            </div>
          </div>
        </template>

        <el-empty v-if="!loading && filteredFiles.length === 0" :description="$t('files.noFiles')" />
      </div>

      <div class="pagination" v-if="total > pageSize">
        <el-pagination
          v-model:current-page="currentPage"
          :page-size="pageSize"
          :total="total"
          layout="prev, pager, next"
          @current-change="loadFiles"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { filesApi } from '@/api/files'
import { formatFileSize, formatDate } from '@/utils/format'
import { List, Grid, Folder, Document } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import type { AlistFile } from '@/types'

const route = useRoute()
const router = useRouter()

const { t } = useI18n()
const files = ref<AlistFile[]>([])
const loading = ref(false)
const currentPath = ref('/')
const viewMode = ref<'list' | 'grid'>('list')
const search = ref('')
const currentPage = ref(1)
const pageSize = 50
const total = ref(0)
const folderId = ref(0)

const pathParts = computed(() => {
  const parts = currentPath.value.split('/').filter(Boolean)
  return parts
})

const filteredFiles = computed(() => {
  if (!search.value) return files.value
  const q = search.value.toLowerCase()
  return files.value.filter(f => f.name.toLowerCase().includes(q))
})

function pathUpTo(index: number): string {
  const parts = currentPath.value.split('/').filter(Boolean)
  return '/' + parts.slice(0, index + 1).join('/')
}

function navigateTo(path: string) {
  currentPath.value = path
  currentPage.value = 1
  loadFiles()
}

function handleRowClick(row: AlistFile) {
  handleFileClick(row)
}

function handleFileClick(file: AlistFile) {
  if (file.is_dir) {
    currentPath.value = currentPath.value === '/' ? `/${file.name}` : `${currentPath.value}/${file.name}`
    currentPage.value = 1
    loadFiles()
  } else {
    router.push({ path: '/files/preview', query: { folder_id: folderId.value, path: currentPath.value + '/' + file.name } })
  }
}

async function loadFiles() {
  if (!folderId.value) {
    files.value = []
    return
  }

  loading.value = true
  try {
    const res = await filesApi.listFiles(folderId.value, currentPath.value, currentPage.value, pageSize)
    if (res.code === 0) {
      files.value = res.data.content || []
      total.value = res.data.total || 0
    }
  } catch (e: any) {
    ElMessage.error(t('files.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function downloadFile(file: AlistFile) {
  try {
    // Use proxy URL with download=1 to stream file through Gateway
    const url = filesApi.getProxyUrl(folderId.value, currentPath.value + '/' + file.name, true)
    window.open(url, '_blank')
  } catch {
    ElMessage.error(t('files.downloadFailed'))
  }
}

onMounted(() => {
  const fid = route.query.folder_id
  if (fid) {
    folderId.value = Number(fid)
    loadFiles()
  }
})

watch(() => route.query.folder_id, (newVal, oldVal) => {
  if (newVal) {
    folderId.value = Number(newVal)
    currentPath.value = '/'
    loadFiles()
  }
})

// Watch for navigation back from preview — restore folder context from route query
watch(() => route.fullPath, () => {
  if (route.name === 'FileBrowser') {
    const fid = route.query.folder_id
    if (fid && Number(fid) !== folderId.value) {
      folderId.value = Number(fid)
      currentPath.value = '/'
      loadFiles()
    }
  }
})
</script>

<style scoped>
.file-browser {
  padding: 0;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.file-name {
  display: flex;
  align-items: center;
  gap: 8px;
}

.grid-view {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  gap: 16px;
}

.grid-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 16px;
  border-radius: 8px;
  cursor: pointer;
  transition: background 0.2s;
}

.grid-item:hover {
  background: rgba(230, 57, 70, 0.08);
}

.grid-file-name {
  margin-top: 8px;
  font-size: 12px;
  text-align: center;
  word-break: break-all;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.pagination {
  margin-top: 16px;
  display: flex;
  justify-content: center;
}
</style>
