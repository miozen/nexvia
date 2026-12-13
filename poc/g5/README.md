# Nexvia PoC-05 G5 隔离实验说明 (`W` 阶段)

本目录承载分支 `poc/g5-delivery-ops` 下面向 **G5（交付运维，`POC_VALIDATION_MATRIX.md` §6 全部 15 项：`T05-01`～`15`）** 的 WSL2 隔离实测脚本，仅用于交付链路、恶意归档防护、日志/观测预算与 66 项追溯审计的前置验证，不构成正式产品业务代码或完整离线 ISO 产物。

## 文件说明

- [run_g5_w.py](run_g5_w.py)：验证可复现 `dpkg-deb` 构建与 preseed 选盘确认守卫（`T05-01`）、首启绑定与人工停服保留（`T05-03`/`04`）、NTP/任务互斥与 APT 签名守卫（`T05-05`/`06`）、纯 UI 零断流切换与控制/schema 回退（`T05-07`）、离线导入/架构/16GB 空间阈值（`T05-08`/`09`）、7 份备份保留与真实恶意 `tar.gz` 拦截（`T05-10`/`11`）、离线应急救援/64 位计数防负值/256MB 日志预算/有限抓包与告警脱敏（`T05-12`～`14`），并如实标注 `T05-02`（`DEFERRED_VH`）与 `T05-15`（`W-AUDIT` 66 项追溯审计），输出证据到 [../../evidence/poc-05/](../../evidence/poc-05/)。

## 运行方式

```bash
python3 poc/g5/run_g5_w.py                # 运行 G5 W 全部 15 项并写入 evidence/poc-05/
python3 poc/g5/run_g5_w.py --no-evidence  # 回归复测但不改写证据文件
```
