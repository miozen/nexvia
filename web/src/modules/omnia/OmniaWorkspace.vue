<template>
  <div v-loading="loading">
    <div v-if="loadErr" class="nx-error-box">
      <span>{{ loadErr }}</span>
      <el-button size="small" type="danger" plain @click="load">重试</el-button>
    </div>

    <!-- PRO-01: 代理服务概览 -->
    <div v-if="activeId === 'PRO-01'">
      <el-descriptions v-if="runtime" :column="2" border size="small" style="margin-bottom: 12px">
        <el-descriptions-item label="Omnia 守护版本">{{ runtime.omnia_version }}</el-descriptions-item>
        <el-descriptions-item label="集成契约版本">{{ runtime.contract_version }}</el-descriptions-item>
        <el-descriptions-item label="sing-box 渠道/版本">
          {{ runtime.lifecycle?.singbox_channel || 'stable' }} / {{ runtime.lifecycle?.singbox_version || '未选定' }}
        </el-descriptions-item>
        <el-descriptions-item label="sing-box 进程实探">
          <StatusBadge :tone="runtime.singbox?.running ? 'ok' : 'warn'" :label="runtime.singbox?.running ? '运行中' : (runtime.singbox?.state || '未运行')" />
          <span v-if="runtime.singbox?.pid" class="nx-mono" style="margin-left: 6px">(PID {{ runtime.singbox.pid }})</span>
        </el-descriptions-item>
        <el-descriptions-item label="人工暂停状态">{{ runtime.manual_stopped ? '已人工暂停（受保护不自动拉起）' : '正常运行态' }}</el-descriptions-item>
        <el-descriptions-item label="节点 / 订阅 / 策略组">{{ runtime.node_count }} / {{ runtime.subscription_count }} / {{ runtime.policy_group_count }}</el-descriptions-item>
      </el-descriptions>
      <div style="display: flex; gap: 8px; flex-wrap: wrap">
        <el-button size="small" @click="load">刷新实探</el-button>
        <el-button size="small" type="success" :disabled="readonly" @click="controlSingBox('start')">启动 sing-box</el-button>
        <el-button size="small" type="warning" :disabled="readonly" @click="controlSingBox('manual_pause')">人工暂停</el-button>
        <el-button size="small" :disabled="readonly" @click="controlSingBox('resume')">解除暂停</el-button>
        <el-button size="small" type="primary" :disabled="role !== 'superadmin'" @click="exportOmniaBackup">导出代理独立备份</el-button>
      </div>
    </div>

    <!-- PRO-02: 核心与 TUN 管理 -->
    <div v-else-if="activeId === 'PRO-02'">
      <el-form label-width="180px" style="max-width: 600px">
        <el-form-item label="sing-box 渠道">
          <el-radio-group v-model="sbForm.channel" :disabled="role !== 'superadmin'">
            <el-radio value="stable">稳定版（推荐）</el-radio>
            <el-radio value="beta">测试版</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="版本号">
          <el-input v-model="sbForm.version" placeholder="1.12.2" :disabled="role !== 'superadmin'" />
        </el-form-item>
        <el-form-item label="安装来源">
          <el-radio-group v-model="sbForm.source" :disabled="role !== 'superadmin'">
            <el-radio value="local_iso_repo">离线快照/本地仓</el-radio>
            <el-radio value="online_official">在线官方源</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="SHA256 校验值">
          <el-input v-model="sbForm.sha256" placeholder="64位十六进制摘要" :disabled="role !== 'superadmin'" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :disabled="role !== 'superadmin'" @click="selectSingBox">保存 sing-box 生命周期选型</el-button>
          <el-button type="success" :disabled="role !== 'superadmin'" @click="applyDefaultHandoff">下发双栈 TUN 交接契约</el-button>
        </el-form-item>
      </el-form>
    </div>

    <!-- PRO-03: 订阅管理 -->
    <div v-else-if="activeId === 'PRO-03'">
      <el-form inline style="margin-bottom: 12px">
        <el-form-item label="名称"><el-input v-model="subForm.name" placeholder="main-sub" style="width: 130px" :disabled="readonly" /></el-form-item>
        <el-form-item label="远程 URL"><el-input v-model="subForm.url" placeholder="https://..." style="width: 260px" :disabled="readonly" /></el-form-item>
        <el-form-item label="更新出站">
          <el-select v-model="subForm.outbound_mode" style="width: 170px" :disabled="readonly">
            <el-option label="直连 WAN" value="direct_wan" />
            <el-option label="代理出站（不降级）" value="strict_proxy" />
          </el-select>
        </el-form-item>
        <el-form-item><el-button type="primary" :disabled="readonly" @click="saveSub">保存订阅</el-button></el-form-item>
      </el-form>
      <el-table :data="subs" size="small" border style="margin-bottom: 16px">
        <el-table-column prop="name" label="订阅名" width="140" />
        <el-table-column prop="url" label="URL" min-width="220" />
        <el-table-column prop="outbound_mode" label="出站" width="120" />
        <el-table-column prop="node_count" label="节点数" width="80" />
        <el-table-column label="上次同步" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.last_sync_utc) }}</span></template></el-table-column>
        <el-table-column label="操作" width="110">
          <template #default="{ row }">
            <el-button size="small" :disabled="readonly" @click="fetchSub(row.id)">立即拉取</el-button>
          </template>
        </el-table-column>
      </el-table>
      <el-divider>离线/文本订阅直接导入（URI / Base64 / Clash / sing-box JSON）</el-divider>
      <el-input v-model="rawSubText" type="textarea" :rows="4" placeholder="粘贴 ss:// vless:// trojan:// vmess:// hysteria2:// 或 Base64 订阅内容" :disabled="readonly" />
      <div style="margin-top: 8px">
        <el-button type="primary" :disabled="readonly" @click="convertRawSub">解析并持久化节点</el-button>
      </div>
    </div>

    <!-- PRO-04: 节点管理 -->
    <div v-else-if="activeId === 'PRO-04'">
      <el-table :data="nodes" size="small" border empty-text="当前无持久化节点（请在订阅管理导入或拉取订阅）">
        <el-table-column prop="name" label="节点名称" min-width="180" />
        <el-table-column prop="type" label="协议" width="110" />
        <el-table-column prop="server" label="服务器" width="180" />
        <el-table-column prop="port" label="端口" width="90" />
        <el-table-column prop="source" label="来源" width="140" />
      </el-table>
    </div>

    <!-- PRO-05: 策略组及分流 -->
    <div v-else-if="activeId === 'PRO-05'">
      <div style="margin-bottom: 10px">
        <el-button size="small" type="primary" :disabled="readonly" @click="groups.push({ tag: 'group-' + (groups.length + 1), type: 'selector', outbounds: ['direct'] })">新增策略组</el-button>
        <el-button size="small" type="success" :disabled="readonly" @click="saveGroups">保存策略组</el-button>
      </div>
      <el-table :data="groups" size="small" border>
        <el-table-column label="组名 (tag)" width="170">
          <template #default="{ row }"><el-input v-model="row.tag" size="small" :disabled="readonly" /></template>
        </el-table-column>
        <el-table-column label="类型" width="140">
          <template #default="{ row }">
            <el-select v-model="row.type" size="small" :disabled="readonly">
              <el-option label="selector" value="selector" />
              <el-option label="urltest" value="urltest" />
              <el-option label="direct" value="direct" />
              <el-option label="block" value="block" />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column label="出站列表（逗号分隔）">
          <template #default="{ row }">
            <el-input :model-value="(row.outbounds || []).join(',')" @update:model-value="(v: string) => row.outbounds = v.split(',').map(s => s.trim()).filter(Boolean)" size="small" :disabled="readonly" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="80">
          <template #default="{ $index }"><el-button size="small" type="danger" :disabled="readonly" @click="groups.splice($index, 1)">删除</el-button></template>
        </el-table-column>
      </el-table>
    </div>

    <!-- PRO-06: Profile 管理 -->
    <div v-else-if="activeId === 'PRO-06'">
      <el-form label-width="120px" style="max-width: 680px; margin-bottom: 14px">
        <el-form-item label="Profile ID"><el-input v-model="profForm.id" placeholder="main" :disabled="readonly" /></el-form-item>
        <el-form-item label="名称"><el-input v-model="profForm.name" placeholder="主配置" :disabled="readonly" /></el-form-item>
        <el-form-item label="sing-box JSON">
          <el-input v-model="profForm.raw" type="textarea" :rows="5" placeholder='{"outbounds":[{"type":"direct","tag":"direct"}]}' :disabled="readonly" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :disabled="readonly" @click="saveProfile">保存 Profile（保留 x_rule）</el-button>
          <el-button type="success" :disabled="readonly" @click="activateProfile(profForm.id)">预检并激活</el-button>
        </el-form-item>
      </el-form>
      <el-table :data="profiles" size="small" border>
        <el-table-column prop="file" label="Profile 文件" />
        <el-table-column prop="size_bytes" label="大小 (B)" width="120" />
        <el-table-column label="更新时间" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.mod_utc) }}</span></template></el-table-column>
      </el-table>
    </div>

    <!-- PRO-07: 规则集管理 -->
    <div v-else-if="activeId === 'PRO-07'">
      <el-form label-width="120px" style="max-width: 680px; margin-bottom: 14px">
        <el-form-item label="规则集 Tag"><el-input v-model="rsForm.tag" placeholder="geosite-cn" :disabled="readonly" /></el-form-item>
        <el-form-item label="格式">
          <el-select v-model="rsForm.format" :disabled="readonly">
            <el-option label="source (JSON)" value="source" />
            <el-option label="binary (.srs)" value="binary" />
          </el-select>
        </el-form-item>
        <el-form-item label="内容">
          <el-input v-model="rsForm.payload" type="textarea" :rows="4" placeholder='{"version":1,"rules":[]}' :disabled="readonly" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :disabled="readonly" @click="syncRuleSet">校验并原子同步规则集</el-button>
        </el-form-item>
      </el-form>
      <el-table :data="rulesets" size="small" border>
        <el-table-column prop="file" label="规则集文件" />
        <el-table-column prop="size_bytes" label="大小 (B)" width="120" />
        <el-table-column label="更新时间" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.mod_utc) }}</span></template></el-table-column>
      </el-table>
    </div>

    <!-- PRO-08: 代理内部 DNS -->
    <div v-else-if="activeId === 'PRO-08' && proxyDNS">
      <el-form label-width="190px" style="max-width: 580px">
        <el-form-item label="国内 DNS"><el-input v-model="proxyDNS.domestic_dns" :disabled="readonly" /></el-form-item>
        <el-form-item label="代理上游 DNS"><el-input v-model="proxyDNS.proxy_dns" :disabled="readonly" /></el-form-item>
        <el-form-item label="default_domain_resolver"><el-input v-model="proxyDNS.default_domain_resolver" :disabled="readonly" /></el-form-item>
        <el-form-item label="启用 FakeIP"><el-switch v-model="proxyDNS.fakeip_enabled" :disabled="readonly" /></el-form-item>
        <el-form-item label="启用流量嗅探 (Sniff)"><el-switch v-model="proxyDNS.sniff_enabled" :disabled="readonly" /></el-form-item>
        <el-form-item><el-button type="primary" :disabled="readonly" @click="saveProxyDNS">保存代理内部 DNS</el-button></el-form-item>
      </el-form>
    </div>

    <!-- PRO-09: 面板与代理诊断 -->
    <div v-else-if="activeId === 'PRO-09'">
      <el-button size="small" type="primary" @click="load" style="margin-bottom: 12px">执行实时诊断探活</el-button>
      <el-descriptions v-if="diag" :column="2" border size="small">
        <el-descriptions-item label="故障分类">
          <el-tag :type="diag.report?.classification === 'HEALTHY' ? 'success' : 'danger'">{{ diag.report?.classification }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="基础网络影响">{{ diag.report?.base_network_affected ? '受影响' : '零影响（隔离）' }}</el-descriptions-item>
        <el-descriptions-item label="sing-box 进程状态">{{ diag.singbox?.state }}</el-descriptions-item>
        <el-descriptions-item label="TUN 接口 (tun0)">{{ diag.singbox?.tun_present ? '已就绪' : '未就绪' }}</el-descriptions-item>
        <el-descriptions-item label="Clash API (127.0.0.1:9090)">{{ diag.singbox?.clash_api_ready ? '已监听' : '未监听' }}</el-descriptions-item>
        <el-descriptions-item label="建议动作">{{ diag.report?.suggested_action }}</el-descriptions-item>
      </el-descriptions>
    </div>

    <!-- PRO-10: Omnia 通知与调度 -->
    <div v-else-if="activeId === 'PRO-10' && notifyCfg">
      <el-form label-width="190px" style="max-width: 560px">
        <el-form-item label="启用 Omnia 独立通知"><el-switch v-model="notifyCfg.enabled" :disabled="readonly" /></el-form-item>
        <el-form-item label="通知与定时更新出站">
          <el-select v-model="notifyCfg.outbound_mode" :disabled="readonly">
            <el-option label="direct_wan" value="direct_wan" />
            <el-option label="strict_proxy" value="strict_proxy" />
          </el-select>
        </el-form-item>
        <el-form-item label="订阅自动刷新周期（小时）"><el-input-number v-model="notifyCfg.sub_auto_refresh_hours" :min="0" :max="720" :disabled="readonly" /></el-form-item>
        <el-form-item label="规则集自动更新周期（小时）"><el-input-number v-model="notifyCfg.ruleset_auto_hours" :min="0" :max="720" :disabled="readonly" /></el-form-item>
        <el-form-item>
          <el-button type="primary" :disabled="readonly" @click="saveNotify">保存通知与调度</el-button>
        </el-form-item>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest as apiFetch, formatErrorMessage } from '../../core/api'
