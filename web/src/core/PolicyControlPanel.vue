<template>
  <div class="pol-panel" v-loading="loading">
    <div v-if="loadErr" class="nx-error-box">
      <span>{{ loadErr }}</span>
      <el-button size="small" type="danger" plain @click="load">重试</el-button>
    </div>

    <!-- POL-01: 一级 IP 分流 -->
    <template v-if="activeId === 'POL-01' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>一级 IP 分流</h1>
          <div class="nx-pagehead-sub">系统依据国内双栈 IP 地址库执行粗粒度分流，非国内公网流量交付代理服务 TUN 接入；未装代理时保持原生直连。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" type="warning" :disabled="readonly" :loading="saving" @click="startTrialApply">120 秒试生效</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="saveConfig">应用</el-button>
        </div>
      </div>

      <div class="nx-flow">
        <div class="nx-flow-step"><b>1. 安全与本地豁免</b><span>ACL 底线、内网/组播与端口映射回程不入代理</span></div>
        <span class="nx-flow-arr">→</span>
        <div class="nx-flow-step"><b>2. 国内双栈地址库</b><span>自定义路径规则优先于默认国内库判断</span></div>
        <span class="nx-flow-arr">→</span>
        <div class="nx-flow-step"><b>3. 国内直连 / 其他入 TUN</b><span>二级规则与节点选择由独立代理服务处理</span></div>
      </div>

      <el-card shadow="never">
        <el-form label-width="200px" size="small" style="max-width: 660px" :disabled="readonly">
          <el-form-item label="启用 IPv4 一级国内直连分流">
            <el-switch v-model="cfg.policy.enable_level1_cn_v4" @change="pageDirty.markDirty()" />
          </el-form-item>
          <el-form-item label="启用 IPv6 一级国内直连分流">
            <el-switch v-model="cfg.policy.enable_level1_cn_v6" @change="pageDirty.markDirty()" />
          </el-form-item>
          <el-form-item label="人工应急直连开关">
            <el-switch v-model="cfg.policy.emergency_direct" @change="pageDirty.markDirty()" />
            <span class="hint">开启后临时暂停交付代理，所有受影响流量走原生直连</span>
          </el-form-item>
          <el-form-item label="应急直连到期时间（可选）">
            <el-input
              v-model="cfg.policy.emergency_direct_until"
              placeholder="例如 2026-12-16T23:59:59+08:00"
              @input="pageDirty.markDirty()"
            />
          </el-form-item>
        </el-form>
      </el-card>
    </template>

    <!-- POL-04: 自定义分流 -->
    <template v-else-if="activeId === 'POL-04' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>自定义分流</h1>
          <div class="nx-pagehead-sub">按顺序首条匹配为特定源/目的网段显式指定强制直连或交付代理，优先级高于默认国内 IP 地址库。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="saveConfig">应用</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <div class="nx-table-toolbar">
          <div class="nx-table-toolbar-left">
            <el-button size="small" type="primary" plain :disabled="readonly" @click="openPathDrawer(-1)">
              <NxIcon name="plus" :size="14" style="margin-right: 4px" />新增
            </el-button>
          </div>
          <div class="nx-table-toolbar-right">
            <span style="font-size: 12px; color: var(--nx-muted)">按行顺序首条匹配，请使用「上移 / 下移」调整实际执行优先级</span>
          </div>
        </div>
        <el-table :data="cfg.policy.custom_paths" size="small" border empty-text="暂无自定义路径规则">
          <el-table-column label="顺序" width="60">
            <template #default="{ $index }"><span class="nx-mono">#{{ $index + 1 }}</span></template>
          </el-table-column>
          <el-table-column prop="name" label="规则名称" width="140" />
          <el-table-column label="源 CIDR / 终端" min-width="150"><template #default="{ row }"><span class="nx-mono">{{ row.src_cidr || '任意' }}</span></template></el-table-column>
          <el-table-column label="目的 CIDR" min-width="150"><template #default="{ row }"><span class="nx-mono">{{ row.dst_cidr }}</span></template></el-table-column>
          <el-table-column label="路径动作" width="120">
            <template #default="{ row }">
              <StatusBadge :tone="row.action === 'proxy_tun' ? 'warn' : 'ok'" :label="row.action === 'proxy_tun' ? '交付代理' : '强制直连'" />
            </template>
          </el-table-column>
          <el-table-column label="启用" width="80">
            <template #default="{ row }"><el-switch v-model="row.enabled" :disabled="readonly" @change="pageDirty.markDirty()" /></template>
          </el-table-column>
          <el-table-column label="操作" width="190" fixed="right">
            <template #default="{ $index, row }">
              <el-button size="small" link :disabled="readonly || $index === 0" @click="movePath($index, -1)">上移</el-button>
              <el-button size="small" link :disabled="readonly || $index === (cfg.policy.custom_paths?.length || 1) - 1" @click="movePath($index, 1)">下移</el-button>
              <el-button size="small" link type="primary" :disabled="readonly" @click="openPathDrawer($index)">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="deletePath($index, row.name)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- POL-05: 本机及组件出站 -->
    <template v-else-if="activeId === 'POL-05' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>本机及组件出站</h1>
          <div class="nx-pagehead-sub">独立配置路由器本机运行与安装更新的出站策略；严格代理不可用时明确拒绝，绝不静默降级直连。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="saveConfig">应用</el-button>
        </div>
      </div>

      <div class="nx-notice-bar warn">
        <span>ⓘ</span>
        <div>当前基础版本尚未提供本机运行及安装更新的严格代理执行能力。严格代理选项暂不可用，服务端会拒绝该配置并保留原配置。</div>
      </div>

      <el-card shadow="never">
        <el-form label-width="190px" size="small" style="max-width: 560px" :disabled="readonly">
          <el-form-item label="本机默认运行出站">
            <el-select v-model="cfg.policy.host_outbound" style="width: 100%" @change="pageDirty.markDirty()">
              <el-option label="直连 WAN" value="direct_wan" />
              <el-option label="代理出站（不降级，暂不可用）" value="strict_proxy" disabled />
            </el-select>
          </el-form-item>
          <el-form-item label="安装与更新出站">
            <el-select v-model="cfg.policy.update_outbound" style="width: 100%" @change="pageDirty.markDirty()">
              <el-option label="直连 WAN" value="direct_wan" />
              <el-option label="代理出站（不降级，暂不可用）" value="strict_proxy" disabled />
            </el-select>
          </el-form-item>
        </el-form>
      </el-card>
    </template>

    <!-- POL-06: 分流诊断与故障处理 -->
    <template v-else-if="activeId === 'POL-06'">
      <div class="nx-pagehead">
        <div>
          <h1>分流诊断与故障处理</h1>
          <div class="nx-pagehead-sub">输入目标 IPv4 / IPv6 地址，推演当前系统实际命中的一级分流路径与接入健康状态，并提供受控限期应急直连。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button v-if="cfg" size="small" type="danger" plain :disabled="readonly" :loading="saving" @click="triggerEmergencyDirect(30)">
            应急直连 30 分钟
          </el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-form inline size="small" style="margin-bottom: 12px" @submit.prevent="runDiagnose">
          <el-form-item label="目标 IP (IPv4/IPv6)">
            <el-input v-model="diagIP" placeholder="8.8.8.8 或 1.0.1.5" style="width: 240px" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" native-type="submit" :loading="diagLoading">执行路径推演</el-button>
          </el-form-item>
        </el-form>
        <el-descriptions v-if="diagRes" :column="2" border size="small">
          <el-descriptions-item label="目标 IP"><span class="nx-mono">{{ diagRes.dst_ip }}</span></el-descriptions-item>
          <el-descriptions-item label="最终路径决策">
            <StatusBadge
              :tone="String(diagRes.decision || '').includes('PROXY') ? 'warn' : 'ok'"
              :label="decisionLabel(diagRes.decision)"
            />
          </el-descriptions-item>
          <el-descriptions-item label="命中规则">{{ diagRes.matched_rule }}</el-descriptions-item>
          <el-descriptions-item label="命中国内 IP 地址库">{{ diagRes.in_cn_ip_set ? '是' : '否' }}</el-descriptions-item>
          <el-descriptions-item label="应急直连状态">
            <StatusBadge :tone="diagRes.emergency_direct ? 'warn' : 'ok'" :label="diagRes.emergency_direct ? '已启用' : '未启用'" />
          </el-descriptions-item>
          <el-descriptions-item label="代理服务状态">
            {{ diagRes.omnia_installed ? (diagRes.omnia_running ? '已安装且运行中' : '已安装但已停止') : '未安装（基础路由独立运行）' }}
          </el-descriptions-item>
          <el-descriptions-item label="代理整体接入故障回退直连" :span="2">
            {{ diagRes.d56_fallback_direct ? '是（未安装或整体接入故障时一级分流回退原生直连）' : '否（代理接入健康）' }}
          </el-descriptions-item>
        </el-descriptions>
      </el-card>
    </template>

    <el-card v-else-if="!cfg && !loadErr" shadow="never">
      <div style="padding: 24px 12px; text-align: center; color: var(--nx-muted); font-size: 13px">
        系统基础配置尚未初始化，请先完成首次初始化向导或刷新重试。
        <div style="margin-top: 12px"><el-button size="small" @click="load">刷新</el-button></div>
      </div>
    </el-card>

    <!-- 自定义路径抽屉 -->
    <el-drawer
      v-model="pathDrawerOpen"
      :title="pathEditIdx < 0 ? '新增自定义分流规则' : '编辑自定义分流规则'"
      size="min(500px, 100vw)"
      :before-close="beforeClosePathDrawer"
    >
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="规则名称" required>
          <el-input v-model="pathDraft.name" @input="drawerDirty.markDirty()" />
        </el-form-item>
        <el-form-item label="源 CIDR 或终端（支持下拉选择或手填，留空表示全部）">
          <el-select
            v-model="pathDraft.src_cidr"
            filterable
            allow-create
            clearable
            default-first-option
            placeholder="例如 10.10.10.0/24 或选择已建终端/IP 组"
            style="width: 100%"
            @change="drawerDirty.markDirty()"
          >
            <el-option v-for="opt in objOpts.deviceOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
            <el-option v-for="opt in objOpts.ipGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="目的 CIDR（支持手填或选择对象组）" required>
          <el-select
            v-model="pathDraft.dst_cidr"
            filterable
            allow-create
            default-first-option
            placeholder="例如 1.1.1.0/24"
            style="width: 100%"
            @change="drawerDirty.markDirty()"
          >
            <el-option v-for="opt in objOpts.ipGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="路径动作">
          <el-select v-model="pathDraft.action" style="width: 100%" @change="drawerDirty.markDirty()">
            <el-option label="强制直连" value="direct_wan" />
            <el-option label="交付代理" value="proxy_tun" />
          </el-select>
        </el-form-item>
        <el-form-item label="启用规则"><el-switch v-model="pathDraft.enabled" @change="drawerDirty.markDirty()" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="closePathDrawerWithGuard">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="savePathDraft">保存</el-button>
      </template>
    </el-drawer>

    <!-- 120s 试生效倒计时确认弹窗（公共组件 C28） -->
    <TrialConfirmDialog
      v-model="trialDialog"
      :trial-id="trialID"
      :entry="trialEntry"
      :countdown="trialCountdown"
      :busy="saving"
      @confirm="confirmTrial"
    />
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest as apiFetch, createSubmitLock, formatErrorMessage } from './api'
import { useFormDirty, useObjectOptions } from './composables'
import { confirmDanger, confirmUnsavedLeave } from './confirm'
import { notifyError, notifySuccess, notifyWarning } from './notify'
import NxIcon from './NxIcon.vue'
import StatusBadge from './StatusBadge.vue'
import TrialConfirmDialog from './TrialConfirmDialog.vue'
import type { BaseConfig } from './types'

