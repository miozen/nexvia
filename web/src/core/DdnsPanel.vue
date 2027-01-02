<template>
  <ExtensionAppShell
    app-id="ddns"
    display-name="DDNS"
    deploy-type="docker_compose"
    :version="status?.image_ref || 'jeessy/ddns-go:latest'"
    :role="role"
    :readonly="readonly"
    :loading="loading"
    :service-state="status?.container_state || 'not-installed'"
    :service-ready="Boolean(status?.container_found)"
    :enabled="autostartEnabled"
    :uptime="status?.uptime"
    :cpu-percent="status?.cpu_percent"
    :memory-usage="status?.memory_usage"
    :show-deploy-footer="activeTab === 'runtime'"
    not-ready-hint="请先在组件管理中心完成 Docker 安装与 Compose 部署"
    primary-action-label="打开 DDNS 管理页"
    :primary-action-href="status?.open_url || ''"
    @refresh="loadAll"
    @navigate="(id) => emit('navigate', id)"
  >
    <template #badges>
      <StatusBadge
        v-if="status?.container_state === 'running'"
        :tone="status?.http_probe_ok ? 'ok' : 'err'"
        :label="status?.http_probe_ok ? '管理页可达' : '管理页不可达'"
      />
    </template>

    <template #notice>
      <div v-if="status && !status.docker_installed" class="nx-notice-bar warn" style="margin-bottom: 12px">
        <span>ⓘ</span>
        <div>
          未检测到 Docker 运行环境，请先前往「Docker 管理」完成安装。
          <JumpLink label="前往 Docker 管理" style="margin-left: 8px" @click="emit('navigate', 'SYS-04')" />
        </div>
      </div>
    </template>

    <el-tabs v-model="activeTab" class="ext-clean-tabs">
      <!-- 页签 1：运行管理 -->
      <el-tab-pane label="运行管理" name="runtime">
        <div class="info-section-title">服务信息</div>
        <div class="info-kv-list">
          <div class="info-kv-row">
            <span class="info-k">局域网入口</span>
            <span class="info-v nx-mono">{{ status?.lan_base_url || 'http://10.10.10.1:9876' }}</span>
          </div>
          <div class="info-kv-row">
            <span class="info-k">镜像摘要</span>
            <span class="info-v nx-mono">{{ shortDigest(status?.image_digest) }}</span>
          </div>
          <div class="info-kv-row">
            <span class="info-k">数据目录</span>
            <span class="info-v nx-mono">{{ status?.data_dir || '/var/lib/nexvia/apps/ddns' }}</span>
          </div>
          <div class="info-kv-row">
            <span class="info-k">使用说明</span>
            <span class="info-v muted">采用官方 jeessy/ddns-go 容器部署并保留原生 Web 界面（仅限局域网访问）；建议在原生界面选择「通过接口获取」公网 IP，DDNS 不自动开放端口映射或防火墙。</span>
          </div>
        </div>
        <div class="info-actions">
          <el-button size="small" @click="copyText(status?.lan_base_url || 'http://10.10.10.1:9876', 'DDNS 管理地址')">复制管理地址</el-button>
          <el-button
            v-if="status?.open_url"
            size="small"
            type="primary"
            plain
            tag="a"
            :href="status.open_url"
            target="_blank"
            rel="noopener noreferrer"
          >打开 DDNS 管理页</el-button>
        </div>
      </el-tab-pane>

      <!-- 页签 2：运行日志 -->
      <el-tab-pane v-if="role === 'superadmin'" label="运行日志" name="logs">
        <div class="ddns-head-row" style="margin-bottom: 10px">
          <span class="muted">容器日志已自动脱敏遮蔽 API 密钥</span>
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
        <pre class="nx-terminal-box nx-terminal-fill">{{ logOutput || '暂无容器日志，启动服务后点击刷新查看。' }}</pre>
      </el-tab-pane>

      <!-- 页签 3：服务诊断 -->
      <el-tab-pane label="服务诊断" name="diag">
        <div class="ddns-head-row" style="margin-bottom: 12px">
          <el-button size="small" type="primary" :loading="diagBusy" @click="runProbe">执行管理端口连通性检测</el-button>
        </div>
        <div v-if="probeMeta" class="nx-notice-bar" :class="probeMeta.ok ? 'ok' : 'err'">
          <StatusBadge :tone="probeMeta.ok ? 'ok' : 'err'" :label="probeMeta.ok ? '端口正常' : '检测异常'" />
          <div class="nx-mono" style="margin-left: 6px">{{ probeMeta.output || probeMeta.error }}（{{ probeMeta.latency_ms }} ms）</div>
        </div>
        <div v-else class="muted">点击上方按钮检测 ddns-go 本地局域网管理端口可达性。</div>
      </el-tab-pane>
    </el-tabs>
  </ExtensionAppShell>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { apiRequest, formatErrorMessage } from './api'
import { copyText } from './composables'
import ExtensionAppShell from './ExtensionAppShell.vue'
import JumpLink from './JumpLink.vue'
import { notifyError } from './notify'
import StatusBadge from './StatusBadge.vue'

defineProps<{ role?: string; readonly?: boolean }>()
const emit = defineEmits<{ (e: 'navigate', id: string): void }>()

const loading = ref(false)
const diagBusy = ref(false)
const activeTab = ref('runtime')

const status = ref<any>(null)
const autostartEnabled = ref(false)
const probeMeta = ref<any>(null)
const logLines = ref(100)
const logFilter = ref('')
const logOutput = ref('')

function shortDigest(d?: string): string {
  if (!d) return '—'
  return d.length > 28 ? `${d.slice(0, 24)}...` : d
}

async function loadAll() {
  loading.value = true
  try {
    const [stRes, appsRes] = await Promise.all([
      apiRequest<any>('/api/v1/apps/ddns/status'),
      apiRequest<any>('/api/v1/apps').catch(() => null),
    ])
    status.value = stRes
    const appEntry = (appsRes?.apps || []).find((a: any) => a?.manifest?.app_id === 'ddns')
    if (appEntry) autostartEnabled.value = Boolean(appEntry.enabled)
  } catch (e: any) {
    notifyError('加载 DDNS 状态失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function runProbe() {
  diagBusy.value = true
  try {
    probeMeta.value = await apiRequest<any>('/api/v1/apps/ddns/diag', {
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
    const res = await apiRequest<any>('/api/v1/apps/ddns/diag', {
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
  margin-bottom: 14px;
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
.info-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
.ddns-head-row {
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
