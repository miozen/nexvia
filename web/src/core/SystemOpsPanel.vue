<template>
  <div class="sysops-panel">
    <el-alert v-if="msg" :title="msg" :type="msgType" :closable="true" @close="msg = ''" style="margin-bottom: 12px" />

    <!-- SYS-05 Debian 软件源与更新 -->
    <el-card v-if="activeId === 'SYS-05'" shadow="never">
      <template #header>
        <div class="card-head">
          <span>SYS-05 · Debian Stable 软件源与内核保留（默认手动，不自动重启）</span>
          <el-button size="small" @click="loadAPT">刷新</el-button>
        </div>
      </template>
      <el-descriptions :column="2" border size="small" v-if="aptInfo">
        <el-descriptions-item label="当前运行内核">{{ aptInfo.running_kernel }}</el-descriptions-item>
        <el-descriptions-item label="自动重启策略">{{ aptInfo.auto_reboot ? '开启' : '禁止（需人工确认）' }}</el-descriptions-item>
        <el-descriptions-item label="已安装内核包">{{ (aptInfo.installed_kernels || []).join(', ') || '容器无独立内核包' }}</el-descriptions-item>
        <el-descriptions-item label="APT 源列表">{{ (aptInfo.apt_sources || []).join(' ; ') || '-' }}</el-descriptions-item>
      </el-descriptions>
    </el-card>

    <!-- SYS-06 产品升级 -->
    <el-card v-else-if="activeId === 'SYS-06'" shadow="never">
      <template #header>
        <div class="card-head">
          <span>SYS-06 · 产品独立升级与状态检测（独立于 Omnia / sing-box）</span>
          <el-button size="small" @click="loadUpgrade">刷新</el-button>
        </div>
      </template>
      <el-descriptions :column="2" border size="small" v-if="upgInfo">
        <el-descriptions-item label="控制面版本">{{ upgInfo.ctl_version }}</el-descriptions-item>
        <el-descriptions-item label="集成契约版本">{{ upgInfo.contract_version }}</el-descriptions-item>
        <el-descriptions-item label="升级状态机">{{ upgInfo.upgrade_state }}</el-descriptions-item>
        <el-descriptions-item label="根分区余量 / 安全门槛">{{ upgInfo.root_free_mib }} MiB / {{ upgInfo.min_margin_mib }} MiB</el-descriptions-item>
      </el-descriptions>
    </el-card>

    <!-- SYS-08 备份与恢复 -->
    <el-card v-else-if="activeId === 'SYS-08'" shadow="never">
      <template #header>
        <div class="card-head">
          <span>SYS-08 · age 加密基础备份与恶意归档校验（7 份留存 · D75 排除可选组件）</span>
          <el-button size="small" @click="loadBackups">刷新备份列表</el-button>
        </div>
      </template>
      <el-form v-if="role === 'superadmin'" :inline="true" size="small" style="margin-bottom: 14px" @submit.prevent="createBackup">
        <el-form-item label="备份口令 (>=8位)"><el-input v-model="backupPass" type="password" show-password style="width: 240px" /></el-form-item>
        <el-form-item><el-button type="primary" native-type="submit" :loading="busy">创建 age 加密基础备份</el-button></el-form-item>
      </el-form>
      <el-table :data="backups" size="small" border empty-text="尚未创建备份">
        <el-table-column prop="name" label="备份文件" />
        <el-table-column prop="size_bytes" label="大小 (B)" width="110" />
        <el-table-column prop="mod_utc" label="创建时间 (UTC)" width="190" />
        <el-table-column label="校验" width="120" v-if="role === 'superadmin'">
          <template #default="{ row }">
            <el-button size="small" @click="verifyBackup(row.name)">解密安全校验</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- SYS-10 计划任务 -->
    <el-card v-else-if="activeId === 'SYS-10'" shadow="never">
      <template #header>
        <div class="card-head">
          <span>SYS-10 · 计划任务（任务互斥 · NTP 异常防错补跑）</span>
          <div style="display: flex; gap: 8px">
            <el-button size="small" :disabled="readonly" @click="addTask">新增任务</el-button>
            <el-button size="small" type="primary" :disabled="readonly" :loading="busy" @click="saveSchedules">保存</el-button>
          </div>
        </div>
      </template>
      <el-table :data="schedules" size="small" border>
        <el-table-column label="任务名"><template #default="{ row }"><el-input size="small" v-model="row.name" :disabled="readonly" /></template></el-table-column>
        <el-table-column label="幂等任务" width="110"><template #default="{ row }"><el-switch v-model="row.idempotent" :disabled="readonly" /></template></el-table-column>
        <el-table-column label="允许断网补跑" width="120"><template #default="{ row }"><el-switch v-model="row.allow_catchup" :disabled="readonly || !row.idempotent" /></template></el-table-column>
        <el-table-column width="70" label="操作"><template #default="{ $index }"><el-button size="small" type="danger" plain :disabled="readonly" @click="schedules.splice($index, 1)">删</el-button></template></el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { apiRequest } from './api'

const props = defineProps<{ activeId: string; role: string }>()
const readonly = computed(() => props.role === 'readonly')
const busy = ref(false)
const msg = ref('')
const msgType = ref<'success' | 'error'>('success')

const aptInfo = ref<Record<string, any> | null>(null)
const upgInfo = ref<Record<string, any> | null>(null)
const backups = ref<any[]>([])
const backupPass = ref('')
const schedules = ref<any[]>([])

async function loadAPT() { aptInfo.value = await apiRequest('/api/v1/system/apt/status') }
async function loadUpgrade() { upgInfo.value = await apiRequest('/api/v1/system/upgrade/status') }
async function loadBackups() {
  const res = await apiRequest<{ backups: any[] }>('/api/v1/system/backups')
  backups.value = res.backups || []
}
async function createBackup() {
  busy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/system/backups/create', { method: 'POST', body: JSON.stringify({ passphrase: backupPass.value }) })
    await loadBackups()
    msgType.value = 'success'
    msg.value = `age 加密备份创建成功：${res.name} (sha256=${res.sha256.slice(0, 12)})`
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '备份失败'
  } finally {
    busy.value = false
  }
}
async function verifyBackup(name: string) {
  busy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/system/backups/verify', { method: 'POST', body: JSON.stringify({ name, passphrase: backupPass.value }) })
    msgType.value = 'success'
    msg.value = `备份 ${name} 解密及恶意归档校验通过（文件数=${res.file_count}，范围=${res.manifest?.scope}）`
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '校验失败（请确认口令正确）'
  } finally {
    busy.value = false
  }
}
async function loadSchedules() {
  const res = await apiRequest<{ schedules: any[] }>('/api/v1/system/schedules')
  schedules.value = res.schedules || []
}
function addTask() { schedules.value.push({ name: `task-${schedules.value.length + 1}`, idempotent: true, allow_catchup: false }) }
async function saveSchedules() {
  busy.value = true
  try {
    await apiRequest('/api/v1/system/schedules', { method: 'POST', body: JSON.stringify({ schedules: schedules.value }) })
    msgType.value = 'success'
    msg.value = '计划任务已保存'
  } finally {
    busy.value = false
  }
}

function refresh() {
  if (props.activeId === 'SYS-05') loadAPT()
  if (props.activeId === 'SYS-06') loadUpgrade()
  if (props.activeId === 'SYS-08') loadBackups()
  if (props.activeId === 'SYS-10') loadSchedules()
}
watch(() => props.activeId, refresh)
onMounted(refresh)
</script>

<style scoped>
.card-head { display: flex; justify-content: space-between; align-items: center; }
</style>
