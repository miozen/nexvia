# SYS-03：组件管理中心 / SYS-04：Docker 管理 / SYS-05：Debian 软件源及更新 — 定向整改与准入复核

2026-12-29 CST。用户授权针对[前次准入报告](BASE09_TEST8_ACCEPTANCE_2026_12_29.md) §4.2 三项问题整改、真实隔离 Debian 故障注入和恢复、全量回归、提交推送任务分支。固定 test8 原验收及 BASE-D08、BASE-D11、SYS-D01 既定边界继续适用。

## 1. 结论与范围

**专项准入 PASS（READY FOR CANDIDATE LOCK）**。已关闭此前阻断下一统一候选的三个定向问题。此结论允许进入下一固定候选审批；当前还需用户授权锁定洁净源码、构建唯一 DEB/测试 ISO、实际全新安装冒烟，并在同一固定候选执行 `BASE-09：基础系统集成、安装制品及隔离长稳` 72h 和 `BASE-10：N3710 实机测试及长稳` 168h。正式 test8 的隔离 PASS、历史失败与设备授权边界保留。

- 开发基线 `67fbabd`，业务源码基线 `0d263a99cf6d2460292abb3c139f668da098c30a`，本轮整改源码清单 `out/base09/test8-sys-gates/source-final.sha256`（SHA256 `4a1c937d3fedc6e4645016d829f63ddcbb65072128eea5b461bf247566503172`）。固定正式 test8 `cbda1003a38e5f1b581a7aac627460dda2d1a546` 及其 ISO 未变更，正式报告仍为 72 小时 PASS。
- 使用两个新建、无外部网络的 Debian 13.8 KVM 来宾。底盘复制自已关机 `test8-candidate-closure` 开发预检，基础盘 `test8-r05-repro` 只读，测试对象版本 `0.23.0-base09-test8-preflight-closure3`，内核 `6.12.117+deb13-amd64`。将本轮构建的 ctl/API 二进制部署到独立副本并检查 SHA256。真实 API/原生 IPC、APT、systemd、内核和 LAN 客户端数据面均参与验证。本轮是适用的 L4 定向开发复验，下一固定 ISO/DEB 仍待正式制品安装验证。
- Debian 官方签名软件源中的 Docker、CLI、Compose 及依赖由独立下载容器获取。实验 APT 仓使用一次性测试签名密钥，仅在独立来宾受信；测试配置及信任文件已恢复。保留原始下载及仓摘要，未改变正式测试、宿主、生产网络或硬件。

## 2. 实际整改

### 2.1 SYS-03：组件管理中心 — URL 预检出站及安全门禁

- [APT/DEB 操作实现](../../internal/ops/apt_sources.go) 显式枚举 `direct_wan`、`strict_proxy`；拒绝空值、拼错或未知模式；严格代理校验 HTTP(S)/SOCKS5(H) 地址并固定 Transport.Proxy，拒绝代理不可用时自动直连。直接连接忽略环境代理，重定向仍使用同一固定代理。关闭空闲连接。
- 保留 BASE-D08 的 API 和 ctl 双重默认关闭可选组件写操作，新增 URL 安装路由仍拒绝。仅允许预检读取合法元数据和 SHA256。[OpenAPI](../../api/openapi.yaml) 明确拒绝语义及边界，[API 测试](../../cmd/nexvia-api/base_boundary_test.go) 覆盖 URL 安装。
- [IPC](../../internal/ipc/ipc.go) 与 [API 代理](../../cmd/nexvia-api/main.go) 为 APT 源校验、URL 预检与 Docker APT 安装设定对应的 90s/90s/10min 返回时限；原其他动作 15s 不变，Docker 执行与恢复有独立有界上下文。真实延迟预检 18.05s 返回成功，避免旧 IPC 时限造成假失败。两类受管 APT 操作互斥且忙时明确拒绝。

