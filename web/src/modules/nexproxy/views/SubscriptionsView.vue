<template>
  <div class="np-subs" v-loading="loading">
    <!-- 顶部全局操作栏（对齐原版 subscriptions.js，统一 NexVia 术语） -->
    <div class="np-top-bar">
      <div class="muted">管理远程订阅与本地节点源、区域矩阵勾选、源级 DNS 与过滤策略；刷新仅写入节点快照。</div>
      <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
        <el-select v-model="globalRefreshMode" size="small" style="width: 112px" :disabled="readonly">
          <el-option label="直连刷新" value="direct_wan" />
          <el-option label="代理刷新" value="strict_proxy" />
        </el-select>
        <el-button size="small" type="success" plain :disabled="readonly || busy" :loading="savingAll" @click="saveAllSettings">
          保存订阅设置
        </el-button>
        <el-button size="small" :disabled="busy" @click="openSnapshotPreview('__all__')">
          预览快照节点 ({{ totalNodes }})
        </el-button>
        <el-button size="small" type="primary" :disabled="readonly || busy" :loading="refreshingAll" @click="refreshAllSources">
          刷新节点快照
        </el-button>
      </div>
    </div>

    <!-- 核心主表：订阅源区域矩阵（同一张表统一管理远程与本地节点） -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <strong>订阅源区域矩阵</strong>
            <span class="muted">共 {{ subscriptions.length }} 个订阅源 · {{ totalNodes }} 个节点</span>
          </div>
          <el-button size="small" type="primary" plain :disabled="readonly" @click="openDrawer()">
            添加订阅源
          </el-button>
        </div>
      </template>

      <el-table :data="subscriptions" size="small" border empty-text="暂无订阅源，点击右上角「添加订阅源」添加远程订阅或本地节点">
        <el-table-column label="名称" min-width="260">
          <template #default="{ row }">
            <div class="np-src-name">{{ row.name }}</div>
            <div class="np-src-sub">
              <el-tag v-if="row.type === 'local'" size="small" type="primary" effect="dark">本地节点</el-tag>
              <span v-else class="nx-mono muted" :title="row.url">{{ shortUrl(row.url) }}</span>
            </div>
            <div v-if="row.dns && row.dns.mode && row.dns.mode !== 'none'" class="np-src-badges">
              <el-tag size="small" type="success" effect="plain">
                {{ row.dns.mode === 'profile' ? `模板 DNS: ${row.dns.tag || '-'}` : `自建 DNS: ${row.dns.server || row.dns.tag || '-'}` }}
              </el-tag>
              <el-tag v-if="(row.operators || []).length > 0" size="small" type="warning" effect="plain">
                {{ row.operators.length }} 算子
              </el-tag>
            </div>
            <div v-else-if="(row.operators || []).length > 0" class="np-src-badges">
              <el-tag size="small" type="warning" effect="plain">{{ row.operators.length }} 算子</el-tag>
            </div>
            <div v-if="row.traffic && row.traffic.total_bytes > 0" class="muted nx-mono" style="margin-top: 2px">
              已用 {{ formatBytes(row.traffic.used_bytes) }} / {{ formatBytes(row.traffic.total_bytes) }}
            </div>
            <div v-if="row.last_status === 'error' && row.last_error" class="np-err-text">
              {{ row.last_error }}
            </div>
          </template>
        </el-table-column>

        <el-table-column label="启用" width="60" align="center">
          <template #default="{ row }">
            <el-checkbox v-model="row.enabled" :disabled="readonly" />
          </template>
        </el-table-column>

        <el-table-column
          v-for="reg in regionColumns"
          :key="reg"
          :label="regionLabel(reg)"
          width="74"
          align="center"
        >
          <template #default="{ row }">
            <el-checkbox
              :model-value="hasRegion(row, reg)"
              :disabled="readonly"
              @change="(val: any) => toggleRegion(row, reg, !!val)"
            />
          </template>
        </el-table-column>

        <el-table-column label="节点" width="68" align="right">
          <template #default="{ row }">
            <span class="nx-mono">{{ row.node_count || 0 }}</span>
          </template>
        </el-table-column>

        <el-table-column label="操作" width="248" align="right" fixed="right">
          <template #default="{ row }">
            <div class="np-row-ops">
              <el-button size="small" link @click="openDrawer(row)">编辑</el-button>
              <el-button size="small" link @click="testRow(row)">测试</el-button>
              <el-button size="small" link @click="openSnapshotPreview(row.id)">预览</el-button>
              <el-button size="small" link type="primary" :disabled="readonly || busy" @click="refreshOne(row)">刷新</el-button>
              <el-button size="small" link type="danger" :disabled="readonly || busy" @click="deleteRow(row)">删除</el-button>
            </div>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 折叠高级策略区（默认收起，保持主表清爽） -->
    <el-collapse v-model="expandedPolicies">
      <el-collapse-item title="区域关键词、倍率过滤与测速参数" name="matrix">
        <el-form :model="matrix" label-width="130px" style="max-width: 760px" :disabled="readonly">
          <el-form-item label="区域列管理">
            <div style="display: flex; gap: 6px; flex-wrap: wrap; align-items: center">
              <el-tag
                v-for="reg in regionColumns"
                :key="reg"
                closable
                size="small"
                @close="removeRegionColumn(reg)"
              >
                {{ regionLabel(reg) }}
              </el-tag>
              <el-input v-model="newRegionCode" size="small" placeholder="代码 如 KR" style="width: 96px" />
              <el-input v-model="newRegionKws" size="small" placeholder="关键词 逗号分隔" style="width: 180px" />
              <el-button size="small" @click="addRegionColumn">添加区域</el-button>
            </div>
          </el-form-item>

          <el-form-item label="倍率过滤">
            <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
              <el-switch v-model="matrix.rate_filter.enabled" />
              <span>过滤倍率 &ge;</span>
              <el-input-number v-model="matrix.rate_filter.threshold" :min="1" :max="20" :step="0.5" size="small" style="width: 106px" />
            </div>
          </el-form-item>

          <el-form-item label="禁用关键词正则">
            <el-input v-model="matrix.banned_keywords" placeholder="expire|expired|traffic|到期|剩余流量" />
          </el-form-item>

          <el-form-item label="自动测速参数">
            <div style="display: flex; gap: 8px; flex-wrap: wrap; width: 100%">
              <el-input v-model="matrix.urltest_url" placeholder="测速 URL" style="flex: 2; min-width: 220px" />
              <el-input v-model="matrix.urltest_interval" placeholder="3m" style="width: 88px" />
              <el-input-number v-model="matrix.urltest_tolerance" :min="20" :max="1000" size="small" style="width: 112px" />
            </div>
          </el-form-item>
        </el-form>
      </el-collapse-item>
    </el-collapse>

    <!-- NexVia 统一右侧抽屉：添加 / 编辑订阅源（远程订阅与本地节点合一） -->
    <el-drawer
      v-model="drawerOpen"
      :title="editForm.id ? '编辑订阅源' : '添加订阅源'"
      size="560px"
      destroy-on-close
    >
      <el-form :model="editForm" label-position="top" :disabled="readonly">
        <el-form-item label="订阅源名称" required>
          <el-input v-model="editForm.name" placeholder="例如：主力机场 / 自建节点" />
        </el-form-item>

        <el-form-item label="订阅类型">
          <el-radio-group v-model="editForm.type" size="small">
            <el-radio-button value="remote">远程订阅 (URL)</el-radio-button>
            <el-radio-button value="local">本地节点 (文本导入)</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <template v-if="editForm.type === 'remote'">
          <el-form-item label="订阅地址 (URL)" required>
            <el-input v-model="editForm.url" placeholder="https://..." />
          </el-form-item>
          <el-form-item label="拉取出站">
            <el-radio-group v-model="editForm.outbound_mode" size="small">
              <el-radio-button value="direct_wan">直连</el-radio-button>
              <el-radio-button value="strict_proxy">代理</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="User-Agent（可选）">
            <el-input v-model="editForm.user_agent" placeholder="默认 sing-box/1.15，可填 clash.meta" />
          </el-form-item>
        </template>

        <template v-else>
          <el-form-item label="节点内容（支持多行 URI / Clash YAML / sing-box JSON / Base64）" required>
            <el-input
              v-model="editForm.payload"
              type="textarea"
              :rows="8"
              class="nx-mono"
              placeholder="粘贴 vless:// / vmess:// / trojan:// / ss:// / hysteria2:// 节点链接或 JSON..."
            />
          </el-form-item>
        </template>

        <el-form-item label="启用并参与区域分组">
          <div style="display: flex; flex-direction: column; gap: 8px; width: 100%">
            <el-switch v-model="editForm.enabled" active-text="启用此订阅源" />
            <el-checkbox-group v-model="editForm.allowed_regions">
              <el-checkbox v-for="reg in regionColumns" :key="reg" :value="reg">{{ regionLabel(reg) }}</el-checkbox>
            </el-checkbox-group>
          </div>
        </el-form-item>

        <el-divider content-position="left">节点域名解析 DNS</el-divider>

        <el-form-item label="DNS 绑定模式">
          <el-radio-group v-model="editForm.dns.mode" size="small">
            <el-radio-button value="none">跟随默认</el-radio-button>
            <el-radio-button value="profile">模板已有 DNS</el-radio-button>
            <el-radio-button value="dedicated">专用自建 DNS</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <el-form-item v-if="editForm.dns.mode === 'profile'" label="模板 DNS 标签">
          <el-select v-model="editForm.dns.tag" placeholder="选择 main-profile.json 中的 DNS 标签" style="width: 100%">
            <el-option v-for="t in profileDnsTags" :key="t" :label="t" :value="t" />
          </el-select>
        </el-form-item>

        <template v-if="editForm.dns.mode === 'dedicated'">
          <el-form-item label="协议与服务器地址">
            <div style="display: flex; gap: 8px; width: 100%">
              <el-select v-model="editForm.dns.type" style="width: 110px">
                <el-option label="DoH" value="https" />
                <el-option label="DoT" value="tls" />
                <el-option label="UDP" value="udp" />
                <el-option label="TCP" value="tcp" />
              </el-select>
              <el-input v-model="editForm.dns.server" placeholder="例如 dns.example.com 或 223.5.5.5" style="flex: 1" />
            </div>
          </el-form-item>
          <el-form-item label="前置解析器（当服务器为域名时）">
            <el-select v-model="editForm.dns.domain_resolver" clearable allow-create filterable placeholder="例如 Ali-DNS" style="width: 100%">
              <el-option v-for="t in profileDnsTags" :key="t" :label="t" :value="t" />
            </el-select>
          </el-form-item>
        </template>

        <div v-if="drawerTestMsg" class="nx-notice-bar" :class="{ warn: !drawerTestOk }" style="margin-top: 8px">
          <span>ⓘ</span>
          <div>{{ drawerTestMsg }}</div>
        </div>
      </el-form>

      <template #footer>
        <div style="display: flex; justify-content: space-between; width: 100%; gap: 8px; flex-wrap: wrap">
          <el-button size="small" :loading="testingDrawer" @click="testDrawerSource">测试连通性</el-button>
          <div style="display: flex; gap: 8px">
            <el-button size="small" @click="drawerOpen = false">取消</el-button>
            <el-button size="small" type="primary" :disabled="readonly" :loading="savingDrawer" @click="saveDrawer">
              保存订阅源
            </el-button>
          </div>
        </div>
      </template>
    </el-drawer>

    <!-- 快照节点预览弹窗（按源标签分页） -->
    <el-dialog v-model="snapshotOpen" title="快照节点预览" width="76%" top="6vh">
      <div style="display: flex; align-items: center; justify-content: space-between; gap: 8px; margin-bottom: 10px; flex-wrap: wrap">
        <el-radio-group v-model="snapshotSourceFilter" size="small">
          <el-radio-button value="__all__">全部 ({{ allSnapshotNodes.length }})</el-radio-button>
          <el-radio-button v-for="s in subscriptions" :key="s.id" :value="s.id">
            {{ s.name }} ({{ countBySource(s.id) }})
          </el-radio-button>
        </el-radio-group>
        <el-input v-model="snapshotKeyword" size="small" clearable placeholder="搜索节点..." style="width: 200px" />
      </div>

      <el-table :data="filteredSnapshotNodes" size="small" border max-height="55vh" empty-text="暂无节点快照">
        <el-table-column prop="name" label="节点名称" min-width="220" show-overflow-tooltip />
        <el-table-column prop="type" label="协议" width="100" />
        <el-table-column label="服务器" min-width="180" show-overflow-tooltip>
          <template #default="{ row }">
            <span class="nx-mono">{{ row.server }}:{{ row.port }}</span>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { confirmDanger } from '../../../core/confirm'
