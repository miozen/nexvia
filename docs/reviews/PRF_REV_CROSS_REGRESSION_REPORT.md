# Nexvia · `PRF-REV：整改验收与交叉回归` 同 SHA 交叉回归报告

- **回归日期**：2026-12-14（Asia/Shanghai）
- **回归锁定基线（洁净 `dev`）**：`41100f12093176b62a446d9d49e9ccb2efeca201`（短哈希 `41100f1`）
- **原审查基线**：`a25edb0bc4e257a73ef6e3fa6e05dedbfd86d29a`（[PRE_RELEASE_REVIEW.md](pre_release_a25edb0/PRE_RELEASE_REVIEW.md)）
- **上位契约与产品决策**：
  - [IMPLEMENTATION_ACCEPTANCE_CONTRACT.md](../IMPLEMENTATION_ACCEPTANCE_CONTRACT.md)（`ENG-D02` 六级功能成熟度契约）
  - [PRF_REMEDIATION_PLAN.md](../PRF_REMEDIATION_PLAN.md)（40 项缺陷追踪矩阵）
  - [DECISIONS.md](../DECISIONS.md)（`D81`：取消 J4125 16GB 硬性容量限制、Nexvia 基础主线与 Omnia 详细业务迁移独立双轨并行；`ENG-D03`：阶段性 Debian/DEB 集成 `L4-Stage` 与完整离线 ISO/VM `L4-Full` 明确分层）

---

## 1. 同 SHA 制品清单（SHA256 可追溯）

本轮全部软件验证与四套洁净 `debian:trixie` E2E 交叉回归均基于同一洁净 `dev` 提交 `41100f12093176b62a446d9d49e9ccb2efeca201` 编译生成的静态 `linux/amd64` 二进制、前端零 CDN 静态产物、DEB 包与离线本地仓库：

| 制品 | SHA256 |
|---|---|
| `nexvia-api` (`linux/amd64`, CGO=0) | `17972c36c70b55fd02a60067f6c7f264a07f75806c9508e142f023d13100ca06` |
| `nexvia-ctl` (`linux/amd64`, CGO=0) | `0843fe6446139f591a840815d9d0a2d027b43d5621f6d33509f6fdfb4a1dbf70` |
| `nexvia-omnia` (`linux/amd64`, CGO=0) | `d957234ec84404facebb0c3c84555db75f9a8a25cd1c3c508a742d536972ec1b` |
| `nexvia-rescue` (`linux/amd64`, CGO=0) | `6ca4666462fc47571ccfae7e6ec2523fd2ed46d2f7c2d2fbae0f2b51a126a52d` |
| `nexvia-base_0.17.0-prf6_amd64.deb` | `49b016b7a6e49df0b9f0b5666952c6f02ce6079573dfc9a7cd19955a5441a969` |
| `nexvia-omnia_0.5.0-r5_amd64.deb` | `38e38646d21cfa9c79f973a252b1960cd19eed84d4993ea35d33d4903113b017` |

---

## 2. 同 SHA 全量交叉回归执行结果

