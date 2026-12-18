"""Isolated DNS upstream and diagnostic probe using native dnsmasq servers."""
import json, os, socket, subprocess, time
from pathlib import Path
assert os.geteuid()==0 and socket.gethostname().startswith('nexvia-base06-')
def cmd(*args):
    return subprocess.check_output(args,text=True,stderr=subprocess.STDOUT)
def ipc(action,payload=None,op=''):
    with socket.socket(socket.AF_UNIX) as sock:
        sock.settimeout(50)
        sock.connect('/run/nexvia/ctl.sock')
        sock.sendall((json.dumps({'action':action,'payload':payload or {},'op_id':op})+'\n').encode())
        result=json.load(sock.makefile())
        assert result.get('ok'),(action,result)
        return result['data']
def config():return ipc('get_base_config')['config']
def update(cfg,op):
    print('COMMIT',op,ipc('commit_base_config',{'expected_version':cfg['version'],'config':cfg},op)['version'])
def upstream(port,address):
    return subprocess.Popen(['ip','netns','exec','basewan','dnsmasq','--conf-file=/dev/null','--no-daemon','--no-resolv','--no-hosts','--bind-interfaces','--listen-address=10.90.0.1',f'--port={port}',f'--address=/labtest.nexvia-probe.net/{address}','--local=/labtest.nexvia-probe.net/','--address=/rebind.nexvia-probe.net/127.0.0.1','--local=/rebind.nexvia-probe.net/',f'--address=/cloudflare.com/{address}','--log-queries'],stdout=open(f'/var/tmp/base06-{port}.log','a'),stderr=subprocess.STDOUT)
seq=0
def query(label,typ='A'):
    return cmd('ip','netns','exec','baseclient','dig','+time=2','+tries=1','+short','@10.10.10.1',label,typ).strip()
def fresh():
    global seq
    seq+=1
    return query(f'q{seq}.labtest.nexvia-probe.net')
def await_answer(address,seconds=45):
    end=time.monotonic()+seconds
    diagnostics=[]
    while time.monotonic()<end:
        try:
            a=fresh()
            diagnostics.append(a)
            if a==address:return
        except subprocess.CalledProcessError as e:diagnostics.append(e.output)
        time.sleep(1)
    raise AssertionError((address,diagnostics))
primary=upstream(1053,'8.8.4.11')
backup=upstream(1054,'8.8.4.22')
cfg=config();cfg['dns']['no_plaintext_fallback']=False;cfg['dns']['enable_dnssec']=False
cfg['dns']['upstreams']=[{'name':'backup','address':'10.90.0.1','port':1054,'dot':False,'is_primary':False},{'name':'primary','address':'10.90.0.1','port':1053,'dot':False,'is_primary':True}]
cfg['dns']['local_records']=[{'name':'labrouter.home.arpa','type':'A','value':'10.10.10.1'},{'name':'labrouter.home.arpa','type':'AAAA','value':'2001:db8:11::1'},{'name':'labalias.home.arpa','type':'CNAME','value':'labrouter.home.arpa'}]
update(cfg,'base06-ordered-upstreams')
for port,expected in ((1053,'8.8.4.11'),(1054,'8.8.4.22')):
    answer=cmd('dig','+time=2','+tries=1','+short','@10.90.0.1','-p',str(port),'direct.labtest.nexvia-probe.net').strip()
    assert answer==expected,(port,answer,Path(f'/var/tmp/base06-{port}.log').read_text())
    print('DIRECT_UPSTREAM',port,answer)
