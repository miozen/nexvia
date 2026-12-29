<template>
  <div class="iplist-mgr">
    <div v-if="loadErr" class="nx-error-box">
      <span>{{ loadErr }}</span>
      <el-button size="small" type="danger" plain @click="reloadAll">重试</el-button>
    </div>

    <div class="nx-pagehead">
      <div>
        <h1>IP 地址库管理</h1>
        <div class="nx-pagehead-sub">
          管理国内双栈、运营商及自定义 IP 地址库，支持完整可编辑主/备 URL、按来源独立出站、单库故障隔离与 3 版去重回滚，与代理规则集完全独立。
        </div>
      </div>
      <div class="nx-pagehead-actions">
        <el-button size="small" :disabled="readonly" @click="openLibDrawer(null)">
          <NxIcon name="plus" :size="14" style="margin-right: 4px" />新增自定义库
        </el-button>
        <el-button size="small" type="primary" :disabled="readonly" :loading="updatingAll" @click="updateAllLibraries">
          整体更新
        </el-button>
        <el-button size="small" :loading="loading" @click="reloadAll">
          <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新
        </el-button>
      </div>
    </div>

    <ResourceSourceCard
      title="一级分流国内双栈地址库"
      description="默认国内库直连下载不依赖代理组件；每个下载来源独立配置直连或代理出站，代理不可用时绝不降级直连。"
      :status-tone="ipCatalog?.active_id ? 'ok' : 'warn'"
      :status-label="ipCatalog?.active_id ? '已生效' : '未导入'"
      :current-version="formatSnapshotVersion(ipCatalog?.active_id)"
      :last-updated="scheduleSummary"
      :outbound-label="outboundLabel(ipCatalog?.outbound_mode)"
      style="margin-bottom: 14px"
    />

    <el-tabs v-model="activeTab" type="border-card">
      <!-- Tab 1: 多库列表与远程更新 -->
      <el-tab-pane label="多库列表与更新" name="libraries">
        <el-table :data="libraries" size="small" border empty-text="暂无地址库">
          <el-table-column label="地址库名称" min-width="175">
            <template #default="{ row }">
              <div style="font-weight: 600">{{ row.name }}</div>
              <div style="font-size: 11px; color: var(--nx-muted)" class="nx-mono">
                {{ row.id }} · {{ kindLabel(row.kind) }} · {{ familyLabel(row.family) }}
              </div>
            </template>
          </el-table-column>
          <el-table-column label="主来源 URL 与出站" min-width="250">
            <template #default="{ row }">
              <div v-if="row.primary_source?.url" style="display: flex; align-items: center; gap: 6px">
                <StatusBadge
                  :tone="row.primary_source.outbound === 'strict_proxy' ? 'warn' : 'info'"
                  :label="outboundLabel(row.primary_source.outbound)"
                />
                <span class="nx-mono url-ellipsis" :title="row.primary_source.url">{{ row.primary_source.url }}</span>
                <el-button link size="small" @click="copyText(row.primary_source.url, '来源 URL')">
                  <NxIcon name="copy" :size="13" />
                </el-button>
              </div>
              <span v-else style="color: var(--nx-muted)">仅本地导入（未设远程 URL）</span>
              <div v-if="(row.backup_sources || []).length > 0" style="font-size: 11px; color: var(--nx-muted); margin-top: 2px">
                已配置 {{ row.backup_sources.length }} 条备用来源
              </div>
            </template>
          </el-table-column>
          <el-table-column label="最近状态" width="130">
            <template #default="{ row }">
              <StatusBadge :tone="libStatusTone(row.last_status)" :label="libStatusLabel(row.last_status)" />
              <div v-if="row.last_updated_utc" style="font-size: 11px; color: var(--nx-muted); margin-top: 3px" class="nx-mono">
                {{ formatLocalDateTime(row.last_updated_utc) }}
              </div>
            </template>
          </el-table-column>
          <el-table-column label="生效版本 / 留存" width="160">
            <template #default="{ row }">
              <div class="nx-mono" style="font-size: 12px">{{ row.active_id || '未导入' }}</div>
              <div style="font-size: 11px; color: var(--nx-muted)">
                留存 {{ (row.versions || []).length }} / 3 版 · {{ row.enabled ? '参与整体更新' : '仅手动' }}
              </div>
            </template>
          </el-table-column>
          <el-table-column label="策略引用位置" min-width="150">
            <template #default="{ row }">
              <div v-if="libraryRefs(row.id).length > 0" style="display: flex; gap: 4px; flex-wrap: wrap">
                <el-tag v-for="refName in libraryRefs(row.id)" :key="refName" size="small" type="info" effect="plain">{{ refName }}</el-tag>
              </div>
              <span v-else style="font-size: 12px; color: var(--nx-muted)">未被策略引用</span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="215" fixed="right">
            <template #default="{ row }">
              <el-button
                size="small"
                link
                type="primary"
                :disabled="readonly || !row.primary_source?.url"
                :loading="updatingId === row.id"
                @click="updateOneLibrary(row)"
              >更新</el-button>
              <el-button size="small" link type="primary" :disabled="readonly" @click="openLibDrawer(row)">配置</el-button>
              <el-button size="small" link @click="openHistoryFor(row.id)">历史</el-button>
              <el-button
                v-if="!row.built_in"
                size="small"
                link
                type="danger"
                :disabled="readonly"
                @click="deleteCustomLib(row)"
              >删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <!-- Tab 2: 本地文件与手动导入 -->
      <el-tab-pane label="本地导入" name="import">
        <el-form label-position="top" size="small" :disabled="readonly" style="max-width: 760px">
          <el-form-item label="目标地址库">
            <el-select v-model="importTargetId" style="width: 300px">
              <el-option label="国内双栈快速导入（兼容模式）" value="__legacy_dual__" />
              <el-option
                v-for="lib in libraries"
                :key="lib.id"
                :label="`${lib.name} (${familyLabel(lib.family)})`"
                :value="lib.id"
              />
            </el-select>
          </el-form-item>
          <el-form-item label="选择本地 CIDR 文本文件（可选，.txt/.list，上限 10 MB）">
            <input type="file" accept=".txt,.list,.cidr,text/plain" :disabled="readonly" @change="onSelectIPFile" />
          </el-form-item>
          <el-form-item label="CIDR 列表（每行一条 IPv4 / IPv6 CIDR，支持 # 注释；校验通过后原子激活）">
            <el-input
              v-model="ipImportRaw"
              type="textarea"
              :rows="7"
              placeholder="1.0.1.0/24&#10;114.114.114.0/24&#10;240e::/20"
            />
          </el-form-item>
          <el-button type="primary" size="small" :loading="saving" @click="importIPList">导入并应用</el-button>
        </el-form>
      </el-tab-pane>

      <!-- Tab 3: 历史版本与回滚 -->
      <el-tab-pane label="历史版本与回滚" name="history">
        <div class="nx-table-toolbar">
          <div class="nx-table-toolbar-left">
            <el-select v-model="historyLibId" size="small" style="width: 280px">
              <el-option label="合并国内双栈主快照（nftables 生效）" value="__merged__" />
              <el-option v-for="lib in libraries" :key="lib.id" :label="`${lib.name} (${lib.id})`" :value="lib.id" />
            </el-select>
          </div>
          <div class="nx-table-toolbar-right">
            <span style="font-size: 12px; color: var(--nx-muted)">每个地址库独立保留最近 3 份有效版本，内容未变化不生成重复版本</span>
          </div>
        </div>

        <el-table :data="historyVersions" size="small" border empty-text="该地址库暂无历史版本快照">
          <el-table-column label="版本 ID" width="215">
            <template #default="{ row }"><span class="nx-mono">{{ row.version_id }}</span></template>
          </el-table-column>
          <el-table-column prop="ipv4_count" label="IPv4 条数" width="95" />
          <el-table-column prop="ipv6_count" label="IPv6 条数" width="95" />
          <el-table-column label="来源 / 出站" width="150">
            <template #default="{ row }">
              <div>{{ sourceLabel(row.source) }}</div>
              <div style="font-size: 11px; color: var(--nx-muted)">{{ outboundLabel(row.outbound) }}</div>
            </template>
          </el-table-column>
          <el-table-column label="本地内容指纹（SHA256）与上游摘要" min-width="230">
            <template #default="{ row }">
              <div style="display: flex; align-items: center; gap: 6px">
                <span class="nx-mono url-ellipsis">{{ row.content_sha256 || row.sha256 || '-' }}</span>
                <el-button
                  v-if="row.content_sha256 || row.sha256"
                  link
                  size="small"
                  @click="copyText(row.content_sha256 || row.sha256, 'SHA256 指纹')"
                >
                  <NxIcon name="copy" :size="13" />
                </el-button>
              </div>
              <div style="margin-top: 3px">
                <StatusBadge
                  v-if="row.upstream_digest_verified"
                  tone="ok"
                  label="上游可信摘要已校验"
                />
                <span v-else style="font-size: 11px; color: var(--nx-muted)">仅本地内容指纹（未配置上游摘要）</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="创建时间" width="165">
            <template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.created_utc) }}</span></template>
          </el-table-column>
          <el-table-column label="操作" width="110" fixed="right">
            <template #default="{ row }">
              <StatusBadge v-if="row.version_id === historyActiveId" tone="ok" label="当前生效" />
              <el-button
                v-else
                size="small"
                link
                type="primary"
                :disabled="readonly"
                @click="rollbackVersion(row.version_id)"
              >回退</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <!-- Tab 4: 自动更新计划与命中查询 -->
      <el-tab-pane label="自动更新与命中查询" name="schedule">
        <div class="obj08-split">
          <el-card shadow="never">
            <template #header>定时自动更新计划（按设备配置时区执行）</template>
            <el-form label-position="top" size="small" :disabled="readonly">
              <el-form-item label="启用定期自动更新">
                <el-switch v-model="schedDraft.enabled" />
              </el-form-item>
              <div style="display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 10px">
                <el-form-item label="更新周期（天）">
                  <el-input-number v-model="schedDraft.interval_days" :min="1" :max="30" style="width: 100%" />
                </el-form-item>
                <el-form-item label="执行星期">
                  <el-select v-model="schedDraft.weekday" style="width: 100%">
                    <el-option :value="1" label="周一" />
                    <el-option :value="2" label="周二" />
                    <el-option :value="3" label="周三" />
                    <el-option :value="4" label="周四" />
                    <el-option :value="5" label="周五" />
                    <el-option :value="6" label="周六" />
                    <el-option :value="0" label="周日" />
                  </el-select>
                </el-form-item>
                <el-form-item label="执行小时（0-23）">
                  <el-input-number v-model="schedDraft.hour" :min="0" :max="23" style="width: 100%" />
                </el-form-item>
              </div>
              <el-form-item label="生效时区（与系统设置一致）">
                <el-input v-model="schedDraft.timezone" placeholder="Asia/Shanghai" />
              </el-form-item>
              <el-button type="primary" size="small" :loading="saving" @click="saveSchedule">保存计划</el-button>
            </el-form>
          </el-card>

          <el-card shadow="never">
            <template #header>本地国内地址库命中查询</template>
            <el-form inline size="small" @submit.prevent="lookupIPInSet">
              <el-form-item label="目标 IP">
                <el-input v-model="lookupTarget" placeholder="1.0.1.1 或 8.8.8.8" style="width: 220px" />
              </el-form-item>
              <el-form-item>
                <el-button type="primary" native-type="submit" :loading="lookupBusy">查询</el-button>
              </el-form-item>
            </el-form>
            <pre v-if="lookupResult" class="mono-box">{{ lookupResult }}</pre>
          </el-card>
        </div>
      </el-tab-pane>
    </el-tabs>

    <!-- 地址库来源配置抽屉 -->
    <el-drawer
      v-model="drawerOpen"
      :title="drawerIsNew ? '新增自定义 IP 地址库' : `配置地址库：${draft.name}`"
      size="min(560px, 100vw)"
      :before-close="beforeCloseDrawer"
    >
      <el-form label-position="top" size="small" :disabled="readonly">
        <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 10px">
          <el-form-item label="地址库标识" required>
            <el-input v-model="draft.id" :disabled="!drawerIsNew" placeholder="如 custom_office" @input="drawerDirty.markDirty()" />
          </el-form-item>
          <el-form-item label="显示名称" required>
            <el-input v-model="draft.name" placeholder="如 办公网白名单" @input="drawerDirty.markDirty()" />
          </el-form-item>
        </div>
        <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 10px">
          <el-form-item label="地址类型" required>
            <el-select v-model="draft.family" :disabled="draft.built_in" style="width: 100%" @change="drawerDirty.markDirty()">
              <el-option value="ipv4" label="仅 IPv4" />
              <el-option value="ipv6" label="仅 IPv6" />
              <el-option value="dual" label="IPv4 + IPv6 双栈" />
            </el-select>
          </el-form-item>
          <el-form-item label="参与整体更新与定时更新">
            <el-switch v-model="draft.enabled" @change="drawerDirty.markDirty()" />
          </el-form-item>
        </div>

        <el-divider content-position="left">主下载源</el-divider>
        <el-form-item label="下载地址">
          <el-input
            v-model="draft.primary_source.url"
            placeholder="https://example.com/list.txt"
            @input="drawerDirty.markDirty()"
          />
        </el-form-item>
        <div style="display: grid; grid-template-columns: 1fr 1fr auto; gap: 8px; align-items: end; margin-bottom: 12px">
          <el-form-item label="下载方式" style="margin-bottom: 0">
            <el-select v-model="draft.primary_source.outbound" style="width: 100%" @change="drawerDirty.markDirty()">
              <el-option value="direct_wan" label="直连" />
              <el-option value="strict_proxy" label="代理" />
            </el-select>
          </el-form-item>
          <el-form-item label="上游可信 SHA256（可选）" style="margin-bottom: 0">
            <el-input v-model="draft.primary_source.expected_sha256" placeholder="留空仅做格式与本地指纹" @input="drawerDirty.markDirty()" />
          </el-form-item>
          <el-button
            size="small"
            :loading="testingKey === 'primary'"
            :disabled="!draft.primary_source.url"
            @click="testSource('primary', draft.primary_source)"
          >测试下载</el-button>
        </div>

        <el-divider content-position="left">
          <span>备用下载源</span>
        </el-divider>
        <div v-for="(bs, idx) in draft.backup_sources" :key="idx" class="backup-box">
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 6px">
            <strong style="font-size: 12px">备用源 {{ idx + 1 }}</strong>
            <el-button size="small" link type="danger" @click="removeBackup(idx)">移除</el-button>
          </div>
          <el-form-item label="下载地址" style="margin-bottom: 8px">
            <el-input v-model="bs.url" placeholder="https://backup.example.com/list.txt" @input="drawerDirty.markDirty()" />
          </el-form-item>
          <div style="display: grid; grid-template-columns: 1fr 1fr auto; gap: 8px; align-items: end">
            <el-form-item label="下载方式" style="margin-bottom: 0">
              <el-select v-model="bs.outbound" style="width: 100%" @change="drawerDirty.markDirty()">
                <el-option value="direct_wan" label="直连" />
                <el-option value="strict_proxy" label="代理" />
              </el-select>
            </el-form-item>
            <el-form-item label="上游 SHA256（可选）" style="margin-bottom: 0">
              <el-input v-model="bs.expected_sha256" placeholder="可选" @input="drawerDirty.markDirty()" />
            </el-form-item>
            <el-button
              size="small"
              :loading="testingKey === `backup-${idx}`"
              :disabled="!bs.url"
              @click="testSource(`backup-${idx}`, bs)"
            >测试下载</el-button>
          </div>
        </div>
        <el-button size="small" plain @click="addBackup">
          <NxIcon name="plus" :size="13" style="margin-right: 4px" />添加备用源
        </el-button>
      </el-form>

      <template #footer>
        <div style="display: flex; justify-content: space-between; width: 100%">
          <div>
            <el-button v-if="draft.built_in && !drawerIsNew" size="small" @click="resetToDefault">恢复默认</el-button>
          </div>
          <div style="display: flex; gap: 8px">
            <el-button @click="closeDrawerWithGuard">取消</el-button>
            <el-button type="primary" :loading="saving" :disabled="readonly" @click="saveLibrary">保存</el-button>
          </div>
        </div>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, createSubmitLock, formatErrorMessage } from './api'
