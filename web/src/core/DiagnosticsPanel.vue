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
        <div style="display: flex; gap: 6px; margin-bottom: 10px; flex-wrap: wrap; align-items: center">
          <span style="font-size: 12px; color: var(--nx-muted)">常用目标：</span>
          <el-button size="small" plain @click="pingForm.target = '127.0.0.1'">本机 (127.0.0.1)</el-button>
          <el-button size="small" plain @click="pingForm.target = '223.5.5.5'">223.5.5.5</el-button>
          <el-button size="small" plain @click="pingForm.target = '1.1.1.1'">1.1.1.1</el-button>
        </div>
        <el-form :inline="true" size="small" @submit.prevent="runPing">
          <el-form-item label="目标"><el-input v-model="pingForm.target" placeholder="127.0.0.1" /></el-form-item>
          <el-form-item label="出接口（可选）"><el-input v-model="pingForm.iface" placeholder="enp1s0" /></el-form-item>
          <el-form-item label="次数"><el-input-number v-model="pingForm.count" :min="1" :max="10" /></el-form-item>
          <el-form-item><el-button type="primary" native-type="submit" :disabled="readonly" :loading="busy">执行 Ping</el-button></el-form-item>
        </el-form>
        <div v-if="output" style="display: flex; justify-content: flex-end; margin-top: 8px">
          <el-button size="small" link @click="copyText(output, 'Ping 输出')"><NxIcon name="copy" :size="13" style="margin-right: 4px" />复制结果</el-button>
        </div>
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
        <div style="display: flex; gap: 6px; margin-bottom: 10px; flex-wrap: wrap; align-items: center">
          <span style="font-size: 12px; color: var(--nx-muted)">常用目标：</span>
          <el-button size="small" plain @click="traceForm.target = '223.5.5.5'">223.5.5.5</el-button>
          <el-button size="small" plain @click="traceForm.target = '1.1.1.1'">1.1.1.1</el-button>
        </div>
        <el-form :inline="true" size="small" @submit.prevent="runTrace">
          <el-form-item label="目标"><el-input v-model="traceForm.target" placeholder="223.5.5.5" /></el-form-item>
          <el-form-item label="出接口（可选）"><el-input v-model="traceForm.iface" /></el-form-item>
          <el-form-item><el-button type="primary" native-type="submit" :disabled="readonly" :loading="busy">开始追踪</el-button></el-form-item>
        </el-form>
        <div v-if="output" style="display: flex; justify-content: flex-end; margin-top: 8px">
          <el-button size="small" link @click="copyText(output, 'Traceroute 输出')"><NxIcon name="copy" :size="13" style="margin-right: 4px" />复制结果</el-button>
        </div>
        <pre class="mono-box" v-if="output">{{ output }}</pre>
      </el-card>
    </template>

    <!-- DIA-03 / DNS-07 DNS 查询诊断 -->
    <template v-else-if="activeId === 'DIA-03' || activeId === 'DNS-07'">
      <div class="nx-pagehead">
        <div>
          <h1>DNS 查询诊断</h1>
          <div class="nx-pagehead-sub">执行真实域名解析测试，展示解析结果、耗时与状态分类（成功 / 否定应答 / 超时 / 拒绝）；本页仅测试 DNS 解析，不替代 POL-06 流量路径推演。</div>
        </div>
      </div>
      <el-card shadow="never">
        <div style="display: flex; gap: 6px; margin-bottom: 10px; flex-wrap: wrap; align-items: center">
          <span style="font-size: 12px; color: var(--nx-muted)">快捷测试：</span>
          <el-button size="small" plain @click="dnsForm.domain = 'example.com'; dnsForm.type = 'A'">example.com (A)</el-button>
          <el-button size="small" plain @click="dnsForm.domain = 'baidu.com'; dnsForm.type = 'A'">baidu.com (A)</el-button>
          <el-button size="small" plain @click="dnsForm.domain = 'cloudflare.com'; dnsForm.type = 'AAAA'">cloudflare.com (AAAA)</el-button>
          <el-button size="small" plain @click="dnsForm.domain = 'router.home.arpa'; dnsForm.type = 'A'">router.home.arpa (本地)</el-button>
        </div>
        <el-form :inline="true" size="small" @submit.prevent="runDNS">
          <el-form-item label="域名"><el-input v-model="dnsForm.domain" placeholder="example.com" /></el-form-item>
          <el-form-item label="服务器（可选）"><el-input v-model="dnsForm.server" placeholder="默认本机入口 (:53)" /></el-form-item>
          <el-form-item label="类型">
            <el-select v-model="dnsForm.type" style="width: 96px">
              <el-option label="A" value="A" /><el-option label="AAAA" value="AAAA" /><el-option label="CNAME" value="CNAME" />
              <el-option label="TXT" value="TXT" /><el-option label="NS" value="NS" /><el-option label="MX" value="MX" /><el-option label="PTR" value="PTR" />
            </el-select>
          </el-form-item>
          <el-form-item><el-button type="primary" native-type="submit" :disabled="readonly" :loading="busy">执行查询</el-button></el-form-item>
        </el-form>
        <div v-if="output" style="display: flex; justify-content: flex-end; margin-top: 8px">
          <el-button size="small" link @click="copyText(output, 'DNS 诊断输出')">
            <NxIcon name="copy" :size="13" style="margin-right: 4px" />复制结果
          </el-button>
        </div>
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
            <el-button v-if="activeCaptureTask" type="danger" plain :disabled="role !== 'superadmin'" @click="cancelAsyncCapture">停止抓包 ({{ activeCaptureTask.id }})</el-button>
            <el-button v-if="activeCaptureTask" size="small" @click="taskStore.drawerOpen = true">查看后台任务</el-button>
          </el-form-item>
        </el-form>
        <div v-if="output" style="display: flex; justify-content: flex-end; margin-top: 8px">
          <el-button size="small" link @click="copyText(output, '诊断输出')">
            <NxIcon name="copy" :size="13" style="margin-right: 4px" />复制结果
          </el-button>
        </div>
        <pre class="mono-box" v-if="output">{{ output }}</pre>
      </el-card>
    </template>

    <!-- DIA-05 线路测速 -->
    <template v-else-if="activeId === 'DIA-05'">
      <div class="nx-pagehead">
        <div>
          <h1>线路延迟探测</h1>
          <div class="nx-pagehead-sub">手动触发有界延迟与连通性探测。吞吐测速功能待后续支持。</div>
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
          <el-button size="small" :loading="busy" @click="runLineCheck">六层线路检测</el-button>
          <el-button size="small" type="primary" :loading="busy" @click="runHealth">运行体检</el-button>
          <el-button v-if="props.role === 'superadmin'" size="small" type="success" plain :loading="busy" @click="exportDiagBundle">一键导出脱敏诊断包</el-button>
        </div>
      </div>
      <el-card v-if="lineLayers.length > 0" shadow="never" style="margin-bottom: 14px">
        <template #header><span>六层线路诊断结果（OPS-05）</span></template>
        <el-table :data="lineLayers" size="small" border>
          <el-table-column prop="label" label="检测层级" width="210" />
          <el-table-column label="状态" width="100">
            <template #default="{ row }">
              <StatusBadge
                :tone="row.status === 'ok' ? 'ok' : row.status === 'warn' ? 'warn' : 'err'"
                :label="row.status === 'ok' ? '正常' : row.status === 'warn' ? '提示' : '异常'"
              />
            </template>
          </el-table-column>
          <el-table-column prop="latency_ms" label="延迟 (ms)" width="100" />
          <el-table-column prop="detail" label="详情" />
        </el-table>
      </el-card>
      <el-card shadow="never">
        <el-table :data="healthChecks" size="small" border empty-text="点击右上角「运行体检」开始只读检查">
          <el-table-column prop="check" label="检查项" width="190" />
          <el-table-column label="结果" width="110">
            <template #default="{ row }">
              <StatusBadge
                :tone="row.status === 'PASS' ? 'ok' : row.status === 'WARN' ? 'warn' : 'err'"
                :label="row.status === 'PASS' ? '通过' : row.status === 'WARN' ? '警告' : '异常'"
              />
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
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest, createSubmitLock, formatErrorMessage } from './api'
import { copyText } from './composables'
import { notifyError, notifySuccess } from './notify'
import NxIcon from './NxIcon.vue'
import StatusBadge from './StatusBadge.vue'
import { markCaptureStopped, refreshBackendTasks, registerCaptureTask, taskStore } from './tasks'

