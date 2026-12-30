<template>
  <div class="dyn-app-panel">
    <template v-if="!entry">
      <div class="nx-pagehead">
        <div>
          <h1>扩展服务</h1>
          <div class="nx-pagehead-sub">仅展示已安装且声明了管理入口的扩展应用；未安装的普通应用不占用此菜单。</div>
        </div>
        <div class="nx-pagehead-actions">
          <JumpLink label="前往组件管理中心安装" @click="emit('navigate', 'SYS-03')" />
        </div>
      </div>
      <el-card shadow="never">
        <div class="empty-guide">
          <StatusBadge tone="neutral" label="暂无已安装扩展应用" />
          <p class="muted" style="margin: 10px 0 14px">
            通过「系统管理 → 组件管理中心」在线或离线安装应用后，声明管理入口的应用将自动注册到此处，卸载后立即撤销。
          </p>
          <el-button type="primary" size="small" @click="emit('navigate', 'SYS-03')">前往组件管理中心</el-button>
        </div>
      </el-card>
    </template>

    <template v-else>
      <div class="nx-pagehead">
        <div>
          <h1>{{ entry.display_name }}</h1>
          <div class="nx-pagehead-sub">{{ entry.summary }} · 版本 <span class="nx-mono">{{ entry.version || '未知' }}</span></div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge :tone="runTone(entry.run_state)" :label="runLabel(entry.run_state)" />
          <JumpLink label="在组件管理中心管理" @click="emit('navigate', 'SYS-03')" />
        </div>
      </div>

      <PaoPaoDNSPanel
        v-if="entry.app_id === 'paopaodns'"
        :role="role"
        :readonly="readonly"
        @navigate="(id) => emit('navigate', id)"
      />

      <SubStorePanel
        v-else-if="entry.app_id === 'substore'"
        :role="role"
        :readonly="readonly"
        @navigate="(id) => emit('navigate', id)"
      />

      <template v-else>
      <el-card shadow="never" style="margin-bottom: 14px">
        <template #header>应用状态与访问边界</template>
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="应用 ID"><span class="nx-mono">{{ entry.app_id }}</span></el-descriptions-item>
          <el-descriptions-item label="接入模式">
            <StatusBadge tone="info" :label="modeLabel(entry.mode)" />
          </el-descriptions-item>
          <el-descriptions-item label="WAN 默认暴露">
            <StatusBadge :tone="entry.wan_exposed ? 'warn' : 'ok'" :label="entry.wan_exposed ? '已开放' : '默认禁止'" />
          </el-descriptions-item>
          <el-descriptions-item label="健康状态">
            <StatusBadge :tone="healthTone(entry.health_state)" :label="healthLabel(entry.health_state)" />
          </el-descriptions-item>
          <el-descriptions-item label="运行出站">
            <el-select v-model="runtimeOutbound" size="small" style="width: 110px" :disabled="!isSuperAdmin || saving" @change="saveOutbound">
              <el-option label="直连" value="direct_wan" />
              <el-option label="代理" value="strict_proxy" />
            </el-select>
          </el-descriptions-item>
          <el-descriptions-item label="更新出站">
            <el-select v-model="updaterOutbound" size="small" style="width: 110px" :disabled="!isSuperAdmin || saving" @change="saveOutbound">
              <el-option label="直连" value="direct_wan" />
              <el-option label="代理" value="strict_proxy" />
            </el-select>
          </el-descriptions-item>
        </el-descriptions>
      </el-card>

      <el-card v-if="entry.mode === 'independent_webui'" shadow="never" style="margin-bottom: 14px">
        <template #header>独立 Web 管理界面（独立浏览器来源优先）</template>
        <div class="nx-notice-bar" style="margin-bottom: 12px">
          独立端口访问不等于浏览器 Cookie 隔离，也不等于 NexVia 自动提供统一鉴权；请确认该应用自身认证已启用且仅在局域网内访问。
        </div>
        <div v-if="managementHref" style="display: flex; align-items: center; gap: 12px; flex-wrap: wrap">
          <span class="nx-mono">{{ managementHref }}</span>
          <el-button type="primary" size="small" tag="a" :href="managementHref" target="_blank" rel="noopener noreferrer">
            新标签打开独立界面
          </el-button>
        </div>
        <div v-else class="muted">该应用尚未声明可用的局域网管理端口，请在组件管理中心检查配置。</div>
      </el-card>

      <el-card v-if="entry.mode === 'standard_schema'" shadow="never" style="margin-bottom: 14px">
        <template #header>标准参数配置（声明式 Schema）</template>
        <div v-if="!entry.config_schema || entry.config_schema.length === 0" class="muted">
          该应用未声明额外界面参数，可通过组件管理中心控制启停、日志与备份。
        </div>
        <el-form v-else label-position="top" size="small" style="max-width: 560px">
          <el-form-item v-for="field in entry.config_schema" :key="String(field.key)" :label="String(field.label || field.key)">
            <el-input v-model="draft[String(field.key)]" :placeholder="String(field.default ?? '')" :disabled="readonly" />
          </el-form-item>
          <el-button type="primary" size="small" :loading="saving" :disabled="readonly" @click="saveSchemaDraft">保存配置</el-button>
        </el-form>
      </el-card>

      <el-card v-if="entry.service_endpoints && entry.service_endpoints.length > 0" shadow="never">
        <template #header>业务服务端点（与管理 URL 严格分离）</template>
        <el-table :data="entry.service_endpoints" size="small" border>
          <el-table-column prop="type" label="服务类型" width="120" />
          <el-table-column label="监听端点"><template #default="{ row }"><span class="nx-mono">{{ row.address }}</span></template></el-table-column>
          <el-table-column prop="protocol" label="协议" width="100" />
        </el-table>
      </el-card>
      </template>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { apiRequest, formatErrorMessage } from './api'
