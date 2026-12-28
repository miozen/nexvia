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
          <div class="nx-pagehead-sub">系统依据所选直连双栈 IP 地址库（默认 cn_ipv4 + cn_ipv6）执行粗粒度分流，未命中地址库的公网流量在代理就绪时交付 TUN；未装代理时保持原生直连。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" :loading="runtimeLoading" @click="loadPolicyRuntime">刷新状态</el-button>
          <el-button size="small" type="warning" :disabled="readonly" :loading="saving" @click="startTrialApply">120 秒试生效</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="saveConfig">应用</el-button>
        </div>
      </div>

      <div class="pol-summary-grid">
        <el-card shadow="never" class="pol-stat-card">
          <div class="pol-stat-label">当前绑定直连 IP 地址库</div>
          <div class="pol-stat-val">
            <StatusBadge
              :tone="selectedLevel1Meta.hasAnyActive ? 'ok' : 'warn'"
              :label="selectedLevel1Meta.statusLabel"
            />
          </div>
          <div class="pol-stat-sub">
            IPv4: {{ selectedLevel1Meta.v4Name }} ({{ selectedLevel1Meta.v4Version || '未导入' }}) · IPv6: {{ selectedLevel1Meta.v6Name }} ({{ selectedLevel1Meta.v6Version || '未导入' }})
            <el-button link type="primary" size="small" @click="emit('navigate', 'OBJ-08')">管理地址库</el-button>
          </div>
        </el-card>
        <el-card shadow="never" class="pol-stat-card">
          <div class="pol-stat-label">代理服务 TUN 交付状态</div>
          <div class="pol-stat-val">
            <StatusBadge
              :tone="runtimeProbe.omnia_installed ? (runtimeProbe.omnia_running ? 'ok' : 'warn') : 'neutral'"
              :label="runtimeProbe.omnia_installed ? (runtimeProbe.omnia_running ? '已安装且运行中' : '已安装但未运行') : '未安装（基础路由独立运行）'"
            />
          </div>
          <div class="pol-stat-sub">
            {{ runtimeProbe.d56_fallback_direct ? '当前一级分流自动保持原生直连（D56 保护）' : '代理整体接入健康，可接收非国内流量' }}
          </div>
        </el-card>
        <el-card shadow="never" class="pol-stat-card">
          <div class="pol-stat-label">双栈一级分流生效状态</div>
          <div class="pol-stat-val" style="display: flex; gap: 6px; flex-wrap: wrap">
            <StatusBadge :tone="cfg.policy.enable_level1_cn_v4 ? 'ok' : 'neutral'" :label="cfg.policy.enable_level1_cn_v4 ? 'IPv4 已启用' : 'IPv4 未启用'" />
            <StatusBadge :tone="cfg.policy.enable_level1_cn_v6 ? 'ok' : 'neutral'" :label="cfg.policy.enable_level1_cn_v6 ? 'IPv6 已启用' : 'IPv6 未启用'" />
          </div>
          <div class="pol-stat-sub">
            自定义分流规则 {{ (cfg.policy.custom_paths || []).filter((r) => r.enabled).length }} / {{ (cfg.policy.custom_paths || []).length }} 条启用
            <el-button link type="primary" size="small" @click="emit('navigate', 'POL-04')">管理自定义分流</el-button>
          </div>
        </el-card>
        <el-card shadow="never" class="pol-stat-card">
          <div class="pol-stat-label">应急直连开关</div>
          <div class="pol-stat-val">
            <StatusBadge :tone="emergencyActive ? 'warn' : 'ok'" :label="emergencyActive ? '应急直连生效中' : '未启用'" />
          </div>
          <div class="pol-stat-sub">
            {{ cfg.policy.emergency_direct_until ? `到期：${cfg.policy.emergency_direct_until}` : '未设置限期到期时间' }}
            <el-button link type="primary" size="small" @click="emit('navigate', 'POL-06')">路径诊断</el-button>
          </div>
        </el-card>
      </div>

      <div class="nx-flow">
        <div class="nx-flow-step"><b>1. 安全与本地豁免</b><span>ACL 底线、内网/组播与端口映射回程不入代理</span></div>
        <span class="nx-flow-arr">→</span>
        <div class="nx-flow-step"><b>2. 自定义分流（POL-04）</b><span>按顺序首条匹配对象规则，优先级高于默认地址库</span></div>
        <span class="nx-flow-arr">→</span>
        <div class="nx-flow-step"><b>3. 一级 IP 地址库（POL-01）</b><span>命中直连库走原生 WAN，其余在代理就绪时交付 TUN</span></div>
      </div>

      <el-card shadow="never">
        <el-form label-width="210px" size="small" style="max-width: 740px" :disabled="readonly">
          <el-form-item label="启用 IPv4 一级国内直连分流">
            <el-switch v-model="cfg.policy.enable_level1_cn_v4" />
            <span class="hint">开启后未命中下方 IPv4 直连地址库的公网流量在代理就绪时交付 TUN</span>
          </el-form-item>
          <el-form-item label="IPv4 直连 IP 地址库（OBJ-08）">
            <el-select v-model="cfg.policy.level1_v4_list_id" style="width: 340px" placeholder="默认 cn_ipv4">
              <el-option v-for="lib in v4Libraries" :key="lib.id" :label="`${lib.name} (${lib.id})`" :value="lib.id" />
            </el-select>
            <span class="hint">默认选中 cn_ipv4（中国大陆 IPv4）</span>
          </el-form-item>
          <el-form-item label="启用 IPv6 一级国内直连分流">
            <el-switch v-model="cfg.policy.enable_level1_cn_v6" />
            <span class="hint">与 IPv4 独立控制；IPv6 代理未就绪时自动保持原生直连</span>
          </el-form-item>
          <el-form-item label="IPv6 直连 IP 地址库（OBJ-08）">
            <el-select v-model="cfg.policy.level1_v6_list_id" style="width: 340px" placeholder="默认 cn_ipv6">
              <el-option v-for="lib in v6Libraries" :key="lib.id" :label="`${lib.name} (${lib.id})`" :value="lib.id" />
            </el-select>
            <span class="hint">默认选中 cn_ipv6（中国大陆 IPv6）</span>
          </el-form-item>
          <el-form-item label="人工应急直连开关">
            <el-switch v-model="cfg.policy.emergency_direct" />
            <span class="hint">开启后临时暂停交付代理，所有受影响流量走原生直连（不绕过安全 ACL）</span>
          </el-form-item>
          <el-form-item label="应急直连到期时间（可选）">
            <div style="display: flex; gap: 8px; width: 100%; align-items: center; flex-wrap: wrap">
              <el-input
                v-model="cfg.policy.emergency_direct_until"
                placeholder="RFC3339，例如 2026-12-28T23:59:59+08:00"
                style="flex: 1; min-width: 240px"
              />
              <el-button size="small" :disabled="readonly" @click="setEmergencyDurationDraft(30)">+30 分钟</el-button>
              <el-button size="small" :disabled="readonly" @click="setEmergencyDurationDraft(120)">+2 小时</el-button>
              <el-button size="small" :disabled="readonly" @click="clearEmergencyDraft">清空</el-button>
            </div>
          </el-form-item>
        </el-form>
      </el-card>
    </template>

    <!-- POL-04: 自定义分流 -->
    <template v-else-if="activeId === 'POL-04' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>自定义分流</h1>
          <div class="nx-pagehead-sub">按顺序首条匹配，显式选择对象管理中的终端/设备组、IP 组、MAC 组、IP 地址库、端口组、协议组与时间组，指定强制直连、交付代理或继承默认，优先级高于一级 IP 地址库。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="saveConfig">应用</el-button>
        </div>
      </div>

      <div class="nx-notice-bar" :class="emergencyActive ? 'warn' : 'info'" style="margin-bottom: 12px">
        <span>ⓘ</span>
        <div style="display: flex; gap: 12px; align-items: center; flex-wrap: wrap">
          <span>
            当前一级分流：IPv4 {{ cfg.policy.enable_level1_cn_v4 ? `已启用 (${cfg.policy.level1_v4_list_id || 'cn_ipv4'})` : '未启用' }} / IPv6 {{ cfg.policy.enable_level1_cn_v6 ? `已启用 (${cfg.policy.level1_v6_list_id || 'cn_ipv6'})` : '未启用' }}
            · 代理服务：{{ runtimeProbe.omnia_installed ? (runtimeProbe.omnia_running ? '运行中' : '已停止') : '未安装（交付代理规则将回退直连）' }}
            <template v-if="emergencyActive"> · <b>应急直连生效中，自定义代理规则暂不交付 TUN</b></template>
          </span>
          <el-button link type="primary" size="small" @click="emit('navigate', 'POL-01')">查看一级 IP 分流</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <div class="nx-table-toolbar">
          <div class="nx-table-toolbar-left" style="display: flex; gap: 8px; align-items: center; flex-wrap: wrap">
            <el-button size="small" type="primary" plain :disabled="readonly" @click="openPathDrawer(-1)">
              <NxIcon name="plus" :size="14" style="margin-right: 4px" />新增规则
            </el-button>
            <el-input v-model="pathSearch" size="small" clearable placeholder="搜索规则名 / 对象 / IP / 地址库" style="width: 260px" />
          </div>
          <div class="nx-table-toolbar-right">
            <span style="font-size: 12px; color: var(--nx-muted)">按行顺序首条匹配，请使用「上移 / 下移」调整实际执行优先级</span>
          </div>
        </div>
        <el-table :data="filteredCustomPaths" size="small" border empty-text="暂无自定义分流规则">
          <el-table-column label="顺序" width="60">
            <template #default="{ row }"><span class="nx-mono">#{{ row.index + 1 }}</span></template>
          </el-table-column>
          <el-table-column label="规则名称" min-width="125">
            <template #default="{ row }">
              <strong>{{ row.rule.name }}</strong>
            </template>
          </el-table-column>
          <el-table-column label="来源条件（OBJ-01/02/03）" min-width="180">
            <template #default="{ row }">
              <div class="pol-match-cell">
                <el-tag v-if="row.rule.src_device_group" size="small" type="success" effect="plain">设备组: {{ row.rule.src_device_group }}</el-tag>
                <el-tag v-if="row.rule.src_group" size="small" type="info" effect="plain">IP组: {{ row.rule.src_group }}</el-tag>
                <el-tag v-if="row.rule.src_mac_group" size="small" type="warning" effect="plain">MAC组: {{ row.rule.src_mac_group }}</el-tag>
                <span v-if="row.rule.src_cidr" class="nx-mono">{{ row.rule.src_cidr }}</span>
                <span v-if="!row.rule.src_device_group && !row.rule.src_group && !row.rule.src_mac_group && !row.rule.src_cidr" class="pol-muted">任意来源</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="目的条件（OBJ-02/08）" min-width="180">
            <template #default="{ row }">
              <div class="pol-match-cell">
                <el-tag v-if="row.rule.dst_ip_list" size="small" type="primary" effect="plain">地址库: {{ ipListLabel(row.rule.dst_ip_list) }}</el-tag>
                <el-tag v-if="row.rule.dst_group" size="small" type="info" effect="plain">IP组: {{ row.rule.dst_group }}</el-tag>
                <span v-if="row.rule.dst_cidr" class="nx-mono">{{ row.rule.dst_cidr }}</span>
                <span v-if="!row.rule.dst_ip_list && !row.rule.dst_group && !row.rule.dst_cidr" class="pol-muted">任意目的</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="协议 / 端口 / 时间" min-width="150">
            <template #default="{ row }">
              <div class="pol-match-cell">
                <el-tag v-if="row.rule.protocol_group" size="small" effect="plain">协议: {{ row.rule.protocol_group }}</el-tag>
                <el-tag v-if="row.rule.port_group" size="small" effect="plain">端口: {{ row.rule.port_group }}</el-tag>
                <el-tag v-if="row.rule.time_group" size="small" type="info" effect="plain">时间: {{ row.rule.time_group }}</el-tag>
                <span v-if="!row.rule.protocol_group && !row.rule.port_group && !row.rule.time_group" class="pol-muted">全部协议/全天</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="路径动作" width="126">
            <template #default="{ row }">
              <StatusBadge :tone="customActionTone(row.rule.action)" :label="customActionLabel(row.rule.action)" />
            </template>
          </el-table-column>
          <el-table-column label="启用" width="70">
            <template #default="{ row }">
              <el-switch v-model="row.rule.enabled" :disabled="readonly" />
            </template>
          </el-table-column>
          <el-table-column label="操作" width="230" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link :disabled="readonly || Boolean(pathSearch.trim()) || row.index === 0" @click="movePath(row.index, -1)">上移</el-button>
              <el-button size="small" link :disabled="readonly || Boolean(pathSearch.trim()) || row.index === (cfg.policy.custom_paths?.length || 1) - 1" @click="movePath(row.index, 1)">下移</el-button>
              <el-button size="small" link :disabled="readonly" @click="copyPath(row.index)">复制</el-button>
              <el-button size="small" link type="primary" :disabled="readonly" @click="openPathDrawer(row.index)">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="deletePath(row.index, row.rule.name)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="pol-fallback-row">
          <StatusBadge tone="neutral" label="默认兜底" />
          <span>未命中以上自定义规则的流量，按顺序进入「一级 IP 分流」（命中 {{ cfg.policy.level1_v4_list_id || 'cn_ipv4' }} / {{ cfg.policy.level1_v6_list_id || 'cn_ipv6' }} 直连，其余在代理就绪时交付 TUN）。</span>
          <el-button link type="primary" size="small" @click="emit('navigate', 'POL-01')">前往 POL-01</el-button>
        </div>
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

      <div class="nx-notice-bar warn" style="margin-bottom: 12px">
        <span>ⓘ</span>
        <div>当前基础版本尚未提供本机运行及安装更新的严格代理执行能力。严格代理选项暂不可用，服务端会拒绝该配置并保留原配置。</div>
      </div>

      <el-card shadow="never" style="margin-bottom: 12px">
        <template #header><span>本机出站策略配置</span></template>
        <el-form label-width="190px" size="small" style="max-width: 600px" :disabled="readonly">
          <el-form-item label="本机默认运行出站">
            <el-select v-model="cfg.policy.host_outbound" style="width: 100%">
              <el-option label="直连 WAN（当前唯一可用）" value="direct_wan" />
              <el-option label="代理出站（不降级，当前基础版本暂不可用）" value="strict_proxy" disabled />
            </el-select>
          </el-form-item>
          <el-form-item label="安装与更新出站">
            <el-select v-model="cfg.policy.update_outbound" style="width: 100%">
              <el-option label="直连 WAN（当前唯一可用）" value="direct_wan" />
              <el-option label="代理出站（不降级，当前基础版本暂不可用）" value="strict_proxy" disabled />
            </el-select>
          </el-form-item>
        </el-form>
      </el-card>

      <el-card shadow="never">
        <template #header><span>本机、安装更新与组件出站职责边界</span></template>
        <el-table :data="outboundMatrix" size="small" border>
          <el-table-column prop="scope" label="流量归属" width="180" />
          <el-table-column prop="desc" label="涵盖流量与职责" min-width="240" />
          <el-table-column label="当前策略" width="150">
            <template #default="{ row }">
              <StatusBadge :tone="row.tone" :label="row.policy" />
            </template>
          </el-table-column>
          <el-table-column label="关联页面" width="140">
            <template #default="{ row }">
              <el-button link type="primary" size="small" @click="emit('navigate', row.target)">{{ row.targetLabel }}</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- POL-06: 分流诊断与故障处理 -->
    <template v-else-if="activeId === 'POL-06'">
      <div class="nx-pagehead">
        <div>
          <h1>分流诊断与故障处理</h1>
          <div class="nx-pagehead-sub">输入源/目标 IPv4 或 IPv6 地址，推演当前系统实际命中的分流规则与接入健康状态，并提供受控限期应急直连。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button v-if="cfg && emergencyActive" size="small" type="success" plain :disabled="readonly" :loading="saving" @click="cancelEmergencyDirect">
            撤销应急直连
          </el-button>
          <el-button v-if="cfg" size="small" type="danger" plain :disabled="readonly" :loading="saving" @click="triggerEmergencyDirect(30)">
            应急直连 30 分钟
          </el-button>
          <el-button v-if="cfg" size="small" type="warning" plain :disabled="readonly" :loading="saving" @click="triggerEmergencyDirect(120)">
            应急直连 2 小时
          </el-button>
        </div>
      </div>

      <div v-if="cfg" class="pol-summary-grid" style="margin-bottom: 12px">
        <el-card shadow="never" class="pol-stat-card">
          <div class="pol-stat-label">应急直连状态</div>
          <div class="pol-stat-val">
            <StatusBadge :tone="emergencyActive ? 'warn' : 'ok'" :label="emergencyActive ? '已启用（暂停交付代理）' : '未启用'" />
          </div>
          <div class="pol-stat-sub">{{ cfg.policy.emergency_direct_until ? `到期：${cfg.policy.emergency_direct_until}` : '点击右上角可开启限期应急直连' }}</div>
        </el-card>
        <el-card shadow="never" class="pol-stat-card">
          <div class="pol-stat-label">代理服务状态</div>
          <div class="pol-stat-val">
            <StatusBadge
              :tone="runtimeProbe.omnia_installed ? (runtimeProbe.omnia_running ? 'ok' : 'warn') : 'neutral'"
              :label="runtimeProbe.omnia_installed ? (runtimeProbe.omnia_running ? '已安装且运行中' : '已安装已停止') : '未安装（基础路由独立运行）'"
            />
          </div>
          <div class="pol-stat-sub">整体故障回退直连：{{ runtimeProbe.d56_fallback_direct ? '当前生效' : '未触发' }}</div>
        </el-card>
        <el-card shadow="never" class="pol-stat-card">
          <div class="pol-stat-label">相关诊断工具</div>
          <div class="pol-stat-val" style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-button size="small" plain @click="emit('navigate', 'NET-08')">内核路由表查询 (NET-08)</el-button>
            <el-button size="small" plain @click="emit('navigate', 'DIA-01')">连通性实测 (DIA-01)</el-button>
          </div>
          <div class="pol-stat-sub">本页仅做控制面策略推演与应急处置，不主动发包探测公网</div>
        </el-card>
      </div>

      <el-card shadow="never">
        <template #header><span>分流路径推演</span></template>
        <el-form inline size="small" style="margin-bottom: 12px" @submit.prevent="runDiagnose">
          <el-form-item label="源 IP（可选，用于匹配自定义分流来源）">
            <el-input v-model="diagSrcIP" clearable placeholder="例如 10.10.10.50" style="width: 200px" />
          </el-form-item>
          <el-form-item label="目标 IP (IPv4/IPv6)">
            <el-input v-model="diagIP" placeholder="8.8.8.8 或 1.0.1.5" style="width: 240px" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" native-type="submit" :loading="diagLoading">执行路径推演</el-button>
          </el-form-item>
        </el-form>
        <el-descriptions v-if="diagRes" :column="2" border size="small">
          <el-descriptions-item label="源 IP"><span class="nx-mono">{{ diagRes.src_ip || '未指定（按任意来源推演）' }}</span></el-descriptions-item>
          <el-descriptions-item label="目标 IP"><span class="nx-mono">{{ diagRes.dst_ip }}</span></el-descriptions-item>
          <el-descriptions-item label="计划策略动作">
            <StatusBadge
              :tone="String(diagRes.planned_decision || '').includes('PROXY') ? 'warn' : 'ok'"
              :label="decisionLabel(diagRes.planned_decision)"
            />
          </el-descriptions-item>
          <el-descriptions-item label="最终生效路径">
            <StatusBadge
              :tone="String(diagRes.decision || '').includes('PROXY') ? 'warn' : 'ok'"
              :label="decisionLabel(diagRes.decision)"
            />
          </el-descriptions-item>
          <el-descriptions-item label="命中规则"><span class="nx-mono">{{ diagRes.matched_rule }}</span></el-descriptions-item>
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

    <!-- 自定义分流规则抽屉 -->
    <el-drawer
      v-model="pathDrawerOpen"
      :title="pathEditIdx < 0 ? '新增自定义分流规则' : '编辑自定义分流规则'"
      size="min(580px, 100vw)"
      :before-close="beforeClosePathDrawer"
    >
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="规则名称" required>
          <el-input v-model="pathDraft.name" placeholder="例如 office-direct" @input="drawerDirty.markDirty()" />
        </el-form-item>

        <el-divider content-position="left">来源对象（可任选一项或组合）</el-divider>
        <el-row :gutter="10">
          <el-col :span="12">
            <el-form-item label="来源设备组（OBJ-01）">
              <el-select v-model="pathDraft.src_device_group" filterable clearable placeholder="可选" style="width: 100%" @change="drawerDirty.markDirty()">
                <el-option v-for="opt in objOpts.deviceGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="来源 IP 地址组（OBJ-02）">
              <el-select v-model="pathDraft.src_group" filterable clearable placeholder="可选" style="width: 100%" @change="drawerDirty.markDirty()">
                <el-option v-for="opt in objOpts.ipGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="10">
          <el-col :span="12">
            <el-form-item label="来源 MAC 地址组（OBJ-03）">
              <el-select v-model="pathDraft.src_mac_group" filterable clearable placeholder="可选" style="width: 100%" @change="drawerDirty.markDirty()">
                <el-option v-for="opt in objOpts.macGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="来源终端或 IP / CIDR">
              <el-select v-model="pathDraft.src_cidr" filterable allow-create clearable default-first-option placeholder="例如 10.10.10.50/32" style="width: 100%" @change="drawerDirty.markDirty()">
                <el-option v-for="opt in objOpts.deviceOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>

        <el-divider content-position="left">目的对象（可任选一项或组合）</el-divider>
        <el-row :gutter="10">
          <el-col :span="12">
            <el-form-item label="目的 IP 地址库（OBJ-08）">
              <el-select v-model="pathDraft.dst_ip_list" filterable clearable placeholder="如中国联通/电信/移动/自定义库" style="width: 100%" @change="drawerDirty.markDirty()">
                <el-option v-for="lib in ipLibraries" :key="lib.id" :label="`${lib.name} (${lib.id})`" :value="lib.id" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="目的 IP 地址组（OBJ-02）">
              <el-select v-model="pathDraft.dst_group" filterable clearable placeholder="可选" style="width: 100%" @change="drawerDirty.markDirty()">
                <el-option v-for="opt in objOpts.ipGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="目的 IP / CIDR（支持 IPv4 / IPv6）">
          <el-input v-model="pathDraft.dst_cidr" clearable placeholder="例如 1.1.1.0/24 或 2606:4700::/32" @input="drawerDirty.markDirty()" />
        </el-form-item>

        <el-divider content-position="left">协议、端口与生效时间（可选）</el-divider>
        <el-row :gutter="10">
          <el-col :span="8">
            <el-form-item label="协议组（OBJ-06）">
              <el-select v-model="pathDraft.protocol_group" filterable clearable placeholder="全部协议" style="width: 100%" @change="drawerDirty.markDirty()">
                <el-option v-for="opt in objOpts.protocolGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="端口组（OBJ-05）">
              <el-select v-model="pathDraft.port_group" filterable clearable placeholder="全部端口" style="width: 100%" @change="drawerDirty.markDirty()">
                <el-option v-for="opt in objOpts.portGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="时间组（OBJ-07）">
              <el-select v-model="pathDraft.time_group" filterable clearable placeholder="全天生效" style="width: 100%" @change="drawerDirty.markDirty()">
                <el-option v-for="opt in objOpts.timeGroupOptions.value" :key="opt.value" :label="opt.label" :value="opt.value" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        <div class="pol-drawer-hint">提示：至少填写一项匹配条件；空对象组匹配 0 流量，不会放大为全匹配。域名组（OBJ-04）归口 DNS 关联与独立代理组件（Omnia），不在基础三层路径规则中直接匹配。</div>

        <el-form-item label="路径动作" required style="margin-top: 12px">
          <el-select v-model="pathDraft.action" style="width: 100%" @change="drawerDirty.markDirty()">
            <el-option label="强制直连（direct_wan）— 跳过一级分流直接走原生 WAN" value="direct_wan" />
            <el-option label="交付代理（proxy_tun）— 代理就绪时直接交付 TUN" value="proxy_tun" />
            <el-option label="继承默认分流（inherit_default）— 终止后续自定义规则，按 POL-01 地址库分流" value="inherit_default" />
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
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest as apiFetch, createSubmitLock, formatErrorMessage } from './api'
import { useFormDirty, useObjectOptions } from './composables'
import { confirmDanger, confirmUnsavedLeave } from './confirm'
import { notifyError, notifySuccess, notifyWarning } from './notify'
import NxIcon from './NxIcon.vue'
import StatusBadge from './StatusBadge.vue'
import TrialConfirmDialog from './TrialConfirmDialog.vue'
import type { BaseConfig, CustomPathRule } from './types'