### 2.2 SYS-04：Docker 管理 — 原生安装、隔离及恢复

- [Docker APT 实现](../../internal/ops/docker_apt.go) 使用原生 APT `APT::Update::Error-Mode=any`；明确安装 `docker.io`、`docker-cli`、`docker-compose`。首次来宾实装揭示 Debian 13 的 CLI 独立包，`--no-install-recommends` 仅安装 engine/Compose 时无法通过真实状态校验；该次失败及恢复证据保留，最终实现补齐 CLI 后在另一个全新独立来宾完整重跑。
- 使用 systemd runtime mask 阻止新 Docker service/socket 和未运行的 containerd 在 dpkg postinst 中提前启动；保留已运行的 containerd，拒绝管理员手工 mask 或过渡中的 Docker。持久化 modules-load/sysctl 配置，原生 `modprobe` 后分别写入并回读 IPv4/IPv6 网桥 netfilter 为 0，核实基础路由双栈转发为 1。
- 守护原 `iptables`/`ip6tables` FORWARD 策略，核实系统服务 active、Docker CLI 及 Compose 版本、真实 `docker info`；已运行且健康的重复安装幂等。失败用独立有界恢复上下文停止新增服务、解除本次 runtime mask、恢复启用状态、转发策略、受管文件与原网桥状态，并报告恢复不完整的错误。APT 已下载安装的包与缓存保留供重试，避免盲目卸载依赖或重启原系统。

### 2.3 SYS-05：Debian 软件源及更新 — 验证、发表及恢复

- `SaveManagedAPTSources` 复用原生 APT 与 `store.AtomicWriteFile`。带校验的请求在临时 sourceparts 中加载候选及既有未托管 `.list`/`.sources`，执行 `APT::Update::Error-Mode=any`（任何获取失败均作失败）；禁用索引清理以保留原源可用索引。验证通过后才原子发布受管源，失败时原文件尚未替换。未请求校验的现有接口行为保留。
- APT 工具缺失、原文件读取错误、无效非普通文件、暂存或原子提交失败均报告错误；若原子文件提交已发生而 fsync 失败，按原快照恢复，恢复错误单独报告。源编辑及 Docker 通过共享互斥避免进行中的任务被重叠操作。

## 3. 真实故障注入和恢复验收（最终独立 KVM）

最终来宾 `nexvia-base09-test8-sys-gates-final-runtime`，部署二进制 SHA256：ctl `8b0ad79bb7fb1dd04ee99ca6a4ab36a74d7488c85c1802ed6c6eb0a95dfa181c`、API `f30225bafaeca12adfb6820e975a2fd2641bfd45238ed857174b8f3703d41ad0`，Unix IPC 审查探针 `495b3be439349fe3b1b1463e6f85db195e1bc4223cb9aaa606b1d257081909d0`。实际部署摘要一致，测试二进制非下一正式锁定 DEB。

