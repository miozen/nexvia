<template>
  <div class="ovw-root">
    <div class="ovw-pagehead">
      <div>
        <h1>系统概览</h1>
        <div class="ovw-sub">查看基础联网、物理网口、实时流量、分流状态及可选组件的实际运行情况。</div>
      </div>
      <div class="ovw-actions">
        <el-button size="small" class="ovw-refresh-btn" @click="loadFull(false)" :loading="manualLoading">刷新</el-button>
      </div>
    </div>

    <div v-if="err" class="nx-error-box">
      <span>{{ err }}</span>
      <el-button size="small" type="danger" plain @click="loadFull(false)">重试</el-button>
    </div>

    <div v-if="data && !data.omnia_installed" class="ovw-notice">
      <span>ⓘ</span>
      <div>当前为独立基础路由模式，代理服务及其他可选组件尚未安装，普通上网、DNS 与防火墙均独立运行。</div>
    </div>

    <template v-if="data">
      <!-- 1. Top 4 KPI Summary Strip -->
      <div class="ovw-grid ovw-g4">
        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>基础联网</h2>
            <StatusBadge :tone="wanOnlineCount > 0 ? 'ok' : 'warn'" :label="wanOnlineCount > 0 ? '已连接' : '待配置'" />
          </div>
          <div class="ovw-num">{{ wanOnlineCount > 0 ? '正常' : '未接通' }}</div>
          <div class="ovw-muted-sm">{{ wanKpiSub }}</div>
        </section>

        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>实时速率</h2>
            <StatusBadge tone="info" label="物理网卡" />
          </div>
          <div class="ovw-num">{{ latestSpeedDisplay.value }} <span class="ovw-unit">{{ latestSpeedDisplay.unit }}</span></div>
          <div class="ovw-muted-sm">↑ {{ formatSpeedText(latestRate.txBps) }} · 累计 ↓ {{ formatTrafficGB(totalTraffic.rx) }}</div>
        </section>

        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>在线终端</h2>
            <JumpLink label="终端监控" @click="go('MON-02')" />
          </div>
          <div class="ovw-num">{{ leaseList.length }} <span class="ovw-unit">台</span></div>
          <div class="ovw-muted-sm">实时 DHCP 活跃租约</div>
        </section>

        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>系统运行</h2>
            <StatusBadge :tone="data.quality === 'OK' ? 'ok' : 'warn'" :label="data.quality === 'OK' ? '正常' : '降级'" />
          </div>
          <div class="ovw-num">{{ formatUptime(data.runtime_state?.runtime?.uptime_seconds) }}</div>
          <div class="ovw-muted-sm">{{ data.resources?.os_pretty_name || 'Debian Stable · amd64' }}</div>
        </section>
      </div>

      <!-- 2. WAN Status + Physical RJ45 Interfaces -->
      <div class="ovw-grid ovw-split">
        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>外网状态</h2>
            <JumpLink label="外网设置" @click="go('NET-02')" />
          </div>
          <el-table :data="wanSummary" size="small" border empty-text="尚未配置 WAN 线路">
            <el-table-column prop="name" label="线路" width="90" />
            <el-table-column prop="interface" label="物理口" width="95" />
            <el-table-column prop="modeLabel" label="接入方式" width="95" />
            <el-table-column label="链路状态" width="108">
              <template #default="{ row }">
                <StatusBadge :tone="row.up ? 'ok' : 'warn'" :label="row.up ? '已连接' : '未连接'" />
              </template>
            </el-table-column>
            <el-table-column label="实时地址">
              <template #default="{ row }"><span class="nx-mono">{{ row.addrs }}</span></template>
            </el-table-column>
          </el-table>
          <div class="ovw-line" />
          <div class="ovw-kv">
            <span>主机名称</span><span class="nx-mono">{{ data.runtime_state?.runtime?.hostname || data.hostname || '-' }}</span>
            <span>内核版本</span><span class="nx-mono">{{ data.resources?.kernel_release || '-' }}</span>
            <span>转发状态</span><span>IPv4 {{ forwardFlag(data.runtime_state?.runtime?.ipv4_forward) }} · IPv6 {{ forwardFlag(data.runtime_state?.runtime?.ipv6_forward) }}</span>
          </div>
        </section>

        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>物理网络接口</h2>
            <JumpLink label="接口管理" @click="go('NET-01')" />
          </div>
          <div v-if="physicalPorts.length > 0" class="ovw-portgrid">
            <div v-for="p in physicalPorts" :key="p.name" class="ovw-port" :class="{ up: p.up }">
              <svg viewBox="0 0 58 42" class="ovw-rj45" aria-hidden="true">
                <rect x="3" y="3" width="52" height="35" rx="4" fill="#243b54" />
                <path d="M12 10h34v20h-10v5H22v-5H12z" fill="#aebcc9" />
                <rect x="16" y="11" width="2" height="9" fill="#edf2f7" />
                <rect x="21" y="11" width="2" height="9" fill="#edf2f7" />
                <rect x="26" y="11" width="2" height="9" fill="#edf2f7" />
                <rect x="31" y="11" width="2" height="9" fill="#edf2f7" />
                <rect x="36" y="11" width="2" height="9" fill="#edf2f7" />
                <rect x="41" y="11" width="2" height="9" fill="#edf2f7" />
                <circle cx="8" cy="7" r="2.5" :fill="p.up ? '#46c178' : '#6f7c89'" />
                <circle cx="50" cy="7" r="2.5" :fill="p.up ? '#e6bd60' : '#6f7c89'" />
              </svg>
              <div class="ovw-port-name nx-mono">{{ p.name }}</div>
              <div class="ovw-port-role">{{ p.role }} · {{ p.speed }}</div>
              <div class="ovw-port-ip nx-mono" :title="p.ip || p.mac">{{ p.ip || p.mac || '-' }}</div>
            </div>
          </div>
          <div v-else class="ovw-muted-sm">暂未检测到物理以太网口</div>
          <div class="ovw-line" />
          <div class="ovw-muted-sm">
            {{ primaryLanSummary }} · 管理地址 <span class="nx-mono">{{ primaryLanCidr }}</span>
          </div>
        </section>
      </div>

      <!-- 3. Real-time Traffic SVG Chart + Level-1 Split Status -->
      <div class="ovw-grid ovw-split">
        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>实时流量趋势</h2>
            <JumpLink label="线路监控" @click="go('MON-01')" />
          </div>
          <div class="ovw-chart-legend">
            <span>实时速率（{{ chartUseMB ? 'MB/s' : 'KB/s' }}）</span>
            <span><i class="dot dl" />下载 {{ formatSpeedText(latestRate.rxBps) }}　<i class="dot ul" />上传 {{ formatSpeedText(latestRate.txBps) }}</span>
          </div>
          <svg viewBox="0 0 560 140" class="ovw-chart" preserveAspectRatio="none">
            <defs>
              <linearGradient id="nxDlFill" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stop-color="#c9dfff" stop-opacity="0.7" />
                <stop offset="100%" stop-color="#f9fbff" stop-opacity="0.1" />
              </linearGradient>
            </defs>
            <g v-for="(tick, idx) in chartTicks" :key="idx">
              <text x="2" :y="tick.y + 3" font-size="10" fill="#8191a3">{{ tick.label }}</text>
              <line x1="36" x2="556" :y1="tick.y" :y2="tick.y" stroke="#e3eaf2" stroke-dasharray="3 4" />
            </g>
            <path v-if="dlAreaPath" :d="dlAreaPath" fill="url(#nxDlFill)" />
            <path v-if="dlLinePath" :d="dlLinePath" fill="none" stroke="#2563eb" stroke-width="2" />
            <path v-if="ulLinePath" :d="ulLinePath" fill="none" stroke="#0d9488" stroke-width="2" />
          </svg>
          <div class="ovw-traffic-foot">
            <span>累计接收：<strong class="nx-mono">{{ formatTrafficGB(totalTraffic.rx) }}</strong></span>
            <span>累计发送：<strong class="nx-mono">{{ formatTrafficGB(totalTraffic.tx) }}</strong></span>
            <span>统计接口：{{ nonLoopbackTraffic.length }} 个</span>
          </div>
        </section>

        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>分流状态</h2>
            <div style="display: flex; gap: 10px">
              <JumpLink label="一级分流" @click="go('POL-01')" />
              <JumpLink label="代理服务" @click="go('PRO-01')" />
            </div>
          </div>
          <el-table :data="splitRows" size="small" border>
            <el-table-column prop="family" label="地址族" width="85" />
            <el-table-column label="实际状态" min-width="165">
              <template #default="{ row }">
                <StatusBadge :tone="row.tone" :label="row.state" />
              </template>
            </el-table-column>
            <el-table-column prop="iplist" label="国内地址库" />
          </el-table>
          <div class="ovw-line" />
          <div class="ovw-kv">
            <span>代理服务</span><span>{{ data.omnia_installed ? '已安装（独立运行）' : '未安装（普通基础路由模式）' }}</span>
            <span>绑定直连库</span><span class="nx-mono">{{ data.base_config?.config?.policy?.level1_v4_list_id || 'cn_ipv4' }} / {{ data.base_config?.config?.policy?.level1_v6_list_id || 'cn_ipv6' }}</span>
            <span>当前地址库版本</span><span class="nx-mono" :title="data.iplist?.active_id || ''">{{ formatSnapshotVersion(data.iplist?.active_id) }}</span>
            <span>自定义分流</span><span>{{ (data.base_config?.config?.policy?.custom_paths || []).filter((r: any) => r.enabled).length }} 条启用</span>
          </div>
          <div class="ovw-muted-sm" style="margin-top: 8px">
            一级分流负责国内直连与非国内交付，二级规则由独立代理服务处理；未安装代理时自动保持原生直连。
          </div>
        </section>
      </div>

      <!-- 4. Terminals + System Resources + Alerts & Maintenance -->
      <div class="ovw-grid ovw-g3">
        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>终端概览</h2>
            <JumpLink label="查看更多" @click="go('MON-02')" />
          </div>
          <el-table :data="leaseList.slice(0, 5)" size="small" border empty-text="当前无活跃 DHCP 租约">
            <el-table-column label="IP 地址" width="128">
              <template #default="{ row }"><span class="nx-mono">{{ row.ip }}</span></template>
            </el-table-column>
            <el-table-column prop="hostname" label="主机名" show-overflow-tooltip />
          </el-table>
        </section>

        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>系统资源</h2>
            <JumpLink label="资源详情" @click="go('MON-05')" />
          </div>
          <div class="ovw-metric">
            <span class="ovw-m-label">CPU</span>
            <div class="ovw-track"><span :style="{ width: cpuPercent + '%' }" /></div>
            <span class="ovw-m-val nx-mono">{{ data.resources?.cpu_cores ?? '-' }} 核 · {{ load1m }}</span>
          </div>
          <div class="ovw-metric">
            <span class="ovw-m-label">内存</span>
            <div class="ovw-track"><span :style="{ width: memPercent + '%' }" /></div>
            <span class="ovw-m-val nx-mono">{{ memPercent }}%</span>
          </div>
          <div class="ovw-metric">
            <span class="ovw-m-label">硬盘</span>
            <div class="ovw-track"><span :style="{ width: diskPercent + '%' }" /></div>
            <span class="ovw-m-val nx-mono">{{ diskPercent }}%</span>
          </div>
          <div class="ovw-line" />
          <div class="ovw-muted-sm">
            内存可用 <span class="nx-mono">{{ formatCapacityGFromMiB(data.resources?.mem_avail_mib) }} / {{ formatCapacityGFromMiB(data.resources?.mem_total_mib) }}</span>
            · 硬盘已用 <span class="nx-mono">{{ diskUsedLabel }} / {{ diskTotalLabel }}</span>（剩余 <span class="nx-mono">{{ diskAvailLabel }}</span>）
          </div>
        </section>

        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>告警与维护</h2>
            <JumpLink label="备份恢复" @click="go('SYS-08')" />
          </div>
          <div class="ovw-rowlist">
            <div>
              <span>配置恢复点</span>
              <span class="ovw-spacer" />
              <StatusBadge
                :tone="data.runtime_state?.boundaries?.has_last_good ? 'ok' : 'warn'"
                :label="data.runtime_state?.boundaries?.has_last_good ? 'v' + data.runtime_state.boundaries.last_good_version : '暂无'"
              />
            </div>
            <div>
              <span>防失联保护</span>
              <span class="ovw-spacer" />
              <StatusBadge
                :tone="data.runtime_state?.boundaries?.trial_pending ? 'warn' : 'ok'"
                :label="data.runtime_state?.boundaries?.trial_pending ? '试生效待确认' : '运行稳定'"
              />
            </div>
            <div>
              <span>操作审计记录</span>
              <span class="ovw-spacer" />
              <JumpLink :label="`${data.audit_count ?? 0} 条`" @click="go('LOG-04')" />
            </div>
          </div>
        </section>
      </div>

      <!-- 5. Optional Components Table (Clean Overview Columns) -->
      <section class="ovw-card">
        <div class="ovw-cardhead">
          <h2>可选组件状态</h2>
          <JumpLink label="组件管理中心" @click="go('SYS-03')" />
        </div>
        <el-table :data="data.components || []" size="small" border empty-text="当前未安装可选组件">
          <el-table-column label="组件名称" min-width="180">
            <template #default="{ row }">{{ compDisplayName(row) }}</template>
          </el-table-column>
          <el-table-column label="安装状态" width="140">
            <template #default="{ row }">
              <StatusBadge
                :tone="isCompInstalled(row) ? 'info' : 'neutral'"
                :label="isCompInstalled(row) ? '已安装' : '未安装'"
              />
            </template>
          </el-table-column>
          <el-table-column label="运行状态" width="160">
            <template #default="{ row }">
              <StatusBadge :tone="componentRunTone(row)" :label="componentRunLabel(row)" />
            </template>
          </el-table-column>
          <el-table-column label="管理" width="120">
            <template #default="{ row }">
              <JumpLink label="管理详情" @click="go(componentRoute(row.id))" />
            </template>
          </el-table-column>
        </el-table>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { apiRequest, createLatestRequester, formatErrorMessage } from './api'
