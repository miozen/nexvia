# BASE-09：基础系统集成、安装制品及隔离长稳 / BASE-10：N3710 实机测试及长稳 — test9 统一候选

2026-12-29 至 2026-12-30 CST。用户授权锁定 test9、构建唯一基础 DEB/测试 ISO、实际离线安装冒烟、启动隔离虚拟机 72h，并提供同一制品供用户全新安装 N3710、重新开始 168h 测试。保留原 test8 虚拟机正式 PASS、原始日志及容器；test8 实机 168h 未完成，不跨版本累计时长，用户切换前保留实机原采样、实际时长及故障记录，当前实机退出状态仍待用户证据。两轨均通过前不收口基础系统或合入 dev，未授权操作 J4125。

## 1. 固定候选与制品

| 项目 | 固定值 |
|---|---|
| 版本 | `0.23.0-base09-test9` |
| 源码 | `e051e8feeb8c92e90f9d926c617e32daba94b80d` |
| 分支 | `feature/base-09-system-integration` |
| 基础 DEB | `out/base09/test9/debs/nexvia-base_0.23.0-base09-test9_amd64.deb` |
| DEB SHA256 | `51f8d0786140a4f02dccf34e0369fcf5491b5a13fa5fe9706a729088b62a5431` |
| 唯一测试 ISO | `out/base09/test9/nexvia-base-0.23.0-base09-test9-amd64.iso` |
| ISO SHA256 | `dbe28e2a477eb5e31584bf82446fd05cb42b0da2aa81cfa8828bd201851e5c0b` |

- 从任务分支干净独立 clone 构建，源码 SHA 与远端同步基线一致。`go test -race -count=1 ./...` 20 个测试包通过，4 个无测试入口；Web `typecheck`、Vite `build` 通过（既有大 chunk 警告）。三份 Go 二进制（ctl/API/rescue）均实际读回 `vcs.revision=e051e8feeb8c92e90f9d926c617e32daba94b80d`、`vcs.modified=false`。
- Debian 13.8 netinst 原官方签名清单复核 Good signature、实际 ISO SHA256 `3770c7a54890f7574a68a8b402e553806a81d6bccfb379554caad3a9a857931e` 一致。复用先前已验证的 132 个 Debian 离线依赖与完整 ACD 回移制品（官方签名源码及固定补丁、networkd SHA256 `3934b3a9e1f140ae3370ccda6db046fb7894e360a145f58edde1864cb9e4e5e6`、ABI `257.13-1~deb13u1`），重新实际验证依赖、回移补丁及二进制摘要；重建 test9 仓 1 基础 DEB +132 依赖，全体 SHA256 校验通过。可选组件默认不装，保留 BASE-D08 及 SYS-D01 边界。ISO 构建器读回 UEFI/Legacy 引导项，校验成功。
- 本机固定制品清单 `out/base09/test9/artifacts.sha256`，源码 `source.sha`，基础镜像 `debian-base.sha256`、`debian-signature.log`，构建/回归 `build.log`、`web-typecheck.log`、`web-build.log`、`repo-build.log`、`repo-verify.log`、`iso-build.log`。原始测试日志和大制品保留本机 out 目录，不进入 Git。文档完整性检查在洁净源码快照运行 PASS（30 必需文件、2 历史档、66 ID、430 链接、3 原型），初始导入基线 24 blob 校验 PASS。

## 2. 安装和集成冒烟

**实际安装及适用基础联动冒烟 PASS。** 固定 ISO 在无外网 KVM 容器中实际完成 Legacy 与 UEFI 新盘安装。两个最终安装均退出 0，包含手工选择目标盘、明确取消首次擦除、再次明确确认、正常安装/重启，未选中 8GiB 第二盘完整 SHA256 一致。首次 UEFI 遇 Debian 安装器 main-menu 崩溃并停留串口日志页面，中断该独立实例（exit 137、OOMKilled=false），保留其完整磁盘和日志 `out/base09/test9-uefi-install-initial/`；使用同一 ISO 全新独立重试成功。未改动 ISO 或旧 test8。