import JumpLink from './JumpLink.vue'
import { notifyError, notifySuccess } from './notify'
import PaoPaoDNSPanel from './PaoPaoDNSPanel.vue'
import StatusBadge from './StatusBadge.vue'
import SubStorePanel from './SubStorePanel.vue'

export interface DynamicServiceEntry {
  app_id: string
  display_name: string
  icon?: string
  summary: string
  version?: string
  menu_slot: string
  mode: string
  installed: boolean
  run_state: string
  health_state: string
  management_url?: Record<string, any>
  service_endpoints?: Array<{ type: string; address: string; protocol?: string }>
  config_schema?: Array<Record<string, any>>
  wan_exposed?: boolean
}

const props = defineProps<{
  entry: DynamicServiceEntry | null
  role?: string
  readonly: boolean
}>()

const emit = defineEmits<{ (e: 'navigate', id: string): void }>()
const isSuperAdmin = computed(() => props.role === 'superadmin')
const draft = reactive<Record<string, string>>({})
const saving = ref(false)
const runtimeOutbound = ref('direct_wan')
const updaterOutbound = ref('strict_proxy')

watch(
  () => props.entry,
  async (e) => {
    Object.keys(draft).forEach((k) => delete draft[k])
    runtimeOutbound.value = 'direct_wan'
    updaterOutbound.value = 'strict_proxy'
    if (!e) return
    if (e.app_id !== 'paopaodns' && e.app_id !== 'substore') {
      try {
        const appsRes = await apiRequest<any>('/api/v1/apps')
        const found = (appsRes?.apps || []).find((a: any) => a?.manifest?.app_id === e.app_id)
        if (found?.manifest?.runtime?.outbound_defaults) {
          runtimeOutbound.value = found.manifest.runtime.outbound_defaults.runtime || 'direct_wan'
          updaterOutbound.value = found.manifest.runtime.outbound_defaults.updater || 'strict_proxy'
        }
      } catch {
        // keep defaults
      }
    }
    if (!e.config_schema) return
    for (const f of e.config_schema) {
      draft[String(f.key)] = f.default !== undefined ? String(f.default) : ''
    }
    try {
      const res = await apiRequest<{ values?: Record<string, string> }>('/api/v1/apps/config/get', {
        method: 'POST',
        body: JSON.stringify({ app_id: e.app_id }),
      })
      if (res?.values) {
        for (const [k, v] of Object.entries(res.values)) {
          if (k in draft) draft[k] = v
        }
      }
    } catch {
      // keep schema defaults if not yet saved
    }
  },
  { immediate: true },
)

async function saveOutbound() {
  if (!props.entry) return
  saving.value = true
  try {
    await apiRequest('/api/v1/components/configure', {
      method: 'POST',
      body: JSON.stringify({
        id: props.entry.app_id,
        config: {
          runtime_outbound: { mode: runtimeOutbound.value },
          updater_outbound: { mode: updaterOutbound.value },
        },
      }),
    })
    notifySuccess(`已更新 ${props.entry.display_name} 出站策略`)
  } catch (e: any) {
    notifyError('更新出站策略失败', formatErrorMessage(e))
  } finally {
    saving.value = false
  }
}

const managementHref = computed(() => {
  const m = props.entry?.management_url
  if (!m) return ''
  if (typeof m.url === 'string' && m.url) return m.url
  if (typeof m.port === 'number' && m.port > 0) {
    const host = typeof window !== 'undefined' ? window.location.hostname : '10.10.10.1'
    return `http://${host}:${m.port}/`
  }
  return ''
})

function modeLabel(m: string): string {
  if (m === 'standard_schema') return 'NexVia 标准配置页'
  if (m === 'independent_webui') return '独立 Web 应用'
  return '后台服务'
}

function runLabel(s: string): string {
  if (s === 'RUNNING') return '运行中'
  if (s === 'FAILED') return '运行异常'
  return '已停止'
}

function runTone(s: string): 'ok' | 'warn' | 'err' | 'neutral' {
  if (s === 'RUNNING') return 'ok'
  if (s === 'FAILED') return 'err'
  return 'neutral'
}

function healthLabel(s: string): string {
  if (s === 'HEALTHY') return '健康'
  if (s === 'DEGRADED') return '部分受限'
  if (s === 'UNHEALTHY') return '异常'
  return '未知'
}

function healthTone(s: string): 'ok' | 'warn' | 'err' | 'neutral' {
  if (s === 'HEALTHY') return 'ok'
  if (s === 'DEGRADED') return 'warn'
  if (s === 'UNHEALTHY') return 'err'
  return 'neutral'
}

async function saveSchemaDraft() {
  if (!props.entry) return
  saving.value = true
  try {
    const res = await apiRequest<{ values?: Record<string, string> }>('/api/v1/apps/config/save', {
      method: 'POST',
      body: JSON.stringify({ app_id: props.entry.app_id, values: { ...draft } }),
    })
    if (res?.values) {
      for (const [k, v] of Object.entries(res.values)) {
        if (k in draft) draft[k] = v
      }
    }
    notifySuccess(`已保存 ${props.entry.display_name} 配置`)
  } catch (e: any) {
    notifyError(`保存配置失败：${formatErrorMessage(e)}`)
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.empty-guide {
  padding: 12px 4px;
}
.dyn-app-panel :deep(.el-descriptions__label) {
  white-space: nowrap;
  width: 112px;
}
.muted {
  color: var(--nx-muted);
  font-size: 13px;
}
</style>
