<template>
  <div class="r1c-panel">
    <el-alert v-if="loadErr" :title="loadErr" type="error" :closable="false" style="margin-bottom: 12px" />
    <el-alert v-if="statusMsg" :title="statusMsg" :type="statusType" :closable="true" @close="statusMsg = ''" style="margin-bottom: 12px" />

    <!-- NET-04 IPv6 配置 -->
    <el-card v-if="activeId === 'NET-04' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>NET-04 · IPv6 配置（DHCPv6-PD / RA / SLAAC · 零 NAT66）</span>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </template>
      <el-alert type="info" :closable="false" title="架构基线强制保持零 NAT66，外网按 WAN 申请 DHCPv6-PD，内网按 LAN 委派子前缀并发送 RA/SLAAC。" style="margin-bottom: 12px" />
      <h4>外网 WAN DHCPv6-PD</h4>
      <el-table :data="cfg.wans" size="small" border style="margin-bottom: 16px" empty-text="尚未配置 WAN">
        <el-table-column prop="name" label="WAN" width="120" />
        <el-table-column prop="interface" label="接口" width="120" />
        <el-table-column label="启用 DHCPv6-PD" width="140">
          <template #default="{ row }"><el-switch v-model="row.enable_ipv6_pd" :disabled="readonly" /></template>
        </el-table-column>
        <el-table-column label="前缀提示（如 ::/56 或 ::/64）">
          <template #default="{ row }"><el-input size="small" v-model="row.ipv6_pd_hint" :disabled="readonly || !row.enable_ipv6_pd" placeholder="::/56" /></template>
        </el-table-column>
      </el-table>
      <h4>内网 LAN RA / SLAAC 与子前缀</h4>
      <el-table :data="cfg.lans" size="small" border>
        <el-table-column prop="name" label="LAN" width="120" />
        <el-table-column prop="bridge_name" label="网桥" width="120" />
        <el-table-column label="发送 RA/PD" width="130">
          <template #default="{ row }"><el-switch v-model="row.enable_ipv6_ra" :disabled="readonly" /></template>
        </el-table-column>
        <el-table-column label="Subnet ID（如 0x1 / auto）">
          <template #default="{ row }"><el-input size="small" v-model="row.ipv6_subnet_id" :disabled="readonly || !row.enable_ipv6_ra" placeholder="auto" /></template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- NET-06 VLAN 配置 -->
    <el-card v-else-if="activeId === 'NET-06' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>NET-06 · 802.1Q VLAN 配置（Access / Trunk / 桥接归属）</span>
          <div class="actions">
            <el-button size="small" :disabled="readonly" @click="addVLAN">新增 VLAN</el-button>
            <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
          </div>
        </div>
      </template>
      <el-table :data="cfg.vlans || []" size="small" border empty-text="当前未创建额外 VLAN">
        <el-table-column label="父物理接口"><template #default="{ row }"><el-input size="small" v-model="row.parent_iface" :disabled="readonly" placeholder="enp2s0" /></template></el-table-column>
        <el-table-column label="VID (1-4094)" width="130"><template #default="{ row }"><el-input-number size="small" v-model="row.vid" :min="1" :max="4094" :disabled="readonly" style="width: 100%" /></template></el-table-column>
        <el-table-column label="模式" width="120">
          <template #default="{ row }">
            <el-select size="small" v-model="row.mode" :disabled="readonly">
              <el-option label="trunk" value="trunk" />
              <el-option label="access" value="access" />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column label="归属 LAN" width="140">
          <template #default="{ row }">
            <el-select size="small" v-model="row.lan_name" :disabled="readonly">
              <el-option v-for="l in cfg.lans" :key="l.name" :label="l.name" :value="l.name" />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column width="70" label="操作"><template #default="{ $index }"><el-button size="small" type="danger" plain :disabled="readonly" @click="cfg.vlans?.splice($index, 1)">删</el-button></template></el-table-column>
      </el-table>
    </el-card>

    <!-- NET-07 静态路由 -->
    <el-card v-else-if="activeId === 'NET-07' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>NET-07 · 双栈静态路由（禁止与默认 WAN 冲突）</span>
          <div class="actions">
            <el-button size="small" :disabled="readonly" @click="addStaticRoute">新增静态路由</el-button>
            <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
          </div>
        </div>
      </template>
      <el-table :data="cfg.static_routes || []" size="small" border empty-text="暂无自定义静态路由">
        <el-table-column label="目的网段 CIDR"><template #default="{ row }"><el-input size="small" v-model="row.destination" :disabled="readonly" placeholder="192.168.50.0/24" /></template></el-table-column>
        <el-table-column label="下一跳网关"><template #default="{ row }"><el-input size="small" v-model="row.gateway" :disabled="readonly" placeholder="10.10.10.254" /></template></el-table-column>
        <el-table-column label="出接口"><template #default="{ row }"><el-input size="small" v-model="row.interface" :disabled="readonly" placeholder="br_lan1" /></template></el-table-column>
        <el-table-column label="Metric" width="110"><template #default="{ row }"><el-input-number size="small" v-model="row.metric" :min="0" :max="65535" :disabled="readonly" style="width: 100%" /></template></el-table-column>
        <el-table-column width="70" label="操作"><template #default="{ $index }"><el-button size="small" type="danger" plain :disabled="readonly" @click="cfg.static_routes?.splice($index, 1)">删</el-button></template></el-table-column>
      </el-table>
    </el-card>

    <!-- NET-08 路由表查看 -->
    <el-card v-else-if="activeId === 'NET-08'" shadow="never">
      <template #header>
        <div class="card-head">
          <span>NET-08 · 实时双栈路由表与策略规则（只读，来自 Linux iproute2）</span>
          <el-button size="small" @click="loadRoutes" :loading="loading">刷新路由表</el-button>
        </div>
      </template>
      <el-tabs v-model="routeTab" type="border-card">
        <el-tab-pane label="IPv4 路由" name="v4">
          <el-table :data="routes.ipv4_routes" size="small" border max-height="360">
            <el-table-column prop="dst" label="目的" width="160" />
            <el-table-column prop="gateway" label="网关" width="150" />
            <el-table-column prop="dev" label="接口" width="120" />
            <el-table-column prop="table" label="路由表" width="100" />
            <el-table-column prop="protocol" label="来源" />
          </el-table>
        </el-tab-pane>
        <el-tab-pane label="IPv6 路由" name="v6">
          <el-table :data="routes.ipv6_routes" size="small" border max-height="360">
            <el-table-column prop="dst" label="目的" width="220" />
            <el-table-column prop="gateway" label="网关" width="180" />
            <el-table-column prop="dev" label="接口" width="120" />
            <el-table-column prop="table" label="路由表" width="100" />
          </el-table>
        </el-tab-pane>
        <el-tab-pane label="策略规则 (ip rule)" name="rules">
          <el-table :data="routes.ipv4_rules" size="small" border max-height="360">
            <el-table-column prop="priority" label="优先级" width="90" />
            <el-table-column prop="src" label="源" width="150" />
            <el-table-column prop="iif" label="入接口" width="120" />
            <el-table-column prop="fwmark" label="FWMark" width="100" />
            <el-table-column prop="table" label="目标表" />
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- POL-02 多 WAN 管理 -->
    <el-card v-else-if="activeId === 'POL-02' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>POL-02 · 多 WAN 主备管理与健康探测（不做负载均衡）</span>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </template>
      <el-form label-width="150px" size="small" :disabled="readonly" style="margin-bottom: 16px">
        <el-form-item label="主用默认 WAN">
          <el-select v-model="cfg.policy.default_wan" style="width: 240px">
            <el-option v-for="w in cfg.wans" :key="w.name" :label="`${w.name} (${w.interface})`" :value="w.name" />
          </el-select>
        </el-form-item>
        <el-form-item label="备用 WAN 切换顺序">
          <el-select v-model="cfg.policy.backup_wans" multiple style="width: 360px">
            <el-option v-for="w in cfg.wans" :key="w.name" :label="w.name" :value="w.name" />
          </el-select>
        </el-form-item>
      </el-form>
      <el-table :data="cfg.wans" size="small" border>
        <el-table-column prop="name" label="WAN" width="110" />
        <el-table-column prop="route_table" label="路由表 ID" width="100" />
        <el-table-column label="健康探测目标 IP">
          <template #default="{ row }"><el-input size="small" v-model="row.health_probe_target" :disabled="readonly" placeholder="223.5.5.5" /></template>
        </el-table-column>
        <el-table-column label="探测间隔（秒）" width="140">
          <template #default="{ row }"><el-input-number size="small" v-model="row.health_interval_sec" :min="3" :max="300" :disabled="readonly" style="width: 100%" /></template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- POL-03 线路分流 -->
    <el-card v-else-if="activeId === 'POL-03' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>POL-03 · 线路分流（首条匹配 · 严格指定断线不越权回退）</span>
          <div class="actions">
            <el-button size="small" :disabled="readonly" @click="addLineRule">新增线路规则</el-button>
            <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
          </div>
        </div>
      </template>
      <el-table :data="cfg.policy.line_rules || []" size="small" border empty-text="暂无线路分流规则">
        <el-table-column label="规则名"><template #default="{ row }"><el-input size="small" v-model="row.name" :disabled="readonly" /></template></el-table-column>
        <el-table-column label="源 CIDR"><template #default="{ row }"><el-input size="small" v-model="row.src_cidr" :disabled="readonly" placeholder="10.10.10.50/32" /></template></el-table-column>
        <el-table-column label="目的 CIDR"><template #default="{ row }"><el-input size="small" v-model="row.dst_cidr" :disabled="readonly" placeholder="可选" /></template></el-table-column>
        <el-table-column label="目标 WAN" width="130">
          <template #default="{ row }">
            <el-select size="small" v-model="row.target_wan" :disabled="readonly">
              <el-option v-for="w in cfg.wans" :key="w.name" :label="w.name" :value="w.name" />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column label="严格线路（黑洞保护）" width="150">
          <template #default="{ row }"><el-switch v-model="row.strict" :disabled="readonly" /></template>
        </el-table-column>
        <el-table-column width="70" label="操作"><template #default="{ $index }"><el-button size="small" type="danger" plain :disabled="readonly" @click="cfg.policy.line_rules?.splice($index, 1)">删</el-button></template></el-table-column>
      </el-table>
    </el-card>

    <!-- SEC-02 ACL 规则 -->
    <el-card v-else-if="activeId === 'SEC-02' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>SEC-02 · ACL 规则（首条匹配 · 拒绝规则立即作用于新旧连接）</span>
          <div class="actions">
            <el-button size="small" :disabled="readonly" @click="addACL">新增 ACL</el-button>
            <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
          </div>
        </div>
      </template>
      <el-table :data="cfg.security.acl_rules || []" size="small" border empty-text="暂无自定义 ACL 规则">
        <el-table-column label="名称"><template #default="{ row }"><el-input size="small" v-model="row.name" :disabled="readonly" /></template></el-table-column>
        <el-table-column label="源 CIDR"><template #default="{ row }"><el-input size="small" v-model="row.src_cidr" :disabled="readonly" placeholder="10.10.10.0/24" /></template></el-table-column>
        <el-table-column label="目的 CIDR"><template #default="{ row }"><el-input size="small" v-model="row.dst_cidr" :disabled="readonly" placeholder="可选" /></template></el-table-column>
        <el-table-column label="协议" width="100">
          <template #default="{ row }">
            <el-select size="small" v-model="row.proto" :disabled="readonly">
              <el-option label="any" value="any" />
              <el-option label="tcp" value="tcp" />
              <el-option label="udp" value="udp" />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column label="目的端口" width="100"><template #default="{ row }"><el-input-number size="small" v-model="row.dst_port" :min="0" :max="65535" :disabled="readonly" style="width: 100%" /></template></el-table-column>
        <el-table-column label="动作" width="110">
          <template #default="{ row }">
            <el-select size="small" v-model="row.action" :disabled="readonly">
              <el-option label="drop" value="drop" />
              <el-option label="reject" value="reject" />
              <el-option label="accept" value="accept" />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column width="70" label="操作"><template #default="{ $index }"><el-button size="small" type="danger" plain :disabled="readonly" @click="cfg.security.acl_rules?.splice($index, 1)">删</el-button></template></el-table-column>
      </el-table>
    </el-card>

    <!-- SEC-04 端口映射 -->
    <el-card v-else-if="activeId === 'SEC-04' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>SEC-04 · 端口映射（DNAT · 回流默认关闭 · ct mark 零入 TUN）</span>
          <div class="actions">
            <el-button size="small" :disabled="readonly" @click="addPortForward">新增映射</el-button>
            <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
          </div>
        </div>
      </template>
      <el-table :data="cfg.security.port_forwards || []" size="small" border empty-text="暂无端口映射规则">
        <el-table-column label="名称"><template #default="{ row }"><el-input size="small" v-model="row.name" :disabled="readonly" /></template></el-table-column>
        <el-table-column label="WAN" width="110"><template #default="{ row }"><el-input size="small" v-model="row.wan_name" :disabled="readonly" placeholder="wan1" /></template></el-table-column>
        <el-table-column label="协议" width="90">
          <template #default="{ row }">
            <el-select size="small" v-model="row.proto" :disabled="readonly">
              <el-option label="tcp" value="tcp" />
              <el-option label="udp" value="udp" />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column label="外网端口" width="100"><template #default="{ row }"><el-input-number size="small" v-model="row.ext_port" :min="1" :max="65535" :disabled="readonly" style="width: 100%" /></template></el-table-column>
        <el-table-column label="内网 IP"><template #default="{ row }"><el-input size="small" v-model="row.int_ip" :disabled="readonly" placeholder="10.10.10.50" /></template></el-table-column>
        <el-table-column label="内网端口" width="100"><template #default="{ row }"><el-input-number size="small" v-model="row.int_port" :min="1" :max="65535" :disabled="readonly" style="width: 100%" /></template></el-table-column>
        <el-table-column label="NAT 回流" width="90"><template #default="{ row }"><el-switch v-model="row.hairpin_nat" :disabled="readonly" /></template></el-table-column>
        <el-table-column width="70" label="操作"><template #default="{ $index }"><el-button size="small" type="danger" plain :disabled="readonly" @click="cfg.security.port_forwards?.splice($index, 1)">删</el-button></template></el-table-column>
      </el-table>
    </el-card>

    <!-- SEC-05 ARP/NDP 邻居管理 -->
    <el-card v-else-if="activeId === 'SEC-05' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>SEC-05 · ARP/NDP 邻居管理（实时邻居表与静态绑定）</span>
          <div class="actions">
            <el-button size="small" @click="loadNeighbors">刷新实时邻居</el-button>
            <el-button size="small" :disabled="readonly" @click="addNeighbor">新增静态绑定</el-button>
            <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存静态绑定</el-button>
          </div>
        </div>
      </template>
      <el-tabs v-model="neighTab" type="border-card" style="margin-bottom: 14px">
        <el-tab-pane label="IPv4 ARP 邻居" name="arp">
          <el-table :data="neighbors.arp" size="small" border max-height="240">
            <el-table-column prop="dst" label="IP" width="160" />
            <el-table-column prop="lladdr" label="MAC" width="170" />
            <el-table-column prop="dev" label="接口" width="120" />
            <el-table-column label="状态"><template #default="{ row }">{{ (row.state || []).join(',') }}</template></el-table-column>
          </el-table>
        </el-tab-pane>
        <el-tab-pane label="IPv6 NDP 邻居" name="ndp">
          <el-table :data="neighbors.ndp" size="small" border max-height="240">
            <el-table-column prop="dst" label="IPv6" width="240" />
            <el-table-column prop="lladdr" label="MAC" width="170" />
            <el-table-column prop="dev" label="接口" width="120" />
            <el-table-column label="状态"><template #default="{ row }">{{ (row.state || []).join(',') }}</template></el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
      <el-table :data="cfg.security.static_neighbors || []" size="small" border empty-text="暂无静态 ARP/NDP 绑定">
        <el-table-column label="接口" width="130"><template #default="{ row }"><el-input size="small" v-model="row.interface" :disabled="readonly" placeholder="br_lan1" /></template></el-table-column>
        <el-table-column label="IP"><template #default="{ row }"><el-input size="small" v-model="row.ip" :disabled="readonly" placeholder="10.10.10.50" /></template></el-table-column>
        <el-table-column label="MAC"><template #default="{ row }"><el-input size="small" v-model="row.mac" :disabled="readonly" placeholder="aa:bb:cc:dd:ee:01" /></template></el-table-column>
        <el-table-column label="备注"><template #default="{ row }"><el-input size="small" v-model="row.remark" :disabled="readonly" /></template></el-table-column>
        <el-table-column width="70" label="操作"><template #default="{ $index }"><el-button size="small" type="danger" plain :disabled="readonly" @click="cfg.security.static_neighbors?.splice($index, 1)">删</el-button></template></el-table-column>
      </el-table>
    </el-card>

    <!-- SEC-06 访问限制 -->
    <el-card v-else-if="activeId === 'SEC-06' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>SEC-06 · 访问限制（快捷禁网与域名限制）</span>
          <div class="actions">
            <el-button size="small" :disabled="readonly" @click="addRestriction">新增限制</el-button>
            <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
          </div>
        </div>
      </template>
      <el-table :data="cfg.security.access_restrictions || []" size="small" border empty-text="暂无快捷访问限制">
        <el-table-column label="名称"><template #default="{ row }"><el-input size="small" v-model="row.name" :disabled="readonly" /></template></el-table-column>
        <el-table-column label="终端 IP"><template #default="{ row }"><el-input size="small" v-model="row.client_ip" :disabled="readonly" placeholder="10.10.10.80" /></template></el-table-column>
        <el-table-column label="禁止公网" width="95"><template #default="{ row }"><el-switch v-model="row.block_wan" :disabled="readonly" /></template></el-table-column>
        <el-table-column label="拦截域名（逗号分隔）">
          <template #default="{ row }">
            <el-input
              size="small"
              :model-value="(row.block_domains || []).join(',')"
              @update:model-value="(v: string) => row.block_domains = v.split(',').map((s: string) => s.trim()).filter(Boolean)"
              :disabled="readonly"
              placeholder="ads.example.com"
            />
          </template>
        </el-table-column>
        <el-table-column label="启用" width="80"><template #default="{ row }"><el-switch v-model="row.enabled" :disabled="readonly" /></template></el-table-column>
        <el-table-column width="70" label="操作"><template #default="{ $index }"><el-button size="small" type="danger" plain :disabled="readonly" @click="cfg.security.access_restrictions?.splice($index, 1)">删</el-button></template></el-table-column>
      </el-table>
    </el-card>

    <!-- SEC-07 高级安全 -->
    <el-card v-else-if="activeId === 'SEC-07' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>SEC-07 · 高级安全（单 IP 连接数上限保护）</span>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </template>
      <el-form label-width="200px" size="small" :disabled="readonly">
        <el-form-item label="单 IP 最大新建并发连接数">
          <el-input-number v-model="cfg.security.conn_limit_per_ip" :min="0" :max="65535" />
          <span class="hint">设为 0 表示关闭限制（默认关闭，避免误伤正常设备）</span>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- DNS-04 系统解析策略 -->
    <el-card v-else-if="activeId === 'DNS-04' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>DNS-04 · 系统解析策略（首条匹配 · 真实双栈与 --nftset 协同）</span>
          <div class="actions">
            <el-button size="small" :disabled="readonly" @click="addResolvePolicy">新增解析策略</el-button>
            <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
          </div>
        </div>
      </template>
      <el-table :data="cfg.dns.resolve_policies || []" size="small" border empty-text="暂无自定义解析策略">
        <el-table-column label="策略名"><template #default="{ row }"><el-input size="small" v-model="row.name" :disabled="readonly" /></template></el-table-column>
        <el-table-column label="匹配域名"><template #default="{ row }"><el-input size="small" v-model="row.domain" :disabled="readonly" placeholder="corp.example.cn" /></template></el-table-column>
        <el-table-column label="指定上游（可选 IP#端口）"><template #default="{ row }"><el-input size="small" v-model="row.upstream" :disabled="readonly" placeholder="223.5.5.5" /></template></el-table-column>
        <el-table-column label="写入直连 nftset" width="140"><template #default="{ row }"><el-switch v-model="row.direct_nftset" :disabled="readonly" /></template></el-table-column>
        <el-table-column width="70" label="操作"><template #default="{ $index }"><el-button size="small" type="danger" plain :disabled="readonly" @click="cfg.dns.resolve_policies?.splice($index, 1)">删</el-button></template></el-table-column>
      </el-table>
    </el-card>

    <!-- DNS-06 DNS 安全 -->
    <el-card v-else-if="activeId === 'DNS-06' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>DNS-06 · DNS 安全（重绑定保护 / DNSSEC / 外部 53 防护）</span>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </template>
      <el-form label-width="210px" size="small" :disabled="readonly">
        <el-form-item label="DNS 重绑定保护 (stop-dns-rebind)"><el-switch v-model="rebindProt" /></el-form-item>
        <el-form-item label="启用 Unbound DNSSEC 校验"><el-switch v-model="cfg.dns.enable_dnssec" /></el-form-item>
        <el-form-item label="严格禁止上游明文降级"><el-switch v-model="cfg.dns.no_plaintext_fallback" /></el-form-item>
        <el-form-item label="阻断局域网直连外部 53 端口">
          <el-switch v-model="cfg.dns.block_external_dns53" />
          <span class="hint">默认关闭，开启后仅允许使用本机系统 DNS</span>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest } from './api'
