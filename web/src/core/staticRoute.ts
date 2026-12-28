import type { BaseConfig, InterfaceSnapshot, StaticRoute } from './types'

export interface LiveRoutesState {
  loaded: boolean
  error: string
  sampledAt: string
  ipv4_routes: any[]
  ipv6_routes: any[]
  ipv4_rules: any[]
  ipv6_rules: any[]
}

export interface StaticRouteRuntimeStatus {
  state: 'disabled' | 'pending' | 'unknown' | 'installed' | 'linkdown' | 'missing'
  label: string
  tone: 'ok' | 'warn' | 'err' | 'info' | 'neutral'
  reason: string
  actual?: {
    dst: string
    gateway: string
    dev: string
    table: string
    protocol: string
    metric: number | null
    flags: string[]
  }
}

export interface StaticRouteInterfaceOption {
  value: string
  label: string
  kind: 'LAN' | 'WAN' | 'WAN-PPP'
  logicalName: string
  linkUp: boolean | null
}

export function isIPv6String(s?: string): boolean {
  return String(s || '').includes(':')
}

export function parseIPv4ToUint32(ip: string): number | null {
  const parts = ip.trim().split('.')
  if (parts.length !== 4) return null
  let v = 0
  for (const p of parts) {
    if (!/^\d{1,3}$/.test(p)) return null
    const n = Number(p)
    if (n < 0 || n > 255) return null
    v = (v * 256) + n
  }
  return v >>> 0
}

export function uint32ToIPv4(v: number): string {
  return [(v >>> 24) & 255, (v >>> 16) & 255, (v >>> 8) & 255, v & 255].join('.')
}

export function maskToPrefixLen(mask: string): number | null {
  const m = mask.trim()
  if (/^\d{1,2}$/.test(m)) {
    const n = Number(m)
    return n >= 0 && n <= 32 ? n : null
  }
  const u = parseIPv4ToUint32(m)
  if (u === null) return null
  if (u === 0) return 0
  // Valid contiguous mask: inverted + 1 is power of two
  const inv = (~u) >>> 0
  if ((inv & (inv + 1)) !== 0) return null
  let bits = 0
  let cur = u
  while ((cur & 0x80000000) !== 0) {
    bits++
    cur = (cur << 1) >>> 0
  }
  return bits
}

export function normalizeIPv4CIDR(rawDest: string, maskInput?: string): { cidr: string; normalized: boolean; error?: string } {
  const s = rawDest.trim()
  if (!s) return { cidr: '', normalized: false, error: '请输入目的地址' }
  let ipPart = s
  let prefixLen: number | null = null
  if (s.includes('/')) {
    const [a, b, ...rest] = s.split('/')
    if (rest.length > 0) return { cidr: s, normalized: false, error: 'IPv4 CIDR 格式无效' }
    ipPart = a.trim()
    prefixLen = maskToPrefixLen(b)
  } else if (maskInput && maskInput.trim()) {
    prefixLen = maskToPrefixLen(maskInput)
  } else {
    prefixLen = 32
  }
  const ipNum = parseIPv4ToUint32(ipPart)
  if (ipNum === null || prefixLen === null) {
    return { cidr: s, normalized: false, error: 'IPv4 地址或掩码格式无效' }
  }
  const maskNum = prefixLen === 0 ? 0 : ((0xffffffff << (32 - prefixLen)) >>> 0)
  const netNum = (ipNum & maskNum) >>> 0
  const cidr = `${uint32ToIPv4(netNum)}/${prefixLen}`
  return { cidr, normalized: cidr !== s }
}

function parseIPv6Hextets(addr: string): number[] | null {
  const raw = addr.trim().toLowerCase()
  if (!raw || raw.includes('%') || raw.includes('.')) return null
  const halves = raw.split('::')
  if (halves.length > 2) return null
  const left = halves[0] ? halves[0].split(':') : []
  const right = halves.length === 2 && halves[1] ? halves[1].split(':') : []
  const parsePart = (arr: string[]) => {
    const out: number[] = []
    for (const seg of arr) {
      if (!/^[0-9a-f]{1,4}$/.test(seg)) return null
      out.push(parseInt(seg, 16))
    }
    return out
  }
  const l = parsePart(left)
  const r = parsePart(right)
  if (!l || !r) return null
  if (halves.length === 1) {
    return l.length === 8 ? l : null
  }
  const missing = 8 - (l.length + r.length)
  if (missing < 1) return null
  return [...l, ...Array(missing).fill(0), ...r]
}

