<template>
  <div class="my-logs">
    <el-card>
      <template #header><h3 style="margin:0">{{ $t('myLogs.title') }}</h3></template>
      <el-table :data="logs" v-loading="loading" stripe>
        <el-table-column prop="action" :label="$t('myLogs.action')" min-width="200" />
        <el-table-column prop="ip_address" :label="$t('myLogs.ipAddress')" width="150" />
        <el-table-column prop="status_code" :label="$t('myLogs.status')" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status_code < 400 ? 'success' : 'danger'" size="small">{{ row.status_code }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" :label="$t('myLogs.time')" width="180">
          <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
        </el-table-column>
      </el-table>
      <div class="pagination" v-if="total > pageSize">
        <el-pagination v-model:current-page="page" :page-size="pageSize" :total="total" layout="prev, pager, next" @current-change="loadLogs" />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { userApi } from '@/api/files'
import { formatDate } from '@/utils/format'
import type { AccessLog } from '@/types'

const logs = ref<AccessLog[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = 20
const total = ref(0)

async function loadLogs() {
  loading.value = true
  try {
    const res = await userApi.getMyLogs({ page: page.value, page_size: pageSize })
    if (res.code === 0) {
      logs.value = res.data.logs || []
      total.value = res.data.total || 0
    }
  } finally {
    loading.value = false
  }
}

onMounted(loadLogs)
</script>

<style scoped>
.pagination {
  margin-top: 16px;
  display: flex;
  justify-content: center;
}
</style>