| 检查与真实故障 | 观测结果 | 裁决 |
|---|---|---|
| API 未知/空模式、空或非法代理、拒绝连接代理 | 5 次 HTTP 400，真实直连目标请求 0 | PASS |
| 严格代理 HTTP 重定向后代理 502 | 2 次代理实际请求，直连目标请求 0；HTTP 400 | PASS |
| 合法直接/严格代理下载，18.05s 延迟返回 | 真实 Debian `tini` DEB 元数据/摘要正确；HTTP 200 | PASS |
| 新增 URL 安装 API、直接 Unix IPC 及未知模式 IPC | API 403/ctl `optional_operation_disabled`；非法模式真实直连请求 0 | PASS |
| 没有原受管源时 bad 仓返回 HTTP 503 | APT exit 100，API 400，受管文件仍不存在 | PASS |
| 签名正确的源校验并发布 | APT 实际拉取 InRelease/Packages，API 200 | PASS |
| 已有良好源后混入 503 坏源 | APT exit 100，API 400；原文件字节/权限及 API 回读一致 | PASS |
| Docker 索引获取故障 | APT exit 100，API 400（1.17s），服务/网桥配置保持原态 | PASS |
| Docker 配置写入故障（独立来宾 /etc/sysctl.d bind mount 只读） | 实际 `read-only file system`，API 400（1.78s），恢复完整 | PASS |
| Docker 实际包下载返回 503 | APT exit 100，API 400（5.38s），恢复原文件/模块/服务 | PASS |
| Docker 实包安装后 systemd unit 故障（ExecStart=/bin/false） | API 400（22.51s）；Docker/socket/containerd inactive/disabled，原网桥值及配置恢复；dpkg --audit 无输出 | PASS |
| 撤销故障后真实重试 | API 200（4.23s）；Docker engine/CLI 26.1.5+dfsg1、Compose 2.26.1-4，daemon active、`docker info` 成功 | PASS |
| 重复安装及 Docker daemon restart | 幂等 API 200（0.21s），重启后真实双栈、DNS 及双网桥值仍正常 | PASS |
| 最终独立来宾计划性整机 reboot | Boot ID 变化；九服务 active，Docker/Compose 真实状态，IPv4/IPv6 sysctl 均 0，FORWARD ACCEPT/ACCEPT；启动收敛后真实双栈和 DNS 恢复 | PASS |

实际故障后成功重试保留原生安装包，无误报成功。Docker engine、CLI、Compose 与 containerd 实包版本在最终关机日志重新读取，所有安装/重试后 `dpkg --audit` 无输出。计划重启初期记录了 IPv4/IPv6 连接尝试失败，实际拓扑完全恢复后才打印 `REBOOT_DOCKER_DUALSTACK_PASS`。

### 3.1 真实数据面与配置一致性

- 独立 LAN 客户端通过真实 DHCP 获租，运营商提供真实 IPv6-PD/RA。最终实验中故障注入、恢复、成功安装及 daemon-only restart 期间持续采样 **85/85 次**，IPv4 `ISP-1`、IPv6 `ISP6-1`、DNS `8.8.4.11` 全部成功（UTC 12:52:39.215 – 12:54:03.904）。约一秒间隔采样，未覆盖采样间瞬时状态，计划整机重启另记。
- 每轮检查最终八项核心服务 active。`get_base_config` 经真实 ctl IPC 获取 SQLite 配置并 canonical JSON 哈希 `55fa0154afea2d0b61a0f1aade8a4e71dc0a32f47eccc9ea541818412e022d97`；`last_good.json` SHA256 `21e692693a992a5206564e75426b512adf1698369e64299e9f3c11dc40a32d07`；实际 `nft -s list chain inet nexvia_base forward_guard` SHA256 `debb678c1feb13bcf4b434724b557d23a66c24f989c8ef7eadf47841b4137a05`。起始、各轮故障恢复、最终安装和 Docker daemon restart 一致。整机计划重启后 last-good 及内核链摘要仍一致。保留原生 IPv4/IPv6 forwarding=1，FORWARD 两族 ACCEPT，Nexvia 自有 nft 规则继续保护转发。
- 固定 test8 容器 `nexvia-base09-test8-uefi-runtime` 只读核验仍 running、RestartCount=0、OOMKilled=false、StartedAt `2026-12-26T11:46:56.49132026Z`。原长稳 JSONL、summary、exit SHA256 与正式报告完全相同。本轮两台测试对象均单独保存并正常关闭，原始日志未删除。

## 4. 全量回归及证据

