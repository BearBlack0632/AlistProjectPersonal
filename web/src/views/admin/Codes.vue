<template>
  <div class="codes-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <h3 style="margin:0">{{ $t('admin.codes.title') }}</h3>
          <el-button type="primary" @click="showCreateDialog">{{ $t('admin.codes.generateCode') }}</el-button>
        </div>
      </template>

      <el-table :data="codes" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="code" :label="$t('admin.codes.code')" width="120">
          <template #default="{ row }">
            <el-tag type="warning" size="small">{{ row.code }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="$t('admin.codes.folder')" width="150">
          <template #default="{ row }">{{ row.folder?.name || '-' }}</template>
        </el-table-column>
        <el-table-column :label="$t('admin.codes.usage')" width="120">
          <template #default="{ row }">
            <span>{{ row.used_count }} / {{ row.max_uses || '∞' }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="is_active" :label="$t('admin.codes.active')" width="80">
          <template #default="{ row }">
            <el-tag :type="row.is_active ? 'success' : 'info'" size="small">{{ row.is_active ? $t('common.yes') : $t('common.no') }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="$t('admin.codes.expires')" width="180">
          <template #default="{ row }">{{ row.expires_at ? formatDate(row.expires_at) : $t('common.never') }}</template>
        </el-table-column>
        <el-table-column :label="$t('admin.codes.actions')" width="200">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="showEditDialog(row as AccessCode)">{{ $t('common.edit') }}</el-button>
            <el-popconfirm :title="$t('popconfirm.deleteCode')" @confirm="deleteCode(row.id)">
              <template #reference>
                <el-button type="danger" link size="small">{{ $t('common.delete') }}</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination" v-if="total > pageSize">
        <el-pagination v-model:current-page="page" :page-size="pageSize" :total="total" layout="prev, pager, next" @current-change="loadCodes" />
      </div>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="isEdit ? $t('admin.codes.editCode') : $t('admin.codes.generateCode')" width="500px">
      <el-form :model="form" label-width="120px">
        <el-form-item :label="$t('admin.codes.folder')">
          <el-select v-model="form.folder_id" filterable>
            <el-option v-for="f in folders" :key="f.id" :label="f.name" :value="f.id" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('admin.codes.maxUses')">
          <el-input-number v-model="form.max_uses" :min="0" />
          <span style="margin-left:8px;color:var(--text-color-secondary, #b0b0b0)">{{ $t('admin.codes.zeroUnlimited') }}</span>
        </el-form-item>
        <el-form-item :label="$t('admin.codes.expiresAt')">
          <el-date-picker v-model="form.expires_at" type="datetime" />
        </el-form-item>
        <el-form-item :label="$t('admin.codes.active')" v-if="isEdit">
          <el-switch v-model="form.is_active" />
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
import { ref, reactive, onMounted } from 'vue'
import { adminApi } from '@/api/admin'
import { formatDate } from '@/utils/format'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import type { AccessCode, Folder } from '@/types'

const { t } = useI18n()
const codes = ref<AccessCode[]>([])
const folders = ref<Folder[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = 20
const total = ref(0)
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(0)
const submitting = ref(false)

const form = reactive({ folder_id: 0, max_uses: 0, expires_at: null as string | null, is_active: true })

async function loadCodes() {
  loading.value = true
  try {
    const res = await adminApi.getCodes({ page: page.value, page_size: pageSize })
    if (res.code === 0) {
      codes.value = res.data.codes || []
      total.value = res.data.total || 0
    }
  } finally {
    loading.value = false
  }
}

async function loadFolders() {
  try {
    const res = await adminApi.getFolders({ page: 1, page_size: 100 })
    if (res.code === 0) {
      folders.value = res.data.folders || []
    }
  } catch {}
}

function showCreateDialog() {
  isEdit.value = false
  form.folder_id = 0
  form.max_uses = 0
  form.expires_at = null
  form.is_active = true
  dialogVisible.value = true
}

function showEditDialog(code: AccessCode) {
  isEdit.value = true
  editId.value = code.id
  form.folder_id = code.folder_id
  form.max_uses = code.max_uses
  form.expires_at = code.expires_at
  form.is_active = code.is_active
  dialogVisible.value = true
}

async function submitForm() {
  submitting.value = true
  try {
    if (isEdit.value) {
      await adminApi.updateCode(editId.value, { max_uses: form.max_uses, expires_at: form.expires_at || undefined, is_active: form.is_active })
      ElMessage.success(t('admin.codes.codeUpdated'))
    } else {
      if (!form.folder_id) {
        ElMessage.warning(t('admin.codes.selectFolder'))
        return
      }
      await adminApi.createCode({ folder_id: form.folder_id, max_uses: form.max_uses, expires_at: form.expires_at || undefined })
      ElMessage.success(t('admin.codes.codeGenerated'))
    }
    dialogVisible.value = false
    loadCodes()
  } catch {
    ElMessage.error(t('common.operationFailed'))
  } finally {
    submitting.value = false
  }
}

async function deleteCode(id: number) {
  try {
    await adminApi.deleteCode(id)
    ElMessage.success(t('admin.codes.codeDeleted'))
    loadCodes()
  } catch {
    ElMessage.error(t('admin.codes.deleteFailed'))
  }
}

onMounted(() => {
  loadCodes()
  loadFolders()
})
</script>

<style scoped>
.card-header { display: flex; align-items: center; justify-content: space-between; }
.pagination { margin-top: 16px; display: flex; justify-content: center; }
</style>
