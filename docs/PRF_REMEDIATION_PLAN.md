# Nexvia 发布前专项整改计划与 40 项缺陷追踪矩阵（PRF-00）

- **审查基线**：`dev` 分支 `a25edb0bc4e257a73ef6e3fa6e05dedbfd86d29a`
- **归档审查报告**：
  - [PRE_RELEASE_REVIEW.md](reviews/pre_release_a25edb0/PRE_RELEASE_REVIEW.md)
  - [PRE_RELEASE_FINDINGS.md](reviews/pre_release_a25edb0/review/PRE_RELEASE_FINDINGS.md)
  - [PRE_RELEASE_FEATURE_MATRIX.md](reviews/pre_release_a25edb0/review/PRE_RELEASE_FEATURE_MATRIX.md)
  - [PRE_RELEASE_TEST_EVIDENCE.md](reviews/pre_release_a25edb0/review/PRE_RELEASE_TEST_EVIDENCE.md)
  - [PRE_RELEASE_OMNIA_PARITY.md](reviews/pre_release_a25edb0/review/PRE_RELEASE_OMNIA_PARITY.md)
- **上位契约**：[IMPLEMENTATION_ACCEPTANCE_CONTRACT.md](IMPLEMENTATION_ACCEPTANCE_CONTRACT.md)（`ENG-D02`）

---

## 1. 独立审查结论源码复核汇总

对照 `a25edb0` 实际源码、正式调用链与测试脚本，对 Codex 独立审查提出的全部 **40 项缺陷**（P0 5、P1 30、P2 5、P3 0）及 6 类待核实风险完成逐项复核：

| 复核分类 | 数量 | 结论说明 |
|---|---:|---|
| **已确认缺陷** | **40** | 全部 40 项（`A01–A09`、`N01–N07`、`L01–L05`、`V01–V05`、`M01–M05`、`O01–O04`、`I01–I05`）均在 `a25edb0` 源码中逐行核实成立，全部纳入 `PRF-01`～`PRF-06` 强制整改闭环。 |
| **存在争议的判断** | **0** | 经核实无误报项。两处实施细节说明如下（不否定缺陷本身）：<br>1. `A01`（默认 HTTPS 端口 443 vs 8443）：确认产品需求 §65 与 UI 规范 §98 规定默认 HTTPS 443 且无修订决策；整改时采用 `systemd` socket activation 或最小单能力 `AmbientCapabilities=CAP_NET_BIND_SERVICE` 同时满足 `User=nexvia` 非特权与 443 端口绑定。<br>2. `A09`（`npm audit` 3 项中危）：确认为开发期 `vue-tsc` 传递依赖 `minimatch 9.0.9`（不入运行时 SPA），维持 `DEFERABLE` 并在 `PRF-05` 兼容升级。 |
| **已修复事项** | **6（L3 + L4-Stage）+ 1（门禁修复）** | `PRF-01` 已在分支 `fix/prf-01-exec-security` 完成 `I03` 测试门禁修复（完整离线 ISO 证据留待 `PRF-06` 闭环）及 `A03`、`V01`、`A02`、`A06`、`A01`、`A08` 全部代码实现、Go `-race` 失败注入单测与洁净 `debian:trixie` 真 DEB/内核 E2E（`PRF01_DEBIAN13_REAL_DEB_E2E: PASS`，受容器无 PID 1 `systemd` 限制，真实 `systemd` 开机时序与物理网口仍标 `待标准 systemd VM / 物理机验收`）。 |
| **待实测风险（`ACCEPTANCE-PENDING`）** | **6 类** | 硬件链路、DNS/原生服务（含 AppArmor 与原生 dnsmasq 冲突）、真实安全边界、故障耐久性、供应链/离线许可、16GB 生产容量与切换；全部保留为 `PRF-06`/`PRF-REV` 及后续物理机验收窗口的强制验证项。 |

**总体准入复核结论**：完全认同独立审查结论——当前 `a25edb0` **不具备**冻结正式验收基线、制作 N3710 正式离线 ISO、进入 N3710 实机验收或 J4125 生产切换的条件，必须按 `PRF-01`～`PRF-REV` 逐批彻底整改。

---

## 2. 整改阶段划分与推进顺序（含 `I03` 前置门禁）

> **前置门禁原则**：`I03`（测试脚本否定断言在 Bash `set -e` 下失效、允许宽松通过与回环冒充）必须作为 **`PRF-01` 的首项前置任务**率先修复，否则后续任何阶段的验证脚本均不具备有效门禁效力。

