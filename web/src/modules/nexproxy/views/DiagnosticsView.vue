<template>
  <div class="np-diag" v-loading="loading">
    <el-tabs v-model="activeTab">
      <!-- Tab 1: 就绪诊断与连通性 -->
      <el-tab-pane label="就绪诊断与连通性" name="readiness">
        <el-card shadow="never" style="margin-bottom: 14px">
          <template #header>
            <div class="np-card-head">
              <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
                <strong>TUN 与控制面就绪检查（D56 分层定位）</strong>
                <StatusBadge
                  :tone="readiness?.ready ? 'ok' : 'warn'"
                  :label="readiness?.ready ? '全部就绪' : (readiness?.fault_layer || '待检测')"
                />
              </div>
              <div style="display: flex; gap: 8px">
                <el-button size="small" :loading="loading" @click="loadOverview">
                  <NxIcon name="refresh" :size="14" /> 刷新检查
                </el-button>
                <el-button size="small" type="primary" :loading="probing" @click="runProbe">
                  执行连通性探测
                </el-button>
              </div>
            </div>
          </template>

          <div class="nx-notice-bar" style="margin-bottom: 12px">
            <span>ⓘ</span>
            <div>{{ readiness?.summary || '点击「刷新检查」获取当前核心、控制面与 TUN 接口就绪状态。' }}</div>
          </div>

          <el-descriptions :column="3" border size="small">
            <el-descriptions-item label="核心进程">
              <StatusBadge :tone="readiness?.runtime_running ? 'ok' : 'neutral'" :label="readiness?.runtime_running ? '运行中' : '未运行'" />
            </el-descriptions-item>
            <el-descriptions-item label="Clash API">
              <StatusBadge :tone="readiness?.clash_api_ready ? 'ok' : 'warn'" :label="readiness?.clash_api_ready ? '在线' : '离线'" />
            </el-descriptions-item>
            <el-descriptions-item label="TUN 接口">
              <StatusBadge
                :tone="readiness?.tun_up ? 'ok' : 'neutral'"
                :label="readiness?.tun_present ? `${readiness.tun_name} (${readiness.tun_up ? 'UP' : 'DOWN'})` : `${readiness?.tun_name || 'tun0'} 未创建`"
              />
            </el-descriptions-item>
            <el-descriptions-item label="路由探测 (1.1.1.1)" :span="3">
              <span class="nx-mono">{{ readiness?.route_1_1_1_1 || '—' }}</span>
            </el-descriptions-item>
          </el-descriptions>
        </el-card>

        <el-card shadow="never">
          <template #header>
            <div class="np-card-head">
              <strong>多目标连通性探测（严格出站隔离）</strong>
              <span class="muted">代理目标强制走本机代理端口（不可用时不降级直连），直连目标走基础 WAN</span>
            </div>
          </template>

          <el-table :data="probeResults" size="small" border empty-text="点击上方「执行连通性探测」发起实时 HTTP 探测">
            <el-table-column prop="name" label="探测目标" min-width="150" />
            <el-table-column label="出站模式" width="110">
              <template #default="{ row }">
                <el-tag size="small" :type="row.mode === 'direct_wan' ? 'info' : 'primary'">
                  {{ row.mode === 'direct_wan' ? '直连' : '代理' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="100">
              <template #default="{ row }">
                <StatusBadge :tone="row.reachable ? 'ok' : 'err'" :label="row.reachable ? `可达 (${row.http_status})` : '不可达'" />
              </template>
            </el-table-column>
            <el-table-column label="延迟" width="100">
              <template #default="{ row }">
                <span class="nx-mono">{{ row.reachable ? `${row.latency_ms} ms` : '—' }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="error" label="详情" min-width="220" show-overflow-tooltip />
          </el-table>
        </el-card>
      </el-tab-pane>

      <!-- Tab 2: 实时连接 -->
      <el-tab-pane label="实时连接" name="connections">
        <el-card shadow="never">
          <template #header>
            <div class="np-card-head">
              <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
                <strong>活跃连接</strong>
                <StatusBadge :tone="connOnline ? 'ok' : 'neutral'" :label="connOnline ? `${connections.length} 条连接` : '控制面离线'" />
                <span v-if="connOnline" class="muted nx-mono">
                  上传 {{ formatBytes(uploadTotal) }} · 下载 {{ formatBytes(downloadTotal) }}
                </span>
              </div>
              <div style="display: flex; gap: 8px">
                <el-button size="small" :loading="connLoading" @click="loadConnections">
                  <NxIcon name="refresh" :size="14" /> 刷新
                </el-button>
                <el-button
                  size="small"
                  type="danger"
                  plain
                  :disabled="readonly || !connOnline || connections.length === 0"
                  @click="closeConn('')"
                >
                  断开全部
                </el-button>
              </div>
            </div>
          </template>

          <div v-if="!connOnline && connError" class="nx-notice-bar warn" style="margin-bottom: 10px">
            <span>ⓘ</span>
            <div>{{ connError }}</div>
          </div>

          <el-table :data="connections" size="small" border empty-text="当前无活跃代理连接">
            <el-table-column label="目标" min-width="210" show-overflow-tooltip>
              <template #default="{ row }">
                <span class="nx-mono">{{ row.metadata?.host || row.metadata?.destinationIP || '—' }}:{{ row.metadata?.destinationPort || '' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="来源" width="150" show-overflow-tooltip>
              <template #default="{ row }">
                <span class="nx-mono">{{ row.metadata?.sourceIP || '—' }}:{{ row.metadata?.sourcePort || '' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="链路" min-width="180" show-overflow-tooltip>
              <template #default="{ row }">
                <span>{{ (row.chains || []).join(' → ') || '—' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="流量 (↑/↓)" width="150">
              <template #default="{ row }">
                <span class="nx-mono">{{ formatBytes(row.upload) }} / {{ formatBytes(row.download) }}</span>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="84" align="center">
              <template #default="{ row }">
                <el-button size="small" link type="danger" :disabled="readonly" @click="closeConn(row.id)">断开</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-tab-pane>

      <!-- Tab 3: 运行日志 -->
      <el-tab-pane label="运行日志" name="logs">
        <el-card shadow="never">
          <template #header>
            <div class="np-card-head">
              <div style="display: flex; align-items: center; gap: 8px">
                <strong>代理运行日志（已自动脱敏）</strong>
                <span class="muted nx-mono">来源：{{ logSource }}</span>
              </div>
              <div style="display: flex; gap: 8px">
                <el-button size="small" :loading="logsLoading" @click="loadLogs">
                  <NxIcon name="refresh" :size="14" /> 刷新日志
                </el-button>
                <el-button size="small" link @click="copyText(logText, '代理运行日志')">复制日志</el-button>
              </div>
            </div>
          </template>
          <pre class="nx-terminal-box nx-terminal-fill">{{ logText || '暂无运行日志（核心未启动或尚未产生日志输出）。' }}</pre>
        </el-card>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { copyText } from '../../../core/composables'
import { notifyError, notifySuccess } from '../../../core/notify'
import NxIcon from '../../../core/NxIcon.vue'
import StatusBadge from '../../../core/StatusBadge.vue'

const props = defineProps<{ role?: string }>()
const readonly = computed(() => props.role === 'readonly')

const activeTab = ref('readiness')
const loading = ref(false)
const probing = ref(false)
const connLoading = ref(false)
const logsLoading = ref(false)

const readiness = ref<any>(null)
const probeResults = ref<any[]>([])
const connOnline = ref(false)
const connError = ref('')
const connections = ref<any[]>([])
const uploadTotal = ref(0)
const downloadTotal = ref(0)
const logLines = ref<string[]>([])
const logSource = ref('none')

const logText = computed(() => logLines.value.join('\n'))

function formatBytes(n?: number): string {
  const b = Number(n || 0)
  if (b >= 1024 * 1024 * 1024) return `${(b / (1024 * 1024 * 1024)).toFixed(2)} GB`
  if (b >= 1024 * 1024) return `${(b / (1024 * 1024)).toFixed(1)} MB`
  if (b >= 1024) return `${(b / 1024).toFixed(1)} KB`
  return `${b} B`
}

async function loadOverview() {
  loading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/diagnostics/overview')
    readiness.value = res?.readiness || null
  } catch (e: any) {
    notifyError('读取就绪诊断失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function runProbe() {
  probing.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/diagnostics/probe', { method: 'POST', body: '{}' })
    probeResults.value = res?.results || []
  } catch (e: any) {
    notifyError('连通性探测失败', formatErrorMessage(e))
  } finally {
    probing.value = false
  }
}

async function loadConnections() {
  connLoading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/diagnostics/connections')
    connOnline.value = !!res?.online
    connError.value = res?.error || ''
    connections.value = res?.connections || []
    uploadTotal.value = res?.upload_total || 0
    downloadTotal.value = res?.download_total || 0
  } catch (e: any) {
    notifyError('读取实时连接失败', formatErrorMessage(e))
  } finally {
    connLoading.value = false
  }
}

async function closeConn(id: string) {
  try {
    await apiRequest('/api/v1/nexproxy/diagnostics/connections/close', {
      method: 'POST',
      body: JSON.stringify({ id }),
    })
    notifySuccess(id ? '已断开该连接' : '已断开全部活跃连接')
    await loadConnections()
  } catch (e: any) {
    notifyError('断开连接失败', formatErrorMessage(e))
  }
}

async function loadLogs() {
  logsLoading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/diagnostics/logs')
    logLines.value = res?.lines || []
    logSource.value = res?.source || 'none'
  } catch (e: any) {
    notifyError('读取运行日志失败', formatErrorMessage(e))
  } finally {
    logsLoading.value = false
  }
}

watch(activeTab, (tab) => {
  if (tab === 'connections') loadConnections()
  if (tab === 'logs') loadLogs()
})

onMounted(loadOverview)
</script>

<style scoped>
.np-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
