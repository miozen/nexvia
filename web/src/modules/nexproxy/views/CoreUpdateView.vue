<template>
  <div class="np-core-update" v-loading="loading">
    <!-- 1. 当前内核状态与在线更新 / 一键回滚 -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <strong>sing-box 内核状态</strong>
            <StatusBadge :tone="status?.singbox_found ? 'ok' : 'warn'" :label="status?.singbox_found ? '已安装' : '未安装'" />
          </div>
          <div style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-button size="small" :loading="loading" @click="loadStatus">刷新</el-button>
            <el-button
              size="small"
              :disabled="readonly || busy || source.channel === 'offline'"
              :loading="checkingOnline"
              @click="checkOnlineUpdate"
            >
              检查更新
            </el-button>
            <el-button
              size="small"
              type="primary"
              :disabled="readonly || busy || source.channel === 'offline'"
              :loading="upgradingOnline"
              @click="upgradeOnline"
            >
              在线更新内核
            </el-button>
            <el-button
              size="small"
              type="warning"
              plain
              :disabled="readonly || busy || !status?.singbox_has_backup"
              :loading="rollingBack"
              @click="rollbackBinary"
            >
              回滚上一版本
            </el-button>
          </div>
        </div>
      </template>

      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="当前版本">
          <span class="nx-mono">{{ status?.singbox_version || '未检测到内核' }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="安装路径">
          <span class="nx-mono">{{ status?.singbox_path || '/usr/local/bin/sing-box' }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="更新通道">
          <span>{{ channelLabel(source.channel) }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="回滚备份">
          <StatusBadge :tone="status?.singbox_has_backup ? 'ok' : 'neutral'" :label="status?.singbox_has_backup ? '已留存上一版本' : '暂无备份'" />
        </el-descriptions-item>
        <el-descriptions-item v-if="latestRelease" label="最新可用版本" :span="2">
          <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
            <strong class="nx-mono">{{ latestRelease.tag_name }}</strong>
            <el-tag size="small" :type="latestRelease.prerelease ? 'warning' : 'success'" effect="plain">
              {{ latestRelease.prerelease ? '测试版' : '稳定版' }}
            </el-tag>
            <span class="muted nx-mono">{{ latestRelease.asset_name }}</span>
            <span v-if="latestRelease.published_at" class="muted nx-mono">
              发布于 {{ latestRelease.published_at.replace('T', ' ').replace('Z', '') }}
            </span>
          </div>
        </el-descriptions-item>
      </el-descriptions>
    </el-card>

    <!-- 2. 更新源配置（非硬编码，可编辑与恢复官方默认） -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <div>
            <strong>更新源与通道设置</strong>
            <div class="muted">默认使用官方 Release 接口，可自定义镜像前缀或私有源地址</div>
          </div>
          <div style="display: flex; gap: 8px">
            <el-button size="small" :disabled="readonly || busy" @click="resetSource">恢复默认源</el-button>
            <el-button size="small" type="primary" :disabled="readonly || busy" :loading="savingSource" @click="saveSource">保存更新源</el-button>
          </div>
        </div>
      </template>

      <el-form :model="source" label-width="110px" style="max-width: 700px" :disabled="readonly" size="small">
        <el-form-item label="版本通道">
          <el-radio-group v-model="source.channel">
            <el-radio-button value="stable">稳定版（推荐）</el-radio-button>
            <el-radio-button value="beta">测试版</el-radio-button>
            <el-radio-button value="offline">仅离线安装</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <el-form-item label="更新源地址">
          <el-input v-model="source.url" placeholder="https://api.github.com/repos/SagerNet/sing-box/releases" />
        </el-form-item>

        <el-form-item label="加速前缀">
          <el-input v-model="source.mirror_prefix" placeholder="可选，例如 https://ghfast.top/" />
        </el-form-item>

        <el-form-item label="下载方式">
          <el-radio-group v-model="source.outbound_mode">
            <el-radio-button value="strict_proxy">代理</el-radio-button>
            <el-radio-button value="direct_wan">直连</el-radio-button>
          </el-radio-group>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 3. 离线上传升级（统一 NexVia Element Plus 上传风格） -->
    <el-card shadow="never">
      <template #header>
        <div class="np-card-head">
          <div>
            <strong>离线上传升级</strong>
            <div class="muted">上传 Linux amd64 sing-box 可执行文件；替换前自动备份旧版本，自检或配置校验失败将自动回滚</div>
          </div>
          <el-button
            size="small"
            type="primary"
            :disabled="readonly || busy || !selectedFile"
            :loading="upgrading"
            @click="uploadUpgrade"
          >
            校验并升级内核
          </el-button>
        </div>
      </template>

      <el-upload
        ref="uploadRef"
        drag
        :auto-upload="false"
        :limit="1"
        :disabled="readonly || busy"
        :on-change="onUploadChange"
        :on-remove="onUploadRemove"
        :on-exceed="onUploadExceed"
        class="np-upload-box"
      >
        <div class="np-upload-inner">
          <div class="np-upload-title">点击选择或拖拽 sing-box 二进制文件到此区域</div>
          <div class="muted">仅支持 Linux amd64 可执行文件；升级后将自动校验版本与当前生效配置</div>
        </div>
      </el-upload>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ElMessageBox } from 'element-plus/es/components/message-box/index'
import { computed, onMounted, reactive, ref } from 'vue'
import type { UploadFile, UploadInstance, UploadRawFile } from 'element-plus'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { confirmDanger } from '../../../core/confirm'
import { notifyError, notifySuccess } from '../../../core/notify'
import StatusBadge from '../../../core/StatusBadge.vue'

const props = defineProps<{ role?: string }>()
const readonly = computed(() => props.role === 'readonly')

const loading = ref(false)
const savingSource = ref(false)
const checkingOnline = ref(false)
const upgradingOnline = ref(false)
const upgrading = ref(false)
const rollingBack = ref(false)
const busy = computed(() =>
  savingSource.value || checkingOnline.value || upgradingOnline.value || upgrading.value || rollingBack.value
)

const status = ref<any>(null)
const latestRelease = ref<any>(null)
const uploadRef = ref<UploadInstance | null>(null)
const selectedFile = ref<File | null>(null)

const source = reactive({
  channel: 'stable',
  source_type: 'github_release',
  url: '',
  mirror_prefix: '',
  outbound_mode: 'strict_proxy',
})

function channelLabel(ch?: string): string {
  if (ch === 'beta') return '测试版'
  if (ch === 'offline') return '仅离线安装'
  return '稳定版（推荐）'
}

async function loadStatus() {
  loading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/core/status')
    status.value = res
    if (res?.singbox_source) Object.assign(source, res.singbox_source)
  } catch (e: any) {
    notifyError('读取内核状态失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

async function checkOnlineUpdate() {
  checkingOnline.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/core/upgrade-online', {
      method: 'POST',
      body: JSON.stringify({ check_only: true }),
    })
    latestRelease.value = res?.release || null
    if (latestRelease.value?.tag_name) {
      notifySuccess('已获取最新内核版本', `${latestRelease.value.tag_name} (${latestRelease.value.asset_name})`)
    }
  } catch (e: any) {
    notifyError('检查内核更新失败', formatErrorMessage(e))
  } finally {
    checkingOnline.value = false
  }
}

async function upgradeOnline() {
  const ok = await confirmDanger({
    title: '在线更新 sing-box 内核',
    message: '将按当前更新源与通道下载最新 Linux amd64 内核并校验替换，失败时自动回滚至原版本。是否继续？',
    confirmText: '开始更新',
  })
  if (!ok) return
  upgradingOnline.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/core/upgrade-online', {
      method: 'POST',
      body: JSON.stringify({ check_only: false }),
    })
    if (res?.release) latestRelease.value = res.release
    notifySuccess('内核在线更新成功', res?.message || res?.result?.message || '')
    await loadStatus()
  } catch (e: any) {
    notifyError('内核在线更新失败（如已替换将自动回滚）', formatErrorMessage(e))
    await loadStatus()
  } finally {
    upgradingOnline.value = false
  }
}