import { notifyError, notifySuccess } from '../../../core/notify'

const props = defineProps<{ role?: string }>()
const readonly = computed(() => props.role === 'readonly')

const loading = ref(false)
const savingAll = ref(false)
const refreshingAll = ref(false)
const savingDrawer = ref(false)
const testingDrawer = ref(false)
const busy = computed(() => savingAll.value || refreshingAll.value || savingDrawer.value)

const globalRefreshMode = ref<'direct_wan' | 'strict_proxy'>('direct_wan')
const subscriptions = ref<any[]>([])
const totalNodes = ref(0)
const profileDnsTags = ref<string[]>([])
const expandedPolicies = ref<string[]>([])

const matrix = reactive({
  region_keywords: {
    HK: ['HK', 'Hong Kong', 'HongKong', '香港'],
    TW: ['TW', 'Taiwan', '台湾', '台灣'],
    SG: ['SG', 'Singapore', '新加坡', '狮城'],
    JP: ['JP', 'Japan', '日本'],
    US: ['US', 'USA', 'United States', '美国', '美國'],
  } as Record<string, string[]>,
  banned_keywords: '',
  urltest_url: 'https://www.gstatic.com/generate_204',
  urltest_interval: '3m',
  urltest_tolerance: 150,
  rate_filter: { enabled: true, threshold: 1.5 },
})

