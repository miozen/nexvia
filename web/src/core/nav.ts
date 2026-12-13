export interface NavItem {
  id: string
  label: string
  owner: 'base' | 'omnia' | 'ext' | 'reserved'
}

export interface NavGroup {
  code: string
  title: string
  items: NavItem[]
}

// Canonical 12-group / 91-item menu aligned with docs/FEATURE_MAP.md §2
export const NAV_GROUPS: NavGroup[] = [
  {
    code: 'OVW',
    title: '系统概览',
    items: [
      { id: 'OVW-01', label: '系统信息', owner: 'base' },
      { id: 'OVW-02', label: '网络接口', owner: 'base' },
      { id: 'OVW-03', label: '外网状态', owner: 'base' },
      { id: 'OVW-04', label: '实时流量', owner: 'base' },
      { id: 'OVW-05', label: '终端概览', owner: 'base' },
      { id: 'OVW-06', label: '分流状态', owner: 'base' },
      { id: 'OVW-07', label: '系统资源', owner: 'base' },
      { id: 'OVW-08', label: '组件状态', owner: 'base' },
      { id: 'OVW-09', label: '告警维护', owner: 'base' },
    ],
  },
  {
    code: 'MON',
    title: '监控中心',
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
    title: '网络配置',
    items: [
      { id: 'NET-01', label: '接口管理', owner: 'base' },
      { id: 'NET-02', label: '外网配置', owner: 'base' },
      { id: 'NET-03', label: '内网配置', owner: 'base' },
      { id: 'NET-04', label: 'IPv6 配置', owner: 'base' },
      { id: 'NET-05', label: 'DHCP 服务', owner: 'base' },
      { id: 'NET-06', label: 'VLAN 配置', owner: 'base' },
      { id: 'NET-07', label: '静态路由', owner: 'base' },
      { id: 'NET-08', label: '路由表', owner: 'base' },
    ],
  },
  {
    code: 'OBJ',
    title: '对象管理',
    items: [
      { id: 'OBJ-01', label: '终端及设备组', owner: 'base' },
      { id: 'OBJ-02', label: 'IP 地址组', owner: 'base' },
      { id: 'OBJ-03', label: 'MAC 组', owner: 'base' },
      { id: 'OBJ-04', label: '域名组', owner: 'base' },
      { id: 'OBJ-05', label: '端口组', owner: 'base' },
      { id: 'OBJ-06', label: '标准协议组', owner: 'base' },
      { id: 'OBJ-07', label: '时间组', owner: 'base' },
      { id: 'OBJ-08', label: 'IP 地址库', owner: 'base' },
    ],
  },
  {
    code: 'POL',
    title: '分流策略',
    items: [
      { id: 'POL-01', label: '一级 IP 分流', owner: 'base' },
      { id: 'POL-02', label: '多 WAN 管理', owner: 'base' },
      { id: 'POL-03', label: '线路分流', owner: 'base' },
      { id: 'POL-04', label: '自定义路径', owner: 'base' },
      { id: 'POL-05', label: '本机及组件出站', owner: 'base' },
      { id: 'POL-06', label: '分流诊断与故障', owner: 'base' },
    ],
  },
  {
    code: 'SEC',
    title: '安全设置',
    items: [
      { id: 'SEC-01', label: '基础防火墙', owner: 'base' },
      { id: 'SEC-02', label: 'ACL 规则', owner: 'base' },
      { id: 'SEC-03', label: 'NAT 规则', owner: 'base' },
      { id: 'SEC-04', label: '端口映射', owner: 'base' },
      { id: 'SEC-05', label: 'ARP/NDP 邻居', owner: 'base' },
      { id: 'SEC-06', label: '访问限制', owner: 'base' },
      { id: 'SEC-07', label: '高级安全', owner: 'base' },
    ],
  },
  {
    code: 'DNS',
    title: 'DNS 服务',
    items: [
      { id: 'DNS-01', label: '基础设置', owner: 'base' },
      { id: 'DNS-02', label: '自建 DNS', owner: 'ext' },
      { id: 'DNS-03', label: '系统上游', owner: 'base' },
      { id: 'DNS-04', label: '系统解析策略', owner: 'base' },
      { id: 'DNS-05', label: '本地 DNS', owner: 'base' },
      { id: 'DNS-06', label: 'DNS 安全', owner: 'base' },
      { id: 'DNS-07', label: 'DNS 诊断', owner: 'base' },
    ],
  },
  {
    code: 'PRO',
    title: '代理服务 (Omnia)',
    items: [
      { id: 'PRO-01', label: '概览', owner: 'omnia' },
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
    title: '扩展服务',
    items: [
      { id: 'EXT-01', label: 'Sub-Store', owner: 'ext' },
      { id: 'EXT-02', label: 'cloudflared', owner: 'ext' },
      { id: 'EXT-03', label: 'DDNS', owner: 'ext' },
      { id: 'EXT-04', label: '远程组网 (预留)', owner: 'reserved' },
      { id: 'EXT-05', label: '简单流控 (预留)', owner: 'reserved' },
    ],
  },
  {
    code: 'DIA',
    title: '诊断工具',
    items: [
      { id: 'DIA-01', label: 'Ping', owner: 'base' },
      { id: 'DIA-02', label: 'Traceroute', owner: 'base' },
      { id: 'DIA-03', label: 'DNS 查询', owner: 'base' },
      { id: 'DIA-04', label: '抓包', owner: 'base' },
      { id: 'DIA-05', label: '测速', owner: 'base' },
      { id: 'DIA-06', label: '路由体检', owner: 'base' },
      { id: 'DIA-07', label: 'WOL 唤醒', owner: 'base' },
      { id: 'DIA-08', label: '子网计算', owner: 'base' },
      { id: 'DIA-09', label: 'IP 查询', owner: 'base' },
    ],
  },
  {
    code: 'LOG',
    title: '日志告警',
    items: [
      { id: 'LOG-01', label: '系统日志', owner: 'base' },
      { id: 'LOG-02', label: '网络日志', owner: 'base' },
      { id: 'LOG-03', label: '组件日志', owner: 'base' },
      { id: 'LOG-04', label: '操作审计', owner: 'base' },
      { id: 'LOG-05', label: '告警中心', owner: 'base' },
      { id: 'LOG-06', label: '通知渠道', owner: 'base' },
    ],
  },
  {
    code: 'SYS',
    title: '系统管理',
    items: [
      { id: 'SYS-01', label: '基础设置', owner: 'base' },
      { id: 'SYS-02', label: '硬件环境', owner: 'base' },
      { id: 'SYS-03', label: '组件中心', owner: 'base' },
      { id: 'SYS-04', label: 'Docker 管理', owner: 'base' },
      { id: 'SYS-05', label: 'Debian 更新', owner: 'base' },
      { id: 'SYS-06', label: '产品升级', owner: 'base' },
      { id: 'SYS-07', label: '安装初始化', owner: 'base' },
      { id: 'SYS-08', label: '备份恢复', owner: 'base' },
      { id: 'SYS-09', label: '权限访问', owner: 'base' },
      { id: 'SYS-10', label: '计划任务', owner: 'base' },
      { id: 'SYS-11', label: '维护故障恢复', owner: 'base' },
    ],
  },
]