function formatIPv6Hextets(h: number[]): string {
  let bestStart = -1
  let bestLen = 0
  let curStart = -1
  let curLen = 0
  for (let i = 0; i < 8; i++) {
    if (h[i] === 0) {
      if (curStart === -1) curStart = i
      curLen++
      if (curLen > bestLen) {
        bestStart = curStart
        bestLen = curLen
      }
    } else {
      curStart = -1
      curLen = 0
    }
  }
  if (bestLen < 2) {
    return h.map((x) => x.toString(16)).join(':')
  }
  const left = h.slice(0, bestStart).map((x) => x.toString(16)).join(':')
  const right = h.slice(bestStart + bestLen).map((x) => x.toString(16)).join(':')
  return `${left}::${right}`
}

export function normalizeIPv6CIDR(rawDest: string): { cidr: string; normalized: boolean; error?: string } {
  const s = rawDest.trim()
  if (!s) return { cidr: '', normalized: false, error: '请输入 IPv6 目的 CIDR' }
  const [addrPart, lenPart, ...rest] = s.split('/')
  if (rest.length > 0) return { cidr: s, normalized: false, error: 'IPv6 CIDR 格式无效' }
  const hextets = parseIPv6Hextets(addrPart)
  if (!hextets) return { cidr: s, normalized: false, error: 'IPv6 地址格式无效' }
  const prefixLen = lenPart === undefined ? 128 : (/^\d{1,3}$/.test(lenPart) ? Number(lenPart) : -1)
  if (prefixLen < 0 || prefixLen > 128) return { cidr: s, normalized: false, error: 'IPv6 前缀长度须在 0–128 之间' }
  const masked = hextets.slice()
  for (let i = 0; i < 8; i++) {
    const bitStart = i * 16
    if (prefixLen <= bitStart) {
      masked[i] = 0
    } else if (prefixLen < bitStart + 16) {
      const keep = prefixLen - bitStart
      const mask = (0xffff << (16 - keep)) & 0xffff
      masked[i] &= mask
    }
  }
  const cidr = `${formatIPv6Hextets(masked)}/${prefixLen}`
  return { cidr, normalized: cidr !== s }
}

export function canonicalizeIP(addr?: string): string {
  const s = String(addr || '').trim()
  if (!s) return ''
  if (s.includes(':')) {
    const h = parseIPv6Hextets(s)
    return h ? formatIPv6Hextets(h) : s.toLowerCase()
  }
  return s
}

export function canonicalizeKernelDst(dst: string, isV6: boolean): string {
  const s = String(dst || '').trim()
  if (s === 'default') return isV6 ? '::/0' : '0.0.0.0/0'
  if (isV6) {
    const r = normalizeIPv6CIDR(s)
    return r.error ? s.toLowerCase() : r.cidr
  }
  const r = normalizeIPv4CIDR(s)
  return r.error ? s : r.cidr
}

export function staticRouteKey(r: StaticRoute): string {
  return `${r.destination}|${r.gateway || ''}|${r.interface}|${r.metric || 0}|${!!r.disabled}`
}

export function buildStaticRouteInterfaceOptions(
  cfg: BaseConfig | null,
  ifaces: InterfaceSnapshot[],
): StaticRouteInterfaceOption[] {
  if (!cfg) return []
  const byName = new Map(ifaces.map((i) => [i.name, i]))
  const opts: StaticRouteInterfaceOption[] = []
  const seen = new Set<string>()
  for (const l of cfg.lans || []) {
    if (!l.bridge_name || seen.has(l.bridge_name)) continue
    seen.add(l.bridge_name)
    const snap = byName.get(l.bridge_name)
    const linkUp = snap ? Boolean(snap.up || snap.carrier) : null
    opts.push({
      value: l.bridge_name,
      label: `${l.name} (${l.bridge_name}) · ${l.cidr}${linkUp === null ? '' : linkUp ? ' · UP' : ' · DOWN'}`,
      kind: 'LAN',
      logicalName: l.name,
      linkUp,
    })
  }
  for (const w of cfg.wans || []) {
    if (w.mode === 'pppoe') {
      const ppp = `nxppp${w.route_table}`
      if (!seen.has(ppp)) {
        seen.add(ppp)
        const snap = byName.get(ppp)
        const linkUp = snap ? Boolean(snap.up || snap.carrier) : null
        opts.push({
          value: ppp,
          label: `${w.name} PPPoE (${ppp})${linkUp === null ? '' : linkUp ? ' · UP' : ' · DOWN'}`,
          kind: 'WAN-PPP',
          logicalName: w.name,
          linkUp,
        })
      }
      if (w.modem_mgmt_cidr && w.interface && !seen.has(w.interface)) {
        seen.add(w.interface)
        const snap = byName.get(w.interface)
        const linkUp = snap ? Boolean(snap.up || snap.carrier) : null
        opts.push({
          value: w.interface,
          label: `${w.name} 光猫承载 (${w.interface}) · ${w.modem_mgmt_cidr}${linkUp === null ? '' : linkUp ? ' · UP' : ' · DOWN'}`,
          kind: 'WAN',
          logicalName: `${w.name} (光猫)`,
          linkUp,
        })
      }
    } else if (w.interface && !seen.has(w.interface)) {
      seen.add(w.interface)
      const snap = byName.get(w.interface)
      const linkUp = snap ? Boolean(snap.up || snap.carrier) : null
      opts.push({
        value: w.interface,
        label: `${w.name} (${w.interface}) · ${w.mode}${linkUp === null ? '' : linkUp ? ' · UP' : ' · DOWN'}`,
        kind: 'WAN',
        logicalName: w.name,
        linkUp,
      })
    }
  }
  return opts
}

