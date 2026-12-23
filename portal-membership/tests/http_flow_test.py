"""Exercise real HTTP sessions/CSRF/email links and activation without sending mail."""
import hashlib, http.cookiejar, json, os, re, shutil, subprocess, sys, time, urllib.request, urllib.parse, urllib.error, sqlite3
from pathlib import Path
base='http://127.0.0.1:8379'
private=Path(sys.argv[1])
jar=http.cookiejar.CookieJar();opener=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar))
checks=0
# The web server of the machine writes this header; the PHP service never reads it.
seen_as={'X-Forwarded-For':'8.8.8.8'}
def key_encrypted(change=''):
 '''The licence's saved key, after an optional change; from SQLite, or with MEMBERSHIP_PSQL from PostgreSQL.'''
 statement=change or "SELECT coalesce(key_encrypted,'') FROM licenses WHERE id='"+license_id+"'"
 if os.environ.get('MEMBERSHIP_PSQL'):
  return subprocess.run(['psql','-XAtq','-v','ON_ERROR_STOP=1','-c',statement],check=True,capture_output=True,text=True).stdout.strip()
 with sqlite3.connect(private/'members.sqlite') as db:
  row=db.execute(statement).fetchone()
  return row[0] if row else ''
def check(value,label):
 global checks
 assert value,label
 checks+=1
def request(action='home',data=None,origin=None):
 headers=dict(seen_as)
 if origin:headers['Origin']=origin
 req=urllib.request.Request(base+'/account/?action='+action,data=None if data is None else urllib.parse.urlencode(data).encode(),headers=headers)
 try:
  with opener.open(req,timeout=20) as r:return r.status,r.read().decode(),r.headers
 except urllib.error.HTTPError as e:return e.code,e.read().decode(),e.headers
def checked(body):
 '''The answer to the Go service's sign-up check, from its own script where there is a node; nothing for the PHP page.'''
 found=re.search(r'data-ticket="([^"]+)".*?data-parts="(\d+)" data-bits="(\d+)" data-least="(\d+)"',body)
 if not found:return {}
 ticket,parts,bits,least=found[1],int(found[2]),int(found[3]),int(found[4]);nonce=ticket.split('.')[0];opened=time.time()
 if shutil.which('node'):
  run='globalThis.self={postMessage:a=>console.log(a)};require("vm").runInThisContext(require("fs").readFileSync(0,"utf8"));self.onmessage({data:%s})'%json.dumps({'nonce':nonce,'parts':parts,'bits':bits})
  work=subprocess.run(['node','-e',run],input=request('check.js')[1],check=True,capture_output=True,text=True,timeout=60).stdout.strip()
 else:
  work=','.join(next(str(n) for n in range(1<<62) if int.from_bytes(hashlib.sha256(f'{nonce}:{i}:{n}'.encode()).digest()[:4],'big')>>(32-bits)==0) for i in range(parts))
 time.sleep(max(0,least/1000+.1-(time.time()-opened)))
 return {'ticket':ticket,'work':work}
def csrf(body):return re.search(r'name="csrf" value="([a-f0-9]{64})"',body)[1]
def latest(purpose,email):
 for _ in range(100): # the Go service mails a moment after its answer
  messages=[json.loads(p.read_text() or '{}') for p in sorted((private/'mail').glob('*.json'),key=lambda p:p.stat().st_mtime_ns)]
  found=[m['token'] for m in messages if m and m['purpose']==purpose and m['email']==email]
  if found:return found[-1]
  time.sleep(0.05)
 raise AssertionError('no '+purpose+' mail')
status,body,headers=request('register')
check(status==200 and '<form' in body,'register page')
check('no-store' in headers.get('Cache-Control',''),'no cache')
check("form-action 'self'" in headers.get('Content-Security-Policy',''),'forms allowed only same origin')
email='http-test@example.com';password='example-membership-password-123'
_,bad,_=request('register',{'email':email,'terms':'yes','csrf':'wrong'})
check('Oturumunuz yenilendi' in bad,'CSRF rejects')
check(not list((private/'mail').glob('*.json')),'CSRF does not send mail')
_,bad,_=request('register',{'email':email,'terms':'yes','csrf':csrf(bad)},'https://attacker.example')
check('İstek tamamlanamadı' in bad,'cross-origin rejected')
_,body,_=request('register',{'email':email,'terms':'yes','csrf':csrf(bad),**checked(bad)})
check('e-posta gönderildi' in body or 'e-posta yola çıktı' in body,'registration feedback')
token=latest('verify',email)
_,body,_=request('verify')
_,body,_=request('verify',{'csrf':csrf(body),'token':token,'password':password})
check('E-postanız doğrulandı' in body,'verify owner and choose password')
_,body,_=request('login',{'csrf':csrf(body),'email':email,'password':password})
check('Lisanslarınız' in body,'signed in')
check(any(c.has_nonstandard_attr('HttpOnly') for c in jar),'httpOnly session')
_,body,_=request('issue',{'csrf':csrf(body)})
key=re.search(r'CPK-[a-f0-9]{64}',body)[0]
check('tekrar görüntüleyebilirsiniz' in body,'repeat key access notice')
check('Lisans ekranına yapıştırın' in body,'activate in panel after administrator sign-in')
license_id=re.search(r'action=reveal&amp;id=([a-f0-9]{32})',body)[1]
_,next_body,_=request()
check(key not in next_body,'key hidden until authenticated reveal')
_,body,_=request('reveal',{'csrf':csrf(next_body),'id':license_id,'password':'wrong-password-123'})
check(key not in body,'wrong password cannot reveal key')
_,body,headers=request('reveal',{'csrf':csrf(body),'id':license_id,'password':password})
check(key in body and 'no-store' in headers.get('Cache-Control',''),'owner can reveal the same key again')
_,body,_=request('reveal',{'csrf':csrf(body),'id':'f'*32,'password':password})
check(key not in body,'other license cannot be revealed')

