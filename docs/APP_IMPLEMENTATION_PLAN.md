# NexVia — 后续专项实施计划与审查整改追踪（APP / NexProxy / INST / UI-REFINE）

版本：v1.1（`APP-01-R` 复审收口基线）｜日期：2026-12-16｜分支：`feature/app-platform-design`（基于 `dev` `391c01b`）
配套架构：[APP_ARCHITECTURE.md](APP_ARCHITECTURE.md)｜接入契约：[APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md)｜缺陷与缺口追踪：[FEATURE_GAP_MATRIX.md](FEATURE_GAP_MATRIX.md)

本计划建立四条职责清晰、可并行推进的独立研发轨道，并明确每个阶段的分层安全验证门禁（严禁将关键安全问题全部堆积至 `APP-06` 才首次验证）。

---

## 1. 四条独立研发轨道与并行协调边界

```mermaid
flowchart LR
  DEV["dev 基线 (391c01b / UI-ALIGN 完成)"]
  APP01R["APP-01-R 契约收口 (本轮设计)"]
  APP02["APP-02 软件中心与通用生命周期"]
  APP03["APP-03 通用 Compose 编排 (含 Docker 出站前置门禁)"]
  APP04["APP-04 在线/离线安装、签名与回退"]
  APP05["APP-05 服务入口/来源隔离/权限/能力联动"]
  APP06["APP-06 示例自研应用零核心修改集成验收"]

  NP["NexProxy 专项 (前置 D3 标识统一 + PRF-04 O01~O04)"]
  INST["INST-01~05 NexVia 引导品牌/中文安装/实机验收"]
  UIR["UI-REFINE 逐页面产品化精修与真实整盘统计"]

  DEV --> APP01R
  APP01R --> APP02 --> APP03 --> APP04 --> APP05 --> APP06
  DEV --> NP
  APP01R -. "契约冻结后遵循 APP-01 接入" .-> NP
  DEV --> INST
  DEV --> UIR
```

- **并行协调规则**：公共契约（`APP-01-R`）审阅冻结后，四条轨道可在各自独立分支并行推进；凡涉及共享接口（`internal/contract/`、`api/openapi.yaml`）、核心网络规则与打包脚本（`packaging/`）的变更，须在合入 `dev` 前执行跨轨道协调与回归。

---

## 2. 轨道一：`APP` 应用扩展专项与分阶段安全门禁（`APP-00`～`APP-06`）

