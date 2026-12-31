<template>
  <div class="np-overview" v-loading="loading">
    <!-- 1. 顶部实时状态指标卡 -->
    <div class="np-kpi-grid">
      <el-card shadow="never" class="np-kpi-card">
        <div class="np-kpi-label">服务状态</div>
        <div class="np-kpi-val">
          <StatusBadge
            :tone="status?.running ? 'ok' : (status?.manual_stopped ? 'warn' : 'neutral')"
            :label="status?.running ? '运行中' : (status?.manual_stopped ? '已手动暂停' : '已停止')"
          />
        </div>
        <div class="np-kpi-sub nx-mono">
          {{ status?.running ? `PID ${status.pid} · 运行 ${status.uptime || '—'}` : '基础路由与直连网络不受影响' }}
        </div>
      </el-card>

      <el-card shadow="never" class="np-kpi-card">
        <div class="np-kpi-label">sing-box 内核</div>
        <div class="np-kpi-val nx-mono">{{ shortVersion(status?.singbox_version) }}</div>
        <div class="np-kpi-sub">
          通道：{{ channelLabel(status?.singbox_channel) }} · 内存 {{ status?.memory_usage || '—' }}
        </div>
      </el-card>

      <el-card shadow="never" class="np-kpi-card">
        <div class="np-kpi-label">最近应用状态</div>
        <div class="np-kpi-val">
          <StatusBadge
            :tone="applyTone(status?.apply_status?.last_apply_result)"
            :label="applyLabel(status?.apply_status?.last_apply_result)"
          />
        </div>
        <div class="np-kpi-sub nx-mono">
          {{ status?.apply_status?.active_updated_at || '尚未生成运行配置' }}
        </div>
      </el-card>

      <el-card shadow="never" class="np-kpi-card">
        <div class="np-kpi-label">活跃连接与流量</div>
        <div class="np-kpi-val nx-mono">{{ connOnline ? `${connections.length} 条连接` : '接口离线' }}</div>
        <div class="np-kpi-sub nx-mono">
          {{ connOnline ? `↑ ${formatBytes(uploadTotal)} · ↓ ${formatBytes(downloadTotal)}` : '启动核心后实时统计' }}
        </div>
      </el-card>
    </div>

    <!-- 2. 配置就绪速览（3 格点击直达对应配置页签） -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <strong>配置资源就绪</strong>
          <el-button size="small" link type="primary" @click="emit('switch-tab', 'PRO-03:template')">前往配置管理</el-button>
        </div>
      </template>

      <div class="np-res-grid">
        <div class="np-res-item" @click="emit('switch-tab', 'PRO-03:template')">
          <div class="np-res-head">
            <span class="np-res-title">配置模板</span>
            <StatusBadge :tone="status?.profile_valid ? 'ok' : 'err'" :label="status?.profile_valid ? '就绪' : '异常'" />
          </div>
          <div class="np-res-sub">main-profile.json（统一管理 TUN、代理 DNS 与分流规则）</div>
        </div>

        <div class="np-res-item" @click="emit('switch-tab', 'PRO-03:subscriptions')">
          <div class="np-res-head">
            <span class="np-res-title">订阅管理</span>
            <StatusBadge :tone="(status?.nodes || 0) > 0 ? 'ok' : 'neutral'" :label="`${status?.nodes || 0} 个节点`" />
          </div>
          <div class="np-res-sub">已配置 {{ status?.subscriptions || 0 }} 个订阅源 · 点击维护订阅与区域矩阵</div>
        </div>

        <div class="np-res-item" @click="emit('switch-tab', 'PRO-03:rulesets')">
          <div class="np-res-head">
            <span class="np-res-title">规则集</span>
            <StatusBadge
              :tone="(status?.rulesets_missing || 0) === 0 ? 'ok' : 'warn'"
              :label="(status?.rulesets_missing || 0) === 0 ? `${status?.rulesets_ready || 0} / ${status?.rulesets_required || 0} 就绪` : `缺失 ${status?.rulesets_missing || 0} 项`"
            />
          </div>
          <div class="np-res-sub">自动识别模板引用的 .srs 规则集并支持本地化同步</div>
        </div>
      </div>
    </el-card>

    <!-- 3. 运行控制（严格对齐原版操作逻辑，统一纯文本按钮风格） -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <strong>运行控制</strong>
          <div style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-button size="small" @click="stepToolsOpen = !stepToolsOpen">
              {{ stepToolsOpen ? '收起单步工具' : '单步工具' }}
            </el-button>
            <el-button
              size="small"
              type="primary"
              :disabled="readonly || opBusy"
              :loading="runningOp === 'one-click'"
              @click="runOneClick"
            >
              一键生成并应用
            </el-button>
          </div>
        </div>
      </template>

      <div v-if="stepToolsOpen" class="np-step-bar">
        <el-button size="small" :disabled="readonly || opBusy" :loading="runningOp === 'generate'" @click="runStep('generate', '生成配置')">生成配置</el-button>
        <el-button size="small" :disabled="opBusy" :loading="runningOp === 'check'" @click="runStep('check', '语法检查')">语法检查</el-button>
        <el-button size="small" type="primary" plain :disabled="readonly || opBusy" :loading="runningOp === 'apply'" @click="runApply">应用配置</el-button>
        <el-button size="small" :disabled="readonly || opBusy" :loading="runningOp === 'restart'" @click="runServiceControl('restart', '重启服务')">重启服务</el-button>
        <el-button size="small" type="danger" plain :disabled="readonly || opBusy" :loading="runningOp === 'stop'" @click="runServiceControl('stop', '停止服务')">停止服务</el-button>
        <el-button
          size="small"
          type="warning"
          plain
          :disabled="readonly || opBusy || !status?.apply_status?.rollback_exists"
          :loading="runningOp === 'rollback'"
          @click="runRollback"
        >
          回滚配置
        </el-button>
      </div>

      <div v-if="opMessage" class="nx-notice-bar" :class="{ warn: !opOk }" style="margin-top: 10px">
        <span>ⓘ</span>
        <div>{{ opMessage }}</div>
      </div>
      <div v-else class="muted">
        点击「一键生成并应用」将依次执行：从配置模板生成候选配置 → 内核语法检查 → 原子应用（拉起失败自动回滚至上一有效版本）。
      </div>
    </el-card>

    <!-- 4. 下半区：实时连接聚合 + 连通延迟测试 -->
    <div class="np-two-col">
      <el-card shadow="never">
        <template #header>
          <div class="np-card-head">
            <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
              <strong>连接流量聚合</strong>
              <el-radio-group v-model="aggDim" size="small">
                <el-radio-button value="source">客户端</el-radio-button>
                <el-radio-button value="outbound">出站</el-radio-button>
                <el-radio-button value="group">策略组</el-radio-button>
              </el-radio-group>
            </div>
            <el-button size="small" :loading="connLoading" @click="loadConnections">刷新</el-button>
          </div>
        </template>

        <el-table :data="aggregatedRows" size="small" border empty-text="暂无活跃连接统计">
          <el-table-column prop="name" label="名称 / 标识" min-width="140" show-overflow-tooltip />
          <el-table-column prop="count" label="连接" width="68" align="right" />
          <el-table-column label="总流量" width="110" align="right">
            <template #default="{ row }">
              <span class="nx-mono">{{ formatBytes(row.total) }}</span>
            </template>
          </el-table-column>
        </el-table>
      </el-card>

      <el-card shadow="never">
        <template #header>
          <div class="np-card-head">
            <strong>连通延迟测试</strong>
            <el-button size="small" type="primary" plain :loading="probing" @click="runProbe">立即测试</el-button>
          </div>
        </template>

        <el-table :data="probeResults" size="small" border empty-text="点击「立即测试」探测代理与直连延迟">
          <el-table-column prop="name" label="目标" min-width="120" />
          <el-table-column label="状态" width="90">
            <template #default="{ row }">
              <StatusBadge :tone="row.reachable ? 'ok' : 'err'" :label="row.reachable ? '可达' : '不可达'" />
            </template>
          </el-table-column>
          <el-table-column label="延迟" width="90" align="right">
            <template #default="{ row }">
              <span class="nx-mono" :style="{ color: delayColor(row.reachable ? row.latency_ms : null) }">
                {{ row.reachable ? `${row.latency_ms} ms` : '—' }}
              </span>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { confirmDanger } from '../../../core/confirm'