| 阶段代号与完整中文任务名称 | 覆盖缺陷编号 | 核心整改目标 | 阶段准出标准（按 `IMPLEMENTATION_ACCEPTANCE_CONTRACT.md`） |
|---|---|---|---|
| **PRF-01：基础执行机制与安全修复** | **`I03`（前置门禁）**、`A03`、`V01`、`A02`、`A06`、`A01`、`A08` | 按统一依赖顺序 **`I03 → A03 → V01 → A02 → A06 → A01 → A08`** 执行：<br>1. `I03`（前置）：修复测试脚本失效断言与门禁（完整离线 ISO 证据留待 `PRF-06` 闭环）；<br>2. `A03`：控制面事务锁、版本/幂等前置校验与完整逆向回滚；<br>3. `V01`：空对象组零匹配、目的组展开与引用删除 409 拦截；<br>4. `A02`：120s 试生效防绕过、先武装看门狗再应用与跨进程裁决；<br>5. `A06`：开机/应急/救援统一状态机、救援严格区分只读/预览/显式执行与受管文件清单；<br>6. `A01`：首启本地可信网口绑定、HTTPS 443、首启基本安全隔离与地址/监听/证书联动（完整 `N05` ACL 仍归 `PRF-02`）；<br>7. `A08`：角色脱敏投影、按字段写授权与账号/会话/TOTP/受限 SSH。 | `I03` 门禁自测通过；`A03/V01/A02/A06/A01/A08` 全部达到 **L3（软件功能闭环）** 并通过阶段性标准 Debian/DEB 集成与失败注入验证（**L4-Stage**，不依赖尚未完成的 `PRF-06`）。 |
| **PRF-02：基础路由真实运行闭环** | `N01`、`N02`、`N03`、`N04`、`N05`、`N06`、`N07`、`A04`、`A05`、`L01` | 1. 修复单 WAN 路由器自身默认路由（`N01`）；<br>2. 统一接口/VLAN Access/Trunk/PVID 拓扑编译与冲突校验（`N02`）；<br>3. 补齐 PPPoE IPv6-PD 接入与前缀寿命回读（`N03`）；<br>4. 修复 DHCP 按 LAN 启停、多池/名单/Option 及专用 `nexvia-dnsmasq` 有效重载（`N04`、`A04`）；<br>5. 重构有序首条匹配 ACL、管理 LAN 隔离与逐终端快捷限制（`N05`）；<br>6. 修复 Hairpin DNAT/SNAT、扩展网段与动态 PPP NAT（`N06`）；<br>7. 落地 DNS 主备/严格不降级明文/本地管理记录（`N07`）；<br>8. 闭环 PPPoE 实例差异管理（`A05`）与多 WAN 健康探测及严格线路优先级（`L01`）。 | 无任何可选组件（零 Omnia/零 Docker）条件下，上述 10 项全部达到 **L3** 并在多接口/双栈/客户端 Debian 13 隔离拓扑中实包验证通过（**L4**），真正具备独立替代爱快基础路由的能力。 |
| **PRF-03：双级分流与组件运行闭环** | `V02`、`L02`、`L03`、`L04`、`L05` | 1. 串行化 `OBJ-08` 地址库校验/发布/同表激活与回读回滚（`V02`）；<br>2. 消除 `nexvia_cn_ip` 与 `nexvia_base` 异表空集，统一内核集合与诊断推演（`L02`）；<br>3. 落地基础侧 `px_in` 交付路由、逐族接入监测/回退与限期应急直连执行器（`L03`）；<br>4. 落地本机及组件运行/更新双出站真实路由与 `strict_proxy` 零降级拒绝（`L04`）；<br>5. 补齐组件中心真实服务生命周期、PaoPaoDNS/Sub-Store/cloudflared/DDNS/Docker 专属适配与安全卸载（`L05`）。 | `V02`、`L02–L05` 全部达到 **L3** 并通过双级分流隔离拓扑与组件独立装卸回归（**L4**）。 |
| **PRF-04：Omnia 完整业务迁移（独立轨道，`D81`）** | `O01`、`O02`、`O03`、`O04` | **独立轨道（不阻塞 Nexvia 基础系统独立开发、ISO 交付与实机验收；完整产品发布前须通过 Omnia 独立验收与集成验收）**。严格以锁定原仓 `miozen/Omnia` `dev`（`78ad0860bf6959a59dc4211dd4a5f732a0156388`）为迁移基准，关闭 `O01`（原默认模板与 16 处 selector `x_rule`）、`O02`（双渠道核心与原生 Clash 面板）、`O03`（分源订阅与全协议转换）、`O04`（远程规则集、通知调度与 D75 完整独立备份恢复）。 | 留待 Omnia 独立专题设计与实施；`O01–O04` 持续追踪不关闭不舍弃，完整产品发布前全部达到 L3/L4 并通过集成验收。 |
| **PRF-05：监控、运维及界面完善** | `V03`、`V04`、`V05`、`M01`、`M02`、`M03`、`M04`、`M05`、`A07`、`A09` | 1. 统一首页九区域与硬件快照，消除假未装/假正常/假零值（`V03`）；<br>2. 修复 `SYS-07` 菜单分发、`SYS-01` 切页空白、危险操作确认与窄屏适配（`V04`）；<br>3. 实现 OpenAPI 3.1.1 与 Go 路由/schema 双向零差集及前端严格 JSON 校验（`V05`）；<br>4. 补齐 5 秒可调刷新、30 天历史统计、有界 `conntrack` 与分流计量（`M01`）；<br>5. 补齐真实上下行测速、可取消抓包/PCAP 与精准 DNS/IP 诊断（`M02`）；<br>6. 接通真实告警事件源、通知外发、后台计划调度与审计轮转（`M03`）；<br>7. 接入受管 Debian APT 更新与产品升级/迁移/回退流程（`M04`）；<br>8. 闭环全量备份一致性校验与 Web/控制台异机网卡重绑恢复（`M05`）；<br>9. 闭环主机名/时区/`chrony` 生效与同步状态回读（`A07`），兼容升级 `minimatch`（`A09`）。 | 上述 10 项全部达到 **L3**，OpenAPI 契约测试零差集，Playwright 桌面+窄屏 E2E 与失败注入测试全绿（**L4**）。 |
| **PRF-06：DEB 与离线 ISO 交付闭环** | `I01`、`I02`、`I03`（离线闭环）、`I04`、`I05` | 1. 补齐离线本地仓依赖闭包（含 `traceroute`/固件/可选核心快照）、签名 Release 与可信清单校验（`I01`）；<br>2. 修复 `build_iso_recipe.sh` 引导注入强制检查与 `preseed` `late_command` 逐步错误传递（`I02`）；<br>3. 补齐完整离线 ISO 安装端到端证据彻底关闭 `I03`；<br>4. 分离首次引导模板与运行配置，修复 `postinst` 升级/重装保护与服务失败显式报错（`I04`）；<br>5. 落地基于实际文件系统容量、inode、升级峰值与恢复空间的通用存储治理门禁（`I05`，`D81` 取消 16GB 硬限制）。 | 在断网 QEMU/KVM 标准 Debian 13 虚拟机完成 UEFI+Legacy 双引导、人工选盘/取消、离线基础装机、重启、LAN 443 初始化、升级重装与通用存储峰值验证（**L4-Full**）。 |
| **PRF-REV：整改验收与交叉回归** | 全量 40 项复审 + 6 类待核实风险 | 在同一洁净 commit 与制品 SHA256 上执行全量 Go `-race`、Vue 构建、OpenAPI 契约、断网标准 Debian 虚拟机全链路与 Omnia 差分交叉回归，重判 `PRE_RELEASE_REVIEW.md` A～I 九项准入结论，决定是否具备冻结基线并提请用户授权 N3710 隔离实机验收。 | 40/40 缺陷关闭且 89 项正式功能达到 **L4**，输出同 SHA 验收证据包后提请用户单独授权物理机验收。 |

