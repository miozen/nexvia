# NexVia — AUD-REV 独立交叉审查整改追踪矩阵与现场故障治理（AUD-R00）

> **当前阶段**：`FIX-00：整改治理及真实集成环境`（基于 Codex 第二轮独立全系统交叉复审基线 `57878c38e520a263e6f592795124d9de0e1fb757` 启动 `FIX-00`～`FIX-08` 定向增量整改，`D104`；本轮停在 `READY_FOR_REVIEW`，等待 Codex 独立复核）
> **第一轮独立审查基线 SHA**：`7ca573d2ab5f2cc005dd4cd3b9e6c6a4aac00d27`
> **第一轮归档报告（只读原样保留）**：[CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md](reviews/CODEX_INDEPENDENT_CROSS_AUDIT_REPORT_2026_12_17.md)（完整 64 位 SHA256 `bf732f3d26c38f500fbf0c59aeb607c62e496c5052a961cb7fc323c3d2f619d1`；*已修正此前 56 字符笔误，处理 `REAUD-P2-001`*）
> **第二轮独立复审基线 SHA**：`57878c38e520a263e6f592795124d9de0e1fb757`
> **第二轮归档报告与剩余清单（只读原样保留）**：[CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md](reviews/CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md)（SHA256 `0ccbaaba9e03170ba73a7e5902d1e62a915497bc88ed9ced826c7a173dcc7438`）| [CODEX_REAUDIT_REMAINING_ACTIONS_2026_12_17.md](reviews/CODEX_REAUDIT_REMAINING_ACTIONS_2026_12_17.md)（SHA256 `bb5a58ed62e39af360cea2af04577ee1860aaa1b8cd8556eb63457be57257018`）
> **第二轮独立复审裁决**：原始 18 项完整关闭 **0/18**（P0 **1** / P1 **13** / P2 **4** / P3 **0**）；现场故障 **2** 项未关闭；环境证据缺口 **4** 项未关闭；待核实风险 **2** 项继续追踪；新增文档证据偏差 `REAUD-P2-001`；**RC2 ISO 构建技术准入 FAIL**；**正式发布 FAIL**。
> **用户补充规划文件核查**：[NexVia-OPS-UPG-DECISIONS-2026-12-17.md](reviews/NexVia-OPS-UPG-DECISIONS-2026-12-17.md)（SHA256 `2e76471bab845d43b65ce4cb59bc12602c413a0ffbe1e47b357fbbfceb0f9389`）已原样归档并完成全文核对，与 `D100`～`D104` 100% 一致。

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

---

## 7. FIX-REV 定向增量整改计划与剩余关闭条件追踪矩阵（`D104`，基线 `57878c38e520a263e6f592795124d9de0e1fb757`）

> **状态枚举（强制）**：`OPEN` | `IN_PROGRESS` | `IMPLEMENTED` | `SELF_TESTED` | `READY_FOR_REVIEW` | `REVIEW_FAILED` | `REVIEW_PASSED` | `CLOSED` | `BLOCKED_ENVIRONMENT`。
> **硬门禁**：执行端最高仅可标 `READY_FOR_REVIEW`，严禁自行标 `CLOSED`；未经 Codex 对同一完整候选 SHA 独立复核 `REVIEW_PASSED` 不得合入 `dev`。

### 7.1 FIX-00～FIX-08 分批计划与分支映射

