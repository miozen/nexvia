"""Dedicated SSH, encrypted backups, and local recovery in a disposable KVM guest."""
import hashlib,json,os,secrets,socket,subprocess,time
from pathlib import Path
assert os.geteuid()==0 and socket.gethostname().startswith('nexvia-base08-')
initial_password=os.environ.pop('NEXVIA_TEST_PASSWORD')
def cmd(*args,env=None):
    return subprocess.check_output(args,text=True,stderr=subprocess.STDOUT,env=env)
def ipc(action,payload=None,op='',expected=True):
    with socket.socket(socket.AF_UNIX) as sock:
        sock.settimeout(90);sock.connect('/run/nexvia/ctl.sock')
        sock.sendall((json.dumps({'action':action,'payload':payload or {},'op_id':op})+'\n').encode());res=json.load(sock.makefile())
        assert res.get('ok') is expected,(action,'unexpected result');return res.get('data') if expected else res.get('error')
def config():return ipc('get_base_config')['config']
def update(cfg,op):return ipc('commit_base_config',{'expected_version':cfg['version'],'config':cfg},op)
def query(label):return cmd('ip','netns','exec','baseclient','dig','+short','+time=2','+tries=1','@10.10.10.1',label).strip()
fixture=Path('/var/tmp/base08-client');fixture.mkdir(mode=0o700)
key=fixture/'client';cmd('ssh-keygen','-q','-t','ed25519','-N','','-f',str(key));pub=key.with_suffix('.pub').read_text().strip()
known=fixture/'known';known.write_text('10.10.10.1 '+Path('/etc/ssh/ssh_host_ed25519_key.pub').read_text())
askpass=fixture/'askpass';askpass.write_text('#!/bin/sh\nprintf "%s\\n" "$BASE08_SSH_PW"\n');askpass.chmod(0o700)
def ssh(method,ns='baseclient',host='10.10.10.1',expected=True,pw=''):
    args=['ip','netns','exec',ns,'ssh','-F','/dev/null','-o','ConnectTimeout=3','-o','StrictHostKeyChecking=yes','-o',f'UserKnownHostsFile={known}','-o','IdentitiesOnly=yes','-o','NumberOfPasswordPrompts=1']
    env=os.environ.copy()
    if method=='key':args+=['-o','BatchMode=yes','-o','PreferredAuthentications=publickey','-i',str(key)]
    else:
        args+=['-o','PubkeyAuthentication=no','-o','PreferredAuthentications=password'];env.update(SSH_ASKPASS=str(askpass),SSH_ASKPASS_REQUIRE='force',DISPLAY=':0',BASE08_SSH_PW=pw)
    args += [f'nexvia-maint@{host}','id -un']
    result=subprocess.run(args,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True,timeout=12)
    assert (result.returncode==0)==expected,(method,ns,result.returncode,result.stderr)
    if expected:assert result.stdout.strip()=='nexvia-maint'
    elif ns=='basewan':assert 'Connection timed out' in result.stderr or 'Connection refused' in result.stderr,result.stderr
