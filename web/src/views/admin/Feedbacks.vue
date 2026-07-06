<template>
  <div class="feedbacks-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ $t('feedback.adminTitle') }}</span>
          <div class="header-actions">
            <el-select v-model="filterCategory" :placeholder="$t('feedback.filterCategory')" clearable size="small" style="width:140px" @change="loadFeedbacks">
              <el-option :label="$t('feedback.catBug')" value="bug" />
              <el-option :label="$t('feedback.catFeature')" value="feature" />
              <el-option :label="$t('feedback.catOther')" value="other" />
            </el-select>
            <el-select v-model="filterStatus" :placeholder="$t('feedback.filterStatus')" clearable size="small" style="width:140px" @change="loadFeedbacks">
              <el-option :label="$t('feedback.statusOpen')" value="open" />
              <el-option :label="$t('feedback.statusInProgress')" value="in_progress" />
              <el-option :label="$t('feedback.statusResolved')" value="resolved" />
              <el-option :label="$t('feedback.statusClosed')" value="closed" />
            </el-select>
          </div>
        </div>
      </template>

      <el-table :data="feedbacks" v-loading="loading" stripe>
        <el-table-column :label="$t('feedback.category')" width="120">
          <template #default="{ row }">
            <el-tag :type="categoryTagType(row.category)" size="small" effect="plain">
              {{ categoryLabel(row.category) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="$t('feedback.titleLabel')" min-width="200">
          <template #default="{ row }">
            <span class="title-link" @click="openDetail(row)">{{ row.title }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="$t('feedback.user')" width="120" prop="username" />
        <el-table-column :label="$t('feedback.status')" width="130">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)" size="small">
              {{ statusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="$t('feedback.time')" width="180">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column :label="$t('feedback.reply')" width="100">
          <template #default="{ row }">
            <el-tag v-if="row.admin_reply" type="success" size="small">{{ $t('feedback.replied') }}</el-tag>
            <el-tag v-else type="info" size="small">{{ $t('feedback.unreplied') }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="$t('feedback.actions')" width="160" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="openDetail(row)">{{ $t('feedback.handle') }}</el-button>
            <el-popconfirm :title="$t('feedback.deleteConfirm')" @confirm="deleteFeedback(row.id)">
              <template #reference>
                <el-button type="danger" link size="small">{{ $t('common.delete') }}</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination" v-if="total > pageSize">
        <el-pagination v-model:current-page="currentPage" :page-size="pageSize" :total="total" layout="prev, pager, next" @current-change="loadFeedbacks" />
      </div>
    </el-card>

    <!-- Handle dialog -->
    <el-dialog v-model="dialogVisible" :title="$t('feedback.handleFeedback')" width="600px" destroy-on-close>
      <div v-if="currentFeedback" class="feedback-detail">
        <div class="detail-meta">
          <el-tag :type="categoryTagType(currentFeedback.category)" size="small" effect="plain">
            {{ categoryLabel(currentFeedback.category) }}
          </el-tag>
          <el-tag :type="statusTagType(currentFeedback.status)" size="small">
            {{ statusLabel(currentFeedback.status) }}
          </el-tag>
          <span class="detail-user">{{ currentFeedback.username }}</span>
          <span class="detail-time">{{ formatDate(currentFeedback.created_at) }}</span>
        </div>
        <h4 class="detail-title">{{ currentFeedback.title }}</h4>
        <p class="detail-desc">{{ currentFeedback.description }}</p>

        <el-divider />

        <el-form label-width="80px">
          <el-form-item :label="$t('feedback.status')">
            <el-select v-model="currentFeedback.status" style="width: 100%">
              <el-option :label="$t('feedback.statusOpen')" value="open" />
              <el-option :label="$t('feedback.statusInProgress')" value="in_progress" />
              <el-option :label="$t('feedback.statusResolved')" value="resolved" />
              <el-option :label="$t('feedback.statusClosed')" value="closed" />
            </el-select>
          </el-form-item>
          <el-form-item :label="$t('feedback.adminReply')">
            <el-input v-model="currentFeedback.admin_reply" type="textarea" :rows="4" :placeholder="$t('feedback.replyPlaceholder')" />
          </el-form-item>
        </el-form>
      </div>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ $t('common.cancel') }}</el-button>
        <el-button type="primary" @click="saveFeedback" :loading="saving">{{ $t('common.save') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { adminFeedbackApi } from '@/api/feedback'

const { t } = useI18n()
const feedbacks = ref<any[]>([])
const loading = ref(false)
const saving = ref(false)
const currentPage = ref(1)
const pageSize = 20
const total = ref(0)
const filterCategory = ref('')
const filterStatus = ref('')
const dialogVisible = ref(false)
const currentFeedback = ref<any>(null)

type TagType = 'primary' | 'success' | 'warning' | 'info' | 'danger'

function categoryLabel(cat: string) {
  const map: Record<string, string> = { bug: t('feedback.catBug'), feature: t('feedback.catFeature'), other: t('feedback.catOther') }
  return map[cat] || cat
}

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

async function loadFeedbacks() {
  loading.value = true
  try {
    const params: any = { page: currentPage.value, page_size: pageSize }
    if (filterCategory.value) params.category = filterCategory.value
    if (filterStatus.value) params.status = filterStatus.value
    const res = await adminFeedbackApi.list(params)
    feedbacks.value = res.data?.items || []
    total.value = res.data?.total || 0
  } catch {
    // silent
  } finally {
    loading.value = false
  }
}

function openDetail(fb: any) {
  currentFeedback.value = { ...fb }
  dialogVisible.value = true
}

async function saveFeedback() {
  if (!currentFeedback.value) return
  saving.value = true
  try {
    await adminFeedbackApi.update(currentFeedback.value.id, {
      status: currentFeedback.value.status,
      admin_reply: currentFeedback.value.admin_reply,
    })
    ElMessage.success(t('feedback.updateSuccess'))
    dialogVisible.value = false
    loadFeedbacks()
  } catch {
    ElMessage.error(t('feedback.updateFailed'))
  } finally {
    saving.value = false
  }
}

async function deleteFeedback(id: number) {
  try {
    await adminFeedbackApi.delete(id)
    ElMessage.success(t('feedback.deleteSuccess'))
    loadFeedbacks()
  } catch {
    ElMessage.error(t('feedback.deleteFailed'))
  }
}

onMounted(() => {
  loadFeedbacks()
})
</script>

<style scoped>
.feedbacks-page {
  padding: 0;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-weight: 600;
}

.header-actions {
  display: flex;
  gap: 8px;
}

.title-link {
  cursor: pointer;
  color: var(--color-primary, #e63946);
  font-weight: 500;
}

.title-link:hover {
  text-decoration: underline;
}

.pagination {
  margin-top: 16px;
  display: flex;
  justify-content: center;
}

.feedback-detail {
  padding: 0 4px;
}

.detail-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}

.detail-user {
  font-size: 13px;
  color: var(--text-color-secondary, #b0b0b0);
}

.detail-time {
  font-size: 12px;
  color: var(--text-color-secondary, #b0b0b0);
  margin-left: auto;
}

.detail-title {
  margin: 0 0 8px 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--text-color, #f5f5f5);
}

.detail-desc {
  margin: 0;
  font-size: 14px;
  color: var(--text-color-secondary, #b0b0b0);
  white-space: pre-wrap;
  word-break: break-word;
}
</style>
