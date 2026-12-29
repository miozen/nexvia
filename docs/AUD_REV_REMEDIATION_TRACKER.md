# NexVia — AUD-REV 独立交叉审查整改追踪矩阵与现场故障治理（AUD-R00）

> **当前治理**：见 §7 产品阶段归属与 [BASE-D02 至 BASE-D04](DECISIONS.md)。下列早期整改状态为历史事实。
> **原始独立审查基线 SHA**：`7ca573d2ab5f2cc005dd4cd3b9e6c6a4aac00d27`
> **归档原始独立审查报告（只读原样保留）**：[CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md](reviews/CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md)（SHA256 `bf732f3d26c38f500fbf0c59aeb607c62e4961cb7fc323c3d2f619d1`）
> **原始裁决**：P0 **1** 项、P1 **13** 项、P2 **4** 项、P3 **0** 项；独立证据缺口 **4** 项；待核实风险 **2** 项；当前源码与跨模块集成 **FAIL**；进入独立审查整改阶段 **PASS**；新版 ISO 构建准入 **FAIL**；物理机正式验收及发布准入 **FAIL**。
> **用户补充规划文件核查**：[NexVia-OPS-UPG-DECISIONS-2026-12-17.md](reviews/NexVia-OPS-UPG-DECISIONS-2026-12-17.md)（SHA256 `2e76471bab845d43b65ce4cb59bc12602c413a0ffbe1e47b357fbbfceb0f9389`）已原样归档并完成全文核对，与 `D100`～`D103` 及本追踪矩阵 100% 一致。

---

## 1. AUD-R00～AUD-R07 分阶段整改计划与依赖关系

| 阶段 | 中文任务名称 | 主要关联问题与范围 | 前置依赖 | 阶段退出关口 |
|---|---|---|---|---|
| `AUD-R00` | 审查基线及验收治理 | 归档原始报告、建 18 项追踪矩阵、恢复历史任务状态、登记 `AUD-FIELD-001` 与取证方案、收敛 4 项架构契约、修复 `AUD-P2-003` Bash 门禁断言 | 独立审查完成 | 14 项治理条件满足 + `check_docs.py` 与 `test_gate_assertions.sh` 通过（本轮终点） |
| `AUD-R01` | 安全信任与权限整改 | `AUD-P0-001`、`AUD-P1-010`（后端独立信任裁决、签名/摘要/身份强绑定、宿主执行边界、后端敏感凭据投影与 RBAC） | `AUD-R00` 通过 + 用户授权 | 无害工件负向验签/越权拦截通过 + 三角色 API 投影零泄漏 |
| `AUD-R02` | 核心事务与恢复机制 | `AUD-P1-001`、`AUD-P1-012`（配置事务/代际/试生效并发排他、SQLite/Linux/IP库/last-good 对账、基础备份与异机恢复） | `AUD-R01` | 并发写入/失败注入/断电/异机换口恢复三方一致 |
| `AUD-R03` | 基础网络与 DNS 闭环 | `AUD-P1-002`、`AUD-P1-004`（基础 DNS）、`AUD-P2-004`、`AUD-FIELD-001`（WAN 健康路由联动、DHCP/PPPoE/IPv6-PD、LAN DHCP 稳定性、双栈动态集合、六层诊断） | `AUD-R02` + `AUD-FIELD-001` 现场取证 | 断上游/双栈/LAN DHCP 稳定性与线路诊断实测通过 |
| `AUD-R04` | NexProxy 完整业务与真实转发 | `AUD-P1-003`、`AUD-P1-005`、`AUD-P1-004`（代理 DNS）、`EVID-NP-SINGBOX-L4`（原 Omnia 模板/生成器/规则/专用 DNS、Plan A 双栈 TUN、防回环与严格代理故障保护） | `AUD-R03` | 真实 `sing-box` + netns 双栈转发、原样本回归与零静默直连通过 |
| `AUD-R05` | 应用平台及独立交付 | `AUD-P1-006`、`AUD-P1-007`、`AUD-P1-008`、`AUD-P1-009`、`AUD-P2-003`、`EVID-APP-01-DOCKERD`（DEB/Compose 生命周期与防漂移、真实 `dockerd` Hairpin/出站、NexProxy 独立前端会话与双版本软件中心升级/旧包迁移） | `AUD-R01`、`AUD-R04` | 真实 `dockerd` + 软件中心签名双版本升级/回退/迁移闭环 |
| `AUD-R06` | NexVia 系统升级与工程收口 | `AUD-P1-011`、`AUD-P1-013`、`AUD-P2-001`、`AUD-P2-002`（复用 `UPG-REV` 整改正式核心签发/分卷与 inode 门禁/真实健康与回退、块设备磁盘未分配口径、OpenAPI 完整契约与权限测试） | `AUD-R02`、`AUD-R05` | 正式核心 DEB 跨版本在线/离线升级回退 + REST 契约全量测试通过 |
| `AUD-R07` | 全系统集成及独立复审 | 全部 18 项问题 + `AUD-FIELD-001` 复核、长稳验收、全系统集成回归、独立第三方交叉复审 | `AUD-R01`～`AUD-R06` | 独立复审 PASS 后方可申请新版 ISO 构建授权 |

---

## 2. 历史任务状态恢复表（依据独立审查结论）

| 任务 | 整改后管理状态 | 说明（保留既有有效代码与局部证据，不虚标整体关闭） |
|---|---|---|
| `APP-R01：应用平台真实安装执行与生命周期闭环` | **重新打开** | 保留 `HostDriver` 动态 `app_id` 框架与历史 DEB 文件级测试，待 `AUD-R01`/`AUD-R05` 关闭信任/Compose/事务缺口 |
| `APP-R02：软件中心完整操作界面及前后端联动` | **重新打开** | 保留 `SoftwareCenterPanel.vue` 前端实现，待 `AUD-R01`/`AUD-R05` 闭合后端信任与真实状态联动 |
| `NP-00：原 Omnia 基线核验` | **保持 PASS** | 远端与本地只读对齐 `78ad0860bf6959a59dc4211dd4a5f732a0156388` |
| `NP-01：原 Omnia 全量功能对照` | **CONDITIONAL PASS** | 保留对照矩阵索引，关闭业务须逐项满足 `O01`～`O04` 实测条件 |
| `NP-02：详细业务设计与模块解耦审查` | **CONDITIONAL PASS** | 保留 `D98`/`D99` 解耦文档，独立来源与同源静态边界待用户裁决 |
| `NP-03：复用既有实现与模块边界完善` | **重新打开** | 归入 `AUD-R04` 补齐原模板/生成器/统一状态机 |
| `NP-04：分模块完整业务迁移` | **重新打开** | 归入 `AUD-R04`/`AUD-R05` 补齐真实业务与独立前端 CSRF/会话 |
| `NP-05：独立发布、升级及应用平台集成验收` | **重新打开** | `AUD-R00` 仅修复脚本门禁断言；真实签名仓/软件中心/进程切换归入 `AUD-R05` |
| `INST-R：交付证据补齐与磁盘口径修正` | **重新打开** | 保留既有去重与历史 UEFI 启动证据；未挂载分区口径与新版零联网验收归入 `AUD-R06`/`AUD-R07` |
| `UPG-REV：NexVia 系统独立版本升级` | **已有部分实现，独立审查未通过，待整改** | 保留 `ProductUpgrader` 与 `SYS-06` UI，归入 `AUD-R06` 整改签发/健康/分卷与回退 |
| `OPS-REV：日常使用及运维能力复审` | **按已确认范围及优先级继续追踪** | `OPS-02`（`AUD-P1-012`）、`OPS-03`（`AUD-P1-001`）、`OPS-05`（`AUD-P2-004`）随对应阶段整改 |

---

## 3. 独立审查 18 项问题整改追踪矩阵（原始编号不变）

> **特别管理要求**：
> 1. `AUD-P1-003` 保留 P1 原始定级；若真实验证证实未经授权的代理流量直连，再评估升级为 P0。
> 2. `AUD-P1-010` 保留 P1 原始定级；按真实凭据暴露范围进一步评估。
> 3. `AUD-P2-003` 属 P2，其 Bash 测试门禁失效在 `AUD-R00` 提前修复，但整体问题须待 `AUD-R05` 软件中心双版本签名升级与迁移闭环后方可关闭。

