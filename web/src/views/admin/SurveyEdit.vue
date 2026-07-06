<template>
  <div class="survey-edit">
    <el-card>
      <template #header>
        <div class="card-header">
          <div>
            <el-button @click="router.push('/admin/surveys')" style="margin-right:12px">
              <el-icon><ArrowLeft /></el-icon>
            </el-button>
            <h3 style="margin:0;display:inline">{{ survey?.title || $t('survey.editQuestions') }}</h3>
            <el-tag v-if="survey" :type="survey.status === 'published' ? 'success' : 'warning'" size="small" style="margin-left:12px">
              {{ $t('survey.status_' + survey.status) }}
            </el-tag>
          </div>
          <div>
            <el-upload :show-file-list="false" accept=".xlsx" :before-upload="handleImport">
              <el-button type="info" size="small">{{ $t('survey.importExcel') }}</el-button>
            </el-upload>
            <el-button type="primary" size="small" @click="showAddQuestion" style="margin-left:8px">{{ $t('survey.addQuestion') }}</el-button>
          </div>
        </div>
      </template>

      <div v-loading="loading">
        <div v-if="questions.length === 0" style="text-align:center;padding:40px">
          <el-empty :description="$t('survey.noQuestions')" />
        </div>

        <div v-else class="question-list">
          <div v-for="(q, idx) in questions" :key="q.id" class="question-item">
            <div class="question-header">
              <span class="question-index">{{ idx + 1 }}</span>
              <el-tag size="small" :type="questionTypeTag(q.question_type)">{{ $t('survey.qtype_' + q.question_type) }}</el-tag>
              <span class="question-title">{{ q.title }}</span>
              <el-tag v-if="q.required" type="danger" size="small">{{ $t('survey.required') }}</el-tag>
              <div class="question-actions">
                <el-button type="primary" link size="small" @click="editQuestion(q)">{{ $t('common.edit') }}</el-button>
                <el-button type="danger" link size="small" @click="deleteQuestion(q.id)">{{ $t('common.delete') }}</el-button>
                <el-button v-if="idx > 0" type="info" link size="small" @click="moveUp(idx)">↑</el-button>
                <el-button v-if="idx < questions.length - 1" type="info" link size="small" @click="moveDown(idx)">↓</el-button>
              </div>
            </div>
            <div v-if="q.description" class="question-desc">{{ q.description }}</div>
            <div v-if="q.options" class="question-options">
              <el-tag v-for="(opt, oi) in parseOptions(q.options)" :key="oi" size="small" style="margin:2px">{{ opt }}</el-tag>
            </div>
          </div>
        </div>
      </div>
    </el-card>

    <!-- Add/Edit Question Dialog -->
    <el-dialog v-model="qDialogVisible" :title="isQEdit ? $t('survey.editQuestion') : $t('survey.addQuestion')" width="600px">
      <el-form :model="qForm" label-width="120px">
        <el-form-item :label="$t('survey.questionType')" required>
          <el-select v-model="qForm.question_type" style="width:100%">
            <el-option :label="$t('survey.qtype_single_choice')" value="single_choice" />
            <el-option :label="$t('survey.qtype_multi_choice')" value="multi_choice" />
            <el-option :label="$t('survey.qtype_text')" value="text" />
            <el-option :label="$t('survey.qtype_rating')" value="rating" />
            <el-option :label="$t('survey.qtype_date')" value="date" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('survey.questionTitle')" required>
          <el-input v-model="qForm.title" :placeholder="$t('survey.questionTitlePlaceholder')" />
        </el-form-item>
        <el-form-item :label="$t('survey.description')">
          <el-input v-model="qForm.description" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item v-if="qForm.question_type === 'single_choice' || qForm.question_type === 'multi_choice'" :label="$t('survey.options')">
          <div v-for="(opt, i) in qOptions" :key="i" style="display:flex;gap:8px;margin-bottom:8px">
            <el-input v-model="qOptions[i]" :placeholder="$t('survey.optionPlaceholder') + (i + 1)" />
            <el-button type="danger" link @click="qOptions.splice(i, 1)">×</el-button>
          </div>
          <el-button type="primary" link @click="qOptions.push('')">+ {{ $t('survey.addOption') }}</el-button>
        </el-form-item>
        <el-form-item :label="$t('survey.required')">
          <el-switch v-model="qForm.required" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="qDialogVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="submitQuestion" :loading="qSubmitting">{{ isQEdit ? $t('common.update') : $t('common.create') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { surveyApi } from '@/api/survey'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { ArrowLeft } from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()

const surveyId = Number(route.params.id)
const survey = ref<any>(null)
const questions = ref<any[]>([])
const loading = ref(false)

// Question dialog
const qDialogVisible = ref(false)
const isQEdit = ref(false)
const editQId = ref(0)
const qSubmitting = ref(false)
const qForm = reactive({ question_type: 'text', title: '', description: '', required: false })
const qOptions = ref<string[]>([])

function questionTypeTag(type: string) {
  const map: Record<string, string> = { single_choice: '', multi_choice: 'success', text: 'info', rating: 'warning', date: 'danger' }
  return (map[type] || '') as any
}

function parseOptions(opts: string): string[] {
  try { return JSON.parse(opts) } catch { return [] }
}

