<template>
  <div class="monitor-page">
    <!-- Service Status Section -->
    <div class="services-grid">
      <el-card class="service-card" :class="serviceClass(services.gateway?.status)">
        <div class="service-header">
          <el-icon :size="24"><Monitor /></el-icon>
          <span class="service-name">{{ $t('admin.monitor.gateway') }}</span>
          <el-tag :type="statusTagType(services.gateway?.status)" size="small" class="status-tag">
            {{ statusText(services.gateway?.status) }}
          </el-tag>
        </div>
        <div class="service-details">
          <div class="detail-row">
            <span class="label">{{ $t('admin.monitor.port') }}</span>
            <span class="value">{{ services.gateway?.port || '--' }}</span>
          </div>
          <div class="detail-row">
            <span class="label">{{ $t('admin.monitor.latency') }}</span>
            <span class="value">{{ services.gateway?.latency ?? '--' }} ms</span>
          </div>
        </div>
      </el-card>
      <el-card class="service-card" :class="serviceClass(services.alist?.status)">
        <div class="service-header">
          <el-icon :size="24"><Box /></el-icon>
          <span class="service-name">Alist</span>
          <el-tag :type="statusTagType(services.alist?.status)" size="small" class="status-tag">
            {{ statusText(services.alist?.status) }}
          </el-tag>
        </div>
        <div class="service-details">
          <div class="detail-row">
            <span class="label">{{ $t('admin.monitor.url') }}</span>
            <span class="value">{{ services.alist?.url || '--' }}</span>
          </div>
          <div class="detail-row">
            <span class="label">{{ $t('admin.monitor.latency') }}</span>
            <span class="value">{{ services.alist?.latency ?? '--' }} ms</span>
          </div>
          <div v-if="services.alist?.message" class="detail-row error-msg">
            <span class="value">{{ services.alist.message }}</span>
          </div>
        </div>
      </el-card>
      <el-card class="service-card" :class="serviceClass(services.database?.status)">
        <div class="service-header">
          <el-icon :size="24"><Coin /></el-icon>
          <span class="service-name">{{ $t('admin.monitor.database') }}</span>
          <el-tag :type="statusTagType(services.database?.status)" size="small" class="status-tag">
            {{ statusText(services.database?.status) }}
          </el-tag>
        </div>
        <div class="service-details">
          <div class="detail-row">
            <span class="label">{{ $t('admin.monitor.uptime') }}</span>
            <span class="value">{{ services.uptime || '--' }}</span>
          </div>
          <div v-if="services.database?.message" class="detail-row error-msg">
            <span class="value">{{ services.database.message }}</span>
          </div>
        </div>
      </el-card>
    </div>

    <!-- Cloudflare Tunnel Control Section -->
    <el-card class="section-card tunnel-control-card" style="margin-top: 20px">
      <template #header>
        <div class="section-header">
          <h3>{{ $t('admin.monitor.cfTunnel') }}</h3>
          <div class="tunnel-header-right">
            <el-tag :type="tunnelRunning ? 'success' : 'info'" size="large" class="tunnel-status-tag">
              <el-icon v-if="tunnelStarting" class="is-loading"><Loading /></el-icon>
              {{ tunnelRunning ? $t('admin.monitor.tunnelRunning') : $t('admin.monitor.tunnelStopped') }}
            </el-tag>
            <el-switch
              v-model="tunnelSwitch"
              :loading="tunnelStarting || tunnelStopping"
              :disabled="tunnelStarting || tunnelStopping"
              @change="(val: string | number | boolean) => onTunnelSwitchChange(val as boolean)"
              class="tunnel-switch"
            />
            <el-button type="primary" size="small" @click="refreshAll" :loading="loading">
              <el-icon><Refresh /></el-icon>
              {{ $t('admin.monitor.refresh') }}
            </el-button>
          </div>
        </div>
      </template>

      <div class="tunnel-info-grid">
        <div class="tunnel-info-item">
          <span class="tunnel-label">{{ $t('admin.monitor.tunnelStatusLabel') }}</span>
          <span class="tunnel-value" :class="{ 'tunnel-running': tunnelRunning }">
            {{ tunnelRunning ? $t('admin.monitor.tunnelRunning') : $t('admin.monitor.tunnelStopped') }}
          </span>
        </div>
        <div class="tunnel-info-item">
          <span class="tunnel-label">{{ $t('admin.monitor.tunnelAutoStart') }}</span>
          <el-switch
            v-model="tunnelAutoStart"
            :loading="savingAutoStart"
            @change="onAutoStartChange"
            class="tunnel-switch"
          />
        </div>
        <div v-if="tunnelRunning && tunnelUrl" class="tunnel-info-item tunnel-url-item">
          <span class="tunnel-label">{{ $t('admin.monitor.tunnelDomain') }}</span>
          <div class="tunnel-url-box">
            <el-icon><Link /></el-icon>
            <span class="tunnel-url-text" @click="copyUrl(tunnelUrl)">{{ tunnelUrl }}</span>
            <el-button link type="primary" size="small" @click="copyUrl(tunnelUrl)">
              {{ $t('admin.monitor.copyUrl') }}
            </el-button>
          </div>
        </div>
        <div v-if="tunnelRunning && !tunnelUrl" class="tunnel-info-item">
          <span class="tunnel-label">{{ $t('admin.monitor.tunnelDomain') }}</span>
          <span class="tunnel-value tunnel-pending">{{ $t('admin.monitor.tunnelAcquiring') }}</span>
        </div>
      </div>
    </el-card>

    <!-- Tunnel / Domain Management Section -->
    <el-card class="section-card" style="margin-top: 20px">
      <template #header>
        <div class="section-header">
          <h3>{{ $t('admin.monitor.tunnelTitle') }}</h3>
        </div>
      </template>

      <el-form :model="tunnel" label-width="160px" style="max-width: 700px">
        <el-form-item :label="$t('admin.monitor.tunnelUrl')">
          <el-input v-model="tunnel.tunnel_url" placeholder="https://example.loca.lt">
            <template #prepend>
              <el-icon><Link /></el-icon>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item :label="$t('admin.monitor.tunnelProvider')">
          <el-select v-model="tunnel.tunnel_provider" style="width: 100%">
            <el-option label="LocalTunnel" value="localtunnel" />
            <el-option label="Cloudflare Tunnel" value="cloudflare" />
            <el-option label="FRP" value="frp" />
            <el-option label="ngrok" value="ngrok" />
            <el-option :label="$t('admin.monitor.none')" value="" />
          </el-select>
        </el-form-item>
        <el-form-item :label="$t('admin.monitor.tunnelSubdomain')">
          <el-input v-model="tunnel.tunnel_subdomain" placeholder="my-gateway" />
        </el-form-item>
        <el-form-item :label="$t('admin.monitor.tunnelStatus')">
          <el-select v-model="tunnel.tunnel_status" style="width: 100%">
            <el-option :label="$t('admin.monitor.statusActive')" value="active" />
            <el-option :label="$t('admin.monitor.statusInactive')" value="inactive" />
            <el-option :label="$t('admin.monitor.statusUnknown')" value="unknown" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="saveTunnel" :loading="savingTunnel">
            {{ $t('common.save') }}
          </el-button>
          <el-button @click="loadTunnel">{{ $t('common.cancel') }}</el-button>
        </el-form-item>
      </el-form>

      <!-- Quick Access Info -->
      <el-divider />
      <div class="access-info">
        <h4>{{ $t('admin.monitor.quickAccess') }}</h4>
        <div class="access-links">
          <div class="access-item">
            <span class="access-label">{{ $t('admin.monitor.lanAccess') }}</span>
            <el-tag class="access-url" @click="copyUrl(lanUrl)">{{ lanUrl }}</el-tag>
          </div>
          <div v-if="tunnel.tunnel_url" class="access-item">
            <span class="access-label">{{ $t('admin.monitor.wanAccess') }}</span>
            <el-tag type="success" class="access-url" @click="copyUrl(tunnel.tunnel_url)">{{ tunnel.tunnel_url }}</el-tag>
          </div>
        </div>
      </div>
    </el-card>

    <!-- Access Statistics Section -->
    <el-card class="section-card" style="margin-top: 20px">
      <template #header><h3 style="margin:0">{{ $t('admin.monitor.accessStats') }}</h3></template>
      <div class="stats-grid">
        <div class="stat-box">
          <div class="stat-number">{{ accessStats.total_accesses || 0 }}</div>
          <div class="stat-desc">{{ $t('admin.monitor.totalAccesses') }}</div>
        </div>
        <div class="stat-box">
          <div class="stat-number">{{ accessStats.today_accesses || 0 }}</div>
          <div class="stat-desc">{{ $t('admin.monitor.todayAccesses') }}</div>
        </div>
        <div class="stat-box">
          <div class="stat-number">{{ accessStats.unique_ips || 0 }}</div>
          <div class="stat-desc">{{ $t('admin.monitor.uniqueIps') }}</div>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, onUnmounted } from 'vue'
