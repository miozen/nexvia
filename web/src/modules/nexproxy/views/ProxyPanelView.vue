<template>
  <div class="np-panel">
    <!-- 顶部面板模式切换（原生面板 / ZA 面板） -->
    <el-tabs v-model="panelTab" class="np-panel-tabs" @tab-change="onPanelTabChange">
      <el-tab-pane label="原生面板" name="native">
        <div v-loading="loading">
          <!-- 顶部工具栏（模式切换 + sing-box/Clash API 切换 + 分组筛选 + 搜索 + 刷新/展开/测速） -->
          <el-card shadow="never" style="margin-bottom: 14px">
            <div class="np-panel-bar">
              <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
                <StatusBadge
                  :tone="availableApis.length > 0 ? 'ok' : 'neutral'"
                  :label="availableApis.length > 0 ? (activeApi === 'singbox' ? 'sing-box API 在线' : 'Clash API 在线') : '代理接口未连接'"
                />

                <el-select
                  v-if="availableApis.length > 0"
                  v-model="mode"
                  size="small"
                  style="width: 100px"
                  :disabled="readonly || busy || modes.length === 0"
                  @change="changeMode"
                >
                  <el-option
                    v-for="m in modeOptions"
                    :key="m.value"
                    :label="m.label"
                    :value="m.value"
                    :disabled="!m.available"
                  />
                </el-select>

                <el-select
                  v-if="availableApis.length > 1"
                  v-model="activeApi"
                  size="small"
                  style="width: 132px"
                  :disabled="busy"
                  @change="switchBackend"
                >
                  <el-option label="sing-box API" value="singbox" />
                  <el-option label="Clash API" value="clash" />
                </el-select>

                <el-radio-group v-if="availableApis.length > 0" v-model="category" size="small">
                  <el-radio-button value="all">全部</el-radio-button>
                  <el-radio-button value="policy">策略组</el-radio-button>
                  <el-radio-button value="node">节点组</el-radio-button>
                </el-radio-group>

                <el-input
                  v-if="availableApis.length > 0"
                  v-model="keyword"
                  size="small"
                  clearable
                  placeholder="搜索节点或策略组..."
                  style="width: 190px"
                />
              </div>

              <div style="display: flex; gap: 8px; flex-wrap: wrap">
                <el-button v-if="availableApis.length > 0" size="small" @click="toggleAllExpand">
                  {{ allExpanded ? '全部收起' : '全部展开' }}
                </el-button>
                <el-button size="small" :loading="loading" @click="loadPanel()">刷新</el-button>
                <el-button
                  v-if="availableApis.length > 0"
                  size="small"
                  type="primary"
                  plain
                  :loading="testingAll"
                  @click="testAllGroups"
                >
                  全部测速
                </el-button>
              </div>
            </div>
          </el-card>

          <!-- 未启动 / 控制接口离线态：如实提示，绝不伪造 Proxy/Auto 假组 -->
          <el-card v-if="availableApis.length === 0" shadow="never">
            <el-empty :description="unavailableReason || '无法连接代理面板，请确认 sing-box 已运行并启用 sing-box API 或 Clash API。'">
              <div style="display: flex; gap: 8px; justify-content: center">
                <el-button size="small" @click="loadPanel()">重新检测</el-button>
              </div>
            </el-empty>
          </el-card>

          <el-empty v-else-if="filteredGroups.length === 0" description="暂无匹配的代理组" />

          <!-- 双列卡片式代理组 -->
          <div v-else class="np-group-grid">
            <el-card v-for="g in filteredGroups" :key="g.name" shadow="never" class="np-group-card">
              <template #header>
                <div class="np-group-head" @click="toggleGroup(g.name)">
                  <div>
                    <div class="np-group-title">{{ g.name }}</div>
                    <div class="np-group-sub">
                      {{ g.type || '-' }} · {{ (g.all || []).length }} 项
                      <span v-if="g.now"> · 当前：<strong>{{ g.now }}</strong></span>
                    </div>
                  </div>
                  <div style="display: flex; gap: 6px; align-items: center" @click.stop>
                    <el-button size="small" link type="primary" :disabled="busy" @click="testGroup(g)">组测速</el-button>
                    <el-button size="small" link @click="toggleGroup(g.name)">{{ expanded[g.name] ? '收起' : '展开' }}</el-button>
                  </div>
                </div>
              </template>

              <div v-if="expanded[g.name]" class="np-node-grid">
                <div
                  v-for="opt in visibleOptions(g)"
                  :key="opt.name"
                  class="np-node-tile"
                  :class="{ active: g.now === opt.name, clickable: g.controllable && !readonly }"
                  @click="switchNode(g, opt.name)"
                >
                  <div class="np-node-info">
                    <div class="np-node-name" :title="opt.name">{{ opt.name }}</div>
                    <div v-if="opt.type" class="np-node-type">{{ opt.type }}</div>
                  </div>
                  <button
                    type="button"
                    class="np-node-delay nx-mono"
                    :style="{ color: delayColor(resolvedDelay(opt)) }"
                    :disabled="busy"
                    @click.stop="testSingle(opt.name)"
                  >
                    {{ testingNodes[opt.name] ? '测速中' : delayLabel(resolvedDelay(opt)) }}
                  </button>
                </div>
              </div>
            </el-card>
          </div>
        </div>
      </el-tab-pane>

      <el-tab-pane label="ZA 面板" name="zashboard">
        <div v-loading="zaLoading" class="np-za-wrap">
          <el-card shadow="never" style="margin-bottom: 10px">
            <div class="np-panel-bar">
              <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
                <StatusBadge
                  :tone="zaStatus?.zashboard?.installed ? 'ok' : 'warn'"
                  :label="zaStatus?.zashboard?.installed ? `ZA 面板 ${zaStatus?.zashboard?.version || 'v3.22.0'} 已就绪` : 'ZA 面板未安装'"
                />
                <StatusBadge
                  :tone="zaStatus?.runtime_running && zaStatus?.clash_api_enabled ? 'ok' : 'neutral'"
                  :label="zaStatus?.runtime_running && zaStatus?.clash_api_enabled ? '同源反代在线' : '等待内核与 Clash API 启动'"
                />
                <span class="muted">通过 NexVia 同源鉴权反代连接本机接口，内网与穿透访问无需配置端口或密钥</span>
              </div>
              <div style="display: flex; gap: 8px; flex-wrap: wrap; align-items: center">
                <el-button v-if="zaStatus?.zashboard?.installed" size="small" @click="reloadZaFrame">刷新面板</el-button>
                <a
                  v-if="zaStatus?.zashboard?.installed"
                  :href="zaEmbedUrl"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="el-button el-button--small"
                >
                  新窗口打开
                </a>
                <el-button
                  size="small"
                  type="primary"
                  plain
                  :disabled="readonly || zaInstalling"
                  :loading="zaInstalling"
                  @click="installZaOnline"
                >
                  {{ zaStatus?.zashboard?.installed ? '重新下载资源包' : '一键下载并启用' }}
                </el-button>
              </div>
            </div>
          </el-card>

          <el-card v-if="!zaStatus?.zashboard?.installed" shadow="never">
            <el-empty description="尚未检测到 ZA 面板（Zashboard v3.22.0）静态资源包。可一键在线下载，或离线上传 dist-sarasa-only.zip。">
              <div style="display: flex; flex-direction: column; align-items: center; gap: 12px">
                <div class="muted nx-mono">默认下载地址：{{ zaStatus?.zashboard?.download_url || 'https://github.com/Zephyruso/zashboard/releases/download/v3.22.0/dist-sarasa-only.zip' }}</div>
                <div style="display: flex; gap: 10px; flex-wrap: wrap; justify-content: center">
                  <el-button type="primary" size="small" :disabled="readonly || zaInstalling" :loading="zaInstalling" @click="installZaOnline">
                    一键下载并启用 ZA 面板
                  </el-button>
                  <el-upload
                    :show-file-list="false"
                    :auto-upload="false"
                    accept=".zip"
                    :disabled="readonly || zaInstalling"
                    :on-change="onZaZipSelected"
                  >
                    <el-button size="small" :disabled="readonly || zaInstalling">离线上传 ZIP 安装</el-button>
                  </el-upload>
                </div>
              </div>
            </el-empty>
          </el-card>

          <div v-else class="np-za-frame-box">
            <iframe
              :key="zaFrameKey"
              :src="zaEmbedUrl"
              class="np-za-frame"
              title="ZA 代理面板"
            />
          </div>
        </div>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import type { UploadFile } from 'element-plus'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { notifyError, notifySuccess } from '../../../core/notify'
