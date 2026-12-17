# NexVia — FIX-00 整改治理及真实集成环境独立复核

## 1. 批次与裁决

**批次 FAIL（REVIEW_FAILED）。禁止合并本次候选，返回当前批次进行定向增量整改。** `FIX-01 安全信任及权限闭环`、`FIX-02 核心事务及系统恢复` 的依赖门禁均未通过。

- 复核候选为 `origin/feature/fix-00-integration-governance` 的 `674cce10e7b8976118b6652b7afc08f656fa3ebe`，提交时间 `2026-12-17T19:02:27+08:00`。其唯一直接父提交为 `57878c38e520a263e6f592795124d9de0e1fb757`，即交接起点和两次查询到的 `origin/dev`。候选尚未合入。
- 隔离工作区为 `/workspace/nexvia-fix00-674`。复核前工作树洁净。提交差异共 19 个文件，新增 939 行、删除 32 行。差异涉及治理、测试基建和复现实验。生产 Go、前端、DEB 打包和 Go 依赖声明无改动。
- 使用 [FIX-00 交接材料](FIX_00_REVIEW_HANDOFF_2026_12_17.md)、D104、实施验收契约 §5，以及两轮独立报告和第二轮剩余清单。交接文件第 7 行的提交占位由本轮用户给定的完整 SHA及远端引用独立核实。证据均对应固定候选。原审查编号的复核历史保留。

## 2. 已通过子项及跟踪缺口

| 本批次子项 | 裁决 | 独立证据及剩余边界 |
| --- | --- | --- |
| 原始报告及规划归档 | **PASS** | 首轮和第二轮报告及剩余清单逐个与会话留存原件 `cmp`，退出 0。OPS-UPG 归档摘要匹配，既有归档在基线差异中无变化。 |
| REAUD-P2-001 · P2 · 首轮报告摘要记录 | **PASS** | `docs/reviews/AUD_REV_FINAL_REAUDIT_DOSSIER_2026_12_17.md:4`、`docs/AUD_REV_REMEDIATION_TRACKER.md:5`、`docs/DECISIONS.md:286`、`docs/IMPLEMENTATION_ACCEPTANCE_CONTRACT.md:72` 记录长度和原件边界。候选 SHA 下以独立 SHA256 清单验据，首轮 SHA 实际 64 个字符，修正处吻合。可关闭此文档偏差。 |
| 18 项原始问题与关闭条件 | **PASS** | 当前 tracker §7.2 保留 P0 1、P1 13、P2 4、P3 0，全部 OPEN，已验证子项仍可追溯。摘要矩阵对应原样保存的完整条件，后续问题关闭必须沿用原文。FIX-00 的产品问题完整关闭计数仍为 0/18。 |
| 两项现场故障、四项证据缺口、两项待核实风险 | **CONDITIONAL PASS** | 现场两项在 tracker §7.2 各有归属，根因仍 UNKNOWN，FIELD-001 保留 D103 的 72/168 小时。其余六项保留在 §3（第 74–81 行）及第二轮报告 §3；§7.1 只把 dockerd 和 sing-box 数据面缺口接入明确的新批次。新版 ISO、N3710 L5 和两风险的当前跟踪依赖留在历史归属或缺归属。增加同一 tracker 的现行状态或链接，保留原授权及不升级风险原则。 |
| FIX-00～FIX-08、候选及独立复核门禁 | **PASS** | `docs/AUD_REV_REMEDIATION_TRACKER.md:224–241` 提供九个批次、分支、前置依赖和状态。`docs/IMPLEMENTATION_ACCEPTANCE_CONTRACT.md:66–72` 约束九状态、执行端最高 READY_FOR_REVIEW、同一完整候选 SHA 独立通过后合入。直接依赖 FIX-00 的两个批次保持 OPEN。 |
| T5 · AUD-P1-001 · SQLite/last-good 独立复现 | **CONDITIONAL PASS** | 候选原测试以非 root 实际复现，退出 1。chmod 注入依赖非特权身份，README 未给出身份约束，root 环境可在预期故障之前因无故障而失败。修复身份说明或改用不依赖身份的写入故障。产品关闭条件仍由 FIX-02 承担。 |
| T6 · AUD-FIELD-002 · SSH 独立复现 | **FAIL（交接与可复用脚本）** | 同一批次自验交接记录退出 255，复现 README 却只列双认证 PASS。脚本与 helper 的定位及外部依赖不足以让第二台测试机复跑。T6 独立等价验证与结论见 §3。上轮已通过的独立 Debian 双认证子项继续有效，N3710 现场根因 UNKNOWN。 |
| T8 · AUD-P1-013 · 发布工作流故障独立复现 | **FAIL（交付脚本可复用性）** | 等价复现确认缺少旧二进制的失败；候选脚本有 WSL 私人缓存路径，且要求预先存在 `web/dist/index.html` 却未声明或构建。新克隆可能先因缺 SPA 退出 1。产品发布链的实际失败仍由 FIX-06 承担。 |
| Debian 13 集成环境与隔离 | **FAIL（脚本保证）；NOT VERIFIED（独立 KVM 实测）** | 独立 cloud 测试机缺 KVM/TUN 和专用镜像，执行候选预检返回 BLOCKED_ENVIRONMENT。已确认管理网络 egress 缺少隔离约束，调度与镜像交付另有可复现性缺口。其余真实性分项见 §3、§4。 |

