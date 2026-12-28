import type { BaseConfig } from './types'
import { canonicalizeIP, canonicalizeKernelDst, isIPv6String } from './staticRoute'

export type RouteSourceKind = '直连' | 'WAN' | 'PD' | '用户静态' | 'TUN' | '其他组件' | '未知'

export interface EnrichedKernelRoute {
  key: string
  family: 'IPv4' | 'IPv6'
  dst: string
  isDefault: boolean
  gateway: string
  isDirect: boolean
  dev: string
  logicalOwner: string
  table: string
  type: string
  protocol: string
  scope: string
  metric: number
  prefsrc: string
  flags: string[]
  source: RouteSourceKind
  ownerPage: string
  ownerLabel: string
  statusLabel: string
  statusTone: 'ok' | 'warn' | 'err' | 'neutral'
  isConcise: boolean
  raw: Record<string, any>
}

export interface EnrichedPolicyRule {
  key: string
  family: 'IPv4' | 'IPv6'
  priority: number
  matchSummary: string
  actionSummary: string
  protocol: string
  source: string
  ownerPage: string
  ownerLabel: string
  statusLabel: string
  raw: Record<string, any>
}

export interface RouteLookupResponse {
  queried_at_utc: string
  family: string
  dst: string
  from?: string
  iif?: string
  mark?: string
  assumptions: string[]
  matched: boolean
  action: string
  routes: Array<Record<string, any>>
  error?: string
}

export function resolveInterfaceOwner(dev: string, cfg: BaseConfig | null): { label: string; page: string; kind: 'lan' | 'wan' | 'tun' | 'lo' | '' } {
  if (!dev) return { label: '', page: '', kind: '' }
  if (dev === 'lo') return { label: '本机回环', page: '', kind: 'lo' }
  if (dev === 'px_in' || dev === 'tun0') return { label: 'TUN 交接', page: 'POL-01', kind: 'tun' }
  if (!cfg) return { label: '', page: '', kind: '' }
  for (const l of cfg.lans || []) {
    if (l.bridge_name === dev) return { label: l.name, page: 'NET-03', kind: 'lan' }
  }
  for (const w of cfg.wans || []) {
    if (w.mode === 'pppoe' && `nxppp${w.route_table}` === dev) {
      return { label: `${w.name} (PPPoE)`, page: 'NET-02', kind: 'wan' }
    }
    if (w.interface === dev) {
      return { label: w.name, page: 'NET-02', kind: 'wan' }
    }
  }
  return { label: '', page: '', kind: '' }
}