import { isAnyEditorActive } from './composables'
import { notifyError } from './notify'
import { formatCapacityGFromMiB, formatSpeedParts, formatSpeedText, formatTrafficGB } from './units'
import { formatSnapshotVersion } from './time'
import JumpLink from './JumpLink.vue'
import StatusBadge from './StatusBadge.vue'
import { formatLanPortSummary, formatLogicalName, formatNicSpeed, isPhysicalInterface } from './nic'

const emit = defineEmits<{
  (e: 'navigate', menuId: string): void
}>()

interface RatePoint {
  ts: number
  rxBps: number
  txBps: number
}

const loading = ref(false)
const manualLoading = ref(false)
const err = ref('')
const data = ref<Record<string, any> | null>(null)
const rateHistory = ref<RatePoint[]>([])
let prevSample: { ts: number; rx: number; tx: number } | null = null
let refreshTimer: ReturnType<typeof setInterval> | null = null

function compDisplayName(row: any): string {
  const raw = String(row?.display_name || row?.id || '').trim()
  if (row?.id === 'omnia' && (!raw || raw.toLowerCase() === 'omnia')) return 'NexProxy'
  return raw || '-'
}

function go(menuId: string) {
  emit('navigate', menuId)
}

function componentRoute(id: string): string {
  switch (id) {
    case 'omnia':
      return 'PRO-01'
    case 'paopaodns':
      return 'SYS-03'
    case 'substore':
      return 'SYS-03'
    case 'cloudflared':
      return 'EXT-02'
    case 'ddns':
      return 'EXT-03'
    case 'docker':
      return 'SYS-04'
    default:
      return 'SYS-03'
  }
}

