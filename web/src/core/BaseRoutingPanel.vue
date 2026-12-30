<template>
  <div class="r2-base-panel">
    <div v-if="loadErr" class="nx-error-box">
      <span>{{ loadErr }}</span>
      <el-button size="small" type="danger" plain @click="reloadAll">重试</el-button>
    </div>

    <!-- NET-01 接口管理 -->
    <template v-if="activeId === 'NET-01'">
      <div class="nx-pagehead">
        <div>
          <h1>接口管理</h1>
          <div class="nx-pagehead-sub">查看物理以太网口实时状态、硬件驱动/位置、收发统计、闪灯定位及所有逻辑接口归属（组件自有接口只读）。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="reloadAll" :loading="loading">刷新接口状态</el-button>
        </div>
      </div>

      <div class="nx-notice-bar" style="margin-bottom: 10px">
        <span>摘要</span>
        <div>
          物理网口 <b>{{ physicalIfaces.length }}</b> ·
          链路已连接 <b>{{ physicalIfaces.filter((i) => (typeof i.carrier === 'boolean' ? i.carrier : i.up)).length }}</b> ·
          已绑定 <b>{{ physicalIfaces.filter((i) => !!ifaceRole(i.name)).length }}</b> ·
          空闲 <b>{{ physicalIfaces.filter((i) => !ifaceRole(i.name)).length }}</b> ·
          逻辑接口 <b>{{ logicalIfaces.length }}</b>
          <span class="muted"> · 采样 {{ runtimeSampledAt ? formatLocalDateTime(runtimeSampledAt) : '未知' }}</span>
        </div>
      </div>

      <el-alert v-if="lastLocateMsg" :title="lastLocateMsg" :type="lastLocateSupported ? 'success' : 'warning'" closable @close="lastLocateMsg = ''" style="margin-bottom: 10px" />

      <el-tabs v-model="net01Tab" type="border-card">
        <el-tab-pane label="物理网口" name="physical">
          <div v-if="physicalIfaces.length > 0" class="port-strip">
            <div v-for="p in physicalIfaces" :key="p.name" class="port-tile" :class="{ up: typeof p.carrier === 'boolean' ? p.carrier : p.up }">
              <svg viewBox="0 0 58 42" class="port-svg" aria-hidden="true">
                <rect x="3" y="3" width="52" height="35" rx="4" fill="#243b54" />
                <path d="M12 10h34v20h-10v5H22v-5H12z" fill="#aebcc9" />
                <rect x="16" y="11" width="2" height="9" fill="#edf2f7" />
                <rect x="21" y="11" width="2" height="9" fill="#edf2f7" />
                <rect x="26" y="11" width="2" height="9" fill="#edf2f7" />
                <rect x="31" y="11" width="2" height="9" fill="#edf2f7" />
                <rect x="36" y="11" width="2" height="9" fill="#edf2f7" />
                <rect x="41" y="11" width="2" height="9" fill="#edf2f7" />
                <circle cx="8" cy="7" r="2.5" :fill="(typeof p.carrier === 'boolean' ? p.carrier : p.up) ? '#46c178' : '#6f7c89'" />
                <circle cx="50" cy="7" r="2.5" :fill="p.up ? '#e6bd60' : '#6f7c89'" />
              </svg>
              <div class="port-name nx-mono">{{ p.name }}</div>
              <div class="port-meta">{{ ifaceRole(p.name) || '空闲（静默）' }}</div>
              <el-button size="small" text type="primary" :disabled="readonly" @click="locateIface(p.name)">闪灯定位</el-button>
            </div>
          </div>
          <el-table :data="physicalIfaces" size="small" border empty-text="暂未检测到物理以太网口">
            <el-table-column type="expand" width="38">
              <template #default="{ row }">
                <div style="padding: 6px 14px; font-size: 12px">
                  <div>
                    <b>系统设备名：</b><span class="nx-mono">{{ row.name }}</span> ·
                    <b>驱动：</b><span class="nx-mono">{{ row.driver || '未知' }}</span> ·
                    <b>硬件位置：</b><span class="nx-mono">{{ row.pci_slot || '未知' }}</span> ·
                    <b>MTU：</b><span class="nx-mono">{{ row.mtu || '未知' }}</span>
                  </div>
                  <div class="muted" style="margin-top: 4px">
                    收发流量：RX {{ formatBytes(row.rx_bytes) }} / TX {{ formatBytes(row.tx_bytes) }} ·
                    错误计数：RX {{ row.rx_errors ?? 0 }} / TX {{ row.tx_errors ?? 0 }} ·
                    主桥接：<span class="nx-mono">{{ row.master || '无' }}</span>
                  </div>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="物理网口" width="120">
              <template #default="{ row }">
                <div class="nx-mono">{{ row.name }}</div>
                <div class="muted nx-mono">{{ row.driver || '未知驱动' }}</div>
              </template>
            </el-table-column>
            <el-table-column label="MAC / MTU" width="160">
              <template #default="{ row }">
                <div class="nx-mono">{{ row.mac || '未知' }}</div>
                <div class="muted nx-mono">MTU {{ row.mtu || '未知' }}</div>
              </template>
            </el-table-column>
            <el-table-column label="管理 / 物理链路" width="165">
              <template #default="{ row }">
                <div>
                  <StatusBadge :tone="row.up ? 'ok' : 'neutral'" :label="row.up ? '已启用' : '已停用'" />
                  <StatusBadge style="margin-left: 4px" :tone="(typeof row.carrier === 'boolean' ? row.carrier : row.up) ? 'ok' : 'warn'" :label="formatNicSpeed(row) + (row.duplex ? ' ' + row.duplex : '')" />
                </div>
              </template>
            </el-table-column>
            <el-table-column label="业务归属" width="145">
              <template #default="{ row }">
                <template v-if="ifaceRole(row.name)">
                  <span class="nx-badge" :class="ifaceRole(row.name).startsWith('WAN') ? 'warn' : 'info'">{{ ifaceRole(row.name) }}</span>
                  <div>
                    <el-button link size="small" type="primary" @click="emit('navigate', ifaceRolePage(row.name))">前往配置</el-button>
                  </div>
                </template>
                <span v-else class="nx-badge">未绑定（空闲）</span>
              </template>
            </el-table-column>
            <el-table-column label="当前 IP" min-width="150">
              <template #default="{ row }"><span class="nx-mono">{{ (row.addrs || []).join(', ') || '-' }}</span></template>
            </el-table-column>
            <el-table-column label="操作" width="105" fixed="right">
              <template #default="{ row }">
                <el-button size="small" :disabled="readonly" @click="locateIface(row.name)">闪灯定位</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="逻辑接口" name="bridges">
          <div class="muted" style="margin-bottom: 8px">只读汇总当前内核实际存在的逻辑接口（网桥、VLAN、PPPoE、TUN 等）；组件自有接口禁止在此修改，业务配置请跳对应归属页。</div>
          <el-table :data="logicalIfaces" size="small" border empty-text="当前未检测到逻辑接口">
            <el-table-column label="逻辑接口名" width="140">
              <template #default="{ row }"><span class="nx-mono">{{ row.name }}</span></template>
            </el-table-column>
            <el-table-column label="类型" width="100">
              <template #default="{ row }"><StatusBadge tone="info" :label="row.typeLabel" /></template>
            </el-table-column>
            <el-table-column label="业务归属" width="145">
              <template #default="{ row }">
                <div>{{ row.ownerLabel }}</div>
                <el-button v-if="row.ownerPage" link size="small" type="primary" @click="emit('navigate', row.ownerPage)">{{ row.ownerPage }}</el-button>
              </template>
            </el-table-column>
            <el-table-column label="父接口 / 成员" min-width="170">
              <template #default="{ row }"><span class="nx-mono">{{ row.relation || '-' }}</span></template>
            </el-table-column>
            <el-table-column label="实际状态" width="100">
              <template #default="{ row }"><StatusBadge :tone="row.up ? 'ok' : 'warn'" :label="row.up ? '已启用' : '已停用'" /></template>
            </el-table-column>
            <el-table-column label="当前地址" min-width="180">
              <template #default="{ row }"><span class="nx-mono">{{ (row.addrs || []).join(', ') || '-' }}</span></template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </template>

    <!-- NET-02 外网设置 -->
    <template v-else-if="activeId === 'NET-02' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>外网设置</h1>
          <div class="nx-pagehead-sub">配置 WAN 接入方式（DHCP / PPPoE / 静态 IPv4）、物理或 Tagged VLAN 承载接口及光猫受控管理访问。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" @click="reloadAll" :loading="loading">刷新</el-button>
          <el-button size="small" :disabled="readonly" @click="openWanDrawer(-1)">＋ 新增 WAN</el-button>
          <el-button size="small" type="warning" :disabled="readonly" :loading="saving" @click="startTrialApply">120 秒试生效</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </div>

      <div class="nx-kpi-grid">
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">已配置 WAN 线路</div>
          <div class="nx-kpi-value">{{ cfg.wans.length }}</div>
        </div>
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">链路已连接 / 未连接</div>
          <div class="nx-kpi-value">{{ connectedWanCount }} / {{ Math.max(0, cfg.wans.length - connectedWanCount) }}</div>
        </div>
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">默认出站线路（只读）</div>
          <div class="nx-kpi-value" style="font-size: 16px; padding-top: 4px">
            {{ cfg.policy?.default_wan || cfg.wans[0]?.name || '未配置' }}
            <el-button link size="small" type="primary" @click="emit('navigate', 'POL-02')">多 WAN 管理</el-button>
          </div>
        </div>
      </div>

      <el-card shadow="never">
        <div class="nx-toolbar">
          <el-input v-model="wanSearch" size="small" placeholder="搜索 WAN 名称、接口或模式" clearable style="width: 220px" />
          <el-select v-model="wanModeFilter" size="small" clearable placeholder="全部接入方式" style="width: 145px">
            <el-option label="DHCP 自动获取" value="dhcp" />
            <el-option label="PPPoE 拨号" value="pppoe" />
            <el-option label="静态 IPv4" value="static" />
          </el-select>
          <span class="muted">共 {{ filteredWans.length }} 条 · 采样 {{ runtimeSampledAt ? formatLocalDateTime(runtimeSampledAt) : '未知' }} · 默认/备用与公网健康可在「多 WAN 管理」配置</span>
        </div>
        <el-table :data="filteredWans" size="small" border empty-text="当前未配置 WAN（点击右上角「新增 WAN」添加）">
          <el-table-column type="expand" width="38">
            <template #default="{ row }">
              <div style="padding: 6px 14px; font-size: 12px">
                <div>
                  <b>路由表 ID：</b><span class="nx-mono">{{ row.route_table }}</span> ·
                  <b>MTU / MSS：</b><span class="nx-mono">{{ row.mtu || '自动' }} / {{ row.mss_clamp || '自动' }}</span> ·
                  <b>光猫管理：</b><span class="nx-mono">{{ row.modem_mgmt_cidr || '未配置' }}</span>
                  <span v-if="row.mode === 'pppoe'"> · <b>PPPoE 账号：</b><span class="nx-mono">{{ row.pppoe_user || '-' }}</span>（密码已遮蔽）</span>
                  <span v-if="row.mode === 'static'"> · <b>静态网关：</b><span class="nx-mono">{{ row.gateway || '-' }}</span></span>
                </div>
                <div class="muted" style="margin-top: 4px">
                  健康探测（只读）：{{ row.health_probe_target || '默认网关探测' }} / {{ row.health_interval_sec || 10 }}s ·
                  光猫管理路径采用原生直连且不进入 TUN，不开放公网管理。
                  <el-button link size="small" type="primary" @click="emit('navigate', 'POL-02')">多 WAN</el-button>
                  <el-button link size="small" @click="emit('navigate', 'NET-04')">IPv6</el-button>
                  <el-button link size="small" @click="emit('navigate', 'NET-08')">路由表</el-button>
                  <el-button link size="small" @click="emit('navigate', 'DIA-01')">连通诊断</el-button>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="name" label="名称" width="95" />
          <el-table-column label="承载网口" width="120">
            <template #default="{ row }">
              <div class="nx-mono">{{ row.interface }}</div>
              <div v-if="row.mode === 'pppoe'" class="muted nx-mono">nxppp{{ row.route_table }}</div>
            </template>
          </el-table-column>
          <el-table-column label="接入方式" width="105">
            <template #default="{ row }">{{ wanModeText(row.mode) }}</template>
          </el-table-column>
          <el-table-column label="物理链路" width="96">
            <template #default="{ row }">
              <StatusBadge :tone="isIfaceUp(row.interface) ? 'ok' : 'warn'" :label="isIfaceUp(row.interface) ? '已连接' : '未连接'" />
            </template>
          </el-table-column>
          <el-table-column label="实时地址" min-width="155">
            <template #default="{ row }"><span class="nx-mono">{{ ifaceAddrs(row.mode === 'pppoe' ? 'nxppp' + row.route_table : row.interface) }}</span></template>
          </el-table-column>
          <el-table-column label="IPv6 PD" width="96">
            <template #default="{ row }">
              <StatusBadge :tone="row.enable_ipv6_pd ? 'ok' : 'neutral'" :label="row.enable_ipv6_pd ? '已启用' : '未启用'" />
            </template>
          </el-table-column>
          <el-table-column label="线路角色" width="96">
            <template #default="{ row }">
              <StatusBadge v-if="cfg.policy?.default_wan === row.name" tone="info" label="默认主线" />
              <StatusBadge v-else-if="(cfg.policy?.backup_wans || []).includes(row.name)" tone="neutral" label="备用线路" />
              <span v-else class="muted">普通线路</span>
            </template>
          </el-table-column>
          <el-table-column label="光猫管理" width="125">
            <template #default="{ row }"><span class="nx-mono">{{ row.modem_mgmt_cidr || '未配置' }}</span></template>
          </el-table-column>
          <el-table-column label="操作" width="120" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link type="primary" :disabled="readonly" @click="openWanDrawer(cfg.wans.indexOf(row))">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="removeWan(cfg.wans.indexOf(row))">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- NET-03 内网设置 -->
    <template v-else-if="activeId === 'NET-03' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>内网设置</h1>
          <div class="nx-pagehead-sub">管理独立 LAN 网桥、成员物理口、主网段与扩展 IP 网段；修改管理口配置请使用 120 秒防失联试生效。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" @click="reloadAll" :loading="loading">刷新</el-button>
          <el-button size="small" :disabled="readonly" @click="openLanDrawer(-1)">＋ 新增 LAN</el-button>
          <el-button size="small" type="warning" :disabled="readonly" :loading="saving" @click="startTrialApply">120 秒试生效（推荐）</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">直接提交应用</el-button>
        </div>
      </div>

      <div class="nx-notice-bar warn">
        <span>ⓘ</span>
        <div>管理网口（标记为「防锁死」）变更可能中断当前管理会话；通过「120 秒试生效」应用后，若 120 秒内未完成密码复核确认，系统将由独立救援进程自动回滚。扩展 IP 同处一个二层广播域，不提供安全隔离；多独立 LAN 隔离由 <el-button link size="small" type="primary" @click="emit('navigate', 'SEC-01')">基础防火墙</el-button> 控制。</div>
      </div>

      <el-card shadow="never">
        <div class="nx-toolbar">
          <el-input v-model="lanSearch" size="small" placeholder="搜索 LAN 名称、网桥、网段或成员口" clearable style="width: 260px" />
          <span class="muted">共 {{ filteredLans.length }} 个逻辑内网 · 跨 LAN 策略：{{ cfg.security?.cross_lan_isolated ? '默认隔离' : '按 ACL 策略' }}</span>
        </div>
        <el-table :data="filteredLans" size="small" border empty-text="暂无匹配的内网配置">
          <el-table-column type="expand" width="38">
            <template #default="{ row }">
              <div style="padding: 6px 14px; font-size: 12px">
                <div>
                  <b>网桥设备：</b><span class="nx-mono">{{ row.bridge_name }}</span> ·
                  <b>实际地址：</b><span class="nx-mono">{{ ifaceAddrs(row.bridge_name) }}</span>
                </div>
                <div class="muted" style="margin-top: 4px">
                  <b>扩展 IP 网段：</b><span class="nx-mono">{{ (row.extra_cidrs || []).length ? row.extra_cidrs.join(', ') : '无' }}</span> ·
                  <b>关联 VLAN：</b><span class="nx-mono">{{ lanLinkedVlans(row.name).join(', ') || '无' }}</span>
                </div>
                <div class="muted" style="margin-top: 4px">
                  <el-button link size="small" type="primary" @click="emit('navigate', 'NET-05')">DHCP 服务</el-button>
                  <el-button link size="small" @click="emit('navigate', 'NET-04')">IPv6 RA</el-button>
                  <el-button link size="small" @click="emit('navigate', 'NET-06')">VLAN</el-button>
                  <el-button link size="small" @click="emit('navigate', 'SEC-01')">隔离与管理</el-button>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="逻辑接口" width="120">
            <template #default="{ row }">
              <div class="nx-mono">{{ formatLogicalName(row.name) }}</div>
              <div class="muted nx-mono">{{ row.bridge_name }}</div>
            </template>
          </el-table-column>
          <el-table-column label="主 IPv4 / 扩展 IP" min-width="170">
            <template #default="{ row }">
              <div class="nx-mono">{{ row.cidr }}</div>
              <div v-if="(row.extra_cidrs || []).length" class="muted">+{{ row.extra_cidrs.length }} 个扩展网段</div>
            </template>
          </el-table-column>
          <el-table-column label="桥接物理网口" min-width="190">
            <template #default="{ row }">{{ formatLanPortSummary(row) }}</template>
          </el-table-column>
          <el-table-column label="DHCP / IPv6 摘要" width="160">
            <template #default="{ row }">
              <div>DHCP：{{ row.dhcp_enabled ? '启用' : '关闭' }} · RA：{{ row.enable_ipv6_ra ? '启用' : '关闭' }}</div>
              <div>
                <el-button link size="small" type="primary" @click="emit('navigate', 'NET-05')">DHCP</el-button>
                <el-button link size="small" @click="emit('navigate', 'NET-04')">IPv6</el-button>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="网桥状态" width="90">
            <template #default="{ row }">
              <StatusBadge :tone="isIfaceUp(row.bridge_name) ? 'ok' : 'warn'" :label="isIfaceUp(row.bridge_name) ? '已启用' : '已停用'" />
            </template>
          </el-table-column>
          <el-table-column label="管理保护" width="125">
            <template #default="{ row }">
              <StatusBadge v-if="row.is_management" tone="ok" label="管理口（防锁死）" />
              <StatusBadge v-else tone="neutral" label="普通内网" />
            </template>
          </el-table-column>
          <el-table-column label="操作" width="120" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link type="primary" :disabled="readonly" @click="openLanDrawer(cfg.lans.indexOf(row))">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly || row.is_management" @click="removeLan(cfg.lans.indexOf(row), row.name)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- NET-05 DHCP 服务（四页签） -->
    <template v-else-if="activeId === 'NET-05' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>DHCP 服务</h1>
          <div class="nx-pagehead-sub">按 LAN 网段管理地址池、静态 IP 保留绑定并查看客户端租约。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="loadLeases">刷新运行状态</el-button>
          <el-button size="small" type="warning" :disabled="readonly" :loading="saving" @click="startTrialApply">120 秒试生效</el-button>
          <el-button size="small" :disabled="readonly" :loading="dhcpRestarting" @click="restartDHCP">重启 DHCP 服务</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </div>

      <el-alert :title="dhcpServiceLabel" :type="dhcpServiceTone" :closable="false" style="margin-bottom: 8px" />
      <div class="muted" style="margin-bottom: 10px">已提交配置及租约采样：{{ dhcpSample ? formatLocalDateTime(dhcpSample) : '未知' }}。租约有效不代表客户端在线。</div>
      <div class="nx-toolbar">
        <el-select v-model="selectedDhcpLanIdx" size="small" style="width:200px"><el-option v-for="(l,idx) in cfg.lans" :key="l.name" :label="l.name" :value="idx" /></el-select>
        <el-button size="small" @click="exportDhcp">导出所选 LAN 地址池及静态分配</el-button>
        <el-button size="small" :disabled="readonly" @click="dhcpImportOpen=true">导入预览</el-button>
      </div>
      <el-dialog v-model="dhcpImportOpen" title="导入 DHCP 地址池及静态分配" width="600px">
        <div class="muted">仅追加所选 LAN 的记录。现有地址池和静态分配保留。修改写入草稿，应用时由后端完整校验。</div>
        <el-input v-model="dhcpImportText" type="textarea" :rows="10" placeholder="粘贴 NexVia DHCP JSON" />
        <el-alert v-if="dhcpImportError" :title="dhcpImportError" type="error" :closable="false" />
        <template #footer><el-button @click="dhcpImportOpen=false">取消</el-button><el-button type="primary" @click="importDhcp">预览并追加草稿</el-button></template>
      </el-dialog>
      <el-tabs v-model="dhcpTab" type="border-card">
        <el-tab-pane label="地址池配置" name="pools">
          <el-input v-model="dhcpPoolSearch" clearable size="small" placeholder="搜索 LAN、池名称或网段" style="max-width:280px;margin-bottom:8px" />
          <el-select v-model="poolLanFilter" size="small" clearable placeholder="全部 LAN" style="width:150px;margin:0 0 8px 8px"><el-option v-for="l in cfg.lans" :key="l.name" :label="l.name" :value="l.name"/></el-select>
          <el-table :data="dhcpPoolPager.pagedItems.value" size="small" border default-expand-all>
            <el-table-column type="expand">
              <template #default="{ row }">
                <el-table :data="dhcpRows(row)" size="small">
                  <el-table-column prop="name" label="池名称" />
                  <el-table-column prop="range" label="范围" min-width="160" />
                  <el-table-column prop="subnet" label="网段 / 网关" />
                  <el-table-column prop="dns" label="DNS" />
                  <el-table-column prop="state" label="配置状态" />
                  <el-table-column prop="runtime" label="实际状态" />
                  <el-table-column prop="lease" label="租期" />
                  <el-table-column prop="capacity" label="已提交池容量（总/保留/已用/可用）" min-width="150" />
                </el-table>
              </template>
            </el-table-column>
            <el-table-column prop="name" label="LAN" width="100" />
            <el-table-column label="网段" width="150">
              <template #default="{ row }"><span class="nx-mono">{{ row.cidr }}</span></template>
            </el-table-column>
            <el-table-column label="DHCP 状态" width="120">
              <template #default="{ row }">
                <el-switch v-model="row.dhcp_enabled" :disabled="readonly" @change="pageDirty.markDirty()" />
              </template>
            </el-table-column>
            <el-table-column label="分配范围" min-width="200">
              <template #default="{ row }">
                <span class="nx-mono">{{ row.dhcp_start || '-' }} ~ {{ row.dhcp_end || '-' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="租期" width="90">
              <template #default="{ row }"><span class="nx-mono">{{ row.dhcp_lease_time || '12h' }}</span></template>
            </el-table-column>
            <el-table-column label="IPv4 DNS 下发" min-width="160">
              <template #default="{ row }">{{ dhcpDNSDisplay(row) }}</template>
            </el-table-column>
            <el-table-column label="IPv6 DNS (RDNSS)" min-width="160">
              <template #default="{ row }">{{ row.enable_ipv6_ra ? ((row.ipv6_dns_servers || []).join(', ') || '路由器链路本地地址') : '未启用 RA' }}</template>
            </el-table-column>
            <el-table-column label="操作" width="120">
              <template #default="{ row }">
                <el-button size="small" link type="primary" :disabled="readonly" @click="openDhcpPoolDrawer(cfg.lans.findIndex(l=>l.name===row.name))">管理地址池</el-button>
              </template>
            </el-table-column>
          </el-table>
          <div class="nx-table-footer"><el-pagination v-model:current-page="dhcpPoolPager.page.value" v-model:page-size="dhcpPoolPager.pageSize.value" :page-sizes="dhcpPoolPager.pageSizes" :total="dhcpPoolPager.total.value" layout="total,sizes,prev,pager,next" size="small"/></div>
        </el-tab-pane>

        <el-tab-pane label="静态 IP 保留" name="static">
          <div class="nx-toolbar">
            <el-select v-model="selectedDhcpLanIdx" size="small" style="width: 180px">
              <el-option v-for="(l, idx) in cfg.lans" :key="l.name" :label="`${l.name} (${l.cidr})`" :value="idx" />
            </el-select>
            <el-button size="small" :disabled="readonly" @click="openStaticLeaseDrawer(-1)">＋ 新增静态保留</el-button>
          </div>
          <el-table :data="currentDhcpLan?.static_leases || []" size="small" border empty-text="当前 LAN 暂无静态 IP 保留">
            <el-table-column label="MAC 地址" width="175">
              <template #default="{ row }"><span class="nx-mono">{{ row.mac }}</span></template>
            </el-table-column>
            <el-table-column label="固定 IP" width="150">
              <template #default="{ row }"><span class="nx-mono">{{ row.ip }}</span></template>
            </el-table-column>
            <el-table-column prop="hostname" label="主机名" />
            <el-table-column prop="name" label="名称" />
            <el-table-column label="配置状态"><template #default="{row}">{{ row.disabled ? '停用' : '启用' }}</template></el-table-column>
            <el-table-column label="实际租约"><template #default="{row}">{{ staticLeaseRuntime(row) }}</template></el-table-column>
            <el-table-column prop="remark" label="备注" />
            <el-table-column label="操作" width="130">
              <template #default="{ $index, row }">
                <el-button size="small" link type="primary" :disabled="readonly" @click="openStaticLeaseDrawer($index)">编辑</el-button>
                <el-button size="small" link type="danger" :disabled="readonly" @click="removeStaticLease($index, row.ip || row.mac)">删除</el-button><el-button size="small" link :disabled="readonly || row.disabled" @click="addDhcpNeighbor(row)">绑定 ARP</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="客户端租约" name="leases">
          <div class="nx-toolbar">
            <el-input v-model="leaseSearch" size="small" placeholder="搜索 IP、MAC 或主机名" clearable style="max-width: 260px" />
            <el-select v-model="leaseLanFilter" size="small" clearable placeholder="全部 LAN" style="width:120px"><el-option v-for="l in cfg.lans" :key="l.name" :label="l.name" :value="l.name" /></el-select>
            <el-select v-model="leaseStatusFilter" size="small" clearable placeholder="全部类型" style="width:130px"><el-option label="动态" value="dynamic"/><el-option label="静态" value="static"/><el-option label="过期" value="expired"/></el-select>
            <span class="muted">实时读取系统 DHCP 租约文件 · 共 {{ filteredLeases.length }} 条</span>
          </div>
          <el-alert v-if="leaseErr" :title="leaseErr" type="error" :closable="false" style="margin-bottom: 10px" />
          <el-table :data="leasePager.pagedItems.value" size="small" border empty-text="当前无 DHCP 租约记录">
            <el-table-column label="IP 地址" width="150"><template #default="{ row }"><span class="nx-mono">{{ row.ip }}</span></template></el-table-column>
            <el-table-column label="MAC 地址" width="170"><template #default="{ row }"><span class="nx-mono">{{ row.mac }}</span></template></el-table-column>
            <el-table-column prop="hostname" label="主机名" />
            <el-table-column prop="lan" label="LAN" />
            <el-table-column prop="pool" label="地址池" />
            <el-table-column prop="status" label="租约类型" />
            <el-table-column label="终端档案"><template #default="{row}">{{ dhcpDeviceName(row.mac) }}</template></el-table-column>
            <el-table-column prop="client_id" label="客户端标识" />
            <el-table-column label="剩余秒数"><template #default="{row}">{{ row.remaining_seconds ?? '永久/未知' }}</template></el-table-column>
            <el-table-column label="操作"><template #default="{row}"><el-button link :disabled="readonly || !row.lan" @click="leaseToStatic(row)">转静态</el-button><el-button link :disabled="readonly || !row.lan" @click="leaseToDeny(row)">加入拒绝名单</el-button><el-button link :disabled="readonly || !row.lan" @click="leaseToAllow(row)">加入允许名单</el-button></template></el-table-column>
            <el-table-column label="到期时间" width="175"><template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.expires_at) }}</span></template></el-table-column>
          </el-table>
          <div class="nx-table-footer">
            <el-pagination
              v-model:current-page="leasePager.page.value"
              v-model:page-size="leasePager.pageSize.value"
              :page-sizes="leasePager.pageSizes"
              :total="leasePager.total.value"
              layout="total, sizes, prev, pager, next"
              size="small"
            />
          </div>
        </el-tab-pane>

        <el-tab-pane label="DHCP 接入控制" name="advanced">
          <el-select v-model="selectedDhcpLanIdx" size="small" style="width:200px"><el-option v-for="(l,idx) in cfg.lans" :key="l.name" :label="l.name" :value="idx" /></el-select>
          <template v-if="currentDhcpLan">
            <el-form label-position="top" :disabled="readonly">
              <el-form-item label="模式"><el-select :model-value="currentDhcpLan.dhcp_access_mode || 'legacy'" @update:model-value="changeDhcpAccess"><el-option label="沿用既有配置" value="legacy" disabled/><el-option label="不限制" value="none"/><el-option label="白名单" value="allow"/><el-option label="黑名单" value="deny"/></el-select></el-form-item>
              <el-form-item label="允许 MAC"><el-input type="textarea" :model-value="(currentDhcpLan.dhcp_mac_allow || []).join(', ')" @change="updateDhcpMac('allow', $event)" /></el-form-item>
              <el-form-item label="拒绝 MAC"><el-input type="textarea" :model-value="(currentDhcpLan.dhcp_mac_deny || []).join(', ')" @change="updateDhcpMac('deny', $event)" /></el-form-item>
            </el-form>
            <el-table :data="dhcpMacEntries(currentDhcpLan)" size="small" border empty-text="暂无名单记录">
              <el-table-column prop="type" label="名单" />
              <el-table-column prop="mac" label="MAC" />
              <el-table-column prop="device" label="终端档案" />
              <el-table-column prop="remark" label="档案备注" />
            </el-table>
            <div class="muted">仅限制 DHCP 地址分配。终端名称及备注来自对象管理。修改管理网段接入控制时应使用试生效。</div>
          </template>
          <div class="nx-notice-bar">
            <span>ⓘ</span>
            <div>DNS 默认随对应 LAN 的网关自动下发。可独立编辑 IPv4 DNS 和 IPv6 RDNSS；使用自建 DNS 时需填客户端可达的标准 53 端口服务地址，直接查询外部 DNS 不具备系统域名关联。</div>
          </div>
        </el-tab-pane>
      </el-tabs>
    </template>

    <!-- SEC-01 基础防火墙 -->
    <template v-else-if="activeId === 'SEC-01' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>基础防火墙</h1>
          <div class="nx-pagehead-sub">维护外网默认拒绝、跨内网隔离与管理访问边界；基础防护始终开启，底线规则不可被业务策略绕过。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" plain @click="emit('navigate', 'SEC-02')">ACL 访问控制</el-button>
          <el-button size="small" type="warning" :disabled="readonly" :loading="saving" @click="startTrialApply">120 秒试生效</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </div>

      <div class="nx-kpi-grid" style="margin-bottom: 12px">
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">WAN 入站基线</div>
          <div style="margin-top: 4px"><span class="nx-badge ok">默认拒绝（已强制开启）</span></div>
        </div>
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">跨 LAN 互访</div>
          <div style="margin-top: 4px">
            <span class="nx-badge" :class="cfg.security.cross_lan_isolated ? 'ok' : 'warn'">
              {{ cfg.security.cross_lan_isolated ? '默认隔离' : '允许互访' }}
            </span>
          </div>
        </div>
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">受信任管理 LAN</div>
          <div style="margin-top: 4px">
            <span class="nx-badge info">{{ cfg.lans.filter((l) => l.is_management).map((l) => `${l.name} (${l.cidr})`).join('、') || '未配置' }}</span>
          </div>
        </div>
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">公网 Web / SSH 管理</div>
          <div style="margin-top: 4px"><span class="nx-badge ok">默认禁止（仅限受信任 LAN）</span></div>
        </div>
      </div>

      <el-card shadow="never" style="margin-bottom: 12px">
        <template #header><span>基础安全策略开关</span></template>
        <el-form label-width="210px" size="small" :disabled="readonly">
          <el-form-item label="WAN 入站默认拒绝">
            <el-switch v-model="cfg.security.wan_default_drop" disabled />
            <span class="hint">安全基线强制开启，仅放行必要 ICMPv6 与已建立/相关回程连接</span>
          </el-form-item>
          <el-form-item label="跨 LAN 默认隔离">
            <el-switch v-model="cfg.security.cross_lan_isolated" />
            <span class="hint">开启后不同独立 LAN 网段间默认禁止互访，需在「ACL 访问控制」显式放行（变更建议走 120 秒试生效）</span>
          </el-form-item>
          <el-form-item label="桥接流量直通安全 (bridge-nf=0)">
            <el-switch v-model="cfg.policy.disable_bridge_nf" />
            <span class="hint">保持同网桥内二层通信与 Docker/Hairpin 转发不受三层防火墙误拦截</span>
          </el-form-item>
        </el-form>
      </el-card>

      <el-card shadow="never" style="margin-bottom: 12px">
        <template #header>
          <div style="display: flex; justify-content: space-between; align-items: center">
            <span>区域默认策略（内置基线只读）</span>
            <span class="hint" style="margin: 0">自定义例外请通过 ACL 访问控制 / 配置</span>
          </div>
        </template>
        <el-table
          :data="[
            { dir: 'LAN → 互联网', act: '允许（受 ACL/分流约束）', tone: 'ok', fam: 'IPv4 / IPv6', target: 'SEC-02', label: 'ACL 规则' },
            { dir: '独立 LAN ↔ 独立 LAN', act: cfg.security.cross_lan_isolated ? '默认拒绝隔离' : '允许互访', tone: cfg.security.cross_lan_isolated ? 'ok' : 'warn', fam: 'IPv4 / IPv6', target: 'SEC-02', label: '跨 LAN 放行' },
            { dir: 'LAN → 路由器管理 (443/22)', act: '仅受信任管理 LAN 允许', tone: 'ok', fam: 'IPv4 / IPv6', target: 'NET-03', label: '管理 LAN 设置' },
            { dir: 'WAN → 本机及 LAN（未经请求新入站）', act: '默认拒绝（DROP）', tone: 'ok', fam: 'IPv4 / IPv6', target: 'SEC-04', label: '端口映射 / IPv6 入站' },
            { dir: '已建立 / 相关回程连接', act: '允许（明确 ACL 拒绝优先阻断）', tone: 'info', fam: 'IPv4 / IPv6', target: 'SEC-02', label: 'ACL 规则' },
          ]"
          size="small"
          border
        >
          <el-table-column prop="dir" label="来源 → 目标区域" min-width="200" />
          <el-table-column label="默认动作" width="210">
            <template #default="{ row }"><StatusBadge :tone="row.tone" :label="row.act" /></template>
          </el-table-column>
          <el-table-column prop="fam" label="适用地址族" width="110" />
          <el-table-column label="例外管理入口" width="150">
            <template #default="{ row }">
              <el-button link type="primary" size="small" @click="emit('navigate', row.target)">{{ row.label }}</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>

      <el-card shadow="never">
        <template #header><span>内置必要协议与基础保护（只读受保护）</span></template>
        <div class="nx-notice-bar info">
          <span>ⓘ</span>
          <div>系统内置状态连接跟踪（conntrack）、按用途放行 DHCP/DHCPv6/PD/RA/NDP 及必要 ICMP/ICMPv6（含 PMTU 路径发现）、非管理 LAN 阻断 443/22 管理端口、以及防 IPv6 PD 伪造源保护；所有基础保护不可被一键关闭，也不因代理或 Docker 绕过。</div>
        </div>
      </el-card>
    </template>

    <!-- SEC-03 NAT 设置（三页签） -->
    <template v-else-if="activeId === 'SEC-03' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>NAT 设置</h1>
          <div class="nx-pagehead-sub">配置自动 IPv4 源地址转换与自定义 SNAT/豁免规则；IPv6 严格保持原生双栈零 NAT66。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" plain @click="emit('navigate', 'SEC-04')">端口映射</el-button>
          <el-button size="small" :disabled="readonly" @click="openNatDrawer(-1)">＋ 新增自定义规则</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </div>

      <div class="nx-kpi-grid" style="margin-bottom: 12px">
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">自动 IPv4 源 NAT</div>
          <div style="margin-top: 4px"><span class="nx-badge" :class="autoNAT ? 'ok' : 'warn'">{{ autoNAT ? '已启用 (Masquerade)' : '已关闭' }}</span></div>
        </div>
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">IPv6 地址转换</div>
          <div style="margin-top: 4px"><span class="nx-badge ok">原生双栈（零 NAT66）</span></div>
        </div>
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">自定义 SNAT / 豁免规则</div>
          <div class="nx-kpi-val">{{ (cfg.security.nat_rules || []).length }} 条</div>
        </div>
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">已配置 WAN 出口</div>
          <div class="nx-kpi-val">{{ cfg.wans.length }} 条</div>
        </div>
      </div>

      <el-tabs v-model="natTab" type="border-card">
        <el-tab-pane label="基础 IPv4 NAT" name="basic">
          <el-form label-width="200px" size="small" :disabled="readonly" style="margin-bottom: 14px">
            <el-form-item label="自动 IPv4 Masquerade">
              <el-switch v-model="autoNAT" />
              <span class="hint">内网（含主网段与扩展网段）经 WAN 访问公网时自动执行 IPv4 源地址伪装</span>
            </el-form-item>
            <el-form-item label="IPv6 原生双栈（零 NAT66）">
              <el-switch v-model="cfg.policy.preserve_nat66_zero" disabled />
              <span class="hint">架构基线强制关闭 NAT66，保障公网 IPv6 端到端可达</span>
            </el-form-item>
          </el-form>
          <el-table :data="cfg.wans" size="small" border empty-text="暂无 WAN 接口">
            <el-table-column prop="name" label="逻辑 WAN" width="110" />
            <el-table-column prop="interface" label="物理接口" width="120" />
            <el-table-column prop="mode" label="接入模式" width="100" />
            <el-table-column prop="route_table" label="路由表 ID" width="95" />
            <el-table-column label="IPv4 自动源 NAT">
              <template #default>
                <StatusBadge :tone="autoNAT ? 'ok' : 'warn'" :label="autoNAT ? '自动 Masquerade' : '已关闭（需上游回程或自定义规则）'" />
              </template>
            </el-table-column>
            <el-table-column label="操作" width="110">
              <template #default>
                <el-button link type="primary" size="small" @click="emit('navigate', 'NET-02')">外网设置</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="自定义 SNAT 与豁免" name="custom">
          <el-table :data="cfg.security.nat_rules || []" size="small" border empty-text="暂无自定义 SNAT 或豁免规则">
            <el-table-column label="顺序" width="56"><template #default="{ $index }"><span class="nx-mono">#{{ $index + 1 }}</span></template></el-table-column>
            <el-table-column prop="name" label="规则名称" width="140" />
            <el-table-column label="源 IPv4 CIDR" width="160"><template #default="{ row }"><span class="nx-mono">{{ row.src_cidr || '任意 IPv4' }}</span></template></el-table-column>
            <el-table-column prop="out_wan" label="实际出站 WAN" width="115" />
            <el-table-column label="转换动作" width="150">
              <template #default="{ row }">
                <StatusBadge
                  :tone="row.action === 'exempt' ? 'info' : 'ok'"
                  :label="row.action === 'exempt' ? '不转换 (NAT 豁免)' : row.action === 'snat' ? '指定源 IP (SNAT)' : '自动伪装 (Masquerade)'"
                />
              </template>
            </el-table-column>
            <el-table-column label="指定源 IPv4"><template #default="{ row }"><span class="nx-mono">{{ row.snat_ip || '-' }}</span></template></el-table-column>
            <el-table-column label="操作" width="190" fixed="right">
              <template #default="{ $index, row }">
                <el-button size="small" link :disabled="readonly || $index === 0" @click="moveNatRule($index, -1)">上移</el-button>
                <el-button size="small" link :disabled="readonly || $index === (cfg.security.nat_rules?.length || 1) - 1" @click="moveNatRule($index, 1)">下移</el-button>
                <el-button size="small" link type="primary" :disabled="readonly" @click="openNatDrawer($index)">编辑</el-button>
                <el-button size="small" link type="danger" :disabled="readonly" @click="removeNatRule($index, row.name)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
          <div class="nx-notice-bar info" style="margin-top: 10px">
            <span>ⓘ</span>
            <div>默认兜底：未命中以上自定义规则的 IPv4 出站流量，按「基础 IPv4 NAT」自动 Masquerade 开关执行（当前：<b>{{ autoNAT ? '开启' : '关闭' }}</b>）；「不转换」终止后续自动 NAT。</div>
          </div>
        </el-tab-pane>

        <el-tab-pane label="生效边界说明" name="info">
          <div class="nx-notice-bar">
            <span>ⓘ</span>
            <div>自定义豁免与 SNAT 规则按顺序首条匹配、优先于自动 Masquerade 生效；端口映射的入站连接自动携带连接标记，避免错误进入代理通道；仅作用于 IPv4，原生 IPv6 始终不进行 NAT66 转换。</div>
          </div>
        </el-tab-pane>
      </el-tabs>
    </template>

    <!-- DNS-01 基础设置 -->
    <template v-else-if="activeId === 'DNS-01' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>DNS 基础设置</h1>
          <div class="nx-pagehead-sub">本地与公网 DNS 分支解析，基础联网独立运行，不依赖任何可选组件。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" plain @click="emit('navigate', 'DNS-03')">上游 DNS</el-button>
          <el-button size="small" plain @click="emit('navigate', 'DNS-07')">DNS 诊断</el-button>
          <el-button size="small" type="warning" :disabled="readonly" :loading="saving" @click="startTrialApply">120 秒试生效</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </div>

      <div class="nx-kpi-grid" style="margin-bottom: 12px">
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">LAN 监听地址数</div>
          <div class="nx-kpi-val">{{ (cfg.dns.listen_addrs || []).length }}</div>
        </div>
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">当前活动上游方案</div>
          <div style="margin-top: 4px">
            <span class="nx-badge info">{{ activeUpstreamGroup === 'default' ? '默认方案' : activeUpstreamGroup }}</span>
            <span class="muted" style="margin-left: 6px">{{ cfg.dns.upstreams.filter((u) => !u.disabled && (u.group || 'default') === activeUpstreamGroup).length }} 台启用</span>
          </div>
        </div>
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">防明文降级</div>
          <div style="margin-top: 4px"><StatusBadge :tone="cfg.dns.no_plaintext_fallback ? 'ok' : 'warn'" :label="cfg.dns.no_plaintext_fallback ? '严格加密（不降级）' : '允许明文上游'" /></div>
        </div>
        <div class="nx-kpi-card">
          <div class="nx-kpi-label">DNS 安全基线</div>
          <div style="margin-top: 4px">
            <StatusBadge :tone="cfg.dns.rebind_protection !== false ? 'ok' : 'warn'" :label="cfg.dns.rebind_protection !== false ? '重绑定保护开' : '重绑定保护关'" />
          </div>
        </div>
      </div>

      <div class="nx-flow">
        <div class="nx-flow-step"><b>DNS 入口 (dnsdist :53)</b><span>客户端解析与域名关联</span></div>
        <span class="nx-flow-arr">→</span>
        <div class="nx-flow-step"><b>本地及专用解析 (dnsmasq :1053)</b><span>DHCP 主机名、本地记录、反向查询及指定域名策略</span></div>
      </div>
      <div class="nx-flow">
        <div class="nx-flow-step"><b>DNS 入口 (dnsdist :53)</b><span>普通公网解析</span></div>
        <span class="nx-flow-arr">→</span>
        <div class="nx-flow-step"><b>缓存与验证 (Unbound :5335)</b><span>DNS 缓存与可选 DNSSEC 校验</span></div>
        <span class="nx-flow-arr">→</span>
        <div class="nx-flow-step"><b>上游调度 (dnsdist :5354)</b><span>主备健康检查、UDP/TCP/DoT/DoH</span></div>
      </div>

      <el-card shadow="never" style="margin-bottom: 12px">
        <template #header><span>基础入口参数</span></template>
        <el-form label-width="190px" size="small" :disabled="readonly">
          <el-form-item label="本地域名后缀">
            <el-input v-model="cfg.dns.local_domain" placeholder="home.arpa" style="max-width: 280px" />
            <span class="hint">默认 home.arpa，避免使用 .local 冲突 mDNS</span>
          </el-form-item>
          <el-form-item label="LAN 监听地址（逗号分隔）">
            <el-input v-model="listenAddrsText" placeholder="10.10.10.1" style="max-width: 360px" />
            <span class="hint">严禁填写 0.0.0.0 或 ::，防止对外网开放递归解析（修改监听地址建议走 120 秒试生效）</span>
          </el-form-item>
          <el-form-item label="严格禁止明文降级">
            <el-switch v-model="cfg.dns.no_plaintext_fallback" />
            <span class="hint">上游加密解析不可达时保持明确失败，不自动回落明文 53</span>
          </el-form-item>
        </el-form>
      </el-card>

      <el-card shadow="never">
        <template #header>
          <div style="display: flex; justify-content: space-between; align-items: center">
            <span>各逻辑 LAN 服务入口与 DHCP / RA 下发摘要</span>
            <span class="hint" style="margin: 0">逐 LAN 下发在 DHCP 服务 / 管理，此处只读汇总</span>
          </div>
        </template>
        <el-table :data="cfg.lans" size="small" border empty-text="暂无 LAN 网络">
          <el-table-column prop="name" label="LAN" width="100" />
          <el-table-column label="网段" width="145"><template #default="{ row }"><span class="nx-mono">{{ row.cidr }}</span></template></el-table-column>
          <el-table-column label="入口监听状态" width="120">
            <template #default="{ row }">
              <StatusBadge
                :tone="(cfg.dns.listen_addrs || []).includes((row.cidr || '').split('/')[0]) ? 'ok' : 'neutral'"
                :label="(cfg.dns.listen_addrs || []).includes((row.cidr || '').split('/')[0]) ? '已绑定 :53' : '未单独监听'"
              />
            </template>
          </el-table-column>
          <el-table-column label="IPv4 DHCP DNS 下发">
            <template #default="{ row }">
              <span class="nx-mono">{{ (row.dhcp_dns_servers || []).length ? row.dhcp_dns_servers.join(', ') : `本机默认 (${(row.cidr || '').split('/')[0]})` }}</span>
            </template>
          </el-table-column>
          <el-table-column label="IPv6 RDNSS 下发">
            <template #default="{ row }">
              <span class="nx-mono">{{ (row.ipv6_dns_servers || []).length ? row.ipv6_dns_servers.join(', ') : '自动（路由器自身）' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="归属设置" width="140">
            <template #default>
              <el-button link type="primary" size="small" @click="emit('navigate', 'NET-05')">DHCP</el-button>
              <el-button link type="primary" size="small" @click="emit('navigate', 'NET-04')">IPv6</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- DNS-03 系统上游 DNS -->
    <template v-else-if="activeId === 'DNS-03' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>系统上游 DNS</h1>
          <div class="nx-pagehead-sub">配置系统主备上游（UDP/TCP/DoT/DoH 及可选 PaoPaoDNS 端点），健康状态来自当前运行进程的最近探测记录。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" plain @click="emit('navigate', 'DNS-07')">查询诊断</el-button>
          <el-button size="small" @click="reloadDNSHealth" :loading="dnsHealthLoading">刷新健康状态</el-button>
          <el-button size="small" :disabled="readonly" @click="openUpstreamDrawer(-1)">＋ 新增上游</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <div class="nx-toolbar" style="flex-wrap: wrap">
          <div style="display: flex; gap: 8px; align-items: center; flex-wrap: wrap">
            <span>当前上游方案</span>
            <el-select v-model="activeUpstreamGroup" :disabled="readonly" size="small" style="width: 170px">
              <el-option v-for="group in upstreamGroups" :key="group" :label="group === 'default' ? '默认方案' : group" :value="group" />
            </el-select>
            <el-button size="small" plain :disabled="readonly" @click="quickAddDotPreset('alidns-dot', '223.5.5.5', 'dns.alidns.com')">＋ 阿里 DoT</el-button>
            <el-button size="small" plain :disabled="readonly" @click="quickAddDotPreset('dnspod-dot', '1.12.12.12', 'dot.pub')">＋ 腾讯 DoT</el-button>
            <el-button size="small" plain :disabled="readonly" @click="quickAddDotPreset('cf-dot', '1.1.1.1', 'cloudflare-dns.com')">＋ Cloudflare DoT</el-button>
          </div>
          <span class="muted">故障切换仅在当前方案的授权上游之间执行。</span>
        </div>
        <el-table :data="cfg.dns.upstreams" size="small" border>
          <el-table-column label="启用" width="66">
            <template #default="{ row }">
              <el-switch :model-value="!row.disabled" :disabled="readonly" @change="(v: any) => { row.disabled = !v }" />
            </template>
          </el-table-column>
          <el-table-column prop="name" label="名称" width="135" />
          <el-table-column label="方案" width="100"><template #default="{ row }">{{ row.group || 'default' }}</template></el-table-column>
          <el-table-column label="服务器地址" width="160"><template #default="{ row }"><span class="nx-mono">{{ row.address }}</span></template></el-table-column>
          <el-table-column label="端口" width="76"><template #default="{ row }"><span class="nx-mono">{{ row.port }}</span></template></el-table-column>
          <el-table-column label="协议" width="120">
            <template #default="{ row }">
              <span class="nx-badge" :class="isEncryptedUpstream(row) ? 'ok' : 'warn'">{{ upstreamProtocol(row).toUpperCase() }}</span>
              <span v-if="(row.group || 'default') !== activeUpstreamGroup" class="muted"> 未选用</span>
              <span v-else-if="row.disabled" class="muted"> 已停用</span>
              <span v-else-if="cfg.dns.no_plaintext_fallback && !isEncryptedUpstream(row)" class="muted"> 严格策略排除</span>
            </template>
          </el-table-column>
          <el-table-column label="TLS 域名 / DoH URL" min-width="175"><template #default="{ row }"><span class="nx-mono">{{ row.doh_url || row.tls_name || '-' }}</span></template></el-table-column>
          <el-table-column label="优先级" width="90">
            <template #default="{ row, $index }"><span class="nx-badge" :class="row.is_primary ? 'info' : ''">{{ upstreamPriority($index) }} · {{ row.is_primary ? '主用' : '备用' }}</span></template>
          </el-table-column>
          <el-table-column label="最近探测" width="100">
            <template #default="{ row }">{{ upstreamHealth(row) }}</template>
          </el-table-column>
          <el-table-column label="操作" width="215" fixed="right">
            <template #default="{ $index, row }">
              <el-button size="small" link :disabled="readonly || $index === 0" @click="moveUpstream($index, -1)">上移</el-button>
              <el-button size="small" link :disabled="readonly || $index === cfg.dns.upstreams.length - 1" @click="moveUpstream($index, 1)">下移</el-button>
              <el-button size="small" link type="primary" :disabled="readonly" @click="openUpstreamDrawer($index)">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly || cfg.dns.upstreams.length <= 1" @click="removeUpstream($index, row.name)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- DNS-05 本地 DNS -->
    <template v-else-if="activeId === 'DNS-05' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>本地 DNS</h1>
          <div class="nx-pagehead-sub">管理内网 A / AAAA / CNAME 本地静态记录与 Split DNS；私有域查询仅在本地响应，不向上游泄露。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" :disabled="readonly" @click="openLocalDnsDrawer(-1)">＋ 新增记录</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </div>

      <div class="nx-notice-bar info" style="margin-bottom: 12px">
        <span>ⓘ</span>
        <div>当前本地域：<b class="nx-mono">{{ cfg.dns.local_domain || 'home.arpa' }}</b> · 同名支持多条 A/AAAA 记录，CNAME 与同主机名 A/AAAA 互斥；Split DNS 仅改变解析结果，不绕过安全 ACL。</div>
      </div>

      <el-card shadow="never">
        <div class="nx-toolbar">
          <div style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-select v-model="localDnsTypeFilter" size="small" style="width: 115px">
              <el-option label="全部类型" value="all" />
              <el-option label="A (IPv4)" value="A" />
              <el-option label="AAAA (IPv6)" value="AAAA" />
              <el-option label="CNAME" value="CNAME" />
            </el-select>
            <el-input v-model="localDnsSearch" size="small" placeholder="搜索域名或目标地址" clearable style="width: 240px" />
          </div>
          <span class="muted">共 {{ filteredLocalRecords.length }} / {{ (cfg.dns.local_records || []).length }} 条本地记录</span>
        </div>
        <el-table :data="filteredLocalRecords" size="small" border empty-text="暂无本地 DNS 记录">
          <el-table-column label="域名"><template #default="{ row }"><span class="nx-mono">{{ row.name }}</span></template></el-table-column>
          <el-table-column label="记录类型" width="100"><template #default="{ row }"><span class="nx-badge info">{{ row.type || 'A' }}</span></template></el-table-column>
          <el-table-column label="解析目标"><template #default="{ row }"><span class="nx-mono">{{ row.value }}</span></template></el-table-column>
          <el-table-column label="操作" width="175" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link :disabled="readonly" @click="copyLocalDns((cfg.dns.local_records || []).indexOf(row))">复制</el-button>
              <el-button size="small" link type="primary" :disabled="readonly" @click="openLocalDnsDrawer((cfg.dns.local_records || []).indexOf(row))">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="removeLocalDns((cfg.dns.local_records || []).indexOf(row), row.name)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- WAN 滑出编辑抽屉 -->
    <el-drawer v-model="wanDrawerOpen" :title="wanEditIdx < 0 ? '新增 WAN 线路' : `编辑 ${wanDraft.name}`" size="min(540px, 100vw)">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="线路名称"><el-input v-model="wanDraft.name" placeholder="wan1" /></el-form-item>
        <el-form-item label="绑定物理网口 / Tagged VLAN（明确占用状态，禁止与 LAN 冲突）">
          <el-select v-model="wanDraft.interface" filterable style="width: 100%">
            <el-option-group label="物理网口">
              <el-option
                v-for="p in physicalIfaces"
                :key="p.name"
                :label="`${p.name} · ${formatNicSpeed(p)}${ifaceRole(p.name) ? ' · 已绑 ' + ifaceRole(p.name) : ' · 空闲'}`"
                :value="p.name"
                :disabled="(cfg?.vlans || []).some((v) => !v.disabled && v.parent_iface === p.name)"
              />
            </el-option-group>
            <el-option-group label="已配置的带标签 VLAN"><el-option v-for="v in wanVlanOptions" :key="v.value" :label="v.label" :value="v.value" /></el-option-group>
            <el-option v-if="wanDraft.interface && !physicalNames.includes(wanDraft.interface) && !wanVlanOptions.some((v) => v.value === wanDraft.interface)" :label="wanDraft.interface + '（当前配置，需核查）'" :value="wanDraft.interface" />
          </el-select>
        </el-form-item>
        <el-form-item label="接入模式">
          <el-select v-model="wanDraft.mode" style="width: 100%" @change="wanDraft.mode === 'static' && (wanDraft.enable_ipv6_pd = false)">
            <el-option label="DHCP（自动获取，默认）" value="dhcp" />
            <el-option label="PPPoE 拨号" value="pppoe" />
            <el-option label="静态 IPv4" value="static" />
          </el-select>
        </el-form-item>
        <template v-if="wanDraft.mode === 'pppoe'">
          <el-form-item label="PPPoE 拨号账号"><el-input v-model="wanDraft.pppoe_user" /></el-form-item>
          <el-form-item label="PPPoE 拨号密码（保持 ***REDACTED*** 不修改原密码）"><el-input v-model="wanDraft.pppoe_pass" type="password" show-password /></el-form-item>
          <el-form-item label="服务名（可选）"><el-input v-model="wanDraft.pppoe_service" /></el-form-item>
        </template>
        <template v-if="wanDraft.mode === 'static'">
          <el-form-item label="静态 IPv4 / CIDR"><el-input v-model="wanDraft.static_cidr" placeholder="203.0.113.2/24" /></el-form-item>
          <el-form-item label="默认网关"><el-input v-model="wanDraft.gateway" placeholder="203.0.113.1" /></el-form-item>
          <div class="muted" style="margin-bottom: 10px">系统上游 DNS 由「DNS 设置 → 上游服务器」统一管理，避免重复策略。</div>
        </template>
        <el-form-item label="启用 IPv6 DHCPv6-PD（详细前缀/RA 在 管理）">
          <el-switch v-model="wanDraft.enable_ipv6_pd" :disabled="wanDraft.mode === 'static'" />
          <span class="muted" style="margin-left: 8px">{{ wanDraft.mode === 'static' ? '静态 IPv4 模式不支持 DHCPv6-PD' : '默认原生双栈零 NAT66' }}</span>
        </el-form-item>
        <el-row :gutter="12">
          <el-col :span="12"><el-form-item label="MTU（576–1500，PPPoE ≤ 1492）"><el-input-number v-model="wanDraft.mtu" :min="576" :max="1500" style="width: 100%" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="MSS Clamp（0 为自动）"><el-input-number v-model="wanDraft.mss_clamp" :min="0" :max="1460" style="width: 100%" /></el-form-item></el-col>
        </el-row>
        <el-form-item label="策略路由表 ID（101–250，各 WAN 唯一）"><el-input-number v-model="wanDraft.route_table" :min="101" :max="250" style="width: 100%" /></el-form-item>
        <el-form-item label="光猫管理地址（可选，原生直连不入代理，禁止与 LAN/WAN 冲突）">
          <el-input v-model="wanDraft.modem_mgmt_cidr" placeholder="例如 192.168.1.1 或 192.168.1.2/24" />
          <div class="nx-field-hint">支持填单个光猫 IPv4 地址（如 192.168.1.1，系统自动在 WAN 口分配同网段 .254/24 本地源地址）或直接填 WAN 侧本地管理 CIDR（如 192.168.1.2/24）。</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="wanDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveWanDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- LAN 滑出编辑抽屉 -->
    <el-drawer v-model="lanDrawerOpen" :title="lanEditIdx < 0 ? '新增 LAN 内网' : `编辑 ${formatLogicalName(lanDraft.name)}`" size="min(540px, 100vw)">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-row :gutter="12">
          <el-col :span="12"><el-form-item label="逻辑接口名称"><el-input v-model="lanDraft.name" placeholder="lan1" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="Linux 网桥名"><el-input v-model="lanDraft.bridge_name" :disabled="lanEditIdx >= 0" placeholder="br_lan1" /></el-form-item></el-col>
        </el-row>
        <el-form-item label="主 IPv4 地址 / 掩码（CIDR）"><el-input v-model="lanDraft.cidr" placeholder="10.10.10.1/24" /></el-form-item>
        <el-form-item label="扩展 IP 网段（可选，逗号或换行分隔；同二层广播域，不自动隔离或建 DHCP 池）">
          <el-input v-model="lanExtraCidrsText" type="textarea" :rows="2" placeholder="如：10.10.11.1/24, fd00:10::1/64" />
        </el-form-item>
        <el-form-item label="绑定与桥接物理网口（可多选；仅显示物理网卡及当前占用状态）">
          <el-select v-model="lanDraft.members" multiple filterable style="width: 100%" placeholder="选择要绑定/桥接的物理网卡">
            <el-option
              v-for="p in physicalIfaces"
              :key="p.name"
              :label="`${p.name} (${p.mac || '未知MAC'}) · ${formatNicSpeed(p)}${ifaceRole(p.name) ? ' · ' + ifaceRole(p.name) : ' · 空闲'}`"
              :value="p.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="标记为管理网口（防锁死，至少保留一个）"><el-switch v-model="lanDraft.is_management" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="lanDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveLanDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- DHCP 地址池抽屉 -->
    <el-drawer v-model="dhcpPoolDrawerOpen" :title="`编辑 ${dhcpPoolDraft.name} DHCP 地址池`" size="min(500px, 100vw)">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="启用 DHCP 服务"><el-switch v-model="dhcpPoolDraft.dhcp_enabled" /></el-form-item>
        <el-form-item label="起始地址"><el-input v-model="dhcpPoolDraft.dhcp_start" placeholder="10.10.10.100" /></el-form-item>
        <el-form-item label="结束地址"><el-input v-model="dhcpPoolDraft.dhcp_end" placeholder="10.10.10.199" /></el-form-item>
        <el-form-item label="默认租期"><DhcpLeaseEditor v-model="dhcpPoolDraft.dhcp_lease_time" /></el-form-item>
        <el-form-item label="主池名称"><el-input v-model="primaryDraft.name" /></el-form-item>
        <el-form-item label="主池启用"><el-switch :model-value="!primaryDraft.disabled" @update:model-value="primaryDraft.disabled = !$event" /></el-form-item>
        <el-form-item label="主池备注"><el-input v-model="primaryDraft.remark" /></el-form-item>
        <el-form-item label="主池网关（空为自动）"><el-input v-model="primaryDraft.gateway" /></el-form-item>
        <el-form-item label="主池独立 DNS（空为继承 LAN）"><el-input :model-value="(primaryDraft.dns_servers || []).join(', ')" @change="primaryDraft.dns_servers = splitDNSAddresses($event)" /></el-form-item>
        <el-form-item label="排除地址（单个或 起始-结束，逗号分隔）"><el-input v-model="dhcpExclusionsDraft" type="textarea" /></el-form-item>
        <el-form-item label="主池高级参数"><DhcpOptionsEditor v-model="primaryDraft.options" /></el-form-item>
        <div style="display:flex;gap:8px;margin:8px 0">
          <el-button size="small" :disabled="!dhcpPoolDraft.dhcp_start || !dhcpPoolDraft.dhcp_end" @click="copyPrimaryPool">复制主池为额外池</el-button>
          <el-button size="small" type="danger" :disabled="!dhcpPoolDraft.dhcp_start && !dhcpPoolDraft.dhcp_end" @click="clearPrimaryPool">删除主池</el-button>
        </div>
        <el-form-item v-if="dhcpPoolDraft.dhcp_options?.length" label="历史高级参数（只读）"><div class="muted">{{ dhcpPoolDraft.dhcp_options.join('；') }}</div></el-form-item>
        <el-divider>额外地址池</el-divider>
        <div v-for="(pool,idx) in extraPoolsDraft" :key="idx" style="border:1px solid var(--el-border-color);padding:10px;margin-bottom:10px">
          <el-form-item label="池名称"><el-input v-model="pool.name" /></el-form-item>
          <el-form-item label="启用"><el-switch :model-value="!pool.disabled" @update:model-value="pool.disabled = !$event" /></el-form-item>
          <el-form-item label="起始地址"><el-input v-model="pool.start" /></el-form-item>
          <el-form-item label="结束地址"><el-input v-model="pool.end" /></el-form-item>
          <el-form-item label="租期"><DhcpLeaseEditor v-model="pool.lease_time" /></el-form-item>
          <el-form-item label="网关（空为自动）"><el-input v-model="pool.gateway" /></el-form-item>
          <el-form-item label="DNS（空为继承 LAN）"><el-input :model-value="(pool.dns_servers || []).join(', ')" @change="pool.dns_servers = splitDNSAddresses($event)" /></el-form-item>
          <el-form-item label="备注"><el-input v-model="pool.remark" /></el-form-item>
          <DhcpOptionsEditor v-model="pool.options" />
          <el-button size="small" @click="extraPoolsDraft.splice(idx+1,0,JSON.parse(JSON.stringify(pool)))">复制</el-button>
          <el-button size="small" type="danger" @click="removeExtraPool(idx)">删除</el-button>
        </div>
        <el-button @click="extraPoolsDraft.push({ start:'', end:'', name:'地址池 '+(extraPoolsDraft.length+1) })">新增地址池</el-button>
        <el-form-item label="IPv4 DNS（留空自动）"><el-input v-model="dhcpDNSDraft" placeholder="10.10.20.1, 10.10.20.2" /></el-form-item>
        <el-form-item label="IPv6 DNS / RDNSS（留空自动）"><el-input v-model="rdnssDraft" placeholder="fd00::53, fd00::54" /></el-form-item>
        <div class="muted">多个地址使用逗号分隔。同一广播域有多个池时，dnsmasq 根据实际可用范围选择地址，不保证按物理端口分配。直接下发自建 DNS 需保证地址可达及 ACL 允许，客户端自行决定使用顺序。</div>
      </el-form>
      <template #footer>
        <el-button @click="dhcpPoolDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveDhcpPoolDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- DHCP 静态保留抽屉 -->
    <el-drawer v-model="staticLeaseDrawerOpen" :title="staticLeaseEditIdx < 0 ? '新增静态 IP 保留' : '编辑静态 IP 保留'" size="min(500px, 100vw)">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="引用已有终端档案"><el-select clearable :model-value="undefined" placeholder="按 MAC 预填（可选）" @change="prefillDhcpDevice"><el-option v-for="device in (cfg?.objects?.devices || []).filter(d=>d.mac)" :key="device.name" :label="device.name+' '+device.mac" :value="device.name" /></el-select></el-form-item>
        <el-form-item label="设备 MAC 地址"><el-input v-model="staticLeaseDraft.mac" placeholder="aa:bb:cc:dd:ee:ff" /></el-form-item>
        <el-form-item label="分配固定 IP"><el-input v-model="staticLeaseDraft.ip" placeholder="10.10.10.50" /></el-form-item>
        <el-form-item label="主机名（可选）"><el-input v-model="staticLeaseDraft.hostname" placeholder="nas" /></el-form-item>
        <el-form-item label="名称"><el-input v-model="staticLeaseDraft.name" /></el-form-item>
        <el-form-item label="启用"><el-switch :model-value="!staticLeaseDraft.disabled" @update:model-value="staticLeaseDraft.disabled = !$event" /></el-form-item>
        <el-form-item label="备注"><el-input v-model="staticLeaseDraft.remark" /></el-form-item>
        <el-form-item label="客户端标识（可选，十六进制）"><el-input v-model="staticLeaseDraft.client_id" /></el-form-item>
        <el-form-item label="独立网关（空为继承）"><el-input v-model="staticLeaseDraft.gateway" /></el-form-item>
        <el-form-item label="独立 DNS（空为继承）"><el-input :model-value="(staticLeaseDraft.dns_servers || []).join(', ')" @change="staticLeaseDraft.dns_servers = splitDNSAddresses($event)" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="staticLeaseDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveStaticLeaseDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- NAT 规则抽屉 -->
    <el-drawer v-model="natDrawerOpen" :title="natEditIdx < 0 ? '新增自定义 NAT 规则' : '编辑自定义 NAT 规则'" size="min(500px, 100vw)">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="规则名称"><el-input v-model="natDraft.name" /></el-form-item>
        <el-form-item label="源网段 CIDR"><el-input v-model="natDraft.src_cidr" placeholder="10.10.10.0/24" /></el-form-item>
        <el-form-item label="出站 WAN"><el-input v-model="natDraft.out_wan" placeholder="wan1" /></el-form-item>
        <el-form-item label="NAT 动作">
          <el-select v-model="natDraft.action" style="width: 100%">
            <el-option label="exempt（豁免 NAT）" value="exempt" />
            <el-option label="snat（指定源 IP）" value="snat" />
            <el-option label="masquerade（动态伪装）" value="masquerade" />
          </el-select>
        </el-form-item>
        <el-form-item label="SNAT 目标 IP" v-if="natDraft.action === 'snat'"><el-input v-model="natDraft.snat_ip" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="natDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveNatDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- 上游 DNS 抽屉 -->
    <el-drawer v-model="upstreamDrawerOpen" :title="upstreamEditIdx < 0 ? '新增上游 DNS' : '编辑上游 DNS'" size="min(500px, 100vw)">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="名称"><el-input v-model="upstreamDraft.name" /></el-form-item>
        <el-form-item label="所属方案"><el-input v-model="upstreamDraft.group" placeholder="default 或自定义方案名称" /></el-form-item>
        <el-form-item label="服务来源">
          <el-select v-model="upstreamDraft.service" @change="changeUpstreamService">
            <el-option label="自定义上游" value="" />
            <el-option label="PaoPaoDNS（独立端点）" value="paopaodns" />
          </el-select>
        </el-form-item>
        <el-form-item label="协议类型"><el-select v-model="upstreamDraft.protocol" @change="changeUpstreamProtocol">
          <el-option label="UDP（支持 TCP 回退）" value="udp" />
          <el-option label="TCP" value="tcp" />
          <el-option label="DoT" value="dot" />
          <el-option label="DoH" value="doh" />
        </el-select></el-form-item>
        <el-form-item :label="upstreamDraft.protocol === 'doh' ? 'Bootstrap IP（实际服务器地址）' : '服务器 IP'"><el-input v-model="upstreamDraft.address" placeholder="1.1.1.1" /></el-form-item>
        <el-form-item label="端口"><el-input-number v-model="upstreamDraft.port" :min="1" :max="65535" style="width: 100%" /></el-form-item>
        <el-form-item label="TLS 验证域名" v-if="upstreamDraft.protocol === 'dot'"><el-input v-model="upstreamDraft.tls_name" placeholder="one.one.one.one" /></el-form-item>
        <el-form-item label="DoH URL" v-if="upstreamDraft.protocol === 'doh'"><el-input v-model="upstreamDraft.doh_url" placeholder="https://dns.quad9.net/dns-query" /></el-form-item>
        <div v-if="upstreamDraft.service === 'paopaodns'" class="muted">填写已安装或自建服务的可达端点，安装或停用组件不会自动修改系统 DNS。普通 DNS 端点受禁止明文策略约束。</div>
        <el-form-item label="设为主用上游"><el-switch v-model="upstreamDraft.is_primary" /></el-form-item>
        <el-form-item label="停用此上游"><el-switch v-model="upstreamDraft.disabled" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="upstreamDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveUpstreamDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- 本地 DNS 记录抽屉 -->
    <el-drawer v-model="localDnsDrawerOpen" :title="localDnsEditIdx < 0 ? '新增本地 DNS 记录' : '编辑本地 DNS 记录'" size="min(500px, 100vw)">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="域名"><el-input v-model="localDnsDraft.name" placeholder="router.home.arpa" /></el-form-item>
        <el-form-item label="记录类型">
          <el-select v-model="localDnsDraft.type" style="width: 100%">
            <el-option label="A (IPv4)" value="A" />
            <el-option label="AAAA (IPv6)" value="AAAA" />
            <el-option label="CNAME" value="CNAME" />
          </el-select>
        </el-form-item>
        <el-form-item label="解析目标值"><el-input v-model="localDnsDraft.value" placeholder="10.10.10.1" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="localDnsDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveLocalDnsDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- 120s 试生效倒计时确认弹窗（公共组件 C28） -->
    <el-card v-if="!cfg && !loadErr && activeId !== 'NET-01'" shadow="never">
      <div style="padding: 24px 12px; text-align: center; color: var(--nx-muted); font-size: 13px">
        系统基础网络配置尚未初始化，请先完成首次初始化向导或刷新重试。
        <div style="margin-top: 12px"><el-button size="small" @click="reloadAll">刷新</el-button></div>
      </div>
    </el-card>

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
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest, createSubmitLock, formatErrorMessage } from './api'
import { useFormDirty, usePagination } from './composables'
import DhcpOptionsEditor from './DhcpOptionsEditor.vue'
import DhcpLeaseEditor from './DhcpLeaseEditor.vue'
import type { DHCPPool, DHCPPoolSettings } from './types'
import { confirmDanger } from './confirm'
import { notifyError, notifySuccess, notifyWarning } from './notify'
import StatusBadge from './StatusBadge.vue'
import TrialConfirmDialog from './TrialConfirmDialog.vue'
import { formatLocalDateTime } from './time'
import { formatLanPortSummary, formatLogicalName, formatNicSpeed, isPhysicalInterface } from './nic'
import type {
  BaseConfig,
  DHCPLease,
  DHCPStaticLease,
  InterfaceSnapshot,
  LANConfig,
  LocalDNSRecord,
  NATRule,
  UpstreamDNS,
  WANConfig,
} from './types'

const props = defineProps<{
  activeId: string
  readonly: boolean
}>()
const emit = defineEmits<{ (e: 'navigate', id: string): void }>()

const loading = ref(false)
const saving = ref(false)
const loadErr = ref('')
const submitLock = createSubmitLock()
const cfg = ref<BaseConfig | null>(null)
const pageDirty = useFormDirty('base-routing-page', cfg)
const interfaces = ref<InterfaceSnapshot[]>([])
const leases = ref<DHCPLease[]>([])
const leaseErr = ref('')
const dhcpPoolSearch = ref('')
const poolLanFilter = ref('')
const filteredDhcpLans = computed(() => (cfg.value?.lans || []).filter(l=>(!poolLanFilter.value || l.name===poolLanFilter.value)&&(!dhcpPoolSearch.value || JSON.stringify([l.name,l.cidr,l.extra_cidrs,dhcpRows(l)]).toLowerCase().includes(dhcpPoolSearch.value.toLowerCase()))))
const dhcpPoolPager = usePagination(filteredDhcpLans,20)
const leaseLanFilter = ref('')
const leaseStatusFilter = ref('')
const dhcpService = ref('')
const dhcpServiceTone = computed<'success' | 'warning' | 'error'>(() => {
  if (dhcpService.value.includes('ActiveState=active')) return 'success'
  if (dhcpService.value.includes('ActiveState=failed')) return 'error'
  return 'warning'
})
const dhcpServiceLabel = computed(() => {
  const s = dhcpService.value
  if (!s) return 'DHCP 服务运行状态检测中'
  if (s.includes('ActiveState=active')) return 'DHCP 服务运行正常'
  if (s.includes('ActiveState=failed')) return 'DHCP 服务运行异常，请检查配置或尝试重启服务'
  if (s.includes('ActiveState=inactive') || s.includes('SubState=dead')) return 'DHCP 服务已停止'
  return 'DHCP 服务运行状态待确认'
})
const dhcpSample = ref('')
const dhcpPoolStatus = ref<{lan:string;start:string;end:string;total:number;reserved:number;used:number;available:number;state:string}[]>([])
const dhcpRestarting = ref(false)
const primaryDraft = ref<DHCPPoolSettings>({})
const extraPoolsDraft = ref<DHCPPool[]>([])
const dhcpExclusionsDraft = ref('')
const dhcpImportOpen = ref(false)
const dhcpImportText = ref('')
const dhcpImportError = ref('')
function exportDhcp() {
  const lan=currentDhcpLan.value
  if(!lan)return
  const pools=[...(lan.dhcp_pools || [])]
  if(lan.dhcp_start && lan.dhcp_end)pools.unshift({...lan.dhcp_primary,start:lan.dhcp_start,end:lan.dhcp_end,lease_time:lan.dhcp_lease_time})
  const data={format:'nexvia-dhcp-v1',lan:lan.name,pools,static_leases:lan.static_leases || []}
  const url=URL.createObjectURL(new Blob([JSON.stringify(data,null,2)],{type:'application/json'}))
  const a=document.createElement('a')
  a.href=url;a.download='nexvia-dhcp-'+lan.name+'.json';a.click();URL.revokeObjectURL(url)
}
async function importDhcp(){
  const lan=currentDhcpLan.value
  if(!lan)return
  dhcpImportError.value=''
  try{
    const data=JSON.parse(dhcpImportText.value)
    if(data.format!=='nexvia-dhcp-v1'||!Array.isArray(data.pools)||!Array.isArray(data.static_leases)||data.pools.length+data.static_leases.length>1000)throw Error('格式不正确或超过 1000 条')
    const pools=[...(lan.dhcp_pools || [])]
    const statics=[...(lan.static_leases || [])]
    const ipNumber=(ip:string)=>{if(!/^\d{1,3}(\.\d{1,3}){3}$/.test(ip)||ip.split('.').some(n=>Number(n)>255))throw Error('IPv4 格式错误');return ip.split('.').reduce((n,v)=>n*256+Number(v),0)}
    for(const [i,p] of data.pools.entries()){
      const a=ipNumber(p.start),b=ipNumber(p.end)
      const all=[...pools,...(lan.dhcp_start&&lan.dhcp_end?[{start:lan.dhcp_start,end:lan.dhcp_end}]:[])]
      if(a>b||all.some(r=>a<=ipNumber(r.end)&&b>=ipNumber(r.start)))throw Error('地址池第 '+(i+1)+' 条重叠或范围错误')
      pools.push(p)
    }
    for(const [i,r] of data.static_leases.entries()){
      ipNumber(r.ip)
      if(typeof r.mac!=='string'||!/^([0-9a-f]{2}:){5}[0-9a-f]{2}$/i.test(r.mac)||statics.some(s=>s.ip===r.ip||s.mac.toLowerCase()===r.mac.toLowerCase()))throw Error('静态分配第 '+(i+1)+' 条 MAC 或 IP 冲突')
      statics.push(r)
    }
    if(!await confirmDanger({title:'确认追加 DHCP 草稿',message:'LAN '+lan.name+'：新增 '+data.pools.length+' 个地址池及 '+data.static_leases.length+' 条静态分配。',confirmText:'追加草稿'}))return
    lan.dhcp_pools=pools;lan.static_leases=statics
    pageDirty.markDirty();dhcpImportOpen.value=false
  }catch(e:any){dhcpImportError.value=e?.message || '导入失败'}
}
function staticLeaseRuntime(row:DHCPStaticLease){
  if(leaseErr.value || !dhcpSample.value)return '未知'
  const current=leases.value.find(l=>l.ip===row.ip && l.mac.toLowerCase()===row.mac.toLowerCase() && l.lan===currentDhcpLan.value?.name)
  return current ? (current.status==='expired'?'已过期':current.status==='static'?'固定租约有效':'动态租约有效') : '未发现租约'
}
function dhcpMacEntries(lan:LANConfig){
  return [...(lan.dhcp_mac_allow || []).map(mac=>({type:'允许',mac})),...(lan.dhcp_mac_deny || []).map(mac=>({type:'拒绝',mac}))].map(row=>{
    const matches=(cfg.value?.objects?.devices || []).filter(d=>d.mac?.toLowerCase()===row.mac.toLowerCase())
    return {...row,device:matches.length===1?matches[0].name:'—',remark:matches.length===1?matches[0].remark||'':'—'}
  })
}
function copyPrimaryPool(){
  extraPoolsDraft.value.push({...JSON.parse(JSON.stringify(primaryDraft.value)),start:dhcpPoolDraft.dhcp_start||'',end:dhcpPoolDraft.dhcp_end||'',lease_time:dhcpPoolDraft.dhcp_lease_time})
}
async function clearPrimaryPool(){
  if(!await confirmDanger({title:'删除主地址池',message:'现有已发租约仍可能有效。确认后仅写入草稿，静态保留配置继续独立维护。',confirmText:'删除主池草稿'}))return
  dhcpPoolDraft.dhcp_start='';dhcpPoolDraft.dhcp_end='';primaryDraft.value={}
}
async function removeExtraPool(index:number){
  if(await confirmDanger({title:'删除额外地址池',message:'现有已发租约仍可能有效。确认后仅修改草稿。',confirmText:'删除地址池草稿'}))extraPoolsDraft.value.splice(index,1)
}
function dhcpDeviceName(mac:string) {
  const matches=(cfg.value?.objects?.devices || []).filter(d=>d.mac?.toLowerCase()===mac.toLowerCase())
  return matches.length===1 ? matches[0].name : '—'
}
function prefillDhcpDevice(name:string){
  const device=cfg.value?.objects?.devices?.find(d=>d.name===name)
  if(device?.mac){staticLeaseDraft.mac=device.mac;staticLeaseDraft.name=device.name;if(device.ip)staticLeaseDraft.ip=device.ip}
}
async function addDhcpNeighbor(row:DHCPStaticLease){
  const lan=currentDhcpLan.value
  if(!cfg.value || !lan)return
  const list=cfg.value.security.static_neighbors || []
  if(list.some(n=>n.interface===lan.bridge_name && n.ip===row.ip)){ notifyError('已有邻居绑定','请在静态 ARP/NDP 页面确认现有记录');return }
  if(!await confirmDanger({title:'新增静态 ARP',message:'为 '+row.ip+' 添加 '+row.mac+' 静态邻居记录，需保存应用。此操作可能影响地址冲突恢复，也不能替代访问控制。',confirmText:'确认写入草稿'}))return
  cfg.value.security.static_neighbors=[...list,{interface:lan.bridge_name,ip:row.ip,mac:row.mac,remark:row.remark || ''}]
  pageDirty.markDirty()
}
function dhcpRows(lan: LANConfig) {
  const pools = [{...lan.dhcp_primary,start:lan.dhcp_start || '',end:lan.dhcp_end || '',lease_time:lan.dhcp_lease_time},...(lan.dhcp_pools || [])]
  return pools.filter(p=>p.start || p.end).map((p,i)=>({
    name:p.name || (i === 0 ? '主池' : '额外池 '+i),range:p.start+' ~ '+p.end,
    subnet:dhcpSubnetDisplay(lan,p.start,p.gateway),
    dns:p.dns_servers?.length ? p.dns_servers.join(', ') : (lan.dhcp_dns_servers?.length || legacyDHCPDNS(lan).length) ? dhcpDNSDisplay(lan) : ([lan.cidr,...(lan.extra_cidrs || [])].find(c=>inSubnet(p.start,c))?.split('/')[0] || '未知')+'（自动）',
    state:lan.dhcp_enabled && !p.disabled ? '启用' : '停用',lease:p.lease_time || lan.dhcp_lease_time || '12h',
    capacity:dhcpPoolStatus.value.filter(r=>r.lan===lan.name&&r.start===p.start&&r.end===p.end).map(r=>[r.total,r.reserved,r.used,r.available].join('/')).join('') || '未知',
    runtime:dhcpPoolStatus.value.filter(r=>r.lan===lan.name&&r.start===p.start&&r.end===p.end).map(r=>(({running:'服务运行',disabled:'停用',exhausted:'已耗尽',unknown_or_failed:'未知/异常'} as Record<string,string>)[r.state]||'未知')).join('') || '未知',
  }))
}
function dhcpSubnetDisplay(lan:LANConfig,ip:string,gateway?:string){
  const subnet=[lan.cidr,...(lan.extra_cidrs || [])].find(c=>inSubnet(ip,c))
  if(!subnet)return '未知'
  const [router,bits]=subnet.split('/')
  const mask=(0xffffffff << (32-Number(bits)))>>>0
  const dotted=[24,16,8,0].map(shift=>(mask>>>shift)&255).join('.')
  const bcast=router.split('.').map((v,i)=>String(Number(v)|(255-Number(dotted.split('.')[i])))).join('.')
  return subnet+' · '+dotted+' · 广播 '+bcast+' · 网关 '+(gateway||router)
}
function inSubnet(addr:string,cidr:string) {
  const number=(a:string)=>a.split('.').reduce((n,v)=>(n*256+Number(v))>>>0,0)
  const [base,bits]=cidr.split('/')
  const divisor=2**(32-Number(bits))
  return addr.split('.').length===4 && Math.floor(number(addr)/divisor)===Math.floor(number(base)/divisor)
}
async function restartDHCP() {
  if (!await confirmDanger({title:'重启 DHCP 服务',message:'仅重启已应用的 dnsmasq 服务，期间 DHCP 和本地 DNS 可能短暂不可用。草稿不会被应用。',confirmText:'确认重启'})) return
  dhcpRestarting.value=true
  try {
    await apiRequest('/api/v1/network/dhcp/restart',{method:'POST',body:JSON.stringify({})})
    notifySuccess('DHCP 服务已重启')
  } catch(e:any) { notifyError('DHCP 重启失败',e?.message || '未知错误') }
  finally { dhcpRestarting.value=false; await loadLeases() }
}
function changeDhcpAccess(mode:string) {
  const lan=currentDhcpLan.value
  if(!lan)return
  lan.dhcp_access_mode=mode
  if(mode==='allow')lan.dhcp_mac_deny=[]
  if(mode==='deny')lan.dhcp_mac_allow=[]
  pageDirty.markDirty()
}
function updateDhcpMac(kind:string,value:string) {
  const lan=currentDhcpLan.value
  if(!lan)return
  if(kind==='allow')lan.dhcp_mac_allow=splitDNSAddresses(value)
  else lan.dhcp_mac_deny=splitDNSAddresses(value)
  pageDirty.markDirty()
}
function leaseToStatic(row:DHCPLease) {
  const idx=cfg.value?.lans.findIndex(l=>l.name===row.lan) ?? -1
  if(idx<0)return
  selectedDhcpLanIdx.value=idx
  dhcpTab.value='static'
  openStaticLeaseDrawer(-1)
  Object.assign(staticLeaseDraft,{mac:row.mac,ip:row.ip,hostname:row.hostname==='*'?'':row.hostname})
}
async function leaseToAllow(row:DHCPLease) {
  const idx=cfg.value?.lans.findIndex(l=>l.name===row.lan) ?? -1
  if(idx<0 || !await confirmDanger({title:'加入 DHCP 允许名单',message:'将切换到白名单模式，名单外的客户端无法取得新租约。请检查当前管理终端。',confirmText:'写入草稿'}))return
  selectedDhcpLanIdx.value=idx;dhcpTab.value='advanced';changeDhcpAccess('allow')
  const lan=currentDhcpLan.value
  if(lan)lan.dhcp_mac_allow=[...new Set([...(lan.dhcp_mac_allow || []),row.mac])]
}
async function leaseToDeny(row:DHCPLease) {
  const idx=cfg.value?.lans.findIndex(l=>l.name===row.lan) ?? -1
  if(idx<0 || !await confirmDanger({title:'加入 DHCP 拒绝名单',message:'拒绝该客户端后续 DHCP 地址分配，现有网络连接可能仍有效。',confirmText:'写入草稿'}))return
  selectedDhcpLanIdx.value=idx
  dhcpTab.value='advanced'
  changeDhcpAccess('deny')
  const lan=currentDhcpLan.value
  if(lan)lan.dhcp_mac_deny=[...new Set([...(lan.dhcp_mac_deny || []),row.mac])]
}
type DNSUpstreamHealth = { name: string; address: string; protocol: string; status: string }
const dnsUpstreamHealth = ref<DNSUpstreamHealth[]>([])
const dnsHealthLoading = ref(false)

// Tabs & Search
const net01Tab = ref('physical')
const dhcpTab = ref('pools')
const natTab = ref('basic')
const wanSearch = ref('')
const wanModeFilter = ref('')
const lanSearch = ref('')
const leaseSearch = ref('')
const localDnsSearch = ref('')
const localDnsTypeFilter = ref('all')
const selectedDhcpLanIdx = ref(0)
const runtimeSampledAt = ref('')
const lastLocateMsg = ref('')
const lastLocateSupported = ref(true)
const lanExtraCidrsText = ref('')

// Drawers
const wanDrawerOpen = ref(false)
const wanEditIdx = ref(-1)
const wanDraft = reactive<WANConfig>({
  name: 'wan1',
  interface: 'enp1s0',
  mode: 'dhcp',
  mtu: 1500,
  mss_clamp: 1452,
  route_table: 201,
  enable_ipv6_pd: false,
})

const lanDrawerOpen = ref(false)
const lanEditIdx = ref(-1)
const lanDraft = reactive<LANConfig>({
  name: 'lan1',
  bridge_name: 'br_lan1',
  members: [],
  cidr: '10.10.10.1/24',
  is_management: false,
})

const dhcpPoolDrawerOpen = ref(false)
const dhcpPoolEditIdx = ref(0)
const dhcpDNSDraft = ref('')
const rdnssDraft = ref('')
const dhcpPoolDraft = reactive<LANConfig>({
  name: 'lan1',
  bridge_name: 'br_lan1',
  members: [],
  cidr: '10.10.10.1/24',
  dhcp_enabled: true,
  dhcp_start: '10.10.10.100',
  dhcp_end: '10.10.10.199',
  dhcp_lease_time: '12h',
  is_management: true,
})

const staticLeaseDrawerOpen = ref(false)
const staticLeaseEditIdx = ref(-1)
const staticLeaseDraft = reactive<DHCPStaticLease>({ mac: '', ip: '', hostname: '' })

const natDrawerOpen = ref(false)
const natEditIdx = ref(-1)
const natDraft = reactive<NATRule>({ name: 'nat-1', src_cidr: '10.10.10.0/24', out_wan: 'wan1', action: 'exempt', snat_ip: '' })

const upstreamDrawerOpen = ref(false)
const upstreamEditIdx = ref(-1)
const upstreamDraft = reactive<UpstreamDNS>({ name: 'dot-backup', address: '9.9.9.9', port: 853, dot: true, tls_name: 'dns.quad9.net', is_primary: false })
const activeUpstreamGroup = computed({
  get: () => cfg.value?.dns.active_upstream_group || 'default',
  set: value => { if (cfg.value) cfg.value.dns.active_upstream_group = value },
})
const upstreamGroups = computed(() => [...new Set((cfg.value?.dns.upstreams || []).map(item => item.group || 'default'))])

const localDnsDrawerOpen = ref(false)
const localDnsEditIdx = ref(-1)
const localDnsDraft = reactive<LocalDNSRecord>({ name: 'host.home.arpa', type: 'A', value: '10.10.10.1' })

// 120s Trial dialog
const trialDialog = ref(false)
const trialID = ref('')
const trialEntry = ref('')
const trialCandidateSHA = ref('')
const trialCountdown = ref(120)
let timer: ReturnType<typeof setInterval> | null = null

const physicalIfaces = computed(() => interfaces.value.filter((i) => isPhysicalInterface(i)))

const logicalIfaces = computed(() => {
  return interfaces.value
    .filter((i) => !isPhysicalInterface(i) && i.name !== 'lo')
    .map((i) => {
      const lan = (cfg.value?.lans || []).find((l) => l.bridge_name === i.name)
      const wan = (cfg.value?.wans || []).find((w) => w.interface === i.name || (w.mode === 'pppoe' && `nxppp${w.route_table}` === i.name))
      const vlan = (cfg.value?.vlans || []).find((v) => `${v.parent_iface}.${v.vid}` === i.name)
      let typeLabel = i.kind || '逻辑接口'
      let ownerLabel = '系统 / 其他'
      let ownerPage = ''
      let relation = i.parent || i.master || ''
      if (lan) {
        typeLabel = '网桥 (Bridge)'
        ownerLabel = `${formatLogicalName(lan.name)}${lan.is_management ? ' · 管理口' : ''}`
        ownerPage = 'NET-03'
        relation = formatLanPortSummary(lan)
      } else if (wan) {
        typeLabel = wan.mode === 'pppoe' ? 'PPPoE 会话' : i.kind === 'vlan' ? 'VLAN WAN' : 'WAN 接口'
        ownerLabel = formatLogicalName(wan.name)
        ownerPage = 'NET-02'
        relation = i.parent || wan.interface
      } else if (vlan) {
        typeLabel = `802.1Q VLAN ${vlan.vid}`
        ownerLabel = vlan.lan_name ? `${vlan.lan_name} VLAN` : '未绑定 VLAN'
        ownerPage = 'NET-06'
        relation = `${vlan.parent_iface} → ${i.master || '无桥'}`
      } else if (i.name === 'px_in' || i.name === 'tun0') {
        typeLabel = 'TUN 交接'
        ownerLabel = '一级分流 / 代理'
        ownerPage = 'POL-01'
      }
      return { ...i, typeLabel, ownerLabel, ownerPage, relation }
    })
})

function formatBytes(n?: number): string {
  if (typeof n !== 'number' || Number.isNaN(n)) return '0 B'
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KiB`
  if (n < 1024 * 1024 * 1024) return `${(n / (1024 * 1024)).toFixed(1)} MiB`
  return `${(n / (1024 * 1024 * 1024)).toFixed(2)} GiB`
}

function ifaceRolePage(name: string): string {
  if (!cfg.value) return 'NET-01'
  if ((cfg.value.wans || []).some((w) => w.interface === name)) return 'NET-02'
  if ((cfg.value.lans || []).some((l) => (l.members || []).includes(name))) return 'NET-03'
  if ((cfg.value.vlans || []).some((v) => !v.disabled && v.parent_iface === name)) return 'NET-06'
  return 'NET-01'
}

function lanLinkedVlans(lanName: string): string[] {
  return (cfg.value?.vlans || []).filter((v) => !v.disabled && v.lan_name === lanName).map((v) => `${v.parent_iface}.${v.vid}`)
}

const physicalNames = computed(() => physicalIfaces.value.map((i) => i.name))
const wanVlanOptions = computed(() => {
  const vlans = cfg.value?.vlans || []
  return vlans.filter(v => !v.disabled && !v.lan_name && v.mode !== 'access' &&
    !vlans.some(other=>!other.disabled && other.parent_iface===v.parent_iface && other.pvid===v.vid) &&
    !(cfg.value?.wans || []).some(w=>w.name!==wanDraft.name && w.interface===v.parent_iface+'.'+v.vid))
    .map(v=>({value:v.parent_iface+'.'+v.vid,label:(v.name ? v.name+' · ' : '')+v.parent_iface+'.'+v.vid}))
})

const filteredWans = computed(() => {
  const list = cfg.value?.wans || []
  const q = wanSearch.value.trim().toLowerCase()
  return list.filter((w) => {
    if (wanModeFilter.value && w.mode !== wanModeFilter.value) return false
    if (!q) return true
    return w.name.toLowerCase().includes(q) || w.interface.toLowerCase().includes(q) || w.mode.toLowerCase().includes(q)
  })
})

const filteredLans = computed(() => {
  const list = cfg.value?.lans || []
  const q = lanSearch.value.trim().toLowerCase()
  if (!q) return list
  return list.filter((l) =>
    l.name.toLowerCase().includes(q) ||
    l.bridge_name.toLowerCase().includes(q) ||
    l.cidr.toLowerCase().includes(q) ||
    (l.members || []).some((m) => m.toLowerCase().includes(q)) ||
    (l.extra_cidrs || []).some((ec) => ec.toLowerCase().includes(q)),
  )
})

const connectedWanCount = computed(() => (cfg.value?.wans || []).filter((w) => isIfaceUp(w.interface)).length)

const currentDhcpLan = computed(() => cfg.value?.lans?.[selectedDhcpLanIdx.value] || cfg.value?.lans?.[0] || null)

const filteredLeases = computed(() => {
  const q=leaseSearch.value.trim().toLowerCase()
  return leases.value.filter(l=>(!leaseLanFilter.value||l.lan===leaseLanFilter.value)&&(!leaseStatusFilter.value||l.status===leaseStatusFilter.value)&&(!q||[l.ip,l.mac,l.hostname,l.lan,l.pool,dhcpDeviceName(l.mac)].some(v=>(v||'').toLowerCase().includes(q))))
})
const leasePager = usePagination(filteredLeases, 20)

const filteredLocalRecords = computed(() => {
  const list = cfg.value?.dns.local_records || []
  const q = localDnsSearch.value.trim().toLowerCase()
  return list.filter((r) => {
    const typ = (r.type || (r.value.includes(':') ? 'AAAA' : 'A')).toUpperCase()
    if (localDnsTypeFilter.value !== 'all' && typ !== localDnsTypeFilter.value) return false
    if (!q) return true
    return r.name.toLowerCase().includes(q) || r.value.toLowerCase().includes(q)
  })
})

function quickAddDotPreset(name: string, address: string, tlsName: string) {
  if (!cfg.value) return
  const group = activeUpstreamGroup.value || 'default'
  if (cfg.value.dns.upstreams.some((u) => (u.group || 'default') === group && u.address === address && u.port === 853)) {
    notifyWarning('该加密上游已存在于当前方案', `${address}:853`)
    return
  }
  cfg.value.dns.upstreams.push({
    name,
    group: group === 'default' ? '' : group,
    address,
    port: 853,
    dot: true,
    protocol: 'dot',
    tls_name: tlsName,
    is_primary: cfg.value.dns.upstreams.length === 0,
  })
  notifySuccess(`已添加 ${name} (${address}:853) 到草稿`, '请点击「保存并应用」生效')
}

function copyLocalDns(idx: number) {
  const list = cfg.value?.dns.local_records
  if (!list || !list[idx]) return
  list.splice(idx + 1, 0, { ...list[idx], name: `copy-${list[idx].name}` })
  notifySuccess('已复制本地 DNS 记录草稿', '请修改域名后点击「保存并应用」')
}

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

function isIfaceUp(name: string): boolean {
  return Boolean(interfaces.value.find((i) => i.name === name)?.up)
}

function ifaceAddrs(name: string): string {
  const addrs = interfaces.value.find((i) => i.name === name)?.addrs || []
  return addrs.join(', ') || '-'
}

function wanModeText(mode: string): string {
  if (mode === 'pppoe') return 'PPPoE 拨号'
  if (mode === 'static') return '静态 IPv4'
  return 'DHCP'
}

function ifaceRole(name: string): string {
  if (!cfg.value) return ''
  for (const w of cfg.value.wans || []) {
    if (w.interface === name) return formatLogicalName(w.name)
  }
  for (const l of cfg.value.lans || []) {
    if ((l.members || []).includes(name)) return formatLogicalName(l.name)
  }
  const vl = (cfg.value.vlans || []).filter((v) => !v.disabled && v.parent_iface === name)
  if (vl.length) return `VLAN (${vl.map((v) => v.vid).join(',')})`
  return ''
}

async function reloadAll() {
  loading.value = true
  loadErr.value = ''
  try {
    const [cfgResp, rtResp] = await Promise.all([
      apiRequest<{ configured: boolean; config?: BaseConfig }>('/api/v1/config/base'),
      apiRequest<{ runtime?: { interfaces?: InterfaceSnapshot[]; dns_upstream_health?: DNSUpstreamHealth[]; sampled_at_utc?: string } }>('/api/v1/runtime/status'),
    ])
    interfaces.value = rtResp.runtime?.interfaces || []
    dnsUpstreamHealth.value = rtResp.runtime?.dns_upstream_health || []
    runtimeSampledAt.value = rtResp.runtime?.sampled_at_utc || ''
    if (cfgResp.configured && cfgResp.config) {
      const c = cfgResp.config
      c.wans = c.wans || []
      c.lans = (c.lans || []).map((l) => ({ ...l, members: l.members || [], static_leases: l.static_leases || [] }))
      c.security.nat_rules = c.security.nat_rules || []
      c.dns.local_records = c.dns.local_records || []
      cfg.value = c
      pageDirty.setBaseline(cfg.value)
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
  dhcpService.value = ''
  dhcpSample.value = ''
  dhcpPoolStatus.value = []
  try {
    const res = await apiRequest<{ leases: DHCPLease[]; read_ok?: boolean; read_error?: string; service?: string; sampled_at?: string; pools?: typeof dhcpPoolStatus.value }>('/api/v1/network/dhcp/leases')
    dhcpService.value = res.service || ''
    dhcpSample.value = res.sampled_at || ''
    dhcpPoolStatus.value = res.pools || []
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
  await submitLock.run(`locate-${iface}`, async () => {
    try {
      const res = await apiRequest<{ supported: boolean; detail: string }>('/api/v1/network/interfaces/locate', {
        method: 'POST',
        body: JSON.stringify({ interface: iface, seconds: 3 }),
      })
      if (res.supported) {
        lastLocateSupported.value = true
        lastLocateMsg.value = `网口 ${iface} 闪灯定位已触发（${res.detail || '3 秒'}）`
        notifySuccess(`网口 ${iface} 闪灯定位已触发`, res.detail)
      } else {
        lastLocateSupported.value = false
        lastLocateMsg.value = `网口 ${iface} 不支持闪灯定位：${res.detail}`
        notifyWarning(`网口 ${iface} 不支持闪灯定位`, res.detail)
      }
    } catch (e: any) {
      notifyError('网口闪灯定位失败', formatErrorMessage(e))
    }
  })
}

// Drawer helpers
function openWanDrawer(idx: number) {
  wanEditIdx.value = idx
  if (idx >= 0 && cfg.value?.wans[idx]) {
    Object.assign(wanDraft, {
      pppoe_user: '',
      pppoe_pass: '',
      pppoe_service: '',
      static_cidr: '',
      gateway: '',
      modem_mgmt_cidr: '',
      ...cfg.value.wans[idx],
    })
  } else {
    const n = (cfg.value?.wans.length || 0) + 1
    Object.assign(wanDraft, {
      name: `wan${n}`,
      interface: physicalNames.value[0] || 'enp1s0',
      mode: 'dhcp',
      pppoe_user: '',
      pppoe_pass: '',
      pppoe_service: '',
      static_cidr: '',
      gateway: '',
      mtu: 1500,
      mss_clamp: 1452,
      route_table: 200 + n,
      modem_mgmt_cidr: '',
      enable_ipv6_pd: false,
    })
  }
  wanDrawerOpen.value = true
}

function validateModemMgmtInput(raw: string): string | null {
  const s = raw.trim()
  if (!s) return null
  const ipv4Re = /^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/
  if (!s.includes('/')) {
    const m = ipv4Re.exec(s)
    if (!m) return '光猫管理地址须为合法 IPv4 地址（如 192.168.1.1）或 IPv4 CIDR（如 192.168.1.2/24）'
    const oct = m.slice(1).map(Number)
    if (oct.some((n) => n < 0 || n > 255)) return '光猫管理地址包含越界网段'
    if (oct[0] === 0 || oct[0] === 127 || oct[0] >= 224) return '光猫管理地址须为有效单播 IPv4 地址'
    if (oct[3] === 0 || oct[3] === 255) return '单个光猫 IP 不能为 /24 网络地址或广播地址'
    return null
  }
  const parts = s.split('/')
  if (parts.length !== 2) return '光猫管理 CIDR 格式无效'
  const m = ipv4Re.exec(parts[0])
  const prefixLen = Number(parts[1])
  if (!m || !Number.isInteger(prefixLen) || prefixLen < 8 || prefixLen > 30) {
    return '光猫管理 CIDR 须为合法 IPv4/掩码（前缀长度 /8～/30，如 192.168.1.2/24）'
  }
  const oct = m.slice(1).map(Number)
  if (oct.some((n) => n < 0 || n > 255)) return '光猫管理 CIDR 包含越界网段'
  if (oct[0] === 0 || oct[0] === 127 || oct[0] >= 224) return '光猫管理 CIDR 须为有效单播 IPv4 地址'
  const ipNum = ((oct[0] << 24) | (oct[1] << 16) | (oct[2] << 8) | oct[3]) >>> 0
  const hostMask = (0xffffffff >>> prefixLen) >>> 0
  const netNum = (ipNum & (~hostMask >>> 0)) >>> 0
  const bcastNum = (netNum | hostMask) >>> 0
  if (ipNum === netNum || ipNum === bcastNum) {
    return '光猫管理 CIDR 须填写路由器主机地址（如 192.168.1.2/24），不能为网络地址或广播地址'
  }
  return null
}

function saveWanDraft() {
  if (!cfg.value) return
  const modemErr = validateModemMgmtInput(wanDraft.modem_mgmt_cidr || '')
  if (modemErr) {
    notifyError('光猫管理地址格式有误', modemErr)
    return
  }
  const copy: WANConfig = { ...wanDraft, modem_mgmt_cidr: (wanDraft.modem_mgmt_cidr || '').trim() }
  if (wanEditIdx.value >= 0) cfg.value.wans[wanEditIdx.value] = copy
  else cfg.value.wans.push(copy)
  pageDirty.markDirty()
  wanDrawerOpen.value = false
  notifySuccess('WAN 配置已写入草稿', '请点击右上角「保存并应用」使配置生效')
}

async function removeWan(idx: number) {
  if (!cfg.value || idx < 0) return
  const w = cfg.value.wans[idx]
  if (!w) return
  const refs: string[] = []
  if (cfg.value.policy?.default_wan === w.name) refs.push('默认出站线路')
  if ((cfg.value.policy?.backup_wans || []).includes(w.name)) refs.push('备用 WAN 列表')
  if ((cfg.value.policy?.line_rules || []).some((r) => r.target_wan === w.name)) refs.push('线路分流规则')
  if ((cfg.value.security?.port_forwards || []).some((p) => p.wan_name === w.name)) refs.push('端口映射')
  if ((cfg.value.static_routes || []).some((r) => r.interface === w.interface || (w.mode === 'pppoe' && r.interface === `nxppp${w.route_table}`))) refs.push('静态路由')
  if (refs.length) {
    notifyError(`无法删除外网线路「${w.name}」`, `仍被以下模块引用：${refs.join('、')}，请先解除引用。`)
    return
  }
  const ok = await confirmDanger({
    title: '删除外网线路',
    message: `确认删除外网配置「${w.name}」吗？删除后需点击右上角「保存并应用」生效。`,
    confirmText: '确认删除',
  })
  if (!ok) return
  cfg.value.wans.splice(idx, 1)
  pageDirty.markDirty()
}

async function removeLan(idx: number, name: string) {
  if (!cfg.value || idx < 0) return
  const l = cfg.value.lans[idx]
  if (!l) return
  const refs: string[] = []
  if ((cfg.value.vlans || []).some((v) => v.lan_name === l.name)) refs.push('VLAN 管理')
  if ((cfg.value.static_routes || []).some((r) => r.interface === l.bridge_name)) refs.push('静态路由')
  if ((cfg.value.security?.static_neighbors || []).some((n) => n.interface === l.bridge_name)) refs.push('静态邻居绑定')
  if (refs.length) {
    notifyError(`无法删除内网「${formatLogicalName(name)}」`, `仍被以下模块引用：${refs.join('、')}，请先解除引用。`)
    return
  }
  const ok = await confirmDanger({
    title: '删除内网接口',
    message: `确认删除内网配置「${formatLogicalName(name)}」吗？删除后需通过试生效或提交应用方可生效。`,
    confirmText: '确认删除',
  })
  if (!ok) return
  cfg.value.lans.splice(idx, 1)
  pageDirty.markDirty()
}

async function removeStaticLease(idx: number, target: string) {
  const lan = currentDhcpLan.value
  if (!lan?.static_leases || idx < 0) return
  const ok = await confirmDanger({
    title: '删除静态 IP 保留',
    message: `确认删除静态保留「${target}」吗？`,
    confirmText: '确认删除',
  })
  if (!ok) return
  lan.static_leases.splice(idx, 1)
  pageDirty.markDirty()
}

function moveNatRule(idx: number, delta: number) {
  const list = cfg.value?.security.nat_rules
  if (!list) return
  const target = idx + delta
  if (target < 0 || target >= list.length) return
  const [moved] = list.splice(idx, 1)
  list.splice(target, 0, moved)
}

async function removeNatRule(idx: number, name: string) {
  if (!cfg.value?.security.nat_rules || idx < 0) return
  const ok = await confirmDanger({
    title: '删除自定义 NAT 规则',
    message: `确认删除 NAT 规则「${name}」吗？删除后需点击右上角「保存并应用」生效。`,
    confirmText: '确认删除',
  })
  if (!ok) return
  cfg.value.security.nat_rules.splice(idx, 1)
  pageDirty.markDirty()
}

async function removeUpstream(idx: number, name: string) {
  if (!cfg.value?.dns.upstreams || idx < 0 || cfg.value.dns.upstreams.length <= 1) return
  const ok = await confirmDanger({
    title: '删除上游 DNS',
    message: `确认删除上游 DNS「${name}」吗？系统将至少保留 1 条可用上游。`,
    confirmText: '确认删除',
  })
  if (!ok) return
  cfg.value.dns.upstreams.splice(idx, 1)
  pageDirty.markDirty()
}

async function removeLocalDns(idx: number, name: string) {
  if (!cfg.value?.dns.local_records || idx < 0) return
  const ok = await confirmDanger({
    title: '删除本地 DNS 记录',
    message: `确认删除本地 DNS 记录「${name}」吗？`,
    confirmText: '确认删除',
  })
  if (!ok) return
  cfg.value.dns.local_records.splice(idx, 1)
  pageDirty.markDirty()
}

function openLanDrawer(idx: number) {
  lanEditIdx.value = idx
  if (idx >= 0 && cfg.value?.lans[idx]) {
    const src = cfg.value.lans[idx]
    Object.assign(lanDraft, { ...src, members: [...(src.members || [])] })
    lanExtraCidrsText.value = (src.extra_cidrs || []).join(', ')
  } else {
    const n = (cfg.value?.lans.length || 0) + 1
    Object.assign(lanDraft, {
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
    lanExtraCidrsText.value = ''
  }
  lanDrawerOpen.value = true
}

function saveLanDraft() {
  if (!cfg.value) return
  const extraCidrs = lanExtraCidrsText.value
    .split(/[\s,]+/)
    .map((s) => s.trim())
    .filter(Boolean)
  if (lanEditIdx.value >= 0) {
    Object.assign(cfg.value.lans[lanEditIdx.value], {
      name: lanDraft.name,
      bridge_name: lanDraft.bridge_name,
      cidr: lanDraft.cidr,
      extra_cidrs: extraCidrs.length ? extraCidrs : undefined,
      members: [...lanDraft.members],
      is_management: lanDraft.is_management,
    })
  } else {
    cfg.value.lans.push({
      ...lanDraft,
      extra_cidrs: extraCidrs.length ? extraCidrs : undefined,
      members: [...lanDraft.members],
      static_leases: [],
    })
  }
  pageDirty.markDirty()
  lanDrawerOpen.value = false
  notifySuccess('LAN 配置已写入草稿', '涉及管理网口变更建议使用「120 秒试生效（推荐）」')
}

function openDhcpPoolDrawer(idx: number) {
  if (!cfg.value?.lans[idx]) return
  dhcpPoolEditIdx.value = idx
  Object.assign(dhcpPoolDraft, {dhcp_start:'',dhcp_end:'',dhcp_lease_time:'12h',dhcp_enabled:false}, cfg.value.lans[idx])
  const lan = cfg.value.lans[idx]
  dhcpDNSDraft.value = (lan.dhcp_dns_servers || legacyDHCPDNS(lan)).join(', ')
  rdnssDraft.value = (lan.ipv6_dns_servers || []).join(', ')
  primaryDraft.value = JSON.parse(JSON.stringify(lan.dhcp_primary || {}))
  extraPoolsDraft.value = JSON.parse(JSON.stringify(lan.dhcp_pools || []))
  dhcpExclusionsDraft.value = (lan.dhcp_exclusions || []).join(', ')
  dhcpPoolDrawerOpen.value = true
}

function saveDhcpPoolDraft() {
  if (!cfg.value?.lans[dhcpPoolEditIdx.value]) return
  const target = cfg.value.lans[dhcpPoolEditIdx.value]
  target.dhcp_enabled = dhcpPoolDraft.dhcp_enabled
  target.dhcp_start = dhcpPoolDraft.dhcp_start
  target.dhcp_end = dhcpPoolDraft.dhcp_end
  target.dhcp_lease_time = dhcpPoolDraft.dhcp_lease_time
  const previousDNS = (target.dhcp_dns_servers || legacyDHCPDNS(target)).join(',')
  const nextDNS = splitDNSAddresses(dhcpDNSDraft.value)
  if (nextDNS.join(',') !== previousDNS) {
    target.dhcp_dns_servers = nextDNS
    target.dhcp_options = (target.dhcp_options || []).filter(opt => !isLegacyDHCPDNS(opt))
  }
  target.ipv6_dns_servers = splitDNSAddresses(rdnssDraft.value)
  target.dhcp_primary = primaryDraft.value
  target.dhcp_pools = extraPoolsDraft.value
  target.dhcp_exclusions = splitDNSAddresses(dhcpExclusionsDraft.value)
  pageDirty.markDirty()
  dhcpPoolDrawerOpen.value = false
}

function splitDNSAddresses(value: string): string[] {
  return value.split(/[\s,，]+/).map(addr => addr.trim()).filter(Boolean)
}

function isLegacyDHCPDNS(option: string): boolean {
  const first = option.split(',').map(value => value.trim()).find(value => !value.startsWith('tag:') && !value.startsWith('set:'))
  return first === '6' || first === 'option:6' || first === 'option:dns-server'
}

function legacyDHCPDNS(lan: LANConfig): string[] {
  const opt = (lan.dhcp_options || []).find(isLegacyDHCPDNS)
  if (!opt) return []
  const parts = opt.split(',').map(value => value.trim())
  const index = parts.findIndex(value => ['6', 'option:6', 'option:dns-server'].includes(value))
  return parts.slice(index + 1)
}

function dhcpDNSDisplay(lan: LANConfig): string {
  const servers = lan.dhcp_dns_servers || legacyDHCPDNS(lan)
  return servers.length ? servers.join(', ') : '自动（对应子网网关）'
}

function openStaticLeaseDrawer(idx: number) {
  staticLeaseEditIdx.value = idx
  const list = currentDhcpLan.value?.static_leases || []
  Object.assign(staticLeaseDraft,{name:'',remark:'',disabled:false,gateway:'',dns_servers:[],client_id:''})
  if (idx >= 0 && list[idx]) Object.assign(staticLeaseDraft, list[idx])
  else Object.assign(staticLeaseDraft, { mac: '', ip: '', hostname: '' })
  staticLeaseDrawerOpen.value = true
}

function saveStaticLeaseDraft() {
  const lan = currentDhcpLan.value
  if (!lan) return
  lan.static_leases = lan.static_leases || []
  const copy = { ...staticLeaseDraft }
  if (staticLeaseEditIdx.value >= 0) lan.static_leases[staticLeaseEditIdx.value] = copy
  else lan.static_leases.push(copy)
  pageDirty.markDirty()
  staticLeaseDrawerOpen.value = false
}

function openNatDrawer(idx: number) {
  natEditIdx.value = idx
  const list = cfg.value?.security.nat_rules || []
  if (idx >= 0 && list[idx]) Object.assign(natDraft, { snat_ip: '', ...list[idx] })
  else Object.assign(natDraft, { name: `nat-${list.length + 1}`, src_cidr: '10.10.10.0/24', out_wan: cfg.value?.wans[0]?.name || 'wan1', action: 'exempt', snat_ip: '' })
  natDrawerOpen.value = true
}

function saveNatDraft() {
  if (!cfg.value) return
  cfg.value.security.nat_rules = cfg.value.security.nat_rules || []
  const copy = { ...natDraft }
  if (natEditIdx.value >= 0) cfg.value.security.nat_rules[natEditIdx.value] = copy
  else cfg.value.security.nat_rules.push(copy)
  natDrawerOpen.value = false
}

function openUpstreamDrawer(idx: number) {
  upstreamEditIdx.value = idx
  const list = cfg.value?.dns.upstreams || []
  Object.assign(upstreamDraft, { tls_name: '', doh_url: '', service: '', protocol: 'dot', disabled: false, group: activeUpstreamGroup.value })
  if (idx >= 0 && list[idx]) Object.assign(upstreamDraft, { ...list[idx], protocol: upstreamProtocol(list[idx]), group: list[idx].group || 'default' })
  else Object.assign(upstreamDraft, { name: `dot-${list.length + 1}`, address: '9.9.9.9', port: 853, dot: true, tls_name: 'dns.quad9.net', is_primary: false })
  upstreamDrawerOpen.value = true
}

function saveUpstreamDraft() {
  if (!cfg.value) return
  const copy = { ...upstreamDraft, dot: upstreamDraft.protocol === 'dot' }
  if (copy.protocol !== 'doh') copy.doh_url = ''
  if (copy.protocol !== 'dot') copy.tls_name = ''
  if (upstreamEditIdx.value >= 0) cfg.value.dns.upstreams[upstreamEditIdx.value] = copy
  else cfg.value.dns.upstreams.push(copy)
  upstreamDrawerOpen.value = false
}

function upstreamProtocol(upstream: UpstreamDNS): NonNullable<UpstreamDNS['protocol']> {
  return upstream.protocol || (upstream.dot ? 'dot' : 'udp')
}

function isEncryptedUpstream(upstream: UpstreamDNS): boolean {
  return ['dot', 'doh'].includes(upstreamProtocol(upstream))
}

function changeUpstreamProtocol() {
  const protocol = upstreamProtocol(upstreamDraft)
  upstreamDraft.port = protocol === 'dot' ? 853 : protocol === 'doh' ? 443 : 53
}

function changeUpstreamService() {
  if (upstreamDraft.service !== 'paopaodns') return
  Object.assign(upstreamDraft, { name: 'PaoPaoDNS', address: '127.0.0.1', port: 5353, protocol: 'udp', dot: false, tls_name: '', doh_url: '' })
}

function upstreamPriority(index: number): number {
  const list = cfg.value?.dns.upstreams || []
  const row = list[index]
  if (!row) return 0
  const group = row.group || 'default'
  const primary = list.filter(item => (item.group || 'default') === group && item.is_primary).length
  return (row.is_primary ? 0 : primary) + list.slice(0, index + 1).filter(item => (item.group || 'default') === group && item.is_primary === row.is_primary).length
}

function upstreamHealth(row: UpstreamDNS): string {
  if (row.disabled || (row.group || 'default') !== activeUpstreamGroup.value) return '未选用'
  if (cfg.value?.dns.no_plaintext_fallback && !isEncryptedUpstream(row)) return '严格策略排除'
  const address = row.address.includes(':') ? `[${row.address}]:${row.port}` : `${row.address}:${row.port}`
  const protocols: Record<string, string> = { udp: 'DoUDP', tcp: 'DoTCP', dot: 'DoT', doh: 'DoH' }
  const result = dnsUpstreamHealth.value.find(item => item.name === row.name && item.address === address && item.protocol === protocols[upstreamProtocol(row)])
  return result?.status === 'up' ? '正常' : result?.status === 'down' ? '异常' : '未知'
}

async function reloadDNSHealth() {
  dnsHealthLoading.value = true
  try {
    const result = await apiRequest<{ runtime?: { dns_upstream_health?: DNSUpstreamHealth[] } }>('/api/v1/runtime/status')
    dnsUpstreamHealth.value = result.runtime?.dns_upstream_health || []
  } catch {
    dnsUpstreamHealth.value = []
  } finally {
    dnsHealthLoading.value = false
  }
}

function moveUpstream(index: number, offset: number) {
  const list = cfg.value?.dns.upstreams
  const next = index + offset
  if (!list || next < 0 || next >= list.length) return
  const item = list.splice(index, 1)[0]
  list.splice(next, 0, item)
}

function openLocalDnsDrawer(idx: number) {
  localDnsEditIdx.value = idx
  const list = cfg.value?.dns.local_records || []
  if (idx >= 0 && list[idx]) Object.assign(localDnsDraft, { type: 'A', ...list[idx] })
  else Object.assign(localDnsDraft, { name: 'host.home.arpa', type: 'A', value: '10.10.10.1' })
  localDnsDrawerOpen.value = true
}

function saveLocalDnsDraft() {
  if (!cfg.value) return
  cfg.value.dns.local_records = cfg.value.dns.local_records || []
  const copy = { ...localDnsDraft }
  if (localDnsEditIdx.value >= 0) cfg.value.dns.local_records[localDnsEditIdx.value] = copy
  else cfg.value.dns.local_records.push(copy)
  localDnsDrawerOpen.value = false
}

async function commitConfig() {
  if (!cfg.value) return
  await submitLock.run('base-commit', async () => {
    saving.value = true
    try {
      const res = await apiRequest<{ version: number }>('/api/v1/config/base', {
        method: 'POST',
        headers: { 'Idempotency-Key': `ui-commit-${Date.now()}` },
        body: JSON.stringify({
          expected_version: cfg.value!.version,
          config: cfg.value,
        }),
      })
      cfg.value!.version = res.version
      pageDirty.endEdit()
      if (props.activeId === 'NET-05') await loadLeases()
      notifySuccess(`配置已应用并生效（v${res.version}）`, '最近有效恢复点已同步更新')
    } catch (e: any) {
      notifyError('提交配置失败', `${formatErrorMessage(e)}（原有恢复点与当前编辑草稿均已保留）`)
    } finally {
      saving.value = false
    }
  })
}

async function startTrialApply() {
  if (!cfg.value) return
  await submitLock.run('base-trial-apply', async () => {
    saving.value = true
    const id = `ui-trial-${Date.now()}`
    const entry = window.location.host || '10.10.10.1:443'
    try {
      const res = await apiRequest<{ candidate_sha256?: string }>('/api/v1/config/trial-apply', {
        method: 'POST',
        body: JSON.stringify({
          trial_id: id,
          expected_entry: entry,
          expected_version: cfg.value!.version,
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
        if (trialCountdown.value > 0) {
          trialCountdown.value--
        } else if (timer) {
          clearInterval(timer)
          timer = null
        }
      }, 1000)
      notifyWarning('已进入 120 秒试生效保护', '请在新配置生效后完成管理员密码复核，超时将自动回滚')
    } catch (e: any) {
      notifyError('启动试生效失败', `${formatErrorMessage(e)}（原配置未受影响）`)
    } finally {
      saving.value = false
    }
  })
}

async function confirmTrial(reauthPassword: string) {
  if (!cfg.value) return
  await submitLock.run('base-trial-confirm', async () => {
    saving.value = true
    try {
      await apiRequest('/api/v1/config/confirm', {
        method: 'POST',
        body: JSON.stringify({
          trial_id: trialID.value,
          auth_entry: trialEntry.value,
          expected_version: cfg.value!.version,
          reauth_password: reauthPassword,
          candidate_sha256: trialCandidateSHA.value,
        }),
      })
      if (timer) clearInterval(timer)
      trialDialog.value = false
      pageDirty.endEdit()
      await reloadAll()
      notifySuccess('试生效已确认并固化', '新配置已写入最近有效恢复点')
    } catch (e: any) {
      notifyError('试生效确认失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

watch(
  () => props.activeId,
  () => {
    if (props.activeId === 'NET-05') loadLeases()
  },
)

onMounted(reloadAll)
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

.muted {
  color: var(--nx-muted);
  font-size: 12px;
}

.port-strip {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(124px, 1fr));
  gap: 10px;
  margin-bottom: 14px;
}

.port-tile {
  border: 1px solid var(--nx-border);
  background: #f8fafc;
  border-radius: 6px;
  text-align: center;
  padding: 10px 6px 6px;
}

.port-tile.up {
  border-color: #b7dfc6;
  background: #f7fcf9;
}

.port-svg {
  display: block;
  width: 50px;
  height: 36px;
  margin: 0 auto 5px;
}

.port-name {
  font-size: 12px;
  font-weight: 650;
  color: var(--nx-ink);
}

.port-meta {
  font-size: 11px;
  color: var(--nx-muted);
  margin: 2px 0 4px;
}
</style>