import type { BaseConfig } from './types'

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
const routeTab = ref('v4')
const neighTab = ref('arp')
const routes = reactive<{ ipv4_routes: any[]; ipv6_routes: any[]; ipv4_rules: any[] }>({
  ipv4_routes: [],
  ipv6_routes: [],
  ipv4_rules: [],
})
const neighbors = reactive<{ arp: any[]; ndp: any[] }>({ arp: [], ndp: [] })

const rebindProt = computed({
  get: () => cfg.value?.dns.rebind_protection !== false,
  set: (v: boolean) => {
    if (cfg.value) cfg.value.dns.rebind_protection = v
  },
})

async function loadConfig() {
  loading.value = true
  loadErr.value = ''
  try {
    const resp = await apiRequest<{ configured: boolean; config?: BaseConfig }>('/api/v1/config/base')
    if (resp.configured && resp.config) {
      const c = resp.config
      c.wans = c.wans || []
      c.lans = c.lans || []
      c.vlans = c.vlans || []
      c.static_routes = c.static_routes || []
      c.policy.backup_wans = c.policy.backup_wans || []
      c.policy.line_rules = c.policy.line_rules || []
      c.security.acl_rules = c.security.acl_rules || []
      c.security.port_forwards = c.security.port_forwards || []
      c.security.static_neighbors = c.security.static_neighbors || []
      c.security.access_restrictions = c.security.access_restrictions || []
      c.security.conn_limit_per_ip = c.security.conn_limit_per_ip || 0
      c.dns.resolve_policies = c.dns.resolve_policies || []
      cfg.value = c
    }
  } catch (e: any) {
    loadErr.value = e?.message || '加载配置失败'
  } finally {
    loading.value = false
  }
}

