# Nexvia PoC-04 G4 隔离实验说明 (`W` 阶段)

本目录承载分支 `poc/g4-security-ops` 下面向 **G4（配置及平台，`POC_VALIDATION_MATRIX.md` §5 全部 15 项：`T02-13`、`T04-01`～`14`）** 的 WSL2 隔离实测工具与自动化脚本，仅用于技术选型与边界实证，不构成正式产品业务代码。

## 文件说明

- [go_probe/main.go](go_probe/main.go) / [go_probe/probe_test.go](go_probe/probe_test.go) / [go_probe/go.mod](go_probe/go.mod)：基于 Go 1.27.5（`CGO_ENABLED=0` 静态构建）、`modernc.org/sqlite`、`filippo.io/age`、`golang.org/x/crypto/argon2` 与 `golang.org/x/sys/unix` 的可移植探测程序，实测 SQLite WAL/满盘/损坏隔离、`VACUUM INTO`/迁移回滚/`age` 加密、UDS `SO_PEERCRED`/白名单/脱敏、会话/CSRF/3 角色 RBAC、乐观锁/动态合并、跨资源局部回退、独立进程 120s 保护与 `SIGKILL`/断电恢复、幂等/单调时钟及有界并发任务。
- [run_g4_w.py](run_g4_w.py)：串联编译静态 amd64 探测程序、运行全套 15 项 `W` 子项验证（含 `T04-02` 原型无外链 CDN/77 导航/OpenAPI 3.1 契约、`T04-12` Omnia 适配、`T04-14` `go test -race` + `check_docs.py` + `unittest` 交接演练）并输出脱敏证据到 [../../evidence/poc-04/](../../evidence/poc-04/)。

## 运行方式

```bash
python3 poc/g4/run_g4_w.py                # 运行全部 15 项并写入 evidence/poc-04/
python3 poc/g4/run_g4_w.py --no-evidence  # 回归复测但不改写证据文件
```
