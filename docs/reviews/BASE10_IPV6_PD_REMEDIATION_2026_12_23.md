# BASE-10：N3710 实机测试及长稳，IPv6-PD 与级联路由定向整改

2026-12-23 用户确认 IPv6 专项审查，授权将必要修复及真实隔离回归纳入 test8。原生 DHCPv6-PD、零 NAT66、单活源前缀/出口一致及严格策略维持；暂不开发 Relay、NDP Proxy 或其他无 PD 级联兼容模式。test7 双轨长稳按原安排进行，实机不操作，候选不提前合入 dev。

## 现场事实

- test7 源码 `589d7bb0d2939ebf49dfb6299f2df61a880b63c1`，ISO `5b5b49514b3d1de7d7aab7673f2ba0f8f493c2916d4ed6bfc345d80db97e5b89`。此前单 WAN IPv4 修复已推送 `616d466c70f698076b43e02b777fccb33a1f03bf`，本轮从该提交继续。
- 新现场 networkctl JSON 确认 WAN 两个全局 IPv6 地址、RA 默认路由存在，DHCPv6Client 中有 IA_NA 对应租约时间但无 Prefixes。没有 IA_PD 响应或拒绝报文，爱快实际下级 PD 支持及历史租约仍 UNKNOWN。现场完整 LAN networkd 文件未启用 `IPv6SendRA`，动态 drop-in 目录为空；历史日志出现过动态配置文件不能证明曾获 PD。
- 现场 `ip -6 route get` 公网目标普通查询返回 Network is unreachable，指定 WAN 接口查询表201成功，直接确认本机默认路径依赖 PD 的缺陷，区别于 LAN 没有委派前缀这一独立问题。原始资料留在本机忽略目录 `out/base09/test8-ipv6-repro/field/field-networkd.txt`，不提交实机地址、MAC、DUID 或真实日志。

## 变更