---

## 3. 全部 40 项缺陷整改追踪矩阵

> 缩写说明：`FREEZE`=FREEZE-BLOCKER、`ISO`=ISO-BLOCKER、`PROD`=PRODUCTION-BLOCKER、`DEFER`=DEFERABLE。当前 `PRF-01` 涉及的 7 项中：`I03` 已完成测试门禁修复（完整离线 ISO 证据留待 `PRF-06` 闭环），`A03/V01/A02/A06/A01/A08` 已在 `fix/prf-01-exec-security` 达到 **L3 + L4-Stage（容器真 DEB/内核验证通过，PID 1 `systemd` 与物理机待后续实测）**；其余 33 项为 `OPEN`。

| 编号 | 级别 | 门槛标签 | 缺陷摘要 | 复核/整改状态 | 归属阶段 | 前置依赖 | 责任模块 | 修改边界 | 验证方法与关闭条件 |
|---|---|---|---|---|---|---|---|---|---|
| **I03** | P1 | ISO | 交付脚本 `! grep`/`! dpkg-query` 受 Bash `set -e` 例外失效，回环手启冒充离线验证 | **门禁已修复（`L4-Full` 待 `PRF-06`）** | **PRF-01（前置）** | 无 | `packaging/tests/assert_lib.sh`, `packaging/tests/test_gate_assertions.sh`, `packaging/deb/verify_*`, `packaging/iso/verify_r5_*` | 仅改测试脚本与门禁逻辑，不改业务需求 | 已落地 `assert_lib.sh` 与静态/负向门禁自测（`I03_GATE_ASSERTION_SELF_TEST: PASS`）；完整离线 ISO 安装端到端证据留待 `PRF-06` 最终关闭 |
| **A01** | P0 | FREEZE, ISO | 首次装机空桥未绑物理口、默认 8443 冲突 443、改地址不重载监听与证书 | **L3 + L4-Stage 通过（PID 1 systemd/实机待验）** | **PRF-01** | I03 | `cmd/nexvia-api/`, `cmd/nexvia-ctl/`, `cmd/nexvia-rescue/`, `internal/auth/tls.go`, `packaging/deb/build_debs.sh` | 新增本地控制台 `bind-mgmt-port` 与首启 `nexvia_base` 隔离；`CAP_NET_BIND_SERVICE` 监听 443；联动重载监听与 SAN 证书 | 已通过 `TestA01EnsureSelfSignedCertRegeneratesOnIPChange` 与 `debian:trixie` 真 DEB/443 HTTPS/内核 `nft` 隔离 E2E；真机多口与 `systemd` 重启待 VM/实机 |
| **A02** | P0 | FREEZE | 120s 试生效可被普通提交绕过，看门狗后置武装，确认与回退缺跨进程裁决 | **L3 + L4-Stage 通过（断电/实机待验）** | **PRF-01** | I03, A03 | `internal/tx/`, `cmd/nexvia-ctl/`, `cmd/nexvia-rescue/`, `cmd/nexvia-api/`, `web/src/core/BaseRoutingPanel.vue` | 后端按配置 diff 强制拦截高风险直提（409）；先武装独立看门狗再应用；真实密码复核后跨进程 `flock` 原子确认 | 已通过 `TestA02ConfirmAtomicOrderAndSHA256Guard` 与 `debian:trixie` E2E（409 拦截直提、401 拒绝错密、200 复核确认、3s 真看门狗自动回退） |
| **A03** | P1 | FREEZE | 控制面先改 Linux 后检 DB 版本/幂等，失败回滚不完整，缺命令跳过预检 | **L3 + L4-Stage 通过** | **PRF-01** | I03 | `cmd/nexvia-ctl/`, `internal/store/`, `internal/adapter/exec.go`, `internal/ipc/` | 控制面串行写锁 `writeMu`；应用前检版本与幂等键；强制预检 `nft`/`dnsmasq` 存在；逆向回滚失败显式报错 `RollbackError` | 已通过 `TestSystemApplierApplyAndRollbackOnFailure`（含回滚成功与回滚失败报错）与 `debian:trixie` 过期版本 409 前置拦截 E2E |
| **A06** | P1 | FREEZE | 开机、应急、救援与人工暂停状态机分裂，过期文件清理宽匹配且忽略错误 | **L3 + L4-Stage 通过（PID 1 systemd 待验）** | **PRF-01** | A02, A03 | `cmd/nexvia-ctl/`, `cmd/nexvia-rescue/`, `internal/adapter/exec.go` | 统一开机重装（含 `OBJ-08`）、人工暂停标志与 `.nexvia-managed-networkd.json` 受管清单；救援 CLI 严格区分只读/预览/显式 `-execute` | 已通过 `TestA06OwnershipManifestProtectsNonNexviaNetworkdFiles`、`TestA02ReconcileWithApplyRestoresLastGood` 与 `debian:trixie` 预览零写入 vs `-execute` E2E |
| **A08** | P1 | FREEZE | 只读读整份配置泄露 PPPoE 口令，操作员可写全量配置，缺会话/TOTP/受限 SSH | **L3 + L4-Stage 通过** | **PRF-01** | A01 | `cmd/nexvia-api/`, `internal/auth/`, `web/src/core/SystemCorePanel.vue` | 角色脱敏投影（`config/base` 与 `overview/full`）；`operator` 禁改管理域（403）；30m 空闲超时、停用/改密立即吊销会话、RFC 6238 TOTP 与一次性离线恢复码 | 已通过 `TestA08UserLifecycleSessionRevocationAndTOTP` 与 `debian:trixie` 三角色脱敏/403/会话立即吊销/TOTP 恢复码一次性消费 E2E |
| **V01** | P0 | FREEZE | 空对象组在 `writeACLRule` 中丢失源约束变成全匹配，目的组未展开，缺引用删除拦截 | **L3 + L4-Stage 通过** | **PRF-01** | A03 | `internal/domain/{policy_security,network}.go`, `internal/adapter/render.go` | 选中空组生成零规则（永不退化为全匹配）；同族展开源/目组并跳过跨族对；删除被引用组返回 `409 object_in_use_conflict` | 已通过 `TestV01EmptyGroupZeroMatchAndDstExpansion`、`TestV01ReferencedGroupDeleteConflict` 与 `debian:trixie` 真内核 `nft list table inet nexvia_base` E2E |
| **N01** | P0 | FREEZE | 单 WAN DHCP/静态仅写表 201，路由器本机无入接口导致缺少默认出站路径 | 已确认缺陷 | **PRF-02** | A03 | `internal/adapter/render.go`, `internal/adapter/exec.go` | 统一维护本机默认路由、转发策略表与本地回程路由 | 无额外默认路由、无组件的 Debian 分别测 DHCP 与静态 WAN：本机 DNS/校时/出站与 LAN 转发双通，续租与冷启动保持 |
| **N02** | P1 | FREEZE | 接口角色与 VLAN Access/Trunk/PVID 未完整编译，父口兼桥成员产生重复匹配文件 | 已确认缺陷 | **PRF-02** | A03, A06 | `internal/domain/network.go`, `internal/adapter/render.go` | 按物理口统一编译 topology；校验成员互斥/PVID/扩展网段重叠；生成真实 bridge VLAN filtering/PVID/去标规则 | 单口多 VID、Access、Trunk、混合父口双向收发实测；冲突配置在预检前被拒 |
| **N03** | P1 | FREEZE | IPv6-PD 仅在 DHCP 分支生效，PPPoE 无 PD 接入，缺前缀寿命/耗尽/旧前缀回读 | 已确认缺陷 | **PRF-02** | A05, N01 | `internal/adapter/{render,exec}.go`, `web/src/core/FullBaseNetworkPanel.vue` | 关联 PPPoE/DHCP 实际接口的 PD 委派与 RA；实读 PD 来源、首选/有效寿命与旧前缀 deprecated 状态 | 隔离测试 DHCP/PPPoE/静态 IPv6、/56 变迁、单 /64 多 LAN 告警、旧前缀弃用与单族断线恢复 |
| **N04** | P1 | FREEZE | DHCP 关闭开关仍输出地址池，缺多池/排除/名单/自定义 Option 及租约读错区分 | 已确认缺陷 | **PRF-02** | A04 | `internal/domain/network.go`, `internal/adapter/render.go`, `cmd/nexvia-ctl/`, `web/src/core/BaseRoutingPanel.vue` | 严格消费 `DHCPEnabled`；支持多池/排除/黑白名单/Option；区分租约读失败与空表 | 多 LAN 真客户端验证禁用保留配置、隔离、冲突拒绝、名单、Option、续租与重启 |
| **A04** | P1 | FREEZE | `nexvia-dnsmasq.service` `ExecReload=HUP` 不重读主配置池/监听，状态回读仍查旧单元名 | 已确认缺陷 | **PRF-02** | A03 | `packaging/deb/build_debs.sh`, `internal/adapter/exec.go`, `internal/ops/exec.go` | 主配置变更执行有效 restart，状态与日志回读统一使用 `nexvia-dnsmasq.service`，安装检测原生 dnsmasq 端口冲突 | 启动前后分别改地址池与记录，验证新租约与解析立即生效且无双单元端口争用 |
| **A05** | P1 | FREEZE | PPPoE 改凭据/删改 WAN 未重启或清理旧实例与受管凭据 | 已确认缺陷 | **PRF-02** | A03, A06 | `internal/adapter/{render,exec}.go`, `packaging/deb/build_debs.sh` | 对比期望与实际受管 `nexvia-pppoe@*` 实例，差异重启/停用并清理旧 peer 与受管凭据行 | 覆盖换密码、删改 WAN、断线重拨、MTU/MSS、无重复默认路由 |
| **N05** | P0 | FREEZE | 防火墙未按管理 LAN 隔离其他 LAN，ACL 按动作分批破坏首条匹配，快捷域名限制全局化 | 已确认缺陷 | **PRF-02** | V01, A01 | `internal/domain/policy_security.go`, `internal/adapter/render.go`, `web/src/core/{BaseRoutingPanel,FullBaseNetworkPanel}.vue` | 管理授权门禁按管理 LAN 编译；自定义 ACL 严格按同方向可见顺序编译并支持匹配旧流即时断流；快捷域名限制限定作用域 | 实测管理 LAN 与普通 LAN 隔离、先允许后拒绝与先拒绝后允许相反顺序、新旧流与无关客户端、映射撤销 |
| **N06** | P1 | FREEZE | Hairpin 缺 LAN 侧目的转换，自动 NAT 漏 `ExtraCIDRs`，PPP 自定义规则绑定承载口 | 已确认缺陷 | **PRF-02** | A05, N05 | `internal/adapter/render.go`, `internal/domain/policy_security.go` | 成对生成 Hairpin DNAT+SNAT；覆盖主+扩展 CIDR；动态匹配 `ppp*` 实际设备；保持 IPv6 零 NAT66 | LAN 内外客户端实测 Hairpin 开关、源地址、扩展网段、豁免、重拨与双 WAN 回程 |
| **N07** | P1 | FREEZE | DNS 未消费 `IsPrimary`/`NoPlaintextFallback`，缺主备健康切换、证书校验与默认管理记录 | 已确认缺陷 | **PRF-02** | N01, A04 | `internal/domain/dns.go`, `internal/adapter/{render,exec}.go`, `cmd/nexvia-api/` | 落实 `dnsdist`/`unbound` 主备后端组、TLS 证书与严格不降级明文、Unbound 预检与目录统一、默认 `home.arpa` 管理记录 | 实测主用停机切换、坏证书拒绝、无授权备用不降级明文、断网本地解析与防泄漏 |
| **L01** | P1 | FREEZE, PROD | 多 WAN 健康探测未执行，RPDB 兜底表（103）优先于严格指定规则（110） | 已确认缺陷 | **PRF-02** | N01, A05 | `internal/adapter/{render,exec}.go`, `internal/domain/policy_security.go`, `cmd/nexvia-ctl/` | 调整 RPDB 优先级（定向/严格规则先于主备兜底）；新增逐 WAN 逐族健康探测协程与防抖主备切换 | 双 WAN 双栈实测：主备均通时严格规则走 WAN2、WAN2 断线不越权回退 WAN1、上游黑洞主动切换与稳定回切 |
| **V02** | P1 | FREEZE | `OBJ-08` 先切目录后加载，失败仅返回 false 且前端忽略，缺异常覆盖与独立更新器 | 已确认缺陷 | **PRF-03** | A03, A06 | `internal/iplist/`, `cmd/nexvia-ctl/`, `web/src/core/ObjectsPanel.vue` | 串行化候选校验→同表预检→内核加载→回读验证→切换激活；失败严格保旧并返回错误 | 覆盖坏包、单族截断、加载失败、并发导入、掉电与回退，验证激活目录/SHA/内核集合完全一致 |
| **L02** | P1 | FREEZE, PROD | `OBJ-08` 写入 `nexvia_cn_ip` 表而 `nexvia_base` 引用空同名集合；推演忽略源条件 | 已确认缺陷 | **PRF-03** | V02, N05 | `internal/iplist/`, `internal/adapter/render.go`, `cmd/nexvia-ctl/` | 统一在 `table inet nexvia_base` 内维护并原子更新 `cn_ip_v4`/`cn_ip_v6`；无同族有效库禁止启用该族一级分流；诊断对齐源/目/自定义顺序 | 核对 `nft list set inet nexvia_base cn_ip_v4/v6` 真实元素与双栈分流命中，推演与内核转发 100% 一致 |
| **L03** | P1 | FREEZE, PROD | 一级 `fwmark 0x10` 缺 `px_in` 交付路由、逐族故障撤销与限期应急直连执行器 | 已确认缺陷 | **PRF-03** | L02, A06 | `internal/adapter/`, `cmd/nexvia-ctl/`, `internal/contract/` | 实现方案 A 基础侧 `veth`/`ns_proxy`/表 100 交付路由与外层防环；后台逐族监测可交付性并按 D56/D79 撤销/恢复；执行应急直连到期自动解除 | 实测 LAN 源单次入 TUN、节点全失效继续交付、单族接入故障仅该族回退、应急到期恢复且尊重人工暂停 |
| **L04** | P1 | FREEZE, PROD | 运行与更新双出站仅存配置，未在任务执行中绑定 WAN/代理或强制 `strict_proxy` 拒绝 | 已确认缺陷 | **PRF-03** | L01, L03 | `internal/components/`, `internal/ops/`, `cmd/nexvia-ctl/` | 统一出站解析器接入组件更新/IP 库下载/通知/订阅任务；修正默认更新出站与 UI 规范一致；`strict_proxy` 不可用时零静默直连 | 并发运行直连服务与严格代理更新，验证出口隔离及代理不可用时明确失败零直连泄漏 |
| **L05** | P1 | FREEZE, PROD | 组件中心缺启停/升级/回退生命周期及 PaoPaoDNS/Sub-Store/cloudflared/DDNS/Docker 专属适配 | 已确认缺陷 | **PRF-03** | L04, I05 | `internal/components/`, `cmd/nexvia-ctl/`, `cmd/nexvia-api/`, `web/src/core/ComponentsExtPanel.vue` | 补齐组件启停/重启/安全卸载前依赖检查/独立配置消费与真实业务健康探活；修正空串覆盖 Token 与缓存清理报错 | 逐组件验证按需安装、真实运行健康、启停、配置实效、卸载与重装且基础路由零影响 |
| **O01** | P1 | FREEZE | 原默认模板未随包迁移，16 处 selector `x_rule` 未处理，`ActivateProfile` 未落盘 `active_profile.json` | 已确认缺陷 | **PRF-04** | L03 | `internal/omnia/runtime/`, `internal/omnia/daemon.go`, `packaging/deb/build_debs.sh` | 随 `nexvia-omnia` 迁入锁定原仓 `main-profile.json` 及 6 份 defaults；修复 selector 级 `x_rule` 生成与剥离；统一 `profiles/` 清单与 `active_profile.json` 原子切换和核心预检 | 用原模板+多源节点生成可启动配置，原 16 处 selector 准确填充且候选无 `x_rule`，激活失败保旧 |
| **O02** | P1 | FREEZE | 前端核心选型/交接字段与契约冲突，缺核心切换回退、隔离运行与真实 Clash 面板/诊断 | 已确认缺陷 | **PRF-04** | O01, L03 | `internal/omnia/{daemon,supervisor,singbox}.go`, `web/src/modules/omnia/OmniaWorkspace.vue` | 对齐前端与 `contract.go` 字段；实现稳定/测试双渠道与在线/离线核心校验切换回退；在 `ns_proxy` 内启动核心；接通 Clash/原生 API 面板与正确诊断字段 | UI 切换双渠道核心验版本与失败保旧；实测单族中断/节点全失效分类、面板选组/测速/连接统计 |
| **O03** | P1 | FREEZE | 多源订阅互相覆盖单份 `nodes.json`，缺 4 类协议/块式 Clash/sing-box JSON 完整语义与算子 | 已确认缺陷 | **PRF-04** | O01, L04 | `internal/omnia/convert/`, `internal/omnia/store.go`, `internal/omnia/daemon.go` | 按稳定来源 ID 分源持久化合并与事务提交；补齐 TUIC/SOCKS/HTTP/AnyTLS、块式 Clash、sing-box JSON 清洗、源级算子/机场 DNS 与丢弃统计 | 对比原仓 `tests/convert-*` 与 `generator-dedicated-dns` 夹具逐字段回归；双源交替刷新失败保旧 |
| **O04** | P1 | FREEZE | 规则集缺原远程清单同步，通知与调度无后台执行，D75 独立备份缺全量业务数据与恢复 | 已确认缺陷 | **PRF-04** | O01, O03 | `internal/omnia/runtime/`, `internal/omnia/store.go`, `cmd/nexvia-omnia/` | 实现原 3 组 24 tag 远程规则集同步与回退、Telegram 等真实通知投递、后台定时调度互斥及 D75 完整独立备份/对称导入恢复 | 到期任务实测下载与通知回执；洁净实例仅用独立备份完整重建 Omnia 业务且基础配置零受影响 |
| **V03** | P1 | FREEZE | 首页组件读内存默认目录与 ctl 脱节，9 区域互斥、缺 5 秒刷新，错误伪装为 0/Legacy/正常 | 已确认缺陷 | **PRF-05** | L05, M01 | `cmd/nexvia-api/`, `internal/adapter/exec.go`, `web/src/core/OverviewPanel.vue` | 统一带时间戳与质量标志的聚合快照（组件改读 ctl 实探）；落地单首页九区域布局与默认 5 秒可调刷新；采集失败显式标 `UNKNOWN` | 比对首页与归属页在无组件/停机/故障/控制面离线场景的一致性，零假默认值 |
| **V04** | P2 | FREEZE | `SYS-07` 初始化后误落预留文案，同组件切页 `SYS-01` 空白，危险操作无确认，390px 窄屏异常 | 已确认缺陷 | **PRF-05** | A01, A02 | `web/src/App.vue`, `web/src/core/{SystemCorePanel,ComponentsExtPanel,BaseRoutingPanel}.vue` | 映射 `SYS-07` 已初始化只读状态页；修复同组件切页取数；统一脏表单保护与危险操作影响确认；修复窄屏布局 | Playwright 桌面（1440/1280/1024）+ 窄屏（390×844）全菜单导航、强刷、交叉切页与取消零副作用回归 |
| **V05** | P2 | PROD | OpenAPI 遗漏 5 条路径与 1 个方法，缺请求/响应 schema，前端把 2xx 非 JSON 静默转 `{}` | 已确认缺陷 | **PRF-05** | PRF-01~04 | `api/openapi.yaml`, `cmd/nexvia-api/`, `web/src/core/api.ts` | 补全全部路径/方法/参数/错误与响应 schema；新增 CI 双向路由差集自动校验；前端拒绝非 JSON 响应并显式报错 | OAS 校验通过、Go 路由与 OpenAPI 差集为 0、契约回归覆盖成功/400/403/409/503 |
| **M01** | P1 | FREEZE | 监控无 5 秒刷新与 30 天历史统计，`conntrack` 全量缓冲，缺分流分类与终端流量计量 | 已确认缺陷 | **PRF-05** | A04, L02, L03 | `internal/ops/`, `internal/store/`, `web/src/core/MonitoringPanel.vue` | 落地轻量时序聚合（1h/24h/7d/30d）与有界流式 `conntrack` 筛选分页；接入真实分流与终端双栈计量；区分采集失败与 0 | 已知双栈流量下核对速率、30 天汇总、连接筛选与多页无重复采集 |
| **M02** | P2 | FREEZE | 测速复用 Ping，抓包缺停止/PCAP 下载且 30s 超过 15s UDS 超时，DNS/IP 诊断分类不细 | 已确认缺陷 | **PRF-05** | A03, L02 | `internal/ops/exec.go`, `cmd/nexvia-ctl/`, `cmd/nexvia-api/`, `web/src/core/DiagnosticsPanel.vue` | 实现异步任务化抓包/测速（可取消、受限 PCAP 下载与自动清理）；补齐 `tracepath`/WOL 指定 LAN、DNS RCODE/TTL 与 IP 最长前缀匹配 | 隔离双 WAN 实测上下行测速、30s 低流量抓包到期与主动停止零残留、DNS 拒绝/超时分类与最长前缀 |
| **M03** | P1 | FREEZE | 告警/通知/计划仅存 JSON 无后台执行，文件损坏静默回默认，审计缺轮转与最终结果关联 | 已确认缺陷 | **PRF-05** | L04, M01 | `internal/ops/`, `internal/auth/`, `cmd/nexvia-ctl/` | 接通真实故障事件源、告警去重恢复、Telegram/SMTP 外发与后台调度器（互斥/可信时间/安全补跑）；修复文件损坏报错与 SQLite 审计轮转 | 关闭 Web 后验证到期任务自动执行、断线/恢复告警去重、通知回执、校时后安全补跑与满盘报错 |
| **M04** | P1 | FREEZE | Debian APT 更新与产品升级仅只读查询，已写升级/回退逻辑未接入生产入口 | 已确认缺陷 | **PRF-05** | A03, L04, I05 | `internal/upgrade/`, `cmd/nexvia-ctl/`, `cmd/nexvia-api/`, `web/src/core/SystemOpsPanel.vue` | 接入受管 APT 检查/预览/手动更新（旧内核保留、禁自动重启）与产品 UI/控制面独立升级、配置迁移与失败回退 | 临时 Debian 系统验证坏签名拒绝、旧内核保留、UI 升级转发零中断、控制面失败自动回退与断电恢复 |
| **M05** | P1 | FREEZE | 备份允许跳过读错项且缺任务/库等数据，缺 Web/控制台导入恢复与异机网卡重绑接入 | 已确认缺陷 | **PRF-05** | A03, A06, M03 | `internal/backup/`, `cmd/nexvia-ctl/`, `cmd/nexvia-rescue/`, `web/src/core/SystemOpsPanel.vue` | 打包前校验全范围源一致性（失败中止不轮换）；接通 Web/控制台上传导入、`RebindHeterogeneousNICs` 异机重绑、基础优先恢复与失败回退 | 不同网卡命名的两台隔离虚机离线往返恢复，验证缺项拦截、空间不足拦截与断电恢复 |
| **A07** | P2 | FREEZE | 空 NTP 列表不删旧 `chrony` 文件，忽略 `hostnamectl`/`timedatectl` 失败，缺同步源回读 | 已确认缺陷 | **PRF-05** | A03 | `internal/adapter/exec.go`, `internal/domain/network.go`, `web/src/core/SystemCorePanel.vue` | 校验系统时区库；空 NTP 清理受管文件；传播命令失败并回滚；回读 `chronyc tracking/sources` 同步状态 | 覆盖非法时区拒绝、离线持久化、清除 NTP 列表与真实同步源回读 |
| **A09** | P2 | DEFER | `web/package-lock.json` 开发依赖 `minimatch 9.0.9` 存在 3 项中危公告 | 已确认缺陷 | **PRF-05** | 无 | `web/package.json`, `web/package-lock.json` | 兼容升级相关开发依赖，不改变前端技术选型 | `npm ci && npm run typecheck && npm run build && npm audit --audit-level=moderate` 全绿 |
| **I01** | P1 | ISO | 离线仓未解算依赖闭包，缺 Release/签名/核心快照与 `traceroute`，安装取首个匹配文件 | 已确认缺陷 | **PRF-06** | PRF-01~05 | `packaging/deb/`, `packaging/repo/`, `internal/packaging/`, `internal/components/` | 补齐基础包 `traceroute` 依赖、签名本地 APT 仓、双渠道 `sing-box` 离线快照、可信发布清单（含代码 SHA/许可清单）；安装侧按清单验签与摘要 | 无公网、空缓存目标机完成基础安装与两渠道离线核心选择；缺包/错版本/坏签名在变更前拒绝 |
| **I02** | P1 | ISO | `build_iso_recipe.sh` 可跳过引导注入仍输出 ISO，`preseed` `late_command` 分号吞错且通配符路径错误 | 已确认缺陷 | **PRF-06** | I01, A01 | `packaging/iso/build_iso_recipe.sh`, `packaging/iso/preseed-nexvia.cfg`, `internal/packaging/preseed_test.go` | 强制断言 UEFI+Legacy 引导条目注入成功并回读成品；`late_command` 改为 `set -e` 逐步传递错误与确定包名、核验包 configured 状态 | 断网虚拟机实测 UEFI+Legacy 双引导、双盘人工选盘/取消零写入、注入或安装失败显式中止 |
| **I04** | P1 | FREEZE | `nexvia-base` 把首启桥/DHCP 当普通文件发放，`postinst` 不区分安装/升级且 `|| true` 吞错 | 已确认缺陷 | **PRF-06** | A01, A04, M04 | `packaging/deb/build_debs.sh` | 分离首次引导模板与运行配置（升级绝不覆盖已修改 LAN/DHCP）；移除关键启用/重启的 `|| true`；处理 chroot 离线启用与冲突预检 | 验证非默认 LAN/DHCP 重装/升级零覆盖、纯 UI 升级零断流、关键服务失败显式报错、冷启动全项回读 |
| **I05** | P1 | FREEZE | 组件安装仅查根分区当前余量 1024 MiB，未核算 `/var` 独立挂载与解包/回退写入峰值 | 已确认缺陷 | **PRF-06** | L05, M04 | `internal/components/exec.go`, `internal/upgrade/upgrade.go`, `cmd/nexvia-ctl/` | 统一手册与代码 1024 MiB 留存门槛；同时核算 `/` 与 `/var` 挂载及解包/依赖/回退增量峰值；真实反馈缓存清理结果 | 覆盖 `/` 与 `/var` 分盘与共盘、临界阈值前后、缓存清理失败与回退保护，写入前拒绝且不损最后恢复点 |

