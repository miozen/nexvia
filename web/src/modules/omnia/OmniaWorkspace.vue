<template>
  <div class="omnia-workspace">
    <el-tabs v-model="currentTab" type="border-card">
      <el-tab-pane label="总览与内核版本 (PRO-01)" name="overview">
        <el-descriptions :column="2" border size="small" style="margin-bottom: 16px;">
          <el-descriptions-item label="集成契约">{{ contractVersion }}</el-descriptions-item>
          <el-descriptions-item label="控制通道"><code>/run/nexvia/omnia.sock</code> (UDS 0660)</el-descriptions-item>
          <el-descriptions-item label="独立存储"><code>/var/lib/nexvia-omnia/</code> (D75 隔离)</el-descriptions-item>
          <el-descriptions-item label="数据面模式">Plan A 独立 netns · IPv4/IPv6 零 NAT66</el-descriptions-item>
        </el-descriptions>

        <el-form :inline="true" size="small">
          <el-form-item label="sing-box 渠道">
            <el-radio-group v-model="singboxChannel">
              <el-radio-button value="stable">稳定版（推荐）</el-radio-button>
              <el-radio-button value="beta">测试版</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="安装包来源">
            <el-radio-group v-model="singboxSource">
              <el-radio-button value="iso_snapshot">ISO 离线快照</el-radio-button>
              <el-radio-button value="online_official">官方在线源</el-radio-button>
            </el-radio-group>
          </el-form-item>
        </el-form>
      </el-tab-pane>

      <el-tab-pane label="订阅转换与节点 (PRO-02~04)" name="nodes">
        <el-alert
          type="info"
          :closable="false"
          title="纯 Go 原生转换引擎 (OM-2)：支持 ss/vless/trojan/vmess/hysteria2 URI、Clash YAML、sing-box JSON 与表单输入，零 OpenWrt 依赖"
          style="margin-bottom: 12px;"
        />
        <el-input
          v-model="subPayload"
          type="textarea"
          :rows="3"
          placeholder="粘贴 Base64 订阅、多行 URI 或 Clash YAML，预览转换结果（本地离线运行，无外部 CDN）"
          style="margin-bottom: 12px;"
        />
        <el-table :data="sampleNodes" size="small" border>
          <el-table-column prop="name" label="节点名称" />
          <el-table-column prop="type" label="协议" width="120" />
          <el-table-column prop="server" label="服务器" />
          <el-table-column prop="port" label="端口" width="90" />
          <el-table-column prop="source" label="来源" width="120" />
        </el-table>
      </el-tab-pane>

      <el-tab-pane label="Profile 与规则集 (PRO-05)" name="profiles">
        <el-alert
          type="success"
          :closable="false"
          title="x_rule 自定义规则保留 · 切换前强制 sing-box check 预检 · 坏规则集刷新自动保留 last-good"
          style="margin-bottom: 12px;"
        />
        <el-descriptions :column="1" border size="small">
          <el-descriptions-item label="当前活动 Profile">main (已注入 route.default_domain_resolver)</el-descriptions-item>
          <el-descriptions-item label="规则集缓存">/var/lib/nexvia-omnia/rulesets/ (SHA256 验签 + 16 MiB 上限)</el-descriptions-item>
        </el-descriptions>
      </el-tab-pane>

      <el-tab-pane label="内部 DNS 隔离 (PRO-06)" name="dns">
        <el-descriptions :column="1" border size="small">
          <el-descriptions-item label="基础 DNS 边界">Nexvia 基础 DNS 与 Omnia 内部 DNS 严格分层，关闭 Omnia 不影响局域网基础解析</el-descriptions-item>
          <el-descriptions-item label="sing-box 1.15 合规">自动补齐 route.default_domain_resolver = base_dns，避免启动期解析错误</el-descriptions-item>
        </el-descriptions>
      </el-tab-pane>

      <el-tab-pane label="故障诊断 D56/D79 (PRO-07~08)" name="diagnostics">
        <el-alert
          :type="diag.fault_state === 'HEALTHY' ? 'success' : 'warning'"
          :closable="false"
          :title="`当前诊断状态：${diag.fault_state}`"
          :description="diag.summary"
          style="margin-bottom: 12px;"
        />
        <el-tag type="info">原则：节点故障 (TUN_HEALTHY_NODES_DEAD) 严禁自动降级直连；真实 WAN 故障与节点故障清晰区分。</el-tag>
      </el-tab-pane>

      <el-tab-pane label="通知与 D75 独立备份 (PRO-09)" name="backup">
        <el-descriptions :column="1" border size="small">
          <el-descriptions-item label="告警脱敏与去重">自动对 password/token/secret/uuid 执行 [REDACTED] 脱敏，并按时间窗去重</el-descriptions-item>
          <el-descriptions-item label="D75 独立备份归属">Omnia 备份完全独立于 Nexvia 基础系统 SQLite 与基础 age 备份包</el-descriptions-item>
        </el-descriptions>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import type { ArtifactSource, OmniaDiagnostics, OmniaNode, SingBoxChannel } from './types'

const props = defineProps<{
  activeId: string
  contractVersion: string
}>()

function tabForFeature(id: string): string {
  if (id === 'PRO-02' || id === 'PRO-03' || id === 'PRO-04') return 'nodes'
  if (id === 'PRO-05') return 'profiles'
  if (id === 'PRO-06') return 'dns'
  if (id === 'PRO-07' || id === 'PRO-08') return 'diagnostics'
  if (id === 'PRO-09') return 'backup'
  return 'overview'
}

const currentTab = ref(tabForFeature(props.activeId))
watch(
  () => props.activeId,
  (id) => {
    currentTab.value = tabForFeature(id)
  },
)

const singboxChannel = ref<SingBoxChannel>('stable')
const singboxSource = ref<ArtifactSource>('iso_snapshot')
const subPayload = ref('')

const sampleNodes = ref<OmniaNode[]>([
  { id: 'demo-hk', name: 'HK-SS-A', type: 'shadowsocks', server: 'hk1.example.test', port: 8388, source: 'subscription' },
  { id: 'demo-jp', name: 'JP-VLESS-A', type: 'vless', server: 'jp1.example.test', port: 443, source: 'subscription' },
])

const diag = ref<OmniaDiagnostics>({
  base_wan_reachable: true,
  omnia_process_up: true,
  proxy_node_reachable: true,
  fault_state: 'HEALTHY',
  summary: 'base WAN, Omnia process, and proxy node healthy',
})
</script>

<style scoped>
.omnia-workspace {
  margin-top: 4px;
}
</style>