interface IPLibItem {
  id: string
  name: string
  family: string
  active_id?: string
  last_status?: string
}

const props = defineProps<{ activeId: string; readonly: boolean }>()
const emit = defineEmits<{ (e: 'navigate', id: string): void }>()

const loading = ref(false)
const runtimeLoading = ref(false)
const saving = ref(false)
const loadErr = ref('')
const cfg = ref<BaseConfig | null>(null)
const version = ref(0)

const diagSrcIP = ref('')
const diagIP = ref('8.8.8.8')
const diagLoading = ref(false)
const diagRes = ref<any>(null)

const runtimeProbe = reactive({
  omnia_installed: false,
  omnia_running: false,
  d56_fallback_direct: true,
  emergency_direct: false,
})
const ipLibraries = ref<IPLibItem[]>([])
const legacyActiveVersion = ref('')

const pathSearch = ref('')
const pathDrawerOpen = ref(false)
const pathEditIdx = ref(-1)
const pathDraft = reactive<CustomPathRule>({
  name: 'path-1',
  src_device_group: '',
  src_group: '',
  src_mac_group: '',
  dst_group: '',
  dst_ip_list: '',
  src_cidr: '',
  dst_cidr: '',
  port_group: '',
  protocol_group: '',
  time_group: '',
  action: 'direct_wan',
  enabled: true,
})