async function saveSource() {
  savingSource.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/core/source', {
      method: 'POST',
      body: JSON.stringify({ source: { ...source } }),
    })
    if (res?.singbox_source) Object.assign(source, res.singbox_source)
    notifySuccess('已保存更新源设置')
  } catch (e: any) {
    notifyError('保存更新源失败', formatErrorMessage(e))
  } finally {
    savingSource.value = false
  }
}

async function resetSource() {
  savingSource.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/core/source', {
      method: 'POST',
      body: JSON.stringify({ reset: true }),
    })
    if (res?.singbox_source) Object.assign(source, res.singbox_source)
    notifySuccess('已恢复官方默认更新源')
  } catch (e: any) {
    notifyError('恢复默认源失败', formatErrorMessage(e))
  } finally {
    savingSource.value = false
  }
}

function onUploadChange(file: UploadFile) {
  selectedFile.value = (file.raw as File) || null
}

function onUploadRemove() {
  selectedFile.value = null
}

function onUploadExceed(files: File[]) {
  uploadRef.value?.clearFiles()
  const raw = files[0] as UploadRawFile | undefined
  if (raw) {
    uploadRef.value?.handleStart(raw)
    selectedFile.value = raw
  }
}

function readFileBase64(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => {
      const s = String(reader.result || '')
      const idx = s.indexOf(',')
      resolve(idx >= 0 ? s.slice(idx + 1) : s)
    }
    reader.onerror = () => reject(new Error('读取本地文件失败'))
    reader.readAsDataURL(file)
  })
}

