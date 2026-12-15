<template>
  <div class="obj-panel">
    <el-alert v-if="msg" :title="msg" :type="msgType" :closable="true" @close="msg = ''" style="margin-bottom: 12px" />

    <!-- OBJ-08 国内双栈 IP 地址库（四页签） -->
    <template v-if="activeId === 'OBJ-08'">
      <div class="nx-pagehead">
        <div>
          <h1>国内双栈 IP 地址库</h1>
          <div class="nx-pagehead-sub">管理一级分流使用的国内 IPv4 / IPv6 地址库，最多留存 3 份有效快照，坏数据自动拒绝并保留旧版。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" @click="loadIPList">刷新版本</el-button>
        </div>
      </div>

      <el-tabs v-model="ipTab" type="border-card">
        <el-tab-pane label="生效状态" name="status">
          <div class="nx-kpi-grid" v-if="ipCatalog">
            <div class="nx-kpi-card">
              <div class="nx-kpi-label">当前生效版本</div>
              <div class="nx-kpi-value nx-mono" style="font-size: 15px; padding-top: 4px">{{ ipCatalog.active_id || '未导入' }}</div>
            </div>
            <div class="nx-kpi-card">
              <div class="nx-kpi-label">已保留有效快照</div>
              <div class="nx-kpi-value">{{ (ipCatalog.versions || []).length }} / 3</div>
            </div>
            <div class="nx-kpi-card">
              <div class="nx-kpi-label">默认更新出站</div>
              <div class="nx-kpi-value" style="font-size: 15px; padding-top: 4px">{{ ipCatalog.outbound_mode || 'direct_wan' }}</div>
            </div>
          </div>
        </el-tab-pane>

        <el-tab-pane label="导入与更新" name="import">
          <el-form label-position="top" size="small" :disabled="readonly">
            <el-form-item label="双栈 CIDR 列表（每行一个 IPv4 / IPv6 CIDR，校验通过后原子替换）">
              <el-input v-model="ipImportRaw" type="textarea" :rows="6" placeholder="1.0.1.0/24&#10;114.114.114.0/24&#10;240e::/20" />
            </el-form-item>
            <el-button type="primary" size="small" :loading="saving" @click="importIPList">校验并原子激活新版本</el-button>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="历史版本与回滚" name="history">
          <el-table :data="ipCatalog?.versions || []" size="small" border empty-text="尚未导入任何 IP 地址库快照">
            <el-table-column label="版本 ID" width="210"><template #default="{ row }"><span class="nx-mono">{{ row.version_id }}</span></template></el-table-column>
            <el-table-column prop="ipv4_count" label="IPv4 条数" width="100" />
            <el-table-column prop="ipv6_count" label="IPv6 条数" width="100" />
            <el-table-column prop="source" label="来源" width="110" />
            <el-table-column prop="sha256" label="SHA256" show-overflow-tooltip />
            <el-table-column label="操作" width="120">
              <template #default="{ row }">
                <span class="nx-badge ok" v-if="row.version_id === ipCatalog?.active_id">当前生效</span>
                <el-button v-else size="small" link type="primary" :disabled="readonly" @click="rollbackIPList(row.version_id)">回退至此版</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="地址命中查询" name="lookup">
          <el-form inline size="small" @submit.prevent="lookupIPInSet">
            <el-form-item label="目标 IP (IPv4/IPv6)">
              <el-input v-model="lookupTarget" placeholder="1.0.1.1 或 8.8.8.8" style="width: 240px" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" native-type="submit" :loading="lookupBusy">查询命中</el-button>
            </el-form-item>
          </el-form>
          <pre v-if="lookupResult" class="mono-box">{{ lookupResult }}</pre>
        </el-tab-pane>
      </el-tabs>
    </template>

    <!-- OBJ-01 终端及设备组 -->
    <template v-else-if="activeId === 'OBJ-01' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>终端及设备组</h1>
          <div class="nx-pagehead-sub">为局域网设备建立命名档案与分组，供 ACL、线路分流与自定义策略复用。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" :disabled="readonly" @click="openDeviceDrawer(-1)">＋ 新增终端</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitObjects">保存并应用</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-table :data="cfg.objects?.devices || []" size="small" border empty-text="暂无命名终端">
          <el-table-column prop="name" label="终端名称" width="150" />
          <el-table-column label="MAC 地址" width="170"><template #default="{ row }"><span class="nx-mono">{{ row.mac || '-' }}</span></template></el-table-column>
          <el-table-column label="IP 地址" width="150"><template #default="{ row }"><span class="nx-mono">{{ row.ip || '-' }}</span></template></el-table-column>
          <el-table-column prop="group" label="所属设备组" />
          <el-table-column label="操作" width="130">
            <template #default="{ $index }">
              <el-button size="small" link type="primary" :disabled="readonly" @click="openDeviceDrawer($index)">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="cfg.objects?.devices?.splice($index, 1)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- OBJ-07 时间组 -->
    <template v-else-if="activeId === 'OBJ-07' && cfg">
      <div class="nx-pagehead">
        <div>
          <h1>时间组</h1>
          <div class="nx-pagehead-sub">定义按星期与时间段生效的策略窗口（支持跨午夜；系统时钟不可信时保守维持安全状态）。</div>
        </div>
        <div class="nx-pagehead-actions">
          <el-button size="small" :disabled="readonly" @click="openTimeDrawer(-1)">＋ 新增时间组</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitObjects">保存并应用</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-table :data="cfg.objects?.time_groups || []" size="small" border empty-text="暂无时间组">
          <el-table-column prop="name" label="名称" width="160" />
          <el-table-column label="生效时段" width="180"><template #default="{ row }"><span class="nx-mono">{{ row.start_time }} ~ {{ row.end_time }}</span></template></el-table-column>
          <el-table-column label="生效星期"><template #default="{ row }">{{ (row.days || []).join(', ') || '每天' }}</template></el-table-column>
          <el-table-column label="操作" width="130">
            <template #default="{ $index }">
              <el-button size="small" link type="primary" :disabled="readonly" @click="openTimeDrawer($index)">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="cfg.objects?.time_groups?.splice($index, 1)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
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
          <el-button size="small" :disabled="readonly" @click="openGroupDrawer('')">＋ 新增分组</el-button>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitObjects">保存并应用</el-button>
        </div>
      </div>

      <el-card shadow="never">
        <el-table :data="groupRows" size="small" border empty-text="暂无对象分组">
          <el-table-column prop="name" label="分组名称" width="180" />
          <el-table-column label="成员列表"><template #default="{ row }"><span class="nx-mono">{{ row.items }}</span></template></el-table-column>
          <el-table-column label="操作" width="130">
            <template #default="{ row }">
              <el-button size="small" link type="primary" :disabled="readonly" @click="openGroupDrawer(row.name)">编辑</el-button>
              <el-button size="small" link type="danger" :disabled="readonly" @click="deleteGroupEntry(row.name)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <!-- 终端抽屉 -->
    <el-drawer v-model="devDrawerOpen" :title="devEditIdx < 0 ? '新增终端档案' : '编辑终端档案'" size="400px">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="终端名称"><el-input v-model="devDraft.name" /></el-form-item>
        <el-form-item label="MAC 地址"><el-input v-model="devDraft.mac" placeholder="aa:bb:cc:dd:ee:01" /></el-form-item>
        <el-form-item label="固定 IP"><el-input v-model="devDraft.ip" placeholder="10.10.10.50" /></el-form-item>
        <el-form-item label="所属设备组"><el-input v-model="devDraft.group" placeholder="trusted" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="devDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveDeviceDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- 时间组抽屉 -->
    <el-drawer v-model="timeDrawerOpen" :title="timeEditIdx < 0 ? '新增时间组' : '编辑时间组'" size="400px">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="时间组名称"><el-input v-model="timeDraft.name" /></el-form-item>
        <el-form-item label="开始时间 (HH:MM)"><el-input v-model="timeDraft.start_time" placeholder="22:00" /></el-form-item>
        <el-form-item label="结束时间 (HH:MM)"><el-input v-model="timeDraft.end_time" placeholder="06:00" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="timeDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveTimeDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>

    <!-- 通用分组抽屉 -->
    <el-drawer v-model="groupDrawerOpen" :title="groupEditOrig ? `编辑 ${groupEditOrig}` : `新增${mapTitle}`" size="420px">
      <el-form label-position="top" size="small" :disabled="readonly">
        <el-form-item label="分组名称"><el-input v-model="groupDraftName" placeholder="例如 trusted" /></el-form-item>
        <el-form-item label="成员条目（逗号分隔）">
          <el-input v-model="groupDraftItems" type="textarea" :rows="4" :placeholder="mapPlaceholder" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="groupDrawerOpen = false">取消</el-button>
        <el-button type="primary" :disabled="readonly" @click="saveGroupDraft">确认写入草稿</el-button>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest } from './api'
