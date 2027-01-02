<template>
  <div class="sw-center" v-loading="loading">
    <div class="nx-notice-bar" style="margin-bottom: 12px">
      <span>ⓘ</span>
      <div>
        NexVia 组件中心统一管理系统公共能力（如 Docker 走 Debian 软件源安装）、在线安装、离线安装与纯 Compose YAML 编排。基础路由默认不安装任何可选应用，应用独立备份与基础系统备份严格隔离。
      </div>
    </div>

    <div v-if="loadErr" class="nx-error-box">
      <span>{{ loadErr }}</span>
      <el-button size="small" type="danger" plain @click="loadAll">重试</el-button>
    </div>

    <el-tabs v-model="activeTab" type="border-card" class="sw-tabs">
      <!-- Tab 1: 应用目录与已安装 -->
      <el-tab-pane label="应用目录与已安装" name="apps">
        <div class="sw-toolbar">
          <el-radio-group v-model="filterMode" size="small">
            <el-radio-button value="all">全部 ({{ apps.length }})</el-radio-button>
            <el-radio-button value="installed">已安装 ({{ installedCount }})</el-radio-button>
            <el-radio-button value="available">可安装 ({{ apps.length - installedCount }})</el-radio-button>
          </el-radio-group>
          <span style="flex: 1" />
          <el-button size="small" plain @click="activeTab = 'url'">在线安装</el-button>
          <el-button size="small" plain @click="activeTab = 'offline'">离线安装</el-button>
          <el-button size="small" plain @click="activeTab = 'compose'">Compose 部署</el-button>
          <el-button size="small" @click="loadAll">
            <NxIcon name="refresh" :size="14" style="margin-right: 4px" />刷新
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
              </div>
            </div>

            <div class="sw-summary">{{ app.manifest.summary || '独立可选应用' }}</div>

            <div class="sw-kv">
              <span>当前版本</span><span class="nx-mono">{{ app.installed_version || app.manifest.version }}</span>
            </div>

            <div class="sw-card-foot">
              <template v-if="app.install_state !== 'INSTALLED'">
                <el-button
                  v-if="app.manifest.app_id === 'docker'"
                  size="small"
                  type="primary"
                  :disabled="!isSuperAdmin || busy"
                  :loading="busy"
                  @click="installDockerFromAPT"
                >通过 Debian 软件源安装</el-button>
                <el-button
                  v-else
                  size="small"
                  type="primary"
                  :disabled="!isSuperAdmin || busy"
                  @click="openAppInstallTab(app)"
                >
                  {{ app.manifest.deploy_type === 'docker_compose' ? 'Compose 部署' : '在线安装' }}
                </el-button>
                <el-button
                  v-if="app.manifest.app_id !== 'docker' && app.manifest.deploy_type !== 'docker_compose'"
                  size="small"
                  :disabled="!isSuperAdmin || busy"
                  @click="activeTab = 'offline'"
                >离线安装</el-button>
              </template>
              <template v-else-if="app.manifest.app_id === 'docker'">
                <el-button size="small" plain @click="loadAll">同步状态</el-button>
              </template>
              <template v-else>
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

        <!-- 统一布置于应用目录下方：已安装应用与系统公共能力状态列表 -->
        <el-card shadow="never" style="margin-top: 16px">
          <template #header>
            <div style="display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px">
              <div style="display: flex; align-items: center; gap: 8px">
                <strong>已安装应用与公共能力状态</strong>
                <StatusBadge :tone="installedStatusRows.length > 0 ? 'ok' : 'neutral'" :label="`${installedStatusRows.length} 项已就绪`" />
              </div>
              <div style="display: flex; gap: 8px">
                <el-button
                  v-if="isSuperAdmin && !dockerHost?.installed"
                  size="small"
                  type="primary"
                  plain
                  :loading="busy"
                  @click="installDockerFromAPT"
                >通过 Debian 软件源一键安装 Docker</el-button>
                <el-button size="small" @click="loadAll">刷新状态</el-button>
              </div>
            </div>
          </template>
          <el-table :data="installedStatusRows" size="small" border empty-text="当前未安装任何可选应用或 Docker 公共能力（基础软路由独立运行，不依赖可选应用）">
            <el-table-column prop="name" label="名称" min-width="150" show-overflow-tooltip />
            <el-table-column prop="kind" label="类别" width="120" />
            <el-table-column label="安装状态" width="95">
              <template #default="{ row }">
                <StatusBadge :tone="row.installed ? 'ok' : 'neutral'" :label="row.installed ? '已安装' : '未安装'" />
              </template>
            </el-table-column>
            <el-table-column label="运行状态" width="100">
              <template #default="{ row }">
                <StatusBadge :tone="row.runTone" :label="row.runLabel" />
              </template>
            </el-table-column>
            <el-table-column prop="version" label="版本" min-width="150" show-overflow-tooltip>
              <template #default="{ row }"><span class="nx-mono">{{ row.version || '-' }}</span></template>
            </el-table-column>
            <el-table-column label="运行出站" width="115">
              <template #default="{ row }">
                <el-select
                  v-if="row.configurableOutbound"
                  :model-value="row.runtimeOutbound"
                  size="small"
                  :disabled="!isSuperAdmin || busy"
                  @change="(v: string) => saveAppOutbound(row.id, v, row.updaterOutbound)"
                >
                  <el-option label="直连" value="direct_wan" />
                  <el-option label="代理" value="strict_proxy" />
                </el-select>
                <span v-else class="muted">直连</span>
              </template>
            </el-table-column>
            <el-table-column label="更新出站" width="115">
              <template #default="{ row }">
                <el-select
                  v-if="row.configurableOutbound"
                  :model-value="row.updaterOutbound"
                  size="small"
                  :disabled="!isSuperAdmin || busy"
                  @change="(v: string) => saveAppOutbound(row.id, row.runtimeOutbound, v)"
                >
                  <el-option label="直连" value="direct_wan" />
                  <el-option label="代理" value="strict_proxy" />
                </el-select>
                <span v-else class="muted">软件源</span>
              </template>
            </el-table-column>
            <el-table-column prop="detail" label="说明" min-width="150" show-overflow-tooltip />
            <el-table-column label="维护操作" width="195" fixed="right">
              <template #default="{ row }">
                <div v-if="row.appObj" style="display: flex; align-items: center; gap: 6px; flex-wrap: nowrap">
                  <el-button size="small" type="primary" link @click="openDeployDrawer(row.appObj)">部署配置</el-button>
                  <el-button size="small" link :disabled="!isSuperAdmin || busy" @click="upgradeApp(row.appObj)">更新</el-button>
                  <el-dropdown trigger="click" @command="(cmd: string) => onInstalledRowCommand(cmd, row.appObj)">
                    <el-button size="small" link :disabled="busy">更多 ▾</el-button>
                    <template #dropdown>
                      <el-dropdown-menu>
                        <el-dropdown-item command="rollback" :disabled="!isSuperAdmin">版本回退</el-dropdown-item>
                        <el-dropdown-item command="backup" :disabled="readonly">备份与恢复</el-dropdown-item>
                        <el-dropdown-item command="uninstall" divided :disabled="!isSuperAdmin" style="color: var(--el-color-danger)">卸载应用</el-dropdown-item>
                      </el-dropdown-menu>
                    </template>
                  </el-dropdown>
                </div>
                <span v-else class="muted">—</span>
              </template>
            </el-table-column>
          </el-table>
          <div class="nx-field-hint" style="margin-top: 8px">
            已安装应用的运行出站与拉取/更新出站可在此独立调整；选择「代理」时，若代理服务不可用将报错中止，不会自动降级为直连。
          </div>
        </el-card>
      </el-tab-pane>

      <!-- Tab 2: 在线安装 -->
      <el-tab-pane label="在线安装" name="url">
        <div class="nx-notice-bar" style="margin-bottom: 12px">
          <span>ⓘ</span>
          <div>
            直接粘贴 .deb 下载链接（如 GitHub Releases 直链），后台按所选出站自动拉取、解析包信息并计算 SHA256，无需先手动下载再上传；安装前由超级管理员确认风险即可执行。
          </div>
        </div>

        <el-form label-width="140px" size="small" style="max-width: 820px; margin-bottom: 14px">
          <el-form-item label="安装包下载链接">
            <el-input
              v-model="urlForm.url"
              placeholder="https://github.com/owner/repo/releases/download/v1.0.0/app_amd64.deb"
              clearable
            />
          </el-form-item>
          <el-form-item label="拉取出站策略">
            <div>
              <el-select v-model="urlForm.outbound_mode" style="width: 220px">
                <el-option label="直连" value="direct_wan" />
                <el-option label="代理" value="strict_proxy" />
              </el-select>
              <div class="nx-field-hint">选择「代理」时，若代理服务不可用将报错中止，不会自动降级为直连。</div>
            </div>
          </el-form-item>
          <el-form-item v-if="urlForm.outbound_mode === 'strict_proxy'" label="代理地址">
            <el-input v-model="urlForm.proxy_url" placeholder="http://127.0.0.1:7890" style="width: 300px" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" :disabled="!isSuperAdmin || busy || !urlForm.url.trim()" :loading="busy" @click="inspectUrlDeb">
              获取并解析包信息
            </el-button>
          </el-form-item>
        </el-form>

        <el-card v-if="urlInspect" shadow="never" style="max-width: 820px">
          <template #header>
            <div style="display: flex; align-items: center; justify-content: space-between">
              <span>已解析安装包信息（请核对后确认安装）</span>
              <StatusBadge :tone="urlInspect.arch_ok ? 'ok' : 'err'" :label="urlInspect.arch_ok ? `架构匹配 (${urlInspect.architecture})` : `架构不兼容 (${urlInspect.architecture})`" />
            </div>
          </template>
          <el-descriptions :column="2" border size="small" style="margin-bottom: 12px">
            <el-descriptions-item label="包名"><span class="nx-mono">{{ urlInspect.package }}</span></el-descriptions-item>
            <el-descriptions-item label="版本"><span class="nx-mono">{{ urlInspect.version }}</span></el-descriptions-item>
            <el-descriptions-item label="大小"><span class="nx-mono">{{ formatSize(urlInspect.size_bytes) }}</span></el-descriptions-item>
            <el-descriptions-item label="维护者">{{ urlInspect.maintainer || '-' }}</el-descriptions-item>
            <el-descriptions-item label="SHA256 摘要" :span="2"><span class="nx-mono">{{ urlInspect.sha256 }}</span></el-descriptions-item>
            <el-descriptions-item label="简介" :span="2">{{ urlInspect.description || '-' }}</el-descriptions-item>
          </el-descriptions>
          <el-alert v-if="urlInspect.warning" type="error" :title="urlInspect.warning" show-icon :closable="false" style="margin-bottom: 10px" />
          <div style="display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 10px">
            <el-checkbox v-model="urlRiskAccepted">我已核实该远程安装包的来源与 SHA256，确认自行承担 DEB 宿主机安装风险</el-checkbox>
            <el-button
              type="warning"
              size="small"
              :disabled="!isSuperAdmin || busy || !urlInspect.arch_ok || !urlRiskAccepted"
              :loading="busy"
              @click="installFromUrl"
            >确认风险并在线安装</el-button>
          </div>
        </el-card>
      </el-tab-pane>

      <!-- Tab 3: 离线安装 -->
      <el-tab-pane label="离线安装" name="offline">
        <div class="offline-fill-wrap">
          <el-card shadow="never" style="margin-bottom: 14px">
            <template #header>本地 .deb 离线安装（自动提取元数据，无需手写配置文件）</template>
            <el-form label-width="130px" size="small" style="max-width: 760px">
              <el-form-item label="选择本地 .deb">
                <input type="file" accept=".deb" @change="onOfflineFilePicked" />
                <div v-if="offlineForm.filename" class="nx-mono" style="font-size: 12px; margin-top: 4px; color: var(--nx-muted)">
                  已选择：{{ offlineForm.filename }}（{{ formatSize(offlineForm.sizeBytes) }}）
                </div>
              </el-form-item>
            </el-form>

            <template v-if="offlineInspect">
              <el-descriptions :column="2" border size="small" style="margin: 10px 0">
                <el-descriptions-item label="包名"><span class="nx-mono">{{ offlineInspect.package }}</span></el-descriptions-item>
                <el-descriptions-item label="版本"><span class="nx-mono">{{ offlineInspect.version }}</span></el-descriptions-item>
                <el-descriptions-item label="架构">
                  <StatusBadge :tone="offlineInspect.arch_ok ? 'ok' : 'err'" :label="offlineInspect.architecture" />
                </el-descriptions-item>
                <el-descriptions-item label="SHA256"><span class="nx-mono">{{ offlineInspect.sha256 }}</span></el-descriptions-item>
                <el-descriptions-item label="简介" :span="2">{{ offlineInspect.description || '-' }}</el-descriptions-item>
              </el-descriptions>
              <div style="display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 10px">
                <el-checkbox v-model="offlineRiskAccepted">我已核实该离线包的来源与 SHA256，确认自行承担 DEB 宿主机安装风险</el-checkbox>
                <el-button
                  type="warning"
                  size="small"
                  :disabled="!isSuperAdmin || busy || !offlineInspect.arch_ok || !offlineRiskAccepted"
                  :loading="busy"
                  @click="installOfflineDeb"
                >确认风险并离线安装</el-button>
              </div>
            </template>
          </el-card>

          <el-card shadow="never" class="tasks-fill-card">
            <template #header>应用安装与生命周期任务记录</template>
            <el-table :data="tasks" size="small" border empty-text="暂无应用安装或生命周期任务记录" style="width: 100%; flex: 1">
              <el-table-column prop="task_id" label="任务 ID" width="180" show-overflow-tooltip />
              <el-table-column prop="app_id" label="应用 ID" width="120" show-overflow-tooltip />
              <el-table-column prop="action" label="动作" width="90" />
              <el-table-column label="状态" width="100">
                <template #default="{ row }">
                  <StatusBadge :tone="taskTone(row.status)" :label="taskLabel(row.status)" />
                </template>
              </el-table-column>
              <el-table-column label="开始时间" width="160">
                <template #default="{ row }"><span class="nx-mono">{{ formatLocalDateTime(row.started_at_utc) }}</span></template>
              </el-table-column>
              <el-table-column prop="error" label="结果与说明" min-width="180" show-overflow-tooltip />
            </el-table>
          </el-card>
        </div>
      </el-tab-pane>

      <!-- Tab 4: 纯 Compose YAML 部署（排在最后） -->
      <el-tab-pane label="Compose 部署" name="compose">
        <div class="nx-notice-bar" style="margin-bottom: 12px">
          <span>ⓘ</span>
          <div>
            直接填写应用名称与标准 Docker Compose YAML（环境变量、端口与数据卷全部直接在 YAML 中配置，无需额外 .env 框），运行期默认不向 WAN 暴露。
          </div>
        </div>

        <el-form label-width="120px" size="small">
          <div style="display: flex; gap: 12px; flex-wrap: wrap; margin-bottom: 4px">
            <el-form-item label="应用名称" style="flex: 1; min-width: 240px; max-width: 400px">
              <el-input v-model="composeForm.display_name" placeholder="例如 Sub-Store" @input="autoFillComposeId" />
            </el-form-item>
            <el-form-item label="预置模板" style="min-width: 260px">
              <el-select v-model="selectedTemplateId" placeholder="可选：加载预置模板" clearable style="width: 240px" @change="applyComposeTemplate">
                <el-option v-for="tpl in composeTemplates" :key="tpl.app_id" :label="`${tpl.display_name} (${tpl.app_id})`" :value="tpl.app_id" />
              </el-select>
            </el-form-item>
          </div>

          <div v-if="selectedTemplateMeta" class="nx-notice-bar" style="margin: 0 0 12px 120px">
            <span>ⓘ</span>
            <div>
              <div><strong>{{ selectedTemplateMeta.display_name }}</strong>：{{ selectedTemplateMeta.summary }}</div>
              <div style="font-size: 12px; color: var(--nx-muted); margin-top: 2px">
                来源：{{ selectedTemplateMeta.image_source }} · {{ selectedTemplateMeta.version_note }}
              </div>
            </div>
          </div>

          <el-form-item label="Compose YAML">
            <el-input
              v-model="composeForm.compose_yaml"
              type="textarea"
              :rows="16"
              class="compose-yaml-input"
              placeholder="粘贴标准 docker-compose.yml（环境变量请直接写在 services.<name>.environment 中）"
            />
          </el-form-item>

          <el-collapse style="margin: 0 0 14px 120px">
            <el-collapse-item title="高级选项（可选：应用 ID、管理端口与出站策略）" name="adv">
              <div style="display: flex; gap: 12px; flex-wrap: wrap">
                <el-form-item label="稳定应用 ID" label-width="95px">
                  <el-input v-model="composeForm.app_id" placeholder="自动生成，如 sub-store" style="width: 220px" />
                </el-form-item>
                <el-form-item label="管理端口" label-width="80px">
                  <el-input-number v-model="composeForm.web_port" :min="0" :max="65535" />
                </el-form-item>
                <el-form-item label="运行出站" label-width="80px">
                  <el-select v-model="composeForm.runtime_outbound" style="width: 140px">
                    <el-option label="直连" value="direct_wan" />
                    <el-option label="代理" value="strict_proxy" />
                  </el-select>
                </el-form-item>
                <el-form-item label="拉取出站" label-width="80px">
                  <el-select v-model="composeForm.updater_outbound" style="width: 140px">
                    <el-option label="直连" value="direct_wan" />
                    <el-option label="代理" value="strict_proxy" />
                  </el-select>
                </el-form-item>
              </div>
            </el-collapse-item>
          </el-collapse>

          <el-form-item>
            <el-button :loading="busy" @click="validateComposeYAML">执行配置安全检查</el-button>
            <el-button type="primary" :disabled="!isSuperAdmin || busy" :loading="busy" @click="deployComposeApp">部署并注册服务入口</el-button>
          </el-form-item>
        </el-form>

        <div v-if="composeValidation" class="nx-notice-bar" :class="composeValidation.admitted ? 'ok' : 'err'" style="margin-top: 8px">
          <StatusBadge :tone="composeValidation.admitted ? 'ok' : 'err'" :label="composeValidation.admitted ? '安全检查通过' : '安全检查未通过'" />
          <div style="margin-left: 4px">{{ composeValidationText }}</div>
        </div>
      </el-tab-pane>
    </el-tabs>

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
        <el-button type="primary" :disabled="!isSuperAdmin || busy" @click="createAppBackup">创建独立备份</el-button>
      </el-form>
      <el-table :data="appBackups" size="small" border empty-text="尚无独立备份记录">
        <el-table-column prop="file" label="备份文件" min-width="200" />
        <el-table-column prop="size_bytes" label="大小 (B)" width="90" />
        <el-table-column label="操作" width="90">
          <template #default="{ row }">
            <el-button size="small" type="warning" link :disabled="!isSuperAdmin || busy" @click="restoreAppBackup(row.file)">恢复</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-drawer>

    <!-- 统一应用部署配置抽屉（Compose YAML / 更新来源 / 出站策略 / 部署级参数） -->
    <el-drawer
      v-model="deployDrawerOpen"
      :title="`部署配置：${deployTarget?.manifest?.display_name || ''}`"
      size="min(760px, 100vw)"
    >
      <div v-if="deployTarget" v-loading="deployLoading" style="display: flex; flex-direction: column; gap: 14px">
        <el-card shadow="never">
          <template #header>
            <div style="display: flex; align-items: center; justify-content: space-between; gap: 8px">
              <strong>出站策略与版本维护</strong>
              <el-button size="small" type="primary" plain :disabled="!isSuperAdmin || busy" :loading="busy" @click="upgradeApp(deployTarget)">立即检查并更新</el-button>
            </div>
          </template>
          <el-descriptions :column="2" border size="small">
            <el-descriptions-item label="应用标识"><span class="nx-mono">{{ deployTarget.manifest.app_id }}</span></el-descriptions-item>
            <el-descriptions-item label="部署方式">
              <StatusBadge tone="info" :label="deployTarget.manifest.deploy_type === 'docker_compose' ? 'Docker Compose' : '原生服务 (DEB)'" />
            </el-descriptions-item>
            <el-descriptions-item label="运行出站">
              <el-select v-model="deployRuntimeOutbound" size="small" style="width: 120px" :disabled="!isSuperAdmin || busy" @change="saveDeployOutbound">
                <el-option label="直连" value="direct_wan" />
                <el-option label="代理" value="strict_proxy" />
              </el-select>
            </el-descriptions-item>
            <el-descriptions-item label="更新出站">
              <el-select v-model="deployUpdaterOutbound" size="small" style="width: 120px" :disabled="!isSuperAdmin || busy" @change="saveDeployOutbound">
                <el-option label="直连" value="direct_wan" />
                <el-option label="代理" value="strict_proxy" />
              </el-select>
            </el-descriptions-item>
          </el-descriptions>
          <div class="nx-field-hint" style="margin-top: 8px">选择「代理」时，若代理服务不可用将报错中止，不会自动降级为直连。</div>
        </el-card>

        <!-- Compose 类应用：Compose YAML 唯一配置源 -->
        <el-card v-if="deployTarget.manifest.deploy_type === 'docker_compose'" shadow="never">
          <template #header>
            <div style="display: flex; align-items: center; justify-content: space-between; gap: 8px">
              <strong>Compose 部署配置</strong>
              <el-button size="small" plain :disabled="readonly || busy" @click="resetDeployComposeTemplate">重置官方默认模板</el-button>
            </div>
          </template>
          <el-input v-model="deployComposeYAML" type="textarea" :rows="16" :disabled="readonly" class="compose-yaml-input" />
          <div style="display: flex; gap: 8px; margin-top: 10px; flex-wrap: wrap">
            <el-button size="small" :loading="busy" @click="validateDeployCompose">配置安全检查</el-button>
            <el-button size="small" type="primary" :disabled="!isSuperAdmin || busy" :loading="busy" @click="applyDeployCompose">应用部署配置</el-button>
          </div>
          <div v-if="deployComposeCheck" class="nx-notice-bar" :class="deployComposeCheck.admitted ? 'ok' : 'err'" style="margin-top: 10px">
            <StatusBadge :tone="deployComposeCheck.admitted ? 'ok' : 'err'" :label="deployComposeCheck.admitted ? '安全检查通过' : '安全检查未通过'" />
            <div style="margin-left: 6px">{{ deployComposeCheckText }}</div>
          </div>
        </el-card>

        <!-- 原生应用：非硬编码更新来源 -->
        <template v-else>
          <AppUpdateSourcePanel
            :app-id="deployTarget.manifest.app_id"
            :role="role"
            :source="appSources[deployTarget.manifest.app_id]"
            @updated="loadAll"
          />
        </template>
      </div>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from './api'
