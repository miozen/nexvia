<template>
  <div class="obj-panel">
    <el-alert v-if="msg" :title="msg" :type="msgType" :closable="true" @close="msg = ''" style="margin-bottom: 12px" />

    <!-- OBJ-08 国内双栈 IP 地址库 -->
    <el-card v-if="activeId === 'OBJ-08'" shadow="never">
      <template #header>
        <div class="card-head">
          <span>OBJ-08 · 国内双栈 IP 地址库（3 份有效版本留存 · 原子替换与失败保旧）</span>
          <el-button size="small" @click="loadIPList">刷新版本</el-button>
        </div>
      </template>
      <el-descriptions :column="3" border size="small" style="margin-bottom: 14px" v-if="ipCatalog">
        <el-descriptions-item label="当前生效版本">{{ ipCatalog.active_id || '未导入' }}</el-descriptions-item>
        <el-descriptions-item label="已保留有效版本数">{{ (ipCatalog.versions || []).length }} / 3</el-descriptions-item>
        <el-descriptions-item label="默认更新出站">{{ ipCatalog.outbound_mode || 'direct_wan' }}</el-descriptions-item>
      </el-descriptions>
      <el-form label-position="top" size="small" :disabled="readonly" style="margin-bottom: 16px">
        <el-form-item label="导入/更新双栈 CIDR 列表（每行一个 IPv4/IPv6 CIDR，坏数据自动拒绝并保留旧版）">
          <el-input v-model="ipImportRaw" type="textarea" :rows="4" placeholder="1.0.1.0/24&#10;114.114.114.0/24&#10;240e::/20" />
        </el-form-item>
        <el-button type="primary" size="small" :loading="saving" @click="importIPList">校验并原子激活新版本</el-button>
      </el-form>
      <el-table :data="ipCatalog?.versions || []" size="small" border empty-text="尚未导入任何 IP 地址库快照">
        <el-table-column prop="version_id" label="版本 ID" width="220" />
        <el-table-column prop="ipv4_count" label="IPv4 条数" width="100" />
        <el-table-column prop="ipv6_count" label="IPv6 条数" width="100" />
        <el-table-column prop="source" label="来源" width="130" />
        <el-table-column prop="sha256" label="SHA256" show-overflow-tooltip />
        <el-table-column label="操作" width="120">
          <template #default="{ row }">
            <el-tag size="small" type="success" v-if="row.version_id === ipCatalog?.active_id">当前生效</el-tag>
            <el-button v-else size="small" :disabled="readonly" @click="rollbackIPList(row.version_id)">回退至此版</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- OBJ-01 终端及设备组 -->
    <el-card v-else-if="activeId === 'OBJ-01' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>OBJ-01 · 终端及设备组</span>
          <div class="actions">
            <el-button size="small" :disabled="readonly" @click="addDevice">新增终端</el-button>
            <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitObjects">保存</el-button>
          </div>
        </div>
      </template>
      <el-table :data="cfg.objects?.devices || []" size="small" border empty-text="暂无命名终端">
        <el-table-column label="名称"><template #default="{ row }"><el-input size="small" v-model="row.name" :disabled="readonly" /></template></el-table-column>
        <el-table-column label="MAC"><template #default="{ row }"><el-input size="small" v-model="row.mac" :disabled="readonly" /></template></el-table-column>
        <el-table-column label="IP"><template #default="{ row }"><el-input size="small" v-model="row.ip" :disabled="readonly" /></template></el-table-column>
        <el-table-column label="设备组"><template #default="{ row }"><el-input size="small" v-model="row.group" :disabled="readonly" /></template></el-table-column>
        <el-table-column width="70" label="操作"><template #default="{ $index }"><el-button size="small" type="danger" plain :disabled="readonly" @click="cfg.objects?.devices?.splice($index, 1)">删</el-button></template></el-table-column>
      </el-table>
    </el-card>

    <!-- OBJ-07 时间组 -->
    <el-card v-else-if="activeId === 'OBJ-07' && cfg" shadow="never">
      <template #header>
        <div class="card-head">
          <span>OBJ-07 · 时间组（支持跨午夜，时钟不可信时保守维持安全状态）</span>
          <div class="actions">
            <el-button size="small" :disabled="readonly" @click="addTimeGroup">新增时间组</el-button>
            <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitObjects">保存</el-button>
          </div>
        </div>
      </template>
      <el-table :data="cfg.objects?.time_groups || []" size="small" border empty-text="暂无时间组">
        <el-table-column label="名称"><template #default="{ row }"><el-input size="small" v-model="row.name" :disabled="readonly" /></template></el-table-column>
        <el-table-column label="开始 (HH:MM)" width="130"><template #default="{ row }"><el-input size="small" v-model="row.start_time" :disabled="readonly" placeholder="22:00" /></template></el-table-column>
        <el-table-column label="结束 (HH:MM)" width="130"><template #default="{ row }"><el-input size="small" v-model="row.end_time" :disabled="readonly" placeholder="06:00" /></template></el-table-column>
        <el-table-column width="70" label="操作"><template #default="{ $index }"><el-button size="small" type="danger" plain :disabled="readonly" @click="cfg.objects?.time_groups?.splice($index, 1)">删</el-button></template></el-table-column>
      </el-table>
    </el-card>

    <!-- OBJ-02 / 03 / 04 / 05 / 06 通用键值对分组管理 -->
    <el-card v-else-if="cfg && currentMapKey" shadow="never">
      <template #header>
        <div class="card-head">
          <span>{{ activeId }} · {{ mapLabel }}</span>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="commitObjects">保存</el-button>
        </div>
      </template>
      <el-form :inline="true" size="small" :disabled="readonly" style="margin-bottom: 12px">
        <el-form-item label="分组名"><el-input v-model="newGroupName" placeholder="例如 trusted" /></el-form-item>
        <el-form-item label="成员（逗号分隔）"><el-input v-model="newGroupItems" :placeholder="mapPlaceholder" style="width: 320px" /></el-form-item>
        <el-form-item><el-button @click="addGroupEntry">添加/更新分组</el-button></el-form-item>
      </el-form>
      <el-table :data="groupRows" size="small" border empty-text="暂无分组">
        <el-table-column prop="name" label="分组名" width="180" />
        <el-table-column prop="items" label="成员列表" />
        <el-table-column width="80" label="操作">
          <template #default="{ row }">
            <el-button size="small" type="danger" plain :disabled="readonly" @click="deleteGroupEntry(row.name)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { apiRequest } from './api'
