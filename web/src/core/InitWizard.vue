<template>
  <div class="init-shell">
    <el-card class="init-card">
      <h2>Nexvia 首次初始化向导 (SYS-07)</h2>
      <p class="sub">
        离线基础路由初始化 · 无默认密码 · 所有可选组件（Omnia/Docker 等）默认不安装
      </p>
      <el-alert
        type="info"
        :closable="false"
        style="margin-bottom: 16px"
        title="初始化完成后将持久化超级管理员账号与初始管理网段配置，仅限局域网 HTTPS 管理访问。"
      />
      <el-form @submit.prevent="submitInit" label-position="top">
        <el-form-item label="超级管理员账号">
          <el-input v-model="form.admin_username" placeholder="例如 admin" autocomplete="username" />
        </el-form-item>
        <el-form-item label="超级管理员密码（至少 12 位，禁止弱密码）">
          <el-input v-model="form.admin_password" type="password" show-password autocomplete="new-password" />
        </el-form-item>
        <el-form-item label="确认密码">
          <el-input v-model="confirmPassword" type="password" show-password autocomplete="new-password" />
        </el-form-item>
        <el-form-item label="默认管理 LAN 网段（CIDR）">
          <el-input v-model="form.lan_prefix" placeholder="10.10.10.1/24" />
        </el-form-item>
        <el-form-item label="当前检测到的物理/逻辑接口（未绑定接口保持静默）" v-if="interfaces.length > 0">
          <el-checkbox-group v-model="form.bound_ports">
            <el-checkbox v-for="iface in interfaces" :key="iface" :value="iface">{{ iface }}</el-checkbox>
          </el-checkbox-group>
        </el-form-item>
        <el-alert v-if="errMsg" :title="errMsg" type="error" :closable="false" style="margin-bottom: 12px" />
        <el-button type="primary" native-type="submit" :loading="submitting" style="width: 100%">
          完成初始化并进入管理平台
        </el-button>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { apiRequest, type SessionInfo } from './api'

const props = defineProps<{
  defaultLan: string
  interfaces: string[]
}>()

const emit = defineEmits<{
  (e: 'initialized', session: SessionInfo): void
}>()

const form = reactive({
  admin_username: 'admin',
  admin_password: '',
  lan_prefix: props.defaultLan || '10.10.10.1/24',
  bound_ports: [] as string[],
})
const confirmPassword = ref('')
const submitting = ref(false)
const errMsg = ref('')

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
    const resp = await apiRequest<SessionInfo & { initialized: boolean }>('/api/v1/init/apply', {
      method: 'POST',
      body: JSON.stringify({
        admin_username: form.admin_username.trim(),
        admin_password: form.admin_password,
        lan_prefix: form.lan_prefix.trim() || '10.10.10.1/24',
        bound_ports: form.bound_ports,
        all_physical_ports: props.interfaces,
      }),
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
.init-shell { display: flex; justify-content: center; align-items: center; min-height: 100vh; padding: 16px; }
.init-card { width: 100%; max-width: 480px; }
.sub { color: #64748b; font-size: 13px; margin-top: 0; }
</style>
