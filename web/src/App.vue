<template>
  <div class="nexvia-root">
    <div v-if="!session" class="login-shell">
      <el-card class="login-card">
        <h2>Nexvia 软路由管理平台</h2>
        <p class="sub">Debian 13 自治底座 · 零外部 CDN · 本地离线管理</p>
        <el-form @submit.prevent="doLogin" label-position="top">
          <el-form-item label="管理员账号">
            <el-input v-model="loginForm.username" autocomplete="username" />
          </el-form-item>
          <el-form-item label="密码">
            <el-input v-model="loginForm.password" type="password" show-password autocomplete="current-password" />
          </el-form-item>
          <el-alert v-if="loginErr" :title="loginErr" type="error" :closable="false" style="margin-bottom: 12px" />
          <el-button type="primary" native-type="submit" :loading="loading" style="width: 100%">登录</el-button>
        </el-form>
      </el-card>
    </div>

    <el-container v-else class="app-shell">
      <el-aside width="240px" class="sidebar">
        <div class="brand">Nexvia</div>
        <el-menu :default-active="activeId" @select="onSelect" background-color="#141820" text-color="#cbd5e1" active-text-color="#38bdf8">
          <el-sub-menu v-for="g in NAV_GROUPS" :key="g.code" :index="g.code">
            <template #title>{{ g.code }} · {{ g.title }}</template>
            <el-menu-item v-for="item in g.items" :key="item.id" :index="item.id" :disabled="item.owner === 'reserved'">
              {{ item.id }} {{ item.label }}
            </el-menu-item>
          </el-sub-menu>
        </el-menu>
      </el-aside>

      <el-container>
        <el-header class="topbar">
          <div>
            <strong>{{ activeTitle }}</strong>
            <el-tag size="small" style="margin-left: 8px">Contract {{ overview?.contract_version || '1.0.0' }}</el-tag>
          </div>
          <div style="display: flex; gap: 12px; align-items: center;">
            <el-tag type="success">{{ session.username }} ({{ session.role }})</el-tag>
            <el-button size="small" @click="doLogout">退出</el-button>
          </div>
        </el-header>

        <el-main>
          <OmniaMount
            v-if="activeId.startsWith('PRO-')"
            :active-id="activeId"
            :installed="Boolean(overview?.omnia_installed)"
            :contract-version="overview?.contract_version || '1.0.0'"
          />
          <el-card v-else shadow="never">
            <template #header>{{ activeTitle }}</template>
            <el-descriptions :column="2" border v-if="overview">
              <el-descriptions-item label="主机名">{{ overview.hostname }}</el-descriptions-item>
              <el-descriptions-item label="API 版本">{{ overview.api_version }}</el-descriptions-item>
              <el-descriptions-item label="Go 运行时">{{ overview.go_version }}</el-descriptions-item>
              <el-descriptions-item label="Omnia 状态">{{ overview.omnia_installed ? '已安装' : '未安装 (可选)' }}</el-descriptions-item>
              <el-descriptions-item label="备份密钥状态">{{ overview.backup_key_hint }}</el-descriptions-item>
              <el-descriptions-item label="当前角色">{{ session.role }}</el-descriptions-item>
            </el-descriptions>
          </el-card>
        </el-main>
      </el-container>
    </el-container>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { NAV_GROUPS } from './core/nav'
import { apiRequest, setCSRFToken, type SessionInfo } from './core/api'
import OmniaMount from './modules/omnia/OmniaMount.vue'

const session = ref<SessionInfo | null>(null)
const overview = ref<Record<string, any> | null>(null)
const activeId = ref('OVW-01')
const loading = ref(false)
const loginErr = ref('')
const loginForm = reactive({ username: '', password: '' })

const activeTitle = computed(() => {
  for (const g of NAV_GROUPS) {
    const found = g.items.find((i) => i.id === activeId.value)
    if (found) return `${found.id} · ${found.label}`
  }
  return activeId.value
})

function onSelect(id: string) {
  activeId.value = id
}

async function loadOverview() {
  overview.value = await apiRequest<Record<string, any>>('/api/v1/overview')
}

async function doLogin() {
  loading.value = true
  loginErr.value = ''
  try {
    const s = await apiRequest<SessionInfo>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify(loginForm),
    })
    session.value = s
    setCSRFToken(s.csrf_token)
    await loadOverview()
  } catch (e: any) {
    loginErr.value = e?.message || '登录失败'
  } finally {
    loading.value = false
  }
}

async function doLogout() {
  try {
    await apiRequest('/api/v1/auth/logout', { method: 'POST' })
  } finally {
    session.value = null
    setCSRFToken('')
  }
}

onMounted(async () => {
  try {
    const me = await apiRequest<SessionInfo>('/api/v1/auth/me')
    session.value = me
    setCSRFToken(me.csrf_token)
    await loadOverview()
  } catch {
    session.value = null
  }
})
</script>

<style scoped>
.nexvia-root { min-height: 100vh; background: #f1f5f9; font-family: system-ui, -apple-system, sans-serif; }
.login-shell { display: flex; justify-content: center; align-items: center; min-height: 100vh; padding: 16px; }
.login-card { width: 100%; max-width: 380px; }
.sub { color: #64748b; font-size: 13px; margin-top: 0; }
.app-shell { min-height: 100vh; }
.sidebar { background: #141820; color: #fff; overflow-y: auto; max-height: 100vh; }
.brand { padding: 16px 20px; font-size: 18px; font-weight: 700; color: #38bdf8; border-bottom: 1px solid #1e293b; }
.topbar { background: #fff; border-bottom: 1px solid #e2e8f0; display: flex; align-items: center; justify-content: space-between; }
</style>