const props = defineProps<{ activeId: string; readonly: boolean }>()

const loading = ref(false)
const saving = ref(false)
const loadErr = ref('')
const cfg = ref<BaseConfig | null>(null)
const version = ref(0)

const diagIP = ref('8.8.8.8')
const diagLoading = ref(false)
const diagRes = ref<any>(null)

const pathDrawerOpen = ref(false)
const pathEditIdx = ref(-1)
const pathDraft = reactive({ name: 'path-1', src_cidr: '', dst_cidr: '1.1.1.0/24', action: 'direct_wan', enabled: true })

const trialDialog = ref(false)
const trialID = ref('')
const trialEntry = ref('')
const trialCandidateSHA = ref('')
const trialCountdown = ref(120)
let timer: ReturnType<typeof setInterval> | null = null

const submitLock = createSubmitLock()
const pageDirty = useFormDirty('policy-control-page')
const drawerDirty = useFormDirty('policy-control-drawer')
const objOpts = useObjectOptions(cfg)

function decisionLabel(d?: string): string {
  const s = String(d || '').toUpperCase()
  if (s.includes('PROXY')) return '交付代理'
  if (s.includes('DIRECT')) return '原生直连'
  return d || '未知'
}

async function load() {
  loading.value = true
  loadErr.value = ''
  try {
    const res = await apiFetch<{ configured?: boolean; config?: BaseConfig; version?: number }>('/api/v1/config/base')
    if (res.configured === false || !res.config) {
      cfg.value = null
      return
    }
    const c = res.config
    c.policy = c.policy || ({} as any)
    if (!Array.isArray(c.policy.custom_paths)) c.policy.custom_paths = []
    if (!c.policy.host_outbound) c.policy.host_outbound = 'direct_wan'
    if (!c.policy.update_outbound) c.policy.update_outbound = 'direct_wan'
    cfg.value = c
    version.value = res.version || c.version || 0
    pageDirty.clearDirty()
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  } finally {
    loading.value = false
  }
}

