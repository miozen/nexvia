<template>
  <div class="np-selectors" v-loading="loading">
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <strong>策略组与动态选择器</strong>
            <StatusBadge :tone="clashLive ? 'ok' : 'neutral'" :label="clashLive ? '控制面在线（支持实时切换）' : '控制面离线'" />
          </div>
          <div style="display: flex; gap: 8px">
            <el-button size="small" type="primary" :disabled="readonly" @click="openEditor(null)">新增策略组</el-button>
            <el-button size="small" @click="loadAll">
              <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新
            </el-button>
          </div>
        </div>
      </template>

      <el-table :data="groups" size="small" border empty-text="暂无策略组">
        <el-table-column prop="tag" label="策略组名称" min-width="140" />
        <el-table-column label="类型" width="100">
          <template #default="{ row }">
            <StatusBadge :tone="row.type === 'urltest' ? 'info' : 'ok'" :label="row.type === 'urltest' ? '自动测速' : '手动选择'" />
          </template>
        </el-table-column>
        <el-table-column label="成员来源" min-width="180" show-overflow-tooltip>
          <template #default="{ row }">
            <span class="muted">{{ summarizeGroup(row) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="匹配成员数" width="95">
          <template #default="{ row }"><span class="nx-mono">{{ resolvedMap[row.tag]?.members?.length || 0 }}</span></template>
        </el-table-column>
        <el-table-column label="运行态当前节点" min-width="200">
          <template #default="{ row }">
            <el-select
              v-if="clashLive && row.type === 'selector' && (resolvedMap[row.tag]?.members || []).length > 0"
              :model-value="resolvedMap[row.tag]?.now || ''"
              size="small"
              style="width: 180px"
              :disabled="readonly || busy"
              @change="(val: string) => switchNode(row.tag, val)"
            >
              <el-option v-for="m in resolvedMap[row.tag].members" :key="m" :label="m" :value="m" />
            </el-select>
            <span v-else class="nx-mono muted">{{ resolvedMap[row.tag]?.now || '—' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="{ row }">
            <el-button size="small" link :disabled="readonly" @click="openEditor(row)">编辑</el-button>
            <el-button size="small" type="danger" link :disabled="readonly || busy" @click="deleteGroup(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 自动地区分组预览 -->
    <el-card shadow="never">
      <template #header>
        <div class="np-card-head">
          <strong>自动地区分组（随节点快照动态生成）</strong>
          <span class="muted">共 {{ regionGroups.length }} 个地区组 · 未归类节点 {{ unmatchedNodes.length }} 个</span>
        </div>
      </template>
      <div v-if="regionGroups.length === 0" class="muted">暂无已归类地区节点，拉取订阅或导入节点后自动生成。</div>
      <div v-else class="region-grid">
        <div v-for="rg in regionGroups" :key="rg.tag" class="region-card">
          <div class="region-title">
            <strong>{{ rg.tag }}</strong>
            <StatusBadge tone="info" :label="`${rg.members.length} 节点`" />
          </div>
          <div class="muted nx-mono" style="margin-top: 4px">{{ rg.now ? `当前：${rg.now}` : '自动测速 (urltest)' }}</div>
        </div>
      </div>
    </el-card>

    <!-- 策略组编辑抽屉 -->
    <el-drawer v-model="editorOpen" :title="editForm.id ? `编辑策略组：${editForm.tag}` : '新增策略组'" size="min(560px, 100vw)">
      <el-form label-width="105px" size="small">
        <el-form-item label="策略组名称"><el-input v-model="editForm.tag" placeholder="例如 Proxy / AI-Service / Streaming" /></el-form-item>
        <el-form-item label="策略类型">
          <el-radio-group v-model="editForm.type">
            <el-radio-button value="selector">手动选择 (selector)</el-radio-button>
            <el-radio-button value="urltest">自动测速 (urltest)</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="成员模式">
          <el-radio-group v-model="editForm.mode">
            <el-radio-button value="dynamic">动态筛选</el-radio-button>
            <el-radio-button value="manual">手工指定</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <template v-if="editForm.mode === 'dynamic'">
          <el-form-item label="包含地区组">
            <el-checkbox-group v-model="editForm.include_regions">
              <el-checkbox v-for="r in regionKeys" :key="r.key" :value="r.key">{{ r.label }}</el-checkbox>
            </el-checkbox-group>
          </el-form-item>
          <el-form-item label="包含正则"><el-input v-model="editForm.include_regex" placeholder="可选，例如 美国|日本|GPT" /></el-form-item>
          <el-form-item label="排除正则"><el-input v-model="editForm.exclude_regex" placeholder="可选，例如 倍率|过期" /></el-form-item>
        </template>
        <el-form-item v-else label="静态成员">
          <el-input v-model="staticMembersText" type="textarea" :rows="4" placeholder="每行填写一个节点或策略组名称" />
        </el-form-item>
        <el-form-item label="包含直连">
          <el-switch v-model="editForm.include_direct" />
        </el-form-item>
        <template v-if="editForm.type === 'urltest'">
          <el-form-item label="测速间隔"><el-input v-model="editForm.interval" style="width: 120px" placeholder="5m" /></el-form-item>
          <el-form-item label="容差 (ms)"><el-input-number v-model="editForm.tolerance" :min="10" :max="2000" :step="10" /></el-form-item>
        </template>
        <el-form-item>
          <el-button type="primary" :loading="busy" @click="saveGroup">保存策略组</el-button>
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
const regionKeys = [
  { key: 'HK', label: '香港' },
  { key: 'TW', label: '台湾' },
  { key: 'JP', label: '日本' },
  { key: 'SG', label: '新加坡' },
  { key: 'US', label: '美国' },
  { key: 'KR', label: '韩国' },
  { key: 'EU', label: '欧洲' },
]

const loading = ref(false)
const busy = ref(false)
const clashLive = ref(false)
const groups = ref<any[]>([])
const regionGroups = ref<any[]>([])
const resolvedGroups = ref<any[]>([])
const unmatchedNodes = ref<string[]>([])

const resolvedMap = computed(() => {
  const m: Record<string, any> = {}
  for (const g of resolvedGroups.value) m[g.tag] = g
  return m
})

const editorOpen = ref(false)
const staticMembersText = ref('')
const editForm = reactive<any>({
  id: '',
  tag: '',
  type: 'selector',
  mode: 'dynamic',
  include_regions: [] as string[],
  include_regex: '',
  exclude_regex: '',
  include_direct: false,
  interval: '5m',
  tolerance: 50,
  enabled: true,
})

function summarizeGroup(row: any): string {
  if (row.mode === 'manual') return `手工指定 ${(row.static_members || []).length} 项`
  const parts: string[] = []
  if ((row.include_regions || []).length > 0) parts.push(`地区:${row.include_regions.join(',')}`)
  if (row.include_regex) parts.push(`匹配:${row.include_regex}`)
  if (row.exclude_regex) parts.push(`排除:${row.exclude_regex}`)
  if (row.include_direct) parts.push('含直连')
  return parts.join(' · ') || '全部节点'
}

async function loadAll() {
  loading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/selectors')
    groups.value = res?.groups || []
    regionGroups.value = res?.region_groups || []
    resolvedGroups.value = res?.resolved_groups || []
    unmatchedNodes.value = res?.unmatched_nodes || []
    clashLive.value = Boolean(res?.clash_api_live)
  } catch (e: any) {
    notifyError('加载策略组失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

function openEditor(row: any) {
  if (!row) {
    Object.assign(editForm, {
      id: '',
      tag: '',
      type: 'selector',
      mode: 'dynamic',
      include_regions: ['HK', 'JP', 'SG', 'US'],
      include_regex: '',
      exclude_regex: '',
      include_direct: false,
      interval: '5m',
      tolerance: 50,
      enabled: true,
    })
    staticMembersText.value = ''
  } else {
    Object.assign(editForm, {
      id: row.id,
      tag: row.tag,
      type: row.type || 'selector',
      mode: row.mode || 'dynamic',
      include_regions: [...(row.include_regions || [])],
      include_regex: row.include_regex || '',
      exclude_regex: row.exclude_regex || '',
      include_direct: Boolean(row.include_direct),
      interval: row.interval || '5m',
      tolerance: Number(row.tolerance || 50),
      enabled: row.enabled !== false,
    })
    staticMembersText.value = (row.static_members || []).join('\n')
  }
  editorOpen.value = true
}

async function saveGroup() {
  if (!editForm.tag.trim()) {
    notifyWarning('请填写策略组名称')
    return
  }
  busy.value = true
  try {
    const staticMembers = staticMembersText.value
      .split('\n')
      .map((s) => s.trim())
      .filter(Boolean)
    await apiRequest('/api/v1/nexproxy/selectors', {
      method: 'POST',
      body: JSON.stringify({ ...editForm, static_members: staticMembers }),
    })
    editorOpen.value = false
    notifySuccess('已保存策略组')
    await loadAll()
  } catch (e: any) {
    notifyError('保存策略组失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function deleteGroup(row: any) {
  const ok = await confirmDanger({
    title: `删除策略组：${row.tag}`,
    message: '确认删除该策略组？',
    confirmText: '确认删除',
  })
  if (!ok) return
  busy.value = true
  try {
    await apiRequest('/api/v1/nexproxy/selectors/delete', {
      method: 'POST',
      body: JSON.stringify({ id: row.id }),
    })
    notifySuccess('已删除策略组')
    await loadAll()
  } catch (e: any) {
    notifyError('删除策略组失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function switchNode(group: string, node: string) {
  busy.value = true
  try {
    await apiRequest('/api/v1/nexproxy/selectors/switch', {
      method: 'POST',
      body: JSON.stringify({ group, node }),
    })
    notifySuccess(`策略组「${group}」已切换至 ${node}`)
    await loadAll()
  } catch (e: any) {
    notifyError('切换节点失败', formatErrorMessage(e))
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
.region-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(210px, 1fr));
  gap: 10px;
}
.region-card {
  border: 1px solid var(--nx-border);
  border-radius: 8px;
  padding: 10px 12px;
  background: var(--nx-surface, #fff);
}
.region-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
