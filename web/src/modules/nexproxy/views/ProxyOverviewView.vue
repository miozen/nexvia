<template>
  <div class="np-overview" v-loading="loading">
    <!-- 1. 顶部状态横幅（统一字号、单行紧凑） -->
    <div class="np-banner">
      <div class="np-banner-left">
        <span class="np-brand">NexProxy</span>
        <span v-if="status?.nexproxy_version" class="np-meta">{{ status.nexproxy_version }}</span>
        <StatusBadge
          :tone="status?.running ? 'ok' : (status?.manual_stopped ? 'warn' : 'neutral')"
          :label="status?.running ? '运行中' : (status?.manual_stopped ? '已暂停' : '已停止')"
        />
        <span class="np-sep">|</span>
        <span class="np-meta">sing-box {{ shortVersion(status?.singbox_version) }}</span>
        <span class="np-sep">|</span>
        <span class="np-meta">已运行 {{ status?.running ? (status.uptime || '刚刚启动') : '-' }}</span>
      </div>
      <div class="np-banner-right">
        <a
          v-if="status?.panel_settings?.dashboard_enabled && status?.panel_settings?.dashboard_url"
          :href="status.panel_settings.dashboard_url"
          target="_blank"
          rel="noopener noreferrer"
          class="np-ext-link"
        >
          打开外部面板
        </a>
        <el-button size="small" :loading="loading" @click="refreshAll">刷新</el-button>
      </div>
    </div>

    <!-- 2. 实时状态（3 格曲线卡 + 点击活跃连接展开聚合下钻） -->
    <section class="np-section">
      <div class="np-section-head">
        <span class="np-section-title">实时状态</span>
        <span class="np-source-tag">数据源: {{ metrics.sourceApi }}</span>
      </div>

      <div class="np-live-grid">
        <el-card shadow="never" class="np-live-card">
          <div class="np-live-label">上传</div>
          <div class="np-live-val">{{ formatBytesPerSec(metrics.up) }}</div>
          <div class="np-sparkline" v-html="renderSparklineSvg(upSeries, '#2563eb', '#3b82f6')" />
          <div class="np-live-sub">累计: {{ formatTotalBytes(metrics.upTotal) }}</div>
        </el-card>

        <el-card shadow="never" class="np-live-card">
          <div class="np-live-label">下载</div>
          <div class="np-live-val">{{ formatBytesPerSec(metrics.down) }}</div>
          <div class="np-sparkline" v-html="renderSparklineSvg(downSeries, '#059669', '#10b981')" />
          <div class="np-live-sub">累计: {{ formatTotalBytes(metrics.downTotal) }}</div>
        </el-card>

        <el-card shadow="never" class="np-live-card clickable" @click="toggleConnDetails">
          <div class="np-live-head-row">
            <span class="np-live-label">活跃连接</span>
            <span class="np-expand-hint">{{ connDetailsOpen ? '收起' : '展开' }}</span>
          </div>
          <div class="np-live-val">{{ metrics.connCount }}</div>
          <div class="np-sparkline" v-html="renderSparklineSvg(connSeries, '#7c3aed', '#8b5cf6')" />
          <div class="np-live-sub">代理接管连接流（点击展开详情）</div>
        </el-card>
      </div>

      <!-- 默认折叠：连接统计下钻面板 -->
      <el-card v-if="connDetailsOpen" shadow="never" style="margin-top: 10px" v-loading="connLoading">
        <div class="np-drill-bar">
          <el-radio-group v-model="connTab" size="small">
            <el-radio-button value="source">来源设备</el-radio-button>
            <el-radio-button value="outbound">出站节点</el-radio-button>
            <el-radio-button value="group">策略组</el-radio-button>
          </el-radio-group>
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <el-select v-model="connViewMode" size="small" style="width: 112px" @change="rebuildAggregated">
              <el-option label="历史累计" value="history" />
              <el-option label="当前活跃" value="active" />
            </el-select>
            <el-select v-if="connViewMode === 'history'" v-model="retention" size="small" style="width: 96px" @change="onRetentionChange">
              <el-option label="按周" value="weekly" />
              <el-option label="按月" value="monthly" />
              <el-option label="按季" value="quarterly" />
            </el-select>
            <el-button v-if="connViewMode === 'history'" size="small" @click="resetTrafficHistory">重置统计</el-button>
            <span class="np-meta">活跃: {{ connTotalCount }}</span>
            <el-button size="small" @click="fetchConnections">刷新</el-button>
          </div>
        </div>

        <el-table :data="currentAggList" size="small" border empty-text="暂无连接或累计统计数据" style="margin-top: 10px">
          <el-table-column prop="name" label="名称 / 标识" min-width="180" show-overflow-tooltip />
          <el-table-column prop="count" label="活跃连接" width="90" align="right" />
          <el-table-column label="上传流量" width="110" align="right">
            <template #default="{ row }">{{ formatTotalBytes(row.up) }}</template>
          </el-table-column>
          <el-table-column label="下载流量" width="110" align="right">
            <template #default="{ row }">{{ formatTotalBytes(row.down) }}</template>
          </el-table-column>
          <el-table-column label="总流量" width="110" align="right">
            <template #default="{ row }">
              <strong style="color: var(--el-color-primary)">{{ formatTotalBytes(row.total) }}</strong>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </section>

    <!-- 3. 延迟测试 & 网络信息（左右 2 栏并排） -->
    <section class="np-section">
      <div class="np-two-col">
        <!-- 左卡：延迟测试（2x2 站点 + 彩色迷你柱状图） -->
        <el-card shadow="never">
          <div class="np-card-head" style="margin-bottom: 12px">
            <span class="np-card-title">延迟测试</span>
            <div style="display: flex; align-items: center; gap: 8px">
              <el-select v-model="latencyInterval" size="small" style="width: 120px" @change="setupLatencyTimer">
                <el-option label="手动" value="0" />
                <el-option label="自动 · 1 分钟" value="1m" />
                <el-option label="自动 · 5 分钟" value="5m" />
                <el-option label="自动 · 15 分钟" value="15m" />
              </el-select>
              <el-button size="small" type="primary" plain :loading="latencyTesting" @click="runLatencyTests">
                {{ latencyTesting ? '测试中...' : '立即测试' }}
              </el-button>
            </div>
          </div>

          <div class="np-latency-grid">
            <div v-for="site in latencySites" :key="site.key" class="np-latency-tile">
              <div class="np-latency-name">{{ site.name }}</div>
              <div class="np-latency-row">
                <span class="np-latency-val" :style="{ color: latencyColor(lastLatency(site.key)) }">
                  {{ latencyText(lastLatency(site.key)) }}
                </span>
                <span class="np-sparkbars" v-html="renderSparkbarsSvg(latencyHistory[site.key])" />
              </div>
            </div>
          </div>

          <div class="np-card-foot">{{ latencyLastTime ? `上次测试: ${latencyLastTime}` : '尚未测试' }}</div>
        </el-card>

        <!-- 右卡：网络信息（双通道出口 IP 探测 + 隐私遮挡） -->
        <el-card shadow="never">
          <div class="np-card-head" style="margin-bottom: 12px">
            <span class="np-card-title">网络信息</span>
            <div style="display: flex; align-items: center; gap: 8px">
              <el-button size="small" text @click="netMasked = !netMasked">
                {{ netMasked ? '显示完整 IP' : '隐藏 IP' }}
              </el-button>
              <el-button size="small" :loading="netAnyLoading" @click="refreshNetworkInfo">刷新出口</el-button>
            </div>
          </div>

          <div class="np-net-channel">
            <el-select v-model="netChannels.channel1" size="small" style="width: 116px" @change="fetchNetSite(netChannels.channel1)">
              <el-option v-for="opt in netSiteOptions" :key="opt" :label="opt" :value="opt" />
            </el-select>
            <div class="np-net-line">
              <span v-if="netSiteDb[netChannels.channel1].loading" class="np-meta">正在探测出口信息...</span>
              <template v-else>
                <span class="np-net-loc">{{ formatNetLoc(netSiteDb[netChannels.channel1]) }}</span>
                <span class="np-net-ip">({{ displayIp(netSiteDb[netChannels.channel1].ip) }})</span>
              </template>
            </div>
          </div>

          <div class="np-net-divider" />

          <div class="np-net-channel">
            <el-select v-model="netChannels.channel2" size="small" style="width: 116px" @change="fetchNetSite(netChannels.channel2)">
              <el-option v-for="opt in netSiteOptions" :key="opt" :label="opt" :value="opt" />
            </el-select>
            <div class="np-net-line">
              <span v-if="netSiteDb[netChannels.channel2].loading" class="np-meta">正在探测出口信息...</span>
              <template v-else>
                <span class="np-net-loc">{{ formatNetLoc(netSiteDb[netChannels.channel2]) }}</span>
                <span class="np-net-ip">({{ displayIp(netSiteDb[netChannels.channel2].ip) }})</span>
              </template>
            </div>
          </div>

          <div class="np-card-foot">{{ networkUpdatedAt ? `更新于: ${networkUpdatedAt}` : '更新于: 尚未探测' }}</div>
        </el-card>
      </div>
    </section>

    <!-- 4. 配置资源（单卡 3 列速览，点击直达对应页签） -->
    <section class="np-section">
      <div class="np-section-head">
        <span class="np-section-title">配置资源</span>
        <el-button size="small" link type="primary" @click="emit('switch-tab', 'PRO-03:template')">配置管理</el-button>
      </div>

      <el-card shadow="never">
        <div class="np-res-grid">
          <div class="np-res-col" @click="emit('switch-tab', 'PRO-03:template')">
            <div class="np-res-head">
              <span class="np-res-name">配置模板</span>
              <span class="np-res-state" :class="status?.profile_valid ? 'ok' : 'err'">
                {{ status?.profile_valid ? '就绪' : '异常' }}
              </span>
            </div>
            <div class="np-res-sub">
              {{ status?.profile_updated_at ? `最近更新 ${status.profile_updated_at}` : '默认模板已就绪' }}
            </div>
          </div>

          <div class="np-res-col" @click="emit('switch-tab', 'PRO-03:subscriptions')">
            <div class="np-res-head">
              <span class="np-res-name">订阅管理</span>
              <span class="np-res-state" :class="(status?.nodes || 0) > 0 ? 'ok' : 'neutral'">
                {{ status?.nodes || 0 }} 个节点
              </span>
            </div>
            <div class="np-res-sub">已配置 {{ status?.subscriptions || 0 }} 个订阅源</div>
          </div>

          <div class="np-res-col" @click="emit('switch-tab', 'PRO-03:rulesets')">
            <div class="np-res-head">
              <span class="np-res-name">规则集</span>
              <span class="np-res-state" :class="(status?.rulesets_missing || 0) === 0 ? 'ok' : 'warn'">
                {{ (status?.rulesets_missing || 0) === 0 ? `${status?.rulesets_ready || 0} / ${status?.rulesets_required || 0} 就绪` : `缺失 ${status?.rulesets_missing || 0} 项` }}
              </span>
            </div>
            <div class="np-res-sub">已自动识别模板所需规则集 {{ status?.rulesets_required || 0 }} 项</div>
          </div>
        </div>
      </el-card>
    </section>

    <!-- 5. 运行控制（最下方，纯文本统一按钮风格） -->
    <section class="np-section">
      <div class="np-section-head">
        <span class="np-section-title">运行控制</span>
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
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { confirmDanger } from '../../../core/confirm'
import { notifyError, notifySuccess } from '../../../core/notify'
import StatusBadge from '../../../core/StatusBadge.vue'