| 验证 | 结果 |
|---|---|
| 最终源码 `go test -race -count=1 ./...` | exit 0，20 个测试包 PASS、4 个无测试文件入口包，无 race 报告 |
| Web `npm run typecheck && npm run build` | exit 0，Vite 1685 modules，26.21s；既有大 chunk 警告 |
| OpenAPI 双向路径零差集 | PASS，146 / 146，缺失 0、多余 0 |
| RBAC、BASE-D08 API 回归 | PASS，包括 URL 安装 gate；原门禁和 IPC 执行路径复验 |
| 新 Go 定向测试 | PASS，非法模式、不可用代理/重定向实际回环测试及 APT 校验工具缺失原文件保持 |
| 文档检查 | 洁净源码快照 current PASS（30 必需文件、2 历史档、66 ID、420 链接、3 原型）；原仓 baseline PASS（24 blob） |

初次全量 Go 扫描命中本机 out 旧审查 overlay 和 APT 缓存目录权限，保留初次失败日志；重新使用 `git archive` 基线及逐项复制最终修改文件的洁净独立源码快照（文件 SHA256 全部核对）执行真正全量，不排除任何已跟踪 Go 包。现有 Go 1.26.12 镜像、离线非特权容器、只读源码及模块缓存。Web 源文件本轮无修改，直接使用锁定依赖正常构建。

原始证据目录 `out/base09/test8-sys-gates/`，最终实验 `final/`。以 SHA256 记录关键原始文件，可重复读取校验；原始证据及制品只保存在本机。

| 证据 | SHA256 |
|---|---|
| `source-final.sha256` | `4a1c937d3fedc6e4645016d829f63ddcbb65072128eea5b461bf247566503172` |
| `build-final.log` | `21ae0063ed3f3dcc7648ba451e867cbc319f1e9d29192c16f5ce12439f8a0c79` |
| `go-full-final.log` | `ad715ee3fa9042c1e1eddf470e55bb01a711cc60edb1655b77f1aeeaad29a9a9` |
| `web.log` | `473d1cf9220bb5aeeb6f3ccfaadd10f087d1940194678c7f25dbb1a038c72763` |
| `final/real-gates.log` | `97e0aa4960393dd21b61b3ffd3fa7692c3189438b9d0ed978f2687c1cfb25548` |
| `final/forwarding-continuity.log` | `56cdea4b905fcf29995400cc052425a997b75e094a9cf5b4df30a466962d1e59` |
| `final/reboot-recovery.log` | `1a36fdb702129b9b5b26eb703f312d5aaa6f760e3962846b272915bddb79d48c` |
| `final/final-shutdown.log` | `6671699f899c8f6eccfe60b90459c411487018738041f660ab397acf5f4b2d8b` |

其他证据 `apt-download.log`、`apt-download-cli.log`、`apt-repo/SHA256SUMS`、`repo-metadata-v1/`、首次 `real-gates.log`、`docker-retry-diagnosis.log`、`final/preflight.log`、`final/network-baseline.log`、`final/repo-http.log`、`final/proxy-http.log`、`final/final-shutdown.log`、`final/run-gates.py` 及独立 IPC/HTTP 夹具源码。初次镜像工具缺失、overlay backing 文件未挂载、测试夹具 hostname 校验错误和 Docker CLI 缺失都保留原始失败记录；纠正后最终真实复验 PASS。

## 5. 准入结论及接力状态

**下一统一候选专项准入通过（READY FOR CANDIDATE LOCK）**，当前整改的三项阻断已取得真实闭环证据，本轮软件回归通过。保留 BASE-D08 关闭可选组件安装、更新和同源入口；应用部署、独立代理能力、正式制品、物理/生产验收继续按原阶段。仅验收已实施及运行的情况，长稳与物理成熟度保持历史证据口径。

下一步待用户授权锁定下一统一候选并构建 DEB/测试 ISO，随后安装冒烟和同候选双轨。不构建新 ISO，不操作 N3710/J4125，不合入 dev、不切 release。当前任务分支 WIP 代码/验收检查点 `2fc4f4c15e791c614f7fa7876752dd46c80afeb2` 已快进推送，并实际确认远端 HEAD 可获取；`HANDOFF` 记录跨电脑接力状态。原始证据位置及摘要见上。
