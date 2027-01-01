<template>
  <div class="np-template" v-loading="loading">
    <!-- 在线模板源 -->
    <el-card shadow="never" style="margin-bottom: 14px">
      <template #header>
        <div class="np-card-head">
          <div>
            <strong>在线模板源</strong>
            <div class="muted">配置远程 main-profile.json 地址与拉取策略，按需同步并自动备份当前模板</div>
          </div>
          <div style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-button size="small" :disabled="readonly || busy" :loading="savingSource" @click="saveSource">保存源设置</el-button>
            <el-button size="small" type="primary" plain :disabled="readonly || busy" :loading="syncing" @click="syncRemote">从在线拉取</el-button>
          </div>
        </div>
      </template>

      <div class="np-source-row">
        <div class="np-source-field np-source-url">
          <span class="np-field-label">模板地址</span>
          <el-input v-model="sourceForm.url" size="small" :disabled="readonly" placeholder="https://.../main-profile.json" />
        </div>
        <div class="np-source-field">
          <span class="np-field-label">拉取方式</span>
          <el-radio-group v-model="sourceForm.outbound_mode" size="small" :disabled="readonly">
            <el-radio-button value="direct_wan">直连</el-radio-button>
            <el-radio-button value="strict_proxy">代理</el-radio-button>
          </el-radio-group>
        </div>
        <div v-if="sourceForm.updated_at" class="muted nx-mono" style="align-self: flex-end; padding-bottom: 4px">
          最近同步：{{ sourceForm.updated_at }}
        </div>
      </div>
    </el-card>

    <!-- 配置模板编辑器（自适应视口高度） -->
    <el-card shadow="never" class="np-editor-card">
      <template #header>
        <div class="np-card-head">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <strong>基础配置模板</strong>
            <StatusBadge
              :tone="validating ? 'neutral' : (liveValid ? 'ok' : 'err')"
              :label="validating ? '校验中...' : (liveValid ? '实时校验通过' : '模板异常')"
            />
            <StatusBadge :tone="dirty ? 'warn' : 'ok'" :label="dirty ? '未保存修改' : '已同步'" />
            <span class="muted nx-mono">规则集 {{ declaredCount }} 项</span>
          </div>
          <div style="display: flex; gap: 8px; flex-wrap: wrap">
            <el-button size="small" :disabled="busy" @click="formatJson">格式化</el-button>
            <el-button size="small" :disabled="busy" :loading="validating" @click="validateTemplate">校验结构</el-button>
            <el-button size="small" :disabled="readonly || busy || !snapshot?.has_backup" @click="rollbackTemplate">回滚模板</el-button>
            <el-button size="small" type="warning" plain :disabled="readonly || busy" @click="restoreDefault">恢复默认</el-button>
            <el-button size="small" :disabled="readonly || busy" :loading="saving" @click="saveTemplate">保存模板</el-button>
            <el-button size="small" type="primary" :disabled="readonly || busy" :loading="applying" @click="saveAndApply">保存并应用</el-button>
          </div>
        </div>
      </template>

      <div v-if="validationMsg" class="nx-notice-bar" :class="{ warn: !validationOk }" style="margin-bottom: 10px">
        <span>ⓘ</span>
        <div>{{ validationMsg }}</div>
      </div>

      <div class="np-editor-shell">
        <div class="np-editor-body">
          <div ref="gutterRef" class="np-editor-gutter nx-mono" aria-hidden="true">{{ lineNumbersText }}</div>
          <textarea
            ref="editorRef"
            v-model="editorContent"
            :disabled="readonly"
            class="nx-mono np-editor-textarea"
            spellcheck="false"
            autocomplete="off"
            wrap="off"
            placeholder="main-profile.json"
            @input="onEditorInput"
            @keydown="onEditorKeydown"
            @scroll="syncGutterScroll"
            @click="updateCursorPos"
            @keyup="updateCursorPos"
            @select="updateCursorPos"
            @focus="updateCursorPos"
          />
        </div>
        <div class="np-editor-statusbar nx-mono">
          <span>Tab 缩进 2 空格 · Ctrl+S 保存</span>
          <span>
            行 {{ cursorLine }}，列 {{ cursorCol }}
            <template v-if="selectedChars > 0">（已选 {{ selectedChars }} 字符）</template>
            · 共 {{ totalLines }} 行
          </span>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { apiRequest, formatErrorMessage } from '../../../core/api'