| 原始编号 | 性质/严重度 | 原始结论 | 对应契约 | 所属阶段 | 实际影响 | 依赖 | 整改状态 | 整改提交 SHA | 预期验收条件 | 实测证据 | 证据等级 | 独立复核 | 阻断 ISO/发布 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| `AUD-P0-001` | DEFECT / **P0** | FAIL | APP-01-R §A/§C、SYS-03 | `AUD-R01` | 客户端可传入信任事实，宿主特权安装路径信任边界失效 | `AUD-R00` | **源码整改 + 负向与实机 DEB 测试通过** | `e2df0dc` | 服务端独立验签/摘要/绑定 `app_id`/包名/单元/路径；负向拒绝坏签名、错摘要与核心路径覆盖 | `TestAUDP001BackendIndependentTrustAndHostProtection`（9/9 项零宿主特权执行）+ `TestHostDriverRealDebianDEB` | `L4-Stage`（待独立复核） | 待复核 | **是 / 是** |
| `AUD-P1-001` | DEFECT / **P1** | FAIL | ENG-D02 §4、NET-01～08、SYS-11 | `AUD-R02` | 普通提交与试生效竞争同一候选；DB/Linux/IP库/last-good 可能分叉 | `AUD-R01` | **源码整改 + 竞态与补偿测试通过** | `564c436` | `IsTrialPending` 排他 + `ConfirmAtomicVersioned` 版本化 `last_good` + `begin_trial` OBJ-08 校验 + Linux 补偿 | `TestAUDP1001TrialPendingExclusionAndVersionedLastGood` + `internal/tx` `-race` | `L3`（待独立复核） | 待复核 | **是 / 是** |
| `AUD-P1-002` | GAP / **P1** | FAIL | POL-02/03、NET-02/04、AT03 | `AUD-R03` | WAN 健康仅写内存未联动路由撤销；PPPoE 探测底层口；策略优先级可冲突 | `AUD-R02` | **源码整改 + 探测测试通过** | `4e67d9c` | 显式 `HEALTHY/DEGRADED/UNHEALTHY/UNKNOWN` 状态（空目标报 `UNKNOWN`）+ PPPoE 探测 `ppp0` | `internal/adapter` `-race`（全量通过） | `L3`（断上游实包待 L4-Full/L5） | 待复核 | **是 / 是** |
| `AUD-P1-003` | GAP / **P1** *(特管)* | FAIL | D56/D79、D98、POL-01/04/06、PRO-02 | `AUD-R04` | 缺生产 `px_in`/netns/veth 执行者；每族交付与 D56 回退未驱动正式表 | `AUD-R03` | **源码整改 + 每族 fail-closed 测试通过** | `c778756` | `ProbeProxyHandoffDeliverability` 按 v4/v6 分族探测 `px_in` 与 table 100；`strict_proxy` 不可交付时 `drop` 零静默直连 | `TestAUDP1003PerFamilyDeliverabilityAndStrictProxyFailClosed` | `L3`（真实 `sing-box` 实包待 `EVID-NP-SINGBOX-L4`） | 待复核 | **是 / 是** |
| `AUD-P1-004` | GAP / **P1** | FAIL | DNS-01/03～06、POL-01、D79 | `AUD-R03` + `AUD-R04` | 单 dnsdist 后端、域名集仅 IPv4、代理候选固定基础 DNS 引用 | `AUD-R02` | **源码整改 + 双栈/专用 DNS 测试通过** | `4e67d9c`、`c778756` | 基础 `dom_direct_v6` + `nftset` 双栈集合 + 代理每订阅 `sub_dns_<id>` 专用 DNS 接通 | `internal/adapter` + `TestAUDP1005UnifiedCandidateActivateRollbackAndProtocolFields` | `L3`（待独立复核） | 待复核 | **是 / 是** |
| `AUD-P1-005` | GAP / **P1** | FAIL | NP-01/02、PRO-03～08/10 | `AUD-R04` | 候选/激活/启动/回退读写不同文件；缺失原模板 `x_rule`/Main Pool/完整协议字段 | `AUD-R03` | **源码整改 + 统一状态机测试通过** | `c778756` | 统一 `candidate.json`/`active_profile.json`/`active_profile.prev.json` + 完整 `NodeIR.Params` + 动态区域组与 `MainPoolTag` + `BannedKeywords`/`Deduplicate` | `TestAUDP1005UnifiedCandidateActivateRollbackAndProtocolFields` | `L3`（待独立复核） | 待复核 | **是 / 是** |
| `AUD-P1-006` | DEFECT / **P1** | FAIL | D97/D99、APP-01-R §A、NP-05 | `AUD-R05` | 独立打包 `schema_version` 数值与解析字符串冲突；缺签名/keyID；两套打包产物不一 | `AUD-R01`、`AUD-R04` | **源码整改 + 打包脚本校验通过** | `e3b7771` | `build_nexproxy_deb.sh` 修正 `"schema_version": "1.0.0"` + 补齐 `DEBIAN/postinst`（旧数据无损迁移与服务安全切换） | `bash -n build_nexproxy_deb.sh` + `internal/appplatform` manifest 校验 | `L3`（真机/软件中心双版本实跑待 L4-Full） | 待复核 | **是 / 是** |
| `AUD-P1-007` | GAP / **P1** | FAIL | APP-01-R §C.2/§D、SYS-03/04 | `AUD-R05` | Compose 启动/重启未查防漂移锁；OCI 分流拉取未接 `HostDriver`；`.env` 变更不重建 | `AUD-R01` | **源码整改 + 防漂移/重解析测试通过** | `e3b7771` | `.resolved.lock.json` 写入与启停前强校验（`ERR_COMPOSE_DRIFT` 零执行）+ `SaveAndApplyConfig` 经 `docker compose config` 与 R04 重解析后重建 | `TestAUDP1007ComposeAntiDriftAndEnvReResolve` | `L3`（真实 `dockerd` 待 `EVID-APP-01-DOCKERD`） | 待复核 | **是 / 是** |
| `AUD-P1-008` | DEFECT / **P1** | FAIL | APP-01-R §B/§G、D75、D99 | `AUD-R05` | 升级备份失败不阻断；启停/改配未共享安装锁；回退未统一恢复配置与数据 | `AUD-R01` | **源码整改 + 并发锁/回退测试通过** | `e3b7771` | 预备份失败阻断升级、`ControlApp`/`SaveAndApplyConfig` 共享 `BeginTask`/`FinishTask` 锁、`RollbackApp` 恢复 `prev.env` 与 `prev_config.json` | `internal/appplatform` `-race`（含 `TestAUDP1007...` 与 `TestHostDriverRealDebianDEB`） | `L3`（待独立复核） | 待复核 | **是 / 是** |
| `AUD-P1-009` | DEFECT / **P1** | FAIL | D99、D102、APP-01-R §F、PRO-01～10 | `AUD-R05` | 独立壳硬编码 `superadmin` 且缺 CSRF/会话初始化；核心主入口仍内嵌旧代理组件 | `AUD-R01` + `D102` | **源码整改 + 符号链接负向测试与双前端构建通过** | `e3b7771` | `standalone_main.ts` 经 `/api/v1/auth/me` 初始化真实角色与 CSRF；`OmniaMount.vue` 按 `D102` 方案 A 改连 `/app-ui/nexproxy/`；`/app-ui/nexproxy/` 经 `EvalSymlinks` 拦截越界符号链接 | `TestAUDP1009NexProxyWebUISymlinkEscapeBlocked` + `vue-tsc` + `vite build` + `build:nexproxy`（零 CDN） | `L3`（待独立复核） | 待复核 | **是 / 是** |
| `AUD-P1-010` | DEFECT / **P1** *(特管)* | FAIL | SYS-09、ENG-D02 §2、PRO-03/04/10 | `AUD-R01` | 低权限登录角色可读取含凭据的代理模型；`operator` 读取完整基础配置 | `AUD-R00` | **源码整改 + 三角色测试通过** | `e2df0dc` | API/UDS 按三角色统一对长期秘密掩码（`***REDACTED***`）+ `__CLEAR__` 显式清除语义 | `TestAUDP1010ThreeRoleCredentialProjectionAndMasking` | `L3`（待独立复核） | 待复核 | **是 / 是** |
| `AUD-P1-011` | DEFECT / **P1** | FAIL | D100、D81、ENG-D02 §4 | `AUD-R06` | `HealthCheckFn` 默认返回 nil；预备份仅元数据；缺分卷/inode 检查；回退失败仍报 `ROLLED_BACK` | `AUD-R02` | **源码整改 + 真实 Debian dpkg E2E 通过** | `9ae4af4` | 回退失败写 `StateUnknown`（`RolledBack=false`）；默认 `dpkg-query` 健康检查；真实 `statfs` 空间+inode 门禁；`tar.gz` 真实预备份；`Rollback` 共享并发锁 | `TestAUDP1011AndP1013RollbackUnknownAndDebControlBinding` + `TestProductUpgraderRealDebianCrossVersionE2E` | `L4-Stage`（待独立复核） | 待复核 | **是 / 是** |
| `AUD-P1-012` | DEFECT / **P1** | FAIL | D75、SYS-08/11、ENG-D02 §4 | `AUD-R02` | 备份仅含单配置、读 `last_good` 失败忽略；LAN 仅首成员映射；异机恢复缺试生效与 SQLite 补偿 | `AUD-R01` | **源码整改 + 备份恢复测试通过** | `564c436` | 备份登记全部 LAN 成员并阻断损坏 `last_good`；恢复强制试生效排他、SQLite 失败补偿 Linux 并显式返回 `SaveLastGood` 错误 | `internal/backup` + `internal/tx` `-race` | `L3`（待独立复核） | 待复核 | **是 / 是** |
| `AUD-P1-013` | DEFECT / **P1** | FAIL | D100、SYS-05/06 | `AUD-R06` | `nexvia-system-release.yml` 传参错位导致 `build_debs.sh` 无法按版本组包；缺索引/包签名与 Control 绑定 | `AUD-R02` | **源码整改 + Control 绑定负向测试通过** | `9ae4af4` | 修正 `nexvia-system-release.yml` 传入 `NEXVIA_BASE_VER` 与 `out/release`；`applyVerifiedDeb` 在 `dpkg -i` 前强制核验 `dpkg-deb -f` `Package`/`Architecture`/`Version` | `TestAUDP1011AndP1013RollbackUnknownAndDebControlBinding` + `TestProductUpgraderRealDebianCrossVersionE2E` | `L4-Stage`（待独立复核） | 待复核 | **是 / 是** |
| `AUD-P2-001` | DEFECT / **P2** | FAIL | D81、D92、SYS-02、INST-R | `AUD-R06` | 未挂载分区/非根盘 swap/映射设备误计入未分配空间；`Bfree-Bavail` 非全部为 ext4 保留块 | `AUD-R00` | **源码整改 + 半盘分区负向测试通过** | `9ae4af4` | 读取 `/sys/block/<disk>/<part>/size` 区分 `AllocatedUnmountedBytes` 与真正 `UnallocatedBytes`，澄清 `Bfree-Bavail` 非 root 可用差额口径 | `TestAUDP2001UnmountedPartitionNotMisclassifiedAsUnallocated` + `TestComputeDiskStorageReport...` | `L3`（待独立复核） | 待复核 | 否 / 容量验收阻断 |
| `AUD-P2-002` | CONTRACT / **P2** | FAIL | ENG-D02 §2、OpenAPI | `AUD-R06` | 新路由缺请求/响应/错误/角色 Schema；契约测试仅正则比对路径，未验方法与 401/403 | `AUD-R01`～`R05` | **源码整改 + 三角色/方法拒绝契约测试通过** | `9ae4af4` | 保留 135 路径零差集并新增真实 HTTP 401/403/405 行为契约测试（覆盖 `readonly`/`operator`/`superadmin`） | `TestV05OpenAPIRouteZeroDiff` + `TestAUDP2002RestContractMethodAndRBACEnforcement` | `L3`（待独立复核） | 待复核 | 否 / L3与发布阻断 |
| `AUD-P2-003` | EVIDENCE / **P2** *(门禁提前修)* | FAIL | ENG-D02 §3、D97/D99 | `AUD-R00`（门禁）+ `AUD-R05`（打包/迁移） | `verify_np05_independent_upgrade.sh:49` 否定断言受 `set -e` 豁免；双版本测试缺真实软件中心与进程切换 | `AUD-R00` | **门禁已修复 + `postinst`/manifest 已修 / 真机软件中心双版本实跑待 L4-Full** | `61220ef`、`e3b7771` | `AUD-R00` 门禁正负自测退出 0 + `AUD-R05` 修正 manifest 与 `postinst` 迁移切换；完整软件中心双版本实跑待独立复核与 L4-Full | `I03_GATE_ASSERTION_SELF_TEST: PASS` + `bash -n build_nexproxy_deb.sh` | `L3`（非整项 L4-Full 关闭） | 待复核 | **是（NP-05 与发布）** |
| `AUD-P2-004` | DEFECT / **P2** | FAIL | DIA-06、MON-01、OPS-05 | `AUD-R03` | 物理链路取任意 UP 接口；IPv6 混合全接口；网关存在即称可达；TCP/DNS 未绑定目标 WAN | `AUD-R02` | **源码整改 + 诊断单测通过** | `4e67d9c` | `RunLayeredLineDiagnostics` 改查真实 `/sys/class/net/<iface>/carrier` 与真实网关 ICMP `ping -c 1 -W 1` | `internal/ops` `-race` | `L3`（多 WAN 实包待 L5） | 待复核 | 否 / 诊断关闭阻断 |

