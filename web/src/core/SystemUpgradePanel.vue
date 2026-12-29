<template>
  <div class="upg-panel" v-loading="loading">
    <div class="nx-pagehead">
      <div>
        <h1>产品版本升级</h1>
        <div class="nx-pagehead-sub">
          通过受信任官方签名 DEB 在线或离线升级 NexVia 基础系统，无需重制 ISO 或重装系统；独立于 Debian 底层更新与 NexProxy 应用升级。
        </div>
      </div>
      <div class="nx-pagehead-actions">
        <el-button size="small" @click="loadAll">刷新</el-button>
        <el-button size="small" type="primary" :loading="busy" @click="checkUpdate">检查更新</el-button>
      </div>
    </div>

    <div class="nx-notice-bar" style="margin-bottom: 12px">
      <span>ⓘ</span>
      <div>
        核心系统升级强制校验受信任官方 minisign 签名与 SHA256 摘要，不支持使用未签名离线应用风险确认绕过核心签名校验；升级前自动创建配置恢复快照，失败自动回退，需要重启时由管理员选择立即或稍后重启。
      </div>
    </div>

    <el-alert
      v-if="statusInfo?.upgrade_state === 'UNKNOWN'"
      type="error"
      title="检测到上次系统升级异常中断 (UNKNOWN)"
      description="请在核对系统状态后点击“清理中断状态”再执行重试或回退。"
      show-icon
      :closable="false"
      style="margin-bottom: 12px"
    >
      <template #default>
        <el-button v-if="isSuperAdmin" size="small" type="danger" plain style="margin-top: 6px" @click="reconcileInterrupted">清理中断状态</el-button>
      </template>
    </el-alert>

    <!-- 版本概览与在线检查结果 -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <el-descriptions :column="2" border size="small" v-if="statusInfo">
        <el-descriptions-item label="当前 NexVia 版本"><span class="nx-mono">{{ statusInfo.ctl_version }}</span></el-descriptions-item>
        <el-descriptions-item label="升级状态">
          <StatusBadge :tone="stateTone(statusInfo.upgrade_state)" :label="stateLabel(statusInfo.upgrade_state)" />
        </el-descriptions-item>
        <el-descriptions-item label="当前可用空间"><span class="nx-mono">{{ formatCapacityGFromMiB(statusInfo.root_free_mib) }}</span></el-descriptions-item>
        <el-descriptions-item label="安全余量门槛（可配置）"><span class="nx-mono">{{ formatCapacityGFromMiB(settings.safety_margin_mib) }}</span></el-descriptions-item>
      </el-descriptions>

      <div v-if="checkResult" style="margin-top: 14px">
        <el-alert
          :type="checkResult.update_available ? 'success' : 'info'"
          :title="checkResult.update_available ? `发现已签名新版本：${checkResult.latest?.version}` : '当前已是最新稳定版本'"
          :description="checkResult.latest ? `${checkResult.latest.release_notes || ''}｜服务影响：${checkResult.latest.service_impact || '管理服务短暂重启'}` : ''"
          show-icon
          :closable="false"
        />
        <div v-if="checkResult.update_available && checkResult.latest" style="margin-top: 10px; display: flex; gap: 8px; flex-wrap: wrap">
          <el-button type="primary" size="small" :disabled="!isSuperAdmin || busy" @click="applyOnline">确认并执行在线升级</el-button>
          <el-tag v-if="checkResult.latest.requires_reboot" type="warning" size="small">此版本升级后建议重启</el-tag>
          <el-tag v-if="checkResult.latest.irreversible_migration_warning" type="danger" size="small">{{ checkResult.latest.irreversible_migration_warning }}</el-tag>
        </div>
      </div>
    </el-card>

    <el-tabs v-model="activeTab" type="border-card">
      <!-- Tab 1: 更新源与出站配置 -->
      <el-tab-pane label="更新通道与来源" name="settings">
        <el-form label-width="160px" size="small" style="max-width: 720px">
          <el-form-item label="更新通道">
            <el-radio-group v-model="settings.channel" :disabled="!isSuperAdmin">
              <el-radio value="stable">稳定版（推荐）</el-radio>
              <el-radio value="beta">测试版</el-radio>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="版本索引 URL"><el-input v-model="settings.release_index_url" :disabled="!isSuperAdmin" /></el-form-item>
          <el-form-item label="minisign 签名 URL"><el-input v-model="settings.release_sig_url" :disabled="!isSuperAdmin" /></el-form-item>
          <el-form-item label="官方发布公钥">
            <el-input v-model="settings.official_public_key" placeholder="RWQ..." :disabled="!isSuperAdmin" />
          </el-form-item>
          <el-form-item label="下载出站策略">
            <div>
              <el-select v-model="settings.outbound_mode" style="width: 220px" :disabled="!isSuperAdmin">
                <el-option label="直连" value="direct_wan" />
                <el-option label="代理" value="strict_proxy" />
              </el-select>
              <div class="nx-field-hint">选择「代理」时，若代理服务不可用将报错中止，不会自动降级为直连。</div>
            </div>
          </el-form-item>
          <el-form-item v-if="settings.outbound_mode === 'strict_proxy'" label="代理地址">
            <el-input v-model="settings.proxy_url" placeholder="http://127.0.0.1:7890" :disabled="!isSuperAdmin" />
            <div style="font-size: 12px; color: var(--nx-muted); margin-top: 4px">
              若基础版未安装独立代理组件或代理不可达，升级检查将明确失败且不会自动降级直连。
            </div>
          </el-form-item>
          <el-form-item label="升级预留安全余量 (MiB)">
            <el-input-number v-model="settings.safety_margin_mib" :min="128" :max="8192" :disabled="!isSuperAdmin" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" :disabled="!isSuperAdmin || busy" @click="saveSettings">保存升级源配置</el-button>
            <span v-if="settingsDirty.dirty.value" style="margin-left: 10px; font-size: 12px; color: var(--nx-warn)">● 有未保存更改</span>
          </el-form-item>
        </el-form>
      </el-tab-pane>

      <!-- Tab 2: 离线升级包上传 -->
      <el-tab-pane label="离线升级包" name="offline">
        <el-form label-width="160px" size="small" style="max-width: 720px">
          <el-form-item label="选择 nexvia-base.deb">
            <input type="file" accept=".deb" @change="onDebPicked" />
            <div v-if="offlineForm.filename" class="nx-mono" style="font-size: 12px; color: var(--nx-muted); margin-top: 4px">
              已选择：{{ offlineForm.filename }}（{{ offlineForm.sizeBytes }} B）
            </div>
          </el-form-item>
          <el-form-item label="目标版本号"><el-input v-model="offlineForm.version" placeholder="例如 0.21.0-1" :disabled="!isSuperAdmin" /></el-form-item>
          <el-form-item label="SHA256 摘要"><el-input v-model="offlineForm.expected_sha256" placeholder="64 位十六进制摘要" :disabled="!isSuperAdmin" /></el-form-item>
          <el-form-item label="官方 minisign 签名（必填）">
            <el-input v-model="offlineForm.minisig" type="textarea" :rows="4" placeholder="粘贴对应的 .minisig 签名内容（未签名包将被拒绝）" :disabled="!isSuperAdmin" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" :disabled="!isSuperAdmin || busy || !offlineForm.deb_base64" @click="applyOffline">校验签名并执行离线升级</el-button>
          </el-form-item>
        </el-form>
      </el-tab-pane>

      <!-- Tab 3: 升级历史与版本回退 -->
      <el-tab-pane label="任务进度与回退" name="tasks">
        <div style="margin-bottom: 10px; display: flex; gap: 8px">
          <el-button size="small" type="warning" plain :disabled="!isSuperAdmin || busy" @click="rollbackSystem">回退至上一缓存版本</el-button>
        </div>
        <el-table :data="tasks" size="small" border empty-text="暂无系统升级记录">
          <el-table-column prop="task_id" label="任务 ID" width="190" />
          <el-table-column prop="mode" label="方式" width="90" />
          <el-table-column label="版本变更" width="160">
            <template #default="{ row }"><span class="nx-mono">{{ row.from_version }} → {{ row.target_version }}</span></template>
          </el-table-column>
          <el-table-column label="状态" width="105">
            <template #default="{ row }"><StatusBadge :tone="stateTone(row.status)" :label="stateLabel(row.status)" /></template>
          </el-table-column>
          <el-table-column label="时间" width="165">
            <template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.started_at_utc) }}</span></template>
          </el-table-column>
          <el-table-column prop="error" label="结果/失败原因" min-width="200" />
        </el-table>
      </el-tab-pane>
    </el-tabs>

    <!-- 升级后重启确认弹窗（立即重启或稍后重启） -->
    <el-dialog v-model="rebootPromptOpen" title="系统升级完成 — 需要重启" width="min(460px, 95vw)">
      <p style="margin: 0 0 12px">新版本已完成安装与健康校验，部分内核或底层服务变更需要重启后完全生效。请选择立即重启或稍后手动重启。</p>
      <template #footer>
        <el-button @click="rebootPromptOpen = false">稍后重启</el-button>
        <el-button type="warning" :loading="busy" @click="triggerRebootNow">立即重启</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from './api'
