# Nexvia 工程开发与维护规范

版本：DEV v0.07｜2026-12-13｜`IMPLEMENTATION-REV` 工程蓝图收敛、并行 Worktree 规范与三方生命周期对齐（延续 DEV v0.06 规则）
权威依据：PRODUCT_REQUIREMENTS V0.75、UI v0.39、ARCH v0.07（含 §17 附注）、TECH v0.06、IMPLEMENTATION_BLUEPRINT v2.0、IMPLEMENTATION_TRACEABILITY_MATRIX、DECISIONS（POC-D01～D25）。

## 1. 工程边界和目标

同一 Debian Stable amd64 产品支持 N3710 小马 V1（8GB/64GB/4×Realtek 千兆）与 J4125（8GB/16GB/4×Intel i226）。基础 ISO 离线安装即提供自有 Web 管理、DHCP/PPPoE/静态/IPv6、独立基础 DNS/DHCP/安全/路由；所有附加组件默认未安装。产品架构和业务行为以既有确认决策为准。Omnia 原仓只读迁移参考，保持原业务语义，实际迁移时锁定 dev SHA、核心和许可，不能把原 OpenWrt 插件整套安装到 Debian。

正式产品名 Nexvia；GitHub 仓库 `miozen/nexvia`（`main`/`dev` 已初始化，`public` 可见性已由用户确认），WSL 建议路径 `~/projects/nexvia`。G1～G5 PoC 已收口并合入 `dev`（`27e164b`）；在 M1 正式开发授权前不得提前编写业务代码、擦盘或变更生产 J4125。

## 2. 工作环境及目录

| 层级 | 规则 |
|---|---|
| Windows | 用户现有 Windows 11，浏览器及 IDE，WSL2 工具接入；不改变系统网络配置 |
| WSL2 | 优先复用已有发行版，推荐 Ubuntu LTS amd64；唯一开发工作树置于原生 Linux 文件系统，如 ~/projects/nexvia；避免 /mnt/d 双工作树 |
| GitHub | 计划 miozen/nexvia，初期私有建议，可见性待用户确认；SSH 可优先验证既有 443 配置 |
| Debian 构建 | 用实际锁定的 Debian 13 amd64 环境复现系统相关制品；WSL Ubuntu 为开发环境而非目标 ABI 证明；容器/独立 WSL/CI 按阶段选择；**Go 编译与测试优先复用 `golang:1.26-bookworm` Docker 镜像**（搭配宿主机 UID/GID 与可写缓存目录以避免产生 root 属主文件），不要求在 WSL 宿主机额外安装 Go，后续 AI 不得因宿主机无 Go 判定环境不满足 |
| 实机 | N3710 后续隔离实验；J4125 保持生产，正式迁移另行审批 |

拟定仓库结构：

- 根：README.md、AGENTS.md、.gitignore、SHA256SUMS（初始导入校验基线，原样保留）
- docs/：产品、UI、架构、技术、验收、决策、PoC、DEVELOPMENT、CURRENT_PLAN、HANDOFF、LOCAL_ENV_AUDIT 及来源
- docs/prototypes/：历史及最新静态 HTML 原型与相应说明；docs/history/ 保留原始历史产品文档
- poc/：按 PoC stage 保存隔离实验配置、合成 fixture、验证说明；evidence/（或阶段内 evidence）保存脱敏证据
- cmd/、internal/、api/、web/、packaging/：按 [IMPLEMENTATION_BLUEPRINT.md](IMPLEMENTATION_BLUEPRINT.md) §2 与 M1～M5 / OM-1～OM-5 阶段按需创建，不提前建空业务框架
- scripts/、tests/、.github/workflows/：自动化文档检查、单测、契约测试与 CI 流程

基础 DEB 构建同时要求经过 [Debian networkd ACD 回移构建流程](../packaging/deb/systemd-acd/README.md) 生成的 `NEXVIA_NETWORKD_ACD_DIR`；该目录含原生二进制、源码版本、补丁与二进制摘要及版权信息，缺少制品或摘要不匹配时构建失败。独立 release 工作流使用 Debian 编译容器，离线仓库校验对应 systemd 私有 ABI。回移与正式制品采用独立版本及摘要记录；更新失配的官方回退须保留日志并重新验证地址冲突恢复，禁止锁死系统安全更新。

源码、文档、工具锁、脚本及非秘密测试证据进入 Git；数据、日志、编译缓存、测试产物、真实配置及秘密不入库。证据中可匿名化 MAC/IP/账户；不可将真实机场订阅、token、密钥、PPPoE 密码、Cloudflare 凭证和含真实流量的抓包提交。禁止直接控制 Windows/生产机网络。

