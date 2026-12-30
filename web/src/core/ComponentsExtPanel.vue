<template>
  <div class="comp-panel" v-loading="loading">
    <div class="nx-pagehead">
      <div>
        <h1>{{ titles[activeId] || '组件管理' }}</h1>
        <div class="nx-pagehead-sub">{{ subtitles[activeId] || '按需安装与管理独立可选组件，基础路由运行不依赖可选组件。' }}</div>
      </div>
      <div class="nx-pagehead-actions">
        <el-button size="small" @click="load">
          <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新
        </el-button>
      </div>
    </div>

    <div v-if="loadErr" class="nx-error-box">
      <span>{{ loadErr }}</span>
      <el-button size="small" type="danger" plain @click="load">重试</el-button>
    </div>

    <!-- SYS-03: 统一软件中心（APP-R02） -->
    <template v-if="activeId === 'SYS-03'">
      <SoftwareCenterPanel :role="role" />
    </template>

    <!-- DNS-02: 自建 DNS（PaoPaoDNS），与「扩展服务 → PaoPaoDNS」共享同一管理视图 -->
    <template v-else-if="activeId === 'DNS-02'">
      <PaoPaoDNSPanel :role="role" @navigate="(id) => emit('navigate', id)" />
    </template>

    <!-- SYS-04: Docker 公共运行环境（优先通过官方 Debian 软件源安装，SYS-D01） -->
    <template v-else-if="activeId === 'SYS-04'">
      <el-card shadow="never" style="margin-bottom: 14px">
        <template #header>
          <div style="display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px">
            <span>Docker 公共运行环境（系统底座能力）</span>
            <div style="display: flex; gap: 8px">
              <el-button
                v-if="isSuperAdmin && !dockerHost?.installed"
                size="small"
                type="primary"
                :loading="saving"
                @click="installDockerViaAPT"
              >通过 Debian 软件源一键安装 Docker</el-button>
              <el-button size="small" @click="loadDockerHost">刷新</el-button>
            </div>
          </div>
        </template>
        <div class="nx-notice-bar" style="margin-bottom: 12px">
          <span>ⓘ</span>
          <div>
            Docker / Compose 定位为系统公共基础平台能力，按需通过已配置的 Debian 官方或国内镜像软件源在线安装，无需额外离线清单，且不作为基础软路由运行依赖。
          </div>
        </div>
        <el-descriptions :column="2" border size="small" v-if="dockerHost">
          <el-descriptions-item label="安装状态">
            <StatusBadge :tone="dockerHost.installed ? 'ok' : 'neutral'" :label="dockerHost.installed ? '已安装' : '未安装（按需安装）'" />
          </el-descriptions-item>
          <el-descriptions-item label="服务运行状态">
            <StatusBadge :tone="dockerHost.service_state === 'active' ? 'ok' : 'neutral'" :label="dockerServiceLabel(dockerHost.service_state)" />
          </el-descriptions-item>
          <el-descriptions-item label="Docker 版本"><span class="nx-mono">{{ dockerHost.docker_version || '-' }}</span></el-descriptions-item>
          <el-descriptions-item label="Compose 版本"><span class="nx-mono">{{ dockerHost.compose_version || '-' }}</span></el-descriptions-item>
          <el-descriptions-item label="安装来源">{{ dockerHost.install_source }}</el-descriptions-item>
          <el-descriptions-item label="网桥防火墙隔离">
            <span :title="dockerHost.bridge_nf_value">
              <StatusBadge :tone="dockerHost.bridge_nf_isolated ? 'ok' : 'warn'" :label="dockerHost.bridge_nf_isolated ? '已开启（默认隔离）' : '未开启，请检查'" />
            </span>
          </el-descriptions-item>
          <el-descriptions-item label="数据目录"><span class="nx-mono">{{ dockerHost.data_root }}</span></el-descriptions-item>
        </el-descriptions>
        <pre v-if="dockerInstallOut" class="nx-terminal-box" style="margin-top: 12px">{{ dockerInstallOut }}</pre>
      </el-card>
    </template>

    <!-- Single component configuration pages -->
    <template v-else-if="currentComp">
      <el-card shadow="never" style="margin-bottom: 14px">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="组件名称">{{ currentComp.display_name }}</el-descriptions-item>
          <el-descriptions-item label="安装状态">
            <StatusBadge :tone="currentComp.installed ? 'info' : 'neutral'" :label="currentComp.installed ? '已安装' : '未安装'" />
          </el-descriptions-item>
          <el-descriptions-item label="运行状态">
            <StatusBadge :tone="runTone(currentComp.state, currentComp.installed)" :label="runLabel(currentComp.state, currentComp.installed)" />
          </el-descriptions-item>
          <el-descriptions-item label="开源许可">{{ currentComp.license }}</el-descriptions-item>
          <el-descriptions-item label="本地回环端点"><span class="nx-mono">{{ currentComp.loopback_bind || '无监听端口' }}</span></el-descriptions-item>
        </el-descriptions>
      </el-card>

      <div v-if="currentComp.cgnat_warning" class="nx-notice-bar warn">
        <span>ⓘ</span>
        <div>检测到 WAN IP 属于 CGNAT 私网段（100.64.0.0/10），IPv4 DDNS 外部直连可能不可达，建议优先使用 IPv6 或 cloudflared 隧道。</div>
      </div>

      <el-card shadow="never">
        <el-form label-width="180px" size="small" style="max-width: 620px">
          <el-form-item label="运行期出站策略">
            <div>
              <el-select v-model="form.runtimeMode" :disabled="!isSuperAdmin" style="width: 100%">
                <el-option label="直连" value="direct_wan" />
                <el-option label="代理" value="strict_proxy" />
              </el-select>
              <div class="nx-field-hint">选择「代理」时，若代理服务不可用将报错中止，不会自动降级为直连。</div>
            </div>
          </el-form-item>
          <el-form-item label="安装与更新出站策略">
            <el-select v-model="form.updaterMode" :disabled="!isSuperAdmin" style="width: 100%">
              <el-option label="直连" value="direct_wan" />
              <el-option label="代理" value="strict_proxy" />
            </el-select>
          </el-form-item>

          <template v-if="compID === 'docker'">
            <el-form-item label="Docker 数据根目录">
              <el-input v-model="form.settings.data_root" placeholder="/var/lib/docker" :disabled="!isSuperAdmin" />
            </el-form-item>
            <el-form-item label="网桥防火墙隔离">
              <span class="nx-badge ok">自动保持 bridge-nf-call-iptables=0 隔离</span>
            </el-form-item>
          </template>

          <template v-else-if="compID === 'paopaodns'">
            <div class="nx-notice-bar info" style="margin-bottom: 12px">
              <span>ⓘ</span>
              <div>PaoPaoDNS 为独立可选递归解析组件，默认绑定本地回环端点（127.0.0.1:5353），不抢占 LAN :53 端口，安装后不会自动切换系统默认 DNS；可由「系统上游 DNS」或独立代理组件显式引用。</div>
            </div>
            <el-form-item label="本地监听地址">
              <el-input v-model="form.settings.listen" placeholder="127.0.0.1:5353" :disabled="!isSuperAdmin" />
            </el-form-item>
            <el-form-item label="上游模式">
              <el-input v-model="form.settings.upstream_mode" placeholder="recursive" :disabled="!isSuperAdmin" />
            </el-form-item>
          </template>

          <template v-else-if="compID === 'substore'">
            <el-form-item label="本地回环端口">
              <el-input v-model="form.settings.listen" placeholder="127.0.0.1:3001" :disabled="!isSuperAdmin" />
            </el-form-item>
            <el-form-item label="访问路径前缀">
              <el-input v-model="form.settings.backend_path" placeholder="/api" :disabled="!isSuperAdmin" />
            </el-form-item>
          </template>

          <template v-else-if="compID === 'cloudflared'">
            <el-form-item label="隧道名称">
              <el-input v-model="form.settings.tunnel_name" placeholder="nexvia-home" :disabled="!isSuperAdmin" />
            </el-form-item>
            <el-form-item label="Tunnel Token（只写掩码）">
              <el-input v-model="form.settings.tunnel_token" type="password" show-password placeholder="留空保留已存 Token" :disabled="!isSuperAdmin" />
            </el-form-item>
          </template>

          <template v-else-if="compID === 'ddns'">
            <el-form-item label="DDNS 服务商">
              <el-input v-model="form.settings.provider" placeholder="cloudflare / alidns / dnspod" :disabled="!isSuperAdmin" />
            </el-form-item>
            <el-form-item label="域名">
              <el-input v-model="form.settings.domain" placeholder="home.example.com" :disabled="!isSuperAdmin" />
            </el-form-item>
            <el-form-item label="检测到的 WAN IP">
              <el-input v-model="form.settings.detected_wan_ip" placeholder="如 100.64.1.2 将触发 CGNAT 提示" :disabled="!isSuperAdmin" />
            </el-form-item>
            <el-form-item label="API Token（只写掩码）">
              <el-input v-model="form.settings.api_token" type="password" show-password placeholder="留空保留已存 Token" :disabled="!isSuperAdmin" />
            </el-form-item>
          </template>

          <el-form-item>
            <el-button type="primary" :disabled="!isSuperAdmin" :loading="saving" @click="saveCompConfig">保存配置</el-button>
            <el-button :loading="saving" @click="checkOutbound">检查出站可用性</el-button>
          </el-form-item>
        </el-form>
      </el-card>
    </template>
    <!-- 自定义组件显示名称抽屉 -->
    <el-drawer v-model="renameDrawerOpen" title="自定义组件显示名称" size="min(460px, 100vw)">
      <el-form label-position="top" size="small">
        <el-form-item label="内部组件标识（不可修改）">
          <el-input :model-value="renameDraft.id" disabled />
        </el-form-item>
        <el-form-item label="默认名称">
          <el-input :model-value="renameDraft.defaultName" disabled />
        </el-form-item>
        <el-form-item label="自定义显示名称（留空恢复默认，最多 48 字）">
          <el-input v-model="renameDraft.customName" maxlength="48" clearable placeholder="留空则使用默认名称" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="renameDrawerOpen = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveCustomDisplayName">保存</el-button>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest as apiFetch, createSubmitLock, formatErrorMessage } from './api'
