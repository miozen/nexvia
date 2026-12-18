"""Independent native firewall, NAT, object and first-level policy probe."""
import json, os, socket, subprocess, time
from pathlib import Path
assert os.geteuid()==0 and socket.gethostname().startswith('nexvia-base05-')
def cmd(*args): return subprocess.check_output(args,text=True,stderr=subprocess.STDOUT)
def ipc(action,payload=None,op=''):
    with socket.socket(socket.AF_UNIX) as sock:
        sock.settimeout(45);sock.connect('/run/nexvia/ctl.sock')
        sock.sendall((json.dumps({'action':action,'payload':payload or {},'op_id':op})+'\n').encode());result=json.load(sock.makefile())
    assert result.get('ok'),(action,result);return result['data']
def config(): return ipc('get_base_config')['config']
def update(cfg,op): print('COMMIT',op,ipc('commit_base_config',{'expected_version':cfg['version'],'config':cfg},op)['version'])
def wait_for(f,sec=35):
    deadline=time.monotonic()+sec;last=None
    while time.monotonic()<deadline:
        try:
            r=f()
            if r:return r
        except (subprocess.SubprocessError,AssertionError,OSError) as e:last=str(e)
        time.sleep(1)
    raise AssertionError(('deadline',last))
def http(ns,address,port,source=None):
    return cmd('ip','netns','exec',ns,'curl','-fsS','--max-time','3',*(['--interface',source] if source else []),f'http://{address}:{port}/')
def refused(fn):
    try:fn()
    except subprocess.CalledProcessError:return
    raise AssertionError('unexpected permitted connection')
