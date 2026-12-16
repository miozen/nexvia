# NexVia — HANDOFF

日期：2026-12-16
阶段：**已完成 Track A `APP-02`（`3c2cdbd`）与 `APP-03：通用 Compose 编排管理` 软件闭环（`L3`，分支 `feature/app-03-compose` 已合入 `dev`）**（未重建 ISO、未擦除 N3710 或操作 J4125、未合入 `main`）。

## 本轮 `APP-03` 完成摘要

1. **`APP-03` 前置门禁（`R05` Docker 独立出站与并发混合拉取）**：
   - 新增 [oci_pull.go](../internal/appplatform/oci_pull.go)：实现候选方案 A（旁路 OCI v2 镜像拉取 + SHA256 摘要逐层校验 + `docker load` 兼容 tar 生成），每个拉取任务使用独立 `http.Transport`，**全程不触碰 `dockerd` 全局代理配置**。
   - 在 `TestAPP03PreGateConcurrentDirectAndStrictProxyOCIPull`（`-race`）中实测验证：App A（`direct_wan`）与 App B（`strict_proxy`）并发拉取互不干扰；`strict_proxy` 代理异常时立即 fail-closed（`ERR_STRICT_PROXY_UNAVAILABLE`）且**零直连泄露**；篡改层摘要硬拒绝（`ERR_DIGEST_MISMATCH`）。
2. **`R04` 最终展开配置安全检查与防漂移锁定**：
   - 新增 [compose.go](../internal/appplatform/compose.go)：支持调用真实 `docker compose config --format json` 展开变量/`include`/`extends`/覆写后再执行全量安全检查（拦截 `:latest` 可变标签、`build:`、`privileged`、`network_mode: host`、高危 `cap_add`、`docker.sock`、跨应用/系统目录挂载、`0.0.0.0` WAN 监听及核心保留端口冲突）；
   - 实现 `.resolved.yml`（`0444`）与 `.resolved.lock.json` 防漂移锁定（追踪 `.env`/外部文件哈希，任意变更触发 `ERR_COMPOSE_LOCK_DRIFT` 强制重校验），并强制 `ComposeUpArgs` 携带 `--pull=never --no-build`；内置 `PaoPaoDNS` 与 `Sub-Store` 官方模板并经真实宿主 `Docker Compose v2.40.3` 展开验证通过。
3. **CTL / API / OpenAPI 集成与测试**：
   - 新增 `GET /api/v1/apps/compose/templates` 与 `POST /api/v1/apps/compose/validate`（总路由 101 条零差集），`golang:1.26-bookworm` 20/20 Go 包 `-race -count=1` 全绿。

## 下一步推进计划（已获连续研发授权）

- 立即基于最新 `dev` 切出 `feature/app-04-delivery` 推进 **`APP-04：在线、离线安装及更新`**（在线仓库索引、`minisign` 真实验签、未签名离线包风险确认自主安装、Compose 离线包镜像闭环校验、原子升级与失败回滚），随后连续推进 `APP-05`、`APP-06` 及并行轨道。
