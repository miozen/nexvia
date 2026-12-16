# INST-05 离线 DEB、本地组件仓与双固件 ISO 构建验收报告

- **任务阶段**：`INST-05：完整离线制品构建与隔离环境验收`（Track C 交付验收阶段）
- **日期**：2026-12-16
- **源码基线**：`dev` `144f012`（已集成 Track A `APP-00`～`06`、Track B `NexProxy` `D3` + `O01`/`O02`/`O04`、Track C `INST-01`～`04`、Track D `UI-REFINE` 核心）
- **构建与验证容器**：`golang:1.26-bookworm`（Go 1.26.12，UID `1000:1000`）+ `nexvia-iso-qemu:trixie`（Debian 13 / `xorriso 1.5.6`，UID `1000:1000`）
- **基底镜像**：`/mnt/d/00_Inbox/debian-13.8.0-amd64-netinst.iso`（758 MB）
- **边界声明（`ENG-D02`）**：本轮完成三套正式 `.deb`、离线本地组件仓与 UEFI+Legacy 双固件 `NexVia` ISO 配方构建及回读验证（`L4-Stage` 交付构建闭环）；**本次构建未打包第三方 Debian `pool/deps/*.deb` 全量离线依赖包且未启动 QEMU 完整断网安装虚拟机**，因此正式 `L4-Full` 断网 KVM 安装与各阶段整盘占用基线记录、以及 `L5` N3710 物理机实测仍保留为后续必经门禁（未擦除物理机、未合入 `main`）。

---

## 1. 同 SHA（`144f012`）实测制品与核验结果

| 制品 / 门禁项 | 实测规格 / 输出 | 验证结果 |
| --- | --- | --- |
| 5 个静态 amd64 Go 二进制 | `nexvia-ctl`（12M）、`nexvia-api`（12M）、`nexvia-rescue`（7.6M）、`nexvia-omnia`（11M）、`nexproxy`（11M），`CGO_ENABLED=0` 剥离符号 | **PASS** |
| `nexvia-base_0.20.0-inst05_amd64.deb` | 11 MB；核验 `Package: nexvia-base`，零依赖 `nexvia-omnia` 或 `nexproxy` | **PASS** |
| `nexproxy_0.20.0-inst05_amd64.deb` | 3.6 MB；核验 `Package: nexproxy`、`Replaces: nexvia-omnia`、`Conflicts: nexvia-omnia`、内嵌 `/usr/share/nexvia/apps/nexproxy/app-manifest.json`，解压运行 `nexproxy -version` 输出 `nexproxy 0.3.0-om3 (contract 1.0.0, app_id=nexproxy)` | **PASS** |
| `nexvia-omnia_0.20.0-inst05_amd64.deb` | 3.5 MB（过渡兼容包） | **PASS** |
| 离线本地组件仓 (`/opt/nexvia-repo`) | 生成 `Packages`、`Packages.gz`、`Release`、`repo-manifest.json`（v2）与 `SHA256SUMS`，`sha256sum -c SHA256SUMS` 3/3 OK | **PASS（`DEB_AND_REPO_ISOLATION_VERIFIED_OK`）** |
| `nexvia-0.20.0-inst05-amd64.iso` | `xorriso 1.5.6` 生成 396,928 扇区混合 UEFI+Legacy ISO（SHA256 `c4af86b5f22149cc02bbcc01fc6562a0ce60f49d3fafb748b8e73c657ed685ec`）；双固件回读校验 `/boot/grub/grub.cfg` 与 `/isolinux/txt.cfg` 均准确注入 `NexVia` 引导与 `preseed/file=/cdrom/preseed.cfg` | **PASS（`ISO_UEFI_LEGACY_READBACK_VERIFIED_OK`）** |

---

## 2. N3710 物理机正式验收前置清单

在提请用户授权 N3710 物理机安装测试前，剩余两项明确前置工作：
1. 在 `nexvia-iso-qemu:trixie` 中带完整 Debian 13 离线依赖闭包（`DEPS_DIR`）执行一次 `L4-Full` 断网 KVM 全流程安装，记录洁净安装 / 初始化 / 安装组件 / 升级峰值 / 升级后的**整盘真实容量基线**；
2. 用户审阅后授权制作最终实机 ISO 并按防误擦盘向导执行 N3710 `L5` 物理显示器中文控制台与冷启动实测。
