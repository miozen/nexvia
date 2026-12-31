<template>
  <div class="ext-shell" v-loading="loading">
    <el-card shadow="never" class="ext-runtime-card">
      <!-- 顶部标题与快捷入口 -->
      <div class="ext-header">
        <div class="ext-title-block">
          <div class="ext-title-line">
            <strong class="ext-name">{{ displayName }}</strong>
            <StatusBadge :tone="stateTone" :label="stateLabel" />
            <slot name="badges" />
          </div>
          <div class="ext-subtitle">
            <span>{{ deployTypeLabel }}</span>
            <span class="dot">·</span>
            <span class="nx-mono">{{ versionText }}</span>
          </div>
        </div>
        <div class="ext-top-actions">
          <el-button
            v-if="primaryActionLabel && primaryActionHref"
            size="small"
            type="primary"
            tag="a"
            :href="primaryActionHref"
            target="_blank"
            rel="noopener noreferrer"
          >{{ primaryActionLabel }}</el-button>
          <el-button size="small" :disabled="busy" @click="emit('refresh')">
            <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新
          </el-button>
        </div>
      </div>

      <slot name="notice" />

      <!-- 4 格运行指标卡片 -->
      <div class="ext-metrics-grid">
        <div class="ext-metric-box">
          <div class="ext-metric-label">运行状态</div>
          <div class="ext-metric-val" :class="`tone-${stateTone}`">{{ stateLabel }}</div>
        </div>
        <div class="ext-metric-box">
          <div class="ext-metric-label">运行时间</div>
          <div class="ext-metric-val nx-mono">{{ uptime || '—' }}</div>
        </div>
        <div class="ext-metric-box">
          <div class="ext-metric-label">CPU 占用</div>
          <div class="ext-metric-val nx-mono">{{ cpuPercent || '—' }}</div>
        </div>
        <div class="ext-metric-box">
          <div class="ext-metric-label">内存占用</div>
          <div class="ext-metric-val nx-mono">{{ memoryUsage || '—' }}</div>
        </div>
      </div>

      <!-- 高频运行控制行 -->
      <div class="ext-control-row">
        <el-tooltip :content="startDisabledReason" :disabled="!startDisabledReason" placement="top">
          <span>
            <el-button
              size="small"
              :disabled="Boolean(startDisabledReason) || busy"
              @click="controlApp('start')"
            >启动</el-button>
          </span>
        </el-tooltip>

        <el-tooltip :content="stopDisabledReason" :disabled="!stopDisabledReason" placement="top">
          <span>
            <el-button
              size="small"
              :disabled="Boolean(stopDisabledReason) || busy"
              @click="controlApp('stop')"
            >停止</el-button>
          </span>
        </el-tooltip>

        <el-tooltip :content="restartDisabledReason" :disabled="!restartDisabledReason" placement="top">
          <span>
            <el-button
              size="small"
              :disabled="Boolean(restartDisabledReason) || busy"
              @click="controlApp('restart')"
            >重启</el-button>
          </span>
        </el-tooltip>
      </div>

      <!-- 开机自启行 -->
      <div class="ext-autostart-row">
        <span class="ext-autostart-label">开机自启</span>
        <el-switch
          :model-value="Boolean(enabled)"
          size="small"
          :disabled="!serviceReady || readonly || busy"
          @change="onToggleAutostart"
        />
      </div>

      <!-- 中间日常使用与运维页签 -->
      <div class="ext-body-area">
        <slot />
      </div>

      <!-- 底部统一部署配置入口（仅在运行管理页展示，跳往组件管理中心对应应用抽屉） -->
      <div
        v-if="showDeployFooter !== false"
        class="ext-deploy-footer"
        role="button"
        tabindex="0"
        @click="goToDeployConfig"
        @keyup.enter="goToDeployConfig"
      >
        <div class="ext-deploy-left">
          <NxIcon name="edit" :size="16" />
          <div>
            <div class="ext-deploy-title">部署配置</div>
            <div class="ext-deploy-sub">前往组件管理中心管理安装、更新来源、出站策略与版本维护</div>
          </div>
        </div>
        <span class="ext-deploy-arrow">›</span>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { apiRequest, formatErrorMessage } from './api'
import { notifyError, notifySuccess } from './notify'
import NxIcon from './NxIcon.vue'
import StatusBadge from './StatusBadge.vue'

const props = defineProps<{
  appId: string
  displayName: string
  deployType?: 'docker_compose' | 'native' | string
  version?: string
  role?: string
  readonly?: boolean
  loading?: boolean
  serviceState?: string
  serviceReady?: boolean
  enabled?: boolean
  uptime?: string
  cpuPercent?: string
  memoryUsage?: string
  notReadyHint?: string
  primaryActionLabel?: string
  primaryActionHref?: string
  showDeployFooter?: boolean
}>()

const emit = defineEmits<{
  (e: 'refresh'): void
  (e: 'navigate', id: string): void
}>()

const readonly = computed(() => Boolean(props.readonly || props.role === 'readonly'))
const busy = ref(false)