import { notifyError, notifySuccess } from '../../../core/notify'
import StatusBadge from '../../../core/StatusBadge.vue'

const props = defineProps<{ role?: string }>()
const emit = defineEmits<{ (e: 'switch-tab', id: string): void }>()
const readonly = computed(() => props.role === 'readonly')

const loading = ref(false)
const status = ref<any>(null)
const stepToolsOpen = ref(false)
const runningOp = ref('')
const opMessage = ref('')
const opOk = ref(true)
const opBusy = computed(() => !!runningOp.value)

const connLoading = ref(false)
const connOnline = ref(false)
const connections = ref<any[]>([])
const uploadTotal = ref(0)
const downloadTotal = ref(0)
const aggDim = ref<'source' | 'outbound' | 'group'>('source')

const probing = ref(false)
const probeResults = ref<any[]>([])

function shortVersion(v?: string): string {
  if (!v) return '未检测到内核'
  return v.replace(/^sing-box\s+version\s+/i, '').trim()
}

function channelLabel(ch?: string): string {
  if (ch === 'beta') return '测试版'
  if (ch === 'offline') return '离线包'
  return '稳定版'
}

function applyTone(r?: string): 'ok' | 'warn' | 'err' | 'neutral' {
  if (r === 'apply_ok' || r === 'rollback_ok') return 'ok'
  if (r === 'rolled_back') return 'warn'
  if (r) return 'err'
  return 'neutral'
}