| 验证项 | 真实结果 |
|---|---|
| Legacy、UEFI 选盘/取消/确认/离线安装及独立启动 | PASS |
| 两来宾可信控制台 LAN/WAN 绑定、HTTPS、默认 SSH 关闭 | PASS |
| 两来宾独立 Chrome 初始化、登录会话刷新、维护公钥 SSH | PASS |
| Legacy 实际 LAN DHCP 和 WAN IPv4 HTTP、八核心服务、安装二进制回读 | PASS，正常关机 exit 0/restart 0/OOM=false |
| UEFI 真实双 WAN、双 IPv6-PD、原生 IPv6、DNS A/AAAA 配置及计划重启持久性 | PASS，启动收敛阶段有预期短暂失联，最终 ISP-1/ISP6-1、A 8.8.4.11/AAAA 2606:4700:4700::1111 |
| 安装后 BASE-D08 URL 安装拒绝、非法出站/无代理拒绝、基础 host/update strict_proxy 拒绝且配置版本不变 | PASS |
| 主 WAN 联合故障切换与回切 | PASS，切备约 20.5s；回切约 72.6s（首次恢复采样至成功），达到 120s/180s 门限 |
| 独立 DNS 主上游故障、双上游失败拒绝、备用/主恢复 | PASS，分别 8.90s/1.68s/6.13s/6.16s；双上游失败时真实 IPv4/IPv6 HTTP 仍成功 |
| 安装后内侧监测 formal/idle 烟测 | PASS，各 1 条，634ms/335ms，errors=0/probe_failures=0，受控停止退出143；formal 网关、普通及绑定 IPv4、IPv6、DNS A/AAAA 均 OK |

两个来宾真实 kernel 6.12.117+deb13-amd64、实际 networkd selector 启动 `/usr/lib/nexvia/networkd-acd/systemd-networkd`；八项核心服务 active、未安装 NexProxy/Omnia/Docker，持久 journal 及禁止整机休眠按配置实测回读。安装的三二进制 SHA256 与 build 输出逐个一致；UEFI 安装的 `n3710-observe` SHA256 `a00049eb0f9a065250490e00d22a4e3755a03e55a665cc0aaef15a71f23d036a`、`n3710-external.ps1` SHA256 `64b92a13696470d200f99a7a39b2912cde54fff29886c811f816bcf572e33ad9` 与固定源码一致。真实 IPv6 故障有 IPv6 目标 5、ICMPv6 5、IPv4 19、UDP53 8 次 nft drop 计数，TCP53 未命中。保留计划故障下 curl 短暂失败记录。

原始证据 `out/base09/test9-{uefi,legacy}/`：`install.log`、`install.exit`、`console-ready.png`、`browser/{init.log,ssh.log}`、`installed-baseline.log`、`client.log`；UEFI `preflight-reboot.log`、`smoke.jsonl`/ `smoke.log`、`dns-only.log`、`strict.log`、`installed-gates.log`、`monitor-retry-{formal,idle}.tar` 和 `complete-smoke.log`（ALL_TEST9_INSTALLED_SMOKE_PASS）。

## 3. A 轨虚拟机 72h

**已正式启动，RUNNING，结果待72h实际终态。**

- 开始 2026-12-30 00:10:50.683 CST（UTC 2026-12-29 16:10:50.683），最早有效结束 2027-01-02 00:10:50.683 CST；故障计划以宿主单调时钟安排 6h/30h/54h 三轮。Boot ID `89f9fbea-e29f-4951-9ae6-5db69bb359f6`，容器 `nexvia-base09-test9-uefi-runtime`，network none、restart no、重启0/OOM=false。正式起算前计划重启，完整预检、故障规则已清除，不累计该时刻之前的安装、闲置或冒烟时段。
- 第一及第二条实际 60s 间隔样本均正常，最后样本 UTC 2026-12-29 16:11:47.328，ISP-1/ISP6-1/DNS 8.8.4.11、八服务 active、第一样本可用内存 1528324 KiB、磁盘 6%、journal 16M。正式观察脚本与固定源码 SHA256 完全一致（`8aafb1094669d528e43589de7afeeadb19cd2e8c29d7c34f4b2076601d01524d`），启动时实际重新验证 ISO SHA256 和来宾版本。
- 2026-12-30 00:11:03 CST 独立 Windows 保活进程 PID 12660 启动。Windows 实际只读确认进程 alive、`C:\Users\Wx\AppData\Local\NexVia-base09-test9-20261230` 已有 start.txt 与 wsl.log、尚无 result.txt。Linux 容器内 Python 监测独立运行，Windows 保活不依赖当前聊天或终端。保持 Windows 交流供电和 WSL 运行；断链、进程终止或休眠造成中断依原门禁留证。
- 原始监测 `out/base09/test9-uefi/longstable.jsonl`，终态 `longstable-summary.json`、`longstable.exit`；`formal-start-check.log`、`keeper-launch.log`、`keeper-status.log` 保留。最终实际连续墙钟、宿主单调和来宾 uptime 增量均不少于259200s，Boot ID 无变化、零非预期故障/超限间隔，三轮真实故障切换恢复、租约更新及资源稳定才裁决。当前 RUNNING，测试尚未完成，不能判 PASS。2026-12-30 00:13:40 CST 再次核查累计 4 条正常样本，最近样本双栈及 DNS 正常；未产生终态退出码。

