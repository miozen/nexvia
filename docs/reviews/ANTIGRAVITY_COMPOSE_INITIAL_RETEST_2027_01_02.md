# Antigravity 通用 Compose 初装、重新部署及离线镜像复验（WIP）

2027-01-02，基线 f921cab。SYS-03：组件管理中心、SYS-04：Docker 管理。

## 审查及整改

AG-P1-05 剩余问题。原基线 internal/appplatform/host_driver.go:566-652 初装在解析后要求 digest，同时允许滚动标签而没有实际镜像锁；部署入口不下载镜像，Docker load 接受任意路径且未绑定摘要，up 未等待所有服务就绪。失败时原始配置和已创建容器可能残留。web/src/core/SoftwareCenterPanel.vue:880-902、1144-1165 直接提交而无镜像确认。

- internal/appplatform/compose_install.go:21-306：初装及重新部署采用独立 staging，先隔离解析、检查网络/卷/端口归属，再为每个服务获取实际镜像身份。在线复用已验证 OCI HTTP 拉取及不可变本地标签；已存在的显式 digest 镜像可用于离线。严格出站由控制端从 NexProxy 获取端点，缺失时拉取明确失败。预览不加载镜像或写应用配置，按清单摘要确认后重新验证源 YAML、环境、解析结果、镜像和运行选择。成功启动使用 up --wait --pull=never --no-build，实际容器镜像身份核对后提交注册状态。
- internal/appplatform/compose_install_archive.go:28-155：离线 Docker save 归档复制至私有 staging，计算完整 SHA256，验证 manifest、配置摘要和服务覆盖，改写成摘要绑定的本地标签，避免导入覆盖其他应用滚动标签。确认后才 docker load，再核对镜像实际 ID。普通与 gzip Docker save 归档支持保留。
- internal/appplatform/config_transaction.go:142-216、compose_install.go:308-363：持久事务扩展源 YAML、旧回退点及初装候选身份，实际失败仅按精确 Compose 项目标签清理候选容器，恢复旧参数、源文件、环境、锁、注册与运行态。重部署保留旧版本实际镜像身份快照，人工停止语义保留。
- internal/appplatform/compose_install.go:365-399、host_driver.go:34-58：运行前检查真实 bind 源路径上的符号链接，根控制端真实 Compose 生命周期命令清理继承环境并明确使用 /dev/null 环境文件。普通参数键及控制字符校验和 dotenv 特殊字符转义；实际 LAN 地址从服务端配置统一获取。路径检查为启动时检查，容器拥有可写父目录时的并发路径替换仍待整体验证。
- web/src/core/SoftwareCenterPanel.vue:873-894 两套部署入口统一预览、镜像身份展示及管理员确认。HTTP 复用现有 /api/v1/apps/install，既有权限门禁保留。

## 独立 Debian KVM 真实复验

独立无外网 Legacy 开发来宾、真实 Docker、独立 loopback OCI registry 及 HTTP 代理夹具：

- TestIsolatedComposeInitialInstall：预览不注册或修改配置、坏代理拒绝、镜像摘要变化拒绝、实际双服务加载与正常启动、失败新装容器清理、已安装应用重新部署启动失败恢复原镜像及真实容器，代理 42 次、direct 0；实际 Docker save 离线归档独立标签加载与运行，期间无仓库请求；真实 bind 路径符号链接拒绝。
- 受影响真实双服务升级、顶层资源安全及配置事务故障注入再次复验。
- 最终 KVM 四个测试及外层容器退出 0，日志 /tmp/nexvia-compose-legacy-vm.NnxWfW/initial-vm.log，SHA256 b86a538b2e6175c87e77e5e747f5a5e40ebdf51e4843db463c143669494b1a9e。TestIsolatedComposeInitialInstall 15.17s、双服务升级 9.36s、解析 0.66s、配置事务 11.00s。
- 最终同一源码 go test -race -count=1 ./... 34/34 包通过，go build ./cmd/... exit 0、无编译警告，日志 /tmp/nexvia-compose-initial-final.5beS2Z/{race,build}.log，race SHA256 d7aa160d8e84a4d134d35559500b2b1deddcf3501082f13532af2ee957d491e2。前端同一 Web 源码 npm run typecheck、npm run build、npm run build:nexproxy 均 exit 0，无构建警告，日志 /tmp/nexvia-compose-initial-real.MqvFRU/{typecheck,web-build,nexproxy-build}.log。

本轮形成 AG-P1-05 L4 隔离子场景证据；完整浏览器角色交互、真实在线厂商仓库与实机/生产、进程强杀/断电、路径 TOCTOU 等剩余验收保留。未操作固定 test9/test8 长稳容器、N3710/J4125、正式 ISO 或合入 dev。固定 BASE-09：基础系统集成、安装制品及隔离长稳 72h PASS；BASE-10：N3710 实机测试及长稳 仍运行。

下一项 AG-P1-06 通用原生 DEB 依赖出站及实际状态，再 AG-P1-07 Cloudflared 配置与实际运行、AG-P1-08 DDNS 参数实效及 Antigravity 其他全部交付。