import { useFormDirty } from './composables'
import { confirmDanger } from './confirm'
import { notifyError, notifySuccess } from './notify'
import StatusBadge from './StatusBadge.vue'
import { formatLocalDateTime } from './time'
import { formatCapacityGFromMiB } from './units'

const props = defineProps<{ role?: string }>()
const isSuperAdmin = computed(() => props.role === 'superadmin')

const loading = ref(false)
const busy = ref(false)
const activeTab = ref('settings')
const statusInfo = ref<any>(null)
const checkResult = ref<any>(null)
const tasks = ref<any[]>([])
const rebootPromptOpen = ref(false)

const settings = reactive({
  channel: 'stable',
  release_index_url: '',
  release_sig_url: '',
  outbound_mode: 'direct_wan',
  proxy_url: '',
  official_public_key: '',
  safety_margin_mib: 512,
})
const settingsSnapshot = computed(() => ({ ...settings }))
const settingsDirty = useFormDirty('sys-upgrade-settings', settingsSnapshot)

const offlineForm = reactive({
  filename: '',
  sizeBytes: 0,
  version: '',
  expected_sha256: '',
  minisig: '',
  deb_base64: '',
})

function stateLabel(st?: string): string {
  const u = String(st || 'IDLE').toUpperCase()
  if (u === 'IDLE') return '空闲'
  if (u === 'IN_PROGRESS' || u === 'RUNNING') return '升级中'
  if (u === 'SUCCEEDED') return '成功'
  if (u === 'FAILED') return '失败'
  if (u === 'ROLLED_BACK') return '已回退'
  if (u === 'UNKNOWN') return '状态异常'
  return st || '空闲'
}