## 3. Git 与 GitHub

1. 采用**单仓库、模块化架构**：`main` 为稳定基线/发布入口，`dev` 为开发集成分支。按独立技术验证、完整业务模块或开发任务从 `dev` 建立临时分支，命名采用 `poc/*`、`feature/*`、`fix/*`、`release/*`、`hotfix/*`；**不为每个页面或小功能强制创建独立分支，不提前创建全部分支**。在 M1 基础系统架构与 `internal/contract/` 公共集成契约冻结后，Omnia 迁移专项（`OM-1`～`OM-5`，分支 `feature/omnia-*`）支持由不同 AI 在独立分支或 `git worktree` 中与基础系统并行开发，最终统一合入 `dev` 并执行全量集成回归；稳定候选经对应验收后 `dev → main`。多电脑、多 AI 工具接力同一任务时，继续使用同一任务分支。**Git 分支隔离不得替代业务模块的架构隔离**。绝不更改 Omnia 原仓规则。
2. 初始化前核验仓库是否已存在、目标 owner/name、可见性、本地路径、现有状态；未授权不创建、推送、合并或改保护规则。已确认的操作无需重复授权；提交前检查 diff 和秘密。分支保护/CI required checks 以实际账号能力为准；不支持时用人工 PR 和审查纪律，不宣称服务端保护已生效。
3. 不执行未授权的 reset --hard、clean -fd、force push、删除分支/标签、覆盖未提交工作。不把他人未提交内容当自己的改动。合理小提交；提交标题能辨识范围，如 docs: record PoC baseline；阶段 ID 写入任务/提交说明。
4. Git 是同步后的工程事实源。一份已确认的设计文档在 docs 中维护，Library 保存历史/交付而非并行工作树。每次交接记录实际 branch、commit、dirty、remote、push/CI 状态；只有已提交并推送才标跨设备同步可用，另行列真实验收是否完成。
5. SSH 仅使用本地妥善保管的密钥，不复制到 Git；检查 git user.name/email、GitHub 实际认证及 22/443 通道，不输出私钥/令牌。WSL 与 N3710 调试认证分离。GitHub CI 默认不持有家庭 LAN 或生产 SSH 凭证。

## 4. 依赖与构建治理

- 长期技术开发原则（2026-12-18 用户确认）：优先采用成熟、稳定且适合的 Debian/Linux 原生能力和开源组件。NexVia 自研重点是统一管理界面、配置模型、策略编排、组件适配与可靠性保障。底层网络协议、服务管理、软件包管理、DNS 引擎等应充分使用现有成熟实现。
- 每项开发任务按实际需要核对现有组件能力、自研功能重复、资源重复管理、配置或调用及轻量适配的可行性、不必要的组件依赖与过度工程化。优先选择简单、稳定、可维护的方式，确需自研时记录明确产品需求依据。保留已稳定工作的组件和已确认核心架构，检查限定在当前任务范围内，不另设整改阶段或开展全项目扫描。

- 逐页面配置完善原则（2026-12-28 用户确认）：以现行 PRODUCT_REQUIREMENTS、FEATURE_MAP、UI_SPECIFICATION、ARCHITECTURE、DECISIONS 及 IMPLEMENTATION_ACCEPTANCE_CONTRACT 确定产品功能范围。定向参考本地爱快帮助文档的字段、设置、运行状态及操作流程，完善 NexVia 已确认功能的配置模型、校验、显示、实际执行和状态回读。爱快独有或超出权威文档的能力仅登记为不适用或延期；确需扩展范围时提交用户确认。每轮限定已授权页面，保留有效实现和资源所有权，补齐必要的软件闭环及真实回归后汇报，等待下一页面授权。

技术栈已基于 G1～G5 PoC 实证于 [IMPLEMENTATION_BLUEPRINT.md](IMPLEMENTATION_BLUEPRINT.md) §1 冻结：遵循 **Debian Stable 官方软件源优先原则**（含 Debian 13 官方 `Node.js 20.19.2+dfsg-1+deb13u3`，不做额外专项升级 PoC），Go 1.27.5 静态无 cgo 二进制与 `modernc.org/sqlite`/`age` 均锁 `go.mod`/`go.sum` 与 SPDX 许可；**Nexvia、Omnia、`sing-box`（稳定版推荐/测试版、在线官方/ISO 离线快照）三方独立管理版本生命周期、兼容预检与回退**；`nexvia-omnia.deb` 随 ISO 本地组件仓提供但默认不装，安装/更新后自动清理缓存以守住 J4125 16GB 磁盘余量。

