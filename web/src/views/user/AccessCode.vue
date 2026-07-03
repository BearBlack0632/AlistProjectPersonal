<template>
  <div class="access-code-page">
    <el-card class="access-card">
      <h2>{{ $t('access.title') }}</h2>
      <p class="subtitle">{{ $t('access.subtitle') }}</p>
      <el-form @submit.prevent="handleUnlock">
        <el-form-item>
          <el-input v-model="code" :placeholder="$t('access.placeholder')" size="large" clearable />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" size="large" :loading="loading" @click="handleUnlock" style="width: 100%">{{ $t('access.unlock') }}</el-button>
        </el-form-item>
      </el-form>
      <div v-if="unlockedFolder" class="unlocked-info">
        <el-result icon="success" :title="$t('access.folderUnlocked')" :sub-title="unlockedFolder.name">
          <template #extra>
            <el-button type="primary" @click="goToFolder">{{ $t('access.browseFiles') }}</el-button>
          </template>
        </el-result>
      </div>
    </el-card>

    <!-- My Access Codes section -->
    <el-card v-if="isLoggedIn" class="access-card my-codes-card">
      <h3>{{ $t('access.myCodes') }}</h3>
      <p class="subtitle">{{ $t('access.myCodesDesc') }}</p>
      <div v-if="myCodesLoading" class="codes-loading">{{ $t('common.loading') }}</div>
      <div v-else-if="myCodes.length === 0" class="codes-empty">{{ $t('access.noCodes') }}</div>
      <el-table v-else :data="myCodes" stripe style="width: 100%">
        <el-table-column prop="access_code_id" label="ID" width="80" />
        <el-table-column prop="folder_name" :label="$t('access.folder')" />
        <el-table-column prop="created_at" :label="$t('access.linkedAt')" width="180">
          <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
        </el-table-column>
        <el-table-column :label="$t('files.actions')" width="120">
          <template #default="{ row }">
            <el-button size="small" type="primary" link @click="goToFolderById(row.folder_id)">{{ $t('access.browseFiles') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { accessApi, userApi } from '@/api/files'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const { t } = useI18n()
const authStore = useAuthStore()
const code = ref('')
const loading = ref(false)
const unlockedFolder = ref<any>(null)

const isLoggedIn = computed(() => !!authStore.token)
const myCodes = ref<any[]>([])
const myCodesLoading = ref(false)

onMounted(async () => {
  if (isLoggedIn.value) {
    await loadMyCodes()
  }
})

async function loadMyCodes() {
  myCodesLoading.value = true
  try {
    const res = await userApi.getMyAccessCodes()
    if (res.code === 0) {
      myCodes.value = res.data || []
    }
  } catch {
    // silently ignore
  } finally {
    myCodesLoading.value = false
  }
}

function formatDate(dateStr: string) {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return d.toLocaleString()
}

async function handleUnlock() {
  if (!code.value) { ElMessage.warning(t('access.enterCode')); return }
  loading.value = true
  try {
    const res = await accessApi.unlock(code.value)
    if (res.code === 0) {
      unlockedFolder.value = res.data.folder
      ElMessage.success(t('access.unlockSuccess'))
      // Refresh my codes list
      if (isLoggedIn.value) await loadMyCodes()
    }
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || t('access.invalidCode'))
  } finally { loading.value = false }
}

function goToFolder() {
  if (unlockedFolder.value) router.push({ path: '/files', query: { folder_id: unlockedFolder.value.id } })
}

function goToFolderById(folderId: number) {
  router.push({ path: '/files', query: { folder_id: folderId } })
}
</script>

<style scoped>
.access-code-page { display: flex; flex-direction: column; align-items: center; padding: 40px 20px; gap: 24px; }
.access-card { width: 500px; }
.access-card h2 { margin: 0 0 8px; }
.access-card h3 { margin: 0 0 8px; }
.subtitle { color: var(--text-color-secondary, #b0b0b0); margin-bottom: 24px; }
.unlocked-info { margin-top: 24px; border-top: 1px solid var(--border-color-light, rgba(255, 255, 255, 0.08)); padding-top: 24px; }
.my-codes-card { width: 700px; }
.codes-loading, .codes-empty { text-align: center; padding: 20px 0; color: var(--text-color-secondary, #b0b0b0); }
</style>
