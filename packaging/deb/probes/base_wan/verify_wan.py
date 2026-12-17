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
        except (subprocess.SubprocessError,AssertionError) as e:
            last=str(e)
        time.sleep(1)
    raise AssertionError(("deadline",last))
def addresses(dev,*prefix):
    return [a["local"] for link in json.loads(cmd(*prefix,"ip","-6","-j","addr","show","dev",dev))
             for a in link.get("addr_info",[]) if a.get("local") and not a.get("tentative",False) and not a.get("dadfailed",False)]
def health():
    result=ipc("get_runtime_state")
    return result.get("wan_health",[]),result.get("wan_policy_error","")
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
    rules=wait_for(lambda:cmd("ip","-6","rule","show") if "goto" in cmd("ip","-6","rule","show") else None,10)
    assert not health()[1],health()
    print(rules)
    try: lan_ping6("2001:db8:990::1")
    except subprocess.CalledProcessError: pass
    else: raise AssertionError("failed IPv6 WAN still forwarded LAN traffic")
    # The IPv4 data plane must survive the independent IPv6 failure.
    assert cmd("ip","netns","exec","baseclient","curl","-fsS","--max-time","3","http://10.90.0.1:18080/")
    print("IPV6_FAULT_WITH_IPV4_CONTINUITY=PASS")
    cmd("ip","netns","exec","basewan","nft","delete","table","inet","fixture")
    wait_for(lambda:state("wan1",6)=="HEALTHY" and "goto" not in cmd("ip","-6","rule","show"),100)
    assert not health()[1],health()
    print(lan_ping6("2001:db8:990::1"))
    print("IPV6_SAME_PREFIX_RECOVERY=PASS")
    print("BASE03_PD_SMOKE=PASS")
    # A second independently delegated /56 exercises the missing provider handoff.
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
    cmd("ip","netns","exec","basewan","nft","add","table","inet","fixture")
    cmd("ip","netns","exec","basewan","nft","add","chain","inet","fixture","input","{ type filter hook input priority 0; policy accept; }")
    cmd("ip","netns","exec","basewan","nft","add","rule","inet","fixture","input","icmpv6","type","echo-request","drop")
    wait_for(lambda:state("wan1",6)=="UNHEALTHY",50)
    time.sleep(3)
    print("DUAL_PD_PROVIDER_FAULT",health())
    print("DUAL_PD_CLIENT_ADDRESSES",addresses("client0","ip","netns","exec","baseclient"))
    print(cmd("ip","-6","rule","show"))
    if not any(a.startswith("2001:db8:440:") for a in addresses("client0","ip","netns","exec","baseclient")):
        print("DUAL_PD_PROVIDER_HANDOFF=NOT_IMPLEMENTED")
        sys.exit(2)
    raise AssertionError("backup prefix appeared: extend the test with source-compatible traffic verification")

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
cfg["policy"]["line_rules"]=[{"name":"strict-test","src_cidr":"10.10.10.222/32","target_wan":"wan1","strict":True}]
update(cfg,"base03-two-ppp")
for i in (1,2):
    table=200+i
    found=wait_for(lambda:cmd("ip","-4","route","show","table",str(table),"default") if Path(f"/sys/class/net/nxppp{table}").exists() else "")
    assert f"dev nxppp{table}" in found,found
    print(found.strip())
print("TWO_PPPOE_SESSIONS=PASS")
cmd("ip","-n","baseclient","address","add","10.10.10.222/24","dev","client0")
def http(source=None):
    extra=["--interface",source] if source else []
    return cmd("ip","netns","exec","baseclient","curl","-fsS","--max-time","3",*extra,f"http://{sink}:18081/").strip()
wait_for(lambda:http()=="ISP-1")
assert http("10.10.10.222")=="ISP-1"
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
cmd("ip","netns","exec","isp1","nft","delete","table","inet","fixture")
start=time.monotonic()
wait_for(lambda:http()=="ISP-1",90)
assert time.monotonic()-start>=50
assert http("10.10.10.222")=="ISP-1"
print("PRIMARY_RETURN_AFTER_HOLD=PASS",health())
print("BASE03_WAN_SMOKE=PASS")
