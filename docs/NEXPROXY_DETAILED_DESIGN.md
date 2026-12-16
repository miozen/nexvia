# Track B：NexProxy 独立代理应用详细设计与迁移规划（D3 + PRF-04 O01～O04）

版本：v1.0｜日期：2026-12-16｜基线：原 `miozen/Omnia` `dev`（只读 `78ad0860bf6959a59dc4211dd4a5f732a0156388`）
配套文档：[APP_ARCHITECTURE.md](APP_ARCHITECTURE.md) | [APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md) | [PRF_REMEDIATION_PLAN.md](PRF_REMEDIATION_PLAN.md)

---

## 1. D3 前置标识统一与旧 `omnia` 无损兼容迁移（已落地代码底座）

| 标识类型 | 旧预览标识 | 正式 `NexProxy` 标识 | 迁移与兼容策略 |
| --- | --- | --- | --- |
| 产品名称 | `Omnia` | `NexProxy` | 前台已于 `UI-REFINE` 统一展示 |
| 稳定应用 ID | `omnia` | `nexproxy` | `app-manifest.json` 使用 `nexproxy`，声明 `legacy_app_ids: ["omnia"]` |
| DEB 包 / 服务 | `nexvia-omnia` / `nexvia-omnia.service` | `nexproxy` / `nexproxy.service` | DEB 声明 `Replaces: nexvia-omnia` / `Conflicts: nexvia-omnia` |
| 数据 / 配置目录 | `/var/lib/nexvia-omnia` / `/etc/nexvia-omnia` | `/var/lib/nexvia/apps/nexproxy` / `/etc/nexvia/apps/nexproxy` | 首次启动调用 `MigrateLegacyOmniaToNexProxy`：先创建 SHA256 校验的前置 tar.gz 备份，逐文件读回校验，任意失败自动清理半成品并零损保留旧目录 |
| 控制 Socket | `/run/nexvia/omnia.sock` | `/run/nexvia/nexproxy.sock` | `ResolveActiveProxySocket` 强制单实例互斥（双 Socket 并存即硬拒 `ERR_NEXPROXY_DUPLICATE_INSTANCE`） |

---

## 2. `PRF-04`（`O01`～`O04`）业务迁移详细拆分

1. **`O01` 订阅、节点与规则转换引擎完整闭环**：
   - 基于 `internal/omnia/convert` 补齐原 `miozen/Omnia` 全协议解析（VLESS/VMess/Trojan/Shadowsocks/Hysteria2/TUIC/WireGuard/Clash YAML/Base64）、节点过滤/重命名算子、规则集（SRS/GEO）管理与 `sing-box 1.12/1.13+` 合法 JSON 渲染及真实 `sing-box check` 校验。
2. **`O02` `sing-box` 进程托管、Plan A `netns` 与 `D56/D79` 故障语义**：
   - 在 Plan A 隔离命名空间 `nexvia_proxy` 中托管 `sing-box` 进程，完整支持 `sing-box` **稳定版（推荐）/测试版** 双通道及**在线官方/ISO 离线快照**独立版本生命周期；
   - 严格落实 `D56/D79`：仅当 TUN/服务本身不可用时按地址族回退直连，**节点全部故障（`TUN_HEALTHY_NODES_DEAD`）严禁自动降级直连**；人工停用重启后绝不自启。
3. **`O03` `PRO-01`～`PRO-10` 代理业务界面完整迁移**：
   - 保留 `NexProxy` 固定「应用服务 → 代理服务」入口，按 `UI_GLOBAL_STANDARDS.md` 补全订阅、节点延迟测试、策略组、Profile 激活、规则集、代理内部 DNS 与实时连接诊断交互。
4. **`O04` 独立 `nexproxy` DEB 打包与 `APP-01` 接入验收**：
   - 产出独立 `nexproxy_<ver>_amd64.deb` + `app-manifest.json`（申请受信任官方 `cap.proxy.level2_handoff`），在 `debian:trixie` 完成（a）洁净离线安装、（b）旧 `nexvia-omnia` 预览包升级无损迁移、（c）迁移失败回退不损旧数据与（d）双栈二级分流实测。
