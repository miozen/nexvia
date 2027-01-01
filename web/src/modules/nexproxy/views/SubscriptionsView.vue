<template>
  <div class="np-subs" v-loading="loading">
    <!-- 1. 顶部全局操作栏 -->
    <div class="np-top-bar">
      <div class="muted">管理远程订阅、本地节点、区域分组、源级 DNS 与过滤策略。</div>
      <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
        <el-select v-model="globalRefreshMode" size="small" style="width: 112px" :disabled="readonly">
          <el-option label="直连刷新" value="direct_wan" />
          <el-option label="代理刷新" value="strict_proxy" />
        </el-select>
        <el-button size="small" type="success" plain :disabled="readonly || busy" :loading="savingAll" @click="saveAllSettings">
          保存订阅设置
        </el-button>
        <el-button size="small" :disabled="busy" @click="openSnapshotPreview('__all__')">
          预览快照节点 ({{ totalNodes }})
        </el-button>
        <el-button size="small" type="primary" :disabled="readonly || busy" :loading="refreshingAll" @click="refreshAllSources">
          刷新节点快照
        </el-button>
      </div>
    </div>

    <!-- 2. 核心主表：订阅源列表 -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <strong>订阅源列表</strong>
            <span class="muted">共 {{ subscriptions.length }} 个 · {{ totalNodes }} 个节点</span>
          </div>
          <el-button size="small" type="primary" plain :disabled="!canEditCredentials" @click="openDrawer()">
            添加订阅源
          </el-button>
        </div>
      </template>

      <el-table :data="subscriptions" size="small" border empty-text="暂无订阅源，点击右上角「添加订阅源」添加远程订阅或本地节点">
        <el-table-column label="名称" min-width="170">
          <template #default="{ row }">
            <div style="display: flex; align-items: center; gap: 6px; flex-wrap: wrap">
              <span class="np-src-name">{{ row.name }}</span>
              <el-tag v-if="row.type === 'local'" size="small" type="primary" effect="plain">本地</el-tag>
            </div>
            <div v-if="(row.dns && row.dns.mode && row.dns.mode !== 'none') || (row.operators || []).length > 0" class="np-src-badges">
              <el-tag v-if="row.dns && row.dns.mode && row.dns.mode !== 'none'" size="small" type="success" effect="plain">
                {{ row.dns.mode === 'profile' ? `模板 DNS: ${row.dns.tag || '-'}` : `自建 DNS: ${row.dns.server || row.dns.tag || '-'}` }}
              </el-tag>
              <el-tag v-if="(row.operators || []).length > 0" size="small" type="warning" effect="plain">
                {{ row.operators.length }} 条规则
              </el-tag>
            </div>
            <div v-if="row.traffic && row.traffic.total_bytes > 0" class="muted nx-mono" style="margin-top: 2px">
              已用 {{ formatBytes(row.traffic.used_bytes) }} / {{ formatBytes(row.traffic.total_bytes) }}
            </div>
            <div v-if="row.last_status === 'error' && row.last_error" class="np-err-text">{{ row.last_error }}</div>
          </template>
        </el-table-column>

        <el-table-column label="启用" width="50" align="center">
          <template #default="{ row }">
            <el-checkbox v-model="row.enabled" :disabled="readonly" />
          </template>
        </el-table-column>

        <el-table-column
          v-for="reg in regionColumns"
          :key="reg"
          :label="regionLabel(reg)"
          width="62"
          align="center"
        >
          <template #default="{ row }">
            <el-checkbox
              :model-value="hasRegion(row, reg)"
              :disabled="readonly"
              @change="(val: any) => toggleRegion(row, reg, !!val)"
            />
          </template>
        </el-table-column>

        <el-table-column label="节点" width="56" align="right">
          <template #default="{ row }">
            <span class="nx-mono">{{ row.node_count || 0 }}</span>
          </template>
        </el-table-column>

        <el-table-column label="操作" width="210" align="right" fixed="right">
          <template #default="{ row }">
            <div class="np-row-ops">
              <el-button size="small" link :disabled="!canEditCredentials" @click="openDrawer(row)">编辑</el-button>
              <el-button size="small" link @click="testRow(row)">测试</el-button>
              <el-button size="small" link @click="openSnapshotPreview(row.id)">预览</el-button>
              <el-button size="small" link type="primary" :disabled="readonly || busy" @click="refreshOne(row)">刷新</el-button>
              <el-button size="small" link type="danger" :disabled="readonly || busy" @click="deleteRow(row)">删除</el-button>
            </div>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 3. 下方 3 个折叠业务区：全局策略 / 自动刷新 / 节点快照与摘要 -->
    <el-collapse v-model="openPanels">
      <!-- 折叠区 1: 全局策略（双列：左=区域关键字+DNS出站组+手动组；右=清洗+URLTest+完整8项倍率过滤） -->
      <el-collapse-item name="policy">
        <template #title>
          <div class="np-collapse-title">
            <strong>全局策略</strong>
            <span class="muted">区域关键字、DNS 专用节点组、手动选择组、节点清洗与倍率过滤</span>
          </div>
        </template>

        <div class="np-policy-grid">
          <!-- 左列 -->
          <el-card shadow="never">
            <div class="np-sub-title">区域关键字</div>
            <div v-for="reg in regionColumns" :key="reg" class="np-reg-row">
              <span class="np-reg-code">{{ regionLabel(reg) }}</span>
              <el-input
                :model-value="(matrix.region_keywords[reg] || []).join(', ')"
                size="small"
                :disabled="readonly"
                placeholder="逗号分隔匹配关键词"
                @update:model-value="(v: string) => updateRegionKeywords(reg, v)"
              />
              <el-button size="small" link type="danger" :disabled="readonly" @click="removeRegionColumn(reg)">删除</el-button>
            </div>

            <div class="np-reg-add">
              <el-input v-model="newRegionCode" size="small" placeholder="代码 如 KR" style="width: 96px" :disabled="readonly" />
              <el-input v-model="newRegionKws" size="small" placeholder="关键词（逗号分隔，可留空自动预填）" style="flex: 1" :disabled="readonly" />
              <el-button size="small" :disabled="readonly" @click="addRegionColumn">添加区域</el-button>
              <el-button size="small" link :disabled="readonly" @click="restoreDefaultRegions">恢复出厂五区</el-button>
            </div>

            <el-divider content-position="left">DNS 专用节点组（dns-out）</el-divider>
            <el-form :model="matrix.dns_urltest" label-width="110px" size="small" :disabled="readonly">
              <el-form-item label="启用">
                <el-switch v-model="matrix.dns_urltest.enabled" />
                <span class="muted" style="margin-left: 8px">接管模板中指定出站策略（detour）的 DNS，关闭或无匹配时回退主选择器</span>
              </el-form-item>
              <el-form-item label="筛选关键词">
                <el-input
                  :model-value="(matrix.dns_urltest.keywords || []).join(', ')"
                  placeholder="例如：HK, Hong Kong, 香港"
                  @update:model-value="(v: string) => (matrix.dns_urltest.keywords = splitList(v))"
                />
              </el-form-item>
              <el-form-item label="测速参数">
                <div style="display: flex; gap: 6px; width: 100%; flex-wrap: wrap">
                  <el-input v-model="matrix.dns_urltest.url" placeholder="测速地址" style="flex: 2; min-width: 180px" />
                  <el-input v-model="matrix.dns_urltest.interval" placeholder="3m" style="width: 72px" />
                  <el-input-number v-model="matrix.dns_urltest.tolerance" :min="0" :max="1000" style="width: 100px" />
                </div>
              </el-form-item>
            </el-form>

            <el-divider content-position="left">手动选择组（🍭 手动选择）</el-divider>
            <el-form label-width="110px" size="small" :disabled="readonly">
              <el-form-item label="筛选关键词">
                <el-input
                  :model-value="(matrix.manual_selector.keywords || []).join(', ')"
                  type="textarea"
                  :rows="2"
                  placeholder="逗号或换行分隔，例如：Brazil, 巴西, Turkey, 土耳其"
                  @update:model-value="(v: string) => (matrix.manual_selector.keywords = splitList(v))"
                />
              </el-form-item>
            </el-form>
          </el-card>

          <!-- 右列 -->
          <el-card shadow="never">
            <div class="np-sub-title">清洗与自动测速参数</div>
            <el-form :model="matrix" label-width="115px" size="small" :disabled="readonly">
              <el-form-item label="过滤关键字">
                <el-input v-model="matrix.banned_keywords" type="textarea" :rows="2" placeholder="使用 | 分隔" />
              </el-form-item>
              <el-form-item label="测速地址">
                <el-input v-model="matrix.urltest_url" />
              </el-form-item>
              <el-form-item label="间隔与容差">
                <div style="display: flex; gap: 8px; width: 100%">
                  <el-input v-model="matrix.urltest_interval" placeholder="3m" style="width: 100px" />
                  <el-input-number v-model="matrix.urltest_tolerance" :min="0" :max="1000" style="width: 120px" />
                </div>
              </el-form-item>

              <el-divider content-position="left">倍率过滤</el-divider>

              <el-form-item label="启用倍率过滤">
                <el-switch v-model="matrix.rate_filter.enabled" />
              </el-form-item>
              <el-form-item label="阈值与比较">
                <div style="display: flex; gap: 8px; align-items: center">
                  <el-select v-model="matrix.rate_filter.operator" style="width: 80px">
                    <el-option label=">=" value=">=" />
                    <el-option label=">" value=">" />
                  </el-select>
                  <el-input-number v-model="matrix.rate_filter.threshold" :min="0" :max="50" :step="0.1" style="width: 110px" />
                </div>
              </el-form-item>
              <el-form-item label="作用范围">
                <el-select v-model="matrix.rate_filter.scope" style="width: 180px">
                  <el-option label="匹配区域" value="matched_regions" />
                  <el-option label="全部节点" value="all" />
                  <el-option label="停用" value="none" />
                </el-select>
              </el-form-item>
              <el-form-item v-if="matrix.rate_filter.scope === 'matched_regions'" label="匹配区域">
                <el-checkbox-group v-model="matrix.rate_filter.matched_regions">
                  <el-checkbox v-for="reg in regionColumns" :key="reg" :value="reg">{{ regionLabel(reg) }}</el-checkbox>
                </el-checkbox-group>
              </el-form-item>
              <el-form-item label="高倍率动作">
                <el-radio-group v-model="matrix.rate_filter.matched_high_rate_action">
                  <el-radio-button value="drop">完全丢弃</el-radio-button>
                  <el-radio-button value="raw">仅排除自动测速组</el-radio-button>
                </el-radio-group>
              </el-form-item>
              <el-form-item label="未匹配区域动作">
                <el-radio-group v-model="matrix.rate_filter.unmatched_action">
                  <el-radio-button value="keep">保留</el-radio-button>
                  <el-radio-button value="drop">丢弃</el-radio-button>
                </el-radio-group>
              </el-form-item>
              <el-form-item label="识别格式">
                <el-checkbox-group v-model="matrix.rate_filter.patterns">
                  <el-checkbox value="number_x">1.5x / 2x</el-checkbox>
                  <el-checkbox value="number_times_cn">1.5倍 / 2倍</el-checkbox>
                </el-checkbox-group>
              </el-form-item>
              <el-form-item label="识别 1x">
                <el-switch v-model="matrix.rate_filter.include_integer_one" />
              </el-form-item>
            </el-form>
          </el-card>
        </div>
      </el-collapse-item>

      <!-- 折叠区 2: 自动刷新 -->
      <el-collapse-item name="auto">
        <template #title>
          <div class="np-collapse-title">
            <strong>自动刷新</strong>
            <span class="muted">
              {{ autoSched.sub_enabled ? `已启用：每日 ${autoSched.sub_hour}:00 自动刷新` : '已停用' }}
            </span>
          </div>
        </template>

        <el-form :model="autoSched" label-width="130px" size="small" style="max-width: 600px" :disabled="readonly">
          <el-form-item label="启用定时刷新">
            <el-switch v-model="autoSched.sub_enabled" />
          </el-form-item>
          <el-form-item label="每日执行小时">
            <el-input-number v-model="autoSched.sub_hour" :min="0" :max="23" style="width: 110px" />
            <span class="muted" style="margin-left: 8px">点检查执行</span>
          </el-form-item>
          <el-form-item label="开机补执行">
            <el-switch v-model="autoSched.sub_run_on_boot" />
          </el-form-item>
          <el-form-item label="变更后自动应用">
            <el-switch v-model="autoSched.auto_apply_on_change" />
          </el-form-item>
        </el-form>
      </el-collapse-item>

      <!-- 折叠区 3: 节点快照与摘要 -->
      <el-collapse-item name="snapshot" @click="ensureSnapshotLoaded">
        <template #title>
          <div class="np-collapse-title">
            <strong>节点快照与摘要</strong>
            <span class="muted">{{ totalNodes }} 个节点 · {{ subscriptions.length }} 个订阅源</span>
          </div>
        </template>

        <div class="np-stat-grid">
          <div class="np-stat-box"><div class="muted">有效节点</div><div class="np-stat-val">{{ totalNodes }}</div></div>
          <div class="np-stat-box"><div class="muted">订阅源数</div><div class="np-stat-val">{{ subscriptions.length }}</div></div>
          <div class="np-stat-box"><div class="muted">刷新策略</div><div class="np-stat-val">{{ globalRefreshMode === 'strict_proxy' ? '代理刷新' : '直连刷新' }}</div></div>
          <div class="np-stat-box"><div class="muted">最近更新</div><div class="np-stat-val" style="font-size: 13px">{{ latestUpdatedAt || '—' }}</div></div>
        </div>

        <div class="np-sub-title" style="margin: 12px 0 6px">订阅源摘要</div>
        <el-table :data="subscriptions" size="small" border style="margin-bottom: 12px" empty-text="暂无订阅源">
          <el-table-column prop="name" label="名称" min-width="160" />
          <el-table-column label="状态" width="90">
            <template #default="{ row }">
              <el-tag size="small" :type="row.last_status === 'ok' ? 'success' : (row.last_status === 'error' ? 'danger' : 'info')">
                {{ row.last_status === 'ok' ? '成功' : (row.last_status === 'error' ? '失败' : '待刷新') }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="node_count" label="节点" width="80" align="right" />
          <el-table-column prop="last_error" label="错误信息" min-width="200" show-overflow-tooltip />
        </el-table>

        <div class="np-sub-title" style="margin: 12px 0 6px">节点摘要</div>
        <div style="display: flex; gap: 6px; flex-wrap: wrap; margin-bottom: 8px">
          <el-radio-group v-model="inlineSnapFilter" size="small">
            <el-radio-button value="__all__">全部 ({{ allSnapshotNodes.length }})</el-radio-button>
            <el-radio-button v-for="s in subscriptions" :key="s.id" :value="s.id">
              {{ s.name }} ({{ countBySource(s.id) }})
            </el-radio-button>
          </el-radio-group>
        </div>
        <el-table :data="inlineSnapshotNodes" size="small" border max-height="280" empty-text="暂无节点快照">
          <el-table-column prop="name" label="标签" min-width="220" show-overflow-tooltip />
          <el-table-column prop="type" label="类型" width="100" />
          <el-table-column label="来源" width="140">
            <template #default="{ row }">{{ sourceNameById(row.source) }}</template>
          </el-table-column>
        </el-table>
      </el-collapse-item>
    </el-collapse>

    <!-- NexVia 统一右侧抽屉：添加 / 编辑订阅源（完整参数 + DNS/算子表单与 JSON 双模式） -->
    <el-drawer v-model="drawerOpen" :title="editForm.id ? '编辑订阅源' : '添加订阅源'" size="600px" destroy-on-close>
      <el-form :model="editForm" label-position="top" :disabled="!canEditCredentials">
        <el-form-item label="订阅源名称" required>
          <el-input v-model="editForm.name" placeholder="例如：主力机场 / 自建节点" />
        </el-form-item>

        <el-form-item label="订阅类型">
          <el-radio-group v-model="editForm.type" size="small">
            <el-radio-button value="remote">远程订阅 (URL)</el-radio-button>
            <el-radio-button value="local">本地节点 (文本导入)</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <template v-if="editForm.type === 'remote'">
          <el-form-item label="订阅地址 (URL)" required>
            <el-input v-model="editForm.url" placeholder="https://..." />
          </el-form-item>
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 10px">
            <el-form-item label="拉取出站">
              <el-radio-group v-model="editForm.outbound_mode" size="small">
                <el-radio-button value="direct_wan">直连</el-radio-button>
                <el-radio-button value="strict_proxy">代理</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <el-form-item label="User-Agent（可选）">
              <el-input v-model="editForm.user_agent" placeholder="sing-box / clash.meta" />
            </el-form-item>
          </div>
        </template>

        <template v-else>
          <el-form-item label="节点内容（支持多行 URI / Clash YAML / sing-box JSON / Base64）" required>
            <el-input v-model="editForm.payload" type="textarea" :rows="7" class="nx-mono" placeholder="粘贴节点链接或 JSON..." />
          </el-form-item>
        </template>

        <el-form-item label="启用并参与区域分组">
          <div style="display: flex; flex-direction: column; gap: 6px; width: 100%">
            <el-switch v-model="editForm.enabled" active-text="启用此订阅源" />
            <el-checkbox-group v-model="editForm.allowed_regions">
              <el-checkbox v-for="reg in regionColumns" :key="reg" :value="reg">{{ regionLabel(reg) }}</el-checkbox>
            </el-checkbox-group>
          </div>
        </el-form-item>

        <!-- 节点域名解析 DNS（表单 <-> 高级 JSON 切换 + 常用预设） -->
        <el-divider content-position="left">节点域名解析 DNS（绑定到该源实际节点）</el-divider>
        <div style="display: flex; justify-content: space-between; align-items: center; gap: 8px; margin-bottom: 10px; flex-wrap: wrap">
          <el-radio-group v-model="editForm.dns.mode" size="small">
            <el-radio-button value="none">跟随默认</el-radio-button>
            <el-radio-button value="profile">模板已有 DNS</el-radio-button>
            <el-radio-button value="dedicated">专用自建 DNS</el-radio-button>
          </el-radio-group>
          <el-button
            v-if="editForm.dns.mode === 'dedicated'"
            size="small"
            link
            type="primary"
            @click="toggleDnsJsonMode"
          >
            {{ dnsJsonMode ? '切换表单模式' : '切换高级 JSON' }}
          </el-button>
        </div>

        <el-form-item v-if="editForm.dns.mode === 'profile'" label="选择模板已有 DNS 标签">
          <el-select v-model="editForm.dns.tag" placeholder="选择 main-profile.json 中的 DNS 标签" style="width: 100%">
            <el-option v-for="t in profileDnsTags" :key="t" :label="t" :value="t" />
          </el-select>
        </el-form-item>

        <template v-if="editForm.dns.mode === 'dedicated'">
          <template v-if="!dnsJsonMode">
            <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 10px">
              <el-form-item label="DNS 标签（tag）">
                <el-input v-model="editForm.dns.tag" placeholder="留空自动生成" />
              </el-form-item>
              <el-form-item label="协议类型（type）">
                <el-select v-model="editForm.dns.type" style="width: 100%">
                  <el-option label="DoH（https）" value="https" />
                  <el-option label="DoT（tls）" value="tls" />
                  <el-option label="UDP（udp）" value="udp" />
                  <el-option label="TCP（tcp）" value="tcp" />
                  <el-option label="DoQ（quic）" value="quic" />
                  <el-option label="HTTP/3（h3）" value="h3" />
                </el-select>
              </el-form-item>
              <el-form-item label="服务器地址（server）">
                <el-input v-model="editForm.dns.server" placeholder="doh.example.com 或 223.5.5.5" />
              </el-form-item>
              <el-form-item label="服务端口（server_port）">
                <el-input-number v-model="editForm.dns.server_port" :min="0" :max="65535" placeholder="默认" style="width: 100%" />
              </el-form-item>
              <el-form-item label="请求路径（path）">
                <el-input v-model="editForm.dns.path" placeholder="/dns-query" />
              </el-form-item>
              <el-form-item label="出站策略（detour）">
                <el-input v-model="editForm.dns.detour" placeholder="留空直连" />
              </el-form-item>
              <el-form-item label="解析器（domain_resolver）">
                <el-select v-model="editForm.dns.domain_resolver" clearable allow-create filterable placeholder="如 Ali-DNS" style="width: 100%">
                  <el-option v-for="t in profileDnsTags" :key="t" :label="t" :value="t" />
                </el-select>
              </el-form-item>
              <el-form-item label="解析策略（strategy）">
                <el-select v-model="editForm.dns.strategy" clearable placeholder="跟随全局" style="width: 100%">
                  <el-option label="优先 IPv4（prefer_ipv4）" value="prefer_ipv4" />
                  <el-option label="优先 IPv6（prefer_ipv6）" value="prefer_ipv6" />
                  <el-option label="仅 IPv4（ipv4_only）" value="ipv4_only" />
                  <el-option label="仅 IPv6（ipv6_only）" value="ipv6_only" />
                </el-select>
              </el-form-item>
            </div>
          </template>
          <template v-else>
            <div style="display: flex; gap: 6px; margin-bottom: 8px">
              <el-select v-model="selectedDnsPreset" size="small" placeholder="载入常用自建 DNS 预设..." style="flex: 1">
                <el-option v-for="(p, i) in dnsPresets" :key="i" :label="p.title" :value="i" />
              </el-select>
              <el-button size="small" @click="applyDnsPreset">载入预设</el-button>
            </div>
            <el-input v-model="dnsJsonText" type="textarea" :rows="6" class="nx-mono" />
          </template>
        </template>

        <!-- 节点处理规则（卡片 <-> 高级 JSON 切换） -->
        <el-divider content-position="left">节点处理规则（有序执行）</el-divider>
        <div style="display: flex; justify-content: space-between; align-items: center; gap: 8px; margin-bottom: 8px; flex-wrap: wrap">
          <div style="display: flex; gap: 6px; flex-wrap: wrap">
            <el-button size="small" @click="addOperator('regex_filter')">+ 正则过滤</el-button>
            <el-button size="small" @click="addOperator('regex_rename')">+ 重命名</el-button>
            <el-button size="small" @click="addOperator('flag')">+ 自动国旗</el-button>
            <el-button size="small" @click="addOperator('sort')">+ 节点排序</el-button>
          </div>
          <el-button size="small" link type="primary" @click="toggleOpsJsonMode">
            {{ opsJsonMode ? '切换卡片模式' : '切换高级 JSON' }}
          </el-button>
        </div>

        <template v-if="!opsJsonMode">
          <div v-if="editForm.operators.length === 0" class="muted" style="margin-bottom: 8px">暂无处理规则，节点按原样保留。</div>
          <div v-for="(op, idx) in editForm.operators" :key="idx" class="np-op-item">
            <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 4px">
              <strong style="font-size: 12px">{{ idx + 1 }}. {{ operatorLabel(op.type) }}</strong>
              <el-button size="small" link type="danger" @click="editForm.operators.splice(idx, 1)">移除</el-button>
            </div>
            <div v-if="op.type === 'regex_filter'" style="display: flex; gap: 6px">
              <el-input v-model="op.pattern" size="small" placeholder="正则表达式" style="flex: 1" />
              <el-checkbox v-model="op.invert">排除匹配</el-checkbox>
            </div>
            <div v-else-if="op.type === 'regex_rename'" style="display: flex; gap: 6px">
              <el-input v-model="op.pattern" size="small" placeholder="匹配正则" style="flex: 1" />
              <el-input v-model="op.replacement" size="small" placeholder="替换为" style="flex: 1" />
            </div>
            <div v-else class="muted">自动应用「{{ operatorLabel(op.type) }}」</div>
          </div>
        </template>
        <template v-else>
          <el-input v-model="opsJsonText" type="textarea" :rows="6" class="nx-mono" placeholder='[{"type":"flag"}]' />
        </template>

        <div v-if="drawerTestMsg" class="nx-notice-bar" :class="{ warn: !drawerTestOk }" style="margin-top: 10px">
          <span>ⓘ</span>
          <div>{{ drawerTestMsg }}</div>
        </div>
      </el-form>

      <template #footer>
        <div style="display: flex; justify-content: space-between; width: 100%; gap: 8px; flex-wrap: wrap">
          <el-button size="small" :loading="testingDrawer" @click="testDrawerSource">测试连通性</el-button>
          <div style="display: flex; gap: 8px">
            <el-button size="small" @click="drawerOpen = false">取消</el-button>
            <el-button size="small" type="primary" :disabled="!canEditCredentials" :loading="savingDrawer" @click="saveDrawer">保存订阅源</el-button>
          </div>
        </div>
      </template>
    </el-drawer>

    <!-- 快照节点预览弹窗（节点卡片 / sing-box JSON 双视图 + 协议筛选 + 复制 JSON） -->
    <el-dialog v-model="snapshotOpen" title="快照节点预览" width="78%" top="5vh">
      <div style="display: flex; align-items: center; justify-content: space-between; gap: 8px; margin-bottom: 10px; flex-wrap: wrap">
        <el-radio-group v-model="snapshotSourceFilter" size="small">
          <el-radio-button value="__all__">全部 ({{ allSnapshotNodes.length }})</el-radio-button>
          <el-radio-button v-for="s in subscriptions" :key="s.id" :value="s.id">
            {{ s.name }} ({{ countBySource(s.id) }})
          </el-radio-button>
        </el-radio-group>
        <div style="display: flex; gap: 8px; align-items: center">
          <el-input v-model="snapshotKeyword" size="small" clearable placeholder="过滤名称 / 地址 / 协议..." style="width: 190px" />
          <el-radio-group v-model="snapshotViewMode" size="small">
            <el-radio-button value="table">节点列表</el-radio-button>
            <el-radio-button value="json">JSON</el-radio-button>
          </el-radio-group>
          <el-button v-if="snapshotViewMode === 'json'" size="small" link @click="copyText(JSON.stringify(filteredSnapshotNodes, null, 2), '节点 JSON')">复制 JSON</el-button>
        </div>
      </div>

      <el-table v-if="snapshotViewMode === 'table'" :data="filteredSnapshotNodes" size="small" border max-height="56vh" empty-text="暂无节点快照">
        <el-table-column prop="name" label="节点名称" min-width="220" show-overflow-tooltip />
        <el-table-column prop="type" label="协议" width="100" />
        <el-table-column label="服务器" min-width="180" show-overflow-tooltip>
          <template #default="{ row }"><span class="nx-mono">{{ row.server }}:{{ row.port }}</span></template>
        </el-table-column>
      </el-table>
      <pre v-else class="nx-terminal-box" style="max-height: 56vh; overflow: auto">{{ JSON.stringify(filteredSnapshotNodes, null, 2) }}</pre>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { copyText } from '../../../core/composables'
import { confirmDanger } from '../../../core/confirm'
import { notifyError, notifySuccess } from '../../../core/notify'

const props = defineProps<{ role?: string }>()
const readonly = computed(() => props.role === 'readonly')
const canEditCredentials = computed(() => props.role === 'superadmin')

const loading = ref(false)
const savingAll = ref(false)
const refreshingAll = ref(false)
const savingDrawer = ref(false)
const testingDrawer = ref(false)
const busy = computed(() => savingAll.value || refreshingAll.value || savingDrawer.value)

const globalRefreshMode = ref<'direct_wan' | 'strict_proxy'>('direct_wan')
const subscriptions = ref<any[]>([])
const totalNodes = ref(0)
const profileDnsTags = ref<string[]>([])
const openPanels = ref<string[]>([])

const defaultRegionKws: Record<string, string[]> = {
  HK: ['HK', 'Hong Kong', 'HongKong', '香港'],
  TW: ['TW', 'Taiwan', '台湾', '台灣'],
  SG: ['SG', 'Singapore', '新加坡', '狮城', '獅城'],
  JP: ['JP', 'Japan', '日本'],
  US: ['US', 'USA', 'United States', '美国', '美國'],
}

const matrix = reactive({
  region_order: ['HK', 'TW', 'SG', 'JP', 'US'] as string[],
  region_keywords: JSON.parse(JSON.stringify(defaultRegionKws)) as Record<string, string[]>,
  banned_keywords: '',
  urltest_url: 'https://www.gstatic.com/generate_204',
  urltest_interval: '3m',
  urltest_tolerance: 150,
  rate_filter: {
    enabled: true,
    threshold: 1.5,
    operator: '>=',
    scope: 'matched_regions',
    matched_regions: ['HK', 'TW', 'SG', 'JP', 'US'] as string[],
    matched_high_rate_action: 'drop',
    unmatched_action: 'keep',
    patterns: ['number_x'] as string[],
    include_integer_one: false,
  },
  dns_urltest: {
    enabled: false,
    keywords: ['HK', 'Hong Kong', 'HongKong', '香港'] as string[],
    url: 'https://www.gstatic.com/generate_204',
    interval: '3m',
    tolerance: 150,
  },
  manual_selector: {
    keywords: [] as string[],
  },
})

const autoSched = reactive({
  sub_enabled: false,
  sub_hour: 3,
  sub_run_on_boot: false,
  ruleset_enabled: false,
  ruleset_hour: 5,
  auto_apply_on_change: false,
})

const newRegionCode = ref('')
const newRegionKws = ref('')

// Drawer state
const drawerOpen = ref(false)
const drawerTestMsg = ref('')
const drawerTestOk = ref(true)
const dnsJsonMode = ref(false)
const dnsJsonText = ref('')
const selectedDnsPreset = ref<number | ''>('')
const opsJsonMode = ref(false)
const opsJsonText = ref('')

const dnsPresets = [
  { title: '机场自建 DoH（带 Path 与前置解析）', data: { tag: 'airport-doh', type: 'https', server: 'doh.airport.com', server_port: 443, path: '/dns-query', domain_resolver: 'Ali-DNS', strategy: 'prefer_ipv4' } },
  { title: '自建传统 UDP DNS', data: { tag: 'airport-udp', type: 'udp', server: '198.51.100.1', server_port: 5353 } },
  { title: '经代理出站 DoT DNS', data: { tag: 'airport-dot', type: 'tls', server: 'dot.airport.com', server_port: 853, detour: '🗽 节点选择' } },
  { title: '自建 HTTP/3 (h3) DNS', data: { tag: 'airport-h3', type: 'h3', server: 'doh.airport.com', server_port: 443, path: '/dns-query' } },
]

const editForm = reactive({
  id: '',
  name: '',
  type: 'remote' as 'remote' | 'local',
  url: '',
  payload: '',
  outbound_mode: 'direct_wan' as 'direct_wan' | 'strict_proxy',
  user_agent: '',
  enabled: true,
  allowed_regions: ['HK', 'TW', 'SG', 'JP', 'US'] as string[],
  dns: {
    mode: 'none' as 'none' | 'profile' | 'dedicated',
    tag: '',
    type: 'https',
    server: '',
    server_port: 0,
    path: '',
    detour: '',
    domain_resolver: '',
    strategy: '',
  },
  operators: [] as any[],
})

// Snapshot preview state
const snapshotOpen = ref(false)
const snapshotSourceFilter = ref('__all__')
const snapshotKeyword = ref('')
const snapshotViewMode = ref<'table' | 'json'>('table')
const inlineSnapFilter = ref('__all__')
const allSnapshotNodes = ref<any[]>([])

const flagMap: Record<string, string> = {
  HK: '🇭🇰', TW: '🇹🇼', SG: '🇸🇬', JP: '🇯🇵', US: '🇺🇸',
  KR: '🇰🇷', UK: '🇬🇧', GB: '🇬🇧', DE: '🇩🇪', FR: '🇫🇷',
  CA: '🇨🇦', AU: '🇦🇺', NL: '🇳🇱', TR: '🇹🇷', AR: '🇦🇷',
  BR: '🇧🇷', IN: '🇮🇳', RU: '🇷🇺', UA: '🇺🇦', NG: '🇳🇬',
}

const regionColumns = computed(() => {
  const ordered = (matrix.region_order || []).filter((r) => matrix.region_keywords[r])
  const extra = Object.keys(matrix.region_keywords || {}).filter((r) => !ordered.includes(r))
  return [...ordered, ...extra]
})

const latestUpdatedAt = computed(() => {
  let latest = ''
  for (const s of subscriptions.value) {
    if (s.last_updated_at && s.last_updated_at > latest) latest = s.last_updated_at
  }
  return latest
})

function regionLabel(code: string): string {
  return flagMap[code] ? `${flagMap[code]} ${code}` : code
}

function splitList(text: string): string[] {
  return String(text || '')
    .split(/[\n,，]+/)
    .map((s) => s.trim())
    .filter(Boolean)
}

function updateRegionKeywords(reg: string, val: string) {
  matrix.region_keywords[reg] = splitList(val)
}

function shortUrl(u?: string): string {
  if (!u) return '-'
  const clean = u.replace(/^https?:\/\//i, '')
  return clean.length > 60 ? `${clean.slice(0, 57)}...` : clean
}

function formatBytes(n?: number): string {
  const b = Number(n || 0)
  if (b >= 1024 * 1024 * 1024) return `${(b / (1024 * 1024 * 1024)).toFixed(1)} GB`
  if (b >= 1024 * 1024) return `${(b / (1024 * 1024)).toFixed(1)} MB`
  return `${Math.round(b / 1024)} KB`
}

function hasRegion(row: any, reg: string): boolean {
  return Array.isArray(row.allowed_regions) && row.allowed_regions.includes(reg)
}

function toggleRegion(row: any, reg: string, checked: boolean) {
  const cur = new Set<string>(Array.isArray(row.allowed_regions) ? row.allowed_regions : [])
  if (checked) cur.add(reg)
  else cur.delete(reg)
  row.allowed_regions = Array.from(cur)
}

function addRegionColumn() {
  const code = newRegionCode.value.trim().toUpperCase()
  if (!/^[A-Z0-9_-]{2,8}$/.test(code)) {
    notifyError('区域代码格式无效', '仅支持 2-8 位字母或数字，如 KR、DE')
    return
  }
  if (matrix.region_keywords[code]) {
    notifyError('区域代码已存在', code)
    return
  }
  const kws = splitList(newRegionKws.value)
  matrix.region_keywords[code] = kws.length > 0 ? kws : [code]
  if (!matrix.region_order.includes(code)) matrix.region_order.push(code)
  if (!matrix.rate_filter.matched_regions.includes(code)) matrix.rate_filter.matched_regions.push(code)
  newRegionCode.value = ''
  newRegionKws.value = ''
}

function removeRegionColumn(code: string) {
  delete matrix.region_keywords[code]
  matrix.region_order = matrix.region_order.filter((r) => r !== code)
  matrix.rate_filter.matched_regions = matrix.rate_filter.matched_regions.filter((r) => r !== code)
  for (const s of subscriptions.value) {
    if (Array.isArray(s.allowed_regions)) s.allowed_regions = s.allowed_regions.filter((r: string) => r !== code)
  }
}

function restoreDefaultRegions() {
  matrix.region_order = ['HK', 'TW', 'SG', 'JP', 'US']
  matrix.region_keywords = JSON.parse(JSON.stringify(defaultRegionKws))
  matrix.rate_filter.matched_regions = ['HK', 'TW', 'SG', 'JP', 'US']
}

async function loadAll() {
  loading.value = true
  try {
    const [res, schedRes, nodesRes] = await Promise.all([
      apiRequest<any>('/api/v1/nexproxy/subscriptions'),
      apiRequest<any>('/api/v1/nexproxy/schedule').catch(() => null),
      apiRequest<any>('/api/v1/nexproxy/nodes').catch(() => null),
    ])
    if (res?.matrix) {
      if (res.matrix.region_keywords && Object.keys(res.matrix.region_keywords).length > 0) {
        matrix.region_keywords = res.matrix.region_keywords
      }
      if (Array.isArray(res.matrix.region_order) && res.matrix.region_order.length > 0) {
        matrix.region_order = res.matrix.region_order
      }
      matrix.banned_keywords = res.matrix.banned_keywords || ''
      matrix.urltest_url = res.matrix.urltest_url || 'https://www.gstatic.com/generate_204'
      matrix.urltest_interval = res.matrix.urltest_interval || '3m'
      matrix.urltest_tolerance = res.matrix.urltest_tolerance || 150
      if (res.matrix.rate_filter) Object.assign(matrix.rate_filter, res.matrix.rate_filter)
      if (res.matrix.dns_urltest) Object.assign(matrix.dns_urltest, res.matrix.dns_urltest)
      if (res.matrix.manual_selector) Object.assign(matrix.manual_selector, res.matrix.manual_selector)
    }
    subscriptions.value = (res?.subscriptions || []).map((s: any) => ({
      ...s,
      type: s.type || 'remote',
      allowed_regions: Array.isArray(s.allowed_regions) ? s.allowed_regions : [...regionColumns.value],
    }))
    totalNodes.value = res?.total_nodes || 0
    profileDnsTags.value = res?.profile_dns_tags || []
    if (schedRes?.config) Object.assign(autoSched, schedRes.config)
    allSnapshotNodes.value = nodesRes?.nodes || []
  } catch (e: any) {
    notifyError('加载订阅管理失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function ensureSnapshotLoaded() {
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/nodes')
    allSnapshotNodes.value = res?.nodes || []
  } catch {
    // ignore
  }
}

async function saveAllSettings() {
  savingAll.value = true
  try {
    const rows = subscriptions.value.map((s) => ({
      id: s.id,
      enabled: !!s.enabled,
      allowed_regions: Array.isArray(s.allowed_regions) ? s.allowed_regions : [],
    }))
    await Promise.all([
      apiRequest('/api/v1/nexproxy/subscriptions/matrix', { method: 'POST', body: JSON.stringify({ rows }) }),
      apiRequest('/api/v1/nexproxy/matrix', { method: 'POST', body: JSON.stringify({ ...matrix }) }),
      apiRequest('/api/v1/nexproxy/schedule', { method: 'POST', body: JSON.stringify({ ...autoSched }) }),
    ])
    notifySuccess('已保存订阅矩阵、全局策略与自动刷新设置')
    await loadAll()
  } catch (e: any) {
    notifyError('保存订阅设置失败', formatErrorMessage(e))
  } finally {
    savingAll.value = false
  }
}

async function refreshAllSources() {
  refreshingAll.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/subscriptions/refresh-all', { method: 'POST', body: '{}' })
    if ((res?.fail_count || 0) > 0) {
      notifyError(`刷新完成：成功 ${res.ok_count || 0} / 失败 ${res.fail_count}`, (res.errors || []).slice(0, 2).join('；'))
    } else {
      notifySuccess(`节点快照刷新完成（共 ${res?.total_nodes || 0} 个节点）`)
    }
    await loadAll()
  } catch (e: any) {
    notifyError('刷新节点快照失败', formatErrorMessage(e))
  } finally {
    refreshingAll.value = false
  }
}

function openDrawer(row?: any) {
  drawerTestMsg.value = ''
  dnsJsonMode.value = false
  opsJsonMode.value = false
  selectedDnsPreset.value = ''
  if (row) {
    editForm.id = row.id
    editForm.name = row.name || ''
    editForm.type = row.type === 'local' ? 'local' : 'remote'
    editForm.url = row.url || ''
    editForm.payload = row.payload || ''
    editForm.outbound_mode = row.outbound_mode === 'strict_proxy' ? 'strict_proxy' : 'direct_wan'
    editForm.user_agent = row.user_agent || ''
    editForm.enabled = row.enabled !== false
    editForm.allowed_regions = Array.isArray(row.allowed_regions) ? [...row.allowed_regions] : [...regionColumns.value]
    editForm.dns = {
      mode: row.dns?.mode || 'none',
      tag: row.dns?.tag || '',
      type: row.dns?.type || 'https',
      server: row.dns?.server || '',
      server_port: Number(row.dns?.server_port || 0),
      path: row.dns?.path || '',
      detour: row.dns?.detour || '',
      domain_resolver: row.dns?.domain_resolver || '',
      strategy: row.dns?.strategy || '',
    }
    editForm.operators = Array.isArray(row.operators) ? JSON.parse(JSON.stringify(row.operators)) : []
  } else {
    editForm.id = ''
    editForm.name = ''
    editForm.type = 'remote'
    editForm.url = ''
    editForm.payload = ''
    editForm.outbound_mode = globalRefreshMode.value
    editForm.user_agent = ''
    editForm.enabled = true
    editForm.allowed_regions = [...regionColumns.value]
    editForm.dns = { mode: 'none', tag: '', type: 'https', server: '', server_port: 0, path: '', detour: '', domain_resolver: '', strategy: '' }
    editForm.operators = []
  }
  drawerOpen.value = true
}

function toggleDnsJsonMode() {
  if (!dnsJsonMode.value) {
    const obj: any = { type: editForm.dns.type || 'https', server: editForm.dns.server || '' }
    if (editForm.dns.tag) obj.tag = editForm.dns.tag
    if (editForm.dns.server_port > 0) obj.server_port = editForm.dns.server_port
    if (editForm.dns.path) obj.path = editForm.dns.path
    if (editForm.dns.detour) obj.detour = editForm.dns.detour
    if (editForm.dns.domain_resolver) obj.domain_resolver = editForm.dns.domain_resolver
    if (editForm.dns.strategy) obj.strategy = editForm.dns.strategy
    dnsJsonText.value = JSON.stringify(obj, null, 2)
    dnsJsonMode.value = true
  } else {
    try {
      const parsed = JSON.parse(dnsJsonText.value || '{}')
      editForm.dns.tag = parsed.tag || ''
      editForm.dns.type = parsed.type || 'https'
      editForm.dns.server = parsed.server || ''
      editForm.dns.server_port = Number(parsed.server_port || 0)
      editForm.dns.path = parsed.path || ''
      editForm.dns.detour = parsed.detour || ''
      editForm.dns.domain_resolver = parsed.domain_resolver || ''
      editForm.dns.strategy = parsed.strategy || ''
      dnsJsonMode.value = false
    } catch (e: any) {
      notifyError('DNS JSON 格式无效', e?.message || '')
    }
  }
}

function applyDnsPreset() {
  if (selectedDnsPreset.value === '') return
  const preset = dnsPresets[Number(selectedDnsPreset.value)]
  if (preset) dnsJsonText.value = JSON.stringify(preset.data, null, 2)
}

function operatorLabel(type: string): string {
  const m: Record<string, string> = {
    regex_filter: '正则过滤（regex_filter）',
    regex_rename: '正则重命名（regex_rename）',
    flag: '自动国旗（flag）',
    sort: '节点排序（sort）',
  }
  return m[type] || type
}

function addOperator(type: string) {
  if (type === 'regex_filter') editForm.operators.push({ type, pattern: '', invert: false })
  else if (type === 'regex_rename') editForm.operators.push({ type, pattern: '', replacement: '' })
  else editForm.operators.push({ type })
}

function toggleOpsJsonMode() {
  if (!opsJsonMode.value) {
    opsJsonText.value = JSON.stringify(editForm.operators || [], null, 2)
    opsJsonMode.value = true
  } else {
    try {
      const parsed = JSON.parse(opsJsonText.value || '[]')
      if (!Array.isArray(parsed)) throw new Error('必须为 JSON 数组')
      editForm.operators = parsed
      opsJsonMode.value = false
    } catch (e: any) {
      notifyError('操作符 JSON 格式无效', e?.message || '')
    }
  }
}

async function testDrawerSource() {
  testingDrawer.value = true
  drawerTestMsg.value = ''
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/subscriptions/test', {
      method: 'POST',
      body: JSON.stringify({
        type: editForm.type,
        url: editForm.url,
        payload: editForm.payload,
        user_agent: editForm.user_agent,
        outbound_mode: editForm.outbound_mode,
      }),
    })
    drawerTestOk.value = true
    drawerTestMsg.value = `测试通过：识别格式 ${res?.format || '-'}，解析出 ${res?.node_count || 0} 个有效节点${res?.latency_ms != null ? `（耗时 ${res.latency_ms} ms）` : ''}`
  } catch (e: any) {
    drawerTestOk.value = false
    drawerTestMsg.value = formatErrorMessage(e)
  } finally {
    testingDrawer.value = false
  }
}