function stateTone(st?: string): 'ok' | 'warn' | 'err' | 'info' {
  if (st === 'SUCCEEDED') return 'ok'
  if (st === 'ROLLED_BACK' || st === 'IN_PROGRESS') return 'warn'
  if (st === 'UNKNOWN') return 'err'
  return 'info'
}

async function loadAll() {
  loading.value = true
  try {
    const [st, cfg, tRes] = await Promise.all([
      apiRequest<any>('/api/v1/system/upgrade/status'),
      apiRequest<any>('/api/v1/system/upgrade/settings'),
      apiRequest<any>('/api/v1/system/upgrade/tasks'),
    ])
    statusInfo.value = st
    Object.assign(settings, cfg || {})
    settingsDirty.setBaseline()
    tasks.value = (tRes?.tasks || []).slice().reverse()
  } catch (e: any) {
    notifyError('加载升级状态失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function saveSettings() {
  busy.value = true
  try {
    await apiRequest('/api/v1/system/upgrade/settings', { method: 'POST', body: JSON.stringify(settings) })
    settingsDirty.setBaseline()
    notifySuccess('升级源与出站配置已保存')
  } catch (e: any) {
    notifyError('保存失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function checkUpdate() {
  busy.value = true
  try {
    checkResult.value = await apiRequest('/api/v1/system/upgrade/check', { method: 'POST', body: '{}' })
    if (checkResult.value?.update_available) notifySuccess(`发现已签名新版本 ${checkResult.value.latest?.version}`)
    else notifySuccess('当前已是最新版本')
  } catch (e: any) {
    notifyError('检查更新失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function applyOnline() {
  if (!checkResult.value?.latest) return
  const ok = await confirmDanger({
    title: `在线升级至 ${checkResult.value.latest.version}`,
    message: '升级前将自动保存配置快照并校验官方签名；若升级或健康检查失败将自动回退。确认继续？',
    confirmText: '确认在线升级',
  })
  if (!ok) return
  busy.value = true
  try {
    const r = await apiRequest<any>('/api/v1/system/upgrade/online', {
      method: 'POST',
      body: JSON.stringify({ release: checkResult.value.latest }),
    })
    notifySuccess(`在线升级成功：${r.target_version}`)
    if (r.requires_reboot) rebootPromptOpen.value = true
    await loadAll()
  } catch (e: any) {
    notifyError('在线升级失败', formatErrorMessage(e))
    await loadAll()
  } finally {
    busy.value = false
  }
}

function onDebPicked(ev: Event) {
  const input = ev.target as HTMLInputElement
  const f = input.files?.[0]
  if (!f) return
  offlineForm.filename = f.name
  offlineForm.sizeBytes = f.size
  const reader = new FileReader()
  reader.onload = () => {
    const s = String(reader.result || '')
    const i = s.indexOf(',')
    offlineForm.deb_base64 = i >= 0 ? s.slice(i + 1) : s
  }
  reader.readAsDataURL(f)
  if (typeof crypto !== 'undefined' && crypto.subtle) {
    void f.arrayBuffer().then(async (buf) => {
      const digest = await crypto.subtle.digest('SHA-256', buf)
      offlineForm.expected_sha256 = Array.from(new Uint8Array(digest))
        .map((b) => b.toString(16).padStart(2, '0'))
        .join('')
    })
  }
}

async function applyOffline() {
  busy.value = true
  try {
    const r = await apiRequest<any>('/api/v1/system/upgrade/offline', {
      method: 'POST',
      body: JSON.stringify({
        version: offlineForm.version,
        arch: 'amd64',
        deb_base64: offlineForm.deb_base64,
        minisig: offlineForm.minisig,
        expected_sha256: offlineForm.expected_sha256,
      }),
    })
    notifySuccess(`离线升级成功：${r.target_version}`)
    if (r.requires_reboot) rebootPromptOpen.value = true
    await loadAll()
  } catch (e: any) {
    notifyError('离线升级失败', formatErrorMessage(e))
    await loadAll()
  } finally {
    busy.value = false
  }
}

async function rollbackSystem() {
  const ok = await confirmDanger({
    title: '回退 NexVia 基础系统版本',
    message: '确认将 NexVia 基础系统回退至上一个已缓存的可用版本？',
    confirmText: '确认回退',
  })
  if (!ok) return
  busy.value = true
  try {
    const r = await apiRequest<any>('/api/v1/system/upgrade/rollback', { method: 'POST', body: '{}' })
    notifySuccess(`已回退至 ${r.target_version}`)
    await loadAll()
  } catch (e: any) {
    notifyError('系统回退失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function reconcileInterrupted() {
  busy.value = true
  try {
    await apiRequest('/api/v1/system/upgrade/reconcile', { method: 'POST', body: '{}' })
    notifySuccess('已清理异常中断升级状态')
    await loadAll()
  } catch (e: any) {
    notifyError('清理失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function triggerRebootNow() {
  busy.value = true
  try {
    await apiRequest('/api/v1/system/power', { method: 'POST', body: JSON.stringify({ action: 'reboot' }) })
    rebootPromptOpen.value = false
    notifySuccess('已提交重启指令')
  } catch (e: any) {
    notifyError('重启失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

onMounted(loadAll)
</script>
