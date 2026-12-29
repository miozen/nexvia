<template>
  <div class="mon-panel" :class="{ 'is-viewport-fill': activeId === 'MON-03' }">
    <div v-if="loadErr" class="nx-error-box">
      <span>{{ loadErr }}</span>
      <el-button size="small" type="danger" plain @click="reload">重试</el-button>
    </div>

    <!-- MON-01 线路监控 -->
    <template v-if="activeId === 'MON-01'">
      <div class="nx-pagehead">
        <div>
          <h1>线路监控</h1>
          <div class="nx-pagehead-sub">查看 WAN 线路实时状态、累计流量（GB）与历史资源趋势。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-radio-group v-model="historyWindow" size="small" @change="loadHistory">
            <el-radio-button value="1h">1 小时</el-radio-button>
            <el-radio-button value="24h">24 小时</el-radio-button>
            <el-radio-button value="7d">7 天</el-radio-button>
            <el-radio-button value="30d">30 天</el-radio-button>
          </el-radio-group>
          <el-button size="small" @click="reload" :loading="loading">
            <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新
          </el-button>
        </div>
      </div>

      <el-card shadow="never" style="margin-bottom: 14px">
        <template #header>WAN 实时接口流量</template>
        <el-table :data="wanMetrics" size="small" border empty-text="当前未配置 WAN 线路">
          <el-table-column prop="name" label="线路" width="110" />
          <el-table-column label="物理口" width="110"><template #default="{ row }"><span class="nx-mono">{{ row.interface }}</span></template></el-table-column>
          <el-table-column label="链路状态" width="110">
            <template #default="{ row }">
              <StatusBadge :tone="row.up ? 'ok' : 'warn'" :label="row.up ? '已连接' : '未连接'" />
            </template>
          </el-table-column>
          <el-table-column label="累计接收 (RX)"><template #default="{ row }"><span class="nx-mono">{{ row.rx }}</span></template></el-table-column>
          <el-table-column label="累计发送 (TX)"><template #default="{ row }"><span class="nx-mono">{{ row.tx }}</span></template></el-table-column>
        </el-table>
      </el-card>

      <el-card shadow="never">
        <template #header>历史采样趋势（窗口：{{ historyWindow }} · 采样点 {{ historyPoints.length }} 个）</template>
        <div v-if="historyPoints.length > 0">
          <svg viewBox="0 0 600 140" class="mon-chart" preserveAspectRatio="none">
            <line v-for="y in [20, 55, 90, 125]" :key="y" x1="10" x2="590" :y1="y" :y2="y" stroke="#e3eaf2" stroke-dasharray="3 4" />
            <path v-if="histRxPath" :d="histRxPath" fill="none" :stroke="CHART_COLORS.rx" stroke-width="2" />
            <path v-if="histTxPath" :d="histTxPath" fill="none" :stroke="CHART_COLORS.tx" stroke-width="2" />
          </svg>
          <div class="muted" style="margin-top: 6px">绿线：累计接收（下行）趋势 · 蓝线：累计发送（上行）趋势</div>
        </div>
        <div v-else class="muted">当前时间窗口暂无历史持久化采样点（系统运行时自动按周期落盘）。</div>
      </el-card>
    </template>

    <!-- MON-02 终端监控 -->
    <template v-else-if="activeId === 'MON-02'">
      <div class="nx-pagehead">
        <div>
          <h1>终端监控</h1>
          <div class="nx-pagehead-sub">基于实时 DHCP 租约展示在线局域网终端列表（按设备配置时区展示到期时间）。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="reload" :loading="loading">刷新</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <div class="nx-table-toolbar">
          <div class="nx-table-toolbar-left">
            <span class="muted">在线租约 {{ filteredClients.length }} 台</span>
          </div>
          <div class="nx-table-toolbar-right">
            <el-input v-model="clientSearch" size="small" placeholder="搜索 IP、MAC 或主机名" clearable style="width: 240px" />
          </div>
        </div>
        <el-table :data="clientPager.pagedItems.value" size="small" border empty-text="当前无活跃 DHCP 租约">
          <el-table-column label="IP 地址" width="165">
            <template #default="{ row }">
              <span class="nx-mono">{{ row.ip }}</span>
              <el-button link size="small" @click="copyText(row.ip, '终端 IP')"><NxIcon name="copy" :size="12" /></el-button>
            </template>
          </el-table-column>
          <el-table-column label="MAC 地址" width="185">
            <template #default="{ row }">
              <span class="nx-mono">{{ row.mac }}</span>
              <el-button link size="small" @click="copyText(row.mac, 'MAC 地址')"><NxIcon name="copy" :size="12" /></el-button>
            </template>
          </el-table-column>
          <el-table-column prop="hostname" label="主机名" />
          <el-table-column label="租期到期" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.expires_at) }}</span></template></el-table-column>
        </el-table>
        <div class="nx-table-footer">
          <el-pagination
            v-model:current-page="clientPager.page.value"
            v-model:page-size="clientPager.pageSize.value"
            :page-sizes="clientPager.pageSizes"
            :total="clientPager.total.value"
            layout="total, sizes, prev, pager, next"
            size="small"
          />
        </div>
      </el-card>
    </template>

    <!-- MON-03 连接监控 -->
    <template v-else-if="activeId === 'MON-03'">
      <div class="nx-pagehead">
        <div>
          <h1>连接监控</h1>
          <div class="nx-pagehead-sub">实时查看内核连接跟踪表（conntrack）有界活跃连接，支持关键词筛选与分页。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="reload" :loading="loading">刷新</el-button>
        </div>
      </div>

      <el-card shadow="never" class="mon-fill-card">
        <div v-if="conntrack.note" class="nx-notice-bar" style="margin-bottom: 10px">
          <span>ⓘ</span>
          <div>{{ conntrack.note }}</div>
        </div>
        <div class="nx-table-toolbar">
          <div class="nx-table-toolbar-left" style="display: flex; gap: 6px; align-items: center; flex-wrap: wrap">
            <span class="muted">匹配 {{ filteredConntrack.length }} / 总计 {{ conntrack.entries.length }} 条</span>
            <el-radio-group v-model="ctProtoFilter" size="small">
              <el-radio-button value="all">全部</el-radio-button>
              <el-radio-button value="tcp">TCP</el-radio-button>
              <el-radio-button value="udp">UDP</el-radio-button>
              <el-radio-button value="icmp">ICMP</el-radio-button>
            </el-radio-group>
          </div>
          <div class="nx-table-toolbar-right">
            <el-input v-model="ctSearch" size="small" placeholder="按 IP、端口或协议筛选连接" clearable style="width: 260px" />
            <el-button v-if="pagedConntrack.length > 0" size="small" @click="copyText(pagedConntrack.join('\n'), '当前页连接记录')">
              <NxIcon name="copy" :size="13" style="margin-right: 4px" />复制当前页
            </el-button>
          </div>
        </div>
        <pre class="mono-box">{{ pagedConntrack.join('\n') || '当前无匹配活跃连接记录' }}</pre>
        <div class="nx-table-footer" v-if="filteredConntrack.length > 0">
          <el-pagination
            v-model:current-page="ctPager.page.value"
            v-model:page-size="ctPager.pageSize.value"
            :page-sizes="ctPager.pageSizes"
            :total="ctPager.total.value"
            layout="total, sizes, prev, pager, next"
            size="small"
          />
        </div>
      </el-card>
    </template>

    <!-- MON-04 分流监控 -->
    <template v-else-if="activeId === 'MON-04'">
      <div class="nx-pagehead">
        <div>
          <h1>分流监控</h1>
          <div class="nx-pagehead-sub">查看一级国内直连与代理交付的实际生效边界（直连与代理分开统计，不叠加双计）。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="reload" :loading="loading">刷新</el-button>
        </div>
      </div>

      <div class="nx-kpi-grid" v-if="full">
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">IPv4 一级分流</div>
          <div style="margin-top: 6px">
            <StatusBadge
              :tone="full.base_config?.config?.policy?.enable_level1_cn_v4 ? 'ok' : 'neutral'"
              :label="full.base_config?.config?.policy?.enable_level1_cn_v4 ? '已启用' : '普通路由 · 已关闭'"
            />
          </div>
        </div>
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">IPv6 一级分流</div>
          <div style="margin-top: 6px">
            <StatusBadge
              :tone="full.base_config?.config?.policy?.enable_level1_cn_v6 ? 'ok' : 'neutral'"
              :label="full.base_config?.config?.policy?.enable_level1_cn_v6 ? '已启用' : '普通路由 · 已关闭'"
            />
          </div>
        </div>
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">NexProxy 代理状态</div>
          <div style="margin-top: 6px">
            <StatusBadge
              :tone="full.omnia_installed ? 'info' : 'neutral'"
              :label="full.omnia_installed ? '已安装（独立运行）' : '未安装（直连模式）'"
            />
          </div>
        </div>
      </div>

      <el-card shadow="never" v-if="full">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="IPv4 / IPv6 直连地址库"><span class="nx-mono">{{ full.base_config?.config?.policy?.level1_v4_list_id || 'cn_ipv4' }} / {{ full.base_config?.config?.policy?.level1_v6_list_id || 'cn_ipv6' }}</span></el-descriptions-item>
          <el-descriptions-item label="国内地址库生效版本">
            <span class="nx-mono" :title="full.iplist?.active_id || ''">{{ formatSnapshotVersion(full.iplist?.active_id) }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="自定义分流 / 线路分流">
            <span>{{ (full.base_config?.config?.policy?.custom_paths || []).filter((r: any) => r.enabled).length }} 条自定义 · {{ (full.base_config?.config?.policy?.line_rules || []).length }} 条线路</span>
          </el-descriptions-item>
          <el-descriptions-item label="应急直连模式">
            <StatusBadge
              :tone="full.base_config?.config?.policy?.emergency_direct ? 'warn' : 'ok'"
              :label="full.base_config?.config?.policy?.emergency_direct ? '已启用' : '未启用'"
            />
          </el-descriptions-item>
        </el-descriptions>
      </el-card>
    </template>

    <!-- MON-05 资源及服务 -->
    <template v-else-if="activeId === 'MON-05'">
      <div class="nx-pagehead">
        <div>
          <h1>资源及服务</h1>
          <div class="nx-pagehead-sub">监控主机 CPU、内存、硬盘容量（G）与核心系统服务运行状态。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="reload" :loading="loading">刷新</el-button>
        </div>
      </div>

      <el-card shadow="never" v-if="full?.resources" style="margin-bottom: 14px">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="CPU 与负载">{{ full.resources.cpu_cores ?? '未知' }} 核 · <span class="nx-mono">{{ full.resources.load_avg || '-' }}</span></el-descriptions-item>
          <el-descriptions-item label="内存（可用 / 总计）">
            <span class="nx-mono">{{ formatCapacityGFromMiB(full.resources.mem_avail_mib) }} / {{ formatCapacityGFromMiB(full.resources.mem_total_mib) }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="系统硬盘（已用 / 总计 / 剩余）">
            <span v-if="full.resources.disk_storage?.system_disk?.filesystem_total_bytes" class="nx-mono">
              {{ formatCapacityGFromMiB(full.resources.disk_storage.system_disk.filesystem_used_bytes / 1048576) }}
              / {{ formatCapacityGFromMiB(full.resources.disk_storage.system_disk.filesystem_total_bytes / 1048576) }}
              （剩余 {{ formatCapacityGFromMiB(full.resources.disk_storage.system_disk.filesystem_avail_bytes / 1048576) }}）
            </span>
            <span v-else class="nx-mono">{{ formatCapacityGFromMiB(full.resources.root_free_mib) }} / {{ formatCapacityGFromMiB(full.resources.root_total_mib) }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="/var 分区可用空间">
            <span class="nx-mono">{{ formatCapacityGFromMiB(full.resources.var_free_mib) }}</span>
          </el-descriptions-item>
        </el-descriptions>
      </el-card>

      <el-card shadow="never">
        <template #header>
          <div style="display: flex; justify-content: space-between; align-items: center">
            <span>核心系统服务状态</span>
            <StatusBadge
              :tone="serviceRows.length > 0 && serviceRows.every((s) => String(s.state) === 'active') ? 'ok' : 'warn'"
              :label="`${serviceRows.filter((s) => String(s.state) === 'active').length} / ${serviceRows.length} 运行中`"
            />
          </div>
        </template>
        <el-table :data="serviceRows" size="small" border empty-text="暂无服务状态数据">
          <el-table-column label="服务单元"><template #default="{ row }"><span class="nx-mono">{{ row.unit }}</span></template></el-table-column>
          <el-table-column label="运行状态" width="180">
            <template #default="{ row }">
              <span :title="String(row.state || '')">
                <StatusBadge :tone="serviceTone(row.state)" :label="serviceLabel(row.state)" />
              </span>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest, formatErrorMessage } from './api'
import { copyText, usePagination } from './composables'
import NxIcon from './NxIcon.vue'
import StatusBadge from './StatusBadge.vue'
import { formatLocalDateTime, formatSnapshotVersion } from './time'
import { CHART_COLORS, formatCapacityGFromMiB, formatTrafficGB } from './units'

const props = defineProps<{ activeId: string }>()
const loading = ref(false)
const loadErr = ref('')
const full = ref<Record<string, any> | null>(null)
const conntrack = reactive<{ entries: string[]; note: string }>({ entries: [], note: '' })
const historyWindow = ref('1h')
const historyPoints = ref<any[]>([])
const clientSearch = ref('')
const ctSearch = ref('')
const ctProtoFilter = ref('all')

function serviceLabel(st: unknown): string {
  const s = String(st || '').trim().toLowerCase()
  if (!s) return '未知'
  if (s === 'active' || s === 'running') return '运行中'
  if (s === 'inactive' || s === 'stopped' || s === 'dead') return '已停止'
  if (s === 'activating') return '启动中'
  if (s === 'deactivating') return '停止中'
  if (s === 'reloading') return '重载中'
  if (s === 'failed') return '运行异常'
  if (s === 'not-found' || s.includes('could not be found')) return '未安装'
  if (s.includes('systemd') || s.includes('failed to connect to bus') || s.includes('not been booted')) {
    return '非 systemd 环境'
  }
  return s.length <= 12 ? s : '检测异常'
}

function serviceTone(st: unknown): 'ok' | 'warn' | 'err' | 'neutral' {
  const s = String(st || '').trim().toLowerCase()
  if (s === 'active' || s === 'running') return 'ok'
  if (s === 'failed') return 'err'
  if (
    s === 'inactive' ||
    s === 'stopped' ||
    s === 'dead' ||
    s === 'not-found' ||
    s.includes('systemd') ||
    s.includes('failed to connect to bus') ||
    s.includes('not been booted')
  ) {
    return 'neutral'
  }
  return 'warn'
}

const wanMetrics = computed(() => {
  const wans = full.value?.base_config?.config?.wans || []
  const ifaces = full.value?.runtime_state?.runtime?.interfaces || []
  const traffic = full.value?.resources?.traffic || []
  return wans.map((w: any) => {
    const live = ifaces.find((i: any) => i.name === w.interface)
    const tr = traffic.find((t: any) => t.interface === w.interface)
    return {
      name: w.name,
      interface: w.interface,
      up: Boolean(live?.up),
      rx: tr ? formatTrafficGB(Number(tr.rx_bytes || 0)) : '未知',
      tx: tr ? formatTrafficGB(Number(tr.tx_bytes || 0)) : '未知',
    }
  })
})

const filteredClients = computed(() => {
  const list = full.value?.dhcp_leases?.leases || []
  const q = clientSearch.value.trim().toLowerCase()
  if (!q) return list
  return list.filter((c: any) => JSON.stringify(c).toLowerCase().includes(q))
})
const clientPager = usePagination(filteredClients, 20)

const filteredConntrack = computed(() => {
  const q = ctSearch.value.trim().toLowerCase()
  return conntrack.entries.filter((line) => {
    const low = line.toLowerCase()
    if (ctProtoFilter.value !== 'all' && !low.includes(ctProtoFilter.value)) return false
    if (!q) return true
    return low.includes(q)
  })
})
const ctPager = usePagination(filteredConntrack, 20)
const pagedConntrack = computed(() => ctPager.pagedItems.value)

const serviceRows = computed(() => {
  const svcs = full.value?.runtime_state?.runtime?.services || {}
  return Object.entries(svcs).map(([unit, state]) => ({ unit, state }))
})

function buildHistPath(key: 'rx_bytes' | 'tx_bytes'): string {
  const pts = historyPoints.value
  if (pts.length < 2) return ''
  const vals = pts.map((p) => Number(p[key] || 0))
  const min = Math.min(...vals)
  const max = Math.max(...vals, min + 1)
  return vals
    .map((v, i) => {
      const x = 10 + (i / (vals.length - 1)) * 580
      const y = 125 - ((v - min) / (max - min)) * 105
      return `${i === 0 ? 'M' : 'L'}${x.toFixed(1)} ${y.toFixed(1)}`
    })
    .join(' ')
}

const histRxPath = computed(() => buildHistPath('rx_bytes'))
const histTxPath = computed(() => buildHistPath('tx_bytes'))

async function loadHistory() {
  try {
    const res = await apiRequest<any>('/api/v1/monitoring/history', {
      method: 'POST',
      body: JSON.stringify({ window: historyWindow.value }),
    })
    historyPoints.value = Array.isArray(res.points) ? res.points : []
  } catch {
    historyPoints.value = []
  }
}

async function reload() {
  loading.value = true
  loadErr.value = ''
  try {
    full.value = await apiRequest<Record<string, any>>('/api/v1/overview/full')
    if (props.activeId === 'MON-01') {
      await loadHistory()
    } else if (props.activeId === 'MON-03') {
      const ct = await apiRequest<any>('/api/v1/monitoring/conntrack')
      conntrack.entries = ct.entries || []
      conntrack.note = ct.note || ''
      ctPager.resetPage()
    }
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  } finally {
    loading.value = false
  }
}

watch(() => props.activeId, reload)
onMounted(reload)
</script>

<style scoped>
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}

.mon-panel.is-viewport-fill {
  display: flex;
  flex-direction: column;
  height: calc(100vh - var(--nx-top-h, 57px) - 48px);
  min-height: 540px;
}

.mon-panel.is-viewport-fill .mon-fill-card {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.mon-panel.is-viewport-fill .mon-fill-card :deep(.el-card__body) {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.mon-chart {
  width: 100%;
  height: clamp(220px, calc(100vh - 460px), 420px);
  display: block;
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
