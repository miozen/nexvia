# Nexvia — HANDOFF

日期：2026-12-12
阶段：PoC-00B（工程初始化与文档基线验收完成；PoC-00C 暂缓待授权）。

## 事实及证据
- 设计基线：PRODUCT_REQUIREMENTS V0.75 / UI_SPECIFICATION v0.39 / ARCHITECTURE v0.07 / TECHNICAL_SELECTION v0.06 / POC_PLAN v0.11 / DEVELOPMENT v0.04；12 模块、91 编号（89 现行/迁移、2 预留 EXT-04/05）、77 导航原型页面（`UI-P03_全量界面原型.html`）。66 项专项测试（G1 10 + G2 12 + G3 14 + G4 15 + G5 15）、12 AT、12 TV 均未执行；HTML 原型未完成真实浏览器视觉/交互验收。
- 初始基线校验：在基线提交 `1c896eb` 上执行 `sha256sum -c SHA256SUMS`，24/24 文件全部 `OK`。`SHA256SUMS` 保留为初始导入校验记录；不可变设计/历史/原型文件继续受 CI 哈希校验保护，活文档（`README.md`、`docs/CURRENT_PLAN.md`、`docs/HANDOFF.md`）按阶段维护。
- 一致性与静态检查：全部 Markdown 相对链接、UTF-8 编码、常见凭据/私钥模式扫描，以及 3 份 HTML 原型的 `<!doctype html>`/`</html>` 与 `node --check` 内联脚本语法检查均通过。
- 工程基础设施：已建立 `.gitignore`、文档检查脚本 `scripts/check_docs.py` 与 GitHub Actions 工作流 `.github/workflows/docs-check.yml`（监听 `main`/`dev` 的 `push` 与 `pull_request`，仅作最小文档与基线完整性检查，不代表业务测试、浏览器验收或真实网络通过）。
- 双生产硬件：N3710 小马 V1（8GB / 64GB / 4×Realtek 千兆）与现用生产 J4125（8GB / 16GB / 4×Intel i226），均未安装、擦盘或改动网络。
- Omnia 参考仓：`miozen/Omnia` 观察 dev SHA `78ad0860bf6959a59dc4211dd4a5f732a0156388`（`main-profile.json` blob `a292ada8e961362958062864d0c9e883e19f5f66`），仅作只读基线引用，未克隆修改，许可核查仍待后续实施前补证。
- 边界遵守：未编写业务代码，未冻结待验证技术选型，未安装无关开发依赖，未记录个人开发机临时环境明细。

## Git 状态
- 仓库与路径：`miozen/nexvia`（`origin` = `git@github.com:miozen/nexvia.git`），WSL 本地工作树 `~/projects/nexvia`。
- 仓库可见性提醒：远端 API 查询显示 `miozen/nexvia` 当前为 `public`（`private: false`，默认分支 `main`）；与工程规范“推荐初期私有”提示不一致，本轮未擅自修改，请用户确认保持 Public 或自行切换为 Private。
- 分支基线：初始文档导入基线提交 `1c896eb` 位于 `main` 与 `dev`；PoC-00B 工程初始化提交推送至 `dev`（避免在文档中自引用当前提交 SHA，实际远程 `origin/dev` HEAD 及 GitHub Actions CI 状态以本轮提交推送后的实查与六部分汇报为准）。
- 跨电脑接力：当 `dev` 提交已成功推送 `origin/dev`、工作树干净且无未同步本地工作时，即达到文档/基线阶段的跨电脑接力就绪；具体判定见本轮六部分汇报第 5 项。

## 当前阻塞及下一步
- 待用户确认：`miozen/nexvia` 仓库可见性（保持 Public 或改回 Private）。
- 下一阶段：PoC-00C（N3710 隔离实验机准备，当前暂缓）。进入前须满足 `docs/CURRENT_PLAN.md` 所列全部准入前置并获得用户对 N3710 擦盘安装与隔离拓扑的明确授权；在此之前不得操作 N3710/J4125、冻结候选技术或开始业务代码开发。
