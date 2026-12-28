import type { BaseConfig, TimeGroup } from './types'

export type ObjectMapKey = 'ip_groups' | 'mac_groups' | 'domain_groups' | 'port_groups' | 'protocol_groups'

export const WEEKDAY_OPTIONS = [
  { value: 'Mon', label: '周一' },
  { value: 'Tue', label: '周二' },
  { value: 'Wed', label: '周三' },
  { value: 'Thu', label: '周四' },
  { value: 'Fri', label: '周五' },
  { value: 'Sat', label: '周六' },
  { value: 'Sun', label: '周日' },
]

export const STANDARD_PROTOCOLS = [
  { value: 'tcp', label: 'TCP (6)' },
  { value: 'udp', label: 'UDP (17)' },
  { value: 'icmp', label: 'ICMP IPv4 (1)' },
  { value: 'icmpv6', label: 'ICMPv6 (58)' },
  { value: 'gre', label: 'GRE (47)' },
  { value: 'esp', label: 'ESP (50)' },
  { value: 'ah', label: 'AH (51)' },
  { value: 'sctp', label: 'SCTP (132)' },
]

export function normalizeMAC(raw: string): string {
  const s = raw.trim().toLowerCase().replace(/-/g, ':')
  if (/^[0-9a-f]{12}$/.test(s)) {
    return s.match(/.{2}/g)!.join(':')
  }
  return s
}

export function normalizeObjectMembers(kind: ObjectMapKey, rawText: string): { items: string[]; duplicatesRemoved: number } {
  const parts = rawText
    .split(/[\n,;]+/)
    .map((s) => s.trim())
    .filter(Boolean)
  const seen = new Set<string>()
  const out: string[] = []
  let duplicatesRemoved = 0
  for (let p of parts) {
    if (kind === 'mac_groups') {
      p = normalizeMAC(p)
    } else if (kind === 'domain_groups') {
      p = p.toLowerCase().replace(/\.$/, '')
    } else if (kind === 'port_groups' || kind === 'protocol_groups') {
      p = p.toLowerCase()
    }
    if (seen.has(p)) {
      duplicatesRemoved++
      continue
    }
    seen.add(p)
    out.push(p)
  }
  return { items: out, duplicatesRemoved }
}

export function classifyIPGroupFamily(members: string[]): { label: string; tone: 'ok' | 'info' | 'warn' | 'neutral'; v4: number; v6: number } {
  if (!members.length) return { label: '空组（不匹配）', tone: 'warn', v4: 0, v6: 0 }
  let v4 = 0
  let v6 = 0
  for (const m of members) {
    if (m.includes(':')) v6++
    else v4++
  }
  if (v4 > 0 && v6 > 0) return { label: `双栈混合 (${v4}v4/${v6}v6)`, tone: 'info', v4, v6 }
  if (v6 > 0) return { label: `IPv6 (${v6})`, tone: 'info', v4, v6 }
  return { label: `IPv4 (${v4})`, tone: 'ok', v4, v6 }
}

export function findObjectReferences(cfg: BaseConfig | null, kind: ObjectMapKey, groupName: string): string[] {
  if (!cfg) return []
  const refs: string[] = []
  if (kind === 'ip_groups') {
    for (const acl of cfg.security?.acl_rules || []) {
      if (acl.src_group === groupName || acl.dst_group === groupName) {
        refs.push(`ACL 规则「${acl.name}」`)
      }
    }
    for (const lr of cfg.policy?.line_rules || []) {
      if (lr.src_group === groupName || lr.dst_group === groupName) {
        refs.push(`线路分流「${lr.name}」`)
      }
    }
    for (const cp of cfg.policy?.custom_paths || []) {
      if (cp.src_group === groupName || cp.dst_group === groupName) {
        refs.push(`自定义分流「${cp.name}」`)
      }
    }
  } else if (kind === 'mac_groups') {
    for (const cp of cfg.policy?.custom_paths || []) {
      if (cp.src_mac_group === groupName) refs.push(`自定义分流「${cp.name}」`)
    }
  } else if (kind === 'port_groups') {
    for (const cp of cfg.policy?.custom_paths || []) {
      if (cp.port_group === groupName) refs.push(`自定义分流「${cp.name}」`)
    }
    for (const acl of cfg.security?.acl_rules || []) {
      if (acl.port_group === groupName) refs.push(`ACL 规则「${acl.name}」`)
    }
  } else if (kind === 'protocol_groups') {
    for (const cp of cfg.policy?.custom_paths || []) {
      if (cp.protocol_group === groupName) refs.push(`自定义分流「${cp.name}」`)
    }
  }
  return refs
}

export function formatWeekdays(days?: string[]): string {
  if (!days || days.length === 0) return '空（不匹配）'
  if (days.length === 7) return '每天'
  const map = new Map(WEEKDAY_OPTIONS.map((w) => [w.value, w.label]))
  return days.map((d) => map.get(d) || d).join('、')
}

export function isTimeGroupCrossMidnight(tg: TimeGroup): boolean {
  return Boolean(tg.start_time && tg.end_time && tg.start_time > tg.end_time)
}

export function evaluateTimeGroupNow(tg: TimeGroup, now = new Date()): { label: string; tone: 'ok' | 'neutral' | 'warn' } {
  if (!tg.days || tg.days.length === 0) return { label: '空组（不匹配）', tone: 'warn' }
  const ymd = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`
  if (tg.valid_from && ymd < tg.valid_from) return { label: '未到生效期', tone: 'neutral' }
  if (tg.valid_to && ymd > tg.valid_to) return { label: '已过有效期', tone: 'neutral' }

  const dayOrder = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat']
  const today = dayOrder[now.getDay()]
  const yesterday = dayOrder[(now.getDay() + 6) % 7]
  const hhmm = `${String(now.getHours()).padStart(2, '0')}:${String(now.getMinutes()).padStart(2, '0')}`

  if (isTimeGroupCrossMidnight(tg)) {
    const matchTodayEvening = tg.days.includes(today) && hhmm >= tg.start_time
    const matchFromYesterday = tg.days.includes(yesterday) && hhmm < tg.end_time
    return matchTodayEvening || matchFromYesterday
      ? { label: '当前匹配时段', tone: 'ok' }
      : { label: '非当前时段', tone: 'neutral' }
  }
  const active = tg.days.includes(today) && hhmm >= tg.start_time && hhmm < tg.end_time
  return active ? { label: '当前匹配时段', tone: 'ok' } : { label: '非当前时段', tone: 'neutral' }
}
