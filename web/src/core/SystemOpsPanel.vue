<template>
  <div class="sysops-panel">
    <div v-if="loadErr" class="nx-error-box">
      <span>{{ loadErr }}</span>
      <el-button size="small" type="danger" plain @click="refresh">重试</el-button>
    </div>

    <!-- SYS-05 Debian 软件源与更新 -->
    <template v-if="activeId === 'SYS-05'">
      <div class="nx-pagehead">
        <div>
          <h1>Debian 软件源及更新</h1>
          <div class="nx-pagehead-sub">查看 Debian Stable 软件源与已安装内核，默认手动受控更新且不自动重启。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="loadAPT">
            <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新
          </el-button>
          <el-button v-if="role === 'superadmin'" size="small" type="primary" :loading="busy" @click="runAPTUpgrade">
            执行安全更新
          </el-button>
        </div>
      </div>

      <ResourceSourceCard
        title="Debian Stable 官方软件源"
        description="基于 APT 签名校验执行安全更新，默认禁止自动重启，更新失败保持原运行内核不受影响。"
        :status-tone="aptInfo ? 'ok' : 'neutral'"
        :status-label="aptInfo ? '已就绪' : '待探测'"
        :current-version="aptInfo?.running_kernel || '-'"
        outbound-label="跟随系统更新出站"
        style="margin-bottom: 14px"
      />

      <el-card shadow="never">
        <el-descriptions :column="2" border size="small" v-if="aptInfo">
          <el-descriptions-item label="当前运行内核"><span class="nx-mono">{{ aptInfo.running_kernel }}</span></el-descriptions-item>
          <el-descriptions-item label="自动重启策略">
            <StatusBadge :tone="aptInfo.auto_reboot ? 'warn' : 'ok'" :label="aptInfo.auto_reboot ? '开启' : '禁止（需人工确认）'" />
          </el-descriptions-item>
          <el-descriptions-item label="已安装内核包">{{ (aptInfo.installed_kernels || []).join(', ') || '当前环境无独立内核包' }}</el-descriptions-item>
          <el-descriptions-item label="APT 源列表">{{ (aptInfo.apt_sources || []).join(' ; ') || '-' }}</el-descriptions-item>
        </el-descriptions>
      </el-card>
    </template>

    <!-- SYS-06 产品版本升级（UPG-03） -->
    <template v-else-if="activeId === 'SYS-06'">
      <SystemUpgradePanel :role="role" />
    </template>

    <!-- SYS-08 备份与恢复 -->
    <template v-else-if="activeId === 'SYS-08'">
      <div class="nx-pagehead">
        <div>
          <h1>备份与恢复</h1>
          <div class="nx-pagehead-sub">使用 age 认证加密创建与校验基础配置备份（最多保留 7 份，独立于可选组件数据），支持异机网卡重绑安全恢复。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="loadBackups">刷新</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-form v-if="role === 'superadmin'" :inline="true" size="small" style="margin-bottom: 14px" @submit.prevent="createBackup">
          <el-form-item label="age 备份加密口令（至少 8 位）"><el-input v-model="backupPass" type="password" show-password style="width: 240px" /></el-form-item>
          <el-form-item><el-button type="primary" native-type="submit" :loading="busy">创建加密备份</el-button></el-form-item>
          <el-form-item><input ref="backupUploadInput" type="file" accept=".age" hidden @change="uploadBackup" /><el-button :disabled="busy || backupPass.length < 8" @click="backupUploadInput?.click()">上传并校验备份</el-button></el-form-item>
        </el-form>
        <el-table :data="backups" size="small" border empty-text="尚未创建任何备份">
          <el-table-column label="备份文件"><template #default="{ row }"><span class="nx-mono">{{ row.name }}</span></template></el-table-column>
          <el-table-column label="大小" width="120">
            <template #default="{ row }"><span class="nx-mono">{{ formatBackupSize(row.size_bytes) }}</span></template>
          </el-table-column>
          <el-table-column label="创建时间" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.mod_utc) }}</span></template></el-table-column>
          <el-table-column label="操作" width="245" fixed="right" v-if="role === 'superadmin'">
            <template #default="{ row }">
              <el-button size="small" link type="primary" @click="downloadBackup(row.name)">下载</el-button>
              <el-button size="small" link type="primary" @click="verifyBackup(row.name)">解密校验</el-button>
              <el-button size="small" link type="danger" @click="restoreBackup(row.name)">恢复</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- SYS-10 计划任务 -->
    <template v-else-if="activeId === 'SYS-10'">
      <div class="nx-pagehead">
        <div>
          <h1>计划任务</h1>
          <div class="nx-pagehead-sub">管理定时维护任务（按设备配置时区执行，时区切换不重复触发，支持任务互斥与时钟异常保护）。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="schedDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" :disabled="readonly" @click="openTaskDrawer">
            <NxIcon name="plus" :size="14" style="margin-right: 4px" />新增
          </el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="busy" @click="saveSchedules">保存</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-table :data="schedules" size="small" border empty-text="暂无计划任务">
          <el-table-column prop="name" label="任务名称" />
          <el-table-column label="幂等任务" width="110"><template #default="{ row }"><el-switch v-model="row.idempotent" :disabled="readonly" @change="schedDirty.markDirty()" /></template></el-table-column>
          <el-table-column label="允许断网补跑" width="130"><template #default="{ row }"><el-switch v-model="row.allow_catchup" :disabled="readonly || !row.idempotent" @change="schedDirty.markDirty()" /></template></el-table-column>
          <el-table-column label="操作" width="90" fixed="right">
            <template #default="{ $index, row }"><el-button size="small" link type="danger" :disabled="readonly" @click="deleteSchedule($index, row.name)">删除</el-button></template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- 新增计划任务抽屉 -->
    <el-drawer v-model="taskDrawerOpen" title="新增计划任务" size="min(460px, 100vw)">
      <el-form label-position="top" size="small">
        <el-form-item label="任务名称" required><el-input v-model="taskDraft.name" placeholder="例如 daily-backup" /></el-form-item>
        <el-form-item label="幂等任务（允许安全重试）"><el-switch v-model="taskDraft.idempotent" /></el-form-item>
        <el-form-item label="允许断网/时钟同步后补跑"><el-switch v-model="taskDraft.allow_catchup" :disabled="!taskDraft.idempotent" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="taskDrawerOpen = false">取消</el-button>
        <el-button type="primary" @click="saveTaskDraft">保存</el-button>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest, createSubmitLock, formatErrorMessage } from './api'
