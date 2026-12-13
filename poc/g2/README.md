# Nexvia PoC-02 G2 隔离实验说明 (`W` 阶段)

本目录承载分支 `poc/g2-tproxy` 下面向 **G2（双级分流与 `sing-box`/TUN 隔离）** 的无特权 WSL2（`unshare -Urn`）真实数据包验证脚本，绝不修改宿主网络、路由、防火墙、DNS、`sysctl`、N3710 或 J4125 生产设备。

## 文件说明

- [lab.py](lab.py)：7 命名空间隔离拓扑（`ns_wan1` / `ns_wan2` / `ns_dut` / `ns_proxy` / `ns_cli1` / `ns_cli1b` / `ns_cli2`）与 `nftables`（`nexvia_base`、`nexvia_nat`、`nexvia_divert`）及多 WAN 策略路由表（`201`/`202`/`100`）。
- [net_probes.py](net_probes.py)：真实 TCP/UDP/HTTP/DNS/PMTU 探针。
- [run_g2_w.py](run_g2_w.py)：结合官方静态 `sing-box` 二进制执行 `T02-01`～`09` 与 `T02-12` 的 `W` 子项，并在运行结束/中断时校验宿主不变性与临时资源清理。

## 复现前提与依赖锁定

- 验证所用核心：`SagerNet/sing-box` `v1.15.0-beta.1`（1.15 最新测试版；官方发布压缩包 `sing-box-1.15.0-beta.1-linux-amd64.tar.gz`，SHA256 `de79d0b54d1e633072b97500d914ee22917cbe5cd328b01a1d2a74dc6cc1d686`；解压二进制 SHA256 `25e220f3011b780cb7b042d3f975bbac5358e2acadf0f657eb414d3347180645`，Go `1.27.5` `CGO: disabled`，许可 `GPL-3.0-or-later`）。注：此前基线曾兼容核验 `v1.14.9`，已依用户要求切至 `1.15` 最新测试版验证。
- 上游 `Omnia dev` 基线：`78ad0860bf6959a59dc4211dd4a5f732a0156388`（`profiles/main-profile.json` blob `a292ada8e961362958062864d0c9e883e19f5f66`）。
- 为保持仓库轻量化，官方二进制不提交入 Git；默认读取 `/tmp/nexvia-poc02-bin-1.15/sing-box` 或 `--sing-box-bin` / `NEXVIA_SING_BOX_BIN`。

## 运行方式

```bash
python3 poc/g2/run_g2_w.py                # 运行全部 10 项并输出 evidence/poc-02/
python3 poc/g2/run_g2_w.py --no-evidence  # 回归复测但不改写证据文件
```
