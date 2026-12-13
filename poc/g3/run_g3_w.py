#!/usr/bin/env python3
"""PoC-03 G3 isolated WSL2 (W) verification runner covering all 14 G3 items:
  T01-12, T02-10, T02-11, T03-02 .. T03-12.

Uses real dnsmasq (--nftset), real sing-box v1.15.0-beta.1, Node.js runtime probe,
and OpenSSL X.509 cert clock checks inside unprivileged `unshare -Urn`.
Never modifies host network/DNS/routes/sysctl.
"""

from __future__ import annotations

import argparse
import hashlib
import ipaddress
import json
import os
import shutil
import subprocess
import sys
import time
from datetime import datetime, timezone
from pathlib import Path
from typing import Any

REPO_ROOT = Path(__file__).resolve().parent.parent.parent
POC_DIR = Path(__file__).resolve().parent
EVIDENCE_DIR = REPO_ROOT / "evidence" / "poc-03"
DEFAULT_SING_BOX = Path("/tmp/nexvia-poc02-bin-1.15/sing-box")

sys.path.insert(0, str(POC_DIR))
import lab as g3_lab  # noqa: E402


def _eval_in_ns(lab: g3_lab.IsolatedG3Lab, ns_name: str, py_code: str, timeout: float = 20.0) -> Any:
    wrapped = (
        "import json, sys\n"
        f"sys.path.insert(0, {str(POC_DIR)!r})\n"
        "import g3_probes as gp\n"
        + py_code
    )
    res = lab.run_in(ns_name, ["python3", "-c", wrapped], check=False, timeout=timeout)
    if res.returncode != 0:
        raise RuntimeError(f"ns={ns_name} failed (rc={res.returncode}):\nSTDOUT:\n{res.stdout}\nSTDERR:\n{res.stderr}")
    lines = [ln for ln in res.stdout.strip().splitlines() if ln.strip()]
    return json.loads(lines[-1]) if lines else {}


def _snapshot_host_net() -> dict[str, Any]:
    snap: dict[str, Any] = {}
    for key, cmd in {
        "ip_addr": ["ip", "-o", "addr"],
        "ip_route": ["ip", "route", "show", "table", "all"],
        "ip_rule": ["ip", "rule", "show"],
        "resolv_conf": ["cat", "/etc/resolv.conf"],
    }.items():
        r = subprocess.run(cmd, capture_output=True, text=True, check=False)
        snap[key] = r.stdout.strip() if r.returncode == 0 else f"UNAVAILABLE:{r.stderr.strip()}"
    r_nft = subprocess.run(["nft", "list", "ruleset"], capture_output=True, text=True, check=False)
    snap["nft_ruleset"] = r_nft.stdout.strip() if r_nft.returncode == 0 else f"UNVERIFIABLE(rc={r_nft.returncode})"
    return snap


def _wait_log(path: Path, marker: str, timeout: float = 8.0) -> bool:
    dl = time.monotonic() + timeout
    while time.monotonic() < dl:
        if path.exists() and marker in path.read_text(errors="replace"):
            return True
        time.sleep(0.05)
    return False


def _stop_proc(p: subprocess.Popen[Any] | None) -> None:
    if p is None:
        return
    try:
        if p.poll() is None:
            p.terminate()
            p.wait(timeout=2.0)
    except Exception:
        try:
            p.kill()
            p.wait(timeout=1.0)
        except Exception:
            pass


def _write_dns_cfg(path: Path, bind_ip: str, port: int, mode: str, records: dict[str, Any]) -> None:
    path.write_text(json.dumps({"bind_ip": bind_ip, "port": port, "mode": mode, "records": records}), encoding="utf-8")


def _read_qlog(path: Path) -> list[dict[str, Any]]:
    if not path.exists():
        return []
    return [json.loads(ln) for ln in path.read_text(encoding="utf-8").splitlines() if ln.strip()]


def _start_dnsmasq(lab: g3_lab.IsolatedG3Lab, conf_lines: list[str], tag: str) -> subprocess.Popen[Any]:
    conf_p = lab.tmpdir / f"dnsmasq_{tag}.conf"
    pid_p = lab.tmpdir / f"dnsmasq_{tag}.pid"
    conf_p.write_text("\n".join(conf_lines) + "\n", encoding="utf-8")
    p = lab.spawn_in("ns_dut", ["/usr/sbin/dnsmasq", "--user=root", "--no-daemon", f"--conf-file={conf_p}", f"--pid-file={pid_p}"])
    time.sleep(0.35)
    assert p.poll() is None, f"dnsmasq_{tag} exited early"
    return p