import { copyText, readTextFile, useFormDirty } from './composables'
import { confirmDanger, confirmUnsavedLeave } from './confirm'
import { notifyError, notifyInfo, notifySuccess, notifyWarning } from './notify'
import NxIcon from './NxIcon.vue'
import ResourceSourceCard from './ResourceSourceCard.vue'
import StatusBadge from './StatusBadge.vue'
import { formatLocalDateTime, formatSnapshotVersion } from './time'

interface SourceEntry {
  url: string
  outbound: string
  expected_sha256?: string
}

interface LibraryVersionMeta {
  version_id: string
  source: string
  source_url?: string
  outbound: string
  ipv4_count: number
  ipv6_count: number
  content_sha256?: string
  sha256?: string
  upstream_digest_verified?: boolean
  created_utc: string
}

interface LibraryConfig {
  id: string
  name: string
  kind: string
  family: string
  built_in: boolean
  enabled: boolean
  primary_source: SourceEntry
  backup_sources: SourceEntry[]
  active_id: string
  last_updated_utc?: string
  last_status: string
  last_error?: string
  versions: LibraryVersionMeta[]
}

interface UpdateSchedule {
  enabled: boolean
  interval_days: number
  weekday: number
  hour: number
  minute: number
  timezone: string
  last_auto_run_utc?: string
}