def api(action,data):
 req=urllib.request.Request(base+'/account/?action='+action,data=json.dumps(data).encode(),headers={'Content-Type':'application/json',**seen_as})
 try:
  with urllib.request.urlopen(req,timeout=20) as r:return r.status,json.load(r)
 except urllib.error.HTTPError as e:return e.code,json.load(e)
code,e=api('activate',{'key':key,'server_id':'a'*64,'hostname':'fixture.example.com'})
check(code==200 and 'signature' in e,'API activation')
code,other=api('activate',{'key':key,'server_id':'b'*64,'hostname':'other.example.com'})
check(code==200 and 'signature' in other,'same IP reinstall reuses the key')
code,old=api('refresh',{'license_id':license_id,'server_id':'a'*64,'activation_token':e['activation_token']})
check(code==400 and old['error']=='invalid_activation','old installation refresh rejected')
code,spoof=api('activate',{'key':key,'server_id':'b'*64,'hostname':'other.example.com','server_ip':'9.9.9.9'})
check(code==400 and spoof['error']=='invalid_request','client cannot supply binding IP')
_,body,_=request('release',{'csrf':csrf(body),'id':license_id,'password':password})
check('Sunucu eşlemesi kaldırıldı' in body,'server release confirmed')
code,again=api('activate',{'key':key,'server_id':'a'*64,'hostname':'fixture.example.com'})
check(code==200,'same key works after transfer')
_,body,_=request('home&lang=en');check('Your licenses' in body and 'fixture.example.com' in body,'English account and binding')
check('Remove license' in body and 'timedatectl set-ntp true' in body,'remove link and clock line on the account page')
_,body,_=request('remove&id='+license_id+'&lang=en')
check('This license is used by fixture.example.com' in body and 'cannot be undone' in body,'removal names the bound server')
_,body,_=request('terms&lang=en');check('Terms and data notice' in body and 'up to 7 days' in body and '60 seconds' not in body,'terms reachable')
key_encrypted("UPDATE licenses SET key_encrypted=NULL WHERE id='"+license_id+"'")
_,body,_=request('home&lang=en')
check('This older license key cannot be displayed.' in body and 'Create replacement key' in body,'legacy key has a clear replacement path')
check('action=remember' not in body,'no save key action')
_,body,_=request('remember',{'csrf':csrf(body),'id':license_id,'password':password,'key':key})
check(key_encrypted()=='','removed save endpoint cannot store a key')
_,body,_=request('remember&id='+license_id)
check('name="key"' not in body and 'Your licenses' in body,'old save link returns to licenses without a save form')
_,body,_=request('forgot');_,body,_=request('forgot',{'csrf':csrf(body),'email':email})
reset=latest('reset',email)
_,body,_=request('reset');_,body,_=request('reset',{'csrf':csrf(body),'token':reset,'password':'replacement-password-456'})
_,body,_=request('home');check('Sign in to your account' in body,'reset revokes existing session')
_,body,_=request('login',{'csrf':csrf(body),'email':email,'password':'replacement-password-456'})
check('Your licenses' in body,'new password works')
_,body,_=request('remove&id='+license_id+'&lang=en')
_,body,_=request('remove&lang=en',{'csrf':csrf(body),'id':license_id,'password':'replacement-password-456'})
check('The license was removed' in body and license_id not in body,'removal confirmed and the license left the list')
code,dead=api('activate',{'key':key,'server_id':'a'*64,'hostname':'fixture.example.com'})
check(code==400 and dead['error']=='invalid_license','removed key no longer activates')
_,body,_=request('logout',{'csrf':csrf(body)})
_,body,_=request('home');check('Sign in to your account' in body,'logout invalidates session')
print(f'membership HTTP: {checks} checks passed')