import AppUpdateSourcePanel from './AppUpdateSourcePanel.vue'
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
const filterMode = ref('all')

const dockerHost = ref<any>(null)
const apps = ref<any[]>([])
const tasks = ref<any[]>([])
const composeTemplates = ref<any[]>([])
const appSources = ref<Record<string, any>>({})
const selectedTemplateId = ref('')
const composeValidation = ref<any>(null)

const deployDrawerOpen = ref(false)
const deployLoading = ref(false)
const deployTarget = ref<any>(null)
const deployRuntimeOutbound = ref('direct_wan')
const deployUpdaterOutbound = ref('strict_proxy')
const deployComposeYAML = ref('')
const deployComposeCheck = ref<any>(null)
const deployDdnsPort = ref(9876)
const deployDdnsInterval = ref(300)

const deployComposeCheckText = computed(() => {
  if (!deployComposeCheck.value) return ''
  if (!deployComposeCheck.value.admitted) {
    return (deployComposeCheck.value.violations || []).join('；') || deployComposeCheck.value.error || '配置存在安全违规，请调整后重试'
  }
  const hasRolling = (deployComposeCheck.value.warnings || []).some((w: string) => w.includes('WARN_COMPOSE_MUTABLE_TAG'))
  return hasRolling
    ? '配置符合安全规范，可应用部署（使用滚动标签镜像，部署后将记录实际摘要并在重启时固定版本）。'
    : '配置符合安全规范，端口与目录隔离均已校验通过，可应用部署。'
})

