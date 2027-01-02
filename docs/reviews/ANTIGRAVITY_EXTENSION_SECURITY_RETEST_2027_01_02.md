# Antigravity 扩展服务权限及诊断安全复审检查点（WIP）

基线 7851e88，2027-01-02。SYS-03：组件管理中心、DNS-02：自建 DNS（PaoPaoDNS）、EXT-01：Sub-Store、EXT-02：Cloudflared 隧道、EXT-03：DDNS 动态域名。

- AG-P0-02 扩展服务凭据投影。原始证据 7851e88 cmd/nexvia-api/main.go:199-206、internal/appplatform/substore.go:146-180、internal/appplatform/ddns.go:259-295。普通角色收到的原始 Compose YAML、规则全文、自定义来源 URL 可能包含凭据。新增角色投影、敏感响应 no-store、诊断日志 URL 脱敏；超级管理员保留部署编辑所需原始配置，普通角色保留状态及安全探测，详细扩展日志、PaoPaoDNS 原始规则与官方自检限超级管理员。
- AG-P0-03 扩展服务诊断目标与特权文件边界。原代码通过名称或镜像子串选容器，任意数值 IP/端口可用于 Sub-Store HTTP 探测且默认跟随重定向；PaoPaoDNS 白名单文件读取仍跟随容器可写目录内符号链接。改为精确 Compose 项目标签、优先受管服务标签，并使用容器 ID，探测仅允许当前运行受管服务实际发布的本机端点，禁 HTTP 重定向与环境代理；实际运行态后端秘密脱敏。白名单规则仅读取有界普通文件、禁止符号链接/FIFO，备份原子写失败传播。
- AG-P0-04 待进一步整改：internal/appplatform/compose.go:281-320、cmd/nexvia-ctl/main.go:1890-1940，Compose dry-run 仍由特权进程执行解析，外部 include、env_file 等可能越界读取或发起网络请求。本轮限制普通角色提交原始 YAML 进行特权解析（保留已解析 JSON 安全检查）；超级管理员原始 YAML 解析的独立文件系统、进程与出站隔离仍需实现并真实验证。BASE-D08 写门禁保留。

## 复验

- 本地真实 HTTP/UDS 三角色测试通过，普通角色不返回测试 YAML 凭据、来源 URL 密钥及自定义规则，管理编辑可访问原始配置；普通角色详细日志请求拒绝，正常安全探测可用。实际 HTTP 重定向外部目标零命中、目标归属和 PaoPaoDNS 符号链接/备份拒绝通过。
- 独立私有 Docker daemon：真实加载本地镜像，创建相似名称非受管容器和正确受管项目容器，实际标签归属选择正确，停止容器探测拒绝；真实文件负向验证通过。日志 /tmp/nexvia-extension-security.91rseL/docker-ownership.log。
- 独立无外网 Debian KVM（已关机 Legacy 开发测试副本）：实际运行两份 HTTP 容器，拥有精确受管项目标签的端点探测成功，非受管相似名称容器端点拒绝，实际服务日志的运行态秘密脱敏。TestIsolatedManagedExtensionProbe PASS，测试与外层容器退出码 0。日志 /tmp/nexvia-compose-legacy-vm.NnxWfW/extension-probe-vm.log，SHA256 1d7365597cce44ac7cd3fa80a9d7fa252d8bb51f3a1e51013879ba4f50f00f1b。此前审批额度中断未执行的同一测试已在本轮实际完成。
- 全仓 Go race 34/34、Go build ./cmd/...、Web typecheck 与主界面及独立 NexProxy build 全部退出 0；证据 /tmp/nexvia-extension-security.91rseL/ 与 /tmp/nexvia-p1-final.8xXHZZ/extension-security-*。实际浏览器角色体验仍待复验。

本轮 L4 子场景证据仅适用受管服务探测与实际日志脱敏；扩展服务配置、真实安装/更新、完整运行态与统一集成验收仍 WIP。优先继续 AG-P0-04，再 AG-P1-04 配置事务、AG-P1-05 通用 Compose 初装、AG-P1-06 原生 DEB 依赖出站、AG-P1-07 Cloudflared 配置/运行、AG-P1-08 DDNS 参数实效。固定 test9 BASE-09：基础系统集成、安装制品及隔离长稳 72h PASS 已归档，BASE-10：N3710 实机测试及长稳 仍运行。未操作固定长稳容器、物理机、正式 ISO 或合入 dev。
