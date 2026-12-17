<template>
  <div class="sw-center" v-loading="loading">
    <div class="nx-notice-bar" style="margin-bottom: 12px">
      <span>ⓘ</span>
      <div>
        NexVia 软件中心统一管理 DEB 与 Docker Compose 应用。基础路由系统默认不安装任何可选应用；离线未签名安装包须由超级管理员确认风险后方可安装；应用独立备份与基础系统备份严格隔离。
      </div>
    </div>

    <div v-if="loadErr" class="nx-error-box">
      <span>{{ loadErr }}</span>
      <el-button size="small" type="danger" plain @click="loadAll">重试</el-button>
    </div>

    <el-tabs v-model="activeTab" type="border-card" class="sw-tabs">
      <!-- Tab 1: 已安装与应用目录 -->
      <el-tab-pane label="应用目录与已安装" name="apps">
        <div class="sw-toolbar">
          <el-radio-group v-model="filterMode" size="small">
            <el-radio-button value="all">全部 ({{ apps.length }})</el-radio-button>
            <el-radio-button value="installed">已安装 ({{ installedCount }})</el-radio-button>
            <el-radio-button value="available">可安装 ({{ apps.length - installedCount }})</el-radio-button>
            <el-radio-button value="updatable">可更新 ({{ updatableCount }})</el-radio-button>
          </el-radio-group>
          <span style="flex: 1" />
          <el-button size="small" @click="loadAll">
            <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新列表
          </el-button>
        </div>

        <div class="sw-grid">
          <section v-for="app in filteredApps" :key="app.manifest.app_id" class="sw-card">
            <div class="sw-card-head">
              <div>
                <div class="sw-name">{{ app.manifest.display_name }}</div>
                <div class="sw-id nx-mono">
                  {{ app.manifest.app_id }} · {{ app.manifest.deploy_type === 'deb' ? 'DEB' : 'Compose' }} · {{ app.manifest.publisher?.license || '开源' }}
                </div>
              </div>
              <div class="sw-badges">
                <StatusBadge :tone="app.install_state === 'INSTALLED' ? 'info' : 'neutral'" :label="installLabel(app.install_state)" />
                <StatusBadge :tone="runTone(app.run_state, app.install_state)" :label="runLabel(app.run_state, app.install_state)" />
                <StatusBadge v-if="app.install_state === 'INSTALLED'" :tone="healthTone(app.health_state)" :label="healthLabel(app.health_state)" />
              </div>
            </div>

            <div class="sw-summary">{{ app.manifest.summary || '独立可选应用' }}</div>

            <div class="sw-kv">
              <span>当前版本</span><span class="nx-mono">{{ app.installed_version || app.manifest.version }}</span>
              <span>可信来源</span><span>{{ trustLabel(app.trust_category) }}</span>
              <span>运行出站</span><span>{{ outboundLabel(app.manifest.runtime?.outbound_defaults?.runtime) }}</span>
              <span>更新出站</span><span>{{ outboundLabel(app.manifest.runtime?.outbound_defaults?.updater) }}</span>
              <template v-if="remoteUpdates[app.manifest.app_id]">
                <span>发现新版</span>
                <span class="nx-mono" style="color: var(--nx-ok, #16a34a); font-weight: 600">
                  {{ remoteUpdates[app.manifest.app_id].version }}
                </span>
              </template>
            </div>

            <div class="sw-card-foot">
              <template v-if="app.install_state !== 'INSTALLED'">
                <el-button
                  v-if="remoteUpdates[app.manifest.app_id]"
                  size="small"
                  type="primary"
                  :disabled="!isSuperAdmin || busy"
                  @click="installFromRepo(remoteUpdates[app.manifest.app_id])"
                >在线安装</el-button>
                <el-button
                  size="small"
                  :type="remoteUpdates[app.manifest.app_id] ? 'default' : 'primary'"
                  :disabled="!isSuperAdmin || busy"
                  @click="activeTab = app.manifest.deploy_type === 'docker_compose' ? 'compose' : 'offline'"
                >
                  {{ app.manifest.deploy_type === 'docker_compose' ? 'Compose 部署' : '离线安装' }}
                </el-button>
              </template>
              <template v-else>
                <el-button
                  v-if="remoteUpdates[app.manifest.app_id]"
                  size="small"
                  type="primary"
                  :disabled="!isSuperAdmin || busy"
                  @click="installFromRepo(remoteUpdates[app.manifest.app_id])"
                >升级到 {{ remoteUpdates[app.manifest.app_id].version }}</el-button>
                <el-button
                  v-if="app.run_state !== 'RUNNING'"
                  size="small"
                  type="success"
                  plain
                  :disabled="readonly || busy"
                  @click="controlApp(app.manifest.app_id, 'start', app.manifest.display_name)"
                >启动</el-button>
                <el-button
                  v-else
                  size="small"
                  type="warning"
                  plain
                  :disabled="readonly || busy"
                  @click="controlApp(app.manifest.app_id, 'stop', app.manifest.display_name)"
                >停止</el-button>
                <el-button size="small" :disabled="readonly || busy" @click="controlApp(app.manifest.app_id, 'restart', app.manifest.display_name)">重启</el-button>
                <el-button size="small" link @click="openBackupDrawer(app)">备份恢复</el-button>
                <el-button size="small" link :disabled="!isSuperAdmin || busy" @click="rollbackApp(app)">回退</el-button>
                <el-button size="small" type="danger" plain :disabled="!isSuperAdmin || busy" @click="openUninstallDialog(app)">卸载</el-button>
              </template>
            </div>
          </section>
        </div>
      </el-tab-pane>

      <!-- Tab 2: 在线应用仓同步 -->
      <el-tab-pane label="在线应用仓" name="repo">
        <el-form label-width="150px" size="small" style="max-width: 720px; margin-bottom: 14px">
          <el-form-item label="应用仓索引 URL">
            <el-input v-model="repoForm.index_url" placeholder="https://releases.nexvia.example/repo-index.json" />
          </el-form-item>
          <el-form-item label="minisign 签名 URL">
            <el-input v-model="repoForm.sig_url" placeholder="https://releases.nexvia.example/repo-index.json.minisig" />
          </el-form-item>
          <el-form-item label="同步与下载出站">
            <el-select v-model="repoForm.outbound_mode" style="width: 240px">
              <el-option label="直连 WAN" value="direct_wan" />
              <el-option label="严格经代理（失败不降级）" value="strict_proxy" />
            </el-select>
          </el-form-item>
          <el-form-item v-if="repoForm.outbound_mode === 'strict_proxy'" label="代理地址">
            <el-input v-model="repoForm.proxy_url" placeholder="http://127.0.0.1:7890" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" :loading="busy" @click="syncOnlineRepo">同步并校验签名</el-button>
          </el-form-item>
        </el-form>

        <el-table v-if="repoApps.length > 0" :data="repoApps" size="small" border>
          <el-table-column prop="app_id" label="应用 ID" width="140" />
          <el-table-column prop="display_name" label="应用名称" width="160" />
          <el-table-column prop="version" label="仓库版本" width="120" />
          <el-table-column prop="deploy_type" label="部署方式" width="120" />
          <el-table-column prop="summary" label="简介" min-width="200" />
          <el-table-column label="操作" width="130">
            <template #default="{ row }">
              <el-button size="small" type="primary" :disabled="!isSuperAdmin || busy" @click="installFromRepo(row)">安装 / 升级</el-button>
            </template>
          </el-table-column>
        </el-table>
        <el-empty v-else description="点击“同步并校验签名”拉取已签名的在线应用仓索引" :image-size="60" />
      </el-tab-pane>

      <!-- Tab 3: 离线安装包上传与风险确认 -->
      <el-tab-pane label="离线安装" name="offline">
        <div class="nx-notice-bar warn" style="margin-bottom: 12px">
          <span>ⓘ</span>
          <div>
            离线安装支持标准 `.deb` 或 `.nexvia-app.tar.gz` 离线包。完整性摘要不匹配或架构不兼容将被强制拒绝；未签名或未受信发布者的离线包须由超级管理员审阅权限与 SHA256 后显式确认风险方可安装。DEB 维护脚本具有宿主机高权限，静态检查不构成安全沙箱。
          </div>
        </div>

        <el-form label-width="150px" size="small" style="max-width: 760px">
          <el-form-item label="离线包类型">
            <el-radio-group v-model="offlineForm.kind">
              <el-radio value="deb">独立 DEB 安装包 (.deb)</el-radio>
              <el-radio value="bundle">完整离线包 (.nexvia-app.tar.gz)</el-radio>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="选择本地文件">
            <input type="file" :accept="offlineForm.kind === 'deb' ? '.deb' : '.tar.gz,.tgz'" @change="onOfflineFilePicked" />
            <div v-if="offlineForm.filename" class="nx-mono" style="font-size: 12px; margin-top: 4px; color: var(--nx-muted)">
              已选择：{{ offlineForm.filename }}（{{ offlineForm.sizeBytes }} B）
            </div>
          </el-form-item>

          <template v-if="offlineForm.kind === 'deb'">
            <el-form-item label="应用描述 JSON">
              <el-input
                v-model="offlineForm.manifestJSON"
                type="textarea"
                :rows="7"
                placeholder='粘贴或自动填充 app-manifest.json'
              />
            </el-form-item>
            <el-form-item label="预期 SHA256">
              <el-input v-model="offlineForm.expectedSHA" placeholder="留空则使用 manifest 中声明的 SHA256" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" :disabled="!isSuperAdmin || busy || !offlineForm.fileBase64" @click="preflightOfflineDEB">预检可信状态并安装</el-button>
            </el-form-item>
          </template>

          <template v-else>
            <el-form-item>
              <el-button type="primary" :disabled="!isSuperAdmin || busy || !offlineForm.fileBase64" @click="inspectOfflineBundle">校验离线包闭包与签名</el-button>
            </el-form-item>
            <el-alert
              v-if="bundleInspectResult"
              :type="bundleInspectResult.trust?.allowed ? 'success' : (bundleInspectResult.trust?.requires_risk_confirmation ? 'warning' : 'error')"
              :title="bundleInspectResult.trust?.category || '校验结果'"
              :description="bundleInspectResult.trust?.reason || JSON.stringify(bundleInspectResult)"
              show-icon
              :closable="false"
            />
          </template>
        </el-form>
      </el-tab-pane>

      <!-- Tab 4: 通用 Compose 编排部署 -->
      <el-tab-pane label="Compose 部署" name="compose">
        <div class="nx-notice-bar" style="margin-bottom: 12px">
          <span>ⓘ</span>
          <div>
            直接填写应用名称与完整 Docker Compose YAML，NexVia 将自动生成内部应用记录并执行最终展开配置安全检查（禁止未经授权的特权模式、Docker Socket、宿主核心目录挂载与未锁定镜像），运行期默认不向 WAN 暴露。
          </div>
        </div>

        <el-form label-width="150px" size="small" style="max-width: 820px">
          <el-form-item label="预置官方模板">
            <el-select v-model="selectedTemplateId" placeholder="可选：加载预置 Compose 模板" clearable style="width: 300px" @change="applyComposeTemplate">
              <el-option v-for="tpl in composeTemplates" :key="tpl.app_id" :label="`${tpl.display_name} (${tpl.app_id})`" :value="tpl.app_id" />
            </el-select>
          </el-form-item>
          <el-form-item label="稳定应用 ID">
            <el-input v-model="composeForm.app_id" placeholder="如 my-substore（仅小写字母、数字与短横线）" style="width: 300px" />
          </el-form-item>
          <el-form-item label="应用显示名称">
            <el-input v-model="composeForm.display_name" placeholder="如 Sub-Store 自定义实例" style="width: 300px" />
          </el-form-item>
          <el-form-item label="管理端口（可选）">
            <el-input-number v-model="composeForm.web_port" :min="0" :max="65535" />
          </el-form-item>
          <el-form-item label="运行出站 / 更新出站">
            <div style="display: flex; gap: 10px; flex-wrap: wrap">
              <el-select v-model="composeForm.runtime_outbound" style="width: 210px">
                <el-option label="运行：直连 WAN" value="direct_wan" />
                <el-option label="运行：严格经代理" value="strict_proxy" />
              </el-select>
              <el-select v-model="composeForm.updater_outbound" style="width: 210px">
                <el-option label="拉取：直连 WAN" value="direct_wan" />
                <el-option label="拉取：严格经代理" value="strict_proxy" />
              </el-select>
            </div>
          </el-form-item>
          <el-form-item label="环境变量 (.env)">
            <el-input v-model="composeForm.envText" type="textarea" :rows="3" placeholder="每行 KEY=VALUE，例如 TZ=Asia/Shanghai" />
          </el-form-item>
          <el-form-item label="Compose YAML">
            <el-input v-model="composeForm.compose_yaml" type="textarea" :rows="10" placeholder="粘贴完整 docker-compose.yml（镜像请使用固定 @sha256: 摘要）" />
          </el-form-item>
          <el-form-item>
            <el-button :loading="busy" @click="validateComposeYAML">执行最终配置安全检查</el-button>
            <el-button type="primary" :disabled="!isSuperAdmin || busy" @click="deployComposeApp">部署并注册服务入口</el-button>
          </el-form-item>
        </el-form>

        <el-alert
          v-if="composeValidation"
          :type="composeValidation.admitted ? 'success' : 'error'"
          :title="composeValidation.admitted ? 'Compose 安全检查通过' : 'Compose 安全检查未通过'"
          :description="composeValidation.admitted ? `已锁定最终配置摘要：${composeValidation.resolved_sha256 || 'ok'}` : (composeValidation.violations || []).join('；')"
          show-icon
          :closable="false"
        />
      </el-tab-pane>

      <!-- Tab 5: 可信发布者与公钥管理 -->
      <el-tab-pane label="可信发布者" name="publishers">
        <el-form inline size="small" style="margin-bottom: 12px">
          <el-form-item label="Key ID"><el-input v-model="pubForm.key_id" placeholder="pub-key-01" style="width: 130px" /></el-form-item>
          <el-form-item label="发布者 ID"><el-input v-model="pubForm.publisher_id" placeholder="community.dev" style="width: 140px" /></el-form-item>
          <el-form-item label="名称"><el-input v-model="pubForm.name" placeholder="社区开发者" style="width: 130px" /></el-form-item>
          <el-form-item label="minisign 公钥"><el-input v-model="pubForm.public_key" placeholder="RWQ..." style="width: 240px" /></el-form-item>
          <el-form-item>
            <el-button type="primary" :disabled="!isSuperAdmin || busy" @click="addPublisherKey">导入公钥</el-button>
          </el-form-item>
        </el-form>

        <el-table :data="publishers" size="small" border empty-text="尚未导入自定义发布者公钥">
          <el-table-column prop="key_id" label="Key ID" width="150" />
          <el-table-column prop="publisher_id" label="发布者 ID" width="160" />
          <el-table-column prop="name" label="名称" width="150" />
          <el-table-column prop="scheme" label="签名机制" width="110" />
          <el-table-column label="状态" width="100">
            <template #default="{ row }">
              <StatusBadge :tone="row.revoked ? 'err' : 'ok'" :label="row.revoked ? '已撤销' : '受信任'" />
            </template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button v-if="!row.revoked" size="small" type="danger" link :disabled="!isSuperAdmin || busy" @click="revokePublisherKey(row.key_id)">撤销</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <!-- Tab 6: 生命周期任务与异常恢复 -->
      <el-tab-pane label="任务记录" name="tasks">
        <el-table :data="tasks" size="small" border empty-text="暂无应用安装或生命周期任务记录">
          <el-table-column prop="task_id" label="任务 ID" width="210" />
          <el-table-column prop="app_id" label="应用 ID" width="130" />
          <el-table-column prop="action" label="动作" width="100" />
          <el-table-column label="状态" width="120">
            <template #default="{ row }">
              <StatusBadge :tone="taskTone(row.status)" :label="row.status" />
            </template>
          </el-table-column>
          <el-table-column label="开始时间" width="175">
            <template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.started_at_utc) }}</span></template>
          </el-table-column>
          <el-table-column prop="error" label="失败/恢复说明" min-width="220" />
        </el-table>
      </el-tab-pane>
    </el-tabs>

    <!-- 未签名/未受信离线包风险确认弹窗 -->
    <el-dialog v-model="riskDialogOpen" title="未签名/未受信离线应用风险确认" width="min(560px, 95vw)">
      <div class="nx-notice-bar warn" style="margin-bottom: 12px">
        <span>⚠</span>
        <div>
          此离线包未经过受信任的官方发布者签名。本地确认风险仅对本次安装生效，不会将该包标记为官方可信签名，也不会自动授予 NexProxy 专属分流能力。
        </div>
      </div>
      <el-descriptions v-if="pendingRiskInstall" :column="1" border size="small" style="margin-bottom: 12px">
        <el-descriptions-item label="应用名称与 ID">{{ pendingRiskInstall.manifest.display_name }} ({{ pendingRiskInstall.manifest.app_id }})</el-descriptions-item>
        <el-descriptions-item label="版本与部署类型">{{ pendingRiskInstall.manifest.version }} / {{ pendingRiskInstall.manifest.deploy_type }}</el-descriptions-item>
        <el-descriptions-item label="可信分类">{{ trustLabel(pendingRiskInstall.trust.category) }}</el-descriptions-item>
        <el-descriptions-item label="制品摘要"><span class="nx-mono">{{ pendingRiskInstall.expectedSHA || '已校验' }}</span></el-descriptions-item>
        <el-descriptions-item label="申请能力">{{ (pendingRiskInstall.manifest.capabilities || []).join(', ') || '无额外系统能力' }}</el-descriptions-item>
        <el-descriptions-item label="安全边界">DEB 安装脚本以宿主机高权限运行，不构成安全沙箱。</el-descriptions-item>
      </el-descriptions>
      <el-checkbox v-model="riskAccepted">我已核实该离线包来源与摘要，确认自行承担本次安装风险</el-checkbox>
      <template #footer>
        <el-button @click="riskDialogOpen = false">取消</el-button>
        <el-button type="warning" :disabled="!riskAccepted || busy" @click="confirmRiskInstall">确认风险并安装</el-button>
      </template>
    </el-dialog>

    <!-- 卸载确认弹窗（默认保留数据） -->
    <el-dialog v-model="uninstallDialogOpen" title="确认卸载应用" width="min(480px, 95vw)">
      <p v-if="uninstallTarget" style="margin: 0 0 12px">
        确认卸载 <strong>{{ uninstallTarget.manifest.display_name }}</strong>（{{ uninstallTarget.manifest.app_id }}）？卸载后将自动撤销扩展服务菜单入口，基础路由保持独立运行。
      </p>
      <el-checkbox v-model="uninstallPurgeData">同时永久清除该应用的配置与数据目录（默认保留以便重装或恢复）</el-checkbox>
      <template #footer>
        <el-button @click="uninstallDialogOpen = false">取消</el-button>
        <el-button type="danger" :loading="busy" @click="confirmUninstall">确认卸载</el-button>
      </template>
    </el-dialog>

    <!-- 应用独立备份与恢复抽屉 -->
    <el-drawer v-model="backupDrawerOpen" :title="`应用独立备份与恢复：${backupTarget?.manifest.display_name || ''}`" size="min(520px, 100vw)">
      <el-form label-position="top" size="small" style="margin-bottom: 14px">
        <el-form-item label="age 加密口令（至少 8 位）">
          <el-input v-model="backupPassphrase" type="password" show-password placeholder="用于加密或解密该应用的独立备份" />
        </el-form-item>
        <el-button type="primary" :disabled="!isSuperAdmin || busy || backupPassphrase.length < 8" @click="createAppBackup">创建独立备份</el-button>
      </el-form>
      <el-table :data="appBackups" size="small" border empty-text="尚无独立备份记录">
        <el-table-column prop="file" label="备份文件" min-width="200" />
        <el-table-column prop="size_bytes" label="大小 (B)" width="90" />
        <el-table-column label="操作" width="90">
          <template #default="{ row }">
            <el-button size="small" type="warning" link :disabled="!isSuperAdmin || busy || backupPassphrase.length < 8" @click="restoreAppBackup(row.file)">恢复</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from './api'
