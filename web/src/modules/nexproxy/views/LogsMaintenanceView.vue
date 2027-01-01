<template>
  <div class="np-logs" v-loading="loading">
    <!-- 顶部紧凑运行健康摘要条 -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <div class="np-health-bar">
        <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
          <strong>运行健康</strong>
          <StatusBadge :tone="readiness?.runtime_running ? 'ok' : 'neutral'" :label="readiness?.runtime_running ? '内核运行中' : '内核未运行'" />
          <StatusBadge :tone="readiness?.tun_up ? 'ok' : 'neutral'" :label="readiness?.tun_up ? `TUN ${readiness.tun_name} 就绪` : `TUN ${readiness?.tun_name || 'tun0'} 未就绪`" />
          <StatusBadge :tone="readiness?.clash_api_ready ? 'ok' : 'warn'" :label="readiness?.clash_api_ready ? '控制接口在线' : '控制接口离线'" />
        </div>
        <div style="display: flex; gap: 8px; flex-wrap: wrap">
          <el-button size="small" :loading="loadingHealth" @click="loadHealth">健康检查</el-button>
          <el-button size="small" type="primary" plain @click="openActiveConfig">查看生效配置</el-button>
        </div>
      </div>
      <div v-if="readiness?.summary" class="muted" style="margin-top: 6px">{{ readiness.summary }}</div>
    </el-card>

    <!-- 双路脱敏运行日志框（sing-box 内核日志 / NexProxy 服务日志） -->
    <el-card shadow="never">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
            <el-radio-group v-model="logChannel" size="small">
              <el-radio-button value="singbox">sing-box 内核日志</el-radio-button>
              <el-radio-button value="service">NexProxy 服务日志</el-radio-button>
            </el-radio-group>
            <span class="muted nx-mono">来源：{{ currentSource }}</span>
          </div>
          <div style="display: flex; gap: 8px">
            <el-button size="small" :loading="loadingLogs" @click="loadLogs">刷新日志</el-button>
            <el-button size="small" link @click="copyText(currentText, logChannel === 'singbox' ? 'sing-box 内核日志' : 'NexProxy 服务日志')">复制日志</el-button>
          </div>
        </div>
      </template>

      <pre class="nx-terminal-box nx-terminal-fill">{{ currentText || emptyHint }}</pre>
    </el-card>

    <!-- 当前生效配置只读查看弹窗 -->
    <el-dialog v-model="configDialogOpen" title="当前生效配置" width="78%" top="5vh">
      <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px">
        <span class="muted nx-mono">{{ activeConfigPath || '尚未生成运行配置' }}</span>
        <el-button size="small" link :disabled="!activeConfigText" @click="copyText(activeConfigText, '生效运行配置')">复制全部</el-button>
      </div>
      <pre class="nx-terminal-box" style="max-height: 62vh; overflow: auto">{{ activeConfigText || '尚未生成运行配置，请在「运行概览」执行「一键生成并应用」。' }}</pre>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { copyText } from '../../../core/composables'
import { notifyError } from '../../../core/notify'
import StatusBadge from '../../../core/StatusBadge.vue'

defineProps<{ role?: string }>()

const loading = ref(false)
const loadingHealth = ref(false)
const loadingLogs = ref(false)
const readiness = ref<any>(null)

const logChannel = ref<'singbox' | 'service'>('singbox')
const singboxLines = ref<string[]>([])
const singboxSource = ref('none')
const serviceLines = ref<string[]>([])
const serviceSource = ref('none')

const configDialogOpen = ref(false)
const activeConfigText = ref('')
const activeConfigPath = ref('')

const currentText = computed(() =>
  (logChannel.value === 'singbox' ? singboxLines.value : serviceLines.value).join('\n')
)
const currentSource = computed(() => {
  const src = logChannel.value === 'singbox' ? singboxSource.value : serviceSource.value
  return !src || src === 'none' ? '暂无' : src
})
const emptyHint = computed(() =>
  logChannel.value === 'singbox'
    ? '暂无 sing-box 内核日志（内核未启动或尚未产生输出）。'
    : '暂无 NexProxy 服务日志。'
)

async function loadHealth() {
  loadingHealth.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/diagnostics/overview')
    readiness.value = res?.readiness || null
  } catch (e: any) {
    notifyError('执行健康检查失败', formatErrorMessage(e))
  } finally {
    loadingHealth.value = false
  }
}

async function loadLogs() {
  loadingLogs.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/diagnostics/logs')
    singboxLines.value = res?.singbox_lines || res?.lines || []
    singboxSource.value = res?.singbox_source || res?.source || 'none'
    serviceLines.value = res?.service_lines || []
    serviceSource.value = res?.service_source || 'none'
  } catch (e: any) {
    notifyError('读取运行日志失败', formatErrorMessage(e))
  } finally {
    loadingLogs.value = false
  }
}

async function openActiveConfig() {
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/ops/active-config')
    activeConfigText.value = res?.content || ''
    activeConfigPath.value = res?.status?.active_path || ''
    configDialogOpen.value = true
  } catch (e: any) {
    notifyError('读取生效配置失败', formatErrorMessage(e))
  }
}

onMounted(async () => {
  loading.value = true
  await Promise.all([loadHealth(), loadLogs()])
  loading.value = false
})
</script>

<style scoped>
.np-health-bar,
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
