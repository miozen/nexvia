# NexVia 独立交叉审查专项整改实施清单

2027-01-01 用户确认，Codex 接续执行。基线：feature/omnia-nexproxy-migration 93a088c86ca90be647b0b137e6c04bd3d333eaca，基础集成 9373d16，Omnia 只读参考 78ad0860bf6959a59dc4211dd4a5f732a0156388。

用户确认统一采用模板管理代理策略组，不迁移独立策略组 UI；原 P1-02 撤销。ZA 固定内置 Zashboard v3.22.0；原 P2-02 撤销。审查基线为 P0 6、P1 20、P2 2，新增发现独立编号、保留原裁决。固定版本不接受任意同源资源替换。

## 第一批 P0 安全与授权边界整改（按序）

- [x] P0-01 Clash API 反代地址严格解析、目标及出站约束。
- [x] P0-02 固定 ZA 可信制品，禁止任意同源代码安装，检查默认包及旧资源迁移边界。
- [x] P0-03 规则集标签、文件真实路径与特权写入边界。
- [x] P0-04 所有角色凭据投影、脱敏及敏感响应。
- [x] P0-05 SYS-10：计划任务高风险动作角色、重新认证及事务互斥。
- [x] P0-06 sing-box 更新可信摘要及执行前校验。

第一批代码整改与定向复验已完成，参见 [P0 真实复验检查点](NEXPROXY_P0_RETEST_2027_01_01.md)。整体验收仍 WIP，高风险实际系统场景与后续 P1 联动验证保留。

## 第二批 P1 业务正确性与可靠性整改

- [ ] P1-01/03/04/10/11 节点、地区分组、规则集、转换与订阅并发。
- [ ] P1-05～09 配置唯一生效路径、原子应用、回退、核心就绪及 gRPC-Web。
- [ ] P1-12/13 ZA HTTP/WSS 安全、固定托管资源及 Cloudflared 兼容。
- [ ] P1-14～18 LOG-06：消息通知，WAN 状态机、持久化、出站、幂等及唯一入口。
- [ ] P1-19～21 SYS-10：计划任务，真实执行、备份、时区、补跑、去重及资源互斥。

第二批代码检查点及离线复验见 [P1 检查点](NEXPROXY_P1_RETEST_2027_01_01.md)。以上复选项保留未关闭，待真实核心、脚本兼容、网关及实际系统动作验证。

## 第三批 P2 优化和复验

- [ ] P2-01 前端构建体积警告。
- [ ] P2-03 OpenAPI 计数、方法权限和响应契约。
- [ ] 全仓 Go race、Web 类型与构建、OpenAPI、真实浏览器及独立 Debian 回归。

第三批代码及离线检查点见 [P2 检查点](NEXPROXY_P2_RETEST_2027_01_01.md)，构建警告关闭，路径计数纠正。方法/响应契约及浏览器和 Debian 待统一复验。

## Antigravity 全部交付的全面审查与整改

两个历史窗口分别为 5fd5caf..9373d16（12 提交、47 文件）及 f1c5fe8..0d263a9（55 文件）；9373d16..93a088c 的 NexProxy 增量已有审查基线。对照各交接报告及既有验收证据，从产品需求、后端/前端、权限、系统实效、失败恢复逐项审查，新增 P0/P1/P2 缺陷按严重度整改。

- [ ] SYS-03：组件管理中心、SYS-04：Docker 管理、SYS-05：Debian 软件源及更新、SYS-06：系统升级；DEB/Compose、真实生命周期、信任与更新、出站、备份回退及状态。
- [ ] DNS-02：自建 DNS（PaoPaoDNS）、EXT-01：Sub-Store、EXT-02：Cloudflared 隧道、EXT-03：DDNS 动态域名；真实运行、凭据、数据、来源、端口及隔离。
- [ ] SYS-09：管理账号及安全、NET-02：外网设置；test9 现场记录 01～07 根因及回归。
- [ ] 基础网络、路由分流、DHCP/VLAN、对象、IPv6、防火墙、DNS、监控诊断、日常运维、全局 Web UI。
- [ ] 新发现缺陷关闭，统一全量回归，更新验收追踪和接力记录。