function openPathDrawer(idx: number) {
  pathEditIdx.value = idx
  const list = cfg.value?.policy?.custom_paths || []
  if (idx >= 0 && list[idx]) Object.assign(pathDraft, list[idx])
  else Object.assign(pathDraft, { name: `path-${list.length + 1}`, src_cidr: '', dst_cidr: '1.1.1.0/24', action: 'direct_wan', enabled: true })
  drawerDirty.startEdit()
  pathDrawerOpen.value = true
}

async function beforeClosePathDrawer(done: () => void) {
  if (!drawerDirty.dirty.value) {
    drawerDirty.endEdit()
    done()
    return
  }
  if (await confirmUnsavedLeave()) {
    drawerDirty.endEdit()
    done()
  }
}

async function closePathDrawerWithGuard() {
  if (!drawerDirty.dirty.value) {
    drawerDirty.endEdit()
    pathDrawerOpen.value = false
    return
  }
  if (await confirmUnsavedLeave()) {
    drawerDirty.endEdit()
    pathDrawerOpen.value = false
  }
}

function savePathDraft() {
  if (!cfg.value) return
  if (!pathDraft.name.trim() || !pathDraft.dst_cidr.trim()) {
    notifyWarning('请填写规则名称和目的 CIDR')
    return
  }
  cfg.value.policy.custom_paths = cfg.value.policy.custom_paths || []
  const copy = { ...pathDraft, name: pathDraft.name.trim(), dst_cidr: pathDraft.dst_cidr.trim() }
  if (pathEditIdx.value >= 0) cfg.value.policy.custom_paths[pathEditIdx.value] = copy
  else cfg.value.policy.custom_paths.push(copy)
  drawerDirty.endEdit()
  pageDirty.markDirty()
  pathDrawerOpen.value = false
  notifySuccess('已写入本地草稿', '请点击右上角「应用」使规则生效')
}

