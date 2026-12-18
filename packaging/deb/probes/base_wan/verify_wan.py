import copy, json, os, socket, subprocess, sys, time
from pathlib import Path

if (not __debug__ or sys.argv[1:] not in (["pd"], ["ppp"]) or os.geteuid() != 0
    or not socket.gethostname().startswith("nexvia-base03-")
    or subprocess.check_output(["systemd-detect-virt", "--vm"], text=True).strip() not in ("kvm", "qemu")
    or not Path("/run/netns/baseclient").exists()):
    sys.exit("Use only inside the disposable Debian WAN fixture")
def cmd(*args):
    return subprocess.check_output(args,text=True,stderr=subprocess.STDOUT)
def ipc(action,payload=None,op=""):
    with socket.socket(socket.AF_UNIX) as sock:
        sock.settimeout(45)
        sock.connect("/run/nexvia/ctl.sock")
        sock.sendall((json.dumps({"action":action,"payload":payload or {},"op_id":op})+"\n").encode())
        result=json.load(sock.makefile())
    assert result.get("ok"),(action,result)
    return result["data"]
def config(): return ipc("get_base_config")["config"]
def update(cfg,op):
    print("COMMIT",op,ipc("commit_base_config",{"expected_version":cfg["version"],"config":cfg},op)["version"])
def wait_for(f,sec=55):
    deadline=time.monotonic()+sec; last=None
    while time.monotonic()<deadline:
        try:
            r=f()
            if r: return r
        except (subprocess.SubprocessError,AssertionError,OSError,json.JSONDecodeError) as e:
            last=str(e)
        time.sleep(1)
    raise AssertionError(("deadline",last))
def addresses(dev,*prefix):
    return [a["local"] for link in json.loads(cmd(*prefix,"ip","-6","-j","addr","show","dev",dev))
             for a in link.get("addr_info",[]) if a.get("local") and not a.get("tentative",False) and not a.get("dadfailed",False)]
def health():
    result=ipc("get_runtime_state")
    return result.get("wan_health",[]),result.get("wan_policy_error","")
def pd_status():
    return ipc("get_runtime_state").get("pd_runtime",{})
def state(name,family):
    return next((s["state"] for s in health()[0] if s["wan_name"]==name and s["family"]==family),None)
def lan_ping6(target):
    return cmd("ip","netns","exec","baseclient","ping","-6","-q","-c","2","-W","2",target)
