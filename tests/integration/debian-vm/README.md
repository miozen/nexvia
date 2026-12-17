# NexVia — FIX-00 可复用隔离 Debian 13 (trixie) amd64 集成测试环境（D104 / D105）

本目录提供可重复、支持多实例并发隔离、可供整改执行端与**本地 Codex 独立审查端**在同一宿主安全并行使用的 Debian 13 (`trixie`) amd64 KVM 集成测试基础设施。

## 1. 共享只读资源 vs 强隔离实例资源（D105）

- **允许共享（只读 / 可复现）**：
  - 同一宿主 WSL2/Linux `/dev/kvm` 与 `/dev/net/tun`
  - 固定配方 QEMU Runner 镜像 `nexvia-iso-qemu:trixie`（由 [Dockerfile.qemu](Dockerfile.qemu) 与 `build_qemu_image.sh` 可复现构建）
  - 固定版本只读 Debian 13 来宾镜像（不可变版本 `20261209-2687`，默认缓存路径 `${XDG_CACHE_HOME:-$HOME/.cache}/nexvia-testbed/debian-13-genericcloud-amd64-20261209-2687.qcow2`，SHA512 `5edd7292735159fc16780bd3a4316e35a3efd1cfd0bf4f8696ebb59142c764d793a4b274bbae704c7cf63b8de8dc8bff03ac8ec2c4f6e1d5e7bd0d13607afb9b`）
  - 仓库内标准脚本、Go/npm 只读依赖缓存
- **强制隔离（按 `NEXVIA_VM_INSTANCE` 唯一派生）**：
  - Git 工作区（独立审查端使用独立 clone/worktree）
  - 实例目录 `${NEXVIA_VM_STATE_ROOT:-/tmp/nexvia-vm-instances}/${NEXVIA_VM_INSTANCE}`（可写 CoW 盘、种子 ISO、临时 SSH 密钥、快照、串口日志）
  - 容器名 `nexvia-vm-${NEXVIA_VM_INSTANCE}`
  - 本地管理端口 `127.0.0.1:${SSH_PORT}`（按实例名自动哈希派生，亦可用 `NEXVIA_VM_SSH_PORT` 指定）
  - 3 条隔离虚拟链路 `localaddr=127.0.0.1` QEMU `mcast` 端口（WAN1/WAN2/LAN 按实例独立派生）与 4 枚预期 MAC 地址
  - 证据输出目录 `NEXVIA_EVIDENCE_DIR`

## 2. 出站隔离边界

- `vm_ctl.sh start` **默认开启 `NEXVIA_VM_RESTRICT_EGRESS=1`**（QEMU user net `restrict=on`），彻底阻断来宾对宿主生产 LAN 与任意外部网络的出站流量，同时保留 `127.0.0.1:${SSH_PORT}` 管理连接。
- 仅在一次性包安装准备阶段显式传入 `NEXVIA_VM_RESTRICT_EGRESS=0`，完成后立即切回 `restrict=on` 并由 `smoke_test.sh` 对合成外部目标（`1.1.1.1`、`192.168.1.1`）执行负向阻断断言。

## 3. 本地 Codex 独立审查标准命令（可直接复制执行）

```bash
# 1. 环境能力检查（区分宿主/容器/来宾缓存）
NEXVIA_VM_INSTANCE=codex-review bash tests/integration/debian-vm/check_env.sh

# 2. 若本机尚无 QEMU Runner 镜像，按固定配方构建
bash tests/integration/debian-vm/build_qemu_image.sh

# 3. 初始化独立审查实例（共享只读基础镜像缓存，独立 overlay/密钥/端口）
NEXVIA_VM_INSTANCE=codex-review bash tests/integration/debian-vm/init_vm.sh

# 4. 启动隔离测试实例（默认 restrict=on 出站阻断）与 SSH
NEXVIA_VM_INSTANCE=codex-review bash tests/integration/debian-vm/vm_ctl.sh start
NEXVIA_VM_INSTANCE=codex-review bash tests/integration/debian-vm/vm_ctl.sh ssh "id"

# 5. 运行完整隔离冒烟验收（含异常退出自动清理、4-MAC 校验、出站隔离负向测试、TUN/双栈/dockerd/快照回退）
NEXVIA_VM_INSTANCE=codex-review NEXVIA_EVIDENCE_DIR=/tmp/codex-fix00-evidence \
  bash tests/integration/debian-vm/smoke_test.sh

# 6. 快照、恢复、证据采集与彻底清理
NEXVIA_VM_INSTANCE=codex-review bash tests/integration/debian-vm/vm_ctl.sh stop
NEXVIA_VM_INSTANCE=codex-review bash tests/integration/debian-vm/vm_ctl.sh snapshot s1
NEXVIA_VM_INSTANCE=codex-review bash tests/integration/debian-vm/vm_ctl.sh restore s1
NEXVIA_VM_INSTANCE=codex-review bash tests/integration/debian-vm/vm_ctl.sh clean
```

## 4. 跨电脑接力说明

所有 VM 磁盘、临时密钥与证据目录均位于仓库外，**严禁提交 Git**。换机接力时仅需执行 `build_qemu_image.sh`（如缺镜像）与 `init_vm.sh`（自动拉取并 SHA512 校验不可变版本 `20261209-2687`），即可重建完全等价的隔离测试环境。
