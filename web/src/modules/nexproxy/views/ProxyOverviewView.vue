<template>
  <div class="np-overview" v-loading="loading">
    <el-card shadow="never">
      <div class="np-header">
        <div>
          <div class="np-title-line">
            <strong class="np-name">NexProxy</strong>
            <StatusBadge :tone="stateTone" :label="stateLabel" />
            <StatusBadge
              v-if="status?.fault_state && status.fault_state !== 'none'"
              tone="warn"
              :label="`D56 回退：${status.fault_state}`"
            />
          </div>
          <div class="np-subtitle">
            <span>独立代理服务</span>
            <span>·</span>
            <span class="nx-mono">{{ status?.singbox_version || (status?.singbox_found ? 'sing-box 已就绪' : 'sing-box 待安装') }}</span>
          </div>
        </div>
        <div class="np-top-actions">
          <el-button size="small" :disabled="busy" @click="loadStatus">
            <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新
          </el-button>
        </div>
      </div>

      <!-- 4 格实时运行指标 -->
      <div class="np-metrics-grid">
        <div class="np-metric-box">
          <div class="np-metric-label">运行状态</div>
          <div class="np-metric-val" :class="`tone-${stateTone}`">{{ stateLabel }}</div>
        </div>
        <div class="np-metric-box">
          <div class="np-metric-label">运行时间</div>
          <div class="np-metric-val nx-mono">{{ status?.uptime || '—' }}</div>
        </div>
        <div class="np-metric-box">
          <div class="np-metric-label">CPU 占用</div>
          <div class="np-metric-val nx-mono">{{ status?.cpu_percent || '—' }}</div>
        </div>
        <div class="np-metric-box">
          <div class="np-metric-label">内存占用</div>
          <div class="np-metric-val nx-mono">{{ status?.memory_usage || '—' }}</div>
        </div>
      </div>

      <!-- 服务控制行 -->
      <div class="np-control-row">
        <el-button size="small" :disabled="readonly || busy || Boolean(status?.running)" @click="control('start')">启动</el-button>
        <el-button size="small" :disabled="readonly || busy || !status?.running" @click="control('stop')">停止</el-button>
        <el-button size="small" :disabled="readonly || busy || !status?.running" @click="control('reload')">重启</el-button>
        <el-divider direction="vertical" />
        <el-button v-if="!status?.manual_stopped" size="small" type="warning" plain :disabled="readonly || busy" @click="control('manual_pause')">人工暂停</el-button>
        <el-button v-else size="small" type="success" plain :disabled="readonly || busy" @click="control('resume')">恢复代理</el-button>
      </div>

      <!-- 核心状态摘要 -->
      <div class="np-kv-list">
        <div class="np-kv-row">
          <span class="np-k">双栈 TUN 状态</span>
          <span class="np-v">
            <StatusBadge :tone="status?.tun_ipv4_ready ? 'ok' : 'neutral'" :label="status?.tun_ipv4_ready ? 'IPv4 就绪' : 'IPv4 未接管'" style="margin-right: 6px" />
            <StatusBadge :tone="status?.tun_ipv6_ready ? 'ok' : 'neutral'" :label="status?.tun_ipv6_ready ? 'IPv6 就绪' : 'IPv6 未接管'" />
          </span>
        </div>
        <div class="np-kv-row">
          <span class="np-k">核心通道</span>
          <span class="np-v nx-mono">{{ channelLabel(status?.singbox_channel) }}</span>
        </div>
        <div class="np-kv-row">
          <span class="np-k">资源规模</span>
          <span class="np-v nx-mono">订阅 {{ status?.subscriptions ?? 0 }} · 节点 {{ status?.nodes ?? 0 }} · 策略组 {{ status?.policy_groups ?? 0 }}</span>
        </div>
        <div class="np-kv-row">
          <span class="np-k">故障策略边界</span>
          <span class="np-v muted">整体接入或 TUN 失效时按地址族回退原生直连；节点不可达不自动降级直连；严格代理出站禁止静默降级。</span>
        </div>
      </div>

      <div class="np-quick-links">
        <el-button size="small" plain @click="emit('switch-tab', 'PRO-02')">核心与 TUN 配置</el-button>
        <el-button size="small" plain @click="emit('switch-tab', 'PRO-03')">订阅管理</el-button>
        <el-button size="small" plain @click="emit('switch-tab', 'PRO-06')">Profile 生成</el-button>
        <el-button size="small" plain @click="emit('switch-tab', 'PRO-09')">面板与诊断</el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { notifyError, notifySuccess } from '../../../core/notify'
import NxIcon from '../../../core/NxIcon.vue'
import StatusBadge from '../../../core/StatusBadge.vue'
import type { CoreStatusSnapshot } from '../types'

const props = defineProps<{ role?: string }>()
const emit = defineEmits<{ (e: 'switch-tab', id: string): void }>()

const readonly = computed(() => props.role === 'readonly')
const loading = ref(false)
const busy = ref(false)
const status = ref<CoreStatusSnapshot | null>(null)

const stateTone = computed<'ok' | 'warn' | 'neutral'>(() => {
  if (status.value?.running) return 'ok'
  if (status.value?.manual_stopped) return 'warn'
  return 'neutral'
})

const stateLabel = computed(() => {
  if (status.value?.running) return '运行中'
  if (status.value?.manual_stopped) return '已人工暂停'
  return '已停止'
})

function channelLabel(c?: string): string {
  if (c === 'beta') return '测试版 (beta)'
  if (c === 'offline') return '离线包'
  return '稳定版（推荐）'
}

async function loadStatus() {
  loading.value = true
  try {
    status.value = await apiRequest<CoreStatusSnapshot>('/api/v1/nexproxy/core/status')
  } catch (e: any) {
    notifyError('加载 NexProxy 状态失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function control(action: 'start' | 'stop' | 'reload' | 'manual_pause' | 'resume') {
  busy.value = true
  const labels: Record<string, string> = {
    start: '启动',
    stop: '停止',
    reload: '重启',
    manual_pause: '人工暂停',
    resume: '恢复',
  }
  try {
    await apiRequest('/api/v1/omnia/singbox/control', {
      method: 'POST',
      body: JSON.stringify({ action }),
    })
    notifySuccess(`NexProxy 已${labels[action]}`)
    await loadStatus()
  } catch (e: any) {
    notifyError(`${labels[action]}失败`, formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

onMounted(loadStatus)
</script>

<style scoped>
.np-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}
.np-title-line {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.np-name {
  font-size: 17px;
}
.np-subtitle {
  margin-top: 3px;
  font-size: 12px;
  color: var(--nx-muted);
  display: flex;
  gap: 6px;
}
.np-metrics-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  margin-bottom: 14px;
}
.np-metric-box {
  border: 1px solid var(--nx-border);
  border-radius: 8px;
  padding: 11px 14px;
  background: var(--nx-surface, #fff);
}
.np-metric-label {
  font-size: 12px;
  color: var(--nx-muted);
  margin-bottom: 4px;
}
.np-metric-val {
  font-size: 15px;
  font-weight: 600;
}
.np-metric-val.tone-ok { color: var(--el-color-success); }
.np-metric-val.tone-warn { color: var(--el-color-warning); }
.np-control-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--nx-border);
  margin-bottom: 14px;
}
.np-kv-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 14px;
}
.np-kv-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 16px;
  font-size: 13px;
}
.np-k {
  color: var(--nx-muted);
  white-space: nowrap;
}
.np-v {
  text-align: right;
}
.np-quick-links {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
