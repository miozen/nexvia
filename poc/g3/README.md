# Nexvia PoC-03 G3 隔离实验说明 (`W` 阶段)

本目录承载分支 `poc/g3-dns-components` 下面向 **G3（DNS 与组件独立，`POC_VALIDATION_MATRIX.md` §4 全部 14 项：`T01-12`、`T02-10`、`T02-11`、`T03-02`～`12`）** 的无特权 WSL2（`unshare -Urn`）隔离实测脚本，绝不修改宿主网络、路由、防火墙、DNS、`sysctl`、N3710 或 J4125 生产设备。

## 文件说明

- [lab.py](lab.py)：6 命名空间隔离拓扑（`ns_wan1` / `ns_wan2` / `ns_dut` / `ns_proxy` / `ns_svc` / `ns_cli1`）、基础 `nftables` 门禁、域名关联动态集 `dom_direct_v4`、`app_br` 模拟容器桥及双出站服务口 `svc_run`/`svc_upd`。
- [g3_probes.py](g3_probes.py)：可编程动态状态 DNS 服务端（正常/超时/拒绝/CNAME/A/AAAA）、HTTP/TLS 服务端及探测探针。
- [run_g3_w.py](run_g3_w.py)：结合系统 `dnsmasq 2.90`（`--nftset`）、官方 `sing-box v1.15.0-beta.1` 与本地 `Node.js v20` 执行全部 14 项 `W` 子项验证，输出脱敏证据到 [../../evidence/poc-03/](../../evidence/poc-03/) 并校验宿主不变性。

## 运行方式

```bash
python3 poc/g3/run_g3_w.py                # 运行全部 14 项并写入 evidence/poc-03/
python3 poc/g3/run_g3_w.py --no-evidence  # 回归复测但不改写证据文件
```
