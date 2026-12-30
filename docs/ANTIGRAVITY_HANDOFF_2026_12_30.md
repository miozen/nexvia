# Nexvia 开发任务接续（Codex → Antigravity，2026-12-30）

以下为可直接交给 Antigravity 的执行提示词。

## 一、恢复上下文

请接手 Nexvia 当前开发任务。test9 的隔离虚拟机 72 小时与 N3710 实机 168 小时长稳由独立脚本持续监测，开发工作不需要等待监测结束。

- 本地项目：`/home/miozen/projects/nexvia`
- GitHub 仓库：`miozen/nexvia`
- 当前任务分支：`feature/base-09-system-integration`
- 本轮交接前已核实的远端基线：`bf2075ee6ef1a1be99c0b003ab69d5614fcc28b1`。请读取包含本提示词的最新远端分支 HEAD，核对干净工作树及远程状态后按需快进。
- 保留本地未跟踪的 `docs/ikuaiOS 4.0.zip:Zone.Identifier`。

首先完整阅读 `AGENTS.md`、`docs/CURRENT_PLAN.md`、`docs/HANDOFF.md`、`docs/DECISIONS.md`、`docs/DEVELOPMENT.md`、`docs/POC_PLAN.md`、`docs/PRODUCT_REQUIREMENTS.md`、`docs/ARCHITECTURE.md`、`docs/TECHNICAL_SELECTION.md`、任务相关 UI、FEATURE_MAP、AT/TV 验收资料及 `docs/IMPLEMENTATION_ACCEPTANCE_CONTRACT.md`。核实 `git branch --show-current`、`git status --short --branch`、`git log -5 --oneline`、`git diff --stat`、`git diff --cached --stat`。

关键现场报告为 `docs/reviews/BASE09_TEST9_CANDIDATE_2026_12_29.md` §6、§7；另参考 `docs/reviews/SYS_D01_CANDIDATE_GATE_REMEDIATION_2026_12_29.md`。

## 二、保护固定 test9 长稳对象

固定源码 `e051e8feeb8c92e90f9d926c617e32daba94b80d`，基础 DEB 版本 `0.23.0-base09-test9`，测试 ISO `out/base09/test9/nexvia-base-0.23.0-base09-test9-amd64.iso`，SHA256 `dbe28e2a477eb5e31584bf82446fd05cb42b0da2aa81cfa8828bd201851e5c0b`。

| 长稳任务 | 起算北京时间 | 最早满时长 |
|---|---|---|
| BASE-09：基础系统集成、安装制品及隔离长稳 | 2026-12-30 00:10:50.683 | 2027-01-02 00:10:50.683 |
| BASE-10：N3710 实机测试及长稳（内侧） | 2026-12-30 12:28:19 | 2027-01-06 12:28:19 |
| BASE-10：N3710 实机测试及长稳（Windows 外侧） | 2026-12-30 12:28:36.711 | 2027-01-06 12:28:36.711 |

固定 test9 两轨均 RUNNING。虚拟机容器 `nexvia-base09-test9-uefi-runtime`、Windows 保活 PID 12660；实机内侧 `nexvia-n3710-longstable.service`，Windows 外侧 PID 5344。17:43 CST 再核查均运行。完整的 17:15 CST 只读证据在 `out/base09/test9-readonly-check-20261230-1713/`。原始证据路径见 HANDOFF 及候选报告。

现场限制与人工变更：N3710 的 WAN IPv6 可用，用户确认按无 LAN IPv6-PD 的现有拓扑继续长稳，完整 LAN IPv6 验收未覆盖；12:38 手动新增 AliDNS 造成 DNS 进程变化，保留事件和原始退出值；用户随后安装 Docker，原始运行记录继续保留。现阶段尚未复现 test8 的长时间 DNS 失败或 IPv4 断流；存在零星上游探测超时和两次 WAN IPv6 单采样失败，原因待证。

所有修复和测试在独立开发预检环境实施；不停止、重启、升级、重装、接管或改变上述正式监测、固定制品、虚拟机、N3710 或 Windows 网络配置。保留 test8 容器、报告及完整原始证据。禁止把后续修复结果计入 test9 已运行时长。

## 三、优先实施现场问题整改

按实际复现和现有产品契约执行定向代码修复、真实隔离 Debian 集成回归；若证据显示是既定产品限制，则完善真实状态展示与交互提示，并报告尚需用户决定的边界。