import { notifyError, notifySuccess } from '../../core/notify'
import StatusBadge from '../../core/StatusBadge.vue'
import { formatLocalDateTime } from '../../core/time'

const props = defineProps<{ activeId: string; contractVersion: string; role?: string }>()
const readonly = computed(() => props.role === 'readonly')

const loading = ref(false)
const loadErr = ref('')
const err = ref('')
const ok = ref('')

watch(ok, (val) => {
  if (val) {
    notifySuccess(val)
    ok.value = ''
  }
})
watch(err, (val) => {
  if (val) {
    notifyError('操作失败', formatErrorMessage(val))
    err.value = ''
  }
})

const runtime = ref<any>(null)
const subs = ref<any[]>([])
const nodes = ref<any[]>([])
const groups = ref<any[]>([])
const profiles = ref<any[]>([])
const rulesets = ref<any[]>([])
const proxyDNS = ref<any>(null)
const diag = ref<any>(null)
const notifyCfg = ref<any>(null)

const sbForm = reactive({ channel: 'stable', version: '1.12.2', source: 'local_iso_repo', sha256: '' })
const subForm = reactive({ name: '', url: '', outbound_mode: 'direct_wan', enabled: true })
const rawSubText = ref('')
const profForm = reactive({ id: 'main', name: '主配置', raw: '{"outbounds":[{"type":"direct","tag":"direct"}]}' })
const rsForm = reactive({ tag: 'geosite-cn', format: 'source', payload: '{"version":1,"rules":[]}' })