const urlForm = reactive({ url: '', outbound_mode: 'direct_wan', proxy_url: '' })
const urlInspect = ref<any>(null)
const urlRiskAccepted = ref(false)

const composeForm = reactive({
  app_id: '',
  display_name: '',
  web_port: 0,
  runtime_outbound: 'direct_wan',
  updater_outbound: 'strict_proxy',
  compose_yaml: '',
})

const offlineForm = reactive({ filename: '', sizeBytes: 0, fileBase64: '' })
const offlineInspect = ref<any>(null)
const offlineRiskAccepted = ref(false)

const uninstallDialogOpen = ref(false)
const uninstallTarget = ref<any>(null)
const uninstallPurgeData = ref(false)

const backupDrawerOpen = ref(false)
const backupTarget = ref<any>(null)
const backupPassphrase = ref('')
const appBackups = ref<any[]>([])

const installedCount = computed(() => apps.value.filter((a) => a.install_state === 'INSTALLED').length)
const filteredApps = computed(() => {
  if (filterMode.value === 'installed') return apps.value.filter((a) => a.install_state === 'INSTALLED')
  if (filterMode.value === 'available') return apps.value.filter((a) => a.install_state !== 'INSTALLED')
  return apps.value
})
const selectedTemplateMeta = computed(() => composeTemplates.value.find((t) => t.app_id === selectedTemplateId.value) || null)

