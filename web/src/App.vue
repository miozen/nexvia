<template>
  <div class="nx-root" :class="{ 'is-collapsed': sidebarCollapsed, 'mobile-open': mobileNavOpen }">
    <GlobalToast />
    <div v-if="bootLoading" class="nx-auth-shell">
      <div class="nx-auth-card" style="text-align: center; padding: 36px 24px">
        <div class="nx-logo-mark" style="margin: 0 auto 14px">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
            <rect x="3" y="11" width="18" height="8" rx="2" />
            <path d="M7 11V6m10 5V6M7 15h1m3 0h1m3 0h2" />
          </svg>
        </div>
        <div style="font-weight: 600; margin-bottom: 6px">NexVia 软路由管理平台</div>
        <div style="color: var(--nx-muted); font-size: 13px">正在检测系统初始化与会话状态...</div>
      </div>
    </div>

    <InitWizard
      v-else-if="!initialized"
      :default-lan="initDefaultLan"
      :interfaces="initInterfaces"
      :console-bound="initConsoleBound"
      @initialized="onInitialized"
    />

    <div v-else-if="!session" class="nx-auth-shell">
      <div class="nx-auth-card">
        <div class="nx-auth-brand">
          <div class="nx-logo-mark">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <rect x="3" y="11" width="18" height="8" rx="2" />
              <path d="M7 11V6m10 5V6M7 15h1m3 0h1m3 0h2" />
            </svg>
          </div>
          <div>
            <h1 class="nx-auth-title">NexVia</h1>
            <div class="nx-auth-sub">Debian 自治软路由管理平台</div>
          </div>
        </div>
        <el-form @submit.prevent="doLogin" label-position="top">
          <el-form-item label="管理员账号">
            <el-input v-model="loginForm.username" placeholder="请输入管理员账号" autocomplete="username" />
          </el-form-item>
          <el-form-item label="密码">
            <el-input v-model="loginForm.password" type="password" show-password placeholder="请输入密码" autocomplete="current-password" />
          </el-form-item>
          <el-form-item label="两步验证码（已启用时填写）">
            <el-input v-model="loginForm.totp_code" placeholder="验证码或一次性恢复码" autocomplete="one-time-code" type="password" show-password />
          </el-form-item>
          <el-alert v-if="loginErr" :title="loginErr" type="error" :closable="false" style="margin-bottom: 14px" />
          <el-button type="primary" native-type="submit" :loading="loading" style="width: 100%; height: 38px">登录管理平台</el-button>
        </el-form>
        <div class="nx-auth-foot">本地局域网 HTTPS 安全管理 · 无默认密码</div>
      </div>
    </div>

    <template v-else>
      <header class="nx-topbar">
        <div class="nx-brand">
          <div class="nx-logo-mark">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <rect x="3" y="11" width="18" height="8" rx="2" />
              <path d="M7 11V6m10 5V6M7 15h1m3 0h1m3 0h2" />
            </svg>
          </div>
          <span class="nx-brand-name">NexVia</span>
        </div>
        <button class="nx-icon-btn" type="button" aria-label="折叠或展开导航" title="折叠导航" @click="toggleSidebar">
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M4 7h16M4 12h16M4 17h16" />
          </svg>
        </button>
        <div class="nx-topbar-crumb">
          <span>{{ activeGroupTitle }}</span>
          <template v-if="activeItemTitle">
            <span class="nx-crumb-sep">/</span>
            <strong>{{ activeItemTitle }}</strong>
          </template>
        </div>
        <div class="nx-spacer" />
        <StatusBadge
          class="nx-hide-xs"
          :tone="overview?.ctl_connected ? 'ok' : 'err'"
          :label="overview?.ctl_connected ? '系统服务正常' : '控制服务未就绪'"
        />
        <button class="nx-top-link nx-task-btn" type="button" @click="taskStore.drawerOpen = true">
          <span>任务</span>
          <span v-if="runningTaskCount > 0" class="nx-task-badge">{{ runningTaskCount }}</span>
        </button>
        <button class="nx-top-link nx-hide-xs" type="button" @click="onSelect('LOG-05')">告警</button>
        <span class="nx-top-sep nx-hide-xs" />
        <span class="nx-user-pill">
          <span class="nx-user-dot" />
          <span>{{ session.username }}</span>
          <span class="nx-role-label">{{ roleLabel(session.role) }}</span>
        </span>
        <button class="nx-logout-btn" type="button" @click="doLogout">退出</button>
      </header>

      <div v-if="mobileNavOpen" class="nx-mobile-mask" @click="mobileNavOpen = false" />

      <aside class="nx-sidebar" aria-label="主导航">
        <div class="nx-sidebar-scroll">
          <template v-for="sec in NAV_SECTIONS" :key="sec">
            <div class="nx-sec-label">{{ sec }}</div>
            <template v-for="g in groupsBySection(sec)" :key="g.code">
              <button
                type="button"
                class="nx-nav-main"
                :class="{ active: isGroupActive(g) }"
                :title="g.title"
                @click="onGroupClick(g)"
              >
                <svg class="nx-nav-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" v-html="g.iconPath" />
                <span class="nx-nav-text">{{ g.title }}</span>
                <span v-if="g.items.length > 0" class="nx-nav-arrow">
                  {{ expandedGroup === g.code ? '⌄' : '›' }}
                </span>
              </button>
              <div v-if="g.items.length > 0 && expandedGroup === g.code && (!sidebarCollapsed || mobileNavOpen)" class="nx-sub-list">
                <button
                  v-for="item in g.items"
                  :key="item.id"
                  type="button"
                  class="nx-nav-sub"
                  :class="{ active: activeId === item.id }"
                  @click="onSelect(item.id)"
                >
                  {{ item.label }}
                </button>
              </div>
            </template>
          </template>
        </div>
        <div class="nx-sidebar-foot">
          <div>Debian Stable · amd64</div>
          <div class="nx-foot-sub">独立基础路由底座</div>
        </div>
      </aside>

      <main class="nx-main">
        <NexProxyMount
          v-if="activeId.startsWith('PRO-')"
          :active-id="activeId"
          :installed="Boolean(overview?.omnia_installed)"
          :display-name="omniaDisplayName"
          :contract-version="overview?.contract_version || '1.0.0'"
          :role="session.role"
          @navigate="onSelect"
        />
        <OverviewPanel
          v-else-if="activeId === 'OVW' || activeId.startsWith('OVW-')"
          @navigate="onSelect"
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
          @navigate="onSelect"
        />
        <FullBaseNetworkPanel
          v-else-if="R1C_MENU_IDS.includes(activeId)"
          :active-id="activeId"
          :readonly="session.role === 'readonly'"
        @navigate="onSelect"
        />
        <DynamicAppPanel
          v-else-if="activeId === 'EXT' || activeId.startsWith('APP:')"
          :entry="activeDynamicEntry"
          :role="session.role"
          :readonly="session.role === 'readonly'"
          @navigate="onSelect"
        />
        <PolicyControlPanel
          v-else-if="R4_POL_MENU_IDS.includes(activeId)"
          :active-id="activeId"
          :readonly="session.role === 'readonly'"
          @navigate="onSelect"
        />
        <ComponentsExtPanel
          v-else-if="R4_COMP_MENU_IDS.includes(activeId)"
          :active-id="activeId"
          :role="session.role"
          @navigate="onSelect"
        />
        <div v-else-if="activeId === 'SYS-07'">
          <div class="nx-pagehead">
            <div>
              <h1>安装与初始化</h1>
              <div class="nx-pagehead-sub">查看 Debian Stable 底座初始化状态与常用后续配置入口（初装默认无可选组件、仅局域网 HTTPS 管理）。</div>
            </div>
          </div>
          <el-card shadow="never" style="margin-bottom: 14px">
            <template #header>基础系统初始化摘要</template>
            <el-descriptions :column="2" border size="small">
              <el-descriptions-item label="初始化状态">
                <StatusBadge tone="ok" label="已完成首次初始化" />
              </el-descriptions-item>
              <el-descriptions-item label="系统底座">
                <span class="nx-mono">Debian Stable (amd64) · 自治底座</span>
              </el-descriptions-item>
              <el-descriptions-item label="管理 LAN 网段">
                <span class="nx-mono">{{ overview?.lan_prefix || initDefaultLan }}</span>
              </el-descriptions-item>
              <el-descriptions-item label="系统控制守护进程">
                <StatusBadge :tone="overview?.ctl_connected ? 'ok' : 'err'" :label="overview?.ctl_connected ? '正常' : '未就绪'" />
              </el-descriptions-item>
              <el-descriptions-item label="当前管理员">
                {{ session.username }}（{{ roleLabel(session.role) }}）
              </el-descriptions-item>
              <el-descriptions-item label="安全边界">
                <span>WAN 管理默认关闭 · SSH 默认关闭 · 可选组件默认未安装</span>
              </el-descriptions-item>
            </el-descriptions>
          </el-card>
          <el-card shadow="never">
            <template #header>初始化后常用配置直达</template>
            <div style="display: flex; gap: 10px; flex-wrap: wrap">
              <el-button size="small" plain @click="onSelect('NET-02')">外网设置</el-button>
              <el-button size="small" plain @click="onSelect('NET-05')">DHCP 服务</el-button>
              <el-button size="small" plain @click="onSelect('SYS-05')">Debian 软件源及更新</el-button>
              <el-button size="small" plain @click="onSelect('SYS-08')">创建首次加密备份</el-button>
              <el-button size="small" plain @click="onSelect('SYS-09')">管理账号及 SSH 安全</el-button>
            </div>
          </el-card>
        </div>
      </main>

      <el-drawer
        v-model="taskStore.drawerOpen"
        title="后台任务中心"
        size="min(460px, 100vw)"
        destroy-on-close
      >
        <div class="nx-table-toolbar">
          <div class="nx-table-toolbar-left">
            <span style="font-size: 12px; color: var(--nx-muted)">仅追踪真实后端异步任务，刷新页面后自动重查状态</span>
          </div>
          <div class="nx-table-toolbar-right">
            <el-button size="small" @click="refreshBackendTasks()">刷新</el-button>
            <el-button size="small" @click="clearFinishedTasks">清理已结束</el-button>
          </div>
        </div>
        <div v-if="taskStore.items.length === 0" class="nx-empty-task">
          当前暂无进行中或近期后台任务
        </div>
        <div v-else class="nx-task-list">
          <div v-for="t in taskStore.items" :key="t.id" class="nx-task-item">
            <div class="nx-task-head">
              <strong>{{ t.title }}</strong>
              <StatusBadge
                :tone="t.status === 'running' ? 'info' : t.status === 'completed' ? 'ok' : t.status === 'failed' ? 'err' : 'neutral'"
                :label="t.status === 'running' ? '执行中' : t.status === 'completed' ? '已完成' : t.status === 'failed' ? '失败' : '已停止'"
              />
            </div>
            <div class="nx-task-summary">{{ t.summary }}</div>
            <div class="nx-task-foot">
              <span class="nx-mono">{{ formatLocalDateTime(t.updatedAt) }}</span>
              <el-button link type="primary" size="small" @click="openTaskTarget(t.routeTarget)">前往查看</el-button>
            </div>
          </div>
        </div>
      </el-drawer>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { NAV_GROUPS, NAV_SECTIONS, type NavGroup } from './core/nav'