实际核验的 SHA256

| 归档 | SHA256 |
| --- | --- |
| 首轮报告 | `bf732f3d26c38f500fbf0c59aeb607c62e496c5052a961cb7fc323c3d2f619d1` |
| 第二轮报告 | `0ccbaaba9e03170ba73a7e5902d1e62a915497bc88ed9ced826c7a173dcc7438` |
| 第二轮剩余清单 | `bb5a58ed62e39af360cea2af04577ee1860aaa1b8cd8556eb63457be57257018` |
| OPS-UPG 规划 | `2e76471bab845d43b65ce4cb59bc12602c413a0ffbe1e47b357fbbfceb0f9389` |

## 3. 独立验证及证据等级

全部对应本候选。Cloud 宿主 Debian 13.7 x86_64，kernel 6.18.64，Docker 29.9.2 rootless。T5/T6/T8 使用 Go 1.26.12 的 Debian 13.8 容器镜像 `golang@sha256:d4ca7b1da911392371dfaa6475e733b7a6426da36ab8d28ccc7b0899c8191cf9`，候选源目录及既有 Go 依赖缓存只读挂载。T5、T8 禁用容器网络。T6 使用发行版 APT 下载 OpenSSH，SSH 仅在容器回环，没有端口发布。临时镜像数据、SSH 密钥、包和账号置于一次性容器。