if sys.argv[1]=="pd":
    cfg=config()
    cfg["lans"][0]["enable_ipv6_ra"]=True
    cfg["lans"][0]["ipv6_subnet_id"]="0x1"
    update(cfg,"base03-pd")
    delegated=wait_for(lambda:next((a for a in addresses("br_lan1") if a.startswith("2001:db8:330:1:")),None))
    client=wait_for(lambda:next((a for a in addresses("client0","ip","netns","exec","baseclient") if a.startswith("2001:db8:330:1:")),None))
    linklocal=next(a for a in addresses("labwanfix") if a.startswith("fe80:"))
    cmd("ip","-n","basewan","-6","route","replace","2001:db8:330::/56","via",linklocal,"dev","wansrv")
    cmd("ip","-n","basewan","-6","addr","add","2001:db8:990::1/128","dev","lo")
    wait_for(lambda:pd_status().get("state")=="ACTIVE",45)
    routes=cmd("ip","-6","route","show","table","201")
    assert "default" in routes and "labwanfix" in routes, routes
    print(routes)
    print("LAN_ADDR_AND_PD",delegated,client)
    print(cmd("ip","-n","baseclient","-6","route","show"))
    print(cmd("ip","-6","route","get","2001:db8:990::1","from",client,"iif","br_lan1"))
    print(cmd("ip","-n","basewan","-6","route","get",client))
    try:
        print(lan_ping6("2001:db8:990::1"))
    except subprocess.CalledProcessError as e:
        print(e.output)
        raise
    print("ETH_DHCPV6_PD_AND_LAN_RA=PASS",delegated,client)
    print(cmd("cat","/var/tmp/base03-pd.log"))
    wait_for(lambda: state("wan1",6)=="HEALTHY",40)
    cmd("ip","netns","exec","basewan","nft","add","table","inet","fixture")
    cmd("ip","netns","exec","basewan","nft","add","chain","inet","fixture","input","{ type filter hook input priority 0; policy accept; }")
    cmd("ip","netns","exec","basewan","nft","add","rule","inet","fixture","input","icmpv6","type","echo-request","drop")
    wait_for(lambda:state("wan1",6)=="UNHEALTHY",45)
    print("PD_WAN_STATE",health())
    wait_for(lambda:pd_status().get("state")=="NO_HEALTHY_PROVIDER",20)
    rules=cmd("ip","-6","rule","show")
    assert "proto 197" not in rules,rules
    assert not health()[1],health()
    print(rules)
    try: lan_ping6("2001:db8:990::1")
    except subprocess.CalledProcessError: pass
    else: raise AssertionError("failed IPv6 WAN still forwarded LAN traffic")
    # The IPv4 data plane must survive the independent IPv6 failure.
    assert cmd("ip","netns","exec","baseclient","curl","-fsS","--max-time","3","http://10.90.0.1:18080/")
    print("IPV6_FAULT_WITH_IPV4_CONTINUITY=PASS")
    cmd("ip","netns","exec","basewan","nft","delete","table","inet","fixture")
    wait_for(lambda:state("wan1",6)=="HEALTHY" and pd_status().get("state")=="ACTIVE",110)
    wait_for(lambda:lan_ping6("2001:db8:990::1"),40)
    assert not health()[1],health()
    print(lan_ping6("2001:db8:990::1"))
    print("IPV6_SAME_PREFIX_RECOVERY=PASS")
    print("BASE03_PD_SMOKE=PASS")
    # A second independently delegated /56 exercises provider handoff.
    cmd("ip","netns","add","basewan2")
    cmd("ip","link","add","labwanfix2","type","veth","peer","name","wansrv2","netns","basewan2")
    cmd("ip","link","set","labwanfix2","up")
    cmd("ip","-n","basewan2","link","set","lo","up")
    cmd("ip","-n","basewan2","link","set","wansrv2","up")
    cmd("ip","netns","exec","basewan2","sysctl","-qw","net.ipv6.conf.all.forwarding=1")
    cmd("ip","-n","basewan2","-6","addr","add","2001:db8:220::1/64","dev","wansrv2","nodad")
    radvd_conf=Path("/etc/radvd-nexvia-fixture2.conf")
    radvd_conf.write_text(Path("/etc/radvd-nexvia-fixture.conf").read_text().replace("110::","220::").replace("wansrv","wansrv2"))
    pd2=subprocess.Popen(["ip","netns","exec","basewan2","python3","-u","/var/tmp/nexvia-wan-probe/pd-reply.py","backup"],stdin=subprocess.DEVNULL,stdout=open("/var/tmp/base03-pd2.log","w"),stderr=subprocess.STDOUT)
    ra2=subprocess.Popen(["ip","netns","exec","basewan2","radvd","-n","-m","stderr","-C",str(radvd_conf),"-p","/run/radvd-nexvia-fixture2.pid"],stdin=subprocess.DEVNULL,stdout=open("/var/tmp/base03-radvd2.log","w"),stderr=subprocess.STDOUT)
    cfg=config()
    secondary=copy.deepcopy(cfg["wans"][0]); secondary.update(name="wan2",interface="labwanfix2",route_table=202)
    cfg["wans"].append(secondary); cfg["policy"]["backup_wans"]=["wan2"]
    update(cfg,"base03-two-pd")
    wait_for(lambda:any(a.startswith("2001:db8:220:") for a in addresses("labwanfix2")))
    wait_for(lambda:"default" in cmd("ip","-6","route","show","table","202"))
    print(cmd("cat","/var/tmp/base03-pd2.log"))
    assert "IA_PD True" in cmd("cat","/var/tmp/base03-pd2.log")
    wait_for(lambda:state("wan2",6)=="HEALTHY",50)
    print("TWO_PD_LEASES",cmd("journalctl","-u","systemd-networkd","--since=-2min","--no-pager","-g","received delegated prefix"))
    linklocal2=next(a for a in addresses("labwanfix2") if a.startswith("fe80:"))
    cmd("ip","-n","basewan2","-6","route","replace","2001:db8:440::/56","via",linklocal2,"dev","wansrv2")
    cmd("ip","-n","basewan2","-6","addr","add","2001:db8:990::1/128","dev","lo")
    for i,namespace in ((1,"basewan"),(2,"basewan2")):
        directory=Path(f"/var/tmp/base03-v6-isp{i}");directory.mkdir(exist_ok=True)
        (directory/"index.html").write_text(f"ISP6-{i}\n")
        subprocess.Popen(["ip","netns","exec",namespace,"python3","-u","-m","http.server","18082","--bind","2001:db8:990::1","--directory",str(directory)],stdin=subprocess.DEVNULL,stdout=open(f"/var/tmp/base03-v6-http{i}.log","w"),stderr=subprocess.STDOUT)
    def http6(src=None):
        args=["--interface",src] if src else []
        return cmd("ip","netns","exec","baseclient","curl","-g","-6","-fsS","--max-time","3",*args,"http://[2001:db8:990::1]:18082/").strip()
    def client_addresses():
        return json.loads(cmd("ip","-n","baseclient","-6","-j","addr","show","dev","client0"))[0]["addr_info"]
    def preferred(prefix):
        return next((a["local"] for a in client_addresses() if a["local"].startswith(prefix) and a.get("preferred_life_time",0)>0 and not a.get("tentative") and not a.get("dadfailed")),None)
    def deprecated(prefix):
        return all(a.get("preferred_life_time",0)==0 for a in client_addresses() if a["local"].startswith(prefix))
    def assert_wrong_source_blocked(namespace,prefix,source):
        cmd("ip","netns","exec",namespace,"nft","add","table","inet","sourceprobe")
        cmd("ip","netns","exec",namespace,"nft","add","chain","inet","sourceprobe","input","{ type filter hook input priority 0; policy accept; }")
        cmd("ip","netns","exec",namespace,"nft","add","rule","inet","sourceprobe","input","ip6","saddr",prefix,"counter")
        injected=source not in addresses("client0","ip","netns","exec","baseclient")
        if injected:
            cmd("ip","-n","baseclient","-6","address","add",source+"/64","dev","client0","nodad")
        try: http6(source)
        except subprocess.CalledProcessError: pass
        else: raise AssertionError("wrong delegated source forwarded")
        counter=cmd("ip","netns","exec",namespace,"nft","list","table","inet","sourceprobe")
        assert "packets 0" in counter,counter
        cmd("ip","netns","exec",namespace,"nft","delete","table","inet","sourceprobe")
        if injected:
            cmd("ip","-n","baseclient","-6","address","del",source+"/64","dev","client0")
    first=wait_for(lambda:preferred("2001:db8:330:1:"))
    wait_for(lambda:http6(first)=="ISP6-1")
    cmd("ip","netns","exec","basewan","nft","add","table","inet","fixture")
    cmd("ip","netns","exec","basewan","nft","add","chain","inet","fixture","input","{ type filter hook input priority 0; policy accept; }")
    cmd("ip","netns","exec","basewan","nft","add","rule","inet","fixture","input","icmpv6","type","echo-request","drop")
    wait_for(lambda:state("wan1",6)=="UNHEALTHY",55)
    wait_for(lambda:pd_status().get("active_wan")=="wan2" and pd_status().get("state")=="ACTIVE",60)
    second=wait_for(lambda:preferred("2001:db8:440:1:"),45)
    wait_for(lambda:deprecated("2001:db8:330:1:"),45)
    wait_for(lambda:http6()=="ISP6-2")
    assert http6(second)=="ISP6-2"
    assert second in cmd("cat","/var/tmp/base03-v6-http2.log")
    assert_wrong_source_blocked("basewan2","2001:db8:330::/56",first)
    assert state("wan1",4)=="HEALTHY" and state("wan2",6)=="HEALTHY",health()
    print("DISTINCT_PD_FAILOVER_DEPRECATION_ZERO_NAT66=PASS",pd_status(),client_addresses())
    # Restart the real privileged control daemon while the primary remains unhealthy.
    cmd("systemctl","restart","nexvia-ctl.service")
    wait_for(lambda:pd_status().get("active_wan")=="wan2" and pd_status().get("state")=="ACTIVE",90)
    wait_for(lambda:http6()=="ISP6-2",40)
    wait_for(lambda:state("wan1",6)=="UNHEALTHY",45)
    print("PD_CONTROL_RESTART_RECOVERY=PASS",pd_status())
    cmd("systemctl","restart","systemd-networkd.service")
    wait_for(lambda:pd_status().get("active_wan")=="wan2" and pd_status().get("state")=="ACTIVE",90)
    wait_for(lambda:http6()=="ISP6-2",45)
    wait_for(lambda:state("wan1",6)=="UNHEALTHY",45)
    print("PD_NETWORKD_RESTART_RECOVERY=PASS",pd_status())
    cmd("ip","netns","exec","basewan","nft","delete","table","inet","fixture")
    started=time.monotonic()
    wait_for(lambda:pd_status().get("active_wan")=="wan1" and pd_status().get("state")=="ACTIVE",120)
    wait_for(lambda:preferred("2001:db8:330:1:") and deprecated("2001:db8:440:1:"),45)
    wait_for(lambda:http6()=="ISP6-1",40)
    assert time.monotonic()-started>=50
    assert_wrong_source_blocked("basewan","2001:db8:440::/56",second)
    assert not health()[1],health()
    print("DISTINCT_PD_PRIMARY_RETURN=PASS",pd_status(),client_addresses())
    print("BASE03_DUAL_PD_SMOKE=PASS")
    # Switching to a configured static IPv4 WAN must retire PD's runtime
    # routes while preserving real LAN NAT and preventing a foreign default.
    cfg=config()
    primary=cfg["wans"][0]; primary.update(mode="static",static_cidr="10.90.0.30/24",gateway="10.90.0.1",enable_ipv6_pd=False)
    cfg["wans"]=[primary]; cfg["policy"]["backup_wans"]=[]
    update(cfg,"base03-static-wan")
    wait_for(lambda:pd_status().get("state")=="DISABLED",40)
    wait_for(lambda:"10.90.0.30/24" in cmd("ip","-4","addr","show","dev","labwanfix"))
    wait_for(lambda:cmd("ip","netns","exec","baseclient","curl","-fsS","--max-time","3","http://10.90.0.1:18080/"))
    assert "10.90.0.30 - -" in cmd("cat","/var/tmp/base03-wan-http.log")
    assert "proto 197" not in cmd("ip","-6","rule","show")
    try: http6()
    except subprocess.CalledProcessError: pass
    else: raise AssertionError("retired PD continued through an unauthorized IPv6 default")
    print("STATIC_IPV4_AND_PD_RETIREMENT=PASS")
    sys.exit(0)