async function loadSurvey() {
  loading.value = true
  try {
    const res = await surveyApi.getSurvey(surveyId)
    if (res.code === 0) {
      survey.value = res.data.survey
      questions.value = res.data.questions || []
    }
  } finally {
    loading.value = false
  }
}

function showAddQuestion() {
  isQEdit.value = false
  editQId.value = 0
  qForm.question_type = 'text'
  qForm.title = ''
  qForm.description = ''
  qForm.required = false
  qOptions.value = []
  qDialogVisible.value = true
}

function editQuestion(q: any) {
  isQEdit.value = true
  editQId.value = q.id
  qForm.question_type = q.question_type
  qForm.title = q.title
  qForm.description = q.description
  qForm.required = q.required
  qOptions.value = parseOptions(q.options)
  qDialogVisible.value = true
}

async function submitQuestion() {
  if (!qForm.title) {
    ElMessage.warning(t('survey.questionTitleRequired'))
    return
  }
  qSubmitting.value = true
  try {
    const opts = qOptions.value.filter(o => o.trim()).length > 0
      ? JSON.stringify(qOptions.value.filter(o => o.trim()))
      : ''

    if (isQEdit.value) {
      await surveyApi.updateQuestion(editQId.value, {
        question_type: qForm.question_type,
        title: qForm.title,
        description: qForm.description,
        options: opts,
        required: qForm.required,
      })
    } else {
      await surveyApi.batchCreateQuestions({
        survey_id: surveyId,
        questions: [{
          survey_id: surveyId,
          question_type: qForm.question_type,
          title: qForm.title,
          description: qForm.description,
          options: opts,
          required: qForm.required,
          sort_order: questions.value.length + 1,
        }],
      })
    }
    qDialogVisible.value = false
    loadSurvey()
  } catch {
    ElMessage.error(t('common.operationFailed'))
  } finally {
    qSubmitting.value = false
  }
}

async function deleteQuestion(id: number) {
  try {
    await surveyApi.deleteQuestion(id)
    ElMessage.success(t('common.deleteSuccess'))
    loadSurvey()
  } catch {
    ElMessage.error(t('common.operationFailed'))
  }
}

async function moveUp(idx: number) {
  if (idx <= 0) return
  const list = [...questions.value]
  ;[list[idx - 1], list[idx]] = [list[idx], list[idx - 1]]
  questions.value = list
  await saveOrder()
}

async function moveDown(idx: number) {
  if (idx >= questions.value.length - 1) return
  const list = [...questions.value]
  ;[list[idx], list[idx + 1]] = [list[idx + 1], list[idx]]
  questions.value = list
  await saveOrder()
}

async function saveOrder() {
  try {
    await surveyApi.reorderQuestions(surveyId, questions.value.map(q => q.id))
  } catch {
    ElMessage.error(t('common.operationFailed'))
  }
}

async function handleImport(file: File) {
  try {
    const res = await surveyApi.importQuestions(surveyId, file)
    if (res.code === 0) {
      ElMessage.success(t('survey.importSuccess', { count: res.data.imported }))
      loadSurvey()
    } else {
      ElMessage.error(res.msg || t('common.operationFailed'))
    }
  } catch {
    ElMessage.error(t('common.operationFailed'))
  }
  return false // prevent default upload
}

onMounted(loadSurvey)
</script>

<style scoped>
.survey-edit :deep(.el-card__body) {
  color: var(--text-color, #ffffff);
}
.card-header { display: flex; align-items: center; justify-content: space-between; }
.question-list { display: flex; flex-direction: column; gap: 12px; }
.question-item {
  padding: 16px;
  border: 1px solid var(--glass-border, rgba(255, 255, 255, 0.15));
  border-radius: var(--radius, 8px);
  background: var(--glass-bg, rgba(255, 255, 255, 0.06));
  -webkit-backdrop-filter: blur(var(--glass-blur, 20px));
  backdrop-filter: blur(var(--glass-blur, 20px));
  box-shadow: inset 0 1px 0 var(--glass-highlight, rgba(255, 255, 255, 0.08));
}
.question-header { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.question-index { font-weight: bold; color: var(--color-primary, #e63946); min-width: 24px; }
.question-title { font-weight: 500; flex: 1; color: var(--text-color, #ffffff); }
.question-actions { display: flex; gap: 4px; }
.question-desc { color: var(--text-color-secondary, #cccccc); font-size: 13px; margin-top: 6px; }
.question-options { margin-top: 8px; }

/* Dialog form elements glass styling */
.survey-edit :deep(.el-form-item__label) {
  color: var(--text-color-secondary, #cccccc) !important;
}
.survey-edit :deep(.el-textarea__inner) {
  background: rgba(255, 255, 255, 0.08) !important;
  border: 1px solid var(--glass-border, rgba(255, 255, 255, 0.15)) !important;
  color: var(--text-color, #ffffff) !important;
  box-shadow: none !important;
}
.survey-edit :deep(.el-select .el-input__wrapper) {
  background: rgba(255, 255, 255, 0.08) !important;
  box-shadow: none !important;
}
.survey-edit :deep(.el-dialog__body) {
  color: var(--text-color, #ffffff);
}
</style>