const trialDialog = ref(false)
const trialID = ref('')
const trialEntry = ref('')
const trialCandidateSHA = ref('')
const trialCountdown = ref(120)
let timer: ReturnType<typeof setInterval> | null = null

const submitLock = createSubmitLock()
const pageDirty = useFormDirty('policy-control-page', cfg)
const drawerDirty = useFormDirty('policy-control-drawer')
const objOpts = useObjectOptions(cfg)

const v4Libraries = computed(() => {
  const list = ipLibraries.value.filter((l) => l.family === 'ipv4' || l.family === 'dual' || !l.family)
  if (!list.some((l) => l.id === 'cn_ipv4')) {
    return [{ id: 'cn_ipv4', name: '中国大陆 IPv4', family: 'ipv4' }, ...list]
  }
  return list
})

const v6Libraries = computed(() => {
  const list = ipLibraries.value.filter((l) => l.family === 'ipv6' || l.family === 'dual' || !l.family)
  if (!list.some((l) => l.id === 'cn_ipv6')) {
    return [{ id: 'cn_ipv6', name: '中国大陆 IPv6', family: 'ipv6' }, ...list]
  }
  return list
})

const selectedLevel1Meta = computed(() => {
  const v4Id = cfg.value?.policy?.level1_v4_list_id || 'cn_ipv4'
  const v6Id = cfg.value?.policy?.level1_v6_list_id || 'cn_ipv6'
  const l4 = ipLibraries.value.find((l) => l.id === v4Id)
  const l6 = ipLibraries.value.find((l) => l.id === v6Id)
  const v4Ver = l4?.active_id || (v4Id === 'cn_ipv4' ? legacyActiveVersion.value : '')
  const v6Ver = l6?.active_id || (v6Id === 'cn_ipv6' ? legacyActiveVersion.value : '')
  const hasAnyActive = Boolean(v4Ver || v6Ver)
  return {
    v4Name: l4 ? l4.name : v4Id,
    v6Name: l6 ? l6.name : v6Id,
    v4Version: v4Ver,
    v6Version: v6Ver,
    hasAnyActive,
    statusLabel: hasAnyActive ? `已绑定 (${v4Id} / ${v6Id})` : `已绑定 ${v4Id}/${v6Id}（待导入）`,
  }
})

