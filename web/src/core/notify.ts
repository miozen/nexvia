import { reactive } from 'vue'

export type ToastLevel = 'success' | 'info' | 'warning' | 'error' | 'critical' | 'task'

export interface ToastItem {
  id: number
  key: string
  level: ToastLevel
  title: string
  detail?: string
  actionLabel?: string
  onAction?: () => void
  count: number
  durationMs: number
  remainingMs: number
  paused: boolean
  createdAt: number
  taskId?: string
}

export interface NotifyOptions {
  level: ToastLevel
  title: string
  detail?: string
  actionLabel?: string
  onAction?: () => void
  taskId?: string
  dedupeKey?: string
}

export const TOAST_DURATIONS_MS: Record<ToastLevel, number> = {
  success: 4000,
  info: 5000,
  warning: 10000,
  error: 15000,
  critical: 0, // Persistent until manually closed
  task: 0, // Persists until task completes or hidden by user (hiding never cancels task)
}

const MAX_VISIBLE = 3
const MAX_HISTORY = 50

let nextId = 1
const timers = new Map<number, ReturnType<typeof setTimeout>>()
const startedAt = new Map<number, number>()

export const toastState = reactive<{
  visible: ToastItem[]
  queue: ToastItem[]
  history: ToastItem[]
}>({
  visible: [],
  queue: [],
  history: [],
})

function clearItemTimer(id: number) {
  const t = timers.get(id)
  if (t) {
    clearTimeout(t)
    timers.delete(id)
  }
}

function scheduleDismiss(item: ToastItem) {
  clearItemTimer(item.id)
  if (item.durationMs <= 0 || item.remainingMs <= 0 || item.paused) return
  startedAt.set(item.id, Date.now())
  const t = setTimeout(() => {
    dismissToast(item.id)
  }, item.remainingMs)
  timers.set(item.id, t)
}

function promoteQueue() {
  while (toastState.visible.length < MAX_VISIBLE && toastState.queue.length > 0) {
    const next = toastState.queue.shift()!
    toastState.visible.push(next)
    scheduleDismiss(next)
  }
}

export function notify(opts: NotifyOptions): number {
  const durationMs = TOAST_DURATIONS_MS[opts.level]
  const key = opts.dedupeKey || `${opts.level}|${opts.title}|${opts.detail || ''}`

  // Dedupe against currently visible toasts
  const existing = toastState.visible.find((t) => t.key === key)
  if (existing) {
    existing.count += 1
    existing.remainingMs = durationMs
    if (opts.detail !== undefined) existing.detail = opts.detail
    if (opts.actionLabel) existing.actionLabel = opts.actionLabel
    if (opts.onAction) existing.onAction = opts.onAction
    scheduleDismiss(existing)
    return existing.id
  }

  // Dedupe against queued toasts
  const queued = toastState.queue.find((t) => t.key === key)
  if (queued) {
    queued.count += 1
    return queued.id
  }

  const item: ToastItem = {
    id: nextId++,
    key,
    level: opts.level,
    title: opts.title,
    detail: opts.detail,
    actionLabel: opts.actionLabel,
    onAction: opts.onAction,
    count: 1,
    durationMs,
    remainingMs: durationMs,
    paused: false,
    createdAt: Date.now(),
    taskId: opts.taskId,
  }

  toastState.history.unshift({ ...item })
  if (toastState.history.length > MAX_HISTORY) {
    toastState.history.length = MAX_HISTORY
  }

  if (toastState.visible.length < MAX_VISIBLE) {
    toastState.visible.push(item)
    scheduleDismiss(item)
  } else if (item.level === 'critical') {
    // Critical errors are NEVER dropped or hidden behind ordinary messages:
    // evict the oldest non-critical visible toast back to the front of the queue.
    const evictIdx = toastState.visible.findIndex((t) => t.level !== 'critical')
    if (evictIdx >= 0) {
      const [evicted] = toastState.visible.splice(evictIdx, 1)
      clearItemTimer(evicted.id)
      toastState.queue.unshift(evicted)
      toastState.visible.unshift(item)
    } else {
      // All 3 visible are already critical; prepend to queue so it appears next.
      toastState.queue.unshift(item)
    }
  } else {
    toastState.queue.push(item)
  }

  return item.id
}

export function pauseToast(id: number) {
  const item = toastState.visible.find((t) => t.id === id)
  if (!item || item.paused || item.durationMs <= 0) return
  item.paused = true
  clearItemTimer(id)
  const start = startedAt.get(id)
  if (start) {
    const elapsed = Date.now() - start
    item.remainingMs = Math.max(500, item.remainingMs - elapsed)
  }
}

export function resumeToast(id: number) {
  const item = toastState.visible.find((t) => t.id === id)
  if (!item || !item.paused) return
  item.paused = false
  scheduleDismiss(item)
}

export function dismissToast(id: number) {
  clearItemTimer(id)
  startedAt.delete(id)
  const vIdx = toastState.visible.findIndex((t) => t.id === id)
  if (vIdx >= 0) {
    toastState.visible.splice(vIdx, 1)
    promoteQueue()
    return
  }
  const qIdx = toastState.queue.findIndex((t) => t.id === id)
  if (qIdx >= 0) {
    toastState.queue.splice(qIdx, 1)
  }
}

export function dismissTaskToast(taskId: string) {
  const targets = [
    ...toastState.visible.filter((t) => t.taskId === taskId),
    ...toastState.queue.filter((t) => t.taskId === taskId),
  ]
  for (const t of targets) {
    dismissToast(t.id)
  }
}

export const notifySuccess = (title: string, detail?: string) => notify({ level: 'success', title, detail })
export const notifyInfo = (title: string, detail?: string) => notify({ level: 'info', title, detail })
export const notifyWarning = (title: string, detail?: string) => notify({ level: 'warning', title, detail })
export const notifyError = (
  title: string,
  detail?: string,
  action?: { label: string; onAction: () => void },
) =>
  notify({
    level: 'error',
    title,
    detail,
    actionLabel: action?.label,
    onAction: action?.onAction,
  })
export const notifyCritical = (
  title: string,
  detail?: string,
  action?: { label: string; onAction: () => void },
) =>
  notify({
    level: 'critical',
    title,
    detail,
    actionLabel: action?.label,
    onAction: action?.onAction,
  })
export const notifyTask = (
  taskId: string,
  title: string,
  detail?: string,
  action?: { label: string; onAction: () => void },
) =>
  notify({
    level: 'task',
    taskId,
    dedupeKey: `task|${taskId}`,
    title,
    detail,
    actionLabel: action?.label,
    onAction: action?.onAction,
  })