async function uploadUpgrade() {
  if (!selectedFile.value) return
  let expectedSHA256: string
  try {
    const result = await ElMessageBox.prompt('请输入从可信发布渠道独立取得的 SHA256 摘要', '离线内核完整性验证', {
      inputPattern: /^[0-9a-fA-F]{64}$/,
      inputErrorMessage: '请输入 64 位十六进制 SHA256',
    })
    expectedSHA256 = result.value
  } catch {
    return
  }
  upgrading.value = true
  try {
    const b64 = await readFileBase64(selectedFile.value)
    const res = await apiRequest<any>('/api/v1/nexproxy/core/upgrade', {
      method: 'POST',
      body: JSON.stringify({ binary_base64: b64, sha256: expectedSHA256 }),
    })
    notifySuccess('内核升级成功', res?.message || '')
    selectedFile.value = null
    uploadRef.value?.clearFiles()
    await loadStatus()
  } catch (e: any) {
    notifyError('内核升级失败（已自动回滚至原版本）', formatErrorMessage(e))
    await loadStatus()
  } finally {
    upgrading.value = false
  }
}

async function rollbackBinary() {
  const ok = await confirmDanger({
    title: '回滚 sing-box 内核',
    message: '确认将 sing-box 二进制回滚至上一版本备份？',
    confirmText: '确认回滚',
  })
  if (!ok) return
  rollingBack.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/core/rollback', { method: 'POST', body: '{}' })
    notifySuccess('内核已回滚', res?.message || '')
    await loadStatus()
  } catch (e: any) {
    notifyError('内核回滚失败', formatErrorMessage(e))
  } finally {
    rollingBack.value = false
  }
}

onMounted(loadStatus)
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
.np-upload-box :deep(.el-upload-dragger) {
  padding: 22px 16px;
  border-radius: 6px;
}
.np-upload-title {
  font-size: 13.5px;
  font-weight: 500;
  color: var(--nx-text);
  margin-bottom: 4px;
}
</style>