import type { BaseConfig, DeviceEntry, TimeGroup } from './types'

const props = defineProps<{ activeId: string; readonly: boolean }>()

const cfg = ref<BaseConfig | null>(null)
const ipCatalog = ref<Record<string, any> | null>(null)
const ipTab = ref('status')
const ipImportRaw = ref('')
const lookupTarget = ref('1.0.1.1')
const lookupBusy = ref(false)
const lookupResult = ref('')
const saving = ref(false)
const msg = ref('')
const msgType = ref<'success' | 'error' | 'info'>('info')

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

const groupRows = computed(() => {
  const k = currentMapKey.value
  if (!cfg.value?.objects || !k) return []
  const m = cfg.value.objects[k] || {}
  return Object.entries(m).map(([name, arr]) => ({ name, items: (arr || []).join(', ') }))
})

async function loadConfig() {
  const resp = await apiRequest<{ configured: boolean; config?: BaseConfig }>('/api/v1/config/base')
  if (resp.configured && resp.config) {
    resp.config.objects = resp.config.objects || {}
    resp.config.objects.devices = resp.config.objects.devices || []
    resp.config.objects.time_groups = resp.config.objects.time_groups || []
    cfg.value = resp.config
  }
}

async function loadIPList() {
  ipCatalog.value = await apiRequest<Record<string, any>>('/api/v1/objects/iplist')
}