const props = defineProps<{ role?: string }>()
const emit = defineEmits<{ (e: 'switch-tab', id: string): void }>()
const readonly = computed(() => props.role === 'readonly')

const loading = ref(false)
const status = ref<any>(null)

// Live metrics (3s polling, 25 points)
const MAX_POINTS = 25
const upSeries = ref<number[]>([])
const downSeries = ref<number[]>([])
const connSeries = ref<number[]>([])
const metrics = reactive({
  up: 0,
  down: 0,
  upTotal: 0,
  downTotal: 0,
  connCount: 0,
  sourceApi: 'sing-box API',
})
let metricsTimer: number | null = null
let lastMetricsTs = 0
let lastUpTotal = 0
let lastDownTotal = 0

// Collapsible connection drilldown + localStorage history
const TRAFFIC_KEY = 'nexproxy_traffic_stats_v1'
const connDetailsOpen = ref(false)
const connLoading = ref(false)
const connTab = ref<'source' | 'outbound' | 'group'>('source')
const connViewMode = ref<'history' | 'active'>('history')
const retention = ref<'weekly' | 'monthly' | 'quarterly'>('monthly')
const connTotalCount = ref(0)
const rawConnections = ref<any[]>([])
const aggData = reactive({
  sources: [] as any[],
  outbounds: [] as any[],
  groups: [] as any[],
})
const seenConns: Record<string, { up: number; down: number }> = {}