const nonLoopbackTraffic = computed(() => {
  const list = data.value?.resources?.traffic || []
  return list.filter((t: any) => t.interface && t.interface !== 'lo')
})

const totalTraffic = computed(() => {
  let rx = 0
  let tx = 0
  for (const t of nonLoopbackTraffic.value) {
    rx += Number(t.rx_bytes || 0)
    tx += Number(t.tx_bytes || 0)
  }
  return { rx, tx }
})

const latestRate = computed(() => {
  if (rateHistory.value.length === 0) return { rxBps: 0, txBps: 0 }
  return rateHistory.value[rateHistory.value.length - 1]
})

const latestSpeedDisplay = computed(() => {
  const parts = formatSpeedParts(latestRate.value.rxBps)
  return parts || { value: '未知', unit: '' }
})

const wanSummary = computed(() => {
  const wans = data.value?.base_config?.config?.wans || []
  const ifaces = data.value?.runtime_state?.runtime?.interfaces || []
  return wans.map((w: any) => {
    const live = ifaces.find((i: any) => i.name === w.interface)
    const modeLabel = w.mode === 'pppoe' ? 'PPPoE 拨号' : w.mode === 'static' ? '静态 IP' : 'DHCP'
    return {
      name: w.name,
      interface: w.interface,
      modeLabel,
      up: Boolean(live?.up),
      addrs: (live?.addrs || []).join(', ') || '-',
    }
  })
})

