# NexVia — HANDOFF

日期：2026-12-16
阶段：**已完成全部四条研发轨道核心集成并通过 `INST-05` `L4-Full` 隔离 KVM 断网全流程安装、冷启动与整盘容量基线实测，正式提交 N3710 物理机验收候选版本**（报告归档于 [INST_05_DELIVERY_VERIFICATION_REPORT.md](reviews/INST_05_DELIVERY_VERIFICATION_REPORT.md)；已停止等待用户单独授权 N3710 物理机安装测试；未擦除 N3710、未操作 J4125、未合入 `main`）。

## N3710 物理机验收候选版本摘要

- **候选离线 ISO**：`nexvia-0.20.0-rc1-debian13-amd64.iso`（本地暂存于 `/tmp/nexvia-l4full/nexvia-0.20.0-rc1-debian13-amd64.iso`）
- **SHA256**：`2a2eeafaa87f4fb7584b364e9bf735dd067f025a21242c25db4d187e2035b047`
- **内置离线仓**：`nexvia-base`（11M）、`nexproxy`（3.6M，默认不装）、`nexvia-omnia`（3.5M，默认不装）+ 166 个 Debian 13 离线依赖包（67.5 MB）。
- **`L4-Full` 实测结论**：
  - Part A 完全断网 KVM 安装（`restrict=on`）：交互选盘、防误擦盘取消返回、显式确认擦盘与离线安装全部 **PASS**（3m54s）；
  - Part B 安装盘冷启动：GRUB `*NexVia GNU/Linux`、7/7 核心 systemd 服务 `active`、本地控制台绑定 `ens3` 继承至 HTTPS 443 初始化、SSH 默认关闭、零可选组件预装、`/api/v1/apps/entries` 正常、洁净整盘占用 **0.83 G / 20.0 G（4.5%）** 全部 **PASS**。

## 停止点与待用户单独授权事项

1. **N3710 `L5` 物理机验收（需用户明确授权）**：将候选 ISO 写入安装 U 盘并在 N3710 执行实机交互式安装、物理显示器 `fbterm` 中文控制台与冷启动验收。
2. **严禁未经授权的操作**：擦盘/安装 N3710、操作 J4125 生产设备、合并 `main` 或对外正式发布。