import { apiRequest, setCSRFToken, setSessionExpiredHandler, type SessionInfo } from './core/api'
import GlobalToast from './core/GlobalToast.vue'
import StatusBadge from './core/StatusBadge.vue'
import { notifyWarning } from './core/notify'
import { confirmUnsavedLeave } from './core/confirm'
import { isAnyEditorDirty } from './core/composables'
import { hydrateTrackedTasks, refreshBackendTasks, taskStore } from './core/tasks'
import { formatLocalDateTime, setDeviceTimezone } from './core/time'
import InitWizard, { type ConsoleBoundInfo } from './core/InitWizard.vue'
const OverviewPanel = defineAsyncComponent(() => import('./core/OverviewPanel.vue'))
const ObjectsPanel = defineAsyncComponent(() => import('./core/ObjectsPanel.vue'))
const SystemCorePanel = defineAsyncComponent(() => import('./core/SystemCorePanel.vue'))
const MonitoringPanel = defineAsyncComponent(() => import('./core/MonitoringPanel.vue'))
const DiagnosticsPanel = defineAsyncComponent(() => import('./core/DiagnosticsPanel.vue'))
const LogsAlertsPanel = defineAsyncComponent(() => import('./core/LogsAlertsPanel.vue'))
const SystemOpsPanel = defineAsyncComponent(() => import('./core/SystemOpsPanel.vue'))
const BaseRoutingPanel = defineAsyncComponent(() => import('./core/BaseRoutingPanel.vue'))
const FullBaseNetworkPanel = defineAsyncComponent(() => import('./core/FullBaseNetworkPanel.vue'))
const PolicyControlPanel = defineAsyncComponent(() => import('./core/PolicyControlPanel.vue'))
const ComponentsExtPanel = defineAsyncComponent(() => import('./core/ComponentsExtPanel.vue'))
import type { DynamicServiceEntry } from './core/DynamicAppPanel.vue'
const DynamicAppPanel = defineAsyncComponent(() => import('./core/DynamicAppPanel.vue'))
const NexProxyMount = defineAsyncComponent(() => import('./modules/nexproxy/NexProxyMount.vue'))