证据固定文件摘要（SHA256）：

| 文件（相对 out/base09） | SHA256 |
|---|---|
| test9/artifacts.sha256 | `128b49c50e0792c9453c62ef3e47ee742df10bfe65dc883f587448208fa2fe49` |
| test9/build.log | `772753a8a2274a2b5e4cf2c9fd66849c2336384e0b73130bfb0e58d59bc5df7f` |
| test9/repo-verify.log | `5631c5d7780a310d040ace705fc362cbddec6c7c568cccc332b205ec405441e2` |
| test9/iso-build.log | `a2927321bb9bc88e83af9586d8f2aef7c49c17982b049108a2150b761f1829d5` |
| test9-uefi/install.log | `f072390c5bccb705353be1f74392dd5208d7e2260ea496aaad8667e0cbf06561` |
| test9-legacy/install.log | `b7eefa38316598fe4e42e0a25cf7964447c7f7aa5babdabdd338907b3cac9277` |
| test9-uefi/smoke.jsonl | `afc96391757d61c2f983f6b25c5f6473a6ded1d565dbca3ab72459cf1f265c79` |
| test9-uefi/dns-only.log | `aa3cb23c2819d519622b49d4205a2bc3db1ac0ac07309396083e5ec634451b6d` |
| test9-uefi/formal-start-check.log | `60c23013faed3b7cb472ecde053911ef6712f66d58a559910c22e6288011779e` |
| test9-uefi/monitor-retry-formal.tar | `641adb2ce6d6097c18994c0777bc13d41d02854e920557b4d77d50da66a0aaa7` |
| test9-uefi/monitor-retry-idle.tar | `70a4285bf82bf22c0ee5077660e376cde114a9b423c95d02fa7edc9fa3d735a1` |

## 4. B 轨 N3710 用户安装及 168h 正式计时

当前 test8 实机如仍在运行，在重装前保留外侧 Windows 监测证据目录及内侧 `/var/log/nexvia-longstable`、本轮实机 Boot ID、实际 uptime、结束时间和上一周期 journal。先由用户手动停止原监测单元并保存退出记录；本轮未操作设备或代为终止监测。实际未达 168h 的原测试登记为提前终止，不标 PASS。不要覆盖原 evidence 目录。

唯一 test9 ISO 的 Windows UNC 路径（WSL Ubuntu）为：

`\\wsl.localhost\Ubuntu\home\miozen\projects\nexvia\out\base09\test9\nexvia-base-0.23.0-base09-test9-amd64.iso`

Windows 复制后执行 `Get-FileHash -Algorithm SHA256 <ISO文件路径>`，与 §1 摘要完全一致后，由用户确认目标 U 盘和 N3710 系统盘并全新离线安装。保持默认内核/硬件参数与隔离网络，默认不装代理组件或 Docker。先实际绑定 WAN/LAN；若当前上游网关为 10.10.10.1/24，测试 LAN 可沿用 10.10.20.1/24 避免冲突。完成 Web 初始化、基础网络/DHCP、IPv4/IPv6/DNS 实际探测、按需启用 LAN 内维护 SSH、必要计划性重启后再开始新持续计时。

下列示例的 WAN 接口、网关、IPv4、IPv6、DNS 目标须按真实 N3710 隔离环境修改，不能用未测或不通的目标作为成功。test9 已内置对应脚本，无需覆盖。

