// Unified data, capacity, traffic, and rate formatting utilities (UI-G08 / UI-ALIGN-02B).
// Rules:
// - Memory & disk capacity: G (based on real GiB from MiB)
// - Cumulative traffic: GB
// - Real-time upload/download throughput: KB/s or MB/s (never reverted to Mbps)
// - Physical NIC negotiated link speed: Mbps / Gbps
// - Unknown or failed metric: NEVER faked as 0 or normal; renders "未知" or "-"

export function formatCapacityGFromMiB(mib?: number | null): string {
  if (mib === null || mib === undefined || !Number.isFinite(Number(mib)) || Number(mib) < 0) {
    return '未知'
  }
  const g = Number(mib) / 1024
  return `${g >= 100 ? g.toFixed(0) : g.toFixed(1)} G`
}

export function formatTrafficGB(bytes?: number | null): string {
  if (bytes === null || bytes === undefined || !Number.isFinite(Number(bytes)) || Number(bytes) < 0) {
    return '未知'
  }
  return `${(Number(bytes) / (1024 * 1024 * 1024)).toFixed(2)} GB`
}

export function formatSpeedParts(bytesPerSec?: number | null): { value: string; unit: 'KB/s' | 'MB/s' } | null {
  if (bytesPerSec === null || bytesPerSec === undefined || !Number.isFinite(Number(bytesPerSec)) || Number(bytesPerSec) < 0) {
    return null
  }
  const bps = Number(bytesPerSec)
  if (bps >= 1024 * 1024) {
    return { value: (bps / (1024 * 1024)).toFixed(2), unit: 'MB/s' }
  }
  return { value: (bps / 1024).toFixed(1), unit: 'KB/s' }
}

export function formatSpeedText(bytesPerSec?: number | null): string {
  const parts = formatSpeedParts(bytesPerSec)
  if (!parts) return '未知'
  return `${parts.value} ${parts.unit}`
}

export function formatLinkSpeed(mbps?: number | null, carrier?: boolean): string {
  if (carrier === false) return '未插线'
  if (mbps === null || mbps === undefined || !Number.isFinite(Number(mbps)) || Number(mbps) <= 0) {
    return carrier ? '已连接' : '未知'
  }
  const v = Number(mbps)
  if (v >= 1000) {
    const g = v / 1000
    return `${Number.isInteger(g) ? g : g.toFixed(1)} Gbps`
  }
  return `${v} Mbps`
}

export const CHART_COLORS = {
  rx: '#16a34a', // Downlink green
  tx: '#2563eb', // Uplink blue
} as const
