<template>
  <div class="mon-panel">
    <div style="display: flex; justify-content: flex-end; margin-bottom: 10px">
      <el-button size="small" @click="reload" :loading="loading">刷新实时监控</el-button>
    </div>

    <el-card v-if="activeId === 'MON-01'" shadow="never">
      <template #header>MON-01 · 线路监控（按 WAN 实时接口与 64 位流量计数）</template>
      <el-table :data="wanMetrics" size="small" border empty-text="当前未配置 WAN">
        <el-table-column prop="name" label="WAN" width="110" />
        <el-table-column prop="interface" label="物理口" width="110" />
        <el-table-column label="链路" width="90"><template #default="{ row }"><el-tag size="small" :type="row.up ? 'success' : 'warning'">{{ row.up ? 'UP' : 'UNKNOWN' }}</el-tag></template></el-table-column>
        <el-table-column prop="rx" label="累计接收 (RX)" />
        <el-table-column prop="tx" label="累计发送 (TX)" />
      </el-table>
    </el-card>

    <el-card v-else-if="activeId === 'MON-02'" shadow="never">
      <template #header>MON-02 · 终端监控（DHCP 租约与在线终端，非行为审计）</template>
      <el-table :data="full?.dhcp_leases?.leases || []" size="small" border empty-text="当前无活跃租约">
        <el-table-column prop="ip" label="IP" width="150" />
        <el-table-column prop="mac" label="MAC" width="170" />
        <el-table-column prop="hostname" label="主机名" />
        <el-table-column prop="expires_at" label="租期到期" width="140" />
      </el-table>
    </el-card>

    <el-card v-else-if="activeId === 'MON-03'" shadow="never">
      <template #header>MON-03 · 连接监控（Linux conntrack 实时连接元组）</template>
      <el-alert v-if="conntrack.note" :title="conntrack.note" type="info" :closable="false" style="margin-bottom: 10px" />
      <pre class="mono-box">{{ (conntrack.entries || []).join('\n') || '当前无活跃 conntrack 记录' }}</pre>
    </el-card>

    <el-card v-else-if="activeId === 'MON-04'" shadow="never">
      <template #header>MON-04 · 分流监控（一级直连/代理分类边界，不叠加双计）</template>
      <el-descriptions :column="2" border size="small" v-if="full">
        <el-descriptions-item label="一级 IPv4 / IPv6 分流">{{ full.base_config?.config?.policy?.enable_level1_cn_v4 ? '开' : '关' }} / {{ full.base_config?.config?.policy?.enable_level1_cn_v6 ? '开' : '关' }}</el-descriptions-item>
        <el-descriptions-item label="OBJ-08 国内库当前版本">{{ full.iplist?.active_id || '未导入' }}</el-descriptions-item>
        <el-descriptions-item label="Omnia 组件状态">{{ full.omnia_installed ? '已安装' : '未安装（纯原生直连）' }}</el-descriptions-item>
      </el-descriptions>
    </el-card>

    <el-card v-else-if="activeId === 'MON-05'" shadow="never">
      <template #header>MON-05 · 资源及服务健康监控</template>
      <el-descriptions :column="2" border size="small" v-if="full?.resources" style="margin-bottom: 14px">
        <el-descriptions-item label="CPU / 负载">{{ full.resources.cpu_cores }} 核 · {{ full.resources.load_avg }}</el-descriptions-item>
        <el-descriptions-item label="内存可用 / 总计">{{ full.resources.mem_avail_mib }} / {{ full.resources.mem_total_mib }} MiB</el-descriptions-item>
        <el-descriptions-item label="根分区余量">{{ full.resources.root_free_mib }} / {{ full.resources.root_total_mib }} MiB</el-descriptions-item>
        <el-descriptions-item label="/var 余量">{{ full.resources.var_free_mib }} MiB</el-descriptions-item>
      </el-descriptions>
      <el-table :data="serviceRows" size="small" border>
        <el-table-column prop="unit" label="systemd 服务" />
        <el-table-column prop="state" label="状态" width="140" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest } from './api'

const props = defineProps<{ activeId: string }>()
const loading = ref(false)
const full = ref<Record<string, any> | null>(null)
const conntrack = reactive<{ entries: string[]; note: string }>({ entries: [], note: '' })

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
      rx: tr ? `${tr.rx_bytes} B` : 'UNKNOWN',
      tx: tr ? `${tr.tx_bytes} B` : 'UNKNOWN',
    }
  })
})

const serviceRows = computed(() => {
  const svcs = full.value?.runtime_state?.runtime?.services || {}
  return Object.entries(svcs).map(([unit, state]) => ({ unit, state }))
})

async function reload() {
  loading.value = true
  try {
    full.value = await apiRequest<Record<string, any>>('/api/v1/overview/full')
    if (props.activeId === 'MON-03') {
      const ct = await apiRequest<any>('/api/v1/monitoring/conntrack')
      conntrack.entries = ct.entries || []
      conntrack.note = ct.note || ''
    }
  } finally {
    loading.value = false
  }
}

watch(() => props.activeId, reload)
onMounted(reload)
</script>

<style scoped>
.mono-box { background: #0f172a; color: #e2e8f0; padding: 12px; border-radius: 4px; max-height: 360px; overflow: auto; font-size: 12px; }
</style>
