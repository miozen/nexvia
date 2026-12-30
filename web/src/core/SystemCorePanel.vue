<template>
  <div class="sys-panel">
    <div v-if="loadErr" class="nx-error-box">
      <span>{{ loadErr }}</span>
      <el-button size="small" type="danger" plain @click="reloadCurrent">重试</el-button>
    </div>

    <!-- SYS-01 基础设置 -->
    <template v-if="activeId === 'SYS-01' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>系统基础设置</h1>
          <div class="nx-pagehead-sub">管理主机名、设备配置时区（默认 Asia/Shanghai，全站统一时间口径）与 NTP 时间同步服务器。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="sysDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="saveSystemSettings">应用</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-form label-width="170px" size="small" style="max-width: 620px" :disabled="readonly">
          <el-form-item label="主机名">
            <el-input v-model="sysForm.hostname" placeholder="nexvia" />
          </el-form-item>
          <el-form-item label="设备配置时区">
            <el-select v-model="sysForm.timezone" filterable allow-create default-first-option style="width: 100%" placeholder="Asia/Shanghai">
              <el-option label="Asia/Shanghai（中国标准时间，默认）" value="Asia/Shanghai" />
              <el-option label="UTC（协调世界时）" value="UTC" />
              <el-option label="Asia/Tokyo" value="Asia/Tokyo" />
              <el-option label="Asia/Hong_Kong" value="Asia/Hong_Kong" />
              <el-option label="America/Los_Angeles" value="America/Los_Angeles" />
            </el-select>
          </el-form-item>
          <el-form-item label="NTP 服务器（逗号分隔）">
            <el-input v-model="ntpText" placeholder="ntp.aliyun.com, time.cloudflare.com" />
          </el-form-item>
        </el-form>
      </el-card>
    </template>

    <el-card v-else-if="activeId === 'SYS-01' && !cfg && !loadErr" shadow="never">
      <div style="padding: 24px 12px; text-align: center; color: var(--nx-muted); font-size: 13px">
        系统基础配置尚未初始化，请先完成首次初始化向导或刷新重试。
        <div style="margin-top: 12px"><el-button size="small" @click="loadConfig">刷新</el-button></div>
      </div>
    </el-card>

    <!-- SYS-02 硬件及系统环境 -->
    <template v-else-if="activeId === 'SYS-02'">
      <div class="nx-pagehead">
        <div>
          <h1>硬件及系统环境</h1>
          <div class="nx-pagehead-sub">实时只读采集主机架构、引导模式、CPU、内存、硬盘容量（G）与物理网卡驱动信息。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="loadHardware">
            <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新
          </el-button>
        </div>
      </div>

      <el-card shadow="never" style="margin-bottom: 14px" v-if="hw">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="架构 / 引导模式"><span class="nx-mono">{{ hw.arch }} / {{ hw.boot_mode }}</span></el-descriptions-item>
          <el-descriptions-item label="CPU 型号">{{ hw.cpu_model }} ({{ hw.cpu_cores }} 核)</el-descriptions-item>
          <el-descriptions-item label="内存总量"><span class="nx-mono">{{ formatCapacityGFromMiB(hw.mem_total_mib) }}</span></el-descriptions-item>
          <el-descriptions-item label="系统硬盘（已用 / 总计 / 剩余）">
            <span v-if="hw.disk_storage?.system_disk?.filesystem_total_bytes" class="nx-mono">
              {{ formatCapacityGFromMiB(hw.disk_storage.system_disk.filesystem_used_bytes / 1048576) }}
              / {{ formatCapacityGFromMiB(hw.disk_storage.system_disk.filesystem_total_bytes / 1048576) }}
              （剩余 {{ formatCapacityGFromMiB(hw.disk_storage.system_disk.filesystem_avail_bytes / 1048576) }}）
            </span>
            <span v-else class="nx-mono">{{ formatCapacityGFromMiB(hw.root_free_mib) }} / {{ formatCapacityGFromMiB(hw.root_total_mib) }}</span>
          </el-descriptions-item>
          <el-descriptions-item v-if="hw.disk_storage?.system_disk?.physical_bytes" label="系统盘物理容量">
            <span class="nx-mono">{{ formatCapacityGFromMiB(hw.disk_storage.system_disk.physical_bytes / 1048576) }}</span>
            <span v-if="hw.disk_storage.system_disk.unallocated_or_reserved_bytes" style="margin-left: 6px; color: var(--nx-muted); font-size: 12px">
              （未分配/预留 {{ formatCapacityGFromMiB(hw.disk_storage.system_disk.unallocated_or_reserved_bytes / 1048576) }}）
            </span>
          </el-descriptions-item>
          <el-descriptions-item label="操作系统">{{ hw.os_pretty_name }}</el-descriptions-item>
          <el-descriptions-item label="内核版本"><span class="nx-mono">{{ hw.kernel_release }}</span></el-descriptions-item>
        </el-descriptions>
      </el-card>

      <el-card shadow="never">
        <template #header>物理网卡与驱动</template>
        <el-table :data="hw?.nics || []" size="small" border empty-text="暂未检测到物理网卡">
          <el-table-column label="网口" width="130"><template #default="{ row }"><span class="nx-mono">{{ row.name }}</span></template></el-table-column>
          <el-table-column label="MAC" width="170"><template #default="{ row }"><span class="nx-mono">{{ row.mac }}</span></template></el-table-column>
          <el-table-column label="内核驱动" width="150"><template #default="{ row }"><span class="nx-mono">{{ row.driver || '-' }}</span></template></el-table-column>
          <el-table-column label="链路状态">
            <template #default="{ row }">
              <StatusBadge :tone="row.up ? 'ok' : 'neutral'" :label="row.up ? '已连接' : '未连接'" />
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- SYS-09 管理账号及安全（四页签 + 抽屉） -->
    <template v-else-if="activeId === 'SYS-09'">
      <div class="nx-pagehead">
        <div>
          <h1>管理账号及安全</h1>
          <div class="nx-pagehead-sub">管理 Web 角色账号、密码与离线两步验证、活跃会话，以及按需启停的独立 Debian 维护 SSH。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button v-if="isSuperAdmin" size="small" type="primary" plain @click="userDrawerOpen = true">
            <NxIcon name="plus" :size="14" style="margin-right: 4px" />新增管理账号
          </el-button>
          <el-button size="small" @click="loadUsers">刷新</el-button>
        </div>
      </div>

      <el-tabs v-model="secTab" type="border-card">
        <el-tab-pane label="管理账号" name="users">
          <el-table :data="users" size="small" border empty-text="暂无管理账号">
            <el-table-column prop="username" label="用户名" />
            <el-table-column prop="role" label="角色" width="130" />
            <el-table-column label="状态" width="105">
              <template #default="{ row }">
                <StatusBadge :tone="row.disabled ? 'err' : 'ok'" :label="row.disabled ? '已禁用' : '启用'" />
              </template>
            </el-table-column>
            <el-table-column label="两步验证" width="110">
              <template #default="{ row }">
                <StatusBadge :tone="row.totp_enabled ? 'ok' : 'neutral'" :label="row.totp_enabled ? '已启用' : '未启用'" />
              </template>
            </el-table-column>
            <el-table-column label="操作" width="160" fixed="right" v-if="isSuperAdmin">
              <template #default="{ row }">
                <el-button size="small" link type="primary" @click="toggleUserDisabled(row.username, !row.disabled)">{{ row.disabled ? '启用' : '禁用' }}</el-button>
                <el-button size="small" link type="danger" @click="deleteUser(row.username)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="密码与两步验证" name="auth">
          <el-form label-width="150px" size="small" style="max-width: 520px; margin-bottom: 18px" @submit.prevent="changePassword">
            <el-form-item label="目标账号（留空为本人）" v-if="isSuperAdmin"><el-input v-model="pwForm.username" placeholder="本人" /></el-form-item>
            <el-form-item label="当前密码"><el-input v-model="pwForm.current_password" type="password" show-password /></el-form-item>
            <el-form-item label="新密码（至少 10 位）"><el-input v-model="pwForm.new_password" type="password" show-password /></el-form-item>
            <el-form-item><el-button type="warning" native-type="submit" :loading="saving">修改密码并吊销旧会话</el-button></el-form-item>
          </el-form>
          <el-divider content-position="left">离线 TOTP 两步验证与恢复码</el-divider>
          <div style="display: flex; gap: 10px; align-items: center; margin-bottom: 12px; flex-wrap: wrap">
            <el-input v-model="totpPassword" size="small" style="width: 190px" type="password" show-password placeholder="当前密码" />
            <el-button size="small" type="primary" plain :loading="saving" @click="setupTOTP">生成 TOTP 密钥</el-button>
            <el-input v-model="totpVerifyCode" size="small" style="width: 190px" placeholder="首次验证的 6 位验证码" />
            <el-button size="small" :loading="saving" @click="verifyTOTP">确认启用</el-button>
          </div>
          <div v-if="totpEnroll" class="nx-notice-bar">
            <span>ⓘ</span>
            <div>
              <strong>请立即离线妥善保存</strong>：TOTP 密钥 <span class="nx-mono">{{ totpEnroll.secret }}</span> · 一次性恢复码
              <span class="nx-mono">{{ (totpEnroll.recovery_codes || []).join(' / ') }}</span>
            </div>
          </div>
        </el-tab-pane>

        <el-tab-pane label="活跃会话" name="sessions">
          <el-table :data="sessions" size="small" border empty-text="暂无活跃会话">
            <el-table-column prop="username" label="账号" width="140" />
            <el-table-column prop="role" label="角色" width="120" />
            <el-table-column label="最近活跃" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.last_seen_at) }}</span></template></el-table-column>
            <el-table-column label="过期时间" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.expires_at) }}</span></template></el-table-column>
            <el-table-column label="操作" width="110"><template #default="{ row }"><el-button size="small" link type="danger" @click="revokeSession(row.reference)">撤销会话</el-button></template></el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane v-if="isSuperAdmin" label="Debian 维护 SSH" name="maint">
          <div class="nx-notice-bar">
            <span>ⓘ</span>
            <div>独立于 Web 管理员账号，默认关闭、禁止 root 直接登录且仅允许管理 LAN 访问；支持独立开启 SSH 公钥认证与密码认证（修改前强制执行 sshd -t 预检并在失败时回退）。</div>
          </div>
          <el-form label-width="180px" size="small" style="max-width: 680px">
            <el-form-item label="启用 Debian 维护 SSH"><el-switch v-model="maintForm.enabled" /></el-form-item>
            <el-form-item label="维护账号名称"><el-input v-model="maintForm.username" :disabled="maintAccountConfigured" style="max-width: 240px" placeholder="nexvia-maint" /></el-form-item>
            <el-form-item label="允许 SSH 公钥认证"><el-switch v-model="maintForm.pubkey_auth_enabled" /></el-form-item>
            <el-form-item label="允许 SSH 密码认证"><el-switch v-model="maintForm.password_auth_enabled" /></el-form-item>
            <el-form-item label="维护账号密码（只写）">
              <div style="display: flex; gap: 8px; align-items: center; width: 100%">
                <el-input v-model="maintForm.new_password" type="password" show-password placeholder="至少 10 位；留空则保持当前密码不变" style="max-width: 320px" />
                <StatusBadge :tone="maintForm.password_set ? 'ok' : 'neutral'" :label="maintForm.password_set ? '已设置' : '未设置'" />
              </div>
            </el-form-item>
            <el-form-item label="授予必要 sudo 权限"><el-switch v-model="maintForm.sudo_enabled" /></el-form-item>
            <el-form-item label="授权 SSH 公钥（每行一条）">
              <el-input v-model="maintKeysText" type="textarea" :rows="4" placeholder="ssh-ed25519 AAAAC3... ops@workstation（可先保存公钥再启用 SSH）" />
            </el-form-item>
            <el-form-item v-if="maintFingerprints.length > 0" label="已解析公钥指纹">
              <el-table :data="maintFingerprints" size="small" border style="width: 100%">
                <el-table-column prop="type" label="类型" width="130" />
                <el-table-column prop="fingerprint" label="SHA256 指纹" min-width="220" />
                <el-table-column prop="comment" label="备注" width="140" />
              </el-table>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" :loading="saving" @click="saveMaintSSH">保存</el-button>
              <el-button type="danger" plain :loading="saving" @click="revokeMaintSSH">立即撤销</el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>
      </el-tabs>
    </template>

    <!-- SYS-11 维护与故障恢复 -->
    <template v-else-if="activeId === 'SYS-11'">
      <div class="nx-pagehead">
        <div>
          <h1>维护与故障恢复</h1>
          <div class="nx-pagehead-sub">查看最近有效配置恢复点状态，支持一键回退或显式切换人工应急模式。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="loadRuntime">刷新</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-descriptions :column="2" border size="small" v-if="boundaries" style="margin-bottom: 16px">
          <el-descriptions-item label="当前已应用版本">{{ boundaries.has_applied ? 'v' + boundaries.applied_version : '无' }}</el-descriptions-item>
          <el-descriptions-item label="最近有效恢复点">{{ boundaries.has_last_good ? 'v' + boundaries.last_good_version : '无' }}</el-descriptions-item>
          <el-descriptions-item label="恢复点校验值 (SHA256)">
            <div style="display: flex; align-items: center; gap: 6px">
              <span class="nx-mono">{{ boundaries.last_good_sha256 || '-' }}</span>
              <el-button v-if="boundaries.last_good_sha256" link size="small" @click="copyText(boundaries.last_good_sha256, '恢复点 SHA256')">
                <NxIcon name="copy" :size="12" />
              </el-button>
            </div>
          </el-descriptions-item>
          <el-descriptions-item label="120 秒试生效保护">
            <StatusBadge :tone="boundaries.trial_pending ? 'warn' : 'ok'" :label="boundaries.trial_pending ? '试生效待确认' : '运行稳定'" />
          </el-descriptions-item>
        </el-descriptions>
        <div style="display: flex; gap: 10px; flex-wrap: wrap" v-if="isSuperAdmin">
          <el-button type="warning" size="small" :loading="saving" @click="triggerRollback">恢复最近有效配置</el-button>
          <el-button type="danger" plain size="small" :loading="saving" @click="setEmergency(true)">进入人工应急模式</el-button>
          <el-button type="success" plain size="small" :loading="saving" @click="setEmergency(false)">退出人工应急模式</el-button>
        </div>
      </el-card>
    </template>

    <!-- 新增管理账号抽屉 -->
    <el-drawer v-model="userDrawerOpen" title="新增管理账号" size="min(460px, 100vw)">
      <el-form label-position="top" size="small">
        <el-form-item label="登录账号" required><el-input v-model="newUser.username" placeholder="例如 ops" /></el-form-item>
        <el-form-item label="初始密码（至少 10 位）" required><el-input v-model="newUser.password" type="password" show-password /></el-form-item>
        <el-form-item label="固定角色">
          <el-select v-model="newUser.role" style="width: 100%">
            <el-option label="超级管理员 (superadmin)" value="superadmin" />
            <el-option label="运维操作员 (operator)" value="operator" />
            <el-option label="只读审计员 (readonly)" value="readonly" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="userDrawerOpen = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="createUser">保存</el-button>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest, createSubmitLock, formatErrorMessage } from './api'