import { useFormDirty } from './composables'
import { confirmDanger } from './confirm'
import { notifyError, notifySuccess, notifyWarning } from './notify'
import NxIcon from './NxIcon.vue'
import ResourceSourceCard from './ResourceSourceCard.vue'
import StatusBadge from './StatusBadge.vue'
import SystemUpgradePanel from './SystemUpgradePanel.vue'
import { formatLocalDateTime } from './time'
import { formatCapacityGFromMiB } from './units'

const props = defineProps<{ activeId: string; role: string }>()
const readonly = computed(() => props.role === 'readonly')
const busy = ref(false)
const loadErr = ref('')
const submitLock = createSubmitLock()
const schedules = ref<any[]>([])
const schedDirty = useFormDirty('sys-ops-schedules', schedules)
const aptInfo = ref<Record<string, any> | null>(null)
const upgInfo = ref<Record<string, any> | null>(null)
const backups = ref<any[]>([])
const backupPass = ref('')
const backupUploadInput = ref<HTMLInputElement | null>(null)
const taskDrawerOpen = ref(false)
const taskDraft = reactive({ name: '', idempotent: true, allow_catchup: false })

function formatBackupSize(bytes?: number): string {
  const n = Number(bytes || 0)
  if (n >= 1024 * 1024) return `${(n / (1024 * 1024)).toFixed(2)} MB`
  if (n >= 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${n} B`
}

async function loadAPT() {
  loadErr.value = ''
  try {
    aptInfo.value = await apiRequest('/api/v1/system/apt/status')
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  }
}

async function runAPTUpgrade() {
  const ok = await confirmDanger({
    title: '执行受控 Debian 安全更新',
    message: '确认执行 Debian Stable 安全更新吗？更新过程不会自动重启设备，需人工评估后再决定是否重启。',
    confirmText: '确认执行更新',
  })
  if (!ok) return
  await submitLock.run('apt-upgrade', async () => {
    busy.value = true
    try {
      const res = await apiRequest<any>('/api/v1/system/apt/upgrade', { method: 'POST', body: '{}' })
      notifySuccess('Debian 安全更新完成', res.detail || res.status || '成功')
      await loadAPT()
    } catch (e: any) {
      notifyError('执行 Debian 更新失败', formatErrorMessage(e))
    } finally {
      busy.value = false
    }
  })
}

async function loadUpgrade() {
  loadErr.value = ''
  try {
    upgInfo.value = await apiRequest('/api/v1/system/upgrade/status')
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  }
}

async function loadBackups() {
  loadErr.value = ''
  try {
    const res = await apiRequest<{ backups: any[] }>('/api/v1/system/backups')
    backups.value = res.backups || []
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  }
}

async function createBackup() {
  if (backupPass.value.length < 8) {
    notifyWarning('请填写至少 8 位的 age 备份加密口令')
    return
  }
  await submitLock.run('backup-create', async () => {
    busy.value = true
    try {
      const res = await apiRequest<any>('/api/v1/system/backups/create', { method: 'POST', body: JSON.stringify({ passphrase: backupPass.value }) })
      await loadBackups()
      notifySuccess('加密备份创建成功', `${res.name}（SHA256: ${String(res.sha256 || '').slice(0, 12)}）`)
    } catch (e: any) {
      notifyError('创建加密备份失败', formatErrorMessage(e))
    } finally {
      busy.value = false
    }
  })
}

function downloadBackup(name: string) {
  const link = document.createElement('a')
  link.href = `/api/v1/system/backups/download?name=${encodeURIComponent(name)}`
  link.download = name
  link.click()
}

async function uploadBackup(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  if (file.size > 65 * 1024 * 1024 || !file.name.endsWith('.age')) {
    notifyError('上传失败', '请选择不超过 65 MiB 的 age 加密备份')
    return
  }
  await submitLock.run('backup-upload', async () => {
    busy.value = true
    try {
      const dataURL = await new Promise<string>((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = () => resolve(String(reader.result))
        reader.onerror = () => reject(reader.error)
        reader.readAsDataURL(file)
      })
      await apiRequest('/api/v1/system/backups/upload', { method: 'POST', body: JSON.stringify({ archive: dataURL.split(',')[1], passphrase: backupPass.value }) })
      await loadBackups()
      notifySuccess('备份已上传并通过解密校验')
    } catch (e: any) {
      notifyError('上传备份失败', formatErrorMessage(e))
    } finally {
      busy.value = false
    }
  })
}

async function verifyBackup(name: string) {
  await submitLock.run(`backup-verify-${name}`, async () => {
    busy.value = true
    try {
      const res = await apiRequest<any>('/api/v1/system/backups/verify', { method: 'POST', body: JSON.stringify({ name, passphrase: backupPass.value }) })
      notifySuccess(`备份 ${name} 解密及安全校验通过`, `包含 ${res.file_count} 个受保护文件`)
    } catch (e: any) {
      notifyError('校验备份失败', `${formatErrorMessage(e)}（请核对加密口令）`)
    } finally {
      busy.value = false
    }
  })
}

async function restoreBackup(name: string) {
  const ok = await confirmDanger({
    title: `恢复备份「${name}」`,
    message: `确认使用当前输入的 age 口令将系统基础配置恢复为备份「${name}」吗？恢复前将校验配置和备份完整性。涉及管理网络或安全边界的恢复，请从可信本地维护入口执行。`,
    confirmText: '确认恢复备份',
  })
  if (!ok) return
  await submitLock.run(`backup-restore-${name}`, async () => {
    busy.value = true
    try {
      const res = await apiRequest<any>('/api/v1/system/backups/restore', { method: 'POST', body: JSON.stringify({ name, passphrase: backupPass.value }) })
      notifySuccess(`备份 ${name} 已成功恢复`, res.detail || '基础配置已恢复')
    } catch (e: any) {
      notifyError('恢复备份失败', formatErrorMessage(e))
    } finally {
      busy.value = false
    }
  })
}

async function loadSchedules() {
  loadErr.value = ''
  try {
    const res = await apiRequest<{ schedules: any[] }>('/api/v1/system/schedules')
    schedules.value = res.schedules || []
    schedDirty.setBaseline(schedules.value)
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  }
}

function openTaskDrawer() {
  taskDraft.name = `task-${schedules.value.length + 1}`
  taskDraft.idempotent = true
  taskDraft.allow_catchup = false
  taskDrawerOpen.value = true
}

function saveTaskDraft() {
  if (!taskDraft.name.trim()) {
    notifyWarning('请填写计划任务名称')
    return
  }
  schedules.value.push({ ...taskDraft, name: taskDraft.name.trim() })
  schedDirty.markDirty()
  taskDrawerOpen.value = false
}

async function deleteSchedule(idx: number, name: string) {
  const ok = await confirmDanger({
    title: '删除计划任务',
    message: `确认删除计划任务「${name}」吗？删除后需点击右上角「保存」生效。`,
    confirmText: '确认删除',
  })
  if (!ok) return
  schedules.value.splice(idx, 1)
  schedDirty.markDirty()
}

async function saveSchedules() {
  await submitLock.run('sched-save', async () => {
    busy.value = true
    try {
      await apiRequest('/api/v1/system/schedules', { method: 'POST', body: JSON.stringify({ schedules: schedules.value }) })
      schedDirty.setBaseline(schedules.value)
      notifySuccess('计划任务已保存')
    } catch (e: any) {
      notifyError('保存计划任务失败', formatErrorMessage(e))
    } finally {
      busy.value = false
    }
  })
}

function refresh() {
  if (props.activeId === 'SYS-05') void loadAPT()
  if (props.activeId === 'SYS-06') void loadUpgrade()
  if (props.activeId === 'SYS-08') void loadBackups()
  if (props.activeId === 'SYS-10') void loadSchedules()
}
watch(() => props.activeId, refresh)
onMounted(refresh)
</script>
