# Nexvia — HANDOFF

日期：2026-12-14
阶段：**已完成 `PRF-01：基础执行机制与安全修复`（分支 `fix/prf-01-exec-security`，基于 `dev` `5f72418`），已通过全量 Go `-race`（19/19 包）、Vue 3 零 CDN 构建、`I03` 门禁负向自测与洁净 `debian:trixie` 真 DEB/内核 E2E（`PRF01_DEBIAN13_REAL_DEB_E2E: PASS`，`L3 + L4-Stage`）；按停止条件暂未合入 `dev`、未启动 `PRF-02`，等待用户验收确认**。

## PRF-01 实际成果（按 `I03 → A03 → V01 → A02 → A06 → A01 → A08`）

1. **`I03`（测试门禁修复，完整离线 ISO 闭环留待 `PRF-06`）**：
   - 新增 `packaging/tests/assert_lib.sh` 与 `packaging/tests/test_gate_assertions.sh`（负向自测 + 静态禁止 `set -e` 下裸 `! grep`/`! dpkg`），修复 `verify_r1a_debian_e2e.sh` 与 `verify_r5_offline_delivery_e2e.sh` 共 5 处失效断言。
2. **`A03`（事务锁、前置校验、预检 fail-closed 与逆向回滚）**：
   - `cmd/nexvia-ctl/main.go` 增加串行写锁 `writeMu`，在接触 Linux 前完成 `CheckVersionAndIdempotency`（`internal/store/store.go`）；`internal/adapter/exec.go` 强制预检 `nft`/`dnsmasq` 存在并在逆向回滚失败时如实上报 `RollbackError` 与 `RolledBack=false`；`AtomicWriteFile` 传播父目录 `fsync` 错误。
3. **`V01`（空对象组零匹配、目的组展开与引用删除 409）**：
   - `internal/adapter/render.go` 修正 `writeACLRule`（选中空组生成零规则，绝不退化为全匹配；同族展开 `SrcGroup`/`DstGroup` 并跳过跨族对）；`internal/domain/{policy_security,network}.go` 补全 `DstGroup`/`LineRule` 校验与 `ValidateObjectReferenceRetention`（`409 object_in_use_conflict`）。
4. **`A02`（120s 试生效防绕过、先武装看门狗与跨进程 `flock` 裁决）**：
   - `commit_base_config` 通过 `domain.IsHighRiskChange` 强制拦截高风险直提（`409 high_risk_requires_trial`）；`begin_trial` 先武装独立 `nexvia-rescue -execute` 看门狗再应用 Linux；`internal/tx/tx.go` 使用跨进程 `unix.Flock`（`trial.lock`）在清除 `trial_unconfirmed.json` 前校验磁盘候选 SHA256 并先提交 SQLite；`cmd/nexvia-api/main.go` 与 `web/src/core/BaseRoutingPanel.vue` 强制校验 `reauth_password`。
5. **`A06`（开机/应急/救援统一状态机与只读/预览/显式执行分离）**：
   - `cmd/nexvia-rescue/main.go`（`0.6.0-prf1`）严格区分只读模式、默认预览模式与显式 `-execute` 执行模式，看门狗与开机恢复均尊重 `manual_emergency.flag`；`internal/adapter/exec.go` 通过 `.nexvia-managed-networkd.json` 精确清理受管文件，不误删外部配置；`nexvia-ctl` 启动恢复同步重装 `OBJ-08` 地址库。
6. **`A01`（首启本地可信网口绑定、HTTPS 443、首启基本隔离与 SAN 证书联动）**：
   - `nexvia-rescue -mode bind-mgmt-port` 生成网桥/成员口配置并加载 `inet nexvia_base` 默认拒绝+仅放行 `br_lan1`/`lo` 443/DHCP/DNS 的首启隔离表；`packaging/deb/build_debs.sh`（`0.14.0-prf1`）改为 `10.10.10.1:443` 并为非特权 `nexvia-api.service` 授予最小单能力 `CAP_NET_BIND_SERVICE`；`internal/auth/tls.go` 在管理 IP 变更时自动重签包含新 IP 的 SAN 证书。
7. **`A08`（角色脱敏、管理域授权与账号/会话/TOTP 生命周期）**：
   - `GET /api/v1/config/base` 与 `GET /api/v1/overview/full` 对 `readonly` 自动脱敏 PPPoE 口令（`***REDACTED***`）；`operator` 修改管理域在 `config/base` 与 `trial-apply` 均返回 `403 forbidden_management_scope`；`internal/auth/{auth,store,totp}.go` 落地 30 分钟空闲超时、停用/改密立即吊销会话（并持久化至 SQLite）、RFC 6238 TOTP 与一次性离线恢复码，`web/src/core/SystemCorePanel.vue` 补齐 `SYS-09` 界面。

## 诚实验证边界（ENG-D02）

- **已验证（`L3 + L4-Stage`）**：全量 Go `-race`（19/19 包）、Vue 3 `vue-tsc` + `vite build` + 零 CDN、`I03` 门禁负向自测、洁净 `debian:trixie`（`--cap-add=NET_ADMIN`）安装真实 `nexvia-base_0.14.0-prf1_amd64.deb` 并实测内核 `nftables`、443 HTTPS、看门狗自动回退与三角色安全边界（`packaging/deb/verify_prf01_debian_e2e.sh` -> `PASS`）。
- **未验证（明确待后续环境补齐）**：Docker 容器缺少 PID 1 `systemd` 与物理网卡，因此 `systemd` 真实开机启动/重启时序、断电恢复及多物理口绑定保持 **`待标准 systemd VM / 物理机验收`**；`I03` 完整离线 ISO 安装端到端证据保持 **`待 PRF-06 闭环`**。

## Git 状态

- 仓库：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- `dev`/`origin/dev` = `5f72418`；当前分支 `fix/prf-01-exec-security`（已推送至 `origin/fix/prf-01-exec-security`，CI 状态见本轮汇报第五部分）。

## 下一步与准入结论

- **当前停止点**：等待用户验收 `PRF-01：基础执行机制与安全修复` 并授权将 `fix/prf-01-exec-security` 合入 `dev`，随后再开启 **`PRF-02：基础路由真实运行闭环`**（`N01–N07`、`A04`、`A05`、`L01`）。
