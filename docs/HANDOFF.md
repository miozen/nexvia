# Nexvia — HANDOFF

日期：2026-12-12
阶段：PoC-01B-W（分支 `poc/g1-network` G1 全部 10 项 `W` 子项及 G2 前置 2 项本地隔离验证完成，待独立审查及合并 `dev` 授权）。

## 事实及证据
- **分支与策略**：任务分支 `poc/g1-network`（从 `dev` `4bc5bc2` 切出，基于 PoC-01A 已审查基线 `2710590` 继续实施）。本轮结束后推送 `poc/g1-network`，等待独立审查，不自动合并 `dev`。
- **PoC-01A 审查问题修正**：
  - 负向测试补齐正向对照（`T01-01` `:22`/`:8443`、`T03-01` 上游日志与进程存活、`T01-06` 黑名单进程存活、`T01-02`/`T01-05` LAN2 网关连通对照、`T01-09` IPv6 路由对照）；
  - `T01-03` VLAN 广播隔离补齐同 VLAN `v_vtrk.10` 广播接收正向对照（`vtrk10_l2_probe_hits=3` vs `v20_l2_probe_hits=0`）；
  - 可核实宿主机网络变化（路由/sysctl/`resolv.conf`/可用 `nft`）已纳入 `run_g1_w.py` 返回码 `1` 硬失败判定；
  - 建立 `evidence/poc-01/runs/<run_id>/` + `evidence/poc-01/INDEX.md` 增量历史保存机制，保留 PoC-01A 历史文件不覆盖；
  - `T01-09` 区分独立三层口 `d_lan_hp` Hairpin NAT（`PASS`）与宿主 `br_netfilter=1` 下 `br_lan1` 桥接 Hairpin NAT（`BLOCKED`），整项状态诚实记为 `PARTIAL`。
- **PoC-01B-W 隔离验证实测（`poc/g1/run_g1_w.py`）**：
  - 两次连续完整运行均退出码 `0`（Run ID：`POC01B-W-20261212T140703Z`、`POC01B-W-20261212T140747Z`），另通过 `SIGTERM` 异常退出清理检查（`rc=143`、`leftover_dirs=[]`、`leftover_procs` 无实验残留）；宿主机 IPv4/IPv6 路由、转发 sysctl 及 `/etc/resolv.conf` 均未变化（宿主 `nft list ruleset` 因非 root 如实标注 `UNVERIFIABLE_NON_ROOT`）。
  - **12 项总计 42 用例（41 `PASS` / 1 `BLOCKED`）**：
    - `W-PASS`（5 项）：`T01-01`（4）、`T03-01`（5）、`T01-06`（5）、`T01-02`（3）、`T01-03`（2）；
    - `PARTIAL`（G1 5 项 + G2 前置 2 项）：`T01-09`（5，含 1 `BLOCKED`）、`T01-04`（3，静态/DHCP 切换、断链回收、MTU 1492 SYN MSS 1460→1452）、`T01-05`（3，底层光猫直通、LAN2 拦截、地址重叠预检）、`T01-07`（3，静态 IPv6 原生转发、`dnsmasq` RA/RDNSS/SLAAC、双栈单族故障双向隔离）、`T01-10`（2，语法拦截与失联快照原子回滚且保留安全规则）、`T01-08`（3，G2 前置：双 WAN 独立表/`fwmark`/严格 `prohibit`/绑定探测与主备切回）、`T01-11`（4，G2 前置：10k v4 + 5k v6 `interval set` ~65ms 加载、原子替换、异常/`0.0.0.0/0` 拒绝保旧、单族缺库退回）。
  - **其余 54 项未执行**：以上结果仅证明 WSL2 `W` 子项，不绕过 G1 验收门槛、不代表标准 Debian/物理机/真实宽带通过，亦不代表正式进入 G2。
- **收敛后的后续 Debian 实机任务清单（`docs/POC_PLAN.md §21.3`）**：`systemd-networkd` 持久化、`PPPoE`、`DHCPv6-PD`、默认 LAN 桥接、`br_netfilter`（`bridge-nf-call-iptables=0`）与桥接 Hairpin NAT、Docker 安装前后网络行为对照、开机自治及故障/断电恢复；后续优先由 N3710 裸机承担适用 `V`/`H` 验证，不默认额外创建虚拟机。
- **物理与外围边界**：未建 VM、未初始化/擦盘 N3710、未改动 J4125 与宿主网络、未修改 `miozen/Omnia` 与 `SHA256SUMS` / `docs/history/*`，未编写正式业务代码，未冻结候选技术选型。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），工作树 `~/projects/nexvia`。
- 仓库可见性提醒：`miozen/nexvia` 仍为 `public`（`private: false`），待用户确认。
- 分支基线：`main`/`origin/main` = `1c896eb`；`dev`/`origin/dev` = `4bc5bc2`；当前任务分支 `poc/g1-network`（实际最新 commit SHA 与 CI 状态以本轮六部分汇报为准）。

## 当前阻塞及下一步
- 待独立审查与用户授权：
  1. 审查 `poc/g1-network` 的 PoC-01A 修正与 PoC-01B-W 实测证据，决定是否授权合并至 `dev` 并做集成回归；
  2. 决定是否授权进入 **PoC-00C-H**（N3710 控制台/擦盘与 Debian 13 隔离安装），在 N3710 实机上关闭上述 7 项标准 Debian + `H` 级 G1 验收。
