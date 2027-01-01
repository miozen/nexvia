# NexVia 第三批 P2 优化及离线复验检查点（WIP）

基线 2c31ec0，2027-01-01。

- P2-01：主界面业务面板按需加载，两个产品入口使用实际用到的 Element Plus 组件，公共依赖分块。主界面最大 JavaScript chunk 从 1,875.86 kB 降至 330.62 kB，独立 NexProxy 从 1,164.25 kB 降至 326.71 kB。最终两构建无体积或循环依赖警告。保留浏览器登录、菜单、表单、弹窗、按需加载和 DEB 静态资源的真实复验。
- P2-03：双向唯一 API 路径检查输出实际 Go=226、OpenAPI=226，零差集；原交接 227/227 为误计数。现有 HTTP 401/403/405 三角色定向测试通过。仍需逐方法与响应体审查新增组件接口。

最终 npm typecheck、主界面 build、独立 NexProxy build 均退出 0，日志 /tmp/nexvia-p1-final.8xXHZZ/p2-final-{typecheck,web,nexproxy}.log；独立无外网命名空间 OpenAPI 及 HTTP 权限测试 race 退出 0，日志同目录 p2-api.log。第二批全仓 race 34/34 及 Go build 退出 0。浏览器及统一 Debian 实效复验未完成，整体保持 L2/WIP；后续 Antigravity 全量交付审查及整改继续。
