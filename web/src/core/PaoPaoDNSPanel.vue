<template>
  <div class="pp-panel" v-loading="loading">
    <!-- 顶部状态与引用概览条 -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="pp-head-row">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <strong>PaoPaoDNS（官方递归与智能分流 DNS）</strong>
            <StatusBadge
              :tone="status?.container_state === 'running' ? 'ok' : status?.container_found ? 'warn' : 'neutral'"
              :label="containerStateLabel(status?.container_state)"
            />
            <StatusBadge
              v-if="status?.container_state === 'running'"
              :tone="status?.dns_probe_ok ? 'ok' : 'err'"
              :label="status?.dns_probe_ok ? '解析端点可达' : '解析端点不可达'"
            />
          </div>
          <div style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-button v-if="status?.container_found && status?.container_state !== 'running'" size="small" type="success" plain :disabled="readonly || busy" @click="controlApp('start')">启动</el-button>
            <el-button v-if="status?.container_state === 'running'" size="small" type="warning" plain :disabled="readonly || busy" @click="controlApp('stop')">停止</el-button>
            <el-button v-if="status?.container_found" size="small" :disabled="readonly || busy" @click="controlApp('restart')">重启</el-button>
            <el-button size="small" @click="loadAll">
              <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新
            </el-button>
          </div>
        </div>
      </template>

      <div v-if="status && !status.docker_installed" class="nx-notice-bar warn" style="margin-bottom: 10px">
        <span>ⓘ</span>
        <div>
          尚未检测到 Docker 公共运行环境，请先前往「Docker 管理」通过 Debian 软件源一键安装 Docker。
          <JumpLink label="前往 Docker 管理" style="margin-left: 8px" @click="emit('navigate', 'SYS-04')" />
        </div>
      </div>

      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="镜像版本">
          <span class="nx-mono">{{ status?.image_ref || 'sliamb/paopaodns:latest' }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="实际镜像摘要">
          <span class="nx-mono">{{ shortDigest(status?.image_digest) }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="DNS 服务端点（DHCP 经上游引用）">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <span class="nx-mono">{{ (status?.endpoints || ['127.0.0.1:5353']).join(' · ') }}</span>
            <el-button link size="small" @click="copyText((status?.endpoints || ['127.0.0.1:5353'])[0], 'DNS 端点')">
              <NxIcon name="copy" :size="12" />
            </el-button>
            <JumpLink label="在系统上游 DNS 中引用" @click="emit('navigate', 'DNS-03')" />
          </div>
        </el-descriptions-item>
        <el-descriptions-item label="数据目录">
          <span class="nx-mono">{{ status?.data_dir || '/var/lib/nexvia/apps/paopaodns/data' }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="NexProxy (sing-box) 引用片段" :span="2">
          <div style="display: flex; align-items: flex-start; justify-content: space-between; gap: 8px">
            <pre class="pp-snippet">{{ status?.singbox_snippet || defaultSingBoxSnippet }}</pre>
            <el-button link size="small" @click="copyText(status?.singbox_snippet || defaultSingBoxSnippet, 'sing-box 引用配置')">复制</el-button>
          </div>
        </el-descriptions-item>
      </el-descriptions>
    </el-card>

    <el-tabs v-model="activeTab" type="border-card">
      <!-- 页签 1：运行与官方检测工具 -->
      <el-tab-pane label="运行与检测" name="diag">
        <div class="pp-diag-bar">
          <el-button size="small" type="primary" :loading="diagBusy" @click="runDiag('test_sh')">运行官方自检 (test.sh)</el-button>
          <el-button size="small" type="primary" plain :loading="diagBusy" @click="runDiag('whoami')">出口与分流检测 (whoami.03k.org)</el-button>
          <el-divider direction="vertical" />
          <el-input v-model="digDomain" size="small" placeholder="输入测试域名，如 baidu.com" style="width: 220px" @keyup.enter="runDiag('dig')" />
          <el-select v-model="digQType" size="small" style="width: 90px">
            <el-option label="A" value="A" />
            <el-option label="AAAA" value="AAAA" />
            <el-option label="TXT" value="TXT" />
            <el-option label="CNAME" value="CNAME" />
          </el-select>
          <el-button size="small" :loading="diagBusy" @click="runDiag('dig')">执行 dig 查询</el-button>
        </div>

        <div class="pp-quick-domains">
          <span class="muted">快捷测试：</span>
          <el-button v-for="d in quickDomains" :key="d" size="small" link @click="digDomain = d; runDiag('dig')">{{ d }}</el-button>
          <span style="flex: 1" />
          <el-button v-if="diagOutput" size="small" link @click="copyText(diagOutput, '检测输出')">复制输出</el-button>
        </div>

        <div v-if="diagMeta" class="pp-diag-meta nx-mono">
          <span>命令：{{ diagMeta.command }}</span>
          <span>耗时：{{ diagMeta.latency_ms }} ms</span>
          <StatusBadge :tone="diagMeta.ok ? 'ok' : 'err'" :label="diagMeta.ok ? '执行成功' : '执行异常'" />
        </div>
        <pre class="nx-terminal-box">{{ diagOutput || '点击上方按钮执行官方自检（test.sh）、whoami 出口验证或 dig 链路追踪（在 YAML 开启 ADDINFO=yes 可查看 ADDITIONAL SECTION 详细解析路径）。' }}</pre>

        <el-card shadow="never" style="margin-top: 14px">
          <template #header>
            <div class="pp-head-row">
              <strong>容器实时日志</strong>
              <div style="display: flex; gap: 8px; align-items: center">
                <el-input v-model="logFilter" size="small" placeholder="关键字筛选" clearable style="width: 180px" @keyup.enter="loadLogs" />
                <el-select v-model="logLines" size="small" style="width: 100px" @change="loadLogs">
                  <el-option label="最近 100 行" :value="100" />
                  <el-option label="最近 200 行" :value="200" />
                  <el-option label="最近 500 行" :value="500" />
                </el-select>
                <el-button size="small" :loading="diagBusy" @click="loadLogs">刷新日志</el-button>
              </div>
            </div>
          </template>
          <pre class="nx-terminal-box" style="min-height: 180px">{{ logOutput || '暂无容器日志（安装并启动 PaoPaoDNS 后点击「刷新日志」查看）。' }}</pre>
        </el-card>
      </el-tab-pane>

      <!-- 页签 2：自定义规则文件 (/data 白名单编辑) -->
      <el-tab-pane label="自定义规则文件" name="rules">
        <div class="nx-notice-bar" style="margin-bottom: 12px">
          <span>ⓘ</span>
          <div>
            直接编辑官方 <span class="nx-mono">/data</span> 自定义规则文件（后端自动统一写入 LF 换行并留存 <span class="nx-mono">.bak</span> 快照）。匹配优先级：<span class="nx-mono">custom_mod(top) &gt; force_forward &gt; force_dnscrypt &gt; force_recurse &gt; force_ttl &gt; 自动分流</span>。
          </div>
        </div>

        <div class="pp-head-row" style="margin-bottom: 10px">
          <el-select v-model="selectedRuleName" size="small" style="width: 320px" @change="onRuleSelected">
            <el-option v-for="f in ruleFiles" :key="f.name" :label="`${f.label} (${f.name})`" :value="f.name" />
          </el-select>
          <div style="display: flex; gap: 8px">
            <el-button size="small" type="primary" :disabled="readonly || busy" :loading="busy" @click="saveRuleFile(false)">保存</el-button>
            <el-button size="small" type="success" plain :disabled="readonly || busy" :loading="busy" @click="saveRuleFile(true)">保存并重启生效</el-button>
            <el-button size="small" type="warning" plain :disabled="readonly || busy" :loading="busy" @click="resetRuleFile">恢复默认</el-button>
          </div>
        </div>

        <div v-if="currentRuleMeta" class="pp-rule-hint">
          <div>{{ currentRuleMeta.description }}</div>
          <div class="nx-mono" style="margin-top: 2px; color: var(--nx-muted)">语法：{{ currentRuleMeta.syntax_hint }}</div>
        </div>

        <el-input
          v-model="ruleDraft"
          type="textarea"
          :rows="16"
          :disabled="readonly"
          class="pp-mono-editor"
          placeholder="当前文件尚未创建或为空；可直接按语法逐行输入规则后保存。"
        />
      </el-tab-pane>

      <!-- 页签 3：Compose 配置与备份 -->
      <el-tab-pane label="Compose 配置与备份" name="compose">
        <div class="nx-notice-bar" style="margin-bottom: 12px">
          <span>ⓘ</span>
          <div>
            所有 PaoPaoDNS 环境变量（CNAUTO、IPV6、SOCKS5、CUSTOM_FORWARD、ADDINFO 等）与端口绑定均以本 YAML 为唯一配置源。官方使用 <span class="nx-mono">sliamb/paopaodns:latest</span>，保存时自动执行安全审计（禁 WAN 0.0.0.0 暴露、禁核心 53 端口冲突、允许绑定路由器 LAN IP 供 NexProxy 引用）。
          </div>
        </div>

        <el-form label-width="115px" size="small">
          <el-form-item label="镜像拉取出站">
            <div style="display: flex; gap: 10px; align-items: center; flex-wrap: wrap">
              <el-select v-model="updaterOutbound" style="width: 150px" :disabled="readonly">
                <el-option label="直连" value="direct_wan" />
                <el-option label="代理" value="strict_proxy" />
              </el-select>
              <span class="muted">选择「代理」时，若代理服务不可用将报错中止，不会自动降级为直连。</span>
            </div>
          </el-form-item>
          <el-form-item label="Compose YAML">
            <el-input v-model="composeYAML" type="textarea" :rows="18" :disabled="readonly" class="pp-mono-editor" />
          </el-form-item>
          <el-form-item>
            <el-button size="small" :loading="busy" @click="validateCompose">执行配置安全检查</el-button>
            <el-button size="small" type="primary" :disabled="!isSuperAdmin || busy" :loading="busy" @click="applyCompose">部署 / 应用配置</el-button>
            <el-button size="small" plain :disabled="readonly || busy" @click="loadOfficialTemplate">重置为官方推荐模板</el-button>
            <JumpLink label="在组件管理中心执行备份与卸载" style="margin-left: 12px" @click="emit('navigate', 'SYS-03')" />
          </el-form-item>
        </el-form>

        <el-alert
          v-if="composeCheck"
          :type="composeCheck.admitted ? 'success' : 'error'"
          :title="composeCheck.admitted ? 'Compose 安全检查通过' : 'Compose 安全检查未通过'"
          :description="composeCheckDescription"
          show-icon
          :closable="false"
        />
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { apiRequest, formatErrorMessage } from './api'
import { copyText } from './composables'
import { confirmDanger } from './confirm'
import JumpLink from './JumpLink.vue'
import { notifyError, notifySuccess, notifyWarning } from './notify'
import NxIcon from './NxIcon.vue'
import StatusBadge from './StatusBadge.vue'

const props = defineProps<{ role?: string; readonly?: boolean }>()
const emit = defineEmits<{ (e: 'navigate', id: string): void }>()

const readonly = computed(() => props.readonly || props.role === 'readonly')
const isSuperAdmin = computed(() => props.role === 'superadmin')

const loading = ref(false)
const busy = ref(false)
const diagBusy = ref(false)
const activeTab = ref('diag')

const status = ref<any>(null)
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

const composeYAML = ref('')
const updaterOutbound = ref('strict_proxy')
const composeCheck = ref<any>(null)

const defaultSingBoxSnippet = `{
  "tag": "paopao-dns",
  "type": "udp",
  "server": "127.0.0.1",
  "server_port": 5353
}`

const currentRuleMeta = computed(() => ruleFiles.value.find((f) => f.name === selectedRuleName.value) || null)

const composeCheckDescription = computed(() => {
  if (!composeCheck.value) return ''
  if (!composeCheck.value.admitted) {
    return (composeCheck.value.violations || []).join('；') || composeCheck.value.error || '配置存在安全违规'
  }
  const warn = (composeCheck.value.warnings || []).length ? `；提示：${composeCheck.value.warnings.join('；')}` : ''
  return `已生成最终配置校验摘要：${composeCheck.value.resolved_sha256 || 'ok'}${warn}`
})

function containerStateLabel(s?: string): string {
  const v = String(s || '').toLowerCase()
  if (v === 'running') return '运行中'
  if (v === 'exited' || v === 'stopped') return '已停止'
  if (v === 'not-installed' || !v) return '未部署'
  return s || '未知'
}

function shortDigest(d?: string): string {
  if (!d) return '-'
  return d.length > 28 ? `${d.slice(0, 24)}...` : d
}

function onRuleSelected() {
  const f = ruleFiles.value.find((x) => x.name === selectedRuleName.value)
  ruleDraft.value = f?.content || ''
}

async function loadAll() {
  loading.value = true
  try {
    const [stRes, rulesRes] = await Promise.all([
      apiRequest<any>('/api/v1/apps/paopaodns/status'),
      apiRequest<any>('/api/v1/apps/paopaodns/rules'),
    ])
    status.value = stRes
    if (!composeYAML.value || stRes?.compose_from_disk) {
      composeYAML.value = stRes?.compose_yaml || ''
    }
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
    const ep = (status.value?.endpoints || ['127.0.0.1:5353'])[0]
    const res = await apiRequest<any>('/api/v1/apps/paopaodns/diag', {
      method: 'POST',
      body: JSON.stringify({
        action,
        domain: action === 'dig' ? digDomain.value.trim() : action === 'whoami' ? 'whoami.03k.org' : '',
        qtype: action === 'dig' ? digQType.value : action === 'whoami' ? 'TXT' : '',
        endpoint: ep,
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

async function controlApp(action: 'start' | 'stop' | 'restart') {
  busy.value = true
  const labels: Record<string, string> = { start: '启动', stop: '停止', restart: '重启' }
  try {
    await apiRequest('/api/v1/apps/control', { method: 'POST', body: JSON.stringify({ app_id: 'paopaodns', action }) })
    notifySuccess(`PaoPaoDNS 已${labels[action]}`)
    await loadAll()
  } catch (e: any) {
    notifyError(`${labels[action]} PaoPaoDNS 失败`, formatErrorMessage(e))
  } finally {
    busy.value = false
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
    message: `将备份当前文件为 .bak 并删除原文件，容器重启后按官方机制自动重建默认内容。确认继续？`,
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

async function loadOfficialTemplate() {
  try {
    const res = await apiRequest<any>('/api/v1/apps/compose/templates')
    const list = Array.isArray(res?.templates) ? res.templates : Object.values(res?.templates || {})
    const tpl = list.find((t: any) => t.app_id === 'paopaodns')
    if (tpl) {
      composeYAML.value = tpl.compose_yaml || tpl.template_yaml || ''
      composeCheck.value = null
      notifySuccess('已加载 PaoPaoDNS 官方推荐模板')
    }
  } catch (e: any) {
    notifyError('加载官方模板失败', formatErrorMessage(e))
  }
}

async function validateCompose() {
  if (!composeYAML.value.trim()) {
    notifyWarning('请先填写 Compose YAML')
    return
  }
  busy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/apps/compose/validate', {
      method: 'POST',
      body: JSON.stringify({ app_id: 'paopaodns', compose_yaml: composeYAML.value, env: {} }),
    })
    composeCheck.value = res?.report ? { ...res.report, error: res.error } : res
  } catch (e: any) {
    notifyError('Compose 安全检查失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function applyCompose() {
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/install', {
      method: 'POST',
      body: JSON.stringify({
        generic_compose: {
          app_id: 'paopaodns',
          display_name: 'PaoPaoDNS',
          web_port: 0,
          runtime_outbound: 'direct_wan',
          updater_outbound: updaterOutbound.value,
        },
        compose_yaml: composeYAML.value,
        compose_env: {},
        outbound_mode: updaterOutbound.value,
      }),
    })
    notifySuccess('PaoPaoDNS Compose 配置已应用')
    await loadAll()
  } catch (e: any) {
    notifyError('应用 PaoPaoDNS 配置失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

onMounted(loadAll)
</script>

<style scoped>
.pp-head-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}
.pp-snippet {
  margin: 0;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
  line-height: 1.45;
  background: #f8fafc;
  padding: 6px 10px;
  border-radius: 4px;
  border: 1px solid var(--nx-border);
  flex: 1;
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
