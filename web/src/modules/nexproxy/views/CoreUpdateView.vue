<template>
  <div class="np-core-update" v-loading="loading">
    <!-- 1. 当前内核状态与一键回滚 -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <strong>sing-box 内核状态</strong>
            <StatusBadge :tone="status?.singbox_found ? 'ok' : 'warn'" :label="status?.singbox_found ? '已安装' : '未安装'" />
          </div>
          <div style="display: flex; gap: 8px">
            <el-button size="small" :loading="loading" @click="loadStatus">刷新</el-button>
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
          <span class="nx-mono">{{ status?.singbox_version || '未检测到 sing-box 二进制' }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="安装路径">
          <span class="nx-mono">{{ status?.singbox_path || '/usr/local/bin/sing-box' }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="当前更新通道">
          <span>{{ channelLabel(source.channel) }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="回滚备份">
          <StatusBadge :tone="status?.singbox_has_backup ? 'ok' : 'neutral'" :label="status?.singbox_has_backup ? '已留存上一版本 (.prev)' : '暂无备份'" />
        </el-descriptions-item>
      </el-descriptions>
    </el-card>

    <!-- 2. 更新源配置（非硬编码，可编辑与恢复官方默认） -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <div>
            <strong>更新源与通道设置</strong>
            <div class="muted">默认使用 SagerNet 官方 Release 接口，可自定义镜像前缀或私有源地址</div>
          </div>
          <div style="display: flex; gap: 8px">
            <el-button size="small" :disabled="readonly || busy" @click="resetSource">恢复官方默认</el-button>
            <el-button size="small" type="primary" :disabled="readonly || busy" :loading="savingSource" @click="saveSource">保存更新源</el-button>
          </div>
        </div>
      </template>

      <el-form :model="source" label-width="120px" style="max-width: 700px" :disabled="readonly">
        <el-form-item label="版本通道">
          <el-radio-group v-model="source.channel" size="small">
            <el-radio-button value="stable">稳定版（推荐）</el-radio-button>
            <el-radio-button value="beta">测试版</el-radio-button>
            <el-radio-button value="offline">仅离线安装</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <el-form-item label="更新源 URL">
          <el-input v-model="source.url" placeholder="https://api.github.com/repos/SagerNet/sing-box/releases" />
        </el-form-item>

        <el-form-item label="下载加速前缀">
          <el-input v-model="source.mirror_prefix" placeholder="可选，例如 https://ghfast.top/" />
        </el-form-item>

        <el-form-item label="更新出站策略">
          <el-radio-group v-model="source.outbound_mode" size="small">
            <el-radio-button value="strict_proxy">经代理下载</el-radio-button>
            <el-radio-button value="direct_wan">基础 WAN 直连</el-radio-button>
          </el-radio-group>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 3. 离线上传升级（自动备份 + 自检失败自动回滚） -->
    <el-card shadow="never">
      <template #header>
        <div class="np-card-head">
          <div>
            <strong>离线上传升级内核</strong>
            <div class="muted">上传 Linux amd64 sing-box 二进制；替换前自动备份旧版本，若自检或配置校验失败将自动回滚</div>
          </div>
        </div>
      </template>

      <div style="display: flex; align-items: center; gap: 12px; flex-wrap: wrap">
        <input ref="fileInput" type="file" :disabled="readonly || upgrading" @change="onFileSelected" />
        <el-button
          size="small"
          type="primary"
          :disabled="readonly || busy || !selectedFile"
          :loading="upgrading"
          @click="uploadUpgrade"
        >
          校验并升级内核
        </el-button>
        <span v-if="selectedFile" class="muted nx-mono">{{ selectedFile.name }} ({{ (selectedFile.size / (1024 * 1024)).toFixed(2) }} MB)</span>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { confirmDanger } from '../../../core/confirm'
import { notifyError, notifySuccess } from '../../../core/notify'
import StatusBadge from '../../../core/StatusBadge.vue'

const props = defineProps<{ role?: string }>()
const readonly = computed(() => props.role === 'readonly')

const loading = ref(false)
const savingSource = ref(false)
const upgrading = ref(false)
const rollingBack = ref(false)
const busy = computed(() => savingSource.value || upgrading.value || rollingBack.value)

const status = ref<any>(null)
const fileInput = ref<HTMLInputElement | null>(null)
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

async function saveSource() {
  savingSource.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/core/source', {
      method: 'POST',
      body: JSON.stringify({ source: { ...source } }),
    })
    if (res?.singbox_source) Object.assign(source, res.singbox_source)
    notifySuccess('已保存 sing-box 更新源设置')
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

function onFileSelected(ev: Event) {
  const input = ev.target as HTMLInputElement
  selectedFile.value = input.files?.[0] || null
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
  upgrading.value = true
  try {
    const b64 = await readFileBase64(selectedFile.value)
    const res = await apiRequest<any>('/api/v1/nexproxy/core/upgrade', {
      method: 'POST',
      body: JSON.stringify({ binary_base64: b64 }),
    })
    notifySuccess('内核升级成功', res?.message || '')
    selectedFile.value = null
    if (fileInput.value) fileInput.value.value = ''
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
</style>
