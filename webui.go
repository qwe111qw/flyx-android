package main

const page = `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><title>FlyxAgg</title>
<style>
:root{--bg:#0b1020;--panel:rgba(255,255,255,.05);--line:rgba(255,255,255,.09);--txt:#e6edf7;--mut:#8fa0bd;--acc:#38bdf8;--acc2:#6366f1;--ok:#22c55e;--bad:#ef4444}
*{box-sizing:border-box}body{margin:0;font-family:"Segoe UI","Microsoft YaHei UI",system-ui;background:radial-gradient(1200px 600px at 20% -10%,#1e3a8a33,transparent),radial-gradient(900px 500px at 110% 10%,#7c3aed22,transparent),var(--bg);color:var(--txt);height:100vh;overflow:hidden}
.app{display:flex;height:100vh}
.side{width:210px;padding:22px 16px;border-right:1px solid var(--line);background:linear-gradient(180deg,#0f172acc,#0b1020cc)}
.logo{display:flex;align-items:center;gap:10px;font-weight:700;font-size:18px;letter-spacing:.5px;margin-bottom:26px}
.dot{width:32px;height:32px;border-radius:10px;background:linear-gradient(135deg,var(--acc),var(--acc2));box-shadow:0 0 18px #38bdf855}
.nav{display:flex;flex-direction:column;gap:6px}.nav button{border:0;background:transparent;color:var(--mut);text-align:left;padding:10px 12px;border-radius:10px;cursor:pointer;font-size:14px;transition:.15s}
.nav button.on,.nav button:hover{background:linear-gradient(90deg,#38bdf822,#6366f122);color:var(--txt)}
.main{flex:1;padding:20px 24px;overflow:auto}
.top{display:flex;align-items:center;justify-content:space-between;margin-bottom:16px}
h2{margin:0;font-size:20px;font-weight:600}
.pill{padding:6px 12px;border-radius:999px;font-size:12px;border:1px solid var(--line);background:var(--panel)}
.pill.ok{border-color:#22c55e55;color:#86efac}.pill.bad{border-color:#ef444455;color:#fca5a5}
.grid{display:grid;grid-template-columns:repeat(4,1fr);gap:14px;margin-bottom:16px}
.card{background:var(--panel);border:1px solid var(--line);border-radius:14px;padding:14px 16px;backdrop-filter:blur(8px)}
.card .k{font-size:12px;color:var(--mut);margin-bottom:6px}.card .v{font-size:16px;font-weight:600}
.btn{border:1px solid var(--line);background:var(--panel);color:var(--txt);padding:8px 14px;border-radius:10px;cursor:pointer;font-size:13px;transition:.15s}
.btn:hover{border-color:var(--acc);box-shadow:0 0 12px #38bdf833}
.btn.primary{background:linear-gradient(135deg,var(--acc),var(--acc2));border:0;color:#04121f;font-weight:700}
.row{display:flex;gap:10px;align-items:center;margin-bottom:12px}
input,textarea,select{width:100%;background:#111a2e;border:1px solid var(--line);border-radius:10px;color:var(--txt);padding:10px 12px;font-size:13px;outline:none}
input:focus,textarea:focus{border-color:var(--acc)}
.list{display:flex;flex-direction:column;gap:8px;margin-top:10px}
.item{display:flex;align-items:center;justify-content:space-between;padding:10px 12px;border:1px solid var(--line);border-radius:10px;background:var(--panel);cursor:pointer;transition:.15s}
.item:hover{border-color:var(--acc)}.item.on{border-color:var(--acc);background:#38bdf810}
.tag{font-size:11px;padding:2px 8px;border-radius:999px;background:#ffffff10;color:var(--mut)}
.mono{font-family:ui-monospace,Consolas,monospace;font-size:12px;white-space:pre-wrap;background:#0a1020;border:1px solid var(--line);border-radius:10px;padding:12px;height:240px;overflow:auto}
.hidden{display:none}

/* layout polish */
.side{background:linear-gradient(180deg,#0e1628ee,#080d1aee);backdrop-filter:blur(14px)}
.logo{font-size:19px;letter-spacing:.8px}
.logo .dot{background:conic-gradient(from 180deg,var(--acc),var(--acc2),var(--acc));animation:glow 4s linear infinite}
@keyframes glow{to{filter:hue-rotate(360deg)}}
.nav button{position:relative;border:1px solid transparent}
.nav button.on{border-color:#38bdf833;background:linear-gradient(90deg,#38bdf826,#6366f118);box-shadow:0 0 18px #38bdf822}
.nav button.on::before{content:"";position:absolute;left:4px;top:22%;height:56%;width:3px;border-radius:3px;background:linear-gradient(180deg,var(--acc),var(--acc2))}
.top{padding-bottom:12px;border-bottom:1px solid var(--line)}
.card{transition:.2s;box-shadow:0 4px 24px #00000033}
.card:hover{transform:translateY(-2px);border-color:#38bdf844;box-shadow:0 10px 30px #38bdf81a}
.grid{grid-template-columns:repeat(4,1fr)}
.card .v{letter-spacing:.2px}
.btn{border-radius:12px;font-weight:600}
.btn.primary{background:linear-gradient(135deg,#22d3ee,#6366f1);color:#04121f;box-shadow:0 4px 16px #22d3ee44}
.btn.primary:hover{filter:brightness(1.08)}
.item{border-radius:12px;background:linear-gradient(180deg,#ffffff0a,#ffffff03)}
.item.on{box-shadow:0 0 0 1px #38bdf8aa,0 0 18px #38bdf822}
.pill{transition:.2s}
.mono{background:linear-gradient(180deg,#0a1020,#0b1224)}
#chart{display:block;border-radius:10px;background:linear-gradient(180deg,#0d1526,#0a1020);border:1px solid var(--line)}
::-webkit-scrollbar{width:8px;height:8px}::-webkit-scrollbar-thumb{background:#243046;border-radius:8px}
</style></head><body>
<div class="app">
  <div class="side">
    <div class="logo"><div class="dot"></div>FlyxAgg</div>
    <div class="nav">
      <button class="on" data-t="home">概览</button>
      <button data-t="login">账号登录</button>
      <button data-t="subs">订阅管理</button>
      <button data-t="nodes">节点选择</button>
      <button data-t="iptest">IP / 测试</button>
      <button data-t="logs">运行日志</button>
      <button data-t="rules">规则管理</button>
      <button data-t="settings">设置</button>
    </div>
  </div>
  <div class="main">
    <div class="top"><h2 id="title">概览 <span style="font-size:12px;color:#64748b;font-weight:400">v2.0</span></h2><span class="pill" id="status">加载中…</span></div>

    <div id="home">
      <div class="grid">
        <div class="card"><div class="k">实时网速</div><div class="v" id="speed">↑ 0 B/s · ↓ 0 B/s</div></div>
        <div class="card"><div class="k">CPU / 内存</div><div class="v" id="sysinfo">-</div></div>
        <div class="card"><div class="k">内核</div><div class="v" id="k">-</div></div>
        <div class="card"><div class="k">模式</div><div class="v" id="m">-</div></div>
        <div class="card"><div class="k">出口 IP</div><div class="v" id="ip">-</div></div>
        <div class="card"><div class="k">系统 DNS</div><div class="v" id="dns" style="font-size:12px">-</div></div>
      </div>
      <div class="row">
        <button class="btn primary" onclick="connectNow()">连接</button>
        <button class="btn" onclick="disconnectNow()">断开</button>
        <button class="btn" onclick="checkIP()">出口 IP 检测</button>
        <button class="btn" onclick="checkDNS()">DNS 泄露检测</button>
      </div>
      <div class="card" style="margin-top:8px" id="chartcard">
        <div class="k">流量 <label style="float:right;font-weight:400"><input type="checkbox" id="chartToggle" style="width:auto" onchange="toggleChart()"> 显示曲线</label></div>
        <div class="v" id="traffic">↑ 0 B · ↓ 0 B</div>
        <canvas id="chart" width="1200" height="160" style="width:100%;height:150px;margin-top:8px"></canvas>
      </div>
    </div>

    <div id="login" class="hidden">
      <div class="row"><input id="pbase" placeholder="面板地址，例如 http://141.11.133.74:8090"></div>
      <div class="row"><input id="puser" placeholder="用户名"><input id="ppass" type="password" placeholder="密码"></div>
      <div class="row"><button class="btn primary" onclick="panelLogin()">登录</button><span class="pill" id="ploginstat">未登录</span></div>
      <div id="psubs" class="list"></div>
    </div>
    <div id="subs" class="hidden">
      <div class="row"><input id="url" placeholder="订阅地址（Clash YAML）"><button class="btn primary" onclick="importSub()">导入订阅</button></div>
      <div class="row"><input id="subname" placeholder="保存名称（可选）"><button class="btn" onclick="saveSub()">保存订阅</button></div>
      <div id="sublist" class="list"></div>
    </div>

    <div id="nodes" class="hidden">
      <div class="row"><select id="kernel" onchange="setMode()"><option value="mihomo">mihomo 内核</option><option value="sing-box">sing-box 内核</option></select>
      <select id="mode" onchange="setMode()"><option value="rule">规则模式</option><option value="global">全局模式</option><option value="direct">直连模式</option></select>
      <button class="btn primary" onclick="connectNow()">连接</button>
      <button class="btn" onclick="testAll()">测速全部</button></div>
      <div id="nodelist" class="list"></div>
    </div>

    <div id="iptest" class="hidden">
      <div class="grid">
        <div class="card"><div class="k">出口 IPv4</div><div class="v" id="ip4">-</div></div>
        <div class="card"><div class="k">出口 IPv6</div><div class="v" id="ip6">-</div></div>
      </div>
      <div class="row">
        <button class="btn primary" onclick="testIP4()">检测 IPv4</button>
        <button class="btn" onclick="testIP6()">检测 IPv6</button>
        <button class="btn" onclick="checkDNS2()">DNS 泄露检测</button>
        <button class="btn" onclick="testCurrentDelay()">测试当前节点延迟</button>
      </div>
      <div class="card" style="margin-top:10px"><div class="k">DNS</div><div class="v" style="font-size:13px" id="dns2">-</div></div>
      <div class="card"><div class="k">当前节点延迟</div><div class="v" id="curdelay">-</div></div>
    </div>
    <div id="logs" class="hidden">
      <div class="card" style="margin-bottom:10px"><div class="k">实时连接（目标 IP / 协议 / 上下行数据）</div><div id="conns" style="font-size:12px"></div></div>
      <div class="mono" id="logbox"></div>
    </div>
    <div id="rules" class="hidden">
      <div class="card" style="margin-bottom:12px"><div class="k">规则来源（仅规则模式使用）</div>
        <div class="row" style="margin-top:8px"><label><input type="radio" name="rulesrc" value="subscription" style="width:auto" onchange="ruleSrcChanged()" checked> 跟随订阅规则</label>
        <label><input type="radio" name="rulesrc" value="custom" style="width:auto" onchange="ruleSrcChanged()"> 使用自定义规则</label></div>
      </div>
      <div class="card"><div class="k">自定义规则（Clash 语法，每行一条，示例：DOMAIN-SUFFIX,google.com,PROXY / IP-CIDR,8.8.8.0/24,DIRECT / MATCH,PROXY）</div>
        <textarea id="ruletext" rows="12" style="margin-top:8px;font-family:ui-monospace,Consolas,monospace"></textarea>
        <div class="row" style="margin-top:8px"><button class="btn primary" onclick="saveRulesUI()">保存并应用</button><span class="pill" id="rulestat">-</span></div>
      </div>
      <div class="card" style="margin-top:12px"><div class="k">自定义节点配置（每行一个节点链接，支持 ss:// vless:// vmess:// trojan:// hysteria2:// tuic:// anytls:// socks5:// http://，也支持 Clash 节点行 {name: 我的节点, type: ss, server: x.x.x.x, port: 443, ...}）</div>
        <textarea id="nodetext" rows="5" style="margin-top:8px;font-family:ui-monospace,Consolas,monospace" placeholder="ss://...&#10;socks5://user:pass@1.2.3.4:1080&#10;{name: 我的节点, type: ss, server: 1.2.3.4, port: 443, cipher: aes-256-gcm, password: x}"></textarea>
        <div class="row" style="margin-top:8px"><button class="btn" onclick="convertNodes()">识别/转换节点</button><span class="pill" id="nodestat">未识别</span></div>
        <div id="nodelist2" class="list"></div>
      </div>
      <div class="card" style="margin-top:12px"><div class="k">域名分组（单独保存，然后为每个域名组选择指向的节点）</div>
        <div class="row" style="margin-top:8px">
          <input id="dname" placeholder="分组名称，如 ChatGPT" style="max-width:200px">
          <input id="ddomains" placeholder="域名，多个用逗号分隔：chatgpt.com,openai.com">
          <select id="dnode" style="max-width:200px"></select>
          <button class="btn" onclick="addDomainEntry()">添加</button>
        </div>
        <div id="dlist" class="list"></div>
        <div class="k" style="margin-top:6px">各域名组可选择上面「自定义节点」里的节点，也可选订阅里的节点；保存后生效并持久化到 rules.json。</div>
      </div>
    </div>
    <div id="settings" class="hidden">
      <div class="row"><label><input type="checkbox" id="autostart" onchange="setAutostart()" style="width:auto"> 开机自启动</label></div>
      <div class="card"><div class="k">恢复上次连接</div><div class="v" style="font-size:13px">退出时若处于已连接状态，下次启动会自动恢复内核、选中节点并重新开启系统代理。</div></div>
      <div class="row"><button class="btn" style="border-color:#ef444488;color:#fca5a5" onclick="clearOldData()">清理旧数据</button><span class="pill" id="clearstat">清除订阅/规则/状态/缓存</span></div>
      <div class="card" style="margin-top:10px"><div class="k">配置位置</div><div class="v" style="font-size:13px">%APPDATA%\flyxwin\（subs.json 订阅、state.json 状态）</div></div>
    </div>
  </div>
</div>
<script>
const $=s=>document.getElementById(s);
let view='home';
let delays={};
async function testAll(){
  const n=await fetch('/api/nodes').then(r=>r.json());
  for(const name of (n.nodes||[])){
    try{const d=await fetch('/api/delay?name='+encodeURIComponent(name)).then(r=>r.json());delays[name]=d.delay||-1;}catch(e){delays[name]=-1;}
    const nl=$('nodelist');nl.dataset.sig='';
  }
  refresh();
}
document.querySelectorAll('.nav button').forEach(b=>b.onclick=()=>{view=b.dataset.t;document.querySelectorAll('.nav button').forEach(x=>x.classList.toggle('on',x===b));['home','login','subs','nodes','iptest','logs','rules','settings'].forEach(v=>$(v).classList.toggle('hidden',v!==view));$('title').textContent=b.textContent;});
async function api(p,msg){const r=await fetch(p,{method:'POST'});if(!r.ok)alert('操作失败: '+(await r.text()));refresh();}
function log(t){console.log(t)}
async function refresh(){
 try{
  const s=await fetch('/api/status').then(r=>r.json());
  $('status').textContent=s.connected?'已连接':(s.running?'已导入待连接':'未连接');
  $('status').className='pill '+(s.connected?'ok':'bad');
  $('k').textContent=s.kernel==='sing-box'?'sing-box':'mihomo';
  const m={rule:'规则模式',global:'全局模式',direct:'直连模式'}[s.mode]||s.mode;
  $('m').textContent=m; $('kernel').value=s.kernel; $('mode').value=s.mode;
  if(s.connected && !ipChecked){ipChecked=true;checkIP();}
 }catch(e){}
 try{
  const n=await fetch('/api/nodes').then(r=>r.json());
  const nl=$('nodelist'); if(n.nodes && n.nodes.length){
   const sig=n.nodes.join('|')+'#'+n.now;
   if(nl.dataset.sig!==sig){nl.dataset.sig=sig;nl.innerHTML='';n.nodes.forEach(name=>{
    const d=document.createElement('div');d.className='item'+(n.now===name?' on':'');d.innerHTML='<span>'+name+'</span><span><span class="tag">'+(delays[name]!=null ? (delays[name]>0?delays[name]+' ms':'超时') : '点击切换') +'</span> <button class="btn" style="padding:3px 8px;font-size:11px" onclick="event.stopPropagation();testLatency(\''+name.replace(/'/g,"\\'")+'\')">测速</button></span>';
    d.onclick=()=>fetch('/api/select',{method:'POST',body:JSON.stringify({name})}).then(r=>{if(!r.ok)alert('切换失败: '+r.statusText);refresh();});nl.appendChild(d);});}
  }
 }catch(e){}
 try{
  const t=await fetch('/api/traffic').then(r=>r.json());
  const f=b=>b>1048576?(b/1048576).toFixed(1)+' MB':(b>1024?(b/1024).toFixed(1)+' KB':b+' B');
  $('traffic').textContent='↑ '+f(t.uploadTotal||0)+' · ↓ '+f(t.downloadTotal||0);
 }catch(e){}
 try{
  const l=await fetch('/api/logs').then(r=>r.json());
  $('logbox').textContent=(l||[]).slice(-200).join('\n');
 }catch(e){}
}
let ipChecked=false;
async function checkIP(){const r=await fetch('/api/ip');$('ip').textContent=r.ok?await r.text():'检测失败';if(r.ok)ipChecked=true;}
async function connectNow(){const r=await fetch('/api/connect',{method:'POST'});if(!r.ok){alert('连接失败: '+await r.text());return;} $('status').textContent='已连接';$('status').className='pill ok';checkIP();setTimeout(checkIP,1500);refresh();}
async function disconnectNow(){const r=await fetch('/api/disconnect',{method:'POST'});$('status').textContent='未连接';$('ip').textContent='-';ipChecked=false;refresh();}
async function checkDNS(){const r=await fetch('/api/dns');$('dns').textContent=await r.text();}
async function importSub(){const url=$('url').value;const r=await fetch('/api/import',{method:'POST',body:JSON.stringify({url})});if(!r.ok){alert(await r.text());return;} try{const n=await fetch('/api/nodes').then(r=>r.json());delays={};}catch(e){} alert('导入成功，可在「节点选择」中选择节点并连接');refresh();}
async function saveSub(){await fetch('/api/subs',{method:'POST',body:JSON.stringify({name:$('subname').value||$('url').value,url:$('url').value})});loadSubs();}
async function loadSubs(){const subs=await fetch('/api/subs').then(r=>r.json());const el=$('sublist');el.innerHTML='';(subs||[]).forEach(s=>{const d=document.createElement('div');d.className='item';d.innerHTML='<span>'+s.name+'</span><span class="tag">使用</span>';d.onclick=()=>{$('url').value=s.url;api('/api/import','导入中')};el.appendChild(d);});}
async function testIP4(){const r=await fetch('/api/ip');$('ip4').textContent=r.ok?await r.text():'检测失败';}
async function testIP6(){const r=await fetch('/api/ip6');$('ip6').textContent=r.ok?await r.text():'无 IPv6 出口';}
async function checkDNS2(){const r=await fetch('/api/dns');$('dns2').textContent=await r.text();}
async function testCurrentDelay(){const n=await fetch('/api/nodes').then(r=>r.json());const name=n.now;if(!name){$('curdelay').textContent='没有选中节点';return;}const r=await fetch('/api/delay?name='+encodeURIComponent(name));const d=await r.json();$('curdelay').textContent=d.delay?d.delay+' ms':'超时';}
async function panelLogin(){
 const base=$('pbase').value.trim(), user=$('puser').value.trim(), pass=$('ppass').value;
 $('ploginstat').textContent='登录中…';
 const r=await fetch('/api/panel/login',{method:'POST',body:JSON.stringify({base,username:user,password:pass})});
 if(!r.ok){$('ploginstat').textContent='登录失败';alert(await r.text());return;}
 const data=await r.json();
 $('ploginstat').textContent='已登录 · 订阅 '+(data.subscriptions||[]).length+' 个 · 融合组 '+(data.groups||0)+' 个';
 const el=$('psubs'); el.innerHTML='';
 (data.subscriptions||[]).forEach(s=>{
   const d=document.createElement('div'); d.className='item';
   d.innerHTML='<span>'+s.name+'</span><span class="tag">点击导入</span>';
   d.onclick=async()=>{ $('url').value=s.url; const rr=await fetch('/api/import',{method:'POST',body:JSON.stringify({url:s.url})}); if(!rr.ok){alert(await rr.text());return;} await fetch('/api/subs',{method:'POST',body:JSON.stringify({name:s.name,url:s.url})}); refresh(); loadSubs(); alert('导入成功：'+s.name); };
   el.appendChild(d);
 });
}
function ruleSrcChanged(){}
async function convertNodes(){
 const r=await fetch('/api/rules/parse',{method:'POST',body:JSON.stringify({nodes:$('nodetext').value||''})});
 if(!r.ok){$('nodestat').textContent='识别失败';alert(await r.text());return;}
 const arr=await r.json(); $('nodestat').textContent='已识别 '+arr.length+' 个节点';
 extraNodeNames=arr.map(n=>n.name); if(typeof renderDomains==='function') renderDomains();
 const el=$('nodelist2'); el.innerHTML='';
 arr.forEach((n,idx)=>{const d=document.createElement('div'); d.className='item'; d.innerHTML='<span>'+n.name+'</span><span class="tag">'+n.type+' · '+(n.server||'')+':'+(n.port||'')+'</span> <button class="btn" style="padding:3px 8px;font-size:11px">删除</button>'; d.querySelector('button').onclick=()=>{const lines=($('nodetext').value||'').split('\n').filter(l=>l.trim()); lines.splice(idx,1); $('nodetext').value=lines.join('\n'); convertNodes();}; el.appendChild(d);});
}
async function loadRulesUI(){
 try{const r=await fetch('/api/rules').then(x=>x.json());
  document.querySelectorAll('input[name=rulesrc]').forEach(x=>{x.checked=(x.value===r.source);});
  $('ruletext').value=r.lines||''; $('nodetext').value=r.nodes||''; $('rulestat').textContent='来源: '+(r.source==='custom'?'自定义':'订阅');
  domainEntries=r.domains||[];
  extraNodeNames=(r.customNodes||[]).slice();
  renderDomains();
  if((r.nodes||'').trim()) convertNodes();
 }catch(e){}
}
let domainEntries=[];
async function addDomainEntry(){
 const name=$('dname').value.trim()||('组'+(domainEntries.length+1));
 const domains=$('ddomains').value.trim();
 if(!domains){alert('请填写域名');return;}
 domainEntries.push({name,domains,node:$('dnode').value||''});
 $('dname').value='';$('ddomains').value='';renderDomains();
}
function removeDomainEntry(i){domainEntries.splice(i,1);renderDomains();}
function setDomainNode(i,v){domainEntries[i].node=v;renderDomains();}
function renderDomains(){
 const el=$('dlist'); if(!el) return; el.innerHTML='';
 if(!domainEntries.length){el.innerHTML='<span style="color:#64748b;font-size:12px">还没有域名组</span>';return;}
 domainEntries.forEach((e,i)=>{
   const d=document.createElement('div'); d.className='item';
   const opts=[''].concat(allNodeNames());
   const sel=document.createElement('select'); sel.style.maxWidth='200px';
   opts.forEach(o=>{const op=document.createElement('option');op.value=o;op.textContent=o||'选择节点';if(o===e.node)op.selected=true;sel.appendChild(op);});
   sel.onchange=()=>{domainEntries[i].node=sel.value;renderDomains();};
   const left=document.createElement('span'); left.innerHTML='<b>'+e.name+'</b> <span class="tag">'+e.domains+'</span>';
   const right=document.createElement('span'); right.style.display='flex'; right.style.gap='6px';
   const del=document.createElement('button'); del.className='btn'; del.textContent='删除'; del.style.cssText='padding:3px 8px;font-size:11px'; del.onclick=()=>removeDomainEntry(i);
   right.appendChild(sel); right.appendChild(del);
   d.appendChild(left); d.appendChild(right); el.appendChild(d);
 });
}
let extraNodeNames=[];
function allNodeNames(){
 const set=new Set();
 extraNodeNames.forEach(n=>set.add(n));
 Object.keys(delays||{}).forEach(n=>set.add(n));
 return Array.from(set);
}
async function saveRulesUI(){
 const src=document.querySelector('input[name=rulesrc]:checked')?.value||'subscription';
 // 收集列表里最新选择（renderDomains 已同步）
 const r=await fetch('/api/rules',{method:'POST',body:JSON.stringify({source:src,lines:$('ruletext').value,nodes:$('nodetext').value,domains:domainEntries})});
 if(!r.ok){alert('保存失败: '+await r.text());return;}
 $('rulestat').textContent=await r.text();refresh();
}
async function clearOldData(){
 if(!confirm('确定清理旧数据？将清除已保存订阅、规则、状态、缓存并断开当前连接')) return;
 const r=await fetch('/api/clear',{method:'POST'});
 if(!r.ok){alert('清理失败: '+await r.text());return;}
 try{localStorage.clear();}catch(e){}
 $('clearstat').textContent=await r.text(); $('ip').textContent='-'; ipChecked=false; refresh(); loadSubs();
}
async function setAutostart(){await fetch('/api/autostart',{method:'POST',body:JSON.stringify({enable:$('autostart').checked})});}
async function loadAutostart(){try{const t=await fetch('/api/autostart').then(r=>r.text());$('autostart').checked=(t==='true');}catch(e){}}
const traffic=[{u:0,d:0},{u:0,d:0}];
let chartOn=localStorage.getItem('chartOn')!=='0';
function toggleChart(){chartOn=$('chartToggle').checked;localStorage.setItem('chartOn',chartOn?'1':'0');const c=$('chart');if(c)c.style.display=chartOn?'block':'none';if(chartOn)drawChart();}
function applyChartToggle(){const t=$('chartToggle');if(t)t.checked=chartOn;const c=$('chart');if(c)c.style.display=chartOn?'block':'none';}
function drawChart(){
 const cv=$('chart'); if(!cv) return; const ctx=cv.getContext('2d'); const w=cv.width,h=cv.height;
 ctx.clearRect(0,0,w,h);
 const max=Math.max(1024,...traffic.map(t=>Math.max(t.u,t.d)))*1.2;
 const step=w/Math.max(1,traffic.length-1);
 const line=(key,color)=>{ctx.strokeStyle=color;ctx.lineWidth=2;ctx.beginPath();traffic.forEach((t,i)=>{const x=i*step;const y=h-10-(t[key]/max)*(h-25);i?ctx.lineTo(x,y):ctx.moveTo(x,y);});ctx.stroke();};
 line('d','#38bdf8'); line('u','#a78bfa');
}
let lastT={u:0,d:0};
async function refreshTraffic(){
 try{
  const t=await fetch('/api/traffic').then(r=>r.json());
  const du=Math.max(0,(t.uploadTotal||0)-lastT.u), dd=Math.max(0,(t.downloadTotal||0)-lastT.d);
  lastT={u:t.uploadTotal||0,d:t.downloadTotal||0};
  traffic.push({u:du,d:dd}); if(traffic.length>60) traffic.shift();
  const f=b=>b>1048576?(b/1048576).toFixed(1)+' MB':(b>1024?(b/1024).toFixed(1)+' KB':b+' B');
  $('traffic').textContent='↑ '+f(t.uploadTotal||0)+' · ↓ '+f(t.downloadTotal||0)+'   （实时 ↑'+f(du)+' ↓'+f(dd)+'）';
  $('speed').textContent='↑ '+fmtRate(du/2)+' · ↓ '+fmtRate(dd/2);
  if(chartOn) drawChart();
 }catch(e){}
}
const fmtRate=b=>b>1048576?(b/1048576).toFixed(2)+' MB/s':(b>1024?(b/1024).toFixed(1)+' KB/s':b+' B/s');
async function refreshSys(){
 try{const s=await fetch('/api/sysinfo').then(r=>r.json());
  $('sysinfo').textContent='CPU '+(s.cpuPercent||0).toFixed(0)+'% · 内存 '+(s.memPercent||0).toFixed(0)+'% · 本程序 '+(s.procMemMB||0).toFixed(0)+' MB';
 }catch(e){}
}
async function refreshConns(){
 try{
  const arr=await fetch('/api/connections').then(r=>r.json()); const el=$('conns'); if(!el) return;
  if(!arr||!arr.length){el.innerHTML='<span style="color:#64748b">暂无活动连接</span>';return;}
  el.innerHTML=arr.slice(0,30).map(function(c){return '<div style="display:flex;justify-content:space-between;border-bottom:1px solid #ffffff10;padding:4px 0"><span>'+(c.host||'-')+' <span class="tag">'+(c.network||'')+' / '+(c.type||'')+'</span></span><span>↑'+c.upload+' B ↓'+c.download+' B <span class="tag">'+(c.rule||'')+'</span></span></div>';}).join('');
 }catch(e){}
}
async function testLatency(name){const r=await fetch('/api/delay?name='+encodeURIComponent(name));const d=await r.json();delays[name]=d.delay||-1;$('nodelist').dataset.sig='';refresh();}
async function setMode(){await fetch('/api/mode',{method:'POST',body:JSON.stringify({mode:$('mode').value,kernel:$('kernel').value})});refresh();}
refresh();loadSubs();loadAutostart();loadRulesUI();applyChartToggle();setInterval(refresh,2000);setInterval(refreshTraffic,2000);setInterval(refreshConns,2000);setInterval(refreshSys,2000);
</script></body></html>`
