# NexVia — HANDOFF

日期：2026-12-16
阶段：**四条独立研发轨道软件底座 + 三套 DEB（`nexvia-base`/`nexvia-omnia`/`nexproxy`）+ 离线本地仓 + UEFI/Legacy 双固件 `NexVia` ISO 配方构建与回读验证全部完成并合入 `dev`**（验收报告归档于 [INST_05_DELIVERY_VERIFICATION_REPORT.md](reviews/INST_05_DELIVERY_VERIFICATION_REPORT.md)；未擦除 N3710、未操作 J4125、未合入 `main`）。

## 当前 `dev` 集成全景

- **Track A（`APP-00`～`APP-06`）**：软件中心与应用扩展平台全序列 `L3` + 双视口真实浏览器闭环（`d475f3f`）；
- **Track D（`UI-REFINE` 核心）**：物理系统盘整体真实容量统计、`NexVia`/`NexProxy` 品牌统一与 OBJ-08 9 组术语精修（`0c8019f`）；
- **Track C（`INST-01`～`INST-05` 交付构建）**：`NexVia` UEFI/Legacy 引导品牌与防误擦盘（`264777f`）+ 实测产出 3 套 DEB、SHA256 离线仓与双固件回读通过的 `NexVia` 离线 ISO（本轮归档）；
- **Track B（`NexProxy` `D3` + `O01`/`O02`/`O04` 底座）**：`D3` 统一标识与无损迁移引擎（`1a7d226`）、`D56/D79` 故障探测、`sing-box` 通道选择与独立 `nexproxy_<ver>_amd64.deb`（`144f012`）。

## 下一步停止/推进点

1. **隔离 KVM `L4-Full` 完整断网安装与磁盘基线实测**：携带完整 Debian 13 离线 `pool/deps/*.deb` 闭包构建最终候选 ISO 并在 `nexvia-iso-qemu:trixie` 启动 QEMU 实测断网安装、整盘空间基线与运行健康；
2. **N3710 `L5` 物理机验收（需用户另行明确授权）**：审阅 `L4-Full` 报告后授权制作正式物理机安装 U 盘并在 N3710 实测中文控制台与冷启动。
