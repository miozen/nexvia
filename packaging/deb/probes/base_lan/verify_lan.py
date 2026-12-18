"""Isolated standard Debian LAN and DHCP acceptance probe."""
import json, os, socket, subprocess, time
from pathlib import Path

assert __debug__ and os.geteuid()==0 and socket.gethostname().startswith('nexvia-base04-')
assert subprocess.check_output(["systemd-detect-virt","--vm"],text=True).strip() in ("kvm","qemu")
assert Path("/run/netns/baseclient").exists()

def cmd(*args):
    return subprocess.check_output(args,text=True,stderr=subprocess.STDOUT)

def ipc(action,payload=None,op=''):
    with socket.socket(socket.AF_UNIX) as sock:
        sock.settimeout(45)
        sock.connect('/run/nexvia/ctl.sock')
        sock.sendall((json.dumps({'action':action,'payload':payload or {},'op_id':op})+'\n').encode())
        result=json.load(sock.makefile())
    assert result.get('ok'),(action,result)
    return result['data']

def config(): return ipc('get_base_config')['config']
def update(cfg,op):
    print('COMMIT',op,ipc('commit_base_config',{'expected_version':cfg['version'],'config':cfg},op)['version'])
def wait_for(f,sec=45):
    deadline=time.monotonic()+sec;last=None
    while time.monotonic()<deadline:
        try:
            result=f()
            if result:return result
        except (subprocess.SubprocessError,AssertionError,OSError) as err:last=str(err)
        time.sleep(1)
    raise AssertionError(('deadline',last))

def add_client(ns,host,iface,mac=None):
    cmd('ip','netns','add',ns)
    cmd('ip','link','add',host,'type','veth','peer','name',iface,'netns',ns)
    cmd('ip','link','set',host,'up')
    cmd('ip','-n',ns,'link','set','lo','up')
    if mac:cmd('ip','-n',ns,'link','set',iface,'address',mac)
    cmd('ip','-n',ns,'link','set',iface,'up')
    (Path('/etc/netns')/ns).mkdir(exist_ok=True)
    (Path('/etc/netns')/ns/'resolv.conf').write_text('nameserver 10.10.10.1\n')

def ipv4(ns,iface):
    rows=json.loads(cmd('ip','-n',ns,'-4','-j','addr','show','dev',iface))
    return [a['local'] for row in rows for a in row.get('addr_info',[]) if a.get('scope')=='global']

