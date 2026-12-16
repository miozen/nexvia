# NexVia — 独立全系统交叉审查前现状核查与诚实缺陷清单（2026-12-16）

- **审查日期**：2026-12-16（Asia/Shanghai）
- **源码基线**：`dev`（合并 `fix/pre-audit-remediation` 后）
- **已归档候选制品（`D:\00_Inbox\`）**：
  - `nexvia-0.20.0-rc1-debian13-amd64.iso`（841 MB，复核 SHA256：`2a2eeafaa87f4fb7584b364e9bf735dd067f025a21242c25db4d187e2035b047`）
  - `nexvia-0.20.0-rc1-debian13-amd64.iso.sha256`
  - `INST_05_DELIVERY_VERIFICATION_REPORT.md`
  - `nexvia-0.20.0-rc1-BUILD_MANIFEST.txt`
- **遵循契约**：严格遵循 [IMPLEMENTATION_ACCEPTANCE_CONTRACT.md](../IMPLEMENTATION_ACCEPTANCE_CONTRACT.md)（`ENG-D02` / `ENG-D03`）六级成熟度口径（`L1` 骨架 / `L2` 部分实现 / `L3` 软件闭环 / `L4-Stage` / `L4-Full` / `L5` 物理机 / `L6` 生产），绝不将 API 存在、单测通过或局部模拟冒充完整 Debian 运行态或物理机验收。

---

## 1. 候选制品保存与 `INST-05` 诚实复审

| 核查项 | 当前真实成熟度 | 已核验事实证据 | 明确缺口 / 待补充事项 |
| --- | --- | --- | --- |
| 1. 双引导、中文向导、防误擦盘与首次初始化 | **`L4-Full`（Legacy KVM 实测通过）** / **UEFI 配方回读通过** | `0.20.0-rc1` 通过 `xorriso` UEFI+Legacy 回读、完全断网 KVM 交互选盘、安全取消返回（`2=No`）、显式确认擦盘（`1=Yes`）、安装后 GRUB 显示 `*NexVia GNU/Linux` | `0.20.0-rc1` 尚未单独执行 OVMF UEFI 启动实测（历史 `0.18.0` 已测）；真实物理显示器中文字体渲染待 `L5` |
| 2. 本地控制台 WAN/LAN 绑定与 Web 配置继承 | **`L4-Full`（KVM 实测通过）** | `tty1` 绑定 `ens3`（`10.10.10.1/24`）准确继承至 HTTPS 443 `/api/v1/init/status`，物理接口仅显 `ens3`（零 `br_lan1`/`lo`），`init/apply` 成功 | 多口 LAN 桥接 + WAN PPPoE 实机链路留待 `L5` |
| 3. 零网线、WAN 离线、冷启动与重启恢复 | **`L4-Full`（前序 `0.20.0-conboot` 实测） / `0.20.0-rc1` 单次冷启动通过** | `0.20.0-rc1` 7/7 核心 systemd 服务 `active` | 需在 `0.20.0-rc1` 盘上补跑 `verify_conboot_kvm.py` 3 次连续冷重启 + WAN 热插拔回归 |
| 4. 默认零可选应用与默认安全边界 | **`L4-Full`（KVM 实测通过）** | `omnia_installed=False`、SSH 22 关闭、`/api/v1/apps/entries` 返回 `extensions=[]` | 无 |
| 5. 整盘容量统计口径 | **`L4-Full`（洁净安装基线已实测）** | `vda` 20.0 G 物理盘实测：已用 **0.83 G（4.5%）**、可用 16.7 G、未分配/预留 1.54 G，去重 Overlay/bind mount/tmpfs | 安装 `NexProxy`/Docker/扩展应用后及升级峰值的磁盘基线尚未实测记录 |
| 6. 离线仓依赖闭包与来源校验 | **`L4-Full`（166 离线依赖实测断网装齐）** | 3 套 DEB + 166 Debian 13 依赖 + `Release` + `SHA256SUMS` 全量通过断网安装 | `Release` 尚为 SHA256 校验，尚未引入离线 GPG/minisign 公钥验签 |

---

## 2. 应用平台（`APP-02`～`APP-06`）真实成熟度复审

| 能力项 | 真实成熟度 | 诚实评估说明 |
| --- | --- | --- |
| 形式 Schema、校验器、Debian/SemVer 比较、通用 Compose 自动清单 | **`L3`（软件闭环）** | `schemas/app-manifest.schema.json` + `internal/appplatform/manifest.go` 全量 `-race` 通过 |
| 六级信任、未签名离线自主安装、Ed25519 `minisign`、防冒用与 `NexProxy` 能力身份门禁 | **`L3`（软件闭环）** | `trust.go`、`minisign.go`、`delivery.go` 全量 `-race` + live API 实测通过 |
| R05 旁路 OCI 并发混合出站拉取 + R04 Compose 最终展开配置检查与 `.resolved.yml` 锁定 | **`L3`（软件闭环 + 宿主 Compose `v2.40.3` 展开实测）** | 本地模拟 OCI 仓与代理并发实测通过；**真实 `dockerd` 容器运行态 + 双栈 Hairpin 共存尚未做 `L4-Stage` 实测** |
| 动态「应用服务 / 扩展服务」菜单注册/撤销、`DynamicAppPanel` 配置真实持久化 | **`L3`（软件与双视口浏览器闭环）** | 本轮已修复 `DEF-APP-01`（补齐 `/api/v1/apps/config/get` 与 `save` 真实持久化与密钥遮蔽） |
| 任意动态 `app_id` 的真实宿主机 `dpkg -i` / `docker load` + `compose up --pull=never` 驱动 | **`L2`（部分实现，核心缺口 `GAP-APP-01`）** | 目前 `/api/v1/apps/register` 落盘注册表与状态，尚未与宿主机真实 `dpkg`/`docker compose` 进程执行器打通 |
| 软件中心（`SYS-03`）新前端界面（在线仓同步、离线包上传+风险确认弹窗、通用 Compose 粘贴部署、公钥管理） | **`L1`/`L2`（前端缺口 `GAP-APP-02`）** | 后端 API 已就绪，`ComponentsExtPanel.vue` 仍以 6 个旧内置组件为主，尚未接入新软件中心操作界面 |

---

## 3. `NexProxy`（原 `Omnia` / `PRF-04` `O01`～`O04`）真实业务迁移核查

对照原 `miozen/Omnia` 锁定 `dev` 基线（`78ad0860bf6959a59dc4211dd4a5f732a0156388`）：

| 分项 | 真实成熟度 | 现状与剩余业务缺口 |
| --- | --- | --- |
| **`O01` 订阅/节点/规则/Profile 转换引擎** | **`L2`（部分实现）** | `internal/omnia/convert/`（738 行）与 `runtime/`（436 行）具备核心 IR/解析/Profile/RuleSet 引擎与单测，但尚未完成与原 `Omnia` 全协议/全算子逐项核对及真实 `sing-box check` 联调 |
| **`O02` `sing-box` 进程托管、Plan A `netns` 与 `D56/D79`** | **`L2`（部分实现）** | `supervisor.go` 与 `d56_probe.go` 已实现进程托管与 `D56/D79` 故障分类及稳定/测试通道选择，但尚未在真实 Debian 13 中运行真实 `sing-box` 二进制完成 Plan A 双栈 TUN 转发实测 |
| **`O03` `PRO-01`～`PRO-10` 代理业务前端界面** | **`L1`/`L2`（显著业务缺口 `GAP-NP-01`）** | `OmniaWorkspace.vue`（430 行）仅提供基础概览/订阅/节点/Profile 轻量表单，**远未覆盖原 `Omnia` 完整 10 页业务（缺规则集编辑、策略组测速、代理内部 DNS `PRO-08`、实时连接诊断 `PRO-09`、通知调度 `PRO-10`）** |
| **`O04` 独立 `nexproxy` DEB、`D3` 迁移与旧 `nexvia-omnia` 退出** | **`L3`（DEB 打包与迁移引擎完成，待 `L4-Stage` 实测）** | 已产出 `nexproxy_0.20.0-rc1_amd64.deb`（含 `Replaces/Conflicts: nexvia-omnia`）与 `MigrateLegacyOmniaToNexProxy`；**旧 `nexvia-omnia` 退出正式发行 ISO 的条件**：须完成 `O01`–`O03` 闭环并在 `debian:trixie` 实测从 `nexvia-omnia` 升级至 `nexproxy` 无损迁移与回退后移除 |

---

## 4. 缺陷清单分类汇总（实现缺陷 / 证据缺失 / 待物理机）

### A. 本轮已直接修复并回归的实现缺陷
- **`DEF-APP-01`（已修复）**：`DynamicAppPanel.vue` 点击「保存配置」此前仅弹 Toast 未落盘。已补齐 `PlatformManager.SaveAppConfig` / `LoadAppConfig`（原子写入 `0600` + 敏感字段遮蔽）、新增 `POST /api/v1/apps/config/get` 与 `/save`（总路由 108 条零差集），并在 `DynamicAppPanel.vue` 接入真实读写。

### B. 尚未关闭的实现缺口（进入独立审查与后续专项）
- **`GAP-APP-01`（P1）**：任意动态 `app_id` 的宿主机真实 `dpkg -i` / `docker load` + `docker compose -f .resolved.yml up -d --pull=never --no-build` 执行驱动闭环（`L2` → `L4-Stage`）。
- **`GAP-APP-02`（P1）**：`SYS-03` 组件管理中心前端接入在线仓同步、离线包上传与六级风险确认弹窗、通用 Compose 粘贴部署抽屉及可信公钥管理。
- **`GAP-NP-01`（P1，独立轨道）**：`NexProxy` `O01`～`O03` 完整业务迁移（尤其 `O03` `PRO-01`～`PRO-10` 前端业务界面与真实 `sing-box` Plan A 双栈转发）。

### C. 隔离环境验收证据缺失项（无需重建 ISO，可复用现有 KVM 补跑）
- **`EVID-INST-01`**：对 `0.20.0-rc1` ISO 补跑 OVMF UEFI 启动 + `verify_conboot_kvm.py`（零网线/WAN 离线/热插拔/3 次冷重启）回归。
- **`EVID-INST-02`**：在 KVM 盘上实测安装 `nexproxy` + Docker 后的整盘占用与升级峰值基线。
- **`EVID-APP-01`**：在真实 `debian:trixie` + `dockerd` 环境中实测 `sample-netprobe` DEB/Compose 完整部署、容器双栈 Hairpin 共存与 `nexvia-omnia` → `nexproxy` `dpkg -i` 无损替换。

### D. 待物理机验收事项（须另行获用户授权，当前严格暂停）
- **`L5-N3710-01`**：N3710 真实物理显示器 `fbterm` 简体中文控制台渲染与 `[L]` 英文切换、低分辨率与串口回退。
- **`L5-N3710-02`**：N3710 真实物理多网口（4×r8169）隔离接线、真实宽带 PPPoE / DHCPv6-PD、冷启动零失败单元与实机交互选盘安装。

---

## 5. 独立全系统交叉审查准入判断

- **判断结论**：**已具备由另一独立 AI 开展全系统交叉审查的条件**。
  - 当前 `dev` 工作树洁净、全仓 20/20 Go `-race`、108 路由 OpenAPI 零差集、前端 1675 模块零 CDN、文档一致性全部绿灯；
  - 全部候选制品与 SHA256 已妥善归档于 `D:\00_Inbox\`；
  - 所有已知实现缺口（`GAP-APP-01`/`02`、`GAP-NP-01`）、证据缺失（`EVID-*`）与待实机项（`L5-*`）均已按 `ENG-D02` 诚实披露，零虚报完成度。
