<template>
  <div class="nexvia-root">
    <div v-if="bootLoading" class="login-shell">
      <el-card class="login-card">正在检测系统初始化与会话状态...</el-card>
    </div>

    <InitWizard
      v-else-if="!initialized"
      :default-lan="initDefaultLan"
      :interfaces="initInterfaces"
      @initialized="onInitialized"
    />

    <div v-else-if="!session" class="login-shell">
      <el-card class="login-card">
        <h2>Nexvia 软路由管理平台</h2>
        <p class="sub">Debian 13 自治底座 · 零外部 CDN · 本地离线 HTTPS 管理</p>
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
            <el-tag size="small" :type="overview?.ctl_connected ? 'success' : 'danger'" style="margin-left: 8px">
              {{ overview?.ctl_connected ? 'nexvia-ctl 已连接' : 'nexvia-ctl 未连接' }}
            </el-tag>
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
            :role="session.role"
          />
          <OverviewPanel
            v-else-if="activeId.startsWith('OVW-')"
            :active-id="activeId"
          />
          <ObjectsPanel
            v-else-if="activeId.startsWith('OBJ-')"
            :active-id="activeId"
            :readonly="session.role === 'readonly'"
          />
          <SystemCorePanel
            v-else-if="R2_SYS_MENU_IDS.includes(activeId)"
            :active-id="activeId"
            :role="session.role"
          />
          <MonitoringPanel
            v-else-if="activeId.startsWith('MON-')"
            :active-id="activeId"
          />
          <DiagnosticsPanel
            v-else-if="activeId.startsWith('DIA-') || activeId === 'DNS-07'"
            :active-id="activeId"
            :role="session.role"
          />
          <LogsAlertsPanel
            v-else-if="activeId.startsWith('LOG-')"
            :active-id="activeId"
            :role="session.role"
          />
          <SystemOpsPanel
            v-else-if="R3_SYS_MENU_IDS.includes(activeId)"
            :active-id="activeId"
            :role="session.role"
          />
          <BaseRoutingPanel
            v-else-if="R1B_MENU_IDS.includes(activeId)"
            :active-id="activeId"
            :readonly="session.role === 'readonly'"
          />
          <FullBaseNetworkPanel
            v-else-if="R1C_MENU_IDS.includes(activeId)"
            :active-id="activeId"
            :readonly="session.role === 'readonly'"
          />
          <PolicyControlPanel
            v-else-if="R4_POL_MENU_IDS.includes(activeId)"
            :active-id="activeId"
            :readonly="session.role === 'readonly'"
          />
          <ComponentsExtPanel
            v-else-if="R4_COMP_MENU_IDS.includes(activeId)"
            :active-id="activeId"
            :role="session.role"
          />
          <el-card v-else-if="activeId === 'SYS-07'" shadow="never">
            <template #header>SYS-07 · 初始化向导（当前系统已完成首次初始化）</template>
            <el-descriptions :column="2" border size="small">
              <el-descriptions-item label="初始化状态"><el-tag type="success" size="small">已完成</el-tag></el-descriptions-item>
              <el-descriptions-item label="管理 LAN 网段">{{ overview?.lan_prefix || initDefaultLan }}</el-descriptions-item>
              <el-descriptions-item label="控制面状态">{{ overview?.ctl_connected ? '已连接' : '未连接' }}</el-descriptions-item>
              <el-descriptions-item label="当前管理员">{{ session.username }} ({{ session.role }})</el-descriptions-item>
            </el-descriptions>
          </el-card>
          <el-card v-else shadow="never">
            <template #header>{{ activeTitle }}</template>
            <el-alert
              type="info"
              :closable="false"
              title="该菜单为首版规划预留项（EXT-04 远程组网 / EXT-05 简单流控）"
              description="按 V0.75 产品需求与 91 项追溯矩阵，该项首版不实现。"
            />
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
import InitWizard from './core/InitWizard.vue'
import OverviewPanel from './core/OverviewPanel.vue'
import ObjectsPanel from './core/ObjectsPanel.vue'
import SystemCorePanel from './core/SystemCorePanel.vue'
import MonitoringPanel from './core/MonitoringPanel.vue'
import DiagnosticsPanel from './core/DiagnosticsPanel.vue'
import LogsAlertsPanel from './core/LogsAlertsPanel.vue'
import SystemOpsPanel from './core/SystemOpsPanel.vue'
import BaseRoutingPanel from './core/BaseRoutingPanel.vue'
import FullBaseNetworkPanel from './core/FullBaseNetworkPanel.vue'
import PolicyControlPanel from './core/PolicyControlPanel.vue'
import ComponentsExtPanel from './core/ComponentsExtPanel.vue'
import OmniaMount from './modules/omnia/OmniaMount.vue'

const R1B_MENU_IDS = ['NET-01', 'NET-02', 'NET-03', 'NET-05', 'SEC-01', 'SEC-03', 'DNS-01', 'DNS-03', 'DNS-05']
const R1C_MENU_IDS = ['NET-04', 'NET-06', 'NET-07', 'NET-08', 'POL-02', 'POL-03', 'SEC-02', 'SEC-04', 'SEC-05', 'SEC-06', 'SEC-07', 'DNS-04', 'DNS-06']
const R2_SYS_MENU_IDS = ['SYS-01', 'SYS-02', 'SYS-09', 'SYS-11']
const R3_SYS_MENU_IDS = ['SYS-05', 'SYS-06', 'SYS-08', 'SYS-10']
const R4_POL_MENU_IDS = ['POL-01', 'POL-04', 'POL-05', 'POL-06']
const R4_COMP_MENU_IDS = ['SYS-03', 'SYS-04', 'DNS-02', 'EXT-01', 'EXT-02', 'EXT-03']

const bootLoading = ref(true)
const initialized = ref(true)
const initDefaultLan = ref('10.10.10.1/24')
const initInterfaces = ref<string[]>([])

const session = ref<SessionInfo | null>(null)
const overview = ref<Record<string, any> | null>(null)
const runtimeState = ref<Record<string, any> | null>(null)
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

async function loadDashboard() {
  overview.value = await apiRequest<Record<string, any>>('/api/v1/overview')
  try {
    runtimeState.value = await apiRequest<Record<string, any>>('/api/v1/runtime/status')
  } catch {
    runtimeState.value = null
  }
}

async function onInitialized(s: SessionInfo) {
  initialized.value = true
  session.value = s
  setCSRFToken(s.csrf_token)
  await loadDashboard()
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
    await loadDashboard()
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
    const st = await apiRequest<{ initialized: boolean; default_lan: string; interfaces: string[] }>('/api/v1/init/status')
    initialized.value = st.initialized
    initDefaultLan.value = st.default_lan || '10.10.10.1/24'
    initInterfaces.value = st.interfaces || []
    if (st.initialized) {
      try {
        const me = await apiRequest<SessionInfo>('/api/v1/auth/me')
        session.value = me
        setCSRFToken(me.csrf_token)
        await loadDashboard()
      } catch {
        session.value = null
      }
    }
  } finally {
    bootLoading.value = false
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
.topbar { background: #fff; border-bottom: 1px solid #e2e8f0; display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px; }
@media (max-width: 768px) {
  .app-shell { flex-direction: column; }
  .sidebar { width: 100% !important; max-height: 220px; }
  .topbar { height: auto !important; padding: 8px 12px; }
}
</style>
