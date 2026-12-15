<template>
  <div class="sys-panel">
    <el-alert v-if="msg" :title="msg" :type="msgType" :closable="true" @close="msg = ''" style="margin-bottom: 12px" />

    <!-- SYS-01 基础设置 -->
    <template v-if="activeId === 'SYS-01' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>系统基础设置</h1>
          <div class="nx-pagehead-sub">管理主机名、系统时区与 NTP 时间同步服务器。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="saveSystemSettings">保存并应用</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-form label-width="170px" size="small" style="max-width: 580px" :disabled="readonly">
          <el-form-item label="主机名"><el-input v-model="sysForm.hostname" placeholder="nexvia" /></el-form-item>
          <el-form-item label="系统时区"><el-input v-model="sysForm.timezone" placeholder="Asia/Shanghai" /></el-form-item>
          <el-form-item label="NTP 服务器（逗号分隔）"><el-input v-model="ntpText" placeholder="ntp.aliyun.com, time.cloudflare.com" /></el-form-item>
        </el-form>
      </el-card>
    </template>

    <!-- SYS-02 硬件及系统环境 -->
    <template v-else-if="activeId === 'SYS-02'">
      <div class="nx-pagehead">
        <div>
          <h1>硬件及系统环境</h1>
          <div class="nx-pagehead-sub">实时只读采集主机架构、引导模式、CPU、内存、磁盘与物理网卡驱动信息。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="loadHardware">刷新硬件信息</el-button>
        </div>
      </div>

      <el-card shadow="never" style="margin-bottom: 14px" v-if="hw">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="架构 / 引导模式"><span class="nx-mono">{{ hw.arch }} / {{ hw.boot_mode }}</span></el-descriptions-item>
          <el-descriptions-item label="CPU 型号">{{ hw.cpu_model }} ({{ hw.cpu_cores }} 核)</el-descriptions-item>
          <el-descriptions-item label="内存总量"><span class="nx-mono">{{ hw.mem_total_mib }} MiB</span></el-descriptions-item>
          <el-descriptions-item label="根分区（可用 / 总计）"><span class="nx-mono">{{ hw.root_free_mib }} / {{ hw.root_total_mib }} MiB</span></el-descriptions-item>
          <el-descriptions-item label="操作系统">{{ hw.os_pretty_name }}</el-descriptions-item>
          <el-descriptions-item label="内核版本"><span class="nx-mono">{{ hw.kernel_release }}</span></el-descriptions-item>
        </el-descriptions>
      </el-card>

      <el-card shadow="never">
        <template #header>物理网卡与驱动</template>
        <el-table :data="hw?.nics || []" size="small" border>
          <el-table-column label="网口" width="130"><template #default="{ row }"><span class="nx-mono">{{ row.name }}</span></template></el-table-column>
          <el-table-column label="MAC" width="170"><template #default="{ row }"><span class="nx-mono">{{ row.mac }}</span></template></el-table-column>
          <el-table-column label="内核驱动" width="150"><template #default="{ row }"><span class="nx-mono">{{ row.driver || '-' }}</span></template></el-table-column>
          <el-table-column label="链路状态">
            <template #default="{ row }"><span class="nx-badge" :class="row.up ? 'ok' : ''">{{ row.up ? '已连接' : '未连接' }}</span></template>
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
          <el-button v-if="isSuperAdmin" size="small" @click="userDrawerOpen = true">＋ 新增管理账号</el-button>
          <el-button size="small" @click="loadUsers">刷新</el-button>
        </div>
      </div>

      <el-tabs v-model="secTab" type="border-card">
        <el-tab-pane label="管理账号" name="users">
          <el-table :data="users" size="small" border>
            <el-table-column prop="username" label="用户名" />
            <el-table-column prop="role" label="角色" width="130" />
            <el-table-column label="状态" width="100">
              <template #default="{ row }">
                <span class="nx-badge" :class="row.disabled ? 'err' : 'ok'">{{ row.disabled ? '已禁用' : '启用' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="两步验证" width="100">
              <template #default="{ row }">
                <span class="nx-badge" :class="row.totp_enabled ? 'ok' : ''">{{ row.totp_enabled ? '已启用' : '未启用' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="180" v-if="isSuperAdmin">
              <template #default="{ row }">
                <el-button size="small" link type="primary" @click="toggleUserDisabled(row.username, !row.disabled)">{{ row.disabled ? '启用' : '禁用' }}</el-button>
                <el-popconfirm :title="`确认删除用户 ${row.username}？`" @confirm="deleteUser(row.username)">
                  <template #reference>
                    <el-button size="small" link type="danger">删除</el-button>
                  </template>
                </el-popconfirm>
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
            <el-button size="small" type="primary" plain :loading="saving" @click="setupTOTP">生成/重置 TOTP 密钥</el-button>
            <el-input v-model="totpVerifyCode" size="small" style="width: 190px" placeholder="6 位验证码或恢复码" />
            <el-button size="small" :loading="saving" @click="verifyTOTP">验证</el-button>
          </div>
          <el-alert
            v-if="totpEnroll"
            type="info"
            :closable="true"
            @close="totpEnroll = null"
            :title="`TOTP 密钥: ${totpEnroll.secret} · 一次性离线恢复码: ${(totpEnroll.recovery_codes || []).join(' / ')}`"
          />
        </el-tab-pane>

        <el-tab-pane label="活跃会话" name="sessions">
          <el-table :data="sessions" size="small" border>
            <el-table-column prop="username" label="账号" width="140" />
            <el-table-column prop="role" label="角色" width="120" />
            <el-table-column label="最近活跃" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.last_seen_at) }}</span></template></el-table-column>
            <el-table-column label="过期时间" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.expires_at) }}</span></template></el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane v-if="isSuperAdmin" label="Debian 维护 SSH" name="maint">
          <div class="nx-notice-bar">
            <span>ⓘ</span>
            <div>独立于 Web 管理员账号，默认关闭、仅允许公钥认证；禁用时自动停止 SSH 服务并锁定维护账号。</div>
          </div>
          <el-form label-width="170px" size="small" style="max-width: 620px">
            <el-form-item label="启用 Debian 维护 SSH"><el-switch v-model="maintForm.enabled" /></el-form-item>
            <el-form-item label="维护账号名称"><el-input v-model="maintForm.username" style="max-width: 240px" placeholder="nexvia-maint" /></el-form-item>
            <el-form-item label="授予必要 sudo 权限"><el-switch v-model="maintForm.sudo_enabled" /></el-form-item>
            <el-form-item label="授权 SSH 公钥（每行一条）">
              <el-input v-model="maintKeysText" type="textarea" :rows="3" placeholder="ssh-ed25519 AAAAC3... ops@workstation" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" :loading="saving" @click="saveMaintSSH">保存维护访问策略</el-button>
              <el-popconfirm title="确认立即停用 SSH 并撤销维护账号？" @confirm="revokeMaintSSH">
                <template #reference>
                  <el-button type="danger" plain :loading="saving">立即撤销</el-button>
                </template>
              </el-popconfirm>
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
          <el-button size="small" @click="loadRuntime">刷新状态</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-descriptions :column="2" border size="small" v-if="boundaries" style="margin-bottom: 16px">
          <el-descriptions-item label="当前已应用版本">{{ boundaries.has_applied ? 'v' + boundaries.applied_version : '无' }}</el-descriptions-item>
          <el-descriptions-item label="最近有效恢复点">{{ boundaries.has_last_good ? 'v' + boundaries.last_good_version : '无' }}</el-descriptions-item>
          <el-descriptions-item label="恢复点校验值 (SHA256)"><span class="nx-mono">{{ boundaries.last_good_sha256 || '-' }}</span></el-descriptions-item>
          <el-descriptions-item label="120 秒试生效保护">
            <span class="nx-badge" :class="boundaries.trial_pending ? 'warn' : 'ok'">{{ boundaries.trial_pending ? '待确认' : '正常' }}</span>
          </el-descriptions-item>
        </el-descriptions>
        <div style="display: flex; gap: 10px; flex-wrap: wrap" v-if="isSuperAdmin">
          <el-popconfirm title="确认立即回滚到最近有效配置恢复点？" @confirm="triggerRollback">
            <template #reference>
              <el-button type="warning" size="small" :loading="saving">立即恢复最近有效配置</el-button>
            </template>
          </el-popconfirm>
          <el-button type="danger" plain size="small" :loading="saving" @click="setEmergency(true)">进入人工应急模式</el-button>
          <el-button type="success" plain size="small" :loading="saving" @click="setEmergency(false)">退出人工应急模式</el-button>
        </div>
      </el-card>
    </template>

    <!-- 新增管理账号抽屉 -->
    <el-drawer v-model="userDrawerOpen" title="新增管理账号" size="400px">
      <el-form label-position="top" size="small">
        <el-form-item label="登录账号"><el-input v-model="newUser.username" placeholder="例如 ops" /></el-form-item>
        <el-form-item label="初始密码（至少 10 位）"><el-input v-model="newUser.password" type="password" show-password /></el-form-item>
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
        <el-button type="primary" :loading="saving" @click="createUser">确认创建</el-button>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest } from './api'
import { formatLocalDateTime } from './time'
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
const secTab = ref('users')
const userDrawerOpen = ref(false)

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
    msg.value = `系统基础设置已应用（NTP 同步配置已更新，v${res.version}）`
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
    userDrawerOpen.value = false
    await loadUsers()
    msgType.value = 'success'
    msg.value = '用户创建成功'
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
    msg.value = `已恢复最近有效配置 v${res.restored_version}`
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
    const keys = maintKeysText.value.split('\n').map((s) => s.trim()).filter(Boolean)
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

watch(
  () => props.activeId,
  () => {
    if (props.activeId === 'SYS-01') loadConfig()
    if (props.activeId === 'SYS-02') loadHardware()
    if (props.activeId === 'SYS-09') { loadUsers(); loadMaintSSH() }
    if (props.activeId === 'SYS-11') loadRuntime()
  },
)

onMounted(async () => {
  if (props.activeId === 'SYS-01') await loadConfig()
  if (props.activeId === 'SYS-02') await loadHardware()
  if (props.activeId === 'SYS-09') { await loadUsers(); await loadMaintSSH() }
  if (props.activeId === 'SYS-11') await loadRuntime()
})
</script>