const wanOnlineCount = computed(() => wanSummary.value.filter((w: any) => w.up).length)

const wanKpiSub = computed(() => {
  if (wanSummary.value.length === 0) return '尚未配置外网接口'
  const first = wanSummary.value[0]
  return `${first.name} (${first.modeLabel}) · ${wanOnlineCount.value}/${wanSummary.value.length} 线路在线`
})

const primaryLanCidr = computed(() => {
  const lans = data.value?.base_config?.config?.lans || []
  return lans[0]?.cidr || '10.10.10.1/24'
})

const primaryLanSummary = computed(() => {
  const lans = data.value?.base_config?.config?.lans || []
  if (lans.length === 0) return 'LAN1：未绑定物理网口'
  return `${formatLogicalName(lans[0].name)}：${formatLanPortSummary(lans[0])}`
})

const physicalPorts = computed(() => {
  const ifaces = data.value?.runtime_state?.runtime?.interfaces || []
  const wans = data.value?.base_config?.config?.wans || []
  const lans = data.value?.base_config?.config?.lans || []
  const lanRoleByPort = new Map<string, string>()
  for (const l of lans) {
    const label = formatLogicalName(l.name)
    for (const m of l.members || []) lanRoleByPort.set(m, label)
  }
  return ifaces
    .filter((i: any) => isPhysicalInterface(i))
    .map((i: any) => {
      const wanMatch = wans.find((w: any) => w.interface === i.name)
      let role = '未绑定'
      if (wanMatch) role = formatLogicalName(wanMatch.name || 'WAN1')
      else if (lanRoleByPort.has(i.name)) role = lanRoleByPort.get(i.name)!
      return {
        name: i.name,
        mac: i.mac || '',
        up: typeof i.carrier === 'boolean' ? i.carrier : Boolean(i.up),
        speed: formatNicSpeed(i),
        role,
        ip: (i.addrs || [])[0] || '',
      }
    })
})

