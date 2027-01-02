# Antigravity 原生 DEB 依赖与运行状态复验（WIP）

2027-01-02，基线 76883ac。SYS-03：组件管理中心、SYS-05：Debian 软件源及更新。

## P1 审查与整改

AG-P1-06。原基线 internal/appplatform/host_driver.go:545-601 在 dpkg -i 已修改系统后调用全局 apt-get install -f 修复依赖，未绑定出站，且吞掉 systemd daemon-reload/enable --now 失败。另发现 cmd/nexvia-ctl/main.go 通用 URL 安装自动 manifest 的 source_type/服务字段不符合 APP-01 契约，离线上传 Web 采用简化 manifest 字段，无法经后端完整验证。

- internal/appplatform/deb_dependencies.go：安装前 APT 本地模拟；禁止移除包、升级现有依赖及修改受保护包；缺依赖时复用签名 APT 私有源、代理、索引、缓存，实际下载完成后再次核对计划并以 --no-download 应用。无网络回退，实际包版本回读和 systemd 状态均纳入验收。
- internal/appplatform/host_driver.go 通用 DEB 执行路径：删除 dpkg 失败后全局修复行为，验证旧版缓存及摘要、保护未登记的既有包，初装失败清理目标包，升级失败恢复已验证旧包及运行态。APT 专用事务仍独立调用原验证和补偿逻辑。
- cmd/nexvia-ctl/main.go、internal/ops/apt_sources.go：URL 检查和安装严格使用服务器端 NexProxy 端点，显式直连清除客户端代理；确认摘要必填且与实际字节一致。实际包内容中检测 systemd unit，据此生成有效完整 manifest，歧义服务要求显式 manifest。离线上传简化字段以实际包身份与摘要补全。既有 BASE-D08 双层写入门禁保留。

## 实际复验

独立无外网 Debian Legacy KVM，真实 signed APT HTTP 仓库及 loopback 代理夹具：

- 死代理时依赖 preflight 失败，实际目标包及依赖均未安装。
- 通过 APT 签名索引获取实际缺失依赖，使用独立缓存完成原生 DEB 安装，实际依赖版本、目标软件包及独立 systemd 服务运行通过。严格代理请求 3、direct 0。
- 实际 systemd ExecStart 缺失导致新装失败，目标包清理且未登记；已安装目标更新失败后实际回退旧 DEB、服务 active、版本与记录一致。
- 先前 APT 专项 signed repository 更新、摘要拒绝和失败/手动回退再次复验。
- 真实 ctl 只读检查安装包识别 unit 与实际 URL 检查；BASE-D08 写入门禁如实拒绝原生 Web-shaped 上传/URL 安装尝试。写执行链在独立 HostDriver 真实验证；未将 UDS 拒绝冒充可用产品安装。

首次 APT 应用失败，定位离线缓存的目标 DEB 缺失后补齐标准缓存名并实际回归。此前实际控制端测试首次按写入成功断言，触发既有 BASE-D08 门禁，已纠正验证期望并保留门禁。

最终独立 KVM 测试 TestIsolatedAPTComponentUpgrade 6.68s 和 TestIsolatedNativeDEBDependencies 6.40s 均 PASS，测试及外层容器 exit 0，日志 /tmp/nexvia-compose-legacy-vm.NnxWfW/native-deb-vm.log，SHA256 d6ea6208c94b191bc545c2fb171087ee23805dd0426dff40eb83fd7a5fc7f27a。

同一最终源码 go test -race -count=1 ./... 35/35 包通过（新增控制端 manifest 测试包），go build ./cmd/... exit 0，无编译警告。日志 /tmp/nexvia-native-deb-verified.eG4rU3/{race,build}.log，race SHA256 20ae7b8903a8f870a631beb00fd64517b33e195fa7b9c6222ce7b72988e23e5e。本轮无前端变动。

## 剩余范围

当前取得通用原生 DEB 依赖、失败恢复、状态及实际只读入口 L4 子场景证据。依赖包安装后的跨包维护脚本任意出站、通用原生 DEB 中断电源/进程恢复日志、磁盘写满与全量事务边界和产品浏览器集成仍 WIP。失败后此前新安装且可复用的依赖留在系统，未执行自动全局清理或移除已有包。未经独立验收不宣称完整发布验收通过。

固定 BASE-09：基础系统集成、安装制品及隔离长稳 72h PASS；BASE-10：N3710 实机测试及长稳 仍运行。未操作固定长稳容器、物理机、正式 ISO 或合入 dev。下一项 AG-P1-07 Cloudflared 配置与实际运行，随后 AG-P1-08 DDNS 参数实效。