import { adminApi } from '@/api/admin'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { Monitor, Box, Coin, Refresh, Link, Loading } from '@element-plus/icons-vue'

const { t } = useI18n()
const loading = ref(false)
const savingTunnel = ref(false)
const tunnelSwitch = ref(false)
const tunnelRunning = ref(false)
const tunnelUrl = ref('')
const tunnelStarting = ref(false)
const tunnelStopping = ref(false)
const tunnelAutoStart = ref(false)
const savingAutoStart = ref(false)
let refreshTimer: ReturnType<typeof setInterval> | null = null
let tunnelPollTimer: ReturnType<typeof setInterval> | null = null

const services = reactive({
  gateway: { status: 'unknown', port: '', latency: 0 } as any,
  alist: { status: 'unknown', url: '', latency: 0, message: '' } as any,
  database: { status: 'unknown', message: '' } as any,
  uptime: '',
})

const tunnel = reactive({
  tunnel_url: '',
  tunnel_provider: '',
  tunnel_subdomain: '',
  tunnel_status: 'unknown',
})

const accessStats = reactive({
  total_accesses: 0,
  today_accesses: 0,
  unique_ips: 0,
})

const lanUrl = ref('')

function computeLanUrl() {
  const host = window.location.hostname || 'localhost'
  const port = window.location.port || '3200'
  lanUrl.value = `http://${host}:${port}`
}