| 批次 | 中文任务名称 | 整改分支 | 关联问题与范围 | 前置依赖 | 当前状态 |
|---|---|---|---|---|---|
| `FIX-00` | 整改治理及真实集成环境 | `feature/fix-00-integration-governance` | 归档第二轮复审、修 `REAUD-P2-001`、建隔离 Debian 13 KVM 集成环境、固化 `T5`/`T6`/`T8`、建双执行端交接机制 | `57878c3` | **`READY_FOR_REVIEW`** |
| `FIX-01` | 安全信任及权限闭环 | `feature/fix-01-security-trust` | `AUD-P0-001`、`AUD-P1-009`、`AUD-P1-010` | `FIX-00` PASS | `OPEN` |
| `FIX-02` | 核心事务及系统恢复 | `feature/fix-02-transaction-recovery` | `AUD-P1-001`、`AUD-P1-012`、`AUD-FIELD-002` | `FIX-00` PASS | `OPEN` |
| `FIX-03` | 基础网络及 DNS | `feature/fix-03-base-network` | `AUD-P1-002`、`AUD-P1-004`（基础 DNS）、`AUD-FIELD-001`、`AUD-P2-004` | `FIX-02` PASS | `OPEN` |
| `FIX-04` | NexProxy 真实业务闭环 | `feature/fix-04-nexproxy-runtime` | `AUD-P1-003`、`AUD-P1-005`、`AUD-P1-004`（代理 DNS）、`EVID-NP-SINGBOX-L4` | `FIX-01`/`FIX-03` PASS | `OPEN` |
| `FIX-05` | 应用平台及独立交付 | `feature/fix-05-app-delivery` | `AUD-P1-006`、`AUD-P1-007`、`AUD-P1-008`、`AUD-P2-003`、`EVID-APP-01-DOCKERD` | `FIX-01`/`FIX-04` PASS | `OPEN` |
| `FIX-06` | 核心升级及可信发布 | `feature/fix-06-system-upgrade` | `AUD-P1-011`、`AUD-P1-013`、`UPG-REV` 剩余阻断项 | `FIX-02` PASS | `OPEN` |
| `FIX-07` | 剩余工程契约 | `feature/fix-07-contracts` | `AUD-P2-001`、`AUD-P2-002`、OPS-REV 已确认剩余项 | `FIX-01`～`FIX-06` | `OPEN` |
| `FIX-08` | 全系统集成及最终独立复审 | `feature/fix-08-final-integration` | 18 项完整关闭条件、跨模块集成、`D103` 72h 隔离长稳、同基线回归、最终独立复审提交包 | `FIX-01`～`FIX-07` PASS | `OPEN` |

### 7.2 原始 18 项问题 + 现场故障 + 证据偏差剩余关闭追踪总表

