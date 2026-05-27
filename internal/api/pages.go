package api

// loginPage is the HTML for /login
const loginPage = `<!DOCTYPE html>
<html lang="fa" dir="ltr">
<head>
<meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>MTProto CP — Login</title>
<link href="https://fonts.googleapis.com/css2?family=DM+Mono:wght@400;500&family=Syne:wght@700;800&display=swap" rel="stylesheet">
<style>
*{box-sizing:border-box;margin:0;padding:0}
:root{--bg:#080b12;--card:#0d1120;--teal:#00d4a8;--red:#ff4d6d;--border:rgba(255,255,255,.07);--text:#e8edf5;--muted:#4a5568;--dim:#2d3748}
html,body{height:100%;background:var(--bg);color:var(--text);font-family:'Syne',system-ui,sans-serif;display:flex;align-items:center;justify-content:center;min-height:100vh}
body::before{content:'';position:fixed;inset:0;background-image:linear-gradient(rgba(0,212,168,.04) 1px,transparent 1px),linear-gradient(90deg,rgba(0,212,168,.04) 1px,transparent 1px);background-size:40px 40px;pointer-events:none;z-index:0}
.wrap{position:relative;z-index:1;width:100%;max-width:380px;padding:16px}
.logo-area{text-align:center;margin-bottom:32px}
.logo{font-size:11px;font-weight:800;letter-spacing:4px;color:var(--teal);display:inline-flex;align-items:center;gap:8px;margin-bottom:8px}
.logo-dot{width:8px;height:8px;border-radius:50%;background:var(--teal);animation:glow 2s infinite;box-shadow:0 0 10px var(--teal)}
@keyframes glow{0%,100%{opacity:1}50%{opacity:.25}}
.logo-sub{font-size:11px;color:var(--muted);letter-spacing:1px}
.card{background:var(--card);border-radius:16px;padding:28px;border:.5px solid var(--border);box-shadow:0 32px 80px rgba(0,0,0,.5);position:relative;overflow:hidden}
.card::before{content:'';position:absolute;inset:0;border-radius:16px;background:linear-gradient(135deg,rgba(255,255,255,.025) 0%,transparent 60%);pointer-events:none}
.card-title{font-size:18px;font-weight:700;margin-bottom:4px}
.card-sub{font-size:11px;color:var(--muted);margin-bottom:24px;font-family:'DM Mono',monospace}
.f-group{margin-bottom:16px}
.f-lbl{font-size:10px;color:var(--muted);letter-spacing:1.5px;text-transform:uppercase;display:block;margin-bottom:6px}
.f-inp{width:100%;padding:11px 14px;font-size:13px;font-family:'DM Mono',monospace;border:.5px solid rgba(255,255,255,.1);border-radius:9px;background:rgba(255,255,255,.04);color:var(--text);transition:all .2s;outline:none}
.f-inp:focus{border-color:rgba(0,212,168,.5);background:rgba(0,212,168,.04);box-shadow:0 0 0 3px rgba(0,212,168,.08)}
.err{background:rgba(255,77,109,.1);border:.5px solid rgba(255,77,109,.25);border-radius:8px;padding:9px 12px;font-size:11px;color:var(--red);margin-bottom:16px;display:none;font-family:'DM Mono',monospace}
.err.show{display:block}
.submit-btn{width:100%;padding:12px;font-size:13px;font-weight:700;font-family:'Syne',sans-serif;letter-spacing:1px;border-radius:9px;border:none;cursor:pointer;background:linear-gradient(135deg,#00d4a8,#00b890);color:#080b12;transition:all .2s}
.submit-btn:hover{transform:translateY(-1px);box-shadow:0 8px 24px rgba(0,212,168,.3)}
.submit-btn:disabled{opacity:.5;cursor:not-allowed;transform:none}
.footer{text-align:center;margin-top:20px;font-size:10px;color:var(--dim);font-family:'DM Mono',monospace}
@keyframes scan{0%{top:-100%}100%{top:200%}}
.card-scan{position:absolute;left:0;right:0;height:40px;background:linear-gradient(transparent,rgba(0,212,168,.04),transparent);animation:scan 4s linear infinite;pointer-events:none}
</style>
</head>
<body>
<div class="wrap">
  <div class="logo-area">
    <div class="logo"><div class="logo-dot"></div>MTPROTO CP</div>
    <div class="logo-sub">Control Plane v3</div>
  </div>
  <div class="card">
    <div class="card-scan"></div>
    <div class="card-title">ورود به پنل</div>
    <div class="card-sub">Authentication required</div>
    <div class="err" id="err"></div>
    <div class="f-group"><label class="f-lbl" for="u">نام کاربری</label><input class="f-inp" id="u" type="text" placeholder="admin" autocomplete="username" autofocus></div>
    <div class="f-group"><label class="f-lbl" for="p">رمز عبور</label><input class="f-inp" id="p" type="password" placeholder="••••••••" autocomplete="current-password"></div>
    <button class="submit-btn" id="btn" onclick="doLogin()">ورود</button>
    <div class="footer">MTProto Control Plane</div>
  </div>
</div>
<script>
const errEl=document.getElementById('err'),btn=document.getElementById('btn');
document.getElementById('p').addEventListener('keydown',e=>{if(e.key==='Enter')doLogin()});
document.getElementById('u').addEventListener('keydown',e=>{if(e.key==='Enter')doLogin()});
async function doLogin(){
  const u=document.getElementById('u').value.trim(),p=document.getElementById('p').value;
  if(!u||!p){showErr('نام کاربری و رمز عبور الزامی است');return}
  btn.disabled=true;errEl.classList.remove('show');
  try{
    const r=await fetch('/api/auth/login',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({Username:u,Password:p})});
    const d=await r.json();
    if(!r.ok){showErr(d.error||'ورود ناموفق');return}
    sessionStorage.setItem('session',d.session);sessionStorage.setItem('user',d.user);
    window.location.href='/';
  }catch(e){showErr('خطا در اتصال به سرور');}
  finally{btn.disabled=false}
}
function showErr(m){errEl.textContent=m;errEl.classList.add('show')}
</script>
</body>
</html>`

// LoginPage and IndexPage are exported so main.go can serve them.
const LoginPage = loginPage

// IndexPage is the full dashboard HTML.
// Token modal, one-click install, and all UI logic are written in Go string literals.
const IndexPage = indexPage
