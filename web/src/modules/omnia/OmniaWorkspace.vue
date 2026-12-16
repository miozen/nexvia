<template>
  <div v-loading="loading">
    <div v-if="loadErr" class="nx-error-box">
      <span>{{ loadErr }}</span>
      <el-button size="small" type="danger" plain @click="load">重试</el-button>
    </div>

    <!-- PRO-01: 代理服务概览 -->
    <div v-if="activeId === 'PRO-01'">
      <el-descriptions v-if="runtime" :column="2" border size="small" style="margin-bottom: 12px">
        <el-descriptions-item label="NexProxy 守护版本">{{ runtime.omnia_version }}</el-descriptions-item>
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
      <div style="display: flex; gap: 8px; flex-wrap: wrap; margin-bottom: 14px">
        <el-button size="small" @click="load">刷新实探</el-button>
        <el-button size="small" type="success" :disabled="readonly" @click="controlSingBox('start')">启动 sing-box</el-button>
        <el-button size="small" type="warning" :disabled="readonly" @click="controlSingBox('manual_pause')">人工暂停</el-button>
        <el-button size="small" :disabled="readonly" @click="controlSingBox('resume')">解除暂停</el-button>
        <el-button size="small" type="primary" plain :disabled="readonly" @click="generateCandidate">生成候选配置</el-button>
        <el-button size="small" plain :disabled="readonly" @click="rollbackActiveConfig">回退上一配置</el-button>
        <el-button size="small" @click="runConnectivityProbe">多目标连通性测速</el-button>
        <el-button size="small" type="primary" :disabled="role !== 'superadmin'" @click="exportOmniaBackup">导出独立备份</el-button>
      </div>
      <el-table v-if="probeResults.length > 0" :data="probeResults" size="small" border>
        <el-table-column prop="name" label="探测目标" width="160" />
        <el-table-column prop="target" label="端点" width="200" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }"><StatusBadge :tone="row.ok ? 'ok' : 'err'" :label="row.ok ? '可达' : '不可达'" /></template>
        </el-table-column>
        <el-table-column prop="latency_ms" label="延迟 (ms)" width="110" />
        <el-table-column prop="error" label="详情" min-width="180" />
      </el-table>
    </div>

    <!-- PRO-02: 核心、TUN 与控制面板 -->
    <div v-else-if="activeId === 'PRO-02'">
      <el-form label-width="180px" size="small" style="max-width: 640px; margin-bottom: 18px">
        <el-form-item label="sing-box 渠道">
          <el-radio-group v-model="sbForm.channel" :disabled="role !== 'superadmin'">
            <el-radio value="stable">稳定版（推荐）</el-radio>
            <el-radio value="beta">测试版</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="版本号"><el-input v-model="sbForm.version" placeholder="1.12.2" :disabled="role !== 'superadmin'" /></el-form-item>
        <el-form-item label="安装来源">
          <el-radio-group v-model="sbForm.source" :disabled="role !== 'superadmin'">
            <el-radio value="local_iso_repo">离线快照/本地仓</el-radio>
            <el-radio value="online_official">在线官方源</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="SHA256 校验值"><el-input v-model="sbForm.sha256" placeholder="64位十六进制摘要" :disabled="role !== 'superadmin'" /></el-form-item>
        <el-form-item>
          <el-button type="primary" :disabled="role !== 'superadmin'" @click="selectSingBox">保存 sing-box 生命周期选型</el-button>
          <el-button type="success" :disabled="role !== 'superadmin'" @click="applyDefaultHandoff">下发 Plan A 双栈 TUN 交接契约</el-button>
        </el-form-item>
      </el-form>

      <el-divider>Clash API 与控制面板设置（dashboard.json）</el-divider>
      <el-form v-if="dashCfg" label-width="180px" size="small" style="max-width: 640px">
        <el-form-item label="启用 Clash API"><el-switch v-model="dashCfg.enabled" :disabled="readonly" /></el-form-item>
        <el-form-item label="监听地址与端口">
          <div style="display: flex; gap: 8px; width: 100%">
            <el-input v-model="dashCfg.listen" placeholder="127.0.0.1" :disabled="readonly" />
            <el-input-number v-model="dashCfg.listen_port" :min="1024" :max="65535" :disabled="readonly" />
          </div>
        </el-form-item>
        <el-form-item label="访问密钥（只写掩码）"><el-input v-model="dashCfg.secret" type="password" show-password :disabled="readonly" /></el-form-item>
        <el-form-item label="面板前端">
          <el-select v-model="dashCfg.ui" :disabled="readonly">
            <el-option label="MetaCubeXD" value="metacubexd" />
            <el-option label="Yacd" value="yacd" />
          </el-select>
        </el-form-item>
        <el-form-item><el-button type="primary" :disabled="readonly" @click="saveDashboard">保存面板设置</el-button></el-form-item>
      </el-form>
    </div>

    <!-- PRO-03: 订阅管理与转换策略 -->
    <div v-else-if="activeId === 'PRO-03'">
      <el-form inline size="small" style="margin-bottom: 12px">
        <el-form-item label="名称"><el-input v-model="subForm.name" placeholder="main-sub" style="width: 120px" :disabled="readonly" /></el-form-item>
        <el-form-item label="远程 URL"><el-input v-model="subForm.url" placeholder="https://..." style="width: 240px" :disabled="readonly" /></el-form-item>
        <el-form-item label="更新出站">
          <el-select v-model="subForm.outbound_mode" style="width: 150px" :disabled="readonly">
            <el-option label="直连 WAN" value="direct_wan" />
            <el-option label="严格代理（不降级）" value="strict_proxy" />
          </el-select>
        </el-form-item>
        <el-form-item label="专用 DNS">
          <el-select v-model="subForm.dedicated_dns_mode" style="width: 150px" :disabled="readonly">
            <el-option label="不使用" value="none" />
            <el-option label="已有 Profile DNS" value="profile_dns" />
            <el-option label="机场专用 DNS" value="dedicated" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="subForm.dedicated_dns_mode !== 'none'" label="DNS 地址/标识">
          <el-input v-model="subForm.dedicated_dns_addr" placeholder="如 base_dns 或 223.5.5.5" style="width: 160px" :disabled="readonly" />
        </el-form-item>
        <el-form-item><el-button type="primary" :disabled="readonly" @click="saveSub">保存订阅</el-button></el-form-item>
      </el-form>

      <el-table :data="subs" size="small" border style="margin-bottom: 16px">
        <el-table-column prop="name" label="订阅名" width="130" />
        <el-table-column prop="url" label="URL" min-width="200" />
        <el-table-column prop="outbound_mode" label="出站" width="110" />
        <el-table-column prop="dedicated_dns_mode" label="DNS 绑定" width="110" />
        <el-table-column prop="node_count" label="节点数" width="75" />
        <el-table-column label="上次同步" width="165"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.last_sync_utc) }}</span></template></el-table-column>
        <el-table-column label="操作" width="160">
          <template #default="{ row }">
            <el-button size="small" :disabled="readonly" @click="fetchSub(row.id)">拉取</el-button>
            <el-button size="small" type="danger" link :disabled="readonly" @click="deleteSub(row.id)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-divider>转换过滤与主节点池策略（Omnia 78ad086）</el-divider>
      <el-form v-if="subPolicy" inline size="small" style="margin-bottom: 14px">
        <el-form-item label="禁用关键词（逗号分隔）">
          <el-input v-model="bannedKeywordsText" placeholder="官网,剩余流量,过期" style="width: 240px" :disabled="readonly" />
        </el-form-item>
        <el-form-item label="最大倍率过滤"><el-input-number v-model="subPolicy.rate_filter_max" :min="0" :max="100" :step="0.5" :disabled="readonly" /></el-form-item>
        <el-form-item label="主节点池 Tag"><el-input v-model="subPolicy.main_pool_tag" style="width: 150px" :disabled="readonly" /></el-form-item>
        <el-form-item label="节点去重"><el-switch v-model="subPolicy.deduplicate" :disabled="readonly" /></el-form-item>
        <el-form-item><el-button type="primary" :disabled="readonly" @click="saveSubPolicy">保存转换策略</el-button></el-form-item>
      </el-form>

      <el-divider>离线/文本订阅直接导入（URI / Base64 / Clash / sing-box JSON）</el-divider>
      <el-input v-model="rawSubText" type="textarea" :rows="4" placeholder="粘贴 ss:// vless:// trojan:// vmess:// hysteria2:// 或 Base64 订阅内容" :disabled="readonly" />
      <div style="margin-top: 8px">
        <el-button type="primary" :disabled="readonly" @click="convertRawSub">解析并持久化节点</el-button>
      </div>
    </div>

    <!-- PRO-04: 节点管理（检索 + 手工 CRUD + 延迟测速） -->
    <div v-else-if="activeId === 'PRO-04'">
      <el-form inline size="small" style="margin-bottom: 10px">
        <el-form-item label="检索"><el-input v-model="nodeSearch" placeholder="按名称/协议/服务器筛选" clearable style="width: 220px" /></el-form-item>
        <el-form-item label="节点名"><el-input v-model="nodeForm.name" placeholder="hk-01" style="width: 120px" :disabled="readonly" /></el-form-item>
        <el-form-item label="协议">
          <el-select v-model="nodeForm.type" style="width: 120px" :disabled="readonly">
            <el-option label="vless" value="vless" />
            <el-option label="vmess" value="vmess" />
            <el-option label="trojan" value="trojan" />
            <el-option label="shadowsocks" value="shadowsocks" />
            <el-option label="hysteria2" value="hysteria2" />
          </el-select>
        </el-form-item>
        <el-form-item label="服务器"><el-input v-model="nodeForm.server" placeholder="example.com" style="width: 160px" :disabled="readonly" /></el-form-item>
        <el-form-item label="端口"><el-input-number v-model="nodeForm.port" :min="1" :max="65535" :disabled="readonly" /></el-form-item>
        <el-form-item><el-button type="primary" :disabled="readonly" @click="saveManualNode">添加/更新节点</el-button></el-form-item>
      </el-form>

      <el-table :data="filteredNodes" size="small" border empty-text="当前无持久化节点（请在订阅管理导入或上方添加手工节点）">
        <el-table-column prop="name" label="节点名称" min-width="160" />
        <el-table-column prop="type" label="协议" width="105" />
        <el-table-column prop="server" label="服务器" width="180" />
        <el-table-column prop="port" label="端口" width="80" />
        <el-table-column prop="source" label="来源" width="110" />
        <el-table-column label="操作" width="160">
          <template #default="{ row }">
            <el-button size="small" link type="primary" @click="probeNode(row)">测速</el-button>
            <el-button size="small" link type="danger" :disabled="readonly" @click="deleteNode(row.name)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- PRO-05: 策略组及动态选择器 -->
    <div v-else-if="activeId === 'PRO-05'">
      <div style="margin-bottom: 10px; display: flex; gap: 8px; flex-wrap: wrap">
        <el-button size="small" type="primary" :disabled="readonly" @click="groups.push({ tag: 'group-' + (groups.length + 1), type: 'selector', outbounds: ['direct'] })">新增策略组</el-button>
        <el-button size="small" type="success" :disabled="readonly" @click="saveGroups">保存策略组</el-button>
      </div>
      <el-table :data="groups" size="small" border>
        <el-table-column label="组名 (tag)" width="170">
          <template #default="{ row }"><el-input v-model="row.tag" size="small" :disabled="readonly" /></template>
        </el-table-column>
        <el-table-column label="类型" width="130">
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

    <!-- PRO-06: Profile 与配置生成 -->
    <div v-else-if="activeId === 'PRO-06'">
      <el-form label-width="120px" size="small" style="max-width: 720px; margin-bottom: 14px">
        <el-form-item label="Profile ID"><el-input v-model="profForm.id" placeholder="main" :disabled="readonly" /></el-form-item>
        <el-form-item label="名称"><el-input v-model="profForm.name" placeholder="主配置" :disabled="readonly" /></el-form-item>
        <el-form-item label="sing-box JSON">
          <el-input v-model="profForm.raw" type="textarea" :rows="6" placeholder='{"outbounds":[{"type":"direct","tag":"direct"}]}' :disabled="readonly" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :disabled="readonly" @click="saveProfile">保存 Profile（保留 x_rule）</el-button>
          <el-button type="success" :disabled="readonly" @click="activateProfile(profForm.id)">预检并激活</el-button>
          <el-button :disabled="readonly" @click="generateCandidate">由当前节点/策略组合成候选</el-button>
          <el-button type="warning" plain :disabled="readonly" @click="rollbackActiveConfig">回退上一激活快照</el-button>
        </el-form-item>
      </el-form>
      <el-table :data="profiles" size="small" border>
        <el-table-column prop="file" label="Profile 文件" />
        <el-table-column prop="size_bytes" label="大小 (B)" width="120" />
        <el-table-column label="更新时间" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.mod_utc) }}</span></template></el-table-column>
      </el-table>
    </div>

    <!-- PRO-07: 规则集管理与同步策略 -->
    <div v-else-if="activeId === 'PRO-07'">
      <el-form v-if="rsPolicy" inline size="small" style="margin-bottom: 12px">
        <el-form-item label="同步模式">
          <el-select v-model="rsPolicy.mode" style="width: 120px" :disabled="readonly">
            <el-option label="远程同步" value="remote" />
            <el-option label="本地离线" value="local" />
          </el-select>
        </el-form-item>
        <el-form-item label="拉取出站">
          <el-select v-model="rsPolicy.fetch_strategy" style="width: 150px" :disabled="readonly">
            <el-option label="直连 WAN" value="direct_wan" />
            <el-option label="严格代理（不降级）" value="strict_proxy" />
          </el-select>
        </el-form-item>
        <el-form-item label="自动更新"><el-switch v-model="rsPolicy.auto_update" :disabled="readonly" /></el-form-item>
        <el-form-item label="更新后自动应用"><el-switch v-model="rsPolicy.auto_apply_after_update" :disabled="readonly" /></el-form-item>
        <el-form-item><el-button type="primary" :disabled="readonly" @click="saveRuleSetPolicy">保存策略</el-button></el-form-item>
      </el-form>

      <el-form label-width="120px" size="small" style="max-width: 680px; margin-bottom: 14px">
        <el-form-item label="规则集 Tag"><el-input v-model="rsForm.tag" placeholder="geosite-cn" :disabled="readonly" /></el-form-item>
        <el-form-item label="格式">
          <el-select v-model="rsForm.format" :disabled="readonly">
            <el-option label="source (JSON)" value="source" />
            <el-option label="binary (.srs)" value="binary" />
          </el-select>
        </el-form-item>
        <el-form-item label="内容"><el-input v-model="rsForm.payload" type="textarea" :rows="4" placeholder='{"version":1,"rules":[]}' :disabled="readonly" /></el-form-item>
        <el-form-item><el-button type="primary" :disabled="readonly" @click="syncRuleSet">校验并原子同步规则集</el-button></el-form-item>
      </el-form>
      <el-table :data="rulesets" size="small" border>
        <el-table-column prop="file" label="规则集文件" />
        <el-table-column prop="size_bytes" label="大小 (B)" width="120" />
        <el-table-column label="更新时间" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.mod_utc) }}</span></template></el-table-column>
      </el-table>
    </div>

    <!-- PRO-08: 代理内部 DNS -->
    <div v-else-if="activeId === 'PRO-08' && proxyDNS">
      <el-form label-width="190px" size="small" style="max-width: 600px">
        <el-form-item label="国内 DNS"><el-input v-model="proxyDNS.domestic_dns" :disabled="readonly" /></el-form-item>
        <el-form-item label="代理上游 DNS"><el-input v-model="proxyDNS.proxy_dns" :disabled="readonly" /></el-form-item>
        <el-form-item label="default_domain_resolver"><el-input v-model="proxyDNS.default_domain_resolver" :disabled="readonly" /></el-form-item>
        <el-form-item label="启用 FakeIP"><el-switch v-model="proxyDNS.fakeip_enabled" :disabled="readonly" /></el-form-item>
        <el-form-item label="启用流量嗅探 (Sniff)"><el-switch v-model="proxyDNS.sniff_enabled" :disabled="readonly" /></el-form-item>
        <el-form-item><el-button type="primary" :disabled="readonly" @click="saveProxyDNS">保存代理内部 DNS</el-button></el-form-item>
      </el-form>
    </div>

    <!-- PRO-09: 网络诊断与连通性 -->
    <div v-else-if="activeId === 'PRO-09'">
      <div style="display: flex; gap: 8px; margin-bottom: 12px">
        <el-button size="small" type="primary" @click="load">执行实时诊断探活</el-button>
        <el-button size="small" @click="runConnectivityProbe">执行多目标连通性探针</el-button>
      </div>
      <el-descriptions v-if="diag" :column="2" border size="small" style="margin-bottom: 14px">
        <el-descriptions-item label="故障分类">
          <el-tag :type="diag.report?.classification === 'HEALTHY' ? 'success' : 'danger'">{{ diag.report?.classification }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="基础网络影响">{{ diag.report?.base_network_affected ? '受影响' : '零影响（隔离）' }}</el-descriptions-item>
        <el-descriptions-item label="sing-box 进程状态">{{ diag.singbox?.state }}</el-descriptions-item>
        <el-descriptions-item label="TUN 接口 (tun0)">{{ diag.singbox?.tun_present ? '已就绪' : '未就绪' }}</el-descriptions-item>
        <el-descriptions-item label="Clash API">{{ diag.singbox?.clash_api_ready ? '已监听' : '未监听' }}</el-descriptions-item>
        <el-descriptions-item label="建议动作">{{ diag.report?.suggested_action }}</el-descriptions-item>
      </el-descriptions>
      <el-table v-if="probeResults.length > 0" :data="probeResults" size="small" border>
        <el-table-column prop="name" label="目标" width="150" />
        <el-table-column prop="target" label="地址" width="200" />
        <el-table-column label="状态" width="100"><template #default="{ row }"><StatusBadge :tone="row.ok ? 'ok' : 'err'" :label="row.ok ? '正常' : '失败'" /></template></el-table-column>
        <el-table-column prop="latency_ms" label="延迟 (ms)" width="110" />
      </el-table>
    </div>

    <!-- PRO-10: 通知与计划任务 -->
    <div v-else-if="activeId === 'PRO-10' && notifyCfg">
      <el-form label-width="190px" size="small" style="max-width: 600px">
        <el-form-item label="启用 NexProxy 独立通知"><el-switch v-model="notifyCfg.enabled" :disabled="readonly" /></el-form-item>
        <el-form-item label="通知与定时更新出站">
          <el-select v-model="notifyCfg.outbound_mode" :disabled="readonly">
            <el-option label="直连 WAN (direct_wan)" value="direct_wan" />
            <el-option label="严格代理 (strict_proxy)" value="strict_proxy" />
          </el-select>
        </el-form-item>
        <el-form-item label="订阅自动刷新周期（小时）"><el-input-number v-model="notifyCfg.sub_auto_refresh_hours" :min="0" :max="720" :disabled="readonly" /></el-form-item>
        <el-form-item label="规则集自动更新周期（小时）"><el-input-number v-model="notifyCfg.ruleset_auto_hours" :min="0" :max="720" :disabled="readonly" /></el-form-item>
        <el-form-item label="启用 Telegram 通知"><el-switch v-model="notifyCfg.telegram_enabled" :disabled="readonly" /></el-form-item>
        <el-form-item v-if="notifyCfg.telegram_enabled" label="Telegram Bot Token"><el-input v-model="notifyCfg.telegram_bot_token" type="password" show-password :disabled="readonly" /></el-form-item>
        <el-form-item v-if="notifyCfg.telegram_enabled" label="Telegram Chat ID"><el-input v-model="notifyCfg.telegram_chat_id" :disabled="readonly" /></el-form-item>
        <el-form-item>
          <el-button type="primary" :disabled="readonly" @click="saveNotify">保存通知与调度</el-button>
          <el-button :disabled="readonly" @click="testNotify">发送测试通知</el-button>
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

watch(ok, (val) => { if (val) { notifySuccess(val); ok.value = '' } })
watch(err, (val) => { if (val) { notifyError('操作失败', formatErrorMessage(val)); err.value = '' } })

const runtime = ref<any>(null)
const subs = ref<any[]>([])
const subPolicy = ref<any>(null)
const bannedKeywordsText = ref('')
const nodes = ref<any[]>([])
const nodeSearch = ref('')
const groups = ref<any[]>([])
const profiles = ref<any[]>([])
const rulesets = ref<any[]>([])
const rsPolicy = ref<any>(null)
const proxyDNS = ref<any>(null)
const diag = ref<any>(null)
const dashCfg = ref<any>(null)
const notifyCfg = ref<any>(null)
const probeResults = ref<any[]>([])

const sbForm = reactive({ channel: 'stable', version: '1.12.2', source: 'local_iso_repo', sha256: '' })
const subForm = reactive({ name: '', url: '', outbound_mode: 'direct_wan', dedicated_dns_mode: 'none', dedicated_dns_addr: '', enabled: true })
const nodeForm = reactive({ name: '', type: 'vless', server: '', port: 443 })
const rawSubText = ref('')
const profForm = reactive({ id: 'main', name: '主配置', raw: '{"outbounds":[{"type":"direct","tag":"direct"}]}' })
const rsForm = reactive({ tag: 'geosite-cn', format: 'source', payload: '{"version":1,"rules":[]}' })

const filteredNodes = computed(() => {
  const q = nodeSearch.value.trim().toLowerCase()
  if (!q) return nodes.value
  return nodes.value.filter((n) =>
    `${n.name || ''} ${n.type || ''} ${n.server || ''} ${n.source || ''}`.toLowerCase().includes(q)
  )
})

async function load() {
  loading.value = true
  loadErr.value = ''
  try {
    if (props.activeId === 'PRO-01') {
      runtime.value = await apiFetch<any>('/api/v1/omnia/runtime')
    } else if (props.activeId === 'PRO-02') {
      runtime.value = await apiFetch<any>('/api/v1/omnia/runtime')
      dashCfg.value = await apiFetch<any>('/api/v1/omnia/dashboard')
    } else if (props.activeId === 'PRO-03') {
      const [r, pol] = await Promise.all([
        apiFetch<any>('/api/v1/omnia/subscriptions'),
        apiFetch<any>('/api/v1/omnia/subscriptions/policy'),
      ])
      subs.value = r.subscriptions || []
      subPolicy.value = pol
      bannedKeywordsText.value = (pol?.banned_keywords || []).join(',')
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
      const [r, pol] = await Promise.all([
        apiFetch<any>('/api/v1/omnia/rulesets'),
        apiFetch<any>('/api/v1/omnia/rulesets/policy'),
      ])
      rulesets.value = r.rulesets || []
      rsPolicy.value = pol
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
  try { await apiFetch('/api/v1/omnia/singbox/control', { method: 'POST', body: JSON.stringify({ action }) }); ok.value = `已执行 ${action}`; await load() }
  catch (e: any) { err.value = e.message }
}
async function selectSingBox() {
  try { await apiFetch('/api/v1/omnia/singbox/select', { method: 'POST', body: JSON.stringify(sbForm) }); ok.value = 'sing-box 生命周期选型已保存'; await load() }
  catch (e: any) { err.value = e.message }
}
async function applyDefaultHandoff() {
  try {
    await apiFetch('/api/v1/omnia/handoff', {
      method: 'POST',
      body: JSON.stringify({
        handoff: { tun_interface: 'tun0', routing_table_id: 200, fwmark_hex: '0x200', anti_loop_mark_hex: '0xff' },
        dualstack: { ipv4_cidr: '172.19.0.1/30', ipv6_cidr: 'fdfe:dcba:9876::1/126', auto_route: false },
        dns: { base_dns_addr: '127.0.0.1:5353', default_domain_resolver: 'base_dns' },
      }),
    })
    ok.value = 'Plan A 双栈 TUN 交接契约已下发'
  } catch (e: any) { err.value = e.message }
}
async function saveDashboard() {
  try { dashCfg.value = await apiFetch('/api/v1/omnia/dashboard', { method: 'POST', body: JSON.stringify(dashCfg.value) }); ok.value = 'Clash API 面板设置已保存' }
  catch (e: any) { err.value = e.message }
}
async function saveSub() {
  try { await apiFetch('/api/v1/omnia/subscriptions', { method: 'POST', body: JSON.stringify(subForm) }); ok.value = '订阅已保存'; subForm.name = ''; subForm.url = ''; await load() }
  catch (e: any) { err.value = e.message }
}
async function deleteSub(id: string) {
  try { await apiFetch('/api/v1/omnia/subscriptions/delete', { method: 'POST', body: JSON.stringify({ id }) }); ok.value = '订阅已删除'; await load() }
  catch (e: any) { err.value = e.message }
}
async function fetchSub(id: string) {
  try { const r = await apiFetch<any>('/api/v1/omnia/subscriptions/fetch', { method: 'POST', body: JSON.stringify({ id }) }); ok.value = `订阅已同步，解析 ${r.node_count} 个节点`; await load() }
  catch (e: any) { err.value = e.message }
}
async function saveSubPolicy() {
  try {
    subPolicy.value.banned_keywords = bannedKeywordsText.value.split(',').map((s) => s.trim()).filter(Boolean)
    await apiFetch('/api/v1/omnia/subscriptions/policy', { method: 'POST', body: JSON.stringify(subPolicy.value) })
    ok.value = '转换过滤策略已保存'
  } catch (e: any) { err.value = e.message }
}
async function convertRawSub() {
  try { const r = await apiFetch<any>('/api/v1/omnia/subscriptions/convert', { method: 'POST', body: JSON.stringify({ raw: rawSubText.value, source: 'manual-import' }) }); ok.value = `成功解析并持久化 ${r.count} 个节点` }
  catch (e: any) { err.value = e.message }
}
async function saveManualNode() {
  try { await apiFetch('/api/v1/omnia/nodes/save', { method: 'POST', body: JSON.stringify(nodeForm) }); ok.value = `节点 ${nodeForm.name} 已保存`; nodeForm.name = ''; nodeForm.server = ''; await load() }
  catch (e: any) { err.value = e.message }
}
async function deleteNode(name: string) {
  try { await apiFetch('/api/v1/omnia/nodes/delete', { method: 'POST', body: JSON.stringify({ name }) }); ok.value = `节点 ${name} 已删除`; await load() }
  catch (e: any) { err.value = e.message }
}
async function probeNode(row: any) {
  try {
    const r = await apiFetch<any>('/api/v1/omnia/nodes/probe', { method: 'POST', body: JSON.stringify({ server: row.server, port: row.port }) })
    if (r.reachable) ok.value = `${row.name} 可达 (${r.latency_ms} ms)`
    else err.value = `${row.name} 不可达：${r.error}`
  } catch (e: any) { err.value = e.message }
}
async function saveGroups() {
  try { await apiFetch('/api/v1/omnia/policy-groups', { method: 'POST', body: JSON.stringify({ policy_groups: groups.value }) }); ok.value = '策略组已保存' }
  catch (e: any) { err.value = e.message }
}
async function saveProfile() {
  try { await apiFetch('/api/v1/omnia/profiles', { method: 'POST', body: JSON.stringify(profForm) }); ok.value = 'Profile 已保存'; await load() }
  catch (e: any) { err.value = e.message }
}
async function activateProfile(id: string) {
  try { await apiFetch('/api/v1/omnia/profiles/activate', { method: 'POST', body: JSON.stringify({ id }) }); ok.value = `Profile ${id} 已激活` }
  catch (e: any) { err.value = e.message }
}
async function generateCandidate() {
  try {
    const r = await apiFetch<any>('/api/v1/omnia/config/generate', { method: 'POST', body: '{}' })
    profForm.raw = r.candidate || profForm.raw
    ok.value = `已生成候选配置（${r.node_count} 节点 / ${r.group_count} 策略组）`
    await load()
  } catch (e: any) { err.value = e.message }
}
async function rollbackActiveConfig() {
  try { await apiFetch('/api/v1/omnia/config/rollback', { method: 'POST', body: '{}' }); ok.value = '已回退至上一激活配置快照' }
  catch (e: any) { err.value = e.message }
}
async function saveRuleSetPolicy() {
  try { await apiFetch('/api/v1/omnia/rulesets/policy', { method: 'POST', body: JSON.stringify(rsPolicy.value) }); ok.value = '规则集同步策略已保存' }
  catch (e: any) { err.value = e.message }
}
async function syncRuleSet() {
  try { await apiFetch('/api/v1/omnia/rulesets/sync', { method: 'POST', body: JSON.stringify(rsForm) }); ok.value = `规则集 ${rsForm.tag} 已校验并原子同步`; await load() }
  catch (e: any) { err.value = e.message }
}
async function saveProxyDNS() {
  try { await apiFetch('/api/v1/omnia/dns', { method: 'POST', body: JSON.stringify(proxyDNS.value) }); ok.value = '代理内部 DNS 已保存' }
  catch (e: any) { err.value = e.message }
}
async function saveNotify() {
  try { await apiFetch('/api/v1/omnia/notify', { method: 'POST', body: JSON.stringify(notifyCfg.value) }); ok.value = '通知与调度已保存' }
  catch (e: any) { err.value = e.message }
}
async function testNotify() {
  try { await apiFetch('/api/v1/omnia/notify/test', { method: 'POST', body: JSON.stringify({ key: 'manual_test', severity: 'info', message: 'NexProxy 测试通知' }) }); ok.value = '测试通知已触发' }
  catch (e: any) { err.value = e.message }
}
async function runConnectivityProbe() {
  try { const r = await apiFetch<any>('/api/v1/omnia/connectivity/probe', { method: 'POST', body: '{}' }); probeResults.value = r.results || []; ok.value = '多目标连通性探针已完成' }
  catch (e: any) { err.value = e.message }
}
async function exportOmniaBackup() {
  try { const r = await apiFetch<any>('/api/v1/omnia/backup', { method: 'POST', body: '{}' }); ok.value = `独立备份已导出：${r.sha256}` }
  catch (e: any) { err.value = e.message }
}

watch(() => props.activeId, load)
onMounted(load)
</script>
