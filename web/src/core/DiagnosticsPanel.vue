<template>
  <div class="dia-panel">
    <!-- DIA-01 Ping -->
    <template v-if="activeId === 'DIA-01'">
      <div class="nx-pagehead">
        <div>
          <h1>Ping 诊断</h1>
          <div class="nx-pagehead-sub">向目标地址发送有界 ICMP 探测包，支持指定出接口。</div>
        </div>
      </div>
      <el-card shadow="never">
        <el-form :inline="true" size="small" @submit.prevent="runPing">
          <el-form-item label="目标"><el-input v-model="pingForm.target" placeholder="127.0.0.1" /></el-form-item>
          <el-form-item label="出接口（可选）"><el-input v-model="pingForm.iface" placeholder="enp1s0" /></el-form-item>
          <el-form-item label="次数"><el-input-number v-model="pingForm.count" :min="1" :max="10" /></el-form-item>
          <el-form-item><el-button type="primary" native-type="submit" :disabled="readonly" :loading="busy">执行 Ping</el-button></el-form-item>
        </el-form>
        <pre class="mono-box" v-if="output">{{ output }}</pre>
      </el-card>
    </template>

    <!-- DIA-02 Traceroute -->
    <template v-else-if="activeId === 'DIA-02'">
      <div class="nx-pagehead">
        <div>
          <h1>Traceroute 路由追踪</h1>
          <div class="nx-pagehead-sub">逐跳追踪数据包到达目标网络所经由的路由节点。</div>
        </div>
      </div>
      <el-card shadow="never">
        <el-form :inline="true" size="small" @submit.prevent="runTrace">
          <el-form-item label="目标"><el-input v-model="traceForm.target" placeholder="223.5.5.5" /></el-form-item>
          <el-form-item label="出接口（可选）"><el-input v-model="traceForm.iface" /></el-form-item>
          <el-form-item><el-button type="primary" native-type="submit" :disabled="readonly" :loading="busy">开始追踪</el-button></el-form-item>
        </el-form>
        <pre class="mono-box" v-if="output">{{ output }}</pre>
      </el-card>
    </template>

    <!-- DIA-03 / DNS-07 DNS 查询诊断 -->
    <template v-else-if="activeId === 'DIA-03' || activeId === 'DNS-07'">
      <div class="nx-pagehead">
        <div>
          <h1>DNS 查询诊断</h1>
          <div class="nx-pagehead-sub">执行真实域名解析测试，展示解析结果、耗时与状态分类（成功 / 否定应答 / 超时 / 拒绝）。</div>
        </div>
      </div>
      <el-card shadow="never">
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
    </template>

    <!-- DIA-04 抓包工具（同步 + 异步起停） -->
    <template v-else-if="activeId === 'DIA-04'">
      <div class="nx-pagehead">
        <div>
          <h1>有界抓包工具</h1>
          <div class="nx-pagehead-sub">仅限超级管理员使用，严格限制时长 ≤30 秒、包数 ≤1000 包，支持异步启停与取消。</div>
        </div>
      </div>
      <el-card shadow="never">
        <el-form :inline="true" size="small" @submit.prevent="runCapture">
          <el-form-item label="接口"><el-input v-model="capForm.iface" placeholder="lo" /></el-form-item>
          <el-form-item label="时长(s)"><el-input-number v-model="capForm.seconds" :min="1" :max="30" /></el-form-item>
          <el-form-item label="包数"><el-input-number v-model="capForm.packets" :min="1" :max="1000" /></el-form-item>
          <el-form-item>
            <el-button type="primary" native-type="submit" :disabled="role !== 'superadmin'" :loading="busy">单次有界抓包</el-button>
            <el-button type="warning" plain :disabled="role !== 'superadmin'" :loading="busy" @click="startAsyncCapture">启动异步抓包</el-button>
            <el-button v-if="activeJobId" type="danger" plain :disabled="role !== 'superadmin'" @click="cancelAsyncCapture">停止抓包 ({{ activeJobId }})</el-button>
          </el-form-item>
        </el-form>
        <pre class="mono-box" v-if="output">{{ output }}</pre>
      </el-card>
    </template>

    <!-- DIA-05 线路测速 -->
    <template v-else-if="activeId === 'DIA-05'">
      <div class="nx-pagehead">
        <div>
          <h1>线路测速</h1>
          <div class="nx-pagehead-sub">手动触发有界延迟与连通性探测，避免大流量压测影响数据面转发。</div>
        </div>
      </div>
      <el-card shadow="never">
        <el-button size="small" type="primary" :disabled="readonly" :loading="busy" @click="runPing">运行线路延迟探测</el-button>
        <pre class="mono-box" v-if="output">{{ output }}</pre>
      </el-card>
    </template>

    <!-- DIA-06 路由体检 -->
    <template v-else-if="activeId === 'DIA-06'">
      <div class="nx-pagehead">
        <div>
          <h1>路由只读体检</h1>
          <div class="nx-pagehead-sub">一键检查转发、防火墙、DNS 与控制面健康状态，绝不自动修改系统配置。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" type="primary" :loading="busy" @click="runHealth">运行体检</el-button>
        </div>
      </div>
      <el-card shadow="never">
        <el-table :data="healthChecks" size="small" border empty-text="点击右上角「运行体检」开始只读检查">
          <el-table-column prop="check" label="检查项" width="190" />
          <el-table-column label="结果" width="100">
            <template #default="{ row }">
              <span class="nx-badge" :class="row.status === 'PASS' ? 'ok' : row.status === 'WARN' ? 'warn' : 'err'">{{ row.status }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="detail" label="详情" />
        </el-table>
      </el-card>
    </template>

    <!-- DIA-07 网络唤醒 WOL -->
    <template v-else-if="activeId === 'DIA-07'">
      <div class="nx-pagehead">
        <div>
          <h1>网络唤醒 (Wake-on-LAN)</h1>
          <div class="nx-pagehead-sub">向局域网指定 MAC 地址发送魔术唤醒数据包。</div>
        </div>
      </div>
      <el-card shadow="never">
        <el-form :inline="true" size="small" @submit.prevent="runWOL">
          <el-form-item label="目标 MAC"><el-input v-model="wolForm.mac" placeholder="aa:bb:cc:dd:ee:01" /></el-form-item>
          <el-form-item label="广播地址"><el-input v-model="wolForm.broadcast" placeholder="255.255.255.255" /></el-form-item>
          <el-form-item><el-button type="primary" native-type="submit" :disabled="readonly" :loading="busy">发送唤醒包</el-button></el-form-item>
        </el-form>
        <pre class="mono-box" v-if="output">{{ output }}</pre>
      </el-card>
    </template>

    <!-- DIA-08 子网计算 -->
    <template v-else-if="activeId === 'DIA-08'">
      <div class="nx-pagehead">
        <div>
          <h1>双栈 CIDR 子网计算</h1>
          <div class="nx-pagehead-sub">纯离线计算 IPv4 / IPv6 网段范围、掩码与可用主机数量。</div>
        </div>
      </div>
      <el-card shadow="never">
        <el-form :inline="true" size="small" @submit.prevent="runSubnet">
          <el-form-item label="CIDR"><el-input v-model="subnetCIDR" placeholder="2001:db8:5600::1/56" style="width: 260px" /></el-form-item>
          <el-form-item><el-button type="primary" native-type="submit" :loading="busy">计算</el-button></el-form-item>
        </el-form>
        <pre class="mono-box" v-if="output">{{ output }}</pre>
      </el-card>
    </template>

    <!-- DIA-09 IP 查询 -->
    <template v-else-if="activeId === 'DIA-09'">
      <div class="nx-pagehead">
        <div>
          <h1>本地 IP 地址库查询</h1>
          <div class="nx-pagehead-sub">查询任意 IPv4 / IPv6 地址是否命中当前生效的国内双栈地址库。</div>
        </div>
      </div>
      <el-card shadow="never">
        <el-form :inline="true" size="small" @submit.prevent="runIPLookup">
          <el-form-item label="IPv4 / IPv6 地址"><el-input v-model="lookupIP" placeholder="1.0.1.1" style="width: 240px" /></el-form-item>
          <el-form-item><el-button type="primary" native-type="submit" :loading="busy">本地查询</el-button></el-form-item>
        </el-form>
        <pre class="mono-box" v-if="output">{{ output }}</pre>
      </el-card>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { apiRequest } from './api'

const props = defineProps<{ activeId: string; role: string }>()
const readonly = computed(() => props.role === 'readonly')
const busy = ref(false)
const output = ref('')
const activeJobId = ref('')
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

async function startAsyncCapture() {
  busy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/ops/diagnostics/capture/start', { method: 'POST', body: JSON.stringify(capForm) })
    activeJobId.value = res.job_id || ''
    output.value = JSON.stringify(res, null, 2)
  } catch (e: any) {
    output.value = `ERROR: ${e?.message || '启动失败'}`
  } finally {
    busy.value = false
  }
}

async function cancelAsyncCapture() {
  if (!activeJobId.value) return
  try {
    const res = await apiRequest<any>('/api/v1/ops/diagnostics/capture/cancel', { method: 'POST', body: JSON.stringify({ job_id: activeJobId.value }) })
    output.value = JSON.stringify(res, null, 2)
    activeJobId.value = ''
  } catch (e: any) {
    output.value = `ERROR: ${e?.message || '取消失败'}`
  }
}

async function runHealth() {
  busy.value = true
  try {
    const res = await apiRequest<{ checks: any[] }>('/api/v1/ops/diagnostics/health')
    healthChecks.value = res.checks || []
  } finally {
    busy.value = false
  }
}

watch(
  () => props.activeId,
  () => {
    output.value = ''
    if (props.activeId === 'DIA-06') runHealth()
  },
)
</script>

<style scoped>
.mono-box {
  background: #0f172a;
  color: #e2e8f0;
  padding: 12px;
  border-radius: 6px;
  max-height: 360px;
  overflow: auto;
  font-size: 12px;
  margin-top: 10px;
}
</style>
