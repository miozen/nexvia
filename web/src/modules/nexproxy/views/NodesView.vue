<template>
  <div class="np-nodes" v-loading="loading">
    <el-card shadow="never">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <strong>节点管理</strong>
            <StatusBadge tone="info" :label="`显示 ${filteredNodes.length} / ${nodes.length} 个节点`" />
          </div>
          <div style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-button size="small" type="primary" :disabled="readonly" @click="openEditor(null)">新增手工节点</el-button>
            <el-button size="small" plain :disabled="readonly" @click="importOpen = true">导入节点链接</el-button>
            <el-button size="small" :loading="probing" :disabled="filteredNodes.length === 0" @click="probeBatch">批量测速</el-button>
            <el-button size="small" @click="loadAll">
              <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新
            </el-button>
          </div>
        </div>
      </template>

      <!-- 检索与筛选栏 -->
      <div class="np-filter-bar">
        <el-input v-model="keyword" size="small" placeholder="搜索节点名称或服务器地址" clearable style="width: 240px" />
        <el-select v-model="protoFilter" size="small" placeholder="全部协议" clearable style="width: 130px">
          <el-option v-for="p in protocols" :key="p" :label="p.toUpperCase()" :value="p" />
        </el-select>
        <el-select v-model="sourceFilter" size="small" placeholder="全部来源" clearable style="width: 160px">
          <el-option v-for="(label, key) in sourceNames" :key="key" :label="label" :value="key" />
        </el-select>
      </div>

      <el-table :data="filteredNodes" size="small" border empty-text="暂无节点，请先在「订阅管理」拉取订阅或新增手工节点">
        <el-table-column prop="name" label="节点名称" min-width="190" show-overflow-tooltip />
        <el-table-column label="协议" width="110">
          <template #default="{ row }">
            <StatusBadge tone="info" :label="String(row.type || '').toUpperCase()" />
          </template>
        </el-table-column>
        <el-table-column label="服务器" min-width="180" show-overflow-tooltip>
          <template #default="{ row }"><span class="nx-mono">{{ row.server }}:{{ row.port }}</span></template>
        </el-table-column>
        <el-table-column label="来源" width="120" show-overflow-tooltip>
          <template #default="{ row }">
            <StatusBadge :tone="row.source === 'manual' ? 'ok' : 'neutral'" :label="sourceNames[row.source] || row.source || '订阅'" />
          </template>
        </el-table-column>
        <el-table-column label="延迟" width="130">
          <template #default="{ row }">
            <template v-if="probeMap[row.id]">
              <StatusBadge
                :tone="probeMap[row.id].ok ? (probeMap[row.id].latency_ms < 200 ? 'ok' : 'warn') : 'err'"
                :label="probeMap[row.id].ok ? `${probeMap[row.id].latency_ms} ms` : '不可达'"
              />
              <span class="muted" style="margin-left: 4px; font-size: 11px">{{ probeMap[row.id].method === 'clash_api' ? '代理' : 'TCP' }}</span>
            </template>
            <span v-else class="muted">—</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="155" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" link :loading="probing" @click="probeOne(row)">测速</el-button>
            <template v-if="row.source === 'manual'">
              <el-button size="small" link :disabled="readonly" @click="openEditor(row)">编辑</el-button>
              <el-button size="small" type="danger" link :disabled="readonly || busy" @click="deleteManual(row)">删除</el-button>
            </template>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 手工节点编辑抽屉 -->
    <el-drawer v-model="editorOpen" :title="editForm.id ? `编辑手工节点：${editForm.name}` : '新增手工节点'" size="min(560px, 100vw)">
      <el-form label-width="105px" size="small">
        <el-form-item label="节点名称"><el-input v-model="editForm.name" placeholder="例如 香港自建-VLESS" /></el-form-item>
        <el-form-item label="协议类型">
          <el-select v-model="editForm.type" style="width: 160px">
            <el-option v-for="p in protocols" :key="p" :label="p.toUpperCase()" :value="p" />
          </el-select>
        </el-form-item>
        <el-form-item label="服务器地址"><el-input v-model="editForm.server" placeholder="example.com 或 IP" /></el-form-item>
        <el-form-item label="端口"><el-input-number v-model="editForm.port" :min="1" :max="65535" /></el-form-item>
        <el-form-item v-if="['vless', 'vmess', 'tuic'].includes(editForm.type)" label="UUID">
          <el-input v-model="editForm.params.uuid" />
        </el-form-item>
        <el-form-item v-if="['trojan', 'shadowsocks', 'hysteria2', 'tuic', 'anytls'].includes(editForm.type)" label="密码">
          <el-input v-model="editForm.params.password" type="password" show-password />
        </el-form-item>
        <el-form-item v-if="editForm.type === 'shadowsocks'" label="加密方式">
          <el-input v-model="editForm.params.method" placeholder="例如 2022-blake3-aes-128-gcm" />
        </el-form-item>
        <el-form-item label="安全传输">
          <el-select v-model="editForm.params.security" clearable style="width: 160px" placeholder="默认 / 自动">
            <el-option label="TLS" value="tls" />
            <el-option label="Reality" value="reality" />
          </el-select>
        </el-form-item>
        <el-form-item label="SNI"><el-input v-model="editForm.params.sni" placeholder="可选" /></el-form-item>
        <template v-if="editForm.params.security === 'reality'">
          <el-form-item label="Public Key"><el-input v-model="editForm.params.pbk" /></el-form-item>
          <el-form-item label="Short ID"><el-input v-model="editForm.params.sid" /></el-form-item>
        </template>
        <el-form-item label="跳过证书校验">
          <el-switch :model-value="editForm.params.skip_cert_verify === 'true'" @change="(v: any) => (editForm.params.skip_cert_verify = v ? 'true' : '')" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="busy" @click="saveManual">保存节点</el-button>
          <el-button @click="editorOpen = false">取消</el-button>
        </el-form-item>
      </el-form>
    </el-drawer>

    <!-- 快捷导入 URI 弹窗 -->
    <el-dialog v-model="importOpen" title="导入节点链接（作为手工节点保存）" width="min(560px, 95vw)">
      <el-input
        v-model="importRaw"
        type="textarea"
        :rows="6"
        placeholder="粘贴一条或多条 vless://、vmess://、trojan://、ss://、hysteria2://、tuic://、anytls:// 链接"
      />
      <template #footer>
        <el-button @click="importOpen = false">取消</el-button>
        <el-button type="primary" :loading="busy" @click="doImport">确认导入</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { confirmDanger } from '../../../core/confirm'