async function saveDrawer() {
  if (editForm.dns.mode === 'dedicated' && dnsJsonMode.value) {
    try {
      const parsed = JSON.parse(dnsJsonText.value || '{}')
      Object.assign(editForm.dns, parsed, { mode: 'dedicated' })
    } catch (e: any) {
      notifyError('自建 DNS JSON 格式无效', e?.message || '')
      return
    }
  }
  if (opsJsonMode.value) {
    try {
      const parsed = JSON.parse(opsJsonText.value || '[]')
      if (!Array.isArray(parsed)) throw new Error('必须为 JSON 数组')
      editForm.operators = parsed
    } catch (e: any) {
      notifyError('操作符 JSON 格式无效', e?.message || '')
      return
    }
  }

  savingDrawer.value = true
  try {
    const payload: any = {
      id: editForm.id,
      name: editForm.name,
      type: editForm.type,
      url: editForm.type === 'remote' ? editForm.url : '',
      payload: editForm.type === 'local' ? editForm.payload : '',
      outbound_mode: editForm.outbound_mode,
      user_agent: editForm.user_agent,
      enabled: editForm.enabled,
      allowed_regions: editForm.allowed_regions,
      dns: editForm.dns.mode === 'none' ? { mode: 'none' } : { ...editForm.dns },
      operators: editForm.operators,
    }
    await apiRequest('/api/v1/nexproxy/subscriptions', { method: 'POST', body: JSON.stringify(payload) })
    drawerOpen.value = false
    notifySuccess(editForm.id ? '已更新订阅源' : '已添加订阅源')
    await loadAll()
  } catch (e: any) {
    notifyError('保存订阅源失败', formatErrorMessage(e))
  } finally {
    savingDrawer.value = false
  }
}

