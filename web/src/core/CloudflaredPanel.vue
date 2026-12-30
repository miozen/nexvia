<template>
  <ExtensionAppShell
    app-id="cloudflared"
    display-name="cloudflared"
    :role="role"
    :readonly="readonly"
    :loading="loading"
    :service-state="status?.service_state || 'not-installed'"
    :service-ready="Boolean(status?.service_installed)"
    :enabled="Boolean(status?.enabled)"
    not-ready-hint="请先安装 cloudflared 软件包并配置隧道 Token"
    v-model:runtime-outbound="runtimeOutbound"
    v-model:updater-outbound="updaterOutbound"
    runtime-outbound-hint="隧道连接至 Cloudflare 边缘节点的出站路径"
    updater-outbound-hint="拉取与升级安装包的出站路径（代理不可用时中止）"
    @refresh="loadAll"
    @navigate="(id) => emit('navigate', id)"
  >
    <template #badges>
      <StatusBadge :tone="tunnelTone" :label="tunnelLabel" />
    </template>

    <template #meta>
      <el-descriptions-item label="当前版本">
        <span class="nx-mono">{{ status?.version || '未安装' }}</span>
      </el-descriptions-item>
      <el-descriptions-item label="隧道状态">
        <span>{{ status?.tunnel_detail || '未连接' }}</span>
      </el-descriptions-item>
      <el-descriptions-item label="传输协议">
        <span class="nx-mono">{{ protocolLabel(status?.protocol) }} · IP 族 {{ status?.edge_ip_version || 'auto' }}</span>
      </el-descriptions-item>
      <el-descriptions-item label="配置目录">
        <span class="nx-mono">{{ status?.config_dir || '/etc/nexvia/apps/cloudflared' }}</span>
      </el-descriptions-item>
    </template>

    <template #usage>
      <el-descriptions-item label="引用说明" :span="2">
        <span class="muted">
          使用 Cloudflare Zero Trust 远程管理隧道 Token 接入，域名路由与访问策略在 Cloudflare 官方控制台维护；指向本机 <span class="nx-mono">http://127.0.0.1:3001</span> 等内网源站即可穿透，无需向公网开放入站端口。
        </span>
      </el-descriptions-item>
    </template>

    <el-tabs v-model="activeTab" type="border-card">
      <!-- 页签 1：隧道与日志 -->
      <el-tab-pane label="隧道与日志" name="tunnel">
        <el-card shadow="never" style="margin-bottom: 14px">
          <template #header>
            <div class="cf-head-row">
              <strong>隧道接入配置</strong>
              <StatusBadge
                :tone="status?.token_configured ? 'ok' : 'warn'"
                :label="status?.token_configured ? `Token 已配置 (${status.token_masked})` : '未配置 Token'"
              />
            </div>
          </template>

          <el-form label-width="115px" size="small" style="max-width: 720px">
            <el-form-item label="隧道 Token">
              <el-input
                v-model="cfgForm.token"
                type="password"
                show-password
                :disabled="!isSuperAdmin"
                placeholder="粘贴 Cloudflare Zero Trust 远程管理隧道 Token（留空保持现有 Token 不变）"
              />
              <div class="nx-field-hint">Token 以 0600 权限本地加密保护存储，不会在日志或状态接口中明文输出。</div>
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
              <el-button size="small" type="primary" :disabled="!isSuperAdmin || busy" :loading="busy" @click="saveConfig">保存配置</el-button>
              <el-button size="small" :loading="diagBusy" @click="runProbe">连通性检测</el-button>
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

          <div v-if="probeMeta" class="nx-notice-bar" :class="probeMeta.ok ? 'ok' : 'warn'" style="margin-top: 8px">
            <StatusBadge :tone="probeMeta.ok ? 'ok' : 'warn'" :label="probeMeta.ok ? '隧道已连通' : '待连接'" />
            <div style="margin-left: 6px">{{ probeMeta.output || probeMeta.error }}（{{ probeMeta.latency_ms }} ms）</div>
          </div>
        </el-card>

        <el-card shadow="never">
          <template #header>
            <div class="cf-head-row">
              <div style="display: flex; align-items: center; gap: 8px">
                <strong>运行日志</strong>
                <span class="muted">已自动脱敏遮蔽隧道 Token</span>
              </div>
              <div style="display: flex; gap: 8px; align-items: center">
                <el-input v-model="logFilter" size="small" placeholder="关键字筛选" clearable style="width: 180px" @keyup.enter="loadLogs" />
                <el-select v-model="logLines" size="small" style="width: 100px" @change="loadLogs">
                  <el-option label="最近 100 行" :value="100" />
                  <el-option label="最近 200 行" :value="200" />
                  <el-option label="最近 500 行" :value="500" />
                </el-select>
                <el-button size="small" :loading="diagBusy" @click="loadLogs">刷新</el-button>
              </div>
            </div>
          </template>
          <pre class="nx-terminal-box" style="min-height: 200px">{{ logOutput || '暂无运行日志，启动服务后点击刷新查看。' }}</pre>
        </el-card>
      </el-tab-pane>

      <!-- 页签 2：更新来源与服务配置 -->
      <el-tab-pane label="更新来源与服务配置" name="source">
        <AppUpdateSourcePanel
          app-id="cloudflared"
          :role="role"
          :source="status?.update_source"
          @updated="loadAll"
        />
      </el-tab-pane>
    </el-tabs>
  </ExtensionAppShell>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from './api'
import AppUpdateSourcePanel from './AppUpdateSourcePanel.vue'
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
const activeTab = ref('tunnel')

const status = ref<any>(null)
const runtimeOutbound = ref('direct_wan')
const updaterOutbound = ref('strict_proxy')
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
    const [stRes, appsRes] = await Promise.all([
      apiRequest<any>('/api/v1/apps/cloudflared/status'),
      apiRequest<any>('/api/v1/apps').catch(() => null),
    ])
    status.value = stRes
    cfgForm.protocol = stRes?.protocol || 'auto'
    cfgForm.edge_ip_version = stRes?.edge_ip_version || 'auto'
    cfgForm.token = ''
    const appEntry = (appsRes?.apps || []).find((a: any) => a?.manifest?.app_id === 'cloudflared')
    if (appEntry?.manifest?.runtime?.outbound_defaults) {
      runtimeOutbound.value = appEntry.manifest.runtime.outbound_defaults.runtime || 'direct_wan'
      updaterOutbound.value = appEntry.manifest.runtime.outbound_defaults.updater || 'strict_proxy'
    }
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