```bash
dpkg-query -W nexvia-base
uname -r
cat /proc/cmdline
sudo journalctl --list-boots
sudo install -d -m 0700 /var/log/nexvia-longstable
VERSION=0.23.0-base09-test9
RUN=/var/log/nexvia-longstable/test9-$(date -u +%Y%m%dT%H%M%SZ)
sudo systemd-run --unit=nexvia-n3710-longstable --property=Restart=no --property=RuntimeMaxSec=infinity \
  --setenv=NEXVIA_OBSERVE_WAN=enp4s0 --setenv=NEXVIA_OBSERVE_GATEWAY=10.10.10.1 \
  --setenv=NEXVIA_OBSERVE_IPV4=1.1.1.1 --setenv=NEXVIA_OBSERVE_IPV6=2606:4700:4700::1111 \
  --setenv=NEXVIA_OBSERVE_DNS=example.com /usr/local/sbin/n3710-observe "$RUN" "$VERSION" formal
sudo systemctl status nexvia-n3710-longstable --no-pager
sudo cat "$RUN/start.txt"
sudo tail -n 20 "$RUN/samples.log"
```

Windows 外部监测使用独立的新 evidence 目录，按实际 N3710 LAN 接口选择 ifIndex、IPv6 默认网关及 LAN 网关 MAC。以下示例从 Windows PowerShell 运行，必须先核对拓扑、IPv6 和 SSH 状态。