defineProps<{ readonly: boolean }>()

const activeTab = ref('libraries')
const loading = ref(false)
const saving = ref(false)
const updatingAll = ref(false)
const updatingId = ref('')
const testingKey = ref('')
const loadErr = ref('')

const ipCatalog = ref<Record<string, any> | null>(null)
const libraries = ref<LibraryConfig[]>([])
const schedDraft = reactive<UpdateSchedule>({
  enabled: true,
  interval_days: 7,
  weekday: 1,
  hour: 4,
  minute: 0,
  timezone: 'Asia/Shanghai',
})

const importTargetId = ref('__legacy_dual__')
const ipImportRaw = ref('')
const historyLibId = ref('__merged__')
const lookupTarget = ref('1.0.1.1')
const lookupBusy = ref(false)
const lookupResult = ref('')

const drawerOpen = ref(false)
const drawerIsNew = ref(false)
const draft = reactive<LibraryConfig>({
  id: '',
  name: '',
  kind: 'custom',
  family: 'dual',
  built_in: false,
  enabled: true,
  primary_source: { url: '', outbound: 'direct_wan', expected_sha256: '' },
  backup_sources: [],
  active_id: '',
  last_status: 'NEVER',
  versions: [],
})

const submitLock = createSubmitLock()
const drawerDirty = useFormDirty('iplist-lib-drawer')