| 验证 | 命令、结果 | 证据范围 |
| --- | --- | --- |
| Git 关系、内容与文档 | 两次 `git ls-remote origin refs/heads/dev refs/heads/feature/fix-00-integration-governance` 一致。执行 `git rev-parse HEAD origin/feature/fix-00-integration-governance HEAD^`、`git merge-base --is-ancestor 57878c3 HEAD`、`git diff --check 57878c3 HEAD`，均退出 0。三份报告/清单与原件 `cmp` 退出 0；各 SHA256 见上。 | Git、文档及归档。 |
| 文档和 shell 门禁 | `python3 scripts/check_docs.py --mode all` 退出 0（30 必需文档、2 历史项、24 blob、66 matrix IDs、322 links、3 原型）；`python3 -m unittest discover -s tests -p test_check_docs.py` 10/10；`bash packaging/tests/test_gate_assertions.sh` 退出 0；对六个新增 shell 脚本分别执行 `bash -n` 均退出 0。 | 静态与脚本自测。 |
| T5 的候选原实验 | 非 root 容器中运行 `go test -race -count=1 -v -tags audit_repro ./tests/audit_repro/...`，退出 1。候选 `tests/audit_repro/t5_sqlite_lastgood_test.go:57–86` 实际输出 `persist last_good failed ... permission denied`、`database generation=2 previous=1 pending=true`。 | 真实 SQLite、真实文件写入失败，原问题复现。没有 Linux 路由、独立看门狗或断电联合实测。 |
| T6 的候选 helper 加独立等价夹具 | `go build -tags audit_repro -o /tmp/t6helper ./tests/audit_repro/t6helper` 后执行 `sh /t6-independent.sh`，总退出 0。真实 OpenSSH `1:10.0p1-7+deb13u4`。正式 `ApplyMaintSSH` 成功，`authorized_keys` 为 0600，`sshd -t` 通过，公钥与密码均登录。加入等价的较早 Cloud 配置后，`sshd -T` 报 `passwordauthentication no`，真实密码登录退出 255。 | 真实 OpenSSH 认证子项，候选要求的完整 Debian KVM 入口未运行。 |
| T8 的独立等价实验 | `sh /t8-independent.sh` 退出 1。按发布工作流编译三个静态核心二进制，提供同前端源码的真实 SPA，以 `NEXVIA_BASE_VER=0.23.0-1 NEXVIA_PREBUILT_BIN_DIR=/tmp/bin bash /tmp/nexvia-source/packaging/deb/build_debs.sh /tmp/release` 打包。基础包先写出，随后缺 `bin/nexvia-omnia` 退出；`dpkg-deb -f` 读回 `nexvia-base 0.23.0-1 amd64`。 | 实际编译和 DEB 打包阶段，未做正式制品发布、安装或 ISO 验收。 |
| Debian VM 能力与源镜像 | `bash tests/integration/debian-vm/check_env.sh` 退出 1，`FIX00_ENV_PROBE: BLOCKED_ENVIRONMENT`。缺 `/dev/kvm`、`/dev/net/tun`、`nexvia-iso-qemu:trixie`。对 `init_vm.sh:11` 默认 Debian 镜像 URL 作 HTTPS HEAD，云代理 CONNECT 403，curl 退出 56。未触发启动、磁盘初始化和网络脚本。 | 候选 KVM 来宾的 PID 1 / NIC / TUN / netns/veth / 双栈 / 真 dockerd / 快照全部 **NOT VERIFIED**。执行端 WSL2 冒烟摘要是交接资料，待同 SHA 的独立环境补证。 |

等价夹具及原始运行摘要位于 `/workspace/fix00-evidence`。本轮验证使用暂存的上一轮 Vue 构建产物时，已由 `git diff` 确认候选前端和打包源树一致。实际已知失败维持原状态，继续按原关闭条件检验。

## 4. 定向增量整改及精确关闭条件

