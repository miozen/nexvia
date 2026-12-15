<template>
  <div class="log-panel">
    <el-alert v-if="msg" :title="msg" :type="msgType" :closable="true" @close="msg = ''" style="margin-bottom: 12px" />

    <!-- LOG-01 / 02 / 03 journald 日志 -->
    <template v-if="activeId === 'LOG-01' || activeId === 'LOG-02' || activeId === 'LOG-03'">
      <div class="nx-pagehead">
        <div>
          <h1>{{ logTitles[activeId] }}</h1>
          <div class="nx-pagehead-sub">有界脱敏系统日志（journald 空间上限 {{ logData.budget_mib }} MiB），支持关键词筛选。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="loadLogs" :loading="loading">刷新日志</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-alert v-if="logData.note" :title="logData.note" type="info" :closable="false" style="margin-bottom: 10px" />
        <div class="nx-toolbar">
          <el-input v-model="logSearch" size="small" placeholder="按关键词筛选日志行" clearable style="max-width: 280px" />
          <span class="muted">显示 {{ filteredLogLines.length }} / {{ logData.lines.length }} 行</span>
        </div>
        <pre class="mono-box">{{ filteredLogLines.join('\n') || '暂无匹配日志条目' }}</pre>
      </el-card>
    </template>

    <!-- LOG-04 操作审计日志 -->
    <template v-else-if="activeId === 'LOG-04'">
      <div class="nx-pagehead">
        <div>
          <h1>操作审计</h1>
          <div class="nx-pagehead-sub">持久化记录管理员与系统关键操作（敏感字段已自动脱敏）。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="loadAudit" :loading="loading">刷新审计</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <div class="nx-toolbar">
          <el-input v-model="auditSearch" size="small" placeholder="搜索操作者、动作或详情" clearable style="max-width: 280px" />
          <span class="muted">共 {{ filteredAudit.length }} 条记录</span>
        </div>
        <el-table :data="filteredAudit" size="small" border max-height="420">
          <el-table-column label="时间" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.time_utc) }}</span></template></el-table-column>
          <el-table-column prop="actor" label="操作者" width="110" />
          <el-table-column prop="role" label="角色" width="110" />
          <el-table-column prop="action" label="动作" width="160" />
          <el-table-column prop="result" label="结果" width="110" />
          <el-table-column prop="detail" label="详情（已脱敏）" />
        </el-table>
      </el-card>
    </template>

    <!-- LOG-05 告警管理 -->
    <template v-else-if="activeId === 'LOG-05'">
      <div class="nx-pagehead">
        <div>
          <h1>告警管理</h1>
          <div class="nx-pagehead-sub">集中查看去重防抖后的系统运行告警并执行人工确认。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="loadOpsState" :loading="loading">刷新告警</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-table :data="alerts" size="small" border empty-text="当前无未处理告警">
          <el-table-column label="时间" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.created_utc) }}</span></template></el-table-column>
          <el-table-column label="级别" width="95">
            <template #default="{ row }">
              <span class="nx-badge" :class="row.severity === 'critical' ? 'err' : row.severity === 'warn' ? 'warn' : 'info'">{{ row.severity }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="message" label="内容" />
          <el-table-column label="状态" width="110">
            <template #default="{ row }">
              <span class="nx-badge" :class="row.acknowledged ? 'ok' : 'warn'">{{ row.acknowledged ? '已确认' : '未确认' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button v-if="!row.acknowledged" size="small" link type="primary" :disabled="readonly" @click="ackAlert(row.id)">确认</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- LOG-06 通知设置 -->
    <template v-else-if="activeId === 'LOG-06'">
      <div class="nx-pagehead">
        <div>
          <h1>通知设置</h1>
          <div class="nx-pagehead-sub">配置系统级站内与外部告警通知渠道（独立于代理服务通知，独立选择出站）。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" :disabled="role !== 'superadmin'" :loading="testing" @click="testNotify">发送测试通知</el-button>
          <el-button size="small" type="primary" :disabled="role !== 'superadmin'" @click="saveNotify">保存配置</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-form label-width="180px" size="small" style="max-width: 560px" :disabled="role !== 'superadmin'">
          <el-form-item label="站内通知（默认开启）"><el-switch v-model="notify.in_app_enabled" /></el-form-item>
          <el-form-item label="Telegram Chat ID（可选）"><el-input v-model="notify.telegram_chat_id" /></el-form-item>
          <el-form-item label="SMTP 服务器（可选）"><el-input v-model="notify.smtp_server" /></el-form-item>
          <el-form-item label="独立出站模式">
            <el-select v-model="notify.outbound_mode" style="width: 220px">
              <el-option label="直连 WAN" value="direct_wan" />
              <el-option label="严格经代理" value="strict_proxy" />
            </el-select>
          </el-form-item>
        </el-form>
      </el-card>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest } from './api'
import { formatLocalDateTime } from './time'

const props = defineProps<{ activeId: string; role: string }>()
const readonly = computed(() => props.role === 'readonly')
const loading = ref(false)
const testing = ref(false)
const msg = ref('')
const msgType = ref<'success' | 'error'>('success')
const logSearch = ref('')
const auditSearch = ref('')

const logTitles: Record<string, string> = {
  'LOG-01': '系统日志',
  'LOG-02': '网络日志',
  'LOG-03': '组件日志',
}

const logData = reactive<{ lines: string[]; note: string; budget_mib: number }>({ lines: [], note: '', budget_mib: 256 })
const auditEntries = ref<any[]>([])
const alerts = ref<any[]>([])
const notify = reactive({ in_app_enabled: true, telegram_chat_id: '', smtp_server: '', outbound_mode: 'direct_wan' })

const filteredLogLines = computed(() => {
  const q = logSearch.value.trim().toLowerCase()
  if (!q) return logData.lines
  return logData.lines.filter((l) => l.toLowerCase().includes(q))
})

const filteredAudit = computed(() => {
  const q = auditSearch.value.trim().toLowerCase()
  if (!q) return auditEntries.value
  return auditEntries.value.filter((a) => JSON.stringify(a).toLowerCase().includes(q))
})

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
  try {
    await apiRequest('/api/v1/logs/notify', { method: 'POST', body: JSON.stringify(notify) })
    msgType.value = 'success'
    msg.value = '通知渠道配置已保存'
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '保存失败'
  }
}

async function testNotify() {
  testing.value = true
  try {
    const res = await apiRequest<any>('/api/v1/logs/notify/test', { method: 'POST', body: JSON.stringify(notify) })
    msgType.value = 'success'
    msg.value = `测试通知已触发：${res.detail || res.status || '成功'}`
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '测试通知发送失败'
  } finally {
    testing.value = false
  }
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
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}

.mono-box {
  background: #0f172a;
  color: #e2e8f0;
  padding: 12px;
  border-radius: 6px;
  max-height: 380px;
  overflow: auto;
  font-size: 12px;
  margin: 0;
}
</style>
