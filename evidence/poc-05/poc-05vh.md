# Nexvia PoC-05V/H G5 实机验证报告 (POC05-VH-20261213T120129Z)

- 时间 (UTC)：2026-12-13T12:01:33.795519+00:00
- 实机环境：`Linux nexvia-lab 6.12.117+deb13-amd64 #1 SMP PREEMPT_DYNAMIC Debian 6.12.117-1 (2026-11-12) x86_64 GNU/Linux`（物理铜缆 `enp1s0 <-> enp2s0`，管理口 `enp4s0` 隔离）
- 管理口不变性 (`MGMT invariance`)：`True`

| 套件 | 覆盖验收项 | 状态 | 实测摘要 |
|---|---|---|---|
| **VH-G5-01** | T05-01,T05-07,T05-09 | `PASS` | `{"reproducible_deb_sha256_match": true, "deb_sha256": "bfade1ba0759fb58f68d0d0227dbd204237e27789a1d0132184e52d7d9aa9a81", "dpkg_arm64_rejected": true, "atomic_symlink_rollback_ok": true, "root_free_gib": 49.42}` |
| **VH-G5-02** | T05-02 | `PASS` | `{"boot_mode": "UEFI", "disks_readonly": [{"name": "sda", "size": "59G", "type": "disk"}], "boot_kernels": ["vmlinuz-6.12.117+deb13-amd64"], "nic_drivers": {"enp1s0": "r8169", "enp2s0": "r8169", "enp3s0": "r8169", "enp4s0": "r8169"}}` |
| **VH-G5-03** | T05-06,T05-08 | `PASS` | `{"apt_trixie_policy_ok": true, "tampered_offline_import_rejected": true}` |
| **VH-G5-04** | T05-10,T05-11 | `PASS` | `{"malicious_traversal_blocked": true, "malicious_symlink_blocked": true, "malicious_fifo_blocked": true, "clean_archive_allowed": true}` |
| **VH-G5-05** | T05-13,T05-14 | `PASS` | `{"journald_usage_mb": 31.6, "journald_under_256mb": true, "proc_net_dev_readable": true, "bounded_tcpdump_3pkts_ok": true, "zero_leftover_tcpdump": true}` |
| **VH-G5-06** | T05-12,T01-10 | `PASS` | `{"mgmt_invariant": true, "leftover_netns": []}` |
