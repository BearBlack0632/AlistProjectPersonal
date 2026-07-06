<template>
  <div class="users-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <h3 style="margin:0">{{ $t('admin.users.title') }}</h3>
          <el-button type="primary" @click="showCreateDialog">{{ $t('admin.users.createUser') }}</el-button>
        </div>
      </template>

      <div class="toolbar">
        <el-input v-model="search" :placeholder="$t('common.search')" clearable style="width:250px" @input="loadUsers" />
        <el-select v-model="roleFilter" :placeholder="$t('admin.users.role')" clearable @change="loadUsers" style="width:120px">
          <el-option :label="$t('admin.users.admin')" value="admin" />
          <el-option :label="$t('admin.users.user')" value="user" />
        </el-select>
      </div>

      <el-table :data="users" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="username" :label="$t('admin.users.username')" width="150" />
        <el-table-column prop="email" :label="$t('admin.users.email')" width="200" />
        <el-table-column prop="role" :label="$t('admin.users.role')" width="100">
          <template #default="{ row }">
            <el-tag :type="row.role === 'admin' ? 'danger' : 'info'" size="small">{{ row.role }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" :label="$t('admin.users.status')" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'warning'" size="small">{{ row.status }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="$t('admin.users.folderAccess')" width="140">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="openFolderAccess(row as User)">
              {{ folderAccessCounts[row.id] !== undefined ? folderAccessCounts[row.id] : '-' }} {{ $t('admin.users.folderAccess') }}
            </el-button>
          </template>
        </el-table-column>
        <el-table-column :label="$t('admin.users.created')" width="180">
          <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
        </el-table-column>
        <el-table-column :label="$t('admin.users.actions')" width="250">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="showEditDialog(row as User)">{{ $t('common.edit') }}</el-button>
            <el-button type="warning" link size="small" @click="showResetPasswordDialog(row as User)">{{ $t('admin.users.resetPassword') }}</el-button>
            <el-popconfirm :title="$t('popconfirm.deleteUser')" @confirm="deleteUser(row.id)">
              <template #reference>
                <el-button type="danger" link size="small">{{ $t('common.delete') }}</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination" v-if="total > pageSize">
        <el-pagination v-model:current-page="page" :page-size="pageSize" :total="total" layout="prev, pager, next" @current-change="loadUsers" />
      </div>
    </el-card>

    <!-- Edit/Create User Dialog -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? $t('admin.users.editUser') : $t('admin.users.createUser')" width="500px">
      <el-form :model="form" label-width="100px">
        <el-form-item :label="$t('admin.users.username')" v-if="!isEdit">
          <el-input v-model="form.username" />
        </el-form-item>
        <el-form-item :label="$t('admin.users.password')" :required="!isEdit">
          <template v-if="isEdit">
            <div class="password-display">
              <span v-if="!revealedPassword" class="password-mask">••••••••</span>
              <span v-else class="password-plain">{{ revealedPassword }}</span>
              <el-button v-if="!revealedPassword" type="primary" link size="small" @click="viewPassword" :loading="viewPwLoading">{{ $t('admin.users.viewPassword') }}</el-button>
              <el-button v-else type="primary" link size="small" @click="revealedPassword = ''">{{ $t('admin.users.hidePassword') }}</el-button>
              <el-button type="primary" link size="small" @click="openResetFromEdit">{{ $t('admin.users.resetPassword') }}</el-button>
            </div>
          </template>
          <template v-else>
            <el-input v-model="form.password" type="password" show-password />
          </template>
        </el-form-item>
        <el-form-item :label="$t('admin.users.email')">
          <el-input v-model="form.email" />
        </el-form-item>
        <el-form-item :label="$t('admin.users.role')">
          <el-select v-model="form.role">
            <el-option :label="$t('admin.users.user')" value="user" />
            <el-option :label="$t('admin.users.admin')" value="admin" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('admin.users.status')" v-if="isEdit">
          <el-select v-model="form.status">
            <el-option :label="$t('admin.users.active')" value="active" />
            <el-option :label="$t('admin.users.disabled')" value="disabled" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="submitForm" :loading="submitting">{{ isEdit ? $t('common.update') : $t('common.create') }}</el-button>
      </template>
    </el-dialog>

    <!-- Reset Password Dialog -->
    <el-dialog v-model="resetPwDialogVisible" :title="$t('admin.users.resetPassword')" width="450px">
      <el-form :model="resetPwForm" label-width="100px">
        <el-form-item :label="$t('admin.users.username')">
          <el-input :model-value="resetPwForm.username" disabled />
        </el-form-item>
        <el-form-item :label="$t('admin.users.newPassword')">
          <el-input v-model="resetPwForm.newPassword" type="password" show-password :placeholder="$t('admin.users.newPasswordPlaceholder')" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="resetPwDialogVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="submitResetPassword" :loading="resetPwSubmitting">{{ $t('admin.users.resetPassword') }}</el-button>
      </template>
    </el-dialog>

    <!-- Folder Access Dialog -->
    <el-dialog v-model="folderDialogVisible" :title="$t('admin.users.folderAccessTitle')" width="600px">
      <p class="folder-dialog-desc">{{ $t('admin.users.folderAccessDesc') }} - <strong>{{ currentUserName }}</strong></p>
      <el-table :data="folderAccessList" v-loading="folderLoading" stripe size="small">
        <el-table-column :label="$t('admin.users.folderName')" min-width="180">
          <template #default="{ row }">{{ row.folder.name }}</template>
        </el-table-column>
        <el-table-column :label="$t('admin.users.accessStatus')" width="120" align="center">
          <template #default="{ row }">
            <el-tag v-if="row.has_permission" type="success" size="small">{{ $t('admin.users.granted') }}</el-tag>
            <el-tag v-else type="info" size="small">{{ $t('admin.users.notGranted') }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="$t('admin.users.actions')" width="120" align="center">
          <template #default="{ row }">
            <el-button v-if="!row.has_permission" type="success" link size="small" @click="grantAccess(row)">{{ $t('admin.users.grantAccess') }}</el-button>
            <el-popconfirm v-else :title="$t('admin.users.revokeConfirm')" @confirm="revokeAccess(row)">
              <template #reference>
                <el-button type="danger" link size="small">{{ $t('admin.users.revokeAccess') }}</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { adminApi } from '@/api/admin'
import { formatDate } from '@/utils/format'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import type { User } from '@/types'

const { t } = useI18n()
const users = ref<User[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = 20
const total = ref(0)
const search = ref('')
const roleFilter = ref('')
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(0)
const submitting = ref(false)

// View password state
const revealedPassword = ref('')
const viewPwLoading = ref(false)

// Folder access state
const folderDialogVisible = ref(false)
const folderLoading = ref(false)
const folderAccessList = ref<any[]>([])
const folderAccessCounts = ref<Record<number, number>>({})
const currentUserId = ref(0)
const currentUserName = ref('')

const form = reactive({ username: '', password: '', email: '', role: 'user', status: 'active' })

// Reset password state
const resetPwDialogVisible = ref(false)
const resetPwSubmitting = ref(false)
const resetPwForm = reactive({ userId: 0, username: '', newPassword: '' })

async function loadUsers() {
  loading.value = true
  try {
    const res = await adminApi.getUsers({ page: page.value, page_size: pageSize, search: search.value, role: roleFilter.value })
    if (res.code === 0) {
      users.value = res.data.users || []
      total.value = res.data.total || 0
      // Load folder access counts for all users
      loadAllFolderCounts()
    }
  } finally {
    loading.value = false
  }
}

async function loadAllFolderCounts() {
  for (const user of users.value) {
    try {
      const res = await adminApi.getUserFolderAccess(user.id)
      if (res.code === 0) {
        const count = (res.data || []).filter((item: any) => item.has_permission).length
        folderAccessCounts.value[user.id] = count
      }
    } catch {
      folderAccessCounts.value[user.id] = 0
    }
  }
}

async function openFolderAccess(user: User) {
  currentUserId.value = user.id
  currentUserName.value = user.username
  folderDialogVisible.value = true
  folderLoading.value = true
  try {
    const res = await adminApi.getUserFolderAccess(user.id)
    if (res.code === 0) {
      folderAccessList.value = res.data || []
    }
  } finally {
    folderLoading.value = false
  }
}

async function grantAccess(row: any) {
  try {
    const res = await adminApi.createPermission({
      user_id: currentUserId.value,
      folder_id: row.folder.id,
      permission: 'read',
    })
    if (res.code === 0) {
      row.has_permission = true
      row.permission_id = res.data.id
      row.permission = 'read'
      folderAccessCounts.value[currentUserId.value] = (folderAccessCounts.value[currentUserId.value] || 0) + 1
      ElMessage.success(t('admin.users.accessGranted'))
    }
  } catch {
    ElMessage.error(t('admin.users.accessFailed'))
  }
}

async function revokeAccess(row: any) {
  try {
    const res = await adminApi.deletePermission(row.permission_id)
    if (res.code === 0) {
      row.has_permission = false
      row.permission_id = 0
      row.permission = ''
      folderAccessCounts.value[currentUserId.value] = Math.max(0, (folderAccessCounts.value[currentUserId.value] || 0) - 1)
      ElMessage.success(t('admin.users.accessRevoked'))
    }
  } catch {
    ElMessage.error(t('admin.users.accessFailed'))
  }
}

function showCreateDialog() {
  isEdit.value = false
  form.username = ''
  form.password = ''
  form.email = ''
  form.role = 'user'
  form.status = 'active'
  dialogVisible.value = true
}

function showEditDialog(user: User) {
  isEdit.value = true
  editId.value = user.id
  form.username = user.username
  form.password = ''
  form.email = user.email
  form.role = user.role
  form.status = user.status
  revealedPassword.value = ''
  dialogVisible.value = true
}

function showResetPasswordDialog(user: User) {
  resetPwForm.userId = user.id
  resetPwForm.username = user.username
  resetPwForm.newPassword = ''
  resetPwDialogVisible.value = true
}

function openResetFromEdit() {
  dialogVisible.value = false
  showResetPasswordDialog({ id: editId.value, username: form.username } as User)
}

async function viewPassword() {
  viewPwLoading.value = true
  try {
    const res = await adminApi.getUserPassword(editId.value)
    if (res.code === 0 && res.data?.password) {
      revealedPassword.value = res.data.password
    } else {
      ElMessage.warning(res.msg || t('common.operationFailed'))
    }
  } catch {
    ElMessage.error(t('common.operationFailed'))
  } finally {
    viewPwLoading.value = false
  }
}

async function submitResetPassword() {
  if (!resetPwForm.newPassword || resetPwForm.newPassword.length < 6) {
    ElMessage.warning(t('auth.passwordLength'))
    return
  }
  resetPwSubmitting.value = true
  try {
    await adminApi.updateUser(resetPwForm.userId, { password: resetPwForm.newPassword })
    ElMessage.success(t('admin.users.passwordResetSuccess'))
    resetPwDialogVisible.value = false
  } catch {
    ElMessage.error(t('common.operationFailed'))
  } finally {
    resetPwSubmitting.value = false
  }
}

async function submitForm() {
  submitting.value = true
  try {
    if (isEdit.value) {
      const data: any = { email: form.email, role: form.role, status: form.status }
      if (form.password) data.password = form.password
      await adminApi.updateUser(editId.value, data)
      ElMessage.success(t('admin.users.userUpdated'))
    } else {
      if (!form.username || !form.password) {
        ElMessage.warning(t('admin.users.usernamePasswordRequired'))
        return
      }
      await adminApi.createUser({ username: form.username, password: form.password, email: form.email, role: form.role })
      ElMessage.success(t('admin.users.userCreated'))
    }
    dialogVisible.value = false
    loadUsers()
  } catch {
    ElMessage.error(t('common.operationFailed'))
  } finally {
    submitting.value = false
  }
}

async function deleteUser(id: number) {
  try {
    await adminApi.deleteUser(id)
    ElMessage.success(t('admin.users.userDeleted'))
    loadUsers()
  } catch {
    ElMessage.error(t('admin.users.deleteFailed'))
  }
}

onMounted(loadUsers)
</script>

<style scoped>
.card-header { display: flex; align-items: center; justify-content: space-between; }
.toolbar { display: flex; gap: 12px; margin-bottom: 16px; }
.pagination { margin-top: 16px; display: flex; justify-content: center; }
.folder-dialog-desc { color: var(--text-color-secondary, #cccccc); margin: 0 0 16px; font-size: 13px; }
.password-display { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.password-mask { font-family: monospace; font-size: 16px; letter-spacing: 2px; color: var(--text-color-secondary, #cccccc); }
.password-plain { font-family: monospace; font-size: 14px; color: var(--text-color, #ffffff); background: rgba(255, 255, 255, 0.08); border: 1px solid var(--glass-border, rgba(255, 255, 255, 0.15)); padding: 2px 8px; border-radius: 4px; }
</style>
