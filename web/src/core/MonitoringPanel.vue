<template>
  <div class="mon-panel">
    <!-- MON-01 线路监控 -->
    <template v-if="activeId === 'MON-01'">
      <div class="nx-pagehead">
        <div>
          <h1>线路监控</h1>
          <div class="nx-pagehead-sub">查看 WAN 线路实时状态、累计流量与历史资源趋势。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-radio-group v-model="historyWindow" size="small" @change="loadHistory">
            <el-radio-button value="1h">1 小时</el-radio-button>
            <el-radio-button value="24h">24 小时</el-radio-button>
            <el-radio-button value="7d">7 天</el-radio-button>
            <el-radio-button value="30d">30 天</el-radio-button>
          </el-radio-group>
          <el-button size="small" @click="reload" :loading="loading">刷新</el-button>
        </div>
      </div>

      <el-card shadow="never" style="margin-bottom: 14px">
        <template #header>WAN 实时接口流量</template>
        <el-table :data="wanMetrics" size="small" border empty-text="当前未配置 WAN 线路">
          <el-table-column prop="name" label="线路" width="110" />
          <el-table-column label="物理口" width="110"><template #default="{ row }"><span class="nx-mono">{{ row.interface }}</span></template></el-table-column>
          <el-table-column label="链路状态" width="100">
            <template #default="{ row }">
              <span class="nx-badge" :class="row.up ? 'ok' : 'warn'">{{ row.up ? '已连接' : '未连接' }}</span>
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
            <path v-if="histRxPath" :d="histRxPath" fill="none" stroke="#2563eb" stroke-width="2" />
            <path v-if="histTxPath" :d="histTxPath" fill="none" stroke="#0d9488" stroke-width="2" />
          </svg>
          <div class="muted" style="margin-top: 6px">蓝线：累计接收变化趋势 · 青线：累计发送变化趋势</div>
        </div>
        <div v-else class="muted">当前时间窗口暂无历史持久化采样点（系统运行时自动按周期落盘）。</div>
      </el-card>
    </template>

    <!-- MON-02 终端监控 -->
    <template v-else-if="activeId === 'MON-02'">
      <div class="nx-pagehead">
        <div>
          <h1>终端监控</h1>
          <div class="nx-pagehead-sub">基于实时 DHCP 租约展示在线局域网终端列表。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="reload" :loading="loading">刷新终端</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <div class="nx-toolbar">
          <el-input v-model="clientSearch" size="small" placeholder="搜索 IP、MAC 或主机名" clearable style="max-width: 260px" />
          <span class="muted">在线租约 {{ filteredClients.length }} 台</span>
        </div>
        <el-table :data="filteredClients" size="small" border empty-text="当前无活跃 DHCP 租约">
          <el-table-column label="IP 地址" width="150"><template #default="{ row }"><span class="nx-mono">{{ row.ip }}</span></template></el-table-column>
          <el-table-column label="MAC 地址" width="170"><template #default="{ row }"><span class="nx-mono">{{ row.mac }}</span></template></el-table-column>
          <el-table-column prop="hostname" label="主机名" />
          <el-table-column label="租期到期" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.expires_at) }}</span></template></el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- MON-03 连接监控 -->
    <template v-else-if="activeId === 'MON-03'">
      <div class="nx-pagehead">
        <div>
          <h1>连接监控</h1>
          <div class="nx-pagehead-sub">实时查看内核连接跟踪表（conntrack）活跃连接，支持关键词筛选与分页。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="reload" :loading="loading">刷新连接</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-alert v-if="conntrack.note" :title="conntrack.note" type="info" :closable="false" style="margin-bottom: 10px" />
        <div class="nx-toolbar">
          <el-input v-model="ctSearch" size="small" placeholder="按 IP、端口或协议筛选连接" clearable style="max-width: 280px" />
          <span class="muted">匹配 {{ filteredConntrack.length }} / 总计 {{ conntrack.entries.length }} 条</span>
        </div>
        <pre class="mono-box">{{ pagedConntrack.join('\n') || '当前无匹配活跃连接记录' }}</pre>
        <div style="display: flex; justify-content: flex-end; margin-top: 10px" v-if="filteredConntrack.length > ctPageSize">
          <el-pagination
            v-model:current-page="ctPage"
            :page-size="ctPageSize"
            :total="filteredConntrack.length"
            layout="prev, pager, next"
            small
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
          <div style="margin-top: 4px">
            <span class="nx-badge" :class="full.base_config?.config?.policy?.enable_level1_cn_v4 ? 'ok' : ''">
              {{ full.base_config?.config?.policy?.enable_level1_cn_v4 ? '已启用' : '已关闭（普通路由）' }}
            </span>
          </div>
        </div>
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">IPv6 一级分流</div>
          <div style="margin-top: 4px">
            <span class="nx-badge" :class="full.base_config?.config?.policy?.enable_level1_cn_v6 ? 'ok' : ''">
              {{ full.base_config?.config?.policy?.enable_level1_cn_v6 ? '已启用' : '已关闭（普通路由）' }}
            </span>
          </div>
        </div>
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">代理组件状态</div>
          <div style="margin-top: 4px">
            <span class="nx-badge" :class="full.omnia_installed ? 'info' : ''">
              {{ full.omnia_installed ? '已安装（独立运行）' : '未安装（原生直连）' }}
            </span>
          </div>
        </div>
      </div>

      <el-card shadow="never" v-if="full">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="国内 IP 地址库版本"><span class="nx-mono">{{ full.iplist?.active_id || '未导入' }}</span></el-descriptions-item>
          <el-descriptions-item label="应急直连模式">{{ full.base_config?.config?.policy?.emergency_direct ? '已启用' : '未启用' }}</el-descriptions-item>
        </el-descriptions>
      </el-card>
    </template>

    <!-- MON-05 资源及服务 -->
    <template v-else-if="activeId === 'MON-05'">
      <div class="nx-pagehead">
        <div>
          <h1>资源及服务</h1>
          <div class="nx-pagehead-sub">监控主机 CPU、内存、磁盘余量与核心系统服务运行状态。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="reload" :loading="loading">刷新</el-button>
        </div>
      </div>

      <el-card shadow="never" v-if="full?.resources" style="margin-bottom: 14px">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="CPU 与负载">{{ full.resources.cpu_cores }} 核 · <span class="nx-mono">{{ full.resources.load_avg }}</span></el-descriptions-item>
          <el-descriptions-item label="内存（可用 / 总计）"><span class="nx-mono">{{ full.resources.mem_avail_mib }} / {{ full.resources.mem_total_mib }} MiB</span></el-descriptions-item>
          <el-descriptions-item label="根分区（可用 / 总计）"><span class="nx-mono">{{ full.resources.root_free_mib }} / {{ full.resources.root_total_mib }} MiB</span></el-descriptions-item>
          <el-descriptions-item label="/var 分区可用空间"><span class="nx-mono">{{ full.resources.var_free_mib }} MiB</span></el-descriptions-item>
        </el-descriptions>
      </el-card>

      <el-card shadow="never">
        <template #header>核心系统服务状态</template>
        <el-table :data="serviceRows" size="small" border>
          <el-table-column label="服务单元"><template #default="{ row }"><span class="nx-mono">{{ row.unit }}</span></template></el-table-column>
          <el-table-column label="运行状态" width="150">
            <template #default="{ row }">
              <span class="nx-badge" :class="row.state === 'active' ? 'ok' : row.state === 'inactive' ? '' : 'warn'">{{ row.state }}</span>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest } from './api'
