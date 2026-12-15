export interface NavItem {
  id: string
  label: string
  owner: 'base' | 'omnia' | 'ext'
}

export interface NavGroup {
  code: string
  section: string
  title: string
  iconPath: string
  items: NavItem[]
}

// Canonical navigation aligned with UI_SPECIFICATION.md v0.39 & UI-P01/P03 prototypes.
// - OVW is a single top-level homepage (D65 / UI-D34), NOT 9 sub-menus.
// - Reserved future items (EXT-04 / EXT-05) are omitted from the sidebar (no empty shells).
export const NAV_GROUPS: NavGroup[] = [
  {
    code: 'OVW',
    section: '总览与监控',
    title: '系统概览',
    iconPath:
      '<rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/>',
    items: [],
  },
  {
    code: 'MON',
    section: '总览与监控',
    title: '监控中心',
    iconPath: '<path d="M3 20h18M4 16l5-6 4 4 6-9"/>',
    items: [
      { id: 'MON-01', label: '线路监控', owner: 'base' },
      { id: 'MON-02', label: '终端监控', owner: 'base' },
      { id: 'MON-03', label: '连接监控', owner: 'base' },
      { id: 'MON-04', label: '分流监控', owner: 'base' },
      { id: 'MON-05', label: '资源及服务', owner: 'base' },
    ],
  },
  {
    code: 'NET',
    section: '网络与策略',
    title: '网络配置',
    iconPath:
      '<rect x="8" y="3" width="8" height="6" rx="1"/><path d="M12 9v5M5 14h14M5 14v3m14-3v3"/><rect x="2" y="17" width="6" height="4"/><rect x="16" y="17" width="6" height="4"/>',
    items: [
      { id: 'NET-01', label: '接口管理', owner: 'base' },
      { id: 'NET-02', label: '外网设置', owner: 'base' },
      { id: 'NET-03', label: '内网设置', owner: 'base' },
      { id: 'NET-04', label: 'IPv6 设置', owner: 'base' },
      { id: 'NET-05', label: 'DHCP 服务', owner: 'base' },
      { id: 'NET-06', label: 'VLAN 管理', owner: 'base' },
      { id: 'NET-07', label: '静态路由', owner: 'base' },
      { id: 'NET-08', label: '路由表', owner: 'base' },
    ],
  },
  {
    code: 'OBJ',
    section: '网络与策略',
    title: '对象管理',
    iconPath: '<path d="M3 6h18l-3 5H6zM3 14h18l-3 5H6z"/>',
    items: [
      { id: 'OBJ-01', label: '终端及设备组', owner: 'base' },
      { id: 'OBJ-02', label: 'IP 地址组', owner: 'base' },
      { id: 'OBJ-03', label: 'MAC 地址组', owner: 'base' },
      { id: 'OBJ-04', label: '域名组', owner: 'base' },
      { id: 'OBJ-05', label: '端口组', owner: 'base' },
      { id: 'OBJ-06', label: '标准协议组', owner: 'base' },
      { id: 'OBJ-07', label: '时间组', owner: 'base' },
      { id: 'OBJ-08', label: 'IP 地址库', owner: 'base' },
    ],
  },
  {
    code: 'POL',
    section: '网络与策略',
    title: '分流策略',
    iconPath: '<path d="M4 5h5l6 14h5M4 19h5l6-14h5m-4-3 4 3-4 3m0 8 4 3-4 3"/>',
    items: [
      { id: 'POL-01', label: '一级 IP 分流', owner: 'base' },
      { id: 'POL-02', label: '多 WAN 管理', owner: 'base' },
      { id: 'POL-03', label: '线路分流', owner: 'base' },
      { id: 'POL-04', label: '自定义分流', owner: 'base' },
      { id: 'POL-05', label: '本机及组件出站', owner: 'base' },
      { id: 'POL-06', label: '分流诊断与故障处理', owner: 'base' },
    ],
  },
  {
    code: 'SEC',
    section: '网络与策略',
    title: '安全设置',
    iconPath: '<path d="M12 2l8 4v6c0 6-8 10-8 10S4 18 4 12V6l8-4z"/><path d="m8 12 3 3 5-6"/>',
    items: [
      { id: 'SEC-01', label: '基础防火墙', owner: 'base' },
      { id: 'SEC-02', label: 'ACL 访问控制', owner: 'base' },
      { id: 'SEC-03', label: 'NAT 设置', owner: 'base' },
      { id: 'SEC-04', label: '端口映射', owner: 'base' },
      { id: 'SEC-05', label: 'ARP / NDP 邻居', owner: 'base' },
      { id: 'SEC-06', label: '访问限制', owner: 'base' },
      { id: 'SEC-07', label: '高级安全', owner: 'base' },
    ],
  },
  {
    code: 'DNS',
    section: '网络与策略',
    title: 'DNS 服务',
    iconPath: '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c-6 6-6 12 0 18 6-6 6-12 0-18z"/>',
    items: [
      { id: 'DNS-01', label: '基础设置', owner: 'base' },
      { id: 'DNS-02', label: '自建 DNS', owner: 'ext' },
      { id: 'DNS-03', label: '系统上游 DNS', owner: 'base' },
      { id: 'DNS-04', label: '系统解析策略', owner: 'base' },
      { id: 'DNS-05', label: '本地 DNS', owner: 'base' },
      { id: 'DNS-06', label: 'DNS 安全', owner: 'base' },
      { id: 'DNS-07', label: 'DNS 诊断', owner: 'base' },
    ],
  },
  {
    code: 'PRO',
    section: '可选业务',
    title: '代理服务',
    iconPath: '<path d="M5 6h14v12H5zM9 10l-2 2 2 2m6-4 2 2-2 2M11 16l2-8"/>',
    items: [
      { id: 'PRO-01', label: '代理概览', owner: 'omnia' },
      { id: 'PRO-02', label: '核心与 TUN', owner: 'omnia' },
      { id: 'PRO-03', label: '订阅管理', owner: 'omnia' },
      { id: 'PRO-04', label: '节点管理', owner: 'omnia' },
      { id: 'PRO-05', label: '策略组及分流', owner: 'omnia' },
      { id: 'PRO-06', label: 'Profile 管理', owner: 'omnia' },
      { id: 'PRO-07', label: '规则集', owner: 'omnia' },
      { id: 'PRO-08', label: '代理内部 DNS', owner: 'omnia' },
      { id: 'PRO-09', label: '面板与诊断', owner: 'omnia' },
      { id: 'PRO-10', label: '通知与调度', owner: 'omnia' },
    ],
  },
  {
    code: 'EXT',
    section: '可选业务',
    title: '扩展服务',
    iconPath: '<path d="M3 3h8v8H3zM13 13h8v8h-8zM13 3h8v8h-8zM3 13h8v8H3z"/>',
    items: [
      { id: 'EXT-01', label: 'Sub-Store', owner: 'ext' },
      { id: 'EXT-02', label: 'cloudflared', owner: 'ext' },
      { id: 'EXT-03', label: 'DDNS', owner: 'ext' },
    ],
  },
  {
    code: 'DIA',
    section: '运维管理',
    title: '诊断工具',
    iconPath: '<circle cx="10" cy="10" r="6"/><path d="m15 15 6 6M7 10h6"/>',
    items: [
      { id: 'DIA-01', label: 'Ping', owner: 'base' },
      { id: 'DIA-02', label: 'Traceroute', owner: 'base' },
      { id: 'DIA-03', label: 'DNS 查询', owner: 'base' },
      { id: 'DIA-04', label: '抓包', owner: 'base' },
      { id: 'DIA-05', label: '测速', owner: 'base' },
      { id: 'DIA-06', label: '路由体检', owner: 'base' },
      { id: 'DIA-07', label: '网络唤醒', owner: 'base' },
      { id: 'DIA-08', label: '子网计算', owner: 'base' },
      { id: 'DIA-09', label: 'IP 地址查询', owner: 'base' },
    ],
  },
  {
    code: 'LOG',
    section: '运维管理',
    title: '日志告警',
    iconPath: '<rect x="5" y="3" width="14" height="18" rx="2"/><path d="M8 8h8m-8 4h8m-8 4h6"/>',
    items: [
      { id: 'LOG-01', label: '系统日志', owner: 'base' },
      { id: 'LOG-02', label: '网络日志', owner: 'base' },
      { id: 'LOG-03', label: '组件日志', owner: 'base' },
      { id: 'LOG-04', label: '操作审计', owner: 'base' },
      { id: 'LOG-05', label: '告警管理', owner: 'base' },
      { id: 'LOG-06', label: '通知设置', owner: 'base' },
    ],
  },
  {
    code: 'SYS',
    section: '运维管理',
    title: '系统管理',
    iconPath:
      '<circle cx="12" cy="12" r="4"/><path d="M12 2v3m0 14v3M2 12h3m14 0h3M5 5l2 2m10 10 2 2M5 19l2-2M17 7l2-2"/>',
    items: [
      { id: 'SYS-01', label: '系统基础设置', owner: 'base' },
      { id: 'SYS-02', label: '硬件及系统环境', owner: 'base' },
      { id: 'SYS-03', label: '组件管理中心', owner: 'base' },
      { id: 'SYS-04', label: 'Docker 管理', owner: 'base' },
      { id: 'SYS-05', label: 'Debian 软件源及更新', owner: 'base' },
      { id: 'SYS-06', label: '产品版本升级', owner: 'base' },
      { id: 'SYS-07', label: '安装与初始化', owner: 'base' },
      { id: 'SYS-08', label: '备份与恢复', owner: 'base' },
      { id: 'SYS-09', label: '管理账号及安全', owner: 'base' },
      { id: 'SYS-10', label: '计划任务', owner: 'base' },
      { id: 'SYS-11', label: '维护与故障恢复', owner: 'base' },
    ],
  },
]

export const NAV_SECTIONS = ['总览与监控', '网络与策略', '可选业务', '运维管理'] as const