const newRegionCode = ref('')
const newRegionKws = ref('')

const drawerOpen = ref(false)
const drawerTestMsg = ref('')
const drawerTestOk = ref(true)
const editForm = reactive({
  id: '',
  name: '',
  type: 'remote' as 'remote' | 'local',
  url: '',
  payload: '',
  outbound_mode: 'direct_wan' as 'direct_wan' | 'strict_proxy',
  user_agent: '',
  enabled: true,
  allowed_regions: ['HK', 'TW', 'SG', 'JP', 'US'] as string[],
  dns: {
    mode: 'none' as 'none' | 'profile' | 'dedicated',
    tag: '',
    type: 'https',
    server: '',
    domain_resolver: '',
  },
})

const snapshotOpen = ref(false)
const snapshotSourceFilter = ref('__all__')
const snapshotKeyword = ref('')
const allSnapshotNodes = ref<any[]>([])

const flagMap: Record<string, string> = {
  HK: '🇭🇰',
  TW: '🇹🇼',
  SG: '🇸🇬',
  JP: '🇯🇵',
  US: '🇺🇸',
  KR: '🇰🇷',
  UK: '🇬🇧',
  DE: '🇩🇪',
  FR: '🇫🇷',
}

const regionColumns = computed(() => Object.keys(matrix.region_keywords || {}))