sink="198.18.100.10"; processes=[]
for i in (1,2):
    ns=f"isp{i}"; host=f"labppp{i}"; remote=f"access{i}"
    cmd("ip","netns","add",ns)
    cmd("ip","link","add",host,"type","veth","peer","name",remote,"netns",ns)
    cmd("ip","link","set",host,"up")
    cmd("ip","-n",ns,"link","set",remote,"up")
    cmd("ip","-n",ns,"link","set","lo","up")
    cmd("ip","-n",ns,"addr","add",sink+"/32","dev","lo")
    provider=Path(f"/var/tmp/base03-isp{i}"); provider.mkdir(exist_ok=True)
    (provider/"index.html").write_text(f"ISP-{i}\n")
    options=Path(f"/etc/ppp/base03-isp{i}.options")
    options.write_text("require-chap\nmtu 1492\nmru 1492\nlcp-echo-interval 4\nlcp-echo-failure 3\n")
    processes.append(subprocess.Popen(["ip","netns","exec",ns,"pppoe-server","-F","-I",remote,"-C",f"Nexvia{i}","-L",f"198.18.{i+10}.1","-R",f"198.18.{i+10}.2","-N","1","-O",str(options)],stdin=subprocess.DEVNULL,stdout=open(f"/var/tmp/base03-ac{i}.log","w"),stderr=subprocess.STDOUT))
    processes.append(subprocess.Popen(["ip","netns","exec",ns,"python3","-u","-m","http.server","18081","--bind",sink,"--directory",str(provider)],stdin=subprocess.DEVNULL,stdout=open(f"/var/tmp/base03-http{i}.log","w"),stderr=subprocess.STDOUT))