import { confirmDanger } from './confirm'
import { notifyError, notifySuccess, notifyWarning } from './notify'
import NxIcon from './NxIcon.vue'
import StatusBadge from './StatusBadge.vue'
import { formatLocalDateTime } from './time'

const props = defineProps<{ role?: string }>()
const isSuperAdmin = computed(() => props.role === 'superadmin')
const readonly = computed(() => props.role === 'readonly')

const loading = ref(false)
const busy = ref(false)
const loadErr = ref('')
const activeTab = ref('apps')
const filterMode = ref<'all' | 'installed' | 'available' | 'updatable'>('all')

const apps = ref<any[]>([])
const publishers = ref<any[]>([])
const tasks = ref<any[]>([])
const composeTemplates = ref<any[]>([])
const repoApps = ref<any[]>([])
const remoteUpdates = ref<Record<string, any>>({})

const repoForm = reactive({
  index_url: '',
  sig_url: '',
  outbound_mode: 'direct_wan',
  proxy_url: '',
})

const offlineForm = reactive({
  kind: 'deb' as 'deb' | 'bundle',
  filename: '',
  sizeBytes: 0,
  fileBase64: '',
  manifestJSON: '',
  expectedSHA: '',
})
const bundleInspectResult = ref<any>(null)

const selectedTemplateId = ref('')
const composeForm = reactive({
  app_id: '',
  display_name: '',
  web_port: 0,
  runtime_outbound: 'direct_wan',
  updater_outbound: 'direct_wan',
  envText: '',
  compose_yaml: '',
})
const composeValidation = ref<any>(null)