import { confirmDanger } from '../../../core/confirm'
import { notifyError, notifySuccess } from '../../../core/notify'
import StatusBadge from '../../../core/StatusBadge.vue'

const props = defineProps<{ role?: string }>()
const readonly = computed(() => props.role !== 'superadmin')

const loading = ref(false)
const saving = ref(false)
const applying = ref(false)
const validating = ref(false)
const savingSource = ref(false)
const syncing = ref(false)
const busy = computed(() => saving.value || applying.value || validating.value || savingSource.value || syncing.value)

const snapshot = ref<any>(null)
const declaredCount = ref(0)
const editorContent = ref('')
const editorRef = ref<HTMLTextAreaElement | null>(null)
const gutterRef = ref<HTMLDivElement | null>(null)
const cursorLine = ref(1)
const cursorCol = ref(1)
const selectedChars = ref(0)
const hiddenSchema = ref('https://sing-box.sagernet.org/schema.json')
const dirty = ref(false)
const liveValid = ref(true)
const validationMsg = ref('')
const validationOk = ref(true)
let liveValidateTimer: ReturnType<typeof setTimeout> | null = null
let liveValidateSeq = 0

const totalLines = computed(() => {
  if (!editorContent.value) return 1
  return editorContent.value.split('\n').length
})

const lineNumbersText = computed(() => {
  const n = totalLines.value
  let out = ''
  for (let i = 1; i <= n; i++) {
    out += i === n ? String(i) : `${i}\n`
  }
  return out
})

function syncGutterScroll() {
  if (gutterRef.value && editorRef.value) {
    gutterRef.value.scrollTop = editorRef.value.scrollTop
  }
}

function updateCursorPos() {
  const ta = editorRef.value
  if (!ta) return
  const start = ta.selectionStart ?? 0
  const end = ta.selectionEnd ?? start
  selectedChars.value = Math.max(0, end - start)
  const before = editorContent.value.slice(0, start)
  const lastNl = before.lastIndexOf('\n')
  if (lastNl < 0) {
    cursorLine.value = 1
    cursorCol.value = start + 1
  } else {
    let line = 1
    for (let i = 0; i <= lastNl; i++) {
      if (before.charCodeAt(i) === 10) line++
    }
    cursorLine.value = line
    cursorCol.value = start - lastNl
  }
}

const sourceForm = reactive({
  url: '',
  outbound_mode: 'direct_wan',
  updated_at: '',
})

/**
 * Strip "$schema" from display text while remembering its value so it is
 * transparently preserved when validating or saving back to disk.
 */
function toEditorText(raw: string): string {
  const trimmed = (raw || '').trim()
  if (!trimmed) return ''
  try {
    const obj = JSON.parse(trimmed)
    if (obj && typeof obj === 'object' && !Array.isArray(obj) && typeof obj.$schema === 'string') {
      hiddenSchema.value = obj.$schema
      const rest: Record<string, any> = {}
      for (const k of Object.keys(obj)) {
        if (k !== '$schema') rest[k] = obj[k]
      }
      return JSON.stringify(rest, null, 2) + '\n'
    }
  } catch {
    // Keep raw text as-is if invalid JSON
  }
  return raw
}

function buildPersistContent(): string {
  const trimmed = (editorContent.value || '').trim()
  if (!trimmed) return ''
  try {
    const obj = JSON.parse(trimmed)
    if (obj && typeof obj === 'object' && !Array.isArray(obj)) {
      if (!obj.$schema && hiddenSchema.value) {
        const merged: Record<string, any> = { $schema: hiddenSchema.value, ...obj }
        return JSON.stringify(merged, null, 2) + '\n'
      }
      return JSON.stringify(obj, null, 2) + '\n'
    }
  } catch {
    // Let backend return precise JSON error
  }
  return editorContent.value
}

