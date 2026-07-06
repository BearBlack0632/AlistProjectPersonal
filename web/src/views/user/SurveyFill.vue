<template>
  <div class="survey-fill-page">
    <el-card v-loading="loading">
      <template #header>
        <div class="card-header">
          <div>
            <el-button @click="router.push('/surveys')" style="margin-right:12px">
              <el-icon><ArrowLeft /></el-icon>
            </el-button>
            <h3 style="margin:0;display:inline">{{ survey?.title }}</h3>
          </div>
        </div>
        <p v-if="survey?.description" style="margin:8px 0 0;color:var(--text-color-secondary,#cccccc)">{{ survey.description }}</p>
      </template>

      <div v-if="questions.length === 0 && !loading" style="text-align:center;padding:40px">
        <el-empty :description="$t('survey.noQuestions')" />
      </div>

      <el-form v-else label-position="top" class="survey-form">
        <div v-for="(q, idx) in questions" :key="q.id" class="form-question">
          <div class="q-header">
            <span class="q-index">{{ idx + 1 }}</span>
            <span class="q-title">{{ q.title }}</span>
            <el-tag v-if="q.required" type="danger" size="small">{{ $t('survey.required') }}</el-tag>
            <el-tag size="small" style="margin-left:4px">{{ $t('survey.qtype_' + q.question_type) }}</el-tag>
          </div>
          <p v-if="q.description" class="q-desc">{{ q.description }}</p>

          <!-- Single choice -->
          <el-radio-group v-if="q.question_type === 'single_choice'" v-model="answers[q.id]">
            <el-radio v-for="opt in parseOptions(q.options)" :key="opt" :value="opt">{{ opt }}</el-radio>
          </el-radio-group>

          <!-- Multi choice -->
          <el-checkbox-group v-if="q.question_type === 'multi_choice'" v-model="multiAnswers[q.id]">
            <el-checkbox v-for="opt in parseOptions(q.options)" :key="opt" :label="opt" :value="opt" />
          </el-checkbox-group>

          <!-- Text -->
          <el-input v-if="q.question_type === 'text'" v-model="answers[q.id]" type="textarea" :rows="3" :placeholder="$t('survey.textPlaceholder')" />

          <!-- Rating -->
          <el-rate v-if="q.question_type === 'rating'" v-model="ratingAnswers[q.id]" :max="5" show-text :texts="['1','2','3','4','5']" />

          <!-- Date -->
          <el-date-picker v-if="q.question_type === 'date'" v-model="answers[q.id]" type="date" :placeholder="$t('survey.selectDate')" value-format="YYYY-MM-DD" style="width:100%" />
        </div>

        <div class="submit-area">
          <el-button type="primary" size="large" @click="submitSurvey" :loading="submitting" :disabled="!survey">
            {{ $t('survey.submit') }}
          </el-button>
        </div>
      </el-form>
    </el-card>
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
const submitting = ref(false)

const answers = reactive<Record<number, string>>({})
const multiAnswers = reactive<Record<number, string[]>>({})
const ratingAnswers = reactive<Record<number, number>>({})

function parseOptions(opts: string): string[] {
  try { return JSON.parse(opts) } catch { return [] }
}

async function loadSurvey() {
  loading.value = true
  try {
    const res = await surveyApi.getSurveyDetail(surveyId)
    if (res.code === 0) {
      survey.value = res.data.survey
      questions.value = res.data.questions || []
    } else {
      ElMessage.error(res.msg || t('common.operationFailed'))
      router.push('/surveys')
    }
  } finally {
    loading.value = false
  }
}

async function submitSurvey() {
  // Validate required questions
  for (const q of questions.value) {
    if (q.required) {
      if (q.question_type === 'multi_choice') {
        if (!multiAnswers[q.id] || multiAnswers[q.id].length === 0) {
          ElMessage.warning(t('survey.requiredWarning', { title: q.title }))
          return
        }
      } else if (q.question_type === 'rating') {
        if (!ratingAnswers[q.id]) {
          ElMessage.warning(t('survey.requiredWarning', { title: q.title }))
          return
        }
      } else {
        if (!answers[q.id]) {
          ElMessage.warning(t('survey.requiredWarning', { title: q.title }))
          return
        }
      }
    }
  }

  submitting.value = true
  try {
    const answerList: any[] = []
    for (const q of questions.value) {
      if (q.question_type === 'multi_choice') {
        const vals = multiAnswers[q.id] || []
        answerList.push({
          question_id: q.id,
          answer_text: vals.join(', '),
          answer_value: JSON.stringify(vals),
        })
      } else if (q.question_type === 'rating') {
        answerList.push({
          question_id: q.id,
          answer_text: String(ratingAnswers[q.id] || ''),
          answer_value: String(ratingAnswers[q.id] || 0),
        })
      } else {
        answerList.push({
          question_id: q.id,
          answer_text: answers[q.id] || '',
          answer_value: '',
        })
      }
    }

    await surveyApi.submitSurvey({
      survey_id: surveyId,
      answers: answerList,
    })
    ElMessage.success(t('survey.submitSuccess'))
    router.push('/surveys')
  } catch {
    ElMessage.error(t('common.operationFailed'))
  } finally {
    submitting.value = false
  }
}

onMounted(loadSurvey)
</script>

<style scoped>
.card-header { display: flex; align-items: center; }
.survey-form { max-width: 700px; margin: 0 auto; }
.form-question { padding: 20px 0; border-bottom: 1px solid var(--border-color-light, rgba(255, 255, 255, 0.12)); }
.q-header { display: flex; align-items: center; gap: 8px; margin-bottom: 8px; }
.q-index { font-weight: bold; color: var(--color-primary, #e63946); font-size: 16px; }
.q-title { font-weight: 500; font-size: 15px; color: var(--text-color, #ffffff); }
.q-desc { color: var(--text-color-secondary, #cccccc); font-size: 13px; margin: 0 0 12px; }
.submit-area { text-align: center; padding: 24px 0; }
</style>
