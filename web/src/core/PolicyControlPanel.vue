<template>
  <div class="pol-panel" v-loading="loading">
    <el-alert v-if="err" :title="err" type="error" :closable="false" style="margin-bottom: 12px" />
    <el-alert v-if="ok" :title="ok" type="success" :closable="true" @close="ok = ''" style="margin-bottom: 12px" />

    <!-- POL-01: 一级 IP 分流 -->
    <template v-if="activeId === 'POL-01' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>一级 IP 分流</h1>
          <div class="nx-pagehead-sub">系统依据国内双栈 IP 地址库执行粗粒度分流，非国内公网流量交付代理服务 TUN 接入；未装代理时保持原生直连。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="saveConfig">保存并应用</el-button>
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
            <el-switch v-model="cfg.policy.enable_level1_cn_v4" />
          </el-form-item>
          <el-form-item label="启用 IPv6 一级国内直连分流">
            <el-switch v-model="cfg.policy.enable_level1_cn_v6" />
          </el-form-item>
          <el-form-item label="人工应急直连开关">
            <el-switch v-model="cfg.policy.emergency_direct" />
            <span class="hint">开启后临时暂停交付代理，所有受影响流量走原生直连</span>
          </el-form-item>
          <el-form-item label="应急直连到期时间（可选）">
            <el-input v-model="cfg.policy.emergency_direct_until" placeholder="例如 2026-12-15T23:59:59+08:00" />
          </el-form-item>
        </el-form>
      </el-card>
    </template>

    <!-- POL-04: 自定义分流 -->
    <template v-else-if="activeId === 'POL-04' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>自定义分流</h1>
          <div class="nx-pagehead-sub">为特定源/目的网段显式指定强制直连或交付代理，优先级高于默认国内 IP 地址库。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" :disabled="readonly" @click="openPathDrawer(-1)">＋ 新增自定义路径</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="saveConfig">保存并应用</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-table :data="cfg.policy.custom_paths" size="small" border empty-text="暂无自定义路径规则">
          <el-table-column prop="name" label="规则名称" width="140" />
          <el-table-column label="源 CIDR" width="160"><template #default="{ row }"><span class="nx-mono">{{ row.src_cidr || '任意' }}</span></template></el-table-column>
          <el-table-column label="目的 CIDR" width="160"><template #default="{ row }"><span class="nx-mono">{{ row.dst_cidr }}</span></template></el-table-column>
          <el-table-column label="路径动作" width="140">
            <template #default="{ row }">
              <span class="nx-badge" :class="row.action === 'proxy_tun' ? 'warn' : 'ok'">
                {{ row.action === 'proxy_tun' ? '交付代理' : '强制直连' }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="启用" width="80">
            <template #default="{ row }"><el-switch v-model="row.enabled" :disabled="readonly" /></template>
          </el-table-column>
          <el-table-column label="操作" width="130">
            <template #default="{ $index }">
              <el-button size="small" link type="primary" :disabled="readonly" @click="openPathDrawer($index)">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="cfg.policy.custom_paths.splice($index, 1)">删除</el-button>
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
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="saveConfig">保存出站策略</el-button>
        </div>
      </div>

      <div class="nx-notice-bar warn">
        <span>ⓘ</span>
        <div>选择「严格代理」时，若代理服务未安装或不可用，系统会拒绝变更并保留原配置，不会悄悄回落直连。</div>
      </div>

      <el-card shadow="never">
        <el-form label-width="190px" size="small" style="max-width: 560px" :disabled="readonly">
          <el-form-item label="本机默认运行出站">
            <el-select v-model="cfg.policy.host_outbound" style="width: 100%">
              <el-option label="直连 WAN" value="direct_wan" />
              <el-option label="严格经代理" value="strict_proxy" />
            </el-select>
          </el-form-item>
          <el-form-item label="安装与更新出站">
            <el-select v-model="cfg.policy.update_outbound" style="width: 100%">
              <el-option label="直连 WAN" value="direct_wan" />
              <el-option label="严格经代理" value="strict_proxy" />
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
          <div class="nx-pagehead-sub">输入目标 IPv4 / IPv6 地址，推演当前系统实际命中的一级分流路径与接入健康状态。</div>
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
            <span class="nx-badge" :class="String(diagRes.decision || '').includes('PROXY') ? 'warn' : 'ok'">{{ diagRes.decision }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="命中规则">{{ diagRes.matched_rule }}</el-descriptions-item>
          <el-descriptions-item label="命中国内 IP 地址库">{{ diagRes.in_cn_ip_set ? '是' : '否' }}</el-descriptions-item>
          <el-descriptions-item label="应急直连状态">{{ diagRes.emergency_direct ? '已启用' : '未启用' }}</el-descriptions-item>
          <el-descriptions-item label="代理服务状态">
            {{ diagRes.omnia_installed ? (diagRes.omnia_running ? '已安装且运行中' : '已安装但已停止') : '未安装（基础路由独立运行）' }}
          </el-descriptions-item>
          <el-descriptions-item label="代理整体接入故障回退直连" :span="2">
            {{ diagRes.d56_fallback_direct ? '是（未安装或整体接入故障时一级分流回退原生直连）' : '否（代理接入健康）' }}
          </el-descriptions-item>
        </el-descriptions>
      </el-card>
    </template>

    <!-- 自定义路径抽屉 -->
    <el-drawer v-model="pathDrawerOpen" :title="pathEditIdx < 0 ? '新增自定义分流规则' : '编辑自定义分流规则'" size="420px">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="规则名称"><el-input v-model="pathDraft.name" /></el-form-item>
        <el-form-item label="源 CIDR（留空表示全部）"><el-input v-model="pathDraft.src_cidr" placeholder="10.10.10.0/24" /></el-form-item>
        <el-form-item label="目的 CIDR"><el-input v-model="pathDraft.dst_cidr" placeholder="1.1.1.0/24" /></el-form-item>
        <el-form-item label="路径动作">
          <el-select v-model="pathDraft.action" style="width: 100%">
            <el-option label="强制直连" value="direct_wan" />
            <el-option label="交付代理" value="proxy_tun" />
          </el-select>
        </el-form-item>
        <el-form-item label="启用规则"><el-switch v-model="pathDraft.enabled" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="pathDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="savePathDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { apiRequest as apiFetch } from './api'

const props = defineProps<{ activeId: string; readonly: boolean }>()

const loading = ref(false)
const saving = ref(false)
const err = ref('')
const ok = ref('')
const cfg = ref<any>(null)
const version = ref(0)

const diagIP = ref('8.8.8.8')
const diagLoading = ref(false)
const diagRes = ref<any>(null)

const pathDrawerOpen = ref(false)
const pathEditIdx = ref(-1)
const pathDraft = reactive({ name: 'path-1', src_cidr: '', dst_cidr: '1.1.1.0/24', action: 'direct_wan', enabled: true })

async function load() {
  loading.value = true
  err.value = ''
  try {
    const res = await apiFetch<any>('/api/v1/config/base')
    const c = res.config || res
    if (!c.policy) c.policy = {}
    if (!Array.isArray(c.policy.custom_paths)) c.policy.custom_paths = []
    if (!c.policy.host_outbound) c.policy.host_outbound = 'direct_wan'
    if (!c.policy.update_outbound) c.policy.update_outbound = 'direct_wan'
    cfg.value = c
    version.value = res.version || c.version || 0
  } catch (e: any) {
    err.value = e.message || String(e)
  } finally {
    loading.value = false
  }
}

function openPathDrawer(idx: number) {
  pathEditIdx.value = idx
  const list = cfg.value?.policy?.custom_paths || []
  if (idx >= 0 && list[idx]) Object.assign(pathDraft, list[idx])
  else Object.assign(pathDraft, { name: `path-${list.length + 1}`, src_cidr: '', dst_cidr: '1.1.1.0/24', action: 'direct_wan', enabled: true })
  pathDrawerOpen.value = true
}

function savePathDraft() {
  if (!cfg.value) return
  const copy = { ...pathDraft }
  if (pathEditIdx.value >= 0) cfg.value.policy.custom_paths[pathEditIdx.value] = copy
  else cfg.value.policy.custom_paths.push(copy)
  pathDrawerOpen.value = false
}

async function saveConfig() {
  if (!cfg.value) return
  saving.value = true
  err.value = ''
  ok.value = ''
  try {
    const res = await apiFetch<any>('/api/v1/config/base', {
      method: 'POST',
      body: JSON.stringify({ expected_version: version.value, config: cfg.value }),
    })
    version.value = res.version || version.value + 1
    ok.value = `策略配置已校验并生效（当前版本 v${version.value}）`
  } catch (e: any) {
    err.value = e.message || String(e)
  } finally {
    saving.value = false
  }
}

async function runDiagnose() {
  diagLoading.value = true
  err.value = ''
  try {
    diagRes.value = await apiFetch<any>('/api/v1/policy/diagnose', {
      method: 'POST',
      body: JSON.stringify({ dst_ip: diagIP.value }),
    })
  } catch (e: any) {
    err.value = e.message || String(e)
  } finally {
    diagLoading.value = false
  }
}

watch(() => props.activeId, load)
onMounted(load)
</script>

<style scoped>
.hint {
  margin-left: 10px;
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
