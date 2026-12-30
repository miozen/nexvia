<template>
  <ExtensionAppShell
    app-id="ddns"
    display-name="DDNS"
    :role="role"
    :readonly="readonly"
    :loading="loading"
    :service-state="status?.service_state || 'not-installed'"
    :service-ready="Boolean(status?.service_installed)"
    :enabled="Boolean(status?.enabled)"
    not-ready-hint="请先安装 ddns-go 软件包"
    primary-action-label="打开 DDNS 管理页"
    :primary-action-href="status?.open_url || ''"
    v-model:runtime-outbound="runtimeOutbound"
    v-model:updater-outbound="updaterOutbound"
    runtime-outbound-hint="公网地址检测与 DNS API 请求路径（默认直连，防止误报代理出口 IP）"
    updater-outbound-hint="拉取与升级安装包的出站路径（代理不可用时中止）"
    @refresh="loadAll"
    @navigate="(id) => emit('navigate', id)"
  >
    <template #badges>
      <StatusBadge
        v-if="status?.service_state === 'running'"
        :tone="status?.http_probe_ok ? 'ok' : 'err'"
        :label="status?.http_probe_ok ? '管理页可达' : '管理页不可达'"
      />
    </template>

    <template #meta>
      <el-descriptions-item label="当前版本">
        <span class="nx-mono">{{ status?.version || '未安装' }}</span>
      </el-descriptions-item>
      <el-descriptions-item label="同步间隔">
        <span class="nx-mono">{{ status?.sync_interval_sec || 300 }} 秒</span>
      </el-descriptions-item>
      <el-descriptions-item label="局域网入口">
        <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
          <span class="nx-mono">{{ status?.lan_base_url || 'http://10.10.10.1:9876' }}</span>
          <el-button link size="small" @click="copyText(status?.lan_base_url || 'http://10.10.10.1:9876', 'DDNS 管理地址')">
            <NxIcon name="copy" :size="12" />
          </el-button>
        </div>
      </el-descriptions-item>
      <el-descriptions-item label="配置目录">
        <span class="nx-mono">{{ status?.config_dir || '/etc/nexvia/apps/ddns' }}</span>
      </el-descriptions-item>
    </template>

    <template #usage>
      <el-descriptions-item label="引用说明" :span="2">
        <span class="muted">
          完整保留 ddns-go 原生 Web 界面（仅监听局域网管理地址，不向公网暴露）；DNS 服务商凭证、多域名任务与 Webhook 均在原生界面配置。DDNS 仅负责域名解析更新，不自动创建端口映射或防火墙放行。
        </span>
      </el-descriptions-item>
    </template>

    <el-tabs v-model="activeTab" type="border-card">
      <!-- 页签 1：运行与日志 -->
      <el-tab-pane label="运行与日志" name="runtime">
        <el-card shadow="never" style="margin-bottom: 14px">
          <template #header>
            <div class="ddns-head-row">
              <strong>宿主机接口地址参考（供 ddns-go 网卡取 IP 对照）</strong>
              <el-button size="small" type="primary" :loading="diagBusy" @click="runProbe">连通性检测</el-button>
            </div>
          </template>

          <div v-if="probeMeta" class="nx-notice-bar" :class="probeMeta.ok ? 'ok' : 'err'" style="margin-bottom: 10px">
            <StatusBadge :tone="probeMeta.ok ? 'ok' : 'err'" :label="probeMeta.ok ? '端口正常' : '检测异常'" />
            <div style="margin-left: 6px">{{ probeMeta.output || probeMeta.error }}（{{ probeMeta.latency_ms }} ms）</div>
          </div>

          <el-table :data="status?.wan_interfaces || []" size="small" border empty-text="暂未读取到活跃网络接口">
            <el-table-column prop="name" label="接口名" width="130">
              <template #default="{ row }"><span class="nx-mono">{{ row.name }}</span></template>
            </el-table-column>
            <el-table-column label="IPv4 地址" min-width="160">
              <template #default="{ row }">
                <span class="nx-mono">{{ (row.ipv4 || []).join(', ') || '-' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="IPv6 地址" min-width="200" show-overflow-tooltip>
              <template #default="{ row }">
                <span class="nx-mono">{{ (row.ipv6 || []).join(', ') || '-' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="地址属性" min-width="220">
              <template #default="{ row }">
                <StatusBadge v-if="row.is_cgnat" tone="warn" label="CGNAT" style="margin-right: 6px" />
                <StatusBadge v-else-if="row.is_private_v4" tone="neutral" label="私网 IPv4" style="margin-right: 6px" />
                <StatusBadge v-else tone="ok" label="公网可用" style="margin-right: 6px" />
                <span class="muted">{{ row.note }}</span>
              </template>
            </el-table-column>
          </el-table>
        </el-card>

        <el-card shadow="never">
          <template #header>
            <div class="ddns-head-row">
              <div style="display: flex; align-items: center; gap: 8px">
                <strong>运行日志</strong>
                <span class="muted">已自动脱敏遮蔽 API 密钥</span>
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

      <!-- 页签 2：服务配置与更新源 -->
      <el-tab-pane label="服务配置与更新源" name="config">
        <el-card shadow="never" style="margin-bottom: 14px">
          <template #header><strong>本地监听与同步参数</strong></template>
          <el-form label-width="125px" size="small" style="max-width: 560px">
            <el-form-item label="局域网监听端口">
              <el-input-number v-model="cfgForm.listen_port" :min="1024" :max="65535" :disabled="!isSuperAdmin" />
              <div class="nx-field-hint">仅绑定路由器局域网管理地址，禁止暴露至 WAN。</div>
            </el-form-item>
            <el-form-item label="检查同步间隔">
              <el-input-number v-model="cfgForm.sync_interval_sec" :min="30" :max="86400" :step="30" :disabled="!isSuperAdmin" />
              <span class="muted" style="margin-left: 8px">秒（对应 ddns-go -f 参数）</span>
            </el-form-item>
            <el-form-item>
              <el-button size="small" type="primary" :disabled="!isSuperAdmin || busy" :loading="busy" @click="saveConfig">保存服务参数</el-button>
            </el-form-item>
          </el-form>
        </el-card>

        <AppUpdateSourcePanel
          app-id="ddns"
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
import { copyText } from './composables'
import ExtensionAppShell from './ExtensionAppShell.vue'
import { notifyError, notifySuccess } from './notify'
import NxIcon from './NxIcon.vue'
import StatusBadge from './StatusBadge.vue'

const props = defineProps<{ role?: string; readonly?: boolean }>()
const emit = defineEmits<{ (e: 'navigate', id: string): void }>()

const isSuperAdmin = computed(() => props.role === 'superadmin')

const loading = ref(false)
const busy = ref(false)
const diagBusy = ref(false)
const activeTab = ref('runtime')

const status = ref<any>(null)
const runtimeOutbound = ref('direct_wan')
const updaterOutbound = ref('strict_proxy')
const probeMeta = ref<any>(null)
const logLines = ref(100)
const logFilter = ref('')
const logOutput = ref('')

const cfgForm = reactive({
  listen_port: 9876,
  sync_interval_sec: 300,
})

async function loadAll() {
  loading.value = true
  try {
    const [stRes, appsRes] = await Promise.all([
      apiRequest<any>('/api/v1/apps/ddns/status'),
      apiRequest<any>('/api/v1/apps').catch(() => null),
    ])
    status.value = stRes
    cfgForm.listen_port = Number(stRes?.listen_port || 9876)
    cfgForm.sync_interval_sec = Number(stRes?.sync_interval_sec || 300)
    const appEntry = (appsRes?.apps || []).find((a: any) => a?.manifest?.app_id === 'ddns')
    if (appEntry?.manifest?.runtime?.outbound_defaults) {
      runtimeOutbound.value = appEntry.manifest.runtime.outbound_defaults.runtime || 'direct_wan'
      updaterOutbound.value = appEntry.manifest.runtime.outbound_defaults.updater || 'strict_proxy'
    }
  } catch (e: any) {
    notifyError('加载 DDNS 状态失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function saveConfig() {
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/ddns/config', {
      method: 'POST',
      body: JSON.stringify({
        listen_port: cfgForm.listen_port,
        sync_interval_sec: cfgForm.sync_interval_sec,
      }),
    })
    notifySuccess('已保存 DDNS 服务参数')
    await loadAll()
  } catch (e: any) {
    notifyError('保存服务参数失败', formatErrorMessage(e))
  } finally {
    busy.value = false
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
    notifyError('读取运行日志失败', formatErrorMessage(e))
  } finally {
    diagBusy.value = false
  }
}

onMounted(loadAll)
</script>

<style scoped>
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
