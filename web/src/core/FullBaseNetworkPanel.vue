<template>
  <div class="r2-full-panel">
    <div v-if="loadErr" class="nx-error-box">
      <span>{{ loadErr }}</span>
      <el-button size="small" type="danger" plain @click="loadConfig">重试</el-button>
    </div>

    <!-- NET-04 IPv6 设置（双页签） -->
    <template v-if="activeId === 'NET-04' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>IPv6 设置</h1>
          <div class="nx-pagehead-sub">按现有 WAN 申请 DHCPv6-PD 前缀并向逻辑 LAN 委派 RA / SLAAC / RDNSS，严格保持原生双栈零 NAT66。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" :loading="ipv6StatusLoading" @click="loadIPv6Status">刷新</el-button>
          <el-button size="small" type="warning" :disabled="readonly" :loading="saving" @click="startTrialApply">120 秒试生效</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">应用</el-button>
        </div>
      </div>

      <div class="nx-notice-bar" style="margin-bottom: 10px">
        <StatusBadge :tone="ipv6ForwardState === '1' ? 'ok' : ipv6ForwardState === '0' ? 'warn' : 'neutral'" :label="ipv6ForwardState === '1' ? 'IPv6 转发已启用' : ipv6ForwardState === '0' ? 'IPv6 转发关闭' : 'IPv6 转发未知'" />
        <div>
          {{ ipv6StatusError || pdStateLabel }}<span v-if="pdStatus?.error"> · {{ pdStatus.error }}</span>
          <span class="muted"> · 采样 {{ ipv6SampledAt ? formatLocalDateTime(ipv6SampledAt) : '未知' }} · 零 NAT66（公网入站由端口映射放行）</span>
        </div>
        <div style="margin-left: auto; display: flex; gap: 6px">
          <el-button link size="small" type="primary" @click="emit('navigate', 'NET-08')">IPv6 路由表</el-button>
          <el-button link size="small" @click="emit('navigate', 'POL-02')">多 WAN 健康</el-button>
          <el-button link size="small" @click="emit('navigate', 'SEC-04')">IPv6 入站</el-button>
        </div>
      </div>

      <el-alert
        v-if="ipv6Single64Warning"
        :title="ipv6Single64Warning"
        type="warning"
        :closable="false"
        style="margin-bottom: 10px"
      />

      <el-tabs v-model="ipv6Tab" type="border-card">
        <el-tab-pane :label="'外网 DHCPv6-PD (' + cfg.wans.filter((w) => w.enable_ipv6_pd).length + '/' + cfg.wans.length + ')'" name="wan">
          <div class="muted" style="margin-bottom: 8px">仅 PD 无 WAN GUA 属正常运营商场景，不判定为错误；默认/备用出口顺序由 <el-button link size="small" type="primary" @click="emit('navigate', 'POL-02')">多 WAN 管理</el-button> 统一管理，WAN 接口绑定归 <el-button link size="small" @click="emit('navigate', 'NET-02')">外网设置</el-button>。</div>
          <el-table :data="cfg.wans" size="small" border empty-text="尚未配置 WAN 线路（请先在 添加）">
            <el-table-column label="WAN / 接入方式" width="130">
              <template #default="{ row }">
                <div><b>{{ row.name }}</b></div>
                <div class="muted">{{ row.mode }} · {{ cfg.policy?.default_wan === row.name ? '默认主线' : (cfg.policy?.backup_wans || []).includes(row.name) ? '备用线路' : '普通' }}</div>
              </template>
            </el-table-column>
            <el-table-column label="承载接口" width="120">
              <template #default="{ row }">
                <div class="nx-mono">{{ row.interface }}</div>
                <div v-if="row.mode === 'pppoe'" class="muted nx-mono">nxppp{{ row.route_table }}</div>
              </template>
            </el-table-column>
            <el-table-column label="启用 DHCPv6-PD" width="135">
              <template #default="{ row }">
                <el-switch v-model="row.enable_ipv6_pd" :disabled="readonly || row.mode === 'static'" @change="pageDirty.markDirty()" />
                <div v-if="row.mode === 'static'" class="muted">静态模式不支持</div>
              </template>
            </el-table-column>
            <el-table-column label="实际 IPv6 地址 / 默认路由" min-width="210">
              <template #default="{ row }">
                <div v-for="addr in pdStatus?.wans?.[row.name]?.addresses" :key="addr" class="nx-mono">
                  {{ addr }}
                  <el-button link size="small" @click="copyText(addr, 'WAN IPv6 地址')"><NxIcon name="copy" :size="12" /></el-button>
                </div>
                <div v-if="!pdStatus?.wans?.[row.name]?.addresses?.length && pdStatus?.wans?.[row.name]?.prefixes?.length" class="muted">仅 PD 无 WAN GUA（正常）</div>
                <div>{{ pdStatus?.wans?.[row.name] ? (pdStatus.wans[row.name].default_route ? '默认路由已取得' : '无默认路由') : '未知' }}</div>
              </template>
            </el-table-column>
            <el-table-column label="实测 PD 前缀与寿命" min-width="205">
              <template #default="{ row }">
                <div v-for="lease in pdStatus?.wans?.[row.name]?.prefixes" :key="lease.prefix">
                  <div class="nx-mono">
                    {{ lease.prefix }}
                    <el-button link size="small" @click="copyText(lease.prefix, 'PD 前缀')"><NxIcon name="copy" :size="12" /></el-button>
                  </div>
                  <small class="muted">首选 {{ lease.preferred_seconds }}s · 有效 {{ lease.valid_seconds }}s</small>
                </div>
                <span v-if="!pdStatus?.wans?.[row.name]?.prefixes?.length" class="muted">{{ pdStatus?.wans?.[row.name]?.error ? '读取失败' : pdStatus?.wans?.[row.name] ? '未取得有效 PD' : '未知' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="IPv6 探测" width="95">
              <template #default="{ row }">{{ ipv6ProbeStates[row.name] || '未知' }}</template>
            </el-table-column>
            <el-table-column label="请求前缀提示（请求≠实际）" min-width="155">
              <template #default="{ row }">
                <el-select v-model="row.ipv6_pd_hint" size="small" filterable allow-create clearable :disabled="readonly || !row.enable_ipv6_pd || row.mode === 'static'" placeholder="自动 (::/56)" style="width: 100%" @change="pageDirty.markDirty()">
                  <el-option label="::/56（推荐）" value="::/56" />
                  <el-option label="::/60" value="::/60" />
                  <el-option label="::/64" value="::/64" />
                </el-select>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane :label="'内网 RA / SLAAC (' + cfg.lans.filter((l) => l.enable_ipv6_ra).length + '/' + cfg.lans.length + ')'" name="lan">
          <div class="muted" style="margin-bottom: 8px">每个逻辑 LAN 自动从有效上游 PD 委派独立 /64；RDNSS 留空默认下发路由器自身 IPv6 地址，自定义 IPv6 DNS 可能偏离系统 DNS 策略且不绕过安全限制。</div>
          <el-table :data="cfg.lans" size="small" border>
            <el-table-column label="逻辑接口" width="120">
              <template #default="{ row }">
                <div class="nx-mono">{{ formatLogicalName(row.name) }}</div>
                <div class="muted nx-mono">{{ row.bridge_name }}</div>
              </template>
            </el-table-column>
            <el-table-column label="物理网口" min-width="160"><template #default="{ row }">{{ formatLanPortSummary(row) }}</template></el-table-column>
            <el-table-column label="发送 RA / SLAAC" width="125">
              <template #default="{ row }"><el-switch v-model="row.enable_ipv6_ra" :disabled="readonly" @change="pageDirty.markDirty()" /></template>
            </el-table-column>
            <el-table-column label="实际 LAN 前缀与状态" min-width="205">
              <template #default="{ row }">
                <div v-for="pfx in pdStatus?.lan_prefixes?.[row.bridge_name] || []" :key="pfx" class="nx-mono">
                  {{ pfx }}
                  <el-button link size="small" @click="copyText(pfx, 'LAN IPv6 前缀')"><NxIcon name="copy" :size="12" /></el-button>
                </div>
                <div v-for="kp in ipv6KernelPrefixes.filter((p) => p.interface === row.bridge_name && p.scope === 'global')" :key="kp.address + '/' + kp.prefix_len" class="muted nx-mono">
                  {{ kp.address }}/{{ kp.prefix_len }} · {{ kp.deprecated ? '已弃用' : '首选 ' + kp.preferred_life_time + 's' }}
                </div>
                <span v-if="!(pdStatus?.lan_prefixes?.[row.bridge_name]?.length) && !ipv6KernelPrefixes.some((p) => p.interface === row.bridge_name && p.scope === 'global')" class="muted">{{ row.enable_ipv6_ra ? '待分配（无可用上游 PD）' : 'RA 未启用' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="子网 ID（如 0x1 / auto）" width="145">
              <template #default="{ row }"><el-input size="small" v-model="row.ipv6_subnet_id" :disabled="readonly || !row.enable_ipv6_ra" placeholder="auto" @input="pageDirty.markDirty()" /></template>
            </el-table-column>
            <el-table-column label="自定义 RDNSS（逗号分隔，空=本机）" min-width="195">
              <template #default="{ row }">
                <el-input
                  size="small"
                  :model-value="(row.ipv6_dns_servers || []).join(', ')"
                  :disabled="readonly || !row.enable_ipv6_ra"
                  placeholder="留空默认使用路由器自身 IPv6"
                  @update:model-value="updateLanIPv6DNS(row, $event)"
                />
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </template>

    <!-- NET-06 VLAN 管理 -->
    <template v-else-if="activeId === 'NET-06' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>VLAN 管理</h1>
          <div class="nx-pagehead-sub">管理物理端口的 802.1Q 标记与原生接入；网络地址和业务策略由对应 LAN / WAN 配置管理。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" @click="loadVlanRuntime">刷新</el-button>
          <el-button size="small" :disabled="readonly" @click="openVlanDrawer(-1)">新增</el-button>
          <el-button size="small" type="warning" :disabled="readonly" :loading="saving" @click="startTrialApply">120 秒试生效</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">应用</el-button>
        </div>
      </div>
      <el-alert v-if="vlanRuntimeError" :title="vlanRuntimeError" type="warning" :closable="false" />
      <div class="muted">实际状态采样 {{ vlanSample ? formatLocalDateTime(vlanSample) : '未知' }}。交换机/AP 端口须同步配置对应 VID。跨 LAN 访问依安全配置执行。</div>
      <el-tabs v-model="vlanTab" type="border-card">
        <el-tab-pane label="VLAN 列表" name="list">
          <div class="nx-toolbar">
            <el-input v-model="vlanSearch" clearable size="small" placeholder="名称、VID、父口、归属" style="width:230px" />
            <el-select v-model="vlanStateFilter" clearable size="small" placeholder="全部配置状态" style="width:150px">
              <el-option label="启用" value="enabled"/><el-option label="停用" value="disabled"/><el-option label="未绑定" value="unbound"/>
            </el-select>
            <el-button size="small" :disabled="readonly" @click="vlanImportOpen=true">导入预览</el-button>
            <el-button size="small" @click="exportVlans">导出筛选结果</el-button>
          </div>
          <div v-if="selectedVlans.length" class="nx-toolbar">
            <span>已选 {{ selectedVlans.length }} 条</span>
            <el-button size="small" :disabled="readonly" @click="batchVlan('enable')">批量启用</el-button>
            <el-button size="small" :disabled="readonly" @click="batchVlan('disable')">批量停用</el-button>
            <el-button size="small" type="danger" :disabled="readonly" @click="batchVlan('delete')">批量删除</el-button>
          </div>
          <el-table :data="vlanPager.pagedItems.value" size="small" border row-key="key" @selection-change="selectedVlans=$event" empty-text="当前无符合条件的 VLAN">
            <el-table-column type="selection" width="48"/>
            <el-table-column label="名称 / VID / 备注" min-width="130"><template #default="{row}"><div>{{row.name || 'VLAN '+row.vid}}</div><span class="muted nx-mono">{{row.vid}}</span><div v-if="row.remark" class="muted">{{row.remark}}</div></template></el-table-column>
            <el-table-column label="物理口 / 逻辑接口" min-width="140"><template #default="{row}"><div>{{row.parent_iface}}</div><span class="muted nx-mono">{{vlanNative(row)?'原生物理口':row.key}}</span></template></el-table-column>
            <el-table-column label="标记 / PVID" min-width="100"><template #default="{row}">{{vlanNative(row)?'Untagged / '+row.vid:'Tagged'}}<div class="muted">{{row.mode==='access'?'Access':'Trunk'}}</div></template></el-table-column>
            <el-table-column label="业务归属及地址" min-width="240"><template #default="{row}">
              <div v-if="vlanWan(row)">{{vlanWan(row)?.name}} · {{vlanWan(row)?.mode}} <el-button link size="small" @click="emit('navigate','NET-02')">外网设置</el-button><div class="muted">实际地址 {{vlanBusinessAddresses(row)}}</div></div>
              <div v-else-if="vlanLan(row)">{{vlanLan(row)?.name}} <el-button link size="small" @click="emit('navigate','NET-03')">内网设置</el-button><div>配置 {{[vlanLan(row)?.cidr,...(vlanLan(row)?.extra_cidrs||[])].join(', ')}}</div><div class="muted">实际地址 {{vlanBusinessAddresses(row)}}</div><div class="muted">DHCP {{vlanLan(row)?.dhcp_enabled?'启用配置':'关闭'}} · RA {{vlanLan(row)?.enable_ipv6_ra?'启用配置':'关闭'}} · 跨 LAN {{cfg.security.cross_lan_isolated?'隔离':'按 ACL 策略'}}</div></div>
              <div v-else>未绑定 <el-button link size="small" v-if="!row.disabled && !vlanNative(row)" @click="emit('navigate','NET-02')">绑定 WAN</el-button></div>
            </template></el-table-column>
            <el-table-column label="配置 / 实际状态" min-width="140"><template #default="{row}"><div>{{row.disabled?'停用':'启用'}}</div><span class="muted">{{vlanRuntimeState(row)}}</span></template></el-table-column>
            <el-table-column label="实际 MAC" min-width="130"><template #default="{row}">{{vlanActual(row)?.mac || '未知'}}</template></el-table-column>
            <el-table-column label="操作" width="164" fixed="right"><template #default="{row}">
              <el-button size="small" link type="primary" :disabled="readonly" @click="openVlanDrawer(row.index)">编辑</el-button>
              <el-button size="small" link :disabled="readonly" @click="changeVlans([row],row.disabled?'enable':'disable')">{{row.disabled?'启用':'停用'}}</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="changeVlans([row],'delete')">删除</el-button>
            </template></el-table-column>
          </el-table>
          <div class="nx-table-footer"><el-pagination v-model:current-page="vlanPager.page.value" v-model:page-size="vlanPager.pageSize.value" :page-sizes="vlanPager.pageSizes" :total="vlanPager.total.value" layout="total,sizes,prev,pager,next" size="small"/></div>
        </el-tab-pane>
        <el-tab-pane label="端口成员视图" name="matrix">
          <el-table :data="vlanPortMatrix" size="small" border empty-text="暂无物理接口信息">
            <el-table-column prop="iface" label="物理接口" width="130"/>
            <el-table-column prop="native" label="配置原生接入 / PVID" min-width="145"/>
            <el-table-column prop="actual" label="实际原生桥 / 链路" min-width="160"/>
            <el-table-column label="Tagged 成员" min-width="220"><template #default="{row}"><el-tag v-for="item in row.tags" :key="item" size="small" style="margin:3px">{{item}}</el-tag><span v-if="!row.tags.length" class="muted">无</span></template></el-table-column>
            <el-table-column prop="nonmembers" label="其他 VID（非成员）" min-width="150"/>
            <el-table-column prop="filtering" label="实际网桥 VLAN Filtering" min-width="160"/>
          </el-table>
          <div class="muted">现行方案通过内核 VLAN 子接口解封装，原生口承载未标记流量，残余标签由基础二层规则丢弃。网桥 Filtering 与子接口分离，暂不提供独立修改。</div>
        </el-tab-pane>
      </el-tabs>
      <el-dialog v-model="vlanImportOpen" title="导入 VLAN 配置预览" width="min(680px, 95vw)">
        <p class="muted">粘贴 NexVia 导出的 JSON。仅追加配置草稿，保留现有记录；应用时再执行后端完整校验。</p>
        <el-input v-model="vlanImportText" type="textarea" :rows="12"/>
        <el-alert v-if="vlanImportError" :title="vlanImportError" type="error" :closable="false"/>
        <template #footer><el-button @click="vlanImportOpen=false">取消</el-button><el-button type="primary" @click="importVlans">预览并追加</el-button></template>
      </el-dialog>
    </template>

    <!-- NET-07 静态路由（双栈 + 实时状态 + 批量/导入导出 + 抽屉） -->
    <template v-else-if="activeId === 'NET-07' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>静态路由</h1>
          <div class="nx-pagehead-sub">管理用户自建 IPv4 / IPv6 静态路由。最长前缀优先，同前缀按 Metric（越小越优先）；系统直连/WAN/PD/TUN 路由请在「路由表」查看。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" :loading="srRuntimeLoading" @click="loadStaticRouteRuntime">刷新</el-button>
          <el-button size="small" :disabled="readonly" @click="openStaticRouteDrawer(-1)">
            <NxIcon name="plus" :size="14" style="margin-right: 4px" />新增
          </el-button>
          <el-button size="small" type="warning" :disabled="readonly" :loading="saving" @click="startTrialApply">120 秒试生效</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">应用</el-button>
        </div>
      </div>

      <el-alert v-if="routes.error" :title="'内核路由读取失败：' + routes.error" type="warning" :closable="false" style="margin-bottom: 10px" />

      <div class="nx-notice-bar" style="margin-bottom: 10px">
        <span>摘要</span>
        <div>
          总数 <b>{{ srSummary.total }}</b> ·
          已启用 <b>{{ srSummary.enabled }}</b> ·
          实际已安装 <b>{{ srSummary.installed === null ? '未知' : srSummary.installed }}</b> ·
          未生效/异常 <b>{{ srSummary.abnormal === null ? '未知' : srSummary.abnormal }}</b>
          <span class="muted"> · 采样 {{ routes.sampledAt ? formatLocalDateTime(routes.sampledAt) : '未知' }}</span>
        </div>
        <div style="margin-left: auto; display: flex; gap: 8px">
          <el-button link size="small" type="primary" @click="emit('navigate', 'NET-08')">查看实时路由表</el-button>
          <el-button link size="small" @click="emit('navigate', 'POL-06')">路径诊断</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <div class="nx-toolbar">
          <el-radio-group v-model="srFamilyFilter" size="small">
            <el-radio-button value="all">全部</el-radio-button>
            <el-radio-button value="v4">IPv4</el-radio-button>
            <el-radio-button value="v6">IPv6</el-radio-button>
          </el-radio-group>
          <el-input v-model="srSearch" size="small" clearable placeholder="搜索名称 / 目的 CIDR / 下一跳 / 备注" style="width: 240px" />
          <el-select v-model="srIfaceFilter" size="small" clearable placeholder="全部出接口" style="width: 170px">
            <el-option v-for="opt in srIfaceOptions" :key="opt.value" :label="opt.logicalName + ' (' + opt.value + ')'" :value="opt.value" />
          </el-select>
          <el-select v-model="srStatusFilter" size="small" clearable placeholder="全部安装状态" style="width: 140px">
            <el-option label="已安装" value="installed" />
            <el-option label="未生效/异常" value="abnormal" />
            <el-option label="待应用" value="pending" />
            <el-option label="已停用" value="disabled" />
          </el-select>
          <el-button size="small" :disabled="readonly" @click="openSrImport">导入预览</el-button>
          <el-button size="small" @click="exportStaticRoutes">导出筛选结果</el-button>
        </div>

        <div v-if="selectedSrRows.length" class="nx-toolbar">
          <span>已选 {{ selectedSrRows.length }} 条</span>
          <el-button size="small" :disabled="readonly" @click="batchStaticRoutes('enable')">批量启用</el-button>
          <el-button size="small" :disabled="readonly" @click="batchStaticRoutes('disable')">批量停用</el-button>
          <el-button size="small" type="danger" :disabled="readonly" @click="batchStaticRoutes('delete')">批量删除</el-button>
        </div>

        <el-table :data="srPager.pagedItems.value" size="small" border row-key="rowKey" @selection-change="selectedSrRows = $event" empty-text="暂无符合条件的静态路由">
          <el-table-column type="selection" width="44" />
          <el-table-column type="expand" width="38">
            <template #default="{ row }">
              <div class="sr-expand-box">
                <div><b>实际状态说明：</b>{{ row.runtime.reason }}</div>
                <div v-if="row.runtime.actual" class="muted" style="margin-top: 4px">
                  内核路由表：<span class="nx-mono">{{ row.runtime.actual.table }}</span> ·
                  协议来源：<span class="nx-mono">{{ row.runtime.actual.protocol }}</span> ·
                  实际目的：<span class="nx-mono">{{ row.runtime.actual.dst }}</span> ·
                  实际下一跳：<span class="nx-mono">{{ row.runtime.actual.gateway || '直连（链路上）' }}</span> ·
                  实际出接口：<span class="nx-mono">{{ row.runtime.actual.dev }}</span> ·
                  实际 Metric：<span class="nx-mono">{{ row.runtime.actual.metric }}</span>
                </div>
                <div class="muted" style="margin-top: 4px">
                  最近同步采样：{{ routes.sampledAt ? formatLocalDateTime(routes.sampledAt) : '未知' }} ·
                  私网/明确专网静态路由优先于 TUN；普通公网例外请前往「策略中心 → 自定义路径」，对端须具备回程路由且不自动创建 ACL/NAT。
                  <el-button link size="small" type="primary" @click="emit('navigate', 'NET-08')">打开 路由表</el-button>
                  <el-button link size="small" @click="emit('navigate', 'SEC-02')">检查 ACL</el-button>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="名称" min-width="115">
            <template #default="{ row }">
              <div>{{ row.name || '静态路由 #' + (row.index + 1) }}</div>
            </template>
          </el-table-column>
          <el-table-column label="地址族" width="76">
            <template #default="{ row }">
              <StatusBadge tone="info" :label="row.family" />
            </template>
          </el-table-column>
          <el-table-column label="目的 CIDR" min-width="155">
            <template #default="{ row }">
              <span class="nx-mono">{{ row.destination }}</span>
              <el-button link size="small" @click="copyText(row.destination, '目的 CIDR')"><NxIcon name="copy" :size="12" /></el-button>
            </template>
          </el-table-column>
          <el-table-column label="下一跳" min-width="135">
            <template #default="{ row }">
              <span class="nx-mono">{{ row.gateway || '直连（链路上）' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="逻辑出接口" min-width="135">
            <template #default="{ row }">
              <div>{{ srInterfaceLabel(row.interface) }}</div>
              <span class="muted nx-mono">{{ row.interface }}</span>
            </template>
          </el-table-column>
          <el-table-column label="Metric" width="95">
            <template #default="{ row }">
              <span class="nx-mono">{{ row.metric > 0 ? row.metric : '默认' }}</span>
              <div v-if="row.metric === 0 && row.runtime.actual" class="muted nx-mono">实际 {{ row.runtime.actual.metric }}</div>
            </template>
          </el-table-column>
          <el-table-column label="启用配置" width="84">
            <template #default="{ row }">
              <StatusBadge :tone="row.disabled ? 'neutral' : 'ok'" :label="row.disabled ? '停用' : '启用'" />
            </template>
          </el-table-column>
          <el-table-column label="实际安装状态" width="112">
            <template #default="{ row }">
              <StatusBadge :tone="row.runtime.tone" :label="row.runtime.label" />
            </template>
          </el-table-column>
          <el-table-column label="备注" min-width="120" show-overflow-tooltip>
            <template #default="{ row }">
              <span class="muted">{{ row.remark || '-' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="205" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link type="primary" :disabled="readonly" @click="openStaticRouteDrawer(row.index)">编辑</el-button>
              <el-button size="small" link :disabled="readonly" @click="copyStaticRoute(row.index)">复制</el-button>
              <el-button size="small" link :disabled="readonly" @click="changeStaticRoutes([row], row.disabled ? 'enable' : 'disable')">{{ row.disabled ? '启用' : '停用' }}</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="changeStaticRoutes([row], 'delete')">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
        <div class="nx-table-footer">
          <el-pagination
            v-model:current-page="srPager.page.value"
            v-model:page-size="srPager.pageSize.value"
            :page-sizes="srPager.pageSizes"
            :total="srPager.total.value"
            layout="total, sizes, prev, pager, next"
            size="small"
          />
        </div>
      </el-card>

      <el-dialog v-model="srImportOpen" title="导入静态路由预览" width="min(700px, 95vw)">
        <p class="muted">粘贴 NexVia 导出的 JSON（<code>format: "nexvia-static-route-v1"</code>）。仅预检并追加至当前草稿，保留既有路由，不静默覆盖；应用时再执行后端完整校验。</p>
        <el-input v-model="srImportText" type="textarea" :rows="10" placeholder='{"format":"nexvia-static-route-v1","static_routes":[...]}' />
        <div v-if="srImportPreview" class="sr-import-summary">
          新增 <b>{{ srImportPreview.valid.length }}</b> 条 · 冲突 <b>{{ srImportPreview.conflicts.length }}</b> 条 · 无效 <b>{{ srImportPreview.invalid.length }}</b> 条
          <div v-for="(msg, i) in [...srImportPreview.conflicts, ...srImportPreview.invalid].slice(0, 6)" :key="i" class="muted" style="color: var(--nx-err, #c45656)">• {{ msg }}</div>
        </div>
        <el-alert v-if="srImportError" :title="srImportError" type="error" :closable="false" style="margin-top: 8px" />
        <template #footer>
          <el-button @click="srImportOpen = false">取消</el-button>
          <el-button @click="previewSrImport">预检</el-button>
          <el-button type="primary" :disabled="!srImportPreview || !srImportPreview.valid.length" @click="applySrImport">追加有效条目到草稿</el-button>
        </template>
      </el-dialog>
    </template>

    <!-- NET-08 路由表（双栈独立页签 + 简洁/高级视图 + 策略规则 + 只读路径查询 + 诊断快照导出） -->
    <template v-else-if="activeId === 'NET-08'">
      <div class="nx-pagehead">
        <div>
          <h1>实时路由表</h1>
          <div class="nx-pagehead-sub">只读查看内核当前生效的 IPv4 / IPv6 路由与策略选路规则；本页不提供任何写入、删除或清空操作。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-switch v-model="routeAdvanced" size="small" active-text="高级视图" inactive-text="简洁视图" />
          <el-switch v-model="routeAutoRefresh" size="small" active-text="自动刷新(10s)" inactive-text="手动刷新" />
          <el-button size="small" @click="openRouteLookup">路径查询</el-button>
          <el-button size="small" @click="routeExportOpen = true">导出诊断快照</el-button>
          <el-button size="small" type="primary" @click="loadRouteTableRuntime" :loading="routeLoading">刷新</el-button>
        </div>
      </div>

      <el-alert v-if="routes.error" :title="'路由表采集失败：' + routes.error" type="error" :closable="false" style="margin-bottom: 10px" />

      <div class="nx-notice-bar" style="margin-bottom: 10px">
        <StatusBadge :tone="routeCollectStatus.tone" :label="routeCollectStatus.label" />
        <div>
          采样时间：<b>{{ routes.sampledAt ? formatLocalDateTime(routes.sampledAt) : '未知' }}</b> ·
          当前视图：<b>{{ routeAdvanced ? '高级视图（全量路由表 + 策略规则）' : '简洁视图（主要转发路由，非全量表）' }}</b> ·
          当前显示 <b>{{ !routes.loaded || routes.error ? '未知' : activeFilteredRoutes.length }}</b> 条
          <span v-if="routeAdvanced"> · 策略规则 <b>{{ !routes.loaded || routes.error ? '未知' : activePolicyRules.length }}</b> 条</span>
        </div>
        <div style="margin-left: auto">
          <el-button link size="small" type="primary" @click="emit('navigate', 'NET-07')">管理静态路由</el-button>
        </div>
      </div>

      <el-tabs v-model="routeTab" type="border-card">
        <el-tab-pane :label="'IPv4 路由' + (routes.loaded && !routes.error ? ' (' + visibleV4Routes.length + ')' : '')" name="v4" />
        <el-tab-pane :label="'IPv6 路由' + (routes.loaded && !routes.error ? ' (' + visibleV6Routes.length + ')' : '')" name="v6" />

        <div class="nx-toolbar">
          <el-input v-model="routeSearch" size="small" placeholder="搜索目标 CIDR / 下一跳 / 接口 / 来源" clearable style="width: 240px" />
          <el-select v-model="routeIfaceFilter" size="small" clearable placeholder="全部接口" style="width: 140px">
            <el-option v-for="dev in routeIfaceChoices" :key="dev" :label="dev" :value="dev" />
          </el-select>
          <el-select v-model="routeSourceFilter" size="small" clearable placeholder="全部来源" style="width: 130px">
            <el-option v-for="src in ['直连', 'WAN', 'PD', '用户静态', 'TUN', '其他组件', '未知']" :key="src" :label="src" :value="src" />
          </el-select>
          <el-select v-if="routeAdvanced" v-model="routeTableFilter" size="small" clearable placeholder="全部路由表" style="width: 120px">
            <el-option v-for="tbl in routeTableChoices" :key="tbl" :label="tbl" :value="tbl" />
          </el-select>
          <el-select v-if="routeAdvanced" v-model="routeTypeFilter" size="small" clearable placeholder="全部类型" style="width: 120px">
            <el-option v-for="tp in routeTypeChoices" :key="tp" :label="tp" :value="tp" />
          </el-select>
          <el-button size="small" @click="resetRouteFilters">重置筛选</el-button>
        </div>

        <el-table :data="activeRoutePager.pagedItems.value" size="small" border row-key="key" :empty-text="routes.error ? '采集失败，无法展示路由' : '当前筛选范围内无路由记录'">
          <el-table-column type="expand" width="38">
            <template #default="{ row }">
              <div class="sr-expand-box">
                <div>
                  <b>完整目标：</b><span class="nx-mono">{{ row.dst }}</span> ·
                  <b>下一跳：</b><span class="nx-mono">{{ row.isDirect ? '直连（无下一跳）' : (row.gateway || '-') }}</span> ·
                  <b>首选源：</b><span class="nx-mono">{{ row.prefsrc || '-' }}</span>
                </div>
                <div class="muted" style="margin-top: 4px">
                  路由表：<span class="nx-mono">{{ row.table }}</span> ·
                  类型：<span class="nx-mono">{{ row.type }}</span> ·
                  内核协议：<span class="nx-mono">{{ row.protocol }}</span> ·
                  作用域：<span class="nx-mono">{{ row.scope }}</span> ·
                  Metric：<span class="nx-mono">{{ row.metric }}</span> ·
                  标志：<span class="nx-mono">{{ row.flags.length ? row.flags.join(', ') : '无' }}</span> ·
                  观测时间：{{ routes.sampledAt ? formatLocalDateTime(routes.sampledAt) : '未知' }}
                </div>
                <div class="muted" style="margin-top: 4px">
                  可识别来源：<b>{{ row.source }}</b>（已安装不代表公网或对端可达；未生效的静态路由配置请到 查看）
                  <el-button v-if="row.ownerPage" link size="small" type="primary" @click="emit('navigate', row.ownerPage)">前往{{ row.ownerLabel }} ({{ row.ownerPage }})</el-button>
                  <span v-else class="muted"> · 未知或内核内部来源不提供配置入口</span>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="目标 CIDR" min-width="175">
            <template #default="{ row }">
              <span class="nx-mono">{{ row.dst }}</span>
              <el-tag v-if="row.isDefault" size="small" type="info" style="margin-left: 4px">默认</el-tag>
              <el-button link size="small" @click="copyText(row.dst, '路由目标')"><NxIcon name="copy" :size="12" /></el-button>
            </template>
          </el-table-column>
          <el-table-column label="下一跳" min-width="145">
            <template #default="{ row }">
              <StatusBadge v-if="row.isDirect" tone="neutral" label="直连" />
              <template v-else-if="row.gateway">
                <span class="nx-mono">{{ row.gateway }}</span>
                <el-button link size="small" @click="copyText(row.gateway, '下一跳')"><NxIcon name="copy" :size="12" /></el-button>
              </template>
              <span v-else class="muted">-</span>
            </template>
          </el-table-column>
          <el-table-column label="实际出接口及归属" min-width="145">
            <template #default="{ row }">
              <div class="nx-mono">{{ row.dev }}</div>
              <div v-if="row.logicalOwner" class="muted">{{ row.logicalOwner }}</div>
            </template>
          </el-table-column>
          <el-table-column label="Metric" width="82">
            <template #default="{ row }"><span class="nx-mono">{{ row.metric }}</span></template>
          </el-table-column>
          <el-table-column label="来源" width="110">
            <template #default="{ row }">
              <div>{{ row.source }}</div>
              <el-button v-if="row.ownerPage" link size="small" type="primary" @click="emit('navigate', row.ownerPage)">{{ row.ownerPage }}</el-button>
            </template>
          </el-table-column>
          <el-table-column v-if="routeAdvanced" label="路由表" width="90">
            <template #default="{ row }"><span class="nx-mono">{{ row.table }}</span></template>
          </el-table-column>
          <el-table-column v-if="routeAdvanced" label="类型" width="95">
            <template #default="{ row }"><span class="nx-mono">{{ row.type }}</span></template>
          </el-table-column>
          <el-table-column v-if="routeAdvanced" label="协议 / 作用域" width="125">
            <template #default="{ row }"><span class="nx-mono">{{ row.protocol }} / {{ row.scope }}</span></template>
          </el-table-column>
          <el-table-column label="状态" width="100">
            <template #default="{ row }"><StatusBadge :tone="row.statusTone" :label="row.statusLabel" /></template>
          </el-table-column>
        </el-table>
        <div class="nx-table-footer">
          <el-pagination
            v-model:current-page="activeRoutePager.page.value"
            v-model:page-size="activeRoutePager.pageSize.value"
            :page-sizes="activeRoutePager.pageSizes"
            :total="activeRoutePager.total.value"
            layout="total, sizes, prev, pager, next"
            size="small"
          />
        </div>

        <template v-if="routeAdvanced">
          <el-divider content-position="left">{{ routeTab === 'v6' ? 'IPv6' : 'IPv4' }} 策略选路规则（RPDB，按内核优先级顺序）</el-divider>
          <div class="muted" style="margin-bottom: 8px">按内核实际优先级顺序展示，不等同于业务规则首条匹配；无法解析的字段保留原值或标为未知。</div>
          <el-table :data="activePolicyRules" size="small" border empty-text="当前地址族无策略规则">
            <el-table-column label="优先级" width="84"><template #default="{ row }"><span class="nx-mono">{{ row.priority }}</span></template></el-table-column>
            <el-table-column label="匹配条件" min-width="220"><template #default="{ row }"><span class="nx-mono">{{ row.matchSummary }}</span></template></el-table-column>
            <el-table-column label="查询表 / 动作" min-width="140"><template #default="{ row }"><span class="nx-mono">{{ row.actionSummary }}</span></template></el-table-column>
            <el-table-column label="协议" width="80"><template #default="{ row }"><span class="nx-mono">{{ row.protocol }}</span></template></el-table-column>
            <el-table-column label="来源" min-width="150">
              <template #default="{ row }">
                <span>{{ row.source }}</span>
                <el-button v-if="row.ownerPage" link size="small" type="primary" style="margin-left: 6px" @click="emit('navigate', row.ownerPage)">{{ row.ownerPage }}</el-button>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="84"><template #default="{ row }"><StatusBadge tone="ok" :label="row.statusLabel" /></template></el-table-column>
          </el-table>
        </template>
      </el-tabs>

      <!-- 只读路径查询抽屉 -->
      <el-drawer v-model="routeLookupOpen" title="只读内核路径查询 (ip route get)" size="min(560px, 100vw)">
        <div class="nx-notice-bar" style="margin-bottom: 12px">
          <span>ⓘ</span>
          <div>仅执行内核路由表只读查询，不发送任何探测数据包，不宣称完整业务分流或实际连通性。完整 ACL / 一级分流 / 域名推演请使用 分流诊断，真实探测请使用 DIA。</div>
        </div>
        <el-form label-position="top" size="small">
          <el-form-item label="目标 IPv4 / IPv6 地址" required>
            <el-input v-model="routeLookupForm.dst" placeholder="如 192.168.50.10 或 fd00:50::10" />
          </el-form-item>
          <el-row :gutter="12">
            <el-col :span="12">
              <el-form-item label="源地址（可选，须与目标同族）">
                <el-input v-model="routeLookupForm.from" placeholder="如 10.10.10.50" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="入接口 iif（可选，需同时填源地址）">
                <el-select v-model="routeLookupForm.iif" clearable filterable allow-create placeholder="如 br_lan1" style="width: 100%">
                  <el-option v-for="opt in srIfaceOptions" :key="opt.value" :label="opt.logicalName + ' (' + opt.value + ')'" :value="opt.value" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
          <el-form-item label="防火墙标记 fwmark（可选，如 0x10 核验 TUN 交接）">
            <el-input v-model="routeLookupForm.mark" placeholder="留空表示不带标记，如 0x10" />
          </el-form-item>
          <div style="display: flex; gap: 8px; margin-bottom: 14px">
            <el-button type="primary" :loading="routeLookupLoading" @click="runRouteLookup">执行路径查询</el-button>
            <el-button @click="routeLookupResult = null; routeLookupErr = ''">清空结果</el-button>
          </div>
        </el-form>

        <el-alert v-if="routeLookupErr" :title="routeLookupErr" type="error" :closable="false" style="margin-bottom: 12px" />

        <el-card v-if="routeLookupResult" shadow="never">
          <div style="display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px">
            <b>查询结果（{{ routeLookupResult.family.toUpperCase() }}）</b>
            <StatusBadge :tone="formatLookupActionLabel(routeLookupResult.action).tone" :label="formatLookupActionLabel(routeLookupResult.action).label" />
          </div>
          <div class="muted">查询时间：{{ formatLocalDateTime(routeLookupResult.queried_at_utc) }} · 目标：<span class="nx-mono">{{ routeLookupResult.dst }}</span></div>
          <div v-if="routeLookupResult.from || routeLookupResult.iif || routeLookupResult.mark" class="muted" style="margin-top: 4px">
            条件：
            <span v-if="routeLookupResult.from">from <span class="nx-mono">{{ routeLookupResult.from }}</span> </span>
            <span v-if="routeLookupResult.iif">iif <span class="nx-mono">{{ routeLookupResult.iif }}</span> </span>
            <span v-if="routeLookupResult.mark">mark <span class="nx-mono">{{ routeLookupResult.mark }}</span></span>
          </div>
          <div v-if="routeLookupResult.assumptions?.length" class="sr-import-summary" style="margin-top: 8px">
            <b>查询假设与边界：</b>
            <div v-for="(a, i) in routeLookupResult.assumptions" :key="i" class="muted">• {{ a }}</div>
          </div>
          <div v-if="routeLookupResult.matched && routeLookupResult.routes?.length" style="margin-top: 10px">
            <div v-for="(rt, idx) in routeLookupResult.routes" :key="idx" class="sr-expand-box" style="margin-bottom: 6px">
              <div><b>目的：</b><span class="nx-mono">{{ rt.dst || routeLookupResult.dst }}</span> · <b>下一跳：</b><span class="nx-mono">{{ rt.gateway || '直连（无下一跳）' }}</span></div>
              <div class="muted" style="margin-top: 4px">
                实际出接口：<span class="nx-mono">{{ rt.dev || '-' }}</span>
                <span v-if="resolveInterfaceOwner(String(rt.dev || ''), cfg).label">（{{ resolveInterfaceOwner(String(rt.dev || ''), cfg).label }}）</span> ·
                路由表：<span class="nx-mono">{{ rt.table || 'main' }}</span> ·
                首选源：<span class="nx-mono">{{ rt.prefsrc || '-' }}</span>
              </div>
            </div>
          </div>
          <el-alert v-else-if="routeLookupResult.error" :title="'内核返回：' + routeLookupResult.error" type="warning" :closable="false" style="margin-top: 10px" />
          <div style="margin-top: 12px; display: flex; gap: 10px">
            <el-button link size="small" type="primary" @click="routeLookupOpen = false; emit('navigate', 'POL-06')">前往完整路径推演</el-button>
            <el-button link size="small" @click="routeLookupOpen = false; emit('navigate', 'DIA-01')">前往真实连通性诊断 (DIA)</el-button>
          </div>
        </el-card>
      </el-drawer>

      <!-- 诊断快照导出对话框 -->
      <el-dialog v-model="routeExportOpen" title="导出路由表诊断快照" width="min(480px, 95vw)">
        <el-form label-position="top" size="small">
          <el-form-item label="导出范围">
            <el-radio-group v-model="routeExportScope">
              <el-radio-button value="filtered">当前筛选结果 ({{ activeFilteredRoutes.length }} 条)</el-radio-button>
              <el-radio-button value="all">当前地址族全量 ({{ activeTabAllRoutes.length }} 条)</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="隐私保护">
            <el-checkbox v-model="routeExportMask">脱敏敏感公网地址（保留 RFC1918 / ULA / 默认路由以便排障）</el-checkbox>
          </el-form-item>
          <div class="muted">导出的 JSON 仅作只读诊断快照，记录地址族、视图模式、采集时间与策略规则，不可写回配置或替代系统备份。</div>
        </el-form>
        <template #footer>
          <el-button @click="routeExportOpen = false">取消</el-button>
          <el-button type="primary" @click="exportRouteSnapshot">下载诊断快照</el-button>
        </template>
      </el-dialog>
    </template>

    <!-- POL-02 多 WAN 管理 -->
    <template v-else-if="activeId === 'POL-02' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>多 WAN 管理</h1>
          <div class="nx-pagehead-sub">配置主备 WAN 切换顺序与健康探测参数（主备容灾模式，不做负载均衡）。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" :loading="wanHealthLoading" @click="loadWanHealthRuntime">刷新</el-button>
          <el-button size="small" plain @click="emit('navigate', 'NET-02')">管理 WAN 接口</el-button>
          <el-button size="small" plain @click="emit('navigate', 'POL-03')">线路分流</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </div>

      <div v-if="cfg.wans.length <= 1" class="nx-notice-bar info" style="margin-bottom: 12px">
        <span>ⓘ</span>
        <div>当前仅配置 {{ cfg.wans.length }} 条 WAN。主备容灾切换将在「外网设置」新增第二条 WAN 后自动生效；单 WAN 场景下仍可配置健康探测参数。</div>
      </div>
      <div v-if="wanPolicyError" class="nx-error-box" style="margin-bottom: 12px">
        <span>多 WAN 策略执行异常：{{ wanPolicyError }}</span>
      </div>

      <el-card shadow="never" style="margin-bottom: 12px">
        <template #header><span>主备切换顺序</span></template>
        <el-form label-width="150px" size="small" :disabled="readonly" style="max-width: 680px">
          <el-form-item label="主用默认 WAN">
            <el-select v-model="cfg.policy.default_wan" style="width: 260px" @change="pageDirty.markDirty()">
              <el-option v-for="w in cfg.wans" :key="w.name" :label="`${w.name} (${w.interface})`" :value="w.name" />
            </el-select>
          </el-form-item>
          <el-form-item label="备用 WAN 切换顺序">
            <el-select v-model="cfg.policy.backup_wans" multiple style="width: 380px" placeholder="按优先顺序选择备用 WAN" @change="pageDirty.markDirty()">
              <el-option
                v-for="w in cfg.wans.filter((x) => x.name !== cfg?.policy.default_wan)"
                :key="w.name"
                :label="`${w.name} (${w.interface})`"
                :value="w.name"
              />
            </el-select>
          </el-form-item>
        </el-form>
        <div class="hint" style="margin-left: 0">
          主备切换按地址族（IPv4 / IPv6）独立探测与切换：默认每 10 秒探测，连续失败 3 次判定故障切往下一可用备用 WAN，恢复后按稳定窗口平滑回切，不强行中断已有健康连接。
        </div>
      </el-card>

      <el-card shadow="never">
        <template #header>
          <div style="display: flex; justify-content: space-between; align-items: center">
            <span>WAN 健康探测与实时状态</span>
            <span class="hint" style="margin: 0">每条 WAN 拥有独立路由表，IPv4/IPv6 各自汇报健康状态</span>
          </div>
        </template>
        <el-table :data="cfg.wans" size="small" border>
          <el-table-column prop="name" label="WAN" width="100" />
          <el-table-column prop="interface" label="物理接口" width="105" />
          <el-table-column label="角色" width="96">
            <template #default="{ row }">
              <StatusBadge
                :tone="row.name === cfg.policy.default_wan ? 'ok' : (cfg.policy.backup_wans || []).includes(row.name) ? 'info' : 'neutral'"
                :label="wanRoleLabel(row.name)"
              />
            </template>
          </el-table-column>
          <el-table-column prop="route_table" label="路由表" width="76" />
          <el-table-column label="IPv4 健康状态" width="150">
            <template #default="{ row }">
              <StatusBadge :tone="wanHealthBadge(row.name, 4).tone" :label="wanHealthBadge(row.name, 4).label" />
            </template>
          </el-table-column>
          <el-table-column label="IPv6 健康状态" width="150">
            <template #default="{ row }">
              <StatusBadge v-if="row.enable_ipv6_pd" :tone="wanHealthBadge(row.name, 6).tone" :label="wanHealthBadge(row.name, 6).label" />
              <span v-else class="hint" style="margin: 0">未启用 IPv6-PD</span>
            </template>
          </el-table-column>
          <el-table-column label="健康探测目标 IP" min-width="150">
            <template #default="{ row }">
              <el-input size="small" v-model="row.health_probe_target" :disabled="readonly" placeholder="223.5.5.5" @input="pageDirty.markDirty()" />
            </template>
          </el-table-column>
          <el-table-column label="探测间隔（秒）" width="130">
            <template #default="{ row }">
              <el-input-number size="small" v-model="row.health_interval_sec" :min="3" :max="300" :disabled="readonly" style="width: 100%" @change="pageDirty.markDirty()" />
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- POL-03 线路分流 -->
    <template v-else-if="activeId === 'POL-03' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>线路分流</h1>
          <div class="nx-pagehead-sub">按首条匹配将指定来源/目的网段或 IP 地址组绑定到目标 WAN；严格线路断线时保持黑洞保护不越权回退。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" :loading="wanHealthLoading" @click="loadWanHealthRuntime">刷新线路状态</el-button>
          <el-button size="small" type="primary" plain :disabled="readonly" @click="openLineRuleDrawer(-1)">
            <NxIcon name="plus" :size="14" style="margin-right: 4px" />新增规则
          </el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">应用</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <div class="nx-table-toolbar">
          <div class="nx-table-toolbar-left" style="display: flex; gap: 8px; align-items: center; flex-wrap: wrap">
            <el-input v-model="lineRuleSearch" size="small" clearable placeholder="搜索规则名 / IP / IP 地址组 / WAN" style="width: 260px" />
          </div>
          <div class="nx-table-toolbar-right">
            <span style="font-size: 12px; color: var(--nx-muted)">按行顺序首条匹配生效，请通过「上移 / 下移」调整实际执行优先级</span>
          </div>
        </div>
        <el-table :data="filteredLineRules" size="small" border empty-text="暂无线路分流规则">
          <el-table-column label="顺序" width="60">
            <template #default="{ row }"><span class="nx-mono">#{{ row.index + 1 }}</span></template>
          </el-table-column>
          <el-table-column label="规则名称" min-width="130">
            <template #default="{ row }"><strong>{{ row.rule.name }}</strong></template>
          </el-table-column>
          <el-table-column label="来源（IP 组 / 终端 / CIDR）" min-width="170">
            <template #default="{ row }">
              <div style="display: flex; gap: 6px; align-items: center; flex-wrap: wrap">
                <el-tag v-if="row.rule.src_group" size="small" type="info" effect="plain">组: {{ row.rule.src_group }}</el-tag>
                <span v-if="row.rule.src_cidr" class="nx-mono">{{ row.rule.src_cidr }}</span>
                <span v-if="!row.rule.src_group && !row.rule.src_cidr" class="hint" style="margin: 0">任意来源</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="目的（地址库 / IP 组 / CIDR）" min-width="180">
            <template #default="{ row }">
              <div style="display: flex; gap: 6px; align-items: center; flex-wrap: wrap">
                <el-tag v-if="row.rule.dst_ip_list" size="small" type="primary" effect="plain">地址库: {{ lineIPListLabel(row.rule.dst_ip_list) }}</el-tag>
                <el-tag v-if="row.rule.dst_group" size="small" type="info" effect="plain">组: {{ row.rule.dst_group }}</el-tag>
                <span v-if="row.rule.dst_cidr" class="nx-mono">{{ row.rule.dst_cidr }}</span>
                <span v-if="!row.rule.dst_ip_list && !row.rule.dst_group && !row.rule.dst_cidr" class="hint" style="margin: 0">任意目的</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="目标 WAN" width="160">
            <template #default="{ row }">
              <div style="display: flex; gap: 6px; align-items: center; flex-wrap: wrap">
                <span class="nx-mono">{{ row.rule.target_wan }}</span>
                <StatusBadge :tone="wanHealthBadge(row.rule.target_wan, 4).tone" :label="wanHealthBadge(row.rule.target_wan, 4).shortLabel" />
              </div>
            </template>
          </el-table-column>
          <el-table-column label="故障策略" width="136">
            <template #default="{ row }">
              <StatusBadge :tone="row.rule.strict ? 'warn' : 'ok'" :label="row.rule.strict ? '严格黑洞不回退' : '故障回退主备'" />
            </template>
          </el-table-column>
          <el-table-column width="235" label="操作" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link :disabled="readonly || Boolean(lineRuleSearch.trim()) || row.index === 0" @click="moveRule(cfg.policy.line_rules, row.rule, -1)">上移</el-button>
              <el-button size="small" link :disabled="readonly || Boolean(lineRuleSearch.trim()) || row.index === (cfg.policy.line_rules?.length || 1) - 1" @click="moveRule(cfg.policy.line_rules, row.rule, 1)">下移</el-button>
              <el-button size="small" link :disabled="readonly" @click="copyLineRule(row.index)">复制</el-button>
              <el-button size="small" link type="primary" :disabled="readonly" @click="openLineRuleDrawer(row.index)">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="deleteLineRule(row.index, row.rule.name)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="nx-notice-bar info" style="margin-top: 12px">
          <span>ⓘ</span>
          <div style="display: flex; gap: 10px; align-items: center; flex-wrap: wrap">
            <span>默认兜底：未命中以上线路分流规则的流量，统一交由「多 WAN 管理」当前默认主用 WAN（<b>{{ cfg.policy.default_wan || '未设置' }}</b>）及备用顺序处理。</span>
            <el-button link type="primary" size="small" @click="emit('navigate', 'POL-02')">前往 多 WAN 管理</el-button>
          </div>
        </div>
      </el-card>
    </template>

    <!-- SEC-02 ACL 访问控制（筛选 + 排序 + 抽屉） -->
    <template v-else-if="activeId === 'SEC-02' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>ACL 访问控制</h1>
          <div class="nx-pagehead-sub">统一访问控制规则列表，按顺序首条匹配；拒绝规则同时阻断新旧连接，不可绕过基础防火墙底线。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" :disabled="readonly" @click="openAclDrawer(-1)">
            <NxIcon name="plus" :size="14" style="margin-right: 4px" />新增规则
          </el-button>
          <el-button size="small" type="warning" :disabled="readonly" :loading="saving" @click="startTrialApply">120 秒试生效</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">应用</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <div class="nx-toolbar">
          <div style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-select v-model="aclDirFilter" size="small" style="width: 130px">
              <el-option label="全部方向" value="all" />
              <el-option label="转发 (forward)" value="forward" />
              <el-option label="本机输入 (input)" value="input" />
            </el-select>
            <el-select v-model="aclActionFilter" size="small" style="width: 130px">
              <el-option label="全部动作" value="all" />
              <el-option label="DROP (丢弃)" value="drop" />
              <el-option label="REJECT (拒绝)" value="reject" />
              <el-option label="ACCEPT (放行)" value="accept" />
            </el-select>
            <el-input v-model="aclSearch" size="small" placeholder="搜索规则名 / 对象 / CIDR / 备注" clearable style="width: 240px" />
          </div>
          <span class="muted">共 {{ filteredAcls.length }} / {{ (cfg.security.acl_rules || []).length }} 条规则 · 严格按顺序首条匹配生效</span>
        </div>

        <el-table :data="filteredAcls" size="small" border empty-text="暂无自定义 ACL 规则（默认遵循 区域安全策略）">
          <el-table-column label="顺序" width="56">
            <template #default="{ row }"><span class="nx-mono">#{{ (cfg.security.acl_rules || []).indexOf(row) + 1 }}</span></template>
          </el-table-column>
          <el-table-column label="启用" width="66">
            <template #default="{ row }">
              <el-switch :model-value="!row.disabled" :disabled="readonly" @change="(v: any) => { row.disabled = !v }" />
            </template>
          </el-table-column>
          <el-table-column label="规则名称 / 方向" min-width="145">
            <template #default="{ row }">
              <div><strong>{{ row.name }}</strong></div>
              <div class="muted" style="font-size: 11px">{{ row.direction === 'input' ? '本机输入 (input)' : '转发 (forward)' }}</div>
            </template>
          </el-table-column>
          <el-table-column label="来源条件" min-width="165">
            <template #default="{ row }">
              <div style="display: flex; gap: 4px; flex-wrap: wrap; align-items: center">
                <el-tag v-if="row.src_device_group" size="small" type="success" effect="plain">设备组: {{ row.src_device_group }}</el-tag>
                <el-tag v-if="row.src_group" size="small" type="info" effect="plain">IP组: {{ row.src_group }}</el-tag>
                <span v-if="row.src_cidr" class="nx-mono">{{ row.src_cidr }}</span>
                <span v-if="!row.src_device_group && !row.src_group && !row.src_cidr" class="muted">任意</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="目的条件" min-width="155">
            <template #default="{ row }">
              <div style="display: flex; gap: 4px; flex-wrap: wrap; align-items: center">
                <el-tag v-if="row.dst_group" size="small" type="info" effect="plain">IP组: {{ row.dst_group }}</el-tag>
                <span v-if="row.dst_cidr" class="nx-mono">{{ row.dst_cidr }}</span>
                <span v-if="!row.dst_group && !row.dst_cidr" class="muted">任意</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="协议 / 端口 / 时间" min-width="145">
            <template #default="{ row }">
              <div style="display: flex; gap: 4px; flex-wrap: wrap; align-items: center">
                <span class="nx-mono">{{ row.proto || 'any' }}{{ row.dst_port ? ':' + row.dst_port : '' }}</span>
                <el-tag v-if="row.port_group" size="small" effect="plain">端口: {{ row.port_group }}</el-tag>
                <el-tag v-if="row.time_group" size="small" type="info" effect="plain">时间: {{ row.time_group }}</el-tag>
                <el-tag v-if="row.expires_at" size="small" type="warning" effect="plain">限时</el-tag>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="动作" width="95">
            <template #default="{ row }">
              <StatusBadge
                :tone="row.action === 'accept' ? 'ok' : row.action === 'reject' ? 'warn' : 'err'"
                :label="String(row.action || 'drop').toUpperCase()"
              />
            </template>
          </el-table-column>
          <el-table-column label="操作" width="225" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link :disabled="readonly || aclFilterActive" @click="moveRule(cfg.security.acl_rules, row, -1)">上移</el-button>
              <el-button size="small" link :disabled="readonly || aclFilterActive" @click="moveRule(cfg.security.acl_rules, row, 1)">下移</el-button>
              <el-button size="small" link :disabled="readonly" @click="copyAclRule((cfg.security.acl_rules || []).indexOf(row))">复制</el-button>
              <el-button size="small" link type="primary" :disabled="readonly" @click="openAclDrawer((cfg.security.acl_rules || []).indexOf(row))">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="deleteAclRule((cfg.security.acl_rules || []).indexOf(row), row.name)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="nx-notice-bar info" style="margin-top: 12px">
          <span>ⓘ</span>
          <div style="display: flex; gap: 10px; align-items: center; flex-wrap: wrap">
            <span>区域默认兜底：未命中以上用户规则的流量遵循「基础防火墙」默认策略（WAN 入站默认拒绝、跨 LAN {{ cfg.security.cross_lan_isolated ? '默认隔离' : '允许互访' }}）。</span>
            <el-button link type="primary" size="small" @click="emit('navigate', 'SEC-01')">查看基础防火墙</el-button>
          </div>
        </div>
      </el-card>
    </template>

    <!-- SEC-04 端口映射（双页签 + 抽屉） -->
    <template v-else-if="activeId === 'SEC-04' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>端口映射</h1>
          <div class="nx-pagehead-sub">管理 IPv4 端口映射（DNAT）与 IPv6 原生公网入站放行；入站回程自动豁免不进入代理通道，NAT 回流默认关闭。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" :disabled="readonly" @click="openPfDrawer(-1, pfTab === 'v6')">
            ＋ 新增{{ pfTab === 'v6' ? ' IPv6 入站放行' : ' IPv4 端口映射' }}
          </el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </div>

      <div class="nx-kpi-grid" style="margin-bottom: 12px">
        <div class="nx-kpi-card"><div class="nx-kpi-label">IPv4 端口映射 (DNAT)</div><div class="nx-kpi-val">{{ ipv4PortForwards.length }} 条</div></div>
        <div class="nx-kpi-card"><div class="nx-kpi-label">IPv6 原生入站放行</div><div class="nx-kpi-val">{{ ipv6PortForwards.length }} 条</div></div>
        <div class="nx-kpi-card"><div class="nx-kpi-label">开启 NAT 回流</div><div class="nx-kpi-val">{{ ipv4PortForwards.filter((x) => x.rule.hairpin_nat).length }} 条</div></div>
      </div>

      <el-tabs v-model="pfTab" type="border-card">
        <el-tab-pane :label="`IPv4 端口映射 (${ipv4PortForwards.length})`" name="v4">
          <el-table :data="ipv4PortForwards" size="small" border empty-text="暂无 IPv4 端口映射规则（默认无公网入口，不影响正常上网）">
            <el-table-column label="名称" width="130"><template #default="{ row }"><strong>{{ row.rule.name }}</strong></template></el-table-column>
            <el-table-column label="WAN" width="90"><template #default="{ row }">{{ row.rule.wan_name }}</template></el-table-column>
            <el-table-column label="协议" width="76"><template #default="{ row }"><span class="nx-badge info">{{ String(row.rule.proto || 'tcp').toUpperCase() }}</span></template></el-table-column>
            <el-table-column label="外部入口" width="150"><template #default="{ row }"><span class="nx-mono">{{ row.rule.wan_ip || 'WAN 动态地址' }}:{{ row.rule.ext_port }}</span></template></el-table-column>
            <el-table-column label="内网目标" min-width="160"><template #default="{ row }"><span class="nx-mono">{{ row.rule.int_ip }}:{{ row.rule.int_port }}</span></template></el-table-column>
            <el-table-column label="NAT 回流" width="96">
              <template #default="{ row }"><StatusBadge :tone="row.rule.hairpin_nat ? 'warn' : 'neutral'" :label="row.rule.hairpin_nat ? '已开启' : '关闭'" /></template>
            </el-table-column>
            <el-table-column label="操作" width="175" fixed="right">
              <template #default="{ row }">
                <el-button size="small" link :disabled="readonly" @click="copyPfRule(row.index)">复制</el-button>
                <el-button size="small" link type="primary" :disabled="readonly" @click="openPfDrawer(row.index, false)">编辑</el-button>
                <el-button size="small" link type="danger" :disabled="readonly" @click="deletePfRule(row.index, row.rule.name)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane :label="`IPv6 原生入站放行 (${ipv6PortForwards.length})`" name="v6">
          <div class="nx-notice-bar info" style="margin-bottom: 12px">
            <span>ⓘ</span>
            <div>IPv6 采用原生公网地址直达（零 NAT66、无外部端口转换、无 NAT 回流），本页签直接生成受控 WAN → LAN IPv6 入站放行规则，删除规则同步撤销放行。</div>
          </div>
          <el-table :data="ipv6PortForwards" size="small" border empty-text="暂无 IPv6 原生入站放行规则">
            <el-table-column label="名称" width="130"><template #default="{ row }"><strong>{{ row.rule.name }}</strong></template></el-table-column>
            <el-table-column label="WAN" width="90"><template #default="{ row }">{{ row.rule.wan_name }}</template></el-table-column>
            <el-table-column label="协议" width="76"><template #default="{ row }"><span class="nx-badge info">{{ String(row.rule.proto || 'tcp').toUpperCase() }}</span></template></el-table-column>
            <el-table-column label="目标 IPv6 地址与端口" min-width="220"><template #default="{ row }"><span class="nx-mono">[{{ row.rule.int_ip }}]:{{ row.rule.int_port }}</span></template></el-table-column>
            <el-table-column label="操作" width="140" fixed="right">
              <template #default="{ row }">
                <el-button size="small" link type="primary" :disabled="readonly" @click="openPfDrawer(row.index, true)">编辑</el-button>
                <el-button size="small" link type="danger" :disabled="readonly" @click="deletePfRule(row.index, row.rule.name)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </template>

    <!-- SEC-05 ARP / NDP 邻居（三页签 + 搜索 + 一键转静态） -->
    <template v-else-if="activeId === 'SEC-05' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>ARP / NDP 邻居管理</h1>
          <div class="nx-pagehead-sub">实时查看 IPv4 ARP 与 IPv6 NDP 邻居表，并管理静态 IP-MAC 绑定（静态邻居不等同 DHCP 静态租约）。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" plain @click="emit('navigate', 'NET-05')">DHCP 静态租约</el-button>
          <el-button size="small" @click="loadNeighbors">刷新实时邻居</el-button>
          <el-button size="small" :disabled="readonly" @click="openNeighborDrawer(-1)">＋ 新增静态绑定</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存静态绑定</el-button>
        </div>
      </div>

      <div class="nx-kpi-grid" style="margin-bottom: 12px">
        <div class="nx-kpi-card"><div class="nx-kpi-label">IPv4 ARP 邻居</div><div class="nx-kpi-val">{{ neighbors.arp.length }}</div></div>
        <div class="nx-kpi-card"><div class="nx-kpi-label">IPv6 NDP 邻居</div><div class="nx-kpi-val">{{ neighbors.ndp.length }}</div></div>
        <div class="nx-kpi-card"><div class="nx-kpi-label">静态 IP-MAC 绑定</div><div class="nx-kpi-val">{{ (cfg.security.static_neighbors || []).length }}</div></div>
      </div>

      <el-tabs v-model="neighTab" type="border-card">
        <el-tab-pane label="IPv4 ARP 实时邻居" name="arp">
          <div class="nx-toolbar">
            <el-input v-model="neighSearch" size="small" placeholder="搜索 IP、MAC、终端名或接口" clearable style="max-width: 280px" />
          </div>
          <el-table :data="arpPager.pagedItems.value" size="small" border empty-text="暂无 ARP 邻居">
            <el-table-column label="IPv4" width="150"><template #default="{ row }"><span class="nx-mono">{{ row.dst }}</span></template></el-table-column>
            <el-table-column label="MAC" width="165"><template #default="{ row }"><span class="nx-mono">{{ row.lladdr || '未知' }}</span></template></el-table-column>
            <el-table-column label="关联终端" min-width="130"><template #default="{ row }">{{ resolveNeighborDeviceName(row.dst, row.lladdr) || '-' }}</template></el-table-column>
            <el-table-column prop="dev" label="接口" width="110" />
            <el-table-column label="状态" width="130"><template #default="{ row }">{{ formatNeighborState(row.state) }}</template></el-table-column>
            <el-table-column label="操作" width="130" fixed="right">
              <template #default="{ row }">
                <el-button size="small" link type="primary" :disabled="readonly || !row.lladdr" @click="prefillStaticNeighbor(row)">加入静态绑定</el-button>
              </template>
            </el-table-column>
          </el-table>
          <div class="nx-table-footer">
            <el-pagination
              v-model:current-page="arpPager.page.value"
              v-model:page-size="arpPager.pageSize.value"
              :page-sizes="arpPager.pageSizes"
              :total="arpPager.total.value"
              layout="total, sizes, prev, pager, next"
              size="small"
            />
          </div>
        </el-tab-pane>

        <el-tab-pane label="IPv6 NDP 实时邻居" name="ndp">
          <div class="nx-toolbar">
            <el-input v-model="neighSearch" size="small" placeholder="搜索 IPv6、MAC、终端名或接口" clearable style="max-width: 280px" />
          </div>
          <el-table :data="ndpPager.pagedItems.value" size="small" border empty-text="暂无 NDP 邻居">
            <el-table-column label="IPv6" min-width="220"><template #default="{ row }"><span class="nx-mono">{{ row.dst }}</span></template></el-table-column>
            <el-table-column label="MAC" width="165"><template #default="{ row }"><span class="nx-mono">{{ row.lladdr || '未知' }}</span></template></el-table-column>
            <el-table-column label="关联终端" width="130"><template #default="{ row }">{{ resolveNeighborDeviceName(row.dst, row.lladdr) || '-' }}</template></el-table-column>
            <el-table-column prop="dev" label="接口" width="110" />
            <el-table-column label="状态" width="120"><template #default="{ row }">{{ formatNeighborState(row.state) }}</template></el-table-column>
            <el-table-column label="操作" width="130" fixed="right">
              <template #default="{ row }">
                <el-button size="small" link type="primary" :disabled="readonly || !row.lladdr" @click="prefillStaticNeighbor(row)">加入静态绑定</el-button>
              </template>
            </el-table-column>
          </el-table>
          <div class="nx-table-footer">
            <el-pagination
              v-model:current-page="ndpPager.page.value"
              v-model:page-size="ndpPager.pageSize.value"
              :page-sizes="ndpPager.pageSizes"
              :total="ndpPager.total.value"
              layout="total, sizes, prev, pager, next"
              size="small"
            />
          </div>
        </el-tab-pane>

        <el-tab-pane label="静态 IP-MAC 绑定" name="static">
          <el-table :data="cfg.security.static_neighbors || []" size="small" border empty-text="暂无静态 ARP/NDP 绑定">
            <el-table-column label="接口" width="120"><template #default="{ row }"><span class="nx-mono">{{ row.interface }}</span></template></el-table-column>
            <el-table-column label="IP 地址" width="180"><template #default="{ row }"><span class="nx-mono">{{ row.ip }}</span></template></el-table-column>
            <el-table-column label="MAC 地址" width="170"><template #default="{ row }"><span class="nx-mono">{{ row.mac }}</span></template></el-table-column>
            <el-table-column prop="remark" label="备注" />
            <el-table-column label="操作" width="130" fixed="right">
              <template #default="{ $index, row }">
                <el-button size="small" link type="primary" :disabled="readonly" @click="openNeighborDrawer($index)">编辑</el-button>
                <el-button size="small" link type="danger" :disabled="readonly" @click="deleteStaticNeighbor($index, row.ip)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </template>

    <!-- SEC-06 访问限制（快捷入口 + 抽屉） -->
    <template v-else-if="activeId === 'SEC-06' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>访问限制</h1>
          <div class="nx-pagehead-sub">针对指定终端快速配置禁止公网访问或域名拦截；与系统 ACL 和 DNS 安全统一生效，不产生隐藏优先级。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" plain @click="emit('navigate', 'SEC-02')">统一 ACL</el-button>
          <el-button size="small" plain @click="emit('navigate', 'DNS-06')">DNS 安全</el-button>
          <el-button size="small" :disabled="readonly" @click="openRestrictionDrawer(-1)">＋ 新增访问限制</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </div>

      <div class="nx-kpi-grid" style="margin-bottom: 12px">
        <div class="nx-kpi-card"><div class="nx-kpi-label">已启用限制规则</div><div class="nx-kpi-val">{{ (cfg.security.access_restrictions || []).filter((r) => r.enabled).length }} / {{ (cfg.security.access_restrictions || []).length }}</div></div>
        <div class="nx-kpi-card"><div class="nx-kpi-label">禁网终端规则</div><div class="nx-kpi-val">{{ (cfg.security.access_restrictions || []).filter((r) => r.enabled && r.block_wan).length }}</div></div>
        <div class="nx-kpi-card"><div class="nx-kpi-label">拦截域名总数</div><div class="nx-kpi-val">{{ (cfg.security.access_restrictions || []).reduce((n, r) => n + (r.enabled ? (r.block_domains || []).length : 0), 0) }}</div></div>
      </div>

      <el-card shadow="never">
        <div class="nx-toolbar">
          <el-input v-model="restSearch" size="small" clearable placeholder="搜索规则名 / 终端 IP / 域名" style="max-width: 260px" />
          <span class="muted">禁网立即限制匹配新旧连接；解除仅撤销本规则，不影响其他 ACL</span>
        </div>
        <el-table :data="filteredRestrictions" size="small" border empty-text="暂无快捷访问限制规则（默认允许正常联网）">
          <el-table-column label="规则名称" width="150"><template #default="{ row }"><strong>{{ row.rule.name }}</strong></template></el-table-column>
          <el-table-column label="作用范围 / 目标终端 IP" width="180">
            <template #default="{ row }">
              <span class="nx-mono">{{ row.rule.client_ip || '全部终端' }}</span>
              <el-tag v-if="row.rule.lan_name" size="small" type="info" effect="plain" style="margin-left: 4px">{{ row.rule.lan_name }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="禁止公网" width="100">
            <template #default="{ row }"><StatusBadge :tone="row.rule.block_wan ? 'err' : 'neutral'" :label="row.rule.block_wan ? '已禁网' : '未禁网'" /></template>
          </el-table-column>
          <el-table-column label="拦截域名列表">
            <template #default="{ row }"><span class="nx-mono">{{ (row.rule.block_domains || []).join(', ') || '-' }}</span></template>
          </el-table-column>
          <el-table-column label="启用" width="80">
            <template #default="{ row }"><el-switch v-model="row.rule.enabled" :disabled="readonly" /></template>
          </el-table-column>
          <el-table-column label="操作" width="175" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link :disabled="readonly" @click="copyRestriction(row.index)">复制</el-button>
              <el-button size="small" link type="primary" :disabled="readonly" @click="openRestrictionDrawer(row.index)">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="deleteRestriction(row.index, row.rule.name)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- SEC-07 高级安全（三页签） -->
    <template v-else-if="activeId === 'SEC-07' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>高级安全</h1>
          <div class="nx-pagehead-sub">轻量基础防护概览与单 IP 并发连接数上限保护；默认记录告警不自动封禁，人工处置统一走 ACL。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" plain @click="emit('navigate', 'MON-03')">连接监控</el-button>
          <el-button size="small" plain @click="emit('navigate', 'LOG-05')">安全告警</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </div>

      <div class="nx-kpi-grid" style="margin-bottom: 12px">
        <div class="nx-kpi-card"><div class="nx-kpi-label">基础防火墙状态</div><div style="margin-top: 4px"><StatusBadge tone="ok" label="WAN 默认拒绝已启用" /></div></div>
        <div class="nx-kpi-card"><div class="nx-kpi-label">单 IP 并发连接限制</div><div style="margin-top: 4px"><StatusBadge :tone="(cfg.security.conn_limit_per_ip || 0) > 0 ? 'warn' : 'neutral'" :label="(cfg.security.conn_limit_per_ip || 0) > 0 ? `上限 ${cfg.security.conn_limit_per_ip}` : '已关闭（仅监控）'" /></div></div>
        <div class="nx-kpi-card"><div class="nx-kpi-label">ACL 规则总数</div><div class="nx-kpi-val">{{ (cfg.security.acl_rules || []).length }} 条</div></div>
      </div>

      <el-tabs v-model="advSecTab" type="border-card">
        <el-tab-pane label="单 IP 连接数上限" name="connlimit">
          <el-form label-width="210px" size="small" :disabled="readonly">
            <el-form-item label="单 IP 最大并发连接数">
              <div style="display: flex; gap: 8px; align-items: center; flex-wrap: wrap">
                <el-input-number v-model="cfg.security.conn_limit_per_ip" :min="0" :max="65535" />
                <el-button size="small" @click="cfg.security.conn_limit_per_ip = 0">关闭 (0)</el-button>
                <el-button size="small" @click="cfg.security.conn_limit_per_ip = 2048">宽松 (2048)</el-button>
                <el-button size="small" @click="cfg.security.conn_limit_per_ip = 1024">常规 (1024)</el-button>
                <el-button size="small" @click="cfg.security.conn_limit_per_ip = 512">严格 (512)</el-button>
              </div>
              <div class="hint" style="margin-left: 0; margin-top: 4px">设为 0 表示关闭限制（默认关闭，避免误伤 P2P 或高并发终端）；本限制控制单 IP 内核连接跟踪数，不等同宽带限速。</div>
            </el-form-item>
          </el-form>
        </el-tab-pane>
        <el-tab-pane label="防护与人工处置边界" name="guard">
          <div class="nx-notice-bar info" style="margin-bottom: 10px">
            <span>ⓘ</span>
            <div>本页配置直接下发至内核防火墙 `connlimit_v4`/`connlimit_v6` 动态集合，不通过界面自动修改全局内核参数，也不开启自动封禁。</div>
          </div>
          <div style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-button size="small" @click="emit('navigate', 'SEC-01')">查看基础防火墙</el-button>
            <el-button size="small" type="primary" plain @click="emit('navigate', 'SEC-02')">前往 ACL 人工处置</el-button>
            <el-button size="small" @click="emit('navigate', 'MON-03')">连接监控</el-button>
            <el-button size="small" @click="emit('navigate', 'LOG-05')">告警中心</el-button>
          </div>
        </el-tab-pane>
      </el-tabs>
    </template>

    <!-- DNS-04 系统解析策略（排序 + 抽屉） -->
    <template v-else-if="activeId === 'DNS-04' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>系统解析策略</h1>
          <div class="nx-pagehead-sub">按顺序首条匹配为指定域名配置专用上游 DNS，或根据客户端实际响应与 TTL 派生直连授权；共享地址存在冲突时保持默认路径。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" plain @click="emit('navigate', 'DNS-03')">默认上游</el-button>
          <el-button size="small" :disabled="readonly" @click="openDnsPolDrawer(-1)">＋ 新增解析策略</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <div class="nx-toolbar" style="flex-wrap: wrap">
          <div style="display: flex; gap: 8px; align-items: center; flex-wrap: wrap">
            <el-input v-model="dnsPolSearch" size="small" clearable placeholder="搜索策略名 / 域名 / 上游" style="width: 240px" />
            <span class="muted">域名派生授权门 · {{ dnsAssociationGateLabel }}</span>
          </div>
          <el-button size="small" @click="loadDNSAssociationGate">刷新</el-button>
        </div>
        <el-table :data="filteredDnsPolicies" size="small" border empty-text="暂无自定义域名解析策略">
          <el-table-column label="顺序" width="60"><template #default="{ row }"><span class="nx-mono">#{{ row.index + 1 }}</span></template></el-table-column>
          <el-table-column label="策略名称" width="150"><template #default="{ row }"><strong>{{ row.rule.name }}</strong></template></el-table-column>
          <el-table-column label="匹配域名"><template #default="{ row }"><span class="nx-mono">{{ row.rule.domain }}</span></template></el-table-column>
          <el-table-column label="指定上游"><template #default="{ row }"><span class="nx-mono">{{ row.rule.upstream || '跟随系统默认上游' }}</span></template></el-table-column>
          <el-table-column label="直连关联配置" width="120">
            <template #default="{ row }"><StatusBadge :tone="row.rule.direct_nftset ? 'ok' : 'neutral'" :label="row.rule.direct_nftset ? '已启用' : '关闭'" /></template>
          </el-table-column>
          <el-table-column label="操作" width="220" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link :disabled="readonly || Boolean(dnsPolSearch.trim()) || row.index === 0" @click="moveRule(cfg.dns.resolve_policies, row.rule, -1)">上移</el-button>
              <el-button size="small" link :disabled="readonly || Boolean(dnsPolSearch.trim()) || row.index === (cfg.dns.resolve_policies?.length || 1) - 1" @click="moveRule(cfg.dns.resolve_policies, row.rule, 1)">下移</el-button>
              <el-button size="small" link :disabled="readonly" @click="copyDnsPol(row.index)">复制</el-button>
              <el-button size="small" link type="primary" :disabled="readonly" @click="openDnsPolDrawer(row.index)">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="deleteDnsPol(row.index, row.rule.name)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
        <div class="nx-notice-bar info" style="margin-top: 12px">
          <span>ⓘ</span>
          <div style="display: flex; gap: 10px; align-items: center; flex-wrap: wrap">
            <span>默认兜底：未命中以上域名规则的公网解析，统一交由「系统上游 DNS」当前活动方案（<b>{{ cfg.dns.active_upstream_group || 'default' }}</b>）执行。</span>
            <el-button link type="primary" size="small" @click="emit('navigate', 'DNS-03')">前往 上游 DNS</el-button>
          </div>
        </div>
      </el-card>
    </template>

    <!-- DNS-06 DNS 安全 -->
    <template v-else-if="activeId === 'DNS-06' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>DNS 安全</h1>
          <div class="nx-pagehead-sub">管理防 DNS 重绑定、DNSSEC 校验、明文降级禁止、外部 53 端口阻断，并与「访问限制」共享域名拦截配置。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" plain @click="emit('navigate', 'SEC-06')">访问限制</el-button>
          <el-button size="small" plain @click="emit('navigate', 'DNS-07')">DNS 诊断</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitConfig">保存并应用</el-button>
        </div>
      </div>

      <div class="nx-kpi-grid" style="margin-bottom: 12px">
        <div class="nx-kpi-card"><div class="nx-kpi-label">重绑定保护</div><div style="margin-top: 4px"><StatusBadge :tone="rebindProt ? 'ok' : 'warn'" :label="rebindProt ? '已开启' : '已关闭'" /></div></div>
        <div class="nx-kpi-card"><div class="nx-kpi-label">DNSSEC 校验</div><div style="margin-top: 4px"><StatusBadge :tone="cfg.dns.enable_dnssec ? 'ok' : 'neutral'" :label="cfg.dns.enable_dnssec ? '已开启' : '未开启'" /></div></div>
        <div class="nx-kpi-card"><div class="nx-kpi-label">防明文降级</div><div style="margin-top: 4px"><StatusBadge :tone="cfg.dns.no_plaintext_fallback ? 'ok' : 'warn'" :label="cfg.dns.no_plaintext_fallback ? '严格禁止' : '允许明文'" /></div></div>
        <div class="nx-kpi-card"><div class="nx-kpi-label">阻断外部 53</div><div style="margin-top: 4px"><StatusBadge :tone="cfg.dns.block_external_dns53 ? 'ok' : 'neutral'" :label="cfg.dns.block_external_dns53 ? '已强制拦截' : '默认允许'" /></div></div>
      </div>

      <el-card shadow="never" style="margin-bottom: 12px">
        <template #header><span>DNS 安全基线开关</span></template>
        <el-form label-width="220px" size="small" :disabled="readonly">
          <el-form-item label="DNS 重绑定保护">
            <el-switch v-model="rebindProt" />
            <span class="hint">阻止外部域名解析返回内网私有地址，防范 DNS 重绑定攻击</span>
          </el-form-item>
          <el-form-item label="启用 DNSSEC 完整性校验">
            <el-switch v-model="cfg.dns.enable_dnssec" />
            <span class="hint">由本机递归解析器验证 DNS 应答签名，防范缓存投毒</span>
          </el-form-item>
          <el-form-item label="严格禁止上游明文降级">
            <el-switch v-model="cfg.dns.no_plaintext_fallback" />
            <span class="hint">加密上游不可达时不自动降级为明文 UDP 53 查询</span>
          </el-form-item>
          <el-form-item label="阻断局域网直连外部 53 端口">
            <el-switch v-model="cfg.dns.block_external_dns53" />
            <span class="hint">默认关闭；开启后强制局域网终端仅通过本机 DNS 解析，防止绕过</span>
          </el-form-item>
        </el-form>
      </el-card>

      <el-card shadow="never">
        <template #header>
          <div style="display: flex; justify-content: space-between; align-items: center">
            <span>共享域名拦截列表（与 共享同一配置）</span>
            <el-button link type="primary" size="small" @click="emit('navigate', 'SEC-06')">前往 编辑</el-button>
          </div>
        </template>
        <el-table :data="(cfg.security.access_restrictions || []).filter((r) => (r.block_domains || []).length > 0)" size="small" border empty-text="当前未配置域名拦截规则">
          <el-table-column prop="name" label="规则名称" width="150" />
          <el-table-column label="作用终端 IP" width="150"><template #default="{ row }"><span class="nx-mono">{{ row.client_ip || '全部' }}</span></template></el-table-column>
          <el-table-column label="拦截域名"><template #default="{ row }"><span class="nx-mono">{{ (row.block_domains || []).join(', ') }}</span></template></el-table-column>
          <el-table-column label="状态" width="90">
            <template #default="{ row }"><StatusBadge :tone="row.enabled ? 'ok' : 'neutral'" :label="row.enabled ? '已启用' : '已停用'" /></template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- VLAN 抽屉 -->
    <el-drawer v-model="vlanDrawerOpen" :title="vlanEditIdx < 0 ? '新增 802.1Q VLAN' : '编辑 VLAN'" size="min(500px, 100vw)">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="名称（显示别名）"><el-input v-model="vlanDraft.name" maxlength="64" /></el-form-item>
        <el-form-item label="父物理接口"><el-select v-model="vlanDraft.parent_iface" filterable style="width:100%">
          <el-option v-for="i in vlanParentOptions" :key="i.name" :label="i.label" :value="i.name" :disabled="!i.available && i.name!==vlanDraft.parent_iface"/>
        </el-select></el-form-item>
        <el-form-item label="VLAN ID (1–4094)"><el-input-number v-model="vlanDraft.vid" :min="1" :max="4094" style="width:100%" /></el-form-item>
        <el-form-item label="启用"><el-switch :model-value="!vlanDraft.disabled" @update:model-value="vlanDraft.disabled=!$event" /></el-form-item>
        <el-form-item label="端口模式"><el-select v-model="vlanDraft.mode" style="width:100%" @change="vlanDraft.pvid=0">
          <el-option label="Trunk（带标签或明确 Native）" value="trunk"/><el-option label="Access（原生无标签）" value="access"/>
        </el-select></el-form-item>
        <el-form-item v-if="vlanDraft.mode==='trunk'" label="PVID（0 = 不由本条指定 Native）"><el-input-number v-model="vlanDraft.pvid" :min="0" :max="4094" style="width:100%" /></el-form-item>
        <div class="muted">Access 的 PVID 自动等于 VID。每个物理口最多一个 Native VLAN。已指定的 PVID 必须关联启用的 LAN VLAN；未绑定的 Tagged VLAN 可由外网设置引用。</div>
        <el-form-item label="归属 LAN"><el-select v-model="vlanDraft.lan_name" style="width:100%">
          <el-option label="未绑定（可供 WAN 使用）" value=""/>
          <el-option v-for="l in cfg?.lans || []" :key="l.name" :label="l.name+' · '+l.cidr" :value="l.name"/>
        </el-select></el-form-item>
        <el-form-item label="备注"><el-input v-model="vlanDraft.remark" type="textarea" maxlength="256" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="vlanDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveVlanDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- 静态路由抽屉 -->
    <el-drawer v-model="srDrawerOpen" :title="srEditIdx < 0 ? '新增静态路由' : '编辑静态路由'" size="min(560px, 100vw)">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-row :gutter="12">
          <el-col :span="14">
            <el-form-item label="名称（显示标识）"><el-input v-model="srDraft.name" maxlength="64" placeholder="如：下级子网 / 专线路由" /></el-form-item>
          </el-col>
          <el-col :span="10">
            <el-form-item label="地址族（单规则单族）">
              <el-radio-group v-model="srDraftFamily" @change="onSrFamilyChange">
                <el-radio-button value="v4">IPv4</el-radio-button>
                <el-radio-button value="v6">IPv6</el-radio-button>
              </el-radio-group>
            </el-form-item>
          </el-col>
        </el-row>

        <el-row v-if="srDraftFamily === 'v4'" :gutter="12">
          <el-col :span="14">
            <el-form-item label="目的地址 / CIDR" required>
              <el-input v-model="srDraftDestInput" placeholder="192.168.50.0/24 或 192.168.50.0" />
            </el-form-item>
          </el-col>
          <el-col :span="10">
            <el-form-item label="子网掩码（未写 /长度时生效）">
              <el-select v-model="srDraftV4Mask" filterable allow-create :disabled="srDraftDestInput.includes('/')" style="width: 100%">
                <el-option v-for="m in COMMON_IPV4_MASKS" :key="m.value" :label="m.label" :value="m.value" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item v-else label="目的 IPv6 CIDR" required>
          <el-input v-model="srDraftDestInput" placeholder="fd00:50::/64" />
        </el-form-item>
        <div class="muted" style="margin: -8px 0 10px">
          <span v-if="srNormalizedPreview.error" style="color: var(--nx-err, #c45656)">{{ srNormalizedPreview.error }}</span>
          <span v-else>规范化目的 CIDR：<span class="nx-mono">{{ srNormalizedPreview.cidr }}</span><span v-if="srNormalizedPreview.normalized">（保存时将自动归整网络位）</span></span>
        </div>

        <el-form-item label="下一跳类型">
          <el-radio-group v-model="srDraftNextHopMode" @change="srDraftNextHopMode === 'direct' && (srDraft.gateway = '')">
            <el-radio-button value="gateway">指定网关 IP</el-radio-button>
            <el-radio-button value="direct">直连接口（链路上）</el-radio-button>
          </el-radio-group>
          <div class="muted" style="width: 100%; margin-top: 4px">「直连接口」仅表示该目的网段直接位于所选链路上，不等同于「策略中心 → 自定义路径」的公网直连分流。</div>
        </el-form-item>

        <el-form-item v-if="srDraftNextHopMode === 'gateway'" :label="srDraftFamily === 'v6' ? '下一跳 IPv6 网关（fe80:: 链路本地地址须明确指定接口）' : '下一跳 IPv4 网关'" required>
          <el-input v-model="srDraft.gateway" :placeholder="srDraftFamily === 'v6' ? 'fe80::1 或 fd00:10::254' : '10.10.10.254'" />
        </el-form-item>

        <el-form-item label="逻辑出接口（须明确指定，禁止自动猜测）" required>
          <el-select v-model="srDraft.interface" filterable style="width: 100%" placeholder="选择 LAN / WAN 出接口">
            <el-option v-for="opt in srIfaceOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </el-form-item>

        <el-row :gutter="12">
          <el-col :span="14">
            <el-form-item label="跃点数 Metric（0 = 系统默认；同目的越小越优先）">
              <el-input-number v-model="srDraft.metric" :min="0" :max="65535" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="10">
            <el-form-item label="启用配置">
              <el-switch :model-value="!srDraft.disabled" @update:model-value="srDraft.disabled = !$event" active-text="启用" inactive-text="停用" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item label="高级：允许配置手动默认路由（0.0.0.0/0 或 ::/0）">
          <el-switch v-model="srAllowManualDefault" />
          <span class="hint">默认 WAN 由「多 WAN 管理」接管；存在默认 WAN 时手动默认路由将被拒绝。</span>
        </el-form-item>

        <el-form-item label="备注">
          <el-input v-model="srDraft.remark" type="textarea" :rows="2" maxlength="256" show-word-limit placeholder="说明用途及对端回程信息（不参与转发）" />
        </el-form-item>

        <div class="nx-notice-bar">
          <span>ⓘ</span>
          <div>静态路由仅决定本机去程，不自动创建 NAT 或 ACL；访问远端网段需确保对端存在回程路由。涉及管理网段的路由变更将强制启用 120 秒试生效保护。</div>
        </div>
      </el-form>
      <template #footer>
        <el-button @click="srDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveSrDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- 线路分流抽屉 (POL-03) -->
    <el-drawer v-model="lineRuleDrawerOpen" :title="lineRuleEditIdx < 0 ? '新增线路分流规则' : '编辑线路分流规则'" size="min(520px, 100vw)">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="规则名称" required>
          <el-input v-model="lineRuleDraft.name" placeholder="例如 nas-wan2" />
        </el-form-item>
        <el-form-item label="来源 IP 地址组（引用 IP 地址组，可选）">
          <el-select v-model="lineRuleDraft.src_group" clearable filterable placeholder="不选则仅按下方源 CIDR 或任意来源匹配" style="width: 100%">
            <el-option v-for="opt in objOpts.ipGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="来源 IP / CIDR 或终端（可选，支持选已建终端或手填）">
          <el-select v-model="lineRuleDraft.src_cidr" filterable allow-create clearable default-first-option placeholder="例如 10.10.10.50/32" style="width: 100%">
            <el-option v-for="opt in objOpts.deviceOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="目的 IP 地址库（引用 IP 地址库，如中国联通/电信/移动/自定义库，可选）">
          <el-select v-model="lineRuleDraft.dst_ip_list" clearable filterable placeholder="可选，用于运营商或区域大库多线分流" style="width: 100%">
            <el-option v-for="lib in lineIPLibraries" :key="lib.id" :label="`${lib.name} (${lib.id})`" :value="lib.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="目的 IP 地址组（引用 IP 地址组，可选）">
          <el-select v-model="lineRuleDraft.dst_group" clearable filterable placeholder="不选则仅按下方目的 CIDR 或任意目的匹配" style="width: 100%">
            <el-option v-for="opt in objOpts.ipGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="目的 IP / CIDR（可选，支持 IPv4 / IPv6）">
          <el-input v-model="lineRuleDraft.dst_cidr" clearable placeholder="例如 198.51.100.0/24" />
        </el-form-item>
        <el-form-item label="目标 WAN" required>
          <el-select v-model="lineRuleDraft.target_wan" style="width: 100%">
            <el-option v-for="w in cfg?.wans || []" :key="w.name" :label="`${w.name} (${w.interface})`" :value="w.name" />
          </el-select>
        </el-form-item>
        <el-form-item label="严格线路（目标 WAN 故障时黑洞丢弃，绝不回退其他 WAN）">
          <el-switch v-model="lineRuleDraft.strict" />
        </el-form-item>
        <div class="nx-notice-bar info">
          <span>ⓘ</span>
          <div>来源与目的至少填写一项；引用空 IP 地址组时该规则匹配 0 流量，不会误匹配全网。</div>
        </div>
      </el-form>
      <template #footer>
        <el-button @click="lineRuleDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveLineRuleDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- ACL 抽屉 -->
    <el-drawer v-model="aclDrawerOpen" :title="aclEditIdx < 0 ? '新增 ACL 访问控制规则' : '编辑 ACL 规则'" size="min(500px, 100vw)">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="规则名称" required><el-input v-model="aclDraft.name" /></el-form-item>
        <el-form-item label="方向">
          <el-select v-model="aclDraft.direction"><el-option label="转发" value="forward" /><el-option label="本机输入" value="input" /></el-select>
        </el-form-item>
        <el-form-item label="源 IP / CIDR（可选）">
          <el-select v-model="aclDraft.src_cidr" filterable allow-create clearable default-first-option placeholder="10.10.10.0/24" style="width: 100%">
            <el-option v-for="opt in objOpts.deviceOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="源设备组（可选）">
          <el-select v-model="aclDraft.src_device_group" clearable filterable style="width: 100%">
            <el-option v-for="opt in objOpts.deviceGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="源 IP 地址组（可选，与源地址合并）">
          <el-select v-model="aclDraft.src_group" clearable filterable style="width: 100%"><el-option v-for="opt in objOpts.ipGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" /></el-select>
        </el-form-item>
        <el-form-item label="目的 IP / CIDR（可选）"><el-input v-model="aclDraft.dst_cidr" /></el-form-item>
        <el-form-item label="目的 IP 地址组（可选，与目的地址合并）">
          <el-select v-model="aclDraft.dst_group" clearable filterable style="width: 100%"><el-option v-for="opt in objOpts.ipGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" /></el-select>
        </el-form-item>
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="协议">
              <el-select v-model="aclDraft.proto" @change="aclDraft.dst_port = 0" style="width: 100%">
                <el-option label="任意 (any)" value="any" />
                <el-option label="TCP" value="tcp" />
                <el-option label="UDP" value="udp" />
                <el-option label="ICMP (IPv4)" value="icmp" />
                <el-option label="ICMPv6 (IPv6)" value="icmpv6" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="目的端口（0 表示全部）"><el-input-number v-model="aclDraft.dst_port" :disabled="aclDraft.proto !== 'tcp' && aclDraft.proto !== 'udp'" :min="0" :max="65535" style="width: 100%" /></el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="端口组（可选）">
              <el-select v-model="aclDraft.port_group" clearable filterable style="width: 100%">
                <el-option v-for="opt in objOpts.portGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="时间组（可选）">
              <el-select v-model="aclDraft.time_group" clearable filterable style="width: 100%">
                <el-option v-for="opt in objOpts.timeGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="到期时间（可选）"><el-input v-model="aclDraft.expires_at" placeholder="例如 2027-01-01 00:00:00" /></el-form-item>
        <el-form-item label="备注（可选）"><el-input v-model="aclDraft.remark" placeholder="规则用途说明" /></el-form-item>
        <el-form-item label="启用规则"><el-switch :model-value="!aclDraft.disabled" @change="(v: any) => { aclDraft.disabled = !v }" /></el-form-item>
        <div v-if="aclDraft.expires_at" class="hint">尚无可信时间时，临时放行保持关闭，临时限制保持有效。</div>
        <el-form-item label="匹配动作">
          <el-select v-model="aclDraft.action" style="width: 100%">
            <el-option label="DROP（静默丢弃，阻断新旧连接）" value="drop" />
            <el-option label="REJECT（明确拒绝，阻断新旧连接）" value="reject" />
            <el-option label="ACCEPT（放行）" value="accept" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="aclDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveAclDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- 端口映射 / IPv6 入站放行抽屉 -->
    <el-drawer v-model="pfDrawerOpen" :title="pfEditIdx < 0 ? (pfDraft.int_ip.includes(':') ? '新增 IPv6 原生入站放行' : '新增 IPv4 端口映射') : '编辑入站规则'" size="min(520px, 100vw)">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="规则名称" required><el-input v-model="pfDraft.name" /></el-form-item>
        <el-form-item label="所属 WAN" required>
          <el-select v-model="pfDraft.wan_name" filterable style="width: 100%">
            <el-option v-for="w in cfg?.wans || []" :key="w.name" :label="`${w.name} (${w.interface})`" :value="w.name" />
          </el-select>
        </el-form-item>
        <el-form-item label="内网目标 IP（IPv4 走 DNAT，IPv6 自动走原生入站放行）" required>
          <el-select v-model="pfDraft.int_ip" filterable allow-create default-first-option placeholder="例如 10.10.10.50 或 2001:db8::50" style="width: 100%" @change="onPfIntIPChange">
            <el-option v-for="opt in objOpts.deviceOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </el-form-item>
        <el-row :gutter="12">
          <el-col :span="8">
            <el-form-item label="协议">
              <el-select v-model="pfDraft.proto" style="width: 100%">
                <el-option label="TCP" value="tcp" />
                <el-option label="UDP" value="udp" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item :label="pfDraft.int_ip.includes(':') ? '服务端口' : '外网端口'">
              <el-input-number v-model="pfDraft.ext_port" :min="1" :max="65535" style="width: 100%" @change="syncPfV6Port" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="内网端口">
              <el-input-number v-model="pfDraft.int_port" :disabled="pfDraft.int_ip.includes(':')" :min="1" :max="65535" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item v-if="!pfDraft.int_ip.includes(':')" label="指定外网 IPv4（可选，留空自动跟随 WAN 当前地址）">
          <el-input v-model="pfDraft.wan_ip" clearable placeholder="留空自动跟随 WAN IPv4" />
        </el-form-item>
        <el-form-item v-if="!pfDraft.int_ip.includes(':')" label="启用 NAT 回流（默认关闭）">
          <el-switch v-model="pfDraft.hairpin_nat" />
        </el-form-item>
        <div v-if="pfDraft.int_ip.includes(':')" class="hint">IPv6 原生入站放行保持内外端口一致，不使用 NAT66 与 NAT 回流。</div>
      </el-form>
      <template #footer>
        <el-button @click="pfDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="savePfDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- 静态邻居抽屉 -->
    <el-drawer v-model="neighDrawerOpen" :title="neighEditIdx < 0 ? '新增静态 IP-MAC 绑定' : '编辑静态绑定'" size="min(500px, 100vw)">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="所在接口"><el-input v-model="neighDraft.interface" placeholder="br_lan1" /></el-form-item>
        <el-form-item label="IP 地址"><el-input v-model="neighDraft.ip" placeholder="10.10.10.50" /></el-form-item>
        <el-form-item label="MAC 地址"><el-input v-model="neighDraft.mac" placeholder="aa:bb:cc:dd:ee:01" /></el-form-item>
        <el-form-item label="备注"><el-input v-model="neighDraft.remark" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="neighDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveNeighborDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- 访问限制抽屉 -->
    <el-drawer v-model="restDrawerOpen" :title="restEditIdx < 0 ? '新增访问限制' : '编辑访问限制'" size="min(500px, 100vw)">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="规则名称" required><el-input v-model="restDraft.name" /></el-form-item>
        <el-form-item label="目标终端 IP（支持下拉选择已建终端或手填）">
          <el-select v-model="restDraft.client_ip" filterable allow-create clearable default-first-option placeholder="10.10.10.80" style="width: 100%">
            <el-option v-for="opt in objOpts.deviceOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </el-form-item>
        <div class="hint">按指定 IP 地址及地址族执行；双栈终端请分别配置 IPv4 和 IPv6 地址。</div>
        <el-form-item label="禁止访问公网"><el-switch v-model="restDraft.block_wan" /></el-form-item>
        <el-form-item label="拦截域名列表（逗号分隔）"><el-input v-model="restDomainsText" placeholder="ads.example.com, tracker.example.net" /></el-form-item>
        <el-form-item label="启用规则"><el-switch v-model="restDraft.enabled" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="restDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveRestrictionDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- DNS 解析策略抽屉 -->
    <el-drawer v-model="dnsPolDrawerOpen" :title="dnsPolEditIdx < 0 ? '新增系统解析策略' : '编辑解析策略'" size="min(500px, 100vw)">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="策略名称" required><el-input v-model="dnsPolDraft.name" /></el-form-item>
        <el-form-item label="匹配域名或域名组（支持下拉选择或手填）">
          <el-select v-model="dnsPolDraft.domain" filterable allow-create default-first-option placeholder="corp.example.cn" style="width: 100%">
            <el-option v-for="opt in objOpts.domainGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="指定上游（可选 IP 或 IP#端口）"><el-input v-model="dnsPolDraft.upstream" placeholder="223.5.5.5" /></el-form-item>
        <el-form-item label="启用域名直连关联"><el-switch v-model="dnsPolDraft.direct_nftset" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dnsPolDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveDnsPolDraft">保存</el-button>
      </template>
    </el-drawer>

    <el-card v-if="!cfg && !loadErr && activeId !== 'NET-08'" shadow="never">
      <div style="padding: 24px 12px; text-align: center; color: var(--nx-muted); font-size: 13px">
        系统基础网络配置尚未初始化，请先完成首次初始化向导或刷新重试。
        <div style="margin-top: 12px"><el-button size="small" @click="loadConfig">刷新</el-button></div>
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
import { copyText, useFormDirty, useObjectOptions, usePagination } from './composables'
import { confirmDanger } from './confirm'
import { notifyError, notifySuccess, notifyWarning } from './notify'
import NxIcon from './NxIcon.vue'
import StatusBadge from './StatusBadge.vue'
import { formatLocalDateTime } from './time'
import TrialConfirmDialog from './TrialConfirmDialog.vue'
import { formatLanPortSummary, formatLogicalName } from './nic'
import {
  buildRouteDiagnosticSnapshot,
  classifyKernelRoute,
  classifyPolicyRule,
  formatLookupActionLabel,
  resolveInterfaceOwner,
  type RouteLookupResponse,
} from './routeTable'
import {
  COMMON_IPV4_MASKS,
  buildStaticRouteInterfaceOptions,
  isIPv6String,
  matchKernelStaticRoute,
  normalizeIPv4CIDR,
  normalizeIPv6CIDR,
  staticRouteKey,
  type LiveRoutesState,
  type StaticRouteRuntimeStatus,
} from './staticRoute'
import type {
  ACLRule,
  AccessRestriction,
  BaseConfig,
  DNSResolvePolicy,
  LineRule,
  PortForwardRule,
  StaticNeighbor,
  StaticRoute,
  VLANConfig,
  InterfaceSnapshot,
  WANHealthStatus,
} from './types'

const props = defineProps<{
  activeId: string
  readonly: boolean
}>()

const emit = defineEmits<{(e:'navigate',id:string):void}>()
const loading = ref(false)
const saving = ref(false)
const loadErr = ref('')
const submitLock = createSubmitLock()
const cfg = ref<BaseConfig | null>(null)
const pageDirty = useFormDirty('full-base-network-page', cfg)
const objOpts = useObjectOptions(cfg)

const trialDialog = ref(false)
const trialID = ref('')
const trialEntry = ref('')
const trialCandidateSHA = ref('')
const trialCountdown = ref(120)
let timer: ReturnType<typeof setInterval> | null = null
const ipv6Tab = ref('wan')
interface IPv6RuntimeStatus {
  state: string
  active_wan?: string
  local_wan?: string
  error?: string
  lan_prefixes?: Record<string, string[]>
  wans?: Record<string, { addresses?: string[]; default_route: boolean; error?: string; prefixes?: { prefix: string; preferred_seconds: number; valid_seconds: number }[] }>
}
const pdStatus = ref<IPv6RuntimeStatus | null>(null)
const ipv6ProbeStates = ref<Record<string, string>>({})
const ipv6ForwardState = ref('UNKNOWN')
const ipv6SampledAt = ref('')
const ipv6KernelPrefixes = ref<Array<{ interface: string; address: string; prefix_len: number; scope: string; preferred_life_time: number; valid_life_time: number; deprecated: boolean }>>([])
const ipv6StatusLoading = ref(false)
const ipv6StatusError = ref('')
const ipv6Single64Warning = computed(() => {
  const raCount = (cfg.value?.lans || []).filter((l) => l.enable_ipv6_ra).length
  if (raCount <= 1 || !pdStatus.value?.wans) return ''
  const activeWan = pdStatus.value.active_wan || pdStatus.value.local_wan
  const prefixes = (activeWan && pdStatus.value.wans[activeWan]?.prefixes) || []
  if (prefixes.length > 0 && prefixes.every((p) => p.prefix.endsWith('/64'))) {
    return `当前有效上游 PD 仅包含单个 /64 前缀，但已有 ${raCount} 个 LAN 启用 RA：系统不会向多个独立 LAN 重复分配同一 /64 或静默开启 NAT66，请调整上游前缀长度或仅保留一个 LAN 启用 RA。`
  }
  return ''
})
function updateLanIPv6DNS(lan: any, val: string) {
  const list = String(val || '').split(/[\s,]+/).map((s) => s.trim()).filter(Boolean)
  lan.ipv6_dns_servers = list.length ? list : undefined
  pageDirty.markDirty()
}
const pdStateLabel = computed(() => {
  const status = pdStatus.value
  if (!status) return '运行状态未知'
  const labels: Record<string, string> = { ACTIVE: 'PD 已选中', LAN_RA_DISABLED: 'LAN RA 未启用', WAITING_PREFIX: '等待 LAN 前缀', PARTIAL: '部分 LAN 已分配', NO_USABLE_PD: '无可用 LAN 委派前缀', NO_HEALTHY_PROVIDER: '无可用 PD 出口', DISABLED: 'PD 未启用', READ_ERROR: '运行状态读取异常', ERROR: 'PD 协调异常', UNKNOWN: '运行状态未知' }
  return `${labels[status.state] || status.state} · 本机默认出口 ${status.local_wan || '未就绪'} · LAN PD 出口 ${status.active_wan || '未就绪'}`
})
async function loadIPv6Status() {
  if (ipv6StatusLoading.value) return
  ipv6StatusLoading.value = true
  ipv6StatusError.value = ''
  try {
    const response = await apiRequest<{
      runtime?: { ipv6_forward?: string; sampled_at_utc?: string; ipv6_prefixes?: typeof ipv6KernelPrefixes.value }
      pd_runtime?: IPv6RuntimeStatus
      wan_health?: { wan_name: string; family: number; state: string }[]
    }>('/api/v1/runtime/status')
    pdStatus.value = response.pd_runtime || null
    ipv6ForwardState.value = response.runtime?.ipv6_forward || 'UNKNOWN'
    ipv6SampledAt.value = response.runtime?.sampled_at_utc || ''
    ipv6KernelPrefixes.value = response.runtime?.ipv6_prefixes || []
    const labels: Record<string, string> = { HEALTHY: '正常', DEGRADED: '波动', UNHEALTHY: '探测失败', UNKNOWN: '未知' }
    ipv6ProbeStates.value = Object.fromEntries((response.wan_health || []).filter(s => s.family === 6).map(s => [s.wan_name, labels[s.state] || s.state]))
  } catch {
    pdStatus.value = null
    ipv6ProbeStates.value = {}
    ipv6ForwardState.value = 'UNKNOWN'
    ipv6KernelPrefixes.value = []
    ipv6StatusError.value = '无法读取 IPv6 运行状态'
  } finally {
    ipv6StatusLoading.value = false
  }
}
const dnsAssociationGate = ref('UNKNOWN')
const dnsAssociationGateLabel = computed(() => (({ ARMED: '已开启（按实际客户端和 TTL 授权）', CLOSED: '关闭（无有效关联或已暂停）', UNKNOWN: '未知' } as Record<string, string>)[dnsAssociationGate.value] || '未知'))
async function loadDNSAssociationGate() {
  try {
    const result = await apiRequest<{ runtime?: { dns_association_gate?: string } }>('/api/v1/runtime/status')
    dnsAssociationGate.value = result.runtime?.dns_association_gate || 'UNKNOWN'
  } catch { dnsAssociationGate.value = 'UNKNOWN' }
}
const vlanTab = ref('list')
const vlanSearch=ref('')
const vlanStateFilter=ref('')
const vlanInterfaces=ref<InterfaceSnapshot[]>([])
const vlanSample=ref('')
const vlanRuntimeError=ref('')
const appliedVlans=ref<VLANConfig[]>([])
const vlanImportOpen=ref(false)
const vlanImportText=ref('')
const vlanImportError=ref('')
type VlanRow=VLANConfig & {key:string;index:number}
const selectedVlans=ref<VlanRow[]>([])
const vlanRows=computed<VlanRow[]>(()=> (cfg.value?.vlans||[]).map((v,index)=>({...v,key:vlanKey(v),index})))
const filteredVlans=computed(()=>vlanRows.value.filter(v=>{
  const q=vlanSearch.value.trim().toLowerCase()
  const filter=vlanStateFilter.value
  return (!q||[v.name,v.key,v.lan_name,vlanWan(v)?.name,v.remark].some(t=>(t||'').toLowerCase().includes(q))) &&
    (!filter || (filter==='enabled'&&!v.disabled) || (filter==='disabled'&&v.disabled) || (filter==='unbound'&&!v.lan_name&&!vlanWan(v)))
}))
const vlanPager=usePagination(filteredVlans,20)
function vlanKey(v:VLANConfig){return v.parent_iface+'.'+v.vid}
function vlanWan(v:VLANConfig){return cfg.value?.wans.find(w=>w.interface===vlanKey(v))}
function vlanLan(v:VLANConfig){return cfg.value?.lans.find(l=>l.name===v.lan_name)}
function vlanBusinessAddresses(v:VLANConfig){
  const wan=vlanWan(v),lan=vlanLan(v)
  const name=lan?.bridge_name || (wan?.mode==='pppoe'?'nxppp'+wan.route_table:wan?.interface)
  if(!vlanSample.value||!name)return '未知'
  const iface=vlanInterfaces.value.find(i=>i.name===name)
  return iface ? (iface.addrs.join(', ')||'暂无地址') : '接口未就绪'
}
function vlanNative(v:VLANConfig, list=cfg.value?.vlans||[]){
  return list.some(p=>!p.disabled&&p.parent_iface===v.parent_iface&&(p.pvid===v.vid||(p.mode==='access'&&p.vid===v.vid)))
}
function vlanActual(v:VLANConfig){return vlanInterfaces.value.find(i=>i.name===(vlanNative(v,appliedVlans.value)?v.parent_iface:vlanKey(v)))}
function vlanRuntimeState(v:VLANConfig){
  if(!vlanSample.value)return '未知'
  const saved=appliedVlans.value.find(p=>vlanKey(p)===vlanKey(v))
  if(!saved || !!saved.disabled!==!!v.disabled || saved.lan_name!==v.lan_name || vlanNative(saved,appliedVlans.value)!==vlanNative(v))return '待应用'
  const parent=vlanInterfaces.value.find(i=>i.name===v.parent_iface)
  const iface=vlanActual(v)
  if(v.disabled){
    if(iface?.kind==='vlan'&&iface.name===vlanKey(v))return '停用异常：子接口仍存在'
    if(cfg.value?.lans.some(l=>l.members.includes(v.parent_iface))&&(v.mode==='access'||v.pvid===v.vid))return '已停用（独立原生 LAN 保留）'
    return '已停用'
  }
  if(!parent)return '物理口缺失'
  if(!parent.topology_known||!iface?.topology_known)return iface?'拓扑未知':'接口缺失'
  if(!vlanNative(v)&&(iface.kind!=='vlan'||iface.vlan_id!==v.vid||iface.parent!==v.parent_iface))return '标签或父口不匹配'
  const lan=vlanLan(v)
  if(lan&&iface.master!==lan.bridge_name)return '网桥成员不匹配'
  if(!lan && !vlanWan(v))return '未绑定'
  return parent.carrier && iface.up?'接口就绪':'链路未就绪'
}
const vlanParentOptions=computed(()=>{
  const options=vlanInterfaces.value.filter(i=>i.is_physical).map(i=>({name:i.name,label:i.name+(i.carrier?' · 已连接':' · 未连接')+(cfg.value?.wans.some(w=>w.interface===i.name)?' · 已绑定原生 WAN':''),available:!cfg.value?.wans.some(w=>w.interface===i.name)}))
  if(vlanDraft.parent_iface&&!options.some(i=>i.name===vlanDraft.parent_iface))options.push({name:vlanDraft.parent_iface,label:vlanDraft.parent_iface+' · 未检测到',available:false})
  return options
})
async function loadVlanRuntime(){
  vlanRuntimeError.value='';vlanSample.value='';vlanInterfaces.value=[]
  try{
    const r=await apiRequest<{runtime?:{interfaces?:InterfaceSnapshot[];sampled_at_utc?:string}}>('/api/v1/runtime/status')
    vlanInterfaces.value=r.runtime?.interfaces||[]
    vlanSample.value=r.runtime?.sampled_at_utc||''
  }catch(e:any){vlanRuntimeError.value='读取实际接口失败：'+formatErrorMessage(e)}
}
function vlanExternalReference(v:VLANConfig){
  if(vlanWan(v))return 'WAN '+vlanWan(v)?.name
  if(cfg.value?.static_routes?.some(r=>r.interface===vlanKey(v)))return '静态路由'
  if(cfg.value?.security.static_neighbors?.some(n=>n.interface===vlanKey(v)))return '静态邻居'
  return ''
}
async function changeVlans(rows:VlanRow[],action:'enable'|'disable'|'delete'){
  if(!cfg.value||!rows.length)return
  if(action!=='enable'){
    const blocked=rows.find(v=>vlanExternalReference(v))
    if(blocked){notifyError('VLAN 仍被引用',vlanKey(blocked)+' · '+vlanExternalReference(blocked));return}
  }
  const verb={enable:'启用',disable:'停用',delete:'删除'}[action]
  if(!await confirmDanger({title:verb+' VLAN',message:verb+' '+rows.length+' 条记录并写入草稿。应用可能中断该 VLAN 业务，涉及管理路径须试生效。',confirmText:'确认'+verb}))return
  const keys=new Set(rows.map(vlanKey))
  if(action==='delete')cfg.value.vlans=(cfg.value.vlans||[]).filter(v=>!keys.has(vlanKey(v)))
  else for(const v of cfg.value.vlans||[])if(keys.has(vlanKey(v)))v.disabled=action==='disable'
  selectedVlans.value=[]
  pageDirty.markDirty()
}
function batchVlan(action:'enable'|'disable'|'delete'){return changeVlans(selectedVlans.value,action)}
function exportVlans(){
  const rows=filteredVlans.value.map(({index,key,...v})=>v)
  const url=URL.createObjectURL(new Blob([JSON.stringify({format:'nexvia-vlan-v1',vlans:rows},null,2)],{type:'application/json'}))
  const a=document.createElement('a');a.href=url;a.download='nexvia-vlan.json';a.click();URL.revokeObjectURL(url)
}
async function importVlans(){
  if(!cfg.value)return
  vlanImportError.value=''
  try{
    const data=JSON.parse(vlanImportText.value)
    if(data.format!=='nexvia-vlan-v1'||!Array.isArray(data.vlans)||!data.vlans.length||data.vlans.length>1000)throw Error('格式错误或条目数超限')
    const list=[...(cfg.value.vlans||[])]
    for(const [i,v] of data.vlans.entries()){
      if(typeof v.parent_iface!=='string'||!Number.isInteger(v.vid)||v.vid<1||v.vid>4094||vlanKey(v).length>15||!['access','trunk',''].includes(v.mode||'')||list.some(p=>vlanKey(p)===vlanKey(v)))throw Error('第 '+(i+1)+' 条 VLAN 无效或重复')
      if(v.lan_name&&!cfg.value.lans.some(l=>l.name===v.lan_name))throw Error('第 '+(i+1)+' 条引用未知 LAN')
      list.push(v)
    }
    if(!await confirmDanger({title:'追加 VLAN 配置草稿',message:'新增 '+data.vlans.length+' 条，保留已有记录，后端应用时完整校验。',confirmText:'追加草稿'}))return
    cfg.value.vlans=list;pageDirty.markDirty();vlanImportOpen.value=false
  }catch(e:any){vlanImportError.value=e?.message||'导入失败'}
}
const routeTab = ref<'v4' | 'v6'>('v4')
const routeAdvanced = ref(false)
const routeAutoRefresh = ref(false)
const routeLoading = ref(false)
const routeSearch = ref('')
const routeIfaceFilter = ref('')
const routeSourceFilter = ref('')
const routeTableFilter = ref('')
const routeTypeFilter = ref('')
let routeRefreshTimer: ReturnType<typeof setInterval> | null = null
const routeLookupOpen = ref(false)
const routeLookupLoading = ref(false)
const routeLookupErr = ref('')
const routeLookupResult = ref<RouteLookupResponse | null>(null)
const routeLookupForm = reactive({ dst: '', from: '', iif: '', mark: '' })
const routeExportOpen = ref(false)
const routeExportScope = ref<'filtered' | 'all'>('filtered')
const routeExportMask = ref(true)
const pfTab = ref('v4')
const neighTab = ref('arp')
const neighSearch = ref('')
const advSecTab = ref('connlimit')
const aclActionFilter = ref('all')
const aclSearch = ref('')

const routes = reactive<LiveRoutesState>({
  loaded: false,
  error: '',
  sampledAt: '',
  ipv4_routes: [],
  ipv6_routes: [],
  ipv4_rules: [],
  ipv6_rules: [],
})
const neighbors = reactive<{ arp: any[]; ndp: any[] }>({ arp: [], ndp: [] })
const appliedStaticRoutes = ref<StaticRoute[]>([])
const srRuntimeLoading = ref(false)
const srFamilyFilter = ref<'all' | 'v4' | 'v6'>('all')
const srSearch = ref('')
const srIfaceFilter = ref('')
const srStatusFilter = ref('')
const selectedSrRows = ref<any[]>([])
const srImportOpen = ref(false)
const srImportText = ref('')
const srImportError = ref('')
const srImportPreview = ref<{ valid: StaticRoute[]; conflicts: string[]; invalid: string[] } | null>(null)
const srDraftFamily = ref<'v4' | 'v6'>('v4')
const srDraftDestInput = ref('')
const srDraftV4Mask = ref('24')
const srDraftNextHopMode = ref<'gateway' | 'direct'>('gateway')
const srAllowManualDefault = ref(false)

// Drawers
const vlanDrawerOpen = ref(false)
const vlanEditIdx = ref(-1)
const vlanDraft = reactive<VLANConfig>({ parent_iface: 'enp2s0', vid: 10, mode: 'trunk', lan_name: 'lan1' })

const srDrawerOpen = ref(false)
const srEditIdx = ref(-1)
const srDraft = reactive<StaticRoute>({ name: '', destination: '192.168.50.0/24', gateway: '10.10.10.254', interface: 'br_lan1', metric: 0, disabled: false, remark: '' })

const lineRuleDrawerOpen = ref(false)
const lineRuleEditIdx = ref(-1)
const lineRuleSearch = ref('')
const lineRuleDraft = reactive<LineRule>({ name: '', src_group: '', dst_group: '', src_cidr: '', dst_cidr: '', dst_ip_list: '', target_wan: '', strict: true })
const lineIPLibraries = ref<Array<{ id: string; name: string }>>([])

function lineIPListLabel(id?: string): string {
  if (!id) return ''
  const hit = lineIPLibraries.value.find((l) => l.id === id)
  return hit ? hit.name : id
}

async function loadLineIPLibraries() {
  try {
    const r = await apiRequest<any>('/api/v1/objects/iplist/libraries')
    const libs = r.libraries || []
    if (Array.isArray(libs)) lineIPLibraries.value = libs
  } catch {
    // ignore transient error
  }
}

const wanHealthLoading = ref(false)
const wanHealthList = ref<WANHealthStatus[]>([])
const wanPolicyError = ref('')

const filteredLineRules = computed(() => {
  const list = cfg.value?.policy?.line_rules || []
  const q = lineRuleSearch.value.trim().toLowerCase()
  return list
    .map((rule, index) => ({ rule, index }))
    .filter(({ rule }) => {
      if (!q) return true
      return (
        rule.name.toLowerCase().includes(q) ||
        (rule.src_group || '').toLowerCase().includes(q) ||
        (rule.dst_group || '').toLowerCase().includes(q) ||
        (rule.src_cidr || '').toLowerCase().includes(q) ||
        (rule.dst_cidr || '').toLowerCase().includes(q) ||
        rule.target_wan.toLowerCase().includes(q)
      )
    })
})

function wanRoleLabel(wanName: string): string {
  if (!cfg.value) return '普通'
  if (cfg.value.policy.default_wan === wanName) return '主用默认'
  const idx = (cfg.value.policy.backup_wans || []).indexOf(wanName)
  if (idx >= 0) return `备用 #${idx + 1}`
  return '未编排'
}

function formatNeighborState(states?: string[]): string {
  const map: Record<string, string> = {
    REACHABLE: '可达',
    STALE: '缓存过期',
    DELAY: '待复检',
    PROBE: '探测中',
    FAILED: '不可达',
    INCOMPLETE: '解析中',
    PERMANENT: '静态永久',
    NOARP: '免解析',
    NONE: '无',
  }
  const list = (states || []).map((s) => map[String(s).toUpperCase()] || s).filter(Boolean)
  return list.length ? list.join('、') : '未知'
}

function wanHealthBadge(wanName: string, family: number): { tone: 'ok' | 'err' | 'warn' | 'neutral'; label: string; shortLabel: string } {
  const st = wanHealthList.value.find((s) => s.wan_name === wanName && s.family === family)
  if (!st) return { tone: 'neutral', label: '未探测', shortLabel: '未探测' }
  const code = String(st.state || '').toUpperCase()
  if (code === 'HEALTHY' || st.healthy) return { tone: 'ok', label: `健康 (${st.probe_target || '已探测'})`, shortLabel: '健康' }
  if (code === 'UNHEALTHY') return { tone: 'err', label: `故障 (连续失败 ${st.consec_fail})`, shortLabel: '故障' }
  if (code === 'DEGRADED') return { tone: 'warn', label: '波动', shortLabel: '波动' }
  if (code === 'DISABLED') return { tone: 'neutral', label: '未启用', shortLabel: '未启用' }
  if (code === 'UNKNOWN' || !code) return { tone: 'neutral', label: '未探测', shortLabel: '未探测' }
  return { tone: 'warn', label: '探测中', shortLabel: '探测中' }
}

async function loadWanHealthRuntime() {
  wanHealthLoading.value = true
  try {
    const r = await apiRequest<{ wan_health?: WANHealthStatus[]; wan_policy_error?: string }>('/api/v1/runtime/status')
    wanHealthList.value = Array.isArray(r.wan_health) ? r.wan_health : []
    wanPolicyError.value = r.wan_policy_error || ''
  } catch {
    // keep existing snapshot on transient error
  } finally {
    wanHealthLoading.value = false
  }
}

const aclDrawerOpen = ref(false)
const aclEditIdx = ref(-1)
const aclDraft = reactive<ACLRule>({ name: 'acl-1', src_cidr: '10.10.10.100/32', dst_cidr: '', proto: 'any', dst_port: 0, action: 'drop' })

const pfDrawerOpen = ref(false)
const pfEditIdx = ref(-1)
const pfDraft = reactive<PortForwardRule>({ name: 'pf-1', wan_name: 'wan1', proto: 'tcp', ext_port: 8443, int_ip: '10.10.10.50', int_port: 443, hairpin_nat: false })

const neighDrawerOpen = ref(false)
const neighEditIdx = ref(-1)
const neighDraft = reactive<StaticNeighbor>({ interface: 'br_lan1', ip: '10.10.10.50', mac: 'aa:bb:cc:dd:ee:01', remark: '' })

const restDrawerOpen = ref(false)
const restEditIdx = ref(-1)
const restDraft = reactive<AccessRestriction>({ name: 'limit-1', client_ip: '', block_wan: false, block_domains: [], enabled: true })
const restDomainsText = ref('')

const dnsPolDrawerOpen = ref(false)
const dnsPolEditIdx = ref(-1)
const dnsPolDraft = reactive<DNSResolvePolicy>({ name: 'dns-pol-1', domain: 'example.cn', upstream: '', direct_nftset: true })

const rebindProt = computed({
  get: () => cfg.value?.dns.rebind_protection !== false,
  set: (v: boolean) => {
    if (cfg.value) cfg.value.dns.rebind_protection = v
  },
})

const vlanPortMatrix = computed(() => {
  const vs=cfg.value?.vlans||[]
  const ports=[...new Set([...vlanInterfaces.value.filter(i=>i.is_physical).map(i=>i.name),...vs.map(v=>v.parent_iface)])]
  const vids=[...new Set(vs.map(v=>v.vid))].sort((a,b)=>a-b)
  return ports.map(iface=>{
    const physical=vlanInterfaces.value.find(i=>i.name===iface)
    const native=vs.find(v=>!v.disabled&&v.parent_iface===iface&&vlanNative(v))
    const lan=cfg.value?.lans.find(l=>l.members.includes(iface))
    const bridge=vlanInterfaces.value.find(i=>i.name===physical?.master)
    const tags=vs.filter(v=>!v.disabled&&v.parent_iface===iface&&!vlanNative(v)).map(v=>v.vid+' · '+vlanRuntimeState(v))
    for(const actual of vlanInterfaces.value.filter(i=>i.kind==='vlan'&&i.parent===iface&&!vs.some(v=>!v.disabled&&vlanKey(v)===i.name)))tags.push((actual.vlan_id||actual.name)+' · 未登记')
    return {iface,native:native?native.vid+' → '+native.lan_name:lan?lan.name+'（原生 LAN）':'无',actual:physical?.topology_known?(physical.master||'无桥')+' · '+(physical.carrier?'已连接':'未连接'):'未知',tags,
      nonmembers:vids.filter(id=>!vs.some(v=>!v.disabled&&v.parent_iface===iface&&v.vid===id)).join(', ')||'无',
      filtering:bridge?.vlan_filtering===undefined?'未知 / 无桥':bridge.vlan_filtering?'启用':'关闭（标签子接口）'}
  })
})

const enrichedV4Routes = computed(() => routes.ipv4_routes.map((r, i) => classifyKernelRoute(r, false, cfg.value, i)))
const enrichedV6Routes = computed(() => routes.ipv6_routes.map((r, i) => classifyKernelRoute(r, true, cfg.value, i)))
const visibleV4Routes = computed(() => (routeAdvanced.value ? enrichedV4Routes.value : enrichedV4Routes.value.filter((r) => r.isConcise)))
const visibleV6Routes = computed(() => (routeAdvanced.value ? enrichedV6Routes.value : enrichedV6Routes.value.filter((r) => r.isConcise)))
const activeTabAllRoutes = computed(() => (routeTab.value === 'v6' ? visibleV6Routes.value : visibleV4Routes.value))

const routeIfaceChoices = computed(() => [...new Set(activeTabAllRoutes.value.map((r) => r.dev).filter((d) => d && d !== '-'))].sort())
const routeTableChoices = computed(() => [...new Set(activeTabAllRoutes.value.map((r) => r.table).filter(Boolean))].sort())
const routeTypeChoices = computed(() => [...new Set(activeTabAllRoutes.value.map((r) => r.type).filter(Boolean))].sort())

const activeFilteredRoutes = computed(() => {
  const q = routeSearch.value.trim().toLowerCase()
  return activeTabAllRoutes.value.filter((r) => {
    if (routeIfaceFilter.value && r.dev !== routeIfaceFilter.value) return false
    if (routeSourceFilter.value && r.source !== routeSourceFilter.value) return false
    if (routeAdvanced.value && routeTableFilter.value && r.table !== routeTableFilter.value) return false
    if (routeAdvanced.value && routeTypeFilter.value && r.type !== routeTypeFilter.value) return false
    if (!q) return true
    return (
      r.dst.toLowerCase().includes(q) ||
      r.gateway.toLowerCase().includes(q) ||
      r.dev.toLowerCase().includes(q) ||
      r.logicalOwner.toLowerCase().includes(q) ||
      r.source.toLowerCase().includes(q) ||
      r.table.toLowerCase().includes(q) ||
      r.protocol.toLowerCase().includes(q)
    )
  })
})
const activeRoutePager = usePagination(activeFilteredRoutes, 20)

const activePolicyRules = computed(() => {
  const isV6 = routeTab.value === 'v6'
  const raw = isV6 ? routes.ipv6_rules : routes.ipv4_rules
  return raw.map((r, i) => classifyPolicyRule(r, isV6, cfg.value, i))
})

const routeCollectStatus = computed<{ label: string; tone: 'ok' | 'warn' | 'err' | 'neutral' }>(() => {
  if (routes.error) return { label: '采集失败', tone: 'err' }
  if (!routes.loaded) return { label: '未知', tone: 'warn' }
  return { label: '已采集', tone: 'ok' }
})

function resetRouteFilters() {
  routeSearch.value = ''
  routeIfaceFilter.value = ''
  routeSourceFilter.value = ''
  routeTableFilter.value = ''
  routeTypeFilter.value = ''
}

async function loadRouteTableRuntime() {
  routeLoading.value = true
  try {
    await Promise.all([loadRoutes(), loadVlanRuntime()])
  } finally {
    routeLoading.value = false
  }
}

function openRouteLookup() {
  routeLookupErr.value = ''
  routeLookupOpen.value = true
}

async function runRouteLookup() {
  const dst = routeLookupForm.dst.trim()
  if (!dst) {
    routeLookupErr.value = '请输入目标 IPv4 或 IPv6 地址'
    return
  }
  routeLookupLoading.value = true
  routeLookupErr.value = ''
  try {
    routeLookupResult.value = await apiRequest<RouteLookupResponse>('/api/v1/network/routes/lookup', {
      method: 'POST',
      body: JSON.stringify({
        dst,
        from: routeLookupForm.from.trim() || undefined,
        iif: routeLookupForm.iif.trim() || undefined,
        mark: routeLookupForm.mark.trim() || undefined,
      }),
    })
  } catch (e: any) {
    routeLookupResult.value = null
    routeLookupErr.value = formatErrorMessage(e)
  } finally {
    routeLookupLoading.value = false
  }
}

function exportRouteSnapshot() {
  const list = routeExportScope.value === 'all' ? activeTabAllRoutes.value : activeFilteredRoutes.value
  const snap = buildRouteDiagnosticSnapshot({
    sampledAt: routes.sampledAt,
    family: routeTab.value,
    viewMode: routeAdvanced.value ? 'advanced' : 'concise',
    scope: routeExportScope.value,
    maskSensitive: routeExportMask.value,
    routes: list,
    rules: activePolicyRules.value,
  })
  const url = URL.createObjectURL(new Blob([JSON.stringify(snap, null, 2)], { type: 'application/json' }))
  const a = document.createElement('a')
  a.href = url
  a.download = `nexvia-routes-${routeTab.value}-${routeAdvanced.value ? 'advanced' : 'concise'}.json`
  a.click()
  URL.revokeObjectURL(url)
  routeExportOpen.value = false
}

const srIfaceOptions = computed(() => buildStaticRouteInterfaceOptions(cfg.value, vlanInterfaces.value))

function srInterfaceLabel(iface: string): string {
  const opt = srIfaceOptions.value.find((o) => o.value === iface)
  return opt ? opt.logicalName : iface || '-'
}

const srNormalizedPreview = computed(() => {
  if (srDraftFamily.value === 'v6') return normalizeIPv6CIDR(srDraftDestInput.value)
  return normalizeIPv4CIDR(srDraftDestInput.value, srDraftV4Mask.value)
})

const staticRouteRows = computed(() => {
  const list = cfg.value?.static_routes || []
  const appliedKeys = new Set(appliedStaticRoutes.value.map(staticRouteKey))
  return list.map((r, index) => {
    const applied = appliedKeys.has(staticRouteKey(r))
    const runtime: StaticRouteRuntimeStatus = matchKernelStaticRoute(r, routes, vlanInterfaces.value, applied)
    return {
      ...r,
      index,
      rowKey: `${index}|${staticRouteKey(r)}`,
      family: isIPv6String(r.destination) ? 'IPv6' : 'IPv4',
      runtime,
    }
  })
})

const srSummary = computed(() => {
  const rows = staticRouteRows.value
  const total = rows.length
  const enabled = rows.filter((r) => !r.disabled).length
  if (!routes.loaded || routes.error) {
    return { total, enabled, installed: null as number | null, abnormal: null as number | null }
  }
  const installed = rows.filter((r) => r.runtime.state === 'installed').length
  const abnormal = rows.filter((r) => r.runtime.state === 'missing' || r.runtime.state === 'linkdown').length
  return { total, enabled, installed, abnormal }
})

const filteredStaticRoutes = computed(() => {
  const q = srSearch.value.trim().toLowerCase()
  return staticRouteRows.value.filter((r) => {
    if (srFamilyFilter.value === 'v4' && r.family !== 'IPv4') return false
    if (srFamilyFilter.value === 'v6' && r.family !== 'IPv6') return false
    if (srIfaceFilter.value && r.interface !== srIfaceFilter.value) return false
    if (srStatusFilter.value === 'installed' && r.runtime.state !== 'installed') return false
    if (srStatusFilter.value === 'abnormal' && r.runtime.state !== 'missing' && r.runtime.state !== 'linkdown') return false
    if (srStatusFilter.value === 'pending' && r.runtime.state !== 'pending') return false
    if (srStatusFilter.value === 'disabled' && r.runtime.state !== 'disabled') return false
    if (!q) return true
    return (
      (r.name || '').toLowerCase().includes(q) ||
      (r.destination || '').toLowerCase().includes(q) ||
      (r.gateway || '').toLowerCase().includes(q) ||
      (r.interface || '').toLowerCase().includes(q) ||
      (r.remark || '').toLowerCase().includes(q)
    )
  })
})
const srPager = usePagination(filteredStaticRoutes, 20)

const aclDirFilter = ref('all')
const restSearch = ref('')
const dnsPolSearch = ref('')
const filteredDnsPolicies = computed(() => {
  const list = cfg.value?.dns?.resolve_policies || []
  const q = dnsPolSearch.value.trim().toLowerCase()
  return list
    .map((rule, index) => ({ rule, index }))
    .filter(({ rule }) => {
      if (!q) return true
      return (
        (rule.name || '').toLowerCase().includes(q) ||
        (rule.domain || '').toLowerCase().includes(q) ||
        (rule.upstream || '').toLowerCase().includes(q)
      )
    })
})
function copyDnsPol(idx: number) {
  const list = cfg.value?.dns?.resolve_policies
  if (!list || !list[idx]) return
  list.splice(idx + 1, 0, { ...list[idx], name: `${list[idx].name}-copy` })
  notifySuccess('已复制解析策略草稿')
}
const aclFilterActive = computed(() => aclDirFilter.value !== 'all' || aclActionFilter.value !== 'all' || Boolean(aclSearch.value.trim()))

const filteredAcls = computed(() => {
  const list = cfg.value?.security.acl_rules || []
  const q = aclSearch.value.trim().toLowerCase()
  return list.filter((r) => {
    const dir = r.direction || 'forward'
    if (aclDirFilter.value !== 'all' && dir !== aclDirFilter.value) return false
    if (aclActionFilter.value !== 'all' && r.action !== aclActionFilter.value) return false
    if (!q) return true
    return (
      (r.name || '').toLowerCase().includes(q) ||
      (r.src_cidr || '').toLowerCase().includes(q) ||
      (r.dst_cidr || '').toLowerCase().includes(q) ||
      (r.src_group || '').toLowerCase().includes(q) ||
      (r.dst_group || '').toLowerCase().includes(q) ||
      (r.src_device_group || '').toLowerCase().includes(q) ||
      (r.port_group || '').toLowerCase().includes(q) ||
      (r.time_group || '').toLowerCase().includes(q) ||
      (r.remark || '').toLowerCase().includes(q)
    )
  })
})

const ipv4PortForwards = computed(() =>
  (cfg.value?.security.port_forwards || [])
    .map((rule, index) => ({ rule, index }))
    .filter(({ rule }) => !(rule.int_ip || '').includes(':')),
)
const ipv6PortForwards = computed(() =>
  (cfg.value?.security.port_forwards || [])
    .map((rule, index) => ({ rule, index }))
    .filter(({ rule }) => (rule.int_ip || '').includes(':')),
)

const filteredRestrictions = computed(() => {
  const list = cfg.value?.security.access_restrictions || []
  const q = restSearch.value.trim().toLowerCase()
  return list
    .map((rule, index) => ({ rule, index }))
    .filter(({ rule }) => {
      if (!q) return true
      return (
        (rule.name || '').toLowerCase().includes(q) ||
        (rule.client_ip || '').toLowerCase().includes(q) ||
        (rule.block_domains || []).some((d) => d.toLowerCase().includes(q))
      )
    })
})

function resolveNeighborDeviceName(ip?: string, mac?: string): string {
  const devs = cfg.value?.objects?.devices || []
  const m = (mac || '').toLowerCase()
  const hit = devs.find((d) => (m && (d.mac || '').toLowerCase() === m) || (ip && d.ip === ip))
  return hit ? hit.name : ''
}

function prefillStaticNeighbor(row: { dev?: string; dst?: string; lladdr?: string }) {
  neighEditIdx.value = -1
  Object.assign(neighDraft, {
    interface: row.dev || 'br_lan1',
    ip: row.dst || '',
    mac: row.lladdr || '',
    remark: resolveNeighborDeviceName(row.dst, row.lladdr),
  })
  neighDrawerOpen.value = true
}

function copyAclRule(idx: number) {
  const list = cfg.value?.security.acl_rules
  if (!list || !list[idx]) return
  list.splice(idx + 1, 0, { ...list[idx], name: `${list[idx].name}-copy`, disabled: true })
  notifySuccess('已复制为未启用草稿', '请按需编辑后点击「应用」生效')
}

function copyPfRule(idx: number) {
  const list = cfg.value?.security.port_forwards
  if (!list || !list[idx]) return
  list.splice(idx + 1, 0, { ...list[idx], name: `${list[idx].name}-copy`, ext_port: Math.min(65535, (list[idx].ext_port || 8080) + 1) })
  notifySuccess('已复制端口映射草稿', '已自动递增外部端口避免冲突，请按需编辑')
}

function copyRestriction(idx: number) {
  const list = cfg.value?.security.access_restrictions
  if (!list || !list[idx]) return
  list.splice(idx + 1, 0, { ...list[idx], name: `${list[idx].name}-copy`, enabled: false })
  notifySuccess('已复制为未启用草稿')
}

function onPfIntIPChange() {
  if (pfDraft.int_ip.includes(':')) {
    pfDraft.int_port = pfDraft.ext_port
    pfDraft.hairpin_nat = false
    pfDraft.wan_ip = ''
  }
}

function syncPfV6Port() {
  if (pfDraft.int_ip.includes(':')) {
    pfDraft.int_port = pfDraft.ext_port
  }
}

const filteredArp = computed(() => {
  const q = neighSearch.value.trim().toLowerCase()
  if (!q) return neighbors.arp
  return neighbors.arp.filter((n) => JSON.stringify(n).toLowerCase().includes(q))
})
const arpPager = usePagination(filteredArp, 20)
const ndpList = computed(() => neighbors.ndp)
const ndpPager = usePagination(ndpList, 20)

function moveRule<T>(arr: T[] | undefined, item: T, delta: number) {
  if (!arr) return
  const idx = arr.indexOf(item)
  const target = idx + delta
  if (idx < 0 || target < 0 || target >= arr.length) return
  const [moved] = arr.splice(idx, 1)
  arr.splice(target, 0, moved)
  pageDirty.markDirty()
}

async function confirmAndSplice<T>(arr: T[] | undefined, idx: number, title: string, targetLabel: string) {
  if (!arr || idx < 0 || idx >= arr.length) return
  const ok = await confirmDanger({
    title,
    message: `确认删除「${targetLabel}」吗？删除后需点击右上角「应用」生效。`,
    confirmText: '确认删除',
  })
  if (!ok) return
  arr.splice(idx, 1)
  pageDirty.markDirty()
}

const deleteLineRule = (idx: number, label: string) => confirmAndSplice(cfg.value?.policy.line_rules, idx, '删除线路分流规则', label)
const deleteAclRule = (idx: number, label: string) => confirmAndSplice(cfg.value?.security.acl_rules, idx, '删除 ACL 规则', label)
const deletePfRule = (idx: number, label: string) => confirmAndSplice(cfg.value?.security.port_forwards, idx, '删除端口映射', label)
const deleteStaticNeighbor = (idx: number, label: string) => confirmAndSplice(cfg.value?.security.static_neighbors, idx, '删除静态 IP-MAC 绑定', label)
const deleteRestriction = (idx: number, label: string) => confirmAndSplice(cfg.value?.security.access_restrictions, idx, '删除访问限制', label)
const deleteDnsPol = (idx: number, label: string) => confirmAndSplice(cfg.value?.dns.resolve_policies, idx, '删除系统解析策略', label)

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
      pageDirty.setBaseline(cfg.value)
      appliedVlans.value=JSON.parse(JSON.stringify(c.vlans||[]))
      appliedStaticRoutes.value=JSON.parse(JSON.stringify(c.static_routes||[]))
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
    routes.ipv6_rules = Array.isArray(r.ipv6_rules) ? r.ipv6_rules : []
    routes.sampledAt = typeof r.sampled_at_utc === 'string' && r.sampled_at_utc ? r.sampled_at_utc : new Date().toISOString()
    routes.error = typeof r.error === 'string' ? r.error : ''
    routes.loaded = true
  } catch (e: any) {
    routes.loaded = false
    routes.error = e?.message || '读取路由表失败'
    if (props.activeId === 'NET-08') loadErr.value = routes.error
  }
}

async function loadStaticRouteRuntime() {
  srRuntimeLoading.value = true
  try {
    await Promise.all([loadRoutes(), loadVlanRuntime()])
  } finally {
    srRuntimeLoading.value = false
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

function openLineRuleDrawer(idx: number) {
  lineRuleEditIdx.value = idx
  const list = cfg.value?.policy?.line_rules || []
  if (idx >= 0 && list[idx]) {
    Object.assign(lineRuleDraft, {
      name: list[idx].name || '',
      src_group: list[idx].src_group || '',
      dst_group: list[idx].dst_group || '',
      src_cidr: list[idx].src_cidr || '',
      dst_cidr: list[idx].dst_cidr || '',
      dst_ip_list: list[idx].dst_ip_list || '',
      target_wan: list[idx].target_wan || cfg.value?.wans[0]?.name || '',
      strict: Boolean(list[idx].strict),
    })
  } else {
    Object.assign(lineRuleDraft, {
      name: `line-${list.length + 1}`,
      src_group: '',
      dst_group: '',
      src_cidr: '',
      dst_cidr: '',
      dst_ip_list: '',
      target_wan: cfg.value?.wans[0]?.name || 'wan1',
      strict: true,
    })
  }
  lineRuleDrawerOpen.value = true
}

function saveLineRuleDraft() {
  if (!cfg.value) return
  const name = lineRuleDraft.name.trim()
  const srcGroup = (lineRuleDraft.src_group || '').trim()
  const dstGroup = (lineRuleDraft.dst_group || '').trim()
  const srcCidr = (lineRuleDraft.src_cidr || '').trim()
  const dstCidr = (lineRuleDraft.dst_cidr || '').trim()
  const dstIPList = (lineRuleDraft.dst_ip_list || '').trim()
  const targetWan = lineRuleDraft.target_wan.trim()
  if (!name || !targetWan) {
    notifyWarning('请填写规则名称并选择目标 WAN')
    return
  }
  if (!srcGroup && !dstGroup && !srcCidr && !dstCidr && !dstIPList) {
    notifyWarning('来源或目的至少填写一项（IP 地址库、IP 地址组或 IP/CIDR）')
    return
  }
  cfg.value.policy.line_rules = cfg.value.policy.line_rules || []
  const copy: LineRule = { name, target_wan: targetWan, strict: Boolean(lineRuleDraft.strict) }
  if (srcGroup) copy.src_group = srcGroup
  if (dstGroup) copy.dst_group = dstGroup
  if (srcCidr) copy.src_cidr = srcCidr
  if (dstCidr) copy.dst_cidr = dstCidr
  if (dstIPList) copy.dst_ip_list = dstIPList
  if (lineRuleEditIdx.value >= 0) cfg.value.policy.line_rules[lineRuleEditIdx.value] = copy
  else cfg.value.policy.line_rules.push(copy)
  pageDirty.markDirty()
  lineRuleDrawerOpen.value = false
  notifySuccess('已写入本地草稿', '请点击右上角「应用」使规则生效')
}

function copyLineRule(idx: number) {
  const list = cfg.value?.policy?.line_rules
  if (!list || !list[idx]) return
  list.splice(idx + 1, 0, { ...list[idx], name: `${list[idx].name}-copy` })
  pageDirty.markDirty()
  notifySuccess('已复制线路分流规则', '请按需调整后点击「应用」生效')
}

// Drawer openers & savers
function openVlanDrawer(idx:number){
  vlanEditIdx.value=idx
  const list=cfg.value?.vlans||[]
  Object.assign(vlanDraft,{name:'',remark:'',disabled:false,parent_iface:vlanInterfaces.value.find(i=>i.is_physical&&!cfg.value?.wans.some(w=>w.interface===i.name))?.name||'',vid:10,mode:'trunk',pvid:0,lan_name:''},idx>=0?list[idx]:{})
  if(!vlanDraft.mode)vlanDraft.mode='trunk'
  vlanDrawerOpen.value=true
}
function saveVlanDraft(){
  if(!cfg.value)return
  cfg.value.vlans=cfg.value.vlans||[]
  const copy={...vlanDraft}
  const prev=cfg.value.vlans[vlanEditIdx.value]
  if(prev&&vlanExternalReference(prev)&&(vlanKey(prev)!==vlanKey(copy)||copy.disabled||copy.lan_name||copy.mode==='access'||copy.pvid===copy.vid)){
    notifyError('VLAN 仍被引用',vlanExternalReference(prev));return
  }
  if(!copy.parent_iface||vlanKey(copy).length>15||!Number.isInteger(copy.vid)||copy.vid<1||copy.vid>4094||cfg.value.vlans.some((v,i)=>i!==vlanEditIdx.value&&vlanKey(v)===vlanKey(copy))){
    notifyError('VLAN 参数错误','检查父口、VID 范围、接口长度及重复配置');return
  }
  if(vlanEditIdx.value>=0)cfg.value.vlans[vlanEditIdx.value]=copy
  else cfg.value.vlans.push(copy)
  pageDirty.markDirty()
  vlanDrawerOpen.value=false
}

function onSrFamilyChange() {
  if (srDraftFamily.value === 'v6') {
    if (!srDraftDestInput.value || !srDraftDestInput.value.includes(':')) srDraftDestInput.value = 'fd00:50::/64'
    if (srDraft.gateway && !srDraft.gateway.includes(':')) srDraft.gateway = ''
  } else {
    if (!srDraftDestInput.value || srDraftDestInput.value.includes(':')) srDraftDestInput.value = '192.168.50.0/24'
    if (srDraft.gateway && srDraft.gateway.includes(':')) srDraft.gateway = ''
  }
}

function openStaticRouteDrawer(idx: number) {
  srEditIdx.value = idx
  const list = cfg.value?.static_routes || []
  const defaultIface = srIfaceOptions.value[0]?.value || cfg.value?.lans?.[0]?.bridge_name || 'br_lan1'
  if (idx >= 0 && list[idx]) {
    const item = list[idx]
    Object.assign(srDraft, { name: '', gateway: '', disabled: false, remark: '', ...item, metric: item.metric || 0 })
    srDraftFamily.value = isIPv6String(item.destination) ? 'v6' : 'v4'
    srDraftDestInput.value = item.destination || ''
    srDraftV4Mask.value = '24'
    srDraftNextHopMode.value = item.gateway ? 'gateway' : 'direct'
    srAllowManualDefault.value = item.destination === '0.0.0.0/0' || item.destination === '::/0'
  } else {
    Object.assign(srDraft, { name: '', destination: '192.168.50.0/24', gateway: '', interface: defaultIface, metric: 0, disabled: false, remark: '' })
    srDraftFamily.value = 'v4'
    srDraftDestInput.value = '192.168.50.0/24'
    srDraftV4Mask.value = '24'
    srDraftNextHopMode.value = 'gateway'
    srAllowManualDefault.value = false
  }
  srDrawerOpen.value = true
}

function copyStaticRoute(idx: number) {
  const list = cfg.value?.static_routes || []
  if (idx < 0 || !list[idx]) return
  const src = list[idx]
  srEditIdx.value = -1
  Object.assign(srDraft, {
    name: src.name ? `${src.name}-copy` : '',
    destination: src.destination,
    gateway: src.gateway || '',
    interface: src.interface,
    metric: src.metric > 0 ? Math.min(65535, src.metric + 10) : 100,
    disabled: !!src.disabled,
    remark: src.remark || '',
  })
  srDraftFamily.value = isIPv6String(src.destination) ? 'v6' : 'v4'
  srDraftDestInput.value = src.destination || ''
  srDraftV4Mask.value = '24'
  srDraftNextHopMode.value = src.gateway ? 'gateway' : 'direct'
  srAllowManualDefault.value = src.destination === '0.0.0.0/0' || src.destination === '::/0'
  srDrawerOpen.value = true
}

function saveSrDraft() {
  if (!cfg.value) return
  const norm = srNormalizedPreview.value
  if (norm.error || !norm.cidr) {
    notifyError('目的地址无效', norm.error || '请输入合法的目的 CIDR')
    return
  }
  if ((norm.cidr === '0.0.0.0/0' || norm.cidr === '::/0') && !srAllowManualDefault.value) {
    notifyError('默认路由受保护', '默认路由由 管理；如需测试手动默认路由请开启高级开关')
    return
  }
  if (!srDraft.interface) {
    notifyError('缺少出接口', '必须明确选择逻辑出接口，不支持自动猜测')
    return
  }
  const gw = srDraftNextHopMode.value === 'direct' ? '' : (srDraft.gateway || '').trim()
  if (srDraftNextHopMode.value === 'gateway' && !gw) {
    notifyError('缺少下一跳网关', '指定网关模式下必须填写下一跳 IP，或切换为直连接口')
    return
  }
  if (gw && isIPv6String(gw) !== (srDraftFamily.value === 'v6')) {
    notifyError('地址族不匹配', '下一跳网关地址族须与目的地址一致')
    return
  }
  const metric = Number.isInteger(srDraft.metric) ? srDraft.metric : 0
  if (metric < 0 || metric > 65535) {
    notifyError('Metric 无效', '跃点数范围须在 0–65535 之间')
    return
  }
  const copy: StaticRoute = {
    name: (srDraft.name || '').trim() || undefined,
    destination: norm.cidr,
    gateway: gw || undefined,
    interface: srDraft.interface,
    metric,
    disabled: !!srDraft.disabled || undefined,
    remark: (srDraft.remark || '').trim() || undefined,
  }
  cfg.value.static_routes = cfg.value.static_routes || []
  const effMetric = copy.metric || 1024
  for (let i = 0; i < cfg.value.static_routes.length; i++) {
    if (i === srEditIdx.value) continue
    const other = cfg.value.static_routes[i]
    if (other.destination === copy.destination && (other.gateway || '') === (copy.gateway || '') && other.interface === copy.interface && (other.metric || 0) === copy.metric) {
      notifyError('重复静态路由', `已存在完全相同的静态路由（${copy.destination}）`)
      return
    }
    if (!copy.disabled && !other.disabled && other.destination === copy.destination && (other.metric || 1024) === effMetric) {
      notifyError('同目的优先级冲突', `已存在相同目的 ${copy.destination} 且等效 Metric=${effMetric} 的启用路由（不支持 ECMP，请设置不同 Metric）`)
      return
    }
  }
  if (srEditIdx.value >= 0) cfg.value.static_routes[srEditIdx.value] = copy
  else cfg.value.static_routes.push(copy)
  pageDirty.markDirty()
  srDrawerOpen.value = false
}

async function changeStaticRoutes(rows: Array<{ index: number; destination: string; name?: string }>, action: 'enable' | 'disable' | 'delete') {
  if (!cfg.value || !rows.length) return
  const verb = { enable: '启用', disable: '停用', delete: '删除' }[action]
  const ok = await confirmDanger({
    title: `${verb}静态路由`,
    message: `确认${verb}选中的 ${rows.length} 条静态路由并写入草稿吗？应用后将同步更新内核路由表，涉及管理网段须使用 120 秒试生效。`,
    confirmText: `确认${verb}`,
  })
  if (!ok) return
  const idxSet = new Set(rows.map((r) => r.index))
  const list = cfg.value.static_routes || []
  if (action === 'delete') {
    cfg.value.static_routes = list.filter((_, i) => !idxSet.has(i))
  } else {
    for (let i = 0; i < list.length; i++) {
      if (idxSet.has(i)) list[i].disabled = action === 'disable' ? true : undefined
    }
  }
  selectedSrRows.value = []
  pageDirty.markDirty()
}

function batchStaticRoutes(action: 'enable' | 'disable' | 'delete') {
  return changeStaticRoutes(selectedSrRows.value, action)
}

function exportStaticRoutes() {
  const rows: StaticRoute[] = filteredStaticRoutes.value.map((r) => ({
    name: r.name || undefined,
    destination: r.destination,
    gateway: r.gateway || undefined,
    interface: r.interface,
    metric: r.metric || 0,
    disabled: r.disabled || undefined,
    remark: r.remark || undefined,
  }))
  const url = URL.createObjectURL(new Blob([JSON.stringify({ format: 'nexvia-static-route-v1', static_routes: rows }, null, 2)], { type: 'application/json' }))
  const a = document.createElement('a')
  a.href = url
  a.download = 'nexvia-static-routes.json'
  a.click()
  URL.revokeObjectURL(url)
}

function openSrImport() {
  srImportError.value = ''
  srImportPreview.value = null
  srImportOpen.value = true
}

function previewSrImport() {
  srImportError.value = ''
  srImportPreview.value = null
  if (!cfg.value) return
  try {
    const data = JSON.parse(srImportText.value)
    if (data.format !== 'nexvia-static-route-v1' || !Array.isArray(data.static_routes) || !data.static_routes.length || data.static_routes.length > 1000) {
      throw new Error('JSON 格式无效或条目数超出 1–1000 范围')
    }
    const knownIfaces = new Set(srIfaceOptions.value.map((o) => o.value))
    const existing = [...(cfg.value.static_routes || [])]
    const valid: StaticRoute[] = []
    const conflicts: string[] = []
    const invalid: string[] = []
    for (const [idx, raw] of data.static_routes.entries()) {
      const n = idx + 1
      const dstRaw = String(raw?.destination || '').trim()
      const norm = isIPv6String(dstRaw) ? normalizeIPv6CIDR(dstRaw) : normalizeIPv4CIDR(dstRaw)
      if (norm.error || !norm.cidr) {
        invalid.push(`第 ${n} 条：目的 CIDR 无效 (${dstRaw})`)
        continue
      }
      const iface = String(raw?.interface || '').trim()
      if (!iface || !knownIfaces.has(iface)) {
        invalid.push(`第 ${n} 条：未知出接口 (${iface || '空'})`)
        continue
      }
      const gw = String(raw?.gateway || '').trim()
      if (gw && isIPv6String(gw) !== isIPv6String(norm.cidr)) {
        invalid.push(`第 ${n} 条：下一跳地址族不匹配 (${gw})`)
        continue
      }
      const metric = Number.isInteger(raw?.metric) ? raw.metric : 0
      if (metric < 0 || metric > 65535) {
        invalid.push(`第 ${n} 条：Metric 超出范围 (${raw?.metric})`)
        continue
      }
      const item: StaticRoute = {
        name: raw?.name ? String(raw.name).trim().slice(0, 64) : undefined,
        destination: norm.cidr,
        gateway: gw || undefined,
        interface: iface,
        metric,
        disabled: raw?.disabled ? true : undefined,
        remark: raw?.remark ? String(raw.remark).trim().slice(0, 256) : undefined,
      }
      const effMetric = item.metric || 1024
      const all = [...existing, ...valid]
      const dup = all.some((o) => o.destination === item.destination && (o.gateway || '') === (item.gateway || '') && o.interface === item.interface && (o.metric || 0) === item.metric)
      if (dup) {
        conflicts.push(`第 ${n} 条：重复路由 ${item.destination}`)
        continue
      }
      const metricConflict = !item.disabled && all.some((o) => !o.disabled && o.destination === item.destination && (o.metric || 1024) === effMetric)
      if (metricConflict) {
        conflicts.push(`第 ${n} 条：同目的同 Metric 冲突 ${item.destination} (metric=${effMetric})`)
        continue
      }
      valid.push(item)
    }
    srImportPreview.value = { valid, conflicts, invalid }
  } catch (e: any) {
    srImportError.value = e?.message || '解析导入 JSON 失败'
  }
}

async function applySrImport() {
  if (!cfg.value || !srImportPreview.value?.valid.length) return
  const ok = await confirmDanger({
    title: '追加静态路由草稿',
    message: `将追加 ${srImportPreview.value.valid.length} 条有效静态路由到当前草稿（保留既有路由，忽略冲突/无效项），点击「应用」时执行后端完整校验。`,
    confirmText: '确认追加',
  })
  if (!ok) return
  cfg.value.static_routes = [...(cfg.value.static_routes || []), ...srImportPreview.value.valid]
  pageDirty.markDirty()
  srImportOpen.value = false
  srImportPreview.value = null
}

function openAclDrawer(idx: number) {
  aclEditIdx.value = idx
  const list = cfg.value?.security.acl_rules || []
  if (idx >= 0 && list[idx]) {
    Object.assign(aclDraft, {
      disabled: false,
      src_device_group: '',
      src_cidr: '',
      dst_cidr: '',
      src_group: '',
      dst_group: '',
      direction: 'forward',
      expires_at: '',
      proto: 'any',
      dst_port: 0,
      port_group: '',
      time_group: '',
      remark: '',
      ...list[idx],
    })
  } else {
    Object.assign(aclDraft, {
      name: `acl-${list.length + 1}`,
      disabled: false,
      src_device_group: '',
      src_cidr: '',
      dst_cidr: '',
      src_group: '',
      dst_group: '',
      direction: 'forward',
      expires_at: '',
      proto: 'any',
      dst_port: 0,
      port_group: '',
      time_group: '',
      action: 'drop',
      remark: '',
    })
  }
  aclDrawerOpen.value = true
}

function saveAclDraft() {
  if (!cfg.value) return
  cfg.value.security.acl_rules = cfg.value.security.acl_rules || []
  const copy: ACLRule = { name: aclDraft.name.trim(), action: aclDraft.action }
  if (aclDraft.disabled) copy.disabled = true
  if (aclDraft.direction && aclDraft.direction !== 'forward') copy.direction = aclDraft.direction
  if (aclDraft.src_device_group?.trim()) copy.src_device_group = aclDraft.src_device_group.trim()
  if (aclDraft.src_group?.trim()) copy.src_group = aclDraft.src_group.trim()
  if (aclDraft.dst_group?.trim()) copy.dst_group = aclDraft.dst_group.trim()
  if (aclDraft.src_cidr?.trim()) copy.src_cidr = aclDraft.src_cidr.trim()
  if (aclDraft.dst_cidr?.trim()) copy.dst_cidr = aclDraft.dst_cidr.trim()
  if (aclDraft.proto && aclDraft.proto !== 'any') copy.proto = aclDraft.proto
  if (aclDraft.dst_port && (aclDraft.proto === 'tcp' || aclDraft.proto === 'udp')) copy.dst_port = aclDraft.dst_port
  if (aclDraft.port_group?.trim()) copy.port_group = aclDraft.port_group.trim()
  if (aclDraft.time_group?.trim()) copy.time_group = aclDraft.time_group.trim()
  if (aclDraft.expires_at?.trim()) copy.expires_at = aclDraft.expires_at.trim()
  if (aclDraft.remark?.trim()) copy.remark = aclDraft.remark.trim()
  if (aclEditIdx.value >= 0) cfg.value.security.acl_rules[aclEditIdx.value] = copy
  else cfg.value.security.acl_rules.push(copy)
  aclDrawerOpen.value = false
}

function openPfDrawer(idx: number, isV6 = false) {
  pfEditIdx.value = idx
  const list = cfg.value?.security.port_forwards || []
  if (idx >= 0 && list[idx]) {
    Object.assign(pfDraft, { wan_ip: '', ...list[idx] })
  } else {
    Object.assign(pfDraft, {
      name: `${isV6 ? 'v6-in' : 'pf'}-${list.length + 1}`,
      wan_name: cfg.value?.wans[0]?.name || 'wan1',
      wan_ip: '',
      proto: 'tcp',
      ext_port: isV6 ? 443 : 8443,
      int_ip: isV6 ? '2001:db8::50' : '10.10.10.50',
      int_port: 443,
      hairpin_nat: false,
    })
  }
  pfDrawerOpen.value = true
}

function savePfDraft() {
  if (!cfg.value) return
  cfg.value.security.port_forwards = cfg.value.security.port_forwards || []
  const copy = { ...pfDraft, name: pfDraft.name.trim(), int_ip: pfDraft.int_ip.trim() }
  if (copy.int_ip.includes(':')) {
    copy.int_port = copy.ext_port
    copy.hairpin_nat = false
    delete copy.wan_ip
  } else if (!copy.wan_ip?.trim()) {
    delete copy.wan_ip
  }
  if (pfEditIdx.value >= 0) cfg.value.security.port_forwards[pfEditIdx.value] = copy
  else cfg.value.security.port_forwards.push(copy)
  pfDrawerOpen.value = false
}

function openNeighborDrawer(idx: number) {
  neighEditIdx.value = idx
  const list = cfg.value?.security.static_neighbors || []
  if (idx >= 0 && list[idx]) Object.assign(neighDraft, { remark: '', ...list[idx] })
  else Object.assign(neighDraft, { interface: 'br_lan1', ip: '10.10.10.50', mac: 'aa:bb:cc:dd:ee:01', remark: '' })
  neighDrawerOpen.value = true
}

function saveNeighborDraft() {
  if (!cfg.value) return
  cfg.value.security.static_neighbors = cfg.value.security.static_neighbors || []
  const copy = { ...neighDraft }
  if (neighEditIdx.value >= 0) cfg.value.security.static_neighbors[neighEditIdx.value] = copy
  else cfg.value.security.static_neighbors.push(copy)
  neighDrawerOpen.value = false
}

function openRestrictionDrawer(idx: number) {
  restEditIdx.value = idx
  const list = cfg.value?.security.access_restrictions || []
  if (idx >= 0 && list[idx]) {
    Object.assign(restDraft, { client_ip: '', block_domains: [], ...list[idx] })
    restDomainsText.value = (list[idx].block_domains || []).join(', ')
  } else {
    Object.assign(restDraft, { name: `limit-${list.length + 1}`, client_ip: '', block_wan: false, block_domains: [], enabled: true })
    restDomainsText.value = ''
  }
  restDrawerOpen.value = true
}

function saveRestrictionDraft() {
  if (!cfg.value) return
  cfg.value.security.access_restrictions = cfg.value.security.access_restrictions || []
  const copy: AccessRestriction = {
    ...restDraft,
    block_domains: restDomainsText.value.split(',').map((s) => s.trim()).filter(Boolean),
  }
  if (restEditIdx.value >= 0) cfg.value.security.access_restrictions[restEditIdx.value] = copy
  else cfg.value.security.access_restrictions.push(copy)
  restDrawerOpen.value = false
}

function openDnsPolDrawer(idx: number) {
  dnsPolEditIdx.value = idx
  const list = cfg.value?.dns.resolve_policies || []
  if (idx >= 0 && list[idx]) Object.assign(dnsPolDraft, { upstream: '', ...list[idx] })
  else Object.assign(dnsPolDraft, { name: `dns-pol-${list.length + 1}`, domain: 'example.cn', upstream: '', direct_nftset: true })
  dnsPolDrawerOpen.value = true
}

function saveDnsPolDraft() {
  if (!cfg.value) return
  cfg.value.dns.resolve_policies = cfg.value.dns.resolve_policies || []
  const copy = { ...dnsPolDraft }
  if (dnsPolEditIdx.value >= 0) cfg.value.dns.resolve_policies[dnsPolEditIdx.value] = copy
  else cfg.value.dns.resolve_policies.push(copy)
  dnsPolDrawerOpen.value = false
}

async function commitConfig() {
  if (!cfg.value) return
  await submitLock.run('full-base-commit', async () => {
    saving.value = true
    try {
      const res = await apiRequest<{ version: number }>('/api/v1/config/base', {
        method: 'POST',
        headers: { 'Idempotency-Key': `ui-r2-${Date.now()}` },
        body: JSON.stringify({ expected_version: cfg.value!.version, config: cfg.value }),
      })
      cfg.value!.version = res.version
      pageDirty.endEdit()
      appliedVlans.value=JSON.parse(JSON.stringify(cfg.value!.vlans||[]))
      appliedStaticRoutes.value=JSON.parse(JSON.stringify(cfg.value!.static_routes||[]))
      if(props.activeId==='NET-06')await loadVlanRuntime()
      if(props.activeId==='NET-07')await loadStaticRouteRuntime()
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
  await submitLock.run('full-base-trial', async () => {
    saving.value = true
    const id = `ui-full-trial-${Date.now()}`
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
        if (trialCountdown.value > 0) trialCountdown.value--
        else if (timer) {
          clearInterval(timer)
          timer = null
        }
      }, 1000)
      notifyWarning('已进入 120 秒试生效保护', '请完成管理员密码复核，超时将自动回滚')
    } catch (e: any) {
      notifyError('启动试生效失败', `${formatErrorMessage(e)}（原配置未受影响）`)
    } finally {
      saving.value = false
    }
  })
}

async function confirmTrial(reauthPassword: string) {
  if (!cfg.value) return
  await submitLock.run('full-base-trial-confirm', async () => {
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
      await loadConfig()
      if(props.activeId==='NET-06')await loadVlanRuntime()
      if(props.activeId==='NET-07')await loadStaticRouteRuntime()
      notifySuccess('试生效已确认并固化', '新配置已写入最近有效恢复点')
    } catch (e: any) {
      notifyError('试生效确认失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

watch(routeAutoRefresh, (enabled) => {
  if (routeRefreshTimer) {
    clearInterval(routeRefreshTimer)
    routeRefreshTimer = null
  }
  if (enabled && props.activeId === 'NET-08') {
    routeRefreshTimer = setInterval(() => {
      if (props.activeId === 'NET-08' && !routeLoading.value) void loadRouteTableRuntime()
    }, 10000)
  }
})

watch(
  () => props.activeId,
  () => {
    if (props.activeId !== 'NET-08' && routeRefreshTimer) {
      clearInterval(routeRefreshTimer)
      routeRefreshTimer = null
      routeAutoRefresh.value = false
    }
    if (props.activeId === 'NET-06') void loadVlanRuntime()
    if (props.activeId === 'NET-07') void loadStaticRouteRuntime()
    if (props.activeId === 'NET-04') void loadIPv6Status()
    if (props.activeId === 'DNS-04') void loadDNSAssociationGate()
    if (props.activeId === 'NET-08') void loadRouteTableRuntime()
    if (props.activeId === 'POL-02' || props.activeId === 'POL-03') void loadWanHealthRuntime()
    if (props.activeId === 'POL-03') void loadLineIPLibraries()
    if (props.activeId === 'SEC-05') void loadNeighbors()
  },
)

onMounted(async () => {
  await loadConfig()
  if (props.activeId === 'NET-06') await loadVlanRuntime()
  if (props.activeId === 'NET-07') await loadStaticRouteRuntime()
  if (props.activeId === 'NET-04') await loadIPv6Status()
  if (props.activeId === 'DNS-04') await loadDNSAssociationGate()
  if (props.activeId === 'NET-08') await loadRouteTableRuntime()
  if (props.activeId === 'POL-02' || props.activeId === 'POL-03') await loadWanHealthRuntime()
  if (props.activeId === 'POL-03') await loadLineIPLibraries()
  if (props.activeId === 'SEC-05') await loadNeighbors()
})

onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
  if (routeRefreshTimer) clearInterval(routeRefreshTimer)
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

.sr-expand-box {
  padding: 8px 16px;
  background: var(--nx-surface-alt, #f8fafc);
  font-size: 12px;
}

.sr-import-summary {
  margin-top: 8px;
  padding: 8px 10px;
  border-radius: 4px;
  background: var(--nx-surface-alt, #f8fafc);
  font-size: 12px;
}
</style>