function ipListLabel(id?: string): string {
  if (!id) return ''
  const hit = ipLibraries.value.find((l) => l.id === id)
  return hit ? hit.name : id
}

const emergencyActive = computed(() => {
  if (!cfg.value?.policy?.emergency_direct) return false
  const until = cfg.value.policy.emergency_direct_until
  if (!until) return true
  const ts = Date.parse(until)
  if (Number.isNaN(ts)) return true
  return ts > Date.now()
})

const filteredCustomPaths = computed(() => {
  const list = cfg.value?.policy?.custom_paths || []
  const q = pathSearch.value.trim().toLowerCase()
  return list
    .map((rule, index) => ({ rule, index }))
    .filter(({ rule }) => {
      if (!q) return true
      return (
        rule.name.toLowerCase().includes(q) ||
        (rule.src_device_group || '').toLowerCase().includes(q) ||
        (rule.src_group || '').toLowerCase().includes(q) ||
        (rule.src_mac_group || '').toLowerCase().includes(q) ||
        (rule.dst_group || '').toLowerCase().includes(q) ||
        (rule.dst_ip_list || '').toLowerCase().includes(q) ||
        (rule.src_cidr || '').toLowerCase().includes(q) ||
        (rule.dst_cidr || '').toLowerCase().includes(q) ||
        (rule.port_group || '').toLowerCase().includes(q) ||
        (rule.protocol_group || '').toLowerCase().includes(q) ||
        (rule.time_group || '').toLowerCase().includes(q) ||
        customActionLabel(rule.action).toLowerCase().includes(q)
      )
    })
})