const leaseList = computed(() => data.value?.dhcp_leases?.leases || [])

const splitRows = computed(() => {
  const pol = data.value?.base_config?.config?.policy || {}
  const omnia = Boolean(data.value?.omnia_installed)
  const ipVerRaw = data.value?.iplist?.active_id || ''
  const ipVer = formatSnapshotVersion(ipVerRaw)
  const mk = (family: string, enabled: boolean): { family: string; state: string; tone: 'ok' | 'warn' | 'neutral'; iplist: string } => {
    if (!enabled) return { family, state: '普通路由 · 已关闭', tone: 'neutral', iplist: ipVer }
    if (!omnia) return { family, state: '普通路由 · 代理未装', tone: 'neutral', iplist: ipVer }
    if (!ipVerRaw) return { family, state: '普通路由 · 无地址库', tone: 'warn', iplist: '未导入' }
    return { family, state: '一级分流已开启', tone: 'ok', iplist: ipVer }
  }
  return [mk('IPv4', Boolean(pol.enable_level1_cn_v4)), mk('IPv6', Boolean(pol.enable_level1_cn_v6))]
})

const load1m = computed(() => {
  const raw = String(data.value?.resources?.load_avg || '')
  return raw.split(' ')[0] || '0.00'
})

const cpuPercent = computed(() => {
  const cores = Math.max(1, Number(data.value?.resources?.cpu_cores || 1))
  const l = parseFloat(load1m.value) || 0
  return Math.min(100, Math.max(2, Math.round((l / cores) * 100)))
})