const pubForm = reactive({ key_id: '', publisher_id: '', name: '', public_key: '' })

const riskDialogOpen = ref(false)
const riskAccepted = ref(false)
const pendingRiskInstall = ref<any>(null)

const uninstallDialogOpen = ref(false)
const uninstallTarget = ref<any>(null)
const uninstallPurgeData = ref(false)

const backupDrawerOpen = ref(false)
const backupTarget = ref<any>(null)
const backupPassphrase = ref('')
const appBackups = ref<any[]>([])

const installedCount = computed(() => apps.value.filter((a) => a.install_state === 'INSTALLED').length)
const updatableCount = computed(() => apps.value.filter((a) => Boolean(remoteUpdates.value[a.manifest.app_id])).length)

const filteredApps = computed(() => {
  return apps.value.filter((a) => {
    if (filterMode.value === 'installed') return a.install_state === 'INSTALLED'
    if (filterMode.value === 'available') return a.install_state !== 'INSTALLED'
    if (filterMode.value === 'updatable') return Boolean(remoteUpdates.value[a.manifest.app_id])
    return true
  })
})

function notifyAppsChanged() {
  window.dispatchEvent(new CustomEvent('nexvia:apps-changed'))
}

function installLabel(st: string) {
  return st === 'INSTALLED' ? '已安装' : st === 'INSTALLING' ? '安装中' : st === 'UPGRADING' ? '升级中' : '未安装'
}
function runTone(run: string, inst: string): 'ok' | 'warn' | 'err' | 'neutral' {
  if (inst !== 'INSTALLED') return 'neutral'
  if (run === 'RUNNING') return 'ok'
  if (run === 'FAILED') return 'err'
  return 'warn'
}
function runLabel(run: string, inst: string) {
  if (inst !== 'INSTALLED') return '未运行'
  return run === 'RUNNING' ? '运行中' : run === 'FAILED' ? '异常' : '已停止'
}
function healthTone(h: string): 'ok' | 'warn' | 'err' | 'neutral' {
  if (h === 'HEALTHY') return 'ok'
  if (h === 'DEGRADED') return 'warn'
  if (h === 'UNHEALTHY') return 'err'
  return 'neutral'
}
function healthLabel(h: string) {
  return h === 'HEALTHY' ? '健康' : h === 'DEGRADED' ? '降级' : h === 'UNHEALTHY' ? '不健康' : '未知'
}
function trustLabel(cat: string) {
  const m: Record<string, string> = {
    TRUSTED_SIGNED: '官方/受信任签名',
    UNSIGNED_OFFLINE: '未签名离线包（管理员已确认）',
    UNTRUSTED_PUBLISHER: '未受信发布者（管理员已确认）',
    INTEGRITY_OR_SIG_ERROR: '完整性或签名校验失败',
    INCOMPATIBLE: '版本或架构不兼容',
    UNAUTHORIZED_CAPABILITY: '未授权敏感能力',
  }
  return m[cat] || '目录预置'
}
function outboundLabel(mode?: string) {
  return mode === 'strict_proxy' ? '严格经代理' : '直连 WAN'
}
function taskTone(st: string): 'ok' | 'warn' | 'err' | 'info' {
  if (st === 'SUCCEEDED') return 'ok'
  if (st === 'FAILED') return 'err'
  if (st === 'INTERRUPTED') return 'warn'
  return 'info'
}