function regionLabel(code: string): string {
  return flagMap[code] ? `${flagMap[code]} ${code}` : code
}

function shortUrl(u?: string): string {
  if (!u) return '-'
  const clean = u.replace(/^https?:\/\//i, '')
  return clean.length > 64 ? `${clean.slice(0, 61)}...` : clean
}

function formatBytes(n?: number): string {
  const b = Number(n || 0)
  if (b >= 1024 * 1024 * 1024) return `${(b / (1024 * 1024 * 1024)).toFixed(1)} GB`
  if (b >= 1024 * 1024) return `${(b / (1024 * 1024)).toFixed(1)} MB`
  return `${Math.round(b / 1024)} KB`
}

function hasRegion(row: any, reg: string): boolean {
  return Array.isArray(row.allowed_regions) && row.allowed_regions.includes(reg)
}

function toggleRegion(row: any, reg: string, checked: boolean) {
  const cur = new Set<string>(Array.isArray(row.allowed_regions) ? row.allowed_regions : [])
  if (checked) cur.add(reg)
  else cur.delete(reg)
  row.allowed_regions = Array.from(cur)
}

function addRegionColumn() {
  const code = newRegionCode.value.trim().toUpperCase()
  if (!/^[A-Z0-9_-]{2,8}$/.test(code)) {
    notifyError('区域代码格式无效', '仅支持 2-8 位字母或数字，如 KR、DE')
    return
  }
  if (matrix.region_keywords[code]) {
    notifyError('区域代码已存在', code)
    return
  }
  const kws = newRegionKws.value
    .split(/[,，]/)
    .map((s) => s.trim())
    .filter(Boolean)
  matrix.region_keywords[code] = kws.length > 0 ? kws : [code]
  newRegionCode.value = ''
  newRegionKws.value = ''
}

function removeRegionColumn(code: string) {
  delete matrix.region_keywords[code]
  for (const s of subscriptions.value) {
    if (Array.isArray(s.allowed_regions)) {
      s.allowed_regions = s.allowed_regions.filter((r: string) => r !== code)
    }
  }
}

async function loadAll() {
  loading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/subscriptions')
    subscriptions.value = (res?.subscriptions || []).map((s: any) => ({
      ...s,
      type: s.type || 'remote',
      allowed_regions: Array.isArray(s.allowed_regions) ? s.allowed_regions : [...regionColumns.value],
    }))
    totalNodes.value = res?.total_nodes || 0
    profileDnsTags.value = res?.profile_dns_tags || []
    if (res?.matrix) {
      if (res.matrix.region_keywords && Object.keys(res.matrix.region_keywords).length > 0) {
        matrix.region_keywords = res.matrix.region_keywords
      }
      matrix.banned_keywords = res.matrix.banned_keywords || ''
      matrix.urltest_url = res.matrix.urltest_url || 'https://www.gstatic.com/generate_204'
      matrix.urltest_interval = res.matrix.urltest_interval || '3m'
      matrix.urltest_tolerance = res.matrix.urltest_tolerance || 150
      if (res.matrix.rate_filter) Object.assign(matrix.rate_filter, res.matrix.rate_filter)
    }
  } catch (e: any) {
    notifyError('加载订阅管理失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function saveAllSettings() {
  savingAll.value = true
  try {
    const rows = subscriptions.value.map((s) => ({
      id: s.id,
      enabled: !!s.enabled,
      allowed_regions: Array.isArray(s.allowed_regions) ? s.allowed_regions : [],
    }))
    await Promise.all([
      apiRequest('/api/v1/nexproxy/subscriptions/matrix', { method: 'POST', body: JSON.stringify({ rows }) }),
      apiRequest('/api/v1/nexproxy/matrix', { method: 'POST', body: JSON.stringify({ ...matrix }) }),
    ])
    notifySuccess('已保存订阅矩阵与过滤设置')
    await loadAll()
  } catch (e: any) {
    notifyError('保存订阅设置失败', formatErrorMessage(e))
  } finally {
    savingAll.value = false
  }
}

async function refreshAllSources() {
  refreshingAll.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/subscriptions/refresh-all', { method: 'POST', body: '{}' })
    if ((res?.fail_count || 0) > 0) {
      notifyError(`刷新完成：成功 ${res.ok_count || 0} / 失败 ${res.fail_count}`, (res.errors || []).slice(0, 2).join('；'))
    } else {
      notifySuccess(`节点快照刷新完成（共 ${res?.total_nodes || 0} 个节点）`)
    }
    await loadAll()
  } catch (e: any) {
    notifyError('刷新节点快照失败', formatErrorMessage(e))
  } finally {
    refreshingAll.value = false
  }
}

function openDrawer(row?: any) {
  drawerTestMsg.value = ''
  if (row) {
    editForm.id = row.id
    editForm.name = row.name || ''
    editForm.type = row.type === 'local' ? 'local' : 'remote'
    editForm.url = row.url || ''
    editForm.payload = row.payload || ''
    editForm.outbound_mode = row.outbound_mode === 'strict_proxy' ? 'strict_proxy' : 'direct_wan'
    editForm.user_agent = row.user_agent || ''
    editForm.enabled = row.enabled !== false
    editForm.allowed_regions = Array.isArray(row.allowed_regions) ? [...row.allowed_regions] : [...regionColumns.value]
    editForm.dns = {
      mode: row.dns?.mode || 'none',
      tag: row.dns?.tag || '',
      type: row.dns?.type || 'https',
      server: row.dns?.server || '',
      domain_resolver: row.dns?.domain_resolver || '',
    }
  } else {
    editForm.id = ''
    editForm.name = ''
    editForm.type = 'remote'
    editForm.url = ''
    editForm.payload = ''
    editForm.outbound_mode = globalRefreshMode.value
    editForm.user_agent = ''
    editForm.enabled = true
    editForm.allowed_regions = [...regionColumns.value]
    editForm.dns = { mode: 'none', tag: '', type: 'https', server: '', domain_resolver: '' }
  }
  drawerOpen.value = true
}

async function testDrawerSource() {
  testingDrawer.value = true
  drawerTestMsg.value = ''
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/subscriptions/test', {
      method: 'POST',
      body: JSON.stringify({
        type: editForm.type,
        url: editForm.url,
        payload: editForm.payload,
        user_agent: editForm.user_agent,
        outbound_mode: editForm.outbound_mode,
      }),
    })
    drawerTestOk.value = true
    drawerTestMsg.value = `测试通过：识别格式 ${res?.format || '-'}，解析出 ${res?.node_count || 0} 个有效节点${res?.latency_ms != null ? `（耗时 ${res.latency_ms} ms）` : ''}`
  } catch (e: any) {
    drawerTestOk.value = false
    drawerTestMsg.value = formatErrorMessage(e)
  } finally {
    testingDrawer.value = false
  }
}

