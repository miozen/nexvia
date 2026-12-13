# Nexvia PoC-04 证据索引 (`W` + N3710 `V/H` 阶段)

本目录记录分支 `poc/g4-security-ops` 在 WSL2（`W`）及 N3710 标准 Debian 13.8 实机（`V/H`）下针对 **G4（配置及平台，`POC_VALIDATION_MATRIX.md` §5 全部 15 项：`T02-13`、`T04-01`～`14`）** 的实测证据。仅代表对应环境技术验证结论，**不替代正式业务代码实现、真实浏览器渲染验收、实体硬断电或 J4125（i226 / 16GB）双机验收**。

## 1. N3710 标准 Debian 13.8 实机联合测试（`PoC-04V/H`）

- 运行编号：`POC04-VH-20261213T115056Z`（物理铜缆 `enp1s0↔enp2s0`，内核 `6.12.117+deb13-amd64`，`enp4s0` 管理不变性 `True`）
- 离线静态运行 Go 1.27.5 二进制：`nexvia-g4-probe`（`CGO_ENABLED=0`，`12,038,304` 字节，`not a dynamic executable`，SHA256 `db93d656236a40b4612c8450b4685419672044255d38a0bde5f5321ad31055cf`）
- 可读报告：[poc-04vh.md](poc-04vh.md)
- 原始 JSON：[poc-04vh.json](poc-04vh.json)
- 实验脚本：[run_poc04_vh.py](../../poc/n3710/run_poc04_vh.py)
- 综合结论：**6 组（`VH-G4-01`～`06`）全部 `PASS`，`MGMT invariance: True`**——实机离线原生通过全部 12 项 Go 探测（9.25s）、WSL2→N3710 跨机 `age` 加密备份解密 SHA256 一致（`3f8e2113...`）、Debian 13 `systemd-run`（`User=nobody` / `CapEff=0`）沙箱与 UDS `0600` 拒绝越权、真实 `systemd-run AccuracySec=1s` 独立回退抗 Web `SIGKILL`、并发管理/SQLite/Argon2id 负载下物理铜缆转发稳定（`325.8 Mbps`）。

## 2. WSL2 隔离全套实测记录 (`W` 阶段)

- 运行编号：`POC04-W-20261213T114933Z`
- 可读报告：[latest.md](latest.md) / [POC04-W-20261213T114933Z.md](POC04-W-20261213T114933Z.md)
- 原始 JSON：[latest.json](latest.json) / [POC04-W-20261213T114933Z.json](POC04-W-20261213T114933Z.json)
- 实验脚本：[run_g4_w.py](../../poc/g4/run_g4_w.py) / [go_probe/main.go](../../poc/g4/go_probe/main.go) / [go_probe/probe_test.go](../../poc/g4/go_probe/probe_test.go)
- 综合结论：**15/15 项（`T02-13`、`T04-01`～`14`）全部 `W-PASS`**，含 `go test -race` 零竞态、`check_docs.py --mode all` 与 `unittest` 交接演练。