cfg=config()
cfg["wans"]=[{"name":f"wan{i}","interface":f"labppp{i}","mode":"pppoe","route_table":200+i,
             "pppoe_user":f"isolated{i}", "pppoe_pass":f"Fixture-only-{i}", "health_probe_target":sink,
             "health_interval_sec":3,"mtu":1492,"mss_clamp":1452} for i in (1,2)]
cfg["policy"]["default_wan"]="wan1"
cfg["policy"]["backup_wans"]=["wan2"]
cfg["policy"]["line_rules"]=[{"name":"strict-test","src_cidr":"10.10.10.222/32","target_wan":"wan1","strict":True},{"name":"fallback-test","src_cidr":"10.10.10.223/32","target_wan":"wan1","strict":False}]
update(cfg,"base03-two-ppp")
for i in (1,2):
    table=200+i
    found=wait_for(lambda:cmd("ip","-4","route","show","table",str(table),"default") if Path(f"/sys/class/net/nxppp{table}").exists() else "")
    assert f"dev nxppp{table}" in found,found
    print(found.strip())
print("TWO_PPPOE_SESSIONS=PASS")
cmd("ip","-n","baseclient","address","add","10.10.10.222/24","dev","client0")
cmd("ip","-n","baseclient","address","add","10.10.10.223/24","dev","client0")
def http(source=None):
    extra=["--interface",source] if source else []
    return cmd("ip","netns","exec","baseclient","curl","-fsS","--max-time","3",*extra,f"http://{sink}:18081/").strip()