async function load() {
  loading.value = true
  err.value = ''
  try {
    if (props.activeId === 'PRO-01' || props.activeId === 'PRO-02') {
      runtime.value = await apiFetch<any>('/api/v1/omnia/runtime')
    } else if (props.activeId === 'PRO-03') {
      const r = await apiFetch<any>('/api/v1/omnia/subscriptions')
      subs.value = r.subscriptions || []
    } else if (props.activeId === 'PRO-04') {
      const r = await apiFetch<any>('/api/v1/omnia/nodes')
      nodes.value = Array.isArray(r) ? r : (r.nodes || [])
    } else if (props.activeId === 'PRO-05') {
      const r = await apiFetch<any>('/api/v1/omnia/policy-groups')
      groups.value = r.policy_groups || []
    } else if (props.activeId === 'PRO-06') {
      const r = await apiFetch<any>('/api/v1/omnia/profiles')
      profiles.value = r.profiles || []
    } else if (props.activeId === 'PRO-07') {
      const r = await apiFetch<any>('/api/v1/omnia/rulesets')
      rulesets.value = r.rulesets || []
    } else if (props.activeId === 'PRO-08') {
      proxyDNS.value = await apiFetch<any>('/api/v1/omnia/dns')
    } else if (props.activeId === 'PRO-09') {
      diag.value = await apiFetch<any>('/api/v1/omnia/diagnostics')
    } else if (props.activeId === 'PRO-10') {
      notifyCfg.value = await apiFetch<any>('/api/v1/omnia/notify')
    }
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  } finally {
    loading.value = false
  }
}

