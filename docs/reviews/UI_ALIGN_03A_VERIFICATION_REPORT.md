# Nexvia — `UI-ALIGN-03A`（`OBJ-08` 多库远程更新专项）验收报告

- **阶段代号与完整中文任务名称**：`UI-ALIGN-03A：OBJ-08 IP 地址库远程更新及多库管理专项`
- **日期**：2026-12-16
- **任务分支**：`feature/ui-global-alignment`（基于 `UI-ALIGN-02` `dc3fae1`）
- **权威依据**：[UI_GLOBAL_STANDARDS.md](../UI_GLOBAL_STANDARDS.md)（`UI-G11`）、[FEATURE_GAP_MATRIX.md](../FEATURE_GAP_MATRIX.md)（§二）、[DECISIONS.md](../DECISIONS.md)（`D85 / UI-D43`、`D86 / UI-D44`）

---

## 一、默认候选源实测核验（`gaoyifan/china-operator-ip`）

2026-12-16 直连 HTTPS 实测核验结果（零代理依赖）：

| 候选完整 URL | HTTP 状态 | Content-Type | 缓存头（Cache-Control） | 实测行数与体量 | 格式核验 |
|---|---|---|---|---|---|
| `https://testingcf.jsdelivr.net/gh/gaoyifan/china-operator-ip@ip-lists/china.txt` | `HTTP/2 200` | `text/plain; charset=utf-8` | `public, max-age=604800, s-maxage=43200` | `4144` 行 / `64473` 字节 | 纯净 IPv4 CIDR（`1.1.8.0/24`～`223.255.252.0/23`），零杂项头部 |
| `https://testingcf.jsdelivr.net/gh/gaoyifan/china-operator-ip@ip-lists/china6.txt` | `HTTP/2 200` | `text/plain; charset=utf-8` | `public, max-age=604800, s-maxage=43200` | `1291` 行 / `22840` 字节 | 纯净 IPv6 CIDR（`2001:250::/30`～`2c0f:f7a8:8211::/48`），零杂项头部 |

- **定位**：以上地址作为**可编辑、可替换、可一键恢复默认**的预置来源，严禁硬编码不可修改常量，严禁前后端拼接或改写用户输入的 URL。

---

## 二、核心软件实现

1. **后端多库注册表与下载更新器（[libraries.go](../../internal/iplist/libraries.go)、[libraries_test.go](../../internal/iplist/libraries_test.go)）**：
   - 多库注册表持久化于 `<stateDir>/iplist/libraries.json`：预置国内双栈（`cn_ipv4`/`cn_ipv6`）、三大运营商（`ct_ipv4`/`cu_ipv4`/`cmcc_ipv4`）并支持自定义库增删；与 Omnia 内部规则集完全独立。
   - **每来源独立完整 URL 与出站**：`PrimarySource` 与有序 `BackupSources` 均独立配置完整 URL、独立出站（`direct_wan` / `strict_proxy`）与可选上游可信 SHA256；`DefaultHTTPFetch` 在 `strict_proxy` 不可用时 fail-closed 返回 `strict_proxy_unavailable`，严禁降级直连。
   - **分层校验与防重复版本**：CIDR 格式校验 → 异常覆盖拦截（禁止 `0.0.0.0/0`、`::/0`、IPv4 `< /4`、IPv6 `< /10`）→ 地址族严格匹配 → 本地 SHA256 内容指纹（内容未变化返回 `UNCHANGED` 不生成重复版本）→ 上游可信摘要校验（区分本地指纹与上游真实性校验）；单库独立保留最近 3 版。
   - **国内库与 `nftables` 合并同步**：`cn_ipv4`/`cn_ipv6` 更新/导入/回滚成功后自动合并同步至主双栈快照并原子激活 `table inet nexvia_base` 集合；整体更新逐库隔离，单库失败不影响其他库。
   - **定时自动更新**：默认每周一 `04:00`（`Asia/Shanghai`），基于 `LastAutoRunUTC` 窗口去重防止时区显示切换引起重复执行。
2. **控制面与 OpenAPI 契约（[cmd/nexvia-ctl/main.go](../../cmd/nexvia-ctl/main.go)、[cmd/nexvia-api/main.go](../../cmd/nexvia-api/main.go)、[api/openapi.yaml](../../api/openapi.yaml)）**：
   - 新增 9 条路由（`/api/v1/objects/iplist/libraries{,/save,/delete,/reset,/test,/update,/import,/rollback}` 与 `/api/v1/objects/iplist/schedule`），保持原有 3 条接口 100% 向后兼容；OpenAPI 双向零差集通过（92 条路由）。
3. **前端多库管理 UI（[IPListManager.vue](../../web/src/core/IPListManager.vue)、[ObjectsPanel.vue](../../web/src/core/ObjectsPanel.vue)）**：
   - 多库列表与整体/单库更新、配置抽屉（完整 URL + 独立出站 + 单源测试 + 备用来源增删 + 恢复默认 + 未保存保护）、本地 `.txt` 文件/文本导入、独立与合并历史版本回滚（清晰区分本地 SHA256 指纹与上游可信摘要）、自动更新计划与本地 IP 命中查询。

---

## 三、软件回归与真实浏览器端到端验收

| 验证项 | 执行方式 | 结果 | 关键实测证据 |
|---|---|---|---|
| Go 全量无缓存竞态测试 | `golang:1.26-bookworm` Docker `go test -count=1 -race ./...` | **PASS** | `19/19` 包全部通过（含 `internal/iplist` 新增 5 组多库/去重/校验/fail-closed 单测与 `TestV05OpenAPIRouteZeroDiff` 92 路由零差集） |
| 前端类型检查、构建与零 CDN | `cd web && npm run typecheck && npm run build` + `grep dist/` | **PASS** | 零 TS 错误，1671 模块打包，`ZERO_CDN_CONFIRMED` |
| 文档一致性 | `python3 scripts/check_docs.py` | **PASS** | `required=30, history_preserved=2, baseline_blobs=24, matrix_ids=66` |
| 真实浏览器直连测源与代理 fail-closed（`1440×900`） | 真实 `nexvia-ctl` + `nexvia-api` + `web/dist` @ `127.0.0.1:18081` | **PASS** | 主源直连测试返回 `HTTP 200，IPv4=4144，278ms`；备用源（`strict_proxy`）因 Omnia 未装返回 `strict_proxy_unavailable` 红色悬浮报错，零降级直连 |
| 整体更新、防重复版本与命中查询（`1440×900`） | 同上 | **PASS** | 整体更新 2 成功（IPv4=4144、IPv6=1291）/ 3 跳过；二次点击单库更新返回「内容无变化 · 未生成重复版本」且留存保持 `1 / 3`；本地查询 `1.1.8.1` 返回 `in_domestic_set: true, matched_prefix: "1.1.8.0/24"` |
| 自定义库增删与危险确认（`1440×900`） | 同上 | **PASS** | 新增 `custom_lab` 成功，点击删除弹出独立危险确认弹窗并成功移除 |
| 窄屏响应式适配（`390×844`） | 同上 | **PASS** | 多库列表与配置抽屉（`dialogBox.width = 390.4px`）零横向溢出、无裁切 |

- **成熟度界定**：`OBJ-08` 由 `L2` 提升为 **`L3（软件功能闭环）`**；后续在 `UI-ALIGN-04` 开展全量集成回归并在 `L5` N3710 开展实机与真实宽带双栈验收。