const memPercent = computed(() => {
  const total = Number(data.value?.resources?.mem_total_mib || 0)
  const avail = Number(data.value?.resources?.mem_avail_mib || 0)
  if (!total) return 0
  return Math.min(100, Math.max(0, Math.round(((total - avail) / total) * 100)))
})

const diskPercent = computed(() => {
  const sysDisk = data.value?.resources?.disk_storage?.system_disk
  if (sysDisk && Number(sysDisk.filesystem_total_bytes || 0) > 0) {
    return Math.min(100, Math.max(0, Math.round(Number(sysDisk.used_percent || 0))))
  }
  const total = Number(data.value?.resources?.root_total_mib || 0)
  const free = Number(data.value?.resources?.root_free_mib || 0)
  if (!total) return 0
  return Math.min(100, Math.max(0, Math.round(((total - free) / total) * 100)))
})

const diskUsedLabel = computed(() => {
  const sysDisk = data.value?.resources?.disk_storage?.system_disk
  if (sysDisk && Number(sysDisk.filesystem_total_bytes || 0) > 0) {
    return formatCapacityGFromMiB(Number(sysDisk.filesystem_used_bytes || 0) / (1024 * 1024))
  }
  const total = Number(data.value?.resources?.root_total_mib || 0)
  const free = Number(data.value?.resources?.root_free_mib || 0)
  return formatCapacityGFromMiB(Math.max(0, total - free))
})

const diskTotalLabel = computed(() => {
  const sysDisk = data.value?.resources?.disk_storage?.system_disk
  if (sysDisk && Number(sysDisk.filesystem_total_bytes || 0) > 0) {
    return formatCapacityGFromMiB(Number(sysDisk.filesystem_total_bytes || 0) / (1024 * 1024))
  }
  return formatCapacityGFromMiB(data.value?.resources?.root_total_mib)
})

const diskAvailLabel = computed(() => {
  const sysDisk = data.value?.resources?.disk_storage?.system_disk
  if (sysDisk && Number(sysDisk.filesystem_total_bytes || 0) > 0) {
    return formatCapacityGFromMiB(Number(sysDisk.filesystem_avail_bytes || 0) / (1024 * 1024))
  }
  return formatCapacityGFromMiB(data.value?.resources?.root_free_mib)
})

const chartMaxBps = computed(() => {
  let m = 1024 // at least 1 KB/s scale
  for (const p of rateHistory.value) {
    if (p.rxBps > m) m = p.rxBps
    if (p.txBps > m) m = p.txBps
  }
  return m * 1.25
})

const chartUseMB = computed(() => chartMaxBps.value >= 1024 * 1024)

const chartTicks = computed(() => {
  const maxBps = chartMaxBps.value
  const div = chartUseMB.value ? 1024 * 1024 : 1024
  const maxUnit = maxBps / div
  return [0, 1, 2, 3, 4].map((i) => ({
    y: 12 + i * 29,
    label: ((maxUnit * (4 - i)) / 4).toFixed(maxUnit < 10 ? 1 : 0),
  }))
})

function buildLine(key: 'rxBps' | 'txBps'): string {
  const pts = rateHistory.value
  if (pts.length === 0) return ''
  const max = chartMaxBps.value
  const x0 = 36
  const x1 = 556
  const y0 = 12
  const y1 = 128
  if (pts.length === 1) {
    const y = y1 - (pts[0][key] / max) * (y1 - y0)
    return `M${x0} ${y.toFixed(1)} L${x1} ${y.toFixed(1)}`
  }
  return pts
    .map((p, idx) => {
      const x = x0 + (idx / (pts.length - 1)) * (x1 - x0)
      const y = y1 - Math.min(1, p[key] / max) * (y1 - y0)
      return `${idx === 0 ? 'M' : 'L'}${x.toFixed(1)} ${y.toFixed(1)}`
    })
    .join(' ')
}

