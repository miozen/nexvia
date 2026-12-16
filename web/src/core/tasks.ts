// Real backend-backed background task tracker (C26 / UI-G12).
// Tracks genuine backend asynchronous tasks (e.g. DIA-04 async packet capture) across
// route changes AND browser refreshes via sessionStorage + live backend polling.
// NEVER fabricates frontend-only mock tasks for operations lacking backend task endpoints.

import { reactive } from 'vue'
import { apiRequest } from './api'
import { dismissTaskToast, notifyError, notifySuccess, notifyTask } from './notify'

export interface TrackedTask {
  id: string
  kind: 'capture'
  title: string
  status: 'running' | 'completed' | 'failed' | 'stopped'
  summary: string
  startedAt: string
  updatedAt: string
  routeTarget: string
}

const STORAGE_KEY = 'nexvia_active_backend_tasks_v1'

export const taskStore = reactive<{
  items: TrackedTask[]
  drawerOpen: boolean
}>({
  items: [],
  drawerOpen: false,
})

let pollTimer: ReturnType<typeof setInterval> | null = null

function persist() {
  try {
    sessionStorage.setItem(STORAGE_KEY, JSON.stringify(taskStore.items.slice(0, 20)))
  } catch {
    // ignore storage errors
  }
}

export function hydrateTrackedTasks() {
  try {
    const raw = sessionStorage.getItem(STORAGE_KEY)
    if (!raw) return
    const parsed = JSON.parse(raw)
    if (Array.isArray(parsed)) {
      taskStore.items = parsed
      if (taskStore.items.some((t) => t.status === 'running')) {
        ensurePolling()
        void refreshBackendTasks()
      }
    }
  } catch {
    // ignore
  }
}

export function registerCaptureTask(id: string, iface: string) {
  const now = new Date().toISOString()
  const existing = taskStore.items.find((t) => t.id === id)
  if (existing) {
    existing.status = 'running'
    existing.updatedAt = now
  } else {
    taskStore.items.unshift({
      id,
      kind: 'capture',
      title: `后台抓包（${iface || '默认接口'}）`,
      status: 'running',
      summary: '正在抓包采集…',
      startedAt: now,
      updatedAt: now,
      routeTarget: 'DIA-04',
    })
  }
  persist()
  notifyTask(id, `后台抓包执行中（${iface || '默认接口'}）`, '切换页面或隐藏此提示不会中断抓包任务', {
    label: '查看任务',
    onAction: () => {
      taskStore.drawerOpen = true
    },
  })
  ensurePolling()
}

export function markCaptureStopped(id: string, summary = '抓包已停止') {
  const item = taskStore.items.find((t) => t.id === id)
  if (item) {
    item.status = 'stopped'
    item.summary = summary
    item.updatedAt = new Date().toISOString()
    persist()
  }
  dismissTaskToast(id)
}

export async function refreshBackendTasks() {
  const runningCaptures = taskStore.items.filter((t) => t.kind === 'capture' && t.status === 'running')
  if (runningCaptures.length === 0) {
    stopPollingIfIdle()
    return
  }
  for (const t of runningCaptures) {
    try {
      const res = await apiRequest<{ status?: string; pcap_path?: string; error?: string; packets?: number }>(
        '/api/v1/ops/diagnostics/capture/status',
        { method: 'POST', body: JSON.stringify({ id: t.id }) },
      )
      t.updatedAt = new Date().toISOString()
      const st = String(res.status || '').toUpperCase()
      if (st === 'RUNNING') {
        t.summary = res.packets !== undefined ? `运行中（目标上限 ${res.packets} 包）` : '运行中…'
      } else if (st === 'CANCELLED') {
        t.status = 'stopped'
        t.summary = '已手动停止'
        dismissTaskToast(t.id)
      } else if (st === 'FAILED' || res.error) {
        t.status = 'failed'
        t.summary = res.error || '抓包执行失败'
        dismissTaskToast(t.id)
        notifyError(`${t.title} 执行失败`, t.summary)
      } else {
        t.status = 'completed'
        t.summary = res.pcap_path ? `已完成（文件：${res.pcap_path}）` : '抓包已完成'
        dismissTaskToast(t.id)
        notifySuccess(`${t.title} 已完成`, t.summary)
      }
      persist()
    } catch (e: any) {
      if (String(e?.message || '').includes('not found')) {
        t.status = 'stopped'
        t.summary = '任务已结束或服务已重启'
        dismissTaskToast(t.id)
        persist()
      }
    }
  }
  stopPollingIfIdle()
}

function ensurePolling() {
  if (pollTimer) return
  pollTimer = setInterval(() => {
    void refreshBackendTasks()
  }, 3000)
}

function stopPollingIfIdle() {
  if (!taskStore.items.some((t) => t.status === 'running') && pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}