import StatusBadge from '../../../core/StatusBadge.vue'

interface GroupOption {
  name: string
  type?: string
  delay?: number | null
}

interface LiveGroup {
  name: string
  type: string
  controllable: boolean
  now: string
  all: string[]
  options: GroupOption[]
}

const props = defineProps<{ role?: string }>()
const readonly = computed(() => props.role === 'readonly')

const panelTab = ref<'native' | 'zashboard'>('native')
const zaLoading = ref(false)
const zaInstalling = ref(false)
const zaStatus = ref<any>(null)
const zaFrameKey = ref(0)

const zaEmbedUrl = computed(() => {
  if (typeof window === 'undefined') return '/api/v1/nexproxy/zashboard/'
  const loc = window.location
  const proto = loc.protocol === 'https:' ? 'https' : 'http'
  const port = loc.port || (proto === 'https' ? '443' : '80')
  const params = new URLSearchParams({
    protocol: proto,
    hostname: loc.hostname,
    port,
    secondaryPath: '/api/v1/nexproxy/clash-api',
    disableUpgradeCore: '1',
    disableTunMode: '1',
  })
  return `/api/v1/nexproxy/zashboard/#/setup?${params.toString()}`
})

const loading = ref(false)
const busy = ref(false)
const testingAll = ref(false)
const availableApis = ref<string[]>([])
const activeApi = ref('')
const unavailableReason = ref('')
const mode = ref('')
const modes = ref<string[]>([])
const groups = ref<LiveGroup[]>([])