print('ENTRY_FIRST',cmd('ip','netns','exec','baseclient','dig','+time=2','+tries=1','@10.10.10.1','entry.labtest.nexvia-probe.net'))
await_answer('8.8.4.11')
observed=[fresh() for _ in range(10)]
assert observed==['8.8.4.11']*10,observed
print('DNS_PRIMARY_ORDER=PASS')
assert not query('rebind.nexvia-probe.net')
print('DNS_EXTERNAL_LOOPBACK_REBIND_REJECT=PASS')
assert query('labrouter.home.arpa')=='10.10.10.1'
assert query('labrouter.home.arpa','AAAA')=='2001:db8:11::1'
assert 'labrouter.home.arpa.' in query('labalias.home.arpa','CNAME')
assert not query('missing.home.arpa')
assert all('home.arpa' not in Path(f'/var/tmp/base06-{p}.log').read_text() for p in (1053,1054))
print('DNS_LOCAL_DUALSTACK_NO_LEAK=PASS')
primary.terminate();primary.wait(timeout=5)
await_answer('8.8.4.22');print('DNS_PRIMARY_FAILURE_BACKUP=PASS')
primary=upstream(1053,'8.8.4.11')
await_answer('8.8.4.11');assert all(fresh()=='8.8.4.11' for _ in range(5));print('DNS_PRIMARY_RECOVERY=PASS')
ping=ipc('diag_ping',{'target':'10.90.0.1','iface':'labwanfix','count':2})
assert ping['ok'],ping
lookup=ipc('diag_dns',{'server':'10.10.10.1','domain':'labrouter.home.arpa','type':'A'})
assert lookup['status']=='OK' and lookup['answers']==['10.10.10.1'],lookup
negative=ipc('diag_dns',{'server':'10.10.10.1','domain':'missing.home.arpa','type':'A'})
assert negative['status']=='NXDOMAIN',negative
nodata=ipc('diag_dns',{'server':'10.10.10.1','domain':'labrouter.home.arpa','type':'TXT'})
assert nodata['status']=='NODATA',nodata
print('DNS_DIAGNOSTIC_RCODE=PASS')
layers={layer['layer']:layer for layer in ipc('diag_line_check')['layers']}
assert layers['gateway_reachability']['status']=='ok' and 'labwanfix' in layers['gateway_reachability']['detail'] and '10.90.0.1' in layers['gateway_reachability']['detail'], layers
assert layers['dns_resolution']['status']=='ok',layers
assert layers['ipv4_internet']['status']=='warn',layers
print('LAYERED_DIAGNOSTICS_EFFECTIVE_ROUTE_AND_DNS=PASS')
# A native Unbound TLS provider with an ephemeral CA installed only in this disposable guest.
certdir=Path('/etc/unbound/nexvia/base06-fixture');certdir.mkdir()
cmd('openssl','req','-x509','-newkey','rsa:2048','-nodes','-days','1','-subj','/CN=Base06 test CA','-keyout',str(certdir/'ca.key'),'-out',str(certdir/'ca.crt'))
cmd('openssl','req','-newkey','rsa:2048','-nodes','-subj','/CN=dot.nexvia-probe.net','-keyout',str(certdir/'server.key'),'-out',str(certdir/'server.csr'))
(certdir/'ext.cnf').write_text('subjectAltName=DNS:dot.nexvia-probe.net\nextendedKeyUsage=serverAuth\n')
cmd('openssl','x509','-req','-in',str(certdir/'server.csr'),'-CA',str(certdir/'ca.crt'),'-CAkey',str(certdir/'ca.key'),'-CAcreateserial','-out',str(certdir/'server.crt'),'-days','1','-extfile',str(certdir/'ext.cnf'))
cmd('cp',str(certdir/'ca.crt'),'/usr/local/share/ca-certificates/base06-fixture.crt');cmd('update-ca-certificates')
conf=certdir/'server.conf'
conf.write_text(f'''server:
    interface: 10.90.0.1@1853
    tls-port: 1853
    tls-service-key: "{certdir}/server.key"
    tls-service-pem: "{certdir}/server.crt"
    username: ""
    chroot: ""
    directory: "{certdir}"
    pidfile: ""
    do-daemonize: no
    module-config: "iterator"
    access-control: 10.90.0.0/24 allow
    local-zone: "." static
    local-zone: "dot.nexvia-probe.net." redirect
    local-data: "dot.nexvia-probe.net. 0 IN A 8.8.4.33"
''')
cmd('unbound-checkconf',str(conf))
def dot_start():
    return subprocess.Popen(['ip','netns','exec','basewan','unbound','-d','-c',str(conf)],stdout=open('/var/tmp/base06-dot.log','a'),stderr=subprocess.STDOUT)
dot=dot_start()
cfg=config();cfg['dns']['no_plaintext_fallback']=True
cfg['dns']['upstreams']=[{'name':'dot','address':'10.90.0.1','port':1853,'dot':True,'tls_name':'dot.nexvia-probe.net','is_primary':True},{'name':'forbidden-plain','address':'10.90.0.1','port':1054,'dot':False,'is_primary':False}]
update(cfg,'base06-strict-dot')
end=time.monotonic()+45
while time.monotonic()<end:
    try:
        if query('tls.dot.nexvia-probe.net')=='8.8.4.33':break
    except subprocess.CalledProcessError:pass
    time.sleep(1)
else:raise AssertionError('valid DoT did not respond')
print('DNS_VERIFIED_DOT=PASS')
dot.terminate();dot.wait(timeout=5);time.sleep(8)
failed=ipc('diag_dns',{'server':'10.10.10.1','domain':'no-plaintext.dot.nexvia-probe.net','type':'A'})
assert failed['status'] in ('SERVFAIL','TIMEOUT'),failed
assert 'no-plaintext.dot.nexvia-probe.net' not in Path('/var/tmp/base06-1054.log').read_text()
assert query('labrouter.home.arpa')=='10.10.10.1'
print('DNS_STRICT_NO_PLAINTEXT_LOCAL_AVAILABLE=PASS')
dot=dot_start();cfg=config();cfg['dns']['upstreams'][0]['tls_name']='wrong.nexvia-probe.net';update(cfg,'base06-invalid-certificate-name');time.sleep(8)
failed=ipc('diag_dns',{'server':'10.10.10.1','domain':'wrong-name.dot.nexvia-probe.net','type':'A'})
assert failed['status'] in ('SERVFAIL','TIMEOUT'),failed
cfg=config();cfg['dns']['upstreams'][0]['tls_name']='dot.nexvia-probe.net';update(cfg,'base06-recover-tls-name')
end=time.monotonic()+45
while time.monotonic()<end:
    try:
        if query('recovered.dot.nexvia-probe.net')=='8.8.4.33':break
    except subprocess.CalledProcessError:pass
    time.sleep(1)
else:raise AssertionError('DoT recovery failed')
print('DNS_TLS_IDENTITY_REJECT_AND_RECOVERY=PASS')
print('BASE06_DNS_SMOKE=PASS')