### 独立证据缺口（4 项）与待核实风险（2 项，不计入 18 项）

- `EVID-APP-01-DOCKERD`（P1，归属 `AUD-R05`/`AUD-R07`）：真实 Debian `dockerd` 并发直连/代理拉取、IPv4/IPv6 Hairpin、桥网与 ACL。
- `EVID-NP-SINGBOX-L4`（P1，归属 `AUD-R04`/`AUD-R07`）：真实 `sing-box` 二进制双栈 TUN 转发、防回环与严格代理故障零降级。
- `EVID-INST-01/02-FULL`（P1，归属 `AUD-R07` 获授权重建新版 ISO 后）：同一摘要完成零网线、真离线安装、UEFI/Legacy 双引导、WAN 热插拔、3 次冷重启、装卸峰值。
- `L5-N3710-01/02`（P1，待独立授权）：N3710 物理机真实安装与双栈验收（J4125 L6 独立窗口）。
- `AUD-RISK-001`（P2）：静态挂载符号链接边界、Origin/会话运行行为、非标准凭据日志投影。
- `AUD-RISK-002`（P2）：PPPoE 重拨与 PD、混合 VLAN、光猫路径、Docker 重载、自建 DNS 故障、长期日志增长与服务自愈。

---

## 4. 新增真实物理机运行故障登记：`AUD-FIELD-001`

> **编号**：`AUD-FIELD-001`（单独编号，不计入原始 18 项审查问题）
> **标题**：长时间运行后 LAN DHCP 地址分配异常
> **类型 / 优先级**：`FIELD-INCIDENT` / **P1（关键稳定性问题）**
> **故障现象**：已确认；**根因**：**`UNKNOWN`**；**当前状态**：待现场取证与根因定位
> **主要整改阶段**：`AUD-R03`（关联 `AUD-R02`、`AUD-R07`）；**发布门禁**：必须完成根因定位或形成有充分证据的故障解释、针对性整改及稳定性验收。

### 4.1 已确认现场事实 vs 尚未确认事项

- **已确认事实**：
  - 拓扑：`光猫 → J4125 软路由 → N3710 NexVia → 开发电脑`
  - 设备：N3710 NexVia（上一轮全新安装的 ISO）
  - 现象：持续运行约 1 天后突发网络中断；网卡指示灯仍闪烁；**开发电脑无法获取 N3710 分配的 LAN IP 地址**（已确认非“有正常 LAN IP 但无法上网”）；重启 N3710 后恢复正常。
- **尚未确认事项（严禁补写为已确认事实）**：
  - 精确故障时间与持续时长、对应 ISO 完整 SHA256 与版本；
  - 故障时 N3710 WAN 地址是否同时丢失、LAN 静态管理 IP（如 `10.10.10.1`）是否可达；
  - `nexvia-dnsmasq.service` 当时是否存活、监听 UDP 67、租约文件状态；
  - DHCP Discover / Offer / Request / ACK 具体中断环节；
  - 网桥成员、网卡驱动、`systemd-networkd`、`nftables`、内存/磁盘/OOM/FD 与周期任务状态。

### 4.2 定向源码核查：NexVia 实际 LAN DHCP 实现路径与潜在故障链路

1. **正式服务与启动入口**：
   - `systemd` 单元：`/lib/systemd/system/nexvia-dnsmasq.service`（`After=systemd-networkd.service dnsdist.service`，`Restart=on-failure`，`RestartSec=2`，无 `BindsTo=`/`PartOf=`、无 `WatchdogSec=`）。
   - 启动命令：`/usr/sbin/dnsmasq -k --conf-file=/etc/dnsmasq.d/nexvia.conf`（`ExecStartPre` 执行 `--test`）。
   - 安装时 `postinst` 自动禁用传统 `dnsmasq.service` 以防 53/67 端口冲突。
2. **配置渲染与绑定语义**（`internal/adapter/render.go:927-1010` & `packaging/deb/build_debs.sh:145-153`）：
   - **关键点 A（`bind-interfaces` 静态绑定）**：`RenderDnsmasq` 与 bootstrap 配置均写入 `bind-interfaces`（而非 `bind-dynamic`），并按 LAN 写入 `interface=<br_lan1>`、`dhcp-range=set:<lan>,<start>,<end>,12h`（默认 12h 租约）。
   - **关键点 B（租约文件与权威标志）**：未显式指定 `dhcp-leasefile=`（依赖 Debian 默认 `/var/lib/misc/dnsmasq.leases`），未显式写入 `dhcp-authoritative`。
   - **关键点 C（防火墙与重载路径）**：`nftables` 表 `inet nexvia_base` 的 `chain input` 默认 `policy accept;`（仅对 WAN 接口丢弃入站，LAN 网桥未阻断 UDP 67/68）；`adapter/exec.go:500-512` 在主配置应用时依次重启 `systemd-networkd.service` 与 `nexvia-dnsmasq.service`，但无运行态持续健康监测与自愈。
3. **可核查的根因假设（须由现场证据证伪或证实，严禁凭约 24h 推断单一根因）**：
   - **H1（接口/网桥抖动 + `bind-interfaces` 套接字脱绑）**：若运行期间 `systemd-networkd` 或网桥成员发生链路重建/重配而未联动重启 `nexvia-dnsmasq.service`，`bind-interfaces` 模式的 dnsmasq 可能不再在重建后的接口地址上响应 DHCP。
   - **H2（`nexvia-dnsmasq` 异常僵死/退出或 `dnsmasq` 与其他进程竞争）**：进程存活但主循环阻塞/FD 耗尽，或异常退出后 `ExecStartPre` 校验失败导致无法拉起（`Restart=on-failure` 仅在进程退出时触发）。
   - **H3（租约库/磁盘/权限/地址池耗尽）**：`/var/lib/misc/dnsmasq.leases` 写入失败、磁盘满、只读挂载或短池耗尽。
   - **H4（周期性任务/日志轮转/上游变动触发的间接影响）**：计划任务或上游 DHCP/WAN 事件间接触发配置/防火墙/网络重载异常。
   - **H5（N3710 物理网卡驱动/硬件挂起）**：网卡灯闪但驱动 TX/RX 队列挂死（`dmesg` 存在 reset/hang/link flap 记录）。

