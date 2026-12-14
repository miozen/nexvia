<template>
  <div class="ovw-panel">
    <el-alert v-if="err" :title="err" type="error" :closable="false" style="margin-bottom: 12px" />
    <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px; gap: 8px; flex-wrap: wrap">
      <div style="display: flex; gap: 8px; align-items: center">
        <el-tag size="small" :type="data?.quality === 'OK' ? 'success' : 'warning'">
          数据质量：{{ data?.quality || 'UNKNOWN' }}
        </el-tag>
        <span style="font-size: 12px; color: #64748b" v-if="data?.sampled_at_utc">采样：{{ data.sampled_at_utc }}</span>
      </div>
      <div style="display: flex; gap: 8px; align-items: center">
        <el-switch v-model="autoRefresh" size="small" active-text="5s 自动刷新" inactive-text="已暂停" />
        <el-button size="small" @click="loadFull" :loading="loading">刷新实时数据</el-button>
      </div>
    </div>

    <!-- OVW-01 系统信息 -->
    <el-card v-if="activeId === 'OVW-01' && data" shadow="never">
      <template #header>OVW-01 · 系统信息（真实只读聚合）</template>
      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="主机名">{{ data.runtime_state?.runtime?.hostname || data.hostname }}</el-descriptions-item>
        <el-descriptions-item label="操作系统">{{ data.resources?.os_pretty_name || 'UNKNOWN' }}</el-descriptions-item>
        <el-descriptions-item label="内核版本">{{ data.resources?.kernel_release || 'UNKNOWN' }}</el-descriptions-item>
        <el-descriptions-item label="运行时间（秒）">{{ data.runtime_state?.runtime?.uptime_seconds ?? 'UNKNOWN' }}</el-descriptions-item>
        <el-descriptions-item label="API / 契约版本">{{ data.api_version }} / {{ data.contract_version }}</el-descriptions-item>
        <el-descriptions-item label="内核转发 (v4 / v6)">{{ data.runtime_state?.runtime?.ipv4_forward ?? 'UNKNOWN' }} / {{ data.runtime_state?.runtime?.ipv6_forward ?? 'UNKNOWN' }}</el-descriptions-item>
      </el-descriptions>
    </el-card>

    <!-- OVW-02 网络接口概览 -->
    <el-card v-else-if="activeId === 'OVW-02' && data" shadow="never">
      <template #header>OVW-02 · 网络接口概览（实时 netlink）</template>
      <el-table :data="data.runtime_state?.runtime?.interfaces || []" size="small" border>
        <el-table-column prop="name" label="接口" width="130" />
        <el-table-column prop="mac" label="MAC" width="170" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }"><el-tag size="small" :type="row.up ? 'success' : 'info'">{{ row.up ? 'UP' : 'DOWN' }}</el-tag></template>
        </el-table-column>
        <el-table-column label="IP 地址"><template #default="{ row }">{{ (row.addrs || []).join(', ') || '-' }}</template></el-table-column>
      </el-table>
    </el-card>

    <!-- OVW-03 外网状态概览 -->
    <el-card v-else-if="activeId === 'OVW-03' && data" shadow="never">
      <template #header>OVW-03 · 外网状态概览</template>
      <el-table :data="wanSummary" size="small" border empty-text="当前未配置 WAN">
        <el-table-column prop="name" label="WAN" width="110" />
        <el-table-column prop="interface" label="物理口" width="110" />
        <el-table-column prop="mode" label="模式" width="90" />
        <el-table-column label="链路" width="90">
          <template #default="{ row }"><el-tag size="small" :type="row.up ? 'success' : 'warning'">{{ row.up ? 'UP' : 'DOWN/未知' }}</el-tag></template>
        </el-table-column>
        <el-table-column prop="addrs" label="实时地址" />
      </el-table>
    </el-card>

    <!-- OVW-04 实时流量概览 -->
    <el-card v-else-if="activeId === 'OVW-04' && data" shadow="never">
      <template #header>OVW-04 · 实时流量概览（/proc/net/dev 64 位无符号计数）</template>
      <el-table :data="data.resources?.traffic || []" size="small" border>
        <el-table-column prop="interface" label="接口" width="150" />
        <el-table-column label="累计接收 (RX)">
          <template #default="{ row }">{{ formatBytes(row.rx_bytes) }}</template>
        </el-table-column>
        <el-table-column label="累计发送 (TX)">
          <template #default="{ row }">{{ formatBytes(row.tx_bytes) }}</template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- OVW-05 终端概览 -->
    <el-card v-else-if="activeId === 'OVW-05' && data" shadow="never">
      <template #header>OVW-05 · 终端概览（实时 DHCP 租约）</template>
      <el-table :data="data.dhcp_leases?.leases || []" size="small" border empty-text="当前无活跃 DHCP 租约">
        <el-table-column prop="ip" label="IP" width="150" />
        <el-table-column prop="mac" label="MAC" width="170" />
        <el-table-column prop="hostname" label="主机名" />
      </el-table>
    </el-card>

    <!-- OVW-06 分流状态概览 -->
    <el-card v-else-if="activeId === 'OVW-06' && data" shadow="never">
      <template #header>OVW-06 · 分流状态概览（基础路由与 Omnia 解耦边界）</template>
      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="Omnia 可选组件">{{ data.omnia_installed ? '已安装' : '未安装（基础路由独立运行）' }}</el-descriptions-item>
        <el-descriptions-item label="OBJ-08 国内 IP 库当前版本">{{ data.iplist?.active_id || '未导入（普通路由模式）' }}</el-descriptions-item>
        <el-descriptions-item label="一级 IPv4 分流">{{ data.base_config?.config?.policy?.enable_level1_cn_v4 ? '已启用' : '关闭' }}</el-descriptions-item>
        <el-descriptions-item label="一级 IPv6 分流">{{ data.base_config?.config?.policy?.enable_level1_cn_v6 ? '已启用' : '关闭' }}</el-descriptions-item>
      </el-descriptions>
    </el-card>

    <!-- OVW-07 系统资源概览 -->
    <el-card v-else-if="activeId === 'OVW-07' && data" shadow="never">
      <template #header>OVW-07 · 系统资源概览（含 16GB 磁盘余量观测）</template>
      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="CPU 核心数">{{ data.resources?.cpu_cores ?? 'UNKNOWN' }}</el-descriptions-item>
        <el-descriptions-item label="系统负载 (/proc/loadavg)">{{ data.resources?.load_avg || 'UNKNOWN' }}</el-descriptions-item>
        <el-descriptions-item label="内存（可用 / 总计）">{{ data.resources?.mem_avail_mib }} MiB / {{ data.resources?.mem_total_mib }} MiB</el-descriptions-item>
        <el-descriptions-item label="根分区余量（可用 / 总计）">{{ data.resources?.root_free_mib }} MiB / {{ data.resources?.root_total_mib }} MiB</el-descriptions-item>
        <el-descriptions-item label="/var 分区可用空间">{{ data.resources?.var_free_mib }} MiB</el-descriptions-item>
      </el-descriptions>
    </el-card>

    <!-- OVW-08 组件状态概览 -->
    <el-card v-else-if="activeId === 'OVW-08' && data" shadow="never">
      <template #header>OVW-08 · 可选组件状态概览</template>
      <el-table :data="data.components || []" size="small" border>
        <el-table-column prop="display_name" label="组件" />
        <el-table-column prop="state" label="状态" width="150" />
        <el-table-column prop="license" label="许可" />
        <el-table-column prop="loopback_bind" label="本地隔离端点" width="180" />
      </el-table>
    </el-card>

    <!-- OVW-09 告警维护摘要 -->
    <el-card v-else-if="activeId === 'OVW-09' && data" shadow="never">
      <template #header>OVW-09 · 告警与恢复点维护摘要</template>
      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="最近有效恢复点 (last_good)">
          {{ data.runtime_state?.boundaries?.has_last_good ? 'v' + data.runtime_state.boundaries.last_good_version : '暂无' }}
        </el-descriptions-item>
        <el-descriptions-item label="120s 试生效保护">{{ data.runtime_state?.boundaries?.trial_pending ? '待确认' : '正常' }}</el-descriptions-item>
        <el-descriptions-item label="已记录审计日志条数">{{ data.audit_count ?? 0 }}</el-descriptions-item>
        <el-descriptions-item label="首次初始化状态">{{ data.initialized ? '已完成' : '未初始化' }}</el-descriptions-item>
      </el-descriptions>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { apiRequest } from './api'

defineProps<{ activeId: string }>()

const loading = ref(false)
const err = ref('')
const data = ref<Record<string, any> | null>(null)

const wanSummary = computed(() => {
  const wans = data.value?.base_config?.config?.wans || []
  const ifaces = data.value?.runtime_state?.runtime?.interfaces || []
  return wans.map((w: any) => {
    const live = ifaces.find((i: any) => i.name === w.interface)
    return {
      name: w.name,
      interface: w.interface,
      mode: w.mode,
      up: Boolean(live?.up),
      addrs: (live?.addrs || []).join(', ') || '-',
    }
  })
})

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

async function loadFull() {
  loading.value = true
  err.value = ''
  try {
    data.value = await apiRequest<Record<string, any>>('/api/v1/overview/full')
  } catch (e: any) {
    err.value = e?.message || '加载系统概览失败'
  } finally {
    loading.value = false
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
      if (!loading.value) loadFull()
    }, 5000)
  }
}

watch(autoRefresh, syncTimer)
onMounted(() => {
  loadFull()
  syncTimer()
})
onBeforeUnmount(() => {
  if (refreshTimer) clearInterval(refreshTimer)
})
</script>