def dhcp(ns,iface,expect=None):
    path=f'/var/lib/dhcp/dhclient.base04-{ns}-{iface}.leases'; pid=f'/run/dhclient.base04-{ns}-{iface}.pid'
    # Repeated clients release the previous process and discard addresses before a new request.
    subprocess.run(['ip','netns','exec',ns,'dhclient','-r','-pf',pid,'-lf',path,iface],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL,timeout=8)
    cmd('ip','-n',ns,'-4','addr','flush','dev',iface)
    # A fresh DHCP attempt must not fall back to a prior client-side lease.
    Path(path).unlink(missing_ok=True)
    result=subprocess.run(['timeout','25','ip','netns','exec',ns,'dhclient','-4','-1','-v','-pf',pid,'-lf',path,iface],text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
    print('DHCP',ns,iface,result.returncode,result.stdout[-600:])
    if expect is None:
        assert result.returncode!=0 and 'DHCPOFFER' not in result.stdout and not ipv4(ns,iface),(ns,iface,ipv4(ns,iface),result.stdout)
        return None
    assert result.returncode==0,(ns,iface,result.stdout)
    addresses=ipv4(ns,iface)
    assert any(a.startswith(expect) for a in addresses),(ns,iface,addresses,expect)
    return addresses[0]

def ping(ns,target):return cmd('ip','netns','exec',ns,'ping','-q','-c','2','-W','2',target)

add_client('l2a','lablan2a','n2a','02:00:00:22:01:01')
add_client('l2b','lablan2b','n2b','02:00:00:22:01:02')
add_client('trunk','labtrunk','trunk0')
add_client('access','labaccess','access0')
for vid in (20,30,40):
    cmd('ip','-n','trunk','link','add','link','trunk0','name',f't{vid}','type','vlan','id',str(vid))
    cmd('ip','-n','trunk','link','set',f't{vid}','up')
cfg=config()
lan2={'name':'lan2','bridge_name':'br_lan2','members':['lablan2a','lablan2b'],'cidr':'10.20.20.1/24','dhcp_enabled':True,'dhcp_start':'10.20.20.100','dhcp_end':'10.20.20.199','dhcp_lease_time':'2m','static_leases':[{'mac':'02:00:00:22:01:01','ip':'10.20.20.51','hostname':'base04-fixed'}]}
lan3={'name':'lan3','bridge_name':'br_lan3','members':[],'cidr':'10.30.30.1/24','dhcp_enabled':True,'dhcp_start':'10.30.30.100','dhcp_end':'10.30.30.199','dhcp_lease_time':'2m'}
cfg['lans'].extend([lan2,lan3])
cfg['vlans']=[{'parent_iface':'labtrunk','vid':20,'mode':'trunk','lan_name':'lan2'},{'parent_iface':'labtrunk','vid':30,'mode':'trunk','lan_name':'lan3'},{'parent_iface':'labaccess','vid':20,'mode':'access','lan_name':'lan2'}]
cfg['security']['cross_lan_isolated']=True
update(cfg,'base04-lan-vlan')
assert dhcp('l2a','n2a','10.20.20.51')=='10.20.20.51'
b=dhcp('l2b','n2b','10.20.20.')
def lease_expiry(address):
    return next(int(row.split()[0]) for row in Path('/var/lib/misc/dnsmasq.leases').read_text().splitlines() if row.split()[2]==address)
initial_expiry=lease_expiry(b)
print(ping('l2a',b))
t20=dhcp('trunk','t20','10.20.20.')
t30=dhcp('trunk','t30','10.30.30.')
access=dhcp('access','access0','10.20.20.')
print(ping('access',b));print(ping('access',t20))
print('BRIDGE_ACCESS_TRUNK_DHCP=PASS')
dhcp('trunk','t40',None)
try:ping('l2a',t30)
except subprocess.CalledProcessError:pass
else:raise AssertionError('cross-LAN traffic was unexpectedly forwarded')
print('VLAN_AND_CROSS_LAN_ISOLATION=PASS')
cmd('ip','-n','access','link','add','link','access0','name','bad20','type','vlan','id','20')
cmd('ip','-n','access','link','set','bad20','up')
dhcp('access','bad20',None)
print('ACCESS_TAGGED_REJECT=PASS')
cfg=config();cfg['vlans'].append({'parent_iface':'labtrunk','vid':40,'mode':'access','lan_name':'lan2'});update(cfg,'base04-hybrid')
assert dhcp('trunk','trunk0','10.20.20.')
assert dhcp('trunk','t30','10.30.30.')
dhcp('trunk','t40',None)
print('HYBRID_NATIVE_TAGGED_ISOLATION=PASS')
wait_for(lambda:lease_expiry(b)>initial_expiry,90)
assert b in ipv4('l2b','n2b')
print('DYNAMIC_LEASE_T1_RENEWAL=PASS')
cmd('ip','link','set','lablan2a','down');time.sleep(2);cmd('ip','link','set','lablan2a','up')
assert dhcp('l2a','n2a','10.20.20.51')=='10.20.20.51'
cmd('systemctl','restart','systemd-networkd.service')
assert dhcp('l2a','n2a','10.20.20.51')=='10.20.20.51'
assert dhcp('trunk','t30','10.30.30.')
old=cmd('systemctl','show','-p','MainPID','--value','nexvia-dnsmasq.service').strip()
cmd('systemctl','kill','-s','KILL','nexvia-dnsmasq.service')
wait_for(lambda:cmd('systemctl','is-active','nexvia-dnsmasq.service').strip()=='active' and cmd('systemctl','show','-p','MainPID','--value','nexvia-dnsmasq.service').strip()!=old)
assert dhcp('l2a','n2a','10.20.20.51')=='10.20.20.51'
assert dhcp('access','access0','10.20.20.')
print('DHCP_LINK_NETWORKD_DNSMASQ_RECOVERY=PASS')
cfg=config();cfg['lans'][2]['dhcp_enabled']=False;update(cfg,'base04-dhcp-disable');dhcp('trunk','t30',None);assert dhcp('l2a','n2a','10.20.20.51')=='10.20.20.51'
cfg=config();cfg['lans'][2]['dhcp_enabled']=True;update(cfg,'base04-dhcp-reenable');assert dhcp('trunk','t30','10.30.30.')
print('PER_LAN_DHCP_ENABLE_DISABLE=PASS')
mac=json.loads(cmd('ip','-n','trunk','-j','link','show','dev','t30'))[0]['address']
cfg=config();cfg['lans'][2]['dhcp_mac_deny']=[mac];update(cfg,'base04-per-lan-deny')
dhcp('trunk','t30',None);assert dhcp('trunk','t20','10.20.20.')
cfg=config();cfg['lans'][2]['dhcp_mac_deny']=[];update(cfg,'base04-per-lan-allow');assert dhcp('trunk','t30','10.30.30.')
print('PER_LAN_MAC_DENY=PASS')
cfg=config();cfg['lans'][1]['extra_cidrs']=['10.21.21.1/24'];cfg['lans'][1]['dhcp_start']='10.21.21.100';cfg['lans'][1]['dhcp_end']='10.21.21.110';cfg['lans'][1]['static_leases']=[];cfg['lans'][1]['dhcp_exclusions']=[f'10.21.21.{i}' for i in range(100,110)];update(cfg,'base04-extra-pool')
assert dhcp('access','access0','10.21.21.110')=='10.21.21.110'
route=cmd('ip','-n','access','-4','route','show','default'); assert 'via 10.21.21.1' in route,route
print('EXTRA_SUBNET_DHCP_GATEWAY=PASS')
cfg=config();cfg['vlans']=[v for v in cfg['vlans'] if not (v['parent_iface']=='labtrunk' and v['vid']==30)];update(cfg,'base04-remove-vlan')
dhcp('trunk','t30',None)
assert not Path('/sys/class/net/labtrunk.30').exists(), 'removed VLAN still exists in kernel'
print('STALE_VLAN_REMOVAL=PASS')
print('BASE04_LAN_SMOKE=PASS')
