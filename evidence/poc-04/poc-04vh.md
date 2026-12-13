# Nexvia PoC-04V/H G4 实机验证报告 (POC04-VH-20261213T115056Z)

- 时间 (UTC)：2026-12-13T11:51:24.793724+00:00
- 实机环境：`Linux nexvia-lab 6.12.117+deb13-amd64 #1 SMP PREEMPT_DYNAMIC Debian 6.12.117-1 (2026-11-12) x86_64 GNU/Linux`（物理铜缆 `enp1s0 <-> enp2s0`，管理口 `enp4s0` 隔离）
- 管理口不变性 (`MGMT invariance`)：`True`

| 套件 | 覆盖验收项 | 状态 | 实测摘要 |
|---|---|---|---|
| **VH-G4-01** | T04-01,T04-03,T04-04,T04-05,T04-06,T04-07,T04-08,T04-09,T04-10,T04-11,T02-13,T04-13 | `PASS` | `{"binary_sha256": "db93d656236a40b4612c8450b4685419672044255d38a0bde5f5321ad31055cf", "static_binary": true, "probes_passed_count": 12, "duration_sec": 9.25}` |
| **VH-G4-02** | T04-04 | `PASS` | `{"wsl_age_sha256": "599b8caf5aadb8e8b5b651a20b67abd8b840b9ea562605d6d6aa4e8b540ba4f8", "cross_machine_decrypt_ok": true, "decrypted_plain_sha256": "3f8e21132c46acae4bf13420229cc7a011376c549be0850a32543d21c64f01f1"}` |
| **VH-G4-03** | T04-05 | `PASS` | `{"systemd_nobody_uid_65534": true, "systemd_zero_cap_eff": true, "uds_0600_denied_for_nobody": true}` |
| **VH-G4-04** | T02-13,T04-09,T04-10,T04-11 | `PASS` | `{"systemd_timer_accuracy_1s": true, "web_sigkill_survived_and_restored": true, "marker_removed": true}` |
| **VH-G4-05** | T04-13 | `PASS` | `{"idle_4m_ok": true, "idle_mbps": 15.1, "under_mgmt_load_4m_ok": true, "under_mgmt_load_mbps": 325.8}` |
| **VH-G4-06** | T04-10,T01-10 | `PASS` | `{"mgmt_invariant": true, "leftover_netns": []}` |
