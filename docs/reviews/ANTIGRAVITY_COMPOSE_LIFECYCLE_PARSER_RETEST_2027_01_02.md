# Antigravity Compose 生命周期解析与资源归属复验（WIP）

2027-01-02，基线 3028969。SYS-03：组件管理中心、SYS-04：Docker 管理。

## P0/P1 审查与整改

- AG-P0-04 延伸整改。基线 internal/appplatform/host_driver.go:559-652、959-1091、internal/appplatform/compose_upgrade.go:56-76 的初装、配置生效与升级解析仍以 root 直接调用真实 Compose。统一复用此前 dry-run 已真实验证的 Landlock、独立网络 namespace、低权限子进程。internal/appplatform/compose.go:319-426 支持独立工作目录、显式源/环境/镜像覆盖文件、项目路径及项目名，输出 stdout 与 stderr 分离；internal/appplatform/compose_upgrade.go:56-93 将实际 HostDriver 解析接入独立 worker。每个应用使用对应 nexvia-app-<app_id> 项目名。
- AG-P0-05 新增资源归属缺陷。原 internal/appplatform/compose.go:93-113 只反序列化 services、197-230 仅检查服务级 bind mounts。可使用顶层 local volume driver_opts bind 指向 /etc，external network 接入其他服务，configs/secrets 访问实际特权文件，或 container: 加入其他容器命名空间。internal/appplatform/compose.go:102-188 加入顶层 volume/network 归属及 driver 安全边界、外部资源拒绝、禁止外部容器卷继承和 namespace 接入。文件型 Compose configs/secrets 在安全资源验证与持久锁完整实现前暂拒绝；应用配置文件保留已有受管目录路径入口。已跟踪 bind 路径的符号链接和运行态再解析问题仍待审查。
- AG-P1-05 通用初装接口字段兼容。基线 internal/appplatform/host_driver.go:130-151 先以 GenericCompose.ComposeYAML 生成 manifest，Web 却将原始 compose_yaml 置于请求顶层（web/src/core/SoftwareCenterPanel.vue:886-897、1148-1159）。internal/appplatform/host_driver.go:142-156 先合并同义字段并对冲突输入拒绝，实际入口可到达安全解析。

## 实际复验

独立无外网 Debian KVM（专用 Legacy 开发副本），真实 Docker Compose 配置解析、HostDriver 安装入口及策略守卫：

- TestIsolatedHostComposeParserSecurity 0.80s PASS：真实 Compose 解析命名卷和默认网络并生成独立应用项目名；/etc/shadow 与 0644 的公开测试文件 env_file 均实际拒绝；真实解析后的恶意 local 卷 driver_opts、外部 network、外部 config、跨容器 namespace 均被策略拒绝；Web 拆分字段经过真实初装入口进入低权限解析并拒绝恶意配置。
- TestIsolatedDockerComposeUpgrade 10.52s PASS：双服务镜像真实更新及失败启动恢复，受影响解析链路重新复验。
- TestIsolatedComponentConfigTransaction 11.31s PASS：真实 Docker、systemd、只读文件系统及持久恢复子场景重新复验。
- 最终测试和外层独立容器退出 0，日志 /tmp/nexvia-compose-legacy-vm.NnxWfW/parser-vm.log，SHA256 d782bf3fdbb38825d1d38dc55680f54d860a9a4307c37b345e0000f361350900。

独立离线 Go 容器以同一源码 go test -race -count=1 ./... 34/34 包通过、go build ./cmd/... exit 0，无编译输出。日志 /tmp/nexvia-compose-parser-final.sc0mL9/{race,build}.log，race SHA256 2c83c5827752adbe75fb1b70dc3009efc2b4533e7202be682e75cd0273e2dca7。

## 遗留与下一步

AG-P1-05 当前仅字段与原始/生命周期解析、资源归属子场景具备 L4 证据。完整初装镜像身份确认、滚动标签闭环、严格出站、真实多镜像初装、初装失败及已有组件更新补偿、受管 LAN 绑定和 Web 联动继续 WIP，真实运行态 root 对已解析配置的外部引用和 bind 路径安全仍待复审。随后继续 AG-P1-06 通用原生 DEB 依赖出站及 AG-P1-07/08 扩展服务配置与实效。未修改前端。

固定 BASE-09：基础系统集成、安装制品及隔离长稳 72h 已 PASS；BASE-10：N3710 实机测试及长稳 仍运行。未访问两个固定长稳容器和物理机，未制作正式 ISO、未合入 dev。