const outboundMatrix = computed(() => [
  {
    scope: '路由器本机默认运行出站',
    desc: 'NTP 校时、WAN 健康探测、DDNS/证书续期等系统本机发起的普通出网流量',
    policy: cfg.value?.policy?.host_outbound === 'strict_proxy' ? '严格代理（暂不可用）' : '直连 WAN',
    tone: 'ok' as const,
    target: 'DNS-03',
    targetLabel: '系统本机解析',
  },
  {
    scope: '安装与更新出站',
    desc: '系统软件包、组件仓与国内 IP 地址库在线更新拉取通道',
    policy: cfg.value?.policy?.update_outbound === 'strict_proxy' ? '严格代理（暂不可用）' : '直连 WAN',
    tone: 'ok' as const,
    target: 'OBJ-08',
    targetLabel: 'IP 地址库更新',
  },
  {
    scope: '代理服务自身外层出站',
    desc: 'Omnia/sing-box 连接上游代理节点的外层加密流量，天然绕过 TUN 防回环',
    policy: '独立直连主备 WAN',
    tone: 'neutral' as const,
    target: 'POL-02',
    targetLabel: '多 WAN 主备',
  },
])

function customActionLabel(action?: string): string {
  if (action === 'proxy_tun') return '交付代理'
  if (action === 'inherit_default') return '继承默认分流'
  return '强制直连'
}