### 4.3 N3710 本地控制台只读取证方案（供用户手工执行）

> **安全边界**：以下命令均为**纯只读**命令，不修改配置、不重启服务/设备、不清空租约、不重载防火墙、不碰 J4125、不输出明文凭据；当前环境无法直连 N3710，未取得任何物理机日志。

#### A. 已重启后的历史日志取证（立即执行）

```bash
# 1. 系统时间、运行时长与启动记录（核对是否已持久化 journald）
date -u; uptime; journalctl --list-boots; ls -ld /var/log/journal 2>/dev/null

# 2. 上一次启动周期（-b -1）中与 DHCP、网络、防火墙、核心服务及内核相关的日志
journalctl -b -1 -u nexvia-dnsmasq.service -u systemd-networkd.service -u nftables.service -u nexvia-ctl.service --no-pager -n 300
journalctl -b -1 -k --no-pager -n 200 | grep -iE 'oom|kill|link|eth|enp|br|r8169|igb|e1000|igc|reset|hang|error|warn|dhcp'

# 3. 当前版本、配置文件与租约文件只读核对（不含凭据）
dpkg-query -W -f='${Package} ${Version} ${Status}\n' nexvia-base 2>/dev/null
cat /etc/dnsmasq.d/nexvia.conf
ls -la /var/lib/misc/dnsmasq.leases /etc/systemd/network/
cat /var/lib/misc/dnsmasq.leases 2>/dev/null
```

#### B. 下次故障发生时的即时运行态取证（重启 N3710 前执行）

```bash
# 1. 基础状态、失败服务与资源水位
date -u; uptime; systemctl --failed --no-pager
free -h; df -h / /var; df -ih / /var

# 2. 接口、地址、网桥成员、驱动链路与统计
ip -br link; ip -br addr; ip route show table main
bridge link show 2>/dev/null
for i in /sys/class/net/*; do n=$(basename "$i"); [ "$n" = lo ] && continue; echo "=== $n ==="; ethtool "$n" 2>/dev/null | grep -E 'Speed|Duplex|Link detected'; ethtool -S "$n" 2>/dev/null | grep -iE 'err|drop|miss|fifo|over|crc' | head -n 15; done

# 3. DHCP 服务进程、UDP 67 监听与最近日志
systemctl status nexvia-dnsmasq.service systemd-networkd.service --no-pager -l
ss -ulnp | grep -E ':67\b|:68\b|:53\b'
journalctl -u nexvia-dnsmasq.service -u systemd-networkd.service --since "2 hours ago" --no-pager -n 200

# 4. 防火墙 input 链只读核对与内核告警
nft list chain inet nexvia_base input_guard 2>/dev/null || nft list table inet nexvia_base 2>/dev/null | head -n 80
dmesg -T | tail -n 100

# 5. 限时限量抓取 LAN 网桥 DHCP 报文（最多 20 秒或 20 个包，请将 br_lan1 替换为实际网桥名）
timeout 20 tcpdump -ni br_lan1 -c 20 -vvv 'udp and (port 67 or port 68)'
```

### 4.4 后续稳定性验收计划（归属 `AUD-R03` / `AUD-R07` / `L5`）

- 必须覆盖 15 项场景：初次获取、客户端释放/重获、多次租约续期、租约到期重分配、开发电脑断线重连、WAN 断线恢复、上游 DHCP 变更、LAN 网桥成员变化、DHCP 异常退出恢复、网络配置重载、防火墙重载、周期任务、日志轮转、长时资源水位、故障日志可追溯性。
- 隔离环境可用短租约加速测试覆盖生命周期，但**不可替代真实硬件长稳验证**；严禁以定时重启整机或定时强制重启 DHCP 掩盖根因。
- **已确认正式稳定性门禁（`D103`）**：**72 小时基础连续运行验收**（隔离真实服务与网络拓扑）与 **168 小时最终长期运行验收**（获授权 N3710 实机及正式候选制品）。

---

## 4B. 新增现场运行故障登记：`AUD-FIELD-002`

> **编号**：`AUD-FIELD-002`（单独编号，不计入原始 18 项独立审查问题）
> **标题**：SSH 公钥无法保存及 Debian 底层维护入口异常
> **类型 / 优先级**：`FIELD-INCIDENT` / **P1（发布阻断项）**
> **根因**：`UNKNOWN`（待定向追踪与实测定位）；**当前状态**：待定位及整改
> **主归属阶段**：`AUD-R01`（关联 `AUD-R02`、`AUD-R03`、`AUD-R07`）

- **已确认现场事实**：用户正在使用上一轮 ISO 安装的 N3710 NexVia；Web 管理后台无法保存 SSH 公钥；当前可能无法通过 SSH 进入 Debian 底层维护；用户明确要求同时支持 SSH 公钥认证与密码认证；此问题直接影响 `AUD-FIELD-001` 现场取证能力。
- **尚未确认事项（严禁补写为已证实缺陷）**：公钥保存失败的具体错误响应、SSH 服务是否安装并运行、公钥/密码认证实际可用性、Debian 维护账户是否正确创建、本地控制台可用登录账户、`authorized_keys` 实际写入路径与权限及现场根因。
- **`AUD-R01` 代码缺陷定位与整改结果（`CONDITIONAL PASS` — 代码与隔离单测通过，现场 N3710 待验证）**：
  1. 定位到 4 处真实代码缺陷：`openssh-server` 离线安装失败被静默忽略导致后续 `systemctl enable ssh.service` 报错中断保存；`Enabled=false` 保存时删除 `authorized_keys`；`ValidateMaintSSHConfig` 硬禁止密码认证；缺少 `sshd -t` 预检回退与指纹/去重。
  2. 已在 `internal/ops/maint_ssh.go` 与 `web/src/core/SystemCorePanel.vue` 修复：独立支持 SSH 公钥认证与密码认证（`PermitRootLogin no`、`PermitEmptyPasswords no`、`chpasswd` 设置密码且明文永不落盘）、禁用态保存公钥不丢失、SHA256 指纹与去重、`sshd -t` 预检失败自动回退上一配置。
  3. **当前 N3710 临时维护与取证指导**：上一版 RC1 ISO 按 `preseed` 默认未安装 `openssh-server` 且锁定 `root` 密码，本地串口/显示器直连自动进入 NexVia 本地控制台（`nexvia-console.service`）；若需进入底层 Debian Shell 获取 `AUD-FIELD-001` 历史日志，请先在 N3710 Web 后台 `系统设置 → 账号与安全 → Debian 维护 SSH` 查看具体报错；若无法开启 SSH，可在 N3710 接显示器/键盘通过 GRUB 菜单选择 Debian Recovery / `init=/bin/bash`（只读挂载或安全设置临时 `nexvia-maint` 密码后切回正常启动）再执行 §4.3 Part A 只读命令（本轮未自动连接或修改 N3710）。

---

## 5. 四项关键架构契约收敛结论与待用户裁决事项

### 5.1 基础网络自治与严格代理（D56 / D79）
- **已收敛**：NexVia 基础网络不依赖 NexProxy 独立运行；`strict_proxy` 严格代理流量绝不允许未经授权静默降级直连；普通 WAN 故障切换与代理故障切换严格区分；用户明确授权的应急直连与自动降级严格区分；按 IPv4/IPv6 分族独立判定真实交付状态。
- **契约核对**：`D56` 原生分流回退仅适用于“整体真实接入失败且用户允许原生分流回退”的显式边界，**绝不授予**单应用/订阅/规则集 `strict_proxy` 策略静默降级直连权限；`AUD-R03`/`AUD-R04` 将用单一每族交付状态驱动正式规则表，消除推演与正式渲染分叉。

### 5.2 NexProxy 独立前端访问边界（D99 + APP 契约 §F）— **【用户已裁决：方案 A（`D102`）】**
- **正式裁决**：采用**方案 A** — 官方可信签名的 NexProxy 使用受控同源 `/app-ui/nexproxy/` 入口，保留 NexVia 核心后台统一管理入口，并在 `AUD-R05` 移除承担重复正式业务的核心内嵌 NexProxy 前端；第三方非官方 Web 应用一律采用独立 Origin。官方同源应用明确属于核心管理后台的可信代码边界，仍须满足真实会话、CSRF、角色权限、静态资源实路径防穿越、CSP 与可信签名制品要求，不得将签名验证或 CSP 单独描述为完整浏览器安全隔离。实际前端架构迁移归属 `AUD-R05`。

### 5.3 四类独立更新链路（D100）
- **已收敛**：保持 `SYS-06`（NexVia 核心 DEB）、`SYS-05`（Debian APT/内核）、`SYS-03`（NexProxy 及其他应用）、业务模块（IP 库/规则集）四条独立更新链路；共享 `minisign`/任务锁基础设施但不混淆权限、生命周期与回退语义。核心系统升级强制官方 `minisign` 验签，严禁未签名绕过；`UPG-REV` 剩余签发、健康、分卷/inode 与回退缺陷归入 `AUD-R06` 整改，不另起炉灶。

