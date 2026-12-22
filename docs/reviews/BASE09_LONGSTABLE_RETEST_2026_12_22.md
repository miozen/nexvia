# BASE-09：基础系统集成、安装制品及隔离长稳，定向整改与双轨准备

2026-12-22，BASE-D11。正式 test5 FAIL 保留。`BASE-10：N3710 实机测试及长稳` 由用户在隔离拓扑全新安装，同固定候选 ISO 与 72 小时隔离 Debian 并行。两轨均通过才能收口，未授权 J4125 生产部署。

## 1. 失败与根因

- 原 test5 源码 `878805cb96a77641a94248bd9af5df2f59c69197`，ISO SHA256 `052de7fa30e4b774a7dd121232ee2d629b8675bad713f45fe09e1d48149b4085`。2026-12-19 10:08:02 至 2026-12-21 12:45:10 CST，实际有效连续 50h37m08s，3012 正常采样、11 DNS 异常、10 DHCP 租约文件变化、两次故障联合切换失败，解除后分别 364.1s/667.3s 才有正常采样；无来宾重启或 OOM。原始证据 `out/base09/test5-uefi/` 保留。
- 复制原安装盘到 `out/base09/st-repro/` 独立新容器，原容器和磁盘不修改。真实故障注入 120s/180s 门限，nft drop 计数增长。基线双栈约 19s 切到 ISP-2、ISP6-2，直接 dig 备用 ISP 返回 8.8.4.11，LAN DNS 失败，120s 联合验收 FAIL。`ip route get 10.92.0.1` 正常主 WAN 时错误走表201及主 WAN，dnsdist 原 connected UDP 的备用 socket 源为 10.91.0.110；备用线路故障恢复时健康检查源 10.92.0.111 有响应，查询仍用旧主线路源地址且没有回复，双层 DNS 恢复被阻断。证据 `baseline.jsonl`、`baseline.log`、`backup-dns-capture.log`。这属于产品策略路由与组件连接生命周期协调缺陷，ISP 模拟端实际响应正确，原联合验收标准合理。
- 新原生 networkd 规则仅对本机流量查询每条 WAN 的非默认路由，保留主备默认策略、严格线路匹配、代理标记优先级及 IPv6-PD 原生源前缀。dnsdist 使用原生 reconnectOnUp，Unbound 本地转发器使用 infra-keep-probing；保留 DNSSEC、DoT 证书验证及禁止明文降级。第一轮升级预热时仍有旧 dnsdist PID，抓包明确旧 UDP 数据地址，加载新服务配置后备用 UDP 实际源 10.92.0.111，联合切换 19.23s，解除后 68.15s 双栈及 DNS 回切，过程中 DNS 正常（`repaired-2.*`）。
- 进一步验证双 WAN 全断发现 loose rp_filter 会因健康规则拒绝默认路由而丢弃已经恢复的探测回应，`TcpExtIPReversePathFilter` 增长、绑定设备 ping 失败。当所有线路不健康时，仅允许本机 root 到明确 IPv4 探测目标的最后查找（内核反向路径查询不携带 ICMP 协议字段），非特权服务、转发客户端的普通默认路由仍不可达；设备绑定规则优先级不变，rp_filter=2 保留。第二预检包重启后，原生 `uidrange 0-0 iif lo to 198.18.100.10` 实际生效。短抖动未切换，单线故障 10.05s、严格策略阻断和非严格备用、DNS 正常，双故障 12.92s 进入默认拒绝，备用恢复 63.51s、主恢复 64.64s（含既定 60s 防抖），反向路径丢弃计数 0（`extra-2.log` 退出0）。严格代理 host/update 配置实际 HTTP 400 `strict_proxy_unavailable` 且配置版本不变（`strict.log`）。
- 参考成熟方案：OpenWrt [mwan3track](https://github.com/openwrt/packages/blob/master/net/mwan3/files/usr/sbin/mwan3track)、[VyOS WAN failover](https://docs.vyos.io/en/rolling/configuration/loadbalancing/wan.html) 使用探测及状态转换，由 Linux 路由执行。保留现有 3 次失败/2 次成功及 60s 回切防抖，避免新增管理器、重复 DNS 健康状态机或全局 conntrack 清理。Debian systemd 257 [RoutingPolicyRule](https://manpages.debian.org/trixie/systemd/systemd.network.5.en.html)、Linux [rp_filter](https://docs.kernel.org/6.12/networking/ip-sysctl.html)、dnsdist 2.1.4 [downstream health](https://www.dnsdist.org/guides/downstreams.html) 及 [reconnectOnUp](https://www.dnsdist.org/reference/config.html)、Unbound 1.26.3 [infra-keep-probing](https://unbound.docs.nlnetlabs.nl/en/latest/manpages/unbound.conf.html) 提供原生能力。
- 宿主 Docker journal 12:45:43 systemd 停止 Docker、daemon 收到 SIGTERM，12:45:44 WSL systemd 到达 poweroff.target。QEMU PID1 因而终止，Windows 最近启动仍为 12-19 09:43，未确定是否 WSL 空闲退出，具体触发源 UNKNOWN。微软明确 [systemd 服务不会保持 WSL 实例存活](https://learn.microsoft.com/windows/wsl/systemd)。独立 Windows PowerShell 进程通过 `wsl.exe -d Ubuntu --exec bash ...` 持有 Linux 客户端，测试实际独立运行 20.77s 后按显式结束状态退出 0，退出信息在 Windows 本地应用目录。Windows AC 待机超时为 0，DC 为 600s，维持现有配置。Windows 用户需保持交流供电和电脑运行；明确的 Windows/WSL 关机仍会使长稳中断，不能拼接。
- journald 持久存储及 256 MiB 上限、原生 systemd sleep 禁止四类整机休眠；第二预检包正常重启后可读取 `journalctl -b -1 -u dnsdist`。未修改 C-State、governor、ASPM、EEE、硬件看门狗。旧 N3710 卡死根因及旧 ISO SHA UNKNOWN。

## 2. N3710 实机准备和手动安装

候选制品锁定和最终安装烟测状态以 CURRENT_PLAN/HANDOFF 最新记录为准。不得在测试期间更新制品、改变网络参数或重启掩盖异常。

1. 下载/复制同一固定测试 ISO，在 Windows 用 `Get-FileHash -Algorithm SHA256 <ISO路径>` 核对 SHA256。用现有制盘工具写入空闲 U 盘，确认写入目标为 U 盘。保留旧系统加密配置备份及必要现场证据，确认隔离连线（N3710 WAN 可连隔离上游，LAN 只连测试客户端，禁止将 N3710 的 LAN 或 DHCP 接入生产主路由 LAN）。
2. 从 U 盘启动，优先 UEFI，选择中文离线安装。人工确认 N3710 目标系统盘及擦除提示，其他磁盘不可选错。安装完成移除 U 盘、正常首次启动。通过 10.10.10.1 HTTPS 创建管理员、识别 WAN/LAN 角色，按隔离实验配置 DHCP、IPv6、DNS、基础路由，确认客户端实际网络。可在 Web 的系统管理/管理账号及安全中启用 Debian 维护 SSH，使用独立测试公钥、必要 sudo。默认不强制开启 SSH；本次实机验收依据用户授权启用隔离 LAN 维护。
3. 首次安装验证、配置、计划性重启及监测试运行均在正式计时前完成。`dpkg-query -W nexvia-base`、`uname -r`、`cat /proc/cmdline`、`sudo journalctl --list-boots`、`sudo journalctl -b -1 -n 30` 核验候选及前一启动日志。物理机内监测由[原生 shell 脚本](../../scripts/base-longstable/n3710-observe.sh)记录 BIOS、微码、PCI ID、ethtool（若可用）、温度/C-State、核心服务与资源。
4. 从开发电脑通过已启用的维护 SSH 上传脚本到 N3710 `/tmp/n3710-observe.sh`。确认实际 DEB 版本与候选一致后，在 N3710 执行（`VERSION` 替换为最新固定候选版本）：

```bash
sudo install -m 0755 /tmp/n3710-observe.sh /usr/local/sbin/n3710-observe
sudo install -d -m 0700 /var/log/nexvia-longstable
VERSION=0.23.0-base09-test7
RUN=/var/log/nexvia-longstable/$(date -u +%Y%m%dT%H%M%SZ)
sudo systemd-run --unit=nexvia-n3710-longstable --property=Restart=no --property=RuntimeMaxSec=infinity /usr/local/sbin/n3710-observe "$RUN" "$VERSION"
sudo systemctl status nexvia-n3710-longstable --no-pager
sudo cat "$RUN/start.txt"
```

采样日志 `$RUN/samples.log`，初始硬件基线 `$RUN/baseline.txt`，异常 `$RUN/events.log`，最终 `$RUN/result.txt`。168h 从内外监测均开始正常并且已完成真实双栈、DNS、DHCP、HTTPS/SSH 基础确认的较晚时刻计算；不得提前 168h 结束。系统重启时临时 unit 不自动恢复、原样保留记录。若整机卡死，在现场人工确认前不重启，记录 LAN 端口/ARP 灯、显示、键盘、电源按键和外部监测。上次启动日志、故障发生时刻及实物表现后续关联分析。不得以 72h 中期观察代替168h。

5. 外部监测使用 Windows [PowerShell 脚本](../../scripts/base-longstable/n3710-external.ps1)，在当前实际连接 N3710 LAN 的 Windows 端口选择准确 InterfaceIndex（`Get-NetAdapter | Select-Object Name,ifIndex,Status`）。指定实际可用且位于预期路径的 IPv4、IPv6、DNS 测试目标；若隔离上游无 IPv6/DNS 可用路径先补齐受控测试条件，不能将未测判通过。PowerShell 5.1 运行示例（从当前 Windows 用户 PowerShell 调整 `$script`、`$idx` 及测试目标）：

```powershell
$script = '\\wsl.localhost\Ubuntu\home\miozen\projects\nexvia\scripts\base-longstable\n3710-external.ps1'
$idx = 12 # 必须替换成连接 N3710 LAN 的网口 ifIndex
$ev = Join-Path $env:LOCALAPPDATA ('NexVia-N3710-' + (Get-Date -Format yyyyMMdd-HHmmss))
$arguments = "-NoProfile -ExecutionPolicy Bypass -File `"$script`" -InterfaceIndex $idx -OutputDirectory `"$ev`" -Gateway 10.10.10.1 -IPv4Probe 1.1.1.1 -IPv6Probe 2606:4700:4700::1111 -DNSName example.com -RequireSSH"
Start-Process powershell.exe -ArgumentList $arguments -WindowStyle Hidden
Get-Content (Join-Path $ev 'start.json')
```

`ExecutionPolicy Bypass` 仅适用于该 PowerShell 进程。外部日志 `samples.jsonl`/`events.jsonl`、72h 观察 `72h-observation.json`、结束 `result.json`；外部缺测、网络异常、上游异常需与内部数据联合裁决，单次 ping 不判整机卡死。无完整结果即未通过，程序不调用 AI、不自动重启。交流供电并避免电脑关机、睡眠和 WSL 主动终止；不改变主机全局配置。

## 3. 候选及运行状态

本条目在制品与隔离测试准备完成后填写实际 SHA 和路径。未执行的 72h/168h 均不标 PASS。