构建可重复、目标架构明确；实际制品含 commit/dirty标识、构建环境、依赖清单、hash。临时开发允许 dirty build，正式阶段证据与 Release 必须来自固定洁净提交。从 WSL 调试程序不意味着正式 Debian 包可在目标运行；核实 ABI/cgo/系统依赖。产品安装包、Debian APT 更新、可选组件版本及 Docker 镜像独立生命周期。

## 5. 测试和 CI 分层

| 层级 | 运行环境 | 判定 |
|---|---|---|
| 文档/静态 | WSL/CI | 文档引用、格式、配置校验、代码静态检查（按已实现内容增量） |
| 单测/组件契约 | WSL/CI | 纯逻辑、API/schema、UI 状态、配置生成、数据库、安全边界；不假称真实转发 |
| Debian 构建兼容 | 固定目标构建环境 | 依赖/包、构建、启动及有限集成，不能证明物理网口/真实 PD |
| 实机网络 | 隔离 N3710 | T ID 对应 IPv4/IPv6、实际线路、报文/规则、故障与恢复证据 |
| 双设备交付 | N3710、J4125（授权窗口） | 实机兼容和容量/性能、离线 ISO、升级回退、安全和长稳 |

PoC 对应 TECH §12.5：G1 10、G2 12、G3 14、G4 15、G5 15，总66项，目前均未执行。66 项按 `docs/POC_VALIDATION_MATRIX.md` 分级为 `W`（WSL2 隔离命名空间/单测）、`V`（标准 Debian 虚拟机）、`H`（物理机 N3710/J4125）与 `P`（真实宽带/生产等效）：WSL 优先开展适用局部验证（使用 `unshare -Ur`/`unshare -n` 等完全隔离环境，不改动宿主路由/防火墙/DNS/转发参数），标准 Debian VM 按需引入，N3710 不再阻塞全部本地前置验证但仍保留为后续实验与生产目标，J4125 保持生产不变；**模拟环境通过不等于物理机或生产验收通过**。CI 按实际阶段逐步增加 job；PoC-00B / PoC-00B-R 最小文档与基线完整性检查（`scripts/check_docs.py`、`tests/test_check_docs.py`、`.github/workflows/docs-check.yml`）将初始导入提交 `1c896eb` 的 `SHA256SUMS` 历史溯源校验与现行文档日常检查分离，不冒充业务测试。无测试脚本时不得打印伪造 PASS，不因环境限制删除测试。失败、部分通过、阻塞、未执行分别记录；只有适用场景真实证据完整才通过。CI artifacts 临时保留，正式 Release 按完整准入发布，所有发布物清单可验证。

**正式产品强制功能验收契约（`ENG-D01` / `ENG-D02`，强制）**：任何正式产品整改或研发阶段（`PRF-01`～`PRF-REV`）申报完成前，必须严格遵守 [IMPLEMENTATION_ACCEPTANCE_CONTRACT.md](IMPLEMENTATION_ACCEPTANCE_CONTRACT.md) 六级成熟度分级（L1 已建立功能骨架、L2 部分实现、L3 软件功能闭环、L4 标准 Debian 集成验证通过、L5 正式物理机验收通过、L6 生产验收通过），同步更新 [PRF_REMEDIATION_PLAN.md](PRF_REMEDIATION_PLAN.md) 与 [IMPL_REV_AUDIT.md](IMPL_REV_AUDIT.md)；**严禁通过字符串存在、配置保存成功、模拟响应、硬编码样例、辅助函数单测、历史 PoC 证据、失效的 Bash `! cmd` 断言或 CI 绿灯代替真实产品功能验收**；高风险操作须具备真实失败注入、恢复及三方状态一致性（Linux/SQLite/`last-good`）验证。

## 6. 联动部署与恢复

详见 POC_PLAN §14。WSL 工作树→构建→候选 hash→SSH/SCP→N3710 staging→预检/检查有效恢复点→受控部署/最小服务重载→验证→脱敏证据回传→修复/重测。正常迭代无需每次 push/release/reinstall。正式验收 clean SHA/hash 固定并记录。后续按需建立预检、deploy、status、logs、test、rollback、package、build-iso 工具（不在本轮实现）。最小权限/固定动作，不给 Web 或一般 AI/CI 任意 root shell/Docker socket。实验操作与生产明确隔离；独立管理口/路由、控制台、回退保障管理可达，既定120秒独立网络回退须实测，不是 SSH 自身功能。禁止全局清规则或关闭安全来让测试通过。