cmd('ip','netns','add','lansrv');cmd('ip','link','add','labsrvfix','type','veth','peer','name','srv0','netns','lansrv');cmd('ip','link','set','labsrvfix','up');cmd('ip','-n','lansrv','link','set','srv0','up');cmd('ip','-n','lansrv','link','set','lo','up');cmd('ip','-n','lansrv','addr','add','10.10.10.50/24','dev','srv0');cmd('ip','-n','lansrv','route','add','default','via','10.10.10.1')
server=Path('/var/tmp/base05-server');server.mkdir();(server/'index.html').write_text('LAN-SERVER\n')
subprocess.Popen(['ip','netns','exec','lansrv','python3','-u','-m','http.server','18082','--bind','10.10.10.50','--directory',str(server)],stdout=open('/var/tmp/base05-lansrv.log','w'),stderr=subprocess.STDOUT)
cfg=config();cfg['lans'][0]['members'].append('labsrvfix');cfg['wans'][0].update(mode='static',static_cidr='10.90.0.30/24',gateway='10.90.0.1',enable_ipv6_pd=False);trial=ipc('begin_trial',{'trial_id':'base05-static-lan','expected_entry':'10.10.10.1','timeout_seconds':120,'expected_version':cfg['version'],'config':cfg},'base05-trial')
cmd('ip','netns','exec','baseclient','curl','-kfsS','--max-time','5','https://10.10.10.1/api/v1/health')
ipc('confirm_trial',{'trial_id':'base05-static-lan','auth_entry':'10.10.10.1','authenticated':True,'candidate_sha256':trial['candidate_sha256'],'expected_version':cfg['version']},'base05-confirm')
wait_for(lambda:'10.90.0.30/24' in cmd('ip','-4','addr','show','dev','labwanfix'))
cmd('ip','-n','basewan','route','replace','10.10.10.0/24','via','10.90.0.30','dev','wansrv')
for a in ('10.10.10.51','10.10.10.52'):cmd('ip','-n','baseclient','addr','add',a+'/24','dev','client0')
assert wait_for(lambda:http('baseclient','10.90.0.1',18080))
assert '10.90.0.30 - -' in cmd('cat','/var/tmp/base03-wan-http.log')
print('AUTO_NAT=PASS')
cfg=config();cfg['objects']['ip_groups']={'vip':['10.10.10.51/32'],'empty':[]};cfg['security']['acl_rules']=[{'name':'empty','src_group':'empty','action':'drop'},{'name':'allow-vip','src_group':'vip','dst_cidr':'10.90.0.1/32','proto':'tcp','dst_port':18080,'action':'accept'},{'name':'deny-lan','src_cidr':'10.10.10.0/24','dst_cidr':'10.90.0.1/32','proto':'tcp','dst_port':18080,'action':'drop'}];update(cfg,'base05-acl-order')
assert http('baseclient','10.90.0.1',18080,'10.10.10.51');refused(lambda:http('baseclient','10.90.0.1',18080,'10.10.10.52'))
cfg=config();cfg['security']['acl_rules']=[];cfg['security']['nat_rules']=[{'name':'exempt','src_cidr':'10.10.10.52/32','out_wan':'wan1','action':'exempt'}];update(cfg,'base05-nat-exempt')
assert http('baseclient','10.90.0.1',18080,'10.10.10.52');assert '10.10.10.52 - -' in cmd('cat','/var/tmp/base03-wan-http.log');print('ACL_ORDER_EMPTY_GROUP_NAT_EXEMPT=PASS')
refused(lambda:http('basewan','10.10.10.50',18082))
cfg=config();cfg['security']['port_forwards']=[{'name':'web','wan_name':'wan1','proto':'tcp','ext_port':18443,'int_ip':'10.10.10.50','int_port':18082,'hairpin_nat':True}];update(cfg,'base05-dnat')
wait_for(lambda:http('basewan','10.90.0.30',18443).strip()=='LAN-SERVER');wait_for(lambda:http('baseclient','10.90.0.30',18443).strip()=='LAN-SERVER');assert '10.10.10.1 - -' in cmd('cat','/var/tmp/base05-lansrv.log');print('PORT_FORWARD_HAIRPIN=PASS')
refused(lambda:http('basewan','10.10.10.50',18082));print('DIRECT_WAN_TO_INTERNAL_NOT_DNAT_REJECT=PASS')
cfg=config();cfg['wans'][0]['mode']='dhcp';cfg['wans'][0]['static_cidr']='';cfg['wans'][0]['gateway']='';update(cfg,'base05-dynamic-hairpin')
wanip=wait_for(lambda:next((a['local'] for l in json.loads(cmd('ip','-4','-j','addr','show','dev','labwanfix')) for a in l['addr_info'] if a['local'].startswith('10.90.0.1')),None));wait_for(lambda:http('baseclient',wanip,18443).strip()=='LAN-SERVER');refused(lambda:http('baseclient','10.10.10.1',18443));print('DYNAMIC_WAN_HAIRPIN_NOT_MANAGEMENT=PASS')
meta=ipc('iplist_import',{'raw':'198.18.1.0/24\n2001:db8:1::/48\n','source':'manual','outbound':'direct_wan'})['meta'];old=meta['version_id'];assert '198.18.1.0/24' in cmd('nft','list','set','inet','nexvia_base','cn_ip_v4');assert '2001:db8:1::/48' in cmd('nft','list','set','inet','nexvia_base','cn_ip_v6')
try:ipc('iplist_import',{'raw':'0.0.0.0/0\n','source':'manual','outbound':'direct_wan'})
except AssertionError:pass
else:raise AssertionError('forbidden default route import succeeded')
assert '198.18.1.0/24' in cmd('nft','list','set','inet','nexvia_base','cn_ip_v4');ipc('iplist_import',{'raw':'198.18.2.0/24\n','source':'manual','outbound':'direct_wan'});ipc('iplist_rollback',{'version_id':old});assert '198.18.1.0/24' in cmd('nft','list','set','inet','nexvia_base','cn_ip_v4');print('OBJ08_ACTUAL_KERNEL_IMPORT_ROLLBACK=PASS')
# Both destinations are on the isolated provider. The CN range was restored above.
for address in ('198.18.1.1', '198.18.2.1'):
    cmd('ip', '-n', 'basewan', 'addr', 'add', address+'/32', 'dev', 'lo')
subprocess.Popen(['ip','netns','exec','basewan','python3','-u','-m','http.server','18083','--bind','0.0.0.0','--directory',str(server)],stdout=open('/var/tmp/base05-fallback.log','w'),stderr=subprocess.STDOUT)
cfg=config()
cfg['policy']['enable_level1_cn_v4']=True
cfg['policy']['custom_paths']=[{'name':'explicit-proxy','dst_cidr':'198.18.2.1/32','action':'proxy_tun','enabled':True}]
update(cfg,'base05-no-proxy-fallback')
# Neither the optional proxy nor a proxy handoff interface is installed.
assert 'px_in' not in cmd('ip','-br','link')
for address in ('198.18.1.1', '198.18.2.1'):
    assert wait_for(lambda:http('baseclient',address,18083).strip()=='LAN-SERVER')
assert wanip+' - -' in cmd('cat','/var/tmp/base05-fallback.log')
print('LEVEL1_NO_PROXY_DIRECT_FALLBACK=PASS')
print('BASE05_POLICY_SMOKE=PASS')