assert not ipc('maint_ssh_get')['enabled']
base={'enabled':True,'username':'nexvia-maint','pubkey_auth_enabled':True,'password_auth_enabled':False,'authorized_keys':[pub],'listen_lan_only':True,'sudo_enabled':False}
# A malformed declared key must never make it through preflight.
invalid=dict(base,authorized_keys=['ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAITestKey invalid'])
ipc('maint_ssh_save',invalid,expected=False)
cmd('useradd','-m','-s','/bin/bash','labforeign')
ipc('maint_ssh_save',dict(base,username='labforeign'),expected=False)
# Check newline injection before any chpasswd or account mutation.
ipc('maint_ssh_save',dict(base,new_password='long-valid-string\nroot:fake-invalid'),expected=False)
assert ipc('maint_ssh_save',base)['service_status']=='active'
ssh('key');ssh('password',expected=False,pw=secrets.token_hex(16))
wan_ip=next(a['local'] for l in json.loads(cmd('ip','-4','-j','addr','show','dev','labwanfix')) for a in l['addr_info'] if a['scope']=='global')
with known.open('a') as f:f.write(wan_ip+' '+Path('/etc/ssh/ssh_host_ed25519_key.pub').read_text())
ssh('key',ns='basewan',host=wan_ip,expected=False)
print('SSH_KEY_AUTH_WAN_REJECTION=PASS')
old_state=Path('/var/lib/nexvia/maint_ssh.json').read_bytes()
invalid_config=Path('/etc/ssh/sshd_config.d/99-base08-invalid.conf');invalid_config.write_text('NotAValidOpenSSHDirective yes\n')
try:ipc('maint_ssh_save',dict(base,new_password=secrets.token_hex(24)),expected=False)
finally:invalid_config.unlink()
assert Path('/var/lib/nexvia/maint_ssh.json').read_bytes()==old_state
ssh('key')
print('SSH_PREFLIGHT_FAILURE_PREVIOUS_AUTH_PRESERVED=PASS')
password=secrets.token_hex(24)
password_cfg=dict(base,pubkey_auth_enabled=False,password_auth_enabled=True,new_password=password)
assert ipc('maint_ssh_save',password_cfg)['password_set']
ssh('password',pw=password);ssh('key',expected=False)
assert password not in Path('/var/lib/nexvia/maint_ssh.json').read_text()
print('SSH_PASSWORD_AUTH_INDEPENDENT=PASS')
assert not ipc('maint_ssh_save',dict(base,enabled=False))['enabled']
ssh('key',expected=False);assert pub in Path('/etc/ssh/sshd_config.d/nexvia-maint.keys').read_text()
print('SSH_DISABLE_NO_LISTENER_KEYS_PRESERVED=PASS')
# Actual committed configuration, encrypted backup, mutation, and restoration.
passphrase=secrets.token_hex(24);cfg=config();cfg['dns']['local_records']=[{'name':'before.home.arpa','type':'A','value':'10.10.10.1'}];update(cfg,'base08-before-backup')
assert query('before.home.arpa')=='10.10.10.1'
backup=ipc('backup_create',{'passphrase':passphrase});path=Path(backup['path'])
assert hashlib.sha256(path.read_bytes()).hexdigest()==backup['sha256'] and path.stat().st_mode&0o777==0o600
assert ipc('backup_verify',{'name':backup['name'],'passphrase':passphrase})['verified']
ipc('backup_verify',{'name':backup['name'],'passphrase':'wrong-passphrase'},expected=False)
assert any(item['name']==backup['name'] for item in ipc('backup_list')['backups'])
cfg=config();cfg['dns']['local_records']=[{'name':'after.home.arpa','type':'A','value':'10.10.10.1'}];update(cfg,'base08-after-backup')
assert query('after.home.arpa')=='10.10.10.1' and not query('before.home.arpa')
assert ipc('backup_restore',{'name':backup['name'],'passphrase':passphrase},'base08-restore')['restored']
assert query('before.home.arpa')=='10.10.10.1' and not query('after.home.arpa')
print('ENCRYPTED_BACKUP_REAL_RESTORE=PASS')
# Tamper only a duplicate encrypted archive; current data plane must remain working.
corrupt=path.with_name('base08-corrupt.age');content=bytearray(path.read_bytes());content[-1]^=1;corrupt.write_bytes(content);corrupt.chmod(0o600)
ipc('backup_restore',{'name':corrupt.name,'passphrase':passphrase},'base08-corrupt',expected=False)
assert query('before.home.arpa')=='10.10.10.1'
print('BACKUP_CORRUPTION_REJECT_NO_RUNTIME_CHANGE=PASS')
# A backup that changes management security scope requires explicit local recovery.
def trial_security(enabled,op):
    cfg=config();cfg['security']['cross_lan_isolated']=enabled
    tr=ipc('begin_trial',{'trial_id':op,'expected_entry':'10.10.10.1','timeout_seconds':120,'expected_version':cfg['version'],'config':cfg},op)
    cmd('ip','netns','exec','baseclient','curl','-kfsS','--max-time','5','https://10.10.10.1/api/v1/health')
    ipc('confirm_trial',{'trial_id':op,'auth_entry':'10.10.10.1','authenticated':True,'candidate_sha256':tr['candidate_sha256'],'expected_version':cfg['version']},op+'-confirm')
