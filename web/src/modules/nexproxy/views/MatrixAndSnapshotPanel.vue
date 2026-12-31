<template>
  <div class="np-matrix-snap">
    <!-- 区域分组矩阵与倍率过滤 -->
    <el-card shadow="never" style="margin-bottom: 14px" v-loading="loadingMatrix">
      <template #header>
        <div class="np-card-head">
          <div>
            <strong>区域分组矩阵与节点过滤</strong>
            <div class="muted">生成配置时自动按区域关键词生成地区测速组，并按倍率与禁用词过滤节点</div>
          </div>
          <el-button size="small" type="primary" plain :disabled="readonly" :loading="savingMatrix" @click="saveMatrix">
            保存过滤策略
          </el-button>
        </div>
      </template>

      <el-form :model="matrix" label-width="130px" :disabled="readonly">
        <el-form-item label="倍率过滤">
          <div style="display: flex; align-items: center; gap: 12px; flex-wrap: wrap">
            <el-switch v-model="matrix.rate_filter.enabled" />
            <span>过滤倍率 &ge;</span>
            <el-input-number v-model="matrix.rate_filter.threshold" :min="1" :max="20" :step="0.5" size="small" style="width: 110px" />
            <span class="muted">自动排除高倍率节点进入自动测速组</span>
          </div>
        </el-form-item>

        <el-form-item label="禁用关键词正则">
          <el-input v-model="matrix.banned_keywords" placeholder="expire|expired|traffic|到期|剩余流量" />
        </el-form-item>

        <el-form-item label="自动测速参数">
          <div style="display: flex; gap: 8px; flex-wrap: wrap; width: 100%">
            <el-input v-model="matrix.urltest_url" placeholder="测速 URL" style="flex: 2; min-width: 240px" />
            <el-input v-model="matrix.urltest_interval" placeholder="周期 如 3m" style="width: 100px" />
            <el-input-number v-model="matrix.urltest_tolerance" :min="20" :max="1000" size="small" style="width: 120px" />
          </div>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 节点快照按源查看 -->
    <el-card shadow="never" v-loading="loadingNodes">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <strong>节点快照</strong>
            <span class="muted">共 {{ nodes.length }} 个有效节点</span>
          </div>
          <div style="display: flex; gap: 8px">
            <el-input v-model="nodeKeyword" size="small" clearable placeholder="搜索节点名称或地址..." style="width: 200px" />
            <el-button size="small" @click="loadNodes">刷新</el-button>
          </div>
        </div>
      </template>

      <el-table :data="filteredNodes" size="small" border max-height="360" empty-text="暂无节点快照，请先添加并刷新订阅">
        <el-table-column prop="name" label="节点名称" min-width="200" show-overflow-tooltip />
        <el-table-column prop="type" label="协议" width="96" />
        <el-table-column label="服务器" min-width="180" show-overflow-tooltip>
          <template #default="{ row }">
            <span class="nx-mono">{{ row.server }}:{{ row.port }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="source" label="来源" width="130" show-overflow-tooltip />
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { notifyError, notifySuccess } from '../../../core/notify'

const props = defineProps<{ role?: string }>()
const readonly = computed(() => props.role === 'readonly')

const loadingMatrix = ref(false)
const savingMatrix = ref(false)
const loadingNodes = ref(false)
const nodes = ref<any[]>([])
const nodeKeyword = ref('')

const matrix = reactive({
  region_keywords: {} as Record<string, string[]>,
  banned_keywords: '',
  urltest_url: 'https://www.gstatic.com/generate_204',
  urltest_interval: '3m',
  urltest_tolerance: 150,
  rate_filter: {
    enabled: true,
    threshold: 1.5,
  },
})

const filteredNodes = computed(() => {
  const kw = nodeKeyword.value.trim().toLowerCase()
  if (!kw) return nodes.value
  return nodes.value.filter(
    (n) =>
      String(n.name || '').toLowerCase().includes(kw) ||
      String(n.server || '').toLowerCase().includes(kw)
  )
})

async function loadMatrix() {
  loadingMatrix.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/matrix')
    if (res) {
      matrix.region_keywords = res.region_keywords || {}
      matrix.banned_keywords = res.banned_keywords || ''
      matrix.urltest_url = res.urltest_url || 'https://www.gstatic.com/generate_204'
      matrix.urltest_interval = res.urltest_interval || '3m'
      matrix.urltest_tolerance = res.urltest_tolerance || 150
      if (res.rate_filter) Object.assign(matrix.rate_filter, res.rate_filter)
    }
  } catch (e: any) {
    notifyError('读取过滤策略失败', formatErrorMessage(e))
  } finally {
    loadingMatrix.value = false
  }
}

async function saveMatrix() {
  savingMatrix.value = true
  try {
    await apiRequest('/api/v1/nexproxy/matrix', {
      method: 'POST',
      body: JSON.stringify({ ...matrix }),
    })
    notifySuccess('已保存区域分组与倍率过滤策略')
  } catch (e: any) {
    notifyError('保存过滤策略失败', formatErrorMessage(e))
  } finally {
    savingMatrix.value = false
  }
}

async function loadNodes() {
  loadingNodes.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/nodes')
    nodes.value = res?.nodes || []
  } catch (e: any) {
    notifyError('读取节点快照失败', formatErrorMessage(e))
  } finally {
    loadingNodes.value = false
  }
}

onMounted(() => {
  loadMatrix()
  loadNodes()
})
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