function applyLabel(r?: string): string {
  const map: Record<string, string> = {
    apply_ok: '已应用生效',
    rollback_ok: '已回滚生效',
    rolled_back: '拉起失败已自动回滚',
    check_failed: '语法检查未通过',
  }
  return r ? (map[r] || r) : '待生成'
}

function formatBytes(n?: number): string {
  const b = Number(n || 0)
  if (b >= 1024 * 1024 * 1024) return `${(b / (1024 * 1024 * 1024)).toFixed(2)} GB`
  if (b >= 1024 * 1024) return `${(b / (1024 * 1024)).toFixed(1)} MB`
  if (b >= 1024) return `${(b / 1024).toFixed(1)} KB`
  return `${b} B`
}

function delayColor(ms: number | null): string {
  if (ms == null) return '#64748b'
  if (ms < 300) return '#059669'
  if (ms < 800) return '#d97706'
  return '#dc2626'
}

const aggregatedRows = computed(() => {
  const map = new Map<string, { name: string; count: number; total: number }>()
  for (const c of connections.value) {
    let key = '未知'
    if (aggDim.value === 'source') {
      key = c.metadata?.sourceIP || '未知客户端'
    } else if (aggDim.value === 'outbound') {
      const chains = c.chains || []
      key = chains[0] || 'direct'
    } else {
      const chains = c.chains || []
      key = chains[chains.length - 1] || 'default'
    }
    const prev = map.get(key) || { name: key, count: 0, total: 0 }
    prev.count += 1
    prev.total += Number(c.upload || 0) + Number(c.download || 0)
    map.set(key, prev)
  }
  return Array.from(map.values()).sort((a, b) => b.total - a.total).slice(0, 12)
})

async function loadStatus() {
  loading.value = true
  try {
    status.value = await apiRequest<any>('/api/v1/nexproxy/core/status')
  } catch (e: any) {
    notifyError('读取代理概览失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function loadConnections() {
  connLoading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/diagnostics/connections')
    connOnline.value = !!res?.online
    connections.value = res?.connections || []
    uploadTotal.value = res?.upload_total || 0
    downloadTotal.value = res?.download_total || 0
  } catch {
    connOnline.value = false
    connections.value = []
  } finally {
    connLoading.value = false
  }
}

async function runOneClick() {
  runningOp.value = 'one-click'
  opMessage.value = '正在执行：生成配置 → 语法检查 → 原子应用...'
  opOk.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/ops/one-click', { method: 'POST', body: '{}' })
    const r = res?.result || {}
    opMessage.value = `一键生成并应用完成：节点 ${r.node_count || 0} 个，地区组 ${r.region_group_count || 0} 个，本地规则集 ${r.ruleset_localized || 0} 项。`
    opOk.value = true
    notifySuccess('一键生成并应用完成')
    await loadStatus()
  } catch (e: any) {
    opMessage.value = formatErrorMessage(e)
    opOk.value = false
    notifyError('一键生成并应用失败', opMessage.value)
  } finally {
    runningOp.value = ''
  }
}

async function runStep(step: 'generate' | 'check', label: string) {
  runningOp.value = step
  try {
    const res = await apiRequest<any>(`/api/v1/nexproxy/ops/${step}`, { method: 'POST', body: '{}' })
    if (step === 'generate') {
      const r = res?.result || {}
      opMessage.value = `候选配置已生成：节点 ${r.node_count || 0} 个，过滤高倍率 ${r.skipped_high_rate || 0} / 禁用词 ${r.skipped_banned || 0}，本地化规则集 ${r.ruleset_localized || 0} 项。`
    } else {
      opMessage.value = res?.output || '语法检查通过'
    }
    opOk.value = true
    notifySuccess(`${label}完成`)
    await loadStatus()
  } catch (e: any) {
    opMessage.value = formatErrorMessage(e)
    opOk.value = false
    notifyError(`${label}失败`, opMessage.value)
  } finally {
    runningOp.value = ''
  }
}

