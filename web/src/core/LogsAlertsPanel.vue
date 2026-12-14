<template>
  <div class="log-panel">
    <el-alert v-if="msg" :title="msg" type="success" :closable="true" @close="msg = ''" style="margin-bottom: 12px" />

    <!-- LOG-01 / 02 / 03 journald 日志 -->
    <el-card v-if="activeId === 'LOG-01' || activeId === 'LOG-02' || activeId === 'LOG-03'" shadow="never">
      <template #header>
        <div class="card-head">
          <span>{{ activeId }} · 有界脱敏日志（journald 上限 {{ logData.budget_mib }} MiB）</span>
          <el-button size="small" @click="loadLogs" :loading="loading">刷新日志</el-button>
        </div>
      </template>
      <el-alert v-if="logData.note" :title="logData.note" type="info" :closable="false" style="margin-bottom: 10px" />
      <pre class="mono-box">{{ (logData.lines || []).join('\n') || '暂无日志条目' }}</pre>
    </el-card>

    <!-- LOG-04 操作审计日志 -->
    <el-card v-else-if="activeId === 'LOG-04'" shadow="never">
      <template #header>
        <div class="card-head">
          <span>LOG-04 · 持久化操作审计日志（SQLite WAL · 敏感字段自动脱敏）</span>
          <el-button size="small" @click="loadAudit" :loading="loading">刷新审计</el-button>
        </div>
      </template>
      <el-table :data="auditEntries" size="small" border max-height="420">
        <el-table-column prop="time_utc" label="UTC 时间" width="180" />
        <el-table-column prop="actor" label="操作者" width="110" />
        <el-table-column prop="role" label="角色" width="110" />
        <el-table-column prop="action" label="动作" width="160" />
        <el-table-column prop="result" label="结果" width="110" />
        <el-table-column prop="detail" label="详情（已脱敏）" />
      </el-table>
    </el-card>

    <!-- LOG-05 告警中心 -->
    <el-card v-else-if="activeId === 'LOG-05'" shadow="never">
      <template #header>
        <div class="card-head">
          <span>LOG-05 · 告警中心（去重防抖与人工确认）</span>
          <el-button size="small" @click="loadOpsState" :loading="loading">刷新告警</el-button>
        </div>
      </template>
      <el-table :data="alerts" size="small" border empty-text="当前无未处理告警">
        <el-table-column prop="created_utc" label="时间" width="180" />
        <el-table-column prop="severity" label="级别" width="90" />
        <el-table-column prop="message" label="内容" />
        <el-table-column label="状态" width="110">
          <template #default="{ row }">
            <el-tag size="small" :type="row.acknowledged ? 'success' : 'warning'">{{ row.acknowledged ? '已确认' : '未确认' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="100">
          <template #default="{ row }">
            <el-button v-if="!row.acknowledged" size="small" :disabled="readonly" @click="ackAlert(row.id)">确认</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- LOG-06 通知渠道 -->
    <el-card v-else-if="activeId === 'LOG-06'" shadow="never">
      <template #header>
        <div class="card-head">
          <span>LOG-06 · 通知渠道配置（独立于 Omnia 通知，独立出站）</span>
          <el-button size="small" type="primary" :disabled="role !== 'superadmin'" @click="saveNotify">保存配置</el-button>
        </div>
      </template>
      <el-form label-width="180px" size="small" :disabled="role !== 'superadmin'">
        <el-form-item label="站内通知（默认开启）"><el-switch v-model="notify.in_app_enabled" /></el-form-item>
        <el-form-item label="Telegram Chat ID（可选）"><el-input v-model="notify.telegram_chat_id" /></el-form-item>
        <el-form-item label="SMTP 服务器（可选）"><el-input v-model="notify.smtp_server" /></el-form-item>
        <el-form-item label="独立出站模式">
          <el-select v-model="notify.outbound_mode" style="width: 200px">
            <el-option label="直连 WAN (direct_wan)" value="direct_wan" />
            <el-option label="显式代理 (strict_proxy)" value="strict_proxy" />
          </el-select>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest } from './api'

const props = defineProps<{ activeId: string; role: string }>()
const readonly = computed(() => props.role === 'readonly')
const loading = ref(false)
const msg = ref('')
const logData = reactive<{ lines: string[]; note: string; budget_mib: number }>({ lines: [], note: '', budget_mib: 256 })
const auditEntries = ref<any[]>([])
const alerts = ref<any[]>([])
const notify = reactive({ in_app_enabled: true, telegram_chat_id: '', smtp_server: '', outbound_mode: 'direct_wan' })

async function loadLogs() {
  loading.value = true
  const scope = props.activeId === 'LOG-02' ? 'network' : props.activeId === 'LOG-03' ? 'components' : 'system'
  try {
    const res = await apiRequest<any>(`/api/v1/logs?scope=${scope}`)
    logData.lines = res.lines || []
    logData.note = res.note || ''
    logData.budget_mib = res.budget_mib || 256
  } finally {
    loading.value = false
  }
}
async function loadAudit() {
  loading.value = true
  try {
    const res = await apiRequest<{ entries: any[] }>('/api/v1/audit')
    auditEntries.value = (res.entries || []).slice().reverse()
  } finally {
    loading.value = false
  }
}
async function loadOpsState() {
  loading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/logs/alerts')
    alerts.value = res.alerts || []
    if (res.notify_channel) Object.assign(notify, res.notify_channel)
  } finally {
    loading.value = false
  }
}
async function ackAlert(id: string) {
  await apiRequest('/api/v1/logs/alerts/ack', { method: 'POST', body: JSON.stringify({ id }) })
  await loadOpsState()
}
async function saveNotify() {
  await apiRequest('/api/v1/logs/notify', { method: 'POST', body: JSON.stringify(notify) })
  msg.value = '通知渠道配置已保存'
}

function refresh() {
  if (props.activeId === 'LOG-04') loadAudit()
  else if (props.activeId === 'LOG-05' || props.activeId === 'LOG-06') loadOpsState()
  else loadLogs()
}

watch(() => props.activeId, refresh)
onMounted(refresh)
</script>

<style scoped>
.card-head { display: flex; justify-content: space-between; align-items: center; }
.mono-box { background: #0f172a; color: #e2e8f0; padding: 12px; border-radius: 4px; max-height: 380px; overflow: auto; font-size: 12px; }
</style>
