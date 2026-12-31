<template>
  <div class="np-rulesets" v-loading="loading">
    <!-- 策略卡片 -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <div>
            <strong>规则集本地化策略</strong>
            <div class="muted">自动从 main-profile.json 解析全部远程 rule_set，支持本地化缓存以加快启动与离线兜底</div>
          </div>
          <div style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-button size="small" :disabled="readonly || busy" :loading="savingPolicy" @click="savePolicy">保存策略</el-button>
            <el-button size="small" type="primary" :disabled="readonly || busy || missingCount === 0" :loading="syncing" @click="syncMissing('')">
              同步全部缺失（{{ missingCount }}）
            </el-button>
          </div>
        </div>
      </template>

      <el-form :model="policy" label-width="110px" :disabled="readonly">
        <el-form-item label="加载模式">
          <el-radio-group v-model="policy.mode" size="small">
            <el-radio-button value="auto">优先本地（缺失回退远程）</el-radio-button>
            <el-radio-button value="local">强制本地</el-radio-button>
            <el-radio-button value="remote">保持远程</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="同步出站">
          <el-radio-group v-model="policy.outbound_mode" size="small">
            <el-radio-button value="strict_proxy">经代理同步</el-radio-button>
            <el-radio-button value="direct_wan">基础 WAN 直连</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="加速前缀">
          <el-input v-model="policy.mirror_prefix" placeholder="可选，例如 https://ghfast.top/" style="max-width: 460px" />
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 模板所需规则集清单 -->
    <el-card shadow="never">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
            <strong>模板所需规则集清单</strong>
            <StatusBadge
              :tone="missingCount === 0 ? 'ok' : 'warn'"
              :label="`已就绪 ${readyCount} / ${requiredCount}`"
            />
            <el-radio-group v-model="filterMode" size="small">
              <el-radio-button value="all">全部 ({{ requiredCount }})</el-radio-button>
              <el-radio-button value="missing">缺失 ({{ missingCount }})</el-radio-button>
              <el-radio-button value="ready">已就绪 ({{ readyCount }})</el-radio-button>
            </el-radio-group>
          </div>
          <el-button size="small" :loading="loading" @click="loadInventory">刷新</el-button>
        </div>
      </template>

      <el-table :data="filteredItems" size="small" border empty-text="当前模板未声明远程规则集">
        <el-table-column prop="tag" label="规则集标识" min-width="200">
          <template #default="{ row }">
            <span class="nx-mono">{{ row.tag }}</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <StatusBadge :tone="row.ready ? 'ok' : 'warn'" :label="row.ready ? '已本地化' : '未缓存'" />
          </template>
        </el-table-column>
        <el-table-column label="本地大小" width="100" align="right">
          <template #default="{ row }">
            <span class="nx-mono">{{ row.ready ? formatSize(row.size_bytes) : '—' }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="url" label="来源地址" min-width="260" show-overflow-tooltip>
          <template #default="{ row }">
            <span class="nx-mono muted">{{ row.url }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="90" align="center">
          <template #default="{ row }">
            <el-button size="small" link type="primary" :disabled="readonly || busy" @click="syncMissing(row.tag)">同步</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { notifyError, notifySuccess } from '../../../core/notify'
import StatusBadge from '../../../core/StatusBadge.vue'

const props = defineProps<{ role?: string }>()
const readonly = computed(() => props.role === 'readonly')

const loading = ref(false)
const savingPolicy = ref(false)
const syncing = ref(false)
const busy = computed(() => savingPolicy.value || syncing.value)

const requiredCount = ref(0)
const readyCount = ref(0)
const missingCount = ref(0)
const items = ref<any[]>([])
const filterMode = ref<'all' | 'missing' | 'ready'>('all')

const policy = reactive({
  mode: 'auto',
  outbound_mode: 'strict_proxy',
  mirror_prefix: '',
})

const filteredItems = computed(() => {
  if (filterMode.value === 'missing') return items.value.filter((i) => !i.ready)
  if (filterMode.value === 'ready') return items.value.filter((i) => i.ready)
  return items.value
})

function formatSize(n?: number): string {
  const b = Number(n || 0)
  if (b >= 1024 * 1024) return `${(b / (1024 * 1024)).toFixed(1)} MB`
  if (b >= 1024) return `${(b / 1024).toFixed(1)} KB`
  return `${b} B`
}

async function loadInventory() {
  loading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/rulesets/inventory')
    requiredCount.value = res?.required_count || 0
    readyCount.value = res?.ready_count || 0
    missingCount.value = res?.missing_count || 0
    items.value = res?.items || []
    if (res?.policy) Object.assign(policy, res.policy)
  } catch (e: any) {
    notifyError('读取规则集清单失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function savePolicy() {
  savingPolicy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/rulesets/policy', {
      method: 'POST',
      body: JSON.stringify({ ...policy }),
    })
    if (res) Object.assign(policy, res)
    notifySuccess('已保存规则集策略')
  } catch (e: any) {
    notifyError('保存规则集策略失败', formatErrorMessage(e))
  } finally {
    savingPolicy.value = false
  }
}

async function syncMissing(tag: string) {
  syncing.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/rulesets/sync-missing', {
      method: 'POST',
      body: JSON.stringify(tag ? { tag } : {}),
    })
    if (res?.inventory) {
      requiredCount.value = res.inventory.required_count || 0
      readyCount.value = res.inventory.ready_count || 0
      missingCount.value = res.inventory.missing_count || 0
      items.value = res.inventory.items || []
    }
    if ((res?.failed || 0) > 0) {
      notifyError('部分规则集同步失败', (res.errors || []).slice(0, 3).join('；'))
    } else {
      notifySuccess(`已同步 ${res?.synced || 0} 项规则集`)
    }
  } catch (e: any) {
    notifyError('同步规则集失败', formatErrorMessage(e))
  } finally {
    syncing.value = false
  }
}

onMounted(loadInventory)
</script>

<style scoped>
.np-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
