# Nexvia — 后续专项实施计划（APP / NexProxy / INST / UI-REFINE）

版本：v1.0｜日期：2026-12-16｜分支：`feature/app-platform-design`（基于 `dev` `391c01b`）
配套架构：[APP_ARCHITECTURE.md](APP_ARCHITECTURE.md)｜接入契约：[APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md)｜缺陷与缺口追踪：[FEATURE_GAP_MATRIX.md](FEATURE_GAP_MATRIX.md)

本计划建立四条清晰解耦、职责边界明确的独立研发轨道，确保软件中心扩展架构、代理业务迁移、离线安装体验与界面产品化精修可以有序推进且互不污染。

---

## 1. 四条独立研发轨道与并行依赖关系

```mermaid
flowchart LR
  DEV["dev 基线 (391c01b / UI-ALIGN 完成)"]
  APP01["APP-01 契约冻结 (本轮设计)"]
  APP02["APP-02 软件中心与通用生命周期"]
  APP03["APP-03 通用 Compose 编排"]
  APP04["APP-04 在线/离线安装与更新"]
  APP05["APP-05 服务入口/权限/出站/能力联动"]
  APP06["APP-06 示例自研应用零核心修改验收"]

  NP["NexProxy 专项 (原 PRF-04 O01~O04)"]
  INST["INST-01~05 引导品牌/中文安装/实机验收"]
  UIR["UI-REFINE 逐页面产品化精修与真实整盘统计"]

  DEV --> APP01
  APP01 --> APP02 --> APP03 --> APP04 --> APP05 --> APP06
  DEV --> NP
  APP01 -. "外围集成遵循 APP-01 契约" .-> NP
  DEV --> INST
  DEV --> UIR
```

- **可并行关系**：
  - `NexProxy` 内部业务迁移（`PRF-04`：`O01`–`O04`）可与 `APP-02`～`APP-04` 独立并行开发；涉及软件中心安装、菜单注册与能力授权的外围集成遵循冻结后的 `APP-01` 契约。
  - `INST-01`～`INST-04`（ISO 引导品牌、中文安装向导、首次启动控制台与 Web 初始化配置继承）可独立于 `APP` 推进；若希望在 `INST-05` 实机验收时一并携带新版软件中心，可在 `APP-06` 合入 `dev` 后制作正式 `L5` ISO。
  - `UI-REFINE` 可按独立小批 PR 与上述轨道并行，但严禁把 `UI-ALIGN` 通过等同于 `UI-REFINE` 已完成。

---

## 2. 轨道一：APP 应用扩展专项（`APP-00`～`APP-06`）

| 阶段代号与中文名称 | 核心目标与交付内容 | 前置依赖 | 阶段退出门禁 |
| --- | --- | --- | --- |
| **`APP-00`：现有能力与应用架构审查** | 完成组件/Docker/DEB/本地仓/API/CTL/UI/出站/DNS/备份定向审查与对照矩阵 | `dev` (`391c01b`) | 已于本轮完成（见 [APP_ARCHITECTURE.md](APP_ARCHITECTURE.md)） |
| **`APP-01`：应用开发、部署及接入契约** | 完成 A～H 八大契约规范与示例应用验收方案 | `APP-00` | 已于本轮完成（见 [APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md)），待用户审阅冻结 |
| **`APP-02`：软件中心与通用组件生命周期** | 重构 `internal/components` 为动态注册表 + `AppManifest` 校验器 + `DEB Driver`；补齐统一状态机、`enable/disable`、应用独立数据目录与 `age` 应用级备份恢复；清理 J4125 16GB 硬限制残留 | `APP-01` 冻结 | Go `-race` 全绿 + OpenAPI 零差集 + 现有内置组件零回归 |
| **`APP-03`：通用 Compose 编排管理** | 实现 `Compose Driver`：预置模板参数模式与自定义完整 YAML 单一配置源、AST 安全策略校验（特权/host/设备/docker.sock/核心端口）、Docker daemon 拉取出站与容器运行出站分离；`PaoPaoDNS`/`Sub-Store` 迁移至通用 Compose 模板 | `APP-02` | 真实 Docker/Compose `L4-Stage` 集成验证（模板/自定义/安全拦截/Hairpin 共存） |
| **`APP-04`：在线、离线安装及更新** | 实现在线组件仓库索引拉取、离线 DEB 与含镜像 Compose 离线包（`.nexvia-app.tar.gz`）导入验签、双挂载峰值预检、原子升级与失败自动回滚 | `APP-03` | 在线仓模拟 + 断网离线导入 + 篡改包拒绝 + 升级失败回滚实测 |
| **`APP-05`：服务入口、权限、出站及系统能力联动** | 导航「可选业务」升级为「应用服务」（固定 `代理服务` + 动态 `扩展服务`）；实现 `cap.dns.provider`（消除 PaoPaoDNS 双份配置）、`cap.outbound.policy`、`cap.logs.alerts`、`cap.scheduler.cron`、`standard_schema` 表单渲染与 `proxy_webui` 受控访问 | `APP-04` | 三视口（1440/1280/390px）浏览器回归 + 权限/WAN 隔离负向验证 |
| **`APP-06`：示例自研应用零核心修改接入及集成验收** | 构建不在内置名单中的 `sample-netprobe`（DEB + 含镜像 Compose 双变体），逐项实测关闭 `APP-AT-01`～`APP-AT-10` 全部 10 项核心验收标准 | `APP-05` | 10/10 `APP-AT` 实测证据归档，证明零核心修改/零重编译/零重制 ISO |