const weekdayNames = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

const scheduleSummary = computed(() => {
  if (!schedDraft.enabled) return '定时更新已停用'
  const wd = weekdayNames[schedDraft.weekday] || '周一'
  const hh = String(schedDraft.hour).padStart(2, '0')
  return `每 ${schedDraft.interval_days} 天（${wd} ${hh}:00 · ${schedDraft.timezone || 'Asia/Shanghai'}）`
})

const historyVersions = computed<LibraryVersionMeta[]>(() => {
  if (historyLibId.value === '__merged__') {
    return (ipCatalog.value?.versions || []) as LibraryVersionMeta[]
  }
  const lib = libraries.value.find((l) => l.id === historyLibId.value)
  return lib?.versions || []
})

const historyActiveId = computed(() => {
  if (historyLibId.value === '__merged__') return ipCatalog.value?.active_id || ''
  return libraries.value.find((l) => l.id === historyLibId.value)?.active_id || ''
})

function outboundLabel(mode?: string): string {
  if (mode === 'strict_proxy') return '代理'
  if (mode === 'manual_import') return '手动导入'
  return '直连'
}

function sourceLabel(src?: string): string {
  if (src === 'remote_update') return '远程更新'
  if (src === 'file_import') return '文件导入'
  if (src === 'multi_library_sync') return '多库合并同步'
  return '手动导入'
}

