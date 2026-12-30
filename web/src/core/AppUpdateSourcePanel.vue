<template>
  <el-card shadow="never">
    <template #header>
      <div class="src-head">
        <div style="display: flex; align-items: center; gap: 8px">
          <strong>安装与更新来源</strong>
          <StatusBadge :tone="form.is_default ? 'info' : 'ok'" :label="form.is_default ? '官方默认源' : '自定义覆盖'" />
        </div>
        <div style="display: flex; gap: 8px">
          <el-button size="small" plain :disabled="!isSuperAdmin || busy" @click="resetDefault">恢复官方默认</el-button>
          <el-button size="small" type="primary" :disabled="!isSuperAdmin || busy" :loading="busy" @click="saveSource">保存更新源</el-button>
        </div>
      </div>
    </template>

    <div class="nx-notice-bar" style="margin-bottom: 12px">
      <span>ⓘ</span>
      <div>
        默认已预置官方上游地址；当上游发布地址变更或需切换自建镜像时，可在此直接修改并持久化，无需改动系统代码。
      </div>
    </div>

    <el-form label-width="125px" size="small" style="max-width: 760px">
      <el-form-item label="来源类型">
        <el-radio-group v-model="form.source_type" :disabled="!isSuperAdmin">
          <el-radio-button value="github_release">Release 接口</el-radio-button>
          <el-radio-button value="custom_url">自定义直链</el-radio-button>
          <el-radio-button value="apt">系统 APT 源</el-radio-button>
          <el-radio-button value="offline_deb">离线 .deb 升级</el-radio-button>
        </el-radio-group>
      </el-form-item>

      <template v-if="form.source_type === 'github_release'">
        <el-form-item label="Release API 地址">
          <el-input v-model="form.release_api_url" :disabled="!isSuperAdmin" placeholder="https://api.github.com/repos/owner/repo/releases/latest" />
        </el-form-item>
        <el-form-item label="发布资产匹配">
          <el-input v-model="form.asset_pattern" :disabled="!isSuperAdmin" placeholder="例如 cloudflared-linux-amd64.deb" />
        </el-form-item>
        <el-form-item label="下载加速前缀">
          <el-input v-model="form.mirror_prefix" :disabled="!isSuperAdmin" clearable placeholder="可选，例如 https://mirror.example.com/" />
        </el-form-item>
      </template>

      <template v-else-if="form.source_type === 'custom_url'">
        <el-form-item label="下载直链 URL">
          <el-input v-model="form.custom_url" :disabled="!isSuperAdmin" placeholder="https://example.com/releases/package_amd64.deb" />
        </el-form-item>
      </template>

      <template v-else-if="form.source_type === 'apt'">
        <el-form-item label="APT 软件包名">
          <el-input v-model="form.apt_package" :disabled="!isSuperAdmin" style="width: 260px" placeholder="例如 cloudflared" />
          <div class="nx-field-hint">软件源仓库地址由系统 APT 配置管理，升级时按「更新出站」策略执行。</div>
        </el-form-item>
      </template>

      <template v-else-if="form.source_type === 'offline_deb'">
        <el-form-item label="上传本地 .deb">
          <div>
            <input type="file" accept=".deb" :disabled="!isSuperAdmin || busy" @change="onOfflinePicked" />
            <div v-if="offlineFile" class="nx-mono muted" style="margin-top: 4px">{{ offlineFile }}</div>
          </div>
        </el-form-item>
        <template v-if="offlineInspect">
          <el-descriptions :column="2" border size="small" style="margin: 8px 0 10px 125px">
            <el-descriptions-item label="包名"><span class="nx-mono">{{ offlineInspect.package }}</span></el-descriptions-item>
            <el-descriptions-item label="版本"><span class="nx-mono">{{ offlineInspect.version }}</span></el-descriptions-item>
            <el-descriptions-item label="架构">
              <StatusBadge :tone="offlineInspect.arch_ok ? 'ok' : 'err'" :label="offlineInspect.architecture" />
            </el-descriptions-item>
            <el-descriptions-item label="SHA256"><span class="nx-mono">{{ shortHash(offlineInspect.sha256) }}</span></el-descriptions-item>
          </el-descriptions>
          <div style="margin-left: 125px; display: flex; align-items: center; gap: 12px; flex-wrap: wrap">
            <el-checkbox v-model="offlineRiskAccepted">已核实离线包来源与 SHA256，确认执行原位升级</el-checkbox>
            <el-button
              size="small"
              type="warning"
              :disabled="!isSuperAdmin || busy || !offlineInspect.arch_ok || !offlineRiskAccepted"
              :loading="busy"
              @click="installOffline"
            >安装 / 离线升级</el-button>
          </div>
        </template>
      </template>
    </el-form>
  </el-card>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { apiRequest, formatErrorMessage } from './api'