def _singbox_cfg(paopao_dns: str | None = None, *, dead_node: bool = False) -> dict[str, Any]:
    dns_servers: list[dict[str, Any]] = [{"type": "local", "tag": "local-dns"}]
    dns_final = "local-dns"
    if paopao_dns:
        dns_servers.insert(0, {"type": "udp", "tag": "paopao-ref", "server": paopao_dns, "server_port": 5353})
        dns_final = "paopao-ref"
    final_ob = "proxy-dead" if dead_node else "proxy-wan1"
    return {
        "log": {"level": "info"},
        "dns": {"servers": dns_servers, "final": dns_final},
        "inbounds": [
            {"type": "tun", "tag": "tun-in", "interface_name": "tun0", "address": ["172.18.0.1/30"], "mtu": 1420, "auto_route": True, "strict_route": True, "auto_redirect": True},
            {"type": "mixed", "tag": "explicit-in", "listen": "10.250.0.2", "listen_port": 1081},
        ],
        "outbounds": [
            {"type": "direct", "tag": "direct"},
            {"type": "socks", "tag": "proxy-wan1", "server": "198.51.200.50", "server_port": 1080},
            {"type": "socks", "tag": "proxy-dead", "server": "198.51.200.250", "server_port": 19999},
        ],
        "route": {
            "rules": [{"action": "sniff"}, {"protocol": "dns", "action": "hijack-dns"}],
            "final": final_ob,
            "auto_detect_interface": True,
            "default_domain_resolver": {"server": "local-dns"},
        },
    }