function kindLabel(kind?: string): string {
  if (kind === 'domestic') return '内置国内'
  if (kind === 'operator') return '内置运营商'
  return '自定义库'
}

function familyLabel(fam?: string): string {
  if (fam === 'ipv4') return 'IPv4'
  if (fam === 'ipv6') return 'IPv6'
  return '双栈'
}

function libStatusTone(st?: string): 'ok' | 'info' | 'err' | 'neutral' {
  if (st === 'OK') return 'ok'
  if (st === 'UNCHANGED') return 'info'
  if (st === 'FAILED') return 'err'
  return 'neutral'
}

function libStatusLabel(st?: string): string {
  if (st === 'OK') return '更新成功'
  if (st === 'UNCHANGED') return '无变化'
  if (st === 'FAILED') return '更新失败'
  return '未更新'
}

const policyRefConfig = ref<any>(null)

function libraryRefs(libID: string): string[] {
  const pol = policyRefConfig.value?.policy
  if (!pol) return []
  const refs: string[] = []
  const v4Id = pol.level1_v4_list_id || 'cn_ipv4'
  const v6Id = pol.level1_v6_list_id || 'cn_ipv6'
  if (v4Id === libID) refs.push('一级分流 (IPv4)')
  if (v6Id === libID) refs.push('一级分流 (IPv6)')
  for (const lr of pol.line_rules || []) {
    if (lr.dst_ip_list === libID) refs.push(`线路分流「${lr.name}」`)
  }
  for (const cp of pol.custom_paths || []) {
    if (cp.dst_ip_list === libID) refs.push(`自定义分流「${cp.name}」`)
  }
  return refs
}