### 5.4 事务与状态管理
- **已收敛**：保持网络配置、应用生命周期、核心系统升级各自独立模块化状态机，不建巨型全局状态机；统一遵循权威状态源、持久化任务、代际一致性、共享资源互斥、幂等、失败补偿、重启对账与真实健康检查；诚实区分 Linux 运行态与 SQLite 协调边界，不将其伪称为天然数据库原子事务。

---

## 6. 独立审查证据固化清单

> **说明**：Codex 独立审查在独立云端容器 `/tmp/nexvia-cross-*` 中产生的临时实验目录不在本机工作区中，无法直接拷回原始临时文件（严禁伪造原始输出）。本节固化可在本机直接复现的门禁证据，并精确引用已归档独立审查报告第 6 节的完整命令、环境与结果记录。

| 证据项 | 来源与固化位置 | 实际命令与退出状态 | 说明 |
|---|---|---|---|
| 原始独立审查完整报告 | [CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md](reviews/CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md) | SHA256 `bf732f3d...`（原样归档，未改一字） | 含全部 18 项问题、6 项证据缺口/风险、OpenAPI 135 路径核查、Omnia `main-profile.json` SHA 核对、负向 Go 与 Playwright 实验记录及 Go 依赖 HTTP 403 环境限制 |
| `AUD-P2-003` 修复前门禁失效实证 | 本轮本地复现 | `bash packaging/tests/test_gate_assertions.sh` → **退出 1**（检出 `verify_np05_independent_upgrade.sh:49` 裸 `! dpkg` 断言） | 确认与独立审查结论完全一致 |
| `AUD-P2-003` 修复后门禁正负自测 | [verify_np05_independent_upgrade.sh](../packaging/deb/verify_np05_independent_upgrade.sh)、[test_gate_assertions.sh](../packaging/tests/test_gate_assertions.sh) | `bash -n ... && bash packaging/tests/test_gate_assertions.sh` → **退出 0**（`I03_GATE_ASSERTION_SELF_TEST: PASS`） | 显式 `if dpkg-query ...; then exit 1; fi` 失败分支 + 正负分支自测（不触碰宿主机真实安装）；`AUD-P2-003` 整体仍待 `AUD-R05` |
| 独立负向测试（回退失败仍返 `ROLLED_BACK`、半盘未分配统计、独立前端缺 CSRF） | 归档报告 §6（`AUD-P1-011`、`AUD-P2-001`、`AUD-P1-009`） | 原临时目录在独立审查云容器中未落本机；完整命令与退出状态已固化于归档报告 §6 | 后续将在 `AUD-R05`/`AUD-R06` 转化为正式回归用例 |

## 7. 当前产品阶段与原始问题归属

第二轮独立复审原件及剩余清单固定于基线 `57878c38e520a263e6f592795124d9de0e1fb757`，原始 18 项完整关闭为 **0/18**。以下只变更归属。原严重程度、完整关闭条件、已验证子项及历史 FAIL / NOT VERIFIED 维持原口径。历史 `FIX-00：整改治理及真实集成环境` 至 `FIX-08：全系统集成及最终独立复审` 不再是当前执行顺序。旧候选仍保留为 REVIEW_FAILED。

| 产品阶段 | 现行归属 |
|---|---|
| 一，好用的软路由 | AUD-P1-002；AUD-P1-004 基础 DNS；AUD-P1-010 基础系统权限与凭据；AUD-P2-004 基础线路诊断。 |
| 二，稳定的软路由 | AUD-P1-001；AUD-P1-012；现场 AUD-FIELD-001、AUD-FIELD-002。两项现场根因维持 UNKNOWN。 |
| 三，增强网络能力 | AUD-P1-003、AUD-P1-005；AUD-P1-004 代理 DNS 子项；AUD-P1-010 代理凭据子项。 |
| 四，丰富扩展能力 | AUD-P0-001、AUD-P1-006、AUD-P1-007、AUD-P1-008、AUD-P1-009、AUD-P2-003。 |
| 五，完善系统运维 | AUD-P1-011、AUD-P1-013、AUD-P2-001、AUD-P2-002。 |