const composeValidationText = computed(() => {
  if (!composeValidation.value) return ''
  if (!composeValidation.value.admitted) {
    return (composeValidation.value.violations || []).join('；') || composeValidation.value.error || '配置存在安全违规，请调整后重试'
  }
  const hasRolling = (composeValidation.value.warnings || []).some((w: string) => w.includes('WARN_COMPOSE_MUTABLE_TAG'))
  return hasRolling
    ? '配置符合安全规范，可应用部署（使用滚动标签镜像，部署后将记录实际摘要并在重启时固定版本）。'
    : '配置符合安全规范，端口与目录隔离均已校验通过，可应用部署。'
})

const installedStatusRows = computed(() => {
  const rows: Array<{
    id: string
    name: string
    kind: string
    installed: boolean
    runTone: 'ok' | 'warn' | 'err' | 'neutral'
    runLabel: string
    version: string
    detail: string
    configurableOutbound: boolean
    runtimeOutbound: string
    updaterOutbound: string
    appObj?: any
  }> = []
  if (dockerHost.value?.installed) {
    const svc = dockerHost.value.service_state || 'unknown'
    const runT: 'ok' | 'warn' | 'err' | 'neutral' = svc === 'active' ? 'ok' : svc === 'failed' ? 'err' : 'neutral'
    const runL = svc === 'active' ? '运行中' : svc === 'inactive' ? '已停止' : svc === 'failed' ? '异常' : svc
    const verParts = [dockerHost.value.docker_version, dockerHost.value.compose_version].filter(Boolean)
    rows.push({
      id: 'docker',
      name: 'Docker / Docker Compose',
      kind: '系统公共能力',
      installed: true,
      runTone: runT,
      runLabel: runL,
      version: verParts.join(' · ') || '-',
      detail: `${dockerHost.value.install_source || 'Debian 软件源 (APT)'} · 防火墙隔离：${dockerHost.value.bridge_nf_isolated ? '已开启' : '待检查'}`,
      configurableOutbound: false,
      runtimeOutbound: 'direct_wan',
      updaterOutbound: 'direct_wan',
    })
  }
  for (const app of apps.value) {
    if (app.install_state !== 'INSTALLED') continue
    if (app.manifest.app_id === 'docker' && dockerHost.value?.installed) continue
    rows.push({
      id: app.manifest.app_id,
      name: app.manifest.display_name,
      kind: app.manifest.deploy_type === 'docker_compose' ? 'Compose 应用' : 'DEB 应用',
      installed: true,
      runTone: runTone(app.run_state, app.install_state),
      runLabel: runLabel(app.run_state, app.install_state),
      version: app.installed_version || app.manifest.version || '-',
      detail: app.manifest.summary || '独立可选应用',
      configurableOutbound: true,
      runtimeOutbound: app.manifest.runtime?.outbound_defaults?.runtime || 'direct_wan',
      updaterOutbound: app.manifest.runtime?.outbound_defaults?.updater || 'strict_proxy',
      appObj: app,
    })
  }
  return rows
})

