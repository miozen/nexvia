<template>
  <div class="np-template" v-loading="loading">
    <!-- 远程模板源 -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <div>
            <strong>远程模板源</strong>
            <div class="muted">支持从远程 URL 拉取 main-profile.json；拉取前自动备份当前模板并校验结构</div>
          </div>
          <div style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-button size="small" :disabled="readonly || busy" :loading="savingSource" @click="saveSource">保存源设置</el-button>
            <el-button size="small" type="primary" plain :disabled="readonly || busy" :loading="syncing" @click="syncRemote">远程同步模板</el-button>
          </div>
        </div>
      </template>

      <el-form :model="sourceForm" label-width="110px" :disabled="readonly">
        <el-form-item label="模板地址">
          <el-input v-model="sourceForm.url" placeholder="https://.../main-profile.json" />
        </el-form-item>
        <el-form-item label="拉取出站">
          <div style="display: flex; align-items: center; gap: 14px; flex-wrap: wrap">
            <el-radio-group v-model="sourceForm.outbound_mode" size="small">
              <el-radio-button value="direct_wan">基础 WAN 直连</el-radio-button>
              <el-radio-button value="strict_proxy">经代理拉取</el-radio-button>
            </el-radio-group>
            <span v-if="sourceForm.updated_at" class="muted nx-mono">最近同步：{{ sourceForm.updated_at }}</span>
          </div>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 权威配置模板编辑器 -->
    <el-card shadow="never">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <strong>main-profile.json 配置模板</strong>
            <StatusBadge :tone="snapshot?.valid ? 'ok' : 'err'" :label="snapshot?.valid ? '结构校验通过' : '结构异常'" />
            <span class="muted nx-mono">已识别规则集 {{ declaredCount }} 项</span>
          </div>
          <div style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-button size="small" :disabled="busy" @click="formatJson">格式化</el-button>
            <el-button size="small" :disabled="busy" :loading="validating" @click="validateTemplate">校验结构</el-button>
            <el-button size="small" :disabled="readonly || busy || !snapshot?.has_backup" @click="rollbackTemplate">回滚模板</el-button>
            <el-button size="small" type="warning" plain :disabled="readonly || busy" @click="restoreDefault">恢复默认</el-button>
            <el-button size="small" type="primary" :disabled="readonly || busy" :loading="saving" @click="saveTemplate">保存模板</el-button>
          </div>
        </div>
      </template>

      <div class="nx-notice-bar" style="margin-bottom: 10px">
        <span>ⓘ</span>
        <div>
          TUN 入站（含 sing-box 1.15 官方堆栈）、代理内部 DNS（如 PaoPao-DNS）及分流路由规则均在此模板中统一管理；保存仅更新模板文件，需在「运行概览」执行「一键生成并应用」生效。
        </div>
      </div>

      <div v-if="validationMsg" class="nx-notice-bar" :class="{ warn: !validationOk }" style="margin-bottom: 10px">
        <span>ⓘ</span>
        <div>{{ validationMsg }}</div>
      </div>

      <el-input
        v-model="editorContent"
        type="textarea"
        :rows="22"
        :disabled="readonly"
        class="nx-mono np-code-editor"
        placeholder="main-profile.json"
      />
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
const saving = ref(false)
const validating = ref(false)
const savingSource = ref(false)
const syncing = ref(false)
const busy = computed(() => saving.value || validating.value || savingSource.value || syncing.value)

const snapshot = ref<any>(null)
const declaredCount = ref(0)
const editorContent = ref('')
const validationMsg = ref('')
const validationOk = ref(true)

const sourceForm = reactive({
  url: '',
  outbound_mode: 'direct_wan',
  updated_at: '',
})

