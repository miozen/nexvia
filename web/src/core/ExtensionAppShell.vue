<template>
  <div class="ext-shell" v-loading="loading">
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="ext-head-row">
          <div class="ext-title-group">
            <strong>{{ displayName }}</strong>
            <StatusBadge :tone="stateTone" :label="stateLabel" />
            <slot name="badges" />
          </div>
          <div class="ext-actions-group">
            <el-button
              v-if="primaryActionLabel && primaryActionHref"
              size="small"
              type="primary"
              tag="a"
              :href="primaryActionHref"
              target="_blank"
              rel="noopener noreferrer"
            >{{ primaryActionLabel }}</el-button>

            <el-tooltip :content="startDisabledReason" :disabled="!startDisabledReason" placement="top">
              <span>
                <el-button
                  size="small"
                  type="success"
                  plain
                  :disabled="Boolean(startDisabledReason) || busy"
                  @click="controlApp('start')"
                >启动</el-button>
              </span>
            </el-tooltip>

            <el-tooltip :content="stopDisabledReason" :disabled="!stopDisabledReason" placement="top">
              <span>
                <el-button
                  size="small"
                  type="warning"
                  plain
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

            <el-tooltip :content="upgradeDisabledReason" :disabled="!upgradeDisabledReason" placement="top">
              <span>
                <el-button
                  size="small"
                  type="primary"
                  plain
                  :disabled="Boolean(upgradeDisabledReason) || busy"
                  :loading="upgrading"
                  @click="upgradeApp"
                >更新</el-button>
              </span>
            </el-tooltip>

            <el-button size="small" :disabled="busy" @click="emit('refresh')">
              <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新
            </el-button>

            <el-dropdown trigger="click" @command="onMoreCommand">
              <el-button size="small" :disabled="busy">更多 ▾</el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="rollback" :disabled="!isSuperAdmin">版本回退</el-dropdown-item>
                  <el-dropdown-item command="backup" :disabled="readonly">备份与恢复</el-dropdown-item>
                  <el-dropdown-item command="uninstall" divided :disabled="!isSuperAdmin" style="color: var(--el-color-danger)">
                    卸载应用
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </div>
      </template>

      <slot name="notice" />

      <el-descriptions :column="2" border size="small">
        <slot name="meta" />
        <el-descriptions-item label="运行出站">
          <div class="ext-inline-field">
            <el-select
              :model-value="runtimeOutboundValue"
              size="small"
              style="width: 110px"
              :disabled="!isSuperAdmin || busy"
              @change="(v: string) => onOutboundChange(v, updaterOutboundValue)"
            >
              <el-option label="直连" value="direct_wan" />
              <el-option label="代理" value="strict_proxy" />
            </el-select>
            <span class="muted">{{ runtimeOutboundHint || '服务运行期对外访问路径' }}</span>
          </div>
        </el-descriptions-item>
        <el-descriptions-item label="更新出站">
          <div class="ext-inline-field">
            <el-select
              :model-value="updaterOutboundValue"
              size="small"
              style="width: 110px"
              :disabled="!isSuperAdmin || busy"
              @change="(v: string) => onOutboundChange(runtimeOutboundValue, v)"
            >
              <el-option label="直连" value="direct_wan" />
              <el-option label="代理" value="strict_proxy" />
            </el-select>
            <span class="muted">{{ updaterOutboundHint || '拉取与更新路径（代理不可用时中止）' }}</span>
          </div>
        </el-descriptions-item>
        <el-descriptions-item label="开机自启">
          <div class="ext-inline-field">
            <el-switch
              :model-value="Boolean(enabled)"
              size="small"
              :disabled="!serviceReady || readonly || busy"
              @change="onToggleAutostart"
            />
            <span class="muted">{{ enabled ? '随系统启动自动拉起' : '未启用开机自启' }}</span>
          </div>
        </el-descriptions-item>
        <slot name="extra-meta">
          <el-descriptions-item label="应用标识">
            <span class="nx-mono">{{ appId }}</span>
          </el-descriptions-item>
        </slot>
        <slot name="usage" />
      </el-descriptions>
    </el-card>

    <slot />

    <!-- 卸载确认弹窗（默认保留数据） -->
    <el-dialog v-model="uninstallOpen" :title="`卸载 ${displayName}`" width="min(480px, 95vw)">
      <p style="margin: 0 0 12px">
        确认卸载 <strong>{{ displayName }}</strong>（<span class="nx-mono">{{ appId }}</span>）？卸载后将移除扩展服务菜单入口，基础路由保持独立运行。
      </p>
      <el-checkbox v-model="uninstallPurgeData">同时永久清除配置与数据目录（默认保留以便重装或恢复）</el-checkbox>
      <template #footer>
        <el-button @click="uninstallOpen = false">取消</el-button>
        <el-button type="danger" :loading="busy" @click="confirmUninstall">确认卸载</el-button>
      </template>
    </el-dialog>

    <!-- 独立加密备份与恢复抽屉 -->
    <el-drawer v-model="backupOpen" :title="`独立备份与恢复：${displayName}`" size="min(520px, 100vw)">
      <el-form label-position="top" size="small" style="margin-bottom: 14px">
        <el-form-item label="加密口令（至少 8 位，使用 age 加密）">
          <el-input v-model="backupPassphrase" type="password" show-password placeholder="用于加密或解密该应用的独立备份" />
        </el-form-item>
        <el-button type="primary" :disabled="!isSuperAdmin || busy" :loading="busy" @click="createBackup">创建独立备份</el-button>
      </el-form>
      <el-table :data="backups" size="small" border empty-text="尚无独立备份记录">
        <el-table-column prop="file" label="备份文件" min-width="200" show-overflow-tooltip />
        <el-table-column prop="size_bytes" label="大小 (B)" width="90" />
        <el-table-column label="操作" width="80">
          <template #default="{ row }">
            <el-button size="small" type="warning" link :disabled="!isSuperAdmin || busy" @click="restoreBackup(row.file)">恢复</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { apiRequest, formatErrorMessage } from './api'