| 阶段代号与中文名称 | 核心交付与必要安全验证门禁 | 测试环境 | 实际证据与失败处置 | 阶段退出条件 |
| --- | --- | --- | --- | --- |
| **`APP-00`：现有能力与应用架构审查** | 完成 12 项现有组件能力与目标架构对照矩阵 | 代码只读审查 | [APP_ARCHITECTURE.md](APP_ARCHITECTURE.md) | 已完成 |
| **`APP-01` / `APP-01-R`：应用接入契约设计与复审收口** | 完成 `NexVia`/`NexProxy` 品牌统一、离线未签名自主安装、`D1`～`D3` 技术收敛与 `R01`～`R07` 整改 | 文档与契约审查 | [APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md) + `check_docs.py` | 本轮完成，待用户审阅冻结 |
| **`APP-02`：软件中心与通用组件生命周期** | **安全门禁**：正式 JSON Schema 与机器校验器（含四类应用合法 64 位 SHA256 正反测试样本、Debian/SemVer 版本及兼容范围比较、通用 Compose 自动生成内部管理记录）、六级身份与信任策略、`app_id` 防冒用绑定、DEB 静态路径/脚本准入检查、`NexProxy` 真实身份与开发测试独立授权边界、四态分离与断电恢复、独立 `age` 应用备份恢复、移除硬编码 `1024 MiB` 门槛 | `W`（Go `-race`）+ `L4-Stage`（`debian:trixie` 容器） | 单测 + 负向安全用例（伪造包名/越界路径/重复任务并发锁/中断任务收敛/冒用 `nexproxy` 能力拒绝）日志；失败即阻断合入 | **`L3` 软件闭环已完成**（20/20 Go `-race` 全绿、99 路由 OpenAPI 零差集、既有 6 组件零回归） |
| **`APP-03`：通用 Compose 编排管理** | **前置门禁**：先完成 **Docker 独立出站与并发混合直连/代理拉取可行性实测**（不频繁切全局 `dockerd` 代理、严格代理断网零直连泄露、防回环）；<br>**阶段安全门禁**：通用 Compose 接入（免手写清单且零绕过门禁）、最终展开配置安全校验 + `.resolved.yml` 锁定、**运行镜像 Digest 一致性（禁止 `:latest` 启动未校验镜像、禁止启动阶段绕过出站自行拉取/构建、外部资源变化重校验）**、高危能力拦截、双栈与 Hairpin NAT 共存 | `W`（Go `-race`）+ 真实 `Docker 29.1.3 / Compose v2.40.3` | 并发混合 OCI 拉取与 fail-closed 零泄露测试、9 类恶意展开 YAML 与外部 `.env` 漂移硬拒绝测试、真实 Compose `v2.40.3` 模板展开实测 | **`L3` 软件闭环与前置出站门禁已完成**（20/20 Go `-race` 全绿、101 路由 OpenAPI 零差集；真实双栈 Hairpin 容器运行态归入 `L4-Stage` 实测） |
| **`APP-04`：在线、离线安装及更新** | **安全门禁**：在线仓 `minisign`（Ed25519）+ Debian APT 验签、SHA256 完整性硬拒、**未签名离线包风险确认自主安装**、未受信公钥导入/轮换/撤销、防降级与授权回滚、Compose 离线包镜像闭环校验、升级中断/失败自动回退与不可逆迁移备份强制门禁 | `W`（Go `-race`）+ 本地模拟在线仓与离线包测试 | 正反用例：真实 Ed25519 `minisign` 验签与篡改/撤销拒绝、无镜像 Compose 离线包硬拒、未签名风险确认通过、升级失败自动回退与不可逆迁移 `age` 备份门禁 | **`L3` 软件闭环已完成**（20/20 Go `-race` 全绿、103 路由 OpenAPI 零差集） |
| **`APP-05`：服务入口、权限、出站及系统能力联动** | **安全门禁**：「应用服务」动态菜单注册与卸载立即撤销、**独立 Web 应用（独立端口/独立域名/受控反代）核心会话保护、独立应用认证、CORS、CSRF、权限控制与 WAN 隔离验证（明示独立端口≠Cookie 隔离）**、`cap.dns.provider` 异常自动回退基础 DNS、`cap.proxy.level2_handoff` 真实身份与开发测试授权校验 | `W`（Go `-race` + 前端构建）+ `APP-06` 真实三视口浏览器端到端 | 动态注册/卸载撤销单测、跨源挂载违例硬拒单测、106 路由 OpenAPI 零差集、前端 1675 模块零 CDN | **`L3` 软件闭环已完成**（三视口真实浏览器端到端随 `APP-06` 零核心修改示例应用一并实测） |
| **`APP-06`：示例自研应用零核心修改接入及集成验收** | **安全门禁**：不在内置名单的自研应用 `sample-netprobe` 零核心修改/零重编译/零重制 ISO 端到端实测关闭 `APP-AT-01`～`APP-AT-10` | 洁净 `dev` 隔离守护进程 + 真实浏览器（1440×900 / 390×844） | [APP_06_ACCEPTANCE_REPORT.md](reviews/APP_06_ACCEPTANCE_REPORT.md)（8/8 实时接口 + 双视口浏览器全绿） | **`L3` 10/10 验收标准全部 PASS 并归档**（Track A 正式收口） |

---

## 3. 轨道二：`NexProxy` 专项（前置 `D3` 标识统一 + 延续 `PRF-04`）

- **前置标识统一与兼容迁移（`D3`）**：在 `NexProxy` 专项前期即按目标标识（`app_id: nexproxy`、DEB `nexproxy`、`nexproxy.service`、`/var/lib/nexvia/apps/nexproxy`、`/etc/nexvia/apps/nexproxy`、`/run/nexvia/nexproxy.sock`）实施，通过 `Replaces`/`Conflicts` 与迁移前原子备份完成旧 `nexvia-omnia` 预览包的数据继承、服务切换与无损回退，避免业务迁移完成后再二次改名重构；绝不允许 `omnia` 与 `nexproxy` 双重安装或双重启动。
- **业务完整迁移（`O01`–`O04`）**：保留原 `miozen/Omnia`（`78ad0860bf6959a59dc4211dd4a5f732a0156388`）全部已确认业务功能、`sing-box` 稳定版（推荐）/测试版与在线/离线快照选择、一级/二级分流边界及 `D56/D79` 故障语义；不修改原 `miozen/Omnia` 仓库与 `sing-box` 自身名称。

