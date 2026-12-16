# NexVia — HANDOFF

日期：2026-12-16
阶段：**已完成四条并行轨道的关键软件与集成里程碑并全部合入 `dev`**：
- **Track A（`APP-00`～`APP-06`）**：全部完成 `L3` 软件与双视口真实浏览器端到端验收（`d475f3f`）；
- **Track D（`UI-REFINE` 核心）**：系统盘整体真实容量统计（去重 Overlay/bind mount/tmpfs 与跨盘分离）、`NexVia`/`NexProxy` 品牌统一与 OBJ-08 术语精修完成（`0c8019f`）；
- **Track B（`NexProxy` 前置 `D3` + 详细设计）**：`D3` 正式内部标识、无损兼容迁移与故障回退引擎、`cmd/nexproxy` 与 `NEXPROXY_DETAILED_DESIGN.md` 完成（`1a7d226`）；
- **Track C（`INST-01`～`INST-04`）**：`NexVia` UEFI GRUB + Legacy ISOLINUX 引导品牌（中文默认 + 英文回退 + 串口 ttyS0 + 救援模式）、`preseed-nexvia.cfg` 防误擦盘与 `GRUB_DISTRIBUTOR="NexVia"`、`InitWizard.vue` 品牌与 HTTPS 提示及 `TestINST01To04BrandingAndSafetyInvariants` 门禁全部落地（本轮合入 `dev`）。

## 严格保留未越界事项

- 未重建/烧录物理机 ISO，未擦除 N3710，未操作 J4125 生产设备，未修改原 `miozen/Omnia` 仓库，未合入 `main`。

## 下一步推进计划

1. **Track B 后续（`O01`～`O04`）**：按 [NEXPROXY_DETAILED_DESIGN.md](NEXPROXY_DETAILED_DESIGN.md) 完成 `NexProxy` 完整代理业务迁移与独立 `nexproxy` DEB 打包；
2. **Track C 收官（`INST-05`）**：在隔离 KVM 中基于最新洁净 `dev` 构建离线 ISO，完成 `L4-Full` 断网安装、整盘空间基线记录与验证，形成 **N3710 正式物理机验收候选版本**后提请用户授权实机安装测试。