const category = ref<'all' | 'policy' | 'node'>('all')
const keyword = ref('')
const expanded = reactive<Record<string, boolean>>({})
const delays = reactive<Record<string, number | null>>({})
const testingNodes = reactive<Record<string, boolean>>({})

const modeOptions = computed(() => {
  const lower = new Set(modes.value.map((m) => m.toLowerCase()))
  return [
    { value: 'rule', label: '规则', available: lower.has('rule') },
    { value: 'direct', label: '直连', available: lower.has('direct') },
    { value: 'global', label: '全局', available: lower.has('global') },
  ]
})

function groupKind(g: LiveGroup): 'policy' | 'node' {
  const names = new Set(groups.value.map((x) => x.name))
  return (g.all || []).some((n) => names.has(n)) ? 'policy' : 'node'
}

const filteredGroups = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return groups.value.filter((g) => {
    if (category.value !== 'all' && groupKind(g) !== category.value) return false
    if (!kw) return true
    if (g.name.toLowerCase().includes(kw)) return true
    return (g.options || []).some((o) => o.name.toLowerCase().includes(kw))
  })
})

const allExpanded = computed(() => filteredGroups.value.some((g) => expanded[g.name]))

function visibleOptions(g: LiveGroup): GroupOption[] {
  const kw = keyword.value.trim().toLowerCase()
  const opts = g.options || []
  if (!kw || g.name.toLowerCase().includes(kw)) return opts.slice(0, 60)
  return opts.filter((o) => o.name.toLowerCase().includes(kw)).slice(0, 60)
}

function toggleGroup(name: string) {
  expanded[name] = !expanded[name]
}

function toggleAllExpand() {
  const next = !allExpanded.value
  for (const g of filteredGroups.value) expanded[g.name] = next
}

function resolvedDelay(opt: GroupOption): number | null {
  if (Object.prototype.hasOwnProperty.call(delays, opt.name)) return delays[opt.name]
  return opt.delay ?? null
}

function delayLabel(ms: number | null): string {
  if (ms == null) return '-'
  if (ms < 0) return '失败'
  return `${ms} ms`
}

function delayColor(ms: number | null): string {
  if (ms == null) return '#64748b'
  if (ms < 0) return '#dc2626'
  if (ms < 300) return '#059669'
  if (ms < 800) return '#d97706'
  return '#dc2626'
}

async function loadZaStatus() {
  zaLoading.value = true
  try {
    zaStatus.value = await apiRequest<any>('/api/v1/nexproxy/zashboard/status')
  } catch (e: any) {
    notifyError('读取 ZA 面板状态失败', formatErrorMessage(e))
  } finally {
    zaLoading.value = false
  }
}

function onPanelTabChange(name: string | number) {
  if (name === 'zashboard') {
    loadZaStatus()
  }
}

function reloadZaFrame() {
  zaFrameKey.value += 1
}

async function installZaOnline() {
  zaInstalling.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/zashboard/install', { method: 'POST', body: '{}' })
    notifySuccess('ZA 面板已就绪', res?.message || '')
    await loadZaStatus()
    zaFrameKey.value += 1
  } catch (e: any) {
    notifyError('下载安装 ZA 面板失败', formatErrorMessage(e))
  } finally {
    zaInstalling.value = false
  }
}

function onZaZipSelected(file: UploadFile) {
  const raw = file.raw as File | undefined
  if (!raw) return
  zaInstalling.value = true
  const reader = new FileReader()
  reader.onload = async () => {
    try {
      const s = String(reader.result || '')
      const idx = s.indexOf(',')
      const b64 = idx >= 0 ? s.slice(idx + 1) : s
      const res = await apiRequest<any>('/api/v1/nexproxy/zashboard/install', {
        method: 'POST',
        body: JSON.stringify({ zip_base64: b64 }),
      })
      notifySuccess('ZA 面板离线安装完成', res?.message || '')
      await loadZaStatus()
      zaFrameKey.value += 1
    } catch (e: any) {
      notifyError('离线安装 ZA 面板失败', formatErrorMessage(e))
    } finally {
      zaInstalling.value = false
    }
  }
  reader.onerror = () => {
    zaInstalling.value = false
    notifyError('读取本地压缩包失败')
  }
  reader.readAsDataURL(raw)
}

