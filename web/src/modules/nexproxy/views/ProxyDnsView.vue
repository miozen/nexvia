<template>
  <div class="np-dns-view">
    <el-card shadow="never" class="nx-card">
      <template #header>
        <div class="nx-card-header">
          <div>
            <div class="nx-card-title">代理内部 DNS</div>
            <div class="nx-card-sub">
              仅作用于代理核心内部域名解析，与基础系统 DHCP/DNS 彻底隔离；支持一键对接本机 PaoPaoDNS
            </div>
          </div>
          <div class="nx-actions">
            <el-button size="small" :loading="loading" @click="loadConfig">
              <NxIcon name="refresh" :size="14" /> 刷新
            </el-button>
            <el-button size="small" type="primary" :loading="saving" :disabled="readonly" @click="saveConfig">
              保存配置
            </el-button>
          </div>
        </div>
      </template>

      <el-alert
        type="info"
        :closable="false"
        show-icon
        style="margin-bottom: 16px"
        title="边界说明：修改代理内部 DNS 不会改动基础路由器 dnsmasq/WAN DNS；保存后请在「配置与发布」执行编译并生效。"
      />

      <el-form :model="form" label-width="150px" style="max-width: 720px" :disabled="readonly">
        <el-form-item label="工作模式">
          <el-radio-group v-model="form.mode">
            <el-radio-button value="dedicated">独立代理 DNS（推荐）</el-radio-button>
            <el-radio-button value="profile_reuse">复用 Profile 内置 DNS</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <el-divider content-position="left">直连 / 国内上游</el-divider>

        <el-form-item label="对接本机 PaoPaoDNS">
          <div style="display: flex; align-items: center; gap: 12px; flex-wrap: wrap">
            <el-switch v-model="form.use_paopao_domestic" />
            <el-tag size="small" :type="form.use_paopao_domestic ? 'success' : 'info'">
              {{ form.use_paopao_domestic ? '已启用本机 PaoPaoDNS 直连解析' : '使用自定义国内 DNS' }}
            </el-tag>
          </div>
        </el-form-item>

        <el-form-item v-if="form.use_paopao_domestic" label="PaoPaoDNS 地址">
          <el-input v-model="form.paopao_endpoint" placeholder="127.0.0.1:5353" />
          <div class="nx-field-hint">
            自动编译为 <code>udp://{{ form.paopao_endpoint || '127.0.0.1:5353' }}</code>（经 <code>direct</code> 出站）。
          </div>
        </el-form-item>

        <el-form-item v-else label="国内直连 DNS">
          <el-input v-model="form.domestic_dns" placeholder="223.5.5.5" />
          <div class="nx-field-hint">用于直连域名及节点服务器域名解析（如 <code>223.5.5.5</code>、<code>119.29.29.29</code>）。</div>
        </el-form-item>

        <el-divider content-position="left">代理 / 远端上游与策略</el-divider>

        <el-form-item label="代理远端 DNS">
          <el-input v-model="form.remote_dns" placeholder="https://1.1.1.1/dns-query" />
          <div class="nx-field-hint">经主代理策略组出站解析海外域名，推荐使用 DoH/DoT 防止污染。</div>
        </el-form-item>

        <el-form-item label="IP 解析策略">
          <el-select v-model="form.strategy" style="width: 240px">
            <el-option label="优先 IPv4（prefer_ipv4）" value="prefer_ipv4" />
            <el-option label="优先 IPv6（prefer_ipv6）" value="prefer_ipv6" />
            <el-option label="仅 IPv4（ipv4_only）" value="ipv4_only" />
          </el-select>
        </el-form-item>

        <el-form-item label="FakeIP">
          <div style="display: flex; align-items: center; gap: 12px">
            <el-switch v-model="form.fakeip_enabled" />
            <span class="nx-field-hint" style="margin: 0">
              启用后分配 <code>198.18.0.0/15</code> 与 <code>fc00::/18</code> 虚拟地址以降低 TUN 首包延迟
            </span>
          </div>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { notifyError, notifySuccess } from '../../../core/notify'
import NxIcon from '../../../core/NxIcon.vue'

const props = defineProps<{ role?: string }>()
const readonly = computed(() => props.role === 'readonly')

const loading = ref(false)
const saving = ref(false)

const form = reactive({
  mode: 'dedicated',
  use_paopao_domestic: false,
  paopao_endpoint: '127.0.0.1:5353',
  domestic_dns: '223.5.5.5',
  remote_dns: 'https://1.1.1.1/dns-query',
  fakeip_enabled: false,
  strategy: 'prefer_ipv4',
})

async function loadConfig() {
  loading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/dns')
    if (res) {
      form.mode = res.mode || 'dedicated'
      form.use_paopao_domestic = !!res.use_paopao_domestic
      form.paopao_endpoint = res.paopao_endpoint || '127.0.0.1:5353'
      form.domestic_dns = res.domestic_dns || '223.5.5.5'
      form.remote_dns = res.remote_dns || 'https://1.1.1.1/dns-query'
      form.fakeip_enabled = !!res.fakeip_enabled
      form.strategy = res.strategy || 'prefer_ipv4'
    }
  } catch (e: any) {
    notifyError('读取代理内部 DNS 配置失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function saveConfig() {
  saving.value = true
  try {
    await apiRequest('/api/v1/nexproxy/dns', {
      method: 'POST',
      body: JSON.stringify({ ...form }),
    })
    notifySuccess('代理内部 DNS 配置已保存', '请前往「配置与发布」编译生效')
  } catch (e: any) {
    notifyError('保存代理内部 DNS 配置失败', formatErrorMessage(e))
  } finally {
    saving.value = false
  }
}

onMounted(loadConfig)
</script>

<style scoped>
.nx-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.nx-card-title {
  font-size: 15px;
  font-weight: 600;
}
.nx-card-sub {
  font-size: 12px;
  color: var(--nx-text-muted, #64748b);
  margin-top: 2px;
}
.nx-actions {
  display: flex;
  gap: 8px;
}
.nx-field-hint {
  font-size: 12px;
  color: var(--nx-text-muted, #64748b);
  margin-top: 4px;
  line-height: 1.4;
}
</style>