function scheduleLiveValidate() {
  if (liveValidateTimer) clearTimeout(liveValidateTimer)
  const trimmed = (editorContent.value || '').trim()
  if (!trimmed) {
    liveValid.value = false
    validationOk.value = false
    validationMsg.value = '模板内容不能为空'
    return
  }
  try {
    JSON.parse(trimmed)
  } catch (e: any) {
    liveValid.value = false
    validationOk.value = false
    validationMsg.value = `JSON 语法错误：${e?.message || '格式无效'}`
    return
  }
  // Syntax valid -> run debounced structural validation against backend
  const seq = ++liveValidateSeq
  liveValidateTimer = setTimeout(async () => {
    validating.value = true
    try {
      const res = await apiRequest<any>('/api/v1/nexproxy/template/validate', {
        method: 'POST',
        body: JSON.stringify({ content: buildPersistContent() }),
      })
      if (seq !== liveValidateSeq) return
      liveValid.value = !!res?.valid
      validationOk.value = !!res?.valid
      validationMsg.value = res?.valid ? '' : (res?.error || '模板结构校验未通过')
    } catch (e: any) {
      if (seq !== liveValidateSeq) return
      liveValid.value = false
      validationOk.value = false
      validationMsg.value = formatErrorMessage(e)
    } finally {
      if (seq === liveValidateSeq) validating.value = false
    }
  }, 450)
}

function onEditorInput() {
  dirty.value = true
  updateCursorPos()
  scheduleLiveValidate()
}

function onEditorKeydown(ev: KeyboardEvent) {
  if (ev.key === 'Tab') {
    ev.preventDefault()
    const ta = ev.target as HTMLTextAreaElement
    const start = ta.selectionStart
    const end = ta.selectionEnd
    editorContent.value = editorContent.value.slice(0, start) + '  ' + editorContent.value.slice(end)
    dirty.value = true
    scheduleLiveValidate()
    requestAnimationFrame(() => {
      ta.selectionStart = ta.selectionEnd = start + 2
    })
  } else if ((ev.ctrlKey || ev.metaKey) && (ev.key === 's' || ev.key === 'S')) {
    ev.preventDefault()
    if (!readonly.value && !busy.value) saveTemplate()
  }
}

onBeforeUnmount(() => {
  if (liveValidateTimer) clearTimeout(liveValidateTimer)
})

async function loadAll() {
  loading.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/template')
    snapshot.value = res?.snapshot || null
    editorContent.value = toEditorText(res?.snapshot?.content || '')
    dirty.value = false
    declaredCount.value = (res?.declared_rulesets || []).length
    if (res?.source) Object.assign(sourceForm, res.source)
    validationMsg.value = res?.snapshot?.validation_error || ''
    validationOk.value = !!res?.snapshot?.valid
    liveValid.value = !!res?.snapshot?.valid
  } catch (e: any) {
    notifyError('加载配置模板失败', formatErrorMessage(e))
  } finally {
    loading.value = false
  }
}

function formatJson() {
  try {
    const obj = JSON.parse(editorContent.value)
    if (obj && typeof obj === 'object' && !Array.isArray(obj) && '$schema' in obj) {
      if (typeof obj.$schema === 'string') hiddenSchema.value = obj.$schema
      delete obj.$schema
    }
    editorContent.value = JSON.stringify(obj, null, 2) + '\n'
    dirty.value = true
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
      body: JSON.stringify({ content: buildPersistContent() }),
    })
    validationOk.value = !!res?.valid
    liveValid.value = !!res?.valid
    validationMsg.value = res?.valid ? '模板结构校验通过' : (res?.error || '校验未通过')
  } catch (e: any) {
    validationOk.value = false
    liveValid.value = false
    validationMsg.value = formatErrorMessage(e)
  } finally {
    validating.value = false
  }
}

async function saveTemplate(): Promise<boolean> {
  saving.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/template', {
      method: 'POST',
      body: JSON.stringify({ content: buildPersistContent() }),
    })
    snapshot.value = res?.snapshot || snapshot.value
    declaredCount.value = (res?.declared_rulesets || []).length
    dirty.value = false
    validationOk.value = true
    validationMsg.value = '模板已校验并保存（旧模板已自动备份）'
    notifySuccess('配置模板已保存')
    return true
  } catch (e: any) {
    validationOk.value = false
    validationMsg.value = formatErrorMessage(e)
    notifyError('保存配置模板失败', validationMsg.value)
    return false
  } finally {
    saving.value = false
  }
}