import { notifyError, notifySuccess, notifyWarning } from '../../../core/notify'
import NxIcon from '../../../core/NxIcon.vue'
import StatusBadge from '../../../core/StatusBadge.vue'

const props = defineProps<{ role?: string }>()
const readonly = computed(() => props.role === 'readonly')
const protocols = ['vless', 'vmess', 'trojan', 'shadowsocks', 'hysteria2', 'tuic', 'anytls']

const loading = ref(false)
const busy = ref(false)
const probing = ref(false)
const nodes = ref<any[]>([])
const sourceNames = ref<Record<string, string>>({ manual: '手工节点' })
const probeMap = reactive<Record<string, any>>({})

const keyword = ref('')
const protoFilter = ref('')
const sourceFilter = ref('')

const editorOpen = ref(false)
const editForm = reactive<{ id: string; name: string; type: string; server: string; port: number; params: Record<string, string> }>({
  id: '',
  name: '',
  type: 'vless',
  server: '',
  port: 443,
  params: {},
})

const importOpen = ref(false)
const importRaw = ref('')

const filteredNodes = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return nodes.value.filter((n) => {
    if (protoFilter.value && n.type !== protoFilter.value) return false
    if (sourceFilter.value && n.source !== sourceFilter.value) return false
    if (kw && !String(n.name || '').toLowerCase().includes(kw) && !String(n.server || '').toLowerCase().includes(kw)) return false
    return true
  })
})

async function loadAll() {
  loading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/nodes')
    nodes.value = res?.nodes || []
    sourceNames.value = res?.source_names || { manual: '手工节点' }
  } catch (e: any) {
    notifyError('加载节点列表失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

function openEditor(row: any) {
  if (!row) {
    editForm.id = ''
    editForm.name = ''
    editForm.type = 'vless'
    editForm.server = ''
    editForm.port = 443
    editForm.params = {}
  } else {
    editForm.id = row.id
    editForm.name = row.name
    editForm.type = row.type
    editForm.server = row.server
    editForm.port = Number(row.port || 443)
    editForm.params = { ...(row.params || {}) }
  }
  editorOpen.value = true
}

async function saveManual() {
  if (!editForm.name.trim() || !editForm.server.trim()) {
    notifyWarning('请填写节点名称和服务器地址')
    return
  }
  busy.value = true
  try {
    await apiRequest('/api/v1/nexproxy/nodes/manual', {
      method: 'POST',
      body: JSON.stringify({ ...editForm }),
    })
    editorOpen.value = false
    notifySuccess('已保存手工节点')
    await loadAll()
  } catch (e: any) {
    notifyError('保存手工节点失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function deleteManual(row: any) {
  const ok = await confirmDanger({
    title: `删除手工节点：${row.name}`,
    message: '确认永久删除该手工节点？',
    confirmText: '确认删除',
  })
  if (!ok) return
  busy.value = true
  try {
    await apiRequest('/api/v1/nexproxy/nodes/manual/delete', {
      method: 'POST',
      body: JSON.stringify({ id: row.id }),
    })
    notifySuccess('已删除手工节点')
    await loadAll()
  } catch (e: any) {
    notifyError('删除节点失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function doImport() {
  if (!importRaw.value.trim()) {
    notifyWarning('请粘贴节点链接')
    return
  }
  busy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/nodes/manual/import', {
      method: 'POST',
      body: JSON.stringify({ raw: importRaw.value }),
    })
    importOpen.value = false
    importRaw.value = ''
    notifySuccess(`成功导入 ${res.count || 0} 个手工节点`)
    await loadAll()
  } catch (e: any) {
    notifyError('导入节点失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function probeIDs(ids: string[]) {
  if (ids.length === 0) return
  probing.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/nodes/probe', {
      method: 'POST',
      body: JSON.stringify({ node_ids: ids }),
    })
    for (const r of res?.results || []) {
      probeMap[r.node_id] = r
    }
  } catch (e: any) {
    notifyError('节点测速失败', formatErrorMessage(e))
  } finally {
    probing.value = false
  }
}

function probeOne(row: any) {
  void probeIDs([row.id])
}

function probeBatch() {
  void probeIDs(filteredNodes.value.slice(0, 20).map((n) => n.id))
}

onMounted(loadAll)
</script>

<style scoped>
.np-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}
.np-filter-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
