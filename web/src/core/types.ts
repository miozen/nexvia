export interface WANConfig {
  name: string
  interface: string
  mode: 'dhcp' | 'pppoe' | 'static'
  static_cidr?: string
  gateway?: string
  pppoe_user?: string
  pppoe_pass?: string
  pppoe_service?: string
  dns_servers?: string[]
  mtu: number
  mss_clamp: number
  route_table: number
  modem_mgmt_cidr?: string
  enable_ipv6_pd: boolean
  ipv6_pd_hint?: string
  health_probe_target?: string
  health_interval_sec?: number
}

export interface DHCPPoolSettings {
  name?: string
  remark?: string
  disabled?: boolean
  gateway?: string
  dns_servers?: string[]
  options?: { code: number; value: string }[]
}
export interface DHCPPool extends DHCPPoolSettings {
  start: string
  end: string
  lease_time?: string
}
export interface DHCPStaticLease extends DHCPPoolSettings {
  client_id?: string
  mac: string
  ip: string
  hostname?: string
}

export interface LANConfig {
  name: string
  bridge_name: string
  members: string[]
  cidr: string
  extra_cidrs?: string[]
  enable_ipv6_ra?: boolean
  ipv6_subnet_id?: string
  ipv6_prefix_hint?: string
  dhcp_enabled?: boolean
  dhcp_start?: string
  dhcp_end?: string
  dhcp_lease_time?: string
  dhcp_dns_servers?: string[]
  ipv6_dns_servers?: string[]
  dhcp_options?: string[]
  dhcp_primary?: DHCPPoolSettings
  dhcp_pools?: DHCPPool[]
  dhcp_exclusions?: string[]
  dhcp_access_mode?: string
  dhcp_mac_allow?: string[]
  dhcp_mac_deny?: string[]
  static_leases?: DHCPStaticLease[]
  is_management: boolean
}

export interface VLANConfig {
  name?: string
  remark?: string
  disabled?: boolean
  parent_iface: string
  vid: number
  mode: 'access' | 'trunk'
  pvid?: number
  lan_name: string
}

export interface StaticRoute {
  name?: string
  destination: string
  gateway?: string
  interface: string
  metric: number
  disabled?: boolean
  remark?: string
}

export interface LineRule {
  name: string
  src_group?: string
  dst_group?: string
  src_cidr?: string
  dst_cidr?: string
  dst_ip_list?: string
  target_wan: string
  strict: boolean
}

export interface CustomPathRule {
  name: string
  src_device_group?: string
  src_group?: string
  src_mac_group?: string
  dst_group?: string
  dst_ip_list?: string
  src_cidr?: string
  dst_cidr?: string
  port_group?: string
  protocol_group?: string
  time_group?: string
  action: 'direct_wan' | 'proxy_tun' | 'inherit_default' | string
  enabled: boolean
}

export interface WANHealthStatus {
  wan_name: string
  interface: string
  family: number
  probe_target: string
  interval_sec: number
  healthy: boolean
  state: string
  consec_fail: number
  consec_ok?: number
  reason?: string
  last_probe_utc?: string
}

export interface ACLRule {
  name: string
  disabled?: boolean
  direction?: 'forward' | 'input'
  expires_at?: string
  src_device_group?: string
  src_group?: string
  dst_group?: string
  src_cidr?: string
  dst_cidr?: string
  proto?: string
  dst_port?: number
  port_group?: string
  time_group?: string
  action: 'accept' | 'drop' | 'reject'
  remark?: string
}

export interface NATRule {
  name: string
  src_cidr: string
  out_wan: string
  action: 'masquerade' | 'snat' | 'exempt'
  snat_ip?: string
}

export interface PortForwardRule {
  name: string
  wan_name: string
  wan_ip?: string
  proto: 'tcp' | 'udp'
  ext_port: number
  int_ip: string
  int_port: number
  hairpin_nat: boolean
}