async function saveAndApply() {
  const saved = await saveTemplate()
  if (!saved) return
  applying.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/ops/one-click', { method: 'POST', body: '{}' })
    notifySuccess('已生成并应用配置', res?.message || '')
  } catch (e: any) {
    notifyError('应用配置失败', formatErrorMessage(e))
  } finally {
    applying.value = false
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
    editorContent.value = toEditorText(res?.snapshot?.content || editorContent.value)
    dirty.value = false
    notifySuccess('已回滚至上一份模板备份')
  } catch (e: any) {
    notifyError('回滚模板失败', formatErrorMessage(e))
  }
}

async function restoreDefault() {
  const ok = await confirmDanger({
    title: '恢复默认配置模板',
    message: '确认恢复内置默认模板？当前模板将自动备份以便随时回滚。',
    confirmText: '确认恢复',
  })
  if (!ok) return
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/template/restore-default', { method: 'POST', body: '{}' })
    snapshot.value = res?.snapshot || snapshot.value
    editorContent.value = toEditorText(res?.snapshot?.content || editorContent.value)
    dirty.value = false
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
    notifySuccess('已保存在线模板源')
  } catch (e: any) {
    notifyError('保存模板源失败', formatErrorMessage(e))
  } finally {
    savingSource.value = false
  }
}

async function syncRemote() {
  if (dirty.value) {
    const ok = await confirmDanger({
      title: '覆盖未保存修改',
      message: '当前编辑器有未保存修改，从在线拉取将覆盖当前内容，是否继续？',
      confirmText: '继续拉取',
    })
    if (!ok) return
  }
  syncing.value = true
  try {
    const res = await apiRequest<any>('/api/v1/nexproxy/template/sync', { method: 'POST', body: '{}' })
    if (res?.snapshot) {
      snapshot.value = res.snapshot
      editorContent.value = toEditorText(res.snapshot.content || '')
      dirty.value = false
    }
    if (res?.source) Object.assign(sourceForm, res.source)
    notifySuccess('在线模板同步完成')
    await loadAll()
  } catch (e: any) {
    notifyError('在线拉取模板失败', formatErrorMessage(e))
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
.np-source-row {
  display: flex;
  align-items: flex-end;
  gap: 14px;
  flex-wrap: wrap;
}
.np-source-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.np-source-url {
  flex: 1 1 360px;
}
.np-field-label {
  font-size: 12px;
  color: var(--nx-muted);
}
.np-editor-shell {
  display: flex;
  flex-direction: column;
  width: 100%;
  min-height: 440px;
  height: calc(100vh - 380px);
  border: 1px solid var(--nx-border);
  border-radius: 6px;
  background: #0f172a;
  overflow: hidden;
  resize: vertical;
}
.np-editor-shell:focus-within {
  border-color: var(--el-color-primary);
}
.np-editor-body {
  flex: 1;
  display: flex;
  min-height: 0;
  overflow: hidden;
}
.np-editor-gutter {
  flex: 0 0 auto;
  min-width: 48px;
  padding: 12px 10px 12px 12px;
  background: #090d16;
  color: #64748b;
  border-right: 1px solid #1e293b;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12.5px;
  line-height: 1.55;
  text-align: right;
  white-space: pre;
  overflow: hidden;
  user-select: none;
  box-sizing: border-box;
}
.np-editor-textarea {
  flex: 1;
  width: 100%;
  height: 100%;
  box-sizing: border-box;
  padding: 12px 14px;
  border: none;
  background: transparent;
  color: #e2e8f0;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12.5px;
  line-height: 1.55;
  resize: none;
  outline: none;
  tab-size: 2;
  white-space: pre;
  overflow: auto;
}
.np-editor-statusbar {
  flex: 0 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 5px 12px;
  background: #090d16;
  border-top: 1px solid #1e293b;
  color: #94a3b8;
  font-size: 12px;
}
</style>
