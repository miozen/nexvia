# Nexvia · 软路由工程基线仓库

正式产品名称：Nexvia；GitHub 仓库 `miozen/nexvia`（`main` 稳定基线、`dev` 开发集成），建议 WSL 本地工作树 `~/projects/nexvia`。定位为 Debian Stable amd64 自主基础路由 + 独立 Omnia（sing-box TUN）与按需扩展组件；N3710 小马 V1、J4125 双生产目标。

当前阶段为 **PoC-00B-R 工程基线复审与修正**（仅设计文档、静态原型与工程校验脚本，**不是**可安装产品，未编写业务代码，未冻结待验证技术选型，66 项专项技术验证全部未执行）。

## 仓库入口
- 根 `AGENTS.md`：AI 开发与交接强制规则。
- `.gitignore`、`scripts/check_docs.py`、`tests/test_check_docs.py`、`.github/workflows/docs-check.yml`：工程忽略规则、初始导入基线溯源与现行文档分离检查脚本、针对性自测及最小 CI（不冒充业务测试或实机网络验收）。
- `docs/CURRENT_PLAN.md`、`docs/HANDOFF.md`：当前阶段进度、跨电脑接力状态及下一阶段 PoC-00C 准入条件。
- `docs/DEVELOPMENT.md`、`docs/LOCAL_ENV_AUDIT.md`：工程开发规范及只读本地环境核查方法。
- `docs/PRODUCT_REQUIREMENTS.md`（V0.75）、`FEATURE_MAP.md`、`UI_SPECIFICATION.md`（v0.39）、`ARCHITECTURE.md`（v0.07）、`TECHNICAL_SELECTION.md`（v0.06）、`DECISIONS.md`（D01–D80 / UI-D01–39 / ARCH-D01–07 / TECH-D01–06 / POC-D01–10）、`ACCEPTANCE_CRITERIA.md`（AT01–12）、`TECHNICAL_VALIDATION.md`（TV01–12）、`POC_PLAN.md`（v0.11）、`REFERENCES.md`：现行完整设计与规划文档，可按工程规范持续维护。
- `docs/prototypes/`：三个离线 HTML 原型及说明（仅交互参考，非生产实现）。
- `docs/history/`：原始历史文档和历史 UI 接力记录（保留原样）。
- `SHA256SUMS`：初始导入包（commit `1c896eb`）历史传输校验清单，保留原样、不因日常文档更新重新生成；由 `scripts/check_docs.py --mode baseline` 追溯初始导入提交 `1c896eb` 进行校验。

## 工程边界
- 不在未获明确授权时擦盘/安装 N3710、改动现网生产机 J4125、修改原 `miozen/Omnia` 仓库或提前编写业务代码。
- 任何真实凭据、订阅链接、密钥、PPPoE 密码或含真实流量的抓包不得提交到 Git。
