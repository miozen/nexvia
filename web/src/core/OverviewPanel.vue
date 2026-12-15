<template>
  <div class="ovw-root">
    <div class="ovw-pagehead">
      <div>
        <h1>系统概览</h1>
        <div class="ovw-sub">查看基础联网、物理网口、实时流量、分流状态及可选组件的实际运行情况。</div>
      </div>
      <div class="ovw-actions">
        <span class="ovw-sample nx-mono" v-if="data?.sampled_at_utc">最近采样 {{ formatLocalClock(data.sampled_at_utc) }}</span>
        <el-switch v-model="autoRefresh" size="small" active-text="5 秒刷新" inactive-text="暂停" />
        <el-button size="small" class="ovw-refresh-btn" @click="loadFull(false)" :loading="manualLoading">刷新</el-button>
      </div>
    </div>

    <el-alert v-if="err" :title="err" type="error" :closable="false" style="margin-bottom: 14px" />

    <div v-if="data && !data.omnia_installed" class="ovw-notice">
      <span>ⓘ</span>
      <div>当前为独立基础路由模式，代理服务及其他可选组件尚未安装，普通上网、DNS 与防火墙均独立运行。</div>
    </div>

    <template v-if="data">
      <!-- 1. Top 4 KPI Summary Strip -->
      <div class="ovw-grid ovw-g4">
        <section class="ovw-card">
          <div class="ovw-cardhead"><h2>基础联网</h2><span class="nx-badge" :class="wanOnlineCount > 0 ? 'ok' : 'warn'">{{ wanOnlineCount > 0 ? '已连接' : '待配置' }}</span></div>
          <div class="ovw-num">{{ wanOnlineCount > 0 ? '正常' : '未接通' }}</div>
          <div class="ovw-muted-sm">{{ wanKpiSub }}</div>
        </section>

        <section class="ovw-card">
          <div class="ovw-cardhead"><h2>实时速率</h2><span class="nx-badge info">物理网卡</span></div>
          <div class="ovw-num">{{ latestRate.rxMbps.toFixed(2) }} <span class="ovw-unit">Mbps</span></div>
          <div class="ovw-muted-sm">↑ {{ latestRate.txMbps.toFixed(2) }} Mbps · 累计 ↓ {{ formatBytes(totalTraffic.rx) }}</div>
        </section>

        <section class="ovw-card">
          <div class="ovw-cardhead"><h2>在线终端</h2><button type="button" class="ovw-jump" @click="go('MON-02')">终端监控 ↗</button></div>
          <div class="ovw-num">{{ leaseList.length }} <span class="ovw-unit">台</span></div>
          <div class="ovw-muted-sm">实时 DHCP 活跃租约</div>
        </section>

        <section class="ovw-card">
          <div class="ovw-cardhead"><h2>系统运行</h2><span class="nx-badge ok">{{ data.quality === 'OK' ? '实时' : '降级' }}</span></div>
          <div class="ovw-num">{{ formatUptime(data.runtime_state?.runtime?.uptime_seconds) }}</div>
          <div class="ovw-muted-sm">{{ data.resources?.os_pretty_name || 'Debian Stable · amd64' }}</div>
        </section>
      </div>

      <!-- 2. WAN Status + Physical RJ45 Interfaces -->
      <div class="ovw-grid ovw-split">
        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>外网状态</h2>
            <button type="button" class="ovw-jump" @click="go('NET-02')">外网设置 ↗</button>
          </div>
          <el-table :data="wanSummary" size="small" border empty-text="尚未配置 WAN 线路">
            <el-table-column prop="name" label="线路" width="90" />
            <el-table-column prop="interface" label="物理口" width="95" />
            <el-table-column prop="modeLabel" label="接入方式" width="95" />
            <el-table-column label="链路状态" width="95">
              <template #default="{ row }">
                <span class="nx-badge" :class="row.up ? 'ok' : 'warn'">{{ row.up ? '已连接' : '未连接' }}</span>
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
            <span>转发状态</span><span>IPv4 {{ data.runtime_state?.runtime?.ipv4_forward ? '已开启' : '未开启' }} · IPv6 {{ data.runtime_state?.runtime?.ipv6_forward ? '已开启' : '未开启' }}</span>
          </div>
        </section>

        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>物理网络接口</h2>
            <button type="button" class="ovw-jump" @click="go('NET-01')">接口管理 ↗</button>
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
              <div class="ovw-port-role">{{ p.role }} · {{ p.up ? '已连通' : '未插线' }}</div>
              <div class="ovw-port-ip nx-mono" :title="p.ip || p.mac">{{ p.ip || p.mac || '-' }}</div>
            </div>
          </div>
          <div v-else class="ovw-muted-sm">暂未检测到物理以太网口</div>
          <div class="ovw-line" />
          <div class="ovw-muted-sm">
            管理地址 <span class="nx-mono">{{ primaryLanCidr }}</span> · 仅限受信任局域网访问
          </div>
        </section>
      </div>

      <!-- 3. Real-time Traffic SVG Chart + Level-1 Split Status -->
      <div class="ovw-grid ovw-split">
        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>实时流量趋势</h2>
            <button type="button" class="ovw-jump" @click="go('MON-01')">线路监控 ↗</button>
          </div>
          <div class="ovw-chart-legend">
            <span>实时吞吐（Mbps · 5 秒采样窗口）</span>
            <span><i class="dot dl" />下载 {{ latestRate.rxMbps.toFixed(2) }} Mbps　<i class="dot ul" />上传 {{ latestRate.txMbps.toFixed(2) }} Mbps</span>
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
            <span>累计接收：<strong class="nx-mono">{{ formatBytes(totalTraffic.rx) }}</strong></span>
            <span>累计发送：<strong class="nx-mono">{{ formatBytes(totalTraffic.tx) }}</strong></span>
            <span>统计接口：{{ nonLoopbackTraffic.length }} 个</span>
          </div>
        </section>

        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>分流状态</h2>
            <div style="display: flex; gap: 8px">
              <button type="button" class="ovw-jump" @click="go('POL-01')">一级分流 ↗</button>
              <button type="button" class="ovw-jump" @click="go('PRO-01')">代理服务 ↗</button>
            </div>
          </div>
          <el-table :data="splitRows" size="small" border>
            <el-table-column prop="family" label="地址族" width="85" />
            <el-table-column label="实际状态" min-width="155">
              <template #default="{ row }">
                <span class="nx-badge" :class="row.cls">{{ row.state }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="iplist" label="国内地址库" />
          </el-table>
          <div class="ovw-line" />
          <div class="ovw-kv">
            <span>代理组件</span><span>{{ data.omnia_installed ? '已安装（独立运行）' : '未安装（普通基础路由模式）' }}</span>
            <span>当前地址库</span><span class="nx-mono">{{ data.iplist?.active_id || '未导入' }}</span>
          </div>
          <div class="ovw-muted-sm" style="margin-top: 8px">
            一级分流负责国内直连与非国内交付，二级规则由独立代理组件处理；未安装代理时自动保持原生直连。
          </div>
        </section>
      </div>

      <!-- 4. Terminals + System Resources + Alerts & Maintenance -->
      <div class="ovw-grid ovw-g3">
        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>终端概览</h2>
            <button type="button" class="ovw-jump" @click="go('MON-02')">查看更多 ↗</button>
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
            <button type="button" class="ovw-jump" @click="go('MON-05')">资源详情 ↗</button>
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
            <span class="ovw-m-label">根分区</span>
            <div class="ovw-track"><span :style="{ width: rootPercent + '%' }" /></div>
            <span class="ovw-m-val nx-mono">{{ rootPercent }}%</span>
          </div>
          <div class="ovw-line" />
          <div class="ovw-muted-sm">
            可用内存 <span class="nx-mono">{{ data.resources?.mem_avail_mib ?? '-' }} / {{ data.resources?.mem_total_mib ?? '-' }} MiB</span>
            · 根分区剩余 <span class="nx-mono">{{ data.resources?.root_free_mib ?? '-' }} MiB</span>
          </div>
        </section>

        <section class="ovw-card">
          <div class="ovw-cardhead">
            <h2>告警与维护</h2>
            <button type="button" class="ovw-jump" @click="go('SYS-08')">备份恢复 ↗</button>
          </div>
          <div class="ovw-rowlist">
            <div>
              <span>配置恢复点</span>
              <span class="ovw-spacer" />
              <span class="nx-badge" :class="data.runtime_state?.boundaries?.has_last_good ? 'ok' : 'warn'">
                {{ data.runtime_state?.boundaries?.has_last_good ? 'v' + data.runtime_state.boundaries.last_good_version : '暂无' }}
              </span>
            </div>
            <div>
              <span>防失联保护</span>
              <span class="ovw-spacer" />
              <span class="nx-badge" :class="data.runtime_state?.boundaries?.trial_pending ? 'warn' : 'ok'">
                {{ data.runtime_state?.boundaries?.trial_pending ? '试生效待确认' : '运行稳定' }}
              </span>
            </div>
            <div>
              <span>操作审计记录</span>
              <span class="ovw-spacer" />
              <button type="button" class="ovw-jump" @click="go('LOG-04')">{{ data.audit_count ?? 0 }} 条 ↗</button>
            </div>
          </div>
        </section>
      </div>

      <!-- 5. Optional Components Table -->
      <section class="ovw-card">
        <div class="ovw-cardhead">
          <h2>可选组件状态</h2>
          <button type="button" class="ovw-jump" @click="go('SYS-03')">组件管理中心 ↗</button>
        </div>
        <el-table :data="data.components || []" size="small" border empty-text="当前未安装可选组件">
          <el-table-column prop="display_name" label="组件名称" min-width="180" />
          <el-table-column label="安装与运行状态" width="160">
            <template #default="{ row }">
              <span class="nx-badge" :class="componentBadgeClass(row.state)">{{ componentStateLabel(row.state) }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="license" label="开源许可" width="150" />
          <el-table-column label="本地隔离端点" min-width="170">
            <template #default="{ row }"><span class="nx-mono">{{ row.loopback_bind || '-' }}</span></template>
          </el-table-column>
        </el-table>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { apiRequest } from './api'
import { formatLocalClock } from './time'

const emit = defineEmits<{
  (e: 'navigate', menuId: string): void
}>()

interface RatePoint {
  ts: number
  rxMbps: number
  txMbps: number
}

const loading = ref(false)
const manualLoading = ref(false)
const err = ref('')
const data = ref<Record<string, any> | null>(null)
const rateHistory = ref<RatePoint[]>([])
let prevSample: { ts: number; rx: number; tx: number } | null = null

function go(menuId: string) {
  emit('navigate', menuId)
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
  if (rateHistory.value.length === 0) return { rxMbps: 0, txMbps: 0 }
  return rateHistory.value[rateHistory.value.length - 1]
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

const physicalPorts = computed(() => {
  const ifaces = data.value?.runtime_state?.runtime?.interfaces || []
  const wans = data.value?.base_config?.config?.wans || []
  const lans = data.value?.base_config?.config?.lans || []
  const lanMembers = new Set<string>()
  for (const l of lans) {
    for (const m of l.members || []) lanMembers.add(m)
  }
  return ifaces
    .filter((i: any) => {
      const n = String(i.name || '')
      return n !== 'lo' && !n.startsWith('br_') && !n.startsWith('docker') && !n.startsWith('veth')
    })
    .map((i: any) => {
      const wanMatch = wans.find((w: any) => w.interface === i.name)
      let role = '空闲'
      if (wanMatch) role = wanMatch.name || 'WAN'
      else if (lanMembers.has(i.name)) role = 'LAN'
      return {
        name: i.name,
        mac: i.mac || '',
        up: Boolean(i.up),
        role,
        ip: (i.addrs || [])[0] || '',
      }
    })
})

const leaseList = computed(() => data.value?.dhcp_leases?.leases || [])

const splitRows = computed(() => {
  const pol = data.value?.base_config?.config?.policy || {}
  const omnia = Boolean(data.value?.omnia_installed)
  const ipVer = data.value?.iplist?.active_id || ''
  const mk = (family: string, enabled: boolean) => {
    if (!enabled) return { family, state: '普通路由 · 已关闭', cls: '', iplist: ipVer || '未导入' }
    if (!omnia) return { family, state: '普通路由 · 代理未装', cls: '', iplist: ipVer || '未导入' }
    if (!ipVer) return { family, state: '普通路由 · 无地址库', cls: 'warn', iplist: '未导入' }
    return { family, state: '一级分流已开启', cls: 'ok', iplist: ipVer }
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

const rootPercent = computed(() => {
  const total = Number(data.value?.resources?.root_total_mib || 0)
  const free = Number(data.value?.resources?.root_free_mib || 0)
  if (!total) return 0
  return Math.min(100, Math.max(0, Math.round(((total - free) / total) * 100)))
})

const chartMax = computed(() => {
  let m = 1
  for (const p of rateHistory.value) {
    if (p.rxMbps > m) m = p.rxMbps
    if (p.txMbps > m) m = p.txMbps
  }
  return Math.ceil(m * 1.25)
})

const chartTicks = computed(() => {
  const max = chartMax.value
  return [0, 1, 2, 3, 4].map((i) => ({
    y: 12 + i * 29,
    label: ((max * (4 - i)) / 4).toFixed(max < 5 ? 1 : 0),
  }))
})

function buildLine(key: 'rxMbps' | 'txMbps'): string {
  const pts = rateHistory.value
  if (pts.length === 0) return ''
  const max = chartMax.value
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

const dlLinePath = computed(() => buildLine('rxMbps'))
const ulLinePath = computed(() => buildLine('txMbps'))
const dlAreaPath = computed(() => {
  if (!dlLinePath.value) return ''
  return `${dlLinePath.value} L556 128 L36 128 Z`
})

function componentStateLabel(state: string): string {
  if (state === 'running' || state === 'active') return '运行中'
  if (state === 'installed' || state === 'stopped') return '已安装 · 未启动'
  if (state === 'not_installed') return '未安装'
  return state || '未知'
}

function componentBadgeClass(state: string): string {
  if (state === 'running' || state === 'active') return 'ok'
  if (state === 'installed' || state === 'stopped') return 'info'
  return ''
}

function formatBytes(n: number): string {
  if (!n) return '0 B'
  const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB']
  let v = n
  let i = 0
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v.toFixed(1)} ${units[i]}`
}

function formatUptime(sec?: number): string {
  if (sec == null || Number.isNaN(Number(sec))) return '-'
  const s = Math.max(0, Math.floor(Number(sec)))
  const d = Math.floor(s / 86400)
  const h = Math.floor((s % 86400) / 3600)
  const m = Math.floor((s % 3600) / 60)
  if (d > 0) return `${d} 天 ${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}`
  if (h > 0) return `${h} 小时 ${m} 分`
  return `${m} 分钟`
}

async function loadFull(silent = false) {
  if (loading.value) return
  loading.value = true
  if (!silent) manualLoading.value = true
  err.value = ''
  try {
    const resp = await apiRequest<Record<string, any>>('/api/v1/overview/full')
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
      const rxMbps = Math.max(0, ((rx - prevSample.rx) * 8) / (dt * 1_000_000))
      const txMbps = Math.max(0, ((tx - prevSample.tx) * 8) / (dt * 1_000_000))
      rateHistory.value.push({ ts: now, rxMbps, txMbps })
      if (rateHistory.value.length > 24) rateHistory.value.shift()
    } else if (rateHistory.value.length === 0) {
      rateHistory.value.push({ ts: now, rxMbps: 0, txMbps: 0 })
    }
    prevSample = { ts: now, rx, tx }
  } catch (e: any) {
    err.value = e?.message || '加载系统概览失败'
  } finally {
    loading.value = false
    manualLoading.value = false
  }
}

const autoRefresh = ref(true)
let refreshTimer: ReturnType<typeof setInterval> | null = null

function syncTimer() {
  if (refreshTimer) {
    clearInterval(refreshTimer)
    refreshTimer = null
  }
  if (autoRefresh.value) {
    refreshTimer = setInterval(() => {
      if (!loading.value) loadFull(true)
    }, 5000)
  }
}

watch(autoRefresh, syncTimer)
onMounted(() => {
  loadFull(true)
  syncTimer()
})
onBeforeUnmount(() => {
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
  gap: 10px;
  flex-wrap: wrap;
}

.ovw-sample {
  font-size: 12px;
  color: var(--nx-muted);
  min-width: 112px;
  text-align: right;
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

.ovw-jump {
  border: 0;
  background: transparent;
  color: var(--nx-blue);
  font-size: 12px;
  cursor: pointer;
  padding: 2px 4px;
}

.ovw-jump:hover {
  text-decoration: underline;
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
