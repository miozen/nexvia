import type { InterfaceSnapshot, LANConfig } from './types'

const VIRTUAL_PREFIXES = ['br_', 'br-', 'docker', 'veth', 'tun', 'tap', 'virbr', 'ppp', 'px_', 'wg', 'sit', 'gre', 'ip6tnl']

export function isPhysicalInterface(iface: Pick<InterfaceSnapshot, 'name' | 'is_physical'>): boolean {
  if (typeof iface.is_physical === 'boolean') return iface.is_physical
  const n = String(iface.name || '')
  if (!n || n === 'lo' || n.includes('.')) return false
  return !VIRTUAL_PREFIXES.some((p) => n.startsWith(p))
}

export function formatLogicalName(name?: string): string {
  const s = String(name || '').trim()
  if (!s) return '-'
  if (/^(wan|lan)\d+$/i.test(s)) return s.toUpperCase()
  return s
}

export function formatLanPortSummary(lan: Pick<LANConfig, 'members'>): string {
  const members = (lan.members || []).filter(Boolean)
  if (members.length === 0) return '未绑定物理网口'
  if (members.length === 1) return `绑定 ${members[0]}，共 1 个物理网口`
  return `绑定 ${members[0]}，桥接 ${members.slice(1).join('、')}，共 ${members.length} 个物理网口`
}

export function formatNicSpeed(iface: Pick<InterfaceSnapshot, 'up' | 'carrier' | 'speed_mbps'>): string {
  const linked = typeof iface.carrier === 'boolean' ? iface.carrier : Boolean(iface.up)
  if (!linked) return '未插线'
  const mbps = Number(iface.speed_mbps || 0)
  if (mbps >= 1000 && mbps % 1000 === 0) return `${mbps / 1000}G`
  if (mbps === 2500) return '2.5G'
  if (mbps > 0) return `${mbps}M`
  return '已连接'
}