async function loadAll() {
  loading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/template')
    snapshot.value = res?.snapshot || null
    editorContent.value = res?.snapshot?.content || ''
    declaredCount.value = (res?.declared_rulesets || []).length
    if (res?.source) Object.assign(sourceForm, res.source)
    validationMsg.value = res?.snapshot?.validation_error || ''
    validationOk.value = !!res?.snapshot?.valid
  } catch (e: any) {
    notifyError('加载配置模板失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

function formatJson() {
  try {
    const obj = JSON.parse(editorContent.value)
    editorContent.value = JSON.stringify(obj, null, 2) + '\n'
    notifySuccess('已格式化 JSON')
  } catch (e: any) {
    notifyError('JSON 语法错误，无法格式化', e?.message || '')
  }
}

async function validateTemplate() {
  validating.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/template/validate', {
      method: 'POST',
      body: JSON.stringify({ content: editorContent.value }),
    })
    validationOk.value = !!res?.valid
    validationMsg.value = res?.valid ? '模板结构校验通过（TUN / 选择器 / 直连 / 路由 / x_rule 均合规）' : (res?.error || '校验未通过')
  } catch (e: any) {
    validationOk.value = false
    validationMsg.value = formatErrorMessage(e)
  } finally {
    validating.value = false
  }
}

async function saveTemplate() {
  saving.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/template', {
      method: 'POST',
      body: JSON.stringify({ content: editorContent.value }),
    })
    snapshot.value = res?.snapshot || snapshot.value
    declaredCount.value = (res?.declared_rulesets || []).length
    validationOk.value = true
    validationMsg.value = '模板已校验并保存（旧模板已自动备份）'
    notifySuccess('配置模板已保存')
  } catch (e: any) {
    validationOk.value = false
    validationMsg.value = formatErrorMessage(e)
    notifyError('保存配置模板失败', validationMsg.value)
  } finally {
    saving.value = false
  }
}

async function rollbackTemplate() {
  const ok = await confirmDanger({
    title: '回滚配置模板',
    message: '确认将 main-profile.json 回滚至上一份模板备份？运行配置不会自动变更。',
    confirmText: '确认回滚',
  })
  if (!ok) return
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/template/rollback', { method: 'POST', body: '{}' })
    snapshot.value = res?.snapshot || snapshot.value
    editorContent.value = res?.snapshot?.content || editorContent.value
    notifySuccess('已回滚至上一份模板备份')
  } catch (e: any) {
    notifyError('回滚模板失败', formatErrorMessage(e))
  }
}

async function restoreDefault() {
  const ok = await confirmDanger({
    title: '恢复默认配置模板',
    message: '确认恢复内置默认 sing-box 1.15 模板？当前模板将自动备份以便随时回滚。',
    confirmText: '确认恢复',
  })
  if (!ok) return
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/template/restore-default', { method: 'POST', body: '{}' })
    snapshot.value = res?.snapshot || snapshot.value
    editorContent.value = res?.snapshot?.content || editorContent.value
    notifySuccess('已恢复默认配置模板')
    await loadAll()
  } catch (e: any) {
    notifyError('恢复默认模板失败', formatErrorMessage(e))
  }
}

async function saveSource() {
  savingSource.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/template/source', {
      method: 'POST',
      body: JSON.stringify({ ...sourceForm }),
    })
    if (res?.source) Object.assign(sourceForm, res.source)
    notifySuccess('已保存远程模板源')
  } catch (e: any) {
    notifyError('保存远程模板源失败', formatErrorMessage(e))
  } finally {
    savingSource.value = false
  }
}

async function syncRemote() {
  syncing.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/template/sync', { method: 'POST', body: '{}' })
    if (res?.snapshot) {
      snapshot.value = res.snapshot
      editorContent.value = res.snapshot.content || ''
    }
    if (res?.source) Object.assign(sourceForm, res.source)
    notifySuccess('远程模板同步完成')
    await loadAll()
  } catch (e: any) {
    notifyError('远程同步模板失败', formatErrorMessage(e))
  } finally {
    syncing.value = false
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
.np-code-editor :deep(textarea) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12.5px;
  line-height: 1.5;
}
</style>
