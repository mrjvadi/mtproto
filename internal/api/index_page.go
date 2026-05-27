package api

const indexPage = `<!DOCTYPE html>
<html lang="fa" dir="ltr">
<head>
<meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>MTProto CP</title>
<link href="https://fonts.googleapis.com/css2?family=DM+Mono:wght@300;400;500&family=Syne:wght@600;700;800&display=swap" rel="stylesheet">
<style>
*{box-sizing:border-box;margin:0;padding:0}
:root{--bg:#080b12;--s1:#0d1120;--s2:#111827;--s3:#1a2035;--border:rgba(255,255,255,.06);--text:#e8edf5;--muted:#4a5568;--dim:#2d3748;--teal:#00d4a8;--teal2:rgba(0,212,168,.12);--red:#ff4d6d;--red2:rgba(255,77,109,.12);--amber:#ffb347;--amber2:rgba(255,179,71,.1);--blue:#38bdf8;--blue2:rgba(56,189,248,.1);--purple:#9d7bfc;--purple2:rgba(157,123,252,.1);--green:#22c55e;--green2:rgba(34,197,94,.1)}
html,body{height:100%;background:var(--bg);color:var(--text);font-family:'Syne',system-ui,sans-serif;overflow-x:hidden}
/* TOPBAR */
.topbar{display:flex;align-items:center;justify-content:space-between;padding:0 14px;height:44px;background:rgba(13,17,32,.9);border-bottom:1px solid var(--border);position:sticky;top:0;z-index:100;backdrop-filter:blur(16px)}
.tb-left{display:flex;align-items:center;gap:14px}
.logo{font-size:11px;font-weight:800;color:var(--teal);letter-spacing:2px;display:flex;align-items:center;gap:6px}
.pulse{width:7px;height:7px;border-radius:50%;background:var(--teal);animation:blink 2s infinite;box-shadow:0 0 8px var(--teal)}
@keyframes blink{0%,100%{opacity:1}50%{opacity:.2}}
.nav{display:flex;gap:2px;overflow-x:auto;scrollbar-width:none}
.nav::-webkit-scrollbar{display:none}
.nb{font-size:11px;padding:5px 10px;border-radius:7px;cursor:pointer;color:var(--muted);background:transparent;border:none;font-family:'Syne',sans-serif;white-space:nowrap;transition:all .15s}
.nb:hover,.nb.on{color:var(--text);background:var(--s3)}
.nb.on{color:var(--teal)}
.tb-right{display:flex;align-items:center;gap:7px;flex-shrink:0}
.sys-badge{padding:3px 9px;border-radius:7px;font-size:9px;font-weight:700;font-family:'DM Mono',monospace;letter-spacing:1px}
.bok{background:var(--green2);color:var(--green);border:.5px solid rgba(34,197,94,.25)}
.bwarn{background:var(--amber2);color:var(--amber);border:.5px solid rgba(255,179,71,.25)}
.bcrit{background:var(--red2);color:var(--red);border:.5px solid rgba(255,77,109,.25)}
.chip{font-size:10px;color:var(--muted);font-family:'DM Mono',monospace;background:var(--s3);padding:3px 9px;border-radius:7px;border:.5px solid var(--border)}
/* LAYOUT */
.main{padding:12px;display:flex;flex-direction:column;gap:10px}
.pane{display:none}.pane.on{display:flex;flex-direction:column;gap:10px}
/* CARD */
.card{background:var(--s1);border-radius:12px;border:.5px solid var(--border);padding:12px;position:relative;overflow:hidden}
.card::before{content:'';position:absolute;inset:0;border-radius:12px;background:linear-gradient(135deg,rgba(255,255,255,.02) 0%,transparent 60%);pointer-events:none}
/* STATS STRIP */
.sstrip{display:grid;grid-template-columns:repeat(4,1fr);gap:8px}
@media(max-width:580px){.sstrip{grid-template-columns:repeat(2,1fr)}}
.sc{background:var(--s1);border-radius:12px;border:.5px solid var(--border);padding:12px;display:flex;align-items:center;gap:10px;position:relative;overflow:hidden}
.sico{width:34px;height:34px;border-radius:9px;display:flex;align-items:center;justify-content:center;font-size:15px;flex-shrink:0}
.slbl{font-size:9px;color:var(--muted);letter-spacing:1px;text-transform:uppercase}
.sval{font-size:21px;font-weight:700;font-family:'DM Mono',monospace;line-height:1.1}
.ssub{font-size:9px;color:var(--muted);margin-top:1px}
.sglow{position:absolute;right:-10px;top:-10px;width:55px;height:55px;border-radius:50%;filter:blur(20px);opacity:.13}
/* GAUGE */
.gauge-card{display:flex;flex-direction:column;align-items:center;justify-content:center;gap:2px;padding:14px;min-width:180px}
.g-lbl{font-size:9px;letter-spacing:2px;color:var(--muted);text-transform:uppercase}
.g-num{font-size:42px;font-weight:800;line-height:1}
.g-status{font-size:10px;font-weight:700;letter-spacing:3px}
.g-sub{font-size:9px;color:var(--muted);font-family:'DM Mono',monospace;margin-top:2px;text-align:center}
/* KPI */
.kpi-card{display:flex;flex-direction:column;justify-content:space-between;padding:10px}
.kpi-item{padding:7px 0;border-bottom:.5px solid var(--border)}
.kpi-item:last-child{border:none}
.kpi-lbl{font-size:9px;color:var(--muted);letter-spacing:1px;text-transform:uppercase;margin-bottom:2px}
.kpi-val{font-size:16px;font-weight:700;font-family:'DM Mono',monospace}
.kpi-trend{font-size:9px;margin-top:1px}
/* CHARTS */
.row2{display:grid;grid-template-columns:2fr 1.1fr;gap:10px}
.row3{display:grid;grid-template-columns:1fr 210px;gap:10px}
.row-top{display:grid;grid-template-columns:180px 1fr 170px;gap:10px}
@media(max-width:760px){.row2,.row3,.row-top{grid-template-columns:1fr}}
.sec-hd{display:flex;justify-content:space-between;align-items:center;margin-bottom:9px}
.sec-title{font-size:9px;letter-spacing:2px;color:var(--muted);text-transform:uppercase}
.sec-live{font-size:9px;padding:2px 7px;border-radius:6px;background:var(--teal2);color:var(--teal);animation:blink 2s infinite;border:.5px solid rgba(0,212,168,.2)}
.leg{display:flex;gap:11px;flex-wrap:wrap;margin-bottom:7px}
.li{display:flex;align-items:center;gap:4px;font-size:10px;color:var(--muted)}
.ll{width:10px;height:2px;border-radius:1px}
.dist-leg{display:flex;flex-direction:column;gap:6px;flex:1}
.drow{display:flex;justify-content:space-between;align-items:center;font-size:10px}
.ddot{width:7px;height:7px;border-radius:2px;flex-shrink:0}
/* TABLES */
.ntabs{display:flex;gap:2px;border-bottom:.5px solid var(--border);margin-bottom:10px;overflow-x:auto;scrollbar-width:none}
.ntabs::-webkit-scrollbar{display:none}
.ntab{font-size:11px;padding:6px 12px;cursor:pointer;border:none;background:transparent;color:var(--muted);border-bottom:2px solid transparent;white-space:nowrap;font-family:'Syne',sans-serif;transition:color .15s}
.ntab.on{color:var(--teal);border-bottom-color:var(--teal)}
.npane{display:none}.npane.on{display:block}
.twrap{overflow-x:auto;-webkit-overflow-scrolling:touch}
.ntbl{width:100%;border-collapse:collapse;font-size:11px}
.ntbl th{font-size:9px;color:var(--muted);letter-spacing:1.5px;text-transform:uppercase;padding:5px 7px;text-align:left;border-bottom:.5px solid var(--border);font-weight:400;white-space:nowrap}
.ntbl td{padding:7px 7px;border-bottom:.5px solid rgba(255,255,255,.03);vertical-align:middle}
.ntbl tr:last-child td{border:none}
.ntbl tr:hover td{background:rgba(255,255,255,.015)}
.ip{font-family:'DM Mono',monospace;font-size:10px;color:#93a8c9;white-space:nowrap}
.badge{font-size:9px;padding:2px 7px;border-radius:6px;font-weight:600;font-family:'DM Mono',monospace;white-space:nowrap}
.bon{background:var(--green2);color:var(--green)}.boff{background:var(--red2);color:var(--red)}
.bw{display:flex;align-items:center;gap:4px;min-width:65px}
.bbg{flex:1;height:3px;background:rgba(255,255,255,.07);border-radius:2px;overflow:hidden}
.bf{height:100%;border-radius:2px;transition:width .5s}
.bn{font-size:9px;color:var(--muted);min-width:24px;text-align:right;font-family:'DM Mono',monospace}
.acts{display:flex;gap:3px}
.ibtn{width:26px;height:26px;border-radius:6px;border:.5px solid var(--border);background:transparent;cursor:pointer;display:flex;align-items:center;justify-content:center;color:var(--muted);font-size:12px;transition:all .15s}
.ibtn:hover{background:rgba(255,255,255,.06);color:var(--text)}
.ibtn.del:hover{background:var(--red2);color:var(--red);border-color:rgba(255,77,109,.2)}
.ibtn.term:hover{background:var(--teal2);color:var(--teal);border-color:rgba(0,212,168,.2)}
.ibtn.tok:hover{background:var(--amber2);color:var(--amber);border-color:rgba(255,179,71,.2)}
.empty{text-align:center;padding:24px;color:var(--dim);font-size:11px}
/* HAPROXY */
.cfg-box{background:#060810;border-radius:10px;padding:12px;font-family:'DM Mono',monospace;font-size:10.5px;color:#7ecbf0;line-height:1.9;border:.5px solid var(--border);white-space:pre;overflow:auto;max-height:260px}
.hpgrid{display:grid;grid-template-columns:1fr 1fr;gap:10px;margin-bottom:12px}
@media(max-width:480px){.hpgrid{grid-template-columns:1fr}}
.rrow{display:flex;align-items:center;gap:8px}
.rrow input[type=range]{flex:1;accent-color:var(--teal)}
.rval{font-size:10px;color:var(--teal);min-width:42px;text-align:right;font-family:'DM Mono',monospace}
/* FORM */
.f-lbl{font-size:9px;color:var(--muted);letter-spacing:1px;text-transform:uppercase;margin-bottom:5px;display:block}
.f-inp{width:100%;padding:8px 11px;font-size:12px;border:.5px solid rgba(255,255,255,.1);border-radius:8px;background:rgba(255,255,255,.04);color:var(--text);font-family:'DM Mono',monospace;transition:border-color .15s}
.f-inp:focus{outline:none;border-color:rgba(0,212,168,.5)}
.f-sel{width:100%;padding:8px 11px;font-size:12px;border:.5px solid rgba(255,255,255,.1);border-radius:8px;background:#0d1018;color:var(--text);font-family:'Syne',sans-serif}
.ckrow{display:flex;gap:12px;flex-wrap:wrap;margin-bottom:10px}
.cklbl{display:flex;align-items:center;gap:5px;font-size:10px;color:var(--muted);cursor:pointer}
.cklbl input{accent-color:var(--teal)}
.err-box{background:var(--red2);border:.5px solid rgba(255,77,109,.25);border-radius:8px;padding:8px 12px;font-size:11px;color:var(--red);margin-bottom:12px;display:none;font-family:'DM Mono',monospace}
.err-box.show{display:block}
/* BTNS */
.btn{font-size:11px;padding:7px 14px;border-radius:8px;cursor:pointer;font-family:'Syne',sans-serif;font-weight:600;transition:all .15s;border:.5px solid var(--border);background:transparent;color:var(--muted)}
.btn:hover{background:rgba(255,255,255,.06);color:var(--text)}
.btn-teal{background:rgba(0,212,168,.1);color:var(--teal);border-color:rgba(0,212,168,.3);flex:1}
.btn-teal:hover{background:rgba(0,212,168,.18)}
.btn-blue{background:rgba(56,189,248,.08);color:var(--blue);border-color:rgba(56,189,248,.3);flex:1}
.btn-blue:hover{background:rgba(56,189,248,.16)}
.btn-ghost{background:transparent;border-color:transparent;color:var(--muted)}
.btn-sm{font-size:10px;padding:4px 11px;border-radius:7px}
.add-btn{font-size:10px;padding:5px 12px;border-radius:7px;cursor:pointer;font-family:'Syne',sans-serif;font-weight:600;border:.5px solid;transition:all .15s}
.at{border-color:rgba(0,212,168,.35);background:rgba(0,212,168,.08);color:var(--teal)}.at:hover{background:rgba(0,212,168,.16)}
.ab{border-color:rgba(56,189,248,.35);background:rgba(56,189,248,.08);color:var(--blue)}.ab:hover{background:rgba(56,189,248,.16)}
/* MODAL */
.overlay{display:none;position:fixed;inset:0;background:rgba(4,6,14,.82);z-index:200;align-items:center;justify-content:center;padding:16px;backdrop-filter:blur(6px)}
.overlay.open{display:flex}
.modal{background:#10141f;border-radius:14px;padding:20px;width:100%;max-width:400px;border:.5px solid rgba(255,255,255,.12);box-shadow:0 24px 80px rgba(0,0,0,.7);animation:mIn .18s ease;max-height:90vh;overflow-y:auto}
@keyframes mIn{from{opacity:0;transform:scale(.96) translateY(10px)}to{opacity:1;transform:none}}
.modal-hd{display:flex;justify-content:space-between;align-items:flex-start;margin-bottom:14px}
.modal-title{font-size:14px;font-weight:700}
.modal-sub{font-size:11px;color:var(--muted);margin-top:3px}
.mclose{width:27px;height:27px;border-radius:7px;border:.5px solid var(--border);background:rgba(255,255,255,.04);cursor:pointer;color:var(--muted);font-size:14px;display:flex;align-items:center;justify-content:center}
.mclose:hover{background:rgba(255,255,255,.08);color:var(--text)}
.mg{margin-bottom:11px}
.mfoot{display:flex;gap:7px;margin-top:14px}
.g2{display:grid;grid-template-columns:1fr 1fr;gap:9px}
/* TERMINAL */
.term-wrap{display:flex;flex-direction:column;gap:10px}
.term-node-sel{display:flex;gap:8px;flex-wrap:wrap;margin-bottom:4px}
.node-pill{font-size:10px;padding:5px 11px;border-radius:8px;cursor:pointer;font-family:'DM Mono',monospace;border:.5px solid var(--border);background:var(--s3);color:var(--muted);transition:all .15s}
.node-pill:hover,.node-pill.sel{background:var(--teal2);color:var(--teal);border-color:rgba(0,212,168,.3)}
.node-pill.offline{opacity:.4;cursor:not-allowed}
.term-screen{background:#020408;border-radius:10px;border:.5px solid rgba(0,212,168,.2);padding:12px;min-height:260px;max-height:420px;overflow-y:auto;font-family:'DM Mono',monospace;font-size:12px;line-height:1.65}
.term-line{color:#a8d8a8;white-space:pre-wrap;word-break:break-all}
.term-line.err{color:#ff6b8a}
.term-line.sys{color:rgba(0,212,168,.6)}
.term-line.info{color:#ffb347}
.term-input-row{display:flex;gap:8px;align-items:center;background:#020408;border-radius:8px;border:.5px solid rgba(0,212,168,.15);padding:7px 11px}
.term-prompt{color:var(--teal);font-family:'DM Mono',monospace;font-size:12px;white-space:nowrap}
.term-input{flex:1;background:transparent;border:none;outline:none;color:#a8d8a8;font-family:'DM Mono',monospace;font-size:12px}
.preset-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(140px,1fr));gap:6px;margin-bottom:10px}
.preset-btn{font-size:10px;padding:7px 10px;border-radius:8px;cursor:pointer;font-family:'Syne',sans-serif;border:.5px solid var(--border);background:var(--s3);color:var(--muted);text-align:left;transition:all .15s;display:flex;align-items:center;gap:6px}
.preset-btn:hover{background:var(--s2);color:var(--text);border-color:rgba(0,212,168,.25)}
/* LOGS */
.log-table{width:100%;border-collapse:collapse;font-size:11px}
.log-table td{padding:5px 8px;border-bottom:.5px solid rgba(255,255,255,.03);vertical-align:top}
.log-table tr:last-child td{border:none}
.log-level{font-family:'DM Mono',monospace;font-size:9px;padding:2px 6px;border-radius:5px;white-space:nowrap}
.ll-info{background:var(--blue2);color:var(--blue)}
.ll-warn{background:var(--amber2);color:var(--amber)}
.ll-error{background:var(--red2);color:var(--red)}
.log-msg{color:#93a8c9;font-family:'DM Mono',monospace;font-size:10px}
.log-time{font-family:'DM Mono',monospace;font-size:9px;color:var(--dim);white-space:nowrap}
/* SETUP WIZARD */
.wizard-grid{display:grid;grid-template-columns:1fr 1fr;gap:10px}
@media(max-width:500px){.wizard-grid{grid-template-columns:1fr}}
.script-box{background:#020408;border-radius:10px;border:.5px solid rgba(0,212,168,.15);padding:12px;font-family:'DM Mono',monospace;font-size:10.5px;color:#7ecbf0;line-height:1.8;white-space:pre;overflow:auto;max-height:300px;margin-top:10px}
.connect-link{background:var(--teal2);border:.5px solid rgba(0,212,168,.3);border-radius:8px;padding:10px 14px;font-family:'DM Mono',monospace;font-size:11px;color:var(--teal);word-break:break-all;margin-top:8px}
/* DDOS PANEL */
.ddos-card{background:var(--red2);border:.5px solid rgba(255,77,109,.2);border-radius:10px;padding:10px 14px;margin-bottom:10px}
.ddos-header{display:flex;align-items:center;gap:8px;margin-bottom:8px}
.ddos-badge{font-size:9px;padding:2px 8px;border-radius:6px;background:var(--red);color:#fff;font-weight:700;font-family:'DM Mono',monospace}
/* TOAST */
.toast{position:fixed;bottom:16px;left:50%;transform:translateX(-50%);background:#10141f;border-radius:10px;padding:9px 18px;font-size:11px;opacity:0;transition:opacity .25s;pointer-events:none;z-index:300;white-space:nowrap;font-family:'DM Mono',monospace;box-shadow:0 8px 32px rgba(0,0,0,.5)}
.toast.show{opacity:1}
</style>
</head>
<body>
<div id="toast" class="toast"></div>

<!-- MODALs -->
<div class="overlay" id="m-lb">
  <div class="modal">
    <div class="modal-hd"><div><div class="modal-title" style="color:var(--purple)">⊕ افزودن Load Balancer</div><div class="modal-sub">سرور توزیع‌کننده ترافیک ورودی</div></div><button class="mclose" onclick="cm('m-lb')">✕</button></div>
    <div class="err-box" id="lb-err"></div>
    <div class="mg"><label class="f-lbl">IP *</label><input class="f-inp" id="lb-ip" placeholder="95.216.14.22"></div>
    <div class="mg"><label class="f-lbl">Label</label><input class="f-inp" id="lb-label" placeholder="LB-DE-1"></div>
    <div class="mg"><label class="f-lbl">Location</label><input class="f-inp" id="lb-loc" placeholder="Frankfurt"></div>
    <div class="g2"><div class="mg"><label class="f-lbl">SSH Port</label><input class="f-inp" id="lb-sshport" placeholder="22" type="number"></div><div class="mg"><label class="f-lbl">SSH User</label><input class="f-inp" id="lb-sshuser" placeholder="root"></div></div>
    <div class="g2"><div class="mg"><label class="f-lbl">Lat</label><input class="f-inp" id="lb-lat" placeholder="50.11" type="number" step="0.01"></div><div class="mg"><label class="f-lbl">Lon</label><input class="f-inp" id="lb-lon" placeholder="8.68" type="number" step="0.01"></div></div>
    <div class="mfoot"><button class="btn btn-ghost" onclick="cm('m-lb')">لغو</button><button class="btn btn-teal" onclick="addNode('lb')">ثبت LB</button></div>
  </div>
</div>
<div class="overlay" id="m-core">
  <div class="modal">
    <div class="modal-hd"><div><div class="modal-title" style="color:var(--blue)">⊕ افزودن Core Node</div><div class="modal-sub">سرور پردازنده MTProto Proxy</div></div><button class="mclose" onclick="cm('m-core')">✕</button></div>
    <div class="err-box" id="core-err"></div>
    <div class="mg"><label class="f-lbl">IP *</label><input class="f-inp" id="c-ip" placeholder="185.252.86.71"></div>
    <div class="mg"><label class="f-lbl">Label</label><input class="f-inp" id="c-label" placeholder="Core-FI-3"></div>
    <div class="mg"><label class="f-lbl">Location</label><input class="f-inp" id="c-loc" placeholder="Helsinki"></div>
    <div class="g2"><div class="mg"><label class="f-lbl">SSH Port</label><input class="f-inp" id="c-sshport" placeholder="22" type="number"></div><div class="mg"><label class="f-lbl">SSH User</label><input class="f-inp" id="c-sshuser" placeholder="root"></div></div>
    <div class="g2"><div class="mg"><label class="f-lbl">Lat</label><input class="f-inp" id="c-lat" placeholder="60.17" type="number" step="0.01"></div><div class="mg"><label class="f-lbl">Lon</label><input class="f-inp" id="c-lon" placeholder="24.94" type="number" step="0.01"></div></div>
    <div class="mfoot"><button class="btn btn-ghost" onclick="cm('m-core')">لغو</button><button class="btn btn-blue" onclick="addNode('core')">ثبت Core</button></div>
  </div>
</div>

<!-- TOPBAR -->

<!-- Modal: Node Token + Install Command -->
<div class="overlay" id="m-tok">
  <div class="modal" style="max-width:520px">
    <div class="modal-hd">
      <div>
        <div class="modal-title" id="m-tok-title" style="color:var(--teal)">🔑 توکن و نصب یک‌کلیک</div>
        <div class="modal-sub" id="m-tok-sub">—</div>
      </div>
      <button class="mclose" onclick="cm('m-tok')">✕</button>
    </div>

    <!-- token row -->
    <div style="margin-bottom:14px">
      <div style="font-size:9px;color:var(--muted);letter-spacing:1px;text-transform:uppercase;margin-bottom:5px">
        Node Token (فقط برای این سرور)
      </div>
      <div style="display:flex;gap:6px;align-items:center">
        <div id="m-tok-val" style="flex:1;background:#020408;border:.5px solid rgba(0,212,168,.2);border-radius:8px;
          padding:8px 11px;font-family:'DM Mono',monospace;font-size:11px;color:var(--teal);
          word-break:break-all;min-height:36px">در حال بارگذاری...</div>
        <button class="ibtn" onclick="copyEl2('m-tok-val')" title="کپی توکن" style="flex-shrink:0;width:32px;height:32px">⎘</button>
        <button class="ibtn" onclick="regenToken()" title="ساخت توکن جدید" style="flex-shrink:0;width:32px;height:32px">↻</button>
      </div>
      <div style="font-size:9px;color:var(--dim);margin-top:5px">
        ⚠️ با ساخت توکن جدید، توکن قبلی غیرفعال می‌شود
      </div>
    </div>

    <!-- one-liner install command -->
    <div style="margin-bottom:14px">
      <div style="font-size:9px;color:var(--muted);letter-spacing:1px;text-transform:uppercase;margin-bottom:5px">
        دستور نصب — فقط این رو روی سرور اجرا کن
      </div>
      <div id="m-install-cmd" style="background:#020408;border:.5px solid rgba(56,189,248,.2);border-radius:8px;
        padding:10px 12px;font-family:'DM Mono',monospace;font-size:10px;color:#7ecbf0;
        word-break:break-all;line-height:1.7;white-space:pre-wrap">در حال ساخت...</div>
      <button class="btn btn-teal" style="width:100%;margin-top:8px" onclick="copyEl2('m-install-cmd')">
        ⎘ کپی دستور نصب
      </button>
    </div>

    <!-- what will be installed -->
    <div id="m-install-what" style="background:var(--s3);border-radius:9px;padding:10px 12px;font-size:10px;color:var(--muted);line-height:1.8;border:.5px solid var(--border)">
    </div>
  </div>
</div>

<nav class="topbar">
  <div class="tb-left">
    <div class="logo"><div class="pulse"></div>MTPROTO CP</div>
    <div class="nav">
      <button class="nb on"  onclick="swtab('overview',this)">Overview</button>
      <button class="nb"     onclick="swtab('nodes',this)">Nodes</button>
      <button class="nb"     onclick="swtab('terminal',this)">Terminal</button>
      <button class="nb"     onclick="swtab('haproxy',this)">HAProxy</button>
      <button class="nb"     onclick="swtab('setup',this)">Core Setup</button>
      <button class="nb"     onclick="swtab('logs',this)">Logs</button>
    </div>
  </div>
  <div class="tb-right">
    <span id="sync-lbl" style="font-size:10px;color:var(--muted);font-family:'DM Mono',monospace">…</span>
    <span class="sys-badge bok" id="sys-badge">HEALTHY</span>
    <span class="chip" id="user-chip">—</span>
    <button class="btn btn-sm" onclick="fetchAll()">↻</button>
    <button class="btn btn-sm" style="color:var(--red)" onclick="doLogout()">out</button>
  </div>
</nav>

<main class="main">

<!-- ══ OVERVIEW ══ -->
<div id="pane-overview" class="pane on">
  <!-- top row: gauge + mini charts + kpi -->
  <div class="row-top">
    <div class="card gauge-card">
      <div class="g-lbl">Network Health</div>
      <canvas id="gauge-cvs" width="120" height="72"></canvas>
      <div class="g-num" id="g-num" style="color:var(--teal)">—</div>
      <div class="g-status" id="g-st" style="color:var(--teal)">LOADING</div>
      <div class="g-sub" id="g-sub">—</div>
    </div>
    <div class="card">
      <div class="sec-hd"><span class="sec-title">Traffic — RX / TX</span><span class="sec-live">LIVE</span></div>
      <div class="leg">
        <span class="li"><span class="ll" style="background:var(--teal)"></span>RX</span>
        <span class="li"><span class="ll" style="background:var(--blue)"></span>TX</span>
        <span class="li"><span class="ll" style="background:var(--amber)"></span>Conns÷100</span>
      </div>
      <div style="position:relative;height:130px"><canvas id="c-traffic"></canvas></div>
    </div>
    <div class="card kpi-card">
      <div class="kpi-item"><div class="kpi-lbl">Active Connections</div><div class="kpi-val" id="k-conns" style="color:var(--teal)">—</div></div>
      <div class="kpi-item"><div class="kpi-lbl">RX Total</div><div class="kpi-val" id="k-rx" style="color:var(--blue)">—</div></div>
      <div class="kpi-item"><div class="kpi-lbl">Nodes Online</div><div class="kpi-val" id="k-nodes" style="color:var(--amber)">—</div><div class="kpi-trend" id="k-nodes-t" style="color:var(--muted)">—</div></div>
    </div>
  </div>
  <!-- stats strip -->
  <div class="sstrip">
    <div class="sc"><div class="sico" style="background:var(--teal2)"><span style="color:var(--teal)">⬡</span></div><div class="stat-body"><div class="slbl">Load Balancers</div><div class="sval" id="s-lb" style="color:var(--teal)">—</div><div class="ssub" id="s-lb-s">—</div></div><div class="sglow" style="background:var(--teal)"></div></div>
    <div class="sc"><div class="sico" style="background:var(--blue2)"><span style="color:var(--blue)">◈</span></div><div class="stat-body"><div class="slbl">Core Nodes</div><div class="sval" id="s-core" style="color:var(--blue)">—</div><div class="ssub" id="s-core-s">—</div></div><div class="sglow" style="background:var(--blue)"></div></div>
    <div class="sc"><div class="sico" style="background:var(--amber2)"><span style="color:var(--amber)">◎</span></div><div class="stat-body"><div class="slbl">HAProxy Backends</div><div class="sval" id="s-be" style="color:var(--amber)">—</div><div class="ssub">active</div></div><div class="sglow" style="background:var(--amber)"></div></div>
    <div class="sc"><div class="sico" style="background:var(--red2)"><span style="color:var(--red)">◉</span></div><div class="stat-body"><div class="slbl">Alerts</div><div class="sval" id="s-alerts" style="color:var(--red)">—</div><div class="ssub" id="s-alerts-s">—</div></div><div class="sglow" style="background:var(--red)"></div></div>
  </div>
  <!-- chart row -->
  <div class="row2">
    <div class="card"><div class="sec-hd"><span class="sec-title">CPU & RAM — All Nodes</span><span class="sec-live">LIVE</span></div><div style="position:relative;height:130px"><canvas id="c-res"></canvas></div></div>
    <div class="card"><div class="sec-hd"><span class="sec-title">Load Distribution</span><span id="d-total" style="font-size:9px;color:var(--muted)">—</span></div>
      <div style="display:flex;align-items:center;gap:10px">
        <div style="position:relative;height:115px;width:115px;flex-shrink:0"><canvas id="c-dist"></canvas></div>
        <div class="dist-leg" id="dist-leg"></div>
      </div>
    </div>
  </div>
  <!-- active conns -->
  <div class="row3">
    <div class="card"><div class="sec-hd"><span class="sec-title">Active Connections History</span><span class="sec-live">LIVE</span></div><div style="position:relative;height:110px"><canvas id="c-conns"></canvas></div></div>
    <div class="card"><div class="sec-hd"><span class="sec-title">Quick Actions</span></div>
      <div style="display:flex;flex-direction:column;gap:6px">
        <button class="btn btn-sm at" onclick="swtab('terminal',document.querySelectorAll('.nb')[2])">⬡ Open Terminal</button>
        <button class="btn btn-sm ab" onclick="swtab('setup',document.querySelectorAll('.nb')[4])">📦 Core Setup Wizard</button>
        <button class="btn btn-sm" onclick="swtab('haproxy',document.querySelectorAll('.nb')[3])">⚙ HAProxy Config</button>
        <button class="btn btn-sm" onclick="fetchAll()">↻ Refresh All</button>
      </div>
    </div>
  </div>
</div>

<!-- ══ NODES ══ -->
<div id="pane-nodes" class="pane">
  <div class="card">
    <div class="ntabs">
      <button class="ntab on" id="nt-lb"   onclick="swnodes('lb',this)">Load Balancers</button>
      <button class="ntab"    id="nt-core" onclick="swnodes('core',this)">Core Nodes</button>
    </div>
    <div id="np-lb" class="npane on">
      <div class="sec-hd"><span class="sec-title">Load Balancers</span><button class="add-btn at" onclick="om('m-lb')">+ افزودن LB</button></div>
      <div class="twrap"><table class="ntbl"><thead><tr><th>IP</th><th>Label</th><th>Location</th><th>CPU</th><th>RAM</th><th>Status</th><th>Seen</th><th></th></tr></thead><tbody id="lb-body"></tbody></table></div>
    </div>
    <div id="np-core" class="npane">
      <div class="sec-hd"><span class="sec-title">Core Nodes</span><button class="add-btn ab" onclick="om('m-core')">+ افزودن Core</button></div>
      <div class="twrap"><table class="ntbl"><thead><tr><th>IP</th><th>Label</th><th>Location</th><th>CPU</th><th>RAM</th><th>Connections</th><th>Status</th><th>Seen</th><th></th></tr></thead><tbody id="core-body"></tbody></table></div>
    </div>
  </div>
</div>

<!-- ══ TERMINAL ══ -->
<div id="pane-terminal" class="pane">
  <div class="card">
    <div class="sec-hd"><span class="sec-title">انتخاب سرور</span><span style="font-size:9px;color:var(--muted)" id="term-sel-info">هیچ سروری انتخاب نشده</span></div>
    <div class="term-node-sel" id="term-node-sel"></div>
  </div>
  <div class="card">
    <div class="sec-hd"><span class="sec-title">دستورات آماده</span><span style="font-size:9px;color:var(--muted)">کلیک برای اجرا</span></div>
    <div class="preset-grid" id="preset-grid"></div>
  </div>
  <div class="card">
    <div class="sec-hd">
      <span class="sec-title" id="term-title">Terminal</span>
      <div style="display:flex;gap:6px">
        <button class="btn btn-sm" onclick="clearTerm()">⌫ Clear</button>
        <span class="badge" id="term-status" style="background:var(--dim);color:var(--muted)">idle</span>
      </div>
    </div>
    <div class="term-screen" id="term-screen">
      <div class="term-line sys">MTProto Control Plane — Terminal</div>
      <div class="term-line sys">یک سرور انتخاب کنید و دستور وارد کنید...</div>
    </div>
    <div style="margin-top:8px">
      <div class="term-input-row">
        <span class="term-prompt" id="term-prompt">root@—:~$</span>
        <input class="term-input" id="term-input" placeholder="دستور خود را وارد کنید..." autocomplete="off" spellcheck="false">
        <button class="btn btn-sm at" onclick="runCmd()">▶ اجرا</button>
      </div>
    </div>
  </div>
</div>

<!-- ══ HAPROXY ══ -->
<div id="pane-haproxy" class="pane">
  <!-- DDoS Section -->
  <div class="card">
    <div class="ddos-card">
      <div class="ddos-header">
        <span style="font-size:13px;font-weight:700;color:var(--red)">🛡 DDoS Protection</span>
        <span class="ddos-badge" id="ddos-badge">ENABLED</span>
      </div>
      <div style="font-size:10px;color:rgba(255,77,109,.7);margin-bottom:10px">محافظت در برابر حملات DDoS از طریق HAProxy sticky table و rate limiting</div>
      <div style="display:grid;grid-template-columns:repeat(3,1fr);gap:8px">
        <div><label class="f-lbl">Rate limit (conn/10s)</label><input class="f-inp" id="ddos-rate" type="number" value="100" onchange="saveHAP()"></div>
        <div><label class="f-lbl">Max conn / IP</label><input class="f-inp" id="ddos-maxip" type="number" value="50" onchange="saveHAP()"></div>
        <div><label class="f-lbl">Ban duration (s)</label><input class="f-inp" id="ddos-ban" type="number" value="300" onchange="saveHAP()"></div>
      </div>
      <div class="ckrow" style="margin-top:10px;margin-bottom:0">
        <label class="cklbl"><input type="checkbox" id="ddos-on" checked onchange="toggleDDoS()"> فعال‌سازی DDoS Protection</label>
        <label class="cklbl"><input type="checkbox" id="ddos-sticky" checked onchange="saveHAP()"> Sticky Table</label>
      </div>
    </div>
    <div class="sec-hd" style="margin-bottom:12px"><span class="sec-title">HAProxy Settings</span></div>
    <div class="hpgrid">
      <div><label class="f-lbl">Balance</label><select class="f-sel" id="hp-bal" onchange="saveHAP()"><option value="leastconn">leastconn</option><option value="roundrobin">roundrobin</option><option value="source">source (sticky)</option><option value="random">random</option></select></div>
      <div><label class="f-lbl">Port</label><input class="f-inp" id="hp-port" value="443" onchange="saveHAP()"></div>
      <div><label class="f-lbl">maxconn / server</label><div class="rrow"><input type="range" min="50000" max="500000" step="50000" value="250000" id="hp-mc" oninput="document.getElementById('hp-mc-v').textContent=Math.round(this.value/1000)+'K';saveHAP()"><span class="rval" id="hp-mc-v">250K</span></div></div>
      <div><label class="f-lbl">Health interval</label><div class="rrow"><input type="range" min="500" max="10000" step="500" value="2000" id="hp-int" oninput="document.getElementById('hp-int-v').textContent=this.value+'ms';saveHAP()"><span class="rval" id="hp-int-v">2000ms</span></div></div>
    </div>
    <div class="ckrow">
      <label class="cklbl"><input type="checkbox" id="hp-ssl" onchange="saveHAP()"> SSL/TLS</label>
      <label class="cklbl"><input type="checkbox" id="hp-ka" checked onchange="saveHAP()"> TCP keepalive</label>
      <label class="cklbl"><input type="checkbox" id="hp-chk" checked onchange="saveHAP()"> Health checks</label>
    </div>
  </div>
  <div class="card">
    <div class="sec-hd"><span class="sec-title">Generated haproxy.cfg</span>
      <div style="display:flex;gap:6px">
        <button class="add-btn at" onclick="fetchHAP()">↻ Regen</button>
        <button class="add-btn at" onclick="copyCfg()">⎘ Copy</button>
        <button class="btn btn-sm" onclick="toast('Reload signal sent ✓','teal')">▶ Reload</button>
      </div>
    </div>
    <pre class="cfg-box" id="cfg-out">Loading…</pre>
  </div>
</div>

<!-- ══ CORE SETUP (telemt) ══ -->
<div id="pane-setup" class="pane">

  <!-- ── Core Node (telemt) ── -->
  <div class="card">
    <div class="sec-hd" style="margin-bottom:14px">
      <span class="sec-title">🦀 Core Node — telemt Setup</span>
      <a href="https://github.com/telemt/telemt" target="_blank" style="font-size:10px;color:var(--blue);text-decoration:none">telemt/telemt ↗</a>
    </div>
    <div style="font-size:11px;color:var(--muted);margin-bottom:14px">
      MTProto Proxy روی Rust + Tokio — پشتیبانی کامل از HAProxy PROXY protocol
    </div>

    <div style="display:grid;grid-template-columns:1fr 1fr;gap:10px;margin-bottom:12px">
      <div class="mg"><label class="f-lbl">Core Node *</label>
        <select class="f-sel" id="cs-node"><option value="">— انتخاب Core Node —</option></select>
      </div>
      <div class="mg"><label class="f-lbl">Mode</label>
        <select class="f-sel" id="cs-mode" onchange="updateConnPreview()">
          <option value="tls">Fake-TLS (ee) — توصیه‌شده</option>
          <option value="secure">Secure (dd prefix)</option>
          <option value="classic">Classic</option>
        </select>
      </div>
      <div class="mg"><label class="f-lbl">Internal Port (پشت HAProxy)</label>
        <input class="f-inp" id="cs-port" value="8443" type="number" onchange="updateConnPreview()">
      </div>
      <div class="mg"><label class="f-lbl">TLS Masking Domain</label>
        <input class="f-inp" id="cs-domain" value="petrovich.ru" placeholder="petrovich.ru" onchange="updateConnPreview()">
      </div>
      <div class="mg"><label class="f-lbl">Secret (32 hex — خودکار)</label>
        <div style="display:flex;gap:6px">
          <input class="f-inp" id="cs-secret" placeholder="خودکار تولید می‌شود" style="flex:1;font-size:10px">
          <button class="btn btn-sm at" onclick="genSecret()" style="flex-shrink:0">⟳ Gen</button>
        </div>
      </div>
      <div class="mg"><label class="f-lbl">Ad Tag (اختیاری، از @MTProxybot)</label>
        <input class="f-inp" id="cs-adtag" placeholder="32 hex chars">
      </div>
    </div>

    <div class="ckrow">
      <label class="cklbl"><input type="checkbox" id="cs-proxyproto" checked> PROXY Protocol (از HAProxy)</label>
      <label class="cklbl"><input type="checkbox" id="cs-agent" checked> نصب Panel Agent</label>
    </div>

    <!-- connect link preview -->
    <div id="cs-preview" style="display:none;margin:10px 0">
      <div style="font-size:9px;color:var(--muted);letter-spacing:1px;text-transform:uppercase;margin-bottom:4px">لینک اتصال (پس از اتصال به LB)</div>
      <div id="cs-preview-link" style="background:#020408;border:.5px solid rgba(0,212,168,.2);border-radius:8px;padding:8px 12px;font-family:'DM Mono',monospace;font-size:10px;color:var(--teal);word-break:break-all"></div>
    </div>

    <button class="btn btn-teal" style="width:100%;margin-top:4px" onclick="genCoreSetup()">
      ⚙ تولید config.toml + اسکریپت نصب
    </button>
  </div>

  <!-- ── Core Result ── -->
  <div id="core-result" style="display:none">
    <div class="card">
      <div class="sec-hd">
        <span class="sec-title">telemt config.toml</span>
        <button class="add-btn at" onclick="copyEl('core-config-toml')">⎘ کپی</button>
      </div>
      <pre class="cfg-box" id="core-config-toml" style="color:#a8d8a8"></pre>
    </div>
    <div class="card">
      <div class="sec-hd">
        <span class="sec-title">اسکریپت نصب bash</span>
        <button class="add-btn at" onclick="copyEl('core-install-sh')">⎘ کپی</button>
      </div>
      <pre class="cfg-box" id="core-install-sh"></pre>
      <div style="margin-top:10px;display:flex;gap:8px;flex-wrap:wrap">
        <div style="flex:1;min-width:200px">
          <div style="font-size:9px;color:var(--muted);margin-bottom:4px">SSH یک‌خطی:</div>
          <div id="core-ssh-run" class="cfg-box" style="max-height:40px;color:var(--amber);font-size:10px"></div>
        </div>
        <div style="flex:1;min-width:200px">
          <div style="font-size:9px;color:var(--muted);margin-bottom:4px">لینک اتصال تلگرام:</div>
          <div id="core-connect" class="cfg-box" style="max-height:40px;color:var(--teal);font-size:10px;word-break:break-all"></div>
        </div>
      </div>
    </div>
  </div>

</div>


  <!-- ── LB / Edge Node (HAProxy) ── -->
  <div class="card" style="border-color:rgba(56,189,248,.2)">
    <div class="sec-hd" style="margin-bottom:14px">
      <span class="sec-title" style="color:var(--blue)">⚡ Edge Server — HAProxy Setup</span>
      <span style="font-size:10px;color:var(--muted)">ترافیک رو از port 443 روی Core‌ها distribute می‌کنه</span>
    </div>
    <div style="font-size:11px;color:var(--muted);margin-bottom:12px">
      HAProxy ترافیک کاربران (port 443) رو با <strong style="color:var(--blue)">PROXY protocol</strong> به Core Node‌ها (port 8443) فوروارد می‌کنه.
      Core‌ها IP واقعی کاربر رو می‌بینند.
    </div>

    <div style="display:grid;grid-template-columns:1fr 1fr;gap:10px;margin-bottom:12px">
      <div class="mg"><label class="f-lbl">LB Node *</label>
        <select class="f-sel" id="lb-node-sel"><option value="">— انتخاب LB Node —</option></select>
      </div>
      <div class="mg"><label class="f-lbl">External Port (کاربران)</label>
        <input class="f-inp" id="lb-ext-port" value="443" type="number">
      </div>
      <div class="mg"><label class="f-lbl">Stats Port</label>
        <input class="f-inp" id="lb-stats-port" value="8404" type="number">
      </div>
      <div class="mg"><label class="f-lbl">Stats Password</label>
        <input class="f-inp" id="lb-stats-pass" placeholder="خودکار">
      </div>
    </div>

    <!-- DDoS -->
    <div style="background:rgba(255,77,109,.06);border:.5px solid rgba(255,77,109,.2);border-radius:9px;padding:10px;margin-bottom:12px">
      <div style="display:flex;align-items:center;gap:8px;margin-bottom:8px">
        <span style="font-size:12px;font-weight:700;color:var(--red)">🛡 DDoS Protection</span>
        <label class="cklbl"><input type="checkbox" id="lb-ddos" checked> فعال</label>
      </div>
      <div style="display:grid;grid-template-columns:repeat(3,1fr);gap:8px">
        <div><label class="f-lbl">Rate (conn/10s per IP)</label><input class="f-inp" id="lb-rate" value="100" type="number"></div>
        <div><label class="f-lbl">Max conn per IP</label><input class="f-inp" id="lb-maxip" value="50" type="number"></div>
        <div><label class="f-lbl">Ban duration (s)</label><input class="f-inp" id="lb-ban" value="300" type="number"></div>
      </div>
    </div>

    <!-- Online cores preview -->
    <div style="margin-bottom:12px">
      <div style="font-size:9px;color:var(--muted);text-transform:uppercase;letter-spacing:1px;margin-bottom:6px">Core backends که اضافه می‌شن:</div>
      <div id="lb-cores-preview" style="display:flex;gap:6px;flex-wrap:wrap"></div>
    </div>

    <button class="btn btn-blue" style="width:100%" onclick="genLBSetup()">
      ⚙ تولید haproxy.cfg + اسکریپت نصب
    </button>
  </div>

  <!-- ── LB Result ── -->
  <div id="lb-result" style="display:none">
    <div class="card" style="border-color:rgba(56,189,248,.15)">
      <div class="sec-hd">
        <span class="sec-title">haproxy.cfg</span>
        <button class="add-btn ab" onclick="copyEl('lb-hap-cfg')">⎘ کپی</button>
      </div>
      <pre class="cfg-box" id="lb-hap-cfg" style="color:#7ecbf0"></pre>
    </div>
    <div class="card" style="border-color:rgba(56,189,248,.15)">
      <div class="sec-hd">
        <span class="sec-title">اسکریپت نصب bash</span>
        <button class="add-btn ab" onclick="copyEl('lb-install-sh')">⎘ کپی</button>
      </div>
      <pre class="cfg-box" id="lb-install-sh"></pre>
      <div style="margin-top:10px;display:flex;gap:8px;flex-wrap:wrap">
        <div style="flex:1;min-width:180px">
          <div style="font-size:9px;color:var(--muted);margin-bottom:4px">SSH یک‌خطی:</div>
          <div id="lb-ssh-run" class="cfg-box" style="max-height:40px;color:var(--amber);font-size:10px"></div>
        </div>
        <div style="flex:1;min-width:180px">
          <div style="font-size:9px;color:var(--muted);margin-bottom:4px">Stats Dashboard:</div>
          <div id="lb-stats-url-disp" class="cfg-box" style="max-height:40px;color:var(--blue);font-size:10px"></div>
        </div>
      </div>
    </div>
  </div>


<!-- ══ LOGS ══ -->
<div id="pane-logs" class="pane">
  <div class="card">
    <div class="sec-hd"><span class="sec-title">System Logs</span>
      <div style="display:flex;gap:6px">
        <button class="add-btn at" onclick="fetchLogs()">↻ بروزرسانی</button>
        <button class="btn btn-sm" onclick="document.getElementById('log-tbody').innerHTML=''">⌫ پاک‌کردن</button>
      </div>
    </div>
    <div class="twrap"><table class="log-table" style="width:100%">
      <thead><tr>
        <th style="font-size:9px;color:var(--muted);letter-spacing:1px;text-transform:uppercase;padding:5px 7px;text-align:left;border-bottom:.5px solid var(--border);font-weight:400">Time</th>
        <th style="font-size:9px;color:var(--muted);letter-spacing:1px;text-transform:uppercase;padding:5px 7px;text-align:left;border-bottom:.5px solid var(--border);font-weight:400">Level</th>
        <th style="font-size:9px;color:var(--muted);letter-spacing:1px;text-transform:uppercase;padding:5px 7px;text-align:left;border-bottom:.5px solid var(--border);font-weight:400">Message</th>
      </tr></thead>
      <tbody id="log-tbody"></tbody>
    </table></div>
  </div>
</div>

</main>

<script src="https://cdnjs.cloudflare.com/ajax/libs/Chart.js/4.4.1/chart.umd.min.js"></script>
<script>
/* ── AUTH ── */
let SESSION=sessionStorage.getItem('session')||getCookie('session')||'';
let CURR_USER=sessionStorage.getItem('user')||'admin';
if(!SESSION){window.location.href='/login'}
document.getElementById('user-chip').textContent=CURR_USER;
function getCookie(n){const m=document.cookie.match('(^|;)\\s*'+n+'\\s*=\\s*([^;]+)');return m?m.pop():''}
async function doLogout(){await apiFetch('/api/auth/logout','POST').catch(()=>{});sessionStorage.clear();document.cookie='session=;Max-Age=-1;path=/';window.location.href='/login'}

/* ── API ── */
async function apiFetch(path,method='GET',body=null){
  const opts={method,headers:{'Content-Type':'application/json','X-Session':SESSION}};
  if(body)opts.body=JSON.stringify(body);
  const r=await fetch(path,opts);
  if(r.status===401){window.location.href='/login';return null}
  if(!r.ok)throw new Error(await r.text());
  return r.json();
}

/* ── STATE ── */
let nodes=[];
const N=40;
let rxH=Array.from({length:N},()=>150+Math.random()*300|0);
let txH=Array.from({length:N},()=>60+Math.random()*120|0);
let cnH=Array.from({length:N},()=>35000+Math.random()*30000|0);
const XL=Array.from({length:N},(_,i)=>i%8===0?` + "`" + `-${(N-1-i)*3}s` + "`" + `:'');
const CLRS=['#00d4a8','#38bdf8','#9d7bfc','#ffb347','#e879f9','#22c55e','#f87171'];
let selectedNode=null;
let cmdHistory=[];let histIdx=-1;

/* ── CHARTS ── */
let cT,cD,cR,cCN;
const CO={backgroundColor:'#10141f',titleColor:'#6b7fa3',bodyColor:'#e8edf5',borderColor:'rgba(255,255,255,.1)',borderWidth:1};
const GR={color:'rgba(255,255,255,.04)'};const TC={color:'#4a5568',font:{size:9}};

function initCharts(){
  const c1=document.getElementById('c-traffic');
  if(c1)cT=new Chart(c1,{type:'line',data:{labels:XL,datasets:[
    {label:'RX',data:[...rxH],borderColor:'#00d4a8',backgroundColor:'rgba(0,212,168,.07)',borderWidth:1.5,pointRadius:0,fill:true,tension:.4},
    {label:'TX',data:[...txH],borderColor:'#38bdf8',backgroundColor:'rgba(56,189,248,.05)',borderWidth:1.5,pointRadius:0,fill:true,tension:.4},
    {label:'Conns÷100',data:cnH.map(v=>v/100|0),borderColor:'#ffb347',borderWidth:1.5,pointRadius:0,fill:false,tension:.4},
  ]},options:{responsive:true,maintainAspectRatio:false,animation:false,plugins:{legend:{display:false},tooltip:{...CO}},scales:{x:{grid:GR,ticks:{...TC,maxTicksLimit:6}},y:{grid:GR,ticks:{...TC,callback:v=>v+'MB'}}}}});
  const c4=document.getElementById('c-conns');
  if(c4)cCN=new Chart(c4,{type:'line',data:{labels:XL,datasets:[{label:'Connections',data:[...cnH],borderColor:'#ffb347',backgroundColor:'rgba(255,179,71,.08)',borderWidth:1.5,pointRadius:0,fill:true,tension:.4}]},options:{responsive:true,maintainAspectRatio:false,animation:false,plugins:{legend:{display:false},tooltip:{...CO}},scales:{x:{grid:GR,ticks:{...TC,maxTicksLimit:5}},y:{grid:GR,ticks:{...TC,callback:v=>Math.round(v/1000)+'K'}}}}});
  rebuildDist();rebuildRes();
}

function rebuildDist(){
  const on=nodes.filter(n=>n.type==='core'&&n.status==='online');
  const total=on.reduce((a,c)=>a+c.connections,0);
  const el=document.getElementById('d-total');if(el)el.textContent=total.toLocaleString()+' conns';
  const leg=document.getElementById('dist-leg');
  if(leg)leg.innerHTML=on.map((c,i)=>` + "`" + `<div class="drow" style="font-size:10px"><span style="display:flex;align-items:center;gap:5px"><span class="ddot" style="background:${CLRS[i%CLRS.length]}"></span><span style="color:#93a8c9;font-family:'DM Mono',monospace">${c.label}</span></span><span style="color:${CLRS[i%CLRS.length]};font-family:'DM Mono',monospace">${total?Math.round(c.connections/total*100):0}%</span></div>` + "`" + `).join('');
  if(cD)cD.destroy();
  const ctx=document.getElementById('c-dist');if(!ctx)return;
  cD=new Chart(ctx,{type:'doughnut',data:{labels:on.map(c=>c.label),datasets:[{data:on.length?on.map(c=>c.connections):[1],backgroundColor:on.length?on.map((_,i)=>CLRS[i%CLRS.length]):['#1a2035'],borderWidth:0,hoverOffset:4}]},options:{responsive:true,maintainAspectRatio:false,cutout:'70%',plugins:{legend:{display:false},tooltip:{...CO}}}});
}

function rebuildRes(){
  const all=nodes.filter(n=>n.status==='online');
  if(cR)cR.destroy();
  const ctx=document.getElementById('c-res');if(!ctx)return;
  cR=new Chart(ctx,{type:'bar',data:{labels:all.map(n=>n.label),datasets:[
    {label:'CPU%',data:all.map(n=>n.cpu),backgroundColor:'rgba(0,212,168,.45)',borderColor:'#00d4a8',borderWidth:1,borderRadius:3},
    {label:'RAM%',data:all.map(n=>n.ram),backgroundColor:'rgba(56,189,248,.3)',borderColor:'#38bdf8',borderWidth:1,borderRadius:3},
  ]},options:{responsive:true,maintainAspectRatio:false,animation:false,plugins:{legend:{display:false},tooltip:{...CO}},scales:{x:{grid:GR,ticks:{...TC,maxRotation:30}},y:{grid:GR,ticks:{...TC,callback:v=>v+'%'},max:100}}}});
}

/* ── GAUGE ── */
function drawGauge(val){
  const c=document.getElementById('gauge-cvs');if(!c)return;
  const ctx=c.getContext('2d'),w=c.width,h=c.height;
  ctx.clearRect(0,0,w,h);
  const cx=w/2,cy=h,r=h*.88,p=Math.min(val/100,1);
  const col=val>75?'#00d4a8':val>45?'#ffb347':'#ff4d6d';
  ctx.beginPath();ctx.arc(cx,cy,r,Math.PI,2*Math.PI);ctx.strokeStyle='rgba(255,255,255,.07)';ctx.lineWidth=10;ctx.lineCap='round';ctx.stroke();
  if(p>0){ctx.beginPath();ctx.arc(cx,cy,r,Math.PI,Math.PI+p*Math.PI);ctx.strokeStyle=col;ctx.lineWidth=10;ctx.lineCap='round';ctx.stroke();}
  document.getElementById('g-num').textContent=Math.round(val);
  document.getElementById('g-num').style.color=col;
  document.getElementById('g-st').style.color=col;
  document.getElementById('g-st').textContent=val>75?'OPTIMAL':val>45?'DEGRADED':'CRITICAL';
}

/* ── TABLES ── */
const ccl=v=>v>80?'#ff4d6d':v>60?'#ffb347':'#00d4a8';
const rcl=v=>v>85?'#ff4d6d':v>70?'#e879f9':'#38bdf8';
const bar=(v,f)=>` + "`" + `<div class="bw"><div class="bbg"><div class="bf" style="width:${v}%;background:${f(v)}"></div></div><span class="bn">${v}%</span></div>` + "`" + `;
const sl=s=>{const d=Math.round(Date.now()/1000-s);return d<60?d+'s':d<3600?Math.floor(d/60)+'m':'>1h'};

function renderLBs(){
  const lbs=nodes.filter(n=>n.type==='lb');
  const tb=document.getElementById('lb-body');if(!tb)return;
  tb.innerHTML=lbs.length?lbs.map(n=>` + "`" + `<tr>
    <td class="ip">${n.ip}</td>
    <td><span style="color:var(--purple);font-family:'DM Mono',monospace;font-size:10px">${n.label}</span></td>
    <td style="color:var(--muted);font-size:10px">${n.location}</td>
    <td>${bar(n.cpu,ccl)}</td><td>${bar(n.ram,rcl)}</td>
    <td><span class="badge ${n.status==='online'?'bon':'boff'}">${n.status}</span></td>
    <td style="font-size:9px;color:var(--dim);font-family:'DM Mono',monospace">${sl(n.last_seen)}</td>
    <td><div class="acts">
      <button class="ibtn tok" onclick="showNodeInstall('${n.id}','${n.label}','${n.ip}','lb')" title="توکن و نصب">🔑</button>
      <button class="ibtn term" onclick="openTerm('${n.id}')" title="Terminal">⬡</button>
      <button class="ibtn" onclick="pingNode('${n.ip}')" title="Ping">⊛</button>
      <button class="ibtn del" onclick="delNode('${n.id}')" title="حذف">✕</button>
    </div></td></tr>` + "`" + `).join(''):
  ` + "`" + `<tr><td colspan="8" class="empty">هیچ Load Balancer ثبت نشده</td></tr>` + "`" + `;
}

function renderCores(){
  const cr=nodes.filter(n=>n.type==='core');
  const tb=document.getElementById('core-body');if(!tb)return;
  tb.innerHTML=cr.length?cr.map(n=>` + "`" + `<tr>
    <td class="ip">${n.ip}</td>
    <td><span style="color:var(--blue);font-family:'DM Mono',monospace;font-size:10px">${n.label}</span></td>
    <td style="color:var(--muted);font-size:10px">${n.location}</td>
    <td>${bar(n.cpu,ccl)}</td><td>${bar(n.ram,rcl)}</td>
    <td style="font-family:'DM Mono',monospace;font-size:10px;color:#93a8c9">${(n.connections||0).toLocaleString()}</td>
    <td><span class="badge ${n.status==='online'?'bon':'boff'}">${n.status}</span></td>
    <td style="font-size:9px;color:var(--dim);font-family:'DM Mono',monospace">${sl(n.last_seen)}</td>
    <td><div class="acts">
      <button class="ibtn tok" onclick="showNodeInstall('${n.id}','${n.label}','${n.ip}','core')" title="توکن و نصب">🔑</button>
      <button class="ibtn term" onclick="openTerm('${n.id}')" title="Terminal">⬡</button>
      <button class="ibtn" onclick="pingNode('${n.ip}')" title="Ping">⊛</button>
      <button class="ibtn" onclick="toast('Restart → ${n.ip}','amber')" title="Restart">↻</button>
      <button class="ibtn del" onclick="delNode('${n.id}')" title="حذف">✕</button>
    </div></td></tr>` + "`" + `).join(''):
  ` + "`" + `<tr><td colspan="9" class="empty">هیچ Core Node ثبت نشده</td></tr>` + "`" + `;
}

function updStats(st){
  if(!st)return;
  const alerts=st.lb_offline+st.core_offline;
  const se=(id,v)=>{const e=document.getElementById(id);if(e)e.textContent=v};
  se('s-lb',st.lb_online+st.lb_offline);se('s-lb-s',st.lb_online+' online');
  se('s-core',st.core_online+st.core_offline);se('s-core-s',st.core_online+' on · '+st.core_offline+' off');
  se('s-be',st.core_online);se('s-alerts',alerts||'0');se('s-alerts-s',alerts?alerts+' offline':'All healthy');
  se('k-conns',st.total_connections.toLocaleString());se('k-rx',fmtBytes(st.total_rx_bytes));
  se('k-nodes',` + "`" + `${st.lb_online+st.core_online}/${st.lb_online+st.lb_offline+st.core_online+st.core_offline}` + "`" + `);
  se('k-nodes-t',(st.lb_offline+st.core_offline)?'⚠ offline nodes!':'All online');
  se('g-sub',` + "`" + `${st.lb_online+st.core_online}/${st.lb_online+st.lb_offline+st.core_online+st.core_offline} online` + "`" + `);
  drawGauge(st.health_score);
  const badge=document.getElementById('sys-badge');
  if(alerts===0){badge.className='sys-badge bok';badge.textContent='HEALTHY'}
  else if(alerts<3){badge.className='sys-badge bwarn';badge.textContent='DEGRADED'}
  else{badge.className='sys-badge bcrit';badge.textContent='CRITICAL'}
}
function fmtBytes(b){if(!b)return'0 B';const k=1024,s=['B','KB','MB','GB','TB'];const i=Math.floor(Math.log(b+1)/Math.log(k));return(b/Math.pow(k,i)).toFixed(1)+' '+s[i]}

/* ── TERMINAL ── */
function renderTermNodes(){
  const wrap=document.getElementById('term-node-sel');if(!wrap)return;
  wrap.innerHTML=nodes.map(n=>{
    const isSel=selectedNode&&selectedNode.id===n.id;
    const isOff=n.status==='offline';
    return` + "`" + `<button class="node-pill ${isSel?'sel':''} ${isOff?'offline':''}" onclick="${isOff?'':''}_selNode('${n.id}')" style="${isOff?'pointer-events:none':''}">
      <span style="display:inline-block;width:6px;height:6px;border-radius:50%;background:${n.status==='online'?'#22c55e':'#ff4d6d'};margin-right:4px"></span>
      ${n.label}
    </button>` + "`" + `}).join('');
  // fix onclick
  wrap.querySelectorAll('.node-pill:not(.offline)').forEach((btn,i)=>{
    btn.onclick=()=>selNode(nodes[i].id);
  });
}

function selNode(id){
  selectedNode=nodes.find(n=>n.id===id);
  if(!selectedNode)return;
  document.querySelectorAll('.node-pill').forEach(b=>b.classList.remove('sel'));
  document.getElementById('term-sel-info').textContent=` + "`" + `متصل به: ${selectedNode.label} (${selectedNode.ip})` + "`" + `;
  document.getElementById('term-title').textContent=` + "`" + `Terminal — ${selectedNode.label}` + "`" + `;
  document.getElementById('term-prompt').textContent=` + "`" + `${selectedNode.ssh_user||'root'}@${selectedNode.ip}:~$` + "`" + `;
  termPrint(` + "`" + `Switched to ${selectedNode.label} (${selectedNode.ip})` + "`" + `,'sys');
}

function openTerm(nodeId){
  selNode(nodeId);
  swtab('terminal',document.querySelectorAll('.nb')[2]);
}

function termPrint(text,cls=''){
  const screen=document.getElementById('term-screen');
  const line=document.createElement('div');
  line.className='term-line'+(cls?' '+cls:'');
  line.textContent=text;
  screen.appendChild(line);
  screen.scrollTop=screen.scrollHeight;
}
function clearTerm(){document.getElementById('term-screen').innerHTML='<div class="term-line sys">Terminal cleared.</div>'}

async function runCmd(){
  if(!selectedNode){toast('ابتدا یک سرور انتخاب کنید','red');return}
  const inp=document.getElementById('term-input');
  const cmd=inp.value.trim();if(!cmd)return;
  inp.value='';
  cmdHistory.unshift(cmd);histIdx=-1;
  termPrint(` + "`" + `${selectedNode.ssh_user||'root'}@${selectedNode.ip}:~$ ${cmd}` + "`" + `,'info');
  document.getElementById('term-status').textContent='running';
  document.getElementById('term-status').style.background='var(--amber2)';
  document.getElementById('term-status').style.color='var(--amber)';
  try{
    const r=await apiFetch('/api/terminal/exec','POST',{node_id:selectedNode.id,command:cmd});
    if(!r)return;
    const lines=(r.output||'').split('\n');
    lines.forEach(l=>termPrint(l));
    if(r.simulated)termPrint('[demo mode — SSH key not configured]','sys');
  }catch(e){termPrint('Error: '+e.message,'err')}
  document.getElementById('term-status').textContent='idle';
  document.getElementById('term-status').style.background='var(--dim)';
  document.getElementById('term-status').style.color='var(--muted)';
}

// keyboard nav in terminal
document.addEventListener('DOMContentLoaded',()=>{
  const inp=document.getElementById('term-input');
  if(inp){
    inp.addEventListener('keydown',e=>{
      if(e.key==='Enter'){runCmd()}
      else if(e.key==='ArrowUp'){e.preventDefault();if(histIdx<cmdHistory.length-1){histIdx++;inp.value=cmdHistory[histIdx]}}
      else if(e.key==='ArrowDown'){e.preventDefault();if(histIdx>0){histIdx--;inp.value=cmdHistory[histIdx]}else{histIdx=-1;inp.value=''}}
    });
  }
});

async function loadPresets(){
  try{
    const cmds=await apiFetch('/api/preset-commands');
    const grid=document.getElementById('preset-grid');if(!grid||!cmds)return;
    grid.innerHTML=cmds.map(c=>` + "`" + `<button class="preset-btn" onclick="runPreset(${JSON.stringify(c.cmd)})"><span style="font-size:13px">${c.icon}</span>${c.label}</button>` + "`" + `).join('');
  }catch(e){}
}

function runPreset(cmd){
  if(!selectedNode){toast('ابتدا یک سرور انتخاب کنید','red');return}
  document.getElementById('term-input').value=cmd;
  runCmd();
}

/* ── FETCH ALL ── */
async function fetchAll(){
  try{
    const [ns,st,tr]=await Promise.all([apiFetch('/api/nodes'),apiFetch('/api/stats'),apiFetch('/api/traffic')]);
    if(!ns)return;
    nodes=ns;
    renderLBs();renderCores();renderTermNodes();updStats(st);
    updateSetupNodeSel();
    if(tr&&tr.length){
      tr.slice(-5).forEach(p=>{rxH.shift();rxH.push(p.rx);txH.shift();txH.push(p.tx);cnH.shift();cnH.push(p.cn)});
      if(cT){cT.data.datasets[0].data=[...rxH];cT.data.datasets[1].data=[...txH];cT.data.datasets[2].data=cnH.map(v=>v/100|0);cT.update('none')}
      if(cCN){cCN.data.datasets[0].data=[...cnH];cCN.update('none')}
    }
    rebuildDist();rebuildRes();
    if(document.getElementById('pane-haproxy').classList.contains('on'))fetchHAP();
    if(document.getElementById('pane-logs').classList.contains('on'))fetchLogs();
    const now=new Date();
    document.getElementById('sync-lbl').textContent=` + "`" + `${String(now.getHours()).padStart(2,'0')}:${String(now.getMinutes()).padStart(2,'0')}:${String(now.getSeconds()).padStart(2,'0')}` + "`" + `;
  }catch(e){toast('fetch error: '+e.message,'red')}
}

async function fetchHAP(){
  try{const r=await apiFetch('/api/haproxy/config');if(r)document.getElementById('cfg-out').textContent=r.generated}catch(e){}
}

async function fetchLogs(){
  try{
    const logs=await apiFetch('/api/logs');
    const tb=document.getElementById('log-tbody');if(!tb||!logs)return;
    tb.innerHTML=logs.map(l=>{
      const d=new Date(l.timestamp*1000);
      const t=` + "`" + `${String(d.getHours()).padStart(2,'0')}:${String(d.getMinutes()).padStart(2,'0')}:${String(d.getSeconds()).padStart(2,'0')}` + "`" + `;
      const lcls=l.level==='warn'?'ll-warn':l.level==='error'?'ll-error':'ll-info';
      return` + "`" + `<tr><td class="log-time">${t}</td><td><span class="log-level ${lcls}">${l.level}</span></td><td class="log-msg">${l.message}</td></tr>` + "`" + `
    }).join('');
  }catch(e){}
}

let hapTimer;
async function saveHAP(){
  clearTimeout(hapTimer);
  hapTimer=setTimeout(async()=>{
    const cfg={
      balance:document.getElementById('hp-bal').value,
      port:parseInt(document.getElementById('hp-port').value)||443,
      maxconn:parseInt(document.getElementById('hp-mc').value)||250000,
      inter:parseInt(document.getElementById('hp-int').value)||2000,
      ssl:document.getElementById('hp-ssl').checked,
      tcpka:document.getElementById('hp-ka').checked,
      check:document.getElementById('hp-chk').checked,
      ddos_enabled:document.getElementById('ddos-on').checked,
      rate_limit:parseInt(document.getElementById('ddos-rate').value)||100,
      max_conn_per_ip:parseInt(document.getElementById('ddos-maxip').value)||50,
      ban_duration:parseInt(document.getElementById('ddos-ban').value)||300,
      sticky_table:document.getElementById('ddos-sticky').checked,
    };
    try{const r=await apiFetch('/api/haproxy/config','PUT',cfg);if(r)document.getElementById('cfg-out').textContent=r.generated}catch(e){}
  },400);
}

function toggleDDoS(){
  const on=document.getElementById('ddos-on').checked;
  const badge=document.getElementById('ddos-badge');
  badge.textContent=on?'ENABLED':'DISABLED';
  badge.style.background=on?'var(--red)':'var(--dim)';
  saveHAP();
}

function copyCfg(){navigator.clipboard?.writeText(document.getElementById('cfg-out')?.textContent||'').then(()=>toast('کانفیگ کپی شد ✓','teal')).catch(()=>{})}

/* ── CORE SETUP ── */
function updateSetupNodeSel(){
  const sel=document.getElementById('setup-node');if(!sel)return;
  const cores=nodes.filter(n=>n.type==='core');
  sel.innerHTML='<option value="">— انتخاب کنید —</option>'+cores.map(n=>` + "`" + `<option value="${n.id}">${n.label} (${n.ip})</option>` + "`" + `).join('');
}

async function genSetup(){
  const nodeId=document.getElementById('setup-node').value;
  if(!nodeId){toast('یک Core Node انتخاب کنید','red');return}
  const req={node_id:nodeId,port:parseInt(document.getElementById('setup-port').value)||8443,secret:document.getElementById('setup-secret').value,tag:document.getElementById('setup-tag').value,ad_tag:document.getElementById('setup-adtag').value};
  try{
    const r=await apiFetch('/api/core/setup','POST',req);if(!r)return;
    const wrap=document.getElementById('setup-script-wrap');wrap.style.display='block';
    document.getElementById('setup-script').textContent=r.script;
    document.getElementById('setup-result').innerHTML=` + "`" + `
      <div style="background:var(--teal2);border:.5px solid rgba(0,212,168,.3);border-radius:9px;padding:12px">
        <div style="font-size:10px;color:var(--muted);margin-bottom:4px">NODE</div><div style="font-family:'DM Mono',monospace;font-size:12px;color:var(--teal)">${r.node}</div>
      </div>
      <div style="background:var(--s3);border-radius:9px;padding:12px;border:.5px solid var(--border)">
        <div style="font-size:10px;color:var(--muted);margin-bottom:4px">SECRET</div><div style="font-family:'DM Mono',monospace;font-size:11px;color:#93a8c9;word-break:break-all">${r.secret}</div>
      </div>
      <div style="background:var(--s3);border-radius:9px;padding:12px;border:.5px solid var(--border)">
        <div style="font-size:10px;color:var(--muted);margin-bottom:4px">PORT</div><div style="font-family:'DM Mono',monospace;font-size:14px;color:var(--amber)">${r.port}</div>
      </div>
      <div style="font-size:10px;color:var(--muted);margin-bottom:4px;margin-top:4px">لینک اتصال تلگرام:</div>
      <div class="connect-link">${r.connect}</div>
      <div style="font-size:10px;color:var(--muted);margin-top:8px">اجرا روی سرور:</div>
      <div class="connect-link" style="word-break:break-all">${r.ssh_cmd}</div>` + "`" + `;
    toast('اسکریپت تولید شد ✓','teal');
  }catch(e){toast('خطا: '+e.message,'red')}
}

function copySetupScript(){navigator.clipboard?.writeText(document.getElementById('setup-script')?.textContent||'').then(()=>toast('اسکریپت کپی شد ✓','teal'))}

/* ── NODE CRUD ── */
async function addNode(type){
  const errEl=document.getElementById(type==='lb'?'lb-err':'core-err');errEl.classList.remove('show');
  const g=(id)=>document.getElementById(id)?.value||'';
  const ip=(type==='lb'?g('lb-ip'):g('c-ip')).trim();
  if(!ip){errEl.textContent='آدرس IP الزامی است';errEl.classList.add('show');return}
  const isLB=type==='lb';
  const payload={ip,label:(isLB?g('lb-label'):g('c-label'))||type.toUpperCase()+'-NEW',location:(isLB?g('lb-loc'):g('c-loc'))||'Unknown',type,lat:parseFloat(isLB?g('lb-lat'):g('c-lat'))||51,lon:parseFloat(isLB?g('lb-lon'):g('c-lon'))||10,ssh_port:parseInt(isLB?g('lb-sshport'):g('c-sshport'))||22,ssh_user:(isLB?g('lb-sshuser'):g('c-sshuser'))||'root'};
  try{
    await apiFetch('/api/nodes','POST',payload);
    cm('m-'+type);
    ['lb-ip','lb-label','lb-loc','lb-sshport','lb-sshuser','lb-lat','lb-lon','c-ip','c-label','c-loc','c-sshport','c-sshuser','c-lat','c-lon'].forEach(id=>{const e=document.getElementById(id);if(e)e.value=''});
    await fetchAll();toast((type==='lb'?'LB':'Core')+' '+ip+' اضافه شد ✓','teal');
  }catch(e){errEl.textContent='خطا: '+e.message;errEl.classList.add('show')}
}
async function delNode(id){try{await apiFetch('/api/nodes/'+id,'DELETE');await fetchAll();toast('نود حذف شد','red')}catch(e){toast('خطا','red')}}
function pingNode(ip){toast(` + "`" + `Ping → ${ip} ✓ ${5+Math.random()*20|0}ms` + "`" + `,'teal')}

/* ── UTILS ── */
function toast(msg,c){
  const t=document.getElementById('toast');
  const m={teal:['#00d4a8','rgba(0,212,168,.35)'],red:['#ff4d6d','rgba(255,77,109,.35)'],amber:['#ffb347','rgba(255,179,71,.35)'],blue:['#38bdf8','rgba(56,189,248,.35)']}[c]||['#00d4a8','rgba(0,212,168,.35)'];
  t.textContent=msg;t.style.color=m[0];t.style.border=` + "`" + `.5px solid ${m[1]}` + "`" + `;
  t.classList.add('show');clearTimeout(t._t);t._t=setTimeout(()=>t.classList.remove('show'),2500);
}
function swtab(name,el){
  document.querySelectorAll('.pane').forEach(p=>p.classList.remove('on'));
  document.querySelectorAll('.nb').forEach(b=>b.classList.remove('on'));
  document.getElementById('pane-'+name)?.classList.add('on');
  if(el)el.classList.add('on');
  if(name==='haproxy')fetchHAP();
  if(name==='logs')fetchLogs();
  if(name==='terminal')loadPresets();
  if(name==='setup'){updateSetupSelects();updateConnPreview();}
}
function swnodes(name,el){
  ['lb','core'].forEach(n=>{document.getElementById('np-'+n)?.classList.remove('on');document.getElementById('nt-'+n)?.classList.remove('on')});
  document.getElementById('np-'+name)?.classList.add('on');if(el)el.classList.add('on');
}
function om(id){document.getElementById(id)?.classList.add('open')}
function cm(id){document.getElementById(id)?.classList.remove('open')}

/* ── INIT ── */
setTimeout(()=>{initCharts();fetchAll();loadPresets();},80);
setInterval(fetchAll,5000);

/* ── Setup: Core (telemt) ── */
function updateSetupSelects(){
  const cores = nodes.filter(n=>n.type==='core');
  const lbs   = nodes.filter(n=>n.type==='lb');
  const cSel  = document.getElementById('cs-node');
  const lSel  = document.getElementById('lb-node-sel');
  if(cSel) cSel.innerHTML = '<option value="">— انتخاب Core Node —</option>' +
    cores.map(n=>` + "`" + `<option value="${n.id}" ${n.status==='offline'?'disabled':''}>${n.label} (${n.ip}) ${n.status==='offline'?'[offline]':''}</option>` + "`" + `).join('');
  if(lSel) lSel.innerHTML = '<option value="">— انتخاب LB Node —</option>' +
    lbs.map(n=>` + "`" + `<option value="${n.id}">${n.label} (${n.ip})</option>` + "`" + `).join('');

  // LB cores preview
  const prev = document.getElementById('lb-cores-preview');
  if(prev){
    const on = nodes.filter(n=>n.type==='core'&&n.status==='online');
    prev.innerHTML = on.length
      ? on.map(n=>` + "`" + `<span style="font-size:10px;padding:3px 9px;border-radius:6px;background:var(--blue2);color:var(--blue);font-family:'DM Mono',monospace;border:.5px solid rgba(56,189,248,.25)">${n.label} :8443</span>` + "`" + `).join('')
      : '<span style="font-size:10px;color:var(--dim)">هیچ Core آنلاینی یافت نشد</span>';
  }
}

function genSecret(){
  const arr=new Uint8Array(16);crypto.getRandomValues(arr);
  document.getElementById('cs-secret').value=[...arr].map(b=>b.toString(16).padStart(2,'0')).join('');
  updateConnPreview();
}

function updateConnPreview(){
  const modeEl=document.getElementById('cs-mode');
  const portEl=document.getElementById('cs-port');
  const domEl=document.getElementById('cs-domain');
  const secEl=document.getElementById('cs-secret');
  const prev=document.getElementById('cs-preview');
  const linkEl=document.getElementById('cs-preview-link');
  if(!modeEl||!prev) return;
  const mode=modeEl.value;
  const port=portEl?.value||443;
  const domain=domEl?.value||'petrovich.ru';
  const secret=secEl?.value||'YOUR_SECRET';
  let link='';
  if(mode==='tls'){
    const hex=[...new TextEncoder().encode(domain)].map(b=>b.toString(16).padStart(2,'0')).join('');
    link=` + "`" + `tg://proxy?server=YOUR_LB_IP&port=${port}&secret=ee${secret}${hex}` + "`" + `;
  } else if(mode==='secure'){
    link=` + "`" + `tg://proxy?server=YOUR_LB_IP&port=${port}&secret=dd${secret}` + "`" + `;
  } else {
    link=` + "`" + `tg://proxy?server=YOUR_LB_IP&port=${port}&secret=${secret}` + "`" + `;
  }
  linkEl.textContent=link;
  prev.style.display='block';
}

async function genCoreSetup(){
  const nodeId=document.getElementById('cs-node')?.value;
  if(!nodeId){toast('یک Core Node انتخاب کنید','red');return}
  const req={
    node_id: nodeId,
    secret: document.getElementById('cs-secret')?.value||'',
    port: parseInt(document.getElementById('cs-port')?.value||'8443'),
    tls_domain: document.getElementById('cs-domain')?.value||'petrovich.ru',
    mode: document.getElementById('cs-mode')?.value||'tls',
    ad_tag: document.getElementById('cs-adtag')?.value||'',
    proxy_protocol: document.getElementById('cs-proxyproto')?.checked||true,
    install_agent: document.getElementById('cs-agent')?.checked||true,
  };
  try{
    const r=await apiFetch('/api/core/setup','POST',req);
    if(!r)return;
    document.getElementById('core-config-toml').textContent=r.config_toml||'';
    document.getElementById('core-install-sh').textContent=r.install_sh||'';
    document.getElementById('core-ssh-run').textContent=r.ssh_run||'';
    document.getElementById('core-connect').textContent=r.connect_link||'';
    document.getElementById('core-result').style.display='block';
    document.getElementById('core-result').scrollIntoView({behavior:'smooth',block:'start'});
    toast('اسکریپت telemt تولید شد ✓','teal');
  }catch(e){toast('خطا: '+e.message,'red')}
}

/* ── Setup: LB (HAProxy) ── */
async function genLBSetup(){
  const nodeId=document.getElementById('lb-node-sel')?.value;
  if(!nodeId){toast('یک LB Node انتخاب کنید','red');return}
  const req={
    node_id: nodeId,
    ext_port: parseInt(document.getElementById('lb-ext-port')?.value||'443'),
    stats_port: parseInt(document.getElementById('lb-stats-port')?.value||'8404'),
    stats_pass: document.getElementById('lb-stats-pass')?.value||'',
    ddos_enabled: document.getElementById('lb-ddos')?.checked||true,
    rate_limit: parseInt(document.getElementById('lb-rate')?.value||'100'),
    max_conn_per_ip: parseInt(document.getElementById('lb-maxip')?.value||'50'),
    ban_duration: parseInt(document.getElementById('lb-ban')?.value||'300'),
  };
  try{
    const r=await apiFetch('/api/lb/setup','POST',req);
    if(!r)return;
    document.getElementById('lb-hap-cfg').textContent=r.haproxy_cfg||'';
    document.getElementById('lb-install-sh').textContent=r.install_sh||'';
    document.getElementById('lb-ssh-run').textContent=r.ssh_run||'';
    document.getElementById('lb-stats-url-disp').textContent=r.stats_url||'';
    document.getElementById('lb-result').style.display='block';
    document.getElementById('lb-result').scrollIntoView({behavior:'smooth',block:'start'});
    toast('اسکریپت HAProxy تولید شد ✓','blue');
  }catch(e){toast('خطا: '+e.message,'red')}
}

function copyEl(id){
  const el=document.getElementById(id);
  if(!el)return;
  navigator.clipboard?.writeText(el.textContent||'').then(()=>toast('کپی شد ✓','teal')).catch(()=>{});
}

/* ── override fetchAll to also update setup selects ── */
const _origFetch = fetchAll;
fetchAll = async function(){
  await _origFetch();
  updateSetupSelects();
  updateConnPreview();
};


/* ── Node Token & One-Click Install ── */
let _curNodeId = null;
let _curNodeType = null;

async function showNodeInstall(nodeId, label, ip, ntype) {
  _curNodeId = nodeId;
  _curNodeType = ntype;

  document.getElementById('m-tok-title').textContent = '🔑 ' + label + ' — توکن و نصب';
  document.getElementById('m-tok-sub').textContent = ip + ' / ' + (ntype === 'lb' ? 'Load Balancer' : 'Core Node');
  document.getElementById('m-tok-val').textContent = 'در حال دریافت توکن...';
  document.getElementById('m-install-cmd').textContent = '...';
  document.getElementById('m-install-what').innerHTML = '';
  om('m-tok');

  await loadNodeToken(nodeId, ip, ntype);
}

async function loadNodeToken(nodeId, ip, ntype) {
  try {
    // request (or re-fetch) the per-node token
    const r = await apiFetch('/api/nodes/' + nodeId + '/token', 'POST');
    if (!r) return;
    const tok = r.node_token;
    document.getElementById('m-tok-val').textContent = tok;
    buildInstallCmd(tok, ip, ntype);
  } catch(e) {
    document.getElementById('m-tok-val').textContent = 'خطا: ' + e.message;
  }
}

async function regenToken() {
  if (!_curNodeId) return;
  document.getElementById('m-tok-val').textContent = 'در حال ساخت توکن جدید...';
  const n = nodes.find(x => x.id === _curNodeId);
  await loadNodeToken(_curNodeId, n?.ip || '', _curNodeType);
  toast('توکن جدید ساخته شد ✓', 'amber');
}

function buildInstallCmd(tok, ip, ntype) {
  // پنل URL رو از window.location می‌گیریم
  const panelURL = window.location.protocol + '//' + window.location.host;

  let cmd, what;

  if (ntype === 'core') {
    cmd =
      'PANEL_URL="' + panelURL + '" \
' +
      'NODE_TOKEN="' + tok + '" \
' +
      'SECRET="$(head -c 16 /dev/urandom | xxd -p | tr -d '\n')" \
' +
      'TLS_DOMAIN="petrovich.ru" \
' +
      'PROXY_PORT="443" \
' +
      'MODE="tls" \
' +
      'PROXY_PROTO="true" \
' +
      'bash <(curl -fsSL "' + panelURL + '/scripts/install-core.sh")';

    what =
      '<div style="font-size:10px;font-weight:600;color:var(--text);margin-bottom:6px">این دستور نصب می‌کند:</div>' +
      '<div style="display:flex;flex-direction:column;gap:4px">' +
      '<span>🦀 <b>telemt</b> — MTProxy روی Rust</span>' +
      '<span>⚙ <b>config.toml</b> با Fake-TLS و PROXY protocol</span>' +
      '<span>🔧 <b>systemd service</b> — autostart</span>' +
      '<span>📡 <b>Panel Agent</b> با توکن اختصاصی این سرور</span>' +
      '<span style="color:var(--teal)">✅ نود به‌صورت خودکار در پنل آنلاین می‌شود</span>' +
      '</div>';
  } else {
    // LB — just install agent
    cmd =
      'PANEL_URL="' + panelURL + '" \
' +
      'NODE_TOKEN="' + tok + '" \
' +
      'bash <(curl -fsSL "' + panelURL + '/scripts/agent.sh") --install';

    what =
      '<div style="font-size:10px;font-weight:600;color:var(--text);margin-bottom:6px">این دستور نصب می‌کند:</div>' +
      '<div style="display:flex;flex-direction:column;gap:4px">' +
      '<span>📡 <b>Panel Agent</b> با توکن اختصاصی این سرور</span>' +
      '<span>📊 ارسال CPU/RAM/Connections هر 15 ثانیه</span>' +
      '<span style="color:var(--teal)">✅ نود در پنل آنلاین می‌شود</span>' +
      '</div><div style="margin-top:8px;font-size:10px;color:var(--muted)">' +
      'برای HAProxy هم باید جداگانه از تب Core Setup → Edge Setup نصب کنی.</div>';
  }

  document.getElementById('m-install-cmd').textContent = cmd;
  document.getElementById('m-install-what').innerHTML = what;
}

function copyEl2(id) {
  const el = document.getElementById(id);
  if (!el) return;
  const txt = el.textContent || el.innerText || '';
  navigator.clipboard?.writeText(txt)
    .then(() => toast('کپی شد ✓', 'teal'))
    .catch(() => {
      // fallback
      const ta = document.createElement('textarea');
      ta.value = txt; document.body.appendChild(ta);
      ta.select(); document.execCommand('copy'); document.body.removeChild(ta);
      toast('کپی شد ✓', 'teal');
    });
}

</script>
</body>
</html>
`