网络测试端独立以 N3710 为网关；开发电脑仍以爱快联网。僵死/重启/断电/错误配置仅在隔离实验和救援就绪后操作；J4125 正式验收另行明确维护/回退窗口。生产转正必须使用正式候选制品与干净配置，清掉临时实验管理权限、测试凭据、规则和模拟网段。

## 7. 版本、发布、备份

采用三段式产品版本（具体正式起始版本待发布计划）及独立的实验 stage/build SHA。产品版本不等同文档 V0.75 或 Omnia 版本；预发行版本按实际需要标明，不自动 bump 或创建稳定标签。版本发布前确定范围、兼容版本、迁移/数据格式、已验证回退路径、已知限制、签名校验、更新说明。基础 ISO 自带离线依赖，不默认装可选组件；发布前实测两种生产硬件及 J4125 16GB 升级峰值/可用空间。备份含程序和匹配配置恢复点，系统与组件各自负责，按 SYS-08 协调；不自动升级/重启生产。发布和部署授权分开，不以 PR/CI 成功等于发布或已安装。

## 8. 每轮六部分汇报及多电脑/多AI接力（必执行）

### 8.1 固定六部分

每一轮实质性工程工作（包括文档、PoC、测试、修复、构建、发布）完成后按以下顺序汇报，不因任务小而缺项；无内容写“无”“未执行”或“待验收”及原因，摘要优先，不重复旧成果。聊天汇报不是工程唯一记录。

1. **目标与范围**：本轮任务/阶段 ID 与**完整中文任务名称**、约束、实际接受的目标，不扩大范围（所有汇报、规划与下一步选项中，提及任何任务或阶段时均须同时写明任务代号与完整中文任务名称，不得仅写代号）。
2. **实际变更**：实际完成的文件、模块、配置及行为，区分计划、实施和已验证；未完成明确列出。
3. **测试与验证结果**：实际命令或 case ID、环境/制品关联、通过/失败/阻塞/未执行、关键证据与日志位置；有适用测试时记录数量，禁止虚报。
4. **风险、遗留及待确认事项**：未关闭风险、影响、回退和阻塞；明确实质性需用户决定与普通可继续任务。
5. **文档、Git 与同步状态**：更新的权威文档、branch、实际 commit、工作树 clean/dirty、remote 同步/CI 状态、是否已 push；明确“跨电脑接力就绪：是/否”和原因。无仓库时写未初始化；不把本地提交等同远程同步。
6. **下一步与人工验收**：明确唯一下一阶段/任务、前置条件、可操作的人工验收、预期与通过依据；不重复确认已经确认的需求。

在 docs/CURRENT_PLAN.md 持续维护阶段任务与完成/待办；docs/HANDOFF.md 记录最新可复现接力点（当前阶段、实际完成及剩余、相关证据、最后验证、目标 branch/已知基线、下一步、阻塞）。DECISIONS 仅新增有依据的实质设计决策，ARCH/TECH/TECHNICAL_VALIDATION/POC_PLAN/DEVELOPMENT/AGENTS 等现行文档按实际进展和工程规范持续维护。原始导入包清单 `SHA256SUMS`（对应初始导入提交 `1c896eb`）及 `docs/history/*` 历史归档保持原样、不因日常文档更新重新生成；两者校验逻辑在 `scripts/check_docs.py` 中明确分离。聊天明细不塞入文档；普通开发主机盘点不归档；正式测试复现信息按 §5 保存。每轮在汇报前检查真实 Git/测试状态。

### 8.2 多电脑及不同 AI 的统一接力协议

GitHub 同一仓库、实际远程分支和已同步的 Git 提交是共享工程事实源；每台电脑可以使用不同 Linux 用户、项目路径、工具安装位置及受支持依赖，但项目工具链及 lockfile 一致。不另建平行源码副本、不复制 .git 或私钥，不用聊天历史作为唯一交接记录。Windows/WSL 路径以当前机为准，~/projects/nexvia 是建议而非硬编码。GitHub SSH 优先已配置 22/443，保持主机密钥校验；每台电脑自己的密钥/认证本地保管。

