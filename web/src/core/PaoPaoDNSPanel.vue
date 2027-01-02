<template>
  <ExtensionAppShell
    app-id="paopaodns"
    display-name="PaoPaoDNS"
    deploy-type="docker_compose"
    :version="status?.image_ref || 'sliamb/paopaodns:latest'"
    :role="role"
    :readonly="readonly"
    :loading="loading"
    :service-state="status?.container_state || 'not-installed'"
    :service-ready="Boolean(status?.container_found)"
    :enabled="autostartEnabled"
    :uptime="status?.uptime"
    :cpu-percent="status?.cpu_percent"
    :memory-usage="status?.memory_usage"
    :show-deploy-footer="activeTab === 'runtime'"
    not-ready-hint="请先在组件管理中心完成 Docker 安装与 Compose 部署"
    @refresh="loadAll"
    @navigate="(id) => emit('navigate', id)"
  >
    <template #badges>
      <StatusBadge
        v-if="status?.container_state === 'running'"
        :tone="status?.dns_probe_ok ? 'ok' : 'err'"
        :label="status?.dns_probe_ok ? '解析正常' : '解析不可达'"
      />
    </template>

    <template #notice>
      <div v-if="status && !status.docker_installed" class="nx-notice-bar warn" style="margin-bottom: 12px">
        <span>ⓘ</span>
        <div>
          未检测到 Docker 运行环境，请先前往「Docker 管理」完成安装。
          <JumpLink label="前往 Docker 管理" style="margin-left: 8px" @click="emit('navigate', 'SYS-04')" />
        </div>
      </div>
    </template>

    <el-tabs v-model="activeTab" class="ext-clean-tabs">
      <!-- 页签 1：运行管理 -->
      <el-tab-pane label="运行管理" name="runtime">
        <div class="info-section-title">服务信息</div>
        <div class="info-kv-list">
          <div class="info-kv-row">
            <span class="info-k">服务地址</span>
            <span class="info-v nx-mono">{{ primaryEndpoint }}</span>
          </div>
          <div class="info-kv-row">
            <span class="info-k">服务协议</span>
            <span class="info-v nx-mono">UDP / TCP</span>
          </div>
          <div class="info-kv-row">
            <span class="info-k">镜像摘要</span>
            <span class="info-v nx-mono">{{ shortDigest(status?.image_digest) }}</span>
          </div>
          <div class="info-kv-row">
            <span class="info-k">数据目录</span>
            <span class="info-v nx-mono">{{ status?.data_dir || '/var/lib/nexvia/apps/paopaodns/data' }}</span>
          </div>
          <div class="info-kv-row">
            <span class="info-k">引用说明</span>
            <span class="info-v muted">DHCP 终端在「系统上游 DNS」中选用此端点即可使用；代理服务在自身配置中直接填写本端点即可引用。</span>
          </div>
        </div>
        <div class="info-actions">
          <el-button size="small" @click="copyText(primaryEndpoint, '服务地址')">复制服务地址</el-button>
          <el-button size="small" plain @click="emit('navigate', 'DNS-03')">前往系统上游 DNS</el-button>
        </div>
      </el-tab-pane>

      <!-- 页签 2：自定义 -->
      <el-tab-pane v-if="role === 'superadmin'" label="自定义" name="rules">
        <div class="nx-notice-bar" style="margin-bottom: 12px">
          <span>ⓘ</span>
          <div>
            编辑数据目录下的官方自定义规则文件，保存时自动统一为 LF 换行并留存备份；优先级依次为自定义模块、强制转发、强制加密、强制递归、自定义 TTL 与默认自动分流。
          </div>
        </div>

        <div class="pp-head-row" style="margin-bottom: 10px">
          <el-select v-model="selectedRuleName" size="small" style="width: 320px" @change="onRuleSelected">
            <el-option v-for="f in ruleFiles" :key="f.name" :label="`${f.label} (${f.name})`" :value="f.name" />
          </el-select>
          <div style="display: flex; gap: 8px">
            <el-button size="small" type="primary" :disabled="readonly || busy || Boolean(currentRuleMeta?.error)" :loading="busy" @click="saveRuleFile(false)">保存</el-button>
            <el-button size="small" type="success" plain :disabled="readonly || busy || Boolean(currentRuleMeta?.error)" :loading="busy" @click="saveRuleFile(true)">保存并重启生效</el-button>
            <el-button size="small" type="warning" plain :disabled="readonly || busy || Boolean(currentRuleMeta?.error)" :loading="busy" @click="resetRuleFile">恢复默认</el-button>
          </div>
        </div>

        <div v-if="currentRuleMeta?.error" class="nx-notice-bar err">{{ currentRuleMeta.error }}</div>
        <div v-if="currentRuleMeta" class="pp-rule-hint">
          <div>{{ currentRuleMeta.description }}</div>
          <div class="nx-mono" style="margin-top: 2px; color: var(--nx-muted)">语法：{{ currentRuleMeta.syntax_hint }}</div>
        </div>

        <el-input
          v-model="ruleDraft"
          type="textarea"
          :rows="14"
          :disabled="readonly"
          class="pp-mono-editor"
          placeholder="当前文件尚未创建或为空；可直接按语法逐行输入规则后保存。"
        />
      </el-tab-pane>

      <!-- 页签 3：运行日志 -->
      <el-tab-pane v-if="role === 'superadmin'" label="运行日志" name="logs">
        <div class="pp-head-row" style="margin-bottom: 10px">
          <span class="muted">容器标准输出日志</span>
          <div style="display: flex; gap: 8px; align-items: center">
            <el-input v-model="logFilter" size="small" placeholder="关键字筛选" clearable style="width: 180px" @keyup.enter="loadLogs" />
            <el-select v-model="logLines" size="small" style="width: 105px" @change="loadLogs">
              <el-option label="最近 100 行" :value="100" />
              <el-option label="最近 200 行" :value="200" />
              <el-option label="最近 500 行" :value="500" />
            </el-select>
            <el-button size="small" :loading="diagBusy" @click="loadLogs">刷新日志</el-button>
          </div>
        </div>
        <pre class="nx-terminal-box nx-terminal-fill">{{ logOutput || '暂无容器日志，启动服务后点击刷新查看。' }}</pre>
      </el-tab-pane>

      <!-- 页签 4：服务诊断 -->
      <el-tab-pane label="服务诊断" name="diag">
        <div class="pp-diag-bar">
          <el-button size="small" type="primary" :loading="diagBusy" v-if="role === 'superadmin'" @click="runDiag('test_sh')">官方自检</el-button>
          <el-button size="small" type="primary" plain :loading="diagBusy" @click="runDiag('whoami')">出口与分流检测</el-button>
          <el-divider direction="vertical" />
          <el-input v-model="digDomain" size="small" placeholder="输入测试域名，如 baidu.com" style="width: 220px" @keyup.enter="runDiag('dig')" />
          <el-select v-model="digQType" size="small" style="width: 90px">
            <el-option label="A" value="A" />
            <el-option label="AAAA" value="AAAA" />
            <el-option label="TXT" value="TXT" />
            <el-option label="CNAME" value="CNAME" />
          </el-select>
          <el-button size="small" :loading="diagBusy" @click="runDiag('dig')">执行查询</el-button>
        </div>

        <div class="pp-quick-domains">
          <span class="muted">快捷测试：</span>
          <el-button v-for="d in quickDomains" :key="d" size="small" link @click="digDomain = d; runDiag('dig')">{{ d }}</el-button>
          <span style="flex: 1" />
          <el-button v-if="diagOutput" size="small" link @click="copyText(diagOutput, '诊断输出')">复制输出</el-button>
        </div>

        <div v-if="diagMeta" class="pp-diag-meta nx-mono">
          <span>命令：{{ diagMeta.command }}</span>
          <span>耗时：{{ diagMeta.latency_ms }} ms</span>
          <StatusBadge :tone="diagMeta.ok ? 'ok' : 'err'" :label="diagMeta.ok ? '执行成功' : '执行异常'" />
        </div>
        <pre class="nx-terminal-box nx-terminal-fill">{{ diagOutput || '点击上方按钮执行官方自检、出口与分流检测或域名解析查询。' }}</pre>
      </el-tab-pane>
    </el-tabs>
  </ExtensionAppShell>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { apiRequest, formatErrorMessage } from './api'
