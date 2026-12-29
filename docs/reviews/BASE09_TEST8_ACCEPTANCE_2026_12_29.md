# BASE-09：基础系统集成、安装制品及隔离长稳 — test8 验收及下一候选准入自审

日期：2026-12-29（CST）。用户已确认固定 test8 虚拟机 72 小时长稳 PASS，授权正式归档、项目文档更新及当前任务分支全量回归与门禁自审。依据 D103、BASE-D07、BASE-D08、BASE-D11、SYS-D01 执行。

## 1. 目标及候选区分

| 项目 | 固定正式 test8 | 本轮软件回归基线 |
|---|---|---|
| 源码 | `cbda1003a38e5f1b581a7aac627460dda2d1a546` | `0d263a99cf6d2460292abb3c139f668da098c30a` |
| 版本 | `0.23.0-base09-test8` | `feature/base-09-system-integration` 开发检查点 |
| 结论 | **隔离 72h PASS（用户已确认）** | **NOT READY：下一统一候选准入暂缓** |

- 固定 ISO `out/base09/test8/nexvia-base-0.23.0-base09-test8-amd64.iso` SHA256 `59f8e469d9d08c84287886220fb3ac3eacfdc58b09eaefa6fc2616527dc3b181`。
- 固定 DEB `out/base09/test8/release-clean/nexvia-base_0.23.0-base09-test8_amd64.deb` SHA256 `eb3e6241e6087d371cbae93e911e04fc4a75a55b1444efd51e0f0e08c231be22`。本轮重新读取两份制品并计算摘要，均与原清单一致。
- 两个源码检查点之间有 95 个文件变更（包括 DNS、networkd、网络与系统管理及页面整改）；固定 test8 证据仅适用于其制品。保留 test5 FAIL、test7 隔离 PASS 与实机失败历史。

## 2. 正式隔离长稳裁决

- 测试开始 2026-12-26 19:51:28 CST，结束 2026-12-29 19:51:56 CST。观察脚本退出码 `0`，自动 summary 与 JSONL 最后一条完整相等，人工全量复核与用户裁决均为 PASS。
- 墙钟 259228.50s，宿主单调时钟 267282.87s，来宾 uptime 差 259228.33s；正常样本首末 uptime 差 259227.93s、墙钟差 259227.94s。全部超过 259200s，三种时钟口径分别满足门限。宿主单调时钟较墙钟快约 8054s，不能单独依赖其起算完成；墙钟和来宾差值独立达标，采样的三个时间序列严格递增。
- 共 4463 条有效 JSON 记录（4432 正常、3 `fault_start`、14 `fault_attempt`、6 `fault_converged`、3 `fault_counters`、3 `fault_complete`、1 start、1 end）。全体正常样本 Boot ID `05bc8a5f-a60e-41ea-a5dc-9177f5727ad4`，八项核心服务均 active，IPv4/IPv6/DNS 分别为 `ISP-1`/`ISP6-1`/`8.8.4.11`。无 sample_failure、clock_gap、fault_failure、interrupted，15 次客户端租约文件更新时间变化。
- 独立提供端 DNS 日志对正式观察时段的唯一测量查询计数为主 4435、备 3，对应 4432 正常样本、3 回切、3 故障切换。四个 HTTP sink 有真实 IPv4/IPv6 200 响应及各自运营商源地址。
- 最长单调采样间隔 159.02s、墙钟 155.44s，均在计划注入时段；除三处计划注入外其他间隔最大 65.26s。采样只能判定采样点和被主动探测的收敛区间，无法排除分钟间隔中的瞬时失联。
- 2026-12-29 在验收归档期间只读查询容器 `nexvia-base09-test8-uefi-runtime`，状态 running，StartedAt `2026-12-26T11:46:56.49132026Z`、RestartCount 0、OOMKilled false。保留容器、虚拟盘和所有原始测试资料。

### 2.1 三轮真实故障注入

| 注入计划（单调时钟） | 注入时刻（CST） | 主转备 / 门限 120s | 备回主 / 门限 180s | nft 实际丢包 IPv4 / ICMPv6 / UDP53 | 结论 |
|---|---|---:|---:|---|---|
| 6h | 12-27 01:52:10 | 28.24s | 66.86s | 22 / 6 / 10 | PASS |
| 30h | 12-28 01:36:16 | 28.70s | 69.98s | 24 / 6 / 9 | PASS |
| 54h | 12-29 00:42:47 | 21.85s | 70.01s | 20 / 5 / 7 | PASS |