async function loadAll() {
  loading.value = true
  loadErr.value = ''
  try {
    const [aRes, pRes, tRes, tplRes] = await Promise.all([
      apiRequest<any>('/api/v1/apps'),
      apiRequest<any>('/api/v1/apps/publishers'),
      apiRequest<any>('/api/v1/apps/tasks'),
      apiRequest<any>('/api/v1/apps/compose/templates'),
    ])
    apps.value = aRes.apps || []
    publishers.value = pRes.publishers || pRes.keys || []
    tasks.value = (tRes.tasks || []).slice().reverse()
    const rawTpls = tplRes.templates
    composeTemplates.value = Array.isArray(rawTpls) ? rawTpls : Object.values(rawTpls || {})
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  } finally {
    loading.value = false
  }
}

async function controlApp(appID: string, action: string, name: string) {
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/control', { method: 'POST', body: JSON.stringify({ app_id: appID, action }) })
    notifySuccess(`${name} 已执行 ${action}`)
    await loadAll()
    notifyAppsChanged()
  } catch (e: any) {
    notifyError('控制应用失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function rollbackApp(app: any) {
  const ok = await confirmDanger({
    title: `回退 ${app.manifest.display_name}`,
    message: `确认将 ${app.manifest.display_name} 回退到上一个快照版本？`,
    confirmText: '确认回退',
  })
  if (!ok) return
  busy.value = true
  try {
    const r = await apiRequest<any>('/api/v1/apps/rollback', { method: 'POST', body: JSON.stringify({ app_id: app.manifest.app_id }) })
    notifySuccess(`${app.manifest.display_name} 已回退至 ${r.restored_version}`)
    await loadAll()
    notifyAppsChanged()
  } catch (e: any) {
    notifyError('版本回退失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

function openUninstallDialog(app: any) {
  uninstallTarget.value = app
  uninstallPurgeData.value = false
  uninstallDialogOpen.value = true
}

async function confirmUninstall() {
  if (!uninstallTarget.value) return
  busy.value = true
  try {
    const app = uninstallTarget.value
    await apiRequest('/api/v1/apps/uninstall', {
      method: 'POST',
      body: JSON.stringify({ app_id: app.manifest.app_id, purge_data: uninstallPurgeData.value }),
    })
    uninstallDialogOpen.value = false
    notifySuccess(`${app.manifest.display_name} 已卸载并撤销服务入口`)
    await loadAll()
    notifyAppsChanged()
  } catch (e: any) {
    notifyError('卸载应用失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function syncOnlineRepo() {
  busy.value = true
  try {
    const r = await apiRequest<any>('/api/v1/apps/repo/sync', { method: 'POST', body: JSON.stringify(repoForm) })
    repoApps.value = r.index?.apps || []
    const upd: Record<string, any> = {}
    for (const ra of repoApps.value) {
      const cur = apps.value.find((a) => a.manifest.app_id === ra.app_id)
      if (!cur || cur.install_state !== 'INSTALLED' || cur.installed_version !== ra.version) {
        upd[ra.app_id] = ra
      }
    }
    remoteUpdates.value = upd
    notifySuccess(`应用仓同步完成，发现 ${repoApps.value.length} 个已签名应用`)
  } catch (e: any) {
    notifyError('应用仓同步失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function installFromRepo(repoApp: any) {
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/install', {
      method: 'POST',
      body: JSON.stringify({
        manifest: repoApp,
        deb_url: repoApp.artifacts?.files?.[0]?.url || '',
        expected_sha256: repoApp.artifacts?.files?.[0]?.sha256 || '',
        outbound_mode: repoForm.outbound_mode,
        proxy_url: repoForm.proxy_url,
        eval: { integrity_valid: true, signature_crypt_valid: true },
      }),
    })
    notifySuccess(`${repoApp.display_name || repoApp.app_id} 已完成安装/升级`)
    await loadAll()
    notifyAppsChanged()
  } catch (e: any) {
    notifyError('在线安装失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

function onOfflineFilePicked(ev: Event) {
  const input = ev.target as HTMLInputElement
  const f = input.files?.[0]
  if (!f) return
  offlineForm.filename = f.name
  offlineForm.sizeBytes = f.size
  const reader = new FileReader()
  reader.onload = () => {
    const dataUrl = String(reader.result || '')
    const idx = dataUrl.indexOf(',')
    offlineForm.fileBase64 = idx >= 0 ? dataUrl.slice(idx + 1) : dataUrl
  }
  reader.readAsDataURL(f)
}

async function preflightOfflineDEB() {
  busy.value = true
  try {
    const manifest = JSON.parse(offlineForm.manifestJSON)
    const val = await apiRequest<any>('/api/v1/apps/validate-manifest', {
      method: 'POST',
      body: JSON.stringify({
        manifest,
        eval: { integrity_valid: true, signature_crypt_valid: false, admin_risk_confirmed: false },
      }),
    })
    if (val.trust?.allowed) {
      await executeOfflineDEBInstall(manifest, false)
    } else if (val.trust?.requires_risk_confirmation) {
      pendingRiskInstall.value = { manifest, trust: val.trust, expectedSHA: offlineForm.expectedSHA }
      riskAccepted.value = false
      riskDialogOpen.value = true
    } else {
      notifyError('离线包校验未通过', val.trust?.reason || val.schema_error || '不满足安装安全要求')
    }
  } catch (e: any) {
    notifyError('离线包预检失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function confirmRiskInstall() {
  if (!pendingRiskInstall.value) return
  await executeOfflineDEBInstall(pendingRiskInstall.value.manifest, true)
  riskDialogOpen.value = false
}

async function executeOfflineDEBInstall(manifest: any, riskConfirmed: boolean) {
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/install', {
      method: 'POST',
      body: JSON.stringify({
        manifest,
        deb_base64: offlineForm.fileBase64,
        expected_sha256: offlineForm.expectedSHA,
        eval: { integrity_valid: true, signature_crypt_valid: !riskConfirmed, admin_risk_confirmed: riskConfirmed },
      }),
    })
    notifySuccess(`${manifest.display_name || manifest.app_id} 离线安装成功`)
    await loadAll()
    notifyAppsChanged()
  } catch (e: any) {
    notifyError('离线安装失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function inspectOfflineBundle() {
  busy.value = true
  try {
    bundleInspectResult.value = await apiRequest<any>('/api/v1/apps/offline/inspect', {
      method: 'POST',
      body: JSON.stringify({
        bundle_base64: offlineForm.fileBase64,
        eval: { integrity_valid: true, admin_risk_confirmed: false },
      }),
    })
  } catch (e: any) {
    notifyError('离线包检验失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

function parseEnvText(txt: string): Record<string, string> {
  const out: Record<string, string> = {}
  for (const raw of txt.split('\n')) {
    const line = raw.trim()
    if (!line || line.startsWith('#')) continue
    const eq = line.indexOf('=')
    if (eq > 0) out[line.slice(0, eq).trim()] = line.slice(eq + 1).trim()
  }
  return out
}

function applyComposeTemplate(id: string) {
  const tpl = composeTemplates.value.find((t) => t.app_id === id)
  if (!tpl) return
  composeForm.app_id = tpl.app_id
  composeForm.display_name = tpl.display_name
  composeForm.compose_yaml = tpl.template_yaml || tpl.compose_yaml || ''
  composeForm.web_port = tpl.default_port || 0
  composeForm.runtime_outbound = tpl.default_runtime_outbound || 'direct_wan'
  composeForm.updater_outbound = tpl.default_updater_outbound || 'strict_proxy'
  if (tpl.default_env && typeof tpl.default_env === 'object') {
    composeForm.envText = Object.entries(tpl.default_env).map(([k, v]) => `${k}=${v}`).join('\n')
  }
}

async function validateComposeYAML() {
  busy.value = true
  try {
    composeValidation.value = await apiRequest<any>('/api/v1/apps/compose/validate', {
      method: 'POST',
      body: JSON.stringify({
        app_id: composeForm.app_id || 'custom-app',
        compose_yaml: composeForm.compose_yaml,
        env: parseEnvText(composeForm.envText),
      }),
    })
  } catch (e: any) {
    notifyError('Compose 安全检查失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function deployComposeApp() {
  if (!composeForm.app_id || !composeForm.compose_yaml) {
    notifyWarning('请填写应用 ID 与 Compose YAML')
    return
  }
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/install', {
      method: 'POST',
      body: JSON.stringify({
        generic_compose: {
          app_id: composeForm.app_id,
          display_name: composeForm.display_name || composeForm.app_id,
          compose_yaml: composeForm.compose_yaml,
          params: parseEnvText(composeForm.envText),
          runtime_outbound: composeForm.runtime_outbound,
          updater_outbound: composeForm.updater_outbound,
          web_port: composeForm.web_port,
        },
        outbound_mode: composeForm.updater_outbound,
        eval: { integrity_valid: true, admin_risk_confirmed: true },
      }),
    })
    notifySuccess(`${composeForm.display_name || composeForm.app_id} 已部署并注册服务入口`)
    await loadAll()
    notifyAppsChanged()
  } catch (e: any) {
    notifyError('Compose 部署失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function addPublisherKey() {
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/publishers/manage', {
      method: 'POST',
      body: JSON.stringify({
        action: 'import',
        key: { ...pubForm, scheme: 'minisign', official: false },
      }),
    })
    notifySuccess(`已导入发布者公钥 ${pubForm.key_id}`)
    pubForm.key_id = ''
    pubForm.publisher_id = ''
    pubForm.name = ''
    pubForm.public_key = ''
    await loadAll()
  } catch (e: any) {
    notifyError('导入公钥失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function revokePublisherKey(keyID: string) {
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/publishers/manage', {
      method: 'POST',
      body: JSON.stringify({ action: 'revoke', key_id: keyID }),
    })
    notifySuccess(`已撤销公钥 ${keyID}`)
    await loadAll()
  } catch (e: any) {
    notifyError('撤销公钥失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function openBackupDrawer(app: any) {
  backupTarget.value = app
  backupDrawerOpen.value = true
  try {
    const r = await apiRequest<any>('/api/v1/apps/backup/list', {
      method: 'POST',
      body: JSON.stringify({ app_id: app.manifest.app_id }),
    })
    appBackups.value = r.backups || []
  } catch {
    appBackups.value = []
  }
}

async function createAppBackup() {
  if (!backupTarget.value) return
  busy.value = true
  try {
    const r = await apiRequest<any>('/api/v1/apps/backup', {
      method: 'POST',
      body: JSON.stringify({ app_id: backupTarget.value.manifest.app_id, passphrase: backupPassphrase.value }),
    })
    notifySuccess(`已创建独立备份 ${r.file}`)
    await openBackupDrawer(backupTarget.value)
  } catch (e: any) {
    notifyError('创建备份失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function restoreAppBackup(file: string) {
  if (!backupTarget.value) return
  busy.value = true
  try {
    const r = await apiRequest<any>('/api/v1/apps/backup/restore', {
      method: 'POST',
      body: JSON.stringify({ app_id: backupTarget.value.manifest.app_id, file, passphrase: backupPassphrase.value }),
    })
    notifySuccess(`已恢复 ${r.restored_files} 个应用文件`)
  } catch (e: any) {
    notifyError('恢复备份失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

onMounted(loadAll)
</script>

<style scoped>
.sw-toolbar { display: flex; align-items: center; gap: 10px; margin-bottom: 14px; flex-wrap: wrap; }
.sw-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(320px, 1fr)); gap: 12px; }
.sw-card { background: var(--nx-surface, #fff); border: 1px solid var(--nx-border, #e5e7eb); border-radius: 10px; padding: 14px; display: flex; flex-direction: column; gap: 10px; }
.sw-card-head { display: flex; justify-content: space-between; align-items: flex-start; gap: 8px; }
.sw-name { font-size: 15px; font-weight: 600; color: var(--nx-ink, #111827); }
.sw-id { font-size: 12px; color: var(--nx-muted, #6b7280); margin-top: 2px; }
.sw-badges { display: flex; gap: 6px; flex-wrap: wrap; justify-content: flex-end; }
.sw-summary { font-size: 13px; color: var(--nx-muted, #4b5563); line-height: 1.45; }
.sw-kv { display: grid; grid-template-columns: 76px 1fr; gap: 4px 10px; font-size: 12.5px; color: var(--nx-muted, #4b5563); }
.sw-card-foot { display: flex; gap: 6px; flex-wrap: wrap; align-items: center; padding-top: 8px; border-top: 1px solid var(--nx-border, #e5e7eb); margin-top: auto; }
</style>