function serviceClass(status: string) {
  if (status === 'online') return 'status-online'
  if (status === 'offline') return 'status-offline'
  return 'status-unknown'
}

function statusTagType(status: string) {
  if (status === 'online') return 'success'
  if (status === 'offline') return 'danger'
  return 'warning'
}

function statusText(status: string) {
  if (status === 'online') return t('admin.monitor.statusOnline')
  if (status === 'offline') return t('admin.monitor.statusOffline')
  return t('admin.monitor.statusUnknown')
}

async function loadServices() {
  try {
    const res = await adminApi.getMonitorServices()
    if (res.code === 0) {
      Object.assign(services, res.data)
    }
  } catch {}
}

async function loadTunnelStatus() {
  try {
    const res = await adminApi.getTunnelStatus()
    if (res.code === 0) {
      tunnelRunning.value = res.data.running
      tunnelUrl.value = res.data.tunnel_url || ''
      tunnelSwitch.value = res.data.running
      tunnelAutoStart.value = res.data.auto_start || false
    }
  } catch {}
}

async function startTunnel() {
  tunnelStarting.value = true
  try {
    await adminApi.startTunnel()
    ElMessage.success(t('admin.monitor.tunnelStarted'))
    // Start polling for URL since it takes a few seconds to acquire
    startTunnelPolling()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || t('admin.monitor.tunnelStartFailed'))
  } finally {
    tunnelStarting.value = false
  }
}

async function stopTunnel() {
  tunnelStopping.value = true
  try {
    await adminApi.stopTunnel()
    ElMessage.success(t('admin.monitor.tunnelStopped'))
    tunnelRunning.value = false
    tunnelUrl.value = ''
    tunnelSwitch.value = false
    stopTunnelPolling()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || t('admin.monitor.tunnelStopFailed'))
  } finally {
    tunnelStopping.value = false
  }
}

function onTunnelSwitchChange(val: boolean) {
  if (val) {
    startTunnel()
  } else {
    stopTunnel()
  }
}

function startTunnelPolling() {
  stopTunnelPolling()
  tunnelPollTimer = setInterval(async () => {
    await loadTunnelStatus()
    if (tunnelUrl.value) {
      stopTunnelPolling()
    }
  }, 3000)
  // Auto-stop polling after 60 seconds
  setTimeout(stopTunnelPolling, 60000)
}

function stopTunnelPolling() {
  if (tunnelPollTimer) {
    clearInterval(tunnelPollTimer)
    tunnelPollTimer = null
  }
}

async function onAutoStartChange(val: string | number | boolean) {
  const enabled: boolean = val === true || val === 'true'
  savingAutoStart.value = true
  try {
    await adminApi.setTunnelAutoStart(enabled)
    ElMessage.success(enabled ? t('admin.monitor.autoStartEnabled') : t('admin.monitor.autoStartDisabled'))
  } catch {
    tunnelAutoStart.value = !enabled // revert on failure
    ElMessage.error(t('common.operationFailed'))
  } finally {
    savingAutoStart.value = false
  }
}