async function saveDrawer() {
  savingDrawer.value = true
  try {
    const payload: any = {
      id: editForm.id,
      name: editForm.name,
      type: editForm.type,
      url: editForm.type === 'remote' ? editForm.url : '',
      payload: editForm.type === 'local' ? editForm.payload : '',
      outbound_mode: editForm.outbound_mode,
      user_agent: editForm.user_agent,
      enabled: editForm.enabled,
      allowed_regions: editForm.allowed_regions,
      dns: editForm.dns.mode === 'none' ? { mode: 'none' } : { ...editForm.dns },
    }
    await apiRequest('/api/v1/nexproxy/subscriptions', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    drawerOpen.value = false
    notifySuccess(editForm.id ? '已更新订阅源' : '已添加订阅源')
    await loadAll()
  } catch (e: any) {
    notifyError('保存订阅源失败', formatErrorMessage(e))
  } finally {
    savingDrawer.value = false
  }
}

async function testRow(row: any) {
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/subscriptions/test', {
      method: 'POST',
      body: JSON.stringify({
        type: row.type || 'remote',
        url: row.url,
        payload: row.payload,
        user_agent: row.user_agent,
        outbound_mode: row.outbound_mode || globalRefreshMode.value,
      }),
    })
    notifySuccess(`${row.name} 测试通过`, `识别 ${res?.format || '-'}，解析 ${res?.node_count || 0} 个节点`)
  } catch (e: any) {
    notifyError(`${row.name} 测试失败`, formatErrorMessage(e))
  }
}

