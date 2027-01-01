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

    <!-- LOG-06 通知设置（NexVia + NexProxy 统一通知中心） -->
    <template v-else-if="activeId === 'LOG-06'">
      <div class="nx-pagehead">
        <div>
          <h1>通知设置</h1>
          <div class="nx-pagehead-sub">统一管理 NexVia 系统网络与 NexProxy 代理服务的告警及任务通知；主渠道采用 NexBot 网关，同时保留 Telegram 直连与 Webhook。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" :disabled="role !== 'superadmin'" :loading="testing" @click="testNotify">发送测试通知</el-button>
          <el-button size="small" type="primary" :disabled="role !== 'superadmin'" :loading="saving" @click="saveNotify">保存设置</el-button>
        </div>
      </div>

      <el-card shadow="never" style="margin-bottom: 14px">
        <template #header>
          <strong>通知渠道与基础设置</strong>
        </template>

        <el-form label-width="180px" size="small" style="max-width: 680px" :disabled="role !== 'superadmin'">
          <el-form-item label="设备名称">
            <el-input v-model="notifyForm.device_name" placeholder="例如 Home 或 NexVia" style="max-width: 280px" />
          </el-form-item>
          <el-form-item label="站内通知">
            <el-switch v-model="notifyForm.in_app_enabled" />
          </el-form-item>
          <el-form-item label="通知出站与超时">
            <div style="display: flex; align-items: center; gap: 12px; flex-wrap: wrap">
              <el-radio-group v-model="notifyForm.outbound_mode" size="small">
                <el-radio-button value="direct_wan">直连</el-radio-button>
                <el-radio-button value="strict_proxy">代理</el-radio-button>
              </el-radio-group>
              <span class="muted">超时</span>
              <el-input-number v-model="notifyForm.timeout_sec" :min="5" :max="60" style="width: 100px" />
              <span class="muted">秒</span>
            </div>
            <div class="nx-field-hint">推荐默认「直连」，即使代理服务异常也能发出告警；选择「代理」时不会自动降级。</div>
          </el-form-item>

          <el-divider content-position="left">NexBot 网关（推荐主渠道）</el-divider>

          <el-form-item label="启用 NexBot 网关">
            <el-switch v-model="notifyForm.nexbot_enabled" />
          </el-form-item>
          <el-form-item label="网关地址">
            <el-input v-model="notifyForm.nexbot_base_url" placeholder="https://nexbot.example.com（无需附加 /api/gw/v1/...）" />
          </el-form-item>
          <el-form-item label="应用标识（Service）">
            <el-input v-model="notifyForm.nexbot_service" placeholder="nexvia" style="max-width: 240px" />
          </el-form-item>
          <el-form-item label="应用令牌（API Token）">
            <div style="display: flex; gap: 8px; width: 100%; align-items: center">
              <el-input
                v-model="notifyForm.nexbot_api_token"
                type="password"
                show-password
                :placeholder="nexbotTokenConfigured ? '已配置（留空保持不变）' : '输入 NexBot 签发的 NEXBOT_API_TOKEN'"
                style="flex: 1"
              />
              <el-button v-if="nexbotTokenConfigured" size="small" plain type="warning" @click="clearNexbotToken">清除令牌</el-button>
            </div>
          </el-form-item>
          <el-form-item label="用途标识（routeKey）">
            <el-input v-model="notifyForm.nexbot_route_key" placeholder="nexvia.status" style="max-width: 280px" />
            <div class="nx-field-hint">与 NexBot 后台「应用 → 配置用途」绑定的标识一致，系统与代理事件共用。</div>
          </el-form-item>

          <el-divider content-position="left">Telegram 直连（可选备用）</el-divider>

          <el-form-item label="启用 Telegram 直连">
            <el-switch v-model="notifyForm.telegram_enabled" />
          </el-form-item>
          <el-form-item label="机器人令牌（Bot Token）">
            <div style="display: flex; gap: 8px; width: 100%; align-items: center">
              <el-input
                v-model="notifyForm.telegram_bot_token"
                type="password"
                show-password
                :placeholder="tgTokenConfigured ? '已配置（留空保持不变）' : '输入 Telegram Bot Token'"
                style="flex: 1"
              />
              <el-button v-if="tgTokenConfigured" size="small" plain type="warning" @click="clearTgToken">清除令牌</el-button>
            </div>
          </el-form-item>
          <el-form-item label="会话 ID（Chat ID）">
            <el-input v-model="notifyForm.telegram_chat_id" placeholder="例如 123456789" style="max-width: 280px" />
          </el-form-item>

          <el-divider content-position="left">通用 Webhook（可选备用）</el-divider>

          <el-form-item label="启用 Webhook">
            <el-switch v-model="notifyForm.webhook_enabled" />
          </el-form-item>
          <el-form-item label="Webhook 地址">
            <el-input v-model="notifyForm.webhook_url" placeholder="https://..." />
          </el-form-item>
        </el-form>
      </el-card>

      <el-card shadow="never">
        <template #header>
          <strong>通知事件策略</strong>
        </template>

        <el-form label-width="180px" size="small" style="max-width: 680px" :disabled="role !== 'superadmin'">
          <el-form-item label="WAN 线路离线与恢复">
            <el-switch v-model="notifyForm.sys_link_events" />
            <span class="muted" style="margin-left: 10px">通过 NexBot 原地更新（upsert）同一线路消息，避免刷屏</span>
          </el-form-item>
          <el-form-item label="配置回退与系统告警">
            <el-switch v-model="notifyForm.sys_alert_events" />
          </el-form-item>
          <el-form-item label="代理订阅刷新">
            <el-radio-group v-model="notifyForm.proxy_sub_mode" size="small">
              <el-radio-button value="off">关闭</el-radio-button>
              <el-radio-button value="fail_only">仅失败</el-radio-button>
              <el-radio-button value="all">全部结果</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="代理规则集同步">
            <el-radio-group v-model="notifyForm.proxy_ruleset_mode" size="small">
              <el-radio-button value="off">关闭</el-radio-button>
              <el-radio-button value="fail_only">仅失败</el-radio-button>
              <el-radio-button value="all">全部结果</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="代理内核更新与回滚">
            <el-switch v-model="notifyForm.proxy_core_events" />
          </el-form-item>
        </el-form>

        <div v-if="notifyForm.last_attempt_at" class="nx-notice-bar" :class="{ warn: !notifyForm.last_sent }" style="margin-top: 8px">
          <span>ⓘ</span>
          <div>
            最近投递：<span class="nx-mono">{{ formatLocalDateTime(notifyForm.last_attempt_at) }}</span>
            · 状态：<strong>{{ notifyForm.last_sent ? '已送达' : (notifyForm.last_accepted ? '网关已接受，待投递' : '失败') }}</strong>
            <span v-if="notifyForm.last_channel"> · 渠道：{{ notifyForm.last_channel }}</span>
            <span v-if="notifyForm.last_reason">（{{ notifyForm.last_reason }}）</span>
          </div>
        </div>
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
const nexbotTokenConfigured = ref(false)
const pendingClearNexbot = ref(false)
const tgTokenConfigured = ref(false)
const pendingClearTg = ref(false)

