# Antigravity Compose 校验隔离复验（WIP）

2027-01-02，基线 0a1f2f9。SYS-03：组件管理中心、SYS-04：Docker 管理。

## P0 安全缺陷及整改

AG-P0-04 Compose 原始 YAML 特权解析。原基线 internal/appplatform/compose.go:282-323 直接由控制端执行 Docker Compose config，cmd/nexvia-ctl/main.go:1892-1926 接收原始 YAML。Compose 的 env_file 与 include 可以读取部署目录外文件或发起外部请求。此前临时将原始 YAML 校验限制为超级管理员。

本轮将 dry-run 交给独立子进程。internal/appplatform/compose.go:284-352 建立仅供本次校验使用的私有目录、复制 YAML 和显式环境文件、清空继承环境、移除 root 身份并创建独立网络 namespace；超时终止进程组。cmd/nexvia-ctl/main.go:49-55 提供专用 worker 入口，internal/appplatform/compose_validation_linux.go 对真实 Compose CLI 实施 Landlock ABI >= 3 文件系统权限限制、no_new_privs，失败直接返回。可读执行范围包括标准系统二进制与库目录、必要的运行时文件；仅私有工作目录持有常规写权限。现阶段保留原始 YAML 超级管理员门禁，部署和更新解析路径另行审查。

## 实际验证

独立无外网 Debian KVM（专用 Legacy 开发测试副本），通过实际 root nexvia-ctl UDS 调用 app_compose_validate，真实 Docker Compose config 执行结果：

- 普通 Compose 文件实际获准。
- /etc/shadow 的 env_file 注入拒绝。
- 来宾 /tmp 中 0644 的带密值文件 env_file 注入拒绝，没有暴露标记值。
- 远程 include 拒绝，同一来宾的 HTTP 夹具收到 0 次请求。
- TestIsolatedComposeValidationSandbox PASS，1.44 秒，测试 exit 0。日志 /tmp/nexvia-compose-legacy-vm.NnxWfW/compose-sandbox-vm.log，SHA256 3183c3467e6dad1bb857a34170a41cdbd357b051f97a6dc04674d2ff61b5203f。来宾已正常结束；早期 Python 探针因来宾未装 Python 退出 127，已用实际 Go 探针替换并重跑。

- 独立无网络 Go 构建容器，使用同一源码快照，go test -race -count=1 ./... 34/34 包通过，exit 0；go build ./cmd/... exit 0，无编译输出。日志 /tmp/nexvia-compose-sandbox-retest.CGdK7N/{race,build}.log，race 日志 SHA256 85951ee7630c2304e45e585bef248bb95005f95af9ccf22fe7de8ac3768abfbb。本批仅后端变动，上一检查点的两前端构建与类型检查通过。

## 尚待关闭

上述仅为 L4 dry-run 隔离子场景证据。实际 DEB systemd 入口、路径引用兼容性、资源限制、安装与更新完整解析及配置事务仍待复验。AG-P1-04 配置事务、AG-P1-05 通用 Compose 初装以及其余交付仍 WIP。固定 BASE-09：基础系统集成、安装制品及隔离长稳 72h 已 PASS；BASE-10：N3710 实机测试及长稳 仍运行。本轮未访问长稳容器、物理机、正式 ISO 或合入 dev。