---

## 3. 轨道二：`NexProxy` 专项（延续原 `PRF-04` 独立轨道）

- **定位与范围**：延续既有 `PRF-04：Omnia 完整业务迁移`（`O01`–`O04`），不因新增 APP 架构而舍弃任何已确认的原 Omnia 业务功能（`sing-box` 二级分流、订阅/节点/规则/分流测试、稳定版推荐/测试版与在线/离线快照生命周期）。
- **品牌与兼容迁移**：产品展示名称统一采用 `NexProxy`；底层包名（`nexvia-omnia`）、服务名、Socket 与数据目录的兼容迁移及升级回退方案在 `NexProxy` 专项内单独设计与验证，不破坏现有已冻结的 `internal/contract/contract.go`（`ContractVersion = 1.0.0`）。
- **与 `APP` 轨道接口**：`NexProxy` 作为独立 DEB 应用通过 `app-manifest.json` 接入软件中心，并独占受控特权能力 `cap.proxy.level2_handoff`。

---

## 4. 轨道三：`INST` 安装与实机交付专项（`INST-01`～`INST-05`）

| 阶段代号与中文名称 | 核心范围 | 验收目标 |
| --- | --- | --- |
| **`INST-01`：Nexvia ISO 引导品牌** | GRUB / ISOLINUX 启动菜单品牌化、明确 Nexvia 离线安装与救援入口（UEFI + Legacy 双启动） | KVM 双固件实测截图 |
| **`INST-02`：中文安装向导** | Debian 离线安装流程中文交互与无人值守/磁盘安全确认体验优化，避免误选目标盘 | KVM 断网实测 |
| **`INST-03`：首次启动及控制台** | 实机验证 `fbterm` 中文控制台渲染（无 `/dev/fb0` 与串口自动英文降级）、零网线快速启动无失败单元 | N3710 物理显示器 + 串口实测 |
| **`INST-04`：Web 初始化与配置继承** | 首次控制台与 `InitWizard` 协同、管理口/LAN 绑定继承与防失联保护 | KVM + 浏览器 E2E |
| **`INST-05`：完整离线安装及实机验收** | 基于最新洁净 `dev` 制品完成 `L4-Full` 断网 KVM 与 `L5` N3710 物理机全链路验收 | `L4-Full` + `L5` 证据归档 |

---

## 5. 轨道四：`UI-REFINE` 逐页面产品化精修专项

> **边界重申**：`UI-ALIGN-01`～`04` 已完成全站公共组件、悬浮消息、单位口径、三视口响应式与基础对齐，但**不等同于**全部页面已完成产品化精修或全部后端能力已补齐。

`UI-REFINE` 保留追踪以下明确待办项：
1. **专业术语与界面文案精修**：逐页清理残留的工程/技术实现口吻与不必要的括号解释，提升普通用户可读性。
2. **页面信息布局与操作体验打磨**：优化高频配置页的信息密度、空态引导、移动端表格与详情展开体验。
3. **系统盘整体真实占用统计**：替换当前仅更改“根分区”展示标签的做法，在 `nexvia-ctl` 后端实现真实整盘/全分区容量与已用空间聚合统计并对接 `OVW`/`MON-05`/`SYS-02`。
4. **其他已登记功能缺口关闭**：按 [FEATURE_GAP_MATRIX.md](FEATURE_GAP_MATRIX.md) 持续推进剩余 `L2`/`L3` 项闭环。