const props = defineProps<{ activeId: string; role: string }>()
const readonly = computed(() => props.role === 'readonly')
const busy = ref(false)
const output = ref('')
const healthChecks = ref<any[]>([])
const submitLock = createSubmitLock()

const activeCaptureTask = computed(() => taskStore.items.find((t) => t.kind === 'capture' && t.status === 'running') || null)

const pingForm = reactive({ target: '127.0.0.1', iface: '', count: 3 })
const traceForm = reactive({ target: '127.0.0.1', iface: '' })
const dnsForm = reactive({ domain: 'localhost', server: '', type: 'A' })
const capForm = reactive({ iface: 'lo', seconds: 3, packets: 10 })
const wolForm = reactive({ mac: '', broadcast: '255.255.255.255' })
const subnetCIDR = ref('10.10.10.1/24')
const lookupIP = ref('1.0.1.1')

function formatDiagOutput(res: any): string {
  if (typeof res === 'string') return res
  if (res && typeof res === 'object') {
    const rawText = typeof res.output === 'string' ? res.output : typeof res.stdout === 'string' ? res.stdout : ''
    if (rawText) {
      const meta: string[] = []
      if (typeof res.ok === 'boolean') meta.push(res.ok ? '状态: 成功' : '状态: 失败')
      if (res.status && typeof res.status === 'string') meta.push(`分类: ${res.status}`)
      if (typeof res.duration_ms === 'number') meta.push(`耗时: ${res.duration_ms} ms`)
      if (res.target) meta.push(`目标: ${res.target}`)
      if (res.domain) meta.push(`域名: ${res.domain}${res.type ? ` (${res.type})` : ''}`)
      const header = meta.length > 0 ? `[${meta.join(' · ')}]\n\n` : ''
      return header + rawText.trim()
    }
  }
  return JSON.stringify(res, null, 2)
}