function movePath(idx: number, delta: number) {
  const list = cfg.value?.policy?.custom_paths
  if (!list) return
  const target = idx + delta
  if (target < 0 || target >= list.length) return
  const [moved] = list.splice(idx, 1)
  list.splice(target, 0, moved)
  pageDirty.markDirty()
}

async function deletePath(idx: number, name: string) {
  const list = cfg.value?.policy?.custom_paths
  if (!list || idx < 0) return
  const ok = await confirmDanger({
    title: '删除自定义分流规则',
    message: `确认删除自定义分流规则「${name}」吗？删除后需点击右上角「应用」生效。`,
    confirmText: '确认删除',
  })
  if (!ok) return
  list.splice(idx, 1)
  pageDirty.markDirty()
}

async function saveConfig() {
  if (!cfg.value) return
  await submitLock.run('pol-save', async () => {
    saving.value = true
    try {
      const res = await apiFetch<any>('/api/v1/config/base', {
        method: 'POST',
        headers: { 'Idempotency-Key': `ui-pol-${Date.now()}` },
        body: JSON.stringify({ expected_version: version.value, config: cfg.value }),
      })
      version.value = res.version || version.value + 1
      cfg.value!.version = version.value
      pageDirty.endEdit()
      notifySuccess(`策略配置已应用并生效（v${version.value}）`)
    } catch (e: any) {
      notifyError('应用策略配置失败', `${formatErrorMessage(e)}（原配置与当前编辑草稿均已保留）`)
    } finally {
      saving.value = false
    }
  })
}