- `BASE-01：基础功能收口、可选组件隔离、独立基础制品` AUD-P1-013 的基础 DEB 打包子项已通过独立构建及 Debian 实际安装。AUD-P0-001 / AUD-P1-009 所涉高风险可选入口已由 HTTPS 和控制端 UDS 实测拒绝。可信发布、安装信任和应用入口完整关闭条件保持未完成。
- `BASE-02：配置事务、试生效、持久化及失败回退` AUD-P1-001 的 T5 子项及离线 Debian 配置故障、进程重启恢复自验通过。AUD-P1-012 的恢复配置接入同一持久提交入口，完整备份业务与真实异机映射仍未验证。AUD-P1-001 的物理断电及完整联动证据保持开放。异机备份恢复由 `BASE-08：SSH、本地维护、备份及恢复` 承担。
- `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 干净源码 `eddd836` 的 AUD-P1-002 定向子项在 Debian 13.8 KVM 实测通过：双 PPPoE CHAP/分表、主线仍连接时上游失败切换、严格来源拒绝备用、非严格回退、回切、双 PPPoE IPv6CP/PD、Ethernet 双 PD 独立租约、不同 /64 前缀的弃用及重新通告、旧源报文无泄漏、原生 IPv6 无 NAT66、分族故障与两类服务重启恢复。静态 IPv4 和停用 PD 复验通过。全功能及物理环境关闭条件继续跟踪，原审查完整关闭口径保留。见 [当前接力](HANDOFF.md)。
- `BASE-04：LAN、DHCP、网桥及 VLAN 稳定性` 干净源码 `0d91b5f` 已在隔离 Debian 实测多 LAN/Access/Trunk/Hybrid、DHCP T1 续租、链路及服务故障恢复、按 LAN MAC/开关、排除池、扩展网段网关及移除 VLAN。AUD-FIELD-001 的防御性修复和相关定向实验已有实际证据，现场故障根因仍为 UNKNOWN，未达实机及长稳关闭条件。
- 四项环境证据缺口和两项风险仍取证未闭合。Docker 与真实代理数据面归各自扩展阶段。正式安装 ISO、N3710 实机和长稳仍走独立授权。

## 8. REF04-M04 参考风险归并与验收关闭条件
原18项/40项历史缺陷及现场状态留存，R编号是补充风险非新任务。原始证据75af1d812c5d01bbe1c00e92f11c7b626a05610e（本机HEAD同一）；固定test7 589d7bb0d2939ebf49dfb6299f2df61a880b63c1；test8定向隔离预检 [WAN记录](reviews/BASE10_SINGLE_WAN_REMEDIATION_2026_12_23.md)、[IPv6记录](reviews/BASE10_IPV6_PD_REMEDIATION_2026_12_23.md)；最终测试结果UNKNOWN。相关任务不等于已经覆盖全部条件；不在本轮关闭。
| ID / 功能 | 原始风险及证据 | 现行归属、原缺陷（相关非一定同一缺陷） | 当前版本静态/测试证据与边界 | 分类 / 后续 |
|---|---|---|---|---|
| R01 F24 | 75af1d8 render.go:751–822 仅TCP/UDP注入proto条件；ICMP可能不加/零条件跳过 | N05/V01；BASE-05：一级分流、对象、防火墙及 NAT；OPS-06：规则引用与影响核查 | test7→HEAD未变render.go，说明静态生成风险仍需核验；test5 ACL实包记录不足证明这组协议边界，未见专项测试 | C；按原安全能力归属追加特定协议验证，若确认差异在授权批补齐，不另建任务 |
| R02 F24 | render.go:378–417 部分管理拒绝在输入ACL之后 | N05/A01；BASE-05：一级分流、对象、防火墙及 NAT；BASE-07：Web 日常使用、基础权限及凭据安全 | 同HEAD静态顺序，已有管理隔离与HTTPS/权限、旧test4回退修复不证明宽泛accept不能覆盖443；实际可达性未知 | C；管理LAN/WAN、双栈、input ACL验证，绑定原安全合同 |
| R03 F25 | render.go:495–499 IPv6同端口；policy_security.go:199–208 缺明确不支持检查 | N06（原缺口主要IPv4回流）；BASE-05：一级分流、对象、防火墙及 NAT；SEC-04 | render及模型在test7→HEAD无修改；历史端口映射/回流实包未证明IPv6不同端口输入明确拒绝 | C；既有SEC-04验收加非法异端口、同端口入站、源限制 |
| R04 F27 | render.go:357/452/468/970 域集合和连接限额仅IPv4 | N05相关；BASE-05：一级分流、对象、防火墙及 NAT；OPS-04：终端快捷管理 | 同HEAD静态确认不对称，IPv6 BlockWAN有族处理；未见IPv6域限制/限额实包专项 | C；受影响配置标明范围，设计双栈一致，真实实包验证后处理 |
| R05 F21 | 固定300s dom_direct、先于自定义路径 | AUD-P1-004、L02/L03；BASE-05：一级分流、对象、防火墙及 NAT；BASE-06：基础 DNS、上游切换及线路诊断 | 历史4e67d9c已补双栈集合，未证明TTL/缓存、共享IP和顺序；同HEAD render路径静态仍可见 | C；既有DNS/分流协作验证，按原需求§20/23完善 |
| R06 F07/08/10/11 | 无PD、本机与LAN、错误源和寿命 | N03/AUD-P1-002；BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换；BASE-10：N3710 实机测试及长稳 | 75af1d8 改PD控制；最终预检10个子项中NoPrefixAvail、单/64、PD-only、旧源撤授权、短/长读取错误、真实源拒绝通过；未固定test8 ISO且多LAN全部容量/真实宽带未证 | B；保留定向有效成果，按BASE-D11授权门禁验证新候选，不重新开发 |
| R07 F23 | 唯一WAN健康误判跳默认、双线恢复 | L01/AUD-P1-002；BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换；BASE-09：基础系统集成、安装制品及隔离长稳；BASE-10：N3710 实机测试及长稳 | test7真实ICMP故障复现30.91s；616d466/test8预检普通流保留、严格拒绝、真断链恢复、双线20.15/67.73s；最终IPv6预检联合25.17/68.82s。9分钟诱因UNKNOWN、物理长稳未结 | B；不重复修复已证实机制，沿固化候选及双轨门禁 |
| R08 F30/31 | IP组保护仅部分；周期时间组执行不足 | V01/M03相关；BASE-05：一级分流、对象、防火墙及 NAT；OPS-06：规则引用与影响核查 | V01历史空组/删除校验，test5真实对象CRUD不能证明所有消费者或到期撤销；当前模型静态证据未证非IP组闭环 | C；授权范围核对现有对象消费，按既定需求补，不建重复对象引擎 |
| R09 F17/F48 | DNS旁路与真正出站、strict_proxy执行 | N07/L04、AUD-P1-004/AUD-P1-003；BASE-06：基础 DNS、上游切换及线路诊断；BASE-09：基础系统集成、安装制品及隔离长稳 | test7主备及全断恢复、test8联合与strict_proxy拒绝配置版本不变；当前基础版拒绝未实现本机/更新严格代理而非完整资产出站闭环 | C；DNS回归及后续增强独立主体出站，不重复关闭有效拒绝 |
| R10 F35/F45/F49/F48 | UI延期入口、组件写操作假可用 | V04、BASE-D08、APP-R01：应用平台真实安装执行与生命周期闭环；APP-R02：软件中心完整操作界面及前后端联动 | contract/base_boundary.go:9–16 禁用写；test5浏览器严格选项及API拒绝证据；nav DIA-05存在，测速暂延期不能当可用 | D；既有组件/导航和能力门控任务归属，保持F35/F49延期 |
| R11 F39 | 高风险事务/回退/状态一致性 | A02/A06、AUD-P1-001、AUD-P1-012；BASE-02：配置事务、试生效、持久化及失败回退；BASE-08：SSH、本地维护、备份及恢复；OPS-02：备份与本机、跨机恢复；OPS-03：配置错误自动回退 | test4 HTTPS未恢复后修正/真实122.8s；test5异机口重绑和131.5s回退通过；未证明当前最终固定候选所有失败注入 | B；适用既有事务和恢复验证，禁止再建事务 |
| R12 F12/F32/F33 | 运行状态采样、实际出口与终端多地址 | M01/V03/AUD-P2-004；BASE-06：基础 DNS、上游切换及线路诊断；OPS-04：终端快捷管理；OPS-05：网口及多层次线路检测 | test8 Web IPv6状态实际通过；旧metrics/conntrack实现、历史诊断子项，尚无逐规则实际出口完整证据 | C；现有运维范围按证据补齐，未知不报0 |
| R13 F04 | MTU/MSS、静态地址族检查不足 | N01/N02/A05相关；BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换；OPS-05：网口及多层次线路检测 | test5/BASE-03真实PPP与静态IPv4通过；不等同负向所有族/PMTU。当前network/render未变；范围风险仍待证明 | F；专项静态参数负向及双向PMTU实测，按已有网络任务归属 |

| 风险 | 验收子项索引（非任务） | 未关闭：后续授权同候选关闭条件 |
|---|---|---|
| R01 | R01-V | 纯协议ICMP/ICMPv6、TCP/UDP等按族实包，空条件不得扩大 |
| R02 | R02-V | 宽泛input allow不能越权管理443/22，WAN/非管理LAN双栈与回程实测 |
| R03 | R03-V | IPv6异端口拒绝且配置不变，同端口原生允许，IPv4回流 |
| R04 | R04-V | IPv4/IPv6终端域限制及连接数实际执行，半栈明确限制，身份换址 |
| R05 | R05-V | TTL、缓存更新失败、共享IP及外部/加密DNS、关联未知、严格零意外直连 |
| R06 | R06-V | 固定候选无PD本机成功/LAN拒绝、单/64和多LAN、双PD旧源撤权、真ISP |
| R07 | R07-V | 唯一WAN误判普通流保留且严格拒绝，真断链/主备回切，原双轨门禁 |
| R08 | R08-V | 对象消费、空组零匹配、删除保护、更新传播、跨午夜/时区及到期 |
| R09 | R09-V | 实际DNS出口及DoT/禁止明文、域关联故障及严格任务失败 |
| R10 | R10-V | 旧入口权限、组件禁用、延期隐藏真实UI/API |
| R11 | R11-V | 独立看门狗先武装、120秒、新入口认证、断电并发、三方一致 |
| R12 | R12-V | 真实观察与推演分离，IPv6多地址及未知和资源有界 |
| R13 | R13-V | 静态族与网关错误拒绝、PPP MTU/MSS及双栈PMTU真实流量 |

B3（R06/07/11已有定向整改须固定候选验证），C8已有任务范围承接，D1计划内，F1待证风险，A/E/G0。新增独立任务0。上述条件仅用于对应后续授权候选，保持BASE-09：基础系统集成、安装制品及隔离长稳 与 BASE-10：N3710 实机测试及长稳 当前实际范围、顺序及BASE-D11同源同固定ISO的72h/168h门禁。

### 2026-12-25 下一正式候选前必要整改执行接力（BASE-09：基础系统集成、安装制品及隔离长稳；BASE-10：N3710 实机测试及长稳）

用户确认 test7 隔离72h PASS，同源同固定ISO双轨整体未通过，暂停新 ISO 和新长稳；授权现有 BASE 范围定向整改及独立预检。基线 `69d38e9ea667efcf7d344d8f48ec37b33397153c`，业务前置 `75af1d812c5d01bbe1c00e92f11c7b626a05610e`。继承 `R01-V`～`R13-V`，不新增整套验收任务。此前 N3710 周期性断流原始诱因及168h完整证据 UNKNOWN。test7 正式报告及ISO保留，独立旧 `test8-pd-capacity` 未接管；本轮独立容器 `nexvia-base09-test8-security-repro-runtime`，复制已关机的 test8 IPv6 预检盘，独立网络/磁盘，`--network none`，真实 Debian KVM/客户端网络命名空间。原始本机记录 `out/base09/test8-security-repro/`（不提交日志/测试凭据）；此前独立预检证据保留。

| 风险 | 本轮分类及处置 | 实际证据 / 剩余 |
|---|---|---|
| R01 | B | 协议限定修复、后端校验。旧版仅 ICMP ACL 同时真实阻断 IPv4/IPv6 HTTP；新版两族 ICMP 被阻断、HTTP 均成功。新增族区分及非法协议端口拒绝；保留同候选完整验收。 |
| R02 | B | 保护 443/22 在宽泛输入 ACL 和已建立连接之前。旧版 WAN 访问 HTTPS 健康入口成功，新版拒绝；非管理 LAN IPv4 HTTPS 和 IPv6 SSH 拒绝、管理端正常。 |
| R03 | B | 原生 IPv6 入站同端口实际允许、未配置时拒绝；异端口、NAT 选项、非法 WAN 引用拒绝。IPv4 DNAT/回流既有实包证据保留。 |
| R04 | B | IPv6 客户端地址对应 AAAA nftset 和 IPv6 连接计数集合补齐。模拟真实公网型 AAAA 经明确 DNS 上游学习后实际访问拒绝；IPv4/IPv6 分别真实验证连接上限，IPv4 普通业务仍正常。按指定 IP 执行，双栈分别配置；地址变更身份关联及完整同候选回归待验。 |
| R05 | C（阻塞准入） | 自定义路径先于域名和默认国内库规则；原生 dnsmasq nftset 仍使用全局地址及固定5分钟 timeout，实测 DNS TTL=0 而已学习集合保留约5分钟（原始 `risk-limits-baseline.log`）；后续配置重应用仍见旧元素1m15s，缺少按客户端、TTL及共享IP歧义判定。需要明确如何以成熟 DNS 组件取得响应与来源证据，避免误直连，不能以关闭规则冒充完成。 |
| R06 | B | 复用此前无PD/仅PD、源地址错误拒绝及续租；本轮增加每LAN实获前缀后才通告默认 RA，显式子网容量不合格不委派、重复显式 ID 拒绝。/56双LAN独立原生通信，/64部分分配、未获前缀LAN默认路由撤销和旧源拒绝，/56恢复。真实ISP及同候选验收待完成。最终包再次无 PD 本机IPv6/IPv4业务成功、LAN拒绝；仅 IA_PD + WAN 链路本地地址的真实LAN通信通过。 |
| R07 | B | 保留此前单WAN IPv4/IPv6实际误判和断链修复，双WAN联合回归25.16s切换/66.76s回切、全IPv4断路拒绝17.15s且IPv6独立、备用恢复66.62s；9分钟根因仍UNKNOWN。 |
| R08 | B（既有能力） | IP组引用及空集合安全、限时ACL原生单调超时及保守时钟策略真实回归通过；旧版按来宾 UTC 截止后仍放行已实测。控制夹具模拟 chrony 同步/不同步状态（真实 NTP 尚未专项验证），内核放行/拒绝超时及同索引配置事务重新武装均实测，未同步时临时允许关闭、限制保持；空组实包及引用删除 HTTP409。真实浏览器在 ACL 编辑页选择 IP 组并应用，后端实际保存 `src_group`，已恢复夹具配置。时间组完整消费及跨午夜策略按现有规划，当前页面明确仅保存对象。 |
| R09 | B | 复用此前真实 DNS 失败恢复和 DoT 证据；明文外部DNS禁止置于普通ACL之前，显式不允许的上游拒绝域名解析避免默默改用默认；权威 DNS 输入及协议/端口校验。最终 IPv4/IPv6 外部 DNS TCP/UDP 均拒绝、内部正常、明确不授权上游无泄漏通过。域名关联残余见R05。 |
| R10 | D | 现有可选能力API门禁与历史真实拒绝证据；真实浏览器测速入口明确只提供延迟检测，吞吐延期。F35/F49/F08.2延期，既有导航调整未进入本轮。 |
| R11 | B | 本轮真实管理入口变更失联后125.3s自动回退，旧配置版本及入口恢复。原事务及独立看门狗复用；断电/并发等完整失败注入仍按原契约。 |
| R12 | B | 修复总览将字符串`0`或`UNKNOWN`误判为开启；保持此前IPv6 WAN/PD状态展示。最终预检真实浏览器确认内核 IPv6 forwarding=0 时显示未开启，时间组未接入、吞吐延期说明可见。逐规则真实出口/全量多地址状态及诊断仍待原任务验收。 |
| R13 | B | MTU、MSS范围、静态IPv4地址族和本网关、静态路由网关族、静态WAN PD门禁、IPv6提示长度校验；API实际拒绝不改配置。保留原PPP真实会话和静态IPv4证据；当前改动后PPP/双栈PMTU专项未重跑。 |

本轮为必要整改与开发预检，最终候选准入仍受剩余实质缺口及原验收门禁约束。

独立预检制品（非固定候选）：`0.23.0-base09-test8-base-closure2`，DEB SHA256 `5d7338f687a47d6f2c0d61dc3e6f2ab032ec2406403d8affeab7ca963e172d11`；构建日志 `out/base09/test8-base-closure2/build.log`，Go adapter/domain race 通过，ctl 编译通过，Web vue-tsc/Vite 通过；代码工作树 diff SHA256 `a51d92d4b67e4b632ab337842dcc629ad647aa702c5e00e039397d885dbd4737`，新增 acl_expiry.go 单独 SHA256 `9d3703e0219e4ad15cab6affcd0a40ef9f8ef823afcba6bb589e55657f11b68c`。已有多LAN/双WAN/回退测试的前一预检包 `0.23.0-base09-test8-base-preflight` SHA256 `a027c7c6bcfac81811a651ad44e12325e04a92afc09393317a8d74fe12ebc42a`，仅另合入DNS门禁、校验、限时ACL和显示相关变更，最终包受影响范围已专项回归。原始失败保留：早期容量夹具遗留 VLAN/namespace proc 错误，早期 DNS 夹具使用特殊 IPv6 地址及缺少IPv6监听、修复后真实测试通过，第一轮限时ACL发现 nft flush table 保留命名集合使 marker 不重置，第二版单独显式 flush 后同索引两次实际过期通过。最终固定候选需洁净源码重新构建。

准入 **NOT READY**：R05 的实质 TTL/共享IP/来源关联缺口仍会使域名直连行为无法满足已经确认的语义。现有 dnsmasq nftset 可实际学习 IP，但没有当前实现所需的逐回复 TTL 和客户端关联，不能以把 timeout 任意缩短或禁用必要功能完成此项。涉及 DNS 组件职责和关联方案的实质架构选择，按用户授权暂停该项，待确认技术方案；既有安全及本机/PD回归不重新开发。R08 完整时间组消费、R12 逐规则出口观测、真实 PPP/PMTU 组合等仍按原验收范围记录。

R05 技术边界核对：dnsmasq 原生 `--nftset` 接口提供域名到地址集合的映射；实际测试 TTL=0 而集合地址仍在。现有 dnsdist 位于 Unbound 后侧，其 `remoteaddr` 是连接该组件的客户端地址，不能据此取得最终 LAN 客户端身份。下一步需确认在不破坏 DNS/DHCP 和加密/严格出站边界的前提下，采用可观测的客户端响应及 TTL 关联机制，或调整成熟 DNS 组件的部署位置；仅对无歧义且有效的已知关联授权直连。参见 [dnsmasq 官方选项](https://thekelleys.org.uk/dnsmasq/docs/dnsmasq-man.html)、[dnsdist DNSQuestion 接口](https://www.dnsdist.org/reference/dq.html)。当前不改变 DNS 核心组件职责。
2026-12-25 晚间接续：浏览器对象组复验最终退出0（先前定位隐藏抽屉及名称输入残留导致夹具断言失败，原记录留存），实测持久化 `src_group=audit-ui-group`，截图及日志 `out/base09/test8-security-repro/browser-object-confirmed.log`、`browser/acl-object.png`。
本轮独立预检来宾正常关机、容器退出0、restart=0、OOM=false；test7 正式容器及另一容量预检实例均只读核验仍在运行，未执行控制操作。test7 原始正式报告和退出0保持。

## 2026-12-26 R05 域名关联整改及下一候选准入复核（当前裁决）

`BASE-09：基础系统集成、安装制品及隔离长稳` / `BASE-10：N3710 实机测试及长稳` 范围内继续原整改。前述 C/NOT READY 与历史失败记录保留，以下为本轮定向回归后的更新，非正式双轨验收。固定 test7 的 72h PASS 与实机 168h UNKNOWN 保持。

| 风险 | 当前分类 | 本轮结果及处置 |
|---|---|---|
| R01 | B | 已完成前一轮真实 ACL 双族协议整改，当前 DNS 联动未改变 ACL 协议匹配；保留同候选验收。 |
| R02 | B | 前一轮管理面保护，新增内部 TCP/UDP 1053 与未授权 WAN DNS 53 实际拒绝，正常管理连接及恢复通过。 |
| R03 | B | 复用前一轮 IPv6 原生入站和 IPv4 NAT 回流证据，本轮未改映射机制。 |
| R04 | B | 新入口下真实两个 DHCP 客户端仅受限客户被原生防火墙拒绝，即使有域名直连授权也不能绕过。已有双栈计数证据仍有效，独立 MAC/临时地址身份及 IP 型域限制共享地址边界仍按原契约追踪。 |
| R05 | A（基础可观测范围） | 原全局固定超时集合的出口授权路径由独立 DNS 入口取得逐响应证据；同客户端、同族、LAN、目标及真实 TTL，已知冲突撤销。真实 KVM 两客户端共享 IP、TTL=0 不授权、5s TTL 到期、新回答地址替代旧地址、TCP、IPv6 与跨族未知来源、实际 nft trace 命中、严格指定 WAN 故障无回退及恢复通过。关联 writer 停止后内核门关闭，基础 DNS 恢复，真实配置再应用恢复关联。外部/加密 DNS、历史客户缓存、共享地址及不同传输族仍有明确观察边界，不能承诺所有域名精确识别。 |
| R06 | B | 保留既有无PD/仅PD、容量及换代证据；新 DNS 入口下真实 IA_PD、原生双栈 IPv6 HTTP、RA RDNSS 链路本地地址及实际查询通过。仍需同候选双轨及真实上游验收。 |
| R07 | B | 复用单WAN整改；本轮实际严格 WAN2 故障拒绝回退并恢复，N3710 原约9分钟触发诱因 UNKNOWN。 |
| R08 | B | 复用前一轮限时 ACL、对象组真实数据面回归。时间组完整消费等原规划保留。 |
| R09 | A（基础已开放功能） | 新 DNS 路径实际客户端 :53 DNSSEC 正确签名 AD/错误签名 SERVFAIL，明确分域上游经过验证器；DoT 正确证书、错误名称拒绝、加密上游故障且明文仍可用时零降级、恢复、本地继续解析，双栈外部 TCP/UDP 53 禁止及内部正常均真实通过。DoH 产品闭环、DoQ 及后续策略/组件功能未开放。 |
| R10 | D | 保留实际不可用门禁及既有真实拒绝证据，F35/F49/F08.2 延期。 |
| R11 | B | 真实 DNS 入口服务启动失败注入；首次确认恢复不必要重启 Web API 造成连接断开，修复后实际 HTTP400、旧配置版本与本地 DNS 及服务恢复。再次管理地址失联 120s 试生效自动恢复，125.8s 观察通过。保留断电/并发与正式同候选测试。 |
| R12 | B | 原状态修复基础上增加内核授权门实际查询，真实 API 开闭与浏览器准确展示通过。完整逐规则出站观察仍按原规划。 |
| R13 | B | 保留前一轮校验拒绝、PPP/静态 IPv4 真实证据；未改 pppd/MTU/MSS 路径，同候选 PPP/PMTU 验收保留。 |

独立预检制品 `0.23.0-base09-test8-r05-closure`，SHA256 `15e8633d354649ddb4122cc2a560dc4d634679107d53a35d40d25d4ebfd353f1`，基于 `70886a92a6d42b7f32aa366f4b1953e6f1d84bba` 的本轮工作树构建，非固定正式候选。Debian 内核 6.12.117+deb13-amd64、dnsdist 2.1.4-1~deb13u1、dnsmasq-base 2.91-1+deb13u2、Unbound 1.26.3-0+deb13u1。Go race、Web typecheck/Vite 通过。原始证据 `out/base09/test8-r05-repro/`，前一预检 `5b87dabf670ecd107c73ac196a5e2980943b9d5fbd1b50a7f34818326c188ac3` 的 `r05-final.log`、`r05-path.log`、`r05-dns-security.log` 验证未变更的 DNS 数据面；最后包 `r05-rollback-closure.log`、`r05-management-rollback.log`、`r05-closure-smoke.log`、`r05-browser.log` 验证受影响回滚、状态、ACL/RDNSS 与界面。原始失败保留（首次故障夹具未创建 drop-in 目录、第二次实际服务失败引发 API 重启、跨族静态测试地址优先选源造成 PD 流量拒绝；更正后真实通过）。实际独立 KVM systemd MemoryCurrent 采样约入口 39.3 MiB、关联 writer 7.0 MiB、调度 38.9 MiB，N3710 上真实开销及长期趋势 NOT VERIFIED。

本轮基础范围内已确认的准入阻断 R05 已完成定向真实验证，建议进入下一正式候选锁定审批（洁净提交、重新构建固定 ISO/DEB、冒烟、同制品72h/168h双轨），当前无已确认必须先补的基础 P0/P1 阻断。未解决项及已延期功能保持原任务归属。BASE-D11 双轨、实机兼容和生产验收仍待完成，未构建正式 ISO、合入 dev 或操作 N3710/J4125。

本轮独立来宾正常关机退出0、无 OOM、无自动重启。独立签名 DNS/DoT 夹具已停止，首次夹具启动失败及后续修正日志保留。只读核对 test7 容器在本次接续前已退出255，已正式完成的72h PASS 退出记录及原始证据保持，不将容器后续退出追溯为原长稳失败。


2026-12-26 R07 / R07-V 补充：test8 N3710 实机 IPv4 地址冲突由两不同 MAC、抓包、用户解除冲突后联网恢复确认。test8 原唯一 WAN 出口及 RPF 保护实际有效；原 test7 九分钟触发 UNKNOWN。新原生 networkd 防冲突配置及持久观测定向预检发现 Debian Stable 257.13-1~deb13u1 运行中冲突 DHCPDECLINE 不完整、首次冲突无有效 DECLINE，自动恢复未通过。A 轨原固定候选继续，B 轨暂未进入正式168h；下一候选准入阻断。见 [专项证据](reviews/BASE10_SINGLE_WAN_REMEDIATION_2026_12_23.md) 最新小节，沿原任务及门禁。

2026-12-27 R07 / R07-V 补充：`BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 基于 Debian 官方 257.13 源码的最小 networkd 回移及本地 RFC 重试适配，首次获取、运行冲突、重新获取三种真实独立预检 PASS，原冲突端持续在线，真实客户端和监测证据见 [专项证据](reviews/BASE10_SINGLE_WAN_REMEDIATION_2026_12_23.md)。原 test8 固定制品未变，正式集成与双轨门禁仍待完成。R09 / R09-V 补充：`BASE-06：基础 DNS、上游切换及线路诊断` 针对12月27日用户反馈的 N3710 夜间 DNS 失败后自动恢复，新增实际证据待核查状态，原因 UNKNOWN，不因既有独立回归通过关闭现场问题。