1. `SYS-09：管理账号及安全` / `BASE-08：SSH、本地维护、备份及恢复`。维护账号配置成功但保存维护访问策略提示「系统控制服务暂不可用」。复现实际 Web/API/Unix IPC、提交与生效、状态回读和失败回退；检查账号权限、返回错误及后端真实处理结果的一致性。验证成功/拒绝/回退、实际 SSH 登录及禁止未授权入口。
2. `SYS-03：组件管理中心` / `SYS-04：Docker 管理`。Docker 管理安装后，公共能力状态显示已安装运行，但组件列表仍显示未安装、未运行。核对真实 dpkg 包、Docker daemon、服务状态、两页 API 和前端数据来源，修复状态一致性，覆盖未安装、安装、停止、恢复和失败回退，避免破坏普通转发和防火墙隔离。
3. `SYS-03：组件管理中心`。Compose 检查提示「当前账号权限不足」。核实真实账号角色、HTTP、控制端 IPC 与 BASE-D08 拒绝路径。区分预期基础版门禁与错误权限提示，完善正确的交互、角色授权及实际检查。BASE-D08 仍有效，禁止直接移除服务端门禁，禁止绕过风险确认、严格出站或权限校验；若完整隔离验证表明某入口满足恢复条件，提交证据及正式开放建议供用户确认。
4. `SYS-03：组件管理中心`。在线/离线安装**暂未测试**，此前无失败证据，原因是用户尚未确定测试应用。选定可追溯、无特权依赖、适合隔离验证的最小 Debian 测试制品，执行业务接口元数据解析、风险确认、真实安装/卸载、幂等、失败回退、错误架构/摘要校验、在线出站与可选操作门禁测试；允许在独立验证夹具中验证完整生命周期，正式基础版门禁保持现有边界。
5. `SYS-03：组件管理中心`。预制模板缺 PaoPaoDNS 和 Sub-Store，检查并按既有产品需求完善可用模板、可信来源、版本/摘要记录、端口与网络隔离、出站及可选组件生命周期。核验真实 Compose 配置、启动、停止、失败和恢复；基础软路由不依赖可选组件，不默认安装。
6. `SYS-03：组件管理中心` / `SYS-04：Docker 管理`。应用目录的公共能力和已安装状态提示布局，按用户建议将已安装应用状态列表统一布置于目录下方；沿 SYS-D01/UI-STD-01 规范验证真实浏览器交互、状态和各宽度布局。
7. `NET-02：外网设置` / `BASE-03：WAN、PPPoE、IPv6-PD、实际路由切换`。光猫管理地址输入 `192.168.1.1` 后保存与试生效均失败，原始错误 `invalid WAN modem_mgmt_cidr "192.168.1.1": netip.ParsePrefix("192.168.1.1"): no '/'`。核对单 IP 与 CIDR 输入契约和现有管理授权，处理前后端一致校验、正常提交、试生效、冲突/非法输入拒绝、真实光猫管理访问、回退和隔离，禁止额外开放公网管理或绕过 TUN/ACL 规则。

同时核对上述范围尚欠的真实功能闭环、用户操作及故障恢复，及时修复实际发现且属于已确认设计的缺陷。继续推进同阶段已授权任务，保留明确的验收缺口。对 DNS 短暂异常可以使用独立环境做定向复现、合理故障注入及恢复检查；不要凭上游健康检查超时判断客户端实际断流，也不要为迁就无 PD 拓扑增加 NAT66、NDP Proxy 或自动降级。下一阶段 NexProxy 迁移可以先梳理既有契约、依赖及独立测试准备，跨阶段业务实施和架构选择需用户明确授权。

## 四、验证及收口

- 使用真实标准 Debian 独立环境、实际 Web/API/控制端 IPC 和网络数据面验证，必要时注入真实失败、恢复并核对配置、持久化和运行态一致性。合理复用 Debian/Linux 原生能力。
- 执行全量 `go test -race ./...`，`cd web && npm run typecheck && npm run build`，OpenAPI 实际路由双向零差集及 BASE-D08 正负向门禁自审。保存原始输出、版本、SHA256 及真实验证结果，遵循 ENG-D01/ENG-D02 六级功能成熟度契约，不虚报实机 PASS。
- 每项完成后检查 diff，更新 `docs/CURRENT_PLAN.md`、`docs/HANDOFF.md` 及必要决策和实施验收追溯文档。按授权提交/推送当前任务分支并核实远端；未完成验收的检查点标记 WIP。不要提交真实凭据、私钥、敏感配置或日志。
- 暂不构建正式新 ISO，不替换 test9，不操作 N3710/J4125，不合入 dev、不切 release 分支，不提前裁决双轨 PASS。新的独立开发预检 DEB/VM 可用于真实隔离验证。
- 输出下一统一候选准入评估并汇报已完成事项、未覆盖项和后续阶段建议。严格按 AGENTS.md 的六部分格式汇报（目标与范围、实际变更、测试验证、风险/遗留、文档/Git、下一步/人工验收），阶段及任务必须同时标注代号与完整中文名称。下一正式候选、实机安装升级、合入 dev 及跨阶段开发等待用户确认。