const currentAggList = computed(() => {
  if (connTab.value === 'outbound') return aggData.outbounds
  if (connTab.value === 'group') return aggData.groups
  return aggData.sources
})

// Latency test (2x2 sites + sparkbars)
const latencySites = [
  { key: 'Baidu', name: 'Baidu', url: 'https://www.baidu.com/favicon.ico' },
  { key: 'Cloudflare', name: 'Cloudflare', url: 'https://www.cloudflare.com/favicon.ico' },
  { key: 'GitHub', name: 'GitHub', url: 'https://github.githubassets.com/favicons/favicon.png' },
  { key: 'YouTube', name: 'YouTube', url: 'https://www.youtube.com/favicon.ico' },
]
const latencyInterval = ref('5m')
const latencyTesting = ref(false)
const latencyLastTime = ref('')
const latencyHistory = reactive<Record<string, number[]>>({
  Baidu: [],
  Cloudflare: [],
  GitHub: [],
  YouTube: [],
})
let latencyTimer: number | null = null

// Network exit info (2 selectable channels)
const netSiteOptions = ['ipip.net', 'ip.sb', 'ipwho.is', 'ipapi.is']
const netMasked = ref(false)
const networkUpdatedAt = ref('')
const netChannels = reactive({ channel1: 'ipip.net', channel2: 'ip.sb' })
const netSiteDb = reactive<Record<string, { url: string; region: string; ip: string; isp: string; loading: boolean }>>({
  'ipip.net': { url: 'https://myip.ipip.net/json', region: '', ip: '', isp: '', loading: false },
  'ip.sb': { url: 'https://api.ip.sb/geoip', region: '', ip: '', isp: '', loading: false },
  'ipwho.is': { url: 'https://ipwho.is/', region: '', ip: '', isp: '', loading: false },
  'ipapi.is': { url: 'https://api.ipapi.is', region: '', ip: '', isp: '', loading: false },
})
const netAnyLoading = computed(
  () => netSiteDb[netChannels.channel1].loading || netSiteDb[netChannels.channel2].loading
)