function customActionTone(action?: string): 'ok' | 'warn' | 'info' {
  if (action === 'proxy_tun') return 'warn'
  if (action === 'inherit_default') return 'info'
  return 'ok'
}

function decisionLabel(d?: string): string {
  const s = String(d || '').toUpperCase()
  if (s === 'DIRECT_WAN_D56_FALLBACK') return '原生直连（代理未就绪/D56 回退）'
  if (s === 'EMERGENCY_DIRECT_BYPASS') return '原生直连（应急直连生效）'
  if (s === 'LOCAL_OR_LAN_EXEMPT') return '本机/内网豁免'
  if (s.includes('PROXY')) return '交付代理'
  if (s.includes('DIRECT')) return '原生直连'
  return d || '未知'
}

async function loadPolicyRuntime() {
  runtimeLoading.value = true
  try {
    const [diag, iplist, libReg] = await Promise.allSettled([
      apiFetch<any>('/api/v1/policy/diagnose', {
        method: 'POST',
        body: JSON.stringify({ dst_ip: '8.8.8.8' }),
      }),
      apiFetch<any>('/api/v1/objects/iplist'),
      apiFetch<any>('/api/v1/objects/iplist/libraries'),
    ])
    if (diag.status === 'fulfilled' && diag.value) {
      runtimeProbe.omnia_installed = Boolean(diag.value.omnia_installed)
      runtimeProbe.omnia_running = Boolean(diag.value.omnia_running)
      runtimeProbe.d56_fallback_direct = Boolean(diag.value.d56_fallback_direct)
      runtimeProbe.emergency_direct = Boolean(diag.value.emergency_direct)
    }
    if (libReg.status === 'fulfilled' && libReg.value) {
      const libs = libReg.value.libraries || []
      if (Array.isArray(libs)) {
        ipLibraries.value = libs
      }
    }
    if (iplist.status === 'fulfilled' && iplist.value) {
      legacyActiveVersion.value = iplist.value.active_id || iplist.value.catalog?.active_id || ''
    }
  } finally {
    runtimeLoading.value = false
  }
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
    if (!c.policy.level1_v4_list_id) c.policy.level1_v4_list_id = 'cn_ipv4'
    if (!c.policy.level1_v6_list_id) c.policy.level1_v6_list_id = 'cn_ipv6'
    cfg.value = c
    version.value = res.version || c.version || 0
    pageDirty.setBaseline(cfg.value)
    void loadPolicyRuntime()
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  } finally {
    loading.value = false
  }
}

