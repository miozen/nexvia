# Antigravity 组件管理交付安全整改阶段接力检查点（WIP）

基线 b12a49d；SYS-03：组件管理中心、SYS-04：Docker 管理、SYS-05：Debian 软件源及更新、SYS-06：系统升级。全面增量审查仍在进行。

| 编号 | 问题及原始证据 | 当前处理 |
|---|---|---|
| AG-P0-01 | b12a49d internal/appplatform/upgrade.go:290-330，下载后自算 SHA 并自动确认风险，未绑定管理员实际确认 | 新增 DEB 只检查的 preview 请求、检查包身份/路径、展示版本与 SHA256、管理员确认精确摘要后才允许安装；第二次下载摘要变化拒绝。源发布方独立可信摘要/签名进一步强化仍待复核。 |
| AG-P1-01 | b12a49d internal/appplatform/upgrade.go:190-226，多个 Compose 镜像只传最后一个 TAR，运行镜像与报告可能不一致 | 2027-01-02 在线多服务升级及真实启动失败补偿子场景已在独立 Debian KVM 验证通过，完整退出及断电恢复保留 WIP，参见 [复验记录](ANTIGRAVITY_COMPOSE_UPGRADE_RETEST_2027_01_02.md)。 |
| AG-P1-02 | b12a49d internal/appplatform/upgrade.go:235-266，APT 可传任意包名，状态与出站未完整核实 | 已限制合法 Debian 包名、必须绑定组件登记身份且拒绝核心包。2027-01-02 真实独立 Debian KVM 签名 APT 获取、严格代理、实际版本回读及启动失败补偿和手动回退已通过，见 [复验](ANTIGRAVITY_APT_UPGRADE_RETEST_2027_01_02.md)；真实 WAN、全生命周期和容量验收仍 WIP。 |
| AG-P1-03 | b12a49d internal/appplatform/update_source.go:77-97、166-205，损坏/读取失败回默认且缺互斥 | 源配置显式错误、跨实例进程内读改写互斥、原子权限 0600 保存，破损文件保持原始数据，控制 API 与 Cloudflared 状态报告错误。 |

独立 Debian 容器 --network none --pull=never --rm，最终源码编译的 appplatform.test 执行五项 PASS（源重置/损坏负向、严格代理无静默降级、未确认及错误 SHA 拒绝、实际 dpkg 全新安装 v1→升级 v2→回退 v1→卸载）。日志 /tmp/nexvia-ag-security.nduwiS/debian-final.log，Go ./cmd/... 编译退出0。该证据仅涵盖独立组件 DEB 子路径，完整 SYS-03：组件管理中心及扩展服务仍 L2/WIP。API/UDS 的 BASE-D08 门禁保留。

下次从当前任务分支继续，先核对 HEAD/origin、未追踪 Zone.Identifier、手册与候选门禁。优先 AG-P1-01、AG-P1-02 剩余、其他组件更新/回退、P1 真实核心与外部网关等未关项目，再依归档清单检查 Antigravity 两个历史窗口全部交付及统一全量验证。禁止操作长稳容器和物理机、正式 ISO、合入 dev 和基础集成分支。
