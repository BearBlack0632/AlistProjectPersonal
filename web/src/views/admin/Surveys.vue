<template>
  <div class="surveys-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <h3 style="margin:0">{{ $t('survey.title') }}</h3>
          <div style="display:flex;gap:12px">
            <el-button @click="downloadTemplate" :loading="downloadingTpl">
              <el-icon style="margin-right:4px"><Download /></el-icon>
              {{ $t('survey.downloadTemplate') }}
            </el-button>
            <el-button @click="openTemplateDialog" :loading="loadingTemplates">
              <el-icon style="margin-right:4px"><Files /></el-icon>
              {{ $t('survey.useTemplate') }}
            </el-button>
            <el-button type="primary" @click="showCreateDialog">{{ $t('survey.create') }}</el-button>
          </div>
        </div>
      </template>

      <el-table :data="surveys" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="title" :label="$t('survey.surveyTitle')" min-width="200" />
        <el-table-column prop="status" :label="$t('survey.status')" width="120">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)" size="small">{{ $t('survey.status_' + row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="$t('survey.responses')" width="100" align="center">
          <template #default="{ row }">{{ row.response_count ?? 0 }}</template>
        </el-table-column>
        <el-table-column :label="$t('survey.period')" width="200">
          <template #default="{ row }">
            <span v-if="row.start_at || row.end_at" style="font-size:12px">
              {{ row.start_at ? formatDate(row.start_at) : '∞' }} ~ {{ row.end_at ? formatDate(row.end_at) : '∞' }}
            </span>
            <span v-else style="color:#999">{{ $t('survey.noLimit') }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="$t('common.actions')" width="280">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="editSurvey(row)">{{ $t('common.edit') }}</el-button>
            <el-button type="success" link size="small" @click="goEditQuestions(row)">{{ $t('survey.editQuestions') }}</el-button>
            <el-button type="info" link size="small" @click="goStats(row)">{{ $t('survey.stats') }}</el-button>
            <el-dropdown trigger="click" style="margin-left:8px">
              <el-button type="warning" link size="small">
                {{ $t('survey.more') }}<el-icon class="el-icon--right"><ArrowDown /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item v-if="row.status === 'draft'" @click="publishSurvey(row.id)">{{ $t('survey.publish') }}</el-dropdown-item>
                  <el-dropdown-item v-if="row.status === 'published'" @click="closeSurvey(row.id)">{{ $t('survey.close') }}</el-dropdown-item>
                  <el-dropdown-item @click="exportStats(row.id)">{{ $t('survey.export') }}</el-dropdown-item>
                  <el-dropdown-item divided @click="confirmDelete(row)">{{ $t('common.delete') }}</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination" v-if="total > pageSize">
        <el-pagination v-model:current-page="page" :page-size="pageSize" :total="total" layout="prev, pager, next" @current-change="loadSurveys" />
      </div>
    </el-card>

    <!-- Template Selection Dialog -->
    <el-dialog v-model="templateDialogVisible" :title="$t('survey.templateList')" width="800px" top="5vh">
      <div v-loading="loadingTemplates">
        <div class="template-grid">
          <div v-for="tpl in templates" :key="tpl.id" class="template-card" :class="{ selected: selectedTemplate?.id === tpl.id }" @click="selectTemplate(tpl)">
            <div class="template-card-header">
              <el-icon :size="28" class="template-icon"><component :is="tpl.icon" /></el-icon>
              <div class="template-info">
                <div class="template-name">{{ tpl.name }}</div>
                <div class="template-meta">
                  <el-tag size="small" type="info">{{ tpl.category }}</el-tag>
                  <span class="template-questions">{{ tpl.question_count }} {{ $t('survey.templateQuestions') }}</span>
                </div>
              </div>
            </div>
            <div class="template-desc">{{ tpl.description }}</div>
          </div>
        </div>
        <div v-if="templates.length === 0 && !loadingTemplates" style="text-align:center;padding:40px;color:#999">
          {{ $t('survey.noSurveysAvailable') }}
        </div>
      </div>
      <template #footer>
        <el-button @click="templateDialogVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button @click="previewSelectedTemplate" :disabled="!selectedTemplate">{{ $t('survey.previewTemplate') }}</el-button>
        <el-button type="primary" @click="applySelectedTemplate" :disabled="!selectedTemplate" :loading="applyingTemplate">{{ $t('survey.applyTemplate') }}</el-button>
      </template>
    </el-dialog>

    <!-- Template Preview Dialog -->
    <el-dialog v-model="previewDialogVisible" :title="previewTemplateData?.name || ''" width="650px" top="5vh">
      <div v-if="previewTemplateData" class="template-preview">
        <div class="template-preview-header">
          <el-tag size="small" type="info">{{ previewTemplateData.category }}</el-tag>
          <span style="margin-left:12px;color:#666">{{ previewTemplateData.question_count || previewTemplateData.questions?.length }} {{ $t('survey.templateQuestions') }}</span>
        </div>
        <p class="template-preview-desc">{{ previewTemplateData.description }}</p>
        <el-divider />
        <div class="template-questions-list">
          <div v-for="(q, idx) in previewTemplateData.questions" :key="idx" class="template-question-item">
            <div class="question-header">
              <span class="question-num">{{ idx + 1 }}</span>
              <span class="question-title">{{ q.title }}</span>
              <el-tag v-if="q.required" size="small" type="danger" style="margin-left:8px">{{ $t('survey.required') }}</el-tag>
              <el-tag size="small" type="info" style="margin-left:8px">{{ $t('survey.qtype_' + q.question_type) }}</el-tag>
            </div>
            <div v-if="q.description" class="question-desc">{{ q.description }}</div>
            <div v-if="q.options && q.options.length > 0" class="question-options">
              <el-tag v-for="(opt, oi) in parseOptions(q.options)" :key="oi" size="small" style="margin:2px 4px">{{ opt }}</el-tag>
            </div>
          </div>
        </div>
      </div>
      <template #footer>
        <el-button @click="previewDialogVisible = false">{{ $t('survey.backToTemplates') }}</el-button>
        <el-button type="primary" @click="applyFromPreview">{{ $t('survey.applyTemplate') }}</el-button>
      </template>
    </el-dialog>

    <!-- Apply Template Dialog (customize title/description) -->
    <el-dialog v-model="applyDialogVisible" :title="$t('survey.applyTemplate')" width="500px">
      <el-form :model="applyForm" label-width="120px">
        <el-form-item :label="$t('survey.customTitle')">
          <el-input v-model="applyForm.title" :placeholder="$t('survey.customTitlePlaceholder')" />
        </el-form-item>
        <el-form-item :label="$t('survey.customDescription')">
          <el-input v-model="applyForm.description" type="textarea" :rows="3" :placeholder="$t('survey.customDescriptionPlaceholder')" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="applyDialogVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="confirmApplyTemplate" :loading="applyingTemplate">{{ $t('survey.applyTemplate') }}</el-button>
      </template>
    </el-dialog>

    <!-- Create/Edit Survey Dialog -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? $t('survey.edit') : $t('survey.create')" width="550px">
      <el-form :model="form" label-width="120px">
        <el-form-item :label="$t('survey.surveyTitle')" required>
          <el-input v-model="form.title" :placeholder="$t('survey.titlePlaceholder')" />
        </el-form-item>
        <el-form-item :label="$t('survey.description')">
          <el-input v-model="form.description" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item :label="$t('survey.startTime')">
          <el-date-picker v-model="form.start_at" type="datetime" :placeholder="$t('survey.optional')" value-format="YYYY-MM-DDTHH:mm:ssZ" style="width:100%" />
        </el-form-item>
        <el-form-item :label="$t('survey.endTime')">
          <el-date-picker v-model="form.end_at" type="datetime" :placeholder="$t('survey.optional')" value-format="YYYY-MM-DDTHH:mm:ssZ" style="width:100%" />
        </el-form-item>
        <el-form-item :label="$t('survey.maxResponses')">
          <el-input-number v-model="form.max_responses" :min="0" :placeholder="$t('survey.zeroUnlimited')" style="width:100%" />
        </el-form-item>
        <el-form-item :label="$t('survey.allowAnonymous')">
          <el-switch v-model="form.allow_anonymous" />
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
import { useRouter } from 'vue-router'
import { surveyApi } from '@/api/survey'
import { formatDate } from '@/utils/format'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowDown, Download, Files, Star, User, Calendar, Box, FirstAidKit, Reading } from '@element-plus/icons-vue'