import { copyText, useFormDirty } from './composables'
import { confirmDanger } from './confirm'
import { notifyError, notifyInfo, notifySuccess } from './notify'
import NxIcon from './NxIcon.vue'
import StatusBadge from './StatusBadge.vue'
import { formatLocalDateTime, setDeviceTimezone } from './time'
import { formatCapacityGFromMiB } from './units'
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
const loadErr = ref('')
const secTab = ref('users')
const userDrawerOpen = ref(false)

const submitLock = createSubmitLock()
const sysForm = reactive({ hostname: '', timezone: 'Asia/Shanghai' })
const ntpText = ref('ntp.aliyun.com, time.cloudflare.com')
const sysSnapshot = computed(() => ({ hostname: sysForm.hostname, timezone: sysForm.timezone, ntp: ntpText.value }))
const sysDirty = useFormDirty('sys-core-settings', sysSnapshot)
const newUser = reactive({ username: '', password: '', role: 'operator' })
const pwForm = reactive({ username: '', current_password: '', new_password: '' })
const totpEnroll = ref<{ secret: string; recovery_codes: string[] } | null>(null)
const totpVerifyCode = ref('')
const totpPassword = ref('')
const maintAccountConfigured = ref(false)
const maintForm = reactive({
  enabled: false,
  username: 'nexvia-maint',
  pubkey_auth_enabled: true,
  password_auth_enabled: false,
  password_set: false,
  new_password: '',
  sudo_enabled: false,
  listen_lan_only: true,
})
const maintFingerprints = ref<Array<{ type: string; fingerprint: string; comment?: string }>>([])
const maintKeysText = ref('')

