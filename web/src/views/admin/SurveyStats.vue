<template>
  <div class="survey-stats">
    <el-card>
      <template #header>
        <div class="card-header">
          <div>
            <el-button @click="router.push('/admin/surveys')" style="margin-right:12px">
              <el-icon><ArrowLeft /></el-icon>
            </el-button>
            <h3 style="margin:0;display:inline">{{ survey?.title || '' }} - {{ $t('survey.stats') }}</h3>
          </div>
          <el-button type="primary" size="small" @click="exportCsv">{{ $t('survey.export') }}</el-button>
        </div>
      </template>

      <div v-loading="loading">
        <div class="stats-summary">
          <el-statistic :title="$t('survey.totalResponses')" :value="totalResponses" />
          <el-statistic :title="$t('survey.totalQuestions')" :value="questions.length" style="margin-left:40px" />
        </div>

        <div v-if="questions.length === 0" style="text-align:center;padding:40px">
          <el-empty :description="$t('survey.noQuestions')" />
        </div>

        <div v-else class="stats-list">
          <el-card v-for="(qs, idx) in questions" :key="qs.question.id" class="stat-card" shadow="never">
            <div class="stat-header">
              <span class="stat-index">{{ idx + 1 }}</span>
              <el-tag size="small" style="margin-right:8px">{{ $t('survey.qtype_' + qs.question.question_type) }}</el-tag>
              <span class="stat-title">{{ qs.question.title }}</span>
              <el-tag v-if="qs.question.required" type="danger" size="small" style="margin-left:8px">{{ $t('survey.required') }}</el-tag>
            </div>
            <div class="stat-count">{{ $t('survey.answers') }}: {{ qs.total_answers }}</div>

            <!-- Bar chart for choice questions -->
            <div v-if="isChoiceType(qs.question.question_type)" class="stat-bars">
              <div v-for="(count, label) in qs.answer_counts" :key="label" class="bar-row">
                <span class="bar-label">{{ label }}</span>
                <div class="bar-track">
                  <div class="bar-fill" :style="{ width: barWidth(count, qs.total_answers) }"></div>
                </div>
                <span class="bar-count">{{ count }}</span>
              </div>
            </div>

            <!-- Text answers summary -->
            <div v-else-if="qs.question.question_type === 'text'" class="stat-text">
              <div v-for="(val, key) in qs.answer_counts" :key="key" class="text-answer">
                {{ val || key }}
              </div>
              <div v-if="qs.total_answers === 0" style="color:#999">{{ $t('survey.noAnswers') }}</div>
            </div>

            <!-- Rating average -->
            <div v-else-if="qs.question.question_type === 'rating'" class="stat-rating">
              <div v-for="(count, label) in qs.answer_counts" :key="label" class="bar-row">
                <span class="bar-label">{{ label }}★</span>
                <div class="bar-track">
                  <div class="bar-fill" :style="{ width: barWidth(count, qs.total_answers) }"></div>
                </div>
                <span class="bar-count">{{ count }}</span>
              </div>
            </div>

            <!-- Date answers -->
            <div v-else class="stat-text">
              <div v-for="(val, key) in qs.answer_counts" :key="key">{{ key }}: {{ val }}</div>
              <div v-if="qs.total_answers === 0" style="color:#999">{{ $t('survey.noAnswers') }}</div>
            </div>
          </el-card>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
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
const totalResponses = ref(0)
const loading = ref(false)

function isChoiceType(type: string) {
  return type === 'single_choice' || type === 'multi_choice'
}

function barWidth(count: number, total: number) {
  if (total === 0) return '0%'
  return Math.max(2, (count / total) * 100) + '%'
}

async function loadStats() {
  loading.value = true
  try {
    const res = await surveyApi.getSurveyStats(surveyId)
    if (res.code === 0) {
      survey.value = res.data.survey
      totalResponses.value = res.data.total_responses || 0
      questions.value = res.data.questions || []
    }
  } finally {
    loading.value = false
  }
}

async function exportCsv() {
  try {
    const res = await surveyApi.exportSurveyStats(surveyId)
    const blob = new Blob([res as any], { type: 'text/csv' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `问卷统计_${surveyId}.csv`
    a.click()
    URL.revokeObjectURL(url)
  } catch {
    ElMessage.error(t('common.operationFailed'))
  }
}

onMounted(loadStats)
</script>

<style scoped>
.card-header { display: flex; align-items: center; justify-content: space-between; }
.stats-summary { display: flex; margin-bottom: 24px; }
.stats-list { display: flex; flex-direction: column; gap: 16px; }
.stat-card { border: 1px solid var(--glass-border, rgba(255, 255, 255, 0.15)); border-radius: var(--radius, 8px); background: var(--glass-bg, rgba(255, 255, 255, 0.06)); backdrop-filter: blur(var(--glass-blur, 20px)); }
.stat-header { display: flex; align-items: center; gap: 8px; margin-bottom: 8px; }
.stat-index { font-weight: bold; color: var(--color-primary, #e63946); min-width: 24px; }
.stat-title { font-weight: 500; color: var(--text-color, #ffffff); }
.stat-count { color: var(--text-color-secondary, #cccccc); font-size: 13px; margin-bottom: 12px; }
.stat-bars, .stat-rating { display: flex; flex-direction: column; gap: 6px; }
.bar-row { display: flex; align-items: center; gap: 8px; }
.bar-label { min-width: 80px; font-size: 13px; text-align: right; }
.bar-track { flex: 1; height: 20px; background: rgba(255, 255, 255, 0.08); border-radius: 4px; overflow: hidden; }
.bar-fill { height: 100%; background: var(--color-primary, #e63946); border-radius: 4px; transition: width 0.3s; }
.bar-count { min-width: 30px; font-size: 13px; }
.stat-text { display: flex; flex-direction: column; gap: 4px; }
.text-answer { padding: 4px 8px; background: rgba(255, 255, 255, 0.06); border: 1px solid var(--glass-border, rgba(255, 255, 255, 0.15)); border-radius: 4px; font-size: 13px; color: var(--text-color, #ffffff); }
</style>
