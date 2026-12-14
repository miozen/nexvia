# Nexvia — HANDOFF

日期：2026-12-14
阶段：**已将 `PRF-02` 合入 `dev`（`6b86bcf`），并在分支 `fix/prf-03-split-components` 完成 `PRF-03：双级分流与组件运行闭环`（关闭 `V02`、`L02`、`L03`、`L04`、`L05` 共 5 项缺陷），通过全量 Go `-race`（19/19 包）与洁净 `debian:trixie` 真 DEB/内核 E2E（`PRF03_DEBIAN13_REAL_DEB_E2E: PASS`，`L3 + L4-Stage`）；等待用户验收并授权合入 `dev` 后按 `D81` 基础主线进入 `PRF-05：监控、运维及界面完善`**。

## PRF-03 实际成果（5 项分流与组件缺陷）

1. **`V02`（`OBJ-08` 串行化激活与失败保旧）**：`ParseAndValidateCIDRs` 拒绝 `0.0.0.0/0` 与 `::/0`；`ImportWithActivate`/`RollbackWithActivate` 在单锁内先执行 `nft -c -f` 预检与实装再切换 `catalog.json`（失败清理候选、绝对保旧）；`ActiveSnapshot` 复核 SHA256。
2. **`L02`（同表 `inet nexvia_base` 集合与诊断统一）**：`RenderNftablesSets` 统一在 `table inet nexvia_base` 内原子更新 `cn_ip_v4`/`cn_ip_v6`；缺同族有效库禁止启用该族一级分流；每次基础配置提交后自动回填同表集合；`policy_diagnose` 支持 `src_ip` 与自定义规则顺序。
3. **`L03`（`px_in` 交付路由、LAN 作用域防环与逐族回退/应急到期）**：`RenderNetworkd` 生成 `27-nexvia-px-in.network`（Table 100 IPv4/IPv6 默认交付路由）；`prerouting_divert` 标流限定合法 LAN 入接口（外层防环）；支持 `RenderNftablesWithHandoff` 逐族 D56/D79 撤销、`EffectiveEmergencyDirect` 到期自动解除与诊断折叠 `DIRECT_WAN_D56_FALLBACK`。
4. **`L04`（双出站解析器与 `strict_proxy` 零降级拒绝）**：对齐 `paopaodns`/`cloudflared`/`ddns` 默认更新出站为 `strict_proxy`；新增 `ResolveTaskOutbound` 与 `POST /api/v1/components/outbound-check`，代理未装或故障时 fail-closed（`strict_proxy_unavailable` 零静默直连）。
5. **`L05`（组件服务生命周期、原生适配与密钥保护）**：新增 `ControlService` 与 `POST /api/v1/components/control`（start/stop/restart）；`Configure` 渲染各组件原生 `.env` 并在空串提交时保留已存密钥；卸载 `docker` 前拦截依赖组件冲突并先停服；如实回报缓存清理错误。

## 诚实验证边界（ENG-D02）

- **已验证（`L3 + L4-Stage`）**：全量 Go `-race`（19/19 包，含新增 `internal/iplist/prf03_test.go`、`internal/components/prf03_test.go`、`internal/adapter/prf03_test.go`）、`I03` 门禁自测、洁净 `debian:trixie` 安装 `nexvia-base_0.16.0-prf3_amd64.deb` 实测真内核 `nft list set inet nexvia_base cn_ip_v4/v6`、LAN 作用域 `level1_mark_v4`、`27-nexvia-px-in.network`、`policy_diagnose`、`strict_proxy_unavailable` 与 `cloudflared.env` 密钥保留（`packaging/deb/verify_prf03_debian_e2e.sh` -> `PASS`）。
- **未验证（明确待后续环境补齐）**：真机 `ns_proxy` 双栈实包转发、真实外部组件 DEB 安装与 PID 1 `systemd` 启停仍保持 **`待标准 systemd VM / 物理机验收`**。

## Git 状态

- 仓库：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- `dev`/`origin/dev` = `6b86bcf`（已含 `PRF-01`、`PRF-02`）；当前分支 `fix/prf-03-split-components`（已推送至远程，CI 状态见本轮汇报第五部分）。

## 下一步与准入结论

- **当前停止点**：等待用户验收 **`PRF-03：双级分流与组件运行闭环`** 并授权合入 `dev`；按 `D81` 双轨决策（`PRF-04` Omnia 内部业务独立推进、不阻塞基础主线），下一推荐基础主线阶段为 **`PRF-05：监控、运维及界面完善`**（`V03–V05`、`M01–M05`、`A07`、`A09`）。