async function reloadAll() {
  loading.value = true
  loadErr.value = ''
  try {
    const [cat, reg, baseCfg] = await Promise.all([
      apiRequest<Record<string, any>>('/api/v1/objects/iplist'),
      apiRequest<{ schedule: UpdateSchedule; libraries: LibraryConfig[] }>('/api/v1/objects/iplist/libraries'),
      apiRequest<{ configured?: boolean; config?: any }>('/api/v1/config/base').catch(() => null),
    ])
    ipCatalog.value = cat
    libraries.value = reg.libraries || []
    policyRefConfig.value = baseCfg?.config || null
    if (reg.schedule) {
      Object.assign(schedDraft, reg.schedule)
    }
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  } finally {
    loading.value = false
  }
}

function openLibDrawer(lib: LibraryConfig | null) {
  if (!lib) {
    drawerIsNew.value = true
    Object.assign(draft, {
      id: '',
      name: '',
      kind: 'custom',
      family: 'dual',
      built_in: false,
      enabled: true,
      primary_source: { url: '', outbound: 'direct_wan', expected_sha256: '' },
      backup_sources: [],
      active_id: '',
      last_status: 'NEVER',
      versions: [],
    })
  } else {
    drawerIsNew.value = false
    Object.assign(draft, {
      ...lib,
      primary_source: {
        url: lib.primary_source?.url || '',
        outbound: lib.primary_source?.outbound || 'direct_wan',
        expected_sha256: lib.primary_source?.expected_sha256 || '',
      },
      backup_sources: (lib.backup_sources || []).map((b) => ({
        url: b.url || '',
        outbound: b.outbound || 'direct_wan',
        expected_sha256: b.expected_sha256 || '',
      })),
    })
  }
  drawerDirty.startEdit()
  drawerOpen.value = true
}

function addBackup() {
  draft.backup_sources.push({ url: '', outbound: 'direct_wan', expected_sha256: '' })
  drawerDirty.markDirty()
}

function removeBackup(idx: number) {
  draft.backup_sources.splice(idx, 1)
  drawerDirty.markDirty()
}