export interface StaticNeighbor {
  interface: string
  ip: string
  mac: string
  remark?: string
}

export interface AccessRestriction {
  name: string
  client_ip?: string
  block_wan: boolean
  block_domains?: string[]
  enabled: boolean
}

export interface UpstreamDNS {
  name: string
  address: string
  port: number
  dot: boolean
  protocol?: 'udp' | 'tcp' | 'dot' | 'doh'
  doh_url?: string
  service?: 'paopaodns' | ''
  disabled?: boolean
  group?: string
  tls_name?: string
  is_primary: boolean
}

export interface LocalDNSRecord {
  name: string
  type?: string
  value: string
}

export interface DNSResolvePolicy {
  name: string
  domain: string
  upstream?: string
  direct_nftset: boolean
}

export interface DeviceEntry {
  name: string
  mac?: string
  ip?: string
  group?: string
  remark?: string
}

export interface TimeGroup {
  name: string
  days: string[]
  start_time: string
  end_time: string
  valid_from?: string
  valid_to?: string
  remark?: string
}

export interface ObjectCatalog {
  devices?: DeviceEntry[]
  device_groups?: Record<string, string[]>
  ip_groups?: Record<string, string[]>
  mac_groups?: Record<string, string[]>
  domain_groups?: Record<string, string[]>
  port_groups?: Record<string, string[]>
  protocol_groups?: Record<string, string[]>
  time_groups?: TimeGroup[]
}

export interface SystemSettings {
  hostname?: string
  timezone?: string
  language?: string
  ntp_servers?: string[]
}

export interface BaseConfig {
  version: number
  system?: SystemSettings
  wans: WANConfig[]
  lans: LANConfig[]
  vlans?: VLANConfig[]
  static_routes?: StaticRoute[]
  objects?: ObjectCatalog
  policy: {
    enable_level1_cn_v4: boolean
    enable_level1_cn_v6: boolean
    level1_v4_list_id?: string
    level1_v6_list_id?: string
    default_wan: string
    backup_wans?: string[]
    line_rules?: LineRule[]
    custom_paths?: CustomPathRule[]
    emergency_direct?: boolean
    emergency_direct_until?: string
    host_outbound?: string
    update_outbound?: string
    preserve_nat66_zero: boolean
    disable_bridge_nf: boolean
  }
  security: {
    wan_default_drop: boolean
    cross_lan_isolated: boolean
    auto_ipv4_nat?: boolean
    acl_rules?: ACLRule[]
    nat_rules?: NATRule[]
    port_forwards?: PortForwardRule[]
    static_neighbors?: StaticNeighbor[]
    access_restrictions?: AccessRestriction[]
    conn_limit_per_ip?: number
  }
  dns: {
    local_domain: string
    listen_addrs: string[]
    unbound_config_dir: string
    upstreams: UpstreamDNS[]
    active_upstream_group?: string
    local_records?: LocalDNSRecord[]
    resolve_policies?: DNSResolvePolicy[]
    nftset_direct_domains?: string[]
    no_plaintext_fallback: boolean
    rebind_protection?: boolean
    enable_dnssec?: boolean
    block_external_dns53?: boolean
  }
}

export interface InterfaceSnapshot {
  topology_known?: boolean
  kind?: string
  parent?: string
  master?: string
  vlan_id?: number
  vlan_filtering?: number

  name: string
  mac?: string
  mtu?: number
  up: boolean
  carrier?: boolean
  speed_mbps?: number
  duplex?: string
  driver?: string
  pci_slot?: string
  rx_bytes?: number
  tx_bytes?: number
  rx_errors?: number
  tx_errors?: number
  is_physical?: boolean
  addrs: string[]
}

export interface DHCPLease {
  client_id?: string
  lan?: string
  pool?: string
  interface?: string
  status?: string
  remaining_seconds?: number
  expires_at: string
  mac: string
  ip: string
  hostname: string
}