import { confirmDanger } from './confirm'
import { notifyError, notifySuccess, notifyWarning } from './notify'
import NxIcon from './NxIcon.vue'
import StatusBadge from './StatusBadge.vue'

const props = defineProps<{
  appId: string
  displayName: string
  role?: string
  readonly?: boolean
  loading?: boolean
  serviceState?: string
  serviceReady?: boolean
  enabled?: boolean
  notReadyHint?: string
  primaryActionLabel?: string
  primaryActionHref?: string
  runtimeOutbound?: string
  updaterOutbound?: string
  runtimeOutboundHint?: string
  updaterOutboundHint?: string
}>()

const emit = defineEmits<{
  (e: 'refresh'): void
  (e: 'navigate', id: string): void
  (e: 'update:runtimeOutbound', val: string): void
  (e: 'update:updaterOutbound', val: string): void
  (e: 'uninstalled'): void
}>()

const readonly = computed(() => Boolean(props.readonly || props.role === 'readonly'))
const isSuperAdmin = computed(() => props.role === 'superadmin')
const runtimeOutboundValue = computed(() => props.runtimeOutbound || 'direct_wan')
const updaterOutboundValue = computed(() => props.updaterOutbound || 'strict_proxy')

const busy = ref(false)
const upgrading = ref(false)
const uninstallOpen = ref(false)
const uninstallPurgeData = ref(false)
const backupOpen = ref(false)
const backupPassphrase = ref('')
const backups = ref<any[]>([])

const normalizedState = computed(() => String(props.serviceState || '').toLowerCase())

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
  if (normalizedState.value === 'not-installed' || !normalizedState.value) return '未部署'
  return props.serviceState || '未知'
})

const startDisabledReason = computed(() => {
  if (readonly.value) return '当前为只读权限'
  if (!props.serviceReady) return props.notReadyHint || '服务尚未部署或运行环境未就绪'
  if (normalizedState.value === 'running') return '服务已在运行中'
  return ''
})

const stopDisabledReason = computed(() => {
  if (readonly.value) return '当前为只读权限'
  if (!props.serviceReady) return props.notReadyHint || '服务尚未部署或运行环境未就绪'
  if (normalizedState.value !== 'running') return '服务当前未运行'
  return ''
})

const restartDisabledReason = computed(() => {
  if (readonly.value) return '当前为只读权限'
  if (!props.serviceReady) return props.notReadyHint || '服务尚未部署或运行环境未就绪'
  return ''
})