import { copyText } from './composables'
import { confirmDanger } from './confirm'
import ExtensionAppShell from './ExtensionAppShell.vue'
import JumpLink from './JumpLink.vue'
import { notifyError, notifySuccess, notifyWarning } from './notify'
import StatusBadge from './StatusBadge.vue'

const props = defineProps<{ role?: string; readonly?: boolean }>()
const emit = defineEmits<{ (e: 'navigate', id: string): void }>()

const readonly = computed(() => props.readonly || props.role === 'readonly')

const loading = ref(false)
const busy = ref(false)
const diagBusy = ref(false)
const activeTab = ref('runtime')

const status = ref<any>(null)
const autostartEnabled = ref(false)
const ruleFiles = ref<any[]>([])
const selectedRuleName = ref('force_dnscrypt_list.txt')
const ruleDraft = ref('')

const digDomain = ref('baidu.com')
const digQType = ref('A')
const diagOutput = ref('')
const diagMeta = ref<any>(null)
const logLines = ref(100)
const logFilter = ref('')
const logOutput = ref('')
const quickDomains = ['baidu.com', 'google.com', 'github.com', 'whoami.03k.org']

const primaryEndpoint = computed(() => (status.value?.endpoints || ['127.0.0.1:5353'])[0])
const currentRuleMeta = computed(() => ruleFiles.value.find((f) => f.name === selectedRuleName.value) || null)

