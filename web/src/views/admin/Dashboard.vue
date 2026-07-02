<template>
  <div class="dashboard">
    <el-row :gutter="20">
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-icon" style="background: #409eff"><el-icon :size="28"><User /></el-icon></div>
          <div class="stat-info">
            <div class="stat-value">{{ stats.user_count }}</div>
            <div class="stat-label">{{ $t('admin.dashboard.users') }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-icon" style="background: #67c23a"><el-icon :size="28"><Folder /></el-icon></div>
          <div class="stat-info">
            <div class="stat-value">{{ stats.folder_count }}</div>
            <div class="stat-label">{{ $t('admin.dashboard.folders') }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-icon" style="background: #e6a23c"><el-icon :size="28"><Key /></el-icon></div>
          <div class="stat-info">
            <div class="stat-value">{{ stats.code_count }}</div>
            <div class="stat-label">{{ $t('admin.dashboard.codes') }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-icon" style="background: #909399"><el-icon :size="28"><Document /></el-icon></div>
          <div class="stat-info">
            <div class="stat-value">{{ stats.log_count }}</div>
            <div class="stat-label">{{ $t('admin.dashboard.totalLogs') }}</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :span="24">
        <el-card>
          <template #header><h3 style="margin:0">{{ $t('admin.dashboard.recentActivity') }}</h3></template>
          <el-table :data="recentLogs" v-loading="loading" stripe>
            <el-table-column prop="action" :label="$t('admin.dashboard.action')" min-width="200" />
            <el-table-column :label="$t('admin.dashboard.user')" width="120">
              <template #default="{ row }">{{ row.user?.username || $t('common.anonymous') }}</template>
            </el-table-column>
            <el-table-column prop="ip_address" :label="$t('admin.dashboard.ip')" width="140" />
            <el-table-column prop="status_code" :label="$t('admin.dashboard.status')" width="80">
              <template #default="{ row }">
                <el-tag :type="row.status_code < 400 ? 'success' : 'danger'" size="small">{{ row.status_code }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column :label="$t('admin.dashboard.time')" width="180">
              <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { adminApi } from '@/api/admin'
import { formatDate } from '@/utils/format'
import { User, Folder, Key, Document } from '@element-plus/icons-vue'
import type { AccessLog } from '@/types'

const stats = ref({ user_count: 0, folder_count: 0, code_count: 0, log_count: 0 })
const recentLogs = ref<AccessLog[]>([])
const loading = ref(false)

onMounted(async () => {
  loading.value = true
  try {
    const res = await adminApi.getStatsOverview()
    if (res.code === 0) {
      stats.value = res.data
    }
    const logsRes = await adminApi.getLogs({ page: 1, page_size: 10 })
    if (logsRes.code === 0) {
      recentLogs.value = logsRes.data.logs || []
    }
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.stat-card {
  display: flex;
  align-items: center;
  padding: 20px;
}

.stat-card :deep(.el-card__body) {
  display: flex;
  align-items: center;
  gap: 16px;
  width: 100%;
}

.stat-icon {
  width: 56px;
  height: 56px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
}

.stat-value {
  font-size: 28px;
  font-weight: 600;
  color: #303133;
}

.stat-label {
  font-size: 14px;
  color: #909399;
}
</style>