async function controlSingBox(action: string) {
  err.value = ''; ok.value = ''
  try {
    await apiFetch('/api/v1/omnia/singbox/control', { method: 'POST', body: JSON.stringify({ action }) })
    ok.value = '已执行动作：' + action
    await load()
  } catch (e: any) { err.value = e.message || String(e) }
}

async function exportOmniaBackup() {
  err.value = ''; ok.value = ''
  try {
    const r = await apiFetch<any>('/api/v1/omnia/backup', { method: 'POST', body: JSON.stringify({}) })
    ok.value = '已导出独立备份：' + r.backup_file + ' (SHA256: ' + r.sha256?.slice(0, 12) + '...)'
  } catch (e: any) { err.value = e.message || String(e) }
}

async function selectSingBox() {
  err.value = ''; ok.value = ''
  try {
    await apiFetch('/api/v1/omnia/singbox/select', { method: 'POST', body: JSON.stringify(sbForm) })
    ok.value = 'sing-box 生命周期选型已保存'
    await load()
  } catch (e: any) { err.value = e.message || String(e) }
}

async function applyDefaultHandoff() {
  err.value = ''; ok.value = ''
  try {
    await apiFetch('/api/v1/omnia/handoff', {
      method: 'POST',
      body: JSON.stringify({
        handoff: { mode: 'scheme_a_veth_tun', fwmark_hex: '0x10', route_table: 100, veth_host_ip: '169.254.100.1/30', veth_ns_ip: '169.254.100.2/30' },
        dualstack: { enable_ipv4: true, enable_ipv6: true, preserve_zero_nat66: true, lan_ipv6_gua_pass_through: true },
        dns: { base_dns_addr: '127.0.0.1:5353', proxy_dns_addr: '127.0.0.1:1053', domestic_direct_only: true },
      }),
    })
    ok.value = '双栈 TUN 交接契约已下发'
    await load()
  } catch (e: any) { err.value = e.message || String(e) }
}