const dlLinePath = computed(() => buildLine('rxBps'))
const ulLinePath = computed(() => buildLine('txBps'))
const dlAreaPath = computed(() => {
  if (!dlLinePath.value) return ''
  return `${dlLinePath.value} L556 128 L36 128 Z`
})

function isCompInstalled(row: any): boolean {
  const s = String(row?.state || '').toUpperCase()
  return Boolean(row?.installed) || (s !== '' && s !== 'NOT_INSTALLED')
}

function componentRunLabel(row: any): string {
  const s = String(row?.state || '').toUpperCase()
  if (s === 'RUNNING' || s === 'ACTIVE') return '运行中'
  if (s === 'STOPPED') return '已停止'
  if (s === 'PENDING_CONFIG') return '待配置'
  if (s === 'FAILED' || s === 'ERROR') return '运行异常'
  if (s === 'NOT_INSTALLED' || !isCompInstalled(row)) return '未运行'
  return '未知状态'
}

function componentRunTone(row: any): 'ok' | 'warn' | 'err' | 'info' | 'neutral' {
  const s = String(row?.state || '').toUpperCase()
  if (s === 'RUNNING' || s === 'ACTIVE') return 'ok'
  if (s === 'FAILED' || s === 'ERROR') return 'err'
  if (s === 'PENDING_CONFIG' || s === 'STOPPED') return 'warn'
  return 'neutral'
}

function forwardFlag(value: unknown): string {
  if (value === '1') return '已开启'
  if (value === '0') return '未开启'
  return '未知'
}

function formatUptime(sec?: number): string {
  if (sec == null || Number.isNaN(Number(sec))) return '未知'
  const s = Math.max(0, Math.floor(Number(sec)))
  const d = Math.floor(s / 86400)
  const h = Math.floor((s % 86400) / 3600)
  const m = Math.floor((s % 3600) / 60)
  if (d > 0) return `${d} 天 ${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}`
  if (h > 0) return `${h} 小时 ${m} 分`
  return `${m} 分钟`
}

const latestOverview = createLatestRequester()

async function loadFull(silent = false) {
  if (silent && isAnyEditorActive()) return
  if (loading.value && silent) return
  loading.value = true
  if (!silent) manualLoading.value = true
  err.value = ''
  try {
    const res = await latestOverview.run((signal) =>
      apiRequest<Record<string, any>>('/api/v1/overview/full', { signal }),
    )
    if (res.stale || !res.data) return
    const resp = res.data
    data.value = resp
    const now = Date.now()
    let rx = 0
    let tx = 0
    for (const t of resp?.resources?.traffic || []) {
      if (t.interface && t.interface !== 'lo') {
        rx += Number(t.rx_bytes || 0)
        tx += Number(t.tx_bytes || 0)
      }
    }
    if (prevSample && now > prevSample.ts) {
      const dt = (now - prevSample.ts) / 1000
      const rxBps = Math.max(0, (rx - prevSample.rx) / dt)
      const txBps = Math.max(0, (tx - prevSample.tx) / dt)
      rateHistory.value.push({ ts: now, rxBps, txBps })
      if (rateHistory.value.length > 24) rateHistory.value.shift()
    } else if (rateHistory.value.length === 0) {
      rateHistory.value.push({ ts: now, rxBps: 0, txBps: 0 })
    }
    prevSample = { ts: now, rx, tx }
  } catch (e: any) {
    if (e?.name === 'AbortError') return
    const msgText = formatErrorMessage(e)
    err.value = msgText
    if (!silent) notifyError('刷新系统概览失败', msgText)
  } finally {
    loading.value = false
    manualLoading.value = false
  }
}

onMounted(() => {
  loadFull(true)
  refreshTimer = setInterval(() => {
    if (!loading.value) loadFull(true)
  }, 5000)
})

onBeforeUnmount(() => {
  latestOverview.cancel()
  if (refreshTimer) clearInterval(refreshTimer)
})
</script>

