<template>
  <el-card shadow="never" v-loading="loading">
    <template #header>
      <div class="bar">
        <strong>{{ activeId }} · {{ titles[activeId] }}</strong>
        <el-button size="small" @click="load">刷新真实探测状态</el-button>
      </div>
    </template>

    <el-alert v-if="err" :title="err" type="error" :closable="false" style="margin-bottom: 12px" />
    <el-alert v-if="ok" :title="ok" type="success" :closable="false" style="margin-bottom: 12px" />

    <!-- SYS-03: 组件管理中心 -->
    <div v-if="activeId === 'SYS-03'">
      <el-alert
        type="info"
        :closable="false"
        style="margin-bottom: 12px"
        title="独立可选组件边界：基础 ISO 默认零安装可选组件；所有组件独立管理包/数据/双出站，安装前执行 J4125 16GB 磁盘余量校验（>=1024 MiB）并自动清理临时缓存。"
      />
      <el-table :data="components" size="small" border>
        <el-table-column prop="id" label="组件 ID" width="110" />
        <el-table-column prop="display_name" label="组件名称" min-width="190" />
        <el-table-column label="实探状态" width="130">
          <template #default="{ row }">
            <el-tag :type="row.state === 'RUNNING' ? 'success' : row.installed ? 'warning' : 'info'">
              {{ row.state }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="version" label="已装版本" width="110" />
        <el-table-column prop="loopback_bind" label="本地绑定" width="160" />
        <el-table-column label="运行/更新出站" width="170">
          <template #default="{ row }">
            {{ row.runtime_outbound?.mode || 'direct_wan' }} / {{ row.updater_outbound?.mode || 'direct_wan' }}
          </template>
        </el-table-column>
        <el-table-column prop="probe_detail" label="实探详情" min-width="150" />
        <el-table-column label="操作（超管）" width="160">
          <template #default="{ row }">
            <el-button v-if="!row.installed" size="small" type="primary" :disabled="!isSuperAdmin" @click="installComp(row.id)">本地仓安装</el-button>
            <el-button v-else size="small" type="danger" :disabled="!isSuperAdmin" @click="uninstallComp(row.id)">卸载</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- Single component configuration pages: SYS-04 (docker), DNS-02 (paopaodns), EXT-01 (substore), EXT-02 (cloudflared), EXT-03 (ddns) -->
    <div v-else-if="currentComp">
      <el-descriptions :column="2" border size="small" style="margin-bottom: 14px">
        <el-descriptions-item label="组件">{{ currentComp.display_name }}</el-descriptions-item>
        <el-descriptions-item label="实探状态">
          <el-tag :type="currentComp.state === 'RUNNING' ? 'success' : 'info'">{{ currentComp.state }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="许可证">{{ currentComp.license }}</el-descriptions-item>
        <el-descriptions-item label="本地回环端点">{{ currentComp.loopback_bind || '无监听端口' }}</el-descriptions-item>
      </el-descriptions>

      <el-alert
        v-if="currentComp.cgnat_warning"
        type="warning"
        :closable="false"
        style="margin-bottom: 12px"
        title="检测到 WAN IP 属于 RFC 6598 CGNAT 网段 (100.64.0.0/10)，IPv4 DDNS 外部直连可能不可达，建议优先使用 IPv6 或 cloudflared 隧道。"
      />

      <el-form label-width="180px" style="max-width: 620px">
        <el-form-item label="运行期出站 (POL-05)">
          <el-select v-model="form.runtimeMode" :disabled="!isSuperAdmin">
            <el-option label="直连 WAN (direct_wan)" value="direct_wan" />
            <el-option label="严格代理 (strict_proxy)" value="strict_proxy" />
          </el-select>
        </el-form-item>
        <el-form-item label="安装与更新出站 (POL-05)">
          <el-select v-model="form.updaterMode" :disabled="!isSuperAdmin">
            <el-option label="直连 WAN (direct_wan)" value="direct_wan" />
            <el-option label="严格代理 (strict_proxy)" value="strict_proxy" />
          </el-select>
        </el-form-item>

        <!-- SYS-04 Docker -->
        <template v-if="compID === 'docker'">
          <el-form-item label="Docker 数据根目录">
            <el-input v-model="form.settings.data_root" placeholder="/var/lib/docker" :disabled="!isSuperAdmin" />
          </el-form-item>
          <el-form-item label="网桥防火墙隔离">
            <el-tag type="success">自动落盘 /etc/sysctl.d/99-nexvia-docker.conf (bridge-nf-call-iptables=0)</el-tag>
          </el-form-item>
        </template>

        <!-- DNS-02 PaoPaoDNS -->
        <template v-else-if="compID === 'paopaodns'">
          <el-form-item label="本地监听地址">
            <el-input v-model="form.settings.listen" placeholder="127.0.0.1:5353" :disabled="!isSuperAdmin" />
          </el-form-item>
          <el-form-item label="上游模式">
            <el-input v-model="form.settings.upstream_mode" placeholder="recursive" :disabled="!isSuperAdmin" />
          </el-form-item>
        </template>

        <!-- EXT-01 Sub-Store -->
        <template v-else-if="compID === 'substore'">
          <el-form-item label="本地回环端口">
            <el-input v-model="form.settings.listen" placeholder="127.0.0.1:3001" :disabled="!isSuperAdmin" />
          </el-form-item>
          <el-form-item label="访问路径前缀">
            <el-input v-model="form.settings.backend_path" placeholder="/api" :disabled="!isSuperAdmin" />
          </el-form-item>
        </template>

        <!-- EXT-02 cloudflared -->
        <template v-else-if="compID === 'cloudflared'">
          <el-form-item label="隧道名称">
            <el-input v-model="form.settings.tunnel_name" placeholder="nexvia-home" :disabled="!isSuperAdmin" />
          </el-form-item>
          <el-form-item label="Tunnel Token（只写掩码）">
            <el-input v-model="form.settings.tunnel_token" type="password" show-password placeholder="留空保留已存 Token" :disabled="!isSuperAdmin" />
          </el-form-item>
        </template>

        <!-- EXT-03 DDNS -->
        <template v-else-if="compID === 'ddns'">
          <el-form-item label="DDNS 服务商">
            <el-input v-model="form.settings.provider" placeholder="cloudflare / alidns / dnspod" :disabled="!isSuperAdmin" />
          </el-form-item>
          <el-form-item label="域名">
            <el-input v-model="form.settings.domain" placeholder="home.example.com" :disabled="!isSuperAdmin" />
          </el-form-item>
          <el-form-item label="检测到的 WAN IP">
            <el-input v-model="form.settings.detected_wan_ip" placeholder="如 100.64.1.2 将触发 CGNAT 提示" :disabled="!isSuperAdmin" />
          </el-form-item>
          <el-form-item label="API Token（只写掩码）">
            <el-input v-model="form.settings.api_token" type="password" show-password placeholder="留空保留已存 Token" :disabled="!isSuperAdmin" />
          </el-form-item>
        </template>

        <el-form-item>
          <el-button type="primary" :disabled="!isSuperAdmin" :loading="saving" @click="saveCompConfig">保存并落盘配置（超管）</el-button>
        </el-form-item>
      </el-form>
    </div>
  </el-card>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiRequest as apiFetch } from './api'

const props = defineProps<{ activeId: string; role: string }>()
const isSuperAdmin = computed(() => props.role === 'superadmin')

const titles: Record<string, string> = {
  'SYS-03': '组件管理中心（独立包/本地仓/磁盘余量/双出站）',
  'SYS-04': 'Docker 容器引擎治理（bridge-nf 隔离）',
  'DNS-02': 'PaoPaoDNS 自建递归 DNS',
  'EXT-01': 'Sub-Store 订阅转换扩展',
  'EXT-02': 'cloudflared 内网穿透隧道',
  'EXT-03': 'DDNS 动态域名服务',
}

const idMap: Record<string, string> = {
  'SYS-04': 'docker',
  'DNS-02': 'paopaodns',
  'EXT-01': 'substore',
  'EXT-02': 'cloudflared',
  'EXT-03': 'ddns',
}

const compID = computed(() => idMap[props.activeId] || '')
const loading = ref(false)
const saving = ref(false)
const err = ref('')
const ok = ref('')
const components = ref<any[]>([])

const form = reactive({
  runtimeMode: 'direct_wan',
  updaterMode: 'direct_wan',
  settings: {} as Record<string, string>,
})

const currentComp = computed(() => components.value.find((c) => c.id === compID.value) || null)

function syncForm() {
  const c = currentComp.value
  if (!c) return
  form.runtimeMode = c.runtime_outbound?.mode || 'direct_wan'
  form.updaterMode = c.updater_outbound?.mode || 'direct_wan'
  form.settings = { ...(c.settings || {}) }
}

async function load() {
  loading.value = true
  err.value = ''
  try {
    const res = await apiFetch<any>('/api/v1/components')
    components.value = res.components || []
    syncForm()
  } catch (e: any) {
    err.value = e.message || String(e)
  } finally {
    loading.value = false
  }
}

async function saveCompConfig() {
  if (!compID.value) return
  saving.value = true
  err.value = ''
  ok.value = ''
  try {
    const res = await apiFetch<any>('/api/v1/components/configure', {
      method: 'POST',
      body: JSON.stringify({
        id: compID.value,
        config: {
          enabled: true,
          runtime_outbound: { mode: form.runtimeMode, strict: form.runtimeMode === 'strict_proxy' },
          updater_outbound: { mode: form.updaterMode, strict: form.updaterMode === 'strict_proxy' },
          settings: form.settings,
        },
      }),
    })
    ok.value = '组件配置已持久化' + (res.written_files?.length ? '，已写入：' + res.written_files.join(', ') : '')
    await load()
  } catch (e: any) {
    err.value = e.message || String(e)
  } finally {
    saving.value = false
  }
}

async function installComp(id: string) {
  err.value = ''
  ok.value = ''
  try {
    const res = await apiFetch<any>('/api/v1/components/install', {
      method: 'POST',
      body: JSON.stringify({ id }),
    })
    ok.value = '安装完成：' + (res.deb || id)
    await load()
  } catch (e: any) {
    err.value = e.message || String(e)
  }
}

async function uninstallComp(id: string) {
  err.value = ''
  ok.value = ''
  try {
    await apiFetch<any>('/api/v1/components/uninstall', {
      method: 'POST',
      body: JSON.stringify({ id }),
    })
    ok.value = '已卸载组件：' + id
    await load()
  } catch (e: any) {
    err.value = e.message || String(e)
  }
}

watch(() => props.activeId, syncForm)
onMounted(load)
</script>

<style scoped>
.bar { display: flex; justify-content: space-between; align-items: center; }
</style>