2026-12-27 R09 / R09-V 补充：`BASE-06：基础 DNS、上游切换及线路诊断` test8 实机凌晨单加密上游不可用及正常IPv4时 DNS SERVFAIL 已证实，具体实机 DoT 触发原因 UNKNOWN；当前独立原架构复现健康响应慢导致误判，通过 DoT 原生2500ms检查、详细失败记录及新初始化同服务商加密备用定向整改，真实慢探测、授权加密主备、全失效拒绝明文、同名恢复、TLS身份拒绝及 R05实际TTL/撤权恢复通过。现场重验证和下一正式候选仍待授权。详见 [专项记录](reviews/BASE10_SINGLE_WAN_REMEDIATION_2026_12_23.md)。

2026-12-27 R05 / R05-V、R06 / R06-V、R09 / R09-V 补充：`BASE-06：基础 DNS、上游切换及线路诊断` 第二阶段独立预检实现公网/本地分支、统一公网缓存、四协议上游、主备及独立端点选择，真实 R05 TTL/撤权、DNSSEC、严格加密失败、配置组切换、ACL、DHCP 及 IPv6 RDNSS 回归已执行。原风险编号与测试级别保留，实际分批版本及未验证事项见 [专项记录](reviews/BASE10_SINGLE_WAN_REMEDIATION_2026_12_23.md)。一次网络重应用后 DNS 暂时失败约11s，保留待定向核查；PaoPaoDNS 独立端点已实测，实际扩展组件未安装。A/B 轨门禁、ACD正式包集成以及现场触发 UNKNOWN 原状态保持。

