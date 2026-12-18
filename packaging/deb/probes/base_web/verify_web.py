"""Actual HTTPS and privilege probe in an isolated initialized Debian router."""
import hashlib, http.client, json, os, secrets, socket, ssl, subprocess
from pathlib import Path
assert os.geteuid()==0 and socket.gethostname().startswith('nexvia-base07-')
password=os.environ.pop('NEXVIA_TEST_PASSWORD')
cert=next(Path('/var/lib/nexvia-api').rglob('server.crt'))
context=ssl.create_default_context(cafile=str(cert))
# The fixture pins the locally generated certificate; normal verification of its name remains enabled.
class Client:
    def __init__(self):self.cookie='';self.csrf=''
    def req(self,method,path,payload=None,expected=200,csrf=True,headers=None):
        conn=http.client.HTTPSConnection('10.10.10.1',443,context=context,timeout=25)
        h={'Content-Type':'application/json'}
        if self.cookie:h['Cookie']=self.cookie
        if csrf and self.csrf:h['X-CSRF-Token']=self.csrf
        h.update(headers or {})
        conn.request(method,path,body=json.dumps(payload).encode() if payload is not None else None,headers=h)
        r=conn.getresponse();raw=r.read();cookie=r.getheader('Set-Cookie');status=r.status;conn.close()
        assert status==expected,(method,path,status,expected)
        if cookie and 'nexvia_sid=' in cookie:
            self.cookie=cookie.split(';',1)[0]
            assert all(x in cookie.lower() for x in ('httponly','secure','samesite=strict')), 'cookie flags missing'
        if r.getheader('Content-Type','').startswith('application/json'):
            return json.loads(raw)
        return raw
    def login(self,name,pw,expected=200,code=''):
        data=self.req('POST','/api/v1/auth/login',{'username':name,'password':pw,'totp_code':code},expected)
        if expected==200:self.csrf=data['csrf_token']
        return data
anonymous=Client()
assert b'NexVia' in anonymous.req('GET','/')
anonymous.req('GET','/api/v1/config/base',expected=401,headers={'X-Forwarded-User':'labadmin','X-Auth-User':'labadmin'})
admin=Client();admin.login('labadmin',password)
assert admin.req('GET','/api/v1/auth/me')['role']=='superadmin'
operator_pw=secrets.token_hex(18);readonly_pw=secrets.token_hex(18)
admin.req('POST','/api/v1/users',{'username':'operatorlab','password':operator_pw,'role':'operator'},expected=403,csrf=False)
admin.req('POST','/api/v1/users',{'username':'operatorlab','password':operator_pw,'role':'operator'},expected=201)
admin.req('POST','/api/v1/users',{'username':'readonlylab','password':readonly_pw,'role':'readonly'},expected=201)
operator=Client();operator.login('operatorlab',operator_pw)
readonly=Client();readonly.login('readonlylab',readonly_pw)
cfg=readonly.req('GET','/api/v1/config/base')['config']
readonly.req('POST','/api/v1/config/base',{'config':cfg,'expected_version':cfg['version']},expected=403)
operator.req('POST','/api/v1/users',{'username':'unauthorized','password':operator_pw,'role':'superadmin'},expected=403)
operator.req('POST','/api/v1/users/disable',{'username':'labadmin','disabled':True},expected=403)
admin.req('POST','/api/v1/users/disable',{'username':'labadmin','disabled':True},expected=409)
# A configured-but-inactive PPPoE credential allows actual config round-trip without replacing the test WAN.
secret=secrets.token_hex(24)
cfg=admin.req('GET','/api/v1/config/base')['config'];cfg['wans'][0]['pppoe_pass']=secret
admin.req('POST','/api/v1/config/base',{'expected_version':cfg['version'],'config':cfg},headers={'Idempotency-Key':'base07-store-fixture-secret'})
for client in (admin,operator,readonly):
    read=client.req('GET','/api/v1/config/base')['config']
    assert read['wans'][0]['pppoe_pass']=='***REDACTED***' and secret not in json.dumps(read)
    sessions=client.req('GET','/api/v1/auth/sessions')['sessions']
    assert all(not session.get('csrf_token') for session in sessions), 'session list exposed CSRF credentials'
