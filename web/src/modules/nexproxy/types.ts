export interface SingBoxSourceConfig {
  channel: 'stable' | 'beta' | 'offline' | string
  source_type: 'github_release' | 'custom_url' | 'offline' | string
  release_api_url: string
  asset_pattern: string
  custom_url?: string
  mirror_prefix?: string
  updater_outbound: 'direct_wan' | 'strict_proxy' | string
  is_default: boolean
  updated_at_utc?: string
}

export interface CoreRuntimeSettings {
  tun_enabled: boolean
  tun_interface: string
  tun_stack: 'mixed' | 'system' | 'gvisor' | string
  tun_ipv4: boolean
  tun_ipv6: boolean
  strict_route: boolean
  clash_api_enabled: boolean
  clash_api_listen: string
  clash_api_secret?: string
  external_ui?: string
}

export interface CoreStatusSnapshot {
  nexproxy_version: string
  contract_version: string
  running: boolean
  manual_stopped: boolean
  pid: number
  uptime?: string
  cpu_percent?: string
  memory_usage?: string
  tun_ipv4_ready: boolean
  tun_ipv6_ready: boolean
  fault_state: string
  singbox_found: boolean
  singbox_path?: string
  singbox_version?: string
  singbox_channel: string
  singbox_source: SingBoxSourceConfig
  core_settings: CoreRuntimeSettings
  subscriptions: number
  nodes: number
  policy_groups: number
}
