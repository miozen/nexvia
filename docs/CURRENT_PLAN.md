# Nexvia — CURRENT_PLAN

版本：2026-12-13，已将 **M3：可选组件管理中心、扩展服务与监控/诊断/日志运维** 与 **OM-1：Omnia 独立代理组件 Go 核心守护进程与 `sing-box` 生命周期底座** 合入 `dev`（`ed943f7`），并通过独立分支与 `git worktree` 并行完成 **M4：系统升级回退、`age` 加密备份/恶意归档防护/跨机恢复与离线控制台救援**（`feature/m4-upgrade-rescue`）与 **OM-2：Omnia Go 原生订阅转换引擎（`convert/`）与节点管理重写**（`feature/omnia-convert-engine`），双分支均通过本地 `go test -race` 与 N3710 Debian 13.8 实机联合端到端校验。

## 当前任务（并行双线均已完成，`M4-D01`）

1. **M4：系统升级回退、`age` 加密备份/恶意归档防护/跨机恢复与离线控制台救援**（分支 `feature/m4-upgrade-rescue`）：
   - `internal/upgrade`：`SYS-05` Debian Stable APT 源/签名/双内核保留守卫、`SYS-06` 纯 UI 零断流符号链接原子切换与控制面健康检查失败自动回滚、`T05-09` 错架构/摘要/J4125 512 MiB 磁盘安全余量及中断 `UNKNOWN` 状态；
   - `internal/backup`：`SYS-08` `filippo.io/age v1.4.0` scrypt 认证加密解密、7 份保留策略、严格恶意 `.tar.gz` 隔离校验（拒绝 `../` 路径遍历、绝对路径、符号链接、硬链接、FIFO 与设备节点）、异构网卡重映射（`eth0..3 -> enp1s0..4`）及 `D75` 基础/可选组件独立备份边界；
   - `internal/initwizard`：`SYS-07` 离线首次引导状态机（默认 `10.10.10.1/24`、禁止默认/弱密码、WAN/LAN 网段冲突拦截、未绑定端口静默、可选组件默认缺失）；
   - `cmd/nexvia-rescue`（`0.4.0-m4`，`7.5M` 静态）：新增 `SYS-11` 离线本地控制台 `emergency-enter` / `emergency-exit`（`manual_emergency` 不因超时或重启自动退出）及离线 `decrypt-verify`。
2. **OM-2：Omnia Go 原生订阅转换引擎（`convert/`）与节点管理重写**（分支 `feature/omnia-convert-engine`）：
   - `internal/omnia/convert`：纯 Go 零外部依赖实现规范 `NodeIR`、Base64/明文 URI（`ss://`/`vless://`/`trojan://`/`vmess://`/`hysteria2://`）+ Clash YAML + `sing-box` JSON + 表单解析、正则过滤/改名/去重/区域自动打标/排序算子、`sing-box 1.15` outbounds 渲染与 Golden Fixture 回归测试；
   - `internal/omnia`（`nexvia-omnia 0.2.0-om2`，`7.6M` 静态）：接入 `convert_subscription` 与 `list_nodes` UDS 动作，以及独立 `/var/lib/nexvia-omnia/nodes.json` 节点快照持久化。
3. **N3710 Debian 13.8 实机联合端到端校验**：实测 WSL2 生成的 `.age` 加密备份在 N3710 跨机解密校验通过、离线 `manual_emergency` 重启不自动退出、`nexvia-omnia` 5 协议订阅转换经真实 `sing-box v1.15.0-beta.1 check` 通过（`M4_OM2_N3710_E2E: PASS`，`MGMT invariance: True`）。

## 状态

- [x] G1～G5 PoC（`27e164b`）、M0 工程蓝图（`405b829`）、M1 基础网络控制面（`1636fbd`）、M2 平台 Web 网关与 Vue 3 离线 SPA（`69999ff`）、M3 可选组件管理中心与运维监控 + OM-1 Omnia 独立 Go 守护进程底座（`ed943f7`）均已合入 `dev`。
- [x] **M4：系统升级回退、`age` 加密备份/恶意归档防护/跨机恢复与离线控制台救援**（`feature/m4-upgrade-rescue`）与 **OM-2：Omnia Go 原生订阅转换引擎（`convert/`）与节点管理重写**（`feature/omnia-convert-engine`）双线交付并通过 N3710 实机校验。
- [ ] **待用户授权放行**：将 `feature/m4-upgrade-rescue` 与 `feature/omnia-convert-engine` 合入 `dev` 并做集成回归，随后并行推进 **M5：DEB 离线打包、本地组件仓、Debian 13 定制 ISO 与双机交付验收** 与 **OM-3：Omnia 运行时业务（Profile/规则集/内部 DNS/面板诊断/通知与独立备份）**。

## 精确下一步

1. 等待用户授权将 `feature/m4-upgrade-rescue` 与 `feature/omnia-convert-engine` 依次合入 `dev` 并执行全量集成回归；
2. 授权并行启动 **M5：DEB 离线打包、本地组件仓、Debian 13 定制 ISO 与双机交付验收**（`feature/m5-packaging-iso`）与 **OM-3：Omnia 运行时业务（Profile/规则集/内部 DNS/面板诊断/通知与独立备份）**（`feature/omnia-runtime-ops`）。