// Operations (bottom section)
const stepToolsOpen = ref(false)
const runningOp = ref('')
const opMessage = ref('')
const opOk = ref(true)
const opBusy = computed(() => !!runningOp.value)

function shortVersion(v?: string): string {
  if (!v) return '未安装'
  return v.replace(/^sing-box\s+version\s+/i, '').trim()
}

function formatBytesPerSec(bytes: number): string {
  const b = Number(bytes) || 0
  if (b < 1024) return `${b.toFixed(0)} B/s`
  if (b < 1024 * 1024) return `${(b / 1024).toFixed(1)} KB/s`
  if (b < 1024 * 1024 * 1024) return `${(b / (1024 * 1024)).toFixed(2)} MB/s`
  return `${(b / (1024 * 1024 * 1024)).toFixed(2)} GB/s`
}

function formatTotalBytes(bytes: number): string {
  const b = Number(bytes) || 0
  if (b < 1024) return `${b.toFixed(0)} B`
  if (b < 1024 * 1024) return `${(b / 1024).toFixed(1)} KB`
  if (b < 1024 * 1024 * 1024) return `${(b / (1024 * 1024)).toFixed(1)} MB`
  return `${(b / (1024 * 1024 * 1024)).toFixed(2)} GB`
}

function renderSparklineSvg(series: number[], stroke: string, fill: string): string {
  const w = 100
  const h = 32
  if (series.length < 2) {
    return `<svg viewBox="0 0 100 32" style="width:100%;height:40px;display:block" preserveAspectRatio="none"><line x1="0" y1="28" x2="100" y2="28" stroke="#cbd5e1" stroke-width="1.5" stroke-dasharray="2,2"/></svg>`
  }
  const max = Math.max(...series, 1)
  const pts = series.map((v, i) => ({
    x: Number(((i / (series.length - 1)) * w).toFixed(1)),
    y: Number((h - ((v / max) * (h - 6) + 3)).toFixed(1)),
  }))
  let d = `M ${pts[0].x},${pts[0].y}`
  for (let i = 1; i < pts.length; i++) {
    const midX = Number(((pts[i - 1].x + pts[i].x) / 2).toFixed(1))
    d += ` Q ${midX},${pts[i - 1].y} ${pts[i].x},${pts[i].y}`
  }
  const area = `${d} L 100,${h} L 0,${h} Z`
  const gid = `g-${stroke.replace('#', '')}`
  return `<svg viewBox="0 0 100 32" style="width:100%;height:40px;display:block" preserveAspectRatio="none"><defs><linearGradient id="${gid}" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" stop-color="${fill}" stop-opacity="0.28"/><stop offset="100%" stop-color="${fill}" stop-opacity="0"/></linearGradient></defs><path d="${area}" fill="url(#${gid})"/><path d="${d}" fill="none" stroke="${stroke}" stroke-width="2" stroke-linecap="round"/></svg>`
}

