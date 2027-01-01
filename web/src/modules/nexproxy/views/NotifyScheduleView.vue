<template>
  <div class="np-notify" v-loading="loading">
    <!-- 异常与更新通知（定时调度已归口至订阅管理与规则集各自页签） -->
    <el-card shadow="never">
      <template #header>
        <div class="np-card-head">
          <div>
            <strong>异常与更新通知</strong>
            <div class="muted">支持 Telegram 通知与通用 Webhook，按指定出站投递，凭据自动脱敏</div>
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

      <el-form :model="notify" label-width="140px" style="max-width: 680px" :disabled="readonly" size="small">
        <el-form-item label="设备名称">
          <el-input v-model="notify.location_name" placeholder="NexProxy" />
        </el-form-item>

        <el-form-item label="通知出站">
          <el-radio-group v-model="notify.outbound_mode" size="small">
            <el-radio-button value="strict_proxy">代理</el-radio-button>
            <el-radio-button value="direct_wan">直连</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <el-form-item label="请求超时（秒）">
          <el-input-number v-model="notify.timeout_sec" :min="5" :max="60" size="small" />
        </el-form-item>

        <el-divider content-position="left">Telegram 通知</el-divider>

        <el-form-item label="启用 Telegram">
          <el-switch v-model="notify.telegram_enabled" />
        </el-form-item>

        <el-form-item label="触发条件">
          <el-radio-group v-model="notify.telegram_mode">
            <el-radio-button value="fail_only">仅失败告警</el-radio-button>
            <el-radio-button value="all">全部结果通知</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <el-form-item label="机器人令牌">
          <div style="display: flex; gap: 8px; width: 100%; align-items: center">
            <el-input
              v-model="notify.telegram_bot_token"
              :placeholder="tokenConfigured ? '已配置（留空保持不变）' : '输入 Telegram Bot Token'"
              style="flex: 1"
            />
            <el-button v-if="tokenConfigured" size="small" plain type="warning" @click="clearBotToken">清除令牌</el-button>
          </div>
        </el-form-item>

        <el-form-item label="会话 ID">
          <el-input v-model="notify.telegram_chat_id" placeholder="例如 123456789" />
        </el-form-item>

        <el-divider content-position="left">Webhook 通知（可选）</el-divider>

        <el-form-item label="启用 Webhook">
          <el-switch v-model="notify.webhook_enabled" />
        </el-form-item>

        <el-form-item label="Webhook 地址">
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
const savingNotify = ref(false)
const testingNotify = ref(false)
const busy = computed(() => savingNotify.value || testingNotify.value)

const tokenConfigured = ref(false)
const pendingClearToken = ref(false)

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
    const nRes = await apiRequest<any>('/api/v1/nexproxy/notify')
    if (nRes) {
      Object.assign(notify, nRes)
      tokenConfigured.value = nRes.telegram_bot_token === '***CONFIGURED***'
      if (tokenConfigured.value) {
        notify.telegram_bot_token = ''
      }
      pendingClearToken.value = false
    }
  } catch (e: any) {
    notifyError('加载通知配置失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

function clearBotToken() {
  notify.telegram_bot_token = ''
  tokenConfigured.value = false
  pendingClearToken.value = true
}

async function saveNotify() {
  savingNotify.value = true
  try {
    const payload = { ...notify }
    if (pendingClearToken.value && !payload.telegram_bot_token) {
      payload.telegram_bot_token = '__CLEAR__'
    } else if (tokenConfigured.value && !payload.telegram_bot_token) {
      payload.telegram_bot_token = '***CONFIGURED***'
    }
    const res = await apiRequest<any>('/api/v1/nexproxy/notify', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    if (res) {
      Object.assign(notify, res)
      tokenConfigured.value = res.telegram_bot_token === '***CONFIGURED***'
      if (tokenConfigured.value) notify.telegram_bot_token = ''
      pendingClearToken.value = false
    }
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
  margin-top: 2px;
}
</style>
