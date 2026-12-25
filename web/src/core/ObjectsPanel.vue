<template>
  <div class="obj-panel">
    <div v-if="loadErr" class="nx-error-box">
      <span>{{ loadErr }}</span>
      <el-button size="small" type="danger" plain @click="reloadCurrent">重试</el-button>
    </div>

    <!-- OBJ-08 多库远程更新与管理（UI-ALIGN-03A） -->
    <IPListManager v-if="activeId === 'OBJ-08'" :readonly="readonly" />

    <!-- OBJ-01 终端及设备组 -->
    <template v-else-if="activeId === 'OBJ-01' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>终端及设备组</h1>
          <div class="nx-pagehead-sub">为局域网设备建立命名档案与分组，供 ACL、线路分流与自定义策略复用。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitObjects">应用</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <div class="nx-table-toolbar">
          <div class="nx-table-toolbar-left">
            <el-button size="small" type="primary" plain :disabled="readonly" @click="openDeviceDrawer(-1)">
              <NxIcon name="plus" :size="14" style="margin-right: 4px" />新增
            </el-button>
          </div>
          <div class="nx-table-toolbar-right">
            <el-input v-model="searchQuery" size="small" clearable placeholder="搜索名称 / IP / MAC / 分组" style="width: 220px" />
            <el-button size="small" @click="loadConfig">刷新</el-button>
          </div>
        </div>
        <el-table :data="devPager.pagedItems.value" size="small" border empty-text="暂无命名终端">
          <el-table-column prop="name" label="终端名称" width="150" />
          <el-table-column label="MAC 地址" width="170"><template #default="{ row }"><span class="nx-mono">{{ row.mac || '-' }}</span></template></el-table-column>
          <el-table-column label="IP 地址" width="150"><template #default="{ row }"><span class="nx-mono">{{ row.ip || '-' }}</span></template></el-table-column>
          <el-table-column prop="group" label="所属设备组" />
          <el-table-column label="操作" width="130" fixed="right">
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
      </el-card>
    </template>

    <!-- OBJ-07 时间组 -->
    <template v-else-if="activeId === 'OBJ-07' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>时间组</h1>
          <div class="nx-pagehead-sub">保存按星期与时间段定义的窗口。当前基础版本尚未将时间组接入规则生效逻辑。</div>
        </div>
        <div class="nx-pagehead-actions">
          <StatusBadge v-if="pageDirty.dirty.value" tone="warn" label="有未保存更改" />
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitObjects">应用</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <div class="nx-table-toolbar">
          <div class="nx-table-toolbar-left">
            <el-button size="small" type="primary" plain :disabled="readonly" @click="openTimeDrawer(-1)">
              <NxIcon name="plus" :size="14" style="margin-right: 4px" />新增
            </el-button>
          </div>
          <div class="nx-table-toolbar-right">
            <el-input v-model="searchQuery" size="small" clearable placeholder="搜索时间组名称" style="width: 200px" />
            <el-button size="small" @click="loadConfig">刷新</el-button>
          </div>
        </div>
        <el-table :data="timePager.pagedItems.value" size="small" border empty-text="暂无时间组">
          <el-table-column prop="name" label="名称" width="160" />
          <el-table-column label="生效时段" width="180"><template #default="{ row }"><span class="nx-mono">{{ row.start_time }} ~ {{ row.end_time }}</span></template></el-table-column>
          <el-table-column label="生效星期"><template #default="{ row }">{{ (row.days || []).join(', ') || '每天' }}</template></el-table-column>
          <el-table-column label="操作" width="130" fixed="right">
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

      <el-card shadow="never">
        <div class="nx-table-toolbar">
          <div class="nx-table-toolbar-left">
            <el-button size="small" type="primary" plain :disabled="readonly" @click="openGroupDrawer('')">
              <NxIcon name="plus" :size="14" style="margin-right: 4px" />新增
            </el-button>
          </div>
          <div class="nx-table-toolbar-right">
            <el-input v-model="searchQuery" size="small" clearable placeholder="搜索分组名称或成员" style="width: 220px" />
            <el-button size="small" @click="loadConfig">刷新</el-button>
          </div>
        </div>
        <el-table :data="groupPager.pagedItems.value" size="small" border empty-text="暂无对象分组">
          <el-table-column prop="name" label="分组名称" width="180" />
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
          <el-table-column label="操作" width="130" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link type="primary" :disabled="readonly" @click="openGroupDrawer(row.name)">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="deleteGroupEntry(row.name)">删除</el-button>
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

    <!-- 终端抽屉 -->
    <el-drawer v-model="devDrawerOpen" :title="devEditIdx < 0 ? '新增终端档案' : '编辑终端档案'" size="min(500px, 100vw)" :before-close="beforeCloseDrawer">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="终端名称" required><el-input v-model="devDraft.name" @input="drawerDirty.markDirty()" /></el-form-item>
        <el-form-item label="MAC 地址"><el-input v-model="devDraft.mac" placeholder="aa:bb:cc:dd:ee:01" @input="drawerDirty.markDirty()" /></el-form-item>
        <el-form-item label="固定 IP"><el-input v-model="devDraft.ip" placeholder="10.10.10.50" @input="drawerDirty.markDirty()" /></el-form-item>
        <el-form-item label="所属设备组"><el-input v-model="devDraft.group" placeholder="trusted" @input="drawerDirty.markDirty()" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="closeDrawerWithGuard(() => (devDrawerOpen = false))">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveDeviceDraft">保存</el-button>
      </template>
    </el-drawer>

    <!-- 时间组抽屉 -->
    <el-drawer v-model="timeDrawerOpen" :title="timeEditIdx < 0 ? '新增时间组' : '编辑时间组'" size="min(500px, 100vw)" :before-close="beforeCloseDrawer">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="时间组名称" required><el-input v-model="timeDraft.name" @input="drawerDirty.markDirty()" /></el-form-item>
        <el-form-item label="开始时间 (HH:MM)" required><el-input v-model="timeDraft.start_time" placeholder="22:00" @input="drawerDirty.markDirty()" /></el-form-item>
        <el-form-item label="结束时间 (HH:MM)" required><el-input v-model="timeDraft.end_time" placeholder="06:00" @input="drawerDirty.markDirty()" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="closeDrawerWithGuard(() => (timeDrawerOpen = false))">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveTimeDraft">保存</el-button>
      </template>
    </el-drawer>

    <!-- 通用分组抽屉 -->
    <el-drawer v-model="groupDrawerOpen" :title="groupEditOrig ? `编辑 ${groupEditOrig}` : `新增${mapTitle}`" size="min(500px, 100vw)" :before-close="beforeCloseDrawer">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="分组名称" required><el-input v-model="groupDraftName" placeholder="例如 trusted" @input="drawerDirty.markDirty()" /></el-form-item>
        <el-form-item label="成员条目（逗号分隔）">
          <el-input v-model="groupDraftItems" type="textarea" :rows="4" :placeholder="mapPlaceholder" @input="drawerDirty.markDirty()" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="closeDrawerWithGuard(() => (groupDrawerOpen = false))">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveGroupDraft">保存</el-button>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest, createSubmitLock, formatErrorMessage } from './api'
