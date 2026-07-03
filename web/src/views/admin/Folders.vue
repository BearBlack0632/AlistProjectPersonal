<template>
  <div class="folders-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <h3 style="margin:0">{{ $t('admin.folders.title') }}</h3>
          <el-button type="primary" @click="showCreateDialog">{{ $t('admin.folders.createFolder') }}</el-button>
        </div>
      </template>

      <div class="toolbar">
        <el-input v-model="search" :placeholder="$t('common.search')" clearable style="width:250px" @input="loadFolders" />
      </div>

      <el-table :data="folders" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="name" :label="$t('admin.folders.name')" width="200" />
        <el-table-column prop="alist_path" :label="$t('admin.folders.alistPath')" min-width="250" />
        <el-table-column prop="is_public" :label="$t('admin.folders.isPublic')" width="80">
          <template #default="{ row }">
            <el-tag :type="row.is_public ? 'success' : 'info'" size="small">{{ row.is_public ? $t('common.yes') : $t('common.no') }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" :label="$t('admin.folders.status')" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'warning'" size="small">{{ row.status }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="$t('admin.folders.actions')" width="250">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="showEditDialog(row as Folder)">{{ $t('common.edit') }}</el-button>
            <el-button type="warning" link size="small" @click="showVisibilityDialog(row as Folder)">{{ $t('admin.folders.visibility') }}</el-button>
            <el-popconfirm :title="$t('popconfirm.deleteFolder')" @confirm="deleteFolder(row.id)">
              <template #reference>
                <el-button type="danger" link size="small">{{ $t('common.delete') }}</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination" v-if="total > pageSize">
        <el-pagination v-model:current-page="page" :page-size="pageSize" :total="total" layout="prev, pager, next" @current-change="loadFolders" />
      </div>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="isEdit ? $t('admin.folders.editFolder') : $t('admin.folders.createFolder')" width="600px">
      <el-form :model="form" label-width="120px">
        <el-form-item :label="$t('admin.folders.name')">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item :label="$t('admin.folders.alistPath')">
          <el-input v-model="form.alist_path" />
        </el-form-item>
        <el-form-item :label="$t('admin.folders.description')">
          <el-input v-model="form.description" type="textarea" />
        </el-form-item>
        <el-form-item :label="$t('admin.folders.isPublic')">
          <el-switch v-model="form.is_public" />
        </el-form-item>
        <el-form-item :label="$t('admin.folders.sortOrder')">
          <el-input-number v-model="form.sort_order" :min="0" />
        </el-form-item>

        <!-- Access code section (create only) -->
        <template v-if="!isEdit">
          <el-divider content-position="left">{{ $t('admin.folders.accessCodeSection') }}</el-divider>
          <el-form-item :label="$t('admin.folders.autoGenCode')">
            <el-switch v-model="form.auto_gen_code" />
            <span style="margin-left:8px;color:var(--text-color-secondary, #b0b0b0);font-size:12px">{{ $t('admin.folders.autoGenCodeHint') }}</span>
          </el-form-item>
          <template v-if="form.auto_gen_code">
            <el-form-item :label="$t('admin.codes.maxUses')">
              <el-input-number v-model="form.code_max_uses" :min="0" />
              <span style="margin-left:8px;color:var(--text-color-secondary, #b0b0b0)">{{ $t('admin.codes.zeroUnlimited') }}</span>
            </el-form-item>
            <el-form-item :label="$t('admin.codes.expiresAt')">
              <el-date-picker v-model="form.code_expires_at" type="datetime" />
            </el-form-item>
          </template>
        </template>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="submitForm" :loading="submitting">{{ isEdit ? $t('common.update') : $t('common.create') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="visibilityDialogVisible" :title="$t('admin.folders.visibilityTitle')" width="400px">
      <el-form label-width="100px">
        <el-form-item :label="$t('admin.folders.folder')">
          <el-input :value="currentFolder?.name" disabled />
        </el-form-item>
        <el-form-item :label="$t('admin.folders.visibility')">
          <el-select v-model="visibilityMode">
            <el-option :label="$t('admin.folders.allPublic')" value="all" />
            <el-option :label="$t('admin.folders.authenticated')" value="authenticated" />
            <el-option :label="$t('admin.folders.codeOnly')" value="code_only" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="visibilityDialogVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="saveVisibility" :loading="savingVisibility">{{ $t('common.save') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { adminApi } from '@/api/admin'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import type { Folder } from '@/types'

const { t } = useI18n()
const folders = ref<Folder[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = 20
const total = ref(0)
const search = ref('')
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(0)
const submitting = ref(false)
const visibilityDialogVisible = ref(false)
const currentFolder = ref<Folder | null>(null)
const visibilityMode = ref('code_only')
const savingVisibility = ref(false)

const form = reactive({ name: '', alist_path: '', description: '', is_public: false, sort_order: 0, auto_gen_code: false, code_max_uses: 0, code_expires_at: null as string | null })
const generatedCode = ref('')

async function loadFolders() {
  loading.value = true
  try {
    const res = await adminApi.getFolders({ page: page.value, page_size: pageSize, search: search.value })
    if (res.code === 0) {
      folders.value = res.data.folders || []
      total.value = res.data.total || 0
    }
  } finally {
    loading.value = false
  }
}

function showCreateDialog() {
  isEdit.value = false
  generatedCode.value = ''
  form.name = ''
  form.alist_path = ''
  form.description = ''
  form.is_public = false
  form.sort_order = 0
  form.auto_gen_code = false
  form.code_max_uses = 0
  form.code_expires_at = null
  dialogVisible.value = true
}

function showEditDialog(folder: Folder) {
  isEdit.value = true
  editId.value = folder.id
  form.name = folder.name
  form.alist_path = folder.alist_path
  form.description = folder.description
  form.is_public = folder.is_public
  form.sort_order = folder.sort_order
  dialogVisible.value = true
}

async function submitForm() {
  submitting.value = true
  try {
    if (isEdit.value) {
      await adminApi.updateFolder(editId.value, { name: form.name, alist_path: form.alist_path, description: form.description, is_public: form.is_public, sort_order: form.sort_order })
      ElMessage.success(t('admin.folders.folderUpdated'))
    } else {
      const payload: any = { name: form.name, alist_path: form.alist_path, description: form.description, is_public: form.is_public, sort_order: form.sort_order, auto_gen_code: form.auto_gen_code }
      if (form.auto_gen_code) {
        payload.code_max_uses = form.code_max_uses
        if (form.code_expires_at) payload.code_expires_at = form.code_expires_at
      }
      const res = await adminApi.createFolder(payload)
      if (res.code === 0 && res.data?.access_code) {
        generatedCode.value = res.data.access_code.code
        ElMessage.success(t('admin.folders.folderCreatedWithCode', { code: generatedCode.value }))
      } else {
        ElMessage.success(t('admin.folders.folderCreated'))
      }
    }
    dialogVisible.value = false
    loadFolders()
  } catch {
    ElMessage.error(t('common.operationFailed'))
  } finally {
    submitting.value = false
  }
}

async function deleteFolder(id: number) {
  try {
    await adminApi.deleteFolder(id)
    ElMessage.success(t('admin.folders.folderDeleted'))
    loadFolders()
  } catch {
    ElMessage.error(t('admin.folders.deleteFailed'))
  }
}

async function showVisibilityDialog(folder: Folder) {
  currentFolder.value = folder
  try {
    const res = await adminApi.getFolderVisibility(folder.id)
    visibilityMode.value = res.code === 0 ? res.data.mode : 'code_only'
  } catch {
    visibilityMode.value = 'code_only'
  }
  visibilityDialogVisible.value = true
}

async function saveVisibility() {
  if (!currentFolder.value) return
  savingVisibility.value = true
  try {
    await adminApi.setFolderVisibility(currentFolder.value.id, visibilityMode.value)
    ElMessage.success(t('admin.folders.visibilityUpdated'))
    visibilityDialogVisible.value = false
  } catch {
    ElMessage.error(t('admin.folders.visibilityFailed'))
  } finally {
    savingVisibility.value = false
  }
}

onMounted(loadFolders)
</script>

<style scoped>
.card-header { display: flex; align-items: center; justify-content: space-between; }
.toolbar { display: flex; gap: 12px; margin-bottom: 16px; }
.pagination { margin-top: 16px; display: flex; justify-content: center; }
</style>