async function runApply() {
  const ok = await confirmDanger({
    title: '应用配置',
    message: '确认将当前候选配置原子应用为运行配置？若服务拉起失败将自动回滚至上一有效版本。',
    confirmText: '确认应用',
  })
  if (!ok) return
  runningOp.value = 'apply'
  try {
    await apiRequest('/api/v1/nexproxy/ops/apply', { method: 'POST', body: '{}' })
    opMessage.value = '运行配置已原子应用生效。'
    opOk.value = true
    notifySuccess('运行配置已应用')
    await loadStatus()
  } catch (e: any) {
    opMessage.value = formatErrorMessage(e)
    opOk.value = false
    notifyError('应用配置失败', opMessage.value)
  } finally {
    runningOp.value = ''
  }
}

async function runServiceControl(action: 'restart' | 'stop', label: string) {
  const ok = await confirmDanger({
    title: label,
    message: action === 'stop' ? '确认停止代理服务？停止后普通直连流量不受影响。' : '确认重启代理服务？短时间内代理连接将重新建立。',
    confirmText: `确认${label}`,
  })
  if (!ok) return
  runningOp.value = action
  try {
    await apiRequest('/api/v1/nexproxy/core/control', { method: 'POST', body: JSON.stringify({ action }) })
    opMessage.value = `已执行${label}。`
    opOk.value = true
    notifySuccess(`已执行${label}`)
    await loadStatus()
  } catch (e: any) {
    opMessage.value = formatErrorMessage(e)
    opOk.value = false
    notifyError(`${label}失败`, opMessage.value)
  } finally {
    runningOp.value = ''
  }
}

async function runRollback() {
  const ok = await confirmDanger({
    title: '回滚配置',
    message: '确认将运行配置回滚至上一份已留存的有效快照？',
    confirmText: '确认回滚',
  })
  if (!ok) return
  runningOp.value = 'rollback'
  try {
    await apiRequest('/api/v1/nexproxy/ops/rollback', { method: 'POST', body: '{}' })
    opMessage.value = '已回滚至上一份有效运行配置。'
    opOk.value = true
    notifySuccess('已回滚运行配置')
    await loadStatus()
  } catch (e: any) {
    opMessage.value = formatErrorMessage(e)
    opOk.value = false
    notifyError('回滚配置失败', opMessage.value)
  } finally {
    runningOp.value = ''
  }
}

async function runProbe() {
  probing.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/diagnostics/probe', { method: 'POST', body: '{}' })
    probeResults.value = res?.results || []
  } catch (e: any) {
    notifyError('连通延迟测试失败', formatErrorMessage(e))
  } finally {
    probing.value = false
  }
}

onMounted(() => {
  loadStatus()
  loadConnections()
})
</script>

<style scoped>
.np-kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 14px;
}
.np-kpi-label {
  font-size: 12px;
  color: var(--nx-muted);
  margin-bottom: 6px;
}
.np-kpi-val {
  font-size: 17px;
  font-weight: 600;
  margin-bottom: 4px;
}
.np-kpi-sub {
  font-size: 12px;
  color: var(--nx-muted);
}
.np-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}
.np-res-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}
.np-res-item {
  border: 1px solid var(--nx-border, #e2e8f0);
  border-radius: 8px;
  padding: 12px;
  cursor: pointer;
  transition: border-color 0.15s ease;
}
.np-res-item:hover {
  border-color: var(--el-color-primary);
}
.np-res-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 6px;
}
.np-res-title {
  font-weight: 600;
  font-size: 14px;
}
.np-res-sub {
  font-size: 12px;
  color: var(--nx-muted);
  line-height: 1.45;
}
.np-step-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding: 10px 12px;
  background: var(--nx-bg-subtle, #f8fafc);
  border: 1px solid var(--nx-border, #e2e8f0);
  border-radius: 8px;
}
.np-two-col {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
@media (max-width: 960px) {
  .np-kpi-grid,
  .np-res-grid,
  .np-two-col {
    grid-template-columns: 1fr;
  }
}
</style>
