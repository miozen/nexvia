<template>
  <ExtensionAppShell
    app-id="cloudflared"
    display-name="cloudflared"
    deploy-type="native"
    :version="status?.version || ''"
    :role="role"
    :readonly="readonly"
    :loading="loading"
    :service-state="status?.service_state || 'not-installed'"
    :service-ready="Boolean(status?.service_installed)"
    :enabled="Boolean(status?.enabled)"
    :uptime="status?.uptime"
    :cpu-percent="status?.cpu_percent"
    :memory-usage="status?.memory_usage"
    :show-deploy-footer="activeTab === 'runtime'"
    not-ready-hint="请先在组件管理中心完成 cloudflared 安装"
    @refresh="loadAll"
    @navigate="(id) => emit('navigate', id)"
  >
    <template #badges>
      <StatusBadge :tone="tunnelTone" :label="tunnelLabel" />
    </template>

    <el-tabs v-model="activeTab" class="ext-clean-tabs">
      <!-- 页签 1：运行管理 -->
      <el-tab-pane label="运行管理" name="runtime">
        <div class="info-section-title">服务信息</div>
        <div class="info-kv-list">
          <div class="info-kv-row">
            <span class="info-k">隧道连接</span>
            <span class="info-v">{{ status?.tunnel_detail || '未连接' }}</span>
          </div>
          <div class="info-kv-row">
            <span class="info-k">隧道凭证</span>
            <span class="info-v nx-mono">{{ status?.token_configured ? status.token_masked : '未配置' }}</span>
          </div>
          <div class="info-kv-row">
            <span class="info-k">传输协议</span>
            <span class="info-v nx-mono">{{ protocolLabel(status?.protocol) }} · IP 族 {{ status?.edge_ip_version || 'auto' }}</span>
          </div>
          <div class="info-kv-row">
            <span class="info-k">配置目录</span>
            <span class="info-v nx-mono">{{ status?.config_dir || '/etc/nexvia/apps/cloudflared' }}</span>
          </div>
          <div class="info-kv-row">
            <span class="info-k">使用说明</span>
            <span class="info-v muted">域名路由与访问策略在 Cloudflare Zero Trust 控制台维护；源站指向 127.0.0.1:3001 等内网服务即可穿透，无需开放公网端口。</span>
          </div>
        </div>
      </el-tab-pane>

      <!-- 页签 2：自定义 -->
      <el-tab-pane label="自定义" name="custom">
        <el-form label-width="115px" size="small" style="max-width: 720px">
          <el-form-item label="隧道 Token">
            <el-input
              v-model="cfgForm.token"
              type="password"
              show-password
              :disabled="!isSuperAdmin"
              placeholder="粘贴 Cloudflare Zero Trust 远程管理隧道 Token（留空保持现有 Token 不变）"
            />
            <div class="nx-field-hint">以 0600 权限本地保护存储，不会在日志或状态接口中明文输出。</div>
          </el-form-item>
          <el-form-item label="传输协议">
            <el-radio-group v-model="cfgForm.protocol" :disabled="!isSuperAdmin">
              <el-radio-button value="auto">自动 (auto)</el-radio-button>
              <el-radio-button value="quic">QUIC (UDP 7844)</el-radio-button>
              <el-radio-button value="http2">HTTP/2 (TCP 7844)</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="边缘 IP 协议族">
            <el-radio-group v-model="cfgForm.edge_ip_version" :disabled="!isSuperAdmin">
              <el-radio-button value="auto">双栈自动</el-radio-button>
              <el-radio-button value="4">仅 IPv4</el-radio-button>
              <el-radio-button value="6">仅 IPv6</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <el-form-item>
            <el-button size="small" type="primary" :disabled="!isSuperAdmin || busy" :loading="busy" @click="saveConfig">保存隧道配置</el-button>
            <el-button
              v-if="status?.token_configured"
              size="small"
              type="danger"
              plain
              :disabled="!isSuperAdmin || busy"
              @click="clearToken"
            >清除 Token</el-button>
          </el-form-item>
        </el-form>
      </el-tab-pane>

      <!-- 页签 3：运行日志 -->
      <el-tab-pane v-if="role === 'superadmin'" label="运行日志" name="logs">
        <div class="cf-head-row" style="margin-bottom: 10px">
          <span class="muted">运行日志已自动脱敏遮蔽隧道 Token</span>
          <div style="display: flex; gap: 8px; align-items: center">
            <el-input v-model="logFilter" size="small" placeholder="关键字筛选" clearable style="width: 180px" @keyup.enter="loadLogs" />
            <el-select v-model="logLines" size="small" style="width: 105px" @change="loadLogs">
              <el-option label="最近 100 行" :value="100" />
              <el-option label="最近 200 行" :value="200" />
              <el-option label="最近 500 行" :value="500" />
            </el-select>
            <el-button size="small" :loading="diagBusy" @click="loadLogs">刷新日志</el-button>
          </div>
        </div>
        <pre class="nx-terminal-box nx-terminal-fill">{{ logOutput || '暂无运行日志，启动服务后点击刷新查看。' }}</pre>
      </el-tab-pane>

      <!-- 页签 4：服务诊断 -->
      <el-tab-pane label="服务诊断" name="diag">
        <div class="cf-head-row" style="margin-bottom: 12px">
          <el-button size="small" type="primary" :loading="diagBusy" @click="runProbe">执行隧道连通性检测</el-button>
        </div>
        <div v-if="probeMeta" class="nx-notice-bar" :class="probeMeta.ok ? 'ok' : 'warn'">
          <StatusBadge :tone="probeMeta.ok ? 'ok' : 'warn'" :label="probeMeta.ok ? '隧道已连通' : '待连接'" />
          <div style="margin-left: 6px">{{ probeMeta.output || probeMeta.error }}（{{ probeMeta.latency_ms }} ms）</div>
        </div>
        <div v-else class="muted">点击上方按钮检测 cloudflared 进程与 Cloudflare 边缘隧道注册状态。</div>
      </el-tab-pane>
    </el-tabs>
  </ExtensionAppShell>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from './api'
