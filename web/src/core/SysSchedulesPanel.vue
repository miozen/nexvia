<template>
  <div class="sys-sched" v-loading="loading">
    <div class="nx-pagehead">
      <div>
        <h1>计划任务</h1>
        <div class="nx-pagehead-sub">管理系统级定时维护任务（支持单次/每天/每周/每月可视化调度、互斥防重入与断电补跑保护）；独立组件自有任务保持独立仅做只读汇总。</div>
      </div>
      <div class="nx-pagehead-actions">
        <el-button size="small" :loading="loading" @click="loadAll">刷新</el-button>
        <el-button size="small" type="primary" :disabled="readonly" @click="openDrawer()">新增任务</el-button>
      </div>
    </div>

    <el-tabs v-model="activeTab">
      <!-- 页签 1：系统任务 -->
      <el-tab-pane label="系统任务" name="system">
        <el-card shadow="never">
          <el-table :data="tasks" size="small" border empty-text="暂无系统计划任务">
            <el-table-column label="任务名称" min-width="180">
              <template #default="{ row }">
                <div style="display: flex; align-items: center; gap: 6px; flex-wrap: wrap">
                  <strong>{{ row.name }}</strong>
                  <el-tag v-if="row.built_in" size="small" type="info" effect="plain">内置</el-tag>
                  <el-tag v-if="row.disruptive" size="small" type="warning" effect="plain">中断性</el-tag>
                </div>
                <div v-if="row.remark" class="muted" style="margin-top: 2px">{{ row.remark }}</div>
              </template>
            </el-table-column>

            <el-table-column label="执行动作" width="145">
              <template #default="{ row }">
                <span>{{ actionLabel(row.action) }}</span>
                <div v-if="row.target" class="muted nx-mono">目标：{{ row.target }}</div>
              </template>
            </el-table-column>

            <el-table-column label="执行周期" min-width="150">
              <template #default="{ row }">
                <span>{{ cycleSummary(row) }}</span>
              </template>
            </el-table-column>

            <el-table-column label="下次执行" width="145">
              <template #default="{ row }">
                <span class="nx-mono">{{ row.enabled && row.next_run_at ? row.next_run_at : '—' }}</span>
              </template>
            </el-table-column>

            <el-table-column label="上次结果" min-width="150">
              <template #default="{ row }">
                <div v-if="row.last_status" style="display: flex; align-items: center; gap: 6px">
                  <StatusBadge
                    :tone="row.last_status === 'ok' ? 'ok' : row.last_status === 'fail' ? 'err' : 'warn'"
                    :label="statusLabel(row.last_status)"
                  />
                  <span v-if="row.last_run_at" class="muted nx-mono">{{ formatLocalDateTime(row.last_run_at) }}</span>
                </div>
                <span v-else class="muted">尚未执行</span>
              </template>
            </el-table-column>

            <el-table-column label="启用" width="68" align="center">
              <template #default="{ row }">
                <el-switch
                  :model-value="row.enabled"
                  size="small"
                  :disabled="readonly || busyId === row.id"
                  @change="(v: any) => toggleEnabled(row, !!v)"
                />
              </template>
            </el-table-column>

            <el-table-column label="操作" width="170" align="right" fixed="right">
              <template #default="{ row }">
                <el-button size="small" link type="primary" :disabled="readonly || busyId === row.id" @click="runNow(row)">立即执行</el-button>
                <el-button size="small" link :disabled="readonly" @click="openDrawer(row)">编辑</el-button>
                <el-button v-if="!row.built_in" size="small" link type="danger" :disabled="readonly" @click="deleteTask(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-tab-pane>

      <!-- 页签 2：组件任务（只读总览） -->
      <el-tab-pane label="组件任务" name="components">
        <el-card shadow="never">
          <div class="muted" style="margin-bottom: 10px">
            独立组件（如 NexProxy）自有定时任务由组件独立调度，此处仅做只读汇总展示，避免重复触发。
          </div>
          <el-table :data="componentTasks" size="small" border empty-text="当前未检测到已启用独立调度的组件">
            <el-table-column prop="owner" label="所属组件" width="120" />
            <el-table-column prop="name" label="任务名称" min-width="160" />
            <el-table-column label="状态" width="90">
              <template #default="{ row }">
                <StatusBadge :tone="row.enabled ? 'ok' : 'neutral'" :label="row.enabled ? '已启用' : '未启用'" />
              </template>
            </el-table-column>
            <el-table-column prop="schedule" label="执行周期" width="150" />
            <el-table-column prop="last_run" label="最近执行" min-width="200">
              <template #default="{ row }">
                <span class="nx-mono muted">{{ row.last_run || '—' }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="manage_hint" label="管理入口" width="210" />
          </el-table>
        </el-card>
      </el-tab-pane>

      <!-- 页签 3：运行记录 -->
      <el-tab-pane :label="`运行记录 (${history.length})`" name="history">
        <el-card shadow="never">
          <el-table :data="history" size="small" border empty-text="暂无计划任务执行记录">
            <el-table-column prop="task_name" label="任务名称" min-width="160" />
            <el-table-column label="触发方式" width="90" align="center">
              <template #default="{ row }">
                <el-tag size="small" :type="row.trigger === 'manual' ? 'primary' : 'info'" effect="plain">
                  {{ row.trigger === 'manual' ? '手动' : '定时' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="结果" width="90" align="center">
              <template #default="{ row }">
                <StatusBadge
                  :tone="row.status === 'ok' ? 'ok' : row.status === 'fail' ? 'err' : 'warn'"
                  :label="statusLabel(row.status)"
                />
              </template>
            </el-table-column>
            <el-table-column label="执行时间" width="170">
              <template #default="{ row }">
                <span class="nx-mono">{{ formatLocalDateTime(row.started_at) }}</span>
              </template>
            </el-table-column>
            <el-table-column label="耗时" width="90" align="right">
              <template #default="{ row }">
                <span class="nx-mono">{{ row.duration_ms }} ms</span>
              </template>
            </el-table-column>
            <el-table-column prop="message" label="详情" min-width="240" show-overflow-tooltip />
          </el-table>
        </el-card>
      </el-tab-pane>
    </el-tabs>

    <!-- 新增 / 编辑计划任务抽屉（爱快风格可视化周期配置） -->
    <el-drawer
      v-model="drawerOpen"
      :title="draft.id ? '编辑计划任务' : '新增计划任务'"
      size="min(540px, 100vw)"
      destroy-on-close
    >
      <el-form :model="draft" label-position="top" size="small" :disabled="readonly">
        <el-form-item label="任务名称" required>
          <el-input v-model="draft.name" placeholder="例如：每周日凌晨重启 / WAN1 定时重拨" />
        </el-form-item>

        <el-form-item label="执行动作" required>
          <el-select v-model="draft.action" :disabled="draft.built_in" style="width: 100%">
            <el-option label="系统配置自动备份" value="sys.backup" />
            <el-option label="国内 IP 地址库更新" value="obj.iplist_update" />
            <el-option label="指定 WAN 口重拨（中断性）" value="net.wan_redial" />
            <el-option label="重启指定基础服务（中断性）" value="sys.service_restart" />
            <el-option label="整机定时重启（高风险中断性）" value="sys.reboot" />
            <el-option label="整机定时关机（高风险中断性）" value="sys.shutdown" />
          </el-select>
        </el-form-item>

        <el-form-item v-if="draft.action === 'sys.backup'" label="自动备份密钥（留空保留已设置密钥）">
          <el-input v-model="backupPassphrase" type="password" show-password :disabled="role !== 'superadmin'" placeholder="至少 8 个字符" />
        </el-form-item>
        <el-form-item v-if="draft.action === 'net.wan_redial'" label="目标 WAN 接口">
          <el-input v-model="draft.target" placeholder="例如 wan1" />
        </el-form-item>

        <el-form-item v-if="draft.action === 'sys.service_restart'" label="目标基础服务">
          <el-select v-model="draft.target" style="width: 100%">
            <el-option label="DNS / DHCP 服务（dnsmasq）" value="dnsmasq" />
            <el-option label="网络接口管理（systemd-networkd）" value="systemd-networkd" />
          </el-select>
        </el-form-item>

        <el-form-item label="执行周期">
          <el-radio-group v-model="draft.cycle" size="small">
            <el-radio-button value="daily">每天</el-radio-button>
            <el-radio-button value="weekly">每周</el-radio-button>
            <el-radio-button value="monthly">每月</el-radio-button>
            <el-radio-button value="once">单次</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <el-form-item v-if="draft.cycle === 'once'" label="执行日期" required>
          <el-input v-model="draft.date" placeholder="YYYY-MM-DD，例如 2027-01-15" style="max-width: 220px" />
        </el-form-item>

        <el-form-item v-if="draft.cycle === 'weekly'" label="执行星期" required>
          <el-checkbox-group v-model="draft.weekdays">
            <el-checkbox v-for="d in weekdayOpts" :key="d.val" :value="d.val">{{ d.label }}</el-checkbox>
          </el-checkbox-group>
        </el-form-item>

        <el-form-item v-if="draft.cycle === 'monthly'" label="每月日期（1～28 日）">
          <el-input-number v-model="draft.day_of_month" :min="1" :max="28" />
        </el-form-item>

        <el-form-item label="执行时刻（24 小时制 HH:MM）" required>
          <el-input v-model="draft.time_of_day" placeholder="03:00" style="max-width: 140px" class="nx-mono" />
        </el-form-item>

        <el-form-item label="启用状态">
          <el-switch v-model="draft.enabled" active-text="启用此计划任务" />
        </el-form-item>

        <el-form-item label="错过补跑策略">
          <div v-if="isDisruptiveDraft" class="nx-notice-bar warn">
            <span>ⓘ</span>
            <div>中断性维护任务（重启 / 关机 / 重拨 / 重启服务）已强制禁止断电补跑，错过执行时刻自动跳过。</div>
          </div>
          <el-checkbox v-else v-model="draft.allow_catchup">断电或停机错过后恢复时最多补跑一次</el-checkbox>
        </el-form-item>

        <el-form-item label="备注">
          <el-input v-model="draft.remark" placeholder="可选说明" />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="drawerOpen = false">取消</el-button>
        <el-button type="primary" :loading="saving" :disabled="readonly" @click="saveDraft">保存任务</el-button>
      </template>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from './api'
import { confirmDanger } from './confirm'
import { ElMessageBox } from 'element-plus/es/components/message-box/index'
import { notifyError, notifySuccess } from './notify'
import StatusBadge from './StatusBadge.vue'
import { formatLocalDateTime } from './time'

const props = defineProps<{ role: string }>()
const readonly = computed(() => props.role === 'readonly')

const activeTab = ref<'system' | 'components' | 'history'>('system')
const loading = ref(false)
const saving = ref(false)
const busyId = ref('')
const tasks = ref<any[]>([])
const history = ref<any[]>([])
const componentTasks = ref<any[]>([])
const drawerOpen = ref(false)
const backupPassphrase = ref('')

const weekdayOpts = [
  { val: 1, label: '周一' },
  { val: 2, label: '周二' },
  { val: 3, label: '周三' },
  { val: 4, label: '周四' },
  { val: 5, label: '周五' },
  { val: 6, label: '周六' },
  { val: 0, label: '周日' },
]

const draft = reactive({
  id: '',
  name: '',
  action: 'sys.backup',
  target: '',
  built_in: false,
  enabled: false,
  cycle: 'daily',
  date: '',
  weekdays: [0] as number[],
  day_of_month: 1,
  time_of_day: '03:30',
  allow_catchup: false,
  remark: '',
})

const isDisruptiveDraft = computed(() =>
  ['net.wan_redial', 'sys.service_restart', 'sys.reboot', 'sys.shutdown'].includes(draft.action)
)

function actionLabel(a: string): string {
  const m: Record<string, string> = {
    'sys.backup': '系统配置备份',
    'obj.iplist_update': 'IP 地址库更新',
    'net.wan_redial': 'WAN 口重拨',
    'sys.service_restart': '基础服务重启',
    'sys.reboot': '整机重启',
    'sys.shutdown': '整机关机',
  }
  return m[a] || a
}

function statusLabel(s: string): string {
  const m: Record<string, string> = {
    ok: '成功',
    fail: '失败',
    skipped: '已跳过',
    running: '运行中',
    submitted: '请求已提交',
    unknown: '结果待核对',
  }
  return m[s] || s
}

function cycleSummary(t: any): string {
  const tod = t.time_of_day || '00:00'
  if (t.cycle === 'once') return `单次 · ${t.date || '-'} ${tod}`
  if (t.cycle === 'daily') return `每天 · ${tod}`
  if (t.cycle === 'monthly') return `每月 ${t.day_of_month || 1} 日 · ${tod}`
  if (t.cycle === 'weekly') {
    const names = (t.weekdays || []).map((w: number) => weekdayOpts.find((o) => o.val === w)?.label || String(w))
    return `每周 ${names.join('、')} · ${tod}`
  }
  return tod
}

async function loadAll() {
  loading.value = true
  try {
    const [sysRes, npRes] = await Promise.all([
      apiRequest<any>('/api/v1/system/schedules'),
      apiRequest<any>('/api/v1/nexproxy/schedule').catch(() => null),
    ])
    tasks.value = sysRes?.tasks || []
    history.value = sysRes?.history || []

    const comps: any[] = []
    if (npRes?.config) {
      const cfg = npRes.config
      const st = npRes.state || {}
      comps.push({
        owner: 'NexProxy',
        name: '订阅自动刷新',
        enabled: !!cfg.sub_enabled,
        schedule: `每天 ${String(cfg.sub_hour ?? 4).padStart(2, '0')}:00`,
        last_run: st.last_sub_run_at ? `${st.last_sub_run_at} · ${st.last_sub_result || ''}` : '尚未执行',
        manage_hint: '代理服务 → 配置管理 → 订阅管理',
      })
      comps.push({
        owner: 'NexProxy',
        name: '规则集自动更新',
        enabled: !!cfg.ruleset_enabled,
        schedule: `每天 ${String(cfg.ruleset_hour ?? 5).padStart(2, '0')}:00`,
        last_run: st.last_ruleset_run_at ? `${st.last_ruleset_run_at} · ${st.last_ruleset_result || ''}` : '尚未执行',
        manage_hint: '代理服务 → 配置管理 → 规则集',
      })
    }
    componentTasks.value = comps
  } catch (e: any) {
    notifyError('读取计划任务失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

function openDrawer(row?: any) {
  backupPassphrase.value = ''
  if (row) {
    Object.assign(draft, {
      id: row.id || '',
      name: row.name || '',
      action: row.action || 'sys.backup',
      target: row.target || '',
      built_in: !!row.built_in,
      enabled: !!row.enabled,
      cycle: row.cycle || 'daily',
      date: row.date || '',
      weekdays: Array.isArray(row.weekdays) && row.weekdays.length > 0 ? [...row.weekdays] : [0],
      day_of_month: row.day_of_month || 1,
      time_of_day: row.time_of_day || '03:00',
      allow_catchup: !!row.allow_catchup,
      remark: row.remark || '',
    })
  } else {
    Object.assign(draft, {
      id: '',
      name: '',
      action: 'net.wan_redial',
      target: 'wan1',
      built_in: false,
      enabled: false,
      cycle: 'weekly',
      date: new Date().toISOString().slice(0, 10),
      weekdays: [0],
      day_of_month: 1,
      time_of_day: '04:00',
      allow_catchup: false,
      remark: '',
    })
  }
  drawerOpen.value = true
}

function isDisruptiveAction(action: string): boolean {
  return ['net.wan_redial', 'sys.service_restart', 'sys.reboot', 'sys.shutdown'].includes(action)
}

async function authorizeDisruptive(disruptive: boolean): Promise<string | undefined> {
  if (!disruptive) return ''
  if (props.role !== 'superadmin') {
    notifyError('权限不足', '中断性任务需要超级管理员重新认证')
    return undefined
  }
  try {
    const result = await ElMessageBox.prompt('请输入当前管理员密码确认操作', '高风险操作重新认证', {
      inputType: 'password',
      inputValidator: value => !!value || '请输入密码',
      confirmButtonText: '确认',
      cancelButtonText: '取消',
      closeOnClickModal: false,
    })
    return result.value
  } catch {
    return undefined
  }
}

async function saveDraft() {
  const previous = tasks.value.find(row => row.id === draft.id)
  const password = await authorizeDisruptive(isDisruptiveAction(draft.action) || !!previous?.disruptive || !!backupPassphrase.value)
  if (password === undefined) return
  saving.value = true
  try {
    const res = await apiRequest<any>('/api/v1/system/schedules', {
      method: 'POST',
      body: JSON.stringify({ ...draft, reauth_password: password, backup_passphrase: backupPassphrase.value }),
    })
    tasks.value = res?.tasks || tasks.value
    history.value = res?.history || history.value
    drawerOpen.value = false
    backupPassphrase.value = ''
    notifySuccess('计划任务已保存')
  } catch (e: any) {
    notifyError('保存计划任务失败', formatErrorMessage(e))
  } finally {
    saving.value = false
  }
}

async function toggleEnabled(row: any, enabled: boolean) {
  const password = await authorizeDisruptive(!!row.disruptive)
  if (password === undefined) return
  busyId.value = row.id
  try {
    const res = await apiRequest<any>('/api/v1/system/schedules', {
      method: 'POST',
      body: JSON.stringify({ ...row, enabled, reauth_password: password }),
    })
    tasks.value = res?.tasks || tasks.value
    notifySuccess(enabled ? `已启用「${row.name}」` : `已停用「${row.name}」`)
  } catch (e: any) {
    notifyError('切换任务状态失败', formatErrorMessage(e))
  } finally {
    busyId.value = ''
  }
}

async function runNow(row: any) {
  if (row.disruptive) {
    const ok = await confirmDanger({
      title: `确认立即执行：${row.name}`,
      message: `该任务属于中断性操作（${actionLabel(row.action)}），可能会短暂中断网络或导致设备重启。确认立即执行吗？`,
      confirmText: '确认执行',
    })
    if (!ok) return
  }
  const password = await authorizeDisruptive(!!row.disruptive)
  if (password === undefined) return
  busyId.value = row.id
  try {
    const res = await apiRequest<any>('/api/v1/system/schedules/run', {
      method: 'POST',
      body: JSON.stringify({ id: row.id, reauth_password: password }),
    })
    tasks.value = res?.tasks || tasks.value
    history.value = res?.history || history.value
    if (res?.record?.status === 'skipped') {
      notifyError(`「${row.name}」已跳过`, res.record.message || '')
    } else if (res?.record?.status === 'ok' || res?.record?.status === 'submitted') {
      notifySuccess(`「${row.name}」执行结果`, res.record.message || '')
    } else {
      notifyError(`「${row.name}」执行状态异常`, res?.record?.message || '')
    }
  } catch (e: any) {
    notifyError(`执行「${row.name}」失败`, formatErrorMessage(e))
    await loadAll()
  } finally {
    busyId.value = ''
  }
}

async function deleteTask(row: any) {
  const ok = await confirmDanger({
    title: '删除计划任务',
    message: `确认删除计划任务「${row.name}」？`,
    confirmText: '确认删除',
  })
  if (!ok) return
  try {
    const res = await apiRequest<any>('/api/v1/system/schedules/delete', {
      method: 'POST',
      body: JSON.stringify({ id: row.id }),
    })
    tasks.value = res?.tasks || tasks.value
    notifySuccess('计划任务已删除')
  } catch (e: any) {
    notifyError('删除计划任务失败', formatErrorMessage(e))
  }
}

onMounted(loadAll)
</script>

<style scoped>
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