<style scoped>
.ovw-root {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.ovw-pagehead {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.ovw-pagehead h1 {
  margin: 0 0 4px;
  font-size: 22px;
  font-weight: 700;
  color: var(--nx-ink);
}

.ovw-sub {
  font-size: 13px;
  color: var(--nx-muted);
}

.ovw-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.ovw-refresh-btn {
  min-width: 72px;
}

.ovw-notice {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 11px 14px;
  border-radius: 6px;
  background: #edf4ff;
  border: 1px solid #dbe6f7;
  color: #274970;
  font-size: 13px;
}

.ovw-grid {
  display: grid;
  gap: 14px;
}

.ovw-g4 {
  grid-template-columns: repeat(4, minmax(0, 1fr));
}

.ovw-g3 {
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.ovw-split {
  grid-template-columns: 1.35fr 1fr;
}

.ovw-card {
  background: var(--nx-white);
  border: 1px solid var(--nx-border);
  border-radius: 8px;
  padding: 16px;
  min-width: 0;
}

.ovw-cardhead {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 12px;
}

.ovw-cardhead h2 {
  margin: 0;
  font-size: 15px;
  font-weight: 650;
  color: var(--nx-ink);
}

.ovw-num {
  font-size: 24px;
  font-weight: 650;
  color: var(--nx-ink);
  letter-spacing: -0.02em;
  margin-bottom: 4px;
}

.ovw-unit {
  font-size: 13px;
  font-weight: 400;
  color: var(--nx-muted);
}

.ovw-muted-sm {
  font-size: 12px;
  color: var(--nx-muted);
}

.ovw-line {
  height: 1px;
  background: #e7edf4;
  margin: 12px 0;
}

.ovw-kv {
  display: grid;
  grid-template-columns: 96px 1fr;
  gap: 8px 12px;
  font-size: 13px;
}

.ovw-kv > span:nth-child(odd) {
  color: var(--nx-muted);
}

.ovw-portgrid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(112px, 1fr));
  gap: 10px;
}

.ovw-port {
  border: 1px solid var(--nx-border);
  background: #f8fafc;
  border-radius: 6px;
  text-align: center;
  padding: 10px 6px;
}

.ovw-port.up {
  border-color: #b7dfc6;
  background: #f7fcf9;
}

.ovw-rj45 {
  display: block;
  margin: 0 auto 6px;
  width: 52px;
  height: 38px;
}

.ovw-port-name {
  font-size: 12px;
  font-weight: 650;
  color: var(--nx-ink);
}

.ovw-port-role {
  font-size: 11px;
  color: var(--nx-muted);
  margin-top: 2px;
}

.ovw-port-ip {
  font-size: 11px;
  color: #6b7f96;
  margin-top: 2px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ovw-chart-legend {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  font-size: 12px;
  color: var(--nx-muted);
  margin-bottom: 6px;
}

.dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  margin-right: 4px;
}

.dot.dl {
  background: #2563eb;
}

.dot.ul {
  background: #0d9488;
}

.ovw-chart {
  width: 100%;
  height: 140px;
  display: block;
}

.ovw-traffic-foot {
  display: flex;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 12px;
  color: var(--nx-muted);
  margin-top: 6px;
}

.ovw-metric {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 10px 0;
  font-size: 13px;
}

.ovw-m-label {
  width: 46px;
  color: var(--nx-muted);
  flex: none;
}

.ovw-track {
  flex: 1;
  height: 8px;
  background: #eaf0f5;
  border-radius: 8px;
  overflow: hidden;
}

.ovw-track > span {
  display: block;
  height: 100%;
  background: #3b82f6;
  border-radius: 8px;
}

.ovw-m-val {
  min-width: 72px;
  text-align: right;
  font-size: 12px;
  color: var(--nx-ink);
}

.ovw-rowlist > div {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 0;
  border-bottom: 1px solid #e9edf3;
  font-size: 13px;
}

.ovw-rowlist > div:last-child {
  border-bottom: 0;
}

.ovw-spacer {
  flex: 1;
}

@media (max-width: 1180px) {
  .ovw-g4 {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .ovw-split,
  .ovw-g3 {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 560px) {
  .ovw-g4 {
    grid-template-columns: 1fr;
  }
}
</style>
