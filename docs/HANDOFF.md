# NexVia — HANDOFF

日期：2026-12-16
阶段：**已完成 Track A（`APP-00`～`06`，`d475f3f`）、Track D（`UI-REFINE` 核心，`0c8019f`）与 Track B 前置阶段 `NexProxy` `D3` 统一标识与无损兼容迁移底座（分支 `feature/nexproxy-d3-migration` 已合入 `dev`）**（未重建 ISO、未擦除 N3710 或操作 J4125、未合入 `main`）。

## 本轮 Track B（`NexProxy` `D3` + 详细设计）完成摘要

1. **`D3` 正式内部标识契约**：在 [contract.go](../internal/contract/contract.go) 保留旧 `Omnia*` 兼容常量的同时新增全部 `NexProxy*` 正式标识常量（`nexproxy`、`nexproxy.service`、`/run/nexvia/nexproxy.sock`、`/var/lib/nexvia/apps/nexproxy`、`/etc/nexvia/apps/nexproxy`）。
2. **无损兼容迁移与故障回退引擎**：新增 [migration.go](../internal/omnia/migration.go) 与 [migration_test.go](../internal/omnia/migration_test.go)，实现双 Socket 单实例防重复硬拒（`ERR_NEXPROXY_DUPLICATE_INSTANCE`）、迁移前 SHA256 tar.gz 快照备份、逐文件读回校验、中途故障注入自动清理半成品并零损保留旧数据，以及幂等重复执行。
3. **统一守护进程入口与详细设计**：新增 [cmd/nexproxy/main.go](../cmd/nexproxy/main.go)（默认启用自动无损迁移并监听 `/run/nexvia/nexproxy.sock`）与 [NEXPROXY_DETAILED_DESIGN.md](NEXPROXY_DETAILED_DESIGN.md)（细化 `O01`～`O04` 实施路径）。

## 下一步推进计划（已获连续研发授权）

- 推进 **Track C（`INST-01`～`05` 安装与交付专项：`NexVia` ISO 引导品牌、中文离线安装向导、本地控制台中文/英文回退、物理网口绑定与 Web 初始化继承、隔离 KVM `L4-Full` 离线安装及整盘空间峰值基线实测）**，随后按授权完成 `O01`～`O04` 业务闭环并提交 N3710 正式物理机验收候选版本。