cfg=operator.req('GET','/api/v1/config/base')['config'];cfg['dns']['local_records']=[{'name':'webtest.home.arpa','type':'A','value':'10.10.10.1'}]
operator.req('POST','/api/v1/config/base',{'expected_version':cfg['version'],'config':cfg},headers={'Idempotency-Key':'base07-operator-safe-change'})
cfg=operator.req('GET','/api/v1/config/base')['config'];cfg['security']['wan_default_drop']=False
operator.req('POST','/api/v1/config/base',{'expected_version':cfg['version'],'config':cfg},expected=403,headers={'Idempotency-Key':'base07-operator-forbidden-change'})
admin.req('POST','/api/v1/users',{'username':'labadmin','password':operator_pw,'role':'readonly'},expected=400)
admin.req('POST','/api/v1/users',{'username':'secondadmin','password':secrets.token_hex(18),'role':'superadmin'},expected=201)
admin.req('POST','/api/v1/users/disable',{'username':'secondadmin','disabled':True})
admin.req('DELETE','/api/v1/users/labadmin',expected=409)
admin.req('DELETE','/api/v1/users/secondadmin')
print('HTTPS_CSRF_ROLE_LAST_ADMIN_SECRET_PROJECTION=PASS')
# User lifecycle changes must revoke all related sessions, surviving API restart.
other=Client();other.login('readonlylab',readonly_pw)
other_ref=next(item['reference'] for item in admin.req('GET','/api/v1/auth/sessions')['sessions'] if item['username']=='readonlylab' and item['reference']==hashlib.sha256(other.cookie.split('=',1)[1].encode()).hexdigest())
operator.req('POST','/api/v1/auth/sessions/revoke',{'reference':other_ref},expected=403)
admin.req('POST','/api/v1/auth/sessions/revoke',{'reference':other_ref})
other.req('GET','/api/v1/auth/me',expected=401)
other=Client();other.login('readonlylab',readonly_pw)
newpw=secrets.token_hex(18)
readonly.req('POST','/api/v1/users/password',{'current_password':readonly_pw,'new_password':newpw})
for c in (readonly,other):c.req('GET','/api/v1/auth/me',expected=401)
readonly=Client();readonly.login('readonlylab',newpw)
admin.req('POST','/api/v1/users/disable',{'username':'readonlylab','disabled':True})
readonly.req('GET','/api/v1/auth/me',expected=401)
admin.req('POST','/api/v1/users/disable',{'username':'readonlylab','disabled':False})
readonly=Client();readonly.login('readonlylab',newpw)
readonly.req('POST','/api/v1/auth/logout',{})
readonly.req('GET','/api/v1/auth/me',expected=401)
print('PASSWORD_DISABLE_LOGOUT_REVOCATION=PASS')
# Enrollment must be confirmed before enabling the second factor, then login must enforce it.
enroll=operator.req('POST','/api/v1/auth/totp/setup',{'current_password':operator_pw})
assert len(enroll['recovery_codes'])>=2
import base64,hmac,time,hashlib,struct
secret=enroll['secret'];key=base64.b32decode(secret+'='*((8-len(secret)%8)%8))
def code():
    digest=hmac.new(key,struct.pack('>Q',int(time.time())//30),hashlib.sha1).digest();offset=digest[-1]&15
    return str((struct.unpack('>I',digest[offset:offset+4])[0]&0x7fffffff)%1000000).zfill(6)
assert not next(user['totp_enabled'] for user in admin.req('GET','/api/v1/users')['users'] if user['username']=='operatorlab')
operator.req('POST','/api/v1/auth/totp/verify',{'code':code()})
operator.req('GET','/api/v1/auth/me',expected=401)
assert next(user['totp_enabled'] for user in admin.req('GET','/api/v1/users')['users'] if user['username']=='operatorlab')
no_factor=Client();no_factor.login('operatorlab',operator_pw,expected=401)
with_factor=Client();with_factor.login('operatorlab',operator_pw,code=code())
recovery=Client();recovery.login('operatorlab',operator_pw,code=enroll['recovery_codes'][0])
Client().login('operatorlab',operator_pw,expected=401,code=enroll['recovery_codes'][0])
subprocess.check_call(['systemctl','restart','nexvia-api'])
for _ in range(20):
    try:
        if admin.req('GET','/api/v1/auth/me')['role']=='superadmin':break
    except (OSError,http.client.HTTPException):time.sleep(1)
else:raise AssertionError('API restart did not preserve active session')
assert with_factor.req('GET','/api/v1/auth/me')['role']=='operator'
Client().login('operatorlab',operator_pw,expected=401,code=enroll['recovery_codes'][0])
Client().login('operatorlab',operator_pw,code=enroll['recovery_codes'][1])
import sqlite3, stat
with sqlite3.connect('/var/lib/nexvia-api/auth.db') as db:
    stored=db.execute('SELECT recovery_codes_json FROM users WHERE username=?',('operatorlab',)).fetchone()[0]
assert all(code not in stored for code in enroll['recovery_codes'])
assert stat.S_IMODE(Path('/var/lib/nexvia-api/auth.db').stat().st_mode)==0o600
print('TOTP_LOGIN_AND_SINGLE_USE_RECOVERY=PASS')
print('BASE07_WEB_SMOKE=PASS')
