// Local time formatting utilities for Nexvia Web UI.
// Converts ISO-8601 UTC strings or Unix epoch seconds into the browser's local timezone.

function pad2(n: number): string {
  return String(n).padStart(2, '0')
}

function parseDate(input?: string | number | null): Date | null {
  if (input === null || input === undefined) return null
  const raw = String(input).trim()
  if (!raw || raw === '-') return null
  // Pure integer string: Unix epoch seconds (e.g. dnsmasq lease expiry)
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

export function formatLocalDateTime(input?: string | number | null): string {
  if (input === 0 || input === '0') return '永久'
  const d = parseDate(input)
  if (!d) return input ? String(input) : '-'
  const y = d.getFullYear()
  const mo = pad2(d.getMonth() + 1)
  const da = pad2(d.getDate())
  const h = pad2(d.getHours())
  const mi = pad2(d.getMinutes())
  const s = pad2(d.getSeconds())
  return `${y}-${mo}-${da} ${h}:${mi}:${s}`
}

export function formatLocalClock(input?: string | number | null): string {
  const d = parseDate(input)
  if (!d) return input ? String(input) : '-'
  return `${pad2(d.getHours())}:${pad2(d.getMinutes())}:${pad2(d.getSeconds())}`
}
