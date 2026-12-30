<template>
  <div class="ss-panel" v-loading="loading">
    <!-- 顶部状态与独立入口卡片 -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="ss-head-row">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <strong>Sub-Store</strong>
            <StatusBadge
              :tone="status?.container_state === 'running' ? 'ok' : status?.container_found ? 'warn' : 'neutral'"
              :label="containerStateLabel(status?.container_state)"
            />
            <StatusBadge
              v-if="status?.container_state === 'running'"
              :tone="status?.http_probe_ok ? 'ok' : 'err'"
              :label="status?.http_probe_ok ? '服务可达' : '服务不可达'"
            />
          </div>
          <div style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-button
              v-if="status?.open_url"
              size="small"
              type="primary"
              tag="a"
              :href="status.open_url"
              target="_blank"
              rel="noopener noreferrer"
            >打开 Sub-Store</el-button>
            <el-button v-if="status?.container_found && status?.container_state !== 'running'" size="small" type="success" plain :disabled="readonly || busy" @click="controlApp('start')">启动</el-button>
            <el-button v-if="status?.container_state === 'running'" size="small" type="warning" plain :disabled="readonly || busy" @click="controlApp('stop')">停止</el-button>
            <el-button v-if="status?.container_found" size="small" :disabled="readonly || busy" @click="controlApp('restart')">重启</el-button>
            <el-button size="small" @click="loadAll">
              <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新
            </el-button>
          </div>
        </div>
      </template>

      <div v-if="status && !status.docker_installed" class="nx-notice-bar warn" style="margin-bottom: 10px">
        <span>ⓘ</span>
        <div>
          未检测到 Docker 运行环境，请先前往「Docker 管理」通过 Debian 软件源一键安装。
          <JumpLink label="前往 Docker 管理" style="margin-left: 8px" @click="emit('navigate', 'SYS-04')" />
        </div>
      </div>

      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="镜像">
          <span class="nx-mono">{{ status?.image_ref || 'xream/sub-store:http-meta' }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="镜像摘要">
          <span class="nx-mono">{{ shortDigest(status?.image_digest) }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="局域网入口">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <span class="nx-mono">{{ status?.lan_base_url || 'http://10.10.10.1:3001' }}</span>
            <el-button v-if="status?.open_url" link size="small" type="primary" @click="copyText(status.open_url, 'Sub-Store 完整入口链接')">
              <NxIcon name="copy" :size="12" style="margin-right: 3px" />复制带路径链接
            </el-button>
          </div>
        </el-descriptions-item>
        <el-descriptions-item label="数据目录">
          <span class="nx-mono">{{ status?.data_dir || '/var/lib/nexvia/apps/substore/data' }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="引用说明" :span="2">
          <span class="muted">
            代理服务可在订阅配置中填写本服务的内网订阅地址进行拉取与转换；内网穿透服务（cloudflared）可直接指向本机 127.0.0.1:3001，无需向公网开放端口。访问鉴权依赖随机密钥路径，请妥善保管。
          </span>
        </el-descriptions-item>
      </el-descriptions>
    </el-card>

    <el-tabs v-model="activeTab" type="border-card">
      <!-- 页签 1：运行与日志 -->
      <el-tab-pane label="运行与日志" name="runtime">
        <div class="ss-head-row" style="margin-bottom: 10px">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <el-button size="small" type="primary" :loading="diagBusy" @click="runProbe">连通性检测</el-button>
            <StatusBadge v-if="probeMeta" :tone="probeMeta.ok ? 'ok' : 'err'" :label="probeMeta.ok ? '端口正常' : '检测异常'" />
            <span v-if="probeMeta" class="nx-mono muted">{{ probeMeta.output || probeMeta.error }}（{{ probeMeta.latency_ms }} ms）</span>
          </div>
        </div>

        <el-card shadow="never">
          <template #header>
            <div class="ss-head-row">
              <div style="display: flex; align-items: center; gap: 8px">
                <strong>容器日志</strong>
                <span class="muted">已自动脱敏遮蔽后端密钥路径</span>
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
          <pre class="nx-terminal-box" style="min-height: 220px">{{ logOutput || '暂无容器日志，启动服务后点击刷新查看。' }}</pre>
        </el-card>
      </el-tab-pane>

      <!-- 页签 2：Compose 配置 -->
      <el-tab-pane label="Compose 配置" name="compose">
        <div class="nx-notice-bar" style="margin-bottom: 12px">
          <span>ⓘ</span>
          <div>
            默认使用官方 <span class="nx-mono">xream/sub-store:http-meta</span>（内置前端与 http-meta，http-meta 仅容器内部运行不占宿主机 9876 端口），仅绑定本机回环与路由器内网管理地址，禁止向公网 WAN 暴露。
          </div>
        </div>

        <el-form label-width="115px" size="small">
          <el-form-item label="镜像拉取出站">
            <div>
              <el-select v-model="updaterOutbound" style="width: 150px" :disabled="readonly">
                <el-option label="直连" value="direct_wan" />
                <el-option label="代理" value="strict_proxy" />
              </el-select>
              <div class="nx-field-hint">选择「代理」时，若代理服务不可用将报错中止，不会自动降级为直连。</div>
            </div>
          </el-form-item>
          <el-form-item label="Compose YAML">
            <el-input v-model="composeYAML" type="textarea" :rows="18" :disabled="readonly" class="ss-mono-editor" />
          </el-form-item>
          <el-form-item>
            <el-button size="small" :disabled="readonly || busy" @click="regenerateSecretPath">生成随机密钥路径</el-button>
            <el-button size="small" :loading="busy" @click="validateCompose">配置安全检查</el-button>
            <el-button size="small" type="primary" :disabled="!isSuperAdmin || busy" :loading="busy" @click="applyCompose">应用配置</el-button>
            <el-button size="small" plain :disabled="readonly || busy" @click="loadOfficialTemplate">重置默认模板</el-button>
            <JumpLink label="前往组件管理中心备份或卸载" style="margin-left: 12px" @click="emit('navigate', 'SYS-03')" />
          </el-form-item>
        </el-form>

        <el-alert
          v-if="composeCheck"
          :type="composeCheck.admitted ? 'success' : 'error'"
          :title="composeCheck.admitted ? 'Compose 安全检查通过' : 'Compose 安全检查未通过'"
          :description="composeCheckDescription"
          show-icon
          :closable="false"
        />
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { apiRequest, formatErrorMessage } from './api'
import { copyText } from './composables'
import JumpLink from './JumpLink.vue'
import { notifyError, notifySuccess, notifyWarning } from './notify'
import NxIcon from './NxIcon.vue'
import StatusBadge from './StatusBadge.vue'

const props = defineProps<{ role?: string; readonly?: boolean }>()
const emit = defineEmits<{ (e: 'navigate', id: string): void }>()

const readonly = computed(() => props.readonly || props.role === 'readonly')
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

const composeYAML = ref('')
const updaterOutbound = ref('strict_proxy')
const composeCheck = ref<any>(null)

const composeCheckDescription = computed(() => {
  if (!composeCheck.value) return ''
  if (!composeCheck.value.admitted) {
    return (composeCheck.value.violations || []).join('；') || composeCheck.value.error || '配置存在安全违规'
  }
  const warn = (composeCheck.value.warnings || []).length ? `；提示：${composeCheck.value.warnings.join('；')}` : ''
  return `已生成最终配置校验摘要：${composeCheck.value.resolved_sha256 || 'ok'}${warn}`
})

function containerStateLabel(s?: string): string {
  const v = String(s || '').toLowerCase()
  if (v === 'running') return '运行中'
  if (v === 'exited' || v === 'stopped') return '已停止'
  if (v === 'not-installed' || !v) return '未部署'
  return s || '未知'
}

function shortDigest(d?: string): string {
  if (!d) return '-'
  return d.length > 28 ? `${d.slice(0, 24)}...` : d
}

function randomHexPath(): string {
  const bytes = new Uint8Array(32)
  crypto.getRandomValues(bytes)
  return '/' + Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
}

function regenerateSecretPath() {
  const nextPath = randomHexPath()
  if (/SUB_STORE_FRONTEND_BACKEND_PATH\s*[:=]\s*[^\s]+/.test(composeYAML.value)) {
    composeYAML.value = composeYAML.value.replace(
      /(SUB_STORE_FRONTEND_BACKEND_PATH\s*[:=]\s*)[^\s]+/,
      `$1${nextPath}`,
    )
    composeCheck.value = null
    notifySuccess('已生成新的 64 位随机密钥路径', '请点击「应用配置」使新路径生效')
  } else {
    notifyWarning('未在当前 YAML 中找到 SUB_STORE_FRONTEND_BACKEND_PATH 字段')
  }
}

async function loadAll() {
  loading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/apps/substore/status')
    status.value = res
    if (!composeYAML.value || res?.compose_from_disk) {
      composeYAML.value = res?.compose_yaml || ''
    }
  } catch (e: any) {
    notifyError('加载 Sub-Store 状态失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function runProbe() {
  diagBusy.value = true
  try {
    const ep = (status.value?.endpoints || ['127.0.0.1:3001'])[0]
    probeMeta.value = await apiRequest<any>('/api/v1/apps/substore/diag', {
      method: 'POST',
      body: JSON.stringify({ action: 'probe', endpoint: ep }),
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
    const res = await apiRequest<any>('/api/v1/apps/substore/diag', {
      method: 'POST',
      body: JSON.stringify({ action: 'logs', lines: logLines.value, filter: logFilter.value.trim() }),
    })
    logOutput.value = res.output || res.error || '(暂无日志)'
  } catch (e: any) {
    notifyError('读取容器日志失败', formatErrorMessage(e))
  } finally {
    diagBusy.value = false
  }
}

async function controlApp(action: 'start' | 'stop' | 'restart') {
  busy.value = true
  const labels: Record<string, string> = { start: '启动', stop: '停止', restart: '重启' }
  try {
    await apiRequest('/api/v1/apps/control', { method: 'POST', body: JSON.stringify({ app_id: 'substore', action }) })
    notifySuccess(`Sub-Store 已${labels[action]}`)
    await loadAll()
  } catch (e: any) {
    notifyError(`${labels[action]} Sub-Store 失败`, formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function loadOfficialTemplate() {
  try {
    const res = await apiRequest<any>('/api/v1/apps/compose/templates')
    const list = Array.isArray(res?.templates) ? res.templates : Object.values(res?.templates || {})
    const tpl = list.find((t: any) => t.app_id === 'substore')
    if (tpl) {
      composeYAML.value = tpl.compose_yaml || tpl.template_yaml || ''
      composeCheck.value = null
      notifySuccess('已加载 Sub-Store 官方默认模板（已生成新随机密钥路径）')
    }
  } catch (e: any) {
    notifyError('加载官方模板失败', formatErrorMessage(e))
  }
}

async function validateCompose() {
  if (!composeYAML.value.trim()) {
    notifyWarning('请先填写 Compose YAML')
    return
  }
  busy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/apps/compose/validate', {
      method: 'POST',
      body: JSON.stringify({ app_id: 'substore', compose_yaml: composeYAML.value, env: {} }),
    })
    composeCheck.value = res?.report ? { ...res.report, error: res.error } : res
  } catch (e: any) {
    notifyError('Compose 安全检查失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function applyCompose() {
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/install', {
      method: 'POST',
      body: JSON.stringify({
        generic_compose: {
          app_id: 'substore',
          display_name: 'Sub-Store',
          web_port: 3001,
          runtime_outbound: 'direct_wan',
          updater_outbound: updaterOutbound.value,
        },
        compose_yaml: composeYAML.value,
        compose_env: {},
        outbound_mode: updaterOutbound.value,
      }),
    })
    notifySuccess('Sub-Store Compose 配置已应用')
    await loadAll()
  } catch (e: any) {
    notifyError('应用 Sub-Store 配置失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

onMounted(loadAll)
</script>

<style scoped>
.ss-head-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}
.ss-mono-editor :deep(textarea) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
  line-height: 1.5;
}
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
