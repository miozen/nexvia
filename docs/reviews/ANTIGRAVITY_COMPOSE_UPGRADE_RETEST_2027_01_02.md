# Antigravity 组件管理交付复审：AG-P1-01 多服务 Compose 升级与回退（WIP 检查点）

基线 7766b8b，2027-01-02；SYS-03：组件管理中心、SYS-04：Docker 管理。保持 BASE-D08 服务端写门禁。

## 实际整改及验证

- 原始问题 7766b8b internal/appplatform/upgrade.go:202-237：多个服务只将最后一个镜像 TAR 与 SHA 传给安装执行器，且覆盖原滚动标签导致旧配置可能指向新镜像。
- 逐服务解析真实 Compose JSON，以原已安装文件及环境变量为唯一源，下载全部不同镜像并核对各 manifest/config/layer；支持匿名 Registry Bearer token 及 OCI/Docker 多平台索引选择 linux/amd64，子 manifest 摘要与实际配置平台校验。
- 在线升级先预览配置与全部镜像标识摘要，再交由管理员确认精确 SHA256。执行时复核来源及实际应用配置是否变化；每个镜像载入内容专用本地引用并回读实际 Docker image ID；保留原始 YAML，生成锁定的生效文件及镜像标识。启动或重新配置时检查生效引用与已验证标识；升级失败自动恢复上一状态及已有回退点，失败恢复错误不再伪报成功。
- 真实 Docker Compose 2.40.3 解析、本地 HTTP Registry 及模拟 Docker Engine 验证多镜像预览、未确认拒绝、第二个镜像装载失败、启动失败补偿、最终镜像绑定、篡改拒绝及手动回退，PASS。模拟 Engine 的结果仅用于代码定向回归。
- 专用 Docker daemon 在独立用户/PID/挂载/网络命名空间真实加载 OCI 镜像及核对 image ID，PASS。该环境双服务启动被 cgroup mkdir /sys/fs/cgroup/docker 权限拒绝，保留失败证据 /tmp/nexvia-compose-upgrade.fVCQeo/docker-compose-final.log；改用独立标准 Debian KVM 来宾复验。
- 实际 Debian KVM 来宾由已正常关机的独立 test9 Legacy 安装冒烟磁盘副本启动，使用本地 DEB 安装 Docker Engine 26.1.5、Compose 2.26.1，容器网络 none、来宾内 Registry loopback，未使用固定 UEFI 长稳磁盘。实际执行 Bearer/index 拉取、Docker load、两个服务初始旧镜像启动、均升级新镜像、后续 worker 使用不存在启动命令引入真实 OCI 启动失败、自动恢复至升级前两份镜像、实际容器 image ID 与应用登记数据一致。两项测试 PASS，测试与外层 KVM 容器退出码均为 0。原始日志 /tmp/nexvia-compose-legacy-vm.NnxWfW/compose-vm.log，SHA256 2924224c92a98d80ad251e694c939576a2860702740b253eb42c71b69881c807，另有 docker-install.log。真实 L4 子场景证据，仅适用于本项开发候选，并非完整 SYS-03/SYS-04 阶段验收。
- 最终 Go build ./cmd/... 退出 0、全仓 cmd/internal race 34/34 测试包退出 0、OpenAPI 零差集（226 路径），证据 /tmp/nexvia-compose-upgrade.fVCQeo/{race-final.log,build-recheck.log}。Web typecheck、主 UI build、独立 NexProxy build 退出 0，无 chunk 警告；日志 /tmp/nexvia-p1-final.8xXHZZ/compose-final-*。真实浏览器操作及完整接口门禁解除另行验收。

## 未关闭项与新增发现

- AG-P1-01 多服务在线升级和真实启动失败补偿子项已验证；进程/电源中断后的自动恢复、容量及长期数据恢复属于完整生命周期验收，仍 WIP。
- AG-P1-02（SYS-03：组件管理中心、SYS-05：Debian 软件源及更新），APT 升级实际出站隔离、签名与目标包、回退及状态一致性继续优先整改。
- AG-P1-04（SYS-03：组件管理中心），internal/appplatform/host_driver.go:916-925，配置应用先写应用状态与 .env，再验证解析和执行，部分写盘错误被吞掉；有失败时状态分叉风险。本轮对已验证镜像的 re-resolve 保留实际标签与身份并在启动前拒绝不一致，完整配置事务与失败回退待处理。
- AG-P1-05（SYS-03：组件管理中心），internal/appplatform/host_driver.go:549-562 与 internal/appplatform/compose.go 的守卫中 RequirePinnedDigest=true 优先于 AllowMutableTag=true，常用官方滚动标签普通部署仍被拦截；通用初装须走明确摘要预览及验证装载，保持未受信任镜像的风险确认门禁。
- 现有启动中断任务协调仅标记 INTERRUPTED（internal/appplatform/lifecycle.go:183-211），缺真实三方恢复。统一验证必须覆盖电源/进程中断、备份/回退及真实状态，不能由本轮运行中故障注入替代。

固定 test9 BASE-09：基础系统集成、安装制品及隔离长稳 72h，用户确认 PASS，终态归档见 [summary](BASE09_TEST9_LONGSTABLE_SUMMARY_2027_01_02.json)（固定源码 e051e8f，非本开发分支）；BASE-10：N3710 实机测试及长稳 168h 仍运行。本轮未操作固定两个长稳容器、物理机、正式 ISO 或合入 dev/基础集成。
