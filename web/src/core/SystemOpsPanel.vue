<template>
  <div class="sysops-panel">
    <el-alert v-if="msg" :title="msg" :type="msgType" :closable="true" @close="msg = ''" style="margin-bottom: 12px" />

    <!-- SYS-05 Debian 软件源与更新 -->
    <template v-if="activeId === 'SYS-05'">
      <div class="nx-pagehead">
        <div>
          <h1>Debian 软件源及更新</h1>
          <div class="nx-pagehead-sub">查看 Debian Stable 软件源与已安装内核，默认手动更新且不自动重启。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="loadAPT">刷新状态</el-button>
          <el-popconfirm v-if="role === 'superadmin'" title="确认执行受控 Debian 安全更新？不会自动重启。" @confirm="runAPTUpgrade">
            <template #reference>
              <el-button size="small" type="primary" :loading="busy">执行安全更新</el-button>
            </template>
          </el-popconfirm>
        </div>
      </div>

      <el-card shadow="never">
        <el-descriptions :column="2" border size="small" v-if="aptInfo">
          <el-descriptions-item label="当前运行内核"><span class="nx-mono">{{ aptInfo.running_kernel }}</span></el-descriptions-item>
          <el-descriptions-item label="自动重启策略">{{ aptInfo.auto_reboot ? '开启' : '禁止（需人工确认）' }}</el-descriptions-item>
          <el-descriptions-item label="已安装内核包">{{ (aptInfo.installed_kernels || []).join(', ') || '当前环境无独立内核包' }}</el-descriptions-item>
          <el-descriptions-item label="APT 源列表">{{ (aptInfo.apt_sources || []).join(' ; ') || '-' }}</el-descriptions-item>
        </el-descriptions>
      </el-card>
    </template>

    <!-- SYS-06 产品版本升级 -->
    <template v-else-if="activeId === 'SYS-06'">
      <div class="nx-pagehead">
        <div>
          <h1>产品版本升级</h1>
          <div class="nx-pagehead-sub">查看 Nexvia 基础系统版本与升级余量状态，独立于代理服务与核心升级。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="loadUpgrade">刷新状态</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-descriptions :column="2" border size="small" v-if="upgInfo">
          <el-descriptions-item label="当前系统版本"><span class="nx-mono">{{ upgInfo.ctl_version }}</span></el-descriptions-item>
          <el-descriptions-item label="升级状态"><span class="nx-badge info">{{ upgInfo.upgrade_state }}</span></el-descriptions-item>
          <el-descriptions-item label="根分区可用空间"><span class="nx-mono">{{ upgInfo.root_free_mib }} MiB</span></el-descriptions-item>
          <el-descriptions-item label="安全余量门槛"><span class="nx-mono">{{ upgInfo.min_margin_mib }} MiB</span></el-descriptions-item>
        </el-descriptions>
      </el-card>
    </template>

    <!-- SYS-08 备份与恢复 -->
    <template v-else-if="activeId === 'SYS-08'">
      <div class="nx-pagehead">
        <div>
          <h1>备份与恢复</h1>
          <div class="nx-pagehead-sub">创建与校验加密基础配置备份（最多保留 7 份，独立于可选组件数据），支持安全恢复。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="loadBackups">刷新备份列表</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-form v-if="role === 'superadmin'" :inline="true" size="small" style="margin-bottom: 14px" @submit.prevent="createBackup">
          <el-form-item label="备份加密口令（至少 8 位）"><el-input v-model="backupPass" type="password" show-password style="width: 240px" /></el-form-item>
          <el-form-item><el-button type="primary" native-type="submit" :loading="busy">创建加密基础备份</el-button></el-form-item>
        </el-form>
        <el-table :data="backups" size="small" border empty-text="尚未创建任何备份">
          <el-table-column label="备份文件"><template #default="{ row }"><span class="nx-mono">{{ row.name }}</span></template></el-table-column>
          <el-table-column prop="size_bytes" label="大小 (B)" width="110" />
          <el-table-column label="创建时间" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.mod_utc) }}</span></template></el-table-column>
          <el-table-column label="操作" width="210" v-if="role === 'superadmin'">
            <template #default="{ row }">
              <el-button size="small" link type="primary" @click="verifyBackup(row.name)">解密校验</el-button>
              <el-popconfirm :title="`确认使用上方口令恢复备份 ${row.name}？`" @confirm="restoreBackup(row.name)">
                <template #reference>
                  <el-button size="small" link type="warning">恢复此备份</el-button>
                </template>
              </el-popconfirm>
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
          <div class="nx-pagehead-sub">管理定时维护任务，支持任务互斥与系统时钟异常保护。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" :disabled="readonly" @click="openTaskDrawer">＋ 新增任务</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="busy" @click="saveSchedules">保存计划任务</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-table :data="schedules" size="small" border empty-text="暂无计划任务">
          <el-table-column prop="name" label="任务名称" />
          <el-table-column label="幂等任务" width="110"><template #default="{ row }"><el-switch v-model="row.idempotent" :disabled="readonly" /></template></el-table-column>
          <el-table-column label="允许断网补跑" width="130"><template #default="{ row }"><el-switch v-model="row.allow_catchup" :disabled="readonly || !row.idempotent" /></template></el-table-column>
          <el-table-column label="操作" width="80">
            <template #default="{ $index }"><el-button size="small" link type="danger" :disabled="readonly" @click="schedules.splice($index, 1)">删除</el-button></template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- 新增计划任务抽屉 -->
    <el-drawer v-model="taskDrawerOpen" title="新增计划任务" size="380px">
      <el-form label-position="top" size="small">
        <el-form-item label="任务名称"><el-input v-model="taskDraft.name" placeholder="例如 daily-backup" /></el-form-item>
        <el-form-item label="幂等任务（允许安全重试）"><el-switch v-model="taskDraft.idempotent" /></el-form-item>
        <el-form-item label="允许断网/时钟同步后补跑"><el-switch v-model="taskDraft.allow_catchup" :disabled="!taskDraft.idempotent" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="taskDrawerOpen = false">取消</el-button>
        <el-button type="primary" @click="saveTaskDraft">确认加入列表</el-button>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest } from './api'