async function loadPanel(preferredBackend?: string) {
  loading.value = true
  try {
    const res = preferredBackend
      ? await apiRequest<any>('/api/v1/nexproxy/panel/state', {
          method: 'POST',
          body: JSON.stringify({ backend: preferredBackend }),
        })
      : await apiRequest<any>('/api/v1/nexproxy/panel/state')
    availableApis.value = res?.available_apis || []
    activeApi.value = res?.active_api || ''
    unavailableReason.value = res?.unavailable_reason || ''
    mode.value = res?.mode || ''
    modes.value = res?.modes || []
    groups.value = res?.groups || []
    if (groups.value.length > 0 && Object.keys(expanded).length === 0) {
      expanded[groups.value[0].name] = true
    }
  } catch (e: any) {
    availableApis.value = []
    unavailableReason.value = formatErrorMessage(e)
  } finally {
    loading.value = false
  }
}

async function switchBackend(val: string) {
  await loadPanel(val)
}

async function changeMode(val: string) {
  if (readonly.value || !val) return
  busy.value = true
  try {
    await apiRequest('/api/v1/nexproxy/panel/mode', {
      method: 'POST',
      body: JSON.stringify({ backend: activeApi.value, mode: val }),
    })
    notifySuccess('运行模式已切换')
  } catch (e: any) {
    notifyError('切换模式失败', formatErrorMessage(e))
    await loadPanel(activeApi.value)
  } finally {
    busy.value = false
  }
}

async function switchNode(g: LiveGroup, target: string) {
  if (readonly.value || busy.value || !g.controllable || g.now === target) return
  busy.value = true
  try {
    await apiRequest('/api/v1/nexproxy/panel/select', {
      method: 'POST',
      body: JSON.stringify({ backend: activeApi.value, group: g.name, node: target }),
    })
    g.now = target
    notifySuccess(`已将 ${g.name} 切换至 ${target}`)
  } catch (e: any) {
    notifyError('切换节点失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function testSingle(node: string) {
  testingNodes[node] = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/panel/test', {
      method: 'POST',
      body: JSON.stringify({ backend: activeApi.value, node }),
    })
    if (res?.pending) {
      delete delays[node]
    } else if (res?.delay != null) {
      delays[node] = Number(res.delay)
    }
  } catch {
    delays[node] = -1
  } finally {
    testingNodes[node] = false
  }
}

async function testGroup(g: LiveGroup) {
  if (activeApi.value === 'singbox') {
    await testSingle(g.name)
    notifySuccess(`已向 sing-box API 发起 ${g.name} 测速，请稍后刷新查看延迟`)
    return
  }
  const names = (g.all || []).slice(0, 30)
  for (const n of names) {
    await testSingle(n)
  }
}

async function testAllGroups() {
  testingAll.value = true
  try {
    for (const g of groups.value.slice(0, 20)) {
      await testGroup(g)
    }
  } finally {
    testingAll.value = false
  }
}

onMounted(() => loadPanel())
</script>

<style scoped>
.np-panel-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}
.np-group-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
  align-items: start;
}
.np-group-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  cursor: pointer;
}
.np-group-title {
  font-weight: 600;
  font-size: 14px;
}
.np-group-sub {
  font-size: 12px;
  color: var(--nx-muted);
  margin-top: 2px;
}
.np-node-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(165px, 1fr));
  gap: 8px;
}
.np-node-tile {
  border: 1px solid var(--nx-border, #e2e8f0);
  border-radius: 8px;
  padding: 8px 10px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  min-width: 0;
}
.np-node-tile.clickable {
  cursor: pointer;
}
.np-node-tile.clickable:hover {
  border-color: var(--el-color-primary);
}
.np-node-tile.active {
  border-color: var(--el-color-primary);
  background: rgba(37, 99, 235, 0.08);
}
.np-node-info {
  flex: 1;
  min-width: 0;
}
.np-node-name {
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.np-node-type {
  font-size: 11px;
  color: var(--nx-muted);
}
.np-node-delay {
  border: none;
  background: transparent;
  font-size: 12px;
  cursor: pointer;
  white-space: nowrap;
  padding: 0;
}
@media (max-width: 900px) {
  .np-group-grid {
    grid-template-columns: 1fr;
  }
}
.np-panel-tabs :deep(.el-tabs__header) {
  margin-bottom: 12px;
}
.np-za-frame-box {
  border: 1px solid var(--nx-border, #e2e8f0);
  border-radius: 8px;
  overflow: hidden;
  background: var(--nx-surface, #fff);
}
.np-za-frame {
  display: block;
  width: 100%;
  min-height: 620px;
  height: calc(100vh - 230px);
  border: none;
}
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