| 验证层级 | 执行命令 / 套件 | 结果 | 关键证据与覆盖范围 |
|---|---|---|---|
| **I03 测试门禁自测** | `bash packaging/tests/test_gate_assertions.sh` | **PASS** | `I03_GATE_ASSERTION_SELF_TEST: PASS`（负向断言失效检测门禁生效） |
| **文档与基线校验** | `python3 scripts/check_docs.py --mode all` | **PASS** | `required=30, history_preserved=2, baseline_blobs=24, matrix_ids=66, links=158, prototypes=3` |
| **Python 脚本单测** | `python3 -m unittest discover -s tests` | **PASS** | 10/10 OK |
| **前端安全审计与构建** | `npm audit --audit-level=moderate && npm run typecheck && npm run build` | **PASS** | `found 0 vulnerabilities`（`A09` 关闭）；`1644 modules transformed`；`dist/` 零外部 CDN URL |
| **Go 全量竞态与契约** | `go test -race -count=1 -p 4 ./internal/... ./cmd/...`（`golang:1.26-bookworm`） | **PASS** | **19/19** Go 包全部通过；含 `TestV05OpenAPIRouteZeroDiff`（82 条路由双向零差集）及全部 `PRF-01/02/03/05/06` 回归测试 |
| **Debian 13 E2E · PRF-01** | `packaging/deb/verify_prf01_debian_e2e.sh`（洁净 `debian:trixie` + `NET_ADMIN`） | **PASS** | `PRF01_DEBIAN13_REAL_DEB_E2E: PASS`（443 绑定、首启隔离、120s 试生效防绕过/看门狗回退、过期版本 409、空组零匹配、三角色脱敏/403/会话吊销/TOTP、救援只读预览 vs `-execute`） |
| **Debian 13 E2E · PRF-02** | `packaging/deb/verify_prf02_debian_e2e.sh`（洁净 `debian:trixie` + `NET_ADMIN`） | **PASS** | `PRF02_DEBIAN13_REAL_DEB_E2E: PASS`（单 WAN 本机默认路由、VLAN Access/Trunk/PVID 统一编译、PPPoE IPv6-PD、严格 DHCP 启停与多池、有序首条匹配 ACL、Hairpin DNAT+SNAT、严格无明文降级 DNS、PPPoE 差异清理与多 WAN 优先级） |
| **Debian 13 E2E · PRF-03** | `packaging/deb/verify_prf03_debian_e2e.sh`（洁净 `debian:trixie` + `NET_ADMIN`） | **PASS** | `PRF03_DEBIAN13_REAL_DEB_E2E: PASS`（`OBJ-08` 同表 `nexvia_base` 原子激活与坏包保旧、`px_in` Table 100 交付与逐族回退、限期应急直连、`strict_proxy` fail-closed 零降级、组件密钥保留与服务生命周期） |
| **Debian 13 E2E · PRF-06** | `packaging/deb/verify_prf06_debian_e2e.sh`（洁净 `debian:trixie` + `NET_ADMIN`） | **PASS** | `PRF06_DEBIAN13_DELIVERY_E2E: PASS`（`traceroute` 依赖闭包、离线仓 `Release`/`repo-manifest.json` v2 SHA256、首次安装模板拷贝、修改 LAN 为 `10.88.88.1/24` 后 `dpkg -i` 升级零覆盖、无 `|| true` 吞错） |

> **零回归结论**：全部 4 套覆盖 `PRF-01`、`PRF-02`、`PRF-03`、`PRF-06` 的洁净 `debian:trixie` 真 DEB 与内核验证套件在**同一 `nexvia-base_0.17.0-prf6_amd64.deb`（`49b016b7...`）**上一次性全部通过，未发现跨阶段回归。

---

## 3. 40 项审查缺陷汇总状态（按 `D81` 双轨与 `ENG-D02` 六级成熟度）

| 轨道 | 缺陷范围 | 数量 | 当前状态 | 说明 |
|---|---|---:|---|---|
| **Nexvia 基础主线** | `A01–A09`, `N01–N07`, `L01–L05`, `V01–V05`, `M01–M05`, `I01–I05` | **36** | **36/36 完成 `L3 + L4-Stage` 整改并通过同 SHA 交叉回归** | 其中 `A09` 已彻底关闭（0 漏洞）；其余 35 项均已通过同 SHA Go `-race` 与四套洁净 `debian:trixie` 真 DEB/内核验证；PID 1 `systemd`/断网 QEMU/Playwright 浏览器/真实线路项如实归入 `L4-Full` 与 `L5/L6`。 |
| **Omnia 独立轨道（`D81`）** | `O01–O04` | **4** | **`OPEN`（独立轨道保留追踪）** | 按 `D81` 决策：不阻塞 Nexvia 基础系统独立研发、离线 ISO 交付与基础实机验收；保留在 `PRF-04` 独立专题中推进，完整产品发布前仍须完成 Omnia 独立验收及集成验收。 |

---

## 4. `PRE_RELEASE_REVIEW.md` A～I 九项准入结论重判（严格遵循 `ENG-D02`）

