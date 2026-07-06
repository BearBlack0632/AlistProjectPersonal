<template>
  <div class="survey-list-page">
    <el-card>
      <template #header>
        <h3 style="margin:0">{{ $t('survey.availableSurveys') }}</h3>
      </template>

      <div v-loading="loading">
        <div v-if="surveys.length === 0" style="text-align:center;padding:40px">
          <el-empty :description="$t('survey.noSurveysAvailable')" />
        </div>

        <el-row :gutter="16" v-else>
          <el-col :xs="24" :sm="12" :md="8" v-for="sv in surveys" :key="sv.id" style="margin-bottom:16px">
            <el-card shadow="hover" class="survey-card" @click="goFill(sv)">
              <div class="survey-card-header">
                <h4>{{ sv.title }}</h4>
                <el-tag v-if="sv.already_submitted" type="success" size="small">{{ $t('survey.submitted') }}</el-tag>
              </div>
              <p class="survey-desc">{{ sv.description || $t('survey.noDescription') }}</p>
              <div class="survey-meta">
                <span v-if="sv.end_at">
                  <el-icon><Clock /></el-icon>
                  {{ $t('survey.deadline') }}: {{ formatDate(sv.end_at) }}
                </span>
                <span>
                  {{ $t('survey.responses') }}: {{ sv.response_count ?? 0 }}
                  <template v-if="sv.max_responses > 0">/ {{ sv.max_responses }}</template>
                </span>
              </div>
              <el-button type="primary" :disabled="sv.already_submitted" style="margin-top:12px;width:100%">
                {{ sv.already_submitted ? $t('survey.alreadySubmitted') : $t('survey.fillNow') }}
              </el-button>
            </el-card>
          </el-col>
        </el-row>
      </div>
    </el-card>

    <!-- My Responses Section -->
    <el-card style="margin-top:20px" v-if="myResponses.length > 0">
      <template #header>
        <h3 style="margin:0">{{ $t('survey.myResponses') }}</h3>
      </template>
      <el-table :data="myResponses" stripe>
        <el-table-column prop="survey_title" :label="$t('survey.surveyTitle')" />
        <el-table-column prop="submitted_at" :label="$t('survey.submittedAt')" width="180">
          <template #default="{ row }">{{ formatDate(row.submitted_at) }}</template>
        </el-table-column>
        <el-table-column prop="survey_status" :label="$t('survey.status')" width="120">
          <template #default="{ row }">
            <el-tag :type="row.survey_status === 'published' ? 'success' : 'info'" size="small">
              {{ $t('survey.status_' + row.survey_status) }}
            </el-tag>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { surveyApi } from '@/api/survey'
import { formatDate } from '@/utils/format'
import { useI18n } from 'vue-i18n'
import { Clock } from '@element-plus/icons-vue'

const router = useRouter()
const { t } = useI18n()

const surveys = ref<any[]>([])
const myResponses = ref<any[]>([])
const loading = ref(false)

async function loadData() {
  loading.value = true
  try {
    const [surveysRes, responsesRes] = await Promise.all([
      surveyApi.getAvailableSurveys(),
      surveyApi.getMyResponses(),
    ])
    if (surveysRes.code === 0) surveys.value = surveysRes.data || []
    if (responsesRes.code === 0) myResponses.value = responsesRes.data || []
  } finally {
    loading.value = false
  }
}

function goFill(sv: any) {
  if (!sv.already_submitted) {
    router.push(`/surveys/${sv.id}/fill`)
  }
}

onMounted(loadData)
</script>

<style scoped>
.survey-card { cursor: pointer; transition: transform 0.2s; }
.survey-card:hover { transform: translateY(-2px); }
.survey-card-header { display: flex; align-items: center; justify-content: space-between; }
.survey-card-header h4 { margin: 0; flex: 1; }
.survey-desc { color: var(--text-color-secondary, #cccccc); font-size: 13px; margin: 8px 0; min-height: 20px; }
.survey-meta { display: flex; gap: 16px; font-size: 12px; color: var(--text-color-secondary, #cccccc); align-items: center; }
.survey-meta .el-icon { vertical-align: middle; }
</style>