import type { BaseConfig } from './types'

const props = defineProps<{ activeId: string; readonly: boolean }>()

const cfg = ref<BaseConfig | null>(null)
const ipCatalog = ref<Record<string, any> | null>(null)
const ipImportRaw = ref('')
const newGroupName = ref('')
const newGroupItems = ref('')
const saving = ref(false)
const msg = ref('')
const msgType = ref<'success' | 'error' | 'info'>('info')

const mapSpec: Record<string, { key: 'ip_groups' | 'mac_groups' | 'domain_groups' | 'port_groups' | 'protocol_groups'; label: string; placeholder: string }> = {
  'OBJ-02': { key: 'ip_groups', label: 'IP 地址组（双栈 IP/CIDR）', placeholder: '10.10.10.100/32, 2001:db8::/64' },
  'OBJ-03': { key: 'mac_groups', label: 'MAC 地址组', placeholder: 'aa:bb:cc:dd:ee:01, aa:bb:cc:dd:ee:02' },
  'OBJ-04': { key: 'domain_groups', label: '域名组（精确/后缀，注意共享 IP 边界）', placeholder: 'example.com, cn.example.org' },
  'OBJ-05': { key: 'port_groups', label: '端口组（单端口或范围）', placeholder: '80, 443, 8000-8080' },
  'OBJ-06': { key: 'protocol_groups', label: '标准 L4 协议组（不做 DPI）', placeholder: 'tcp, udp, icmp, 47' },
}

const currentMapKey = computed(() => mapSpec[props.activeId]?.key)
const mapLabel = computed(() => mapSpec[props.activeId]?.label || '')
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

function addDevice() {
  cfg.value?.objects?.devices?.push({ name: `dev-${(cfg.value.objects.devices?.length || 0) + 1}`, mac: '', ip: '', group: '' })
}
function addTimeGroup() {
  cfg.value?.objects?.time_groups?.push({ name: `tg-${(cfg.value.objects.time_groups?.length || 0) + 1}`, days: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri'], start_time: '22:00', end_time: '06:00' })
}
function addGroupEntry() {
  const k = currentMapKey.value
  if (!cfg.value?.objects || !k || !newGroupName.value.trim()) return
  cfg.value.objects[k] = cfg.value.objects[k] || {}
  cfg.value.objects[k]![newGroupName.value.trim()] = newGroupItems.value.split(',').map((s) => s.trim()).filter(Boolean)
  newGroupName.value = ''
  newGroupItems.value = ''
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
    msg.value = `OBJ-08 导入成功：版本 ${res.meta?.version_id}（v4=${res.meta?.ipv4_count}, v6=${res.meta?.ipv6_count}）`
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

watch(() => props.activeId, () => {
  if (props.activeId === 'OBJ-08') loadIPList()
})

onMounted(async () => {
  await loadConfig()
  if (props.activeId === 'OBJ-08') await loadIPList()
})
</script>

<style scoped>
.card-head { display: flex; justify-content: space-between; align-items: center; gap: 8px; }
.actions { display: flex; gap: 8px; }
</style>