async function testRow(row: any) {
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/subscriptions/test', {
      method: 'POST',
      body: JSON.stringify({
        type: row.type || 'remote',
        url: row.url,
        payload: row.payload,
        user_agent: row.user_agent,
        outbound_mode: row.outbound_mode || globalRefreshMode.value,
      }),
    })
    notifySuccess(`${row.name} 测试通过`, `识别 ${res?.format || '-'}，解析 ${res?.node_count || 0} 个节点`)
  } catch (e: any) {
    notifyError(`${row.name} 测试失败`, formatErrorMessage(e))
  }
}

async function refreshOne(row: any) {
  try {
    if (row.type === 'local') {
      await apiRequest('/api/v1/nexproxy/subscriptions', { method: 'POST', body: JSON.stringify(row) })
      notifySuccess(`已重新解析本地节点源 ${row.name}`)
    } else {
      const res = await apiRequest<any>('/api/v1/nexproxy/subscriptions/fetch', {
        method: 'POST',
        body: JSON.stringify({ id: row.id }),
      })
      notifySuccess(`${row.name} 刷新成功`, `有效节点 ${res?.final_count || 0} 个`)
    }
    await loadAll()
  } catch (e: any) {
    notifyError(`${row.name} 刷新失败（已保留旧快照）`, formatErrorMessage(e))
    await loadAll()
  }
}

