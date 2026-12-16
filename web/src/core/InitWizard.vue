<template>
  <div class="nx-init-shell">
    <div class="nx-init-card">
      <div class="nx-init-head">
        <div class="nx-init-logo">
          <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
            <rect x="3" y="11" width="18" height="8" rx="2" />
            <path d="M7 11V6m10 5V6M7 15h1m3 0h1m3 0h2" />
          </svg>
        </div>
        <div>
          <h2>NexVia 首次初始化向导</h2>
          <p class="nx-init-sub">Debian Stable 自治底座 · 无默认密码 · 所有可选应用默认不安装</p>
        </div>
      </div>

      <div v-if="hasConsoleBinding" class="nx-console-box">
        <div class="nx-console-title">
          <span class="nx-badge ok">已继承本地控制台配置</span>
          <button type="button" class="nx-link-btn" @click="showAdvancedNet = !showAdvancedNet">
            {{ showAdvancedNet ? '收起网络覆盖' : '如需调整网口或网段' }}
          </button>
        </div>
        <div class="nx-console-grid">
          <div><span class="k">管理网段</span><span class="nx-mono">{{ consoleBound?.lan_cidr || defaultLan }}</span></div>
          <div><span class="k">LAN 网口</span><span class="nx-mono">{{ consoleBound?.lan_iface || '未指定' }}</span></div>
          <div><span class="k">WAN1 网口</span><span class="nx-mono">{{ consoleBound?.wan_iface || '暂未绑定' }}</span></div>
          <div><span class="k">WAN1 模式</span><span>{{ wanModeLabel(consoleBound?.wan_mode) }}</span></div>
        </div>
        <div class="nx-console-tip">
          本地控制台已完成的网口绑定与外网设置将自动保留，无需重复配置；下方只需设置管理员账号即可完成初始化。
        </div>
      </div>

      <el-alert
        v-else
        type="info"
        :closable="false"
        style="margin-bottom: 16px"
        title="初始化完成后将保存超级管理员账号与初始管理网段（默认 https://10.10.10.1），管理平台仅限局域网 HTTPS 访问。"
      />

      <el-form @submit.prevent="submitInit" label-position="top">
        <el-form-item label="超级管理员账号">
          <el-input v-model="form.admin_username" placeholder="例如 admin" autocomplete="username" />
        </el-form-item>
        <el-form-item label="超级管理员密码（至少 12 位，禁止弱密码）">
          <el-input v-model="form.admin_password" type="password" show-password placeholder="请输入高强度密码" autocomplete="new-password" />
        </el-form-item>
        <el-form-item label="确认密码">
          <el-input v-model="confirmPassword" type="password" show-password placeholder="请再次输入密码" autocomplete="new-password" />
        </el-form-item>

        <template v-if="!hasConsoleBinding || showAdvancedNet">
          <el-form-item label="管理 LAN 网段（CIDR）">
            <el-input v-model="form.lan_prefix" placeholder="10.10.10.1/24" />
          </el-form-item>
          <el-form-item label="管理 LAN 绑定网口（未选网口保持静默）" v-if="interfaces.length > 0">
            <el-checkbox-group v-model="form.bound_ports">
              <el-checkbox v-for="iface in interfaces" :key="iface" :value="iface">{{ iface }}</el-checkbox>
            </el-checkbox-group>
          </el-form-item>
        </template>

        <el-alert v-if="errMsg" :title="errMsg" type="error" :closable="false" style="margin-bottom: 12px" />
        <el-button type="primary" native-type="submit" :loading="submitting" style="width: 100%; height: 38px">
          完成初始化并进入管理平台
        </el-button>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { apiRequest, type SessionInfo } from './api'

export interface ConsoleBoundInfo {
  lan_iface?: string
  wan_iface?: string
  lan_cidr?: string
  wan_mode?: string
  updated_at?: string
}

const props = defineProps<{
  defaultLan: string
  interfaces: string[]
  consoleBound?: ConsoleBoundInfo | null
}>()

const emit = defineEmits<{
  (e: 'initialized', session: SessionInfo): void
}>()