import { formatLocalDateTime } from './time'

const props = defineProps<{ activeId: string }>()
const loading = ref(false)
const full = ref<Record<string, any> | null>(null)
const conntrack = reactive<{ entries: string[]; note: string }>({ entries: [], note: '' })
const historyWindow = ref('1h')
const historyPoints = ref<any[]>([])
const clientSearch = ref('')
const ctSearch = ref('')
const ctPage = ref(1)
const ctPageSize = 40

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
      rx: tr ? formatBytes(Number(tr.rx_bytes || 0)) : '-',
      tx: tr ? formatBytes(Number(tr.tx_bytes || 0)) : '-',
    }
  })
})

const filteredClients = computed(() => {
  const list = full.value?.dhcp_leases?.leases || []
  const q = clientSearch.value.trim().toLowerCase()
  if (!q) return list
  return list.filter((c: any) => JSON.stringify(c).toLowerCase().includes(q))
})

const filteredConntrack = computed(() => {
  const q = ctSearch.value.trim().toLowerCase()
  if (!q) return conntrack.entries
  return conntrack.entries.filter((line) => line.toLowerCase().includes(q))
})

const pagedConntrack = computed(() => {
  const start = (ctPage.value - 1) * ctPageSize
  return filteredConntrack.value.slice(start, start + ctPageSize)
})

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
  try {
    full.value = await apiRequest<Record<string, any>>('/api/v1/overview/full')
    if (props.activeId === 'MON-01') {
      await loadHistory()
    } else if (props.activeId === 'MON-03') {
      const ct = await apiRequest<any>('/api/v1/monitoring/conntrack')
      conntrack.entries = ct.entries || []
      conntrack.note = ct.note || ''
      ctPage.value = 1
    }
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

.mon-chart {
  width: 100%;
  height: 140px;
  display: block;
}

.mono-box {
  background: #0f172a;
  color: #e2e8f0;
  padding: 12px;
  border-radius: 6px;
  max-height: 360px;
  overflow: auto;
  font-size: 12px;
  margin: 0;
}
</style>