import { confirmDanger } from './confirm'
import ExtensionAppShell from './ExtensionAppShell.vue'
import { notifyError, notifySuccess } from './notify'
import StatusBadge from './StatusBadge.vue'

const props = defineProps<{ role?: string; readonly?: boolean }>()
const emit = defineEmits<{ (e: 'navigate', id: string): void }>()

const isSuperAdmin = computed(() => props.role === 'superadmin')

const loading = ref(false)
const busy = ref(false)
const diagBusy = ref(false)
const activeTab = ref('runtime')

const status = ref<any>(null)
const probeMeta = ref<any>(null)
const logLines = ref(100)
const logFilter = ref('')
const logOutput = ref('')

const cfgForm = reactive({
  token: '',
  protocol: 'auto',
  edge_ip_version: 'auto',
})

const tunnelTone = computed<'ok' | 'warn' | 'neutral'>(() => {
  const s = status.value?.tunnel_state
  if (s === 'connected') return 'ok'
  if (s === 'reconnecting') return 'warn'
  return 'neutral'
})

const tunnelLabel = computed(() => {
  const s = status.value?.tunnel_state
  if (s === 'connected') return '隧道已连接'
  if (s === 'reconnecting') return '隧道重连中'
  return '隧道未连接'
})

function protocolLabel(p?: string): string {
  if (p === 'quic') return 'QUIC'
  if (p === 'http2') return 'HTTP/2'
  return '自动 (auto)'
}

async function loadAll() {
  loading.value = true
  try {
    const stRes = await apiRequest<any>('/api/v1/apps/cloudflared/status')
    status.value = stRes
    cfgForm.protocol = stRes?.protocol || 'auto'
    cfgForm.edge_ip_version = stRes?.edge_ip_version || 'auto'
    cfgForm.token = ''
  } catch (e: any) {
    notifyError('加载 cloudflared 状态失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function saveConfig() {
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/cloudflared/config', {
      method: 'POST',
      body: JSON.stringify({
        token: cfgForm.token.trim(),
        protocol: cfgForm.protocol,
        edge_ip_version: cfgForm.edge_ip_version,
      }),
    })
    notifySuccess('已保存 cloudflared 隧道配置')
    await loadAll()
  } catch (e: any) {
    notifyError('保存配置失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function clearToken() {
  const ok = await confirmDanger({
    title: '清除隧道 Token',
    message: '清除后隧道将无法建立连接，直到重新填写有效 Token。确认继续？',
    confirmText: '确认清除',
  })
  if (!ok) return
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/cloudflared/config', {
      method: 'POST',
      body: JSON.stringify({
        clear_token: true,
        protocol: cfgForm.protocol,
        edge_ip_version: cfgForm.edge_ip_version,
      }),
    })
    notifySuccess('已清除隧道 Token')
    await loadAll()
  } catch (e: any) {
    notifyError('清除 Token 失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function runProbe() {
  diagBusy.value = true
  try {
    probeMeta.value = await apiRequest<any>('/api/v1/apps/cloudflared/diag', {
      method: 'POST',
      body: JSON.stringify({ action: 'probe' }),
    })
  } catch (e: any) {
    notifyError('执行连通性检测失败', formatErrorMessage(e))
  } finally {
    diagBusy.value = false
  }
}

async function loadLogs() {
  diagBusy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/apps/cloudflared/diag', {
      method: 'POST',
      body: JSON.stringify({ action: 'logs', lines: logLines.value, filter: logFilter.value.trim() }),
    })
    logOutput.value = res.output || res.error || '(暂无日志)'
  } catch (e: any) {
    notifyError('读取运行日志失败', formatErrorMessage(e))
  } finally {
    diagBusy.value = false
  }
}

onMounted(loadAll)
</script>

<style scoped>
.info-section-title {
  font-size: 13px;
  font-weight: 600;
  margin-bottom: 10px;
}
.info-kv-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.info-kv-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 16px;
  font-size: 13px;
}
.info-k {
  color: var(--nx-muted);
  white-space: nowrap;
}
.info-v {
  text-align: right;
  color: var(--nx-text);
}
.cf-head-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