- 复用 networkd 257 原生 DHCPv6、RA、租约和 LAN 子网管理。默认 `UseDelegatedPrefix=yes` 和 `UseAddress=yes`；`PrefixDelegationHint` 是提示而非硬性长度要求。参见 [systemd v257.13 DHCPv6](https://github.com/systemd/systemd/blob/v257.13/src/network/networkd-dhcp6.c#L657) 与 [Debian trixie systemd.network(5)](https://manpages.debian.org/trixie/systemd/systemd.network.5.en.html)。
- `pd_runtime.go`：无有效 LAN PD 时，如有合格 WAN IPv6 地址和默认路由，使用原有协议197优先级12001的 `iif lo` 本机专用查表规则；不开放 LAN 公网转发，保留终止 unreachable 和 nft 源地址授权。获取 PD 后转换为原生全局 PD 查表，仍以实际 DHCP-PD LAN /64 验证转发资格。网络事务重置时清理两种规则作用域。仅一个配置中的 IPv6 提供端（包含其余 WAN 仅 IPv4 的情况）时，探测不健康不再单独撤销有效 PD；多 IPv6 WAN 原有候选选择和回切机制保留，本机无 PD 出口也可基于上次选中状态通过 DEGRADED 防抖。
- link 或默认路由状态读取错误时报告真实错误，短暂（最后一次完整读取后最多8秒）保留已有内核规则但不刷新原有最多30秒且受租约寿命约束的 nft 授权。持续异常按已有安全边界撤销无法核验的授权，真实租约空或路由消失立即按真实结果收敛。历史文件仍仅用于弃用旧前缀。
- IPv6 设置页在现有 API 上增加运行态查询、实际 WAN 地址/默认路由、委派前缀/寿命、探测状态、LAN 前缀及本机/PD 出口，未保存配置与运行状态独立展示。没有将未知上游拒绝原因伪装成已确认事实。

## 定向回归（PASS）

- 开发预检 DEB `0.23.0-base09-test8-ipv6-preflight`，SHA256 `0ec87114947b22f1255d03525690b106bd045201eb3adce066eef46113e653c2`，非固定候选。adapter/domain race 通过，ctl 编译通过；Web vue-tsc/Vite 通过（既有 chunk size 提示）。
- 使用已停止的前次独立预检盘副本、独立目录及唯一 Docker/QEMU 实例 `nexvia-base09-test8-ipv6-repro-runtime`，`--network none`、独立 provider/client namespaces、真实 Debian 内核、独立 DHCPv6 夹具；不操作在运行的 test7 来宾。
- 上游明确返回 NoPrefixAvail，实际 Solicit 含 IA_PD 与 IA_NA；随后服务器提供 IA_NA，WAN 同时有 SLAAC 和默认路由，普通路由器本机 IPv6 HTTP 成功、IPv4 客户端 HTTP 成功、LAN IPv6 HTTP 拒绝、`iif lo lookup 201 proto 197`，真实状态 `NO_USABLE_PD`。`no-pd.exit=0`，日志保留（复制盘旧 LAN 地址仍可短期存在，未取得有效源转发授权）。
- 单 `/64` 实际委派 `2001:db8:330::/64`，LAN auto 子网获得该前缀，实际客户端及本机 IPv6 HTTP 成功，API 显示选中提供端、前缀及寿命。ICMPv6 真实故障注入11.98秒进入 UNHEALTHY，连续五组 IPv6 LAN/本机及 IPv4 HTTP 均成功、有效 PD 保留，提供端丢弃计数9，解除后66.71秒恢复 HEALTHY，`single64.exit=0`。

- 仅 PD：模拟 ISP RA 保留默认路由但无 SLAAC 前缀，Advertise 同时确认 IA_PD 请求及 NoAddrsAvail，客户端实际 Request 仅 IA_PD。清除旧模式残留 WAN 全局地址后，WAN 只有 `fe80::/64` 链路本地地址且有有效默认路由，LAN `/64` 原生 IPv6 HTTP、IPv4 HTTP 同时通过。`pd-only.exit=0`。
- 真实浏览器通过独立测试来宾 HTTPS 认证、进入 IPv6 页面、点击刷新状态、核对 WAN 地址、默认路由、PD `/64` 及寿命，切换 LAN 页签并核对实际 LAN 前缀。`browser.log` 和截图 `browser/{wan-ipv6,lan-ipv6}.png`。
- 仅在隔离来宾临时注入 networkctl 状态读取错误，短暂失败0.79秒观察到 `READ_ERROR` 且有效 IPv6 HTTP 未中断，解除后0.25秒恢复 ACTIVE；持续错误9.98秒观察到当前授权关闭及业务拒绝，解除后1.35秒重新实际通信。夹具恢复原始 networkctl 调用路径。`readerror.exit=0`。
- 单 WAN DHCPv6 原生续租与同 WAN 前缀变化。独立功能测试使用短租约（valid 120s、T1 30s，未用于正式长稳），实际捕获 DHCPv6 Renew，10.7秒观察到原生续租寿命刷新；变更服务端前缀后33.6秒 LAN 从 `2001:db8:330::/64` 切到 `2001:db8:331::/64` 并实际 IPv6 HTTP 成功，nft 只授权新前缀，旧前缀无授权。`renew.exit=0`。
- 最终开发预检包 `0.23.0-base09-test8-ipv6-final` SHA256 `5435981b1177e567d5061a681899f83ac11ce67bac3c6e6068a65ceb0d5a1b45`，最终定向 race/新增本机规则作用域和单 `/64` 子网容量单测通过，ctl 编译通过。实装最终包，NoPrefixAvail 场景再次实际复验通过（2.37s，`final-no-pd.exit=0`），原生单 `/64` 及仅 IPv4 备用的混合地址族场景再次通过：12.26秒 IPv6 唯一提供端进入 UNHEALTHY，保留本机、IPv6 LAN、IPv4 HTTP 及实际 PD，故障解除后65.01秒 HEALTHY，`final-mixed.exit=0`。实际 QEMU 单 WAN 断链后3.65秒确认 IPv6 默认路由及 PD 选择关闭，IPv4-only 备用实际转发独立成功，恢复链路后4.33秒 IPv6 本机 PD 与客户端原生通信恢复，随后 IPv4 已回主线路。`final-link.exit=0`。

- 最终预检包双 WAN 双栈/DNS 联合真实回归：主正常4.13秒就绪，手动添加错误提供端 IPv6 源地址的真实 HTTP 被拒绝；主故障联合切换25.17秒，严格指定 WAN 仍拒绝泄漏，非严格流量使用备用；两 IPv4 探测全断15.07秒默认拒绝且 IPv6 独立继续，备用恢复66.60秒，主联合回切68.82秒；`final-dual.exit=0`。本机及更新 `strict_proxy` 在组件不可用时真实 API 返回拒绝、配置版本保持，`final-strict.exit=0`。10 个定向真实测试子项的退出文件均为0，浏览器脚本独立退出0。新建预检来宾由 systemd 正常关机，独立容器 exited、退出0、OOM=false，保留独立测试盘与原始记录。

## 裁决与剩余边界

本轮定向 IPv6 软件整改及真实隔离回归 PASS。两版预检包都来自本轮开发工作树，后者包含 IPv4-only 备用不参与 IPv6 健康提供端选择的补充；都未作为固定候选或生产制品。新增测试及文档和源码注释收尾不改变已经验证的运行行为。现有证据不能确认爱快实际 IA_PD 回复、真实运营商兼容性或 N3710 的历史卡死根因；无 PD 时 LAN 无法获得原生公网前缀仍是当前产品行为，启用 LAN RA 是必要配置条件。单 `/64` 采用 `auto` 或 `0x0` 已获代码/实测证据，多 LAN 总容量及全部冲突诊断、真实 `/48`/`/60`、无 PD 静态路由/Relay 兼容和多种客户端系统组合仍待后续实际需求与验收。未改 C-State、EEE、ASPM、生产网络或 test7 两轨测试对象，未在实机安装、未构建正式 test8 ISO 或 RC2，未合入 dev。测试日志、截图和临时夹具为本机忽略目录，用户现场原始记录不进入 Git。两轨最终验收及新 ISO 锁定待后续授权。
