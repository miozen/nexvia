# Antigravity 组件管理交付复审：AG-P1-02 APT 签名获取、出站及失败恢复（WIP）

基线 3c8f512，2027-01-02，SYS-03：组件管理中心、SYS-05：Debian 软件源及更新。

## 代码整改及真实复验

- 原问题 3c8f512 internal/appplatform/upgrade.go:261-299：APT 升级只设置通用代理参数，宿主按主机代理及自动检测可能覆盖；直接执行 apt-get install --only-upgrade，未核验登记版本、实际服务、恢复制品。
- 私有 APT 源、索引、缓存与方法目录，复用 Debian APT 的签名检查（包括 Debian 13 sqv）、HTTP/HTTPS 代理与依赖解析。明确 DIRECT 或 strict_proxy，清除继承的按主机代理、自动检测与不可信源配置；保留源文件原权限、拒绝网络源禁用签名，固定 ISO 已验证的 unsigned file:/opt/nexvia-repo 源不进入在线组件升级；禁止通过其他网络获取方法绕行。
- 先读取实际已安装包身份和版本，按签名索引获取唯一升级包，精确摘要预览和管理员确认，复验目标包版本/架构/保护路径，要求已登记摘要匹配的旧版本恢复制品。只允许独立组件包，依赖变更另行审查。dpkg 安装失败不走未指定出站的 apt-get -f 修复，真实服务/版本核验失败则恢复旧 DEB、systemd 运行态和登记数据，并保留上一个可用回退点。
- NexProxy 严格代理入口须实际进程就绪且当前配置 SHA256 与启动时一致，首条 mixed 规则无附加条件、选择器所有子成员均是明确代理节点，拒绝 direct、空组、循环、未知节点。统一通知及组件升级 IPC 使用同一个实际端点查询，严格代理缺失拒绝，组件接口仍受 BASE-D08 门禁。
- 实际独立标准 Debian KVM 中，签名本地 APT 仓（仅测试临时 GPG key，Debian 13 sqv）、独立 HTTP 代理、真实 dpkg/systemd。初装 v1.0.0-1，校验 APT per-host 代理/自动检测覆盖、禁用源及权限；strict_proxy 不可用拒绝、篡改 InRelease 拒绝、未确认摘要拒绝且初始版本保持；实际 v1→v2，真实 v3 服务启动失败后自动恢复 v2，手动回退 v1；实际 dpkg 版本、systemd 与登记状态核对通过。最终 strict_proxy 代理请求 16 次、direct 0 次，两个测试 PASS，来宾与外层独立容器退出 0。证据 /tmp/nexvia-compose-legacy-vm.NnxWfW/apt-vm.log，SHA256 a41f7c33385efb41eb8c4ad3626549c46ea97f9a8446b977c43a29283eef65cd。早期夹具不完整和 Debian 13 sqv 方法缺失均已修正并重跑。
- 最终全仓 cmd/internal race 34/34、Go build ./cmd/... 退出 0，证据 /tmp/nexvia-apt-upgrade.r5sbR6/{race-last.log,build-last.log}；Web typecheck、主界面及独立 NexProxy build 全部退出 0，无 chunk 警告，日志 /tmp/nexvia-p1-final.8xXHZZ/apt-final-*。固定 test9 和两台物理机未操作。

## 未关闭项与新增缺陷

本轮真实独立 Debian APT 获取、严格 HTTP 代理失败拒绝、签名拒绝、旧到新更新、运行失败补偿及手动回退具备 L4 子场景证据。完整 SYS-03：组件管理中心、SYS-05：Debian 软件源及更新 仍 WIP：真实 WAN 接口直出、线上 NexProxy 实际节点、真实浏览器操作、容量/inode/分卷峰值门禁及进程/电源中断恢复仍待。

| 编号 | 精确文件与依据 |
|---|---|
| AG-P0-02 扩展服务凭据投影 | cmd/nexvia-api/main.go:199-206，所有登录角色均可调用组件状态/来源列表；internal/appplatform/substore.go:146-180、internal/appplatform/ddns.go:259-295，响应直接携带磁盘 Compose YAML、Sub-Store 后端路径，来源配置 URL 亦可带令牌。需优先复验并整改角色投影及日志脱敏。 |
| AG-P1-04 配置事务 | 上轮已定位 internal/appplatform/host_driver.go 中 SaveAndApplyConfig 先保存配置，再解析和应用，失败存在状态分叉。 |
| AG-P1-05 通用 Compose 初装 | 上轮已定位普通初装对滚动标签的锁定与信任路径矛盾，多镜像在线升级已解决，通用初装尚需同等门禁。 |
| AG-P1-06 通用原生 DEB 依赖及状态 | internal/appplatform/host_driver.go:527-555 非 APT 专项路径仍会执行未绑定出站的 apt-get -f，忽略 systemctl 失败，需逐入口定向整改。 |
| AG-P1-07 Cloudflared 配置与实际运行 | internal/appplatform/cloudflared.go:130-159 token/config/env 分别写入，删除/环境文件写入错误被吞掉；需要核查真实 systemd 服务对 token/env 的消费及原子恢复。 |
| AG-P1-08 DDNS 参数与实际运行 | internal/appplatform/ddns.go:149-169 SaveDDNSConfig 仅写 config.json，CollectDDNSStatus:269-283 仍使用默认端口/同步时间，需复核真实 Compose 渲染和运行态。 |

下一阶段，先 AG-P0-02 扩展服务凭据边界，再 AG-P1-04、AG-P1-05、AG-P1-06 与各扩展服务逐项审查。继续保护固定 test9 BASE-09：基础系统集成、安装制品及隔离长稳 72h PASS 归档，BASE-10：N3710 实机测试及长稳 168h 仍在运行。不开正式 ISO、不合入 dev。