async function loadTunnel() {
  try {
    const res = await adminApi.getMonitorTunnel()
    if (res.code === 0) {
      Object.assign(tunnel, res.data)
    }
  } catch {}
}

async function loadAccessStats() {
  try {
    const res = await adminApi.getMonitorAccess()
    if (res.code === 0) {
      Object.assign(accessStats, res.data)
    }
  } catch {}
}

async function saveTunnel() {
  savingTunnel.value = true
  try {
    await adminApi.updateMonitorTunnel(tunnel)
    ElMessage.success(t('admin.monitor.tunnelSaved'))
  } catch {
    ElMessage.error(t('admin.monitor.tunnelSaveFailed'))
  } finally {
    savingTunnel.value = false
  }
}

async function refreshAll() {
  loading.value = true
  await Promise.all([loadServices(), loadTunnel(), loadAccessStats(), loadTunnelStatus()])
  loading.value = false
}

function copyUrl(url: string) {
  navigator.clipboard.writeText(url).then(() => {
    ElMessage.success(t('admin.monitor.urlCopied'))
  })
}

onMounted(() => {
  computeLanUrl()
  refreshAll()
  refreshTimer = setInterval(refreshAll, 30000)
})

onUnmounted(() => {
  if (refreshTimer) clearInterval(refreshTimer)
  stopTunnelPolling()
})
</script>

<style scoped>
.monitor-page {
  padding: 0;
}

.services-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: 20px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 20px;
}

.service-card {
  transition: all 0.3s ease;
  border-left: 4px solid transparent;
}

.service-card.status-online {
  border-left-color: var(--color-success, #4caf50);
}

.service-card.status-offline {
  border-left-color: var(--color-danger, #e63946);
}

.service-card.status-unknown {
  border-left-color: var(--color-warning, #ff9800);
}

.service-header {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 16px;
}

.service-name {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-color, #ffffff);
  flex: 1;
}

.status-tag {
  margin-left: auto;
}

.service-details {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.detail-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.detail-row .label {
  color: var(--text-color-secondary, #cccccc);
  font-size: 13px;
}

.detail-row .value {
  color: var(--text-color, #ffffff);
  font-size: 13px;
  font-weight: 500;
}

.error-msg .value {
  color: var(--color-danger, #e63946);
  font-size: 12px;
  word-break: break-all;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.section-header h3 {
  margin: 0;
  color: var(--text-color, #ffffff);
}

.access-info h4 {
  margin: 0 0 12px 0;
  color: var(--text-color, #ffffff);
}

.access-links {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.access-item {
  display: flex;
  align-items: center;
  gap: 12px;
}

.access-label {
  color: var(--text-color-secondary, #cccccc);
  font-size: 13px;
  min-width: 80px;
}

.access-url {
  cursor: pointer;
  font-family: 'Consolas', 'Monaco', monospace;
}

.stat-box {
  text-align: center;
  padding: 20px;
}

.stat-number {
  font-size: 32px;
  font-weight: 700;
  color: var(--color-primary, #e63946);
}

.stat-desc {
  font-size: 14px;
  color: var(--text-color-secondary, #cccccc);
  margin-top: 8px;
}

.tunnel-control-card .tunnel-header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.tunnel-status-tag {
  font-size: 13px;
}

.tunnel-switch {
  --el-switch-on-color: #4caf50;
  --el-switch-off-color: #909399;
}

.tunnel-info-grid {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.tunnel-info-item {
  display: flex;
  align-items: center;
  gap: 12px;
}

.tunnel-label {
  color: var(--text-color-secondary, #cccccc);
  font-size: 13px;
  min-width: 80px;
}

.tunnel-value {
  color: var(--text-color, #ffffff);
  font-size: 14px;
  font-weight: 500;
}

.tunnel-value.tunnel-running {
  color: var(--color-success, #4caf50);
}

.tunnel-value.tunnel-pending {
  color: var(--color-warning, #ff9800);
  font-style: italic;
}

.tunnel-url-box {
  display: flex;
  align-items: center;
  gap: 8px;
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 6px;
  padding: 6px 12px;
}

.tunnel-url-text {
  font-family: 'Consolas', 'Monaco', monospace;
  color: var(--color-primary, #e63946);
  cursor: pointer;
  font-size: 14px;
}

.tunnel-url-text:hover {
  text-decoration: underline;
}
</style>
