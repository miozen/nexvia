<template>
  <div class="np-panel" v-loading="loading">
    <!-- 顶部工具栏 -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <div class="np-panel-bar">
        <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
          <StatusBadge :tone="clashLive ? 'ok' : 'neutral'" :label="clashLive ? '代理接口在线' : '代理接口离线'" />
          <el-radio-group v-model="category" size="small">
            <el-radio-button value="all">全部</el-radio-button>
            <el-radio-button value="policy">策略组</el-radio-button>
            <el-radio-button value="region">地区组</el-radio-button>
          </el-radio-group>
          <el-input
            v-model="keyword"
            size="small"
            clearable
            placeholder="搜索代理组或节点..."
            style="width: 200px"
          />
        </div>
        <div style="display: flex; gap: 8px; flex-wrap: wrap">
          <el-button size="small" @click="toggleAllExpand">{{ allExpanded ? '全部收起' : '全部展开' }}</el-button>
          <el-button size="small" :loading="loading" @click="loadPanel">刷新</el-button>
          <el-button size="small" type="primary" plain :loading="testingAll" @click="probeAllNodes">全部测速</el-button>
        </div>
      </div>
    </el-card>

    <div v-if="!clashLive" class="nx-notice-bar warn" style="margin-bottom: 14px">
      <span>ⓘ</span>
      <div>
        当前代理控制接口离线，展示基于已保存配置与节点快照解析的分组结构；启动 sing-box 核心后可直接点击卡片实时切换节点与测速。
      </div>
    </div>

    <el-empty v-if="filteredGroups.length === 0" description="暂无匹配的代理组，请先在「配置管理」配置订阅并生成配置" />

    <!-- 双列卡片式代理组 -->
    <div v-else class="np-group-grid">
      <el-card v-for="g in filteredGroups" :key="g.tag" shadow="never" class="np-group-card">
        <template #header>
          <div class="np-group-head" @click="toggleGroup(g.tag)">
            <div>
              <div class="np-group-title">{{ g.tag }}</div>
              <div class="np-group-sub">
                {{ g.type === 'urltest' ? '自动测速' : '手动选择' }} · {{ (g.members || []).length }} 项
                <span v-if="g.now"> · 当前：<strong>{{ g.now }}</strong></span>
              </div>
            </div>
            <div style="display: flex; gap: 6px; align-items: center" @click.stop>
              <el-button size="small" link type="primary" :loading="testingGroup === g.tag" @click="probeGroup(g)">组测速</el-button>
              <el-button size="small" link @click="toggleGroup(g.tag)">{{ expanded[g.tag] ? '收起' : '展开' }}</el-button>
            </div>
          </div>
        </template>

        <div v-if="expanded[g.tag]" class="np-node-grid">
          <div
            v-for="m in visibleMembers(g)"
            :key="m"
            class="np-node-tile"
            :class="{ active: g.now === m, clickable: clashLive && !readonly && g.type === 'selector' }"
            @click="switchNode(g, m)"
          >
            <div class="np-node-name" :title="m">{{ m }}</div>
            <button
              type="button"
              class="np-node-delay nx-mono"
              :style="{ color: delayColor(delays[m]) }"
              @click.stop="probeSingle(m)"
            >
              {{ testingNodes[m] ? '测速中' : (delays[m] == null ? '测速' : (delays[m] < 0 ? '超时' : `${delays[m]} ms`)) }}
            </button>
          </div>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { notifyError, notifySuccess } from '../../../core/notify'
import StatusBadge from '../../../core/StatusBadge.vue'

interface GroupItem {
  tag: string
  type: string
  kind: 'policy' | 'region'
  members: string[]
  now?: string
}

const props = defineProps<{ role?: string }>()
const readonly = computed(() => props.role === 'readonly')

const loading = ref(false)
const clashLive = ref(false)
const groups = ref<GroupItem[]>([])
const category = ref<'all' | 'policy' | 'region'>('all')
const keyword = ref('')
const expanded = reactive<Record<string, boolean>>({})
const delays = reactive<Record<string, number | null>>({})
const testingNodes = reactive<Record<string, boolean>>({})
const testingGroup = ref('')
const testingAll = ref(false)