function renderSparkbarsSvg(values: number[]): string {
  if (!values || values.length === 0) return ''
  const w = 84
  const h = 18
  const bw = 4
  const gap = 3
  const max = Math.max(...values.map((v) => (v > 0 ? v : 0)), 100)
  const startX = Math.max(0, w - values.length * (bw + gap))
  const rects = values.map((v, i) => {
    const barH = v > 0 ? Math.max(2, Math.round((v / max) * (h - 2))) : h - 2
    const x = startX + i * (bw + gap)
    const y = h - barH
    const color = v <= 0 ? '#ef4444' : v <= 100 ? '#10b981' : v <= 250 ? '#f59e0b' : '#ef4444'
    return `<rect x="${x}" y="${y}" width="${bw}" height="${barH}" rx="1" fill="${color}"/>`
  })
  return `<svg viewBox="0 0 ${w} ${h}" style="width:${w}px;height:${h}px;display:inline-block;vertical-align:middle">${rects.join('')}</svg>`
}

function lastLatency(key: string): number | null {
  const arr = latencyHistory[key] || []
  return arr.length > 0 ? arr[arr.length - 1] : null
}

function latencyText(val: number | null): string {
  if (val == null) return '-'
  if (val <= 0) return '超时/阻断'
  return `${val} ms`
}

function latencyColor(val: number | null): string {
  if (val == null) return '#94a3b8'
  if (val <= 0) return '#ef4444'
  if (val <= 100) return '#10b981'
  if (val <= 250) return '#f59e0b'
  return '#ef4444'
}

function maskIp(ip: string): string {
  if (!ip) return '-'
  if (ip.includes(':')) {
    const parts = ip.split(':')
    return parts.length <= 2 ? ip : `${parts.slice(0, 2).join(':')}:****`
  }
  const parts = ip.split('.')
  return parts.length === 4 ? `${parts[0]}.${parts[1]}.***.***` : ip
}

function displayIp(ip: string): string {
  if (!ip) return '-'
  return netMasked.value ? maskIp(ip) : ip
}

function formatNetLoc(site: { region: string; isp: string }): string {
  const txt = [site.region, site.isp].filter(Boolean).join(' ')
  return txt || '--'
}

