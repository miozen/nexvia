# BASE-09：基础系统集成、安装制品及隔离长稳 / BASE-10：N3710 实机测试及长稳 — test9 统一候选

2026-12-29 CST。用户授权锁定 test9、构建唯一基础 DEB/测试 ISO、实际离线安装冒烟、启动隔离虚拟机 72h，并提供同一制品供用户全新安装 N3710、重新开始 168h 测试。保留原 test8 虚拟机正式 PASS、原始日志及容器；test8 实机 168h 未完成，不跨版本累计时长，用户切换前保留实机原采样、实际时长及故障记录，当前实机退出状态仍待用户证据。两轨均通过前不收口基础系统或合入 dev，未授权操作 J4125。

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
- 本机固定制品清单 `out/base09/test9/artifacts.sha256`，源码 `source.sha`，基础镜像 `debian-base.sha256`、`debian-signature.log`，构建/回归 `build.log`、`web-typecheck.log`、`web-build.log`、`repo-build.log`、`repo-verify.log`、`iso-build.log`。原始测试日志和大制品保留本机 out 目录，不进入 Git。

## 2. 安装和集成冒烟

待实测终态归档。

## 3. A 轨虚拟机 72h

待隔离真实安装及数据面冒烟通过后正式启动。固定同一 ISO、同一源码、同一来宾，无自动重启；每 60s 采样、6h/30h/54h 计划故障切换与回切。最终墙钟、宿主单调时钟、来宾 uptime 连续增量均不少于 259200s，Boot ID 不变、无非预期失败，三轮实际故障恢复及资源、租约均核验后才裁决。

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

- test8 的 `BASE-09：基础系统集成、安装制品及隔离长稳` 已正式 PASS，[原始验收报告](BASE09_TEST8_ACCEPTANCE_2026_12_29.md)保留。
- test9 的 `BASE-09：基础系统集成、安装制品及隔离长稳` 待正式启动；`BASE-10：N3710 实机测试及长稳` 待用户全新安装及正式计时。
- 本轮不合入 dev、不发布生产、不创建 release 分支。固定制品本机可用，任务分支文档接力状态待实际推送核验。