const upgradeDisabledReason = computed(() => {
  if (!isSuperAdmin.value) return '仅超级管理员可执行版本更新'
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

async function upgradeApp() {
  const outboundName = updaterOutboundValue.value === 'strict_proxy' ? '代理' : '直连'
  const ok = await confirmDanger({
    title: `更新 ${props.displayName}`,
    message: `将按当前更新出站（${outboundName}）检查并拉取新版本，升级前自动留存旧版本信息以便异常回退。确认继续？`,
    confirmText: '确认更新',
  })
  if (!ok) return
  busy.value = true
  upgrading.value = true
  try {
    await apiRequest('/api/v1/apps/upgrade', {
      method: 'POST',
      body: JSON.stringify({ app_id: props.appId, outbound_mode: updaterOutboundValue.value }),
    })
    notifySuccess(`${props.displayName} 更新任务已提交`)
    emit('refresh')
  } catch (e: any) {
    notifyError(`更新 ${props.displayName} 失败`, formatErrorMessage(e))
  } finally {
    upgrading.value = false
    busy.value = false
  }
}

async function onOutboundChange(runtimeMode: string, updaterMode: string) {
  emit('update:runtimeOutbound', runtimeMode)
  emit('update:updaterOutbound', updaterMode)
  busy.value = true
  try {
    await apiRequest('/api/v1/components/configure', {
      method: 'POST',
      body: JSON.stringify({
        id: props.appId,
        config: {
          runtime_outbound: { mode: runtimeMode },
          updater_outbound: { mode: updaterMode },
        },
      }),
    })
    notifySuccess(`已更新 ${props.displayName} 出站策略`)
  } catch (e: any) {
    notifyError('更新出站策略失败', formatErrorMessage(e))
    emit('refresh')
  } finally {
    busy.value = false
  }
}

async function onMoreCommand(cmd: string) {
  if (cmd === 'rollback') {
    const ok = await confirmDanger({
      title: `版本回退：${props.displayName}`,
      message: '确认回退至上一个已记录的可用版本/镜像摘要？',
      confirmText: '确认回退',
    })
    if (!ok) return
    busy.value = true
    try {
      await apiRequest('/api/v1/apps/rollback', {
        method: 'POST',
        body: JSON.stringify({ app_id: props.appId }),
      })
      notifySuccess(`${props.displayName} 已回退至上一版本`)
      emit('refresh')
    } catch (e: any) {
      notifyError('版本回退失败', formatErrorMessage(e))
    } finally {
      busy.value = false
    }
    return
  }
  if (cmd === 'backup') {
    backupOpen.value = true
    await loadBackups()
    return
  }
  if (cmd === 'uninstall') {
    uninstallPurgeData.value = false
    uninstallOpen.value = true
  }
}

async function loadBackups() {
  try {
    const res = await apiRequest<any>('/api/v1/apps/backup/list', {
      method: 'POST',
      body: JSON.stringify({ app_id: props.appId }),
    })
    backups.value = res?.backups || []
  } catch {
    backups.value = []
  }
}

async function createBackup() {
  if (backupPassphrase.value.length < 8) {
    notifyWarning('请填写至少 8 位加密口令')
    return
  }
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/backup', {
      method: 'POST',
      body: JSON.stringify({ app_id: props.appId, passphrase: backupPassphrase.value }),
    })
    notifySuccess('已创建独立加密备份')
    await loadBackups()
  } catch (e: any) {
    notifyError('创建备份失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function restoreBackup(file: string) {
  if (backupPassphrase.value.length < 8) {
    notifyWarning('请填写至少 8 位解密口令')
    return
  }
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/backup/restore', {
      method: 'POST',
      body: JSON.stringify({ app_id: props.appId, file, passphrase: backupPassphrase.value }),
    })
    notifySuccess(`已恢复备份 ${file}`)
    emit('refresh')
  } catch (e: any) {
    notifyError('恢复备份失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function confirmUninstall() {
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/uninstall', {
      method: 'POST',
      body: JSON.stringify({ app_id: props.appId, purge_data: uninstallPurgeData.value }),
    })
    uninstallOpen.value = false
    notifySuccess(`已卸载 ${props.displayName}`)
    emit('uninstalled')
    emit('navigate', 'SYS-03')
  } catch (e: any) {
    notifyError('卸载失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.ext-head-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}
.ext-title-group {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.ext-actions-group {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.ext-inline-field {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.ext-shell :deep(.el-descriptions__label) {
  white-space: nowrap;
  width: 96px;
}
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