async function deleteRow(row: any) {
  const ok = await confirmDanger({
    title: '删除订阅源',
    message: `确认删除订阅源「${row.name}」及其关联节点快照？`,
    confirmText: '确认删除',
  })
  if (!ok) return
  try {
    await apiRequest('/api/v1/nexproxy/subscriptions/delete', {
      method: 'POST',
      body: JSON.stringify({ id: row.id }),
    })
    notifySuccess(`已删除订阅源 ${row.name}`)
    await loadAll()
  } catch (e: any) {
    notifyError('删除订阅源失败', formatErrorMessage(e))
  }
}

async function openSnapshotPreview(sourceId: string) {
  snapshotSourceFilter.value = sourceId
  snapshotKeyword.value = ''
  snapshotViewMode.value = 'table'
  snapshotOpen.value = true
  await ensureSnapshotLoaded()
}

function countBySource(sourceId: string): number {
  return allSnapshotNodes.value.filter((n) => n.source === sourceId).length
}

function sourceNameById(id: string): string {
  const s = subscriptions.value.find((x) => x.id === id)
  return s ? s.name : (id || '-')
}

const filteredSnapshotNodes = computed(() => {
  const kw = snapshotKeyword.value.trim().toLowerCase()
  return allSnapshotNodes.value.filter((n) => {
    if (snapshotSourceFilter.value !== '__all__' && n.source !== snapshotSourceFilter.value) return false
    if (!kw) return true
    return String(n.name || '').toLowerCase().includes(kw) || String(n.server || '').toLowerCase().includes(kw) || String(n.type || '').toLowerCase().includes(kw)
  })
})