async function loadConfig() {
  loadErr.value = ''
  try {
    const resp = await apiRequest<{ configured: boolean; config?: BaseConfig }>('/api/v1/config/base')
    if (resp.configured && resp.config) {
      cfg.value = resp.config
      sysForm.hostname = resp.config.system?.hostname || ''
      sysForm.timezone = resp.config.system?.timezone || 'Asia/Shanghai'
      setDeviceTimezone(sysForm.timezone)
      if (resp.config.system?.ntp_servers?.length) {
        ntpText.value = resp.config.system.ntp_servers.join(', ')
      }
      sysDirty.setBaseline(sysSnapshot.value)
    }
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  }
}

async function saveSystemSettings() {
  if (!cfg.value) return
  await submitLock.run('sys01-save', async () => {
    saving.value = true
    try {
      const tz = sysForm.timezone.trim() || 'Asia/Shanghai'
      cfg.value!.system = {
        hostname: sysForm.hostname.trim(),
        timezone: tz,
        ntp_servers: ntpText.value.split(',').map((s) => s.trim()).filter(Boolean),
      }
      const res = await apiRequest<{ version: number }>('/api/v1/config/base', {
        method: 'POST',
        headers: { 'Idempotency-Key': `ui-sys01-${Date.now()}` },
        body: JSON.stringify({ expected_version: cfg.value!.version, config: cfg.value }),
      })
      cfg.value!.version = res.version
      setDeviceTimezone(tz)
      sysDirty.setBaseline(sysSnapshot.value)
      notifySuccess(`系统基础设置已应用（v${res.version}）`, `主机名、时区（${tz}）与 NTP 同步配置已更新`)
    } catch (e: any) {
      notifyError('应用系统基础设置失败', `${formatErrorMessage(e)}（当前表单草稿已保留）`)
    } finally {
      saving.value = false
    }
  })
}