async function saveSub() {
  err.value = ''; ok.value = ''
  try {
    await apiFetch('/api/v1/omnia/subscriptions', { method: 'POST', body: JSON.stringify(subForm) })
    ok.value = '订阅源已保存'
    await load()
  } catch (e: any) { err.value = e.message || String(e) }
}

async function fetchSub(id: string) {
  err.value = ''; ok.value = ''
  try {
    const r = await apiFetch<any>('/api/v1/omnia/subscriptions/fetch', { method: 'POST', body: JSON.stringify({ id }) })
    ok.value = '订阅拉取成功，解析节点数：' + r.node_count
    await load()
  } catch (e: any) { err.value = e.message || String(e) }
}

async function convertRawSub() {
  err.value = ''; ok.value = ''
  try {
    const r = await apiFetch<any>('/api/v1/omnia/subscriptions/convert', {
      method: 'POST',
      body: JSON.stringify({ source: 'manual-import', raw: rawSubText.value, operators: { deduplicate: true } }),
    })
    ok.value = '已解析并持久化节点数：' + r.node_count
  } catch (e: any) { err.value = e.message || String(e) }
}

async function saveGroups() {
  err.value = ''; ok.value = ''
  try {
    await apiFetch('/api/v1/omnia/policy-groups', { method: 'POST', body: JSON.stringify({ policy_groups: groups.value }) })
    ok.value = '策略组已持久化'
  } catch (e: any) { err.value = e.message || String(e) }
}

async function saveProfile() {
  err.value = ''; ok.value = ''
  try {
    await apiFetch('/api/v1/omnia/profiles', {
      method: 'POST',
      body: JSON.stringify({ id: profForm.id, name: profForm.name, raw_config: JSON.parse(profForm.raw) }),
    })
    ok.value = 'Profile 已保存'
    await load()
  } catch (e: any) { err.value = e.message || String(e) }
}

async function activateProfile(id: string) {
  err.value = ''; ok.value = ''
  try {
    await apiFetch('/api/v1/omnia/profiles/activate', { method: 'POST', body: JSON.stringify({ id }) })
    ok.value = 'Profile 已激活：' + id
  } catch (e: any) { err.value = e.message || String(e) }
}

async function syncRuleSet() {
  err.value = ''; ok.value = ''
  try {
    await apiFetch('/api/v1/omnia/rulesets/sync', { method: 'POST', body: JSON.stringify(rsForm) })
    ok.value = '规则集已原子同步'
    await load()
  } catch (e: any) { err.value = e.message || String(e) }
}

async function saveProxyDNS() {
  err.value = ''; ok.value = ''
  try {
    await apiFetch('/api/v1/omnia/dns', { method: 'POST', body: JSON.stringify(proxyDNS.value) })
    ok.value = '代理内部 DNS 已保存'
  } catch (e: any) { err.value = e.message || String(e) }
}

async function saveNotify() {
  err.value = ''; ok.value = ''
  try {
    await apiFetch('/api/v1/omnia/notify', { method: 'POST', body: JSON.stringify(notifyCfg.value) })
    ok.value = 'Omnia 通知与调度配置已保存'
  } catch (e: any) { err.value = e.message || String(e) }
}

watch(() => props.activeId, load)
onMounted(load)
</script>