async function loadRoutes() {
  try {
    const r = await apiRequest<any>('/api/v1/network/routes')
    routes.ipv4_routes = Array.isArray(r.ipv4_routes) ? r.ipv4_routes : []
    routes.ipv6_routes = Array.isArray(r.ipv6_routes) ? r.ipv6_routes : []
    routes.ipv4_rules = Array.isArray(r.ipv4_rules) ? r.ipv4_rules : []
  } catch (e: any) {
    loadErr.value = e?.message || '读取路由表失败'
  }
}

async function loadNeighbors() {
  try {
    const n = await apiRequest<any>('/api/v1/security/neighbors')
    neighbors.arp = Array.isArray(n.arp) ? n.arp : []
    neighbors.ndp = Array.isArray(n.ndp) ? n.ndp : []
  } catch (e: any) {
    loadErr.value = e?.message || '读取邻居表失败'
  }
}

function addVLAN() {
  cfg.value?.vlans?.push({ parent_iface: 'enp2s0', vid: 10, mode: 'trunk', lan_name: cfg.value.lans[0]?.name || 'lan1' })
}
function addStaticRoute() {
  cfg.value?.static_routes?.push({ destination: '192.168.50.0/24', gateway: '10.10.10.254', interface: 'br_lan1', metric: 100 })
}
function addLineRule() {
  cfg.value?.policy.line_rules?.push({ name: `line-${(cfg.value.policy.line_rules?.length || 0) + 1}`, src_cidr: '10.10.10.0/24', target_wan: cfg.value.wans[0]?.name || 'wan1', strict: true })
}
function addACL() {
  cfg.value?.security.acl_rules?.push({ name: `acl-${(cfg.value.security.acl_rules?.length || 0) + 1}`, src_cidr: '10.10.10.100/32', proto: 'tcp', dst_port: 0, action: 'drop' })
}
function addPortForward() {
  cfg.value?.security.port_forwards?.push({ name: `pf-${(cfg.value.security.port_forwards?.length || 0) + 1}`, wan_name: cfg.value.wans[0]?.name || 'wan1', proto: 'tcp', ext_port: 8443, int_ip: '10.10.10.50', int_port: 443, hairpin_nat: false })
}
function addNeighbor() {
  cfg.value?.security.static_neighbors?.push({ interface: 'br_lan1', ip: '10.10.10.50', mac: 'aa:bb:cc:dd:ee:01', remark: '' })
}
function addRestriction() {
  cfg.value?.security.access_restrictions?.push({ name: `limit-${(cfg.value.security.access_restrictions?.length || 0) + 1}`, client_ip: '', block_wan: false, block_domains: [], enabled: true })
}
function addResolvePolicy() {
  cfg.value?.dns.resolve_policies?.push({ name: `dns-pol-${(cfg.value.dns.resolve_policies?.length || 0) + 1}`, domain: 'example.cn', upstream: '', direct_nftset: true })
}

async function commitConfig() {
  if (!cfg.value) return
  saving.value = true
  statusMsg.value = ''
  try {
    const res = await apiRequest<{ version: number }>('/api/v1/config/base', {
      method: 'POST',
      headers: { 'Idempotency-Key': `ui-r1c-${Date.now()}` },
      body: JSON.stringify({ expected_version: cfg.value.version, config: cfg.value }),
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

watch(() => props.activeId, () => {
  if (props.activeId === 'NET-08') loadRoutes()
  if (props.activeId === 'SEC-05') loadNeighbors()
})

onMounted(async () => {
  await loadConfig()
  if (props.activeId === 'NET-08') await loadRoutes()
  if (props.activeId === 'SEC-05') await loadNeighbors()
})
</script>

<style scoped>
.card-head { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
.actions { display: flex; gap: 8px; }
.hint { margin-left: 10px; color: #64748b; font-size: 12px; }
</style>
