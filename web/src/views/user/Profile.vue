<template>
  <div class="profile-page">
    <el-row :gutter="20">
      <el-col :span="12">
        <el-card>
          <template #header><h3 style="margin:0">{{ $t('profile.title') }}</h3></template>
          <el-form :model="profileForm" label-width="120px">
            <el-form-item :label="$t('auth.username')">
              <el-input :value="authStore.username" disabled />
            </el-form-item>
            <el-form-item :label="$t('auth.email')">
              <el-input v-model="profileForm.email" :placeholder="$t('auth.email')" />
            </el-form-item>
            <el-form-item :label="$t('profile.role')">
              <el-tag :type="authStore.isAdmin ? 'danger' : 'info'">{{ authStore.user?.role }}</el-tag>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="updateProfile" :loading="saving">{{ $t('profile.saveProfile') }}</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-col>

      <el-col :span="12">
        <el-card>
          <template #header><h3 style="margin:0">{{ $t('profile.changePassword') }}</h3></template>
          <el-form :model="passwordForm" label-width="140px">
            <el-form-item :label="$t('profile.oldPassword')">
              <el-input v-model="passwordForm.oldPassword" type="password" show-password />
            </el-form-item>
            <el-form-item :label="$t('profile.newPassword')">
              <el-input v-model="passwordForm.newPassword" type="password" show-password />
            </el-form-item>
            <el-form-item :label="$t('profile.confirmNewPassword')">
              <el-input v-model="passwordForm.confirmPassword" type="password" show-password />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="changePassword" :loading="changing">{{ $t('profile.updatePassword') }}</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { userApi } from '@/api/files'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'

const authStore = useAuthStore()
const { t } = useI18n()
const saving = ref(false)
const changing = ref(false)

const profileForm = reactive({ email: authStore.user?.email || '' })
const passwordForm = reactive({ oldPassword: '', newPassword: '', confirmPassword: '' })

async function updateProfile() {
  saving.value = true
  try {
    await userApi.updateProfile({ email: profileForm.email })
    ElMessage.success(t('profile.profileUpdated'))
    if (authStore.user) {
      authStore.user.email = profileForm.email
      localStorage.setItem('user', JSON.stringify(authStore.user))
    }
  } catch {
    ElMessage.error(t('profile.updateFailed'))
  } finally {
    saving.value = false
  }
}

async function changePassword() {
  if (!passwordForm.oldPassword || !passwordForm.newPassword) {
    ElMessage.warning(t('profile.fillAllFields'))
    return
  }
  if (passwordForm.newPassword !== passwordForm.confirmPassword) {
    ElMessage.error(t('profile.passwordsNotMatch'))
    return
  }
  if (passwordForm.newPassword.length < 6) {
    ElMessage.error(t('profile.passwordMinLength'))
    return
  }

  changing.value = true
  try {
    await userApi.changePassword({ old_password: passwordForm.oldPassword, new_password: passwordForm.newPassword })
    ElMessage.success(t('profile.passwordChanged'))
    passwordForm.oldPassword = ''
    passwordForm.newPassword = ''
    passwordForm.confirmPassword = ''
  } catch {
    ElMessage.error(t('profile.updateFailed'))
  } finally {
    changing.value = false
  }
}
</script>

<style scoped>
.profile-page { padding: 0; }
</style>