const R1B_MENU_IDS = ['NET-01', 'NET-02', 'NET-03', 'NET-05', 'SEC-01', 'SEC-03', 'DNS-01', 'DNS-03', 'DNS-05']
const R1C_MENU_IDS = ['NET-04', 'NET-06', 'NET-07', 'NET-08', 'POL-02', 'POL-03', 'SEC-02', 'SEC-04', 'SEC-05', 'SEC-06', 'SEC-07', 'DNS-04', 'DNS-06']
const R2_SYS_MENU_IDS = ['SYS-01', 'SYS-02', 'SYS-09', 'SYS-11']
const R3_SYS_MENU_IDS = ['SYS-05', 'SYS-06', 'SYS-08', 'SYS-10']
const R4_POL_MENU_IDS = ['POL-01', 'POL-04', 'POL-05', 'POL-06']
const R4_COMP_MENU_IDS = ['SYS-03', 'SYS-04', 'EXT-01', 'EXT-02', 'EXT-03']

const bootLoading = ref(true)
const initialized = ref(true)
const initDefaultLan = ref('10.10.10.1/24')
const initInterfaces = ref<string[]>([])
const initConsoleBound = ref<ConsoleBoundInfo | null>(null)

const session = ref<SessionInfo | null>(null)
const overview = ref<Record<string, any> | null>(null)
const dynamicExtensions = ref<DynamicServiceEntry[]>([])
const activeId = ref('OVW')
const expandedGroup = ref('OVW')
const sidebarCollapsed = ref(false)
const mobileNavOpen = ref(false)
const loading = ref(false)
const loginErr = ref('')
const loginForm = reactive({ username: '', password: '', totp_code: '' })