| 编号 / 严重度 | 所属批次 | 前置依赖 | 上一轮有效成果（保留） | 第二轮复审结论 | 剩余源码 / 调用链 / 运行态关闭条件 | 所需测试环境 | 状态 | 候选 SHA / 复核 SHA / 复核结论 / `dev` 合并 SHA | 当前证据等级 / 阻断范围 |
|---|---|---|---|---|---|---|---|---|---|
| `AUD-P0-001` / **P0** | `FIX-01` | `FIX-00` | 同暂存 DEB 摘要/dpkg-deb 预检/防 TOCTOU/核心保护 | **FAIL** | 在线/官方以已验签清单统一绑定发布者/来源/能力/包/单元；后端独立核实开发授权；闭合软件中心签名资料传递 | Go `-race` + Debian VM `dpkg` | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | `L3` 子项 / 复审、ISO、发布 |
| `AUD-P1-001` / **P1** | `FIX-02` | `FIX-00` | 普通提交排他、OBJ-08 校验、版本盖章 | **FAIL**（T5 复现） | 持久化代际事务 + 重启续作/补偿统一 SQLite、Linux、`last-good` 与待确认标记；先令 `T5` 通过并注入断电/写满 | Go `-race` + Debian VM + `T5` | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | `L3` 子项 / 复审、ISO、发布 |
| `AUD-P1-002` / **P1** | `FIX-03` | `FIX-02` | 显式 `UNKNOWN` 状态 | **FAIL** | 绑定实际多 PPPoE 实例与双栈族；健康变更联动受控路由执行器；规范路由规则优先级与 PD 归属；断上游保载波实测 | Debian VM 双 WAN/PPPoE 拓扑 | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | 源码/单测 / 复审、ISO、发布 |
| `AUD-P1-003` / **P1** *(特管)* | `FIX-04` | `FIX-03` | 每族探测与 `strict_proxy` 部分 `drop` | **FAIL** | 实装正式 Plan A `netns`/`veth`/`px_in` 生命周期、双栈数据面、故障/暂停联动与 `dom_direct` 优先权；真实 `sing-box` 转发实测 | Debian VM + 真实 `sing-box`/TUN | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | 规则单测 / 复审、ISO、发布 |
| `AUD-P1-004` / **P1** | `FIX-03` + `FIX-04` | `FIX-02` | 双栈 `dom_direct_v6` 与 `nftset` 规则 | **FAIL** | 基础 DNS 逐上游 DoT/切换/按 WAN 出站闭环（`FIX-03`）+ 代理专用 DNS/订阅拉取/每节点解析闭环（`FIX-04`） | Debian VM（受控上游 + 证书失败） | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | 规则单测 / 复审、ISO、发布 |
| `AUD-P1-005` / **P1** | `FIX-04` | `FIX-03` | 协议字段/区域组/Main Pool/统一活动文件 | **FAIL** | 贯通原 Omnia 模板、`x_rule`、规则集、FakeIP/Clash、真实 `sing-box check`/原子切换/回退与真实 Telegram/调度 | Debian VM + 原 Omnia 锁定样本 | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | 模型单测 / 复审、ISO、发布 |
| `AUD-P1-006` / **P1** | `FIX-05` | `FIX-01`, `FIX-04` | `"schema_version": "1.0.0"` 与 `postinst` 雏形 | **FAIL** | 正式签名包与索引（含 Key ID/minisign）、`postinst` 迁移与服务失败显式报错、软件中心双版本实装/迁移/PID/回退 | Debian VM + 软件中心 + 真 DEB | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | 打包单测 / 复审、ISO、发布 |
| `AUD-P1-007` / **P1** | `FIX-05` | `FIX-01` | `.resolved.lock.json` 防漂移与 `.env` 重解析 | **FAIL** | 接入 `PullImageWithOutbound` 与应用运行双栈出口；失败保留旧运行态；真实 `dockerd` 冷缓存/Hairpin/ACL/严格代理故障实测 | Debian VM + 真实 `dockerd` | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | Mock 单测 / 复审、ISO、发布 |
| `AUD-P1-008` / **P1** | `FIX-05` | `FIX-01` | 预备份阻断与共享任务锁 | **FAIL** | 以预备份/真实运行健康/保存结果为提交条件；安装中断与回退完整恢复包/配置/数据/台账 | Debian VM + 真实服务故障注入 | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | `L4-Stage` 夹具 / 复审、ISO、发布 |
| `AUD-P1-009` / **P1** | `FIX-01` | `FIX-00` | 移除核心内嵌、真实 `/auth/me` 与 CSRF、`EvalSymlinks` | **FAIL** | 用可信官方安装记录/文件来源约束 `/app-ui/nexproxy/` 同源挂载与撤销行为；三角色+升级即时生效+第三方独立 Origin/Cookie 实测 | Debian VM + 真实后端 + 浏览器 | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | T4 浏览器夹具 / 复审、ISO、发布 |
| `AUD-P1-010` / **P1** *(特管)* | `FIX-01` | `FIX-00` | 基础 PPPoE 掩码与部分代理 GET 掩码 | **FAIL** | 统一类型投影与 `__CLEAR__` 语义覆盖 API/UDS（含 POST 响应）、错误、审计与诊断导出 | Go `-race` 三角色全端点测试 | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | 辅助单测 / 复审、ISO、发布 |
| `AUD-P1-011` / **P1** | `FIX-06` | `FIX-02` | 回退失败 `StateUnknown`、`statfs`、配置归档 | **FAIL** | 服务端强制实测分卷/inode、前置签名旧包校验、配置归档参与回退、正式产品包与真实控制面/HTTPS/DNS/转发健康与中断恢复 | Debian VM + 正式产品 DEB | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | T3 夹具 / 复审、UPG-REV、ISO、发布 |
| `AUD-P1-012` / **P1** | `FIX-02` | `FIX-00` | 全 LAN 成员登记、坏 `last_good` 拒绝 | **FAIL** | 必需快照清单校验、单一真实 WAN/LAN/VLAN 接口重绑落地、复用修复后的排他试生效与恢复事务 | Debian VM 多网卡改名恢复 | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | 辅助单测 / 复审、ISO、发布 |
| `AUD-P1-013` / **P1** | `FIX-06` | `FIX-02` | 修正工作流版本/输出参数、`dpkg-deb -f` 雏形 | **FAIL**（T8 复现） | 发布工作流仅构建正式基础包（先令 `T8` 通过）并产出正式签名索引与包；安装时强制绑定已验索引、摘要、通道与 Control | CI + Debian VM + `T8` | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | 负向单测 / 复审、UPG-REV、ISO、发布 |
| `AUD-P2-001` / **P2** | `FIX-07` | `FIX-00` | `readSysPartitionTotalBytes` 雏形与半盘单测 | **FAIL** | 物理空闲始终由分区拓扑得出，活跃 swap 不覆盖分区统计，支持多盘/EFI/swap/未挂载/LVM/映射/Overlay 正式 collector 测试 | Debian VM 真实块设备/loop 分区 | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | 模拟单测 / 容量验收（不阻断 ISO） |
| `AUD-P2-002` / **P2** | `FIX-07` | `FIX-01`～`06` | 135 路径一致与部分 401/403/405 用例 | **FAIL** | 在 `api/openapi.yaml` 补齐请求/响应/错误/角色 schema，按方法级条目对正式 handler 逐项自动化验证 | Go `-race` 全路由契约测试 | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | 静态+局部行为 / L3 关闭、发布 |
| `AUD-P2-003` / **P2** | `FIX-05` | `FIX-01`, `FIX-04` | Bash `set -e` 断言修复与 `test_gate_assertions.sh` 通过 | **FAIL** | 与 `AUD-P1-006` 共用真实不同核心版本 NexProxy 制品通过软件中心完成升级、迁移、进程版本/数据/菜单读回与回退 | Debian VM + 软件中心 | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | 门禁自测 PASS / NP-05、发布 |
| `AUD-P2-004` / **P2** | `FIX-03` | `FIX-02` | sysfs 载波与真实 ICMP | **FAIL** | 按所选 WAN 接口/源地址/路由表运行六层检查并区分不可用与未知；双 WAN 单族失效与禁 ICMP 实测 | Debian VM 双 WAN 拓扑 | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | 局部单测 / 诊断关闭（不阻断 ISO） |
| `REAUD-P2-001` / **P2** *(文档证据)* | `FIX-00` | — | 首轮归档原件逐字节完整未改 | **PASS**（Codex 复核 `674cce1` 通过） | 64 位 SHA256 `bf732f3d...f619d1` 已核验吻合，待 `FIX-00` 整体通过合入 `dev` 后关闭 | 本地文档检查 | **`REVIEW_PASSED`** | `674cce1` / `674cce1` / `REVIEW_PASSED` / 待合入 | 文档证据 / 无 ISO 阻断 |
| `AUD-FIELD-001` / **P1** *(现场)* | `FIX-03` + `FIX-08` | `FIX-02` | `bind-dynamic`、`dhcp-authoritative`、显式租约路径 | **NOT VERIFIED**（根因 `UNKNOWN`） | 保留现场根因 `UNKNOWN`；在隔离 VM 真实拓扑完成 DHCP 续租/链路抖动/网桥/崩溃恢复及 `D103` **72h 隔离长稳**；N3710 168h 实机长稳待授权 | Debian VM（72h）+ N3710（168h） | `OPEN` | — / — / `NOT VERIFIED` / — | 根因未知 / 发布阻断 |
| `AUD-FIELD-002` / **P1** *(现场)* | `FIX-02` | `FIX-00` | `T6` 真实 OpenSSH 公钥+密码双认证通过 | **FAIL**（根因 `UNKNOWN`） | 补齐 `ListenLANOnly` 与 LAN/WAN 边界、失败后账号/口令/公钥/服务全回滚、`sudo` 默认关闭与开关及本地控制台保留；真实 systemd 验闭环 | Debian VM + `T6` + N3710 | `OPEN` | — / — / `REVIEW_FAILED`（`57878c3`） / — | `T6` 子项 PASS / 现场关闭与发布阻断 |