function setEmergencyDurationDraft(minutes: number) {
  if (!cfg.value) return
  cfg.value.policy.emergency_direct = true
  cfg.value.policy.emergency_direct_until = new Date(Date.now() + minutes * 60_000).toISOString()
}

function clearEmergencyDraft() {
  if (!cfg.value) return
  cfg.value.policy.emergency_direct = false
  cfg.value.policy.emergency_direct_until = ''
}

function openPathDrawer(idx: number) {
  pathEditIdx.value = idx
  const list = cfg.value?.policy?.custom_paths || []
  if (idx >= 0 && list[idx]) {
    Object.assign(pathDraft, {
      name: list[idx].name || '',
      src_device_group: list[idx].src_device_group || '',
      src_group: list[idx].src_group || '',
      src_mac_group: list[idx].src_mac_group || '',
      dst_group: list[idx].dst_group || '',
      dst_ip_list: list[idx].dst_ip_list || '',
      src_cidr: list[idx].src_cidr || '',
      dst_cidr: list[idx].dst_cidr || '',
      port_group: list[idx].port_group || '',
      protocol_group: list[idx].protocol_group || '',
      time_group: list[idx].time_group || '',
      action: list[idx].action || 'direct_wan',
      enabled: list[idx].enabled !== false,
    })
  } else {
    Object.assign(pathDraft, {
      name: `path-${list.length + 1}`,
      src_device_group: '',
      src_group: '',
      src_mac_group: '',
      dst_group: '',
      dst_ip_list: '',
      src_cidr: '',
      dst_cidr: '',
      port_group: '',
      protocol_group: '',
      time_group: '',
      action: 'direct_wan',
      enabled: true,
    })
  }
  drawerDirty.startEdit()
  pathDrawerOpen.value = true
}