const normalizedState = computed(() => String(props.serviceState || '').toLowerCase())

const deployTypeLabel = computed(() => {
  if (props.deployType === 'docker_compose') return 'Docker Compose'
  if (props.deployType === 'native') return '原生服务'
  return props.deployType || '扩展服务'
})

const versionText = computed(() => {
  const v = String(props.version || '').trim()
  return v ? v : '版本待获取'
})

const stateTone = computed<'ok' | 'warn' | 'err' | 'neutral'>(() => {
  if (normalizedState.value === 'running') return 'ok'
  if (normalizedState.value === 'failed') return 'err'
  if (normalizedState.value === 'stopped' || normalizedState.value === 'exited') return 'warn'
  return 'neutral'
})

const stateLabel = computed(() => {
  if (normalizedState.value === 'running') return '运行中'
  if (normalizedState.value === 'failed') return '运行异常'
  if (normalizedState.value === 'stopped' || normalizedState.value === 'exited') return '已停止'
  if (normalizedState.value === 'not-installed' || !normalizedState.value) return '待检测'
  return props.serviceState || '待检测'
})

const startDisabledReason = computed(() => {
  if (readonly.value) return '当前为只读权限'
  if (!props.serviceReady) return props.notReadyHint || '服务尚未部署，请前往组件管理中心完成部署'
  if (normalizedState.value === 'running') return '服务已在运行中'
  return ''
})

const stopDisabledReason = computed(() => {
  if (readonly.value) return '当前为只读权限'
  if (!props.serviceReady) return props.notReadyHint || '服务尚未部署'
  if (normalizedState.value !== 'running') return '服务当前未运行'
  return ''
})

const restartDisabledReason = computed(() => {
  if (readonly.value) return '当前为只读权限'
  if (!props.serviceReady) return props.notReadyHint || '服务尚未部署'
  return ''
})

async function controlApp(action: 'start' | 'stop' | 'restart' | 'enable' | 'disable') {
  busy.value = true
  const labels: Record<string, string> = {
    start: '启动',
    stop: '停止',
    restart: '重启',
    enable: '开启开机自启',
    disable: '关闭开机自启',
  }
  try {
    await apiRequest('/api/v1/apps/control', {
      method: 'POST',
      body: JSON.stringify({ app_id: props.appId, action }),
    })
    notifySuccess(`${props.displayName} 已${labels[action]}`)
    emit('refresh')
  } catch (e: any) {
    notifyError(`${labels[action]}失败`, formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function onToggleAutostart(val: string | number | boolean) {
  await controlApp(Boolean(val) ? 'enable' : 'disable')
}

function goToDeployConfig() {
  try {
    window.sessionStorage.setItem('nexvia_open_deploy_app', props.appId)
  } catch {
    // ignore storage errors
  }
  emit('navigate', 'SYS-03')
}
</script>

<style scoped>
.ext-runtime-card :deep(.el-card__body) {
  padding: 18px 20px 14px;
}
.ext-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 14px;
}
.ext-title-line {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.ext-name {
  font-size: 17px;
  color: var(--nx-text);
}
.ext-subtitle {
  margin-top: 3px;
  font-size: 12px;
  color: var(--nx-muted);
  display: flex;
  align-items: center;
  gap: 6px;
}
.ext-subtitle .dot {
  opacity: 0.6;
}
.ext-top-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.ext-metrics-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  margin-bottom: 14px;
}
.ext-metric-box {
  border: 1px solid var(--nx-border);
  border-radius: 8px;
  padding: 11px 14px;
  background: var(--nx-surface, #fff);
}
.ext-metric-label {
  font-size: 12px;
  color: var(--nx-muted);
  margin-bottom: 4px;
}
.ext-metric-val {
  font-size: 15px;
  font-weight: 600;
  color: var(--nx-text);
}
.ext-metric-val.tone-ok {
  color: var(--el-color-success);
}
.ext-metric-val.tone-warn {
  color: var(--el-color-warning);
}
.ext-metric-val.tone-err {
  color: var(--el-color-danger);
}
.ext-control-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}
.ext-autostart-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 0 12px;
  border-top: 1px solid var(--nx-border);
  border-bottom: 1px solid var(--nx-border);
  margin-bottom: 14px;
}
.ext-autostart-label {
  font-size: 13px;
  font-weight: 500;
  color: var(--nx-text);
}
.ext-body-area {
  margin-bottom: 14px;
}
.ext-deploy-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 10px 4px;
  border-top: 1px solid var(--nx-border);
  cursor: pointer;
  border-radius: 6px;
  transition: background-color 0.15s ease;
}
.ext-deploy-footer:hover {
  background: #f8fafc;
}
.ext-deploy-left {
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--nx-text);
}
.ext-deploy-title {
  font-size: 13px;
  font-weight: 600;
}
.ext-deploy-sub {
  font-size: 12px;
  color: var(--nx-muted);
  margin-top: 2px;
}
.ext-deploy-arrow {
  font-size: 20px;
  color: var(--nx-muted);
  line-height: 1;
}
</style>
