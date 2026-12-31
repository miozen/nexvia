<template>
  <div class="np-notify-sched" v-loading="loading">
    <!-- 定时调度卡片 -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <div>
            <strong>资源定时调度</strong>
            <div class="muted">按小时自动刷新订阅与同步规则集，采用单任务锁防重入</div>
          </div>
          <div style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-button size="small" :disabled="readonly || busy" :loading="runningTask === 'subscription.refresh'" @click="runNow('subscription.refresh')">
              立即刷新全部订阅
            </el-button>
            <el-button size="small" :disabled="readonly || busy" :loading="runningTask === 'ruleset.sync'" @click="runNow('ruleset.sync')">
              立即同步全部规则集
            </el-button>
            <el-button size="small" type="primary" :disabled="readonly || busy" :loading="savingSched" @click="saveSchedule">
              保存调度
            </el-button>
          </div>
        </div>
      </template>

      <el-form :model="sched" label-width="150px" style="max-width: 680px" :disabled="readonly">
        <el-form-item label="定时刷新订阅">
          <div style="display: flex; align-items: center; gap: 12px; flex-wrap: wrap">
            <el-switch v-model="sched.sub_enabled" />
            <span>每日</span>
            <el-input-number v-model="sched.sub_hour" :min="0" :max="23" size="small" style="width: 100px" />
            <span>点执行</span>
            <el-checkbox v-model="sched.sub_run_on_boot">开机后补执行一次</el-checkbox>
          </div>
        </el-form-item>

        <el-form-item label="定时同步规则集">
          <div style="display: flex; align-items: center; gap: 12px; flex-wrap: wrap">
            <el-switch v-model="sched.ruleset_enabled" />
            <span>每日</span>
            <el-input-number v-model="sched.ruleset_hour" :min="0" :max="23" size="small" style="width: 100px" />
            <span>点执行</span>
          </div>
        </el-form-item>

        <el-form-item label="变更后自动应用">
          <el-switch v-model="sched.auto_apply_on_change" />
          <span class="muted" style="margin-left: 10px">刷新或同步产生新快照时，自动编译并通过校验后原子生效</span>
        </el-form-item>
      </el-form>

      <el-descriptions :column="2" border size="small" style="margin-top: 8px">
        <el-descriptions-item label="最近订阅调度">
          <span class="nx-mono">{{ schedState?.last_sub_run_at || '—' }}</span>
          <span v-if="schedState?.last_sub_result" class="muted"> · {{ schedState.last_sub_result }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="最近规则集调度">
          <span class="nx-mono">{{ schedState?.last_ruleset_run_at || '—' }}</span>
          <span v-if="schedState?.last_ruleset_result" class="muted"> · {{ schedState.last_ruleset_result }}</span>
        </el-descriptions-item>
      </el-descriptions>
    </el-card>

    <!-- 通知告警卡片 -->
    <el-card shadow="never">
      <template #header>
        <div class="np-card-head">
          <div>
            <strong>异常与更新通知</strong>
            <div class="muted">支持 Telegram Bot 与通用 Webhook，严格按指定出站投递，凭据自动掩码脱敏</div>
          </div>
          <div style="display: flex; gap: 8px">
            <el-button size="small" :disabled="readonly || busy" :loading="testingNotify" @click="testNotify">
              发送测试通知
            </el-button>
            <el-button size="small" type="primary" :disabled="readonly || busy" :loading="savingNotify" @click="saveNotify">
              保存通知设置
            </el-button>
          </div>
        </div>
      </template>

      <el-form :model="notify" label-width="150px" style="max-width: 680px" :disabled="readonly">
        <el-form-item label="设备标识名称">
          <el-input v-model="notify.location_name" placeholder="NexProxy" />
        </el-form-item>

        <el-form-item label="通知出站策略">
          <el-radio-group v-model="notify.outbound_mode">
            <el-radio-button value="strict_proxy">经代理出站（推荐）</el-radio-button>
            <el-radio-button value="direct_wan">基础 WAN 直连</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <el-form-item label="请求超时（秒）">
          <el-input-number v-model="notify.timeout_sec" :min="5" :max="60" size="small" />
        </el-form-item>

        <el-divider content-position="left">Telegram Bot</el-divider>

        <el-form-item label="启用 Telegram">
          <el-switch v-model="notify.telegram_enabled" />
        </el-form-item>

        <el-form-item label="触发模式">
          <el-radio-group v-model="notify.telegram_mode">
            <el-radio-button value="fail_only">仅失败告警</el-radio-button>
            <el-radio-button value="all">全部结果通知</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <el-form-item label="Bot Token">
          <el-input v-model="notify.telegram_bot_token" placeholder="留空或保持 ***CONFIGURED*** 不修改；输入 __CLEAR__ 清除" />
        </el-form-item>

        <el-form-item label="Chat ID">
          <el-input v-model="notify.telegram_chat_id" placeholder="例如 123456789" />
        </el-form-item>

        <el-divider content-position="left">Webhook（可选）</el-divider>

        <el-form-item label="启用 Webhook">
          <el-switch v-model="notify.webhook_enabled" />
        </el-form-item>

        <el-form-item label="Webhook URL">
          <el-input v-model="notify.webhook_url" placeholder="https://..." />
        </el-form-item>
      </el-form>

      <div v-if="notify.last_attempt_at" class="nx-notice-bar" style="margin-top: 8px">
        <span>ⓘ</span>
        <div>
          最近投递时间：<span class="nx-mono">{{ notify.last_attempt_at }}</span> · 结果：
          <strong>{{ notify.last_sent ? '已送达' : '失败' }}</strong>
          <span v-if="notify.last_reason">（{{ notify.last_reason }}）</span>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { notifyError, notifySuccess } from '../../../core/notify'

const props = defineProps<{ role?: string }>()
const readonly = computed(() => props.role === 'readonly')

const loading = ref(false)
const savingSched = ref(false)
const savingNotify = ref(false)
const testingNotify = ref(false)
const runningTask = ref('')
const busy = computed(() => savingSched.value || savingNotify.value || testingNotify.value || !!runningTask.value)

const sched = reactive({
  sub_enabled: false,
  sub_hour: 4,
  sub_run_on_boot: false,
  ruleset_enabled: false,
  ruleset_hour: 5,
  auto_apply_on_change: false,
})
const schedState = ref<any>(null)

const notify = reactive({
  telegram_enabled: false,
  telegram_mode: 'fail_only',
  telegram_bot_token: '',
  telegram_chat_id: '',
  location_name: 'NexProxy',
  outbound_mode: 'strict_proxy',
  timeout_sec: 15,
  webhook_enabled: false,
  webhook_url: '',
  last_attempt_at: '',
  last_sent: false,
  last_reason: '',
})

async function loadAll() {
  loading.value = true
  try {
    const [sRes, nRes] = await Promise.all([
      apiRequest<any>('/api/v1/nexproxy/schedule'),
      apiRequest<any>('/api/v1/nexproxy/notify'),
    ])
    if (sRes?.config) Object.assign(sched, sRes.config)
    schedState.value = sRes?.state || null
    if (nRes) Object.assign(notify, nRes)
  } catch (e: any) {
    notifyError('加载调度与通知配置失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function saveSchedule() {
  savingSched.value = true
  try {
    await apiRequest('/api/v1/nexproxy/schedule', { method: 'POST', body: JSON.stringify({ ...sched }) })
    notifySuccess('已保存定时调度设置')
    await loadAll()
  } catch (e: any) {
    notifyError('保存调度失败', formatErrorMessage(e))
  } finally {
    savingSched.value = false
  }
}

async function runNow(taskType: string) {
  runningTask.value = taskType
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/schedule/run', {
      method: 'POST',
      body: JSON.stringify({ task_type: taskType }),
    })
    schedState.value = res?.state || schedState.value
    notifySuccess('任务执行完成', res?.summary || '')
  } catch (e: any) {
    notifyError('执行任务失败', formatErrorMessage(e))
  } finally {
    runningTask.value = ''
  }
}

async function saveNotify() {
  savingNotify.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/notify', { method: 'POST', body: JSON.stringify({ ...notify }) })
    if (res) Object.assign(notify, res)
    notifySuccess('已保存通知设置')
  } catch (e: any) {
    notifyError('保存通知设置失败', formatErrorMessage(e))
  } finally {
    savingNotify.value = false
  }
}

async function testNotify() {
  testingNotify.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/notify/test', { method: 'POST', body: '{}' })
    if (res?.sent) {
      notifySuccess('测试通知已送达')
    } else {
      notifyError('测试通知未送达', res?.reason || '')
    }
    await loadAll()
  } catch (e: any) {
    notifyError('发送测试通知失败', formatErrorMessage(e))
  } finally {
    testingNotify.value = false
  }
}

onMounted(loadAll)
</script>

<style scoped>
.np-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