trial_security(False,'base08-security-open')
high=ipc('backup_create',{'passphrase':passphrase})
trial_security(True,'base08-security-isolated')
ipc('backup_restore',{'name':high['name'],'passphrase':passphrase},'base08-high-web',expected=False)
assert config()['security']['cross_lan_isolated']
# A Web/API process runs as nexvia, and cannot request the root-only override.
request=json.dumps({'action':'backup_restore','payload':{'name':high['name'],'passphrase':passphrase,'local_recovery':True},'op_id':'base08-unprivileged-local'})+'\n'
response=subprocess.check_output(['runuser','-u','nexvia','--','python3','-c','import socket,sys; s=socket.socket(socket.AF_UNIX); s.connect("/run/nexvia/ctl.sock"); s.sendall(sys.stdin.buffer.read()); print(s.makefile().readline())'],input=request,text=True)
assert not json.loads(response)['ok']
assert config()['security']['cross_lan_isolated']
secret_file=fixture/'backup-pass';secret_file.write_text(passphrase);secret_file.chmod(0o600)
cmd('nexvia-rescue','-mode','restore-backup','-execute','-backup-file',high['name'],'-passphrase-file',str(secret_file))
assert not config()['security']['cross_lan_isolated']
trial_security(True,'base08-final-safe')
print('BACKUP_HIGH_RISK_LOCAL_ONLY=PASS')
# Simulate a lost rendered DNS config and recover the committed configuration locally.
cmd('systemctl','stop','nexvia-ctl')
dns_conf=Path('/etc/dnsmasq.d/nexvia.conf');dns_conf.write_text('\n'.join(line for line in dns_conf.read_text().splitlines() if 'before.home.arpa' not in line)+'\n')
cmd('systemctl','restart','nexvia-dnsmasq')
assert not query('before.home.arpa')
cmd('nexvia-rescue','-mode','emergency-restore','-apply-system')
assert query('before.home.arpa')=='10.10.10.1'
cmd('systemctl','start','nexvia-ctl','nexvia-api')
print('LOCAL_RESCUE_REAL_RUNTIME_RECOVERY=PASS')
# Local account recovery must require explicit root and an inactive API, then revoke all old sessions.
cert=Path('/var/lib/nexvia-api/tls/server.crt');cookies=fixture/'web-cookie';request=fixture/'web-login.json';request.chmod(0o600) if request.exists() else request.touch(mode=0o600)
def web_request(path,method='GET',password=None):
    args=['ip','netns','exec','baseclient','curl','--silent','--show-error','--max-time','10','--cacert',str(cert),'-o','/dev/null','-w','%{http_code}','-b',str(cookies),'-c',str(cookies),'-X',method]
    if password is not None:
        request.write_text(json.dumps({'username':'labadmin','password':password}));args+=['-H','Content-Type: application/json','--data-binary','@'+str(request)]
    return cmd(*args,'https://10.10.10.1'+path).strip()
def await_web():
    deadline=time.monotonic()+35
    while time.monotonic()<deadline:
        try:
            if web_request('/api/v1/health')=='200':return
        except subprocess.CalledProcessError:pass
        time.sleep(1)
    raise AssertionError(('API not ready',cmd('systemctl','status','nexvia-api','--no-pager'),cmd('journalctl','-u','nexvia-api','-n','25','--no-pager')))
await_web()
assert web_request('/api/v1/auth/login','POST',initial_password)=='200'
new_password=secrets.token_hex(24);secret_file.write_text(new_password)
cmd('systemctl','stop','nexvia-api')
cmd('nexvia-rescue','-mode','reset-web-account','-execute','-username','labadmin','-passphrase-file',str(secret_file))
cmd('systemctl','start','nexvia-api');await_web()
assert web_request('/api/v1/auth/me')=='401'
assert web_request('/api/v1/auth/login','POST',initial_password)=='401'
assert web_request('/api/v1/auth/login','POST',new_password)=='200'
print('LOCAL_WEB_ACCOUNT_RESET_REVOKES_SESSIONS=PASS')
print('BASE08_MAINT_SMOKE=PASS')
