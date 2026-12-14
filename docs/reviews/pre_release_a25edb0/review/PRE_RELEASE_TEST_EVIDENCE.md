# PRE-RELEASE-REV-01 正式产品交付前独立全面审查 · 测试与证据

审查对象为 `a25edb0bc4e257a73ef6e3fa6e05dedbfd86d29a`，测试在独立临时检出 `/tmp/rev01` 执行。Cloud Debian 13.7 amd64，PID 1 为 tail。Node v24.22.3 / npm 11.19.1、Chromium 156.0.8078.79，CI 的 Vue 校验采用 Node 20。发布制品验证要求洁净目标环境、确定依赖、真实 Linux 状态和同 SHA 证据。

## 本轮实际执行

|命令或方法|退出码与观察|覆盖限制|
|---|---|---|
|`python3 scripts/check_docs.py --mode all`|0，30 个必需文件、2 个历史副本、24 个导入 blob、66 个 T 编号、139 个相对链接、3 个原型|仅文档、当前检查器匹配的敏感信息标记以及原型语法|
|`python3 -B -m unittest discover -s tests -v`|0，10/10，无跳过|构造的历史与文档正反用例，临时仓库由测试建立|
|`npm ci --ignore-scripts --no-audit --no-fund --cache /tmp/rev-npm --fetch-retries=1`（web）|0，71 包，使用现有锁文件|只在审查副本准备依赖，安装脚本关闭|
|`npm run typecheck` / `npm run build`（web）|均 0，1644 模块。JS 1207.76 kB / gzip 378.28 kB，CSS 365.91 kB / gzip 49.00 kB。存在单块 >500 kB 提示|静态 Vue 代码和离线资源构建|
|`rg -l '(src\|href)="https?://' web/dist`（实际正则中的竖线为 alternation）|1，静态产物无匹配|不推断任意页面动态下载行为|
|`npm audit --cache /tmp/rev-npm --audit-level=low --fetch-retries=0`（web）|1，3 项中危，开发依赖 minimatch 9.0.9 及上游传播。详见 A09|Go 依赖、Debian 包、镜像及外部组件未做完整 CVE 扫描|
|对有追踪范围的工作目录执行 rg 文件名筛查，模式覆盖 PEM 私钥头、常见 GitHub/AWS 密钥格式，排除 .git、node_modules、dist|1，未命中，未打印值|未扫描历史、二进制、低熵秘密或现场日志，测试固定凭据按 fixture 对待|
|对 packaging 下 11 个 .sh 分别执行 `bash -n`|11/11 返回 0|只做 shell 语法校验|
|`bash -c` 下以 `set -euo pipefail`、`! true`、`printf` 三条语句复核 I03|0，输出 `continued after inverted failure`|独立 shell 语义，未运行安装脚本或构造系统介质|
|`python3` 读取 `api/openapi.yaml`，与 `Server.Handler` 路由和双方法处理器静态比较|解析成功。OpenAPI 3.1.1、64 路径、72 方法，Go 规范化路由 69 路径，漏五路径及一个 POST|V05，未运行服务端 schema 契约测试|
|`go version`|1，`Go: Unknown option: version`。/usr/bin/go 的程序文案及标识为棋类程序，环境内未找到 Go 1.26 编译器|独立全量无缓存、race、vet、govulncheck、静态二进制及 DEB 构建均未执行|
|`unshare --user --map-root-user --net true`|1，`/proc/self/uid_map` 只读|未建立安全替代命名空间。机器非 systemd 启动，未找到 QEMU、xorriso。未执行配置应用、安装、真实 Debian/systemd 启动、断网制品或报文实验|
|`git diff --check HEAD`|0，临时检出受追踪内容无差异|只说明审查输入一致|

前端 package.json 没有单元测试入口。Go 测试源码可数到 32 个顶级 Test、分布 18 包，数量是静态清点。 `internal/components/exec_test.go:11–28` 会以 ApplySystem 走 `internal/components/exec.go:262–271` 中 sysctl 分支，实验前需确保网络隔离。该用例本身只断言配置文件，未断言内核实时值。权限或额外工具的验证按任务范围停止。

## Chromium 生产 SPA 的隔离运行

使用 Python Playwright 的路由拦截，浏览器访问专用无效域，所有静态内容由 `web/dist` 提供，所有 API 由本地 fixture 响应，其他域请求被拒。测试合成的当前角色为超管。测试命令 `python3 -u /tmp/browser_rev.py` 与 `python3 -u /tmp/recheck_rev.py` 使用同一个生产 bundle，首轮退出 1（窄屏操作超时），复查退出 0（显式记录窄屏字段不可见，测试继续）。

