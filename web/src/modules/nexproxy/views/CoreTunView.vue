<template>
  <div class="np-core-tun" v-loading="loading">
    <!-- 卡片 1：sing-box 核心版本与非硬编码更新源 -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 8px">
            <strong>sing-box 核心与更新来源</strong>
            <StatusBadge :tone="sourceForm.is_default ? 'info' : 'ok'" :label="sourceForm.is_default ? '官方默认源' : '自定义覆盖'" />
          </div>
          <div style="display: flex; gap: 8px">
            <el-button size="small" plain :disabled="!isSuperAdmin || busy" @click="resetSource">恢复官方默认</el-button>
            <el-button size="small" type="primary" :disabled="!isSuperAdmin || busy" :loading="busy" @click="saveSource">保存更新源</el-button>
          </div>
        </div>
      </template>

      <div class="nx-notice-bar" style="margin-bottom: 12px">
        <span>ⓘ</span>
        <div>
          默认预置 SagerNet 官方 Release 接口；若上游地址变更或需切换自建镜像，可直接在此修改并保存，无需改动代码。
        </div>
      </div>

      <el-form label-width="125px" size="small" style="max-width: 760px">
        <el-form-item label="当前核心版本">
          <span class="nx-mono">{{ status?.singbox_version || (status?.singbox_found ? '已安装' : '未检测到 sing-box 二进制') }}</span>
        </el-form-item>
        <el-form-item label="版本通道">
          <el-radio-group v-model="sourceForm.channel" :disabled="!isSuperAdmin" @change="onChannelChanged">
            <el-radio-button value="stable">稳定版（推荐）</el-radio-button>
            <el-radio-button value="beta">测试版</el-radio-button>
            <el-radio-button value="offline">离线包</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="来源类型">
          <el-radio-group v-model="sourceForm.source_type" :disabled="!isSuperAdmin">
            <el-radio-button value="github_release">Release 接口</el-radio-button>
            <el-radio-button value="custom_url">自定义直链</el-radio-button>
            <el-radio-button value="offline">离线包</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <template v-if="sourceForm.source_type === 'github_release'">
          <el-form-item label="Release API 地址">
            <el-input v-model="sourceForm.release_api_url" :disabled="!isSuperAdmin" />
          </el-form-item>
          <el-form-item label="资产匹配规则">
            <el-input v-model="sourceForm.asset_pattern" :disabled="!isSuperAdmin" />
          </el-form-item>
          <el-form-item label="下载加速前缀">
            <el-input v-model="sourceForm.mirror_prefix" :disabled="!isSuperAdmin" clearable placeholder="可选，例如 https://mirror.example.com/" />
          </el-form-item>
        </template>
        <el-form-item v-else-if="sourceForm.source_type === 'custom_url'" label="下载直链 URL">
          <el-input v-model="sourceForm.custom_url" :disabled="!isSuperAdmin" placeholder="https://example.com/sing-box-linux-amd64.tar.gz" />
        </el-form-item>
        <el-form-item label="更新出站">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <el-select v-model="sourceForm.updater_outbound" style="width: 120px" :disabled="!isSuperAdmin">
              <el-option label="直连" value="direct_wan" />
              <el-option label="代理" value="strict_proxy" />
            </el-select>
            <span class="muted">选择「代理」时，代理不可用将报错中止，不会自动降级直连。</span>
          </div>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 卡片 2：TUN 透明代理与 Clash API 控制面 -->
    <el-card shadow="never">
      <template #header>
        <div class="np-card-head">
          <strong>TUN 透明代理与控制面板</strong>
          <el-button size="small" type="primary" :disabled="!isSuperAdmin || busy" :loading="busy" @click="saveSettings">保存核心配置</el-button>
        </div>
      </template>

      <el-form label-width="125px" size="small" style="max-width: 720px">
        <el-form-item label="启用 TUN">
          <el-switch v-model="settingsForm.tun_enabled" :disabled="!isSuperAdmin" />
        </el-form-item>
        <el-form-item label="TUN 接口名">
          <el-input v-model="settingsForm.tun_interface" style="width: 180px" :disabled="!isSuperAdmin" />
        </el-form-item>
        <el-form-item label="TUN 协议栈">
          <el-radio-group v-model="settingsForm.tun_stack" :disabled="!isSuperAdmin">
            <el-radio-button value="mixed">mixed（推荐）</el-radio-button>
            <el-radio-button value="system">system</el-radio-button>
            <el-radio-button value="gvisor">gvisor</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="地址族接管">
          <el-checkbox v-model="settingsForm.tun_ipv4" :disabled="!isSuperAdmin">IPv4</el-checkbox>
          <el-checkbox v-model="settingsForm.tun_ipv6" :disabled="!isSuperAdmin">IPv6</el-checkbox>
          <el-checkbox v-model="settingsForm.strict_route" :disabled="!isSuperAdmin">严格路由</el-checkbox>
        </el-form-item>
        <el-divider />
        <el-form-item label="Clash API 控制面">
          <el-switch v-model="settingsForm.clash_api_enabled" :disabled="!isSuperAdmin" />
        </el-form-item>
        <el-form-item v-if="settingsForm.clash_api_enabled" label="控制面监听地址">
          <el-input v-model="settingsForm.clash_api_listen" style="width: 240px" :disabled="!isSuperAdmin" placeholder="127.0.0.1:9090" />
          <div class="nx-field-hint">仅允许绑定本机回环或局域网管理 IP，严禁使用 0.0.0.0 暴露至公网。</div>
        </el-form-item>
        <el-form-item v-if="settingsForm.clash_api_enabled" label="控制面密钥">
          <el-input v-model="settingsForm.clash_api_secret" type="password" show-password style="width: 280px" :disabled="!isSuperAdmin" placeholder="可选，建议设置访问密钥" />
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { notifyError, notifySuccess } from '../../../core/notify'
import StatusBadge from '../../../core/StatusBadge.vue'
import type { CoreStatusSnapshot } from '../types'