| 准入问题 | `a25edb0` 原判 | `41100f1` 交叉回归重判 | 诚实依据与剩余关闭条件 |
|---|---|---|---|
| **A. 当前 `dev` 是否存在必须修复的基础系统软件实现缺陷** | FAIL（存在 36 项基础 + 4 项 Omnia） | **基础主线 PASS（36/36 已完成 `L3 + L4-Stage`）；Omnia 独立轨道仍 `OPEN`（`O01–O04`）** | 基础系统 5 项 P0 与 31 项 P1/P2 均已在 `41100f1` 上通过源码、Go `-race`、OpenAPI 82 路由零差集与 4 套洁净 `debian:trixie` 真 DEB/内核交叉回归；`O01–O04` 依 `D81` 留在独立 `PRF-04` 轨道追踪。 |
| **B. 是否允许冻结正式产品实机验收的软件基线** | FAIL | **基础系统软件基线：CONDITIONAL PASS（可冻结 `L4-Full` 候选基线，待补齐 `L4-Full` 后冻结实机基线）；完整产品：FAIL（待 `PRF-04`）** | 36/36 基础缺陷已达成 `L3 + L4-Stage`，但依 `ENG-D02`，在未完成断网标准 QEMU/KVM Debian 13 虚拟机（PID 1 `systemd` + UEFI/Legacy 双引导 + Playwright 桌面/390px 浏览器 E2E）前，不越级宣称 `L4-Full` 通过。 |
| **C. 是否允许制作 N3710 正式验收离线 ISO** | FAIL | **CONDITIONAL PASS（具备进入 `L4-Full` 离线 ISO 构建与断网 KVM 验收窗口的前置软件条件；正式制盘须用户单独授权）** | `I01`、`I02`、`I03`（门禁）、`I04`、`I05`、`A01` 已在 `41100f1` 全部完成 `L3 + L4-Stage` 整改；实际离线 ISO 制作与断网 QEMU/KVM 装机验证（`L4-Full`）仍需用户明确授权后执行。 |
| **D. 是否具备进入 N3710 正式产品实机验收条件** | FAIL | **FAIL（待完成 `L4-Full` 断网 KVM ISO 验收与用户单独授权）** | 需先由用户授权完成 `L4-Full`（同 SHA 离线 ISO 在断网 QEMU/KVM 虚拟机走完 UEFI/Legacy 双引导、人工选盘/取消、重启、LAN 443 初始化与基础路由验收），再经用户单独授权进入 N3710 隔离实机验收（`L5`）。 |
| **E. 是否具备 J4125 生产切换条件** | FAIL | **FAIL** | 必须先通过 `L4-Full` 与 N3710 隔离实机验收（`L5`），再在 J4125 单独执行容量峰值、异机恢复、运营商真实 PPPoE/IPv6-PD、生产窗口回切与长稳验收（`L6`）。 |
| **F. 不安装任何可选组件，爱快既定能力是否完整** | FAIL | **软件与阶段性 Debian/DEB 集成：PASS（`L3 + L4-Stage`）；实网/实机：`ACCEPTANCE-PENDING`** | 零 Omnia / 零 Docker 条件下，单/多 WAN、本机默认路由、VLAN Access/Trunk/PVID、PPPoE+PD、DHCP 多池、有序 ACL、Hairpin/ExtraCIDR NAT、严格 DNS 与 120s 防失联均已通过同 SHA `debian:trixie` E2E；真宽带多网口客户端转发留待 `L4-Full` 与 `L5`。 |
| **G. Omnia 是否完整保留确认的迁移范围** | FAIL | **FAIL（按 `D81` 独立轨道追踪，尚未进入 `PRF-04` 实施）** | `O01–O04` 保持 `OPEN`，不关闭不舍弃；按 `D81` 不阻塞基础系统独立验证，但在完整产品发布前必须完成独立 `PRF-04` 专题实施与双轨集成验收。 |
| **H. 存储预算与容量门禁是否合理** | FAIL（原 16GB 预算证据不足） | **PASS（软件门禁，按 `D81` 通用治理）；实机峰值：`ACCEPTANCE-PENDING`** | `D81` 已正式取消 J4125 16GB 硬限制，改为基于 `/` + `/var` 双挂载实际余量与 3× 解包/回退峰值的通用存储治理门禁（`I05` 已通过单测）；实机安装后基线与长期运行峰值于 `L4-Full`/`L5`/`L6` 实测归档。 |
| **I. 当前代码与交付体系是否适合长期维护** | CONDITIONAL PASS | **PASS（基础系统架构与门禁收敛完成）** | 四进程权限边界、串行事务锁、受管文件清单、OpenAPI 82 路由双向零差集 CI 门禁、`npm audit` 0 漏洞、`I03` 断言门禁及 `ENG-D02` 六级成熟度契约已全部固化入库。 |

---

## 5. 下一步可选授权路径

本轮 **`PRF-REV：整改验收与交叉回归`** 在洁净 `dev` `41100f1` 完成同 SHA 交叉回归后停止，未制作正式 ISO、未切 `release/*` 分支、未触碰 N3710/J4125。等待用户决策以下任一或并行推进路径：

1. **授权 `L4-Full` 标准 Debian 13 QEMU/KVM 离线 ISO 全链路验收**：在隔离虚拟环境中构建同 SHA 离线测试 ISO，验证 UEFI/Legacy 双引导、人工选盘/取消、断网装机、PID 1 `systemd` 重启、LAN 443 初始化、Playwright 桌面+390px 浏览器 E2E 与真实多网口转发。
2. **启动独立专题 `PRF-04：Omnia 完整业务迁移（独立轨道，D81）`**：以锁定原仓 `miozen/Omnia` `dev`（`78ad0860bf6959a59dc4211dd4a5f732a0156388`）为基准，专题设计与实施 `O01–O04` 完整业务迁移。
