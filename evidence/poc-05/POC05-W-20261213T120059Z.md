# Nexvia PoC-05 G5 W 阶段验证报告 (POC05-W-20261213T120059Z)

- 时间 (UTC)：2026-12-13T12:00:59.285620+00:00
- 环境：**WSL2 W (dpkg-deb + tarfile + Python3 + 66-item traceability audit)** — **不替代标准 Debian ISO 离线安装、实机双硬件（N3710/J4125）引导/硬断电或真实宽带 (`P`) 验收**

| 编号 | 状态 | 实测证据摘要 |
|---|---|---|
| **T05-01** | `W-PASS` | `{"reproducible_deb_sha256_match": true, "deb_sha256": "936446e0194b2b33a093294de77b1b5cf78b8f8163028e9884e6e9b8a8361ce0", "preseed_disk_confirm_preserved": true, "base_excludes_optional_components": true}` |
| **T05-02** | `DEFERRED_VH` | `{"reason": "UEFI/Legacy boot, multi-disk erase protection, and physical NIC driver/firmware have no WSL2 W sub-item; verified read-only on N3710 PoC-05V/H and retained for VM + dual-hardware ISO install."}` |
| **T05-03** | `W-PASS` | `{"default_lan": "10.10.10.1/24", "no_default_password": true, "subnet_conflict_detected": true, "unbound_ports_silent": true, "optional_components_absent": true}` |
| **T05-04** | `W-PASS` | `{"capped_backoff_sec": [2, 4, 8, 16, 30, 30], "manual_disabled_respected_on_boot": true}` |
| **T05-05** | `W-PASS` | `{"expired_non_idempotent_skipped": true, "idempotent_ran_once": true, "security_rules_degraded": false}` |
| **T05-06** | `W-PASS` | `{"bad_signature_rejected": true, "old_kernel_retained": true}` |
| **T05-07** | `W-PASS` | `{"pure_ui_zero_forwarding_drop": true, "failed_control_upgrade_rolled_back_to_v1": true}` |
| **T05-08** | `W-PASS` | `{"bad_offline_import_rejected": true, "omnia_pid_unchanged_on_cf_reconnect": true}` |
| **T05-09** | `W-PASS` | `{"wrong_arch_arm64_rejected": true, "low_disk_16gb_budget_rejected": true, "interrupted_reported_unknown": true, "last_good_preserved": true}` |
| **T05-10** | `W-PASS` | `{"retention_count": 7, "last_good_preserved_on_partial_failure": true, "plaintext_secret_leak": false}` |
| **T05-11** | `W-PASS` | `{"traversal_rejected": "path_traversal:../../etc/passwd", "symlink_rejected": "link_rejected:escape_link", "hardlink_rejected": "link_rejected:hard_escape", "fifo_rejected": "special_node_rejected:bad_fifo", "clean_archive_accepted": true, "heterogeneous_nic_rebind_ok": true, "restore_order": ["base_network_firewall", "optional_components"]}` |
| **T05-12** | `W-PASS` | `{"works_offline_without_web": true, "firewall_remains_strict": true, "manual_emergency_no_auto_exit": true}` |
| **T05-13** | `W-PASS` | `{"normal_delta": 500, "reset_delta_non_negative": 120, "missing_source_state": "UNKNOWN", "pruned_log_budget_mb": 256}` |
| **T05-14** | `W-PASS` | `{"bounded_capture_sec": 30, "bounded_capture_pkts": 1000, "deduped_alerts": 1, "notification_redacted": "Alert: bot_token=***REDACTED*** webhook_secret=***REDACTED***"}` |
| **T05-15** | `W-AUDIT` | `{"total_matrix_ids": 66, "completed_prior_gates_evidence": ["poc-01", "poc-02", "poc-03", "poc-04"], "remaining_production_gates": ["real_broadband_P", "real_browser_ui_render", "physical_power_cut_and_offline_iso_install", "j4125_dual_hardware_acceptance"]}` |
