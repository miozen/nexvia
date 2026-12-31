<template>
  <div class="np-subs" v-loading="loading">
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 8px">
            <strong>订阅列表</strong>
            <StatusBadge tone="info" :label="`共 ${subscriptions.length} 条订阅 · ${totalNodes} 个节点`" />
          </div>
          <div style="display: flex; gap: 8px">
            <el-button size="small" type="primary" :disabled="readonly" @click="openEditor(null)">新增订阅</el-button>
            <el-button size="small" @click="loadAll">
              <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新
            </el-button>
          </div>
        </div>
      </template>

      <div class="nx-notice-bar" style="margin-bottom: 12px">
        <span>ⓘ</span>
        <div>
          内置原生订阅转换引擎，自动识别 Clash YAML / sing-box JSON / URI 列表 / Base64；拉取失败或节点数为 0 时自动保留上一次有效节点快照，不破坏当前运行配置。
        </div>
      </div>

      <el-table :data="subscriptions" size="small" border empty-text="尚未添加订阅，点击右上角「新增订阅」开始配置">
        <el-table-column prop="name" label="名称" min-width="130" show-overflow-tooltip />
        <el-table-column label="出站策略" width="90">
          <template #default="{ row }">
            <StatusBadge :tone="row.outbound_mode === 'strict_proxy' ? 'info' : 'neutral'" :label="row.outbound_mode === 'strict_proxy' ? '代理' : '直连'" />
          </template>
        </el-table-column>
        <el-table-column label="节点数" width="80">
          <template #default="{ row }"><span class="nx-mono">{{ row.node_count || 0 }}</span></template>
        </el-table-column>
        <el-table-column label="流量与到期" min-width="190">
          <template #default="{ row }">
            <span v-if="row.traffic" class="nx-mono" style="font-size: 12px">
              已用 {{ formatBytes(row.traffic.used) }} / {{ row.traffic.total ? formatBytes(row.traffic.total) : '不限' }}
              <template v-if="row.traffic.expire"> · {{ formatDate(row.traffic.expire) }}</template>
            </span>
            <span v-else class="muted">—</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="95">
          <template #default="{ row }">
            <StatusBadge
              :tone="row.last_status === 'ok' ? 'ok' : row.last_status === 'error' ? 'err' : 'neutral'"
              :label="row.last_status === 'ok' ? '正常' : row.last_status === 'error' ? '失败' : '待拉取'"
            />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="185" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" link :disabled="readonly || busy" @click="fetchSub(row)">拉取更新</el-button>
            <el-button size="small" link :disabled="readonly" @click="openEditor(row)">编辑</el-button>
            <el-button size="small" type="danger" link :disabled="readonly || busy" @click="deleteSub(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 原文 / 离线转换预览 -->
    <el-card shadow="never">
      <template #header>
        <div class="np-card-head">
          <strong>原生转换引擎测试预览</strong>
          <el-button size="small" type="primary" plain :loading="busy" @click="runPreview">执行转换预览</el-button>
        </div>
      </template>
      <el-input
        v-model="previewRaw"
        type="textarea"
        :rows="5"
        placeholder="粘贴任意 Clash YAML、sing-box JSON、URI 列表或 Base64 订阅原文测试解析与算子效果（不会落盘）"
        class="np-mono-input"
      />
      <div v-if="previewResult" class="nx-notice-bar ok" style="margin-top: 10px">
        <StatusBadge tone="ok" :label="`识别格式：${previewResult.format}`" />
        <div style="margin-left: 6px">
          原始解析 {{ previewResult.raw_count }} 个节点，转换输出 {{ previewResult.final_count }} 个节点（跳过 {{ previewResult.skipped }}）。
        </div>
      </div>
    </el-card>

    <!-- 新增 / 编辑订阅抽屉 -->
    <el-drawer v-model="editorOpen" :title="editForm.id ? `编辑订阅：${editForm.name}` : '新增订阅'" size="min(620px, 100vw)">
      <el-form label-width="105px" size="small">
        <el-form-item label="订阅名称">
          <el-input v-model="editForm.name" placeholder="例如 主机场订阅 或 Sub-Store 内网订阅" />
        </el-form-item>
        <el-form-item label="订阅地址">
          <el-input v-model="editForm.url" placeholder="https://... 或 http://10.10.10.1:3001/..." />
        </el-form-item>
        <el-form-item label="拉取出站">
          <el-select v-model="editForm.outbound_mode" style="width: 130px">
            <el-option label="直连" value="direct_wan" />
            <el-option label="代理" value="strict_proxy" />
          </el-select>
          <div class="nx-field-hint">选择「代理」时，若代理不可用将报错中止并保留旧快照，不会自动降级直连。</div>
        </el-form-item>
        <el-form-item label="User-Agent">
          <el-input v-model="editForm.user_agent" placeholder="可选，默认 NexProxy/1.0 sing-box" />
        </el-form-item>
        <el-divider>内置转换算子</el-divider>
        <el-form-item label="排除正则">
          <el-input v-model="opExcludeRegex" placeholder="可选，例如 /过期|剩余|官网/i" />
        </el-form-item>
        <el-form-item label="国旗标注">
          <el-switch v-model="opAddFlag" />
          <span class="muted" style="margin-left: 8px">自动根据地区关键字补齐国旗 Emoji</span>
        </el-form-item>
        <el-form-item label="同名去重">
          <el-select v-model="opDedupMode" style="width: 160px">
            <el-option label="不处理" value="" />
            <el-option label="自动编号重命名" value="rename" />
            <el-option label="删除重复节点" value="delete" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="busy" @click="saveSub">保存订阅</el-button>
          <el-button @click="editorOpen = false">取消</el-button>
        </el-form-item>
      </el-form>
    </el-drawer>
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