export function matchKernelStaticRoute(
  r: StaticRoute,
  live: LiveRoutesState,
  ifaces: InterfaceSnapshot[],
  isApplied: boolean,
): StaticRouteRuntimeStatus {
  if (r.disabled) {
    return {
      state: 'disabled',
      label: '已停用',
      tone: 'neutral',
      reason: '配置已停用，未向内核下发路由。',
    }
  }
  if (!isApplied) {
    return {
      state: 'pending',
      label: '待应用',
      tone: 'warn',
      reason: '草稿尚未提交应用，内核路由尚未同步。',
    }
  }
  if (!live.loaded || live.error) {
    return {
      state: 'unknown',
      label: '未知',
      tone: 'warn',
      reason: live.error ? `读取内核路由表失败：${live.error}` : '尚未采集内核路由表。',
    }
  }

  const isV6 = isIPv6String(r.destination)
  const wantDst = canonicalizeKernelDst(r.destination, isV6)
  const wantGW = canonicalizeIP(r.gateway)
  const list = isV6 ? live.ipv6_routes : live.ipv4_routes

  const matches = list.filter((entry: any) => {
    const tbl = entry.table || 'main'
    if (tbl !== 'main') return false
    if (entry.dev !== r.interface) return false
    if (canonicalizeKernelDst(entry.dst || '', isV6) !== wantDst) return false
    const entryGW = canonicalizeIP(entry.gateway)
    if (entryGW !== wantGW) return false
    if (r.metric > 0) {
      const em = typeof entry.metric === 'number' ? entry.metric : 0
      if (em !== r.metric) return false
    }
    return true
  })

  if (matches.length > 0) {
    const m = matches.find((e: any) => e.protocol === 'static') || matches[0]
    const flags: string[] = Array.isArray(m.flags) ? m.flags : []
    const actual = {
      dst: String(m.dst || r.destination),
      gateway: String(m.gateway || ''),
      dev: String(m.dev || r.interface),
      table: String(m.table || 'main'),
      protocol: String(m.protocol || 'static'),
      metric: typeof m.metric === 'number' ? m.metric : (isV6 ? 1024 : 0),
      flags,
    }
    if (flags.includes('linkdown')) {
      return {
        state: 'linkdown',
        label: '接口不可用',
        tone: 'warn',
        reason: `内核已写入但出接口 ${r.interface} 链路处于 linkdown 状态，恢复后自动生效。`,
        actual,
      }
    }
    return {
      state: 'installed',
      label: '已安装',
      tone: 'ok',
      reason: '已在内核 main 表生效（已安装不代表对端回程或目标主机可达）。',
      actual,
    }
  }

  const snap = ifaces.find((i) => i.name === r.interface)
  if (!snap) {
    return {
      state: 'missing',
      label: '未生效',
      tone: 'err',
      reason: `内核未发现出接口 ${r.interface}，接口就绪后由 networkd 重新下发。`,
    }
  }
  if (!snap.up && !snap.carrier) {
    return {
      state: 'linkdown',
      label: '接口不可用',
      tone: 'warn',
      reason: `出接口 ${r.interface} 当前未处于 UP/载波在线状态，恢复后重新应用。`,
    }
  }
  return {
    state: 'missing',
    label: '未生效',
    tone: 'err',
    reason: '配置已启用但内核 main 表未检测到匹配条目（可能下一跳不可达或正在同步）。',
  }
}

export const COMMON_IPV4_MASKS = [
  { label: '255.255.255.0 (/24)', value: '24' },
  { label: '255.255.255.255 (/32 主机路由)', value: '32' },
  { label: '255.255.0.0 (/16)', value: '16' },
  { label: '255.255.255.128 (/25)', value: '25' },
  { label: '255.255.255.192 (/26)', value: '26' },
  { label: '255.255.255.240 (/28)', value: '28' },
  { label: '255.255.255.252 (/30)', value: '30' },
  { label: '255.255.240.0 (/20)', value: '20' },
  { label: '255.0.0.0 (/8)', value: '8' },
]