async function beforeCloseDrawer(done: () => void) {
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

async function closeDrawerWithGuard() {
  if (!drawerDirty.dirty.value) {
    drawerDirty.endEdit()
    drawerOpen.value = false
    return
  }
  if (await confirmUnsavedLeave()) {
    drawerDirty.endEdit()
    drawerOpen.value = false
  }
}

async function testSource(key: string, src: SourceEntry) {
  testingKey.value = key
  try {
    const res = await apiRequest<{ ok: boolean; detail: string; error?: string }>('/api/v1/objects/iplist/libraries/test', {
      method: 'POST',
      body: JSON.stringify({ source: src, family: draft.family }),
    })
    if (res.ok) notifySuccess('来源测试通过', res.detail)
    else notifyError('来源测试失败', res.error || res.detail)
  } catch (e: any) {
    notifyError('来源测试失败', formatErrorMessage(e))
  } finally {
    testingKey.value = ''
  }
}

async function saveLibrary() {
  if (!draft.id.trim() || !draft.name.trim()) {
    notifyWarning('请填写地址库标识和显示名称')
    return
  }
  await submitLock.run('iplist-lib-save', async () => {
    saving.value = true
    try {
      await apiRequest('/api/v1/objects/iplist/libraries/save', {
        method: 'POST',
        body: JSON.stringify(draft),
      })
      drawerDirty.endEdit()
      drawerOpen.value = false
      notifySuccess('地址库配置已保存', draft.name)
      await reloadAll()
    } catch (e: any) {
      notifyError('保存地址库失败', `${formatErrorMessage(e)}（当前表单草稿已保留）`)
    } finally {
      saving.value = false
    }
  })
}

async function resetToDefault() {
  const ok = await confirmDanger({
    title: '恢复内置默认来源',
    message: `确认将「${draft.name}」的下载 URL 与出站策略恢复为系统默认值吗？已保存的历史快照不受影响。`,
    confirmText: '确认恢复默认',
  })
  if (!ok) return
  await submitLock.run('iplist-lib-reset', async () => {
    saving.value = true
    try {
      await apiRequest('/api/v1/objects/iplist/libraries/reset', {
        method: 'POST',
        body: JSON.stringify({ id: draft.id }),
      })
      drawerDirty.endEdit()
      drawerOpen.value = false
      notifySuccess('已恢复默认来源配置', draft.name)
      await reloadAll()
    } catch (e: any) {
      notifyError('恢复默认失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

async function deleteCustomLib(lib: LibraryConfig) {
  const ok = await confirmDanger({
    title: '删除自定义地址库',
    message: `确认删除自定义地址库「${lib.name}」及其全部本地历史版本吗？`,
    confirmText: '确认删除',
  })
  if (!ok) return
  await submitLock.run(`iplist-del-${lib.id}`, async () => {
    try {
      await apiRequest('/api/v1/objects/iplist/libraries/delete', {
        method: 'POST',
        body: JSON.stringify({ id: lib.id }),
      })
      notifySuccess('已删除自定义地址库', lib.name)
      await reloadAll()
    } catch (e: any) {
      notifyError('删除地址库失败', formatErrorMessage(e))
    }
  })
}

async function updateOneLibrary(lib: LibraryConfig) {
  await submitLock.run(`iplist-upd-${lib.id}`, async () => {
    updatingId.value = lib.id
    try {
      const res = await apiRequest<{ status: string; unchanged?: boolean; meta?: LibraryVersionMeta; error?: string }>(
        '/api/v1/objects/iplist/libraries/update',
        { method: 'POST', body: JSON.stringify({ id: lib.id }) },
      )
      if (res.unchanged) {
        notifyInfo(`${lib.name} 内容无变化`, '未生成重复版本，继续保持当前生效快照')
      } else {
        notifySuccess(
          `${lib.name} 更新成功`,
          `版本 ${res.meta?.version_id}（IPv4=${res.meta?.ipv4_count ?? 0}，IPv6=${res.meta?.ipv6_count ?? 0}）`,
        )
      }
      await reloadAll()
    } catch (e: any) {
      notifyError(`更新「${lib.name}」失败`, `${formatErrorMessage(e)}（旧版快照已保留）`)
      await reloadAll()
    } finally {
      updatingId.value = ''
    }
  })
}

async function updateAllLibraries() {
  await submitLock.run('iplist-upd-all', async () => {
    updatingAll.value = true
    try {
      const res = await apiRequest<{ succeeded: number; unchanged: number; failed: number; skipped: number }>(
        '/api/v1/objects/iplist/libraries/update',
        { method: 'POST', body: JSON.stringify({ id: '' }) },
      )
      const detail = `更新成功 ${res.succeeded} 个，无变化 ${res.unchanged} 个，失败 ${res.failed} 个，跳过 ${res.skipped} 个`
      if (res.failed > 0) notifyWarning('整体更新部分失败（单库故障已隔离）', detail)
      else notifySuccess('整体更新完成', detail)
      await reloadAll()
    } catch (e: any) {
      notifyError('整体更新失败', formatErrorMessage(e))
    } finally {
      updatingAll.value = false
    }
  })
}

function openHistoryFor(libId: string) {
  historyLibId.value = libId
  activeTab.value = 'history'
}

async function onSelectIPFile(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  try {
    ipImportRaw.value = await readTextFile(file)
    notifySuccess('已读取本地地址库文件', `${file.name}（${ipImportRaw.value.split('\n').filter(Boolean).length} 行）`)
  } catch (e: any) {
    notifyError('读取文件失败', formatErrorMessage(e))
  } finally {
    input.value = ''
  }
}

async function importIPList() {
  if (!ipImportRaw.value.trim()) {
    notifyWarning('请先输入或导入 CIDR 地址列表')
    return
  }
  await submitLock.run('iplist-import', async () => {
    saving.value = true
    try {
      if (importTargetId.value === '__legacy_dual__') {
        const res = await apiRequest<any>('/api/v1/objects/iplist/import', {
          method: 'POST',
          body: JSON.stringify({ raw: ipImportRaw.value, source: 'web_ui', outbound: 'direct_wan' }),
        })
        ipImportRaw.value = ''
        notifySuccess(
          '国内 IP 地址库已激活',
          `版本 ${res.meta?.version_id}（IPv4=${res.meta?.ipv4_count}，IPv6=${res.meta?.ipv6_count}）`,
        )
      } else {
        const res = await apiRequest<any>('/api/v1/objects/iplist/libraries/import', {
          method: 'POST',
          body: JSON.stringify({ id: importTargetId.value, raw: ipImportRaw.value, source: 'file_import' }),
        })
        ipImportRaw.value = ''
        if (res.unchanged) notifyInfo('内容与当前版本一致', '未生成重复版本')
        else notifySuccess('地址库导入并激活成功', `版本 ${res.meta?.version_id}`)
      }
      await reloadAll()
    } catch (e: any) {
      notifyError('导入 IP 地址库失败', `${formatErrorMessage(e)}（旧版已完整保留，当前输入内容未清空）`)
    } finally {
      saving.value = false
    }
  })
}

async function rollbackVersion(versionId: string) {
  const ok = await confirmDanger({
    title: '回退 IP 地址库版本',
    message: `确认将当前生效地址库回退至版本 ${versionId} 吗？`,
    confirmText: '确认回退',
  })
  if (!ok) return
  await submitLock.run('iplist-rollback', async () => {
    saving.value = true
    try {
      if (historyLibId.value === '__merged__') {
        await apiRequest('/api/v1/objects/iplist/rollback', {
          method: 'POST',
          body: JSON.stringify({ version_id: versionId }),
        })
      } else {
        await apiRequest('/api/v1/objects/iplist/libraries/rollback', {
          method: 'POST',
          body: JSON.stringify({ id: historyLibId.value, version_id: versionId }),
        })
      }
      notifySuccess(`已回退至版本 ${versionId}`)
      await reloadAll()
    } catch (e: any) {
      notifyError('回退 IP 地址库失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

async function saveSchedule() {
  await submitLock.run('iplist-sched', async () => {
    saving.value = true
    try {
      await apiRequest('/api/v1/objects/iplist/schedule', {
        method: 'POST',
        body: JSON.stringify(schedDraft),
      })
      notifySuccess('自动更新计划已保存', scheduleSummary.value)
      await reloadAll()
    } catch (e: any) {
      notifyError('保存更新计划失败', formatErrorMessage(e))
    } finally {
      saving.value = false
    }
  })
}

async function lookupIPInSet() {
  lookupBusy.value = true
  lookupResult.value = ''
  try {
    const res = await apiRequest<any>(`/api/v1/ops/diagnostics/iplookup?ip=${encodeURIComponent(lookupTarget.value.trim())}`)
    lookupResult.value = JSON.stringify(res, null, 2)
  } catch (e: any) {
    const msg = formatErrorMessage(e)
    lookupResult.value = `查询失败：${msg}`
    notifyError('IP 命中查询失败', msg)
  } finally {
    lookupBusy.value = false
  }
}

onMounted(() => {
  void reloadAll()
})
</script>

<style scoped>
.url-ellipsis {
  max-width: 240px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  display: inline-block;
  font-size: 12px;
}

.backup-box {
  border: 1px solid var(--nx-border);
  border-radius: 7px;
  padding: 10px 12px;
  margin-bottom: 10px;
  background: #fafcff;
}

.obj08-split {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 14px;
}

.mono-box {
  background: #0f172a;
  color: #e2e8f0;
  padding: 12px;
  border-radius: 6px;
  min-height: 180px;
  max-height: clamp(260px, calc(100vh - 420px), 640px);
  overflow: auto;
  font-size: 12px;
  line-height: 1.55;
  margin-top: 10px;
}

@media (max-width: 900px) {
  .obj08-split {
    grid-template-columns: 1fr;
  }
}
</style>