const effectiveNavGroups = computed<NavGroup[]>(() =>
  NAV_GROUPS.map((g) => {
    if (g.code !== 'EXT') return g
    return {
      ...g,
      items: dynamicExtensions.value.map((e) => ({
        id: `APP:${e.app_id}`,
        label: e.display_name,
        owner: 'ext' as const,
      })),
    }
  }),
)

const activeDynamicEntry = computed<DynamicServiceEntry | null>(() => {
  if (!activeId.value.startsWith('APP:')) return null
  const appId = activeId.value.slice(4)
  return dynamicExtensions.value.find((e) => e.app_id === appId) || null
})

function groupsBySection(sec: string): NavGroup[] {
  return effectiveNavGroups.value.filter((g) => g.section === sec)
}

function isGroupActive(g: NavGroup): boolean {
  if (g.code === 'OVW') return activeId.value === 'OVW' || activeId.value.startsWith('OVW-')
  if (g.code === 'EXT') return activeId.value === 'EXT' || activeId.value.startsWith('APP:')
  return activeId.value.startsWith(`${g.code}-`)
}

function roleLabel(role: string): string {
  if (role === 'superadmin') return '超级管理员'
  if (role === 'readonly') return '只读账号'
  return role || '管理员'
}

const activeGroupTitle = computed(() => {
  if (activeId.value === 'OVW' || activeId.value.startsWith('OVW-')) return '系统概览'
  if (activeId.value === 'EXT' || activeId.value.startsWith('APP:')) return '扩展服务'
  const prefix = activeId.value.split('-')[0]
  const g = effectiveNavGroups.value.find((x) => x.code === prefix)
  return g ? g.title : '系统概览'
})