export function classifyKernelRoute(raw: Record<string, any>, isV6: boolean, cfg: BaseConfig | null, index: number): EnrichedKernelRoute {
  const rawDst = String(raw.dst || '')
  const isDefault = rawDst === 'default' || rawDst === '0.0.0.0/0' || rawDst === '::/0'
  const dst = rawDst === 'default' ? (isV6 ? '::/0' : '0.0.0.0/0') : rawDst
  const gateway = String(raw.gateway || '')
  const dev = String(raw.dev || '')
  const table = String(raw.table || 'main')
  const type = String(raw.type || 'unicast')
  const protocol = String(raw.protocol || '未知')
  const scope = String(raw.scope || '-')
  const metric = typeof raw.metric === 'number' ? raw.metric : (isV6 ? 1024 : 0)
  const prefsrc = String(raw.prefsrc || '')
  const flags: string[] = Array.isArray(raw.flags) ? raw.flags.map(String) : []
  const isDirect = !gateway && (type === 'unicast' || type === 'local')

  const ifaceInfo = resolveInterfaceOwner(dev, cfg)
  const wanTables = new Map<string, string>()
  const pdLanBridges = new Set<string>()
  if (cfg) {
    for (const w of cfg.wans || []) {
      wanTables.set(String(w.route_table), w.name)
    }
    for (const l of cfg.lans || []) {
      if (l.enable_ipv6_ra) pdLanBridges.add(l.bridge_name)
    }
  }

  let source: RouteSourceKind = '未知'
  let ownerPage = ''
  let ownerLabel = ''

  if (table === '100' || dev === 'px_in' || dev === 'tun0') {
    source = 'TUN'
    ownerPage = 'POL-01'
    ownerLabel = '一级分流'
  } else if (protocol === 'kernel') {
    source = '直连'
    if (ifaceInfo.kind === 'lan') {
      ownerPage = 'NET-03'
      ownerLabel = '内网设置'
    } else if (ifaceInfo.kind === 'wan') {
      ownerPage = 'NET-02'
      ownerLabel = '外网设置'
    }
  } else if (protocol === 'dhcp' || protocol === 'ra') {
    if (isV6 && !isDefault && pdLanBridges.has(dev)) {
      source = 'PD'
      ownerPage = 'NET-04'
      ownerLabel = 'IPv6 设置'
    } else if (wanTables.has(table) || ifaceInfo.kind === 'wan') {
      source = 'WAN'
      ownerPage = isV6 ? 'NET-04' : 'NET-02'
      ownerLabel = isV6 ? 'IPv6 设置' : '外网设置'
    } else {
      source = '未知'
    }
  } else if (protocol === 'static') {
    const canonDst = canonicalizeKernelDst(rawDst, isV6)
    const canonGW = canonicalizeIP(gateway)
    const matchedStatic = (cfg?.static_routes || []).some((sr) => {
      if (sr.disabled) return false
      if (isIPv6String(sr.destination) !== isV6) return false
      if (sr.interface !== dev) return false
      if (canonicalizeKernelDst(sr.destination, isV6) !== canonDst) return false
      if (canonicalizeIP(sr.gateway) !== canonGW) return false
      if (sr.metric > 0 && sr.metric !== metric) return false
      return true
    })
    if (matchedStatic && table === 'main') {
      source = '用户静态'
      ownerPage = 'NET-07'
      ownerLabel = '静态路由'
    } else if (wanTables.has(table)) {
      source = 'WAN'
      ownerPage = 'NET-02'
      ownerLabel = '外网设置'
    } else if (isV6 && !isDefault && pdLanBridges.has(dev)) {
      source = 'PD'
      ownerPage = 'NET-04'
      ownerLabel = 'IPv6 设置'
    } else {
      source = '未知'
    }
  } else if (['boot', 'bird', 'bgp', 'ospf', 'babel', 'zebra', 'isis'].includes(protocol)) {
    source = '其他组件'
  } else {
    source = '未知'
  }

  const linkdown = flags.includes('linkdown')
  const isConcise =
    table !== 'local' &&
    table !== '255' &&
    type !== 'local' &&
    type !== 'broadcast' &&
    type !== 'anycast' &&
    type !== 'multicast'

  return {
    key: `${isV6 ? '6' : '4'}|${table}|${dst}|${gateway}|${dev}|${metric}|${type}|${index}`,
    family: isV6 ? 'IPv6' : 'IPv4',
    dst,
    isDefault,
    gateway,
    isDirect,
    dev: dev || '-',
    logicalOwner: ifaceInfo.label,
    table,
    type,
    protocol,
    scope,
    metric,
    prefsrc,
    flags,
    source,
    ownerPage,
    ownerLabel,
    statusLabel: linkdown ? '接口不可用' : '已安装',
    statusTone: linkdown ? 'warn' : 'ok',
    isConcise,
    raw,
  }
}

export function classifyPolicyRule(raw: Record<string, any>, isV6: boolean, cfg: BaseConfig | null, index: number): EnrichedPolicyRule {
  const priority = typeof raw.priority === 'number' ? raw.priority : 0
  const proto = String(raw.protocol || '')
  const parts: string[] = []
  if (raw.src && raw.src !== 'all') {
    parts.push(`src=${raw.src}${raw.srclen !== undefined ? '/' + raw.srclen : ''}`)
  }
  if (raw.dst && raw.dst !== 'all') {
    parts.push(`dst=${raw.dst}${raw.dstlen !== undefined ? '/' + raw.dstlen : ''}`)
  }
  if (raw.iif) parts.push(`iif=${raw.iif}`)
  if (raw.oif) parts.push(`oif=${raw.oif}`)
  if (raw.fwmark) parts.push(`fwmark=${raw.fwmark}`)
  if (raw.uid_range) parts.push(`uid=${raw.uid_range}`)
  if (raw.suppress_prefixlen !== undefined) parts.push(`suppress_prefixlen=${raw.suppress_prefixlen}`)
  const matchSummary = parts.length ? parts.join(' · ') : 'all'

  let actionSummary = ''
  if (raw.goto !== undefined) actionSummary = `goto ${raw.goto}`
  else if (raw.action && raw.action !== 'table') actionSummary = String(raw.action)
  else if (raw.table) actionSummary = `lookup ${raw.table}`
  else actionSummary = '未知'

  const wanTables = new Set((cfg?.wans || []).map((w) => String(w.route_table)))
  let source = '未知'
  let ownerPage = ''
  let ownerLabel = ''

  if (priority === 0 || priority === 32766 || priority === 32767) {
    source = '内核默认'
  } else if (proto === '196') {
    source = 'WAN 健康调度 (proto 196)'
    ownerPage = 'POL-02'
    ownerLabel = '多 WAN 管理'
  } else if (proto === '198') {
    source = '严格线路保护 (proto 198)'
    ownerPage = 'POL-03'
    ownerLabel = '线路分流'
  } else if (String(raw.table || '') === '100' || String(raw.fwmark || '') === '0x10') {
    source = '一级分流 TUN'
    ownerPage = 'POL-01'
    ownerLabel = '一级分流'
  } else if (priority >= 1000 && priority < 10000) {
    source = '线路分流规则'
    ownerPage = 'POL-03'
    ownerLabel = '线路分流'
  } else if (priority === 80 || priority >= 11000 && priority < 20000 || wanTables.has(String(raw.table || ''))) {
    source = isV6 ? 'IPv6 / WAN 选路' : '多 WAN 选路'
    ownerPage = isV6 ? 'NET-04' : 'POL-02'
    ownerLabel = isV6 ? 'IPv6 设置' : '多 WAN 管理'
  }

  return {
    key: `${isV6 ? '6' : '4'}|${priority}|${index}`,
    family: isV6 ? 'IPv6' : 'IPv4',
    priority,
    matchSummary,
    actionSummary,
    protocol: proto || '-',
    source,
    ownerPage,
    ownerLabel,
    statusLabel: '已生效',
    raw,
  }
}