- 1440×900、1280×720、1024×768 和 390×844 均可显示初始化表单，空密码点击触发长度阻止。已初始化后先切 SYS-02 再切 SYS-01，内容区为空，未请求 config/base。切 SYS-07 显示 EXT 预留说明。见 A01、V04。
- 三个桌面分辨率均实际修改 NET-03 管理地址为 10.20.30.1/24，点击试生效、确认并记录请求。试生效地址与确认地址均为当前页面 host，确认参数由前端置 authenticated=true。此观察定位页面行为，A02 的后端证据来自源码。浏览器刷新回到 OVW-01。相关流程未产生外部域名请求及 pageerror。
- 390×844 下主内容仅约 134 px，管理 CIDR 输入宽度为零，保存前已无法完成常规地址修改。属于 UI §5、9 的窄屏约束缺口，计入 V04。未用模拟响应推断 Linux 生效、真实角色权限、真实已登录会话和证书信任。

## 同一 SHA 的 GitHub Actions

`gh api repos/miozen/nexvia/actions/runs/<id>` 及 jobs API 返回两个 `dev` push run，attempt 1，HEAD 完全匹配。Go/Web job 及文档 job 的登记步骤均为 success，无跳过。Go workflow 声明 setup-go 1.25，`go.mod` 要求 1.26.0，实际下载后的工具链版本及逐测试日志未能核验。jobs logs 的跳转目标访问返回 Forbidden，无法确认 Go 计数和哈希输出。构建 workflow 无上传制品，artifacts API 返回 0。CI 的单元与 race 步骤以及四次静态编译报告成功。 [Go 与 Web 运行](https://github.com/miozen/nexvia/actions/runs/49210818431) · [文档运行](https://github.com/miozen/nexvia/actions/runs/49210818327)

## 历史 PoC、产品集成与加固

|范围|证据及强度|本轮结论|
|---|---|---|
|G1～G5 技术可行性与历史验证|基线 `27e164b`。evidence/poc-01～05 和 poc-00c-h，配合 POC_PLAN §23～27、POC_VALIDATION_MATRIX 66 条。G1 独立样例拓扑与 Docker 前后，G2 TUN 方案/源地址，G3 解析组件，G4 权限与时间保护，G5 交付运维技术路线|用于比对正式路径和验收条件，不能证明当前 Go/DEB 产品已走同一路径|
|R1-A：真实执行基础与首次访问|脚本 `verify_r1a_debian_e2e.sh:13–55,65–102` 查静态 unit、手动起两个进程、回环初始化、重启 API 和 2 秒试生效，grep networkd 恢复文件|保存真实文件、持久账号及准备独立回退有证据设计。未覆盖 PID1 开机、SIGKILL 时承接、网关侧连通、真实 120 秒及确认/回退竞争|
|R1-B：最小基础路由运行闭环|脚本 69–89 读内核 nft 表、校验配置文件、租约数组与定位字段，未要求可用 DHCP 租约、PPPoE 接口或路由转发|渲染与入库相关断言有意义，R1-B 的标题范围超过证据|
|R1-C：完整基础网络能力|脚本 75–92 查版本、规则表、路由及邻居数组；未做 VLAN tag/PVID 收发、PD 变迁、按族故障及 ACL 现存流|实际路由、过滤顺序和发包确认仍待验证|
|R2：对象管理、系统概览聚合、基础设置与权限运维页面闭环|脚本 35–59 核对双栈库导入与回退，并读独立 nft 表；62–102 查摘要、chrony 文件、用户和应急 JSON|独立集合加载和运行策略消费分别检查。无 chrony 同步实证和应急行为断言|
|R3：监控、诊断、日志告警与系统升级/备份真实执行闭环|脚本 31–74 测 localhost Ping/DNS、数组、抓包输出键、状态和备份解密。备份与升级 helper 单测有负向用例|抓包可带失败字段通过输出键检查，升级、计划执行和加密恢复未验|
|R4：一级分流协同、组件管理中心、扩展服务与 Omnia 完整迁移全栈闭环|脚本 49–63 含 nft 声明和策略推演，75–116 安装/移除 Omnia，手动启动 daemon，明确断言 BINARY_NOT_INSTALLED，再测转换/对象写入/摘要|无 sing-box 进程、真实两级流量和默认模板对照，不能推导迁移完成|
|R5：最终 DEB/ISO 交付与双机产品验收|测试依赖 APT update/install，回环手动进程，dpkg 实装路径及单元/文件存在|算法、测试否定条件、空间范围和七项加固对应覆盖详主报告与 I01–I05。当前 SHA 未独立执行|
|基础路由运行期加固|TestSystemApplierPrunesStaleNetworkdAndSyncsMgmtIP 以 ApplySystem=false 写临时目录，检查旧命名文件清除及管理地址字符串。R5 补充五条文件/字符串断言|未启动服务、未触发拨号、无实机重启或真实自愈断言|

正式产品的 Linux 网络 E2E、物理 N3710 及生产 J4125 均缺同一制品 SHA 的本轮证据。本轮无系统网络配置写入。无故障注入或新漏洞复现。安全检查覆盖配置、鉴权、错误处理、敏感字段与已知依赖公告的防御性审查。恶意输入和长期资源行为以源码及已有断言评估。