const inlineSnapshotNodes = computed(() =>
  allSnapshotNodes.value
    .filter((n) => inlineSnapFilter.value === '__all__' || n.source === inlineSnapFilter.value)
    .slice(0, 80)
)

onMounted(loadAll)
</script>

<style scoped>
.np-top-bar,
.np-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}
.np-top-bar {
  margin-bottom: 12px;
}
.np-src-name {
  font-weight: 600;
  color: var(--nx-text, #0f172a);
}
.np-src-sub {
  margin-top: 2px;
  font-size: 12px;
}
.np-src-badges {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  margin-top: 4px;
}
.np-err-text {
  font-size: 12px;
  color: #dc2626;
  margin-top: 2px;
}
.np-row-ops {
  display: flex;
  justify-content: flex-end;
  gap: 4px;
  flex-wrap: nowrap;
}
.np-collapse-title {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.np-policy-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
  align-items: start;
}
.np-sub-title {
  font-weight: 600;
  font-size: 13px;
  margin-bottom: 10px;
}
.np-reg-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.np-reg-code {
  min-width: 68px;
  font-size: 12px;
  font-weight: 600;
}
.np-reg-add {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  align-items: center;
  margin-top: 8px;
}
.np-stat-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}
.np-stat-box {
  border: 1px solid var(--nx-border, #e2e8f0);
  border-radius: 6px;
  padding: 8px 12px;
}
.np-stat-val {
  font-size: 18px;
  font-weight: 700;
  margin-top: 2px;
}
.np-op-item {
  border: 1px solid var(--nx-border, #e2e8f0);
  border-radius: 6px;
  padding: 8px 10px;
  margin-bottom: 8px;
}
.muted {
  color: var(--nx-muted, #64748b);
  font-size: 12px;
}
@media (max-width: 960px) {
  .np-policy-grid,
  .np-stat-grid {
    grid-template-columns: 1fr;
  }
}
</style>