在隔离 ISP-1 的 nft input 链对目标 IPv4/IPv6、ICMPv6 echo-request、TCP/UDP 53 实际施加 drop，切换收敛后删除规则并回切。IPv6 固定目标及 TCP53 drop 计数均为 0，ICMPv6 和 UDP53 计数非零，证明相应故障确实施加；不据此声称覆盖了 TCP53 或完整 IPv6 blackhole。三轮均取得 ISP-2、ISP6-2 与 DNS ISP-2，再恢复 ISP-1、ISP6-1 与 DNS ISP-1。14 次预期探测失败包括 11 次切换 IPv4 curl 超时和 3 次回切 IPv6 curl 连接失败，全部在收敛时限内恢复。

### 2.2 资源检查

| 指标 | 首次 | 末次 | 极值 |
|---|---:|---:|---:|
| MemAvailable (KiB) | 1598456 | 1599992 | min 1571076 / max 1627868 |
| /var 所在文件系统已用 (KiB) | 883664 | 904464 | max 904464 |
| 磁盘使用率 | 6% | 6% | 6% |
| Journal | 16M | 35.9M | 35.9M |

CPU 平均忙碌率 3.63%。持久 journal 配置 `SystemMaxUse=256M`，72 小时内资源未见异常增长；此数据只覆盖报告期间。

### 2.3 原始证据路径和摘要

本机独立证据目录 `out/base09/test8-uefi/`，原始证据及虚拟盘保留本机。以下 SHA256 可用于核验文件完整性。

| 文件 | SHA256 |
|---|---|
| `longstable.jsonl` | `3b5797d8933efc61116de308db0c19fbe214f0b51460ea18cef14e73763e346a` |
| `longstable-summary.json` | `3a9ad18d5a9d2363d03d7c3789cc7cd2ca0d70c46fbed55fb35b12179bb710a8` |
| `longstable.exit` | `9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa` |
| `vm-observe.py` | `8aafb1094669d528e43589de7afeeadb19cd2e8c29d7c34f4b2076601d01524d` |

辅助记录 `provider{1,2}.log`、`sink{1,2}.log`、`sink6-{1,2}.log`、`formal-start-check.log`、`versions-and-baseline.log`、`keeper-launch.log`；制品清单 `out/base09/test8/artifacts.sha256`；安装及测试启动细节见 [原启动报告](BASE09_LONGSTABLE_RETEST_2026_12_22.md)。原始证据包含实验运行状态，报告纳入 Git，原始文件及制品继续保存在本机 out 目录。

## 3. 当前源码全仓软件回归

全部针对 `0d263a99cf6d2460292abb3c139f668da098c30a`；测试前后已追踪源码洁净，仅有既有未跟踪 Zone.Identifier。Go 在现有 `golang:1.26-bookworm` 镜像（Go 1.26.12 linux/amd64）、非特权用户、network none、只读源码及模块缓存、GOPROXY=off、GOSUMDB=off 下执行，Web 使用本机 Node 20.20.2、npm 10.8.2、现有锁定依赖。

| 验证项 | 实际结果 |
|---|---|
| `go test -race -count=1 ./...` | exit 0，20 个有测试的包 PASS，4 个无测试文件的入口包，无 race 报告 |
| `cd web && npm run typecheck && npm run build` | exit 0，vue-tsc 通过，Vite 1685 modules，构建 11.61s |
| `TestV05OpenAPIRouteZeroDiff` | PASS，独立双向集合复核 146 / 146，缺失 0，多余 0 |
| `TestAUDP2002RestContractMethodAndRBACEnforcement` | PASS，HTTP 401/403/405 |
| `TestBaseRouterDisablesOptionalDeliveryAndAppOrigin` | PASS，8 个应用/组件及同源入口断言 |
| `TestAuditOptionalWriteRoutes`（审查 overlay） | PASS，16 条超级管理员 POST 入口返回 403 和 `optional_operation_disabled`（含 `/api/v1/apps/url/install`） |
| `TestInspectDEBFromURLStrictProxyRejectsEmptyProxy` | PASS，显式 `strict_proxy` 无地址拒绝 |
| `TestAuditURLInspectUnknownMode`（审查 overlay） | FAIL，非法 `strict-proxy` 模式向直连 HTTP fixture 发出 1 次真实请求 |

Vite 提示 JS chunk 1675.74 kB（gzip 510.12 kB）超过默认 500 kB 警告阈值，构建完成。归档的软件测试属于 W 局部验证，当前源码仍需正式制品和真实集成验收。

证据在 `out/base09/test8-acceptance-review/`，`go-race.log` SHA256 `d5ec21a2a7c7f22cb0c43c2b71e8c25b1c96f90aa4d0b363a0d3644a40a596f3`，`web.log` SHA256 `5a7461d8e69e8bd5f2695e1a8b9774b76e531c69404e92601d0c61df03878497`，`gate-probes.log` SHA256 `dae6f27992461a84ea9677b290c248ed7958c77bf87336594e05256eeb719943`。两份 audit probe 与 overlay JSON 同目录，正式源码未修改。扩展 gate 退出 0；未知模式 outbound probe 退出 1，原始失败留证。