import { useFormDirty } from './composables'
import { confirmDanger } from './confirm'
import { notifyError, notifySuccess } from './notify'
import NxIcon from './NxIcon.vue'
import PaoPaoDNSPanel from './PaoPaoDNSPanel.vue'
import SoftwareCenterPanel from './SoftwareCenterPanel.vue'
import StatusBadge from './StatusBadge.vue'

const props = defineProps<{ activeId: string; role: string }>()
const emit = defineEmits<{ (e: 'navigate', id: string): void }>()
const isSuperAdmin = computed(() => props.role === 'superadmin')
const submitLock = createSubmitLock()
const compDirty = useFormDirty('components-ext')

const titles: Record<string, string> = {
  'SYS-03': '组件管理中心',
  'SYS-04': 'Docker 管理',
  'DNS-02': '自建 DNS（PaoPaoDNS）',
  'EXT-01': 'Sub-Store',
  'EXT-02': 'cloudflared 隧道',
  'EXT-03': 'DDNS 动态域名',
}

const subtitles: Record<string, string> = {
  'SYS-03': '按需安装、启停与卸载独立可选组件，双出站策略各自独立。',
  'SYS-04': '管理 Docker 公共运行环境与网桥防火墙隔离边界。',
  'DNS-02': '管理独立可选的 PaoPaoDNS 递归解析组件与本地回环绑定。',
  'EXT-01': '管理本地回环运行的 Sub-Store 订阅转换服务。',
  'EXT-02': '管理 Cloudflare Tunnel 内网穿透隧道与凭据保护。',
  'EXT-03': '管理动态域名解析与 CGNAT 环境提示。',
}