---

## 4. 轨道三：`INST` 安装与实机交付专项（`INST-01`～`INST-05`）

遵循 `Nexvia-DISCUSSION-ADDENDUM-2026-12-16.md` §1 与 `NexVia` 品牌规范：以 **NexVia 为主品牌、Debian 为技术底座**；复用离线 Debian 安装器并隐藏底层账号/镜像源/包选择；默认 LAN `10.10.10.1`（允许调整）、WAN 默认 DHCP，本地绑定 WAN/LAN **必须继承至 Web 初始化**并清晰提示 HTTPS；物理口绑定仅显物理网卡（`lo`/`br_lan1` 移至高级诊断）；**严禁自动确认擦盘**；保留高级救援、英文回退与串口。

| 阶段代号与中文名称 | 核心范围 | 验收目标 |
| --- | --- | --- |
| **`INST-01`：NexVia ISO 引导品牌** | GRUB / ISOLINUX 启动菜单 `NexVia` 品牌化、离线安装与高级救援入口（UEFI + Legacy 双启动） | KVM 双固件实测截图 |
| **`INST-02`：中文安装向导** | Debian 离线安装中文交互、目标硬盘识别与显式清除确认（严禁自动擦盘） | KVM 断网实测 |
| **`INST-03`：首次启动及控制台** | 实机验证 `fbterm` 中文控制台（无 `/dev/fb0`、低分辨率与串口自动英文降级）、零网线无失败单元 | N3710 物理显示器 + 串口实测 |
| **`INST-04`：Web 初始化与配置继承** | 本地控制台与 `InitWizard` 协同、WAN/LAN 配置零重复继承、HTTPS 提示与防失联 | KVM + 浏览器 E2E |
| **`INST-05`：完整离线安装及实机验收** | 基于最新洁净 `dev` 制品完成 `L4-Full` 断网 KVM 与 `L5` N3710 物理机验收，**实测记录洁净安装、初始化、安装 NexProxy/Docker/选定组件、升级峰值与升级后真实硬盘占用基线** | `L4-Full` + `L5` 证据与磁盘基线归档 |

---

## 5. 轨道四：`UI-REFINE` 逐页面产品化精修专项

> **边界重申**：`UI-ALIGN-01`～`04` 合入 `dev`（`391c01b`）仅代表全局公共组件与三视口基础对齐完成，**不等同于**全部页面已完成产品化精修或真实整盘容量统计已实现。

1. **专业术语与界面文案精修**：移除开发约束、内部实现、接口状态、功能编号与标题长括号说明（保留必要单位/协议/风险提示），落地已确认简明术语（如 `地址族约束→地址类型`、`主下载来源(...)→主下载源`、`直连 WAN(...)→直连`、`代理出站(不降级)→代理`、`测试下载`/`测试连接`），同时**绝不放松**完整可编辑 URL、独立出站与零降级底层约束。
2. **系统盘整体真实容量与占用统计（普通界面统一称「硬盘」）**：概览展示真实已用/总容量、剩余空间与进度条；硬件详情展示物理容量、已用、可用、未分配/预留与挂载范围；跨盘数据单独列出，正确处理 EFI/独立分区/保留空间/swap/元数据，**严禁重复计数 Docker Overlay、bind mount 与 tmpfs**，不做逐文件周期扫描，未知值如实显示。
3. **品牌标识落地与剩余缺口闭环**：在对应页面统一更新 `NexVia` / `NexProxy` 品牌标识，按 [FEATURE_GAP_MATRIX.md](FEATURE_GAP_MATRIX.md) 持续推进剩余功能缺口关闭。

---

## 6. `APP-01-R` 七项审查整改追踪表（`R01`～`R07`）

