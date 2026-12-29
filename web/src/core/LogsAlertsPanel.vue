<template>
  <div class="log-panel" :class="{ 'is-viewport-fill': activeId === 'LOG-01' || activeId === 'LOG-02' || activeId === 'LOG-03' }">
    <div v-if="loadErr" class="nx-error-box">
      <span>{{ loadErr }}</span>
      <el-button size="small" type="danger" plain @click="refresh">重试</el-button>
    </div>

    <!-- LOG-01 / 02 / 03 journald 日志 -->
    <template v-if="activeId === 'LOG-01' || activeId === 'LOG-02' || activeId === 'LOG-03'">
      <div class="nx-pagehead">
        <div>
          <h1>{{ logTitles[activeId] }}</h1>
          <div class="nx-pagehead-sub">有界脱敏系统日志（空间配额 {{ formatCapacityGFromMiB(logData.budget_mib) }}），支持关键词筛选与复制。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="loadLogs" :loading="loading">
            <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新
          </el-button>
        </div>
      </div>

      <el-card shadow="never" class="log-fill-card">
        <div v-if="logData.note" class="nx-notice-bar" style="margin-bottom: 10px">
          <span>ⓘ</span>
          <div>{{ logData.note }}</div>
        </div>
        <div class="nx-table-toolbar">
          <div class="nx-table-toolbar-left" style="display: flex; gap: 6px; align-items: center; flex-wrap: wrap">
            <span class="muted">显示 {{ filteredLogLines.length }} / {{ logData.lines.length }} 行</span>
            <el-radio-group v-model="logLevelFilter" size="small">
              <el-radio-button value="all">全部</el-radio-button>
              <el-radio-button value="error">错误 (ERROR/FAIL)</el-radio-button>
              <el-radio-button value="warn">警告 (WARN)</el-radio-button>
            </el-radio-group>
          </div>
          <div class="nx-table-toolbar-right">
            <el-input v-model="logSearch" size="small" placeholder="按关键词筛选日志行" clearable style="width: 240px" />
            <el-button v-if="filteredLogLines.length > 0" size="small" @click="copyText(filteredLogLines.join('\n'), '日志内容')">
              <NxIcon name="copy" :size="13" style="margin-right: 4px" />复制日志
            </el-button>
          </div>
        </div>
        <pre class="mono-box">{{ filteredLogLines.join('\n') || '暂无匹配日志条目' }}</pre>
      </el-card>
    </template>

    <!-- LOG-04 操作审计日志 -->
    <template v-else-if="activeId === 'LOG-04'">
      <div class="nx-pagehead">
        <div>
          <h1>操作审计</h1>
          <div class="nx-pagehead-sub">持久化记录管理员与系统关键操作（按设备配置时区展示，敏感字段已自动脱敏）。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="loadAudit" :loading="loading">刷新</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <div class="nx-table-toolbar">
          <div class="nx-table-toolbar-left">
            <span class="muted">共 {{ filteredAudit.length }} 条记录</span>
          </div>
          <div class="nx-table-toolbar-right">
            <el-input v-model="auditSearch" size="small" placeholder="搜索操作者、动作或详情" clearable style="width: 260px" />
          </div>
        </div>
        <el-table :data="auditPager.pagedItems.value" size="small" border empty-text="暂无操作审计记录">
          <el-table-column label="时间" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.time_utc) }}</span></template></el-table-column>
          <el-table-column prop="actor" label="操作者" width="110" />
          <el-table-column prop="role" label="角色" width="110" />
          <el-table-column prop="action" label="动作" width="160" />
          <el-table-column label="结果" width="105">
            <template #default="{ row }">
              <StatusBadge
                :tone="String(row.result || '').toLowerCase().includes('fail') || String(row.result || '').toLowerCase().includes('err') ? 'err' : 'ok'"
                :label="row.result || '成功'"
              />
            </template>
          </el-table-column>
          <el-table-column label="详情（已脱敏）" min-width="200">
            <template #default="{ row }">
              <div style="display: flex; align-items: center; gap: 6px">
                <span style="overflow: hidden; text-overflow: ellipsis; white-space: nowrap">{{ row.detail || '-' }}</span>
                <el-button v-if="row.detail" link size="small" @click="copyText(row.detail, '审计详情')">
                  <NxIcon name="copy" :size="12" />
                </el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>
        <div class="nx-table-footer">
          <el-pagination
            v-model:current-page="auditPager.page.value"
            v-model:page-size="auditPager.pageSize.value"
            :page-sizes="auditPager.pageSizes"
            :total="auditPager.total.value"
            layout="total, sizes, prev, pager, next"
            size="small"
          />
        </div>
      </el-card>
    </template>

    <!-- LOG-05 告警管理 -->
    <template v-else-if="activeId === 'LOG-05'">
      <div class="nx-pagehead">
        <div>
          <h1>告警管理</h1>
          <div class="nx-pagehead-sub">集中查看去重防抖后的系统运行告警并执行人工确认（按设备配置时区展示）。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="loadOpsState" :loading="loading">刷新</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <div class="nx-table-toolbar">
          <div class="nx-table-toolbar-left" style="display: flex; gap: 8px; align-items: center; flex-wrap: wrap">
            <el-radio-group v-model="alertFilter" size="small">
              <el-radio-button value="all">全部 ({{ alerts.length }})</el-radio-button>
              <el-radio-button value="unack">未确认 ({{ alerts.filter((a) => !a.acknowledged).length }})</el-radio-button>
              <el-radio-button value="ack">已确认 ({{ alerts.filter((a) => a.acknowledged).length }})</el-radio-button>
            </el-radio-group>
          </div>
        </div>
        <el-table :data="alertPager.pagedItems.value" size="small" border empty-text="当前无匹配告警">
          <el-table-column label="时间" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.created_utc) }}</span></template></el-table-column>
          <el-table-column label="级别" width="105">
            <template #default="{ row }">
              <StatusBadge
                :tone="row.severity === 'critical' ? 'err' : row.severity === 'warn' ? 'warn' : 'info'"
                :label="row.severity === 'critical' ? '严重' : row.severity === 'warn' ? '警告' : '信息'"
              />
            </template>
          </el-table-column>
          <el-table-column prop="message" label="内容" />
          <el-table-column label="状态" width="110">
            <template #default="{ row }">
              <StatusBadge :tone="row.acknowledged ? 'ok' : 'warn'" :label="row.acknowledged ? '已确认' : '未确认'" />
            </template>
          </el-table-column>
          <el-table-column label="操作" width="100" fixed="right">
            <template #default="{ row }">
              <el-button v-if="!row.acknowledged" size="small" link type="primary" :disabled="readonly" @click="ackAlert(row.id)">确认</el-button>
            </template>
          </el-table-column>
        </el-table>
        <div class="nx-table-footer">
          <el-pagination
            v-model:current-page="alertPager.page.value"
            v-model:page-size="alertPager.pageSize.value"
            :page-sizes="alertPager.pageSizes"
            :total="alertPager.total.value"
            layout="total, sizes, prev, pager, next"
            size="small"
          />
        </div>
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
          <el-button size="small" type="primary" :disabled="role !== 'superadmin'" :loading="saving" @click="saveNotify">保存</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-form label-width="180px" size="small" style="max-width: 560px" :disabled="role !== 'superadmin'">
          <el-form-item label="站内通知（默认开启）"><el-switch v-model="notifyForm.in_app_enabled" /></el-form-item>
          <el-form-item label="Telegram Chat ID（可选）"><el-input v-model="notifyForm.telegram_chat_id" /></el-form-item>
          <el-form-item label="SMTP 服务器（可选）"><el-input v-model="notifyForm.smtp_server" /></el-form-item>
          <el-form-item label="独立出站模式">
            <div>
              <el-select v-model="notifyForm.outbound_mode" style="width: 220px">
                <el-option label="直连" value="direct_wan" />
                <el-option label="代理" value="strict_proxy" />
              </el-select>
              <div class="nx-field-hint">选择「代理」时，若代理服务不可用将报错中止，不会自动降级为直连。</div>
            </div>
          </el-form-item>
        </el-form>
      </el-card>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest, createSubmitLock, formatErrorMessage } from './api'