wait_for(lambda:http()=="ISP-1")
assert http("10.10.10.222")=="ISP-1"
assert http("10.10.10.223")=="ISP-1"
cmd("ip","netns","exec","isp1","nft","add","table","inet","fixture")
cmd("ip","netns","exec","isp1","nft","add","chain","inet","fixture","input","{ type filter hook input priority 0; policy accept; }")
cmd("ip","netns","exec","isp1","nft","add","rule","inet","fixture","input","ip","daddr",sink,"drop")
wait_for(lambda:http()=="ISP-2")
assert Path("/sys/class/net/nxppp201").exists()
rules=cmd("ip","-4","rule","show")
assert "goto" in rules,rules
assert not health()[1],health()
print("CARRIER_UP_FAILOVER_TO_SECOND=PASS",health())
print(rules)
try: http("10.10.10.222")
except subprocess.CalledProcessError: pass
else: raise AssertionError("strict primary traffic was not rejected")
print("STRICT_PRIMARY_NO_BACKUP=PASS")
assert http("10.10.10.223")=="ISP-2"
print("NONSTRICT_PRIMARY_BACKUP=PASS")
cmd("ip","netns","exec","isp1","nft","delete","table","inet","fixture")
start=time.monotonic()
wait_for(lambda:http()=="ISP-1",90)
assert time.monotonic()-start>=50
assert http("10.10.10.222")=="ISP-1"
assert http("10.10.10.223")=="ISP-1"
print("PRIMARY_RETURN_AFTER_HOLD=PASS",health())
print("BASE03_WAN_SMOKE=PASS")