const props = defineProps<{ role?: string }>()
const isSuperAdmin = computed(() => props.role === 'superadmin')

const loading = ref(false)
const busy = ref(false)
const status = ref<CoreStatusSnapshot | null>(null)

const sourceForm = reactive({
  channel: 'stable',
  source_type: 'github_release',
  release_api_url: 'https://api.github.com/repos/SagerNet/sing-box/releases/latest',
  asset_pattern: 'sing-box-*-linux-amd64.tar.gz',
  custom_url: '',
  mirror_prefix: '',
  updater_outbound: 'strict_proxy',
  is_default: true,
})

const settingsForm = reactive({
  tun_enabled: true,
  tun_interface: 'tun0',
  tun_stack: 'mixed',
  tun_ipv4: true,
  tun_ipv6: true,
  strict_route: true,
  clash_api_enabled: true,
  clash_api_listen: '127.0.0.1:9090',
  clash_api_secret: '',
})

function onChannelChanged(val: string | number | boolean | undefined) {
  const ch = String(val || 'stable')
  if (ch === 'offline') {
    sourceForm.source_type = 'offline'
  } else if (sourceForm.is_default) {
    sourceForm.source_type = 'github_release'
    sourceForm.release_api_url =
      ch === 'beta'
        ? 'https://api.github.com/repos/SagerNet/sing-box/releases'
        : 'https://api.github.com/repos/SagerNet/sing-box/releases/latest'
  }
}

async function loadAll() {
  loading.value = true
  try {
    const res = await apiRequest<CoreStatusSnapshot>('/api/v1/nexproxy/core/status')
    status.value = res
    if (res.singbox_source) {
      Object.assign(sourceForm, res.singbox_source)
    }
    if (res.core_settings) {
      Object.assign(settingsForm, res.core_settings)
    }
  } catch (e: any) {
    notifyError('加载核心配置失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function saveSource() {
  busy.value = true
  try {
    await apiRequest('/api/v1/nexproxy/core/source', {
      method: 'POST',
      body: JSON.stringify({ reset: false, source: { ...sourceForm } }),
    })
    notifySuccess('已保存 sing-box 更新来源')
    await loadAll()
  } catch (e: any) {
    notifyError('保存更新来源失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function resetSource() {
  busy.value = true
  try {
    await apiRequest('/api/v1/nexproxy/core/source', {
      method: 'POST',
      body: JSON.stringify({ reset: true, channel: sourceForm.channel }),
    })
    notifySuccess('已恢复 SagerNet 官方默认更新源')
    await loadAll()
  } catch (e: any) {
    notifyError('恢复默认源失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function saveSettings() {
  busy.value = true
  try {
    await apiRequest('/api/v1/nexproxy/core/settings', {
      method: 'POST',
      body: JSON.stringify({ ...settingsForm }),
    })
    notifySuccess('已保存 TUN 与控制面配置')
    await loadAll()
  } catch (e: any) {
    notifyError('保存核心配置失败', formatErrorMessage(e))
  } finally {
    busy.value = false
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