| 定位和关联 | 具体缺口与证据 | 最小后续工作及关闭条件 |
| --- | --- | --- |
| FIX-00 环境隔离 · D104；`tests/integration/debian-vm/vm_ctl.sh:35–48`、`smoke_test.sh:25–70` | WAN/LAN 使用回环 multicast，宿主 SSH 发布限制为 127.0.0.1。管理口是具备普通 NAT 出站的 QEMU user net，外层 Docker 使用默认网络，未限制到生产 LAN 的出站。当前 smoke 只数接口并在 guest 内两 namespace 互 ping，对四个接口身份、管理 egress 及隔离不设断言。此为已确认的配置约束缺口，没有对真实生产网络发探测。 | 为测试网单独定义允许的管理/包源路径，隔离其它出站。以合成外部目标做可达与拒绝正反验证，确认四个预期 MAC 的网络拓扑与隔离，保持 SSH 本地、真实双栈、TUN、dockerd 和快照证据。**阻断 FIX-00 合并与直接依赖批次。** |
| FIX-00 跨机环境复用 · D104；`tests/integration/debian-vm/README.md:7–14,29–32`、`check_env.sh:12–32`、`init_vm.sh:11–22,65–71` | 既有 QEMU Docker 镜像只有本地可变标签，仓库无可复现配方或固定分发摘要。来宾 URL 使用 `latest` 搭配固定哈希，滚动后会被拒绝，正确的拒绝不足以让第二台机器取到已验对应版本。预检以设备存在为准，容器内 QEMU 版本检查在 echo 的子命令中可吞退出码。实际 cloud 预检失败并观测默认下载不可达。 | 提供独立审查机器可用的 KVM 环境及确切镜像来源/摘要，或可复现构建和可访问的固定版本来宾来源。预检区分宿主、容器及来宾的实际能力。以空缓存从头执行同候选 SHA 的冒烟，留完整 stdout、环境/镜像摘要、退出码和快照前后标记。**阻断 FIX-00 合并与直接依赖批次。** |
| FIX-00 试验资源生命周期 · D104；`smoke_test.sh:7–23,73–86`、`vm_ctl.sh:10–14,24–33,66–77,92–113` | 默认共享目录、容器名和端口，冒烟起手停默认 VM，初始化删除默认 overlay，无失败清理 trap；stop 对 docker rm 的失败忽略，后续快照只查名字是否运行。跨执行端同宿主有覆写测试状态风险。独立复核使用预检和无生产写入的容器。 | 每次复核使用明确归属的唯一 VM/数据目录/端口和收尾，检查关机退出与快照条件。以两个隔离实例和故障中止的试跑证明互不覆盖、失败可清理、reboot/回退真实可用。**阻断 FIX-00 合并与直接依赖批次。** |
| T5 / AUD-P1-001；`tests/audit_repro/README.md:8–14`、`t5_sqlite_lastgood_test.go:57–86` | 候选在非 root 正确重现问题。运行身份未固定时，同一个退出码可来自不同路径。 | 在 README 和复核命令固定非 root，或使用可控的平台无关写入故障。核查真实错误来自 last_good 持久化，保留 SQLite/last-good 代差和 pending 断言。FIX-02 后应按原要求补三态和断电测试。 |
| T6 / AUD-FIELD-002；`tests/audit_repro/run_t6_ssh_dual_auth.sh:15–22,30–63`、`t6helper/main.go:18–35`、`README.md:13`、`docs/reviews/FIX_00_REVIEW_HANDOFF_2026_12_17.md:38`、`internal/ops/maint_ssh.go:59–65,239–274,293–345` | 主脚本写死 WSL 私人模块缓存及特定镜像。README 标 PASS 与当前 KVM 实际自验 255 需注明不同条件。helper 直接启用，缺少第二轮 T6 中禁用时保存公钥到启用的序列。生产 90 号 drop-in 在有先行禁策略的镜像受覆盖，仍属于 FIELD-002，不给现场根因定性。 | 提供可配置缓存、可信 VM 身份及正常/Cloud 默认两种条件和实际码，保留有效授权、停用保存、两种认证的验证。脚本区分前置准备失败和真实认证失败。后续 FIX-02 继续原要求，包括本地控制台、失败回退、sudo 与 LAN/WAN。**当前阻断实验交付；保留现场和发布门禁。** |
| T8 / AUD-P1-013；`tests/audit_repro/run_t8_core_deb_workflow_repro.sh:14–36`、`packaging/deb/build_debs.sh:98–102,400–409` | 候选未构建或声明必要的 Web SPA，也使用私人模块缓存。本轮等价重跑提供真实 SPA，已确认到达旧 Omnia 报错分支。 | 让脚本从洁净克隆构建或显式接收经基线锁定的 SPA、可配置 Go 依赖，明确校验实际报错阶段并保留原始非零退出值。FIX-06 负责改变生产发包及签名链。**当前阻断实验可复现性；原有升级/ISO/发布关口维持。** |
| FIX-00 跟踪资料；`docs/AUD_REV_REMEDIATION_TRACKER.md:74–81,224–267` | 所有问题、证据缺口及风险原文可追踪。新版 ISO 和 L5 仍只标历史阶段，两风险无明确现行回链接。 | 在同一 tracker 明确现行负责范围、状态及原条件链接。分清正式环境证据与缺陷，保持 ISO 和物理机独立授权。无需提前关闭后续问题。 |

独立结论只适用于此候选完整 SHA。批次等待交付端定向补齐并提交新候选，按 D104 对受影响项重审。业务源码、原始归档、已确认产品决策和分支关系均保留；本轮只在隔离副本新增本报告及工作区临时证据。
