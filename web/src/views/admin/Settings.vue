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

    <el-card style="margin-top: 20px">
      <template #header><h3 style="margin:0">{{ $t('admin.settings.appearance') }}</h3></template>

      <el-form :model="appearance" label-width="200px" style="max-width: 700px">
        <el-form-item :label="$t('admin.settings.backgroundImage')">
          <el-input v-model="appearance.background_image" :placeholder="$t('admin.settings.backgroundImagePlaceholder')" />
        </el-form-item>

        <el-form-item :label="$t('admin.settings.primaryColor')">
          <div style="display: flex; align-items: center; gap: 12px">
            <el-color-picker v-model="appearance.primary_color" />
            <el-input v-model="appearance.primary_color" style="width: 140px" />
          </div>
        </el-form-item>

        <el-form-item :label="$t('admin.settings.customCss')">
          <el-input
            v-model="appearance.custom_css"
            type="textarea"
            :rows="8"
            :placeholder="$t('admin.settings.customCssPlaceholder')"
            style="font-family: 'Consolas', 'Monaco', monospace"
          />
        </el-form-item>

        <el-form-item>
          <el-button type="primary" @click="saveAppearance" :loading="savingAppearance">{{ $t('admin.settings.applyAppearance') }}</el-button>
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
const savingAppearance = ref(false)

const settings = reactive({
  site_name: 'BKsoftware',
  allow_registration: true,
  default_visibility: 'code_only',
  session_timeout_hours: 24,
  alist_url: 'http://localhost:5244',
})

const appearance = reactive({
  background_image: '',
  primary_color: '#e63946',
  custom_css: '',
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
        if (s.key in appearance) {
          (appearance as any)[s.key] = s.value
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

async function saveAppearance() {
  savingAppearance.value = true
  try {
    const items = Object.entries(appearance).map(([key, value]) => ({
      key,
      value: String(value),
    }))
    await adminApi.updateSettings(items)
    applyAppearanceToPage()
    ElMessage.success(t('admin.settings.appearanceSaved'))
  } catch {
    ElMessage.error(t('admin.settings.saveFailed'))
  } finally {
    savingAppearance.value = false
  }
}

function applyAppearanceToPage() {
  // Apply custom CSS
  let styleEl = document.getElementById('custom-appearance-css')
  if (!styleEl) {
    styleEl = document.createElement('style')
    styleEl.id = 'custom-appearance-css'
    document.head.appendChild(styleEl)
  }
  styleEl.textContent = appearance.custom_css

  // Apply background image
  if (appearance.background_image) {
    document.body.style.backgroundImage = `url(${appearance.background_image})`
    document.body.style.backgroundSize = 'cover'
    document.body.style.backgroundPosition = 'center'
    document.body.style.backgroundAttachment = 'fixed'
  } else {
    document.body.style.backgroundImage = ''
  }

  // Apply primary color
  if (appearance.primary_color) {
    document.documentElement.style.setProperty('--color-primary', appearance.primary_color)
  }

  // Detect background brightness and switch text color for readability
  updateTextContrast()
}

/**
 * Detect the effective background color of the page and toggle
 * a `light-bg` class on <body> so CSS can switch text to dark.
 */
function updateTextContrast() {
  const bg = getEffectiveBackgroundColor()
  const luminance = relativeLuminance(bg)
  if (luminance > 0.4) {
    document.body.classList.add('light-bg')
  } else {
    document.body.classList.remove('light-bg')
  }
}

function getEffectiveBackgroundColor(): [number, number, number, number] {
  // Check body computed background color
  const bodyBg = window.getComputedStyle(document.body).backgroundColor
  const bodyParsed = parseRgb(bodyBg)
  if (bodyParsed && bodyParsed[3] > 0) return bodyParsed

  // Fallback: assume dark theme default (#0a0a0a)
  return [10, 10, 10, 1]
}

function parseRgb(str: string): [number, number, number, number] | null {
  const m = str.match(/rgba?\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*(?:,\s*([\d.]+))?\s*\)/)
  if (!m) return null
  return [Number(m[1]), Number(m[2]), Number(m[3]), m[4] !== undefined ? Number(m[4]) : 1]
}

function relativeLuminance(rgb: [number, number, number, number]): number {
  const [r, g, b] = rgb.map(c => {
    const s = c / 255
    return s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4)
  })
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

onMounted(() => {
  loadSettings()
  // Apply saved appearance on mount
  setTimeout(() => applyAppearanceToPage(), 500)
})
</script>

<style scoped>
.settings-page {
  padding: 0;
}
</style>
