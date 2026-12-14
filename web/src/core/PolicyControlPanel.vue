<template>
  <el-card shadow="never" v-loading="loading">
    <template #header>
      <div class="bar">
        <strong>{{ activeId }} · {{ titles[activeId] }}</strong>
        <el-button size="small" @click="load">刷新</el-button>
      </div>
    </template>

    <el-alert v-if="err" :title="err" type="error" :closable="false" style="margin-bottom: 12px" />
    <el-alert v-if="ok" :title="ok" type="success" :closable="false" style="margin-bottom: 12px" />

    <!-- POL-01: 一级 IP 分流 -->
    <div v-if="activeId === 'POL-01' && cfg">
      <el-alert
        type="info"
        :closable="false"
        style="margin-bottom: 12px"
        title="方案 A 一级分流边界：未命中 OBJ-08 国内双栈集合（cn_ip_v4 / cn_ip_v6）且非内网/组播/端口映射豁免的流量标流 fwmark 0x10 交接至 px_in；国内与本机回流零入 TUN。"
      />
      <el-form label-width="190px" style="max-width: 640px">
        <el-form-item label="启用 IPv4 一级国内直连分流">
          <el-switch v-model="cfg.policy.enable_level1_cn_v4" :disabled="readonly" />
        </el-form-item>
        <el-form-item label="启用 IPv6 一级国内直连分流">
          <el-switch v-model="cfg.policy.enable_level1_cn_v6" :disabled="readonly" />
        </el-form-item>
        <el-form-item label="应急直连开关（人工暂停标流）">
          <el-switch v-model="cfg.policy.emergency_direct" :disabled="readonly" />
        </el-form-item>
        <el-form-item label="应急直连到期时间（可选 ISO8601）">
          <el-input v-model="cfg.policy.emergency_direct_until" placeholder="2026-12-15T00:00:00Z" :disabled="readonly" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :disabled="readonly" :loading="saving" @click="saveConfig">保存并应用至 nftables</el-button>
        </el-form-item>
      </el-form>
    </div>

    <!-- POL-04: 自定义路径 -->
    <div v-else-if="activeId === 'POL-04' && cfg">
      <div style="margin-bottom: 12px">
        <el-button size="small" type="primary" :disabled="readonly" @click="addCustomPath">新增自定义路径规则</el-button>
        <el-button size="small" type="success" :disabled="readonly" :loading="saving" @click="saveConfig">保存并应用</el-button>
      </div>
      <el-table :data="cfg.policy.custom_paths" size="small" border>
        <el-table-column label="规则名" width="140">
          <template #default="{ row }"><el-input v-model="row.name" size="small" :disabled="readonly" /></template>
        </el-table-column>
        <el-table-column label="源 CIDR（可选）" width="160">
          <template #default="{ row }"><el-input v-model="row.src_cidr" size="small" placeholder="10.10.10.0/24" :disabled="readonly" /></template>
        </el-table-column>
        <el-table-column label="目的 CIDR" width="160">
          <template #default="{ row }"><el-input v-model="row.dst_cidr" size="small" placeholder="1.1.1.0/24" :disabled="readonly" /></template>
        </el-table-column>
        <el-table-column label="路径动作" width="160">
          <template #default="{ row }">
            <el-select v-model="row.action" size="small" :disabled="readonly">
              <el-option label="强制直连 (direct_wan)" value="direct_wan" />
              <el-option label="标流进代理 (proxy_tun)" value="proxy_tun" />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column label="启用" width="80">
          <template #default="{ row }"><el-switch v-model="row.enabled" :disabled="readonly" /></template>
        </el-table-column>
        <el-table-column label="操作" width="80">
          <template #default="{ $index }">
            <el-button size="small" type="danger" :disabled="readonly" @click="cfg.policy.custom_paths.splice($index, 1)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- POL-05: 本机及组件出站 -->
    <div v-else-if="activeId === 'POL-05' && cfg">
      <el-alert
        type="warning"
        :closable="false"
        style="margin-bottom: 12px"
        title="安全边界（T03-06 / T03-11）：选择 strict_proxy（严格经代理）时，若 Omnia 未安装或代理不可用，系统明确拒绝并保留旧配置，绝不静默降级直连。"
      />
      <el-form label-width="190px" style="max-width: 560px">
        <el-form-item label="本机默认运行出站">
          <el-select v-model="cfg.policy.host_outbound" :disabled="readonly">
            <el-option label="直连 WAN (direct_wan)" value="direct_wan" />
            <el-option label="严格代理 (strict_proxy)" value="strict_proxy" />
          </el-select>
        </el-form-item>
        <el-form-item label="安装与更新出站">
          <el-select v-model="cfg.policy.update_outbound" :disabled="readonly">
            <el-option label="直连 WAN (direct_wan)" value="direct_wan" />
            <el-option label="严格代理 (strict_proxy)" value="strict_proxy" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :disabled="readonly" :loading="saving" @click="saveConfig">保存出站策略</el-button>
        </el-form-item>
      </el-form>
    </div>

    <!-- POL-06: 分流诊断与故障处理 -->
    <div v-else-if="activeId === 'POL-06'">
      <el-form inline style="margin-bottom: 12px">
        <el-form-item label="目标 IP (IPv4/IPv6)">
          <el-input v-model="diagIP" placeholder="8.8.8.8 或 1.0.1.5" style="width: 240px" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="diagLoading" @click="runDiagnose">执行分流路径推演</el-button>
        </el-form-item>
      </el-form>
      <el-descriptions v-if="diagRes" :column="2" border size="small">
        <el-descriptions-item label="目标 IP">{{ diagRes.dst_ip }}</el-descriptions-item>
        <el-descriptions-item label="最终路径决策">
          <el-tag :type="diagRes.decision === 'PROXY_TUN_FWMARK_0x10' ? 'warning' : 'success'">{{ diagRes.decision }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="命中规则">{{ diagRes.matched_rule }}</el-descriptions-item>
        <el-descriptions-item label="命中 OBJ-08 国内库">{{ diagRes.in_cn_ip_set ? '是' : '否' }}</el-descriptions-item>
        <el-descriptions-item label="应急直连状态">{{ diagRes.emergency_direct ? '已启用（人工暂停标流）' : '未启用' }}</el-descriptions-item>
        <el-descriptions-item label="Omnia 组件状态">
          {{ diagRes.omnia_installed ? (diagRes.omnia_running ? '已安装且运行中' : '已安装但已停止') : '未安装（基础路由独立运行）' }}
        </el-descriptions-item>
        <el-descriptions-item label="D56/D79 接入故障回退直连" :span="2">
          {{ diagRes.d56_fallback_direct ? '是（未安装/进程故障时一级分流回退直连，不影响基础路由）' : '否（代理接入健康）' }}
        </el-descriptions-item>
      </el-descriptions>
    </div>
  </el-card>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { apiRequest as apiFetch } from './api'

const props = defineProps<{ activeId: string; readonly: boolean }>()

const titles: Record<string, string> = {
  'POL-01': '一级 IP 分流（双栈 cn_ip 标流协同）',
  'POL-04': '自定义路径规则',
  'POL-05': '本机及组件双出站策略',
  'POL-06': '分流诊断与 D56/D79 故障处理',
}

const loading = ref(false)
const saving = ref(false)
const err = ref('')
const ok = ref('')
const cfg = ref<any>(null)
const version = ref(0)

const diagIP = ref('8.8.8.8')
const diagLoading = ref(false)
const diagRes = ref<any>(null)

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

function addCustomPath() {
  if (!cfg.value) return
  cfg.value.policy.custom_paths.push({ name: 'path-' + (cfg.value.policy.custom_paths.length + 1), src_cidr: '', dst_cidr: '1.1.1.0/24', action: 'direct_wan', enabled: true })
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
    ok.value = '策略配置已校验并实装至内核（版本号 v' + version.value + '）'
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
.bar { display: flex; justify-content: space-between; align-items: center; }
</style>
