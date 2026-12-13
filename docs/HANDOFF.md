# Nexvia — HANDOFF

日期：2026-12-13
阶段：**G1～G5 PoC 正式收口（`dev` `27e164b`）；M0 正式技术选型收敛、核心工程蓝图与 `Omnia` Debian 独立迁移设计已完成**（分支 `feature/m0-blueprint`，等待用户审阅确认并授权启动 M1 正式研发）。

## 事实及证据
- **PoC 全量收口基线**：`poc/g1-network`～`poc/g5-delivery-ops` 全部 5 组 PoC 均已合入 `dev`（`27e164b`），`G1～G5` 全量 WSL2 集成回归、文档检查与单元测试全通过；证据归档于 [evidence/poc-01](../evidence/poc-01/INDEX.md)～[evidence/poc-05](../evidence/poc-05/INDEX.md)。
- **M0 蓝图与迁移设计（`POC-D24`）**：
  - 核心文档：[IMPLEMENTATION_BLUEPRINT.md](IMPLEMENTATION_BLUEPRINT.md) v1.0；
  - 已完成 `miozen/Omnia` `dev`（`78ad0860bf6959a59dc4211dd4a5f732a0156388`，154 文件）只读结构盘点，明确 `convert/` + `core/` 纯 Go 移植、`systemd` + 方案 A `ns_proxy` 替代 `procd`、`/var/lib/nexvia-omnia/` 替代 UCI（守住 `D75` 独立备份）、UDS `/run/nexvia/omnia.sock` 替代 `rpcd`、10 个 Vue 3 统一主题页面与独立 `nexvia-omnia.deb` 打包；
  - 已确立 4 进程特权分离（`nexvia-api` 非特权、`nexvia-ctl` UDS 白名单执行器、`nexvia-rescue` 独立 120s 回退/救援、可选 `nexvia-omnia`）与 M1～M5 研发路线图。
- **尚未覆盖并留待 M1～M5 / 发布准入阶段**：真实宽带（`P`）、正式 Vue 前端真实浏览器多分辨率渲染、完整离线 ISO 安装与硬断电、J4125（i226 / 16GB）双机生产验收；尚未编写正式业务代码。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`，`public`），工作树 `~/projects/nexvia`。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `27e164b`；当前任务分支 `feature/m0-blueprint`（最新提交与 CI 状态见本轮六部分汇报）。

## 当前阻塞及下一步
1. 等待用户确认 [IMPLEMENTATION_BLUEPRINT.md](IMPLEMENTATION_BLUEPRINT.md)；
2. 获授权后合并 `feature/m0-blueprint` 至 `dev`，创建 `feature/m1-base-network` 正式启动 **M1（基础网络控制面与 120s 保护）** 研发。