组件管理首个安全整改检查点见 [组件安全复验](ANTIGRAVITY_COMPONENT_SECURITY_2027_01_01.md)，AG-P0-01 下载摘要确认、AG-P1-03 来源存储以及 AG-P1-02 包身份部分已实施，未关闭项从 AG-P1-01、AG-P1-02 剩余开始继续。

2027-01-02 AG-P1-01 真实 Debian KVM 多服务在线升级及启动失败补偿子项通过，参见 [Compose 检查点](ANTIGRAVITY_COMPOSE_UPGRADE_RETEST_2027_01_02.md)。继续 AG-P1-02、AG-P1-04、AG-P1-05 及其他全量审查；BASE-09：基础系统集成、安装制品及隔离长稳 固定 test9 72h 已用户确认并核对终态 PASS，BASE-10：N3710 实机测试及长稳 仍运行。

2027-01-02 AG-P1-02 APT 签名、严格代理、真实版本升级及自动/手动回退子项通过，参见 [APT 复验检查点](ANTIGRAVITY_APT_UPGRADE_RETEST_2027_01_02.md)。新增 AG-P0-02 扩展服务凭据投影优先，再 AG-P1-04～08 等，完整验收仍 WIP。

2027-01-02 AG-P0-02 凭据投影与 AG-P0-03 诊断归属及特权文件边界见 [扩展服务安全检查点](ANTIGRAVITY_EXTENSION_SECURITY_RETEST_2027_01_02.md)，真实独立 Debian KVM 探测及实际日志脱敏子项通过；继续 AG-P0-04 Compose 原始 YAML 特权解析隔离及后续配置事务。

2027-01-02 AG-P0-04 原始 YAML dry-run 特权解析隔离在独立 Debian KVM 实际验证通过，见 [Compose 校验隔离检查点](ANTIGRAVITY_COMPOSE_VALIDATION_RETEST_2027_01_02.md)。安装与更新解析路径及剩余真实验证仍 WIP。

2027-01-02 AG-P1-04 通用组件配置事务及失败回退独立 Debian KVM 子场景验证通过，见 [组件配置事务检查点](ANTIGRAVITY_CONFIG_TRANSACTION_RETEST_2027_01_02.md)。继续 AG-P1-05 通用 Compose 初装及其余交付审查；完整 L4 集成及后续成熟度待验收。

2027-01-02 AG-P0-04 生命周期解析延伸、AG-P0-05 顶层资源归属及 AG-P1-05 通用初装字段子项真实 Debian KVM 复验通过，见 [Compose 生命周期解析复验](ANTIGRAVITY_COMPOSE_LIFECYCLE_PARSER_RETEST_2027_01_02.md)。AG-P1-05 初装镜像与完整失败恢复继续 WIP。

2027-01-02 AG-P1-05 剩余通用 Compose 镜像初装、严格出站及失败补偿见 [真实初装复验](ANTIGRAVITY_COMPOSE_INITIAL_RETEST_2027_01_02.md)，继续 AG-P1-06 通用原生 DEB 依赖及状态、AG-P1-07/08；完整集成仍 WIP。

2027-01-02 AG-P1-06 原生 DEB 依赖出站、实际失败及状态恢复见 [真实依赖及状态复验](ANTIGRAVITY_NATIVE_DEB_DEPENDENCY_RETEST_2027_01_02.md)。继续 AG-P1-07 Cloudflared 配置与实际运行、AG-P1-08 DDNS 参数实效；完整验收保持 WIP。

## 执行和验收边界

每批真实验证、检查 diff、更新 CURRENT_PLAN/HANDOFF 与必要的验收追踪，提交并推送当前迁移分支，核对远端。中间未验收状态标 WIP。继续保护固定 test9 BASE-09：基础系统集成、安装制品及隔离长稳 72h、BASE-10：N3710 实机测试及长稳 168h 和原 test8 证据；禁止触碰两个长稳容器、操作物理机、制作正式 ISO、合入 dev 或基础集成分支。BASE-D08、D56/D79、原产品边界不变；区分 L3、L4、L5、L6，保留真实环境限制。
