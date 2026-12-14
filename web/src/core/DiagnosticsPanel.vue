<template>
  <div class="dia-panel">
    <!-- DIA-01 Ping -->
    <el-card v-if="activeId === 'DIA-01'" shadow="never">
      <template #header>DIA-01 · Ping 诊断（真实 ICMP）</template>
      <el-form :inline="true" size="small" @submit.prevent="runPing">
        <el-form-item label="目标"><el-input v-model="pingForm.target" placeholder="127.0.0.1" /></el-form-item>
        <el-form-item label="出接口（可选）"><el-input v-model="pingForm.iface" placeholder="enp1s0" /></el-form-item>
        <el-form-item label="次数"><el-input-number v-model="pingForm.count" :min="1" :max="10" /></el-form-item>
        <el-form-item><el-button type="primary" native-type="submit" :disabled="readonly" :loading="busy">执行 Ping</el-button></el-form-item>
      </el-form>
      <pre class="mono-box" v-if="output">{{ output }}</pre>
    </el-card>

    <!-- DIA-02 Traceroute -->
    <el-card v-else-if="activeId === 'DIA-02'" shadow="never">
      <template #header>DIA-02 · Traceroute 诊断</template>
      <el-form :inline="true" size="small" @submit.prevent="runTrace">
        <el-form-item label="目标"><el-input v-model="traceForm.target" placeholder="223.5.5.5" /></el-form-item>
        <el-form-item label="出接口（可选）"><el-input v-model="traceForm.iface" /></el-form-item>
        <el-form-item><el-button type="primary" native-type="submit" :disabled="readonly" :loading="busy">开始追踪</el-button></el-form-item>
      </el-form>
      <pre class="mono-box" v-if="output">{{ output }}</pre>
    </el-card>

    <!-- DIA-03 / DNS-07 DNS 查询诊断 -->
    <el-card v-else-if="activeId === 'DIA-03' || activeId === 'DNS-07'" shadow="never">
      <template #header>{{ activeId }} · DNS 查询诊断（真实解析耗时与状态区分）</template>
      <el-form :inline="true" size="small" @submit.prevent="runDNS">
        <el-form-item label="域名"><el-input v-model="dnsForm.domain" placeholder="example.com" /></el-form-item>
        <el-form-item label="服务器（可选）"><el-input v-model="dnsForm.server" placeholder="127.0.0.1:53" /></el-form-item>
        <el-form-item label="类型">
          <el-select v-model="dnsForm.type" style="width: 90px">
            <el-option label="A" value="A" /><el-option label="AAAA" value="AAAA" /><el-option label="CNAME" value="CNAME" /><el-option label="TXT" value="TXT" />
          </el-select>
        </el-form-item>
        <el-form-item><el-button type="primary" native-type="submit" :disabled="readonly" :loading="busy">查询</el-button></el-form-item>
      </el-form>
      <pre class="mono-box" v-if="output">{{ output }}</pre>
    </el-card>

    <!-- DIA-04 抓包工具 -->
    <el-card v-else-if="activeId === 'DIA-04'" shadow="never">
      <template #header>DIA-04 · 有界抓包工具（限时 <=30s / 限量 <=1000 包，仅超管）</template>
      <el-form :inline="true" size="small" @submit.prevent="runCapture">
        <el-form-item label="接口"><el-input v-model="capForm.iface" placeholder="lo" /></el-form-item>
        <el-form-item label="时长(s)"><el-input-number v-model="capForm.seconds" :min="1" :max="30" /></el-form-item>
        <el-form-item label="包数"><el-input-number v-model="capForm.packets" :min="1" :max="1000" /></el-form-item>
        <el-form-item><el-button type="warning" native-type="submit" :disabled="role !== 'superadmin'" :loading="busy">开始有界抓包</el-button></el-form-item>
      </el-form>
      <pre class="mono-box" v-if="output">{{ output }}</pre>
    </el-card>

    <!-- DIA-05 线路测速 -->
    <el-card v-else-if="activeId === 'DIA-05'" shadow="never">
      <template #header>DIA-05 · 线路测速（手动触发有界探测）</template>
      <el-alert type="info" :closable="false" title="手动触发单次 ICMP/RTT 探测以评估线路延迟，避免高并发测速拖垮数据面转发。" style="margin-bottom: 12px" />
      <el-button size="small" type="primary" :disabled="readonly" :loading="busy" @click="runPing">运行线路延迟探测</el-button>
      <pre class="mono-box" v-if="output" style="margin-top: 10px">{{ output }}</pre>
    </el-card>

    <!-- DIA-06 路由体检 -->
    <el-card v-else-if="activeId === 'DIA-06'" shadow="never">
      <template #header>
        <div style="display: flex; justify-content: space-between; align-items: center;">
          <span>DIA-06 · 路由只读体检（绝不自动修改配置）</span>
          <el-button size="small" type="primary" :loading="busy" @click="runHealth">运行体检</el-button>
        </div>
      </template>
      <el-table :data="healthChecks" size="small" border empty-text="点击“运行体检”开始只读检查">
        <el-table-column prop="check" label="检查项" width="180" />
        <el-table-column label="结果" width="90">
          <template #default="{ row }">
            <el-tag size="small" :type="row.status === 'PASS' ? 'success' : row.status === 'WARN' ? 'warning' : 'danger'">{{ row.status }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="detail" label="详情" />
      </el-table>
    </el-card>

    <!-- DIA-07 网络唤醒 WOL -->
    <el-card v-else-if="activeId === 'DIA-07'" shadow="never">
      <template #header>DIA-07 · 网络唤醒 (Wake-on-LAN Magic Packet)</template>
      <el-form :inline="true" size="small" @submit.prevent="runWOL">
        <el-form-item label="目标 MAC"><el-input v-model="wolForm.mac" placeholder="aa:bb:cc:dd:ee:01" /></el-form-item>
        <el-form-item label="广播地址"><el-input v-model="wolForm.broadcast" placeholder="255.255.255.255" /></el-form-item>
        <el-form-item><el-button type="primary" native-type="submit" :disabled="readonly" :loading="busy">发送唤醒包</el-button></el-form-item>
      </el-form>
      <pre class="mono-box" v-if="output">{{ output }}</pre>
    </el-card>

    <!-- DIA-08 子网计算 -->
    <el-card v-else-if="activeId === 'DIA-08'" shadow="never">
      <template #header>DIA-08 · 双栈 CIDR 子网计算（纯离线）</template>
      <el-form :inline="true" size="small" @submit.prevent="runSubnet">
        <el-form-item label="CIDR"><el-input v-model="subnetCIDR" placeholder="2001:db8:5600::1/56" style="width: 260px" /></el-form-item>
        <el-form-item><el-button type="primary" native-type="submit" :loading="busy">计算</el-button></el-form-item>
      </el-form>
      <pre class="mono-box" v-if="output">{{ output }}</pre>
    </el-card>

    <!-- DIA-09 IP 查询 -->
    <el-card v-else-if="activeId === 'DIA-09'" shadow="never">
      <template #header>DIA-09 · 本地 IP 库命中查询（基于 OBJ-08 生效版本，不猜测外部地理位置）</template>
      <el-form :inline="true" size="small" @submit.prevent="runIPLookup">
        <el-form-item label="IPv4 / IPv6 地址"><el-input v-model="lookupIP" placeholder="1.0.1.1" style="width: 240px" /></el-form-item>
        <el-form-item><el-button type="primary" native-type="submit" :loading="busy">本地查询</el-button></el-form-item>
      </el-form>
      <pre class="mono-box" v-if="output">{{ output }}</pre>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { apiRequest } from './api'

const props = defineProps<{ activeId: string; role: string }>()
const readonly = computed(() => props.role === 'readonly')
const busy = ref(false)
const output = ref('')
const healthChecks = ref<any[]>([])

const pingForm = reactive({ target: '127.0.0.1', iface: '', count: 3 })
const traceForm = reactive({ target: '127.0.0.1', iface: '' })
const dnsForm = reactive({ domain: 'localhost', server: '', type: 'A' })
const capForm = reactive({ iface: 'lo', seconds: 3, packets: 10 })
const wolForm = reactive({ mac: '', broadcast: '255.255.255.255' })
const subnetCIDR = ref('10.10.10.1/24')
const lookupIP = ref('1.0.1.1')

async function run(fn: () => Promise<any>) {
  busy.value = true
  output.value = ''
  try {
    const res = await fn()
    output.value = typeof res === 'string' ? res : JSON.stringify(res, null, 2)
  } catch (e: any) {
    output.value = `ERROR: ${e?.message || '请求失败'}`
  } finally {
    busy.value = false
  }
}

const runPing = () => run(() => apiRequest('/api/v1/ops/diagnostics/ping', { method: 'POST', body: JSON.stringify(pingForm) }))
const runTrace = () => run(() => apiRequest('/api/v1/ops/diagnostics/traceroute', { method: 'POST', body: JSON.stringify(traceForm) }))
const runDNS = () => run(() => apiRequest('/api/v1/ops/diagnostics/dns', { method: 'POST', body: JSON.stringify(dnsForm) }))
const runCapture = () => run(() => apiRequest('/api/v1/ops/diagnostics/capture', { method: 'POST', body: JSON.stringify(capForm) }))
const runWOL = () => run(() => apiRequest('/api/v1/ops/diagnostics/wol', { method: 'POST', body: JSON.stringify(wolForm) }))
const runSubnet = () => run(() => apiRequest(`/api/v1/ops/diagnostics/subnet?cidr=${encodeURIComponent(subnetCIDR.value)}`))
const runIPLookup = () => run(() => apiRequest(`/api/v1/ops/diagnostics/iplookup?ip=${encodeURIComponent(lookupIP.value)}`))

async function runHealth() {
  busy.value = true
  try {
    const res = await apiRequest<{ checks: any[] }>('/api/v1/ops/diagnostics/health')
    healthChecks.value = res.checks || []
  } finally {
    busy.value = false
  }
}

watch(() => props.activeId, () => {
  output.value = ''
  if (props.activeId === 'DIA-06') runHealth()
})
</script>

<style scoped>
.mono-box { background: #0f172a; color: #e2e8f0; padding: 12px; border-radius: 4px; max-height: 360px; overflow: auto; font-size: 12px; margin-top: 10px; }
</style>