async function triggerEmergencyDirect(minutes: number) {
  if (!cfg.value) return
  const ok = await confirmDanger({
    title: `启用限期应急直连（${minutes} 分钟）`,
    message: `确认开启 ${minutes} 分钟应急直连吗？开启后一级分流将暂停交付代理，所有受影响流量直接走原生 WAN，到期自动恢复。`,
    confirmText: '确认启用应急直连',
  })
  if (!ok) return
  cfg.value.policy.emergency_direct = true
  cfg.value.policy.emergency_direct_until = new Date(Date.now() + minutes * 60_000).toISOString()
  await saveConfig()
}

async function startTrialApply() {
  if (!cfg.value) return
  await submitLock.run('pol-trial', async () => {
    saving.value = true
    const id = `ui-pol-trial-${Date.now()}`
    const entry = window.location.host || '10.10.10.1:443'
    try {
      const res = await apiFetch<{ candidate_sha256?: string }>('/api/v1/config/trial-apply', {
        method: 'POST',
        body: JSON.stringify({
          trial_id: id,
          expected_entry: entry,
          expected_version: version.value,
          timeout_seconds: 120,
          config: cfg.value,
        }),
      })
      trialID.value = id
      trialEntry.value = entry
      trialCandidateSHA.value = res?.candidate_sha256 || ''
      trialCountdown.value = 120
      trialDialog.value = true
      if (timer) clearInterval(timer)
      timer = setInterval(() => {
        if (trialCountdown.value > 0) trialCountdown.value--
        else if (timer) {
          clearInterval(timer)
          timer = null
        }
      }, 1000)
      notifyWarning('已进入 120 秒试生效保护', '请完成管理员密码复核以固化新策略，超时将自动回滚')
    } catch (e: any) {
      notifyError('启动试生效失败', `${formatErrorMessage(e)}（原配置未受影响）`)
    } finally {
      saving.value = false
    }
  })
}

async function confirmTrial(reauthPassword: string) {
  if (!cfg.value) return
  await submitLock.run('pol-trial-confirm', async () => {
    saving.value = true
    try {
      await apiFetch('/api/v1/config/confirm', {
        method: 'POST',
        body: JSON.stringify({
          trial_id: trialID.value,
          auth_entry: trialEntry.value,
          expected_version: version.value,
          reauth_password: reauthPassword,
          candidate_sha256: trialCandidateSHA.value,
        }),
      })
      if (timer) clearInterval(timer)
      trialDialog.value = false
      pageDirty.endEdit()
      await load()
      notifySuccess('试生效已确认并固化', '新分流策略已写入最近有效恢复点')
    } catch (e: any) {
      notifyError('试生效确认失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

async function runDiagnose() {
  diagLoading.value = true
  try {
    diagRes.value = await apiFetch<any>('/api/v1/policy/diagnose', {
      method: 'POST',
      body: JSON.stringify({ dst_ip: diagIP.value }),
    })
  } catch (e: any) {
    notifyError('执行分流路径推演失败', formatErrorMessage(e))
  } finally {
    diagLoading.value = false
  }
}

watch(() => props.activeId, () => {
  if (!pageDirty.dirty.value) void load()
})
onMounted(load)
onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
})
</script>

<style scoped>
.hint {
  margin-left: 10px;
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