文档检查：原工作树检查遭 out 中既有解包产物悬空符号链接阻塞。将已跟踪源码及本轮文档复制至独立临时目录，`check_docs.py --mode current` 通过（必需文件 30、历史档 2、验收 ID 66、链接 407、原型 3）；同步修正一处既有相对链接及一处 PowerShell 类型转换被 Markdown 链接正则误判的排版。原仓 `--mode baseline` 24 个历史 blob 校验通过。

## 4. BASE-D08 门禁及 SYS-D01 新入口代码自审

### 4.1 已通过的关闭边界

- [共享门禁](../../internal/contract/base_boundary.go) 对 `app_` 与 `component_` 操作默认关闭，只有目录/任务/发布者/备份列表和 DEB/URL 元数据检查等白名单例外。[API](../../cmd/nexvia-api/main.go) 在 `proxyCtl` 调 IPC 前拒绝，[ctl](../../cmd/nexvia-ctl/main.go) 在启动前对同策略的 action 覆盖为 `rejectOptionalOperation`。实际 HTTP 16 项补充拒绝检查与原测试通过。ctl 的处理表覆盖采用代码自审，本轮没有真实 IPC 写操作集成复验。
- `/app-ui/` 同源入口服务器返回 403，原测试通过。可选代理 UDS 专用入口在组件未装时依据 socket 检查返回 503，独立组件验收仍按原阶段执行。
- 明确 `strict_proxy` 无地址时 URL 预检拒绝；现有基础本机/安装更新不可用严格代理配置拒绝的 Go 测试包含于全量回归。

### 4.2 下一统一候选阻断项

1. **R09 / L04 出站边界：未知模式被默认为直连（真实重现）。** [internal/ops/apt_sources.go](../../internal/ops/apt_sources.go) 的 `InspectDEBFromURL` 将空值默认 `direct_wan`，对除 `strict_proxy` 外的所有输入直接清空 Transport.Proxy；[ctl](../../cmd/nexvia-ctl/main.go) 的 `app_url_inspect` 将客户端值直接传入。合法 `strict_proxy` 缺地址测试通过，但故意拼错的 `strict-proxy` 通过真实本地 HTTP 回环请求证实 1 次直连。暂不接受下一候选。整改应仅接受约定出站枚举，拒绝未知模式，验证无效/不可用代理、代理失联和重定向时零直连请求，并用实际 API/IPC 路径复验，而不仅是辅助函数。
2. **SYS-03：组件管理中心 / SYS-04：Docker 管理 受权的公共 APT 安装入口尚未完成隔离与失败闭环。** 当前 `sys_docker_install_apt` 属用户批准的 SYS-D01 系统公共能力，带超级管理员/CSRF，区别于暂禁应用安装路径。`InstallDockerFromAPT` 忽略 sysctl 配置写入及 `systemctl enable --now docker` 的错误，只有安装命令成功即返回 `ok:true`；状态检查仅检查 IPv4 bridge sysctl（未加载时判定隔离），未强制 IPv4/IPv6 实际隔离、保护现有转发及失败回退。此前 `verify-sys-report.json` 仅证实 Docker 状态读取且 `installed:false`，尚缺真实安装、基础路由不受扰及失败注入证据。固定下一候选前需独立 Debian 实包验证，实际错误应返回失败。禁止在现有长稳对象上试装。
3. **SYS-05：Debian 软件源及更新 回退完整性待验证。** `SaveManagedAPTSources` 在校验失败后忽略回写/删除错误，且 APT 工具不存在时开启校验仍返回 ok；未证实所有 APT 获取失败模式都能触发回退、事务期间和失败后的实际源状态一致。既有定向回退预检保留，正式候选前验证错误传播及恢复一致性，不能以 Go 全量绿替代。

这些问题属于既有 R09/R10、L04 和 SYS-D01 交付范围内的准入发现。本轮任务是核验与自审，尚无修复提交。继续遵守共享门禁与独立可选组件交付边界，保留历史功能与缺陷成熟度。

## 5. 准入结论及下一步

**固定 test8 的 `BASE-09：基础系统集成、安装制品及隔离长稳` 72h 子项正式 PASS；当前最新任务分支下一统一候选 NOT READY。** 用户已确认 A 轨，B 轨 `BASE-10：N3710 实机测试及长稳` 168h 仍无完整通过证据。固定下一统一候选之前须完成 §4.2 的定向整改、真实隔离回归及准入复核。通过后另行授权锁定洁净源码和唯一 DEB/ISO，实际安装冒烟通过后同制品开展连续 72h 与 168h 两轨。实机由用户安装。

本轮未构建新 ISO、未修改长稳运行对象、未操作 N3710/J4125、未合入 dev 或 release 分支。报告及项目状态文档建立本地检查点，远程推送待确认，原始证据仅在本机。跨电脑接力就绪：否。
