import { computed, onBeforeUnmount, ref, watch, type Ref } from 'vue'
import type { BaseConfig } from './types'
import { notifyError, notifySuccess } from './notify'

// --- Global Unsaved-Edit & Auto-Refresh Protection Registry (UI-G12) ---
const activeEditors = new Set<string>()
const dirtyEditors = new Set<string>()

export function isAnyEditorActive(): boolean {
  return activeEditors.size > 0
}

export function isAnyEditorDirty(): boolean {
  return dirtyEditors.size > 0
}

export function useFormDirty(editorKey: string, sourceRef?: Ref<unknown>) {
  const dirty = ref(false)
  const editing = ref(false)
  let hasBaseline = false
  let baselineJSON = ''

  function snapshotOf(val: unknown): string {
    try {
      return JSON.stringify(val ?? null)
    } catch {
      return ''
    }
  }

  function applyDirty(isDirty: boolean) {
    dirty.value = isDirty
    if (isDirty) {
      if (!editing.value) {
        editing.value = true
        activeEditors.add(editorKey)
      }
      dirtyEditors.add(editorKey)
    } else {
      dirtyEditors.delete(editorKey)
    }
  }

  function setBaseline(val?: unknown) {
    const target = arguments.length > 0 ? val : sourceRef?.value
    baselineJSON = snapshotOf(target)
    hasBaseline = true
    applyDirty(false)
  }

  function syncDirty(val?: unknown) {
    if (!hasBaseline) return
    const target = arguments.length > 0 ? val : sourceRef?.value
    applyDirty(snapshotOf(target) !== baselineJSON)
  }

  if (sourceRef) {
    watch(
      sourceRef,
      (val) => {
        if (hasBaseline) {
          applyDirty(snapshotOf(val) !== baselineJSON)
        }
      },
      { deep: true },
    )
  }

  function startEdit() {
    editing.value = true
    dirty.value = false
    activeEditors.add(editorKey)
    dirtyEditors.delete(editorKey)
  }

  function markDirty() {
    if (hasBaseline && sourceRef) {
      applyDirty(snapshotOf(sourceRef.value) !== baselineJSON)
      return
    }
    applyDirty(true)
  }

  function clearDirty() {
    if (sourceRef && hasBaseline) {
      baselineJSON = snapshotOf(sourceRef.value)
    }
    applyDirty(false)
  }

  function endEdit() {
    editing.value = false
    if (sourceRef && hasBaseline) {
      baselineJSON = snapshotOf(sourceRef.value)
    }
    dirty.value = false
    activeEditors.delete(editorKey)
    dirtyEditors.delete(editorKey)
  }

  onBeforeUnmount(() => {
    activeEditors.delete(editorKey)
    dirtyEditors.delete(editorKey)
  })

  return { dirty, editing, startEdit, markDirty, clearDirty, endEdit, setBaseline, syncDirty }
}

// --- Unified Table Pagination Composable (C08 / UI-G04) ---
export function usePagination<T>(source: Ref<T[]>, defaultPageSize = 20) {
  const page = ref(1)
  const pageSize = ref(defaultPageSize)
  const pageSizes = [20, 50, 100]

  const total = computed(() => source.value.length)
  const pagedItems = computed(() => {
    const maxPage = Math.max(1, Math.ceil(source.value.length / pageSize.value))
    if (page.value > maxPage) page.value = maxPage
    const start = (page.value - 1) * pageSize.value
    return source.value.slice(start, start + pageSize.value)
  })

  function resetPage() {
    page.value = 1
  }

  return { page, pageSize, pageSizes, total, pagedItems, resetPage }
}

// --- Unified Object Group Options Composable (C22) ---
export function useObjectOptions(cfg: Ref<BaseConfig | null>) {
  const ipGroupOptions = computed(() => Object.keys(cfg.value?.objects?.ip_groups || {}).map((k) => ({ label: `IP组: ${k}`, value: k })))
  const deviceGroupOptions = computed(() => Object.keys(cfg.value?.objects?.device_groups || {}).map((k) => ({ label: `设备组: ${k}`, value: k })))
  const macGroupOptions = computed(() => Object.keys(cfg.value?.objects?.mac_groups || {}).map((k) => ({ label: `MAC组: ${k}`, value: k })))
  const domainGroupOptions = computed(() => Object.keys(cfg.value?.objects?.domain_groups || {}).map((k) => ({ label: `域名组: ${k}`, value: k })))
  const portGroupOptions = computed(() => Object.keys(cfg.value?.objects?.port_groups || {}).map((k) => ({ label: `端口组: ${k}`, value: k })))
  const protocolGroupOptions = computed(() => Object.keys(cfg.value?.objects?.protocol_groups || {}).map((k) => ({ label: `协议组: ${k}`, value: k })))
  const timeGroupOptions = computed(() => (cfg.value?.objects?.time_groups || []).map((t) => ({ label: `时间组: ${t.name}`, value: t.name })))
  const deviceOptions = computed(() => (cfg.value?.objects?.devices || []).map((d) => ({ label: `${d.name}${d.ip ? ` (${d.ip})` : ''}`, value: d.ip || d.mac || d.name })))

  return { ipGroupOptions, deviceGroupOptions, macGroupOptions, domainGroupOptions, portGroupOptions, protocolGroupOptions, timeGroupOptions, deviceOptions }
}

// --- Safe Clipboard Copy Helper (UI-G04 / UI-G12) ---
export async function copyText(text: string, label = '内容'): Promise<boolean> {
  const val = (text || '').trim()
  if (!val || val.includes('***CONFIGURED***')) {
    notifyError(`复制${label}失败`, '无可复制的明文内容或字段已脱敏保护')
    return false
  }
  try {
    if (navigator.clipboard && navigator.clipboard.writeText) {
      await navigator.clipboard.writeText(val)
    } else {
      const ta = document.createElement('textarea')
      ta.value = val
      ta.style.position = 'fixed'
      ta.style.opacity = '0'
      document.body.appendChild(ta)
      ta.select()
      document.execCommand('copy')
      document.body.removeChild(ta)
    }
    notifySuccess(`已复制${label}`)
    return true
  } catch {
    notifyError(`复制${label}失败`, '当前浏览器未授予剪贴板权限，请手动选中复制')
    return false
  }
}

// --- Unified File Import / Export Helpers (C25) ---
export async function readTextFile(file: File, maxBytes = 10 * 1024 * 1024): Promise<string> {
  if (file.size > maxBytes) {
    throw new Error(`文件过大（最大允许 ${Math.round(maxBytes / 1024 / 1024)} MB）`)
  }
  return await file.text()
}

export function downloadBlob(content: string | BlobPart, filename: string, mime = 'text/plain;charset=utf-8') {
  const blob = new Blob([content], { type: mime })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