const router = useRouter()
const { t } = useI18n()

const surveys = ref<any[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = 20
const total = ref(0)
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(0)
const submitting = ref(false)
const downloadingTpl = ref(false)

// Template state
const templates = ref<any[]>([])
const templateDialogVisible = ref(false)
const previewDialogVisible = ref(false)
const applyDialogVisible = ref(false)
const loadingTemplates = ref(false)
const applyingTemplate = ref(false)
const selectedTemplate = ref<any>(null)
const previewTemplateData = ref<any>(null)
const applyForm = reactive({ title: '', description: '' })

const form = reactive({
  title: '',
  description: '',
  start_at: '',
  end_at: '',
  max_responses: 0,
  allow_anonymous: false,
})

function statusTagType(status: string) {
  return status === 'published' ? 'success' : status === 'closed' ? 'info' : 'warning'
}

async function loadSurveys() {
  loading.value = true
  try {
    const res = await surveyApi.getSurveys({ page: page.value, page_size: pageSize })
    if (res.code === 0) {
      surveys.value = res.data.surveys || []
      total.value = res.data.total || 0
    }
  } finally {
    loading.value = false
  }
}

function showCreateDialog() {
  isEdit.value = false
  form.title = ''
  form.description = ''
  form.start_at = ''
  form.end_at = ''
  form.max_responses = 0
  form.allow_anonymous = false
  dialogVisible.value = true
}

function editSurvey(row: any) {
  isEdit.value = true
  editId.value = row.id
  form.title = row.title
  form.description = row.description
  form.start_at = row.start_at || ''
  form.end_at = row.end_at || ''
  form.max_responses = row.max_responses || 0
  form.allow_anonymous = row.allow_anonymous || false
  dialogVisible.value = true
}

async function submitForm() {
  if (!form.title) {
    ElMessage.warning(t('survey.titleRequired'))
    return
  }
  submitting.value = true
  try {
    const data = { ...form }
    if (isEdit.value) {
      await surveyApi.updateSurvey(editId.value, data)
      ElMessage.success(t('survey.updateSuccess'))
    } else {
      await surveyApi.createSurvey(data)
      ElMessage.success(t('survey.createSuccess'))
    }
    dialogVisible.value = false
    loadSurveys()
  } catch {
    ElMessage.error(t('common.operationFailed'))
  } finally {
    submitting.value = false
  }
}

async function publishSurvey(id: number) {
  try {
    await surveyApi.publishSurvey(id)
    ElMessage.success(t('survey.publishSuccess'))
    loadSurveys()
  } catch {
    ElMessage.error(t('common.operationFailed'))
  }
}

async function closeSurvey(id: number) {
  try {
    await surveyApi.closeSurvey(id)
    ElMessage.success(t('survey.closeSuccess'))
    loadSurveys()
  } catch {
    ElMessage.error(t('common.operationFailed'))
  }
}

async function confirmDelete(row: any) {
  try {
    await ElMessageBox.confirm(t('survey.deleteConfirm'), t('common.confirm'), { type: 'warning' })
    await surveyApi.deleteSurvey(row.id)
    ElMessage.success(t('common.deleteSuccess'))
    loadSurveys()
  } catch {
    // cancelled
  }
}

async function exportStats(id: number) {
  try {
    const res = await surveyApi.exportSurveyStats(id)
    const blob = new Blob([res as any], { type: 'text/csv' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `问卷统计_${id}.csv`
    a.click()
    URL.revokeObjectURL(url)
  } catch {
    ElMessage.error(t('common.operationFailed'))
  }
}

function editSurveyQuestions(row: any) {
  router.push(`/admin/surveys/${row.id}/edit`)
}
function goEditQuestions(row: any) { editSurveyQuestions(row) }
function goStats(row: any) {
  router.push(`/admin/surveys/${row.id}/stats`)
}

async function downloadTemplate() {
  downloadingTpl.value = true
  try {
    const res = await surveyApi.downloadImportTemplate()
    const blob = new Blob([res as any], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = '问卷导入模板.xlsx'
    a.click()
    URL.revokeObjectURL(url)
    ElMessage.success(t('survey.templateDownloaded'))
  } catch {
    ElMessage.error(t('common.operationFailed'))
  } finally {
    downloadingTpl.value = false
  }
}

// Template functions
async function openTemplateDialog() {
  templateDialogVisible.value = true
  selectedTemplate.value = null
  loadingTemplates.value = true
  try {
    const res = await surveyApi.getSurveyTemplates()
    if (res.code === 0) {
      templates.value = res.data.templates || []
    }
  } catch {
    ElMessage.error(t('common.operationFailed'))
  } finally {
    loadingTemplates.value = false
  }
}

function selectTemplate(tpl: any) {
  selectedTemplate.value = tpl
}

async function previewSelectedTemplate() {
  if (!selectedTemplate.value) return
  try {
    const res = await surveyApi.getSurveyTemplate(selectedTemplate.value.id)
    if (res.code === 0) {
      previewTemplateData.value = res.data.template
      previewDialogVisible.value = true
    }
  } catch {
    ElMessage.error(t('common.operationFailed'))
  }
}

function parseOptions(options: string | string[]): string[] {
  if (Array.isArray(options)) return options
  if (typeof options === 'string') {
    try { return JSON.parse(options) } catch { return [] }
  }
  return []
}

function applySelectedTemplate() {
  if (!selectedTemplate.value) return
  applyForm.title = ''
  applyForm.description = ''
  applyDialogVisible.value = true
}

function applyFromPreview() {
  previewDialogVisible.value = false
  applySelectedTemplate()
}

async function confirmApplyTemplate() {
  if (!selectedTemplate.value) return
  applyingTemplate.value = true
  try {
    await surveyApi.applySurveyTemplate(selectedTemplate.value.id, {
      title: applyForm.title || undefined,
      description: applyForm.description || undefined,
    })
    ElMessage.success(t('survey.templateApplied'))
    applyDialogVisible.value = false
    templateDialogVisible.value = false
    loadSurveys()
  } catch {
    ElMessage.error(t('common.operationFailed'))
  } finally {
    applyingTemplate.value = false
  }
}

onMounted(loadSurveys)
</script>

<style scoped>
.card-header { display: flex; align-items: center; justify-content: space-between; }
.pagination { margin-top: 16px; display: flex; justify-content: center; }

/* Template grid */
.template-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 16px;
  max-height: 500px;
  overflow-y: auto;
  padding: 4px;
}
.template-card {
  border: 1px solid var(--glass-border, rgba(255, 255, 255, 0.15));
  border-radius: 8px;
  padding: 16px;
  cursor: pointer;
  transition: all 0.2s ease;
  background: var(--glass-bg, rgba(255, 255, 255, 0.06));
  backdrop-filter: blur(var(--glass-blur, 20px));
}
.template-card:hover {
  border-color: var(--color-primary, #e63946);
  box-shadow: 0 2px 12px rgba(230, 57, 70, 0.15);
}
.template-card.selected {
  border-color: var(--color-primary, #e63946);
  background: rgba(230, 57, 70, 0.15);
}
.template-card-header {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  margin-bottom: 10px;
}
.template-icon {
  color: var(--color-primary, #e63946);
  flex-shrink: 0;
}
.template-info { flex: 1; min-width: 0; }
.template-name {
  font-size: 15px;
  font-weight: 600;
  margin-bottom: 6px;
  color: var(--text-color, #ffffff);
}
.template-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.template-questions {
  font-size: 12px;
  color: var(--text-color-secondary, #cccccc);
}
.template-desc {
  font-size: 13px;
  color: var(--text-color-secondary, #cccccc);
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

/* Template preview */
.template-preview-header {
  display: flex;
  align-items: center;
  margin-bottom: 12px;
}
.template-preview-desc {
  color: var(--text-color-secondary, #cccccc);
  margin-bottom: 8px;
}
.template-questions-list {
  max-height: 400px;
  overflow-y: auto;
}
.template-question-item {
  padding: 12px 0;
  border-bottom: 1px solid var(--border-color-light, rgba(255, 255, 255, 0.12));
}
.template-question-item:last-child { border-bottom: none; }
.question-header {
  display: flex;
  align-items: center;
  margin-bottom: 6px;
}
.question-num {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: var(--color-primary, #e63946);
  color: #fff;
  font-size: 12px;
  font-weight: 600;
  margin-right: 8px;
  flex-shrink: 0;
}
.question-title {
  font-size: 14px;
  font-weight: 500;
  color: var(--text-color, #ffffff);
}
.question-desc {
  font-size: 12px;
  color: var(--text-color-secondary, #cccccc);
  margin-left: 32px;
  margin-bottom: 6px;
}
.question-options {
  margin-left: 32px;
  display: flex;
  flex-wrap: wrap;
}
</style>
