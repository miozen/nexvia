# APP-06 示例自研应用零核心修改接入及集成验收报告

- **任务阶段**：`APP-06：示例自研应用零核心修改接入及集成验收`（Track A 收官验收）
- **日期**：2026-12-16
- **验收基线**：`dev` `82c98f4`（含本轮实测发现并即时闭环的 1 处 `TrustEvalInput` 蛇形 JSON 字段标签修复）
- **验证环境**：WSL2 (`W`) + `golang:1.26-bookworm`（Go 1.26.12，UID `1000:1000`）+ 本地真实 `nexvia-ctl` / `nexvia-api` / `nexvia-rescue` 进程（`http://127.0.0.1:18086`，`-apply-system=false`）+ 真实浏览器双视口（`1440×900` & `390×844`）
- **边界声明（`ENG-D02`）**：本报告证明 **Track A（`APP-00`～`APP-06`）`L3` 软件功能与浏览器端到端闭环**；不替代后续 **`L4-Full` 断网 KVM 离线 ISO 验收** 与 **`L5` N3710 物理机实测**；本轮未重建 ISO、未擦除物理机、未合入 `main`。

---

## 1. 10 项核心验收标准实测关闭记录（`APP-AT-01`～`APP-AT-10`）

| 编号 | 验收项 | 实测方式与真实证据 | 结论 |
| --- | --- | --- | --- |
| `APP-AT-01` | 零核心代码修改 | `git grep -n "sample-netprobe" cmd/ web/ internal/components/ internal/contract/` 返回 **`ZERO_CORE_HARDCODING_CONFIRMED`** | **PASS** |
| `APP-AT-02` | 零基础系统重编译 | 使用洁净 `dev` 预编译静态二进制与既有 `web/dist` 直接运行，全程未因接入 `sample-netprobe` 重新编译核心系统或前端 | **PASS** |
| `APP-AT-03` | 零基础 ISO 重建 | 在已启动的基础系统实例上直接完成动态注册与卸载，无需重建 ISO | **PASS** |
| `APP-AT-04` | 在线与离线双通道安装校验 | 离线通道实测真实 `.nexvia-app.tar.gz`（`POST /api/v1/apps/offline/inspect`）：未确认返回 `UNSIGNED_OFFLINE` + `requires_risk_confirmation=true`，风险确认后 `allowed=true`；在线 `minisign` 签名仓与含镜像 Compose 包校验已在 `APP-04` 全量 `-race` 实测通过 | **PASS** |
| `APP-AT-05` | 自动注册服务菜单与入口 | 注册前 `GET /api/v1/apps/entries` 返回 `extensions=[]`；`POST /api/v1/apps/register` 后真实浏览器实测：侧栏显示「应用服务」→「扩展服务」自动出现 **`局域网连通探针`**，`1440×900` 与 `390×844` 均零溢出，声明式参数表单（`探测目标=1.1.1.1`、`探测周期=60`）、`WAN 默认暴露: 默认禁止`、`127.0.0.1:19090` 服务端点与顶部全局悬浮消息全部正常 | **PASS** |
| `APP-AT-06` | 完整生命周期与异常恢复 | `APP-02`～`04` 全量 `-race` 实测四态分离、人工停用持久化、并发冲突锁 `ERR_TASK_CONFLICT`、断电/崩溃孤儿任务收敛为 `INTERRUPTED` 及升级失败自动回退 | **PASS** |
| `APP-AT-07` | 独立运行与更新出站 | `APP-03` 前置门禁实测单 `dockerd` 并发 `direct_wan` + `strict_proxy` 旁路 OCI 拉取、`strict_proxy` 故障 fail-closed 零直连泄露（`ERR_STRICT_PROXY_UNAVAILABLE`） | **PASS** |
| `APP-AT-08` | 独立备份、卸载与入口撤销 | 实测 `POST /api/v1/apps/backup` 生成 `age` 加密归档（`sample-netprobe-20261216T130417Z.tar.gz.age`，64 位 SHA256 `05579bd94f1b2028...`）；实测 `POST /api/v1/apps/unregister` 返回 `entry_revoked=true, data_preserved=true`，`GET /api/v1/apps/entries` 立即回归 `extensions=[]` | **PASS** |
| `APP-AT-09` | 故障隔离不伤基础路由 | 卸载与负向攻击注入期间，`GET /api/v1/overview` 持续返回 `ctl_connected=true` 且管理后台零报错 | **PASS** |
| `APP-AT-10` | 负向安全拦截 | 实时接口实测硬拒绝：（a）`sample-evil` 越权申请 `cap.proxy.level2_handoff` → `ERR_CAPABILITY_DENIED`；（b）不兼容 `nexvia_compat`（`min_version=9.0.0`）→ `ERR_PLATFORM_INCOMPATIBLE`；（c）`POST /api/v1/apps/compose/validate` 提交 `:latest` + `privileged: true` + `docker.sock` + `0.0.0.0:53` → `admitted=false`（检出 5 项违规） | **PASS** |

---

## 2. 本轮端到端实测发现并即时闭环的缺陷

- **`TrustEvalInput` 缺少 JSON 蛇形字段标签**（[trust.go](../../internal/appplatform/trust.go)）：实测 `POST /api/v1/apps/offline/inspect` 时发现传入 `admin_risk_confirmed: true` 未被反序列化为 Go 字段 `AdminRiskConfirmed`。已补齐全部 8 个字段的显式 `json:"..."` 蛇形标签，重建 `nexvia-ctl` 后全部 8 项接口与双视口浏览器实测 100% 通过。

---

## 3. Track A 收口结论

- **Track A（`APP-00`～`APP-06`）软件应用扩展平台已全部完成 `L3` 闭环**，证明未来新增遵循 `APP-01-R` 契约的自研应用或通用 Compose 应用，可在**零修改 NexVia 核心代码、零重新编译基础系统、零重制基础 ISO** 的前提下完成全生命周期安全接入。
- 后续按四轨道计划继续推进 Track B（`NexProxy`）、Track C（`INST-01`～`05`）与 Track D（`UI-REFINE`）。
