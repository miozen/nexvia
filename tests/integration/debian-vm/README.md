# NexVia — FIX-00 可复用隔离 Debian 13 (trixie) amd64 集成测试环境

本目录提供可重复、与宿主生产网络完全隔离的 Debian 13 (`trixie`) amd64 KVM 虚拟机集成测试基础设施，用于支撑 `FIX-01`～`FIX-08` 真实 `systemd`、`networkd`、`nftables`、`dnsmasq`、`dnsdist`、`Unbound`、`sing-box`/TUN、真实 `dockerd`/Compose、OpenSSH 与跨版本 DEB 升级验收。

## 1. 环境与隔离拓扑

- **虚拟化底座**：复用本机既有 Docker 镜像 `nexvia-iso-qemu:trixie`（Debian 13.8、QEMU `10.0.13`、OVMF UEFI）+ 宿主 `/dev/kvm` 硬件加速，**不修改 Windows 功能、不重启宿主、不安装大型虚拟化平台**。
- **Guest 镜像**：官方 `debian-13-genericcloud-amd64.qcow2`（SHA512 校验，缓存在 `${NEXVIA_TESTBED_DIR:-/tmp/nexvia-testbed}/cache/`，**严禁提交 Git**）。
- **四口隔离拓扑（零宿主桥接、零生产 LAN DHCP 广播）**：
  - `ens3`（`52:54:00:10:00:01`）：QEMU `user` 模式管理网，SSH 仅绑定 `127.0.0.1:22222`（管理通道）。
  - `ens4`（`52:54:00:10:00:02`）：独立隔离 WAN1 虚拟链路（`socket mcast=230.0.0.1:12341,localaddr=127.0.0.1`）。
  - `ens5`（`52:54:00:10:00:03`）：独立隔离 WAN2 虚拟链路（`socket mcast=230.0.0.1:12342,localaddr=127.0.0.1`）。
  - `ens6`（`52:54:00:10:00:04`）：独立隔离 LAN 虚拟链路（`socket mcast=230.0.0.1:12343,localaddr=127.0.0.1`）。
- **快照与恢复**：基于 `qemu-img` CoW backing overlay（`dut.qcow2`），支持离线一致性快照（`vm_ctl.sh snapshot <name>`）与秒级回退（`vm_ctl.sh restore <name>`）。

## 2. 常用命令

```bash
bash tests/integration/debian-vm/check_env.sh          # 1. 只读探测宿主能力
bash tests/integration/debian-vm/init_vm.sh            # 2. 初始化 Debian 13 CoW 盘与 seed.iso
bash tests/integration/debian-vm/vm_ctl.sh start       # 3. 启动隔离 KVM DUT
bash tests/integration/debian-vm/vm_ctl.sh ssh "id"    # 4. SSH 管理命令
bash tests/integration/debian-vm/vm_ctl.sh snapshot s1 # 5. 停机后保存一致性快照
bash tests/integration/debian-vm/vm_ctl.sh restore s1  # 6. 恢复快照
bash tests/integration/debian-vm/smoke_test.sh         # 7. 运行 FIX-00 全套环境冒烟验收
bash tests/integration/debian-vm/vm_ctl.sh clean       # 8. 清理临时 overlay（保留镜像缓存）
```

## 3. 已知边界与跨机接力说明

- 虚拟机磁盘、临时 SSH 密钥与运行日志均位于 `/tmp/nexvia-testbed/`（仓库外），**绝不提交 Git**；换机接力时仅需运行 `init_vm.sh` 即可重建等价环境。
- 本环境用于替代物理机完成 `FIX-01`～`FIX-08` 隔离真实服务与数据面验收（含 `D103` 72h 隔离长稳）；N3710 `L5` 物理网卡/硬件驱动/168h 实机长稳与 J4125 `L6` 生产验收仍保留独立物理机授权门禁。