---

## 4. 下一阶段：`PRF-01：基础执行机制与安全修复` 明确实施任务与验收条件

> **本轮（`PRF-00`）在此停止，不编写任何业务修复代码。** 获您确认后，从 `dev` 建立 `fix/prf-01-exec-security` 实施以下任务：

### 4.1 实施任务清单（严格顺序：`I03 → A03 → V01 → A02 → A06 → A01 → A08`）
1. **任务 1（前置门禁，`I03`）**：修复所有 `packaging/**/*.sh` 脚本中被 `set -e` 吞掉的否定断言（`! grep` / `! dpkg-query` 改为显式失败退出），补充门禁自测证明注入禁项/缺包/停服必败；明确区分 DEB 局部冒烟与后续 `PRF-06` 离线 ISO 闭环（`I03` 在本阶段标为门禁修复，完整离线安装证据于 `PRF-06` 彻底关闭）。
2. **任务 2（控制面事务一致性与逆向回滚，`A03`）**：为 `nexvia-ctl` 写入路径增加串行锁，将 SQLite 版本/幂等键检查前置至 Linux 修改之前；要求关键预检二进制存在（缺工具即失败）；`SystemApplier` 失败时逆向恢复文件/服务/内核并回读验证；传播目录 `fsync` 错误。
3. **任务 3（空对象组与引用保护，`V01`）**：修复 `internal/adapter/render.go` `writeACLRule` 中空对象组退化为全匹配源地址的 P0 漏洞，补齐目的组展开、族校验与提交前引用删除保护，新增空组零匹配与被引用删除 409 单测。
4. **任务 4（120 秒试生效防绕过与跨进程裁决，`A02`）**：后端按配置 diff 强制识别高风险管理变更并拒绝普通提交绕过；`begin_trial` 先武装独立看门狗再应用候选；确认接口绑定候选摘要、新管理入口与真实密码重新认证，与 `nexvia-rescue` 通过 `flock` 共用持久化状态机仲裁。
5. **任务 5（开机、应急、救援与受管文件清单统一，`A06`）**：统一 `nexvia-ctl` 正常开机/试生效恢复的 `OBJ-08` 重装、人工暂停状态持久化与显式受管文件清单；救援工具 `nexvia-rescue` 严格区分只读诊断（`status`/`decrypt-verify`）、预览（默认 `--dry-run`）与显式实际执行（`--execute`），禁止无明确操作意图的系统修改。
6. **任务 6（首次装机可信网口绑定、HTTPS 443、首启基本安全隔离与地址/证书联动，`A01`）**：实现本地控制台可信物理网口选择与桥接绑定（含首启仅允许绑定 LAN 访问 443、拒绝其他接口的基本安全隔离，完整 `N05` ACL 仍归 `PRF-02`）；非特权 `nexvia-api` 通过最小单能力 `CAP_NET_BIND_SERVICE` 监听 HTTPS 443；管理 IP 变更联动重载监听与更新 TLS 证书 SAN。
7. **任务 7（角色脱敏投影、按字段授权与账号/会话/TOTP/受限 SSH，`A08`）**：拆分只读脱敏读模型（隐藏 PPPoE 口令与凭据）与普通操作员/超管写权限边界；补齐空闲超时、活动会话管理、停用/改密立即撤销、TOTP 离线恢复与受限 SSH 开关。

### 4.2 `PRF-01` 强制验收条件（全部满足方可合入 `dev`）
- `I03`：注入 `preseed` 禁项、预装 Omnia 或停用核心服务时，校验脚本必返回非零退出码。
- `V01`：空 IP 组在 `nftables` 中匹配数为 0，绝不放开或阻断全量流量；被引用对象删除返回 HTTP 409。
- `A03`：同版本并发写、重复幂等键、模拟中途失败与只读目录写入后，Linux/SQLite/`last-good` 三方状态 100% 一致。
- `A02`：直接提交高风险管理变更被后端拒绝；看门狗启动失败中止应用；超时自动真实回退且可再次试生效；新入口重认证后确认成功。
- `A06`：正常重启与未确认重启均正确恢复 `last-good` 与 `OBJ-08`，人工暂停跨重启保留，非托管文件零误删。
- `A01`：从全网口未绑定洁净环境经本地可信绑定后，LAN 客户端通过 HTTPS 443 完成初始化与管理地址切换，WAN 与未选口零可达。
- `A08`：三角色正反测试全部通过（只读零秘密泄露、普通操作员越权返回 403、改密/停用立即吊销会话、离线 TOTP 验证通过）。
