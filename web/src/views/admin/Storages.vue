<template>
  <div class="storages-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <h3 style="margin:0">{{ $t('admin.storages.title') }}</h3>
          <div class="card-header-actions">
            <el-button type="success" @click="baiduAuth" :loading="baiduLoading">
              <el-icon style="margin-right:4px"><Connection /></el-icon>
              {{ $t('admin.storages.baiduAuth') }}
            </el-button>
            <el-button type="primary" @click="showCreateDialog">{{ $t('admin.storages.addStorage') }}</el-button>
          </div>
        </div>
      </template>

      <el-alert type="info" :closable="false" style="margin-bottom:16px">
        {{ $t('admin.storages.alert') }}
      </el-alert>

      <el-alert v-if="baiduStatus" :type="baiduStatusType" :closable="true" style="margin-bottom:16px" @close="baiduStatus=''">
        {{ baiduStatus }}
      </el-alert>

      <el-table :data="storages" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="mount_path" :label="$t('admin.storages.mountPath')" width="200" />
        <el-table-column prop="driver" :label="$t('admin.storages.driver')" width="150" />
        <el-table-column prop="status" :label="$t('admin.storages.status')" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'work' ? 'success' : 'warning'" size="small">{{ row.status }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="remark" :label="$t('admin.storages.remark')" min-width="200" show-overflow-tooltip />
        <el-table-column :label="$t('admin.storages.actions')" width="200">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="showEditDialog(row)">{{ $t('common.edit') }}</el-button>
            <el-popconfirm :title="$t('popconfirm.deleteStorage')" @confirm="deleteStorage(row.id)">
              <template #reference>
                <el-button type="danger" link size="small">{{ $t('common.delete') }}</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="isEdit ? $t('admin.storages.editStorage') : $t('admin.storages.addStorage')" width="600px">
      <el-form :model="form" label-width="120px">
        <el-form-item :label="$t('admin.storages.mountPath')">
          <el-input v-model="form.mount_path" placeholder="/path" />
        </el-form-item>
        <el-form-item :label="$t('admin.storages.driver')">
          <el-input v-model="form.driver" :placeholder="$t('admin.storages.driverPlaceholder')" />
        </el-form-item>
        <el-form-item :label="$t('admin.storages.refreshToken')">
          <el-input v-model="form.refresh_token" type="textarea" />
        </el-form-item>
        <el-form-item :label="$t('admin.storages.rootFolderId')">
          <el-input v-model="form.root_folder_id" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="submitForm" :loading="submitting">{{ isEdit ? $t('common.update') : $t('common.create') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, onBeforeUnmount } from 'vue'
import { adminApi } from '@/api/admin'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { Connection } from '@element-plus/icons-vue'

const { t } = useI18n()
const storages = ref<any[]>([])
const loading = ref(false)
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(0)
const submitting = ref(false)
const baiduLoading = ref(false)
const baiduStatus = ref('')
const baiduStatusType = ref<'success'|'error'|'info'>('info')
let oauthListener: ((e: MessageEvent) => void) | null = null

const form = reactive({ mount_path: '', driver: '', refresh_token: '', root_folder_id: '' })

async function loadStorages() {
  loading.value = true
  try {
    const res = await adminApi.getStorages()
    if (res.data) {
      storages.value = Array.isArray(res.data) ? res.data : (res.data.data || [])
    }
  } catch {
    ElMessage.error(t('admin.storages.loadFailed'))
  } finally {
    loading.value = false
  }
}

function showCreateDialog() {
  isEdit.value = false
  form.mount_path = ''
  form.driver = ''
  form.refresh_token = ''
  form.root_folder_id = ''
  dialogVisible.value = true
}

function showEditDialog(storage: any) {
  isEdit.value = true
  editId.value = storage.id
  form.mount_path = storage.mount_path || ''
  form.driver = storage.driver || ''
  form.refresh_token = storage.refresh_token || ''
  form.root_folder_id = storage.root_folder_id || ''
  dialogVisible.value = true
}

async function submitForm() {
  submitting.value = true
  try {
    if (isEdit.value) {
      await adminApi.updateStorage(editId.value, { ...form })
      ElMessage.success(t('admin.storages.storageUpdated'))
    } else {
      await adminApi.createStorage({ ...form })
      ElMessage.success(t('admin.storages.storageCreated'))
    }
    dialogVisible.value = false
    loadStorages()
  } catch {
    ElMessage.error(t('common.operationFailed'))
  } finally {
    submitting.value = false
  }
}

async function deleteStorage(id: number) {
  try {
    await adminApi.deleteStorage(id)
    ElMessage.success(t('admin.storages.storageDeleted'))
    loadStorages()
  } catch {
    ElMessage.error(t('admin.storages.deleteFailed'))
  }
}

async function baiduAuth() {
  baiduLoading.value = true
  baiduStatus.value = ''
  try {
    const res = await adminApi.getBaiduAuthUrl()
    const authUrl = res?.data?.url || res?.url
    if (!authUrl) {
      ElMessage.error(t('admin.storages.baiduAuthFailed'))
      return
    }
    // Open popup for OAuth
    const popup = window.open(authUrl, 'baidu_oauth', 'width=600,height=700,scrollbars=yes')
    if (!popup) {
      ElMessage.error(t('admin.storages.baiduPopupBlocked'))
      return
    }
    // Listen for postMessage from popup
    oauthListener = async (event: MessageEvent) => {
      if (event.data?.type === 'baidu_oauth_callback' && event.data?.code) {
        window.removeEventListener('message', oauthListener!)
        oauthListener = null
        try {
          const result = await adminApi.exchangeBaiduCode(event.data.code)
          baiduStatus.value = result?.data?.message || t('admin.storages.baiduAuthSuccess')
          baiduStatusType.value = 'success'
          ElMessage.success(baiduStatus.value)
          loadStorages()
        } catch (err: any) {
          baiduStatus.value = t('admin.storages.baiduAuthFailed') + ': ' + (err?.message || '')
          baiduStatusType.value = 'error'
          ElMessage.error(baiduStatus.value)
        }
      }
    }
    window.addEventListener('message', oauthListener)
  } catch (err: any) {
    ElMessage.error(t('admin.storages.baiduAuthFailed'))
  } finally {
    baiduLoading.value = false
  }
}

onBeforeUnmount(() => {
  if (oauthListener) {
    window.removeEventListener('message', oauthListener)
  }
})

onMounted(loadStorages)
</script>

<style scoped>
.card-header { display: flex; align-items: center; justify-content: space-between; }
.card-header-actions { display: flex; gap: 8px; }
</style>