const activeItemTitle = computed(() => {
  if (activeId.value === 'OVW' || activeId.value.startsWith('OVW-') || activeId.value === 'EXT') return ''
  for (const g of effectiveNavGroups.value) {
    const found = g.items.find((i) => i.id === activeId.value)
    if (found) return found.label
  }
  return ''
})

function toggleSidebar() {
  if (window.innerWidth <= 900) {
    mobileNavOpen.value = !mobileNavOpen.value
    return
  }
  sidebarCollapsed.value = !sidebarCollapsed.value
}

const runningTaskCount = computed(() => taskStore.items.filter((t) => t.status === 'running').length)

const omniaDisplayName = computed(() => {
  const comps = overview.value?.components
  if (Array.isArray(comps)) {
    const found = comps.find((c: any) => c.id === 'omnia' || c.id === 'nexproxy')
    if (found?.custom_display_name) return String(found.custom_display_name)
    if (found?.display_name && found.display_name !== 'Omnia') return String(found.display_name)
  }
  return 'NexProxy'
})

function clearFinishedTasks() {
  taskStore.items = taskStore.items.filter((t) => t.status === 'running')
}

function openTaskTarget(routeTarget: string) {
  taskStore.drawerOpen = false
  if (routeTarget) void onSelect(routeTarget)
}

async function guardUnsavedBeforeNavigate(): Promise<boolean> {
  if (!isAnyEditorDirty()) return true
  return await confirmUnsavedLeave()
}

async function onGroupClick(g: NavGroup) {
  if (g.items.length === 0) {
    if (activeId.value !== g.code && !(await guardUnsavedBeforeNavigate())) return
    activeId.value = g.code
    expandedGroup.value = g.code
    mobileNavOpen.value = false
    window.scrollTo({ top: 0 })
    return
  }
  if (sidebarCollapsed.value && window.innerWidth > 900) {
    sidebarCollapsed.value = false
  }
  if (expandedGroup.value === g.code) {
    expandedGroup.value = ''
  } else {
    if (!isGroupActive(g)) {
      if (!(await guardUnsavedBeforeNavigate())) return
      activeId.value = g.items[0].id
      window.scrollTo({ top: 0 })
    }
    expandedGroup.value = g.code
  }
}

