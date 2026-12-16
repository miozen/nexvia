# NexProxy 详细业务设计与独立交付架构（NP-02）

> **任务归属**：`NP-02：详细业务设计与模块解耦审查`（Track B）
> **更新日期**：2026-12-17
> **依据决策**：[DECISIONS.md](DECISIONS.md) `D81`、`D95`、`D98`、`D99`；[APP_DEVELOPMENT_CONTRACT.md](APP_DEVELOPMENT_CONTRACT.md)

---

## 1. 单仓库模块化与独立交付边界（D98 / D99）

NexVia 与 NexProxy 保持在 `miozen/nexvia` 单仓库中维护，但严格划分代码、构建、运行、数据与发布边界，保证未来可按需零侵入拆仓：

| 边界维度 | NexVia 核心底座 | NexProxy 独立代理应用 | 唯一耦合面 |
|---|---|---|---|
| Go 源码目录 | `cmd/nexvia-*`, `internal/{api,ctl,core,adapter,appplatform,store,auth,...}` | `cmd/nexproxy/`, `internal/omnia/`（独立 Go 业务包，仅 import `internal/contract` 与 `internal/ipc`） | `internal/contract/`（冻结版本化契约） |
| 前端源码目录 | `web/src/core/`, `web/src/App.vue` | `web/nexproxy/`（独立 Vite 入口与构建配置 `vite.nexproxy.config.ts`，复用统一设计 Token 规范） | 标准 HTTP API + 浏览器来源隔离 |
| 构建与打包脚本 | `packaging/deb/build_debs.sh` (`nexvia-base`) | `packaging/deb/build_nexproxy_deb.sh` + `.github/workflows/nexproxy-release.yml` | `app-manifest.json`（`APP-01` 契约） |
| 运行进程与服务 | `nexvia-api.service`, `nexvia-ctl.service` | `nexproxy.service`（独立守护进程） | `/run/nexvia/nexproxy.sock` (0660) |
| 配置与数据目录 | `/etc/nexvia/`, `/var/lib/nexvia/` | `/etc/nexvia/apps/nexproxy/`, `/var/lib/nexvia/apps/nexproxy/` | 独立 `age` 备份与 D75 排除规则 |
| 前端静态产物 | `/usr/share/nexvia/web/`（随 `nexvia-base`） | `/usr/share/nexvia/apps/nexproxy/web/`（随 `nexproxy.deb`） | 升级 `nexproxy.deb` 即自动更新前端 |
| 版本生命周期 | `NexVia` 版本（基础系统） | `NexProxy` 版本（代理应用）+ `sing-box` 版本（稳定/测试双渠道） | 三方独立版本管理 |

---

## 2. 独立业务前端交付与安全隔离方案（D99 + D2 + R01）

为满足“更新 NexProxy 前端不重编 NexVia 核心前端、不重制 ISO”且“不削弱浏览器来源隔离、核心会话保护与应用认证”的双重要求，采用如下受控架构：

1. **产物随包交付**：`nexproxy.deb` 内置独立构建的静态前端资产 `/usr/share/nexvia/apps/nexproxy/web/`（含 `index.html`、`assets/*`、`version.json`），零外部 CDN 依赖。
2. **独立服务端口与来源隔离**：
   - `nexproxy` 守护进程同时提供 UDS IPC（`/run/nexvia/nexproxy.sock`）与可选独立本地 Web 监听（默认仅绑定 LAN/回环受控端口如 `127.0.0.1:19443` 或管理员配置的 LAN 地址，默认禁止向 WAN 暴露），为浏览器提供独立 Origin，彻底避免不可信脚本注入核心管理后台执行环境。
   - 同时支持 NexVia 受控路由 `/app-ui/nexproxy/`（带独立 `Content-Security-Policy`、`X-Frame-Options: SAMEORIGIN` 与核心会话权限校验）直接从磁盘 `/usr/share/nexvia/apps/nexproxy/web/` 动态读取静态文件——**不打包进 `nexvia-api` 或 `web/dist`**，因此 `dpkg -i nexproxy_<new>.deb` 替换磁盘文件后，浏览器刷新即刻生效新版本前端，无需重启或重编 NexVia 核心！
