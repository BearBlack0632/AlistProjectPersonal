<template>
  <view class="bk-page">
    <!-- 提交反馈表单 -->
    <view class="section">
      <text class="section-title">提交反馈</text>
      <view class="form-item">
        <text class="form-label">分类</text>
        <picker :range="categories" @change="onCategoryChange">
          <view class="bk-input picker-input">
            {{ form.category || '请选择分类' }}
          </view>
        </picker>
      </view>
      <view class="form-item">
        <text class="form-label">标题</text>
        <input class="bk-input" v-model="form.title" placeholder="简要描述问题" placeholder-style="color: #666" />
      </view>
      <view class="form-item">
        <text class="form-label">详细描述</text>
        <textarea
          class="bk-input desc-input"
          v-model="form.description"
          placeholder="请详细描述您遇到的问题或建议"
          placeholder-style="color: #666"
          :maxlength="1000"
        />
      </view>
      <button class="bk-btn-primary submit-btn" @click="handleSubmit" :loading="submitting">
        提交反馈
      </button>
    </view>

    <view class="bk-divider"></view>

    <!-- 历史反馈 -->
    <view class="section">
      <text class="section-title">我的反馈</text>
      <view v-if="feedbacks.length > 0" class="feedback-list">
        <view v-for="fb in feedbacks" :key="fb.id" class="bk-card feedback-card">
          <view class="feedback-header">
            <text class="feedback-title">{{ fb.title }}</text>
            <text :class="['bk-tag', fbStatusClass(fb.status)]">{{ fbStatusText(fb.status) }}</text>
          </view>
          <text class="feedback-category bk-text-muted">{{ fb.category }}</text>
          <text class="feedback-desc">{{ fb.description }}</text>
          <view v-if="fb.admin_reply" class="admin-reply">
            <text class="reply-label">管理员回复:</text>
            <text class="reply-text">{{ fb.admin_reply }}</text>
          </view>
          <text class="feedback-time bk-text-muted">{{ formatDate(fb.created_at) }}</text>
        </view>
      </view>
      <view v-else class="bk-empty">
        <text>暂无反馈记录</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { feedbackApi, type Feedback } from '@/api/feedback'

const categories = ['功能建议', 'Bug 报告', '使用问题', '其他']
const form = ref({ category: '', title: '', description: '' })
const feedbacks = ref<Feedback[]>([])
const submitting = ref(false)

function onCategoryChange(e: any) {
  form.value.category = categories[Number(e.detail.value)]
}

async function handleSubmit() {
  if (!form.value.category || !form.value.title || !form.value.description) {
    uni.showToast({ title: '请填写完整信息', icon: 'none' })
    return
  }
  submitting.value = true
  try {
    await feedbackApi.create(form.value)
    uni.showToast({ title: '提交成功', icon: 'success' })
    form.value = { category: '', title: '', description: '' }
    loadFeedbacks()
  } catch {
    // handled
  } finally {
    submitting.value = false
  }
}

async function loadFeedbacks() {
  try {
    feedbacks.value = await feedbackApi.myFeedbacks()
  } catch {
    // handled
  }
}

function fbStatusClass(status: string) {
  const map: Record<string, string> = {
    pending: 'bk-tag-warning',
    processing: 'bk-tag-info',
    resolved: 'bk-tag-success',
    closed: 'bk-tag-error',
  }
  return map[status] || 'bk-tag-info'
}

function fbStatusText(status: string) {
  const map: Record<string, string> = {
    pending: '待处理',
    processing: '处理中',
    resolved: '已解决',
    closed: '已关闭',
  }
  return map[status] || status
}

function formatDate(dateStr: string) {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

onShow(() => {
  loadFeedbacks()
})
</script>

<style scoped>
.section {
  margin-bottom: 24rpx;
}

.section-title {
  display: block;
  font-size: 32rpx;
  font-weight: 600;
  color: #f0f0f0;
  margin-bottom: 24rpx;
}

.form-item {
  margin-bottom: 24rpx;
}

.form-label {
  display: block;
  font-size: 26rpx;
  color: #aaaaaa;
  margin-bottom: 8rpx;
}

.picker-input {
  color: #f0f0f0;
}

.desc-input {
  min-height: 200rpx;
}

.submit-btn {
  width: 100%;
  height: 88rpx;
  line-height: 88rpx;
  font-size: 30rpx;
}

.feedback-list {
  display: flex;
  flex-direction: column;
  gap: 16rpx;
}

.feedback-card {
  padding: 24rpx 28rpx;
}

.feedback-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8rpx;
}

.feedback-title {
  font-size: 28rpx;
  font-weight: 600;
  color: #f0f0f0;
  flex: 1;
}

.feedback-category {
  display: block;
  font-size: 22rpx;
  margin-bottom: 8rpx;
}

.feedback-desc {
  display: block;
  font-size: 26rpx;
  color: #aaaaaa;
  margin-bottom: 12rpx;
}

.admin-reply {
  background: rgba(230, 57, 70, 0.08);
  border-radius: 12rpx;
  padding: 16rpx 20rpx;
  margin-bottom: 12rpx;
}

.reply-label {
  display: block;
  font-size: 22rpx;
  color: #e63946;
  margin-bottom: 4rpx;
  font-weight: 500;
}

.reply-text {
  display: block;
  font-size: 26rpx;
  color: #f0f0f0;
}

.feedback-time {
  font-size: 22rpx;
}
</style>
