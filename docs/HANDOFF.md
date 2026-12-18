# NexVia — HANDOFF

## 当前接力（2026-12-18）

- 用户已确认基础制品与事务恢复成果，授权从 `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 连续执行至 `BASE-08：SSH、本地维护、备份及恢复`，各任务验收后按顺序合入及同步。起始 dev 已核实为 `5f5d91281badcfeeb102a7a00c709c77ccc3c52c`，当前任务分支为 `feature/base-03-wan`。
- `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 当前仍为 WIP。真实 Debian 13.8 标准内核 `6.12.117+deb13-amd64` 已双路 PPPoE CHAP 拨号，`nxppp201` / `nxppp202` 分表默认路由，云内核来宾已实测以太网 DHCPv6 /56 PD、LAN /64 SLAAC 以及原生 IPv6 通信。两类来宾均通过正式基础 DEB 离线安装和 DHCP WAN/LAN、IPv4 NAT。实际 iproute2 的 `rule show protocol 196` 会返回其他所有权的规则，已修复为 `-N -j rule show` 并显式核验协议编号，定向 Go race 通过。修复后的基础 DEB SHA256 `0418432477a3ddc71d5fb3731144a48e16132b7729e3b17d3a56e3b8f1faf074` 已实际验证主 PPPoE 链路仍在时上游丢包切换到备用，以及 IPv6 故障隔离且 IPv4 HTTP 保持可用。真实 IPv4 主线恢复并保持稳定后回切、严格来源故障不走备用均通过（PPP 探针退出 0）；单 PD IPv6 原生转发在恢复后再次通过。双 PD 探针实际收取 `2001:db8:330::/56` 和 `2001:db8:440::/56`，主线 IPv6 UNHEALTHY、备用 IPv6 HEALTHY、IPv4 主线 HEALTHY 时，LAN 仍仅持有主线 /64，内核策略为 `goto 12002` 后不可达，探针以 2 退出。真实不同前缀自动切换未通过。
- 临时独立来宾编排和日志保存在本机忽略目录 `out/base03/`，来宾内探针保存在 [base_wan](../packaging/deb/probes/base_wan/)（WIP）。使用已安装基础 DEB、独立 `nexvia-base03-*` KVM 来宾、Docker `--network none`、只读 backing image、受限容器内 SSH。代码检查点 `5294a240fd52ca848e96d6e10f0eae519007274e`。另有真实来宾日志 `ppp-routefix.log`、`pd-routefix.log`。已只读核对远端 dev 仍为 `5f5d91281badcfeeb102a7a00c709c77ccc3c52c`，当前任务分支远端不存在，本地 WIP 未合入或推送。禁止以局部证据宣告全部 WAN 功能通过。
- 用户已于 2026-12-18 确认单活 PD 主备方案并授权继续。正在实施 networkd 真租约、运行态上游选择及旧前缀弃用、IPv6 源前缀/出口 nftables 门禁和单活路由规则的协调，并以相同事务锁保护试生效、提交与回退。隔离原型已确认 `networkctl --json=short status` 提供 DHCPv6Client.Prefixes 及绝对寿命，运行态 UplinkInterface 切换可建立新 LAN /64；旧客户端仍需独立弃用通告。修复 iproute2 RA nexthop 的按设备过滤 JSON 不返回 dev 字段后，真实双 PD 故障切换通过：LAN 取得备用 /64，客户端旧地址首选寿命为零，备用服务实测原生客户端 IPv6 地址，错误源前缀报文未到达备用上游。另一个标准 Debian 内核来宾通过双 PPPoE IPv4 主备、严格与非严格来源、回切及双 PPPoE IPv6CP/DHCPv6-PD 和 LAN 原生 IPv6 流量。候选仍须完成控制服务与 networkd 重启、不同 PD 主线回切、静态 IPv4 及停用 PD 收口复验。任务未完成，暂未合入 dev。后续按授权顺序进入 `BASE-04：LAN、DHCP、网桥及 VLAN 稳定性` 至 `BASE-08：SSH、本地维护、备份及恢复`。