async function refreshOne(row: any) {
  try {
    if (row.type === 'local') {
      await apiRequest('/api/v1/nexproxy/subscriptions', { method: 'POST', body: JSON.stringify(row) })
      notifySuccess(`已重新解析本地节点源 ${row.name}`)
    } else {
      const res = await apiRequest<any>('/api/v1/nexproxy/subscriptions/fetch', {
        method: 'POST',
        body: JSON.stringify({ id: row.id }),
      })
      notifySuccess(`${row.name} 刷新成功`, `有效节点 ${res?.final_count || 0} 个`)
    }
    await loadAll()
  } catch (e: any) {
    notifyError(`${row.name} 刷新失败（已保留旧快照）`, formatErrorMessage(e))
    await loadAll()
  }
}

async function deleteRow(row: any) {
  const ok = await confirmDanger({
    title: '删除订阅源',
    message: `确认删除订阅源「${row.name}」及其关联节点快照？`,
    confirmText: '确认删除',
  })
  if (!ok) return
  try {
    await apiRequest('/api/v1/nexproxy/subscriptions/delete', {
      method: 'POST',
      body: JSON.stringify({ id: row.id }),
    })
    notifySuccess(`已删除订阅源 ${row.name}`)
    await loadAll()
  } catch (e: any) {
    notifyError('删除订阅源失败', formatErrorMessage(e))
  }
}

async function openSnapshotPreview(sourceId: string) {
  snapshotSourceFilter.value = sourceId
  snapshotKeyword.value = ''
  snapshotOpen.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/nodes')
    allSnapshotNodes.value = res?.nodes || []
  } catch (e: any) {
    notifyError('读取节点快照失败', formatErrorMessage(e))
  }
}

function countBySource(sourceId: string): number {
  return allSnapshotNodes.value.filter((n) => n.source === sourceId).length
}

const filteredSnapshotNodes = computed(() => {
  const kw = snapshotKeyword.value.trim().toLowerCase()
  return allSnapshotNodes.value.filter((n) => {
    if (snapshotSourceFilter.value !== '__all__' && n.source !== snapshotSourceFilter.value) return false
    if (!kw) return true
    return String(n.name || '').toLowerCase().includes(kw) || String(n.server || '').toLowerCase().includes(kw)
  })
})

onMounted(loadAll)
</script>

<style scoped>
.np-top-bar,
.np-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}
.np-top-bar {
  margin-bottom: 12px;
}
.np-src-name {
  font-weight: 600;
  color: var(--nx-text, #0f172a);
}
.np-src-sub {
  margin-top: 2px;
  font-size: 12px;
}
.np-src-badges {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  margin-top: 4px;
}
.np-err-text {
  font-size: 12px;
  color: #dc2626;
  margin-top: 2px;
}
.np-row-ops {
  display: flex;
  justify-content: flex-end;
  gap: 4px;
  flex-wrap: nowrap;
}
.muted {
  color: var(--nx-muted, #64748b);
  font-size: 12px;
}
</style>