const filteredGroups = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return groups.value.filter((g) => {
    if (category.value !== 'all' && g.kind !== category.value) return false
    if (!kw) return true
    if (g.tag.toLowerCase().includes(kw)) return true
    return (g.members || []).some((m) => m.toLowerCase().includes(kw))
  })
})

const allExpanded = computed(() => filteredGroups.value.some((g) => expanded[g.tag]))

function visibleMembers(g: GroupItem): string[] {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw || g.tag.toLowerCase().includes(kw)) return g.members || []
  return (g.members || []).filter((m) => m.toLowerCase().includes(kw))
}

function toggleGroup(tag: string) {
  expanded[tag] = !expanded[tag]
}

function toggleAllExpand() {
  const next = !allExpanded.value
  for (const g of filteredGroups.value) {
    expanded[g.tag] = next
  }
}

function delayColor(ms: number | null | undefined): string {
  if (ms == null) return '#64748b'
  if (ms < 0) return '#dc2626'
  if (ms < 300) return '#059669'
  if (ms < 800) return '#d97706'
  return '#dc2626'
}

async function loadPanel() {
  loading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/selectors')
    clashLive.value = !!res?.clash_api_live
    const list: GroupItem[] = []
    for (const pg of res?.resolved_groups || []) {
      list.push({ tag: pg.tag, type: pg.type || 'selector', kind: 'policy', members: pg.members || [], now: pg.now })
    }
    for (const rg of res?.region_groups || []) {
      list.push({ tag: rg.tag, type: rg.type || 'urltest', kind: 'region', members: rg.members || [], now: rg.now })
    }
    groups.value = list
    if (list.length > 0 && Object.keys(expanded).length === 0) {
      expanded[list[0].tag] = true
    }
  } catch (e: any) {
    notifyError('读取代理面板失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function switchNode(g: GroupItem, node: string) {
  if (!clashLive.value || readonly.value || g.type !== 'selector' || g.now === node) return
  try {
    await apiRequest('/api/v1/nexproxy/selectors/switch', {
      method: 'POST',
      body: JSON.stringify({ group: g.tag, node }),
    })
    g.now = node
    notifySuccess(`已将 ${g.tag} 切换至 ${node}`)
  } catch (e: any) {
    notifyError('切换节点失败', formatErrorMessage(e))
  }
}

async function probeSingle(name: string) {
  testingNodes[name] = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/nodes/probe', {
      method: 'POST',
      body: JSON.stringify({ names: [name] }),
    })
    const item = (res?.results || [])[0]
    delays[name] = item && item.reachable ? Number(item.delay_ms || 0) : -1
  } catch {
    delays[name] = -1
  } finally {
    testingNodes[name] = false
  }
}

async function probeGroup(g: GroupItem) {
  const names = (g.members || []).slice(0, 40)
  if (names.length === 0) return
  testingGroup.value = g.tag
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/nodes/probe', {
      method: 'POST',
      body: JSON.stringify({ names }),
    })
    for (const item of res?.results || []) {
      delays[item.name] = item.reachable ? Number(item.delay_ms || 0) : -1
    }
  } catch (e: any) {
    notifyError('组测速失败', formatErrorMessage(e))
  } finally {
    testingGroup.value = ''
  }
}

async function probeAllNodes() {
  const allNames = Array.from(new Set(groups.value.flatMap((g) => g.members || []))).slice(0, 60)
  if (allNames.length === 0) return
  testingAll.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/nodes/probe', {
      method: 'POST',
      body: JSON.stringify({ names: allNames }),
    })
    for (const item of res?.results || []) {
      delays[item.name] = item.reachable ? Number(item.delay_ms || 0) : -1
    }
    notifySuccess(`已完成 ${allNames.length} 个节点测速`)
  } catch (e: any) {
    notifyError('全部测速失败', formatErrorMessage(e))
  } finally {
    testingAll.value = false
  }
}

onMounted(loadPanel)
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
.np-node-name {
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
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
</style>