- 由 Codex 执行 `BASE-01：基础功能收口、可选组件隔离、独立基础制品`，分支 `feature/base-01-router-foundation`，起点为远端 dev `57878c38e520a263e6f592795124d9de0e1fb757`。正式基础制品及独立运行冒烟已通过，本检查点不预记远端合入结果。
- 基础制品验证：CI 同构的三个 Go 核心二进制与 Vite SPA，通过 `NEXVIA_BASE_VER=0.23.0-base01 NEXVIA_PREBUILT_BIN_DIR=<核心二进制目录> bash packaging/deb/build_debs.sh <输出目录> base` 生成唯一基础 DEB，退出 0，SHA256 `957448e481532318b885af80664f280f1887b5b5c7e9196d45af3f5ae640f74d`。`dpkg-deb -f/-c` 确认无可选运行依赖与二进制。前端 typecheck/build、API 与配置渲染/一级分流等定向 Go race 和文档门禁通过。
- 隔离 KVM Debian 13.8（`6.12.121+deb13-cloud-amd64`）：唯一实例、只读基础盘、独立 overlay、无宿主端口映射、SSH 校验主机身份。39 个依赖包经 Debian 签名索引与 SHA256 验证，离线 `apt-get install` 退出 0。七项基础服务 active。首次初始化及 HTTPS 通过；四项危险 HTTP 请求和两个可选同源路径返回 403，控制端 UDS 也拒绝对应请求。LAN 10.10.10.182/24 获得实际 DHCP 租约，解析 nexvia.home.arpa 为 10.10.10.1，WAN 通过 DHCP 获得 10.90.0.100/24，LAN 经 NAT 请求隔离 WAN 服务得到 200，WAN 服务观测源地址为 10.90.0.100。来宾正常关机。
- 首次安包曾暴露 nftables 未启动和 DNS 依赖沿用 Debian 初始监听。已调整首装顺序并从新 overlay 重测。未声称验收真实 PPPoE/PD、多 WAN、扩展服务、长稳或物理机。
- `BASE-01：基础功能收口、可选组件隔离、独立基础制品` 已快进合入并原子推送。任务分支及远端 dev 均核对为 `e17050f038224f99ef2ecce83de22abdd96d129f`。
- 在 `feature/base-02-config-recovery` 完成 `BASE-02：配置事务、试生效、持久化及失败回退` 的自验。分支从已同步 dev 创建。基线 T5 按历史候选中非空目录的确定性故障注入在真实 SQLite 重现，原 `go test -race -tags audit_repro -run '^TestT5IndependentConfirmationWriteFailure$' -v ./tests/audit_repro` 退出 1，错误为 `persist last_good failed`，SQLite 2、last-good 1、pending=true。
- 新路径用 SQLite 作为持久提交点；last-good 与 Linux 的变更受 `config-commit.json` 保护。普通提交、试生效确认、备份还原共用持久恢复逻辑。恢复在 Linux、SQLite、last-good 收敛后清理标记。若底层失败，修改请求明确返回 `config_recovery_required`，原地排除故障后用本机控制台运行 `sudo nexvia-rescue -mode boot-reconcile -apply-system`，或通过已有认证的维护回退处理；不要手动删日志和标记。手动应急模式仍由显式退出后再恢复。无历史配置的首次安装可在排除故障后从本地入口重试同一份初始化配置。
- 新版本证据绑定洁净源码提交 `01dac0edb4241900cd9ffc9f20873fb367dcdcd4`。Go `go test -race -count=1 -v ./internal/tx` 和 API、控制端、救援、适配器、存储、IP 库定向测试退出 0。正式基础构建目标退出 0，基础 DEB SHA256 为 `cce77d20d96c2f7c41e5b5b70319a47f1438517dca811ab19cb65fdafc234e3a`。真实来宾运行 Debian 13.8、内核 `6.12.121+deb13-cloud-amd64`。离线安装与基础路由回归退出 0。
- 事务测试通过正式控制端 UDS 和独立 LAN 客户端读回实际 IP、DNS 与 HTTPS。普通提交推进至第 2 代，试生效期间 SQLite/last-good 保持第 2 代，拒绝普通提交和错代确认。正常确认到第 3 代。真实 watchdog 超时和主动取消回到第 3 代。SQLite 写入触发器故障及真实 Linux 服务启动故障均返回失败并恢复原代。T5 的非空目录拒绝 last-good rename 时，SQLite 保持第 3 代，保留双标记与管理可用性。排障并重启服务后 last-good 重建为第 3 代，双标记清除。真实进程 SIGKILL 后重新启动，收敛到第 3 代，失败候选 DNS 不可解析，LAN 管理可用。
- 已登记 [来宾事务探针](../packaging/deb/verify_base_config_debian.py)，运行形态为在新建、隔离、已初始化为第 1 代的 Debian KVM 来宾内，通过 root UDS 执行探针（入口 `sudo python3 verify_base_config_debian.py --disposable-debian-kvm`）。验证包含普通应用、试生效、真 SQLite 故障、真 last-good 文件故障、真 Linux 服务故障、服务重启和进程终止。未测试物理断电、完整异机备份恢复、OBJ-08 实际库存基线或长期运行。
- 当前硬件、正式 ISO、生产仍受原独立授权边界。
- 历史 `FIX-00：整改治理及真实集成环境` 候选 `2be7c5f6e9240780c72ba4563f9400f2bf8ec2e9` 独立复核为 REVIEW_FAILED，保留原分支且未合入。其 Debian 隔离试验经验可按需复用。
- 第二轮报告以 `57878c38e520a263e6f592795124d9de0e1fb757` 为基线，原始问题完整关闭为 0/18。早期回归结果与后续独立裁决分别保留。基线与状态见 [整改追踪](AUD_REV_REMEDIATION_TRACKER.md)。

