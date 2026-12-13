# Nexvia — HANDOFF

日期：2026-12-13
阶段：**并行完成 M4（系统升级回退、`age` 加密备份/恶意归档防护/跨机恢复与离线控制台救援）与 OM-2（Omnia Go 原生订阅转换引擎（`convert/`）与节点管理重写）**（分支 `feature/m4-upgrade-rescue` 与 `feature/omnia-convert-engine`，等待授权合入 `dev` 并并行推进 M5 + OM-3）。

## 事实及证据
- **M3 + OM-1 合入基线**：`feature/m3-components-ops` 与 `feature/omnia-core-contract` 已合入 `dev`（`ed943f7`）并推送至 `origin/dev`，全量 Go `-race`（11 包）、`check_docs.py --mode all`（`links=120`）与 `unittest`（10/10）全绿。
- **M4（`feature/m4-upgrade-rescue`）交付**：引入 `filippo.io/age v1.4.0`，完成 `internal/upgrade`、`internal/backup`、`internal/initwizard` 与 `cmd/nexvia-rescue`（`0.4.0-m4`，`7.5M` 静态），`go test -race` 全绿。
- **OM-2（`feature/omnia-convert-engine`）交付**：完成纯 Go 零外部依赖的 `internal/omnia/convert/` 与 `internal/omnia` 节点快照持久化及 UDS 动作（`nexvia-omnia 0.2.0-om2`，`7.6M` 静态），`go test -race` 全绿。
- **N3710 Debian 13.8 联合实机校验**：`M4_OM2_N3710_E2E: PASS`（跨机 `age` 解密 `wsl2-dev-host -> N3710` 通过、离线 `manual_emergency` 重启不自动退出、5 协议订阅转换经真实 `sing-box v1.15.0-beta.1 check` 通过、`MGMT invariance: True`）。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`，`public`），工作树 `~/projects/nexvia`。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `ed943f7`；并行任务分支 `feature/m4-upgrade-rescue` 与 `feature/omnia-convert-engine`（最新提交与远程 CI 状态见本轮六部分汇报）。

## 当前阻塞及下一步
1. 用户授权将 `feature/m4-upgrade-rescue` 与 `feature/omnia-convert-engine` 合并至 `dev` 并做集成回归；
2. 授权并行启动 **M5：DEB 离线打包、本地组件仓、Debian 13 定制 ISO 与双机交付验收**（`feature/m5-packaging-iso`）与 **OM-3：Omnia 运行时业务（Profile/规则集/内部 DNS/面板诊断/通知与独立备份）**（`feature/omnia-runtime-ops`）。