import { formatLocalDateTime } from './time'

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
const taskDrawerOpen = ref(false)
const taskDraft = reactive({ name: '', idempotent: true, allow_catchup: false })

async function loadAPT() { aptInfo.value = await apiRequest('/api/v1/system/apt/status') }
async function runAPTUpgrade() {
  busy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/system/apt/upgrade', { method: 'POST', body: '{}' })
    msgType.value = 'success'
    msg.value = `Debian 更新执行完成：${res.detail || res.status || 'OK'}`
    await loadAPT()
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '更新失败'
  } finally {
    busy.value = false
  }
}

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
    msg.value = `加密备份创建成功：${res.name} (sha256=${String(res.sha256 || '').slice(0, 12)})`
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
    msg.value = `备份 ${name} 解密及安全校验通过（文件数=${res.file_count}）`
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '校验失败（请确认口令正确）'
  } finally {
    busy.value = false
  }
}
async function restoreBackup(name: string) {
  busy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/system/backups/restore', { method: 'POST', body: JSON.stringify({ name, passphrase: backupPass.value }) })
    msgType.value = 'success'
    msg.value = `备份 ${name} 已成功恢复：${res.detail || '完成'}`
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '恢复失败（请确认口令正确）'
  } finally {
    busy.value = false
  }
}
async function loadSchedules() {
  const res = await apiRequest<{ schedules: any[] }>('/api/v1/system/schedules')
  schedules.value = res.schedules || []
}
function openTaskDrawer() {
  taskDraft.name = `task-${schedules.value.length + 1}`
  taskDraft.idempotent = true
  taskDraft.allow_catchup = false
  taskDrawerOpen.value = true
}
function saveTaskDraft() {
  if (!taskDraft.name.trim()) return
  schedules.value.push({ ...taskDraft })
  taskDrawerOpen.value = false
}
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
