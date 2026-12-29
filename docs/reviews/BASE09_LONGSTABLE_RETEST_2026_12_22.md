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
2. 从 U 盘启动，优先 UEFI，选择中文离线安装。人工确认 N3710 目标系统盘及擦除提示，其他磁盘不可选错。安装完成移除 U 盘、正常首次启动。首次本地可信控制台显示网口未绑定时，选择菜单 1，按实际网卡 MAC/链路识别 LAN1 与 WAN1，输入对应物理接口名，管理网段回车沿用 10.10.10.1/24；不要照抄虚拟机网口名。再通过 https://10.10.10.1 创建管理员，按隔离实验配置 DHCP、IPv6、DNS、基础路由，确认客户端实际网络。可在 Web 的系统管理/管理账号及安全中启用 Debian 维护 SSH，使用独立测试公钥、必要 sudo。默认不强制开启 SSH；本次实机验收依据用户授权启用隔离 LAN 维护。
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
$idx = 12 # 必须替换成连接 N3710 LAN 的网口 ifIndex；IPv6Gateway 也须换成实机 LAN 的实际链路本地网关
$ev = Join-Path $env:LOCALAPPDATA ('NexVia-N3710-' + (Get-Date -Format yyyyMMdd-HHmmss))
$arguments = "-NoProfile -ExecutionPolicy Bypass -File `"$script`" -InterfaceIndex $idx -OutputDirectory `"$ev`" -Gateway 10.10.10.1 -IPv4Probe 1.1.1.1 -IPv6Probe 2606:4700:4700::1111 -IPv6Gateway fe80::1234 -DNSName example.com -RequireSSH"
Start-Process powershell.exe -ArgumentList $arguments -WindowStyle Hidden
Get-Content (Join-Path $ev 'start.json')
```

`ExecutionPolicy Bypass` 仅适用于该 PowerShell 进程。外部日志 `samples.jsonl`/`events.jsonl`、72h 观察 `72h-observation.json`、结束 `result.json`；外部缺测、网络异常、上游异常需与内部数据联合裁决，单次 ping 不判整机卡死。无完整结果即未通过，程序不调用 AI、不自动重启。交流供电并避免电脑关机、睡眠和 WSL 主动终止；不改变主机全局配置。

## 3. 候选及运行状态

- 固定候选源码 `589d7bb0d2939ebf49dfb6299f2df61a880b63c1`，版本 `0.23.0-base09-test7`。三份 Go 1.26.12 二进制内嵌相同 `vcs.revision`、`vcs.modified=false`，Web 源码相对 test5 未变化。定向 race 通过（adapter/domain/api/tx/ops/auth/backup；ctl/rescue 无测试文件）。基础 DEB SHA256 `e89e11721fb0b41cead0b304703a4a5e9db1401398c1ad4e7adc51f84410a503`，ISO SHA256 `5b5b49514b3d1de7d7aab7673f2ba0f8f493c2916d4ed6bfc345d80db97e5b89`，实际路径 `out/base09/test7/nexvia-base-0.23.0-base09-test7-amd64.iso`，Debian 13.8 netinst 与 132 缓存离线依赖，manifest 同候选 SHA。非 RC2/生产版本。
- UEFI/Legacy 隔离 KVM 全新离线安装均退出0，选盘及取消/确认擦除验证通过，未选第二盘 SHA256 保持一致。两种引导菜单 framebuffer SHA 与 test5 一致，实际控制台网口绑定、10.10.10.1 HTTPS，默认 SSH 关闭，两种真实浏览器初始化/刷新会话、DHCP/IPv4/DNS 均通过。UEFI 实际 Web 开启维护 SSH、六服务 active、两 WAN loose rp_filter=2、不安装 nexproxy/nexvia-omnia/docker.io/docker-ce。真实内核 `6.12.117+deb13-amd64` 默认 `ro quiet`，systemd `257.13-1~deb13u1`、dnsdist `2.1.4-1~deb13u1`、Unbound `1.26.3-0+deb13u1`、dnsmasq-base `2.91-1+deb13u2`、nftables `1.1.3-1`、iproute2 `6.15.0-1`、ppp `2.5.2-1+1`。Legacy 冒烟后主动正常关机，容器退出0。
- 固定 test7 实际主线路故障后 19.30s 联合切换到 ISP-2/ISP6-2，解除后约 64.35s 全部回切；每次唯一 DNS qname 分别在对应提供端日志中出现，IPv6 服务器记录 `2001:db8:330:1:…`、`2001:db8:440:1:…` 原生对应客户端源前缀。单独 DNS 故障实测：主 DNS 故障切到备用 8.64s，两 DNS 全断拒绝继续解析（1.58s，双栈 HTTP 仍正常），备用恢复 4.08s，主恢复 6.10s。`smoke.exit` 与 `dns-only.exit` 均 0，严格代理未装时两种出站策略仍被拒绝。证据 `out/base09/test7-{uefi,legacy}/`。
- 监测脚本 Linux 内部预检两次采样 86ms/56ms，75s 后主动终止的烟测明确记录退出143、时长75s、无错误（非长稳）。Windows 保活正常完成烟测退出0，另外无网络临时容器运行中主动停止后，Windows 进程 31.60s 自动报告 exit=3，Linux `keeper-events.log` 记录容器退出137、无 OOM、无重启。Windows PowerShell 5.1 两脚本语法解析通过，所用原生命令参数支持；外部实机脚本真实拓扑运行待用户。未执行的 72h/168h 均不标 PASS。

- 固定 test7 正常重启后 Boot ID 变为 `fa376813-0e0d-4d18-9471-424cacf4c748`，上一启动周期 Journal 可查询，六核心服务 active，五组真实 IPv4/IPv6/DNS 主出口正常，无遗留提供端故障规则；Docker `--network none`，仅隔离桥、TAP、veth 与独立 provider/client namespaces，IPv6 默认下一跳均为隔离虚拟设备。正式监测开始于 **2026-12-22 12:13:29 CST**，最早 **2026-12-25 12:13:29 CST**，独立进程容器 `nexvia-base09-test7-uefi-runtime`（restart=no），监测原始 `out/base09/test7-uefi/longstable.jsonl`，自动统计 `longstable-summary.json` 及退出码 `longstable.exit`，Windows 独立保活目录 `C:\Users\Wx\AppData\Local\NexVia-base09-test7-20261222`。Windows 保活 PowerShell PID 8328，12:13:48 CST 独立启动，已核对运行 Docker、QEMU、监测进程及最初两次正常采样。N3710 168h 待用户手动安装并启动。

## 2026-12-25 固定 test7 72 小时隔离正式长稳裁决

- **PASS（仅 BASE-09：基础系统集成、安装制品及隔离长稳的 test7 隔离72小时子项）**。实际 2026-12-22 12:13:29 至 2026-12-25 12:13:50 CST，wall 259220.77s、monotonic 259220.78s（72h00m20s），来宾 uptime 差 259220.55s，Boot ID 始终 `fa376813-0e0d-4d18-9471-424cacf4c748`。原始 JSONL 4301 正常采样、0 异常、15 DHCP 租约文件更新、3 次完整故障注入，自动 summary 与 JSONL end 一致，exit=0。三轮主备/回切 21.29/67.37s、21.17/63.79s、21.17/66.84s；11 次故障窗口内预期尝试失败，均在原门限内收敛。超过90s的三处采样间隔145.28～149.16s均对应计划注入，无其他长间隔或 clock_gap。CPU平均3.13%，可用内存首/末1676684/1650224 KiB（最低1644040），磁盘首/末883080/903872 KiB（6%），journal 16→35.9 MiB。12:23只读核查容器仍 running、restart=0、OOM=false，正式监测已结束。
- ISO/DEB 本机重新计算 SHA256 与此前固定记录一致，源码 `589d7bb0d2939ebf49dfb6299f2df61a880b63c1`。证据 `out/base09/test7-uefi/{longstable.jsonl,longstable-summary.json,longstable.exit}` 保留。`BASE-10：N3710 实机测试及长稳` 有用户此前 test7 现场周期性断流及无 PD 等证据，实际168小时连续起止、内部和外部监测、当前设备状态本轮均未取得，UNKNOWN，不能通过。test7 双轨整体未通过；保留现场失败及定向整改证据。
- 当前任务分支的 `158c21b0e5fb06503b7abdcdc695e5be91a41d91` 已核实为13份纯权威文档提交，本地与远端一致，dev 仍 `441e1e1b4c26baefed9350e6e294e19753bd2f6f`。test8 业务源码基线 `75af1d812c5d01bbe1c00e92f11c7b626a05610e`，最终开发预检 DEB SHA256 `5435981b1177e567d5061a681899f83ac11ce67bac3c6e6068a65ceb0d5a1b45` 重新计算一致。已有 R06/R07 定向回归及 R11 历史事务证据保留，关闭风险须同候选验证。发现独立 `test8-pd-capacity` 容器正在运行，无本地明确结果及执行归属，暂不接管或干预。未执行额外源码整改或正式测试配置修改。新候选 ISO 固定、双轨重新起算、实机安装及 dev 合并仍依授权。

### 2026-12-26 实机历史失败及下一候选观测增强

test7 N3710 现场完整启动日志覆盖 89h02m09s，末次 LAN 丢失载波 12-25 23:56:49，末条日志 12-26 06:29:56，重新开机 17:30:38。用户确认开发电脑断开后 LAN 空载，随后疑似整机失联、无显示、无法获租；短按电源键后关机，无正常关机日志、pstore 空。test7 实机168h FAIL。633条 DoT down、633条 up 记录，故障间隔中位9m03s、持续中位1m46s（完整日志存在重复/间断事件，统计为健康状态记录）。初始周期触发、整机失联根因均 UNKNOWN，不能据此归因 C-State/ASPM/EEE。

下一候选基础 DEB 随包交付 `/usr/local/sbin/n3710-observe` 和 `/usr/share/nexvia/n3710-external.ps1`。仍由操作者启动验收，禁止自动重启或无授权生成主动探测流量。内部默认 formal 168h，每60秒采样：Boot ID、uptime、CPU/温度/C-State、资源/压力/FD/conntrack、链路及错误计数、双栈 RPDB 与路由、PD 实际地址寿命及源授权集合、RPF 设置及计数变化、DNS 派生授权门、租约更新时间、服务重启与相关 journal 增量。每5个采样补磁盘/日志/时钟与数据库容量。samples/events/network-events/kernel-events 独立保存原始证据，每次采样同步文件数据，合计128MiB限制，超限报失败保留原数据。空载模式为48h诊断、300秒被动采样，禁止主动网络探测，不能作为168h正式验收通过。每次运行独立目录，重启不拼接。主动探测目标必须根据实际隔离拓扑填写且预先验证可达；建议正式运行设置所有目标。脚本读取运行态，并不保证故障瞬间最后采样一定成功持久化。

正式采样启动示例（地址、接口、域名及 VERSION 替换为实际隔离验收值）：
```bash
sudo install -d -m 0700 /var/log/nexvia-longstable
RUN=/var/log/nexvia-longstable/$(date -u +%Y%m%dT%H%M%SZ)
sudo systemd-run --unit=nexvia-n3710-longstable --property=Restart=no --property=RuntimeMaxSec=infinity \
  --setenv=NEXVIA_OBSERVE_WAN=enp4s0 --setenv=NEXVIA_OBSERVE_GATEWAY=10.10.10.1 \
  --setenv=NEXVIA_OBSERVE_IPV4=1.1.1.1 --setenv=NEXVIA_OBSERVE_IPV6=2606:4700:4700::1111 \
  --setenv=NEXVIA_OBSERVE_DNS=example.com /usr/local/sbin/n3710-observe "$RUN" "$VERSION" formal
