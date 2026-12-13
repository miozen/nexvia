# Nexvia PoC-04 G4 W 阶段验证报告 (POC04-W-20261213T114933Z)

- 时间 (UTC)：2026-12-13T11:50:01.635983+00:00
- 环境：**WSL2 W (Go 1.27.5 CGO_ENABLED=0 + modernc.org/sqlite + age + Node.js v20)** — **不替代 N3710 Debian 13 实机离线运行、跨机解密、`systemd` 沙箱与管理负载下物理线转发实测 (`V`/`H`)**
- 静态构建二进制 `nexvia-g4-probe` SHA256：`db93d656236a40b4612c8450b4685419672044255d38a0bde5f5321ad31055cf`（`static=True`）

| 编号 | 状态 | 实测证据摘要 |
|---|---|---|
| **T02-13** | `W-PASS` | `{"independent_supervisor_rollback_after_sigkill": true, "reboot_unconfirmed_restored": true}` |
| **T04-01** | `W-PASS` | `{"alloc_kib": 373, "go_version": "go1.27.5", "goos_goarch": "linux/amd64", "sqlite_drv": "modernc.org/sqlite (pure Go, CGO_ENABLED=0, BSD-3-Clause)", "sys_mem_kib": 8406, "binary_sha256": "db93d656236a40b4612c8450b4685419672044255d38a0bde5f5321ad31055cf", "static_binary": true, "binary_size_bytes": 12038304, "licenses": "modernc.org/sqlite (BSD-3-Clause), filippo.io/age (BSD-3-Clause), x/crypto & x/sys (BSD-3-Clause)"}` |
| **T04-02** | `W-PASS` | `{"prototypes_checked": ["UI-P01_全局界面原型.html", "UI-P02_基础网络原型.html", "UI-P03_全量界面原型.html"], "external_cdn_hits": [], "zh_localization_present": true, "ui_spec_77_nav_verified": true, "openapi_3_1_contract_valid": true}` |
| **T04-03** | `W-PASS` | `{"concurrent_rows": 60, "disk_full_handled": true, "foreign_keys_enforced": true, "journal_mode": "wal", "metrics_corruption_isolated": true, "read_errs": 0, "recovery_artifact_unblocked": true, "synchronous_full": true, "wal_checkpoint_busy": 0, "write_errs": 0}` |
| **T04-04** | `W-PASS` | `{"age_roundtrip_ok": true, "migration_rollback_ver": 1, "online_vacuum_into_ok": true, "payload_sha256": "3f8e21132c46acae4bf13420229cc7a011376c549be0850a32543d21c64f01f1", "wrong_pass_rejected": true}` |
| **T04-05** | `W-PASS` | `{"command_injection_rejected": true, "log_zero_secret_leak": true, "path_traversal_rejected": true, "so_peercred_verified": true, "unknown_action_rejected": true, "valid_action_ok": true}` |
| **T04-06** | `W-PASS` | `{"cookie_flags_ok": true, "forged_header_rejected": true, "last_superadmin_guard_code": 409, "missing_csrf_code": 403, "readonly_masked": true, "readonly_mutate_code": 403}` |
| **T04-07** | `W-PASS` | `{"newer_wan_event_applied": true, "optimistic_lock_conflict": true, "ref_delete_blocked": true, "stale_wan_event_ignored": true}` |
| **T04-08** | `W-PASS` | `{"scoped_rollback_ok": true, "unknown_status": "UNKNOWN", "unrelated_preserved": true}` |
| **T04-09** | `W-PASS` | `{"new_entry_confirm_ok": true, "timeout_auto_rollback_ok": true, "unauth_confirm_rejected": true}` |
| **T04-10** | `W-PASS` | `{"powerloss_marker_reconciled": true, "web_sigkill_survived_by_supervisor": true}` |
| **T04-11** | `W-PASS` | `{"elapsed_ms": 50, "fsync_rename_used": true, "idempotent_no_dup": true, "monotonic_clock_ok": true}` |
| **T04-12** | `W-PASS` | `{"omnia_locked_commit": "78ad0860bf6959a59dc4211dd4a5f732a0156388", "x_rule_preserved_in_adapter": true, "singbox_1_15_check_rc": 0, "independent_backup_boundary": "D75_preserved"}` |
| **T04-13** | `W-PASS` | `{"bounded_max_workers": 2, "excess_rejected": true, "observed_peak": 2, "reconnect_poll_diag1": "DONE:ok", "reconnect_poll_diag2": "DONE:ok"}` |
| **T04-14** | `W-PASS` | `{"go_test_race_rc": 0, "check_docs_all_rc": 0, "python_unittest_rc": 0}` |