export function maskIPString(val: string): string {
  if (!val) return val
  // Keep default, RFC1918, loopback, link-local, ULA
  if (
    val === '0.0.0.0/0' ||
    val === '::/0' ||
    val === 'default' ||
    /^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.|127\.|169\.254\.)/.test(val) ||
    /^(fe80:|fc|fd|::1|ff)/i.test(val)
  ) {
    return val
  }
  if (val.includes('.')) {
    const [ip, plen] = val.split('/')
    const parts = ip.split('.')
    if (parts.length === 4) {
      return `${parts[0]}.${parts[1]}.x.x${plen ? '/' + plen : ''}`
    }
  }
  if (val.includes(':')) {
    const [ip, plen] = val.split('/')
    const segs = ip.split(':')
    if (segs.length >= 2) {
      return `${segs[0]}:${segs[1]}:xxxx::xxxx${plen ? '/' + plen : ''}`
    }
  }
  return val
}

export function buildRouteDiagnosticSnapshot(opts: {
  sampledAt: string
  family: 'v4' | 'v6'
  viewMode: 'concise' | 'advanced'
  scope: 'filtered' | 'all'
  maskSensitive: boolean
  routes: EnrichedKernelRoute[]
  rules: EnrichedPolicyRule[]
}) {
  const mask = (s: string) => (opts.maskSensitive ? maskIPString(s) : s)
  return {
    format: 'nexvia-route-snapshot-v1',
    readonly_diagnostic_snapshot: true,
    cannot_restore_as_config: true,
    sampled_at_utc: opts.sampledAt || 'unknown',
    family: opts.family === 'v6' ? 'ipv6' : 'ipv4',
    view_mode: opts.viewMode,
    export_scope: opts.scope,
    masked: opts.maskSensitive,
    route_count: opts.routes.length,
    rule_count: opts.rules.length,
    routes: opts.routes.map((r) => ({
      dst: mask(r.dst),
      gateway: r.isDirect ? 'direct' : mask(r.gateway),
      dev: r.dev,
      logical_owner: r.logicalOwner || 'unknown',
      table: r.table,
      type: r.type,
      protocol: r.protocol,
      scope: r.scope,
      metric: r.metric,
      source: r.source,
      status: r.statusLabel,
    })),
    policy_rules: opts.rules.map((rl) => ({
      priority: rl.priority,
      match: opts.maskSensitive ? rl.matchSummary.replace(/\b(\d{1,3}\.\d{1,3})\.\d{1,3}\.\d{1,3}\b/g, '$1.x.x') : rl.matchSummary,
      action: rl.actionSummary,
      protocol: rl.protocol,
      source: rl.source,
    })),
  }
}

export function formatLookupActionLabel(action: string): { label: string; tone: 'ok' | 'warn' | 'err' | 'info' | 'neutral' } {
  switch (action) {
    case 'gateway':
      return { label: '经下一跳网关转发', tone: 'ok' }
    case 'direct':
      return { label: '直连链路发出', tone: 'ok' }
    case 'local':
      return { label: '本机接收', tone: 'info' }
    case 'tun_handoff':
      return { label: 'TUN 交接（不推断二级出口）', tone: 'info' }
    case 'reject':
      return { label: '黑洞 / 拒绝', tone: 'err' }
    case 'unreachable':
    case 'no_route':
      return { label: '无路由 / 不可达', tone: 'err' }
    default:
      return { label: '未知', tone: 'warn' }
  }
}