import { copyText, usePagination } from './composables'
import { notifyError, notifySuccess } from './notify'
import NxIcon from './NxIcon.vue'
import StatusBadge from './StatusBadge.vue'
import { formatLocalDateTime } from './time'
import { formatCapacityGFromMiB } from './units'

const props = defineProps<{ activeId: string; role: string }>()
const readonly = computed(() => props.role === 'readonly')
const loading = ref(false)
const saving = ref(false)
const testing = ref(false)
const loadErr = ref('')
const logSearch = ref('')
const logLevelFilter = ref('all')
const alertFilter = ref('all')
const auditSearch = ref('')
const submitLock = createSubmitLock()

const logTitles: Record<string, string> = {
  'LOG-01': '系统日志',
  'LOG-02': '网络日志',
  'LOG-03': '组件日志',
}

const logData = reactive<{ lines: string[]; note: string; budget_mib: number }>({ lines: [], note: '', budget_mib: 256 })
const auditEntries = ref<any[]>([])
const alerts = ref<any[]>([])
const notifyForm = reactive({ in_app_enabled: true, telegram_chat_id: '', smtp_server: '', outbound_mode: 'direct_wan' })

const filteredLogLines = computed(() => {
  const q = logSearch.value.trim().toLowerCase()
  return logData.lines.filter((l) => {
    const low = l.toLowerCase()
    if (logLevelFilter.value === 'error' && !low.includes('err') && !low.includes('fail') && !low.includes('crit')) return false
    if (logLevelFilter.value === 'warn' && !low.includes('warn')) return false
    if (!q) return true
    return low.includes(q)
  })
})

