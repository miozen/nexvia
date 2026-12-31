<template>
  <div class="np-rulesets" v-loading="loading">
    <el-card shadow="never">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 8px">
            <strong>规则集管理（.srs）</strong>
            <StatusBadge tone="info" :label="`共 ${items.length} 项`" />
          </div>
          <div style="display: flex; gap: 8px">
            <el-button size="small" type="primary" :disabled="readonly" @click="openEditor(null)">新增规则集</el-button>
            <el-button size="small" @click="loadAll">
              <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新
            </el-button>
          </div>
        </div>
      </template>

      <div class="nx-notice-bar" style="margin-bottom: 12px">
        <span>ⓘ</span>
        <div>
          所有规则集下载地址均已外置可编辑（支持自定义源与加速前缀）；同步按所选出站严格执行，失败时保留本地已有缓存文件不破坏配置生成。
        </div>
      </div>

      <el-table :data="items" size="small" border empty-text="暂无规则集">
        <el-table-column prop="tag" label="标识 (tag)" min-width="170">
          <template #default="{ row }"><span class="nx-mono">{{ row.tag }}</span></template>
        </el-table-column>
        <el-table-column label="命中动作" width="90">
          <template #default="{ row }">
            <StatusBadge
              :tone="row.action === 'direct' ? 'ok' : row.action === 'reject' ? 'err' : 'info'"
              :label="row.action === 'direct' ? '直连' : row.action === 'reject' ? '拒绝' : '代理'"
            />
          </template>
        </el-table-column>
        <el-table-column label="同步出站" width="90">
          <template #default="{ row }">
            <StatusBadge :tone="row.outbound_mode === 'strict_proxy' ? 'info' : 'neutral'" :label="row.outbound_mode === 'strict_proxy' ? '代理' : '直连'" />
          </template>
        </el-table-column>
        <el-table-column label="启用" width="75">
          <template #default="{ row }">
            <StatusBadge :tone="row.enabled ? 'ok' : 'neutral'" :label="row.enabled ? '启用' : '停用'" />
          </template>
        </el-table-column>
        <el-table-column label="本地缓存" min-width="140">
          <template #default="{ row }">
            <span v-if="row.sha256" class="nx-mono muted">{{ row.sha256.slice(0, 12) }}... ({{ formatSize(row.size_bytes) }})</span>
            <span v-else class="muted">未同步</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="185" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" link :disabled="readonly || busy" @click="syncItem(row)">立即同步</el-button>
            <el-button size="small" link :disabled="readonly" @click="openEditor(row)">编辑</el-button>
            <el-button size="small" type="danger" link :disabled="readonly || busy" @click="deleteItem(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-drawer v-model="editorOpen" :title="editForm.id ? `编辑规则集：${editForm.tag}` : '新增规则集'" size="min(560px, 100vw)">
      <el-form label-width="105px" size="small">
        <el-form-item label="标识 (tag)"><el-input v-model="editForm.tag" placeholder="例如 geosite-cn" /></el-form-item>
        <el-form-item label="下载地址"><el-input v-model="editForm.url" placeholder="https://.../geosite-cn.srs" /></el-form-item>
        <el-form-item label="下载加速前缀"><el-input v-model="editForm.mirror_prefix" clearable placeholder="可选，例如 https://mirror.example.com/" /></el-form-item>
        <el-form-item label="规则格式">
          <el-radio-group v-model="editForm.format">
            <el-radio-button value="binary">二进制 (.srs)</el-radio-button>
            <el-radio-button value="source">源码 (.json)</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="命中动作">
          <el-radio-group v-model="editForm.action">
            <el-radio-button value="direct">直连</el-radio-button>
            <el-radio-button value="proxy">代理</el-radio-button>
            <el-radio-button value="reject">拒绝</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="同步出站">
          <el-select v-model="editForm.outbound_mode" style="width: 120px">
            <el-option label="直连" value="direct_wan" />
            <el-option label="代理" value="strict_proxy" />
          </el-select>
        </el-form-item>
        <el-form-item label="是否启用"><el-switch v-model="editForm.enabled" /></el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="busy" @click="saveItem">保存规则集</el-button>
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
const items = ref<any[]>([])
const editorOpen = ref(false)
const editForm = reactive({
  id: '',
  tag: '',
  format: 'binary',
  action: 'direct',
  url: '',
  mirror_prefix: '',
  outbound_mode: 'strict_proxy',
  enabled: true,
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
    const res = await apiRequest<any>('/api/v1/nexproxy/rulesets')
    items.value = res?.items || []
  } catch (e: any) {
    notifyError('加载规则集失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

function openEditor(row: any) {
  if (!row) {
    Object.assign(editForm, { id: '', tag: '', format: 'binary', action: 'direct', url: '', mirror_prefix: '', outbound_mode: 'strict_proxy', enabled: true })
  } else {
    Object.assign(editForm, {
      id: row.id,
      tag: row.tag,
      format: row.format || 'binary',
      action: row.action || 'direct',
      url: row.url || '',
      mirror_prefix: row.mirror_prefix || '',
      outbound_mode: row.outbound_mode || 'strict_proxy',
      enabled: row.enabled !== false,
    })
  }
  editorOpen.value = true
}

async function saveItem() {
  if (!editForm.tag.trim() || !editForm.url.trim()) {
    notifyWarning('请填写标识和下载地址')
    return
  }
  busy.value = true
  try {
    await apiRequest('/api/v1/nexproxy/rulesets', { method: 'POST', body: JSON.stringify({ ...editForm }) })
    editorOpen.value = false
    notifySuccess('已保存规则集')
    await loadAll()
  } catch (e: any) {
    notifyError('保存规则集失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function syncItem(row: any) {
  busy.value = true
  try {
    await apiRequest('/api/v1/nexproxy/rulesets/sync', { method: 'POST', body: JSON.stringify({ id: row.id }) })
    notifySuccess(`规则集 ${row.tag} 同步成功`)
    await loadAll()
  } catch (e: any) {
    notifyError(`同步 ${row.tag} 失败（已保留旧缓存）`, formatErrorMessage(e))
    await loadAll()
  } finally {
    busy.value = false
  }
}

async function deleteItem(row: any) {
  const ok = await confirmDanger({
    title: `删除规则集：${row.tag}`,
    message: '确认删除该规则集条目？',
    confirmText: '确认删除',
  })
  if (!ok) return
  busy.value = true
  try {
    await apiRequest('/api/v1/nexproxy/rulesets/delete', { method: 'POST', body: JSON.stringify({ id: row.id }) })
    notifySuccess('已删除规则集')
    await loadAll()
  } catch (e: any) {
    notifyError('删除规则集失败', formatErrorMessage(e))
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
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