async function onSelect(id: string) {
  const normalized = id.startsWith('OVW-') ? 'OVW' : id
  if (normalized !== activeId.value && !(await guardUnsavedBeforeNavigate())) return
  activeId.value = normalized
  expandedGroup.value =
    normalized === 'OVW'
      ? 'OVW'
      : normalized === 'EXT' || normalized.startsWith('APP:')
        ? 'EXT'
        : normalized.split('-')[0]
  mobileNavOpen.value = false
  window.scrollTo({ top: 0 })
}

async function refreshDynamicExtensions() {
  try {
    const entries = await apiRequest<{ extensions?: DynamicServiceEntry[] }>('/api/v1/apps/entries')
    dynamicExtensions.value = Array.isArray(entries?.extensions) ? entries.extensions : []
  } catch {
    dynamicExtensions.value = []
  }
}

async function loadDashboard() {
  overview.value = await apiRequest<Record<string, any>>('/api/v1/overview')
  await refreshDynamicExtensions()
  try {
    const cfg = await apiRequest<{ system?: { timezone?: string } }>('/api/v1/config/base')
    if (cfg?.system?.timezone) setDeviceTimezone(cfg.system.timezone)
  } catch {
    // keep default Asia/Shanghai
  }
}

async function onInitialized(s: SessionInfo) {
  initialized.value = true
  session.value = s
  setCSRFToken(s.csrf_token)
  await loadDashboard()
  hydrateTrackedTasks()
}

async function doLogin() {
  loading.value = true
  loginErr.value = ''
  try {
    const s = await apiRequest<SessionInfo>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify(loginForm),
    })
    loginForm.password = ''
    loginForm.totp_code = ''
    session.value = s
    setCSRFToken(s.csrf_token)
    activeId.value = 'OVW'
    expandedGroup.value = 'OVW'
    await loadDashboard()
    hydrateTrackedTasks()
  } catch (e: any) {
    loginErr.value = e?.message || '登录失败'
  } finally {
    loading.value = false
  }
}

async function doLogout() {
  if (!(await guardUnsavedBeforeNavigate())) return
  try {
    await apiRequest('/api/v1/auth/logout', { method: 'POST' })
  } finally {
    session.value = null
    setCSRFToken('')
  }
}

function onBeforeUnload(e: BeforeUnloadEvent) {
  if (isAnyEditorDirty()) {
    e.preventDefault()
    e.returnValue = ''
  }
}

