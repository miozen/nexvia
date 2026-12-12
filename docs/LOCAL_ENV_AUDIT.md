# Nexvia — PoC-00A 只读本地开发环境核查任务

在真实 Windows 开发电脑的 Codex / Antigravity 等 AI 工具中执行。若当前工具未获本地 Windows/WSL 权限，明确指出限制并求取仅所需信息。不是运行在 ChatGPT 托管文档环境。

## 可直接复制给本地 AI 的任务

当前项目 Nexvia 为私人 Debian Stable amd64 软路由，产品、UI、架构和技术选型文档已经准备，正在 PoC-00A。本次只开展本地开发环境与 GitHub 接入前的只读清点，不修改工程、安装依赖、初始化仓库或实际路由器，不写业务代码。

1. 确认 Windows 版本、WSL 状态、发行版名称及 WSL1/2：
   - 在 Windows PowerShell 读取 wsl --status、wsl --list --verbose；必要时 wsl --version。
   - 若已有 WSL2 发行版，优先检查现用发行版，不创建/转换/升级。
2. 在现有 WSL 读取 cat /etc/os-release、uname -m、whoami、pwd、df -h；检查 Linux 原生项目目录（例如 ~/projects），已存在时报告路径和剩余磁盘。确认系统架构、实际工具执行环境和工作目录；不要移动/删除项目及 VHDX。
3. 检查 Git：git --version、git config --get user.name、git config --get user.email（报告可脱敏），必要时检查现有仓库状态；不遍历无关项目源码、不改配置。查询 ssh 客户端版本及现有 GitHub SSH 的实际生效 hostname/port、公开认证状态。敏感信息只记录存在性；禁止打印或复制私钥、token、密码。可执行不改 known_hosts 的只读 GitHub SSH 认证连通性探测（BatchMode=yes，StrictHostKeyChecking=yes，合理超时）；未知主机密钥则报告阻塞，不跳过校验。GitHub 成功认证通常非 0 退出，应按实际消息判定；已配置 443 则核实实际配置，未配置不自动修改。
4. 读取实际已有 Go（go version）、Node（node --version）、npm（npm --version）、Docker/Compose 及 Python 等版本、路径和可用性；缺失只记录，不安装/升级，不启动 daemon。不因为候选未安装就宣称环境不合格，后续按 PoC 阶段安装。
5. 给出推荐新项目 WSL 路径（不要创建）；项目名 Nexvia 已确认，计划 GitHub miozen/nexvia，建议 WSL ~/projects/nexvia；只读核查路径，不创建远程仓库，不在原 Omnia 仓库中开发。核实本地工具能否直接在 WSL 执行、保存和测试；如需用户切换 WSL IDE 模式，明确所需步骤。无需探测家中路由器或网络端口，不修改任何路由/防火墙。
6. 对照 docs/DEVELOPMENT.md、CURRENT_PLAN、HANDOFF、POC_PLAN（若导入包尚未解压，先只读检查文档，不覆盖既有工作树），只记录真实可核验结果，不预设历史版本仍有效。

输出六部分：目标与范围；实际环境/版本表；Git/SSH 状态及证据；问题与阻塞；推荐路径及仓库待确认事项；PoC-00B 前置和下一步。命令失败原样保留关键错误（脱敏），明确哪些没执行。最后确认没有修改 Windows/WSL、GitHub、Omnia、N3710/J4125，没有写业务代码。返回报告给用户，不自行继续 00B。

归档原则：以上是可复用检查方法。普通本地盘点报告用于当前会话排障，不将机器明细写入项目仓库；工程接力仅记录是否通过、必要阻塞和下一步。正式技术验证所需的复现数据按 POC_PLAN 另行保存。
