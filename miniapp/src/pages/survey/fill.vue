<template>
  <view class="bk-page">
    <view v-if="questions.length > 0" class="question-list">
      <view v-for="(q, idx) in questions" :key="q.id" class="bk-card question-card">
        <view class="question-header">
          <text class="question-num">{{ idx + 1 }}.</text>
          <text class="question-title">{{ q.title }}</text>
          <text v-if="q.required" class="bk-tag bk-tag-error" style="margin-left: 12rpx;">必填</text>
        </view>
        <text v-if="q.description" class="question-desc">{{ q.description }}</text>

        <!-- 文本题 -->
        <view v-if="q.question_type === 'text'" class="answer-area">
          <textarea
            class="bk-input answer-input"
            v-model="answers[q.id]"
            placeholder="请输入您的回答"
            placeholder-style="color: #666"
            :maxlength="500"
          />
        </view>

        <!-- 单选题 -->
        <view v-else-if="q.question_type === 'single'" class="answer-area">
          <view
            v-for="(opt, optIdx) in parseOptions(q.options)"
            :key="optIdx"
            :class="['option-item', answers[q.id] === opt ? 'option-selected' : '']"
            @click="answers[q.id] = opt"
          >
            <view class="option-radio">
              <view v-if="answers[q.id] === opt" class="option-radio-inner"></view>
            </view>
            <text class="option-text">{{ opt }}</text>
          </view>
        </view>

        <!-- 多选题 -->
        <view v-else-if="q.question_type === 'multiple'" class="answer-area">
          <view
            v-for="(opt, optIdx) in parseOptions(q.options)"
            :key="optIdx"
            :class="['option-item', isMultiSelected(q.id, opt) ? 'option-selected' : '']"
            @click="toggleMulti(q.id, opt)"
          >
            <view class="option-checkbox">
              <text v-if="isMultiSelected(q.id, opt)" class="check-mark">&#10003;</text>
            </view>
            <text class="option-text">{{ opt }}</text>
          </view>
        </view>

        <!-- 评分题 -->
        <view v-else-if="q.question_type === 'rating'" class="answer-area rating-area">
          <view
            v-for="star in 5"
            :key="star"
            :class="['star', Number(answers[q.id]) >= star ? 'star-active' : '']"
            @click="answers[q.id] = String(star)"
          >
            &#9733;
          </view>
        </view>
      </view>
    </view>

    <!-- 提交按钮 -->
    <view v-if="questions.length > 0" class="submit-area">
      <button class="bk-btn-primary submit-btn" @click="handleSubmit" :loading="submitting">
        提交问卷
      </button>
    </view>

    <view v-if="loading" class="bk-loading">
      <text>加载中...</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { surveyApi, type Question } from '@/api/survey'

const surveyId = ref(0)
const questions = ref<Question[]>([])
const answers = ref<Record<number, string>>({})
const loading = ref(false)
const submitting = ref(false)

function parseOptions(optionsStr: string): string[] {
  try {
    const parsed = JSON.parse(optionsStr)
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return optionsStr.split('\n').filter(Boolean)
  }
}

function isMultiSelected(qId: number, opt: string): boolean {
  const val = answers.value[qId] || ''
  try {
    const arr: string[] = JSON.parse(val)
    return arr.includes(opt)
  } catch {
    return false
  }
}

function toggleMulti(qId: number, opt: string) {
  let arr: string[] = []
  try {
    arr = JSON.parse(answers.value[qId] || '[]')
  } catch {
    arr = []
  }
  const idx = arr.indexOf(opt)
  if (idx >= 0) {
    arr.splice(idx, 1)
  } else {
    arr.push(opt)
  }
  answers.value[qId] = JSON.stringify(arr)
}

async function loadQuestions() {
  loading.value = true
  try {
    const detail = await surveyApi.getDetail(surveyId.value)
    questions.value = detail.questions || []
  } catch {
    // handled
  } finally {
    loading.value = false
  }
}

async function handleSubmit() {
  // Validate required questions
  for (const q of questions.value) {
    if (q.required && !answers.value[q.id]) {
      uni.showToast({ title: `请回答: ${q.title}`, icon: 'none' })
      return
    }
  }

  submitting.value = true
  try {
    const answerList = questions.value.map((q) => ({
      question_id: q.id,
      answer_text: answers.value[q.id] || '',
      answer_value: answers.value[q.id] || '',
    }))
    await surveyApi.submit({ survey_id: surveyId.value, answers: answerList })
    uni.showToast({ title: '提交成功', icon: 'success' })
    setTimeout(() => {
      uni.navigateBack()
    }, 1500)
  } catch {
    // handled
  } finally {
    submitting.value = false
  }
}

onLoad((query) => {
  surveyId.value = Number(query?.id || 0)
  if (query?.title) {
    uni.setNavigationBarTitle({ title: decodeURIComponent(query.title) })
  }
  loadQuestions()
})
</script>

<style scoped>
.question-list {
  display: flex;
  flex-direction: column;
  gap: 16rpx;
}

.question-card {
  padding: 28rpx 32rpx;
}

.question-header {
  display: flex;
  align-items: center;
  margin-bottom: 12rpx;
}

.question-num {
  font-size: 30rpx;
  font-weight: 700;
  color: #e63946;
  margin-right: 8rpx;
}

.question-title {
  font-size: 28rpx;
  color: #f0f0f0;
  font-weight: 500;
  flex: 1;
}

.question-desc {
  display: block;
  font-size: 24rpx;
  color: #aaaaaa;
  margin-bottom: 16rpx;
}

.answer-area {
  margin-top: 16rpx;
}

.answer-input {
  min-height: 160rpx;
}

.option-item {
  display: flex;
  align-items: center;
  padding: 16rpx 0;
}

.option-radio {
  width: 36rpx;
  height: 36rpx;
  border-radius: 50%;
  border: 2rpx solid #666;
  margin-right: 16rpx;
  display: flex;
  align-items: center;
  justify-content: center;
}

.option-radio-inner {
  width: 20rpx;
  height: 20rpx;
  border-radius: 50%;
  background: #e63946;
}

.option-checkbox {
  width: 36rpx;
  height: 36rpx;
  border-radius: 8rpx;
  border: 2rpx solid #666;
  margin-right: 16rpx;
  display: flex;
  align-items: center;
  justify-content: center;
}

.check-mark {
  color: #e63946;
  font-size: 24rpx;
  font-weight: 700;
}

.option-selected {
  opacity: 1;
}

.option-text {
  font-size: 28rpx;
  color: #f0f0f0;
}

.rating-area {
  display: flex;
  gap: 16rpx;
}

.star {
  font-size: 52rpx;
  color: #444;
}

.star-active {
  color: #e63946;
}

.submit-area {
  margin-top: 48rpx;
  padding-bottom: 60rpx;
}

.submit-btn {
  width: 100%;
  height: 96rpx;
  line-height: 96rpx;
  font-size: 32rpx;
}
</style>