```powershell
Get-NetAdapter | Select-Object Name,ifIndex,Status
$idx = [int] (Read-Host '连接 N3710 LAN 的 ifIndex')
Get-NetRoute -InterfaceIndex $idx -DestinationPrefix '::/0'
Get-NetNeighbor -InterfaceIndex $idx -IPAddress 10.10.20.1
$v6gw = Read-Host 'N3710 实际 IPv6 LAN 默认网关 fe80::...'
$mac = Read-Host 'N3710 实际 LAN 网关 MAC'
$script = '\\wsl.localhost\Ubuntu\home\miozen\projects\nexvia\scripts\base-longstable\n3710-external.ps1'
$ev = Join-Path $env:LOCALAPPDATA ('NexVia-N3710-test9-' + (Get-Date -Format yyyyMMdd-HHmmss))
$arguments = "-NoProfile -ExecutionPolicy Bypass -File `"$script`" -InterfaceIndex $idx -OutputDirectory `"$ev`" -Gateway 10.10.20.1 -GatewayMac $mac -IPv4Probe 1.1.1.1 -IPv6Probe 2606:4700:4700::1111 -IPv6Gateway $v6gw -DNSName example.com -RequireSSH"
Start-Process powershell.exe -ArgumentList $arguments -WindowStyle Hidden
Get-Content (Join-Path $ev 'start.json')
```

若 LAN 网关实际不同，相应替换；只有已启用并确认 SSH 才使用 `-RequireSSH`。从内部和外部监测均有效、同一固定候选预检通过后的共同连续时段起算 168h，不允许重启掩盖异常、不累计上一个候选时间。相关证据及现场处置规则参照[原双轨实测说明](BASE09_LONGSTABLE_RETEST_2026_12_22.md)。N3710 由用户手动安装与启动，实际时长/结果待独立实测。安装前确认备用控制台、备份及回退条件；J4125 仍为生产设备不可操作。

## 5. 当前双轨状态与接力

- test8 的 `BASE-09：基础系统集成、安装制品及隔离长稳` 已正式 PASS，[原始验收报告](BASE09_TEST8_ACCEPTANCE_2026_12_29.md)保留。只读容器检查确认仍 running/restart=0/OOM=false，原始 JSONL/summary/exit SHA256 与正式报告一致。
- test9 的 `BASE-09：基础系统集成、安装制品及隔离长稳` 已正式启动 RUNNING，最早 2027-01-02 00:10:50 CST 满72h；`BASE-10：N3710 实机测试及长稳` 已由用户安装并授权启动 168h，LAN IPv6-PD 环境限制保留，详见 §7。
- 本轮不合入 dev、不发布生产、不创建 release 分支。固定制品本机可用；任务分支安装及正式启动检查点 `5069d4309ac58df2190e9d545cb877b1f7eecfda` 已快进推送并独立核实远端 HEAD，接力文档同步，原始大制品与日志不纳入 Git。

## 6. N3710 用户实测待核查事项

### 现场记录 01（2026-12-30 CST）

- 关联 `SYS-09：管理账号及安全` / `BASE-08：SSH、本地维护、备份及恢复` / `BASE-10：N3710 实机测试及长稳`，test9 用户实机反馈。
- 实际现象（用户报告）：维护账号已经配置成功，但保存维护访问策略后仍弹出「保存维护访问策略失败」「系统控制服务暂不可用，请稍后重试或检查系统服务状态」。
- 当前状态：待核查。账号配置成功是用户现场观察，尚无独立 API 响应、服务日志、持久化及 SSH 实际登录证据。需后续区分保存执行结果与返回提示不一致的具体原因，根因 UNKNOWN。与历史 AUD-FIELD-002 相关，是否同一根因待证。
- 本轮用户仅授权登记此事项，暂不整改代码或制品，不干预正在进行的 test9 双轨测试。后续按用户授权开展定向核查及验收。


### 现场记录 02（2026-12-30 CST）

- 关联 `SYS-03：组件管理中心` / `SYS-04：Docker 管理` / `BASE-10：N3710 实机测试及长稳`。
- 用户报告已通过 Docker 管理安装 Docker，但组件管理中心的组件列表仍显示「未安装」「未运行」，两处状态不一致。
- 当前状态：待核查。需对照实际 Debian 软件包、Docker daemon 状态、两页 API 响应及前端组件状态来源；是否安装成功、状态同步或识别异常的具体原因尚未独立验证。

### 现场记录 03（2026-12-30 CST）

- 关联 `SYS-03：组件管理中心` / `SYS-04：Docker 管理` / `BASE-10：N3710 实机测试及长稳`。
- 用户准备通过 Docker Compose 部署时，页面提示「Compose 检查失败」「当前账号权限不足，无法执行此操作。」。
- 当前状态：待核查。需取得当时登录角色、Compose 检查 API 响应及控制端授权结果，核实是否为基础版写门禁、角色授权或其他实现问题；尚未确认实际部署是否可执行，也未授权绕过既有安全门禁。

### 现场记录 04（2026-12-30 CST）

- 关联 `SYS-03：组件管理中心` / `BASE-10：N3710 实机测试及长稳`。
- 用户补充更正：在线安装和离线安装目前暂未测试，原因是尚未确定可供测试的应用或 DEB 制品。此前「无法执行」的记录有误，未观察到在线或离线安装失败。
- 当前状态：未测试（UNKNOWN）。后续统一整改时选定适合隔离 Debian 验证的测试应用及可追溯 DEB 制品，分别覆盖在线、离线安装与实际生命周期；是否存在类似现场记录 03 的权限问题尚未验证。

### 现场记录 05（2026-12-30 CST）

- 关联 `SYS-03：组件管理中心` / `BASE-10：N3710 实机测试及长稳`。
- 用户报告当前预制模板只是空壳，缺少 PaoPaoDNS 和 Sub-Store 模板。
- 当前状态：待核查、待统一调整。后续检查目录和模板实际内容、预制 Compose 的可用性、用户可选择的版本与出站、安全隔离及部署生命周期。

### 现场记录 06（2026-12-30 CST）

- 关联 `SYS-03：组件管理中心` / `SYS-04：Docker 管理` / `BASE-10：N3710 实机测试及长稳`，并关联现场记录 02 的状态不一致。
- 用户报告应用目录出现状态提示：「Docker / Docker Compose（系统公共基础能力）」「已安装运行中」「来源：Debian 官方/镜像软件源 (APT)」「Docker：Docker version 26.1.5+dfsg1, build a72d7cd」「Compose：Docker Compose version 2.26.1-4」「防火墙隔离：已开启」。
- 用户提出：若其他已安装应用也逐个显示此类状态提示，建议将已安装应用及状态列表统一放在应用目录下方，避免状态提示堆叠在目录上方。
- 当前状态：交互建议待统一调整。其他应用是否采用相同提示方式及 Docker 两处状态的数据来源尚未独立核实。

### 现场记录 07（2026-12-30 CST）

- 关联 `NET-02：外网设置` / `BASE-10：N3710 实机测试及长稳`。
- 用户在外网设置的光猫管理地址输入 `192.168.1.1`，保存失败，提示「提交配置失败」及 `invalid WAN modem_mgmt_cidr "192.168.1.1": netip.ParsePrefix("192.168.1.1"): no '/'`（原有恢复点与当前编辑草稿均已保留）。
- 启动试生效亦失败，提示「启动试生效失败」及同一校验错误（原配置未受影响）。
- 当前状态：用户现场反馈，待核查。后续统一检查表单对单个管理 IP 与 CIDR 网段的输入契约、校验及保存/试生效一致性、实际光猫受控访问和回退闭环；保留原始错误文案，暂不修改配置或代码。

现场记录 02～07 仅登记，当前无独立实机复现或整改授权。保持 test9 双轨长稳和原始证据，待后续统一调整与定向验收。


## 7. N3710 168h 监测启动及环境限制

2026-12-30 CST，用户确认现有网络拓扑的 PD 限制暂予记录，明确授权按该拓扑启动独立脚本 168h 长稳，重点监测 DNS 实际解析、IPv4 断流、整机卡死及资源占用。现场未修改网络或产品代码，未操作 J4125。

- 实机 SSH 核验版本 `0.23.0-base09-test9`，Boot ID `749a0f67-e113-41c9-90a7-084146edf5e4`，八核心服务 active，无 failed unit；实测上游网关、WAN IPv4/IPv6、LAN IPv4、DNS A/AAAA 正常。WAN DHCPv6 客户端存在且取得地址，但 networkctl 租约 `Prefixes=[]`；LAN 仅链路本地地址，运行时 `RouterLifetimeSec=0`，PD 转发集合为空，Windows LAN 无 IPv6 公网路由。用户说明上游经 J4125 PPPoE 后一直有此情况；上游 PD 服务设置及确切原因尚未核实。本轮允许进行已具备条件的长稳观测，LAN IPv6 转发验收仍待补齐。
- 启动前 DNS 日志实际记录 01:05:12–01:05:18、01:06:34–01:06:39 两个 DoT 主备同时 down 后恢复的窗口，另有个别健康探测超时。当前真实 A/AAAA 解析成功，未有连续客户端采样证明是否造成断流。临时 idle 诊断单元 12:25:07 启动，12:28:19 主动停止，1 条样本、0 错误，退出 143，原目录 `/var/log/nexvia-longstable/test9-pd-diagnostic-20261230T042507Z` 完整保留。
- 内侧独立 systemd transient unit `nexvia-n3710-longstable.service`，PID 414680，2026-12-30 12:28:19 起算，最早 2027-01-06 12:28:19 满 168h，根目录 `/var/log/nexvia-longstable/test9-20261230T042819Z`。随候选脚本 SHA256 `a00049eb0f9a065250490e00d22a4e3755a03e55a665cc0aaef15a71f23d036a`，formal 60 秒采样，WAN enp4s0、网关 10.10.10.1、IPv4 1.1.1.1、IPv6 2606:4700:4700::1111、DNS example.com。首条六个探测均 OK，内存可用 7484732 kB，采样 1388 ms。
- Windows 外侧独立 PowerShell PID 5344，2026-12-30 12:28:36.711 起算，最早 2027-01-06 12:28:36.711 满 168h。证据目录 `C:\Users\Wx\AppData\Local\NexVia-N3710-test9-20261230-122836`，脚本独立本地副本 SHA256 `64b92a13696470d200f99a7a39b2912cde54fff29886c811f816bcf572e33ad9`，ifIndex 4、LAN 网关 10.10.20.1，IPv4 1.1.1.1、DNS example.com、HTTPS/SSH 必查，LAN 10 秒、网络约 30 秒。首条分类 LAN_OK，IPv4 Success，DNS A/AAAA 有实际结果，HTTPS/SSH OK。外侧省略不可用的 IPv6 探测和默认网关参数，脚本正常完成且零异常时预计退出 2（覆盖范围未完整），退出 1 表示异常或采样间隔失败；最终保留原值并按用户确认范围审阅，不据此认定完整双栈 PASS。
- 本机启动和预检原始证据 `out/base09/test9-n3710-preflight-20261230-1217/`，包含 SSH、IPv6 PD、DNS、启动及首条采样。两个进程独立于 AI 会话运行。实际连续时长、共同覆盖时段、最终报告、日志容量与故障事件均待终态核验；当前 RUNNING。历史 test8 证据保留。
