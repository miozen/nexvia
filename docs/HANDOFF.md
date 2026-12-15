# Nexvia — HANDOFF

日期：2026-12-15
阶段：**已完成 `L4-Full：Nexvia 基础系统离线 ISO 构建与完整安装验收`（任务分支 `feature/l4-full-offline-iso`，基于 `dev` `41100f1` / `3e88ac8`）。已构建持久化 Debian 13.8 UEFI+Legacy 离线测试 ISO（`~/nexvia-iso-artifacts/nexvia-base-0.18.0-l4full-debian13-amd64.iso`，SHA256 `dba5e2d16937893d19b7b1d42237f69d9d5cc67580bbe3ef0adabc3e64ea173a`），并在隔离 QEMU/KVM 完整通过 `PART_A_OFFLINE_INSTALL: PASS` 与 `L4FULL_KVM_RUNTIME_E2E: PASS`。详见 [L4_FULL_OFFLINE_ISO_REPORT.md](reviews/L4_FULL_OFFLINE_ISO_REPORT.md)。当前停止，等待用户审阅并授权合入 `dev` 及进入 N3710 物理机验收（`L5`）**。

## 本轮 `L4-Full` 关键成果

1. **同步 `D82` 产品决策并修补缺口**：
   - 新增独立 Debian 维护账号与按需公钥 SSH/sudo 模块（[maint_ssh.go](../internal/ops/maint_ssh.go)、`GET/POST /api/v1/system/maint-ssh`、OpenAPI 84 路由零差集、`SYS-09` 前端面板），默认关闭、禁止 root、撤销即停服锁号。
   - 增强 `nexvia-rescue`（`-wan-iface` 默认 DHCP 与 `-mode console` 可信本地控制台）与 `nexvia-console.service`（`tty1` 无公开默认密码）。
   - `build_local_repo.sh` 支持离线传递依赖闭包（178 个 `.deb` 含 `dbus`/`dns-root-data`/`firmware-realtek`/`firmware-misc-nonfree`/`openssh-server`）并将 `nexvia-omnia` 标注为 `preview_unverified_prf04`。
2. **真实 KVM 装机与 PID 1 `systemd` 实测拦截并根治 5 项实机级缺陷**：
   - 引导参数去 `auto=true`、root 密码锁定、`partman/confirm` 补 `seen false`、`netinst` 置空 `tasksel`、`in-target` 内部管道校验、补齐 `dbus` + `dns-root-data` + `/etc/unbound/nexvia`、`unbound`/`dnsdist` `restart` 及 `nexvia-api` 延迟 500ms 异步重启。
3. **隔离 KVM 完整安装与运行态实测全绿**：
   - `PART_A_OFFLINE_INSTALL: PASS`（零网络引导、取消不擦盘 + 确认写入、离线装 `nexvia-base` 与 178 个依赖、干净重启）。
   - `L4FULL_KVM_RUNTIME_E2E: PASS`（UEFI OVMF 引导、PID 1 `systemd` 7 服务全 `active`、`tty1` 绑定 `ens3`/`ens4`、LAN 实获 DHCP `10.10.10.182`、HTTPS 443 初始化、WAN DHCP `192.0.2.10` + WAN 443 丢弃、409 拦截与回退、独立维护 SSH 真实登录+`sudo`+撤销、零 Omnia/Docker、整机重启持久化）。

## 诚实验证边界（`ENG-D02`）

- **已验证（`L4-Full` 隔离 KVM 闭环）**：零网络 ISO 装机、UEFI/Legacy 双引导、PID 1 `systemd`、本地控制台绑定、LAN/WAN DHCP、HTTPS 443、WAN 隔离、独立维护 SSH 启停、整机重启持久化。
- **留待隔离 N3710 物理机（`L5`）**：真实 ISP PPPoE/IPv6-PD、4×Realtek `r8169` 物理多网口转发压测、多盘实机选盘、断电来电自启与真实浏览器桌面/390px 交互。
- **`PRF-04` Omnia 独立轨道（`D81`）**：`O01–O04` 保持 `OPEN` 追踪，不阻塞基础系统 N3710 验收。

## Git 与持久化制品状态

- 任务分支：`feature/l4-full-offline-iso`（已推送至 `origin`，CI 状态见汇报第五部分）。
- 持久化测试 ISO：`~/nexvia-iso-artifacts/nexvia-base-0.18.0-l4full-debian13-amd64.iso`（SHA256 `dba5e2d16937893d19b7b1d42237f69d9d5cc67580bbe3ef0adabc3e64ea173a`）。
- 未触碰 N3710 / J4125、未修改原 Omnia 仓库、未创建正式发布版本或 `release/*` 分支。

## 下一步停止点

- 等待用户验收 `feature/l4-full-offline-iso` 并授权：
  1. 将 `feature/l4-full-offline-iso` 合入 `dev`；
  2. 使用上述测试 ISO 与 [L4_FULL_OFFLINE_ISO_REPORT.md](reviews/L4_FULL_OFFLINE_ISO_REPORT.md) §4 指引进入 **隔离 N3710 物理机验收（`L5`）**。
