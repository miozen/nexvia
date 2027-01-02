# Antigravity 组件配置事务及失败回退复验（WIP）

2027-01-02，基线 969eba2。SYS-03：组件管理中心、SYS-04：Docker 管理。

## P1 缺陷与整改

AG-P1-04 组件配置事务。原基线 internal/appplatform/host_driver.go:959-1076 先提交 app-configs JSON，再忽略 .env 写入错误，然后重编译与执行 Linux 服务。Compose 启动失败仍留下新参数、新 .env、新锁；非 Compose 重启失败可能返回 saved=true、applied=false。持久配置与实际运行态存在分叉。

- internal/appplatform/config_transaction.go:42-95、137-239：在写入前持久化 0600 的恢复日志，保存参数、.env、resolved.yml、锁、注册状态；缺失文件与权限区分。失败以独立上下文恢复文件和实际运行态，回退失败保留恢复日志、标记错误并阻止后续相关变更。日志删除及文件恢复同步父目录。
- internal/appplatform/host_driver.go:959-1091：通用保存和生效入口持有每应用锁，所有写入及运行失败传播；Compose 使用实际 up --wait --pull=never --no-build 和镜像校验；普通 DEB 服务重启失败进入同一恢复路径。
- internal/appplatform/lifecycle.go:218-229、365-383、440-477：恢复期间阻断并发任务、读回上一已提交参数，探测不得覆盖进行中事务或已变化的注册记录。cmd/nexvia-ctl/main.go:95-105 启动时重放配置恢复，注册/注销也进入任务锁。保留原有保存但不生效及人工停止语义。

## 实际失败注入

独立无外网 Debian KVM（已独立复制的 Legacy 开发来宾），实际 Docker 和 systemd，使用生产 HostDriver.SaveAndApplyConfig 入口：

1. 实际 Compose 由 VALUE=old 成功变更为 new，读回容器 .Config.Env、注册状态、参数 JSON、.env、resolved 锁；全部一致。
2. 将启动命令变更为不存在的 /nonexistent-worker 并提交 VALUE=bad，真实 Docker 启动失败，恢复前一版本的容器、参数、环境文件、锁及注册状态；恢复日志清理。
3. 真实运行态及持久配置切换至 interrupted，并保留实际事务日志；另建 PlatformManager、重放恢复入口，回到 new。恢复期间升级任务被拒绝，公共配置读回仍为 new。
4. 使用真实只读 bind mount 使 .env 与恢复写入失败；请求报错、恢复日志保留、后续任务被拒绝。解除只读挂载后重新执行恢复，实际 Docker 及持久配置恢复至 new。
5. 来宾真实 systemd 服务在 ExecStartPre 根据候选环境返回失败，配置请求拒绝，旧参数与旧 .env 恢复，旧服务 is-active=active。

TestIsolatedComponentConfigTransaction PASS，17.50s，exit 0。日志 /tmp/nexvia-compose-legacy-vm.NnxWfW/config-txn-vm.log，SHA256 ab4376995b187d8ff3e6eec69eed00a55a0548b05ef9bb43b45b5b6655fa02a9。首次独立复验通过，增加真实文件系统故障与并发门禁后最终复验再次通过。

独立无网络 Go 容器最终同一源码 go test -race -count=1 ./... 34/34 包通过、go build ./cmd/... exit 0，无编译警告。日志 /tmp/nexvia-config-txn-retest.bhRmJI/{race,build}.log，race SHA256 bbce85fe49205c1fa6fdc946bbf82b2eb380c24455b192d46adbf395ba022cba。本轮无前端代码变更，前端沿用上一批已验证状态。

## 剩余范围

本轮获得通用组件事务的 L4 子场景证据。进程重启通过新 manager 重放持久日志验证；真实 SIGKILL/断电及更大范围的产品集成仍待验证。特定扩展服务配置入口、原始 Compose 部署解析及初装镜像信任、其他 APT 依赖出站和组件运行态仍需后续专项复验。AG-P1-05 通用 Compose 初装已复查发现：基线 internal/appplatform/host_driver.go:130-151 生成通用 manifest 前未合并独立 compose_yaml，Web 实际请求拆分字段；同文件:559-652 初装解析仍为 root，滚动标签准入与镜像锁矛盾，且启动命令未等待全部容器就绪。下一批继续整改。

固定 BASE-09：基础系统集成、安装制品及隔离长稳 72h 已 PASS；BASE-10：N3710 实机测试及长稳 仍运行。未访问固定长稳容器及物理机，未制作正式 ISO、未合入 dev。