const idMap: Record<string, string> = {
  'SYS-04': 'docker',
  'DNS-02': 'paopaodns',
  'EXT-01': 'substore',
  'EXT-02': 'cloudflared',
  'EXT-03': 'ddns',
}

const compID = computed(() => idMap[props.activeId] || '')
const loading = ref(false)
const saving = ref(false)
const loadErr = ref('')
const components = ref<any[]>([])
const dockerHost = ref<any>(null)
const dockerInstallOut = ref('')
const renameDrawerOpen = ref(false)
const renameDraft = reactive({ id: '', defaultName: '', customName: '' })

function openRenameDrawer(c: any) {
  renameDraft.id = c.id
  renameDraft.defaultName = c.default_display_name || c.display_name || c.id
  renameDraft.customName = c.custom_display_name || ''
  renameDrawerOpen.value = true
}

async function saveCustomDisplayName() {
  if (!renameDraft.id) return
  await submitLock.run('comp-rename', async () => {
    saving.value = true
    try {
      await apiFetch<any>('/api/v1/components/configure', {
        method: 'POST',
        body: JSON.stringify({
          id: renameDraft.id,
          config: {
            display_name: renameDraft.customName.trim(),
          },
        }),
      })
      renameDrawerOpen.value = false
      notifySuccess(
        renameDraft.customName.trim() ? `已更新显示名称为「${renameDraft.customName.trim()}」` : '已恢复默认组件显示名称',
      )
      await load()
    } catch (e: any) {
      notifyError('保存组件名称失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

const form = reactive({
  runtimeMode: 'direct_wan',
  updaterMode: 'direct_wan',
  settings: {} as Record<string, string>,
})

const currentComp = computed(() => components.value.find((c) => c.id === compID.value) || null)

function runLabel(state: string, installed: boolean): string {
  const s = String(state || '').toUpperCase()
  if (s === 'RUNNING' || s === 'ACTIVE') return '运行中'
  if (s === 'STOPPED') return '已停止'
  if (s === 'PENDING_CONFIG') return '待配置'
  if (s === 'FAILED' || s === 'ERROR') return '运行异常'
  if (!installed) return '未运行'
  return '已停止'
}

function runTone(state: string, installed: boolean): 'ok' | 'warn' | 'err' | 'info' | 'neutral' {
  const s = String(state || '').toUpperCase()
  if (s === 'RUNNING' || s === 'ACTIVE') return 'ok'
  if (s === 'FAILED' || s === 'ERROR') return 'err'
  if (installed) return 'warn'
  return 'neutral'
}

function outboundLabel(mode?: string): string {
  return mode === 'strict_proxy' ? '代理' : '直连'
}

function syncForm() {
  const c = currentComp.value
  if (!c) return
  form.runtimeMode = c.runtime_outbound?.mode || 'direct_wan'
  form.updaterMode = c.updater_outbound?.mode || 'direct_wan'
  form.settings = { ...(c.settings || {}) }
  compDirty.clearDirty()
}

function dockerServiceLabel(s?: string): string {
  const v = String(s || '').trim().toLowerCase()
  if (v === 'active' || v === 'running') return '运行中'
  if (v === 'not-installed' || !v) return '未安装'
  if (v === 'inactive' || v === 'dead' || v === 'stopped') return '已停止'
  if (v === 'failed') return '运行异常'
  return s || '未知'
}

async function loadDockerHost() {
  try {
    dockerHost.value = await apiFetch<any>('/api/v1/system/docker/status')
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  }
}

async function installDockerViaAPT() {
  const ok = await confirmDanger({
    title: '通过 Debian 软件源安装 Docker',
    message: '将通过系统已配置的 Debian 软件源执行 apt-get install docker.io docker-compose，并自动写入 bridge-nf-call-iptables=0 隔离配置。确认继续？',
    confirmText: '确认安装',
  })
  if (!ok) return
  await submitLock.run('docker-apt-install', async () => {
    saving.value = true
    dockerInstallOut.value = ''
    try {
      const res = await apiFetch<any>('/api/v1/system/docker/install-apt', { method: 'POST', body: '{}' })
      dockerHost.value = res.status || dockerHost.value
      dockerInstallOut.value = res.output || '安装完成'
      notifySuccess('Docker 已通过 Debian 软件源安装完成')
    } catch (e: any) {
      dockerInstallOut.value = formatErrorMessage(e)
      notifyError('安装 Docker 失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

async function load() {
  if (props.activeId === 'SYS-03') return
  loading.value = true
  loadErr.value = ''
  try {
    if (props.activeId === 'SYS-04') {
      await loadDockerHost()
      return
    }
    const res = await apiFetch<any>('/api/v1/components')
    components.value = res.components || []
    syncForm()
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  } finally {
    loading.value = false
  }
}

async function saveCompConfig() {
  if (!compID.value) return
  await submitLock.run('comp-save', async () => {
    saving.value = true
    try {
      const res = await apiFetch<any>('/api/v1/components/configure', {
        method: 'POST',
        body: JSON.stringify({
          id: compID.value,
          config: {
            enabled: true,
            runtime_outbound: { mode: form.runtimeMode, strict: form.runtimeMode === 'strict_proxy' },
            updater_outbound: { mode: form.updaterMode, strict: form.updaterMode === 'strict_proxy' },
            settings: form.settings,
          },
        }),
      })
      compDirty.endEdit()
      notifySuccess(
        '组件配置已保存',
        res.written_files?.length ? `已写入：${res.written_files.join(', ')}` : '配置已持久化',
      )
      await load()
    } catch (e: any) {
      notifyError('保存组件配置失败', `${formatErrorMessage(e)}（当前输入草稿已保留）`)
    } finally {
      saving.value = false
    }
  })
}

async function checkOutbound() {
  if (!compID.value) return
  await submitLock.run('comp-outbound', async () => {
    saving.value = true
    try {
      const res = await apiFetch<any>('/api/v1/components/outbound-check', {
        method: 'POST',
        body: JSON.stringify({ id: compID.value, phase: 'runtime' }),
      })
      notifySuccess('出站检查通过', res.detail || res.status || '可用')
    } catch (e: any) {
      notifyError('出站检查失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

async function controlComp(id: string, action: 'start' | 'stop', displayName?: string) {
  const label = displayName || id
  if (action === 'stop') {
    const ok = await confirmDanger({
      title: `停止组件「${label}」`,
      message: `确认停止「${label}」服务吗？基础路由与管理界面不受影响。`,
      confirmText: '确认停止',
    })
    if (!ok) return
  }
  await submitLock.run(`comp-ctrl-${id}`, async () => {
    saving.value = true
    try {
      await apiFetch<any>('/api/v1/components/control', {
        method: 'POST',
        body: JSON.stringify({ id, action }),
      })
      notifySuccess(`已${action === 'start' ? '启动' : '停止'}组件`, label)
      await load()
    } catch (e: any) {
      notifyError(`${action === 'start' ? '启动' : '停止'}组件失败`, formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

async function installComp(id: string) {
  await submitLock.run(`comp-inst-${id}`, async () => {
    saving.value = true
    try {
      const res = await apiFetch<any>('/api/v1/components/install', {
        method: 'POST',
        body: JSON.stringify({ id }),
      })
      notifySuccess('组件安装完成', res.deb || id)
      await load()
    } catch (e: any) {
      notifyError('安装组件失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

async function uninstallComp(id: string, displayName?: string) {
  const label = displayName || id
  const ok = await confirmDanger({
    title: `卸载组件「${label}」`,
    message: `确认卸载可选组件「${label}」吗？卸载过程将安全清理组件包且不影响基础路由与网络转发。`,
    confirmText: '确认卸载',
  })
  if (!ok) return
  await submitLock.run(`comp-uninst-${id}`, async () => {
    saving.value = true
    try {
      await apiFetch<any>('/api/v1/components/uninstall', {
        method: 'POST',
        body: JSON.stringify({ id }),
      })
      notifySuccess('已卸载组件', label)
      await load()
    } catch (e: any) {
      notifyError('卸载组件失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

watch(() => props.activeId, () => {
  syncForm()
  if (props.activeId === 'SYS-04') {
    void loadDockerHost()
  }
})
onMounted(load)
</script>

<style scoped>
.comp-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.comp-card {
  background: var(--nx-white);
  border: 1px solid var(--nx-border);
  border-radius: 8px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.comp-card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}

.comp-name {
  font-size: 15px;
  font-weight: 650;
  color: var(--nx-ink);
}

.comp-id {
  font-size: 11px;
  color: var(--nx-muted);
  margin-top: 2px;
}

.comp-kv {
  display: grid;
  grid-template-columns: 74px 1fr;
  gap: 6px 10px;
  font-size: 12px;
  padding: 10px 0;
  border-top: 1px solid #edf2f7;
  border-bottom: 1px solid #edf2f7;
}

.comp-kv > span:nth-child(odd) {
  color: var(--nx-muted);
}

.comp-detail {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.comp-card-foot {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

@media (max-width: 1120px) {
  .comp-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 680px) {
  .comp-grid {
    grid-template-columns: 1fr;
  }
}
</style>
