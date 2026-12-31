<template>
  <div class="np-rulesets" v-loading="loading">
    <!-- 策略与自动更新 -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <div>
            <strong>规则集策略与自动更新</strong>
            <div class="muted">管理模板声明的 .srs 规则集本地缓存、同步方式与每日定时更新</div>
          </div>
          <div style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-button size="small" :disabled="readonly || busy" :loading="savingPolicy" @click="saveAllSettings">保存设置</el-button>
            <el-button size="small" type="primary" :disabled="readonly || busy || requiredCount === 0" :loading="syncing" @click="syncMissing('')">
              {{ missingCount > 0 ? `同步缺失（${missingCount}）` : '重新同步全部' }}
            </el-button>
          </div>
        </div>
      </template>

      <el-form :model="policy" label-width="110px" :disabled="readonly" size="small">
        <el-form-item label="加载模式">
          <el-radio-group v-model="policy.mode">
            <el-radio-button value="auto">优先本地（缺失回退远程）</el-radio-button>
            <el-radio-button value="local">仅用本地缓存</el-radio-button>
            <el-radio-button value="remote">仅用远程地址</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <el-form-item label="拉取方式">
          <el-radio-group v-model="policy.outbound_mode">
            <el-radio-button value="direct_wan">直连</el-radio-button>
            <el-radio-button value="strict_proxy">代理</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <el-form-item label="加速前缀">
          <el-input v-model="policy.mirror_prefix" placeholder="可选，例如 https://ghfast.top/" style="max-width: 460px" />
        </el-form-item>

        <el-divider content-position="left">自动更新</el-divider>

        <el-form-item label="定时自动更新">
          <div style="display: flex; align-items: center; gap: 12px; flex-wrap: wrap">
            <el-switch v-model="sched.ruleset_enabled" />
            <span>每日</span>
            <el-input-number v-model="sched.ruleset_hour" :min="0" :max="23" size="small" style="width: 96px" />
            <span>点执行</span>
            <el-checkbox v-model="sched.auto_apply_on_change">更新后自动重新生成并应用配置</el-checkbox>
          </div>
        </el-form-item>

        <el-form-item v-if="schedState?.last_ruleset_run_at" label="最近同步">
          <span class="nx-mono">{{ schedState.last_ruleset_run_at }}</span>
          <span v-if="schedState.last_ruleset_result" class="muted" style="margin-left: 8px">{{ schedState.last_ruleset_result }}</span>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 模板所需规则集清单 -->
    <el-card shadow="never">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
            <strong>模板规则集清单</strong>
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
          <div style="display: flex; align-items: center; gap: 8px">
            <el-input
              v-model="searchText"
              size="small"
              clearable
              placeholder="搜索规则集标识..."
              style="width: 190px"
            />
            <el-button size="small" :loading="loading" @click="loadAll">刷新</el-button>
          </div>
        </div>
      </template>

      <el-table :data="filteredItems" size="small" border empty-text="当前模板未声明远程规则集">
        <el-table-column prop="tag" label="规则集标识" min-width="200">
          <template #default="{ row }">
            <span class="nx-mono">{{ row.tag }}</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="96">
          <template #default="{ row }">
            <StatusBadge :tone="row.ready ? 'ok' : 'warn'" :label="row.ready ? '已就绪' : '缺失'" />
          </template>
        </el-table-column>
        <el-table-column label="本地大小" width="96" align="right">
          <template #default="{ row }">
            <span class="nx-mono">{{ row.ready ? formatSize(row.size_bytes) : '—' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="更新时间" width="160">
          <template #default="{ row }">
            <span class="nx-mono muted">{{ row.updated_at ? row.updated_at.replace('T', ' ').replace('Z', '') : '—' }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="url" label="来源地址" min-width="240" show-overflow-tooltip>
          <template #default="{ row }">
            <span class="nx-mono muted">{{ row.url }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="84" align="center">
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
const searchText = ref('')

const policy = reactive({
  mode: 'auto',
  outbound_mode: 'direct_wan',
  mirror_prefix: '',
})

const sched = reactive({
  sub_enabled: false,
  sub_hour: 4,
  sub_run_on_boot: false,
  ruleset_enabled: false,
  ruleset_hour: 4,
  auto_apply_on_change: false,
})
const schedState = ref<any>(null)

const filteredItems = computed(() => {
  const kw = searchText.value.trim().toLowerCase()
  return items.value.filter((i) => {
    if (filterMode.value === 'missing' && i.ready) return false
    if (filterMode.value === 'ready' && !i.ready) return false
    if (kw && !String(i.tag || '').toLowerCase().includes(kw) && !String(i.url || '').toLowerCase().includes(kw)) {
      return false
    }
    return true
  })
})

function formatSize(n?: number): string {
  const b = Number(n || 0)
  if (b >= 1024 * 1024) return `${(b / (1024 * 1024)).toFixed(1)} MB`
  if (b >= 1024) return `${(b / 1024).toFixed(1)} KB`
  return `${b} B`
}

async function loadAll() {
  loading.value = true
  try {
    const [invRes, schedRes] = await Promise.all([
      apiRequest<any>('/api/v1/nexproxy/rulesets/inventory'),
      apiRequest<any>('/api/v1/nexproxy/schedule').catch(() => null),
    ])
    requiredCount.value = invRes?.required_count || 0
    readyCount.value = invRes?.ready_count || 0
    missingCount.value = invRes?.missing_count || 0
    items.value = invRes?.items || []
    if (invRes?.policy) Object.assign(policy, invRes.policy)
    if (schedRes?.config) Object.assign(sched, schedRes.config)
    schedState.value = schedRes?.state || null
  } catch (e: any) {
    notifyError('读取规则集清单失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function saveAllSettings() {
  savingPolicy.value = true
  try {
    const [polRes] = await Promise.all([
      apiRequest<any>('/api/v1/nexproxy/rulesets/policy', {
        method: 'POST',
        body: JSON.stringify({ ...policy }),
      }),
      apiRequest('/api/v1/nexproxy/schedule', {
        method: 'POST',
        body: JSON.stringify({ ...sched }),
      }),
    ])
    if (polRes) Object.assign(policy, polRes)
    notifySuccess('已保存规则集策略与自动更新设置')
  } catch (e: any) {
    notifyError('保存规则集设置失败', formatErrorMessage(e))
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
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
