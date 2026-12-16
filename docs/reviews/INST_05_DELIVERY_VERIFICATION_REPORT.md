# INST-05 `L4-Full` 完整离线 ISO 构建与隔离 KVM 断网实测验收报告（N3710 物理机验收候选）

- **任务阶段**：`INST-05：完整离线安装及隔离 KVM 验收`（Track C 收官阶段）
- **日期**：2026-12-16
- **源码基线**：`dev` `a0e8aab`（代码等同 `144f012`，已集成 Track A `APP-00`～`06`、Track B `NexProxy` `D3` + `O01`/`O02`/`O04`、Track C `INST-01`～`04`、Track D `UI-REFINE` 核心）
- **候选离线 ISO 制品**：`nexvia-0.20.0-rc1-debian13-amd64.iso`
  - **SHA256**：`2a2eeafaa87f4fb7584b364e9bf735dd067f025a21242c25db4d187e2035b047`
  - **离线仓闭包**：3 套 NexVia DEB（`nexvia-base` 11M、`nexproxy` 3.6M、`nexvia-omnia` 3.5M）+ **166 个 Debian 13（`trixie`）离线依赖 `.deb`（67.5 MB）** + `Release` / `Packages` / `Packages.gz` / `repo-manifest.json`（v2）/ `SHA256SUMS`
- **边界声明（`ENG-D02`）**：本报告证明 **`L4-Full` 隔离 KVM 完全断网安装、PID 1 `systemd` 冷启动与运行态闭环通过**，已具备 **N3710 物理机验收候选版本（`L5`）** 准入条件；**不替代真实 N3710 物理显示器中文控制台、双网口真实宽带与冷启动实测**，未擦除 N3710、未操作 J4125、未合入 `main`。

---

## 1. Part A：完全断网隔离 KVM 离线安装实测（`verify_l4full_install.py`）

- **环境**：`qemu-system-x86_64 -enable-kvm -m 2048 -smp 2 -netdev user,id=n0,restrict=on`（100% 断网）+ 20 GB `qcow2` 磁盘。
- **实测结果（`PART_A_OFFLINE_INSTALL: PASS`，耗时 3m54s）**：
  - 交互式选择目标系统盘：**PASS**
  - 防误擦盘安全取消测试（`2=No` 安全返回分区总览）：**PASS（`tested_cancel_once=True`）**
  - 显式确认擦盘（`1=Yes`）：**PASS（`saw_confirm_erase=True`）**
  - 零 APT 镜像源/零 `tasksel`/零手动 Debian 普通用户提示，从 `/cdrom/nexvia-repo` 离线装齐 166 个依赖与 `nexvia-base` 并正常触发重启：**PASS（`saw_finish=True`）**

---

## 2. Part B：安装盘冷启动、PID 1 `systemd`、HTTPS 443 与真实整盘容量基线实测

- **环境**：卸载 ISO，直接从安装后的 `nexvia-l4full-rc1.qcow2` 引导（`-enable-kvm -vga std` + 隔离 `tap_lan`）。
- **实测结果（`L4_FULL_RC1_RUNTIME_AND_DISK_BASELINE: PASS`）**：
  1. **GRUB 引导品牌**：实测安装后系统 GRUB 菜单显示 **`*NexVia GNU/Linux`**（`INST-02` `GRUB_DISTRIBUTOR="NexVia"` 生效）。
  2. **本地控制台绑口与配置继承**：经 `tty1` 绑定 LAN=`ens3`（`10.10.10.1/24`），`HTTPS 443 /api/v1/init/status` 准确返回 `console_bound.lan_iface="ens3"`、`wan_mode="dhcp"`，且物理接口列表 `interfaces=["ens3"]` **零暴露 `br_lan1`/`lo`**。
  3. **Web 初始化与核心服务**：`POST /api/v1/init/apply` 完成 Argon2id 超管与初始配置落盘；**全部 7 项核心 systemd 服务 `active`**（`dnsdist`、`nexvia-api`、`nexvia-ctl`、`nexvia-dnsmasq`、`nftables`、`systemd-networkd`、`unbound`）。
  4. **默认安全边界**：`omnia_installed=False`（零预装可选组件）、SSH 22 端口默认关闭（`SSH_CLOSED_BY_DEFAULT_OK`）、`/api/v1/apps/entries` 实时返回 `proxy_entry=nexproxy` 且 `extensions=[]`（未安装应用零占位）。
  5. **洁净安装真实整盘容量基线（`vda`，20.0 G 物理盘，`D92` 去重统计）**：
     - 物理盘总容量：`21,474,836,480 B`（**20.0 G**）
     - 文件系统总计：`19,817,906,176 B`（**18.5 G**）
     - **洁净安装 + 初始化后实际占用**：`892,715,008 B`（**0.83 G**，占比 **4.5%**）
     - 文件系统剩余可用：`17,892,556,800 B`（**16.7 G**）
     - 未分配/交换区/元数据预留：`1,656,930,304 B`（**1.54 G**）

---

## 3. N3710 `L5` 物理机验收准入结论

- 候选版本 `nexvia-0.20.0-rc1-debian13-amd64.iso`（SHA256 `2a2eeafaa87f4fb7584b364e9bf735dd067f025a21242c25db4d187e2035b047`）已通过全部 `L3` 软件回归与 `L4-Full` 断网 KVM 全流程安装及冷启动验收，**正式提交为 N3710 物理机验收候选版本**，等待用户单独授权后执行物理机安装与物理显示器中文控制台验收。