## 历史接力记录

## 1. 基线与连续整改成果汇总

- **原始独立审查基线 SHA**：`7ca573d2ab5f2cc005dd4cd3b9e6c6a4aac00d27`（归档原文未改：[CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md](reviews/CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md)，SHA256 `bf732f3d...`）。
- **连续整改已合入并推送 `origin/dev` 的阶段提交**：
  - `AUD-R00：审查基线及验收治理` → `61220ef`
  - `AUD-R01：安全信任与权限整改` → `e2df0dc`
  - `AUD-R02：核心事务与恢复机制` → `564c436`
  - `AUD-R03：基础网络、DNS 与 LAN DHCP 稳定性` → `4e67d9c`
  - `AUD-R04：NexProxy 完整业务与转发状态机` → `c778756`
  - `AUD-R05：应用平台及独立交付` → `e3b7771`
  - `AUD-R06：NexVia 系统升级与工程收口` → `9ae4af4`
  - `AUD-R07：全系统集成及独立复审关口收口` → 见 `dev` 最新提交
- **统一追踪矩阵与复审材料包**：
  - [AUD_REV_REMEDIATION_TRACKER.md](AUD_REV_REMEDIATION_TRACKER.md)
  - [AUD_REV_FINAL_REAUDIT_DOSSIER_2026_12_17.md](reviews/AUD_REV_FINAL_REAUDIT_DOSSIER_2026_12_17.md)

## 2. 本轮实测结果与诚实成熟度边界

- **全量回归通过**：`go test -race -count=1 ./...`（20/20 包）、`TestHostDriverRealDebianDEB`（真实 `dpkg -i`/`dpkg -r`）、`TestProductUpgraderRealDebianCrossVersionE2E`（真实 `dpkg` 跨版本升级与回退）、`vue-tsc` + `vite build` + `build:nexproxy`（零外部 CDN）、`scripts/check_docs.py` 与 `packaging/tests/test_gate_assertions.sh` 全绿。
- **诚实边界（不虚标）**：
  - 18 项原始审查问题全部完成源码整改与正负回归，**但均须经独立第三方复核后方可正式关闭**。
  - `AUD-FIELD-001`（N3710 长跑 LAN DHCP 异常）已完成防御性加固（`bind-dynamic`/`dhcp-authoritative`/租约路径），但**现场根因仍为 `UNKNOWN`**，待用户回传 N3710 只读日志并完成 `D103` 72h/168h 稳定性验收。
  - 4 项环境绑定证据缺口（`EVID-APP-01-DOCKERD`、`EVID-NP-SINGBOX-L4`、`EVID-INST-01/02-FULL`、`L5-N3710-01/02`）保持诚实未关闭。

## 3. 当时的下一步与人工验收关口（历史记录）

1. **独立第三方交叉复审**：请将最新 `origin/dev` 及 [AUD_REV_FINAL_REAUDIT_DOSSIER_2026_12_17.md](reviews/AUD_REV_FINAL_REAUDIT_DOSSIER_2026_12_17.md) 交由独立审查端（Codex）复核全部 18 项整改项与 `AUD-FIELD-002`。
2. **N3710 现场只读取证（非阻断）**：可在 N3710 本地控制台执行 [AUD_REV_REMEDIATION_TRACKER.md](AUD_REV_REMEDIATION_TRACKER.md) §4.3 Part A 只读命令回传 `AUD-FIELD-001` 历史日志。
3. **新版 RC2 ISO 与物理机授权**：须待独立交叉复审 PASS 后，由用户明确授权再启动 RC2 ISO 构建、离线 KVM 验收及后续 N3710 L5 物理机验收。