import { copyText, useFormDirty, usePagination } from './composables'
import { confirmDanger, confirmUnsavedLeave } from './confirm'
import { notifyError, notifySuccess, notifyWarning } from './notify'
import IPListManager from './IPListManager.vue'
import NxIcon from './NxIcon.vue'
import StatusBadge from './StatusBadge.vue'
import type { BaseConfig, DeviceEntry, TimeGroup } from './types'

const props = defineProps<{ activeId: string; readonly: boolean }>()

const cfg = ref<BaseConfig | null>(null)
const saving = ref(false)
const loadErr = ref('')
const searchQuery = ref('')

const submitLock = createSubmitLock()
const pageDirty = useFormDirty('objects-page')
const drawerDirty = useFormDirty('objects-drawer')

// Drawers
const devDrawerOpen = ref(false)
const devEditIdx = ref(-1)
const devDraft = reactive<DeviceEntry>({ name: '', mac: '', ip: '', group: '' })

const timeDrawerOpen = ref(false)
const timeEditIdx = ref(-1)
const timeDraft = reactive<TimeGroup>({ name: '', days: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri'], start_time: '22:00', end_time: '06:00' })

const groupDrawerOpen = ref(false)
const groupEditOrig = ref('')
const groupDraftName = ref('')
const groupDraftItems = ref('')

function outboundLabel(mode?: string): string {
  if (mode === 'strict_proxy') return '代理出站'
  return '直连 WAN'
}

function sourceLabel(src?: string): string {
  if (!src || src === 'web_ui' || src === 'manual_import') return '手动导入'
  return src
}

const mapSpec: Record<
  string,
  { key: 'ip_groups' | 'mac_groups' | 'domain_groups' | 'port_groups' | 'protocol_groups'; title: string; desc: string; placeholder: string }
> = {
  'OBJ-02': { key: 'ip_groups', title: 'IP 地址组', desc: '管理可复用的 IPv4 / IPv6 地址与网段集合。', placeholder: '10.10.10.100/32, 2001:db8::/64' },
  'OBJ-03': { key: 'mac_groups', title: 'MAC 地址组', desc: '管理局域网终端 MAC 地址集合。', placeholder: 'aa:bb:cc:dd:ee:01, aa:bb:cc:dd:ee:02' },
  'OBJ-04': { key: 'domain_groups', title: '域名组', desc: '管理精确或后缀匹配的域名分组（注意多域名共享 IP 边界）。', placeholder: 'example.com, cn.example.org' },
  'OBJ-05': { key: 'port_groups', title: '端口组', desc: '管理 TCP/UDP 单端口或端口范围集合。', placeholder: '80, 443, 8000-8080' },
  'OBJ-06': { key: 'protocol_groups', title: '标准协议组', desc: '管理标准传输层协议集合（不执行应用层深度包检测）。', placeholder: 'tcp, udp, icmp, 47' },
}

const currentMapKey = computed(() => mapSpec[props.activeId]?.key)
const mapTitle = computed(() => mapSpec[props.activeId]?.title || '')
const mapDesc = computed(() => mapSpec[props.activeId]?.desc || '')
const mapPlaceholder = computed(() => mapSpec[props.activeId]?.placeholder || '')

const filteredDevices = computed(() => {
  const list = cfg.value?.objects?.devices || []
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return list
  return list.filter((d) => [d.name, d.ip, d.mac, d.group].some((v) => String(v || '').toLowerCase().includes(q)))
})
const devPager = usePagination(filteredDevices, 20)

const filteredTimes = computed(() => {
  const list = cfg.value?.objects?.time_groups || []
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return list
  return list.filter((t) => String(t.name || '').toLowerCase().includes(q))
})
const timePager = usePagination(filteredTimes, 20)

const groupRows = computed(() => {
  const k = currentMapKey.value
  if (!cfg.value?.objects || !k) return []
  const m = cfg.value.objects[k] || {}
  const q = searchQuery.value.trim().toLowerCase()
  const rows = Object.entries(m).map(([name, arr]) => ({ name, items: (arr || []).join(', ') }))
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

async function loadConfig() {
  loadErr.value = ''
  try {
    const resp = await apiRequest<{ configured: boolean; config?: BaseConfig }>('/api/v1/config/base')
    if (resp.configured && resp.config) {
      resp.config.objects = resp.config.objects || {}
      resp.config.objects.devices = resp.config.objects.devices || []
      resp.config.objects.time_groups = resp.config.objects.time_groups || []
      cfg.value = resp.config
      pageDirty.clearDirty()
    }
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  }
}

function reloadCurrent() {
  void loadConfig()
}

function openDeviceDrawer(idx: number) {
  devEditIdx.value = idx
  const list = cfg.value?.objects?.devices || []
  if (idx >= 0 && list[idx]) Object.assign(devDraft, { mac: '', ip: '', group: '', ...list[idx] })
  else Object.assign(devDraft, { name: `dev-${list.length + 1}`, mac: '', ip: '', group: '' })
  drawerDirty.startEdit()
  devDrawerOpen.value = true
}

function saveDeviceDraft() {
  if (!cfg.value?.objects) return
  if (!devDraft.name.trim()) {
    notifyWarning('请填写终端名称')
    return
  }
  cfg.value.objects.devices = cfg.value.objects.devices || []
  const copy = { ...devDraft, name: devDraft.name.trim() }
  if (devEditIdx.value >= 0) cfg.value.objects.devices[devEditIdx.value] = copy
  else cfg.value.objects.devices.push(copy)
  drawerDirty.endEdit()
  pageDirty.markDirty()
  devDrawerOpen.value = false
  notifySuccess('已写入本地草稿', '请点击右上角「应用」使配置生效')
}

async function deleteDeviceEntry(idx: number, name: string) {
  if (idx < 0 || !cfg.value?.objects?.devices) return
  const ok = await confirmDanger({
    title: '删除终端档案',
    message: `确认删除终端「${name}」吗？删除后需点击右上角「应用」方可生效。`,
    confirmText: '确认删除',
  })
  if (!ok) return
  cfg.value.objects.devices.splice(idx, 1)
  pageDirty.markDirty()
}

function openTimeDrawer(idx: number) {
  timeEditIdx.value = idx
  const list = cfg.value?.objects?.time_groups || []
  if (idx >= 0 && list[idx]) Object.assign(timeDraft, { ...list[idx], days: [...(list[idx].days || [])] })
  else Object.assign(timeDraft, { name: `tg-${list.length + 1}`, days: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri'], start_time: '22:00', end_time: '06:00' })
  drawerDirty.startEdit()
  timeDrawerOpen.value = true
}

function saveTimeDraft() {
  if (!cfg.value?.objects) return
  if (!timeDraft.name.trim()) {
    notifyWarning('请填写时间组名称')
    return
  }
  cfg.value.objects.time_groups = cfg.value.objects.time_groups || []
  const copy = { ...timeDraft, name: timeDraft.name.trim(), days: [...timeDraft.days] }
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

function openGroupDrawer(origName: string) {
  const k = currentMapKey.value
  groupEditOrig.value = origName
  groupDraftName.value = origName
  if (origName && cfg.value?.objects && k && cfg.value.objects[k]?.[origName]) {
    groupDraftItems.value = (cfg.value.objects[k]![origName] || []).join(', ')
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
    delete cfg.value.objects[k]![groupEditOrig.value]
  }
  cfg.value.objects[k]![name] = groupDraftItems.value.split(',').map((s) => s.trim()).filter(Boolean)
  drawerDirty.endEdit()
  pageDirty.markDirty()
  groupDrawerOpen.value = false
  notifySuccess('已写入本地草稿', '请点击右上角「应用」使配置生效')
}

async function deleteGroupEntry(name: string) {
  const k = currentMapKey.value
  if (!cfg.value?.objects || !k || !cfg.value.objects[k]) return
  const ok = await confirmDanger({
    title: '删除对象分组',
    message: `确认删除分组「${name}」吗？如正被 ACL 或分流规则引用，应用时将被安全拦截。`,
    confirmText: '确认删除',
  })
  if (!ok) return
  delete cfg.value.objects[k]![name]
  pageDirty.markDirty()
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
      // Preserve draft content on save failure (UI-G05 / D86)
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
  },
)

onMounted(async () => {
  await loadConfig()
})
</script>

<style scoped>
.mono-box {
  background: #0f172a;
  color: #e2e8f0;
  padding: 12px;
  border-radius: 6px;
  max-height: 300px;
  overflow: auto;
  font-size: 12px;
  margin-top: 10px;
}
</style>