import { notifyError, notifySuccess } from './notify'
import StatusBadge from './StatusBadge.vue'

const props = defineProps<{
  appId: string
  role?: string
  source?: any
}>()

const emit = defineEmits<{ (e: 'updated'): void }>()
const isSuperAdmin = computed(() => props.role === 'superadmin')
const busy = ref(false)

const form = reactive({
  source_type: 'github_release',
  release_api_url: '',
  asset_pattern: '',
  custom_url: '',
  mirror_prefix: '',
  apt_package: '',
  is_default: true,
})

const offlineFile = ref('')
const offlineBase64 = ref('')
const offlineInspect = ref<any>(null)
const offlineRiskAccepted = ref(false)

watch(
  () => props.source,
  (s) => {
    if (!s) return
    form.source_type = s.source_type || 'github_release'
    form.release_api_url = s.release_api_url || ''
    form.asset_pattern = s.asset_pattern || ''
    form.custom_url = s.custom_url || ''
    form.mirror_prefix = s.mirror_prefix || ''
    form.apt_package = s.apt_package || ''
    form.is_default = Boolean(s.is_default)
  },
  { immediate: true },
)

function shortHash(h?: string): string {
  if (!h) return '-'
  return h.length > 24 ? `${h.slice(0, 20)}...` : h
}

async function saveSource() {
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/source', {
      method: 'POST',
      body: JSON.stringify({
        app_id: props.appId,
        reset: false,
        source: {
          app_id: props.appId,
          source_type: form.source_type,
          release_api_url: form.release_api_url,
          asset_pattern: form.asset_pattern,
          custom_url: form.custom_url,
          mirror_prefix: form.mirror_prefix,
          apt_package: form.apt_package,
        },
      }),
    })
    notifySuccess('已保存更新来源配置')
    emit('updated')
  } catch (e: any) {
    notifyError('保存更新来源失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

async function resetDefault() {
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/source', {
      method: 'POST',
      body: JSON.stringify({ app_id: props.appId, reset: true }),
    })
    notifySuccess('已恢复官方默认更新来源')
    emit('updated')
  } catch (e: any) {
    notifyError('恢复默认来源失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}

function onOfflinePicked(ev: Event) {
  const f = (ev.target as HTMLInputElement).files?.[0]
  if (!f) return
  offlineFile.value = f.name
  offlineInspect.value = null
  offlineRiskAccepted.value = false
  const reader = new FileReader()
  reader.onload = async () => {
    const raw = String(reader.result || '')
    const i = raw.indexOf(',')
    offlineBase64.value = i >= 0 ? raw.slice(i + 1) : raw
    busy.value = true
    try {
      offlineInspect.value = await apiRequest<any>('/api/v1/apps/deb/inspect', {
        method: 'POST',
        body: JSON.stringify({ deb_base64: offlineBase64.value }),
      })
    } catch (e: any) {
      notifyError('解析离线安装包失败', formatErrorMessage(e))
    } finally {
      busy.value = false
    }
  }
  reader.readAsDataURL(f)
}

async function installOffline() {
  if (!offlineInspect.value || !offlineBase64.value) return
  busy.value = true
  try {
    await apiRequest('/api/v1/apps/install', {
      method: 'POST',
      body: JSON.stringify({
        manifest: {
          schema_version: '1.0',
          app_id: props.appId,
          display_name: props.appId,
          version: offlineInspect.value.version,
          deploy_type: 'deb',
          summary: offlineInspect.value.description,
        },
        deb_base64: offlineBase64.value,
        expected_sha256: offlineInspect.value.sha256,
        confirmed_sha256: offlineInspect.value.sha256,
        admin_risk_confirmed: offlineRiskAccepted.value,
      }),
    })
    notifySuccess(`已离线升级 ${props.appId}`)
    offlineInspect.value = null
    offlineRiskAccepted.value = false
    emit('updated')
  } catch (e: any) {
    notifyError('离线升级失败', formatErrorMessage(e))
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.src-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}
.muted {
  color: var(--nx-muted);
  font-size: 12px;
}
</style>