onMounted(async () => {
  window.addEventListener('nexvia:apps-changed', refreshDynamicExtensions)
  window.addEventListener('beforeunload', onBeforeUnload)
  setSessionExpiredHandler((reason) => {
    if (!session.value) return
    session.value = null
    setCSRFToken('')
    loginErr.value = reason || '登录状态已失效，请重新登录'
    notifyWarning('登录会话已失效', '为保障安全，请重新登录管理平台')
  })
  try {
    const st = await apiRequest<{
      initialized: boolean
      default_lan: string
      interfaces: string[]
      console_bound?: ConsoleBoundInfo
    }>('/api/v1/init/status')
    initialized.value = st.initialized
    initDefaultLan.value = st.default_lan || '10.10.10.1/24'
    initInterfaces.value = st.interfaces || []
    initConsoleBound.value = st.console_bound || null
    if (st.initialized) {
      try {
        const me = await apiRequest<SessionInfo>('/api/v1/auth/me')
        session.value = me
        setCSRFToken(me.csrf_token)
        await loadDashboard()
        hydrateTrackedTasks()
      } catch {
        session.value = null
      }
    }
  } finally {
    bootLoading.value = false
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('beforeunload', onBeforeUnload)
  window.removeEventListener('nexvia:apps-changed', refreshDynamicExtensions)
  setSessionExpiredHandler(null)
})
</script>

<style scoped>
.nx-root {
  min-height: 100vh;
  background: var(--nx-bg);
  color: var(--nx-ink);
}

.nx-auth-shell {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 100vh;
  padding: 20px;
  background: linear-gradient(180deg, #eef3fa 0%, #f3f6fa 100%);
}

.nx-auth-card {
  width: 100%;
  max-width: 400px;
  background: var(--nx-white);
  border: 1px solid var(--nx-border);
  border-radius: 10px;
  padding: 28px 28px 22px;
  box-shadow: 0 8px 24px rgba(23, 43, 67, 0.06);
}

.nx-auth-brand {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 22px;
}

.nx-auth-title {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
  color: var(--nx-ink);
}

.nx-auth-sub {
  font-size: 12px;
  color: var(--nx-muted);
  margin-top: 2px;
}

.nx-auth-foot {
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px solid #edf2f7;
  text-align: center;
  font-size: 12px;
  color: var(--nx-muted);
}

.nx-logo-mark {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  background: var(--nx-blue);
  color: #ffffff;
  display: grid;
  place-items: center;
  flex: none;
}

.nx-topbar {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  height: var(--nx-top-h);
  z-index: 20;
  background: var(--nx-white);
  border-bottom: 1px solid var(--nx-border);
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0 18px;
}

.nx-brand {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 160px;
}

.nx-brand-name {
  font-size: 16px;
  font-weight: 700;
  letter-spacing: 0.01em;
}

.nx-icon-btn {
  border: 1px solid var(--nx-border);
  background: var(--nx-white);
  color: var(--nx-ink);
  width: 34px;
  height: 34px;
  border-radius: 6px;
  display: grid;
  place-items: center;
  cursor: pointer;
}

.nx-icon-btn:hover {
  background: #eef4fc;
}

.nx-topbar-crumb {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--nx-muted);
}

.nx-topbar-crumb strong {
  color: var(--nx-ink);
  font-weight: 600;
}

.nx-crumb-sep {
  color: #9fb0c3;
}

.nx-spacer {
  flex: 1;
}

.nx-top-link {
  border: 0;
  background: transparent;
  color: var(--nx-blue);
  font-size: 13px;
  padding: 4px 8px;
  border-radius: 5px;
  cursor: pointer;
}

.nx-top-link:hover {
  background: var(--nx-blue-soft);
}

.nx-task-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.nx-task-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  border-radius: 999px;
  background: #2563eb;
  color: #ffffff;
  font-size: 11px;
  font-weight: 600;
}

.nx-empty-task {
  padding: 32px 16px;
  text-align: center;
  color: var(--nx-muted);
  font-size: 13px;
}

.nx-task-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.nx-task-item {
  border: 1px solid var(--nx-border);
  border-radius: 8px;
  padding: 12px;
  background: #fafcff;
}

.nx-task-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 13px;
}

.nx-task-summary {
  margin-top: 6px;
  font-size: 12px;
  color: var(--nx-muted);
  word-break: break-word;
}

.nx-task-foot {
  margin-top: 8px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 11px;
  color: var(--nx-muted);
}

.nx-top-sep {
  width: 1px;
  height: 22px;
  background: var(--nx-border);
}

.nx-user-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: var(--nx-ink);
}

.nx-user-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--nx-green);
}

.nx-role-label {
  font-size: 11px;
  color: var(--nx-muted);
  background: #eef2f7;
  padding: 2px 6px;
  border-radius: 4px;
}

.nx-logout-btn {
  border: 1px solid var(--nx-border);
  background: var(--nx-white);
  color: var(--nx-ink);
  padding: 5px 11px;
  border-radius: 6px;
  font-size: 12px;
  cursor: pointer;
}

.nx-logout-btn:hover {
  background: #eef4fc;
}

.nx-sidebar {
  position: fixed;
  top: var(--nx-top-h);
  left: 0;
  bottom: 0;
  width: var(--nx-nav-w);
  background: var(--nx-white);
  border-right: 1px solid var(--nx-border);
  display: flex;
  flex-direction: column;
  z-index: 15;
  transition: width 0.16s ease;
}

.nx-sidebar-scroll {
  flex: 1;
  overflow-y: auto;
  padding: 10px 10px 14px;
}

