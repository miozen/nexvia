<template>
  <div class="obj-panel">
    <div v-if="loadErr" class="nx-error-box">
      <span>{{ loadErr }}</span>
      <el-button size="small" type="danger" plain @click="reloadCurrent">重试</el-button>
    </div>

    <!-- OBJ-08 多库远程更新与管理（UI-ALIGN-03A） -->
    <IPListManager v-if="activeId === 'OBJ-08'" :readonly="readonly" />

    <!-- OBJ-01 终端及设备组（双页签 + 实时观测关联 + 批量导入导出） -->
    <template v-else-if="activeId === 'OBJ-01' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>终端及设备组</h1>
          <div class="nx-pagehead-sub">建立局域网终端命名档案与设备分组；档案与实时在线/租约观测相互独立，删除档案不改变现有 ACL 或 DHCP 租约。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" @click="loadObservedTerminals" :loading="obsLoading">刷新观测</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitObjects">应用</el-button>
        </div>
      </div>

      <div class="nx-notice-bar" style="margin-bottom: 10px">
        <span>摘要</span>
        <div>
          已登记档案 <b>{{ (cfg.objects?.devices || []).length }}</b> ·
          设备组 <b>{{ deviceGroupRows.length }}</b> ·
          观测活跃租约 <b>{{ observedLeases === null ? '未知' : observedLeases.length }}</b> ·
          观测邻居 <b>{{ observedNeighbors === null ? '未知' : observedNeighbors.length }}</b>
          <span class="muted">（未观测不等于离线；设备档案不是强身份认证）</span>
        </div>
      </div>

      <el-tabs v-model="obj01Tab" type="border-card">
        <el-tab-pane label="终端档案" name="devices">
          <div class="nx-table-toolbar">
            <div class="nx-table-toolbar-left" style="display: flex; gap: 6px; flex-wrap: wrap">
              <el-button size="small" type="primary" plain :disabled="readonly" @click="openDeviceDrawer(-1)">
                <NxIcon name="plus" :size="14" style="margin-right: 4px" />手动新增
              </el-button>
              <el-button size="small" :disabled="readonly" @click="openObservedPicker">从观测终端添加</el-button>
              <el-button size="small" :disabled="readonly" @click="openObjImport('devices')">导入预览</el-button>
              <el-button size="small" @click="exportDevices">导出档案</el-button>
            </div>
            <div class="nx-table-toolbar-right">
              <el-input v-model="searchQuery" size="small" clearable placeholder="搜索名称 / IP / MAC / 分组 / 备注" style="width: 240px" />
              <el-button size="small" @click="loadConfig">刷新配置</el-button>
            </div>
          </div>

          <el-table :data="devPager.pagedItems.value" size="small" border empty-text="暂无已登记终端档案（未登记终端仍可正常联网）">
            <el-table-column prop="name" label="终端名称" width="145" />
            <el-table-column label="已确认 MAC" width="155">
              <template #default="{ row }"><span class="nx-mono">{{ row.mac || '-' }}</span></template>
            </el-table-column>
            <el-table-column label="登记 IP" width="140">
              <template #default="{ row }"><span class="nx-mono">{{ row.ip || '-' }}</span></template>
            </el-table-column>
            <el-table-column label="实时观测（只读）" min-width="180">
              <template #default="{ row }">
                <template v-if="deviceObservation(row)">
                  <StatusBadge tone="ok" :label="deviceObservation(row)!.source" />
                  <span class="nx-mono" style="margin-left: 6px">{{ deviceObservation(row)!.ip }}</span>
                  <div v-if="deviceObservation(row)!.hostname" class="muted">{{ deviceObservation(row)!.hostname }}</div>
                </template>
                <span v-else class="muted">{{ observedLeases === null ? '未知' : '未观测到活跃记录' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="所属设备组" width="130">
              <template #default="{ row }">{{ row.group || '-' }}</template>
            </el-table-column>
            <el-table-column label="备注" min-width="120" show-overflow-tooltip>
              <template #default="{ row }"><span class="muted">{{ row.remark || '-' }}</span></template>
            </el-table-column>
            <el-table-column label="操作" width="120" fixed="right">
              <template #default="{ row }">
                <el-button size="small" link type="primary" :disabled="readonly" @click="openDeviceDrawer(findDeviceIdx(row))">编辑</el-button>
                <el-button size="small" link type="danger" :disabled="readonly" @click="deleteDeviceEntry(findDeviceIdx(row), row.name)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
          <div class="nx-table-footer">
            <el-pagination
              v-model:current-page="devPager.page.value"
              v-model:page-size="devPager.pageSize.value"
              :page-sizes="devPager.pageSizes"
              :total="devPager.total.value"
              layout="total, sizes, prev, pager, next"
              size="small"
            />
          </div>
        </el-tab-pane>

        <el-tab-pane :label="'设备组 (' + deviceGroupRows.length + ')'" name="groups">
          <div class="nx-table-toolbar">
            <div class="nx-table-toolbar-left">
              <el-button size="small" type="primary" plain :disabled="readonly" @click="openDevGroupDrawer('')">
                <NxIcon name="plus" :size="14" style="margin-right: 4px" />新增设备组
              </el-button>
            </div>
            <div class="nx-table-toolbar-right">
              <span class="muted">多个设备组可共享同一终端档案；空组不匹配任何设备，不支持任意嵌套。</span>
            </div>
          </div>
          <el-table :data="deviceGroupRows" size="small" border empty-text="暂无设备组">
            <el-table-column prop="name" label="设备组名称" width="180" />
            <el-table-column label="成员数" width="110">
              <template #default="{ row }">
                <StatusBadge :tone="row.members.length ? 'info' : 'warn'" :label="row.members.length ? row.members.length + ' 台' : '空组'" />
              </template>
            </el-table-column>
            <el-table-column label="成员档案列表" min-width="240">
              <template #default="{ row }">
                <span class="nx-mono">{{ row.members.join(', ') || '-' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="120" fixed="right">
              <template #default="{ row }">
                <el-button size="small" link type="primary" :disabled="readonly" @click="openDevGroupDrawer(row.name)">编辑</el-button>
                <el-button size="small" link type="danger" :disabled="readonly" @click="deleteDevGroup(row.name)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </template>

    <!-- OBJ-07 时间组 -->
    <template v-else-if="activeId === 'OBJ-07' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>时间组</h1>
          <div class="nx-pagehead-sub">定义按星期、半开时段（支持跨午夜）与生效日期范围的复用时间窗口；当前基础版本尚未将时间组接入规则执行。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitObjects">应用</el-button>
        </div>
      </div>

      <div class="nx-notice-bar" style="margin-bottom: 10px">
        <span>ⓘ</span>
        <div>系统参考时区：<b>{{ cfg.system?.timezone || 'UTC' }}</b> · 跨午夜时段按起始星期延续至次日；时钟不可信时受影响定时公网规则采取保守策略。</div>
      </div>

      <el-card shadow="never">
        <div class="nx-table-toolbar">
          <div class="nx-table-toolbar-left">
            <el-button size="small" type="primary" plain :disabled="readonly" @click="openTimeDrawer(-1)">
              <NxIcon name="plus" :size="14" style="margin-right: 4px" />新增
            </el-button>
          </div>
          <div class="nx-table-toolbar-right">
            <el-input v-model="searchQuery" size="small" clearable placeholder="搜索时间组名称或备注" style="width: 220px" />
            <el-button size="small" @click="loadConfig">刷新</el-button>
          </div>
        </div>
        <el-table :data="timePager.pagedItems.value" size="small" border empty-text="暂无时间组">
          <el-table-column prop="name" label="名称" width="150" />
          <el-table-column label="生效时段" width="185">
            <template #default="{ row }">
              <span class="nx-mono">{{ row.start_time }} ~ {{ row.end_time }}</span>
              <el-tag v-if="isTimeGroupCrossMidnight(row)" size="small" type="warning" style="margin-left: 4px">跨午夜</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="周计划" min-width="170">
            <template #default="{ row }">{{ formatWeekdays(row.days) }}</template>
          </el-table-column>
          <el-table-column label="日期范围" width="185">
            <template #default="{ row }">
              <span class="nx-mono">{{ row.valid_from || row.valid_to ? (row.valid_from || '不限') + ' ~ ' + (row.valid_to || '不限') : '长期有效' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="当前时段状态" width="120">
            <template #default="{ row }">
              <StatusBadge :tone="evaluateTimeGroupNow(row).tone" :label="evaluateTimeGroupNow(row).label" />
            </template>
          </el-table-column>
          <el-table-column label="备注" min-width="110" show-overflow-tooltip>
            <template #default="{ row }"><span class="muted">{{ row.remark || '-' }}</span></template>
          </el-table-column>
          <el-table-column label="操作" width="120" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link type="primary" :disabled="readonly" @click="openTimeDrawer(findTimeIdx(row))">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="deleteTimeEntry(findTimeIdx(row), row.name)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
        <div class="nx-table-footer">
          <el-pagination
            v-model:current-page="timePager.page.value"
            v-model:page-size="timePager.pageSize.value"
            :page-sizes="timePager.pageSizes"
            :total="timePager.total.value"
            layout="total, sizes, prev, pager, next"
            size="small"
          />
        </div>
      </el-card>
    </template>

    <!-- OBJ-02 / 03 / 04 / 05 / 06 对象分组 -->
    <template v-else-if="cfg && currentMapKey">
      <div class="nx-pagehead">
        <div>
          <h1>{{ mapTitle }}</h1>
          <div class="nx-pagehead-sub">{{ mapDesc }}</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitObjects">应用</el-button>
        </div>
      </div>

      <div class="nx-notice-bar" style="margin-bottom: 10px">
        <span>ⓘ</span>
        <div>{{ mapBoundaryHint }} 空组永不匹配任何流量；被引用对象不可直接删除。</div>
      </div>

      <el-card shadow="never">
        <div class="nx-table-toolbar">
          <div class="nx-table-toolbar-left" style="display: flex; gap: 6px; flex-wrap: wrap">
            <el-button size="small" type="primary" plain :disabled="readonly" @click="openGroupDrawer('')">
              <NxIcon name="plus" :size="14" style="margin-right: 4px" />新增
            </el-button>
            <el-button size="small" :disabled="readonly" @click="openObjImport('groups')">导入预览</el-button>
            <el-button size="small" @click="exportCurrentGroups">导出分组</el-button>
          </div>
          <div class="nx-table-toolbar-right">
            <el-input v-model="searchQuery" size="small" clearable placeholder="搜索分组名称或成员" style="width: 220px" />
            <el-button size="small" @click="loadConfig">刷新</el-button>
          </div>
        </div>
        <el-table :data="groupPager.pagedItems.value" size="small" border empty-text="暂无对象分组">
          <el-table-column type="expand" width="38">
            <template #default="{ row }">
              <div style="padding: 8px 14px; font-size: 12px">
                <div><b>全部成员 ({{ row.members.length }})：</b><span class="nx-mono">{{ row.items || '空组（不匹配任何流量）' }}</span></div>
                <div class="muted" style="margin-top: 4px">
                  <b>当前规则引用 ({{ row.refs.length }})：</b>{{ row.refs.length ? row.refs.join('、') : '未被引用' }}
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="name" label="分组名称" width="160" />
          <el-table-column v-if="activeId === 'OBJ-02'" label="地址族 / 数量" width="150">
            <template #default="{ row }">
              <StatusBadge :tone="row.family.tone" :label="row.family.label" />
            </template>
          </el-table-column>
          <el-table-column v-else label="成员数" width="105">
            <template #default="{ row }">
              <StatusBadge :tone="row.members.length ? 'info' : 'warn'" :label="row.members.length ? row.members.length + ' 项' : '空组'" />
            </template>
          </el-table-column>
          <el-table-column label="引用数" width="95">
            <template #default="{ row }">
              <StatusBadge :tone="row.refs.length ? 'ok' : 'neutral'" :label="row.refs.length ? row.refs.length + ' 处' : '0'" />
            </template>
          </el-table-column>
          <el-table-column label="成员列表" min-width="220">
            <template #default="{ row }">
              <div style="display: flex; align-items: center; gap: 6px">
                <span class="nx-mono" style="overflow: hidden; text-overflow: ellipsis; white-space: nowrap">{{ row.items || '-' }}</span>
                <el-button v-if="row.items" link size="small" @click="copyText(row.items, '成员列表')">
                  <NxIcon name="copy" :size="13" />
                </el-button>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="120" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link type="primary" :disabled="readonly" @click="openGroupDrawer(row.name)">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="deleteGroupEntry(row.name, row.refs)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
        <div class="nx-table-footer">
          <el-pagination
            v-model:current-page="groupPager.page.value"
            v-model:page-size="groupPager.pageSize.value"
            :page-sizes="groupPager.pageSizes"
            :total="groupPager.total.value"
            layout="total, sizes, prev, pager, next"
            size="small"
          />
        </div>
      </el-card>
    </template>

    <el-card v-else-if="!loadErr" shadow="never">
      <div style="padding: 24px 12px; text-align: center; color: var(--nx-muted); font-size: 13px">
        系统基础配置尚未初始化，请先完成首次初始化向导或刷新重试。
        <div style="margin-top: 12px"><el-button size="small" @click="reloadCurrent">刷新</el-button></div>
      </div>
    </el-card>

    <!-- 终端档案抽屉 -->
    <el-drawer v-model="devDrawerOpen" :title="devEditIdx < 0 ? '新增终端档案' : '编辑终端档案'" size="min(520px, 100vw)" :before-close="beforeCloseDrawer">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="终端名称" required><el-input v-model="devDraft.name" maxlength="64" @input="drawerDirty.markDirty()" /></el-form-item>
        <el-form-item label="MAC 地址（48 位，自动规范化为小写冒号格式）"><el-input v-model="devDraft.mac" placeholder="aa:bb:cc:dd:ee:01" @input="drawerDirty.markDirty()" /></el-form-item>
        <el-form-item label="固定 / 登记 IP（IPv4 或 IPv6）"><el-input v-model="devDraft.ip" placeholder="10.10.10.50 或 fd00:10::50" @input="drawerDirty.markDirty()" /></el-form-item>
        <el-form-item label="所属设备组（可选）">
          <el-select v-model="devDraft.group" clearable filterable allow-create placeholder="选择或输入设备组" style="width: 100%" @change="drawerDirty.markDirty()">
            <el-option v-for="g in deviceGroupRows" :key="g.name" :label="g.name" :value="g.name" />
          </el-select>
        </el-form-item>
        <el-form-item label="备注"><el-input v-model="devDraft.remark" type="textarea" :rows="2" maxlength="256" @input="drawerDirty.markDirty()" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="closeDrawerWithGuard(() => (devDrawerOpen = false))">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveDeviceDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- 从观测终端添加对话框 -->
    <el-dialog v-model="obsPickerOpen" title="从已观测终端预填档案" width="min(680px, 95vw)">
      <p class="muted">仅用于预填新档案，不会自动覆盖或盲目合并已有设备。随机 MAC 或临时 IPv6 请人工核对后再登记。</p>
      <el-table :data="observedCandidateRows" size="small" border max-height="320" empty-text="当前未观测到可用租约或邻居记录">
        <el-table-column prop="source" label="来源" width="95" />
        <el-table-column prop="hostname" label="主机名" width="130" />
        <el-table-column label="MAC" width="150"><template #default="{ row }"><span class="nx-mono">{{ row.mac || '-' }}</span></template></el-table-column>
        <el-table-column label="IP" min-width="140"><template #default="{ row }"><span class="nx-mono">{{ row.ip }}</span></template></el-table-column>
        <el-table-column label="操作" width="90">
          <template #default="{ row }">
            <el-button size="small" link type="primary" @click="pickObservedDevice(row)">预填</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>

    <!-- 设备组抽屉 -->
    <el-drawer v-model="devGroupDrawerOpen" :title="devGroupEditOrig ? `编辑设备组 ${devGroupEditOrig}` : '新增设备组'" size="min(500px, 100vw)" :before-close="beforeCloseDrawer">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="设备组名称" required><el-input v-model="devGroupDraftName" maxlength="64" placeholder="如：trusted-devices" @input="drawerDirty.markDirty()" /></el-form-item>
        <el-form-item label="成员终端档案（多选，仅限已登记档案）">
          <el-select v-model="devGroupDraftMembers" multiple filterable style="width: 100%" placeholder="选择终端档案" @change="drawerDirty.markDirty()">
            <el-option v-for="d in cfg?.objects?.devices || []" :key="d.name" :label="`${d.name}${d.mac ? ' (' + d.mac + ')' : ''}`" :value="d.name" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="closeDrawerWithGuard(() => (devGroupDrawerOpen = false))">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveDevGroupDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- 时间组抽屉 -->
    <el-drawer v-model="timeDrawerOpen" :title="timeEditIdx < 0 ? '新增时间组' : '编辑时间组'" size="min(540px, 100vw)" :before-close="beforeCloseDrawer">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="时间组名称" required><el-input v-model="timeDraft.name" maxlength="64" @input="drawerDirty.markDirty()" /></el-form-item>
        <el-form-item label="生效星期（半开区间按起始星期归属）">
          <div style="margin-bottom: 6px; display: flex; gap: 6px">
            <el-button size="small" @click="timeDraft.days = ['Mon','Tue','Wed','Thu','Fri','Sat','Sun']; drawerDirty.markDirty()">每天</el-button>
            <el-button size="small" @click="timeDraft.days = ['Mon','Tue','Wed','Thu','Fri']; drawerDirty.markDirty()">工作日</el-button>
            <el-button size="small" @click="timeDraft.days = ['Sat','Sun']; drawerDirty.markDirty()">周末</el-button>
          </div>
          <el-checkbox-group v-model="timeDraft.days" @change="drawerDirty.markDirty()">
            <el-checkbox v-for="w in WEEKDAY_OPTIONS" :key="w.value" :value="w.value">{{ w.label }}</el-checkbox>
          </el-checkbox-group>
        </el-form-item>
        <el-row :gutter="12">
          <el-col :span="10"><el-form-item label="开始时间 (HH:MM)" required><el-input v-model="timeDraft.start_time" placeholder="22:00" @input="drawerDirty.markDirty()" /></el-form-item></el-col>
          <el-col :span="10"><el-form-item label="结束时间 (HH:MM)" required><el-input v-model="timeDraft.end_time" placeholder="06:00" @input="drawerDirty.markDirty()" /></el-form-item></el-col>
          <el-col :span="4" style="display: flex; align-items: flex-end; padding-bottom: 18px">
            <el-button size="small" @click="timeDraft.start_time = '00:00'; timeDraft.end_time = '23:59'; drawerDirty.markDirty()">全天</el-button>
          </el-col>
        </el-row>
        <div v-if="isTimeGroupCrossMidnight(timeDraft)" class="muted" style="margin: -8px 0 10px">提示：当前为跨午夜时段（{{ timeDraft.start_time }} 至次日 {{ timeDraft.end_time }}）。</div>
        <el-row :gutter="12">
          <el-col :span="12"><el-form-item label="生效起始日期（可选 YYYY-MM-DD）"><el-input v-model="timeDraft.valid_from" placeholder="2026-01-01" @input="drawerDirty.markDirty()" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="生效结束日期（可选 YYYY-MM-DD）"><el-input v-model="timeDraft.valid_to" placeholder="2026-12-31" @input="drawerDirty.markDirty()" /></el-form-item></el-col>
        </el-row>
        <el-form-item label="备注"><el-input v-model="timeDraft.remark" type="textarea" :rows="2" maxlength="256" @input="drawerDirty.markDirty()" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="closeDrawerWithGuard(() => (timeDrawerOpen = false))">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveTimeDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- 通用分组抽屉 -->
    <el-drawer v-model="groupDrawerOpen" :title="groupEditOrig ? `编辑 ${groupEditOrig}` : `新增${mapTitle}`" size="min(540px, 100vw)" :before-close="beforeCloseDrawer">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="分组名称" required><el-input v-model="groupDraftName" maxlength="64" placeholder="例如 trusted" @input="drawerDirty.markDirty()" /></el-form-item>
        <el-form-item v-if="activeId === 'OBJ-06'" label="常用标准协议快捷添加">
          <div style="display: flex; gap: 6px; flex-wrap: wrap">
            <el-button v-for="p in STANDARD_PROTOCOLS" :key="p.value" size="small" @click="appendProtocolToken(p.value)">+ {{ p.label }}</el-button>
          </div>
        </el-form-item>
        <el-form-item label="成员条目（支持逗号或换行批量粘贴，保存时自动去重与规范化）">
          <el-input v-model="groupDraftItems" type="textarea" :rows="6" :placeholder="mapPlaceholder" @input="drawerDirty.markDirty()" />
        </el-form-item>
        <div class="muted" v-if="currentMapKey">
          规范化预览：共 <b>{{ groupDraftPreview.items.length }}</b> 项
          <span v-if="groupDraftPreview.duplicatesRemoved > 0">（已自动去重 {{ groupDraftPreview.duplicatesRemoved }} 项）</span>
        </div>
      </el-form>
      <template #footer>
        <el-button @click="closeDrawerWithGuard(() => (groupDrawerOpen = false))">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveGroupDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- 导入预览对话框 -->
    <el-dialog v-model="objImportOpen" :title="objImportKind === 'devices' ? '导入终端档案预览' : `导入${mapTitle}预览`" width="min(660px, 95vw)">
      <p class="muted">粘贴 NexVia 导出的 JSON。仅预检并追加至当前草稿，保留既有对象，不静默覆盖同名项；应用时执行后端完整校验。</p>
      <el-input v-model="objImportText" type="textarea" :rows="9" />
      <el-alert v-if="objImportErr" :title="objImportErr" type="error" :closable="false" style="margin-top: 8px" />
      <template #footer>
        <el-button @click="objImportOpen = false">取消</el-button>
        <el-button type="primary" @click="applyObjImport">预检并追加草稿</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest, createSubmitLock, formatErrorMessage } from './api'
import { copyText, useFormDirty, usePagination } from './composables'
import { confirmDanger, confirmUnsavedLeave } from './confirm'
import { notifyError, notifySuccess, notifyWarning } from './notify'
import {
  STANDARD_PROTOCOLS,
  WEEKDAY_OPTIONS,
  classifyIPGroupFamily,
  evaluateTimeGroupNow,
  findObjectReferences,
  formatWeekdays,
  isTimeGroupCrossMidnight,
  normalizeMAC,
  normalizeObjectMembers,
  type ObjectMapKey,
} from './objects'
import IPListManager from './IPListManager.vue'
import NxIcon from './NxIcon.vue'
import StatusBadge from './StatusBadge.vue'
import type { BaseConfig, DHCPLease, DeviceEntry, TimeGroup } from './types'

const props = defineProps<{ activeId: string; readonly: boolean }>()

const cfg = ref<BaseConfig | null>(null)
const saving = ref(false)
const loadErr = ref('')
const searchQuery = ref('')
const obj01Tab = ref<'devices' | 'groups'>('devices')
const obsLoading = ref(false)
const observedLeases = ref<DHCPLease[] | null>(null)
const observedNeighbors = ref<Array<{ dst?: string; lladdr?: string; dev?: string; state?: string[] }> | null>(null)
const obsPickerOpen = ref(false)

const submitLock = createSubmitLock()
const pageDirty = useFormDirty('objects-page', cfg)
const drawerDirty = useFormDirty('objects-drawer')

// Drawers
const devDrawerOpen = ref(false)
const devEditIdx = ref(-1)
const devDraft = reactive<DeviceEntry>({ name: '', mac: '', ip: '', group: '', remark: '' })

const devGroupDrawerOpen = ref(false)
const devGroupEditOrig = ref('')
const devGroupDraftName = ref('')
const devGroupDraftMembers = ref<string[]>([])

const timeDrawerOpen = ref(false)
const timeEditIdx = ref(-1)
const timeDraft = reactive<TimeGroup>({ name: '', days: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri'], start_time: '22:00', end_time: '06:00', valid_from: '', valid_to: '', remark: '' })

const groupDrawerOpen = ref(false)
const groupEditOrig = ref('')
const groupDraftName = ref('')
const groupDraftItems = ref('')

const objImportOpen = ref(false)
const objImportKind = ref<'devices' | 'groups'>('groups')
const objImportText = ref('')
const objImportErr = ref('')

const mapSpec: Record<
  string,
  { key: ObjectMapKey; title: string; desc: string; placeholder: string; boundary: string }
> = {
  'OBJ-02': {
    key: 'ip_groups',
    title: 'IP 地址组',
    desc: '管理可复用的 IPv4 / IPv6 单 IP、CIDR 与起止范围集合，支持双栈混合。',
    placeholder: '10.10.10.100/32\n10.10.10.10-10.10.10.20\nfd00:10::/64',
    boundary: '支持单 IP、CIDR 与同族起止范围（如 10.10.10.10-10.10.10.20）；受管国内/运营商库请在 OBJ-08 管理。',
  },
  'OBJ-03': {
    key: 'mac_groups',
    title: 'MAC 地址组',
    desc: '管理局域网 48 位终端 MAC 地址集合。',
    placeholder: 'aa:bb:cc:dd:ee:01\naa:bb:cc:dd:ee:02',
    boundary: '仅在可观察二层范围内生效；随机 MAC 与跨路由场景不保证识别，不等同于安全认证或 ARP 绑定。',
  },
  'OBJ-04': {
    key: 'domain_groups',
    title: '域名组',
    desc: '管理精确（example.com）、后缀（.example.org）与首段通配符（*.cdn.example.net）域名集合。',
    placeholder: 'example.com\n.example.org\n*.cdn.example.net',
    boundary: '仅填写域名而非 URL（拒绝协议/路径/端口）；共享 CDN、客户端缓存或 ECH 场景存在识别边界。',
  },
  'OBJ-05': {
    key: 'port_groups',
    title: '端口组',
    desc: '管理 TCP/UDP 单端口或闭区间范围（支持 tcp:80、udp:53、8000-8080）。',
    placeholder: '80\n443\ntcp:8000-8080\nudp:53',
    boundary: '支持单端口（1–65535）、区间与 tcp:/udp:/both: 前缀，不支持 ICMP 端口；不代表应用层协议识别。',
  },
  'OBJ-06': {
    key: 'protocol_groups',
    title: '标准协议组',
    desc: '管理标准传输层协议（tcp/udp/icmp/icmpv6/gre/esp/ah/sctp 或 0–255 协议号）。',
    placeholder: 'tcp\nudp\nicmp\n47',
    boundary: '仅匹配标准 IP 协议号，不执行 DPI 应用/网站/游戏识别；ICMP 仅适用 IPv4、ICMPv6 仅适用 IPv6。',
  },
}

const currentMapKey = computed(() => mapSpec[props.activeId]?.key)
const mapTitle = computed(() => mapSpec[props.activeId]?.title || '')
const mapDesc = computed(() => mapSpec[props.activeId]?.desc || '')
const mapPlaceholder = computed(() => mapSpec[props.activeId]?.placeholder || '')
const mapBoundaryHint = computed(() => mapSpec[props.activeId]?.boundary || '')

const groupDraftPreview = computed(() => {
  if (!currentMapKey.value) return { items: [] as string[], duplicatesRemoved: 0 }
  return normalizeObjectMembers(currentMapKey.value, groupDraftItems.value)
})

const deviceGroupRows = computed(() => {
  const m = cfg.value?.objects?.device_groups || {}
  return Object.entries(m).map(([name, members]) => ({ name, members: members || [] }))
})

const observedCandidateRows = computed(() => {
  const out: Array<{ source: string; hostname: string; mac: string; ip: string }> = []
  const seen = new Set<string>()
  for (const l of observedLeases.value || []) {
    const key = `${(l.mac || '').toLowerCase()}|${l.ip}`
    if (seen.has(key)) continue
    seen.add(key)
    out.push({ source: 'DHCP 租约', hostname: l.hostname && l.hostname !== '*' ? l.hostname : '', mac: l.mac || '', ip: l.ip || '' })
  }
  for (const n of observedNeighbors.value || []) {
    if (!n.dst) continue
    const key = `${(n.lladdr || '').toLowerCase()}|${n.dst}`
    if (seen.has(key)) continue
    seen.add(key)
    out.push({ source: 'ARP/NDP', hostname: '', mac: n.lladdr || '', ip: n.dst })
  }
  return out
})

function deviceObservation(dev: DeviceEntry): { source: string; ip: string; hostname: string } | null {
  const mac = (dev.mac || '').toLowerCase()
  const ip = dev.ip || ''
  for (const l of observedLeases.value || []) {
    if ((mac && (l.mac || '').toLowerCase() === mac) || (ip && l.ip === ip)) {
      return { source: 'DHCP', ip: l.ip, hostname: l.hostname && l.hostname !== '*' ? l.hostname : '' }
    }
  }
  for (const n of observedNeighbors.value || []) {
    if ((mac && (n.lladdr || '').toLowerCase() === mac) || (ip && n.dst === ip)) {
      return { source: '邻居表', ip: n.dst || ip, hostname: '' }
    }
  }
  return null
}

const filteredDevices = computed(() => {
  const list = cfg.value?.objects?.devices || []
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return list
  return list.filter((d) => [d.name, d.ip, d.mac, d.group, d.remark].some((v) => String(v || '').toLowerCase().includes(q)))
})
const devPager = usePagination(filteredDevices, 20)

const filteredTimes = computed(() => {
  const list = cfg.value?.objects?.time_groups || []
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return list
  return list.filter((t) => [t.name, t.remark].some((v) => String(v || '').toLowerCase().includes(q)))
})
const timePager = usePagination(filteredTimes, 20)

const groupRows = computed(() => {
  const k = currentMapKey.value
  if (!cfg.value?.objects || !k) return []
  const m = cfg.value.objects[k] || {}
  const q = searchQuery.value.trim().toLowerCase()
  const rows = Object.entries(m).map(([name, arr]) => {
    const members = arr || []
    return {
      name,
      members,
      items: members.join(', '),
      family: classifyIPGroupFamily(members),
      refs: findObjectReferences(cfg.value, k, name),
    }
  })
  if (!q) return rows
  return rows.filter((r) => r.name.toLowerCase().includes(q) || r.items.toLowerCase().includes(q))
})
const groupPager = usePagination(groupRows, 20)

function findDeviceIdx(row: DeviceEntry): number {
  return (cfg.value?.objects?.devices || []).indexOf(row)
}

function findTimeIdx(row: TimeGroup): number {
  return (cfg.value?.objects?.time_groups || []).indexOf(row)
}

async function beforeCloseDrawer(done: () => void) {
  if (!drawerDirty.dirty.value) {
    drawerDirty.endEdit()
    done()
    return
  }
  const ok = await confirmUnsavedLeave()
  if (ok) {
    drawerDirty.endEdit()
    done()
  }
}

async function closeDrawerWithGuard(closeFn: () => void) {
  if (!drawerDirty.dirty.value) {
    drawerDirty.endEdit()
    closeFn()
    return
  }
  const ok = await confirmUnsavedLeave()
  if (ok) {
    drawerDirty.endEdit()
    closeFn()
  }
}

async function loadObservedTerminals() {
  obsLoading.value = true
  try {
    const [leaseResp, neighResp] = await Promise.all([
      apiRequest<{ leases?: DHCPLease[] }>('/api/v1/network/dhcp/leases'),
      apiRequest<{ arp?: any[]; ndp?: any[] }>('/api/v1/security/neighbors'),
    ])
    observedLeases.value = Array.isArray(leaseResp.leases) ? leaseResp.leases : []
    observedNeighbors.value = [...(Array.isArray(neighResp.arp) ? neighResp.arp : []), ...(Array.isArray(neighResp.ndp) ? neighResp.ndp : [])]
  } catch {
    observedLeases.value = null
    observedNeighbors.value = null
  } finally {
    obsLoading.value = false
  }
}

async function loadConfig() {
  loadErr.value = ''
  try {
    const resp = await apiRequest<{ configured: boolean; config?: BaseConfig }>('/api/v1/config/base')
    if (resp.configured && resp.config) {
      resp.config.objects = resp.config.objects || {}
      resp.config.objects.devices = resp.config.objects.devices || []
      resp.config.objects.device_groups = resp.config.objects.device_groups || {}
      resp.config.objects.time_groups = resp.config.objects.time_groups || []
      cfg.value = resp.config
      pageDirty.setBaseline(cfg.value)
    }
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  }
}

function reloadCurrent() {
  void loadConfig()
  if (props.activeId === 'OBJ-01') void loadObservedTerminals()
}

function openObservedPicker() {
  if (observedLeases.value === null) void loadObservedTerminals()
  obsPickerOpen.value = true
}

function pickObservedDevice(row: { hostname: string; mac: string; ip: string }) {
  obsPickerOpen.value = false
  devEditIdx.value = -1
  const list = cfg.value?.objects?.devices || []
  Object.assign(devDraft, {
    name: row.hostname || `dev-${list.length + 1}`,
    mac: normalizeMAC(row.mac || ''),
    ip: row.ip || '',
    group: '',
    remark: '',
  })
  drawerDirty.startEdit()
  drawerDirty.markDirty()
  devDrawerOpen.value = true
}

function openDeviceDrawer(idx: number) {
  devEditIdx.value = idx
  const list = cfg.value?.objects?.devices || []
  if (idx >= 0 && list[idx]) Object.assign(devDraft, { mac: '', ip: '', group: '', remark: '', ...list[idx] })
  else Object.assign(devDraft, { name: `dev-${list.length + 1}`, mac: '', ip: '', group: '', remark: '' })
  drawerDirty.startEdit()
  devDrawerOpen.value = true
}

function saveDeviceDraft() {
  if (!cfg.value?.objects) return
  const name = devDraft.name.trim()
  if (!name) {
    notifyWarning('请填写终端名称')
    return
  }
  cfg.value.objects.devices = cfg.value.objects.devices || []
  if (cfg.value.objects.devices.some((d, i) => i !== devEditIdx.value && d.name === name)) {
    notifyError('终端名称重复', `已存在同名终端档案「${name}」`)
    return
  }
  const copy: DeviceEntry = {
    name,
    mac: devDraft.mac ? normalizeMAC(devDraft.mac) : undefined,
    ip: (devDraft.ip || '').trim() || undefined,
    group: (devDraft.group || '').trim() || undefined,
    remark: (devDraft.remark || '').trim() || undefined,
  }
  if (devEditIdx.value >= 0) cfg.value.objects.devices[devEditIdx.value] = copy
  else cfg.value.objects.devices.push(copy)
  drawerDirty.endEdit()
  pageDirty.markDirty()
  devDrawerOpen.value = false
  notifySuccess('已写入本地草稿', '请点击右上角「应用」使配置生效')
}

async function deleteDeviceEntry(idx: number, name: string) {
  if (idx < 0 || !cfg.value?.objects?.devices) return
  const groupsUsing = Object.entries(cfg.value.objects.device_groups || {})
    .filter(([, members]) => (members || []).includes(name))
    .map(([g]) => g)
  if (groupsUsing.length) {
    notifyError(`无法删除终端「${name}」`, `仍属于设备组：${groupsUsing.join('、')}，请先从设备组移除。`)
    return
  }
  const ok = await confirmDanger({
    title: '删除终端档案',
    message: `确认删除终端「${name}」吗？删除档案不自动清除 DHCP 租约或既有 ACL。`,
    confirmText: '确认删除',
  })
  if (!ok) return
  cfg.value.objects.devices.splice(idx, 1)
  pageDirty.markDirty()
}

function openDevGroupDrawer(orig: string) {
  devGroupEditOrig.value = orig
  devGroupDraftName.value = orig
  devGroupDraftMembers.value = orig ? [...(cfg.value?.objects?.device_groups?.[orig] || [])] : []
  drawerDirty.startEdit()
  devGroupDrawerOpen.value = true
}

function saveDevGroupDraft() {
  if (!cfg.value?.objects) return
  const name = devGroupDraftName.value.trim()
  if (!name) {
    notifyWarning('请填写设备组名称')
    return
  }
  cfg.value.objects.device_groups = cfg.value.objects.device_groups || {}
  if (devGroupEditOrig.value && devGroupEditOrig.value !== name) {
    delete cfg.value.objects.device_groups[devGroupEditOrig.value]
  }
  cfg.value.objects.device_groups[name] = [...new Set(devGroupDraftMembers.value)]
  drawerDirty.endEdit()
  pageDirty.markDirty()
  devGroupDrawerOpen.value = false
  notifySuccess('设备组已写入草稿', '请点击右上角「应用」使配置生效')
}

async function deleteDevGroup(name: string) {
  if (!cfg.value?.objects?.device_groups) return
  const ok = await confirmDanger({
    title: '删除设备组',
    message: `确认删除设备组「${name}」吗？`,
    confirmText: '确认删除',
  })
  if (!ok) return
  delete cfg.value.objects.device_groups[name]
  pageDirty.markDirty()
}

function openTimeDrawer(idx: number) {
  timeEditIdx.value = idx
  const list = cfg.value?.objects?.time_groups || []
  if (idx >= 0 && list[idx]) {
    Object.assign(timeDraft, { valid_from: '', valid_to: '', remark: '', ...list[idx], days: [...(list[idx].days || [])] })
  } else {
    Object.assign(timeDraft, { name: `tg-${list.length + 1}`, days: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri'], start_time: '22:00', end_time: '06:00', valid_from: '', valid_to: '', remark: '' })
  }
  drawerDirty.startEdit()
  timeDrawerOpen.value = true
}

function saveTimeDraft() {
  if (!cfg.value?.objects) return
  const name = timeDraft.name.trim()
  if (!name) {
    notifyWarning('请填写时间组名称')
    return
  }
  if (timeDraft.start_time === timeDraft.end_time) {
    notifyError('时段无效', '开始与结束时间不可相同，全天请设为 00:00 至 23:59')
    return
  }
  cfg.value.objects.time_groups = cfg.value.objects.time_groups || []
  const copy: TimeGroup = {
    name,
    days: [...timeDraft.days],
    start_time: timeDraft.start_time.trim(),
    end_time: timeDraft.end_time.trim(),
    valid_from: (timeDraft.valid_from || '').trim() || undefined,
    valid_to: (timeDraft.valid_to || '').trim() || undefined,
    remark: (timeDraft.remark || '').trim() || undefined,
  }
  if (timeEditIdx.value >= 0) cfg.value.objects.time_groups[timeEditIdx.value] = copy
  else cfg.value.objects.time_groups.push(copy)
  drawerDirty.endEdit()
  pageDirty.markDirty()
  timeDrawerOpen.value = false
  notifySuccess('已写入本地草稿', '请点击右上角「应用」使配置生效')
}

async function deleteTimeEntry(idx: number, name: string) {
  if (idx < 0 || !cfg.value?.objects?.time_groups) return
  const ok = await confirmDanger({
    title: '删除时间组',
    message: `确认删除时间组「${name}」吗？删除后需点击右上角「应用」方可生效。`,
    confirmText: '确认删除',
  })
  if (!ok) return
  cfg.value.objects.time_groups.splice(idx, 1)
  pageDirty.markDirty()
}

function appendProtocolToken(proto: string) {
  const cur = groupDraftItems.value.trim()
  groupDraftItems.value = cur ? `${cur}\n${proto}` : proto
  drawerDirty.markDirty()
}

function openGroupDrawer(origName: string) {
  const k = currentMapKey.value
  groupEditOrig.value = origName
  groupDraftName.value = origName
  if (origName && cfg.value?.objects && k && cfg.value.objects[k]?.[origName]) {
    groupDraftItems.value = (cfg.value.objects[k]![origName] || []).join('\n')
  } else {
    groupDraftItems.value = ''
  }
  drawerDirty.startEdit()
  groupDrawerOpen.value = true
}

function saveGroupDraft() {
  const k = currentMapKey.value
  const name = groupDraftName.value.trim()
  if (!cfg.value?.objects || !k) return
  if (!name) {
    notifyWarning('请填写分组名称')
    return
  }
  cfg.value.objects[k] = cfg.value.objects[k] || {}
  if (groupEditOrig.value && groupEditOrig.value !== name) {
    const refs = findObjectReferences(cfg.value, k, groupEditOrig.value)
    if (refs.length) {
      notifyError('分组仍被引用', `重命名「${groupEditOrig.value}」前请先更新引用：${refs.join('、')}`)
      return
    }
    delete cfg.value.objects[k]![groupEditOrig.value]
  }
  const { items } = normalizeObjectMembers(k, groupDraftItems.value)
  cfg.value.objects[k]![name] = items
  drawerDirty.endEdit()
  pageDirty.markDirty()
  groupDrawerOpen.value = false
  notifySuccess('已写入本地草稿', '请点击右上角「应用」使配置生效')
}

async function deleteGroupEntry(name: string, refs: string[]) {
  const k = currentMapKey.value
  if (!cfg.value?.objects || !k || !cfg.value.objects[k]) return
  if (refs.length) {
    notifyError(`无法删除分组「${name}」`, `仍被以下规则引用：${refs.join('、')}，请先解除引用。`)
    return
  }
  const ok = await confirmDanger({
    title: '删除对象分组',
    message: `确认删除分组「${name}」吗？`,
    confirmText: '确认删除',
  })
  if (!ok) return
  delete cfg.value.objects[k]![name]
  pageDirty.markDirty()
}

function exportDevices() {
  const payload = { format: 'nexvia-obj-devices-v1', devices: cfg.value?.objects?.devices || [] }
  const url = URL.createObjectURL(new Blob([JSON.stringify(payload, null, 2)], { type: 'application/json' }))
  const a = document.createElement('a')
  a.href = url
  a.download = 'nexvia-devices.json'
  a.click()
  URL.revokeObjectURL(url)
}

function exportCurrentGroups() {
  const k = currentMapKey.value
  if (!k || !cfg.value?.objects) return
  const payload = { format: 'nexvia-obj-groups-v1', kind: k, groups: cfg.value.objects[k] || {} }
  const url = URL.createObjectURL(new Blob([JSON.stringify(payload, null, 2)], { type: 'application/json' }))
  const a = document.createElement('a')
  a.href = url
  a.download = `nexvia-${k}.json`
  a.click()
  URL.revokeObjectURL(url)
}

function openObjImport(kind: 'devices' | 'groups') {
  objImportKind.value = kind
  objImportText.value = ''
  objImportErr.value = ''
  objImportOpen.value = true
}

async function applyObjImport() {
  if (!cfg.value?.objects) return
  objImportErr.value = ''
  try {
    const parsed = JSON.parse(objImportText.value)
    if (objImportKind.value === 'devices') {
      if (parsed.format !== 'nexvia-obj-devices-v1' || !Array.isArray(parsed.devices)) throw new Error('JSON 格式须为 nexvia-obj-devices-v1')
      const existing = new Set((cfg.value.objects.devices || []).map((d) => d.name))
      const add = parsed.devices.filter((d: any) => d?.name && !existing.has(String(d.name).trim()))
      if (!add.length) throw new Error('无可追加的新终端（全部为空或与现有名称冲突）')
      if (!await confirmDanger({ title: '追加终端档案', message: `将追加 ${add.length} 条新终端档案（忽略同名冲突项），保留现有记录。`, confirmText: '确认追加' })) return
      cfg.value.objects.devices = [...(cfg.value.objects.devices || []), ...add]
    } else {
      const k = currentMapKey.value
      if (!k || parsed.format !== 'nexvia-obj-groups-v1' || parsed.kind !== k || typeof parsed.groups !== 'object' || !parsed.groups) {
        throw new Error(`JSON 格式须为 nexvia-obj-groups-v1 且 kind=${k}`)
      }
      cfg.value.objects[k] = cfg.value.objects[k] || {}
      const addEntries = Object.entries(parsed.groups).filter(([name, arr]) => name && Array.isArray(arr) && !cfg.value!.objects![k]![name])
      if (!addEntries.length) throw new Error('无可追加的新分组（全部与现有同名冲突）')
      if (!await confirmDanger({ title: '追加对象分组', message: `将追加 ${addEntries.length} 个新分组（忽略同名冲突项），保留现有记录。`, confirmText: '确认追加' })) return
      for (const [name, arr] of addEntries) {
        cfg.value.objects[k]![name] = normalizeObjectMembers(k, (arr as string[]).join('\n')).items
      }
    }
    pageDirty.markDirty()
    objImportOpen.value = false
    notifySuccess('已追加至草稿', '点击右上角「应用」执行后端校验并生效')
  } catch (e: any) {
    objImportErr.value = e?.message || '解析导入内容失败'
  }
}

async function commitObjects() {
  if (!cfg.value) return
  await submitLock.run('commit-objects', async () => {
    saving.value = true
    try {
      const res = await apiRequest<{ version: number }>('/api/v1/config/base', {
        method: 'POST',
        headers: { 'Idempotency-Key': `ui-obj-${Date.now()}` },
        body: JSON.stringify({ expected_version: cfg.value!.version, config: cfg.value }),
      })
      cfg.value!.version = res.version
      pageDirty.endEdit()
      notifySuccess(`对象配置已应用并生效（v${res.version}）`)
    } catch (e: any) {
      notifyError('应用对象配置失败', `${formatErrorMessage(e)}（原配置未受影响，当前编辑草稿已保留）`)
    } finally {
      saving.value = false
    }
  })
}

watch(
  () => props.activeId,
  () => {
    searchQuery.value = ''
    if (props.activeId === 'OBJ-01') void loadObservedTerminals()
  },
)

onMounted(async () => {
  await loadConfig()
  if (props.activeId === 'OBJ-01') await loadObservedTerminals()
})
</script>

<style scoped>
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