async function run(fn: () => Promise<any>) {
  await submitLock.run('diag-run', async () => {
    busy.value = true
    output.value = ''
    try {
      const res = await fn()
      output.value = formatDiagOutput(res)
    } catch (e: any) {
      const msg = formatErrorMessage(e)
      output.value = `执行失败：${msg}`
      notifyError('诊断执行失败', msg)
    } finally {
      busy.value = false
    }
  })
}

const runPing = () => run(() => apiRequest('/api/v1/ops/diagnostics/ping', { method: 'POST', body: JSON.stringify(pingForm) }))
const runTrace = () => run(() => apiRequest('/api/v1/ops/diagnostics/traceroute', { method: 'POST', body: JSON.stringify(traceForm) }))
const runDNS = () => run(() => apiRequest('/api/v1/ops/diagnostics/dns', { method: 'POST', body: JSON.stringify(dnsForm) }))
const runCapture = () => run(() => apiRequest('/api/v1/ops/diagnostics/capture', { method: 'POST', body: JSON.stringify(capForm) }))
const runWOL = () => run(() => apiRequest('/api/v1/ops/diagnostics/wol', { method: 'POST', body: JSON.stringify(wolForm) }))
const runSubnet = () => run(() => apiRequest(`/api/v1/ops/diagnostics/subnet?cidr=${encodeURIComponent(subnetCIDR.value)}`))
const runIPLookup = () => run(() => apiRequest(`/api/v1/ops/diagnostics/iplookup?ip=${encodeURIComponent(lookupIP.value)}`))

async function startAsyncCapture() {
  await submitLock.run('diag-capture-start', async () => {
    busy.value = true
    try {
      const res = await apiRequest<any>('/api/v1/ops/diagnostics/capture/start', { method: 'POST', body: JSON.stringify(capForm) })
      const taskId = String(res.id || res.job_id || '')
      if (taskId) {
        registerCaptureTask(taskId, capForm.iface)
      }
      output.value = JSON.stringify(res, null, 2)
    } catch (e: any) {
      const msg = formatErrorMessage(e)
      output.value = `启动失败：${msg}`
      notifyError('启动异步抓包失败', msg)
    } finally {
      busy.value = false
    }
  })
}

async function cancelAsyncCapture() {
  const cur = activeCaptureTask.value
  if (!cur) return
  try {
    const res = await apiRequest<any>('/api/v1/ops/diagnostics/capture/cancel', {
      method: 'POST',
      body: JSON.stringify({ id: cur.id }),
    })
    output.value = JSON.stringify(res, null, 2)
    markCaptureStopped(cur.id, '已手动停止抓包')
    notifySuccess('已停止抓包任务', cur.id)
  } catch (e: any) {
    const msg = formatErrorMessage(e)
    output.value = `取消失败：${msg}`
    notifyError('停止抓包失败', msg)
  }
}

const lineLayers = ref<any[]>([])

async function runLineCheck() {
  busy.value = true
  try {
    const res = await apiRequest<{ layers: any[] }>('/api/v1/ops/diagnostics/line-check', { method: 'POST', body: '{}' })
    lineLayers.value = res.layers || []
    notifySuccess('六层线路检测已完成')
  } catch (e: any) {
    notifyError('六层线路检测失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function exportDiagBundle() {
  busy.value = true
  try {
    const res = await apiRequest<{ filename: string; sha256: string; redacted_count: number; archive_base64: string }>(
      '/api/v1/ops/diagnostics/bundle',
      { method: 'POST', body: '{}' },
    )
    const bin = atob(res.archive_base64)
    const bytes = new Uint8Array(bin.length)
    for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i)
    const blob = new Blob([bytes], { type: 'application/gzip' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = res.filename
    a.click()
    URL.revokeObjectURL(url)
    notifySuccess(`脱敏诊断包已导出 (${res.filename}，已脱敏 ${res.redacted_count} 处敏感信息)`)
  } catch (e: any) {
    notifyError('导出诊断包失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function runHealth() {
  busy.value = true
  try {
    const res = await apiRequest<{ checks: any[] }>('/api/v1/ops/diagnostics/health')
    healthChecks.value = res.checks || []
  } catch (e: any) {
    notifyError('运行路由体检失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

watch(
  () => props.activeId,
  () => {
    output.value = ''
    if (props.activeId === 'DIA-06') void runHealth()
    if (props.activeId === 'DIA-04') void refreshBackendTasks()
  },
)

onMounted(() => {
  if (props.activeId === 'DIA-06') void runHealth()
  if (props.activeId === 'DIA-04') void refreshBackendTasks()
})
</script>

<style scoped>
.mono-box {
  background: #0f172a;
  color: #e2e8f0;
  padding: 12px;
  border-radius: 6px;
  min-height: 280px;
  height: clamp(280px, calc(100vh - 330px), 780px);
  overflow: auto;
  font-size: 12px;
  line-height: 1.55;
  margin-top: 10px;
  white-space: pre-wrap;
  word-break: break-word;
}
</style>
