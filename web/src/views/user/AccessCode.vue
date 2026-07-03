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
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { accessApi } from '@/api/files'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'

const router = useRouter()
const { t } = useI18n()
const code = ref('')
const loading = ref(false)
const unlockedFolder = ref<any>(null)

async function handleUnlock() {
  if (!code.value) { ElMessage.warning(t('access.enterCode')); return }
  loading.value = true
  try {
    const res = await accessApi.unlock(code.value)
    if (res.code === 0) { unlockedFolder.value = res.data.folder; ElMessage.success(t('access.unlockSuccess')) }
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || t('access.invalidCode'))
  } finally { loading.value = false }
}

function goToFolder() {
  if (unlockedFolder.value) router.push({ path: '/files', query: { folder_id: unlockedFolder.value.id } })
}
</script>

<style scoped>
.access-code-page { display: flex; justify-content: center; padding: 40px 20px; }
.access-card { width: 500px; }
.access-card h2 { margin: 0 0 8px; }
.subtitle { color: var(--text-color-secondary, #b0b0b0); margin-bottom: 24px; }
.unlocked-info { margin-top: 24px; border-top: 1px solid var(--border-color-light, rgba(255, 255, 255, 0.08)); padding-top: 24px; }
</style>