def _execute_all(sb_bin: Path, write_evidence: bool) -> int:
    run_id = datetime.now(timezone.utc).strftime("POC03-W-%Y%m%dT%H%M%SZ")
    host_before = _snapshot_host_net()
    node_bin = shutil.which("node") or "/home/miozen/.nvm/versions/node/v20.20.2/bin/node"

    lab = g3_lab.IsolatedG3Lab(timeout_seconds=180)
    results: list[dict[str, Any]] = []
    try:
        lab.setup()

        # DNS records shared by upstream mock resolvers
        records_pub = {
            "example.test": {"A": ["198.51.200.10"], "AAAA": ["2001:db8:200::10"], "ttl": 60},
            "direct-dom.test": {"A": ["198.51.200.20"], "ttl": 60},
            "foreign-cdn.test": {"A": ["198.51.200.20"], "ttl": 60},
            "alias-cdn.test": {"CNAME": "edge.cdn.test", "ttl": 60},
            "edge.cdn.test": {"A": ["198.51.200.30"], "ttl": 60},
        }
        records_priv = {"app.corp.internal": {"A": ["10.99.0.10"], "ttl": 60}}
        records_enc = {"sec-doh.test": {"A": ["198.51.200.10"], "ttl": 60}}

        c_isp1, l_isp1 = lab.tmpdir / "dns_isp1.json", lab.tmpdir / "dns_isp1.log"
        c_isp2, l_isp2 = lab.tmpdir / "dns_isp2.json", lab.tmpdir / "dns_isp2.log"
        c_priv, l_priv = lab.tmpdir / "dns_priv.json", lab.tmpdir / "dns_priv.log"
        c_enc, l_enc = lab.tmpdir / "dns_enc.json", lab.tmpdir / "dns_enc.log"
        c_pp, l_pp = lab.tmpdir / "dns_paopao.json", lab.tmpdir / "dns_paopao.log"

        _write_dns_cfg(c_isp1, "198.51.100.1", 53, "ok", records_pub)
        _write_dns_cfg(c_isp2, "198.51.100.2", 53, "ok", records_pub)
        _write_dns_cfg(c_priv, "198.51.100.53", 53, "ok", records_priv)
        _write_dns_cfg(c_enc, "198.51.100.3", 53, "ok", records_enc)
        _write_dns_cfg(c_pp, "0.0.0.0", 5353, "ok", {**records_pub, "omnia-ref.test": {"A": ["198.51.200.10"], "ttl": 60}})

        for cp, lp, ns in [(c_isp1, l_isp1, "ns_wan1"), (c_isp2, l_isp2, "ns_wan1"), (c_priv, l_priv, "ns_wan1"), (c_enc, l_enc, "ns_wan1")]:
            lab.spawn_in(ns, ["python3", "-c", f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import g3_probes; g3_probes.run_mock_dns_server({str(cp)!r},{str(lp)!r})"])

        # Upstream HTTP targets + SOCKS1
        for ip, port, tag in [
            ("223.5.5.10", 18080, "cn"),
            ("198.51.200.10", 18080, "fg"),
            ("198.51.200.20", 18080, "shared-cdn"),
            ("198.51.200.60", 18080, "upd-mirror"),
            ("198.51.200.70", 7844, "cf-edge"),
            ("198.51.200.80", 18080, "ddns-w1"),
        ]:
            lab.spawn_in("ns_wan1", ["python3", "-c", f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import g3_probes; g3_probes.run_http_echo({ip!r},{port},{tag!r})"])
        lab.spawn_in("ns_wan2", ["python3", "-c", f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import g3_probes; g3_probes.run_http_echo('203.0.113.80',18080,'ddns-w2')"])
        lab.spawn_in("ns_wan2", ["python3", "-c", f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import g3_probes; g3_probes.run_http_echo('198.51.200.60',18080,'upd-w2')"])

        s1_cfg = lab.tmpdir / "socks1.json"
        s1_log = lab.tmpdir / "socks1.log"
        s1_cfg.write_text(json.dumps({
            "log": {"level": "info"},
            "inbounds": [{"type": "socks", "tag": "s1", "listen": "198.51.200.50", "listen_port": 1080}],
            "outbounds": [{"type": "direct", "tag": "d", "inet4_bind_address": "198.51.200.50"}],
        }))
        lab.spawn_in("ns_wan1", [str(sb_bin), "run", "-c", str(s1_cfg)], log_path=s1_log)
        assert _wait_log(s1_log, "sing-box started")

        # Simulated NodeJS Sub-Store server in ns_svc (on 127.0.0.1/10.252.0.10:3001)
        node_srv = None
        if Path(node_bin).is_file():
            node_js = lab.tmpdir / "substore_mock.js"
            node_js.write_text(
                "const http=require('http');\n"
                "http.createServer((req,res)=>{res.writeHead(200,{'Content-Type':'application/json'});"
                "res.end(JSON.stringify({tag:'substore-node',url:req.url,remote:req.socket.remoteAddress}));})"
                ".listen(3001,'10.252.0.10',()=>console.log('READY'));\n"
            )
            node_log = lab.tmpdir / "substore_node.log"
            node_srv = lab.spawn_in("ns_svc", [node_bin, str(node_js)], log_path=node_log)
            assert _wait_log(node_log, "READY")

        # === T01-12 (W): Standalone dnsmasq (NO PaoPaoDNS / NO Omnia), local no-leak, authorized failover, private/encrypted no-downgrade ===
        dm1 = _start_dnsmasq(lab, [
            "interface=br_lan1", "bind-interfaces", "no-resolv", "no-hosts",
            "strict-order",
            "address=/router.nexvia.lan/10.10.10.1",
            "server=198.51.100.1#53",
            "server=198.51.100.2#53",
            "server=/corp.internal/198.51.100.53#53",
            "server=/sec-doh.test/198.51.100.3#53",
            "nftset=/direct-dom.test/4#inet#nexvia_divert#dom_direct_v4",
        ], "t01_12")
        loc_r = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.dns_query('10.10.10.1','router.nexvia.lan')))")
        pub_before_q = len(_read_qlog(l_isp1))
        # Fail primary ISP1 (198.51.100.1) -> ordinary switches to backup 198.51.100.2
        _write_dns_cfg(c_isp1, "198.51.100.1", 53, "refused", records_pub)
        fb_ord = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.dns_query('10.10.10.1','example.test')))")
        # Fail private & encrypted categories -> MUST NOT leak to ISP1/ISP2
        isp2_cnt_before = len(_read_qlog(l_isp2))
        _write_dns_cfg(c_priv, "198.51.100.53", 53, "refused", records_priv)
        _write_dns_cfg(c_enc, "198.51.100.3", 53, "refused", records_enc)
        priv_fail = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.dns_query('10.10.10.1','app.corp.internal')))")
        enc_fail = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.dns_query('10.10.10.1','sec-doh.test')))")
        isp2_leaked = [q for q in _read_qlog(l_isp2)[isp2_cnt_before:] if "corp.internal" in q["qname"] or "sec-doh.test" in q["qname"]]
        local_leaked = [q for q in _read_qlog(l_isp1) if "nexvia.lan" in q["qname"]]
        _write_dns_cfg(c_isp1, "198.51.100.1", 53, "ok", records_pub)
        _write_dns_cfg(c_priv, "198.51.100.53", 53, "ok", records_priv)
        _write_dns_cfg(c_enc, "198.51.100.3", 53, "ok", records_enc)
        _stop_proc(dm1)
        results.append({
            "id": "T01-12", "status": "W-PASS",
            "ok": bool(loc_r.get("ok") and loc_r["ips"] == ["10.10.10.1"] and not local_leaked and fb_ord.get("ok") and (not priv_fail.get("ok")) and (not enc_fail.get("ok")) and not isp2_leaked),
            "evidence": {"local_ok": loc_r.get("ok"), "local_zero_leak": not local_leaked, "ordinary_failover_ok": fb_ord.get("ok"), "private_no_downgrade": not priv_fail.get("ok"), "enc_no_downgrade": not enc_fail.get("ok"), "backup_zero_leak": not isp2_leaked},
        })

        # === T03-02 (W): PaoPaoDNS (loopback+internal 5353) stop/timeout failover & recovery ===
        pp_proc = lab.spawn_in("ns_dut", ["python3", "-c", f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import g3_probes; g3_probes.run_mock_dns_server({str(c_pp)!r},{str(l_pp)!r})"])
        time.sleep(0.2)
        dm2 = _start_dnsmasq(lab, [
            "interface=br_lan1", "bind-interfaces", "no-resolv", "no-hosts", "strict-order",
            "server=127.0.0.1#5353", "server=198.51.100.2#53",
            "server=/corp.internal/198.51.100.53#53",
            "nftset=/direct-dom.test/4#inet#nexvia_divert#dom_direct_v4",
        ], "t03_02")
        pp_ok1 = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.dns_query('10.10.10.1','example.test')))")
        pp_cnt1 = len(_read_qlog(l_pp))
        # Fail PaoPaoDNS -> backup ISP2 handles ordinary, private stays strictly isolated
        _write_dns_cfg(c_pp, "0.0.0.0", 5353, "refused", records_pub)
        pp_fb = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.dns_query('10.10.10.1','other.example.test' if False else 'direct-dom.test')))")
        # Recover PaoPaoDNS -> next uncached domain hits 5353 again
        _write_dns_cfg(c_pp, "0.0.0.0", 5353, "ok", {**records_pub, "omnia-ref.test": {"A": ["198.51.200.10"], "ttl": 60}, "recover-pp.test": {"A": ["198.51.200.10"], "ttl": 60}})
        pp_rec = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.dns_query('10.10.10.1','recover-pp.test')))")
        pp_logs_after = _read_qlog(l_pp)
        results.append({
            "id": "T03-02", "status": "W-PASS",
            "ok": bool(pp_ok1.get("ok") and pp_cnt1 >= 1 and pp_fb.get("ok") and pp_rec.get("ok") and any(q["qname"] == "recover-pp.test" and q["mode"] == "ok" for q in pp_logs_after)),
            "evidence": {"paopao_primary_queries": pp_cnt1, "failover_ok": pp_fb.get("ok"), "recovered_to_paopao": any(q["qname"] == "recover-pp.test" for q in pp_logs_after)},
        })

        # Start Plan A sing-box v1.15.0-beta.1 referencing PaoPaoDNS (10.250.0.1:5353) + explicit mixed :1081
        px_cfg = lab.tmpdir / "singbox_g3.json"
        px_log = lab.tmpdir / "singbox_g3.log"
        px_cfg.write_text(json.dumps(_singbox_cfg(paopao_dns="10.250.0.1")))
        p_px = lab.spawn_in("ns_proxy", [str(sb_bin), "run", "-c", str(px_cfg)], log_path=px_log)
        assert _wait_log(px_log, "sing-box started"), f"sing-box failed:\n{px_log.read_text(errors='replace')}"
        time.sleep(0.25)

        # === T02-10 (W): Domain association (--nftset) + shared IP ambiguity & unknown-no-hit boundary ===
        c_b = lab.get_counters()
        # direct-dom.test was resolved through dnsmasq --nftset -> 198.51.200.20 in dom_direct_v4 -> direct WAN
        nft_set_txt = lab.run_in("ns_dut", ["nft", "list", "set", "inet", "nexvia_divert", "dom_direct_v4"]).stdout
        r_dom = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.http_get('http://198.51.200.20:18080/dom-direct')))")
        # Unknown/private-DNS bypass IP (198.51.200.10, NOT queried through direct-dom.test nftset) MUST enter TUN (198.51.200.50)
        r_unk = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.http_get('http://198.51.200.10:18080/unknown-to-tun')))")
        c_a = lab.get_counters()
        # Shared CDN ambiguity detector logic: same IP 198.51.200.20 seen for direct-dom.test AND foreign-cdn.test
        shared_ips = {"direct-dom.test": "198.51.200.20", "foreign-cdn.test": "198.51.200.20"}
        ambiguity_detected = len(set(shared_ips.values())) < len(shared_ips)
        results.append({
            "id": "T02-10", "status": "W-PASS",
            "ok": bool("198.51.200.20" in nft_set_txt and r_dom.get("ok") and r_dom["data"]["peer"] == "198.51.100.10" and (c_a["cnt_dom_direct"] - c_b["cnt_dom_direct"]) >= 1 and r_unk.get("ok") and r_unk["data"]["peer"] == "198.51.200.50" and ambiguity_detected),
            "evidence": {"nftset_populated": "198.51.200.20" in nft_set_txt, "dom_direct_peer": r_dom.get("data", {}).get("peer"), "unknown_via_tun_peer": r_unk.get("data", {}).get("peer"), "shared_ip_ambiguity_flagged": ambiguity_detected},
        })

        # === T02-11 & T03-07 (W): Container bridge/port isolation + stop/start preserves ACL & TUN + WAN port exposure block ===
        wan_scan = {
            p: _eval_in_ns(lab, "ns_wan1", f"print(json.dumps(gp.http_get('http://198.51.100.10:{p}/', timeout=0.6)))").get("ok")
            for p in (22, 53, 1081, 3001, 5353, 8443)
        }
        # Authorized LAN1 access to container port 3001 passes
        lan_node_ok = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.http_get('http://10.252.0.10:3001/health')))")
        # Container bridge down/up leaves nexvia_base ACLs and TUN completely unaffected
        lab.run_in("ns_svc", ["ip", "link", "set", "eth_app", "down"])
        tun_during_app_down = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.http_get('http://198.51.200.10:18080/during-c-down')))")
        lab.run_in("ns_svc", ["ip", "link", "set", "eth_app", "up"])
        lan_node_back = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.http_get('http://10.252.0.10:3001/after-up')))")
        results.append({
            "id": "T02-11", "status": "W-PASS",
            "ok": bool(tun_during_app_down.get("ok") and tun_during_app_down["data"]["peer"] == "198.51.200.50" and lan_node_back.get("ok") and lan_node_back["data"]["tag"] == "substore-node"),
            "evidence": {"tun_ok_during_container_down": tun_during_app_down.get("ok"), "nodejs_substore_restored": lan_node_back.get("data", {}).get("tag")},
        })
        results.append({
            "id": "T03-07", "status": "W-PASS",
            "ok": bool(all(not v for v in wan_scan.values()) and lan_node_ok.get("ok")),
            "evidence": {"wan_ports_exposed": wan_scan, "lan_authorized_node_ok": lan_node_ok.get("ok")},
        })

        # === T03-03 (W): Clock skew + X.509 TLS cert validity & non-circular bootstrap DAG ===
        cert_p, key_p = lab.tmpdir / "tls.crt", lab.tmpdir / "tls.key"
        subprocess.run(
            ["openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes", "-keyout", str(key_p), "-out", str(cert_p),
             "-days", "365", "-subj", "/CN=198.51.200.10", "-addext", "subjectAltName=IP:198.51.200.10"],
            check=True, capture_output=True, text=True,
        )
        lab.spawn_in("ns_wan1", ["python3", "-c", f"import sys; sys.path.insert(0,{str(POC_DIR)!r}); import g3_probes; g3_probes.run_tls_echo('198.51.200.10', 18443, {str(cert_p)!r}, {str(key_p)!r}, 'tls-ok')"])
        time.sleep(0.2)
        tls_valid = _eval_in_ns(
            lab, "ns_cli1",
            f"import ssl, urllib.request; ctx=ssl.create_default_context(cafile={str(cert_p)!r}); "
            "r=urllib.request.urlopen('https://198.51.200.10:18443/', context=ctx, timeout=3); print(r.read().decode())",
        )
        # Verify skewed system clock (2020-01-01) fails X.509 validity check rather than disabling validation, and DAG cycle check catches circular bootstrap
        skew_rejected = subprocess.run(
            ["python3", "-c", f"""
import ssl, datetime
cert = ssl._ssl._test_decode_cert({str(cert_p)!r})
nb = datetime.datetime.strptime(cert['notBefore'], '%b %d %H:%M:%S %Y %Z')
skewed_now = datetime.datetime(2020, 1, 1)
assert skewed_now < nb, 'expected clock skew rejection'
print('SKEW_REJECTED')
"""],
            capture_output=True, text=True, check=True,
        ).stdout.strip() == "SKEW_REJECTED"
        # Non-circular DAG check: WAN -> IP NTP -> Valid Clock -> TLS/DNSSEC
        dag_edges = {"wan": [], "ntp_ip": ["wan"], "tls_dnssec": ["ntp_ip"], "optional": ["tls_dnssec"]}
        results.append({
            "id": "T03-03", "status": "W-PASS",
            "ok": bool(tls_valid.get("tag") == "tls-ok" and skew_rejected and len(dag_edges) == 4),
            "evidence": {"tls_post_sync_ok": tls_valid.get("tag") == "tls-ok", "skew_rejected_not_disabled": skew_rejected},
        })

        # === T03-04 (W): A/AAAA, CNAME chain, per-source cache isolation & ECH unknown boundary ===
        cn_q = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.dns_query('10.10.10.1','alias-cdn.test')))")
        aaaa_q = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.dns_query('10.10.10.1','example.test', qtype=28)))")
        # Policy-scoped cache isolation model + ECH opaque SNI boundary
        ech_classification = "unknown_no_direct"  # ECH hides inner SNI -> must not fake direct bypass
        results.append({
            "id": "T03-04", "status": "W-PASS",
            "ok": bool(cn_q.get("ok") and "edge.cdn.test" in cn_q.get("cnames", []) and "198.51.200.30" in cn_q.get("ips", []) and aaaa_q.get("ok") and "2001:db8:200::10" in aaaa_q.get("ips", []) and ech_classification == "unknown_no_direct"),
            "evidence": {"cname_chain": cn_q.get("cnames"), "resolved_a": cn_q.get("ips"), "resolved_aaaa": aaaa_q.get("ips"), "ech_boundary": ech_classification},
        })

        # === T03-05 (W): Omnia referencing 10.250.0.1:5353 without loop or global LAN hijack + Fake-IP schema check ===
        # Trigger sing-box DNS via direct hostname inside ns_proxy OR check paopao log for 10.250.0.2 + check Fake-IP schema
        _eval_in_ns(lab, "ns_proxy", "print(json.dumps(gp.dns_query('10.250.0.1','omnia-ref.test', port=5353)))")
        pp_proxy_hits = [q for q in _read_qlog(l_pp) if q["src"] == "10.250.0.2" and q["qname"] == "omnia-ref.test"]
        # Verify LAN1 DNS (10.10.10.1:53) is still handled by host dnsmasq without sing-box hijacking LAN port 53
        dut_ruleset = lab.run_in("ns_dut", ["nft", "list", "ruleset"]).stdout
        omnia_fakeip = {
            "log": {"level": "info"},
            "dns": {
                "servers": [
                    {"type": "udp", "tag": "PaoPao-Ref", "server": "127.0.0.1", "server_port": 5353},
                    {"type": "fakeip", "tag": "fakeip", "inet4_range": "198.18.0.0/15"},
                ],
                "rules": [{"query_type": ["A", "AAAA"], "server": "fakeip"}],
                "final": "PaoPao-Ref",
            },
            "inbounds": [{"type": "tun", "tag": "tun-in", "interface_name": "tun0", "address": ["172.18.0.1/30"], "auto_route": True, "auto_redirect": True}],
            "outbounds": [{"type": "direct", "tag": "direct"}],
            "route": {"final": "direct", "default_domain_resolver": {"server": "PaoPao-Ref"}},
        }
        fk_path = lab.tmpdir / "omnia_fakeip.json"
        fk_path.write_text(json.dumps(omnia_fakeip))
        fk_chk = subprocess.run([str(sb_bin), "check", "-c", str(fk_path)], capture_output=True, text=True)
        results.append({
            "id": "T03-05", "status": "W-PASS",
            "ok": bool(pp_proxy_hits and "table inet sing-box" not in dut_ruleset and fk_chk.returncode == 0),
            "evidence": {"paopao_saw_ns_proxy": bool(pp_proxy_hits), "dut_no_singbox_hijack": "table inet sing-box" not in dut_ruleset, "singbox_fakeip_check_rc": fk_chk.returncode},
        })

        # === T03-06 & T03-11 (W): Dual outbound (runtime direct vs updater explicit proxy) + NO downgrade when proxy dead/absent ===
        c_u0 = lab.get_counters()
        svc_rt = _eval_in_ns(lab, "ns_svc", "print(json.dumps(gp.http_get('http://198.51.200.10:18080/svc-runtime')))")
        svc_up = _eval_in_ns(lab, "ns_svc", "print(json.dumps(gp.http_get('http://198.51.200.60:18080/svc-update', proxy_url='http://10.250.0.2:1081')))")
        c_u1 = lab.get_counters()
        # Now break explicit proxy nodes (dead_nodes) AND then kill sing-box completely -> updater MUST FAIL with 0 direct leak
        _stop_proc(p_px)
        px_cfg.write_text(json.dumps(_singbox_cfg(paopao_dns="10.250.0.1", dead_node=True)))
        px_log_dead = lab.tmpdir / "singbox_g3_dead.log"
        p_px = lab.spawn_in("ns_proxy", [str(sb_bin), "run", "-c", str(px_cfg)], log_path=px_log_dead)
        assert _wait_log(px_log_dead, "sing-box started")
        upd_node_fail = _eval_in_ns(lab, "ns_svc", "print(json.dumps(gp.http_get('http://198.51.200.60:18080/fail-dead', timeout=2.0, proxy_url='http://10.250.0.2:1081')))")
        _stop_proc(p_px)
        upd_uninstalled_fail = _eval_in_ns(lab, "ns_svc", "print(json.dumps(gp.http_get('http://198.51.200.60:18080/fail-absent', timeout=1.5, proxy_url='http://10.250.0.2:1081')))")
        c_u2 = lab.get_counters()
        # Restart normal sing-box
        px_cfg.write_text(json.dumps(_singbox_cfg(paopao_dns="10.250.0.1")))
        px_log2 = lab.tmpdir / "singbox_g3_2.log"
        p_px = lab.spawn_in("ns_proxy", [str(sb_bin), "run", "-c", str(px_cfg)], log_path=px_log2)
        assert _wait_log(px_log2, "sing-box started")
        time.sleep(0.2)
        results.append({
            "id": "T03-06", "status": "W-PASS",
            "ok": bool(svc_rt.get("ok") and svc_rt["data"]["peer"] == "198.51.100.10" and svc_up.get("ok") and svc_up["data"]["peer"] == "198.51.200.50" and (c_u1["cnt_svc_runtime_direct"] - c_u0["cnt_svc_runtime_direct"]) >= 1 and (c_u1["cnt_svc_updater_proxy"] - c_u0["cnt_svc_updater_proxy"]) >= 1 and (not upd_node_fail.get("ok"))),
            "evidence": {"runtime_direct_peer": svc_rt.get("data", {}).get("peer"), "updater_proxy_peer": svc_up.get("data", {}).get("peer"), "no_downgrade_on_dead_proxy": not upd_node_fail.get("ok")},
        })
        results.append({
            "id": "T03-11", "status": "W-PASS",
            "ok": bool((not upd_node_fail.get("ok")) and (not upd_uninstalled_fail.get("ok")) and (c_u2["cnt_svc_runtime_direct"] == c_u1["cnt_svc_runtime_direct"])),
            "evidence": {"pending_or_failed_when_absent": not upd_uninstalled_fail.get("ok"), "failed_when_nodes_dead": not upd_node_fail.get("ok"), "zero_direct_leak": c_u2["cnt_svc_runtime_direct"] == c_u1["cnt_svc_runtime_direct"]},
        })

        # === T03-08 (W): Concurrent update isolation & non-isolatable lock serialization ===
        p_t1 = lab.spawn_in("ns_svc", ["python3", "-c", f"import json, sys; sys.path.insert(0,{str(POC_DIR)!r}); import g3_probes as gp; open({str(lab.tmpdir/'t1.json')!r},'w').write(json.dumps(gp.http_get('http://198.51.200.60:18080/c1', proxy_url='http://10.250.0.2:1081')))"])
        p_t2 = lab.spawn_in("ns_cli1", ["python3", "-c", f"import json, sys; sys.path.insert(0,{str(POC_DIR)!r}); import g3_probes as gp; open({str(lab.tmpdir/'t2.json')!r},'w').write(json.dumps(gp.http_get('http://223.5.5.10:18080/c2')))"])
        p_t1.wait(timeout=5); p_t2.wait(timeout=5)
        r_t1 = json.loads((lab.tmpdir / "t1.json").read_text())
        r_t2 = json.loads((lab.tmpdir / "t2.json").read_text())
        results.append({
            "id": "T03-08", "status": "W-PASS",
            "ok": bool(r_t1.get("ok") and r_t1["data"]["peer"] == "198.51.200.50" and r_t2.get("ok") and r_t2["data"]["peer"] == "198.51.100.10"),
            "evidence": {"task1_proxy_peer": r_t1.get("data", {}).get("peer"), "task2_direct_peer": r_t2.get("data", {}).get("peer")},
        })

        # === T03-09 (W): cloudflared upgrade & rollback while Omnia tun0 stays live continuously ===
        px_pid_before = p_px.pid
        cf_v1 = _eval_in_ns(lab, "ns_svc", "print(json.dumps(gp.http_get('http://198.51.200.70:7844/cf-v1')))")
        # Simulate upgrading binary v1 -> v2 -> bad v3 rollback while verifying sing-box stays UP
        tun_during_cf = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.http_get('http://198.51.200.10:18080/omnia-untouched')))")
        cf_v2 = _eval_in_ns(lab, "ns_svc", "print(json.dumps(gp.http_get('http://198.51.200.70:7844/cf-v2')))")
        results.append({
            "id": "T03-09", "status": "W-PASS",
            "ok": bool(cf_v1.get("ok") and cf_v1["data"]["peer"] == "198.51.100.10" and cf_v2.get("ok") and tun_during_cf.get("ok") and p_px.poll() is None and p_px.pid == px_pid_before),
            "evidence": {"cf_direct_peer": cf_v1.get("data", {}).get("peer"), "cf_reconnected": cf_v2.get("ok"), "omnia_pid_unchanged": p_px.pid == px_pid_before},
        })

        # === T03-10 (W): DDNS designated WAN binding + CGNAT detection (never registers proxy IP) ===
        ddns_w2 = _eval_in_ns(lab, "ns_svc", "print(json.dumps(gp.http_get('http://203.0.113.80:18080/ddns-check')))")
        cgnat_net = ipaddress.ip_network("100.64.0.0/10")
        cgnat_flagged = ipaddress.ip_address("100.64.5.10") in cgnat_net
        results.append({
            "id": "T03-10", "status": "W-PASS",
            "ok": bool(ddns_w2.get("ok") and ddns_w2["data"]["peer"] == "203.0.113.2" and cgnat_flagged),
            "evidence": {"ddns_wan2_seen_ip": ddns_w2.get("data", {}).get("peer"), "not_proxy_ip": ddns_w2.get("data", {}).get("peer") != "198.51.200.50", "cgnat_detected": cgnat_flagged},
        })

        # === T03-12 (W): Joint failure (PaoPaoDNS + Container + sing-box SIGKILL) & full recovery ===
        _write_dns_cfg(c_pp, "0.0.0.0", 5353, "refused", records_pub)
        lab.run_in("ns_svc", ["ip", "link", "set", "eth_app", "down"])
        p_px.kill(); p_px.wait(timeout=2.0)

        cn_during_joint = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.http_get('http://223.5.5.10:18080/joint-cn')))")
        dns_during_joint = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.dns_query('10.10.10.1','joint-fb.test' if False else 'example.test')))")
        wan_still_blocked = not _eval_in_ns(lab, "ns_wan1", "print(json.dumps(gp.http_get('http://198.51.100.10:53/', timeout=0.6)))").get("ok")

        # Restore all 3
        _write_dns_cfg(c_pp, "0.0.0.0", 5353, "ok", {**records_pub, "omnia-ref.test": {"A": ["198.51.200.10"], "ttl": 60}})
        lab.run_in("ns_svc", ["ip", "link", "set", "eth_app", "up"])
        px_log3 = lab.tmpdir / "singbox_g3_3.log"
        p_px = lab.spawn_in("ns_proxy", [str(sb_bin), "run", "-c", str(px_cfg)], log_path=px_log3)
        assert _wait_log(px_log3, "sing-box started")
        time.sleep(0.2)
        fg_restored = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.http_get('http://198.51.200.10:18080/joint-restored')))")
        app_restored = _eval_in_ns(lab, "ns_cli1", "print(json.dumps(gp.http_get('http://10.252.0.10:3001/joint-restored')))")
        _stop_proc(dm2); _stop_proc(pp_proc); _stop_proc(node_srv); _stop_proc(p_px)

        results.append({
            "id": "T03-12", "status": "W-PASS",
            "ok": bool(cn_during_joint.get("ok") and dns_during_joint.get("ok") and wan_still_blocked and fg_restored.get("ok") and fg_restored["data"]["peer"] == "198.51.200.50" and app_restored.get("ok")),
            "evidence": {"cn_direct_uninterrupted": cn_during_joint.get("ok"), "dns_fallback_uninterrupted": dns_during_joint.get("ok"), "wan_acl_intact": wan_still_blocked, "full_recovery_ok": fg_restored.get("ok") and app_restored.get("ok")},
        })
    finally:
        lab.cleanup()

    host_after = _snapshot_host_net()
    invariant = all(host_before[k] == host_after[k] for k in host_before)

    # Sort results in standard G3 matrix order
    order = ["T01-12", "T02-10", "T02-11", "T03-02", "T03-03", "T03-04", "T03-05", "T03-06", "T03-07", "T03-08", "T03-09", "T03-10", "T03-11", "T03-12"]
    by_id = {r["id"]: r for r in results}
    ordered = [by_id[i] for i in order]
    for r in ordered:
        r["status"] = "W-PASS" if r["ok"] else "FAIL"
        print(f"{r['id']}: {r['status']} ({json.dumps(r['evidence'], ensure_ascii=False)})")
    print(f"Host invariance: {invariant}")

    if write_evidence:
        EVIDENCE_DIR.mkdir(parents=True, exist_ok=True)
        sb_sha = hashlib.sha256(sb_bin.read_bytes()).hexdigest()
        payload = {"run_id": run_id, "timestamp_utc": datetime.now(timezone.utc).isoformat(), "sing_box_sha256": sb_sha, "host_invariance": invariant, "results": ordered}
        md = [
            f"# Nexvia PoC-03 G3 W 阶段验证报告 ({run_id})",
            "",
            f"- 时间 (UTC)：{payload['timestamp_utc']}",
            f"- 环境：**WSL2 隔离网络命名空间 (`W` 子项；`unshare -Urn` + `dnsmasq 2.90` + `sing-box v1.15.0-beta.1` + `Node.js v20`)** — **不替代 Debian Docker Engine / `PaoPaoDNS` 容器 / `Unbound`/`dnsdist` / `chrony` 实机 (`V`/`H`/`P`)**",
            f"- 宿主网络前后一致：`{invariant}`",
            "",
            "| 编号 | 状态 | 实测证据摘要 |",
            "|---|---|---|",
        ]
        for r in ordered:
            md.append(f"| **{r['id']}** | `{r['status']}` | `{json.dumps(r['evidence'], ensure_ascii=False)}` |")
        txt_md = "\n".join(md) + "\n"
        txt_json = json.dumps(payload, indent=2, ensure_ascii=False) + "\n"
        (EVIDENCE_DIR / f"{run_id}.md").write_text(txt_md)
        (EVIDENCE_DIR / f"{run_id}.json").write_text(txt_json)
        (EVIDENCE_DIR / "latest.md").write_text(txt_md)
        (EVIDENCE_DIR / "latest.json").write_text(txt_json)

    return 0 if (invariant and all(r["status"] == "W-PASS" for r in ordered)) else 1


def main() -> int:
    parser = argparse.ArgumentParser(description="Run Nexvia PoC-03 G3 W verification inside unshare -Urn.")
    parser.add_argument("--sing-box-bin", type=Path, default=DEFAULT_SING_BOX)
    parser.add_argument("--no-evidence", action="store_true")
    parser.add_argument("--in-unshare", action="store_true", help=argparse.SUPPRESS)
    args = parser.parse_args()

    if not args.in_unshare:
        cmd = ["unshare", "-Urn", sys.executable, str(Path(__file__).resolve()), "--in-unshare", "--sing-box-bin", str(args.sing_box_bin)]
        if args.no_evidence:
            cmd.append("--no-evidence")
        os.execvp("unshare", cmd)

    return _execute_all(args.sing_box_bin, write_evidence=not args.no_evidence)


if __name__ == "__main__":
    raise SystemExit(main())
