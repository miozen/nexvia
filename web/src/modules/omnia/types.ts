export type SingBoxChannel = 'stable' | 'beta'
export type ArtifactSource = 'online_official' | 'iso_snapshot'
export type FaultState =
  | 'HEALTHY'
  | 'TUN_HEALTHY_NODES_DEAD'
  | 'TUN_UNAVAILABLE'
  | 'STOPPED_MANUALLY'
  | 'UNKNOWN'

export interface OmniaLifecycleMeta {
  nexvia_version: string
  contract_version: string
  omnia_version: string
  singbox_version: string
  singbox_channel: SingBoxChannel
  singbox_source: ArtifactSource
  snapshot_date_utc?: string
}

export interface OmniaNode {
  id: string
  name: string
  type: 'shadowsocks' | 'vless' | 'trojan' | 'vmess' | 'hysteria2'
  server: string
  port: number
  source: string
  tags?: string[]
}

export interface OmniaDiagnostics {
  base_wan_reachable: boolean
  omnia_process_up: boolean
  proxy_node_reachable: boolean
  fault_state: FaultState
  summary: string
}
