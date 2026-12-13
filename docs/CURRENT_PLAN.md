# Nexvia — CURRENT_PLAN

版本：2026-12-13，已完成 **M2（`feature/m2-platform-web`：`nexvia-api` + `internal/auth` + OpenAPI 3.1 + `web/` Vue 3 离线零 CDN SPA）** 并通过 `go test -race`、Vite 离线构建与 N3710 Debian 13.8 非特权端到端联调，待授权合入 `dev` 后推进 **M3** 及/或并行 **`OM-1`**

## 当前任务

已在分支 `feature/m2-platform-web`（基于 `dev` `1636fbd`）完成 M2 交付（`M2-D01`）：
1. **非特权 Web/REST 网关与鉴权**：`internal/auth`（`Argon2id`、3 固定角色、最后超管保护、登录限频、`readonly` 遮蔽、脱敏审计）、`api/openapi.yaml`（OpenAPI 3.1.1）与 `cmd/nexvia-api`（`6.9M` 静态二进制，`HttpOnly/SameSite=Strict/Secure` + CSRF + 忽略伪造头 + UDS 代理 `nexvia-ctl`）。
2. **Vue 3 + Element Plus 离线 SPA（`web/`）**：覆盖 12 大类 91 项标准中文导航、动态 `OmniaMount.vue` 独立挂载位、`vue-tsc --noEmit` 与 `vite build` 零错、扫描确认 `dist/` 零外链 CDN。
3. **N3710 Debian 13.8 非特权实机联调**：`nexvia-api` + `web/dist/` + `nexvia-ctl` UDS 全链路实测通过（`M2_N3710_E2E: PASS`，`MGMT invariance: True`）。

## 状态

- [x] G1～G5 PoC（`dev` `27e164b`）、M0 蓝图（`dev` `405b829`）、M1 控制面与 `internal/contract` v1.0.0（`dev` `1636fbd`）均已合入 `dev`。
- [x] **M2（`feature/m2-platform-web`）：`internal/auth`、`api/openapi.yaml`、`cmd/nexvia-api`、`web/` Vue 3 离线 SPA、双端 CI 与 N3710 非特权联调通过（`M2-D01`）**。
- [ ] **待用户授权放行**：将 `feature/m2-platform-web` 合入 `dev`，并按需推进 **M3（`feature/m3-components-ops`：组件管理中心、Docker 治理、扩展组件、监控诊断日志告警）** 及/或并行启动 **`OM-1`（`feature/omnia-core-contract`：Omnia Go 重写核心）**。

## 精确下一步

1. 等待用户授权将 `feature/m2-platform-web` 合入 `dev`；
2. 切出 `feature/m3-components-ops` 推进 M3（或并行切出 `feature/omnia-core-contract` 推进 OM-1）。未获授权前不自动合并 `dev`。