const filteredAlerts = computed(() => {
  if (alertFilter.value === 'unack') return alerts.value.filter((a) => !a.acknowledged)
  if (alertFilter.value === 'ack') return alerts.value.filter((a) => a.acknowledged)
  return alerts.value
})

const filteredAudit = computed(() => {
  const q = auditSearch.value.trim().toLowerCase()
  if (!q) return auditEntries.value
  return auditEntries.value.filter((a) => JSON.stringify(a).toLowerCase().includes(q))
})
const auditPager = usePagination(filteredAudit, 20)
const alertPager = usePagination(filteredAlerts, 20)

async function loadLogs() {
  loading.value = true
  loadErr.value = ''
  const scope = props.activeId === 'LOG-02' ? 'network' : props.activeId === 'LOG-03' ? 'components' : 'system'
  try {
    const res = await apiRequest<any>(`/api/v1/logs?scope=${scope}`)
    logData.lines = res.lines || []
    logData.note = res.note || ''
    logData.budget_mib = res.budget_mib || 256
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  } finally {
    loading.value = false
  }
}

async function loadAudit() {
  loading.value = true
  loadErr.value = ''
  try {
    const res = await apiRequest<{ entries: any[] }>('/api/v1/audit')
    auditEntries.value = (res.entries || []).slice().reverse()
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  } finally {
    loading.value = false
  }
}

async function loadOpsState() {
  loading.value = true
  loadErr.value = ''
  try {
    const res = await apiRequest<any>('/api/v1/logs/alerts')
    alerts.value = res.alerts || []
    if (res.notify_channel) Object.assign(notifyForm, res.notify_channel)
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  } finally {
    loading.value = false
  }
}

async function ackAlert(id: string) {
  try {
    await apiRequest('/api/v1/logs/alerts/ack', { method: 'POST', body: JSON.stringify({ id }) })
    notifySuccess('告警已确认')
    await loadOpsState()
  } catch (e: any) {
    notifyError('确认告警失败', formatErrorMessage(e))
  }
}

async function saveNotify() {
  await submitLock.run('log-notify-save', async () => {
    saving.value = true
    try {
      await apiRequest('/api/v1/logs/notify', { method: 'POST', body: JSON.stringify(notifyForm) })
      notifySuccess('通知渠道配置已保存')
    } catch (e: any) {
      notifyError('保存通知渠道失败', `${formatErrorMessage(e)}（当前表单草稿已保留）`)
    } finally {
      saving.value = false
    }
  })
}

async function testNotify() {
  await submitLock.run('log-notify-test', async () => {
    testing.value = true
    try {
      const res = await apiRequest<any>('/api/v1/logs/notify/test', { method: 'POST', body: JSON.stringify(notifyForm) })
      notifySuccess('测试通知已触发', res.detail || res.status || '成功')
    } catch (e: any) {
      notifyError('发送测试通知失败', formatErrorMessage(e))
    } finally {
      testing.value = false
    }
  })
}

function refresh() {
  if (props.activeId === 'LOG-04') void loadAudit()
  else if (props.activeId === 'LOG-05' || props.activeId === 'LOG-06') void loadOpsState()
  else void loadLogs()
}

watch(() => props.activeId, refresh)
onMounted(refresh)
</script>

<style scoped>
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}

.log-panel.is-viewport-fill {
  display: flex;
  flex-direction: column;
  height: calc(100vh - var(--nx-top-h, 57px) - 48px);
  min-height: 540px;
}

.log-panel.is-viewport-fill .log-fill-card {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.log-panel.is-viewport-fill .log-fill-card :deep(.el-card__body) {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.mono-box {
  background: #0f172a;
  color: #e2e8f0;
  padding: 12px;
  border-radius: 6px;
  flex: 1;
  min-height: 320px;
  overflow: auto;
  font-size: 12px;
  line-height: 1.55;
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
}
</style>