# Enable native IPv6 PD on the live PPPoE sessions and verify Linux IPv6CP,
# RA, DHCPv6-PD and actual LAN traffic over the negotiated PPP interfaces.
cfg=config()
for w in cfg["wans"]:
    w["enable_ipv6_pd"]=True
    w["ipv6_pd_hint"]="::/56"
cfg["lans"][0]["enable_ipv6_ra"]=True
cfg["lans"][0]["ipv6_subnet_id"]="0x1"
cmd("ip","netns","exec","baseclient","sysctl","-qw","net.ipv6.conf.client0.accept_ra=2")
update(cfg,"base03-pppoe-pd")
for i in (1,2):
    namespace=f"isp{i}"; table=200+i
    wait_for(lambda:Path(f"/sys/class/net/nxppp{table}").exists() and addresses(f"nxppp{table}"),50)
    wait_for(lambda:cmd("ip","-n",namespace,"-6","addr","show","dev","ppp0"),40)
    cmd("ip","netns","exec",namespace,"sysctl","-qw","net.ipv6.conf.all.forwarding=1")
    uplink_prefix=f"2001:db8:{110 if i==1 else 220}::"
    cmd("ip","-n",namespace,"-6","addr","add",uplink_prefix+"1/64","dev","ppp0","nodad")
    cmd("ip","-n",namespace,"-6","addr","add","2001:db8:990::1/128","dev","lo")
    ra=Path(f"/etc/radvd-base03-ppp{i}.conf")
    ra.write_text("interface ppp0 { AdvSendAdvert on; MinRtrAdvInterval 3; MaxRtrAdvInterval 4; AdvManagedFlag on; prefix "+uplink_prefix+"/64 { AdvOnLink on; AdvAutonomous on; }; };\n")
    subprocess.Popen(["ip","netns","exec",namespace,"python3","-u","/var/tmp/nexvia-wan-probe/pd-reply.py","primary" if i==1 else "backup","ppp0"],stdin=subprocess.DEVNULL,stdout=open(f"/var/tmp/base03-pppd-pd{i}.log","w"),stderr=subprocess.STDOUT)
    subprocess.Popen(["ip","netns","exec",namespace,"radvd","-n","-m","stderr","-C",str(ra),"-p",f"/run/radvd-base03-ppp{i}.pid"],stdin=subprocess.DEVNULL,stdout=open(f"/var/tmp/base03-pppd-ra{i}.log","w"),stderr=subprocess.STDOUT)
    peer=next(a for a in addresses(f"nxppp{table}") if a.startswith("fe80:"))
    cmd("ip","-n",namespace,"-6","route","replace",f"2001:db8:{330 if i==1 else 440}::/56","via",peer,"dev","ppp0")
wait_for(lambda:pd_status().get("active_wan")=="wan1" and pd_status().get("state")=="ACTIVE",100)
wait_for(lambda:any(a.startswith("2001:db8:330:1:") for a in addresses("client0","ip","netns","exec","baseclient")),40)
print(wait_for(lambda:lan_ping6("2001:db8:990::1"),40))
for i in (1,2):
    print(cmd("cat",f"/var/tmp/base03-pppd-pd{i}.log"))
    assert "IA_PD True" in cmd("cat",f"/var/tmp/base03-pppd-pd{i}.log")
print("PPPOE_IPV6CP_PD_LAN_TRAFFIC=PASS",pd_status())