### 7.3 四项独立环境证据缺口与两项原始待核实风险现行归属（不计入 18 项产品缺陷，不升级风险等级）

| 编号 / 类型 | 原始定义位置 | 现行负责批次 | 前置依赖 | 当前状态 | 所需环境与关闭/授权门禁 |
|---|---|---|---|---|---|
| `EVID-APP-01-DOCKERD` / 环境证据缺口（P1） | §3 & [第二轮报告 §3](reviews/CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md) | `FIX-05` + `FIX-08` | `FIX-00`、`FIX-01`、`AUD-P1-007` | `OPEN` | 隔离 Debian 13 KVM 真实 `dockerd` 并发直连/代理拉取、双栈 Hairpin、桥网与 ACL 实测（无需等待物理机） |
| `EVID-NP-SINGBOX-L4` / 环境证据缺口（P1） | §3 & [第二轮报告 §3](reviews/CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md) | `FIX-04` + `FIX-08` | `FIX-00`、`FIX-03`、`AUD-P1-003`/`004`/`005` | `OPEN` | 隔离 Debian 13 KVM 真实 `sing-box` 二进制 Plan A 双栈 TUN 转发、防回环与严格代理故障零降级实测（无需等待物理机） |
| `EVID-INST-01/02-FULL` / 环境证据缺口（P1） | §3 & [第二轮报告 §3](reviews/CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md) | `FIX-08` 后独立 RC2 ISO 验收窗口 | `FIX-08` 独立复审 PASS + **用户单独授权构建 RC2 ISO** | `BLOCKED_ENVIRONMENT`（待授权构建 RC2） | 锁定同一正式 RC2 ISO SHA256，完成 UEFI/Legacy 双引导、零网线真离线安装、首次建管、WAN 热插拔、3 次冷启动与装卸峰值 |
| `L5-N3710-01/02` / 物理机证据缺口（P1） | §3 & [第二轮报告 §3](reviews/CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md) | 物理机 L5 验收窗口（J4125 L6 独立窗口） | `EVID-INST-01/02-FULL` PASS + **用户单独物理机擦盘授权** | `BLOCKED_ENVIRONMENT`（待物理机授权） | N3710 真实硬件安装、双栈、真实 PPPoE/IPv6-PD、异常冷启与 `D103` 168h 实机长稳；J4125 L6 沿用同一制品与独立生产窗口 |
| `AUD-RISK-001` / 待核实风险（P2） | §3 & [第二轮报告 §3](reviews/CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md) | `FIX-01`（主）+ `FIX-05` + `FIX-08` | `AUD-P1-009`、`AUD-P1-010` | `OPEN`（风险保留，不升级） | 真实受管包目录切换、第三方独立 Origin/Cookie、各类真实日志与诊断输出脱敏端到端核验 |
| `AUD-RISK-002` / 待核实风险（P2） | §3 & [第二轮报告 §3](reviews/CODEX_INDEPENDENT_REAUDIT_REPORT_2026_12_17.md) | `FIX-03`（主）+ `FIX-05` + `FIX-08`（72h） | `AUD-P1-002`/`004`/`007`、`AUD-FIELD-001` | `OPEN`（风险保留，不升级） | 多 PPPoE/PD、混合 VLAN、光猫路径、Docker 重载、自建 DNS 故障、磁盘日志增长与服务自愈；隔离先验可执行项并在 `D103` 长稳采时序证据 |

> **历史独立复核归档记录**：`FIX-00` 首轮候选 `674cce10e7b8976118b6652b7afc08f656fa3ebe` 复核报告已原样归档于 [CODEX_FIX_00_INDEPENDENT_REVIEW_2026_12_17.md](reviews/CODEX_FIX_00_INDEPENDENT_REVIEW_2026_12_17.md)（SHA256 `0ca3c0d39789a024f481cbd8126b839dc46e6767d2cb121f6b2562716b879a60`，裁决 `REVIEW_FAILED`）；本轮按该报告 §4 完成 8 项定向增量整改并提交新候选供本地 Codex（`D105`）复核。