async function loadHardware() {
  loadErr.value = ''
  try {
    hw.value = await apiRequest<Record<string, any>>('/api/v1/system/hardware')
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  }
}

async function loadUsers() {
  loadErr.value = ''
  try {
    const [uRes, sRes] = await Promise.all([
      apiRequest<{ users: any[] }>('/api/v1/users'),
      apiRequest<{ sessions: any[] }>('/api/v1/auth/sessions'),
    ])
    users.value = uRes.users || []
    sessions.value = sRes.sessions || []
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  }
}

async function toggleUserDisabled(username: string, disabled: boolean) {
  if (disabled) {
    const ok = await confirmDanger({
      title: `禁用账号「${username}」`,
      message: `确认禁用管理账号「${username}」吗？禁用后将立即吊销该账号所有活跃会话。`,
      confirmText: '确认禁用',
    })
    if (!ok) return
  }
  await submitLock.run(`user-dis-${username}`, async () => {
    saving.value = true
    try {
      await apiRequest('/api/v1/users/disable', { method: 'POST', body: JSON.stringify({ username, disabled }) })
      await loadUsers()
      notifySuccess(disabled ? `已禁用用户 ${username} 并立即吊销会话` : `已重新启用用户 ${username}`)
    } catch (e: any) {
      notifyError('更新账号状态失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

async function changePassword() {
  await submitLock.run('user-pw', async () => {
    saving.value = true
    try {
      await apiRequest('/api/v1/users/password', { method: 'POST', body: JSON.stringify(pwForm) })
      pwForm.current_password = ''
      pwForm.new_password = ''
      await loadUsers()
      notifySuccess('密码已修改并吊销旧会话', '若修改本人密码请重新登录')
    } catch (e: any) {
      notifyError('修改密码失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

async function revokeSession(reference: string) {
  try {
    await apiRequest('/api/v1/auth/sessions/revoke', { method: 'POST', body: JSON.stringify({ reference }) })
    await loadUsers()
    notifySuccess('会话已撤销')
  } catch (e: any) {
    notifyError('撤销会话失败', formatErrorMessage(e))
  }
}

async function setupTOTP() {
  await submitLock.run('totp-setup', async () => {
    saving.value = true
    try {
      totpEnroll.value = await apiRequest<{ secret: string; recovery_codes: string[] }>('/api/v1/auth/totp/setup', { method: 'POST', body: JSON.stringify({ current_password: totpPassword.value }) })
      totpPassword.value = ''
      await loadUsers()
      notifySuccess('已生成 TOTP 密钥与一次性离线恢复码', '请妥善离线保存')
    } catch (e: any) {
      notifyError('生成 TOTP 失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

async function verifyTOTP() {
  await submitLock.run('totp-verify', async () => {
    saving.value = true
    try {
      await apiRequest('/api/v1/auth/totp/verify', { method: 'POST', body: JSON.stringify({ code: totpVerifyCode.value }) })
      totpVerifyCode.value = ''
      totpEnroll.value = null
      notifySuccess('两步验证已启用，请重新登录')
      window.location.reload()
    } catch (e: any) {
      notifyError('验证码校验失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

async function createUser() {
  await submitLock.run('user-create', async () => {
    saving.value = true
    try {
      await apiRequest('/api/v1/users', { method: 'POST', body: JSON.stringify(newUser) })
      newUser.username = ''
      newUser.password = ''
      userDrawerOpen.value = false
      await loadUsers()
      notifySuccess('管理账号创建成功')
    } catch (e: any) {
      notifyError('创建管理账号失败', `${formatErrorMessage(e)}（表单内容已保留）`)
    } finally {
      saving.value = false
    }
  })
}

async function deleteUser(name: string) {
  const ok = await confirmDanger({
    title: `删除管理账号「${name}」`,
    message: `确认永久删除管理账号「${name}」吗？该账号活跃会话将被立即吊销。`,
    confirmText: '确认删除',
  })
  if (!ok) return
  try {
    await apiRequest(`/api/v1/users/${encodeURIComponent(name)}`, { method: 'DELETE' })
    await loadUsers()
    notifySuccess(`已删除用户 ${name}`)
  } catch (e: any) {
    notifyError('删除用户失败', formatErrorMessage(e))
  }
}

async function loadRuntime() {
  loadErr.value = ''
  try {
    const res = await apiRequest<any>('/api/v1/runtime/status')
    boundaries.value = res.boundaries || null
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  }
}

async function triggerRollback() {
  const ok = await confirmDanger({
    title: '恢复最近有效配置',
    message: '确认立即将系统配置回滚至最近有效恢复点吗？当前未固化的变更将被覆盖。',
    confirmText: '确认回滚',
  })
  if (!ok) return
  await submitLock.run('sys-rollback', async () => {
    saving.value = true
    try {
      const res = await apiRequest<any>('/api/v1/system/maintenance/rollback', { method: 'POST', body: '{}' })
      await loadRuntime()
      notifySuccess(`已恢复最近有效配置 v${res.restored_version}`)
    } catch (e: any) {
      notifyError('恢复配置失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

async function setEmergency(enter: boolean) {
  if (enter) {
    const ok = await confirmDanger({
      title: '进入人工应急模式',
      message: '进入人工应急模式后，系统将在重启后继续保持应急标记，直至人工显式退出。是否确认？',
      confirmText: '确认进入应急模式',
    })
    if (!ok) return
  }
  await submitLock.run('sys-emerg', async () => {
    saving.value = true
    try {
      await apiRequest('/api/v1/system/maintenance/emergency', { method: 'POST', body: JSON.stringify({ enter }) })
      notifyInfo(enter ? '已进入人工应急模式' : '已退出人工应急模式', enter ? '不会被定时器或重启自动退出' : '系统恢复正常调度')
    } catch (e: any) {
      notifyError('切换应急模式失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

async function loadMaintSSH() {
  if (!isSuperAdmin.value) return
  try {
    const res = await apiRequest<any>('/api/v1/system/maint-ssh')
    maintForm.enabled = !!res.enabled
    maintForm.username = res.username || 'nexvia-maint'
    maintAccountConfigured.value = !!res.updated_at
    maintForm.pubkey_auth_enabled = res.pubkey_auth_enabled !== false
    maintForm.password_auth_enabled = !!res.password_auth_enabled
    maintForm.password_set = !!res.password_set
    maintForm.new_password = ''
    maintForm.sudo_enabled = !!res.sudo_enabled
    maintForm.listen_lan_only = res.listen_lan_only !== false
    maintKeysText.value = (res.authorized_keys || []).join('\n')
    maintFingerprints.value = res.key_fingerprints || []
  } catch { /* non-superadmin or ctl offline */ }
}

async function saveMaintSSH() {
  await submitLock.run('maint-ssh-save', async () => {
    saving.value = true
    try {
      const keys = maintKeysText.value.split('\n').map((s) => s.trim()).filter(Boolean)
      const res = await apiRequest<any>('/api/v1/system/maint-ssh', {
        method: 'POST',
        body: JSON.stringify({ ...maintForm, authorized_keys: keys }),
      })
      maintForm.enabled = !!res.enabled
      maintAccountConfigured.value = !!res.updated_at
      maintForm.password_set = !!res.password_set
      maintForm.new_password = ''
      maintFingerprints.value = res.key_fingerprints || []
      notifySuccess(res.enabled ? `已启用 Debian 维护账号 ${res.username}` : '已保存维护 SSH 配置（当前服务关闭）')
    } catch (e: any) {
      notifyError('保存维护访问策略失败', formatErrorMessage(e))
      await loadMaintSSH()
    } finally {
      saving.value = false
    }
  })
}

async function revokeMaintSSH() {
  const ok = await confirmDanger({
    title: '立即撤销 Debian 维护 SSH',
    message: '确认立即停止 SSH 服务、清空公钥并锁定维护账号吗？',
    confirmText: '确认撤销',
  })
  if (!ok) return
  maintForm.enabled = false
  maintForm.sudo_enabled = false
  maintKeysText.value = ''
  await saveMaintSSH()
}

function reloadCurrent() {
  if (props.activeId === 'SYS-01') void loadConfig()
  if (props.activeId === 'SYS-02') void loadHardware()
  if (props.activeId === 'SYS-09') { void loadUsers(); void loadMaintSSH() }
  if (props.activeId === 'SYS-11') void loadRuntime()
}

watch(() => props.activeId, reloadCurrent)
onMounted(reloadCurrent)
</script>