async function lookupIPInSet() {
  lookupBusy.value = true
  lookupResult.value = ''
  try {
    const res = await apiRequest<any>(`/api/v1/ops/diagnostics/iplookup?ip=${encodeURIComponent(lookupTarget.value.trim())}`)
    lookupResult.value = JSON.stringify(res, null, 2)
  } catch (e: any) {
    lookupResult.value = `查询失败：${e?.message || '未知错误'}`
  } finally {
    lookupBusy.value = false
  }
}

function openDeviceDrawer(idx: number) {
  devEditIdx.value = idx
  const list = cfg.value?.objects?.devices || []
  if (idx >= 0 && list[idx]) Object.assign(devDraft, { mac: '', ip: '', group: '', ...list[idx] })
  else Object.assign(devDraft, { name: `dev-${list.length + 1}`, mac: '', ip: '', group: '' })
  devDrawerOpen.value = true
}

function saveDeviceDraft() {
  if (!cfg.value?.objects) return
  cfg.value.objects.devices = cfg.value.objects.devices || []
  const copy = { ...devDraft }
  if (devEditIdx.value >= 0) cfg.value.objects.devices[devEditIdx.value] = copy
  else cfg.value.objects.devices.push(copy)
  devDrawerOpen.value = false
}

function openTimeDrawer(idx: number) {
  timeEditIdx.value = idx
  const list = cfg.value?.objects?.time_groups || []
  if (idx >= 0 && list[idx]) Object.assign(timeDraft, { ...list[idx], days: [...(list[idx].days || [])] })
  else Object.assign(timeDraft, { name: `tg-${list.length + 1}`, days: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri'], start_time: '22:00', end_time: '06:00' })
  timeDrawerOpen.value = true
}

function saveTimeDraft() {
  if (!cfg.value?.objects) return
  cfg.value.objects.time_groups = cfg.value.objects.time_groups || []
  const copy = { ...timeDraft, days: [...timeDraft.days] }
  if (timeEditIdx.value >= 0) cfg.value.objects.time_groups[timeEditIdx.value] = copy
  else cfg.value.objects.time_groups.push(copy)
  timeDrawerOpen.value = false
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
  groupDrawerOpen.value = true
}

function saveGroupDraft() {
  const k = currentMapKey.value
  const name = groupDraftName.value.trim()
  if (!cfg.value?.objects || !k || !name) return
  cfg.value.objects[k] = cfg.value.objects[k] || {}
  if (groupEditOrig.value && groupEditOrig.value !== name) {
    delete cfg.value.objects[k]![groupEditOrig.value]
  }
  cfg.value.objects[k]![name] = groupDraftItems.value.split(',').map((s) => s.trim()).filter(Boolean)
  groupDrawerOpen.value = false
}

function deleteGroupEntry(name: string) {
  const k = currentMapKey.value
  if (!cfg.value?.objects || !k || !cfg.value.objects[k]) return
  delete cfg.value.objects[k]![name]
}

async function commitObjects() {
  if (!cfg.value) return
  saving.value = true
  try {
    const res = await apiRequest<{ version: number }>('/api/v1/config/base', {
      method: 'POST',
      headers: { 'Idempotency-Key': `ui-obj-${Date.now()}` },
      body: JSON.stringify({ expected_version: cfg.value.version, config: cfg.value }),
    })
    cfg.value.version = res.version
    msgType.value = 'success'
    msg.value = `对象配置已保存并生效（v${res.version}）`
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '保存失败'
  } finally {
    saving.value = false
  }
}

async function importIPList() {
  saving.value = true
  try {
    const res = await apiRequest<any>('/api/v1/objects/iplist/import', {
      method: 'POST',
      body: JSON.stringify({ raw: ipImportRaw.value, source: 'web_ui', outbound: 'direct_wan' }),
    })
    ipImportRaw.value = ''
    await loadIPList()
    msgType.value = 'success'
    msg.value = `国内 IP 地址库导入成功：版本 ${res.meta?.version_id}（IPv4=${res.meta?.ipv4_count}，IPv6=${res.meta?.ipv6_count}）`
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = `导入被拒绝（旧版已保留）：${e?.message || '未知错误'}`
  } finally {
    saving.value = false
  }
}

async function rollbackIPList(versionId: string) {
  saving.value = true
  try {
    await apiRequest('/api/v1/objects/iplist/rollback', {
      method: 'POST',
      body: JSON.stringify({ version_id: versionId }),
    })
    await loadIPList()
    msgType.value = 'success'
    msg.value = `已回退至版本 ${versionId}`
  } catch (e: any) {
    msgType.value = 'error'
    msg.value = e?.message || '回退失败'
  } finally {
    saving.value = false
  }
}

watch(
  () => props.activeId,
  () => {
    if (props.activeId === 'OBJ-08') loadIPList()
  },
)

onMounted(async () => {
  await loadConfig()
  if (props.activeId === 'OBJ-08') await loadIPList()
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