const notifyForm = reactive({
  device_name: 'NexVia',
  in_app_enabled: true,
  outbound_mode: 'direct_wan',
  timeout_sec: 15,
  nexbot_enabled: false,
  nexbot_base_url: '',
  nexbot_service: 'nexvia',
  nexbot_api_token: '',
  nexbot_route_key: 'nexvia.status',
  telegram_enabled: false,
  telegram_bot_token: '',
  telegram_chat_id: '',
  webhook_enabled: false,
  webhook_url: '',
  sys_link_events: true,
  sys_alert_events: true,
  proxy_sub_mode: 'fail_only',
  proxy_ruleset_mode: 'fail_only',
  proxy_core_events: true,
  last_attempt_at: '',
  last_sent: false,
  last_accepted: false,
  last_channel: '',
  last_job_id: '',
  last_reason: '',
})

function applyNotifyResponse(nc: any) {
  if (!nc) return
  Object.assign(notifyForm, nc)
  nexbotTokenConfigured.value = nc.nexbot_api_token === '***CONFIGURED***'
  if (nexbotTokenConfigured.value) notifyForm.nexbot_api_token = ''
  pendingClearNexbot.value = false
  tgTokenConfigured.value = nc.telegram_bot_token === '***CONFIGURED***'
  if (tgTokenConfigured.value) notifyForm.telegram_bot_token = ''
  pendingClearTg.value = false
}

function clearNexbotToken() {
  notifyForm.nexbot_api_token = ''
  nexbotTokenConfigured.value = false
  pendingClearNexbot.value = true
}

function clearTgToken() {
  notifyForm.telegram_bot_token = ''
  tgTokenConfigured.value = false
  pendingClearTg.value = true
}

function buildNotifyPayload() {
  const payload: any = { ...notifyForm }
  if (pendingClearNexbot.value && !payload.nexbot_api_token) {
    payload.nexbot_api_token = '__CLEAR__'
  } else if (nexbotTokenConfigured.value && !payload.nexbot_api_token) {
    payload.nexbot_api_token = '***CONFIGURED***'
  }
  if (pendingClearTg.value && !payload.telegram_bot_token) {
    payload.telegram_bot_token = '__CLEAR__'
  } else if (tgTokenConfigured.value && !payload.telegram_bot_token) {
    payload.telegram_bot_token = '***CONFIGURED***'
  }
  return payload
}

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
    if (res.notify_channel) applyNotifyResponse(res.notify_channel)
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
      const res = await apiRequest<any>('/api/v1/logs/notify', {
        method: 'POST',
        body: JSON.stringify(buildNotifyPayload()),
      })
      applyNotifyResponse(res)
      notifySuccess('通知设置已保存')
    } catch (e: any) {
      notifyError('保存通知设置失败', `${formatErrorMessage(e)}（当前表单草稿已保留）`)
    } finally {
      saving.value = false
    }
  })
}

async function testNotify() {
  await submitLock.run('log-notify-test', async () => {
    testing.value = true
    try {
      const res = await apiRequest<any>('/api/v1/logs/notify/test', {
        method: 'POST',
        body: JSON.stringify(buildNotifyPayload()),
      })
      if (res?.notify_channel) applyNotifyResponse(res.notify_channel)
      if (res?.delivered || res?.result?.sent) {
        notifySuccess('测试通知已送达', res?.result?.reason || '')
      } else if (res?.accepted || res?.result?.accepted) {
        notifySuccess('网关已接受，等待实际投递', res?.result?.reason || '')
      } else {
        notifyError('测试通知未送达', res?.result?.reason || '请检查渠道配置与出站设置')
      }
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
