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
}

export interface DHCPStaticLease {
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
  ipv6_prefix_hint?: string
  dhcp_enabled?: boolean
  dhcp_start?: string
  dhcp_end?: string
  dhcp_lease_time?: string
  static_leases?: DHCPStaticLease[]
  is_management: boolean
}

export interface NATRule {
  name: string
  src_cidr: string
  out_wan: string
  action: 'masquerade' | 'snat' | 'exempt'
  snat_ip?: string
}

export interface UpstreamDNS {
  name: string
  address: string
  port: number
  dot: boolean
  tls_name?: string
  is_primary: boolean
}

export interface LocalDNSRecord {
  name: string
  type?: string
  value: string
}

export interface BaseConfig {
  version: number
  wans: WANConfig[]
  lans: LANConfig[]
  policy: {
    enable_level1_cn_v4: boolean
    enable_level1_cn_v6: boolean
    default_wan: string
    preserve_nat66_zero: boolean
    disable_bridge_nf: boolean
  }
  security: {
    wan_default_drop: boolean
    cross_lan_isolated: boolean
    auto_ipv4_nat?: boolean
    nat_rules?: NATRule[]
  }
  dns: {
    local_domain: string
    listen_addrs: string[]
    unbound_config_dir: string
    upstreams: UpstreamDNS[]
    local_records?: LocalDNSRecord[]
    nftset_direct_domains?: string[]
    no_plaintext_fallback: boolean
  }
}

export interface InterfaceSnapshot {
  name: string
  mac?: string
  up: boolean
  addrs: string[]
}

export interface DHCPLease {
  expires_at: string
  mac: string
  ip: string
  hostname: string
}