const loading = ref(false)
const busy = ref(false)
const subscriptions = ref<any[]>([])
const totalNodes = ref(0)

const editorOpen = ref(false)
const editForm = reactive({
  id: '',
  name: '',
  url: '',
  enabled: true,
  outbound_mode: 'direct_wan',
  user_agent: '',
})
const opExcludeRegex = ref('')
const opAddFlag = ref(true)
const opDedupMode = ref('rename')

const previewRaw = ref('')
const previewResult = ref<any>(null)

function formatBytes(b?: number): string {
  const n = Number(b || 0)
  if (n >= 1024 ** 3) return `${(n / 1024 ** 3).toFixed(2)} GiB`
  if (n >= 1024 ** 2) return `${(n / 1024 ** 2).toFixed(1)} MiB`
  return `${n} B`
}

function formatDate(ts?: number): string {
  if (!ts) return ''
  return new Date(ts * 1000).toLocaleDateString('zh-CN')
}

async function loadAll() {
  loading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/subscriptions')
    subscriptions.value = res?.subscriptions || []
    totalNodes.value = Number(res?.total_nodes || 0)
  } catch (e: any) {
    notifyError('加载订阅列表失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

function openEditor(row: any) {
  if (!row) {
    editForm.id = ''
    editForm.name = ''
    editForm.url = ''
    editForm.enabled = true
    editForm.outbound_mode = 'direct_wan'
    editForm.user_agent = ''
    opExcludeRegex.value = ''
    opAddFlag.value = true
    opDedupMode.value = 'rename'
  } else {
    editForm.id = row.id
    editForm.name = row.name
    editForm.url = row.url
    editForm.enabled = row.enabled !== false
    editForm.outbound_mode = row.outbound_mode || 'direct_wan'
    editForm.user_agent = row.user_agent || ''
    const ops = Array.isArray(row.operators) ? row.operators : []
    const ex = ops.find((o: any) => o.type === 'regex_filter' && o.inverse)
    opExcludeRegex.value = ex?.pattern || ''
    opAddFlag.value = ops.some((o: any) => o.type === 'flag' && o.mode !== 'remove')
    const dd = ops.find((o: any) => o.type === 'handle_duplicate')
    opDedupMode.value = dd?.mode || ''
  }
  editorOpen.value = true
}

function buildOperators() {
  const ops: any[] = []
  if (opExcludeRegex.value.trim()) {
    ops.push({ type: 'regex_filter', pattern: opExcludeRegex.value.trim(), inverse: true })
  }
  if (opAddFlag.value) {
    ops.push({ type: 'flag', mode: 'add' })
  }
  if (opDedupMode.value) {
    ops.push({ type: 'handle_duplicate', mode: opDedupMode.value })
  }
  return ops
}

async function saveSub() {
  if (!editForm.name.trim() || !editForm.url.trim()) {
    notifyWarning('请填写订阅名称与地址')
    return
  }
  busy.value = true
  try {
    await apiRequest('/api/v1/nexproxy/subscriptions', {
      method: 'POST',
      body: JSON.stringify({ ...editForm, operators: buildOperators() }),
    })
    editorOpen.value = false
    notifySuccess('已保存订阅配置')
    await loadAll()
  } catch (e: any) {
    notifyError('保存订阅失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function fetchSub(row: any) {
  busy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/subscriptions/fetch', {
      method: 'POST',
      body: JSON.stringify({ id: row.id }),
    })
    notifySuccess(`订阅「${row.name}」刷新成功，获取 ${res.final_count} 个节点`)
    await loadAll()
  } catch (e: any) {
    notifyError(`刷新订阅「${row.name}」失败（已保留旧快照）`, formatErrorMessage(e))
    await loadAll()
  } finally {
    busy.value = false
  }
}

async function deleteSub(row: any) {
  const ok = await confirmDanger({
    title: `删除订阅：${row.name}`,
    message: '删除后将同步清除该订阅对应的节点快照。确认继续？',
    confirmText: '确认删除',
  })
  if (!ok) return
  busy.value = true
  try {
    await apiRequest('/api/v1/nexproxy/subscriptions/delete', {
      method: 'POST',
      body: JSON.stringify({ id: row.id }),
    })
    notifySuccess(`已删除订阅「${row.name}」`)
    await loadAll()
  } catch (e: any) {
    notifyError('删除订阅失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function runPreview() {
  if (!previewRaw.value.trim()) {
    notifyWarning('请先粘贴订阅原文')
    return
  }
  busy.value = true
  try {
    previewResult.value = await apiRequest<any>('/api/v1/nexproxy/subscriptions/preview', {
      method: 'POST',
      body: JSON.stringify({ raw: previewRaw.value, operators: buildOperators() }),
    })
  } catch (e: any) {
    notifyError('转换预览失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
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
.np-mono-input :deep(textarea) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
}
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