| 编号 | 审查问题 | 修订位置 | 修订结论 | 已确认决策 | 待技术验证事项 | 对应阶段与验收关闭条件 |
| --- | --- | --- | --- | --- | --- | --- |
| **`R01`** | 独立 Web 应用同源暴露风险及“零 XSS/CSRF”绝对表述 | `APP_ARCHITECTURE.md` §4、`APP_DEVELOPMENT_CONTRACT.md` §F | 确立三类 UI 接入模式；独立 Web 应用采用**独立浏览器来源优先**，明确独立端口≠统一鉴权，修正 XSS/CSRF 为纵深防御表述 | `D2`、`D90`、`D95` | 独立来源反代与局域网证书/端口策略细化 | `APP-05`：三视口与跨源隔离、Cookie 作用域及 WAN 拦截实测 PASS |
| **`R02`** | 来源信任模型不完整、缺未签名离线自主安装与防冒用/防降级规则 | `APP_ARCHITECTURE.md` §5、`APP_DEVELOPMENT_CONTRACT.md` §A.2–A.3 | 建立 6 级信任分类、未签名离线风险确认审计闭环、四维身份/权限解耦、发布者公钥轮换/撤销、`app_id` 防冒用与防降级/授权回滚 | `D1`、`D94`、`D95` | `minisign` Go 验签库选型与离线公钥管理测试 | `APP-02` / `APP-04`：6 类信任用例、冒用 `nexproxy` 拒绝与防降级实测 PASS |
| **`R03`** | DEB 与 maintainer scripts 信任边界及专属能力授权混淆 | `APP_DEVELOPMENT_CONTRACT.md` §C.1、§E | 明确 DEB 非安全沙箱、静态扫描仅作准入；强绑定包名与 `app_id`、最小权限运行、来源确认与能力授权彻底隔离 | `D94`、`D96` | DEB 路径/脚本扫描规则与非 root systemd 模板验证 | `APP-02`：越界路径/包名不匹配/越权申请 `cap.proxy.level2_handoff` 硬拒 PASS |
| **`R04`** | 仅扫描原始 YAML 无法防变量展开/`include`/`extends` 绕过及 TOCTOU | `APP_DEVELOPMENT_CONTRACT.md` §C.2 | 强制在变量替换与合并展开后的**最终规范化配置**上做安全检查（含 `build:`/网络/挂载/capabilities/`docker.sock`），写入只读 `.resolved.yml` 锁定执行 | `D89`、`D96` | `docker compose config --format json` 展开与锁定执行实测 | `APP-03`：隐藏在变量/`include` 中的特权与越权挂载硬拒 + `.resolved.yml` 一致性 PASS |
| **`R05`** | 单 `dockerd` 下混合直连/代理镜像拉取并发冲突与五类出站边界 | `APP_DEVELOPMENT_CONTRACT.md` §D.1–D.2 | 拆清五类出站路径；禁止频繁切 `dockerd` 全局代理；提出旁路 OCI 拉取 + `docker load`（优先）与受控策略代理网关双候选 | `D96` | **Docker 独立出站与并发混合拉取可行性实测**（列为 `APP-03` 前置门禁） | `APP-03` 前置门禁：真实 `dockerd` 并发直连+代理拉取、`strict_proxy` 零直连泄露实测 PASS |
| **`R06`** | 应用描述文件字段约束、版本规则混用及缺少典型示例 | `APP_DEVELOPMENT_CONTRACT.md` §A.1、附录 | 补全全部字段类型/必填/枚举/默认值/错误码；区分 `deb` 与 `semver` 比较规则；提供 DEB/Compose/`NexProxy`/自研 4 套完整 JSON 示例 | `D3`、`D96` | 机器 Schema 校验器单元测试与 `dpkg --compare-versions` 边界用例 | `APP-02`：4 类示例与非法清单校验器全量单测 PASS |
| **`R07`** | 状态耦合、断电/并发异常恢复、回退边界及硬编码 `1024 MiB` 门槛 | `APP_DEVELOPMENT_CONTRACT.md` §B.1–B.3 | 拆清安装/启用/运行/健康四态；补齐持久化任务、并发互斥、断电恢复、三类回退边界与不可逆迁移备份门禁；改固定 `1024 MiB` 为可配置推荐策略；重申自治≠代理静默降级 | `D81`、`D92`、`D96` | 推荐空间安全余量阈值待 `INST-05` 实机基线校准 | `APP-02` / `APP-04`：断电/中断恢复、并发冲突锁、卸载撤销与 DNS 回退实测 PASS |