.nx-sec-label {
  font-size: 11px;
  color: #8191a3;
  margin: 14px 10px 6px;
  letter-spacing: 0.06em;
}

.nx-sec-label:first-child {
  margin-top: 4px;
}

.nx-nav-main {
  width: 100%;
  border: 0;
  background: transparent;
  color: #40556f;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 9px 10px;
  border-radius: 6px;
  min-height: 38px;
  font-size: 14px;
  text-align: left;
  cursor: pointer;
}

.nx-nav-main:hover {
  background: #f4f7fb;
}

.nx-nav-main.active {
  background: var(--nx-blue-soft);
  color: #1e55c4;
  font-weight: 600;
}

.nx-nav-ico {
  width: 18px;
  height: 18px;
  flex: none;
}

.nx-nav-arrow {
  margin-left: auto;
  font-size: 12px;
  color: #8191a3;
}

.nx-sub-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin: 2px 0 6px;
}

.nx-nav-sub {
  width: 100%;
  border: 0;
  background: transparent;
  color: #526579;
  text-align: left;
  padding: 7px 10px 7px 38px;
  border-radius: 6px;
  font-size: 13px;
  cursor: pointer;
}

.nx-nav-sub:hover {
  background: #f5f8fc;
  color: var(--nx-ink);
}

.nx-nav-sub.active {
  background: #f0f5ff;
  color: var(--nx-blue);
  font-weight: 600;
  box-shadow: inset 3px 0 0 var(--nx-blue);
}

.nx-sidebar-foot {
  border-top: 1px solid var(--nx-border);
  padding: 10px 14px;
  font-size: 12px;
  color: var(--nx-muted);
}

.nx-foot-sub {
  font-size: 11px;
  color: #8191a3;
  margin-top: 2px;
}

.nx-main {
  margin: var(--nx-top-h) 0 0 var(--nx-nav-w);
  padding: 20px 24px 28px;
  max-width: 1680px;
  transition: margin-left 0.16s ease;
}

.is-collapsed .nx-sidebar {
  width: 64px;
}

.is-collapsed .nx-main {
  margin-left: 64px;
}

.is-collapsed .nx-nav-main {
  justify-content: center;
  padding: 9px 0;
}

.is-collapsed .nx-nav-text,
.is-collapsed .nx-nav-arrow,
.is-collapsed .nx-sec-label,
.is-collapsed .nx-sidebar-foot {
  display: none;
}

.nx-mobile-mask {
  display: none;
}

@media (max-width: 900px) {
  .nx-brand {
    min-width: 0;
  }
  .nx-topbar {
    padding: 0 12px;
    gap: 8px;
  }
  .nx-role-label {
    display: none;
  }
  .nx-sidebar,
  .is-collapsed .nx-sidebar {
    transform: translateX(-100%);
    width: 230px;
    transition: transform 0.18s ease;
  }
  .is-collapsed .nx-nav-main {
    justify-content: flex-start;
    padding: 9px 10px;
  }
  .is-collapsed .nx-nav-text,
  .is-collapsed .nx-nav-arrow {
    display: inline;
  }
  .is-collapsed .nx-sec-label,
  .is-collapsed .nx-sidebar-foot {
    display: block;
  }
  .mobile-open .nx-sidebar {
    transform: translateX(0);
    box-shadow: 10px 0 28px rgba(23, 43, 67, 0.22);
  }
  .mobile-open .nx-mobile-mask {
    display: block;
    position: fixed;
    inset: var(--nx-top-h) 0 0 0;
    background: rgba(23, 43, 67, 0.35);
    z-index: 14;
  }
  .nx-main,
  .is-collapsed .nx-main {
    margin-left: 0;
    padding: 14px 12px 24px;
  }
}

@media (max-width: 540px) {
  .nx-hide-xs,
  .nx-topbar-crumb {
    display: none;
  }
}
</style>