```
空载对照（独立计时，停止正式监测后在授权的空载实验执行）：
```bash
RUN=/var/log/nexvia-longstable/idle-$(date -u +%Y%m%dT%H%M%SZ)
sudo systemd-run --unit=nexvia-n3710-idle --property=Restart=no --property=RuntimeMaxSec=infinity \
  /usr/local/sbin/n3710-observe "$RUN" "$VERSION" idle
```
外部脚本保持10秒 LAN 探测，公网 IPv4/IPv6/DNS/租约约30秒探测，记录 WAN/客户端不可用、恢复转换及墙钟/单调时钟监测间隔，网线主动拔除单独解释。采样本身可能影响 CPU 空闲，仅实机能验证实际开销及复现性。未对 N3710 或 J4125 调整参数，无新正式 ISO。

外部正式监测必须指定 IPv6Gateway（N3710 LAN RA 的实际链路本地网关），核查公网探测的实际下一跳以避免开发电脑改接 J4125 后误计成功。建议同时设置 GatewayMac 为 N3710 LAN 实际 MAC；身份不符或出站接口/下一跳改变单独记录，不计为 N3710 正常网络。

观测脚本预检：Bash 与打包脚本语法检查、PowerShell 5.1 原生解析通过。独立无外网 Debian 容器双模式烟测（systemd/journal 为明确的测试夹具，内核、路由及 loopback 探测实际执行）：各1次采样，idle 无主动探测、formal IPv4/IPv6 loopback 成功而无 DNS 服务时 A/AAAA 明确 FAIL，probe_failures=1，两个受控终止均 exit=143、样本和内核/网络事件保留。最终采样耗时约167/250ms，证据 `out/base09/test8-observation-preflight/closure-smoke.log`。此为脚本控制流/写入验证，N3710 真机开销、Windows 实际拓扑运行、正式 DEB 与 ISO 安装验证待下一任务，不将烟测视作长稳通过。
Windows PowerShell 5.1 定向模拟路由测试通过：不同接口、不同 IPv4/IPv6 下一跳及未确认的 IPv6 网关均被拒绝，不产生公网探测。脚本与证据保存于同一预检目录。真实 Windows/N3710 连线仍待后续实测。

## 5. test8 统一候选、安装及正式双轨启动（2026-12-26）

本节为最新候选与当前操作依据，前述 test7/test5 记录原样保留。

- 固定源码 `cbda1003a38e5f1b581a7aac627460dda2d1a546`，版本 `0.23.0-base09-test8`。干净独立本地 clone 构建，Go 二进制内嵌候选 SHA、`vcs.modified=false`，Web typecheck/Vite 及基础包定向 Go race 通过。统一 ISO `out/base09/test8/nexvia-base-0.23.0-base09-test8-amd64.iso`（825 MiB），SHA256 `59f8e469d9d08c84287886220fb3ac3eacfdc58b09eaefa6fc2616527dc3b181`。基础 DEB `out/base09/test8/release-clean/nexvia-base_0.23.0-base09-test8_amd64.deb`，SHA256 `eb3e6241e6087d371cbae93e911e04fc4a75a55b1444efd51e0f0e08c231be22`。仅 release-clean 中的 DEB 是固定制品；初次非洁净工作树构建另存且未进入 ISO。Debian 13.8 netinst SHA256 `3770c7a54890f7574a68a8b402e553806a81d6bccfb379554caad3a9a857931e`、离线仓1个基础包及132个依赖。构建、仓 manifest 及摘要均在 `out/base09/test8/`。
- UEFI / Legacy 实际隔离安装退出0，均有人工选盘、首次擦除取消、明确重新确认、未选盘哈希不变、离线完成及正常重启证据。日志 `out/base09/test8-{uefi,legacy}/install.log`。UEFI 来宾真实初次控制台绑定 LAN/WAN、HTTPS、默认 SSH 关闭、Chrome 初始化与登录刷新、Web 启用独立测试 SSH 公钥通过，DHCP 客户端实际取得地址、IPv4 HTTP 及 DNS 通过，计划性重启后实际 IPv6-PD、IPv4/IPv6/DNS 联合连通通过。
- 真实主 WAN 故障联合切换约26.82s，解除至联合回切约68.15s（95.41-27.26），原120秒/180秒门限仍成立。DNS 主故障切备用5.22s、两线 DNS 故障拒绝1.58s、备用恢复4.08s、主恢复6.12s，双栈 HTTP 独立可用，严格代理 host/update 未安装时拒绝且配置不变。证据 `smoke.jsonl`、`smoke.log`、`dns-only.log`、`strict.log`。专用隔离运行镜像 `nexvia-test-network:base09`，初始误用构建镜像的夹具失败记录保留；DNS 夹具最初 AAAA 无上游返回 REFUSED，随后文档地址触发既有重绑定保护，均属于测试数据问题；补齐正常 AAAA 响应的隔离 DNS 样例后实测脚本通过，未用真实公网。
- 真实系统版本：内核 `6.12.117+deb13-amd64`，启动参数 `ro quiet`，systemd 257.13-1~deb13u1、dnsdist 2.1.4-1~deb13u1、Unbound 1.26.3-0+deb13u1、dnsmasq-base 2.91-1+deb13u2、nftables 1.1.3-1、iproute2 6.15.0-1、ppp 2.5.2-1+1。8核心服务 active，未安装 NexProxy、Omnia、Docker。journald Storage=persistent/SystemMaxUse=256M、四类禁止整机休眠、重启后上次启动日志可读。真实 DEB 内部观测脚本 SHA256 与固定源码一致，formal 1次339ms（gateway/IPv4普通及绑定/IPv6/A/AAAA均 OK），idle 1次270ms（无主动探测），两者受控终止退出143、errors=0、持久文件齐全。原 AAAA 失败被准确记录 probe_failures=1；所有证据单独保留 `monitor-formal.*`、`monitor-retry-{formal,idle}.*`。Windows 外部实际 N3710 拓扑仍待用户验证。
- A轨 `BASE-09：基础系统集成、安装制品及隔离长稳` 2026-12-26 19:51:28 CST 正式开始，Boot ID `05bc8a5f-a60e-41ea-a5dc-9177f5727ad4`，计划不少于259200秒，独立 Docker 容器 `nexvia-base09-test8-uefi-runtime`（network none、restart no），独立 Windows PowerShell PID 4872，Windows 保活日志 `C:\Users\Wx\AppData\Local\NexVia-base09-test8-20261226`。按原3次故障计划及60秒采样执行，不调用 AI、不自动重启。状态查询 `tail -n 2 out/base09/test8-uefi/longstable.jsonl`，最终 `out/base09/test8-uefi/longstable-summary.json`、`longstable.exit`，宿主中断证据 `keeper-events.log`。实际结果待验，禁止把初次样本当作72h通过。

### B轨 N3710 用户手动安装及正式计时

使用上面唯一 test8 ISO，Windows 在复制后的文件执行 `Get-FileHash -Algorithm SHA256 <ISO文件>`。备份旧系统配置及证据，人工选择并确认 U 盘写入目标、实机系统盘，完成隔离离线安装。保持默认内核与硬件参数。先在本地控制台绑定实际 WAN/LAN MAC，若 WAN 上游仍为 10.10.10.1/24，LAN 可使用原实机 10.10.20.1/24 以避免网段重叠。隔离 LAN 客户端真实取得 DHCP 地址，再用 HTTPS 初始化管理员，按实际需求配置基础网络、启用隔离 LAN 维护 SSH。先核验版本、内核、双栈、DNS、上次启动 journal，完成必要计划性重启，然后在同一配置上开始计时。

固定制品已内置 `/usr/local/sbin/n3710-observe` 与 `/usr/share/nexvia/n3710-external.ps1`，无需另行覆盖脚本。下面的接口、上游网关、探测目标及 DNS 域名须按实际隔离拓扑预先确认；示例沿用历史实机参数，IPv6 未通时先记录并验证原因，不能把缺测计为成功。

```bash
dpkg-query -W nexvia-base
uname -r
cat /proc/cmdline
sudo journalctl --list-boots
sudo install -d -m 0700 /var/log/nexvia-longstable
VERSION=0.23.0-base09-test8
RUN=/var/log/nexvia-longstable/$(date -u +%Y%m%dT%H%M%SZ)
sudo systemd-run --unit=nexvia-n3710-longstable --property=Restart=no --property=RuntimeMaxSec=infinity \
  --setenv=NEXVIA_OBSERVE_WAN=enp4s0 --setenv=NEXVIA_OBSERVE_GATEWAY=10.10.10.1 \
  --setenv=NEXVIA_OBSERVE_IPV4=1.1.1.1 --setenv=NEXVIA_OBSERVE_IPV6=2606:4700:4700::1111 \
  --setenv=NEXVIA_OBSERVE_DNS=example.com /usr/local/sbin/n3710-observe "$RUN" "$VERSION" formal
