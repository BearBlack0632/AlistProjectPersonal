<template>
  <div class="feedback-page">
    <el-card class="submit-card">
      <template #header>
        <div class="card-header">
          <span>{{ $t('feedback.submitTitle') }}</span>
        </div>
      </template>
      <el-form :model="form" :rules="rules" ref="formRef" label-width="80px">
        <el-form-item :label="$t('feedback.category')" prop="category">
          <el-radio-group v-model="form.category">
            <el-radio-button value="bug">
              <el-icon><WarningFilled /></el-icon>
              {{ $t('feedback.catBug') }}
            </el-radio-button>
            <el-radio-button value="feature">
              <el-icon><MagicStick /></el-icon>
              {{ $t('feedback.catFeature') }}
            </el-radio-button>
            <el-radio-button value="other">
              <el-icon><ChatDotRound /></el-icon>
              {{ $t('feedback.catOther') }}
            </el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item :label="$t('feedback.titleLabel')" prop="title">
          <el-input v-model="form.title" :placeholder="$t('feedback.titlePlaceholder')" maxlength="100" show-word-limit />
        </el-form-item>
        <el-form-item :label="$t('feedback.description')" prop="description">
          <el-input v-model="form.description" type="textarea" :rows="5" :placeholder="$t('feedback.descPlaceholder')" maxlength="2000" show-word-limit />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="submitForm" :loading="submitting">
            {{ $t('feedback.submitBtn') }}
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="my-feedback-card">
      <template #header>
        <div class="card-header">
          <span>{{ $t('feedback.myFeedbacks') }}</span>
          <el-button size="small" @click="loadMyFeedbacks">
            <el-icon><Refresh /></el-icon>
          </el-button>
        </div>
      </template>

      <div v-loading="loading">
        <div v-if="myFeedbacks.length === 0 && !loading" class="empty-state">
          <el-empty :description="$t('feedback.noFeedbacks')" />
        </div>

        <div v-else class="feedback-list">
          <div v-for="fb in myFeedbacks" :key="fb.id" class="feedback-item">
            <div class="feedback-header">
              <div class="feedback-meta">
                <el-tag :type="categoryTagType(fb.category)" size="small" effect="plain">
                  {{ categoryLabel(fb.category) }}
                </el-tag>
                <el-tag :type="statusTagType(fb.status)" size="small">
                  {{ statusLabel(fb.status) }}
                </el-tag>
              </div>
              <span class="feedback-time">{{ formatDate(fb.created_at) }}</span>
            </div>
            <h4 class="feedback-title">{{ fb.title }}</h4>
            <p class="feedback-desc">{{ fb.description }}</p>
            <div v-if="fb.admin_reply" class="admin-reply">
              <div class="reply-header">
                <el-icon><ChatLineSquare /></el-icon>
                <span>{{ $t('feedback.adminReply') }}</span>
              </div>
              <p>{{ fb.admin_reply }}</p>
            </div>
          </div>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { feedbackApi } from '@/api/feedback'
import { WarningFilled, MagicStick, ChatDotRound, Refresh, ChatLineSquare } from '@element-plus/icons-vue'
import type { FormInstance, FormRules } from 'element-plus'

const { t } = useI18n()
const formRef = ref<FormInstance>()
const form = ref({
  category: 'bug' as string,
  title: '',
  description: '',
})
const submitting = ref(false)
const loading = ref(false)
const myFeedbacks = ref<any[]>([])

const rules: FormRules = {
  category: [{ required: true, message: () => t('feedback.categoryRequired'), trigger: 'change' }],
  title: [{ required: true, message: () => t('feedback.titleRequired'), trigger: 'blur' }],
  description: [{ required: true, message: () => t('feedback.descRequired'), trigger: 'blur' }],
}

function categoryLabel(cat: string) {
  const map: Record<string, string> = { bug: t('feedback.catBug'), feature: t('feedback.catFeature'), other: t('feedback.catOther') }
  return map[cat] || cat
}

type TagType = 'primary' | 'success' | 'warning' | 'info' | 'danger'

function categoryTagType(cat: string): TagType {
  const map: Record<string, TagType> = { bug: 'danger', feature: 'success', other: 'info' }
  return map[cat] || 'info'
}

function statusLabel(status: string) {
  const map: Record<string, string> = {
    open: t('feedback.statusOpen'),
    in_progress: t('feedback.statusInProgress'),
    resolved: t('feedback.statusResolved'),
    closed: t('feedback.statusClosed'),
  }
  return map[status] || status
}

function statusTagType(status: string): TagType {
  const map: Record<string, TagType> = { open: 'warning', in_progress: 'primary', resolved: 'success', closed: 'info' }
  return map[status] || 'info'
}

function formatDate(dateStr: string) {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleString()
}

async function submitForm() {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    submitting.value = true
    try {
      await feedbackApi.create({
        category: form.value.category,
        title: form.value.title,
        description: form.value.description,
      })
      ElMessage.success(t('feedback.submitSuccess'))
      form.value = { category: 'bug', title: '', description: '' }
      formRef.value?.resetFields()
      loadMyFeedbacks()
    } catch {
      ElMessage.error(t('feedback.submitFailed'))
    } finally {
      submitting.value = false
    }
  })
}

async function loadMyFeedbacks() {
  loading.value = true
  try {
    const res = await feedbackApi.myFeedbacks()
    myFeedbacks.value = res.data || []
  } catch {
    // silent
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadMyFeedbacks()
})
</script>

<style scoped>
.feedback-page {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-weight: 600;
}

.feedback-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.feedback-item {
  padding: 16px;
  border-radius: 8px;
  border: 1px solid var(--glass-border, rgba(255, 255, 255, 0.12));
  background: var(--bg-color-card, rgba(0, 0, 0, 0.2));
}

.feedback-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.feedback-meta {
  display: flex;
  gap: 8px;
}

.feedback-time {
  font-size: 12px;
  color: var(--text-color-secondary, #b0b0b0);
}

.feedback-title {
  margin: 0 0 8px 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--text-color, #f5f5f5);
}

.feedback-desc {
  margin: 0;
  font-size: 14px;
  color: var(--text-color-secondary, #b0b0b0);
  white-space: pre-wrap;
  word-break: break-word;
}

.admin-reply {
  margin-top: 12px;
  padding: 12px;
  border-radius: 8px;
  background: rgba(230, 57, 70, 0.06);
  border: 1px solid rgba(230, 57, 70, 0.15);
}

.reply-header {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-primary, #e63946);
  margin-bottom: 6px;
}

.admin-reply p {
  margin: 0;
  font-size: 14px;
  color: var(--text-color, #f5f5f5);
  white-space: pre-wrap;
}
</style>
