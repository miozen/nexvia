<template>
  <div class="sys-panel">
    <el-alert v-if="msg" :title="msg" :type="msgType" :closable="true" @close="msg = ''" style="margin-bottom: 12px" />

    <!-- SYS-01 基础设置 -->
    <el-card v-if="activeId === 'SYS-01' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>SYS-01 · 基础设置（主机名 / 时区 / chrony NTP）</span>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="saveSystemSettings">保存并应用</el-button>
        </div>
      </template>
      <el-form label-width="160px" size="small" :disabled="readonly">
        <el-form-item label="主机名"><el-input v-model="sysForm.hostname" placeholder="nexvia" /></el-form-item>
        <el-form-item label="时区"><el-input v-model="sysForm.timezone" placeholder="Asia/Shanghai" /></el-form-item>
        <el-form-item label="NTP 服务器（逗号分隔）"><el-input v-model="ntpText" placeholder="ntp.aliyun.com, time.cloudflare.com" /></el-form-item>
      </el-form>
    </el-card>

    <!-- SYS-02 硬件环境 -->
    <el-card v-else-if="activeId === 'SYS-02'" shadow="never">
      <template #header>
        <div class="card-head">
          <span>SYS-02 · 硬件与系统环境（只读真实采集）</span>
          <el-button size="small" @click="loadHardware">刷新硬件信息</el-button>
        </div>
      </template>
      <el-descriptions :column="2" border size="small" v-if="hw" style="margin-bottom: 14px">
        <el-descriptions-item label="架构 / 引导模式">{{ hw.arch }} / {{ hw.boot_mode }}</el-descriptions-item>
        <el-descriptions-item label="CPU 型号">{{ hw.cpu_model }} ({{ hw.cpu_cores }} 核)</el-descriptions-item>
        <el-descriptions-item label="内存总量">{{ hw.mem_total_mib }} MiB</el-descriptions-item>
        <el-descriptions-item label="根分区（可用 / 总计）">{{ hw.root_free_mib }} MiB / {{ hw.root_total_mib }} MiB</el-descriptions-item>
        <el-descriptions-item label="操作系统">{{ hw.os_pretty_name }}</el-descriptions-item>
        <el-descriptions-item label="内核版本">{{ hw.kernel_release }}</el-descriptions-item>
      </el-descriptions>
      <el-table :data="hw?.nics || []" size="small" border>
        <el-table-column prop="name" label="网口" width="130" />
        <el-table-column prop="mac" label="MAC" width="170" />
        <el-table-column prop="driver" label="内核驱动" width="150" />
        <el-table-column label="状态">
          <template #default="{ row }"><el-tag size="small" :type="row.up ? 'success' : 'info'">{{ row.up ? 'UP' : 'DOWN' }}</el-tag></template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- SYS-09 权限与访问管理 -->
    <el-card v-else-if="activeId === 'SYS-09'" shadow="never">
      <template #header>
        <div class="card-head">
          <span>SYS-09 · 权限与访问管理（Argon2id · 3 固定角色 RBAC · 会话治理 · TOTP）</span>
          <el-button size="small" @click="loadUsers">刷新用户与会话</el-button>
        </div>
      </template>
      <el-form v-if="isSuperAdmin" :inline="true" size="small" style="margin-bottom: 14px" @submit.prevent="createUser">
        <el-form-item label="账号"><el-input v-model="newUser.username" /></el-form-item>
        <el-form-item label="密码(>=10位)"><el-input v-model="newUser.password" type="password" show-password /></el-form-item>
        <el-form-item label="角色">
          <el-select v-model="newUser.role" style="width: 130px">
            <el-option label="superadmin" value="superadmin" />
            <el-option label="operator" value="operator" />
            <el-option label="readonly" value="readonly" />
          </el-select>
        </el-form-item>
        <el-form-item><el-button type="primary" native-type="submit" :loading="saving">新增用户</el-button></el-form-item>
      </el-form>
      <el-table :data="users" size="small" border style="margin-bottom: 16px">
        <el-table-column prop="username" label="用户名" />
        <el-table-column prop="role" label="固定角色" width="120" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag size="small" :type="row.disabled ? 'danger' : 'success'">{{ row.disabled ? '已禁用' : '启用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="TOTP" width="90">
          <template #default="{ row }">
            <el-tag size="small" :type="row.totp_enabled ? 'success' : 'info'">{{ row.totp_enabled ? '已启用' : '未启用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" v-if="isSuperAdmin">
          <template #default="{ row }">
            <el-button size="small" plain @click="toggleUserDisabled(row.username, !row.disabled)">{{ row.disabled ? '启用' : '禁用' }}</el-button>
            <el-button size="small" type="danger" plain @click="deleteUser(row.username)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-divider content-position="left">密码修改（修改后立即吊销该账号全部会话）</el-divider>
      <el-form :inline="true" size="small" style="margin-bottom: 16px" @submit.prevent="changePassword">
        <el-form-item label="目标账号（留空为本人）" v-if="isSuperAdmin"><el-input v-model="pwForm.username" placeholder="本人" /></el-form-item>
        <el-form-item label="当前密码"><el-input v-model="pwForm.current_password" type="password" show-password /></el-form-item>
        <el-form-item label="新密码(>=10位)"><el-input v-model="pwForm.new_password" type="password" show-password /></el-form-item>
        <el-form-item><el-button type="warning" native-type="submit" :loading="saving">修改密码</el-button></el-form-item>
      </el-form>

      <el-divider content-position="left">离线 TOTP 两步验证与恢复码</el-divider>
      <div style="display: flex; gap: 10px; align-items: center; margin-bottom: 12px; flex-wrap: wrap">
        <el-button size="small" type="primary" plain :loading="saving" @click="setupTOTP">生成/重置我的 TOTP 密钥</el-button>
        <el-input v-model="totpVerifyCode" size="small" style="width: 180px" placeholder="6位验证码或离线恢复码" />
        <el-button size="small" :loading="saving" @click="verifyTOTP">验证 TOTP</el-button>
      </div>
      <el-alert v-if="totpEnroll" type="info" :closable="true" @close="totpEnroll = null" style="margin-bottom: 14px" :title="`TOTP 密钥: ${totpEnroll.secret} · 一次性离线恢复码: ${(totpEnroll.recovery_codes || []).join(' / ')}`" />

      <el-divider content-position="left">当前活跃会话（空闲 30 分钟自动失效）</el-divider>
      <el-table :data="sessions" size="small" border style="margin-bottom: 16px">
        <el-table-column prop="username" label="账号" width="140" />
        <el-table-column prop="role" label="角色" width="120" />
        <el-table-column prop="last_seen_at" label="最近活跃" />
        <el-table-column prop="expires_at" label="绝对过期时间" />
      </el-table>

      <template v-if="isSuperAdmin">
        <el-divider content-position="left">Debian 独立维护账号与 SSH 按需访问（D82 · 默认关闭 · 仅公钥认证）</el-divider>
        <el-form label-width="170px" size="small">
          <el-form-item label="启用 Debian 维护 SSH">
            <el-switch v-model="maintForm.enabled" />
            <span style="margin-left: 10px; color: #64748b">独立于 Web 管理员账号，禁用时自动停服并锁定账号</span>
          </el-form-item>
          <el-form-item label="维护账号名称">
            <el-input v-model="maintForm.username" style="max-width: 240px" placeholder="nexvia-maint" />
          </el-form-item>
          <el-form-item label="授予必要 sudo 权限">
            <el-switch v-model="maintForm.sudo_enabled" />
          </el-form-item>
          <el-form-item label="授权 SSH 公钥（每行一条）">
            <el-input v-model="maintKeysText" type="textarea" :rows="3" placeholder="ssh-ed25519 AAAAC3... ops@workstation" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" :loading="saving" @click="saveMaintSSH">保存维护访问策略</el-button>
            <el-button type="danger" plain :loading="saving" @click="revokeMaintSSH">立即撤销维护账号与 SSH</el-button>
          </el-form-item>
        </el-form>
      </template>
    </el-card>

    <!-- SYS-11 维护与故障恢复 -->
    <el-card v-else-if="activeId === 'SYS-11'" shadow="never">
      <template #header>
        <div class="card-head">
          <span>SYS-11 · 维护与故障恢复（四态边界 · 真实 last_good 恢复 · 人工应急模式）</span>
          <el-button size="small" @click="loadRuntime">刷新恢复点</el-button>
        </div>
      </template>
      <el-descriptions :column="2" border size="small" v-if="boundaries" style="margin-bottom: 16px">
        <el-descriptions-item label="已应用版本 (applied)">{{ boundaries.has_applied ? 'v' + boundaries.applied_version : '无' }}</el-descriptions-item>
        <el-descriptions-item label="最近有效恢复点 (last_good)">{{ boundaries.has_last_good ? 'v' + boundaries.last_good_version : '无' }}</el-descriptions-item>
        <el-descriptions-item label="last_good SHA256">{{ boundaries.last_good_sha256 || '-' }}</el-descriptions-item>
        <el-descriptions-item label="120s 试生效状态">{{ boundaries.trial_pending ? '待确认' : '正常' }}</el-descriptions-item>
      </el-descriptions>
      <div style="display: flex; gap: 10px" v-if="isSuperAdmin">
        <el-button type="warning" size="small" :loading="saving" @click="triggerRollback">立即恢复最近有效配置 (last_good)</el-button>
        <el-button type="danger" plain size="small" :loading="saving" @click="setEmergency(true)">进入人工应急模式</el-button>
        <el-button type="success" plain size="small" :loading="saving" @click="setEmergency(false)">退出人工应急模式</el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest } from './api'
import type { BaseConfig } from './types'

const props = defineProps<{ activeId: string; role: string }>()
const readonly = computed(() => props.role === 'readonly')
const isSuperAdmin = computed(() => props.role === 'superadmin')

const cfg = ref<BaseConfig | null>(null)
const hw = ref<Record<string, any> | null>(null)
const users = ref<any[]>([])
const sessions = ref<any[]>([])
const boundaries = ref<Record<string, any> | null>(null)
const saving = ref(false)
const msg = ref('')
const msgType = ref<'success' | 'error' | 'info'>('info')

const sysForm = reactive({ hostname: '', timezone: 'Asia/Shanghai' })
const ntpText = ref('ntp.aliyun.com, time.cloudflare.com')
const newUser = reactive({ username: '', password: '', role: 'operator' })
const pwForm = reactive({ username: '', current_password: '', new_password: '' })
const totpEnroll = ref<{ secret: string; recovery_codes: string[] } | null>(null)
const totpVerifyCode = ref('')
const maintForm = reactive({ enabled: false, username: 'nexvia-maint', sudo_enabled: false, listen_lan_only: true })
const maintKeysText = ref('')

async function loadConfig() {
  const resp = await apiRequest<{ configured: boolean; config?: BaseConfig }>('/api/v1/config/base')
  if (resp.configured && resp.config) {
    cfg.value = resp.config
    sysForm.hostname = resp.config.system?.hostname || ''
    sysForm.timezone = resp.config.system?.timezone || 'Asia/Shanghai'
    if (resp.config.system?.ntp_servers?.length) {
      ntpText.value = resp.config.system.ntp_servers.join(', ')
    }
  }
}

async function saveSystemSettings() {
  if (!cfg.value) return
  saving.value = true
  try {
    cfg.value.system = {
      hostname: sysForm.hostname.trim(),
      timezone: sysForm.timezone.trim(),
      ntp_servers: ntpText.value.split(',').map((s) => s.trim()).filter(Boolean),
    }
    const res = await apiRequest<{ version: number }>('/api/v1/config/base', {
      method: 'POST',
      headers: { 'Idempotency-Key': `ui-sys01-${Date.now()}` },
      body: JSON.stringify({ expected_version: cfg.value.version, config: cfg.value }),
    })
    cfg.value.version = res.version
    msgType.value = 'success'
    msg.value = `SYS-01 基础设置已应用（chrony NTP 配置已落盘，v${res.version}）`
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '保存失败'
  } finally {
    saving.value = false
  }
}

async function loadHardware() {
  hw.value = await apiRequest<Record<string, any>>('/api/v1/system/hardware')
}
async function loadUsers() {
  const [uRes, sRes] = await Promise.all([
    apiRequest<{ users: any[] }>('/api/v1/users'),
    apiRequest<{ sessions: any[] }>('/api/v1/auth/sessions'),
  ])
  users.value = uRes.users || []
  sessions.value = sRes.sessions || []
}
async function toggleUserDisabled(username: string, disabled: boolean) {
  saving.value = true
  try {
    await apiRequest('/api/v1/users/disable', { method: 'POST', body: JSON.stringify({ username, disabled }) })
    await loadUsers()
    msgType.value = 'success'
    msg.value = disabled ? `已禁用用户 ${username} 并立即吊销会话` : `已重新启用用户 ${username}`
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '操作失败'
  } finally {
    saving.value = false
  }
}
async function changePassword() {
  saving.value = true
  try {
    await apiRequest('/api/v1/users/password', { method: 'POST', body: JSON.stringify(pwForm) })
    pwForm.current_password = ''
    pwForm.new_password = ''
    await loadUsers()
    msgType.value = 'success'
    msg.value = '密码已修改并吊销该账号活跃会话（修改本人密码后请重新登录）'
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '修改失败'
  } finally {
    saving.value = false
  }
}
async function setupTOTP() {
  saving.value = true
  try {
    totpEnroll.value = await apiRequest<{ secret: string; recovery_codes: string[] }>('/api/v1/auth/totp/setup', { method: 'POST', body: '{}' })
    await loadUsers()
    msgType.value = 'success'
    msg.value = '已生成 TOTP 密钥与一次性离线恢复码，请妥善保存'
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || 'TOTP 初始化失败'
  } finally {
    saving.value = false
  }
}
async function verifyTOTP() {
  saving.value = true
  try {
    await apiRequest('/api/v1/auth/totp/verify', { method: 'POST', body: JSON.stringify({ code: totpVerifyCode.value }) })
    totpVerifyCode.value = ''
    msgType.value = 'success'
    msg.value = 'TOTP / 离线恢复码验证通过'
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '验证码无效'
  } finally {
    saving.value = false
  }
}
async function createUser() {
  saving.value = true
  try {
    await apiRequest('/api/v1/users', { method: 'POST', body: JSON.stringify(newUser) })
    newUser.username = ''
    newUser.password = ''
    await loadUsers()
    msgType.value = 'success'
    msg.value = '用户创建成功（已持久化至 SQLite）'
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '创建失败'
  } finally {
    saving.value = false
  }
}
async function deleteUser(name: string) {
  try {
    await apiRequest(`/api/v1/users/${encodeURIComponent(name)}`, { method: 'DELETE' })
    await loadUsers()
    msgType.value = 'success'
    msg.value = `已删除用户 ${name}`
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '删除失败'
  }
}
async function loadRuntime() {
  const res = await apiRequest<any>('/api/v1/runtime/status')
  boundaries.value = res.boundaries || null
}
async function triggerRollback() {
  saving.value = true
  try {
    const res = await apiRequest<any>('/api/v1/system/maintenance/rollback', { method: 'POST', body: '{}' })
    await loadRuntime()
    msgType.value = 'success'
    msg.value = `已真实恢复最近有效配置 v${res.restored_version}`
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '恢复失败'
  } finally {
    saving.value = false
  }
}
async function setEmergency(enter: boolean) {
  saving.value = true
  try {
    await apiRequest('/api/v1/system/maintenance/emergency', { method: 'POST', body: JSON.stringify({ enter }) })
    msgType.value = 'info'
    msg.value = enter ? '已进入人工应急模式（不会被定时器或重启自动退出）' : '已显式退出人工应急模式'
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '操作失败'
  } finally {
    saving.value = false
  }
}

async function loadMaintSSH() {
  if (!isSuperAdmin.value) return
  try {
    const res = await apiRequest<{ enabled: boolean; username: string; authorized_keys?: string[]; sudo_enabled: boolean; listen_lan_only: boolean }>('/api/v1/system/maint-ssh')
    maintForm.enabled = !!res.enabled
    maintForm.username = res.username || 'nexvia-maint'
    maintForm.sudo_enabled = !!res.sudo_enabled
    maintForm.listen_lan_only = res.listen_lan_only !== false
    maintKeysText.value = (res.authorized_keys || []).join('\n')
  } catch { /* non-superadmin or ctl offline */ }
}
async function saveMaintSSH() {
  saving.value = true
  try {
    const keys = maintKeysText.value.split('\n').map(s => s.trim()).filter(Boolean)
    const res = await apiRequest<any>('/api/v1/system/maint-ssh', {
      method: 'POST',
      body: JSON.stringify({ ...maintForm, authorized_keys: keys }),
    })
    maintForm.enabled = !!res.enabled
    msgType.value = 'success'
    msg.value = res.enabled ? `已启用独立 Debian 维护账号 ${res.username}（仅公钥认证）` : '已关闭并撤销 Debian 维护 SSH'
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '维护访问策略保存失败'
  } finally {
    saving.value = false
  }
}
async function revokeMaintSSH() {
  maintForm.enabled = false
  maintForm.sudo_enabled = false
  maintKeysText.value = ''
  await saveMaintSSH()
}

watch(() => props.activeId, () => {
  if (props.activeId === 'SYS-01') loadConfig()
  if (props.activeId === 'SYS-02') loadHardware()
  if (props.activeId === 'SYS-09') { loadUsers(); loadMaintSSH() }
  if (props.activeId === 'SYS-11') loadRuntime()
})

onMounted(async () => {
  if (props.activeId === 'SYS-01') await loadConfig()
  if (props.activeId === 'SYS-02') await loadHardware()
  if (props.activeId === 'SYS-09') { await loadUsers(); await loadMaintSSH() }
  if (props.activeId === 'SYS-11') await loadRuntime()
})
</script>

<style scoped>
.card-head { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
</style>