sudo systemctl status nexvia-n3710-longstable --no-pager
sudo cat "$RUN/start.txt"
sudo tail -n 20 "$RUN/samples.log"
```

Windows 外部监测按实际连接测试 LAN 的接口选择 ifIndex、网关、IPv6 RA 默认网关和网关 MAC。以下示例在 PowerShell 中运行；先将三个交互读取值填为该实机 LAN 的实际参数。

```powershell
Get-NetAdapter | Select-Object Name,ifIndex,Status
$idx = [int] (Read-Host '连接 N3710 LAN 的 ifIndex')
Get-NetRoute -InterfaceIndex $idx -DestinationPrefix '::/0'
Get-NetNeighbor -InterfaceIndex $idx -IPAddress 10.10.20.1
$v6gw = Read-Host 'N3710 实际 IPv6 LAN 默认网关 fe80::...'
$mac = Read-Host 'N3710 实际 LAN 网关 MAC'
$script = '\\wsl.localhost\Ubuntu\home\miozen\projects\nexvia\scripts\base-longstable\n3710-external.ps1'
$ev = Join-Path $env:LOCALAPPDATA ('NexVia-N3710-test8-' + (Get-Date -Format yyyyMMdd-HHmmss))
$arguments = "-NoProfile -ExecutionPolicy Bypass -File `"$script`" -InterfaceIndex $idx -OutputDirectory `"$ev`" -Gateway 10.10.20.1 -GatewayMac $mac -IPv4Probe 1.1.1.1 -IPv6Probe 2606:4700:4700::1111 -IPv6Gateway $v6gw -DNSName example.com -RequireSSH"
Start-Process powershell.exe -ArgumentList $arguments -WindowStyle Hidden
Get-Content (Join-Path $ev 'start.json')
```

若 LAN 网关实际不同，替换上述两个 10.10.20.1；仅启用并确认 SSH 后使用 RequireSSH。以两套监测均有效开始、拓扑和候选锁定后的共同连续时段为 B 轨有效计时，168小时无故障才提交裁决。内侧日志 `$RUN/{start.txt,baseline.txt,samples.log,events.log,network-events.log,kernel-events.log,result.txt}`；外侧日志 `$ev/{start.json,samples.jsonl,events.jsonl,72h-observation.json,result.json}`。发生疑似失联，记录时间、显示器/键盘、电源键、WAN/LAN 指示灯及客户端链路状态，保留外部日志，恢复或重启后导出上一启动周期 journal 与内部采样，禁止自动重启掩盖失败。独立低干扰48h空载观测如需开展，使用之前的 idle 模式，另行记录，不替代168h。用户保持 Windows 交流供电与运行，外部脚本独立于 Codex，开发电脑断链/换接/监控中断不得计为实机连续有效网络验收。

## 6. 2026-12-29 test8 正式终态裁决

用户已确认固定 test8 的 `BASE-09：基础系统集成、安装制品及隔离长稳` 72h PASS，原始完整采样和故障注入保留。最终独立验收及当前源码准入状态见 [test8 正式验收报告](BASE09_TEST8_ACCEPTANCE_2026_12_29.md)。原启动及历史失败记录继续有效。
