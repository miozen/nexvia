<template>
  <div class="np-profiles" v-loading="loading">
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <strong>Profile 与 sing-box 配置生成</strong>
            <StatusBadge :tone="status?.active_exists ? 'ok' : 'neutral'" :label="status?.active_exists ? '已生成生效配置' : '尚未生成'" />
          </div>
          <div style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-button size="small" :loading="busy" @click="compilePreview">编译并校验预览</el-button>
            <el-button size="small" type="primary" :disabled="readonly || busy" :loading="busy" @click="applyConfig">原子生成并生效</el-button>
            <el-button size="small" type="warning" plain :disabled="readonly || busy || !status?.rollback_exists" @click="rollbackConfig">回退上一生效版本</el-button>
          </div>
        </div>
      </template>

      <div class="nx-notice-bar" style="margin-bottom: 12px">
        <span>ⓘ</span>
        <div>
          配置编译器自动汇总当前全部节点快照、自动地区组、策略组、规则集、代理内部 DNS 与 TUN/控制面参数；生效前写入候选文件并通过 <span class="nx-mono">sing-box check</span> 校验，自动留存上一份有效配置供一键回退。
        </div>
      </div>

      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="生效配置文件"><span class="nx-mono">{{ status?.active_path || '—' }}</span></el-descriptions-item>
        <el-descriptions-item label="最近生效时间"><span class="nx-mono">{{ status?.active_updated_at || '—' }}</span></el-descriptions-item>
        <el-descriptions-item label="当前配置摘要"><span class="nx-mono">{{ shortHash(status?.active_sha256) }}</span></el-descriptions-item>
        <el-descriptions-item label="可回退快照">
          <StatusBadge :tone="status?.rollback_exists ? 'ok' : 'neutral'" :label="status?.rollback_exists ? `已留存 (${shortHash(status.rollback_sha256)})` : '暂无'" />
        </el-descriptions-item>
      </el-descriptions>
    </el-card>

    <!-- 编译预览终端 -->
    <el-card v-if="compiled" shadow="never">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <strong>候选 sing-box 配置预览</strong>
            <StatusBadge
              :tone="compiled.checked_by_singbox ? 'ok' : 'info'"
              :label="compiled.checked_by_singbox ? 'sing-box check 通过' : 'JSON 语法编译通过'"
            />
            <span class="muted nx-mono">
              节点 {{ compiled.node_count }} · 地区组 {{ compiled.region_group_count }} · 策略组 {{ compiled.policy_group_count }} · 规则集 {{ compiled.ruleset_count }}
            </span>
          </div>
          <el-button size="small" link @click="copyText(compiled.config_json, 'sing-box 配置 JSON')">复制 JSON</el-button>
        </div>
      </template>

      <div v-if="(compiled.warnings || []).length > 0" class="nx-notice-bar warn" style="margin-bottom: 10px">
        <span>ⓘ</span>
        <div>{{ compiled.warnings.join('；') }}</div>
      </div>

      <pre class="nx-terminal-box nx-terminal-fill">{{ compiled.config_json }}</pre>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { copyText } from '../../../core/composables'
import { confirmDanger } from '../../../core/confirm'
import { notifyError, notifySuccess } from '../../../core/notify'
import StatusBadge from '../../../core/StatusBadge.vue'

const props = defineProps<{ role?: string }>()
const readonly = computed(() => props.role === 'readonly')

const loading = ref(false)
const busy = ref(false)
const status = ref<any>(null)
const compiled = ref<any>(null)

function shortHash(h?: string): string {
  if (!h) return '—'
  return h.length > 20 ? `${h.slice(0, 16)}...` : h
}

async function loadStatus() {
  loading.value = true
  try {
    status.value = await apiRequest<any>('/api/v1/nexproxy/profile/status')
  } catch (e: any) {
    notifyError('加载 Profile 状态失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function compilePreview() {
  busy.value = true
  try {
    compiled.value = await apiRequest<any>('/api/v1/nexproxy/profile/compile', { method: 'POST', body: '{}' })
    notifySuccess('候选 sing-box 配置编译完成')
  } catch (e: any) {
    notifyError('编译校验失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function applyConfig() {
  busy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/profile/apply', { method: 'POST', body: '{}' })
    compiled.value = res?.result || compiled.value
    status.value = res?.status || status.value
    notifySuccess('已原子生成并更新生效配置')
  } catch (e: any) {
    notifyError('应用配置失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function rollbackConfig() {
  const ok = await confirmDanger({
    title: '回退上一份生效配置',
    message: '确认将 active.json 原子回退至上一份已留存的 last_good.json？',
    confirmText: '确认回退',
  })
  if (!ok) return
  busy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/profile/rollback', { method: 'POST', body: '{}' })
    status.value = res?.status || status.value
    notifySuccess('已回退至上一份生效配置')
  } catch (e: any) {
    notifyError('回退失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

onMounted(loadStatus)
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