function nowHHMM(): string {
  const d = new Date()
  const pad = (n: number) => (n < 10 ? `0${n}` : String(n))
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`
}

async function loadStatus() {
  loading.value = true
  try {
    status.value = await apiRequest<any>('/api/v1/nexproxy/core/status')
  } catch (e: any) {
    notifyError('读取运行概览失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function pollMetrics() {
  if (document.hidden) return
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/overview/metrics')
    const conns = res?.connections || {}
    const count = Number(conns.count || 0)
    const upTot = Number(conns.upload_total || 0)
    const downTot = Number(conns.download_total || 0)
    const now = Date.now()
    let up = 0
    let down = 0
    if (lastMetricsTs > 0 && now > lastMetricsTs) {
      const dt = (now - lastMetricsTs) / 1000
      if (dt > 0.5) {
        if (lastUpTotal > 0 && upTot >= lastUpTotal) up = Math.round((upTot - lastUpTotal) / dt)
        if (lastDownTotal > 0 && downTot >= lastDownTotal) down = Math.round((downTot - lastDownTotal) / dt)
      }
    }
    lastMetricsTs = now
    if (upTot > 0) lastUpTotal = upTot
    if (downTot > 0) lastDownTotal = downTot

    metrics.up = up
    metrics.down = down
    metrics.connCount = count
    if (upTot > 0) metrics.upTotal = upTot
    if (downTot > 0) metrics.downTotal = downTot
    metrics.sourceApi = res?.source_api || 'sing-box API'

    upSeries.value = [...upSeries.value.slice(-(MAX_POINTS - 1)), up]
    downSeries.value = [...downSeries.value.slice(-(MAX_POINTS - 1)), down]
    connSeries.value = [...connSeries.value.slice(-(MAX_POINTS - 1)), count]
  } catch {
    // keep previous sample
  }
}

function loadHistoryStore() {
  try {
    const raw = localStorage.getItem(TRAFFIC_KEY)
    if (raw) {
      const parsed = JSON.parse(raw)
      if (parsed && typeof parsed === 'object') return parsed
    }
  } catch {
    // ignore
  }
  return { retention: retention.value, period_start: Date.now(), sources: {}, outbounds: {}, groups: {} }
}

function saveHistoryStore(store: any) {
  try {
    localStorage.setItem(TRAFFIC_KEY, JSON.stringify(store))
  } catch {
    // ignore
  }
}

function onRetentionChange() {
  const s = loadHistoryStore()
  s.retention = retention.value
  saveHistoryStore(s)
}

function resetTrafficHistory() {
  saveHistoryStore({ retention: retention.value, period_start: Date.now(), sources: {}, outbounds: {}, groups: {} })
  Object.keys(seenConns).forEach((k) => delete seenConns[k])
  rebuildAggregated()
}

function toggleConnDetails() {
  connDetailsOpen.value = !connDetailsOpen.value
  if (connDetailsOpen.value) fetchConnections()
}

async function fetchConnections() {
  connLoading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/diagnostics/connections')
    const list = res?.connections || []
    rawConnections.value = list
    connTotalCount.value = list.length

    const store = loadHistoryStore()
    for (const c of list) {
      const id = c.id
      if (!id) continue
      const up = Number(c.upload || 0)
      const down = Number(c.download || 0)
      const src = c.metadata?.sourceIP || '未知'
      const chains = Array.isArray(c.chains) ? c.chains : []
      const outbound = chains[0] || '直连'
      const group = chains[chains.length - 1] || '默认'
      const prev = seenConns[id]
      const dUp = prev ? Math.max(0, up - prev.up) : up
      const dDown = prev ? Math.max(0, down - prev.down) : down
      seenConns[id] = { up, down }
      if (dUp > 0 || dDown > 0) {
        for (const [bucket, key] of [
          [store.sources, src],
          [store.outbounds, outbound],
          [store.groups, group],
        ] as const) {
          if (!bucket[key]) bucket[key] = { up: 0, down: 0 }
          bucket[key].up += dUp
          bucket[key].down += dDown
        }
      }
    }
    saveHistoryStore(store)
    rebuildAggregated()
  } catch {
    rawConnections.value = []
    connTotalCount.value = 0
  } finally {
    connLoading.value = false
  }
}

function rebuildAggregated() {
  const build = (map: Record<string, { count: number; up: number; down: number }>) =>
    Object.entries(map)
      .map(([name, v]) => ({ name, count: v.count, up: v.up, down: v.down, total: v.up + v.down }))
      .sort((a, b) => b.total - a.total)
      .slice(0, 15)

  const sm: Record<string, { count: number; up: number; down: number }> = {}
  const om: Record<string, { count: number; up: number; down: number }> = {}
  const gm: Record<string, { count: number; up: number; down: number }> = {}

  if (connViewMode.value === 'history') {
    const store = loadHistoryStore()
    for (const [k, v] of Object.entries<any>(store.sources || {})) sm[k] = { count: 0, up: v.up || 0, down: v.down || 0 }
    for (const [k, v] of Object.entries<any>(store.outbounds || {})) om[k] = { count: 0, up: v.up || 0, down: v.down || 0 }
    for (const [k, v] of Object.entries<any>(store.groups || {})) gm[k] = { count: 0, up: v.up || 0, down: v.down || 0 }
  }

  for (const c of rawConnections.value) {
    const src = c.metadata?.sourceIP || '未知'
    const chains = Array.isArray(c.chains) ? c.chains : []
    const out = chains[0] || '直连'
    const grp = chains[chains.length - 1] || '默认'
    const up = Number(c.upload || 0)
    const down = Number(c.download || 0)
    for (const [m, key] of [
      [sm, src],
      [om, out],
      [gm, grp],
    ] as const) {
      if (!m[key]) m[key] = { count: 0, up: 0, down: 0 }
      m[key].count += 1
      if (connViewMode.value === 'active') {
        m[key].up += up
        m[key].down += down
      }
    }
  }
  aggData.sources = build(sm)
  aggData.outbounds = build(om)
  aggData.groups = build(gm)
}

function probeImg(url: string): Promise<number | null> {
  return new Promise((resolve) => {
    const start = Date.now()
    const img = new Image()
    let settled = false
    const finish = (ok: boolean) => {
      if (settled) return
      settled = true
      img.onload = img.onerror = null
      resolve(ok ? Date.now() - start : null)
    }
    img.onload = () => finish(true)
    img.onerror = () => finish(false)
    window.setTimeout(() => finish(false), 3000)
    img.src = `${url}?_t=${Date.now()}`
  })
}

async function runLatencyTests() {
  if (latencyTesting.value) return
  latencyTesting.value = true
  try {
    await Promise.all(
      latencySites.map(async (s) => {
        const ms = await probeImg(s.url)
        const arr = latencyHistory[s.key] || []
        arr.push(ms != null && ms > 0 ? ms : -1)
        if (arr.length > 10) arr.shift()
        latencyHistory[s.key] = [...arr]
      })
    )
    latencyLastTime.value = nowHHMM()
  } finally {
    latencyTesting.value = false
  }
}

function setupLatencyTimer() {
  if (latencyTimer) {
    window.clearInterval(latencyTimer)
    latencyTimer = null
  }
  const map: Record<string, number> = { '1m': 60000, '5m': 300000, '15m': 900000 }
  const ms = map[latencyInterval.value] || 0
  if (ms > 0) {
    latencyTimer = window.setInterval(() => {
      if (!document.hidden) runLatencyTests()
    }, ms)
  }
}

async function fetchNetSite(siteKey: string) {
  const target = netSiteDb[siteKey]
  if (!target) return
  target.loading = true
  const ctrl = new AbortController()
  const t = window.setTimeout(() => ctrl.abort(), 3500)
  try {
    const resp = await fetch(target.url, { cache: 'no-store', signal: ctrl.signal })
    const data = await resp.json()
    if (siteKey === 'ipip.net' && data?.data?.ip) {
      target.ip = data.data.ip
      target.region = [data.data.country_name, data.data.region_name, data.data.city_name].filter(Boolean).join(' ')
      target.isp = data.data.isp || ''
    } else if (siteKey === 'ip.sb' && data?.ip) {
      target.ip = data.ip
      target.region = [data.country, data.city].filter(Boolean).join(' ')
      target.isp = [data.asn ? `AS${data.asn}` : '', data.isp || data.organization].filter(Boolean).join(' ')
    } else if (siteKey === 'ipwho.is' && data?.ip) {
      target.ip = data.ip
      target.region = [data.country, data.region, data.city].filter(Boolean).join(' ')
      target.isp = [data.connection?.asn ? `AS${data.connection.asn}` : '', data.connection?.isp || data.connection?.org].filter(Boolean).join(' ')
    } else if (siteKey === 'ipapi.is' && data?.ip) {
      target.ip = data.ip
      target.region = [data.location?.country, data.location?.city].filter(Boolean).join(' ')
      target.isp = data.company?.name || (data.asn ? `AS${data.asn.asn} ${data.asn.org || ''}` : '')
    }
    networkUpdatedAt.value = nowHHMM()
  } catch {
    // keep existing values
  } finally {
    window.clearTimeout(t)
    target.loading = false
  }
}

async function refreshNetworkInfo() {
  await Promise.all([fetchNetSite(netChannels.channel1), fetchNetSite(netChannels.channel2)])
}

async function refreshAll() {
  await Promise.all([loadStatus(), pollMetrics()])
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

onMounted(() => {
  loadStatus()
  pollMetrics()
  metricsTimer = window.setInterval(pollMetrics, 3000)
  setupLatencyTimer()
})

onBeforeUnmount(() => {
  if (metricsTimer) window.clearInterval(metricsTimer)
  if (latencyTimer) window.clearInterval(latencyTimer)
})
</script>

<style scoped>
.np-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
  padding: 0 0 12px;
  margin-bottom: 16px;
  border-bottom: 1px solid var(--nx-border, #e2e8f0);
}
.np-banner-left,
.np-banner-right {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}
.np-brand {
  font-size: 16px;
  font-weight: 700;
  color: var(--nx-text, #0f172a);
}
.np-meta {
  font-size: 13px;
  color: var(--nx-muted, #64748b);
}
.np-sep {
  color: var(--nx-border, #cbd5e1);
}
.np-ext-link {
  font-size: 13px;
  font-weight: 600;
  color: var(--el-color-primary);
  text-decoration: none;
}
.np-section {
  margin-bottom: 18px;
}
.np-section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 10px;
  flex-wrap: wrap;
}
.np-section-title {
  font-size: 15px;
  font-weight: 700;
  color: var(--nx-text, #0f172a);
}
.np-source-tag {
  font-size: 12px;
  color: var(--nx-muted, #64748b);
  background: var(--nx-bg-subtle, #f1f5f9);
  padding: 2px 8px;
  border-radius: 4px;
}
.np-live-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}
.np-live-card.clickable {
  cursor: pointer;
  user-select: none;
}
.np-live-head-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.np-expand-hint {
  font-size: 12px;
  color: var(--el-color-primary);
  font-weight: 500;
}
.np-live-label {
  font-size: 12px;
  color: var(--nx-muted, #64748b);
  margin-bottom: 4px;
}
.np-live-val {
  font-size: 22px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  color: var(--nx-text, #0f172a);
  margin-bottom: 6px;
}
.np-live-sub {
  font-size: 12px;
  color: var(--nx-muted, #94a3b8);
  margin-top: 6px;
}
.np-drill-bar,
.np-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}
.np-card-title {
  font-size: 14px;
  font-weight: 700;
  color: var(--nx-text, #0f172a);
}
.np-two-col {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}
.np-latency-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}
.np-latency-tile {
  padding: 8px 10px;
  background: var(--nx-bg-subtle, #f8fafc);
  border: 1px solid var(--nx-border, #f1f5f9);
  border-radius: 6px;
}
.np-latency-name {
  font-size: 12px;
  color: var(--nx-muted, #64748b);
  margin-bottom: 4px;
}
.np-latency-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}
.np-latency-val {
  font-size: 15px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}
.np-card-foot {
  font-size: 12px;
  color: var(--nx-muted, #94a3b8);
  margin-top: 10px;
}
.np-net-channel {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 4px 0;
}
.np-net-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  font-size: 13px;
}
.np-net-loc {
  font-weight: 600;
  color: var(--nx-text, #1e293b);
}
.np-net-ip {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  color: var(--nx-muted, #475569);
}
.np-net-divider {
  height: 1px;
  background: var(--nx-border, #f1f5f9);
  margin: 8px 0;
}
.np-res-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}
.np-res-col {
  padding: 6px 10px;
  border-radius: 6px;
  cursor: pointer;
  transition: background 0.15s ease;
}
.np-res-col:hover {
  background: var(--nx-bg-subtle, #f8fafc);
}
.np-res-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 4px;
}
.np-res-name {
  font-size: 13px;
  color: var(--nx-muted, #64748b);
  font-weight: 500;
}
.np-res-state {
  font-size: 13px;
  font-weight: 700;
}
.np-res-state.ok {
  color: #059669;
}
.np-res-state.warn {
  color: #d97706;
}
.np-res-state.err {
  color: #dc2626;
}
.np-res-state.neutral {
  color: var(--nx-text, #0f172a);
}
.np-res-sub {
  font-size: 12px;
  color: var(--nx-muted, #94a3b8);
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
@media (max-width: 960px) {
  .np-live-grid,
  .np-two-col,
  .np-res-grid {
    grid-template-columns: 1fr;
  }
}
</style>