async function saveAppOutbound(appID: string, runtimeMode: string, updaterMode: string) {
  busy.value = true
  try {
    await apiRequest('/api/v1/components/configure', {
      method: 'POST',
      body: JSON.stringify({
        id: appID,
        config: {
          runtime_outbound: { mode: runtimeMode },
          updater_outbound: { mode: updaterMode },
        },
      }),
    })
    notifySuccess('已更新应用出站策略')
    await loadAll()
  } catch (e: any) {
    notifyError('更新应用出站策略失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

function openAppInstallTab(app: any) {
  if (app.manifest.deploy_type === 'docker_compose') {
    activeTab.value = 'compose'
    if (composeTemplates.value.some((t) => t.app_id === app.manifest.app_id)) {
      selectedTemplateId.value = app.manifest.app_id
      applyComposeTemplate(app.manifest.app_id)
    }
    return
  }
  activeTab.value = 'url'
}

function formatSize(n?: number): string {
  const b = Number(n || 0)
  if (b >= 1024 * 1024) return `${(b / (1024 * 1024)).toFixed(2)} MB`
  if (b >= 1024) return `${(b / 1024).toFixed(1)} KB`
  return `${b} B`
}

function installLabel(s?: string) {
  return s === 'INSTALLED' ? '已安装' : '未安装'
}
function runLabel(s?: string, inst?: string) {
  if (inst !== 'INSTALLED') return '未运行'
  if (s === 'RUNNING') return '运行中'
  if (s === 'STOPPED') return '已停止'
  return s || '未知'
}
function runTone(s?: string, inst?: string): 'ok' | 'warn' | 'err' | 'neutral' {
  if (inst !== 'INSTALLED') return 'neutral'
  if (s === 'RUNNING') return 'ok'
  if (s === 'STOPPED') return 'neutral'
  return 'warn'
}
function outboundLabel(m?: string) {
  return m === 'strict_proxy' ? '代理' : '直连'
}
function taskLabel(s?: string): string {
  const u = String(s || '').toUpperCase()
  if (u === 'SUCCEEDED') return '成功'
  if (u === 'FAILED') return '失败'
  if (u === 'RUNNING' || u === 'IN_PROGRESS') return '进行中'
  if (u === 'ROLLED_BACK') return '已回退'
  if (u === 'PENDING') return '等待中'
  return s || '未知'
}
function taskTone(s?: string): 'ok' | 'warn' | 'err' | 'info' {
  if (s === 'SUCCEEDED') return 'ok'
  if (s === 'FAILED') return 'err'
  if (s === 'RUNNING') return 'info'
  return 'warn'
}

async function loadAll() {
  loading.value = true
  loadErr.value = ''
  try {
    const [appRes, taskRes, tplRes, dockerRes, srcRes] = await Promise.all([
      apiRequest<any>('/api/v1/apps'),
      apiRequest<any>('/api/v1/apps/tasks'),
      apiRequest<any>('/api/v1/apps/compose/templates'),
      apiRequest<any>('/api/v1/system/docker/status').catch(() => null),
      apiRequest<any>('/api/v1/apps/sources').catch(() => null),
    ])
    apps.value = appRes?.apps || []
    tasks.value = (taskRes?.tasks || []).slice().reverse()
    const rawTpls = tplRes?.templates
    composeTemplates.value = Array.isArray(rawTpls) ? rawTpls : rawTpls && typeof rawTpls === 'object' ? Object.values(rawTpls) : []
    dockerHost.value = dockerRes
    appSources.value = srcRes?.sources || {}

    try {
      const pendingApp = window.sessionStorage.getItem('nexvia_open_deploy_app')
      if (pendingApp) {
        window.sessionStorage.removeItem('nexvia_open_deploy_app')
        const found = apps.value.find((a) => a?.manifest?.app_id === pendingApp)
        if (found) {
          activeTab.value = 'apps'
          void openDeployDrawer(found)
        }
      }
    } catch {
      // ignore storage errors
    }
  } catch (e: any) {
    loadErr.value = formatErrorMessage(e)
  } finally {
    loading.value = false
  }
}

async function installDockerFromAPT() {
  const ok = await confirmDanger({
    title: '通过 Debian 软件源安装 Docker',
    message: '将通过系统已配置的 Debian 软件源执行 apt-get install docker.io docker-compose，并自动开启网桥防火墙隔离。确认继续？',
    confirmText: '确认安装',
  })
  if (!ok) return
  busy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/system/docker/install-apt', { method: 'POST', body: '{}' })
    dockerHost.value = res.status || dockerHost.value
    notifySuccess('Docker 已通过 Debian 软件源安装完成')
    await loadAll()
  } catch (e: any) {
    notifyError('安装 Docker 失败', formatErrorMessage(e))
    await loadAll()
  } finally {
    busy.value = false
  }
}

async function inspectUrlDeb() {
  busy.value = true
  urlInspect.value = null
  urlRiskAccepted.value = false
  try {
    urlInspect.value = await apiRequest<any>('/api/v1/apps/url/inspect', {
      method: 'POST',
      body: JSON.stringify(urlForm),
    })
    notifySuccess(`已解析 ${urlInspect.value.package} (${urlInspect.value.version})`)
  } catch (e: any) {
    notifyError('在线拉取解析失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function installFromUrl() {
  if (!urlInspect.value) return
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/url/install', {
      method: 'POST',
      body: JSON.stringify({
        ...urlForm,
        expected_sha256: urlInspect.value.sha256,
        risk_accepted: urlRiskAccepted.value,
      }),
    })
    notifySuccess(`已成功在线安装 ${urlInspect.value.package}`)
    urlInspect.value = null
    urlRiskAccepted.value = false
    await loadAll()
  } catch (e: any) {
    notifyError('在线安装失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

function autoFillComposeId() {
  if (!composeForm.app_id && composeForm.display_name.trim()) {
    const slug = composeForm.display_name
      .trim()
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/^-|-$/g, '')
    if (slug) composeForm.app_id = slug
  }
}

function applyComposeTemplate(id: string) {
  const tpl = composeTemplates.value.find((t) => t.app_id === id)
  if (!tpl) return
  composeForm.app_id = tpl.app_id
  composeForm.display_name = tpl.display_name
  composeForm.web_port = Number(tpl.web_port || 0)
  composeForm.runtime_outbound = tpl.runtime_outbound || 'direct_wan'
  composeForm.updater_outbound = tpl.updater_outbound || 'strict_proxy'
  composeForm.compose_yaml = tpl.compose_yaml || tpl.template_yaml || ''
  composeValidation.value = null
}

async function validateComposeYAML() {
  if (!composeForm.compose_yaml.trim()) {
    notifyWarning('请先填写 Compose YAML 内容')
    return
  }
  autoFillComposeId()
  busy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/apps/compose/validate', {
      method: 'POST',
      body: JSON.stringify({
        app_id: composeForm.app_id || 'custom-compose',
        compose_yaml: composeForm.compose_yaml,
        env: {},
      }),
    })
    composeValidation.value = res?.report ? { ...res.report, error: res.error } : res
  } catch (e: any) {
    notifyError('Compose 检查失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function confirmComposeDeployment(request: Record<string, any>) {
  const preview = await apiRequest<any>('/api/v1/apps/install', {
    method: 'POST',
    body: JSON.stringify({ ...request, preview: true }),
  })
  const digest = preview.artifact_sha256 || ''
  if (!/^[a-f0-9]{64}$/i.test(digest)) throw new Error('部署镜像摘要缺失')
  const images = Object.entries(preview.images || {}).map(([name, image]: [string, any]) =>
    `${name}: ${image.source_ref} ${image.manifest_digest || image.image_id}`).join('\n')
  const ok = await confirmDanger({
    title: '确认 Compose 部署',
    message: `配置与镜像清单 SHA256 ${digest}。\n${images}\n请确认全部镜像来源和运行风险。`,
    confirmText: '已核对摘要并确认风险',
  })
  if (!ok) return false
  await apiRequest('/api/v1/apps/install', {
    method: 'POST',
    body: JSON.stringify({ ...request, confirmed_sha256: digest, admin_risk_confirmed: true }),
  })
  return true
}

async function deployComposeApp() {
  if (!composeForm.display_name.trim() || !composeForm.compose_yaml.trim()) {
    notifyWarning('请填写应用名称与 Compose YAML')
    return
  }
  autoFillComposeId()
  busy.value = true
  try {
    const request = {
        generic_compose: {
          app_id: composeForm.app_id || `app-${Date.now()}`,
          display_name: composeForm.display_name.trim(),
          web_port: composeForm.web_port,
          runtime_outbound: composeForm.runtime_outbound,
          updater_outbound: composeForm.updater_outbound,
        },
        compose_yaml: composeForm.compose_yaml,
        compose_env: {},
        outbound_mode: composeForm.updater_outbound,
    }
    if (!await confirmComposeDeployment(request)) return
    notifySuccess(`Compose 应用「${composeForm.display_name}」部署成功`)
    await loadAll()
  } catch (e: any) {
    notifyError('Compose 部署失败', formatErrorMessage(e))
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
  offlineInspect.value = null
  offlineRiskAccepted.value = false
  const reader = new FileReader()
  reader.onload = async () => {
    const s = String(reader.result || '')
    const i = s.indexOf(',')
    offlineForm.fileBase64 = i >= 0 ? s.slice(i + 1) : s
    busy.value = true
    try {
      offlineInspect.value = await apiRequest<any>('/api/v1/apps/deb/inspect', {
        method: 'POST',
        body: JSON.stringify({ deb_base64: offlineForm.fileBase64 }),
      })
    } catch (e: any) {
      notifyError('解析 .deb 安装包失败', formatErrorMessage(e))
    } finally {
      busy.value = false
    }
  }
  reader.readAsDataURL(f)
}

async function installOfflineDeb() {
  if (!offlineInspect.value || !offlineForm.fileBase64) return
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/install', {
      method: 'POST',
      body: JSON.stringify({
        manifest: {
          schema_version: '1.0',
          app_id: offlineInspect.value.package,
          display_name: offlineInspect.value.package,
          version: offlineInspect.value.version,
          deploy_type: 'deb',
          summary: offlineInspect.value.description,
        },
        deb_base64: offlineForm.fileBase64,
        expected_sha256: offlineInspect.value.sha256,
        confirmed_sha256: offlineInspect.value.sha256,
        admin_risk_confirmed: offlineRiskAccepted.value,
      }),
    })
    notifySuccess(`已成功安装离线包 ${offlineInspect.value.package}`)
    offlineInspect.value = null
    offlineRiskAccepted.value = false
    await loadAll()
  } catch (e: any) {
    notifyError('离线安装失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function controlApp(appID: string, action: string, name: string) {
  busy.value = true
  const actionLabels: Record<string, string> = { start: '启动', stop: '停止', restart: '重启', enable: '启用', disable: '停用' }
  try {
    await apiRequest('/api/v1/apps/control', { method: 'POST', body: JSON.stringify({ app_id: appID, action }) })
    notifySuccess(`${name} 已${actionLabels[action] || action}`)
    await loadAll()
  } catch (e: any) {
    notifyError(`${actionLabels[action] || action} ${name} 失败`, formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function rollbackApp(app: any) {
  const ok = await confirmDanger({
    title: `回退 ${app.manifest.display_name}`,
    message: '确认回退至上一个已缓存版本？',
    confirmText: '确认回退',
  })
  if (!ok) return
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/rollback', { method: 'POST', body: JSON.stringify({ app_id: app.manifest.app_id }) })
    notifySuccess(`${app.manifest.display_name} 已回退`)
    await loadAll()
  } catch (e: any) {
    notifyError('回退失败', formatErrorMessage(e))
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
    await apiRequest('/api/v1/apps/uninstall', {
      method: 'POST',
      body: JSON.stringify({ app_id: uninstallTarget.value.manifest.app_id, purge_data: uninstallPurgeData.value }),
    })
    uninstallDialogOpen.value = false
    notifySuccess(`已卸载 ${uninstallTarget.value.manifest.display_name}`)
    await loadAll()
  } catch (e: any) {
    notifyError('卸载失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function openBackupDrawer(app: any) {
  backupTarget.value = app
  backupDrawerOpen.value = true
  try {
    const res = await apiRequest<any>('/api/v1/apps/backup/list', { method: 'POST', body: JSON.stringify({ app_id: app.manifest.app_id }) })
    appBackups.value = res?.backups || []
  } catch {
    appBackups.value = []
  }
}

async function createAppBackup() {
  if (!backupTarget.value || backupPassphrase.value.length < 8) {
    notifyWarning('请填写至少 8 位加密口令')
    return
  }
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/backup', {
      method: 'POST',
      body: JSON.stringify({ app_id: backupTarget.value.manifest.app_id, passphrase: backupPassphrase.value }),
    })
    notifySuccess('应用独立加密备份已创建')
    await openBackupDrawer(backupTarget.value)
  } catch (e: any) {
    notifyError('创建备份失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function restoreAppBackup(file: string) {
  if (!backupTarget.value || backupPassphrase.value.length < 8) {
    notifyWarning('请填写至少 8 位解密口令')
    return
  }
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/backup/restore', {
      method: 'POST',
      body: JSON.stringify({ app_id: backupTarget.value.manifest.app_id, file, passphrase: backupPassphrase.value }),
    })
    notifySuccess(`已恢复备份 ${file}`)
  } catch (e: any) {
    notifyError('恢复备份失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function openDeployDrawer(app: any) {
  deployTarget.value = app
  deployRuntimeOutbound.value = app?.manifest?.runtime?.outbound_defaults?.runtime || 'direct_wan'
  deployUpdaterOutbound.value = app?.manifest?.runtime?.outbound_defaults?.updater || 'strict_proxy'
  deployComposeCheck.value = null
  deployComposeYAML.value = ''
  deployDrawerOpen.value = true
  deployLoading.value = true
  const id = app?.manifest?.app_id
  try {
    if (app?.manifest?.deploy_type === 'docker_compose') {
      if (id === 'paopaodns') {
        const st = await apiRequest<any>('/api/v1/apps/paopaodns/status')
        deployComposeYAML.value = st?.compose_yaml || ''
      } else if (id === 'substore') {
        const st = await apiRequest<any>('/api/v1/apps/substore/status')
        deployComposeYAML.value = st?.compose_yaml || ''
      } else if (id === 'ddns') {
        const st = await apiRequest<any>('/api/v1/apps/ddns/status')
        deployComposeYAML.value = st?.compose_yaml || ''
      } else {
        const tpl = composeTemplates.value.find((t) => t.app_id === id)
        deployComposeYAML.value = tpl?.compose_yaml || tpl?.template_yaml || ''
      }
    }
  } catch (e: any) {
    notifyError('加载部署配置失败', formatErrorMessage(e))
  } finally {
    deployLoading.value = false
  }
}

async function saveDeployOutbound() {
  if (!deployTarget.value) return
  await saveAppOutbound(deployTarget.value.manifest.app_id, deployRuntimeOutbound.value, deployUpdaterOutbound.value)
}

function resetDeployComposeTemplate() {
  if (!deployTarget.value) return
  const id = deployTarget.value.manifest.app_id
  const tpl = composeTemplates.value.find((t) => t.app_id === id)
  if (tpl) {
    deployComposeYAML.value = tpl.compose_yaml || tpl.template_yaml || ''
    deployComposeCheck.value = null
    notifySuccess(`已加载 ${deployTarget.value.manifest.display_name} 官方默认模板`)
  }
}

async function validateDeployCompose() {
  if (!deployTarget.value || !deployComposeYAML.value.trim()) {
    notifyWarning('请先填写 Compose YAML')
    return
  }
  busy.value = true
  try {
    const res = await apiRequest<any>('/api/v1/apps/compose/validate', {
      method: 'POST',
      body: JSON.stringify({ app_id: deployTarget.value.manifest.app_id, compose_yaml: deployComposeYAML.value, env: {} }),
    })
    deployComposeCheck.value = res?.report ? { ...res.report, error: res.error } : res
  } catch (e: any) {
    notifyError('Compose 安全检查失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function applyDeployCompose() {
  if (!deployTarget.value) return
  busy.value = true
  try {
    const request = {
        generic_compose: {
          app_id: deployTarget.value.manifest.app_id,
          display_name: deployTarget.value.manifest.display_name,
          web_port: deployTarget.value.manifest.app_id === 'substore' ? 3001 : deployTarget.value.manifest.app_id === 'ddns' ? 9876 : 0,
          runtime_outbound: deployRuntimeOutbound.value,
          updater_outbound: deployUpdaterOutbound.value,
        },
        compose_yaml: deployComposeYAML.value,
        compose_env: {},
        outbound_mode: deployUpdaterOutbound.value,
    }
    if (!await confirmComposeDeployment(request)) return
    notifySuccess(`${deployTarget.value.manifest.display_name} 部署配置已应用`)
    await loadAll()
  } catch (e: any) {
    notifyError('应用部署配置失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function saveDeployDdnsConfig() {
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/ddns/config', {
      method: 'POST',
      body: JSON.stringify({
        listen_port: deployDdnsPort.value,
        sync_interval_sec: deployDdnsInterval.value,
      }),
    })
    notifySuccess('已保存 DDNS 监听与同步参数')
  } catch (e: any) {
    notifyError('保存服务参数失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function upgradeApp(app: any) {
  const outboundMode = app?.manifest?.runtime?.outbound_defaults?.updater || 'strict_proxy'
  const appId = app.manifest.app_id
  const source = appSources.value[appId]
  const isCompose = app.manifest.deploy_type === 'docker_compose'
  const needsDigest = isCompose || (app.manifest.deploy_type === 'deb' && source?.source_type !== 'offline_deb')
  busy.value = true
  try {
    let confirmedSHA256 = ''
    if (needsDigest) {
      const preview = await apiRequest<any>('/api/v1/apps/upgrade', {
        method: 'POST',
        body: JSON.stringify({ app_id: appId, outbound_mode: outboundMode, preview: true }),
      })
      confirmedSHA256 = preview.artifact_sha256 || ''
      if (source?.source_type === 'apt' && !confirmedSHA256 && preview.target_version === preview.previous_version) {
        notifySuccess(preview.message || '已安装当前版本')
        return
      }
      if (!/^[a-f0-9]{64}$/i.test(confirmedSHA256)) throw new Error('升级包摘要缺失')
      const ok = await confirmDanger({
        title: `确认 ${app.manifest.display_name} 升级包`,
        message: isCompose
          ? `已校验配置与镜像清单 SHA256 ${confirmedSHA256}。\n${Object.entries(preview.images || {}).map(([name, image]: [string, any]) => `${name}: ${image.source_ref} ${image.manifest_digest}`).join('\n')}\n请确认全部镜像来源及运行风险。`
          : `目标版本 ${preview.target_version}，SHA256 ${confirmedSHA256}。请与可信发布来源核对摘要。DEB 安装脚本将以 root 权限运行，确认该制品的风险后才能继续。`,
        confirmText: '已核对摘要并确认风险',
      })
      if (!ok) return
    } else {
      const ok = await confirmDanger({
        title: `更新 ${app.manifest.display_name}`,
        message: `将按当前更新出站（${outboundMode === 'strict_proxy' ? '代理' : '直连'}）检查并拉取新版本，确认继续？`,
        confirmText: '确认更新',
      })
      if (!ok) return
    }
    await apiRequest('/api/v1/apps/upgrade', {
      method: 'POST',
      body: JSON.stringify({ app_id: appId, outbound_mode: outboundMode, confirmed_sha256: confirmedSHA256 }),
    })
    notifySuccess(`${app.manifest.display_name} 更新任务已提交`)
    await loadAll()
  } catch (e: any) {
    notifyError('更新失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

function onInstalledRowCommand(cmd: string, app: any) {
  if (cmd === 'rollback') return rollbackApp(app)
  if (cmd === 'backup') return openBackupDrawer(app)
  if (cmd === 'uninstall') return openUninstallDialog(app)
}

onMounted(loadAll)
</script>

<style scoped>
.sw-docker-meta {
  display: flex;
  gap: 18px;
  flex-wrap: wrap;
  font-size: 13px;
  color: var(--nx-text);
}

.sw-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 14px;
}

.sw-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 14px;
}

.sw-card {
  border: 1px solid var(--nx-border);
  border-radius: 8px;
  padding: 14px;
  background: var(--nx-card, #fff);
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.sw-card-head {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  align-items: flex-start;
}

.sw-name {
  font-weight: 600;
  font-size: 15px;
}

.sw-id {
  font-size: 11px;
  color: var(--nx-muted);
  margin-top: 2px;
}

.sw-badges {
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
}

.sw-summary {
  font-size: 13px;
  color: var(--nx-muted);
  line-height: 1.5;
}

.sw-kv {
  display: grid;
  grid-template-columns: 72px 1fr;
  row-gap: 4px;
  column-gap: 8px;
  font-size: 12px;
}

.sw-card-foot {
  margin-top: auto;
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  padding-top: 6px;
  border-top: 1px solid var(--nx-border);
}

.offline-fill-wrap {
  display: flex;
  flex-direction: column;
  min-height: calc(100vh - var(--nx-top-h, 57px) - 245px);
}

.tasks-fill-card {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.tasks-fill-card :deep(.el-card__body) {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.compose-yaml-input :deep(textarea) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.5;
  min-height: clamp(260px, calc(100vh - 420px), 640px);
}
</style>