- 初次接力：在 WSL Git clone 已存在的 Nexvia 仓库，切换到实际接力分支（通常 dev）；核对 origin 与 owner/name、远程状态及最新提交。只有工作树干净且分支明确时才能 fast-forward 同步；用 git fetch、git status --short --branch、git log、git diff 等检查。不能直接覆盖本地未提交变化。
- 会话开始：先读 AGENTS、CURRENT_PLAN、HANDOFF、DECISIONS、DEVELOPMENT 及本轮任务相关权威文档；核对 branch/HEAD、remote、worktree/index、远程 ahead/behind、最近提交与接力点。接力文档与实际 Git 冲突时，以核实的 Git/证据为准并先解决矛盾；无明确授权不强制 reset、clean、stash 后丢弃、rebase、force push，不切换至错误仓库或修改其他项目。
- 本轮实施：延续已有成果及未提交工作，按已确认目标小步处理；依实际 stage 安装/锁定必要依赖，选择对应测试环境。不要凭另一台机的工具版本或历史记录判定当前环境，不因切机而重复做已验证工作，必要复测明确原因。
- 会话结束：先跑适用测试并审查 diff/秘密；更新 CURRENT_PLAN、HANDOFF 及必要决策/规格。按用户已授权的 Git 操作提交/推送到正确分支（授权范围内不重复请示），复核远程实际同步、工作树及 CI 状态；CI 未完成不得写通过。接力记录不能假称不存在的 commit 或把文档自身提交 SHA 写成递归自引用，以包含接力文档的实际远程 HEAD 和阶段报告为最终判据。
- **阶段性接力检查点机制**：在多子任务或长周期阶段中，独立子任务完成后应及时建立小粒度 Git 提交，不要求等待整个阶段全部完成才保存工程进度；未完成阶段验收的中间代码须明确以 `wip(...)` 标记提交，并在提交信息与 `docs/HANDOFF.md` 中据实记录已完成项、未完成事项及当前已跑/未跑测试状态；未完成验收的 WIP 提交严禁提前合入 `dev`，正式合入 `dev` 仍必须满足既有全部验收门禁。
- **跨电脑接力就绪门槛**：应交接的代码、配置、非秘密证据和最新文档均已提交并推送，而且在正确远程分支可取得，当前工作树无未说明的未跟踪/未提交文件；记录最后已知验证/CI 状态、阻塞和下一步。不能推送、仍有只在本地的工作/证据或有冲突时报告“否”，保留原机工作并说明缺口。无需为了标记就绪伪造通过的测试；接力就绪与产品允许发布是不同状态。
- 新电脑接手前确认分支和远程提交，检查本地脏工作树；干净且仅落后时按 fast-forward 同步。然后重新核查实际环境及项目工具锁，继续 HANDOFF 的下一步；不要重新初始化仓库。只有用户授权才采用额外合并/变基或其他冲突处置。
- 不在两台电脑同时修改同一工作树状态或抢占同一实验机的网络操作；并行工作需明确独立分支/范围及合并规则。未同步的本地实验制品、真实凭据及敏感日志不入库，按安全方式另行处理。

不得因 AI 工具、会话或电脑更换而擅改已确认业务、架构、权限及回退规则。产品变更、破坏性操作、超出授权的远程写入才请用户决定；普通可逆工程细节自行处理。

## 9. 工程环境准入及记录原则

换机或新增开发机按 LOCAL_ENV_AUDIT.md 执行只读审查，核查 WSL/Linux、资源、Git/SSH 及所需工具是否满足当前阶段；不在非真实本地环境冒充开发机。仓库可见性仍待用户最终确认；PoC-00B / PoC-00B-R 已完成仓库初始化、基线分离校验与最小 CI，PoC-00C-W 已完成 WSL2 实验能力探测、66 项 `W/V/H/P` 环境分级与首批 `poc/g1-network` 验证规划；标准 Debian VM（`PoC-00C-V`）按需引入，N3710 实机（`PoC-00C-H`）待明确授权后开展。当前没有开始实机或生产代码开发。规范来源与历史见 POC_PLAN、POC_VALIDATION_MATRIX、TECH、DECISIONS。


工程环境文档以要求和可复现配置为准，不归档个人开发电脑的临时检查输出、具体机器型号、个人邮箱、系统补丁或已有工具版本。换机时依据同一要求再次检查，缺失依赖在实际需要时补充，不先安装所有候选技术。WSL 虚拟盘标称容量不等于 Windows 实体磁盘剩余空间，构建大制品前检查真实空间。项目级依赖锁、编译/发布版本、正式 PoC 与生产验收的必要环境和证据另按 §4–7 记录，不能因精简环境盘点而删除复现所需信息。当前 PoC-00C-W 已完成环境探测与验证分级，后续依阶段更新 CURRENT_PLAN/HANDOFF。