3. **鉴权与会话边界**：
   - 所有 NexProxy 业务 API 调用均经过 NexVia 核心会话鉴权（`operator`/`superadmin` RBAC）或独立 Origin 签发的短生命周期受控访问令牌，绝不裸奔暴露管理接口。

---

## 3. 核心业务数据流与配置生成管线

```
[PRO-03 订阅源 / 手工导入] ──(direct_wan / strict_proxy)──▶ Go 转换引擎 (URI/Base64/Clash/sing-box)
                                                               │
                                                               ▼ (过滤/禁用词/倍率/地区分组/改名/去重)
                                                      [PRO-04 持久化节点快照]
                                                               │
          ┌────────────────────────────────────────────────────┤
          ▼                                                    ▼
[PRO-05 策略组 & Main Pool]                           [PRO-07 规则集清单 & 策略]
          │                                                    │
          └──────────────────────┬─────────────────────────────┘
                                 ▼
              [PRO-08 代理内部 DNS & 机场专用/Profile DNS]
                                 │
                                 ▼
        [PRO-06 Profile 模板 (保留 x_rule) + Plan A 双栈 TUN 契约]
                                 │
                                 ▼ (config_generate -> sing-box check 预检)
                      [原子应用 + 健康探活 + 失败自动回滚]
                                 │
                                 ▼
              [PRO-01 概览 / PRO-02 面板 / PRO-09 诊断与日志 / PRO-10 通知调度]
```

### 关键业务不变量
1. **严格代理零降级**：订阅拉取、规则集下载、Telegram 通知等出站配置为 `strict_proxy` 时，若代理通道不可用必须明确报错，严禁静默回退直连 WAN。
2. **基础路由自治**：NexProxy 未安装、停机、升级重启或崩溃时，基础路由、WAN/LAN 转发、基础 DNS 与 NexVia 管理面保持 100% 正常。
3. **人工暂停保护**：管理员点击“人工暂停”后，守护进程与系统重启均不得自动拉起 `sing-box`，直到管理员显式解除暂停。
4. **D3 标识统一与旧包兼容**：正式应用 ID 为 `nexproxy`，`nexproxy.deb` 声明 `Replaces: nexvia-omnia` / `Conflicts: nexvia-omnia`，升级安装时自动执行 `MigrateLegacyOmniaData`（只复制/迁移、保留旧备份），回退时数据无损。

---

## 4. NP-05 独立发布与升级验收方案（双版本实测）

为确保满足“升级 NexProxy 零核心代码修改、零核心重编、零 ISO 重制”核心验收标准，在 `NP-05` 阶段执行：
1. 使用 `packaging/deb/build_nexproxy_deb.sh` 在隔离目录独立构建两个具有真实业务与前端差异的版本：
   - `nexproxy_1.0.0-1_amd64.deb`（含独立前端 `v1.0.0-1`）
   - `nexproxy_1.1.0-1_amd64.deb`（含独立前端 `v1.1.0-1` + 真实新增诊断/策略展示特性与更新说明）
2. 生成标准应用仓索引 `repo-index.json`、每个版本的 `app-manifest.json`、SHA256 与 `minisign` 签名，并托管在本地隔离 HTTP 应用仓。
3. 通过 NexVia 软件中心实际安装 `1.0.0-1` → 创建真实订阅、节点、策略组、规则集与 DNS 配置。
4. 软件中心检测新版 `1.1.0-1` → 管理员确认点击升级 → 自动执行升级前 `age` 备份 → 真实 `dpkg -i` 升级 → 重启 `nexproxy.service` → 健康校验通过。
5. 验证：
   - 所有既有配置、订阅、节点、策略组与规则集 100% 保留；
   - 访问 NexProxy 前端立即显示 `v1.1.0-1` 新界面与新特性；
   - 执行回退至 `1.0.0-1` 正常生效且数据无损；
   - 升级/重启期间基础路由与 NexVia 管理 API 持续可用；
   - `strict_proxy` 在代理停止时拒绝降级直连；
   - 同步验证旧 `nexvia-omnia` → `nexproxy` 无损升级与回退。
