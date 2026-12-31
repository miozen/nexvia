<template>
  <div class="np-panel-settings" v-loading="loading">
    <el-card shadow="never">
      <template #header>
        <div class="np-card-head">
          <div>
            <strong>代理面板与接口设置</strong>
            <div class="muted">默认使用 sing-box 官方 API，同时支持 Clash API 兼容接口与外部控制台；生成配置时自动注入模板</div>
          </div>
          <el-button size="small" type="primary" :disabled="readonly" :loading="saving" @click="saveSettings">
            保存设置
          </el-button>
        </div>
      </template>

      <el-form :model="form" label-width="150px" style="max-width: 680px" :disabled="readonly" size="small">
        <el-divider content-position="left">sing-box API（默认接口）</el-divider>

        <el-form-item label="启用 sing-box API">
          <el-switch v-model="form.singbox_api_enabled" />
        </el-form-item>

        <el-form-item label="监听地址">
          <el-input v-model="form.singbox_api_listen" placeholder="127.0.0.1:20123" />
          <div class="muted">仅允许绑定本机 127.0.0.1 或内网管理 IP，禁止 0.0.0.0</div>
        </el-form-item>

        <el-divider content-position="left">Clash API（兼容接口）</el-divider>

        <el-form-item label="启用 Clash API">
          <el-switch v-model="form.clash_api_enabled" />
        </el-form-item>

        <el-form-item label="监听地址">
          <el-input v-model="form.clash_api_listen" placeholder="127.0.0.1:9090" />
        </el-form-item>

        <el-form-item label="访问密钥">
          <el-input v-model="form.clash_api_secret" type="password" show-password placeholder="可选" />
        </el-form-item>

        <el-form-item label="默认运行模式">
          <el-radio-group v-model="form.default_mode" size="small">
            <el-radio-button value="rule">规则分流</el-radio-button>
            <el-radio-button value="direct">全局直连</el-radio-button>
            <el-radio-button value="global">全局代理</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <el-divider content-position="left">外部控制台（Zashboard）</el-divider>

        <el-form-item label="启用外部控制台">
          <el-switch v-model="form.dashboard_enabled" />
        </el-form-item>

        <el-form-item label="资源包下载地址">
          <el-input v-model="form.dashboard_url" placeholder="https://github.com/Zephyruso/zashboard/..." />
        </el-form-item>
      </el-form>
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
const saving = ref(false)

const form = reactive({
  singbox_api_enabled: true,
  singbox_api_listen: '127.0.0.1:20123',
  clash_api_enabled: true,
  clash_api_listen: '127.0.0.1:9090',
  clash_api_secret: '',
  default_mode: 'rule',
  dashboard_enabled: false,
  dashboard_url: '',
})

async function loadSettings() {
  loading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/core/status')
    const ps = res?.panel_settings || res?.core_settings
    if (ps) Object.assign(form, ps)
  } catch (e: any) {
    notifyError('读取面板设置失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function saveSettings() {
  saving.value = true
  try {
    await apiRequest('/api/v1/nexproxy/core/settings', {
      method: 'POST',
      body: JSON.stringify({ ...form }),
    })
    notifySuccess('已保存面板设置', '请在「运行概览」执行「一键生成并应用」使变更生效')
  } catch (e: any) {
    notifyError('保存面板设置失败', formatErrorMessage(e))
  } finally {
    saving.value = false
  }
}

onMounted(loadSettings)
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
