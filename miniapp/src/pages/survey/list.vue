<template>
  <view class="bk-page">
    <view v-if="surveys.length > 0" class="survey-list">
      <view
        v-for="survey in surveys"
        :key="survey.id"
        class="bk-card survey-card"
        @click="openSurvey(survey)"
      >
        <view class="survey-header">
          <text class="survey-title">{{ survey.title }}</text>
          <text :class="['bk-tag', statusClass(survey.status)]">{{ statusText(survey.status) }}</text>
        </view>
        <text class="survey-desc">{{ survey.description || '暂无描述' }}</text>
        <text class="survey-meta bk-text-muted">
          创建于 {{ formatDate(survey.created_at) }}
        </text>
      </view>
    </view>

    <view v-else-if="!loading" class="bk-empty">
      <text class="bk-empty-icon">&#128203;</text>
      <text>暂无可用问卷</text>
    </view>

    <view v-if="loading" class="bk-loading">
      <text>加载中...</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { surveyApi, type Survey } from '@/api/survey'

const surveys = ref<Survey[]>([])
const loading = ref(false)

async function loadSurveys() {
  loading.value = true
  try {
    surveys.value = await surveyApi.list()
  } catch {
    // handled
  } finally {
    loading.value = false
  }
}

function openSurvey(survey: Survey) {
  if (survey.status !== 'published') {
    uni.showToast({ title: '该问卷已关闭', icon: 'none' })
    return
  }
  uni.navigateTo({
    url: `/pages/survey/fill?id=${survey.id}&title=${encodeURIComponent(survey.title)}`,
  })
}

function statusClass(status: string) {
  const map: Record<string, string> = {
    draft: 'bk-tag-info',
    published: 'bk-tag-success',
    closed: 'bk-tag-error',
  }
  return map[status] || 'bk-tag-info'
}

function statusText(status: string) {
  const map: Record<string, string> = {
    draft: '草稿',
    published: '进行中',
    closed: '已截止',
  }
  return map[status] || status
}

function formatDate(dateStr: string) {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

onShow(() => {
  loadSurveys()
})
</script>

<style scoped>
.survey-list {
  display: flex;
  flex-direction: column;
  gap: 16rpx;
}

.survey-card {
  padding: 28rpx 32rpx;
}

.survey-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12rpx;
}

.survey-title {
  font-size: 30rpx;
  font-weight: 600;
  color: #f0f0f0;
  flex: 1;
}

.survey-desc {
  display: block;
  font-size: 26rpx;
  color: #aaaaaa;
  margin-bottom: 12rpx;
}

.survey-meta {
  font-size: 22rpx;
}
</style>