const hasConsoleBinding = computed(() =>
  Boolean(props.consoleBound && (props.consoleBound.lan_iface || props.consoleBound.wan_iface || props.consoleBound.lan_cidr))
)
const showAdvancedNet = ref(false)

const form = reactive({
  admin_username: 'admin',
  admin_password: '',
  lan_prefix: props.consoleBound?.lan_cidr || props.defaultLan || '10.10.10.1/24',
  bound_ports: props.consoleBound?.lan_iface ? [props.consoleBound.lan_iface] : ([] as string[]),
})
const confirmPassword = ref('')
const submitting = ref(false)
const errMsg = ref('')

watch(
  () => [props.defaultLan, props.consoleBound] as const,
  ([lan, cb]) => {
    form.lan_prefix = cb?.lan_cidr || lan || '10.10.10.1/24'
    if (cb?.lan_iface && form.bound_ports.length === 0) {
      form.bound_ports = [cb.lan_iface]
    }
  },
  { immediate: true }
)

function wanModeLabel(mode?: string): string {
  if (!mode || mode === 'dhcp') return 'DHCP 自动获取'
  if (mode === 'pppoe') return 'PPPoE 拨号'
  if (mode === 'static') return '静态 IPv4'
  return mode
}

async function submitInit() {
  errMsg.value = ''
  if (!form.admin_username.trim()) {
    errMsg.value = '请输入管理员账号'
    return
  }
  if (form.admin_password.length < 12) {
    errMsg.value = '管理员密码至少需要 12 位字符'
    return
  }
  if (form.admin_password !== confirmPassword.value) {
    errMsg.value = '两次输入的密码不一致'
    return
  }
  submitting.value = true
  try {
    const payload: Record<string, any> = {
      admin_username: form.admin_username.trim(),
      admin_password: form.admin_password,
      all_physical_ports: props.interfaces,
    }
    // When console binding exists and user did not manually override network fields,
    // send empty network override so backend seamlessly inherits console_bound LAN + WAN.
    if (!hasConsoleBinding.value || showAdvancedNet.value) {
      payload.lan_prefix = form.lan_prefix.trim() || '10.10.10.1/24'
      payload.bound_ports = form.bound_ports
    }
    const resp = await apiRequest<SessionInfo & { initialized: boolean }>('/api/v1/init/apply', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    emit('initialized', {
      username: resp.username,
      role: resp.role,
      csrf_token: resp.csrf_token,
    })
  } catch (e: any) {
    errMsg.value = e?.message || '初始化失败'
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.nx-init-shell {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 100vh;
  padding: 20px;
  background: linear-gradient(180deg, #eef3fa 0%, #f3f6fa 100%);
}

.nx-init-card {
  width: 100%;
  max-width: 500px;
  background: var(--nx-white);
  border: 1px solid var(--nx-border);
  border-radius: 10px;
  padding: 26px 28px 24px;
  box-shadow: 0 8px 24px rgba(23, 43, 67, 0.06);
}

.nx-init-head {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 18px;
}

.nx-init-logo {
  width: 36px;
  height: 36px;
  border-radius: 8px;
  background: var(--nx-blue);
  color: #fff;
  display: grid;
  place-items: center;
  flex: none;
}

.nx-init-head h2 {
  margin: 0;
  font-size: 19px;
  font-weight: 700;
  color: var(--nx-ink);
}

.nx-init-sub {
  margin: 3px 0 0;
  color: var(--nx-muted);
  font-size: 12px;
}

.nx-console-box {
  background: #f5f9ff;
  border: 1px solid #d4e3fb;
  border-radius: 8px;
  padding: 12px 14px;
  margin-bottom: 16px;
}

.nx-console-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 10px;
}

.nx-link-btn {
  border: 0;
  background: transparent;
  color: var(--nx-blue);
  font-size: 12px;
  cursor: pointer;
  padding: 2px 4px;
}

.nx-console-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px 12px;
  font-size: 13px;
}

.nx-console-grid .k {
  color: var(--nx-muted);
  margin-right: 6px;
}

.nx-console-tip {
  margin-top: 8px;
  font-size: 12px;
  color: #40556f;
  line-height: 1.45;
}
</style>
