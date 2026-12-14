<template>
  <div class="r1b-panel">
    <el-alert v-if="loadErr" :title="loadErr" type="error" :closable="false" style="margin-bottom: 12px" />
    <el-alert v-if="statusMsg" :title="statusMsg" :type="statusType" :closable="true" @close="statusMsg = ''" style="margin-bottom: 12px" />

    <!-- NET-01 接口管理 -->
    <el-card v-if="activeId === 'NET-01'" shadow="never">
      <template #header>
        <div class="card-head">
          <span>NET-01 · 接口管理（物理口识别与角色绑定）</span>
          <el-button size="small" @click="reloadAll" :loading="loading">刷新真实接口</el-button>
        </div>
      </template>
      <el-table :data="interfaces" size="small" border>
        <el-table-column prop="name" label="接口名" width="130" />
        <el-table-column prop="mac" label="MAC 地址" width="170" />
        <el-table-column label="链路状态" width="90">
          <template #default="{ row }">
            <el-tag size="small" :type="row.up ? 'success' : 'info'">{{ row.up ? 'UP' : 'DOWN' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="逻辑角色" width="150">
          <template #default="{ row }">
            <el-tag size="small" type="warning" v-if="ifaceRole(row.name).startsWith('WAN')">{{ ifaceRole(row.name) }}</el-tag>
            <el-tag size="small" type="primary" v-else-if="ifaceRole(row.name).startsWith('LAN')">{{ ifaceRole(row.name) }}</el-tag>
            <el-tag size="small" type="info" v-else>未绑定（静默）</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="当前 IP">
          <template #default="{ row }">{{ (row.addrs || []).join(', ') || '-' }}</template>
        </el-table-column>
        <el-table-column label="操作" width="130">
          <template #default="{ row }">
            <el-button
              size="small"
              :disabled="readonly || row.name === 'lo'"
              @click="locateIface(row.name)"
            >闪灯定位</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- NET-02 外网配置 -->
    <el-card v-else-if="activeId === 'NET-02' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>NET-02 · 外网配置（DHCP / PPPoE / 静态 IP 与光猫受控访问）</span>
          <div class="actions">
            <el-button size="small" :disabled="readonly" @click="addWAN">新增 WAN</el-button>
            <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用到 Linux</el-button>
          </div>
        </div>
      </template>
      <div v-if="cfg.wans.length === 0" class="empty-tip">当前未配置 WAN（可点击“新增 WAN”添加 DHCP / PPPoE / 静态外网）</div>
      <el-card v-for="(w, idx) in cfg.wans" :key="idx" shadow="never" style="margin-bottom: 12px">
        <template #header>
          <div class="card-head">
            <span>WAN #{{ idx + 1 }}：{{ w.name }}</span>
            <el-button size="small" type="danger" plain :disabled="readonly" @click="cfg.wans.splice(idx, 1)">删除</el-button>
          </div>
        </template>
        <el-form label-width="130px" size="small" :disabled="readonly">
          <el-row :gutter="16">
            <el-col :span="8">
              <el-form-item label="名称"><el-input v-model="w.name" /></el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="物理网口">
                <el-select v-model="w.interface" filterable allow-create style="width: 100%">
                  <el-option v-for="i in physicalNames" :key="i" :label="i" :value="i" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="接入模式">
                <el-select v-model="w.mode" style="width: 100%">
                  <el-option label="DHCP（自动获取）" value="dhcp" />
                  <el-option label="PPPoE 拨号" value="pppoe" />
                  <el-option label="静态 IP" value="static" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="16" v-if="w.mode === 'pppoe'">
            <el-col :span="8"><el-form-item label="PPPoE 账号"><el-input v-model="w.pppoe_user" /></el-form-item></el-col>
            <el-col :span="8"><el-form-item label="PPPoE 密码"><el-input v-model="w.pppoe_pass" type="password" show-password /></el-form-item></el-col>
            <el-col :span="8"><el-form-item label="服务名（可选）"><el-input v-model="w.pppoe_service" /></el-form-item></el-col>
          </el-row>
          <el-row :gutter="16" v-if="w.mode === 'static'">
            <el-col :span="12"><el-form-item label="静态 IP/CIDR"><el-input v-model="w.static_cidr" placeholder="203.0.113.2/24" /></el-form-item></el-col>
            <el-col :span="12"><el-form-item label="默认网关"><el-input v-model="w.gateway" placeholder="203.0.113.1" /></el-form-item></el-col>
          </el-row>
          <el-row :gutter="16">
            <el-col :span="6"><el-form-item label="MTU"><el-input-number v-model="w.mtu" :min="576" :max="1500" style="width: 100%" /></el-form-item></el-col>
            <el-col :span="6"><el-form-item label="MSS Clamp"><el-input-number v-model="w.mss_clamp" :min="0" :max="1460" style="width: 100%" /></el-form-item></el-col>
            <el-col :span="6"><el-form-item label="路由表 ID"><el-input-number v-model="w.route_table" :min="101" :max="250" style="width: 100%" /></el-form-item></el-col>
            <el-col :span="6"><el-form-item label="光猫管理 CIDR"><el-input v-model="w.modem_mgmt_cidr" placeholder="192.168.1.2/24" /></el-form-item></el-col>
          </el-row>
        </el-form>
      </el-card>
    </el-card>

    <!-- NET-03 内网配置 -->
    <el-card v-else-if="activeId === 'NET-03' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>NET-03 · 内网配置（网桥 / 成员口绑定 / 120 秒防失联保护）</span>
          <div class="actions">
            <el-button size="small" :disabled="readonly" @click="addLAN">新增 LAN</el-button>
            <el-button size="small" type="warning" :disabled="readonly" :loading="saving" @click="startTrialApply">120s 试生效应用</el-button>
            <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">直接提交应用</el-button>
          </div>
        </div>
      </template>
      <el-card v-for="(l, idx) in cfg.lans" :key="idx" shadow="never" style="margin-bottom: 12px">
        <template #header>
          <div class="card-head">
            <span>{{ l.name }} ({{ l.bridge_name }}) <el-tag size="small" type="success" v-if="l.is_management">管理网口（防锁死）</el-tag></span>
            <el-button size="small" type="danger" plain :disabled="readonly || l.is_management" @click="cfg.lans.splice(idx, 1)">删除</el-button>
          </div>
        </template>
        <el-form label-width="120px" size="small" :disabled="readonly">
          <el-row :gutter="16">
            <el-col :span="6"><el-form-item label="LAN 名称"><el-input v-model="l.name" /></el-form-item></el-col>
            <el-col :span="6"><el-form-item label="网桥名"><el-input v-model="l.bridge_name" /></el-form-item></el-col>
            <el-col :span="6"><el-form-item label="网段 CIDR"><el-input v-model="l.cidr" placeholder="10.10.10.1/24" /></el-form-item></el-col>
            <el-col :span="6">
              <el-form-item label="管理口标记"><el-switch v-model="l.is_management" /></el-form-item>
            </el-col>
          </el-row>
          <el-form-item label="桥接物理成员口">
            <el-select v-model="l.members" multiple filterable allow-create style="width: 100%" placeholder="选择物理接口绑定到网桥">
              <el-option v-for="i in physicalNames" :key="i" :label="i" :value="i" />
            </el-select>
          </el-form-item>
        </el-form>
      </el-card>
    </el-card>

    <!-- NET-05 DHCP 服务 -->
    <el-card v-else-if="activeId === 'NET-05' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>NET-05 · DHCP 服务（按 LAN 地址池、静态保留与实时租约）</span>
          <div class="actions">
            <el-button size="small" @click="loadLeases">刷新实时租约</el-button>
            <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
          </div>
        </div>
      </template>
      <el-card v-for="(l, idx) in cfg.lans" :key="idx" shadow="never" style="margin-bottom: 12px">
        <template #header>
          <div class="card-head">
            <span>{{ l.name }} ({{ l.cidr }})</span>
            <el-switch v-model="l.dhcp_enabled" :disabled="readonly" active-text="已启用 DHCP" inactive-text="已停用（保留池配置）" />
          </div>
        </template>
        <el-form label-width="110px" size="small" :disabled="readonly">
          <el-row :gutter="16">
            <el-col :span="8"><el-form-item label="起始地址"><el-input v-model="l.dhcp_start" placeholder="10.10.10.100" /></el-form-item></el-col>
            <el-col :span="8"><el-form-item label="结束地址"><el-input v-model="l.dhcp_end" placeholder="10.10.10.199" /></el-form-item></el-col>
            <el-col :span="8"><el-form-item label="租期"><el-input v-model="l.dhcp_lease_time" placeholder="12h" /></el-form-item></el-col>
          </el-row>
        </el-form>
        <div style="margin-top: 8px">
          <div class="card-head" style="margin-bottom: 6px">
            <strong>静态 IP 保留</strong>
            <el-button size="small" :disabled="readonly" @click="addStaticLease(l)">添加静态保留</el-button>
          </div>
          <el-table :data="l.static_leases || []" size="small" border>
            <el-table-column label="MAC 地址">
              <template #default="{ row }"><el-input size="small" v-model="row.mac" :disabled="readonly" placeholder="aa:bb:cc:dd:ee:ff" /></template>
            </el-table-column>
            <el-table-column label="固定 IP">
              <template #default="{ row }"><el-input size="small" v-model="row.ip" :disabled="readonly" placeholder="10.10.10.50" /></template>
            </el-table-column>
            <el-table-column label="主机名">
              <template #default="{ row }"><el-input size="small" v-model="row.hostname" :disabled="readonly" placeholder="nas" /></template>
            </el-table-column>
            <el-table-column width="80" label="操作">
              <template #default="{ $index }">
                <el-button size="small" type="danger" plain :disabled="readonly" @click="l.static_leases?.splice($index, 1)">删</el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-card>
      <el-card shadow="never">
        <template #header>当前活跃 DHCP 租约（来自 `/var/lib/misc/dnsmasq.leases`）</template>
        <el-alert v-if="leaseErr" :title="leaseErr" type="error" :closable="false" style="margin-bottom: 10px" />
        <el-table :data="leases" size="small" border empty-text="当前无活跃租约">
          <el-table-column prop="ip" label="IP" width="150" />
          <el-table-column prop="mac" label="MAC" width="170" />
          <el-table-column prop="hostname" label="主机名" />
          <el-table-column prop="expires_at" label="到期时间戳" width="140" />
        </el-table>
      </el-card>
    </el-card>

    <!-- SEC-01 基础防火墙 -->
    <el-card v-else-if="activeId === 'SEC-01' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>SEC-01 · 基础防火墙（WAN 默认拒绝 / 跨 LAN 隔离）</span>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </template>
      <el-form label-width="180px" size="small" :disabled="readonly">
        <el-form-item label="WAN 入站默认拒绝">
          <el-switch v-model="cfg.security.wan_default_drop" disabled />
          <span class="hint">安全基线强制开启，仅放行必要 ICMPv6 与已建立回程</span>
        </el-form-item>
        <el-form-item label="跨 LAN 默认隔离">
          <el-switch v-model="cfg.security.cross_lan_isolated" />
        </el-form-item>
        <el-form-item label="桥接 Hairpin 安全 (bridge-nf=0)">
          <el-switch v-model="cfg.policy.disable_bridge_nf" />
        </el-form-item>
      </el-form>
    </el-card>

    <!-- SEC-03 NAT 规则 -->
    <el-card v-else-if="activeId === 'SEC-03' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>SEC-03 · NAT 规则（自动 IPv4 NAT / 自定义 SNAT 与豁免 / 零 NAT66）</span>
          <div class="actions">
            <el-button size="small" :disabled="readonly" @click="addNATRule">新增自定义 NAT 规则</el-button>
            <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
          </div>
        </div>
      </template>
      <el-form label-width="180px" size="small" :disabled="readonly" style="margin-bottom: 12px">
        <el-form-item label="自动 IPv4 Masquerade">
          <el-switch v-model="autoNAT" />
        </el-form-item>
        <el-form-item label="IPv6 零 NAT66 约束">
          <el-switch v-model="cfg.policy.preserve_nat66_zero" disabled />
        </el-form-item>
      </el-form>
      <el-table :data="cfg.security.nat_rules || []" size="small" border empty-text="暂无自定义 SNAT/豁免规则">
        <el-table-column label="规则名"><template #default="{ row }"><el-input size="small" v-model="row.name" :disabled="readonly" /></template></el-table-column>
        <el-table-column label="源 CIDR"><template #default="{ row }"><el-input size="small" v-model="row.src_cidr" :disabled="readonly" placeholder="10.10.10.0/24" /></template></el-table-column>
        <el-table-column label="出站 WAN"><template #default="{ row }"><el-input size="small" v-model="row.out_wan" :disabled="readonly" placeholder="wan1" /></template></el-table-column>
        <el-table-column label="动作" width="130">
          <template #default="{ row }">
            <el-select size="small" v-model="row.action" :disabled="readonly">
              <el-option label="exempt (豁免)" value="exempt" />
              <el-option label="snat" value="snat" />
              <el-option label="masquerade" value="masquerade" />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column label="SNAT 目标 IP"><template #default="{ row }"><el-input size="small" v-model="row.snat_ip" :disabled="readonly || row.action !== 'snat'" /></template></el-table-column>
        <el-table-column width="70" label="操作">
          <template #default="{ $index }"><el-button size="small" type="danger" plain :disabled="readonly" @click="cfg.security.nat_rules?.splice($index, 1)">删</el-button></template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- DNS-01 / DNS-03 / DNS-05 -->
    <el-card v-else-if="(activeId === 'DNS-01' || activeId === 'DNS-03' || activeId === 'DNS-05') && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>{{ activeId }} · 基础 DNS 服务（dnsmasq + dnsdist + unbound 独立解析）</span>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </template>

      <el-form v-if="activeId === 'DNS-01'" label-width="180px" size="small" :disabled="readonly">
        <el-form-item label="本地域名后缀"><el-input v-model="cfg.dns.local_domain" placeholder="lan" /></el-form-item>
        <el-form-item label="LAN 监听地址（逗号分隔）">
          <el-input v-model="listenAddrsText" placeholder="10.10.10.1" />
          <span class="hint">严禁填写 0.0.0.0 或 ::（防公网开放递归）</span>
        </el-form-item>
        <el-form-item label="Unbound AppArmor 目录"><el-input v-model="cfg.dns.unbound_config_dir" /></el-form-item>
        <el-form-item label="严格禁止明文降级"><el-switch v-model="cfg.dns.no_plaintext_fallback" /></el-form-item>
      </el-form>

      <div v-else-if="activeId === 'DNS-03'">
        <div class="card-head" style="margin-bottom: 8px">
          <strong>系统上游 DNS（DoT / 加密上游）</strong>
          <el-button size="small" :disabled="readonly" @click="addUpstream">新增上游</el-button>
        </div>
        <el-table :data="cfg.dns.upstreams" size="small" border>
          <el-table-column label="名称"><template #default="{ row }"><el-input size="small" v-model="row.name" :disabled="readonly" /></template></el-table-column>
          <el-table-column label="服务器 IP"><template #default="{ row }"><el-input size="small" v-model="row.address" :disabled="readonly" /></template></el-table-column>
          <el-table-column label="端口" width="100"><template #default="{ row }"><el-input-number size="small" v-model="row.port" :min="1" :max="65535" :disabled="readonly" style="width: 100%" /></template></el-table-column>
          <el-table-column label="DoT" width="70"><template #default="{ row }"><el-switch v-model="row.dot" :disabled="readonly" /></template></el-table-column>
          <el-table-column label="TLS SNI"><template #default="{ row }"><el-input size="small" v-model="row.tls_name" :disabled="readonly || !row.dot" /></template></el-table-column>
          <el-table-column width="70" label="操作"><template #default="{ $index }"><el-button size="small" type="danger" plain :disabled="readonly || cfg.dns.upstreams.length <= 1" @click="cfg.dns.upstreams.splice($index, 1)">删</el-button></template></el-table-column>
        </el-table>
      </div>

      <div v-else-if="activeId === 'DNS-05'">
        <div class="card-head" style="margin-bottom: 8px">
          <strong>本地 DNS 记录（A / AAAA / CNAME，零向上游泄漏）</strong>
          <el-button size="small" :disabled="readonly" @click="addLocalRecord">新增本地记录</el-button>
        </div>
        <el-table :data="cfg.dns.local_records || []" size="small" border empty-text="暂无本地记录">
          <el-table-column label="域名"><template #default="{ row }"><el-input size="small" v-model="row.name" :disabled="readonly" placeholder="router.lan" /></template></el-table-column>
          <el-table-column label="类型" width="110">
            <template #default="{ row }">
              <el-select size="small" v-model="row.type" :disabled="readonly">
                <el-option label="A" value="A" />
                <el-option label="AAAA" value="AAAA" />
                <el-option label="CNAME" value="CNAME" />
              </el-select>
            </template>
          </el-table-column>
          <el-table-column label="目标值"><template #default="{ row }"><el-input size="small" v-model="row.value" :disabled="readonly" placeholder="10.10.10.1" /></template></el-table-column>
          <el-table-column width="70" label="操作"><template #default="{ $index }"><el-button size="small" type="danger" plain :disabled="readonly" @click="cfg.dns.local_records?.splice($index, 1)">删</el-button></template></el-table-column>
        </el-table>
      </div>
    </el-card>

    <!-- 120s 试生效倒计时确认弹窗 -->
    <el-dialog v-model="trialDialog" title="120 秒高风险配置试生效保护" width="480px" :close-on-click-modal="false">
      <p>新配置已应用到 Linux 内核与配置文件（<code>last_good</code> 尚未覆盖）。</p>
      <p><strong>剩余确认时间：{{ trialCountdown }} 秒</strong>（超时未确认将由独立 <code>nexvia-rescue</code> 自动回滚至最近有效配置）。</p>
      <el-alert type="warning" :closable="false" :title="`Trial ID: ${trialID} · 确认入口: ${trialEntry}`" style="margin: 12px 0" />
      <el-form label-width="110px" size="small" style="margin-top: 12px" @submit.prevent="confirmTrial">
        <el-form-item label="当前密码复核">
          <el-input v-model="trialReauthPassword" type="password" show-password placeholder="请输入当前登录密码以完成二次认证" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="trialDialog = false">暂不确认（等待自动回滚）</el-button>
        <el-button type="primary" :loading="saving" :disabled="!trialReauthPassword" @click="confirmTrial">验证密码并写入 last_good</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { apiRequest } from './api'
import type { BaseConfig, DHCPLease, InterfaceSnapshot, LANConfig } from './types'

const props = defineProps<{
  activeId: string
  readonly: boolean
}>()

const loading = ref(false)
const saving = ref(false)
const loadErr = ref('')
const statusMsg = ref('')
const statusType = ref<'success' | 'warning' | 'error' | 'info'>('info')

const cfg = ref<BaseConfig | null>(null)
const interfaces = ref<InterfaceSnapshot[]>([])
const leases = ref<DHCPLease[]>([])
const leaseErr = ref('')

const trialDialog = ref(false)
const trialID = ref('')
const trialEntry = ref('')
const trialCandidateSHA = ref('')
const trialReauthPassword = ref('')
const trialCountdown = ref(120)
let timer: ReturnType<typeof setInterval> | null = null

const physicalNames = computed(() =>
  interfaces.value.map((i) => i.name).filter((n) => n !== 'lo'),
)

const autoNAT = computed({
  get: () => cfg.value?.security.auto_ipv4_nat !== false,
  set: (v: boolean) => {
    if (cfg.value) cfg.value.security.auto_ipv4_nat = v
  },
})

const listenAddrsText = computed({
  get: () => (cfg.value?.dns.listen_addrs || []).join(', '),
  set: (val: string) => {
    if (cfg.value) {
      cfg.value.dns.listen_addrs = val.split(',').map((s) => s.trim()).filter(Boolean)
    }
  },
})

function ifaceRole(name: string): string {
  if (!cfg.value) return ''
  for (const w of cfg.value.wans || []) {
    if (w.interface === name) return `WAN (${w.name})`
  }
  for (const l of cfg.value.lans || []) {
    if (l.bridge_name === name || (l.members || []).includes(name)) return `LAN (${l.name})`
  }
  return ''
}

async function reloadAll() {
  loading.value = true
  loadErr.value = ''
  try {
    const [cfgResp, rtResp] = await Promise.all([
      apiRequest<{ configured: boolean; config?: BaseConfig }>('/api/v1/config/base'),
      apiRequest<{ runtime?: { interfaces?: InterfaceSnapshot[] } }>('/api/v1/runtime/status'),
    ])
    interfaces.value = rtResp.runtime?.interfaces || []
    if (cfgResp.configured && cfgResp.config) {
      const c = cfgResp.config
      c.wans = c.wans || []
      c.lans = (c.lans || []).map((l) => ({ ...l, members: l.members || [], static_leases: l.static_leases || [] }))
      c.security.nat_rules = c.security.nat_rules || []
      c.dns.local_records = c.dns.local_records || []
      cfg.value = c
    }
    if (props.activeId === 'NET-05') {
      await loadLeases()
    }
  } catch (e: any) {
    loadErr.value = e?.message || '加载基础路由配置失败'
  } finally {
    loading.value = false
  }
}

async function loadLeases() {
  leaseErr.value = ''
  try {
    const res = await apiRequest<{ leases: DHCPLease[]; read_ok?: boolean; read_error?: string }>('/api/v1/network/dhcp/leases')
    if (res.read_ok === false) {
      leaseErr.value = `读取 DHCP 租约失败：${res.read_error || '未知错误'}`
      leases.value = []
      return
    }
    leases.value = res.leases || []
  } catch (e: any) {
    leaseErr.value = `查询 DHCP 租约接口失败：${e?.message || '未知错误'}`
    leases.value = []
  }
}

async function locateIface(iface: string) {
  try {
    const res = await apiRequest<{ supported: boolean; detail: string }>('/api/v1/network/interfaces/locate', {
      method: 'POST',
      body: JSON.stringify({ interface: iface, seconds: 3 }),
    })
    statusType.value = res.supported ? 'success' : 'warning'
    statusMsg.value = `${iface}: ${res.detail}`
  } catch (e: any) {
    statusType.value = 'error'
    statusMsg.value = e?.message || '定位失败'
  }
}

function addWAN() {
  if (!cfg.value) return
  const n = cfg.value.wans.length + 1
  cfg.value.wans.push({
    name: `wan${n}`,
    interface: physicalNames.value[0] || 'enp1s0',
    mode: 'dhcp',
    mtu: 1500,
    mss_clamp: 1452,
    route_table: 200 + n,
    enable_ipv6_pd: false,
  })
}

function addLAN() {
  if (!cfg.value) return
  const n = cfg.value.lans.length + 1
  cfg.value.lans.push({
    name: `lan${n}`,
    bridge_name: `br_lan${n}`,
    members: [],
    cidr: `10.10.${10 * n}.1/24`,
    dhcp_start: `10.10.${10 * n}.100`,
    dhcp_end: `10.10.${10 * n}.199`,
    dhcp_lease_time: '12h',
    static_leases: [],
    is_management: false,
  })
}

function addStaticLease(l: LANConfig) {
  l.static_leases = l.static_leases || []
  l.static_leases.push({ mac: '', ip: '', hostname: '' })
}

function addNATRule() {
  if (!cfg.value) return
  cfg.value.security.nat_rules = cfg.value.security.nat_rules || []
  cfg.value.security.nat_rules.push({ name: `nat-${cfg.value.security.nat_rules.length + 1}`, src_cidr: '10.10.10.0/24', out_wan: 'wan1', action: 'exempt' })
}

function addUpstream() {
  if (!cfg.value) return
  cfg.value.dns.upstreams.push({ name: 'dot-backup', address: '9.9.9.9', port: 853, dot: true, tls_name: 'dns.quad9.net', is_primary: false })
}

function addLocalRecord() {
  if (!cfg.value) return
  cfg.value.dns.local_records = cfg.value.dns.local_records || []
  cfg.value.dns.local_records.push({ name: 'host.lan', type: 'A', value: '10.10.10.1' })
}

async function commitConfig() {
  if (!cfg.value) return
  saving.value = true
  statusMsg.value = ''
  try {
    const res = await apiRequest<{ version: number }>('/api/v1/config/base', {
      method: 'POST',
      headers: { 'Idempotency-Key': `ui-commit-${Date.now()}` },
      body: JSON.stringify({
        expected_version: cfg.value.version,
        config: cfg.value,
      }),
    })
    cfg.value.version = res.version
    statusType.value = 'success'
    statusMsg.value = `配置已提交并真实应用到 Linux（当前版本 v${res.version}，last_good 已更新）`
  } catch (e: any) {
    statusType.value = 'error'
    statusMsg.value = `提交失败（last_good 保持不变）：${e?.message || '未知错误'}`
  } finally {
    saving.value = false
  }
}

async function startTrialApply() {
  if (!cfg.value) return
  saving.value = true
  statusMsg.value = ''
  const id = `ui-trial-${Date.now()}`
  const entry = window.location.host || '10.10.10.1:443'
  try {
    const res = await apiRequest<{ candidate_sha256?: string }>('/api/v1/config/trial-apply', {
      method: 'POST',
      body: JSON.stringify({
        trial_id: id,
        expected_entry: entry,
        expected_version: cfg.value.version,
        timeout_seconds: 120,
        config: cfg.value,
      }),
    })
    trialID.value = id
    trialEntry.value = entry
    trialCandidateSHA.value = res?.candidate_sha256 || ''
    trialReauthPassword.value = ''
    trialCountdown.value = 120
    trialDialog.value = true
    if (timer) clearInterval(timer)
    timer = setInterval(() => {
      if (trialCountdown.value > 0) {
        trialCountdown.value--
      } else if (timer) {
        clearInterval(timer)
        timer = null
      }
    }, 1000)
  } catch (e: any) {
    statusType.value = 'error'
    statusMsg.value = `试生效失败：${e?.message || '未知错误'}`
  } finally {
    saving.value = false
  }
}

async function confirmTrial() {
  if (!cfg.value) return
  saving.value = true
  try {
    await apiRequest('/api/v1/config/confirm', {
      method: 'POST',
      body: JSON.stringify({
        trial_id: trialID.value,
        auth_entry: trialEntry.value,
        expected_version: cfg.value.version,
        reauth_password: trialReauthPassword.value,
        candidate_sha256: trialCandidateSHA.value,
      }),
    })
    if (timer) clearInterval(timer)
    trialReauthPassword.value = ''
    trialDialog.value = false
    await reloadAll()
    statusType.value = 'success'
    statusMsg.value = '120s 试生效已通过密码复核并确认，新配置已固化为 last_good'
  } catch (e: any) {
    statusType.value = 'error'
    statusMsg.value = `确认失败：${e?.message || '未知错误'}`
  } finally {
    saving.value = false
  }
}

watch(() => props.activeId, () => {
  if (props.activeId === 'NET-05') loadLeases()
})

onMounted(reloadAll)
onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
})
</script>

<style scoped>
.card-head { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
.actions { display: flex; gap: 8px; }
.hint { margin-left: 10px; color: #64748b; font-size: 12px; }
.empty-tip { color: #64748b; padding: 12px 0; }
</style>