2026-12-27 候选前收口补充：`BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换` 与 `BASE-06：基础 DNS、上游切换及线路诊断` 在独立正式 DEB 预检完成 R07-V（运行、获租、冷启动实际冲突自动恢复、官方回退及双WAN实际切换）、R09-V（网络重应用延迟根因修复及最终182次HTTP全成功、DNS失败样本约0.5s的既有安全事务窗口）、R11-V（实际服务启动失败、物理口候选回退、管理失联127.1s恢复）、R06-V（双栈PD接管、退役及恢复）、R13-V（同接口真实静态、DHCP、CHAP PPPoE转换）；R05-V 复用第二阶段实测及真实配置失败恢复。最终 `preflight-closure3` SHA256 `6823444128df5b1b815aa20f117319139e769bf4e9ac130d369a16fcf5a00026`，证据见 [专项记录](reviews/BASE10_SINGLE_WAN_REMEDIATION_2026_12_23.md)。准入复核分类保持 R05、R09 A（基础可观测/已开放范围），R01～R04、R06～R08、R11～R13 B（已整改/适用证据，正式同候选门禁保留），R10 D（功能门禁及延期事项）。无新增已确认基础 P0/P1 阻断，建议申请固定下一正式候选。旧 test8 正式测试不受影响；N3710 历史根因 UNKNOWN、168h未通过、下一候选固定与双轨验收待用户授权。

### 2026-12-29 固定 test8 隔离长稳与下一候选准入

- `BASE-09：基础系统集成、安装制品及隔离长稳` 固定 test8 `cbda1003` 72h PASS（用户已确认）。R06/R07 获得正式隔离双栈及三轮切换/回切长稳证据；R05 相关基础 DNS 长稳证据通过，独立逐客户端 TTL/来源关联仍按原候选验收条件。
- R09/L04：当前 `0d263a9` 共享门禁关闭写操作、显式严格代理无地址拒绝通过，但新增 URL 元数据预检对未知出站模式直连的真实回环测试 FAIL。R10/SYS-D01：Docker 公共 APT 安装的真实隔离与失败闭环、软件源校验失败恢复一致性待核查。故下一统一候选 NOT READY。见 [正式验收及准入自审报告](reviews/BASE09_TEST8_ACCEPTANCE_2026_12_29.md)。`BASE-10：N3710 实机测试及长稳` 168h 未关闭，仍按 BASE-D11 同候选双轨。

### 2026-12-29 SYS-D01 三项候选阻断复核

- R09/L04：`SYS-03：组件管理中心` 新 URL 预检未知/空出站模式、非法或不可用代理、重定向上的代理失败均实际拒绝且零直连；合法直接/严格代理实际下载 Debian DEB，BASE-D08 API、Unix IPC 安装写门禁通过。
- R10/SYS-D01：`SYS-04：Docker 管理` 实装 engine/CLI/Compose、双栈隔离、四类真实故障与恢复、Docker restart 及整机 reboot 通过；`SYS-05：Debian 软件源及更新` 真签名源预校验、坏源拒绝、原状态一致性通过。85/85 实际双栈/DNS 正常，配置/last-good/nft 链摘要一致。详见 [专项准入复验报告](reviews/SYS_D01_CANDIDATE_GATE_REMEDIATION_2026_12_29.md)。此前三项阻断关闭，**专项准入 READY FOR CANDIDATE LOCK**；`BASE-09：基础系统集成、安装制品及隔离长稳` 固定 test8 PASS 保留，`BASE-10：N3710 实机测试及长稳` 168h 尚待，同候选双轨不变。

### 2026-12-30 test9 固定候选实际安装及双轨启动

- `BASE-09：基础系统集成、安装制品及隔离长稳` 固定 test9 `e051e8f` 实际离线双引导安装、基础双栈/PD/DNS、真实故障切换与恢复、严格出站及监测预检均通过；R06/R07/R09/R10 相关证据见 [候选报告](reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md)。72h 正式 RUNNING，保留固定 test8 72h PASS；`BASE-10：N3710 实机测试及长稳` 168h 待同候选手动全新安装并开始。保留原未关闭验收及功能成熟度。
