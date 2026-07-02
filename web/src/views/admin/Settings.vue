<template>
  <div class="settings-page">
    <el-card>
      <template #header><h3 style="margin:0">{{ $t('admin.settings.title') }}</h3></template>

      <el-form :model="settings" label-width="200px" style="max-width: 700px">
        <el-divider content-position="left">{{ $t('admin.settings.general') }}</el-divider>
        <el-form-item :label="$t('admin.settings.siteName')">
          <el-input v-model="settings.site_name" />
        </el-form-item>
        <el-form-item :label="$t('admin.settings.allowRegistration')">
          <el-switch v-model="settings.allow_registration" />
        </el-form-item>

        <el-divider content-position="left">{{ $t('admin.settings.accessControl') }}</el-divider>
        <el-form-item :label="$t('admin.settings.defaultVisibility')">
          <el-select v-model="settings.default_visibility">
            <el-option :label="$t('admin.folders.allPublic')" value="all" />
            <el-option :label="$t('admin.folders.authenticated')" value="authenticated" />
            <el-option :label="$t('admin.folders.codeOnly')" value="code_only" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('admin.settings.sessionTimeout')">
          <el-input-number v-model="settings.session_timeout_hours" :min="1" :max="168" />
        </el-form-item>

        <el-divider content-position="left">{{ $t('admin.settings.alistIntegration') }}</el-divider>
        <el-form-item :label="$t('admin.settings.alistUrl')">
          <el-input v-model="settings.alist_url" placeholder="http://localhost:5244" />
        </el-form-item>

        <el-form-item>
          <el-button type="primary" @click="saveSettings" :loading="saving">{{ $t('admin.settings.saveSettings') }}</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { adminApi } from '@/api/admin'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'

const { t } = useI18n()
const saving = ref(false)

const settings = reactive({
  site_name: 'Alist Gateway',
  allow_registration: true,
  default_visibility: 'code_only',
  session_timeout_hours: 24,
  alist_url: 'http://localhost:5244',
})

async function loadSettings() {
  try {
    const res = await adminApi.getSettings()
    if (res.code === 0 && Array.isArray(res.data)) {
      res.data.forEach((s: any) => {
        if (s.key in settings) {
          if (typeof (settings as any)[s.key] === 'boolean') {
            (settings as any)[s.key] = s.value === 'true'
          } else if (typeof (settings as any)[s.key] === 'number') {
            (settings as any)[s.key] = Number(s.value)
          } else {
            (settings as any)[s.key] = s.value
          }
        }
      })
    }
  } catch {}
}

async function saveSettings() {
  saving.value = true
  try {
    const items = Object.entries(settings).map(([key, value]) => ({
      key,
      value: String(value),
    }))
    await adminApi.updateSettings(items)
    ElMessage.success(t('admin.settings.saved'))
  } catch {
    ElMessage.error(t('admin.settings.saveFailed'))
  } finally {
    saving.value = false
  }
}

onMounted(loadSettings)
</script>

<style scoped>
.settings-page {
  padding: 0;
}
</style>
