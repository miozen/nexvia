// Device-timezone-aware time formatting utilities for Nexvia Web UI (UI-G08 / D86).
// Defaults to Asia/Shanghai (UTC+8) and synchronizes with the device's configured timezone.
// Timezone display changes NEVER rewrite historical stored timestamps or duplicate cron triggers.

import { ref } from 'vue'

export const deviceTimezone = ref<string>('Asia/Shanghai')

export function setDeviceTimezone(tz?: string | null) {
  const clean = (tz || '').trim()
  if (!clean) return
  try {
    // Validate IANA timezone identifier via Intl
    new Intl.DateTimeFormat('en-US', { timeZone: clean }).format(new Date())
    deviceTimezone.value = clean
  } catch {
    // Keep previous valid timezone if invalid string received
  }
}

export function getDeviceTimezone(): string {
  return deviceTimezone.value
}

function parseDate(input?: string | number | null): Date | null {
  if (input === null || input === undefined) return null
  const raw = String(input).trim()
  if (!raw || raw === '-') return null
  if (/^\d{9,13}$/.test(raw)) {
    const num = Number(raw)
    if (!Number.isFinite(num) || num <= 0) return null
    const ms = raw.length <= 10 ? num * 1000 : num
    const d = new Date(ms)
    return Number.isNaN(d.getTime()) ? null : d
  }
  const d = new Date(raw)
  return Number.isNaN(d.getTime()) ? null : d
}

function formatParts(d: Date, tz: string): Record<string, string> {
  const fmt = new Intl.DateTimeFormat('en-GB', {
    timeZone: tz,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
  })
  const out: Record<string, string> = {}
  for (const p of fmt.formatToParts(d)) {
    if (p.type !== 'literal') out[p.type] = p.value
  }
  if (out.hour === '24') out.hour = '00'
  return out
}

export function formatLocalDateTime(input?: string | number | null, tz = deviceTimezone.value): string {
  if (input === 0 || input === '0') return '永久'
  const d = parseDate(input)
  if (!d) return input ? String(input) : '-'
  const p = formatParts(d, tz)
  return `${p.year}-${p.month}-${p.day} ${p.hour}:${p.minute}:${p.second}`
}

export function formatLocalClock(input?: string | number | null, tz = deviceTimezone.value): string {
  const d = parseDate(input)
  if (!d) return input ? String(input) : '-'
  const p = formatParts(d, tz)
  return `${p.hour}:${p.minute}:${p.second}`
}

// Formats compact UTC snapshot IDs like "20261219T020000.944315115Z" into human-readable
// device-local timestamps like "2026-12-19 10:00". Non-timestamp IDs are returned as-is.
export function formatSnapshotVersion(input?: string | null, tz = deviceTimezone.value): string {
  const raw = String(input || '').trim()
  if (!raw) return '未导入'
  const m = raw.match(/^(\d{4})(\d{2})(\d{2})T(\d{2})(\d{2})(\d{2})(?:\.\d+)?Z$/)
  if (m) {
    const iso = `${m[1]}-${m[2]}-${m[3]}T${m[4]}:${m[5]}:${m[6]}Z`
    const d = parseDate(iso)
    if (d) {
      const p = formatParts(d, tz)
      return `${p.year}-${p.month}-${p.day} ${p.hour}:${p.minute}`
    }
  }
  const d = parseDate(raw)
  if (d) {
    const p = formatParts(d, tz)
    return `${p.year}-${p.month}-${p.day} ${p.hour}:${p.minute}`
  }
  return raw
}