function copyPath(idx: number) {
  const list = cfg.value?.policy?.custom_paths
  if (!list || !list[idx]) return
  const src = list[idx]
  list.splice(idx + 1, 0, {
    ...src,
    name: `${src.name}-copy`,
    enabled: false,
  })
  notifySuccess('已复制为未启用草稿', '请按需编辑后点击「应用」生效')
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
  const name = pathDraft.name.trim()
  const copy: CustomPathRule = {
    name,
    action: pathDraft.action || 'direct_wan',
    enabled: Boolean(pathDraft.enabled),
  }
  if (pathDraft.src_device_group?.trim()) copy.src_device_group = pathDraft.src_device_group.trim()
  if (pathDraft.src_group?.trim()) copy.src_group = pathDraft.src_group.trim()
  if (pathDraft.src_mac_group?.trim()) copy.src_mac_group = pathDraft.src_mac_group.trim()
  if (pathDraft.dst_group?.trim()) copy.dst_group = pathDraft.dst_group.trim()
  if (pathDraft.dst_ip_list?.trim()) copy.dst_ip_list = pathDraft.dst_ip_list.trim()
  if (pathDraft.src_cidr?.trim()) copy.src_cidr = pathDraft.src_cidr.trim()
  if (pathDraft.dst_cidr?.trim()) copy.dst_cidr = pathDraft.dst_cidr.trim()
  if (pathDraft.port_group?.trim()) copy.port_group = pathDraft.port_group.trim()
  if (pathDraft.protocol_group?.trim()) copy.protocol_group = pathDraft.protocol_group.trim()
  if (pathDraft.time_group?.trim()) copy.time_group = pathDraft.time_group.trim()

  if (!name) {
    notifyWarning('请填写规则名称')
    return
  }
  if (
    !copy.src_device_group &&
    !copy.src_group &&
    !copy.src_mac_group &&
    !copy.dst_group &&
    !copy.dst_ip_list &&
    !copy.src_cidr &&
    !copy.dst_cidr &&
    !copy.port_group &&
    !copy.protocol_group
  ) {
    notifyWarning('请至少填写一项匹配条件（来源、目的、协议或端口）')
    return
  }
  cfg.value.policy.custom_paths = cfg.value.policy.custom_paths || []
  if (pathEditIdx.value >= 0) cfg.value.policy.custom_paths[pathEditIdx.value] = copy
  else cfg.value.policy.custom_paths.push(copy)
  drawerDirty.endEdit()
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
      pageDirty.setBaseline(cfg.value)
      notifySuccess(`策略配置已应用并生效（v${version.value}）`)
      void loadPolicyRuntime()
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

async function cancelEmergencyDirect() {
  if (!cfg.value) return
  cfg.value.policy.emergency_direct = false
  cfg.value.policy.emergency_direct_until = ''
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
    const payload: Record<string, string> = { dst_ip: diagIP.value.trim() }
    if (diagSrcIP.value.trim()) payload.src_ip = diagSrcIP.value.trim()
    diagRes.value = await apiFetch<any>('/api/v1/policy/diagnose', {
      method: 'POST',
      body: JSON.stringify(payload),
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
.pol-summary-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 12px;
  margin-bottom: 12px;
}
.pol-stat-card :deep(.el-card__body) {
  padding: 14px 16px;
}
.pol-stat-label {
  font-size: 12px;
  color: var(--nx-muted);
  margin-bottom: 6px;
}
.pol-stat-val {
  margin-bottom: 6px;
}
.pol-stat-sub {
  font-size: 12px;
  color: var(--nx-muted);
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.pol-match-cell {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.pol-muted {
  color: var(--nx-muted);
  font-size: 12px;
}
.pol-fallback-row {
  margin-top: 12px;
  padding: 10px 12px;
  border-radius: 6px;
  background: var(--nx-surface-2, #f6f8fa);
  border: 1px solid var(--nx-border, #e4e7ed);
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  font-size: 12px;
  color: var(--nx-muted);
}
.pol-drawer-hint {
  font-size: 12px;
  color: var(--nx-muted);
  line-height: 1.5;
}
.hint {
  margin-left: 10px;
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