function shortDigest(d?: string): string {
  if (!d) return '—'
  return d.length > 28 ? `${d.slice(0, 24)}...` : d
}

function onRuleSelected() {
  const f = ruleFiles.value.find((x) => x.name === selectedRuleName.value)
  ruleDraft.value = f?.content || ''
}

async function loadAll() {
  loading.value = true
  try {
    const [stRes, rulesRes, appsRes] = await Promise.all([
      apiRequest<any>('/api/v1/apps/paopaodns/status'),
      apiRequest<any>('/api/v1/apps/paopaodns/rules'),
      apiRequest<any>('/api/v1/apps').catch(() => null),
    ])
    status.value = stRes
    const appEntry = (appsRes?.apps || []).find((a: any) => a?.manifest?.app_id === 'paopaodns')
    if (appEntry) autostartEnabled.value = Boolean(appEntry.enabled)
    ruleFiles.value = rulesRes?.files || []
    if (!ruleFiles.value.some((f) => f.name === selectedRuleName.value) && ruleFiles.value.length > 0) {
      selectedRuleName.value = ruleFiles.value[0].name
    }
    onRuleSelected()
  } catch (e: any) {
    notifyError('加载 PaoPaoDNS 状态失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function runDiag(action: 'test_sh' | 'whoami' | 'dig') {
  if (action === 'dig' && !digDomain.value.trim()) {
    notifyWarning('请先输入要测试的域名')
    return
  }
  diagBusy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/apps/paopaodns/diag', {
      method: 'POST',
      body: JSON.stringify({
        action,
        domain: action === 'dig' ? digDomain.value.trim() : action === 'whoami' ? 'whoami.03k.org' : '',
        qtype: action === 'dig' ? digQType.value : action === 'whoami' ? 'TXT' : '',
        endpoint: primaryEndpoint.value,
      }),
    })
    diagMeta.value = res
    diagOutput.value = res.output || res.error || '(无输出)'
  } catch (e: any) {
    notifyError('执行诊断失败', formatErrorMessage(e))
  } finally {
    diagBusy.value = false
  }
}

async function loadLogs() {
  diagBusy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/apps/paopaodns/diag', {
      method: 'POST',
      body: JSON.stringify({ action: 'logs', lines: logLines.value, filter: logFilter.value.trim() }),
    })
    logOutput.value = res.output || res.error || '(暂无日志)'
  } catch (e: any) {
    notifyError('读取容器日志失败', formatErrorMessage(e))
  } finally {
    diagBusy.value = false
  }
}

async function saveRuleFile(restartAfter: boolean) {
  if (!selectedRuleName.value) return
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/paopaodns/rules', {
      method: 'POST',
      body: JSON.stringify({ name: selectedRuleName.value, content: ruleDraft.value, reset: false }),
    })
    notifySuccess(`已保存规则文件 ${selectedRuleName.value}`)
    if (restartAfter) {
      await apiRequest('/api/v1/apps/control', { method: 'POST', body: JSON.stringify({ app_id: 'paopaodns', action: 'restart' }) })
      notifySuccess('已重启 PaoPaoDNS 使规则生效')
    }
    await loadAll()
  } catch (e: any) {
    notifyError('保存规则文件失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function resetRuleFile() {
  if (!selectedRuleName.value) return
  const ok = await confirmDanger({
    title: `恢复默认 ${selectedRuleName.value}`,
    message: '将备份当前文件为 .bak 并删除原文件，容器重启后按官方机制自动重建默认内容。确认继续？',
    confirmText: '确认恢复',
  })
  if (!ok) return
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/paopaodns/rules', {
      method: 'POST',
      body: JSON.stringify({ name: selectedRuleName.value, reset: true }),
    })
    notifySuccess(`已重置 ${selectedRuleName.value}（重启容器后自动生成默认文件）`)
    await loadAll()
  } catch (e: any) {
    notifyError('恢复默认失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

onMounted(loadAll)
</script>

<style scoped>
.info-section-title {
  font-size: 13px;
  font-weight: 600;
  margin-bottom: 10px;
}
.info-kv-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 14px;
}
.info-kv-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 16px;
  font-size: 13px;
}
.info-k {
  color: var(--nx-muted);
  white-space: nowrap;
}
.info-v {
  text-align: right;
  color: var(--nx-text);
}
.info-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
.pp-head-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}
.pp-diag-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 8px;
}
.pp-quick-domains {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  margin-bottom: 8px;
  font-size: 12px;
}
.pp-diag-meta {
  display: flex;
  align-items: center;
  gap: 14px;
  flex-wrap: wrap;
  font-size: 12px;
  color: var(--nx-muted);
  margin-bottom: 6px;
}
.pp-rule-hint {
  font-size: 12px;
  padding: 8px 10px;
  background: #f8fafc;
  border: 1px solid var(--nx-border);
  border-radius: 6px;
  margin-bottom: 10px;
}
.pp-mono-editor :deep(textarea) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
  line-height: 1.5;
}
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
