# Nexvia · 软路由工程导入包

正式产品名称：Nexvia；计划仓库 miozen/nexvia，建议 WSL 路径 ~/projects/nexvia。仓库尚未创建。Debian Stable amd64，自主基础路由 + 独立 Omnia 和扩展组件；N3710 小马 V1、J4125 双生产目标。当前 PoC-00A，仅设计与工程接力，不是可安装产品。

## 阅读入口
- 根 AGENTS.md：AI 开发约束。
- docs/CURRENT_PLAN.md、docs/HANDOFF.md：当前阶段、接力及真实未完成事项。
- docs/DEVELOPMENT.md、docs/LOCAL_ENV_AUDIT.md：工程规范及本地只读审核任务。
- docs/PRODUCT_REQUIREMENTS.md、FEATURE_MAP.md、UI_SPECIFICATION.md、ARCHITECTURE.md、TECHNICAL_SELECTION.md、DECISIONS.md、ACCEPTANCE_CRITERIA.md、TECHNICAL_VALIDATION.md、POC_PLAN.md、REFERENCES.md：现行完整设计。
- docs/prototypes/：三个离线 HTML 原型及说明；非实际软件。
- docs/history/：原始历史文档和历史 UI 接力记录。
- SHA256SUMS：包内文件传输校验。

## 使用
将 ZIP 解压到临时目录阅读和核对，避免覆盖任何已有项目。当前尚未确认为正式仓库；先在本地运行只读环境核查任务，确认仓库可见性/授权/实际工作树后再进行 Git 初始化与归档。勿直接将本包当已运行程序，不连接或改动两台生产目标设备。未执行66项专项验证。
