'use strict';
const $ = s => document.querySelector(s);
const $$ = s => Array.from(document.querySelectorAll(s));
const paths = {
  window:'M4 3h16q2 0 2 2v14q0 2-2 2H4q-2 0-2-2V5q0-2 2-2ZM2 9h20M6 6h.2M9 6h.2M12 6h.2',
  history:'M3 11a9 9 0 1 1 2 7M3 5v6h6M12 7v5l3 2',
  help:'M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0M9 9a3 3 0 1 1 4.7 2.5Q12 12.5 12 14M12 17h.01',
  moon:'M21 13.5A9.5 9.5 0 0 1 10.5 3 9.6 9.6 0 1 0 21 13.5Z',
  sun:'M17 12a5 5 0 1 1-10 0 5 5 0 1 1 10 0M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.4 1.4m11.2 11.2L19 19M5 19l1.4-1.4M17.6 6.4 19 5',
  link:'M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7L12 5M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7L12 19',
  clipboard:'M9 5H6a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7a2 2 0 0 0-2-2h-3M10 2h4q1 0 1 1v3q0 1-1 1h-4q-1 0-1-1V3q0-1 1-1Z',
  scan:'M3 8V5q0-2 2-2h3m8 0h3q2 0 2 2v3m0 8v3q0 2-2 2h-3M8 21H5q-2 0-2-2v-3M3 12h18',
  grid:'M4 3h5q1 0 1 1v5q0 1-1 1H4q-1 0-1-1V4q0-1 1-1ZM15 3h5q1 0 1 1v5q0 1-1 1h-5q-1 0-1-1V4q0-1 1-1ZM4 14h5q1 0 1 1v5q0 1-1 1H4q-1 0-1-1v-5q0-1 1-1Zm11 0h5q1 0 1 1v5q0 1-1 1h-5q-1 0-1-1v-5q0-1 1-1Z',
  image:'M5 3h14q2 0 2 2v14q0 2-2 2H5q-2 0-2-2V5q0-2 2-2ZM10 8.5a1.5 1.5 0 1 1-3 0 1.5 1.5 0 1 1 3 0ZM21 15l-5-5L5 21',
  video:'M4 5h10q2 0 2 2v10q0 2-2 2H4q-2 0-2-2V7q0-2 2-2ZM16 10l6-4v12l-6-4Z',
  audio:'M9 18V5l12-2v13M9 18a3.3 3 0 1 1-3.3-3H9M21 16a3.3 3 0 1 1-3.3-3H21M9 9l12-2',
  doc:'M6 2h8l5 5v13q0 2-2 2H6q-2 0-2-2V4q0-2 2-2ZM13 2v6h6M8 12h7m-7 4h6',
  font:'M4 7V4h16v3M12 4v16m-4 0h8',
  archive:'M3 3h18v5H3ZM5 8v13h14V8M10 12h4',
  code:'M7 7l-5 5 5 5M17 7l5 5-5 5M14 4l-4 16',
  other:'M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0M8 12h.01M12 12h.01M16 12h.01',
  search:'M18 10.5a7.5 7.5 0 1 1-15 0 7.5 7.5 0 1 1 15 0M16 16l5 5',
  list:'M3 5h1m4 0h13M3 12h1m4 0h13M3 19h1m4 0h13',
  download:'M12 3v12M7 10l5 5 5-5M3 15v4a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-4',
  folder:'M2 6q0-2 2-2h6l2 3h8q2 0 2 2v9q0 2-2 2H4q-2 0-2-2ZM2 10h20',
  check:'M4 12l5 5L20 6', x:'M6 6l12 12M18 6 6 18',
  left:'M15 6l-6 6 6 6',right:'M9 6l6 6-6 6',down:'M6 9l6 6 6-6',
  copy:'M9 9h12v12H9ZM5 15H3V3h12v2',play:'M6 4L19 12 6 20Z',
  shield:'M12 2l9 4v5q0 7-9 11Q3 18 3 11V6ZM8 12l3 3 5-6',
  spin:'M21 12a9 9 0 1 1-9-9',alert:'M12 8v5m0 3h.01M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0'
};
const icon = name => '<svg class="i '+(name==='spin'?'spin':'i-'+name)+'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="'+paths[name]+'"/></svg>';
$$('i[data-i]').forEach(el=>el.outerHTML=icon(el.dataset.i));
const kinds={all:['全部','#65748b'], image:['图片','#2684f3'],video:['视频','#915aee'], audio:['音频','#ef6195'],doc:['文档','#fa9533'],font:['字体','#13af9a'],archive:['压缩包','#e5a120'],code:['代码','#5476ee'],other:['其他','#7e8ba3']};
const colors={image:['#dff6ff','#c0dfff','#4099ed'],video:['#ecdfff','#cfbaff','#8b62e3'],audio:['#efe6ff','#d9c7ff','#8454eb'],doc:['#ffefdf','#ffddc3','#fc8544'],archive:['#fff4d4','#ffe7aa','#e8a326'],font:['#ddf9ef','#bef1e9','#21ab95'],code:['#e1ebff','#c9dcff','#4b86e8'],other:['#e5edfa','#cedbed','#778cac']};
const escapeHTML = text=>String(text).replace(/[&<>"']/g,s=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[s]));
const prefs={
  get(key){try{return localStorage.getItem('shiye.'+key)}catch{return null}},
  set(key,val){try{localStorage.setItem('shiye.'+key,val)}catch{}}
};
let browserToken='',browserPoll,seenScan='',wasReady=false,watchVersion=0;
try{browserToken=sessionStorage.getItem('shiye.window')||''}catch{}
async function api(path,body={},signal){
  if(browserToken)body={...body,token:browserToken};
  let res;
  try {
    res=await fetch('/api/'+path,{method:'POST',headers:{'Content-Type':'application/json','X-Shiye':'1'},body:JSON.stringify(body),signal});
  }catch(e){
    if(e.name==='AbortError') throw e;
    throw Error('本地服务已断开，请再次双击拾页启动程序');
  }
  const json=await res.json();
  if(!res.ok)throw Error(json.error||'操作失败，请重试');
  return json;
}
function size(n){
  if(!n)return '';
  const i=Math.min(Math.floor(Math.log(n)/Math.log(1024)),4);
  return Number((n/1024**i).toFixed(i<2?0:2))+' '+['B','KB','MB','GB','TB'][i]
}
function format(a){
  const ext=a.name.match(/\.([a-z0-9]{1,7})$/i);
  return ext?ext[1].toUpperCase():kinds[a.kind][0];
}
let demo,current,task,visible=[],limit=60,previewIndex=0,toastTimer,historyTimer;
const types=new Set(),chosen=new Set(),pending=new Set();
let pack=prefs.get('pack')==='true';
const address=$('#address'),results=$('#results'),all=$('#all'),search=$('#search'),viewer=$('#viewer');
function setTheme(dark){
  document.documentElement.classList.toggle('dark',dark);
  $('#theme').innerHTML=icon(dark?'sun':'moon');
  $('#theme').title=dark?'切换浅色模式':'切换深色模式';
  $('#theme').setAttribute('aria-label',$('#theme').title);
  prefs.set('dark',dark);
}
setTheme(prefs.get('dark')==='true');
$('#theme').onclick=()=>setTheme(!document.documentElement.classList.contains('dark'));
function toast(msg,action,fn,symbol='check'){
  const t=$('#toast');clearTimeout(toastTimer);
  const container=$('dialog[open]')||document.body;
  container.append(t);
  t.innerHTML=icon(symbol)+'<span>'+escapeHTML(msg)+'</span>'+(action?'<button>'+escapeHTML(action)+'</button>':'');
  if(action)t.querySelector('button').onclick=()=>{t.hidden=true;fn()};
  t.hidden=false;
  toastTimer=setTimeout(()=>{t.hidden=true},action?5500:3000);
}
function warn(msg){
  const w=$('#warning');
  w.hidden=!msg;
  w.innerHTML=icon('alert')+'<span>'+escapeHTML(msg)+'</span><button aria-label="关闭">'+icon('x')+'</button>';
  w.querySelector('button').onclick=()=>w.hidden=true;
}
function setMode(on){
  pack=on;prefs.set('pack',pack);
  $$('#mode button').forEach(b=>b.classList.toggle('picked',Boolean(+b.dataset.pack)===pack));
  syncSelection()
}
function menu(on){
  $('#mode').hidden=!on;$('#menuButton').setAttribute('aria-expanded',String(on));
}
$('#menuButton').onclick=()=>menu($('#mode').hidden);
$$('#mode button').forEach(b=>b.onclick=()=>{setMode(!!+b.dataset.pack);menu(false)});
document.addEventListener('click',ev=>{if(!ev.target.closest('.group'))menu(false)});
function syncSelection(){
  all.checked=!!visible.length&&chosen.size===visible.length;
  all.indeterminate=!!chosen.size&&!all.checked;
  all.disabled=!visible.length;
  $('#batch span').textContent=(pack?'打包下载':'下载所选')+' ('+chosen.size+')';
  $('#batch').title=pack?'将选中资源打包为一个 ZIP':'下载选中的原文件';
}
function checkTile(el,i){
  el.classList.toggle('chosen',chosen.has(i));
  el.querySelector('input').checked=chosen.has(i);
}
all.onchange=()=>{
  chosen.clear();
  if(all.checked)visible.forEach(i=>chosen.add(i));
  $$('.tile').forEach(el=>checkTile(el,+el.dataset.id));syncSelection()
};
function layout(mode){
  results.classList.toggle('list',mode==='list');
  for(const m of ['list','grid'])$('#'+m).setAttribute('aria-pressed',String(m===mode));
  prefs.set('layout',mode);
}
layout(prefs.get('layout')==='list'?'list':'grid');
$('#grid').onclick=()=>layout('grid');$('#list').onclick=()=>layout('list');
setMode(pack);
$('#styles').checked=prefs.get('styles')!=='false';
$('#styles').onchange=()=>prefs.set('styles',$('#styles').checked);

const glyphs={
  image:'M6 17l3-4 2 2 2-3 5 5H6ZM9 9h2v2H9Z',
  code:'M9 10H7v1H6v3h1v1h2v-2H8v-1h1zM15 10h2v1h1v3h-1v1h-2v-2h1v-1h-1zM12 9h2v3h-1v3h-1v2h-2v-3h1v-3h1z',
  font:'M10 8h4v2h1v3h1v2h1v3h-2v-2H9v2H7v-3h1v-2h1v-3h1ZM11 11v2h-1v1h4v-1h-1v-2Z',
  archive:'M9 3h3v2H9zM12 5h3v2h-3zM9 7h3v2H9zM12 9h3v2h-3zM9 11h3v2H9zM10 13h5v2h1v4H9v-4h1zM11 16v1h3v-1Z',
  doc:'M8 9h6v2H8ZM8 13h9v2H8ZM8 17h7v2H8Z',
  other:'M8 12h2v2H8zM11 12h2v2h-2zM14 12h2v2h-2z'
};
function art(kind){
  const [a,b,c]=colors[kind];
  let shape;
  if(kind==='audio'){
    let bars='';
    for(let i=0;i<61;i++){
      const x=i*3.2,amp=Math.sin(Math.PI*i/60);
      const h=Math.max(3,4+amp**.6*(20+13*Math.sin(i*.62)+13*Math.cos(i*1.32)+7*Math.sin(i*2.3)));
      bars+='<rect x="'+x+'" y="'+(31-h/2)+'" width="2" height="'+h+'" rx="1" fill="currentColor" opacity="'+(.6+amp*.38)+'"/>';
    }
    shape='<svg viewBox="0 0 195 62" aria-hidden="true">'+bars+'</svg>';
  }else{
    shape='<svg class="pixel" shape-rendering="crispEdges" viewBox="0 0 24 26" fill="currentColor" aria-hidden="true"><path d="M4 1h12v2h2v2h2v2h1v16h-2v2H5v-2H3V3h1Z"/><path fill="#fff" d="M5 3h9v6h5v13H5Z"/><path fill="#fff" opacity=".6" d="M16 4v3h3V6h-1V5h-1V4Z"/><path fill-rule="evenodd" d="'+(glyphs[kind]||glyphs.other)+'"/></svg>';
  }
  return '<span class="art '+kind+'" style="--a:'+a+';--b:'+b+';--c:'+c+'">'+shape+'</span>';
}
function source(i){return '/view/'+current.id+'/'+i}
function card(i){
  const a=current.items[i],k=a.kind,n=escapeHTML(a.name);
  const el=document.createElement('div');el.dataset.id=i;el.className='tile';
  const media=k==='audio'||k==='video';
  const img=k==='image'?i:(k==='video'&&a.poster?a.poster-1:-1);
  const detail=size(a.size)||a.info||kinds[k][0];
  el.innerHTML='<label class="pick"><input type="checkbox" aria-label="选择 '+n+'"></label>'+
    '<button class="thumb '+k+'" aria-label="预览 '+n+'">'+art(k)+
    (img>=0?'<img alt="" loading="lazy" decoding="async" src="'+source(img)+'">':'')+
    (media?'<span class="play">'+icon('play')+'</span>'+(a.info?'<span class="time">'+escapeHTML(a.info)+'</span>':''):'')+
    '</button><div class="tileBody"><div class="tileInfo"><button class="filename" title="'+n+'"><span>'+n+'</span></button>'+
    '<div class="meta"><span class="ext">'+escapeHTML(format(a))+'</span>'+(detail!==format(a)?'<i></i><span class="single sub">'+escapeHTML(detail)+'</span>':'')+
    '</div></div><button class="icon download" title="下载 '+n+'" aria-label="下载 '+n+'">'+icon('download')+'</button></div>';
  const pic=el.querySelector('img');
  if(pic){
    pic.onerror=()=>pic.remove();
    pic.onload=()=>{
      if(k==='image'&&pic.naturalWidth&&!a.info){
        a.info=pic.naturalWidth+' × '+pic.naturalHeight;
        const sub=el.querySelector('.sub');
        if(!a.size&&sub)sub.textContent=a.info;
      }
    };
  }
  checkTile(el,i);return el;
}
results.addEventListener('change',e=>{
  if(e.target.type!=='checkbox')return;
  const el=e.target.closest('.tile'),i=+el.dataset.id;
  if(e.target.checked)chosen.add(i);else chosen.delete(i);
  checkTile(el,i);syncSelection();
});
results.addEventListener('click',e=>{
  const el=e.target.closest('.tile');if(!el||e.target.closest('.pick'))return;
  const i=+el.dataset.id;
  if(e.target.closest('.download'))download([i],false);
  else showPreview(i);
});
$('#filters').innerHTML=Object.entries(kinds).map(([k,[title,color]])=>'<button data-kind="'+k+'" style="--ic:'+color+'">'+icon(k==='all'?'grid':k)+title+'</button>').join('');
$('#filters').onclick=e=>{
  const btn=e.target.closest('button');if(!btn)return;
  const k=btn.dataset.kind;
  if(k==='all')types.clear();
  else if(types.has(k))types.delete(k);
  else types.add(k);
  if(types.size===Object.keys(kinds).length-1)types.clear();
  render();
};
function resetFilters(){types.clear();search.value='';render()}
function render(){
  if(!current)return;
  const q=search.value.trim().toLowerCase();
  visible=[];
  const counts={all:current.items.length};
  current.items.forEach((a,i)=>{
    counts[a.kind]=(counts[a.kind]||0)+1;
    if((types.size===0||types.has(a.kind))&&(!q||(a.name+' '+a.url).toLowerCase().includes(q)))visible.push(i);
    else chosen.delete(i);
  });
  $$('#filters button').forEach(btn=>{
    const k=btn.dataset.kind;
    btn.setAttribute('aria-pressed',String(k==='all'?types.size===0:types.has(k)));
    btn.title=kinds[k][0]+' · '+(counts[k]||0)+' 项';
  });
  $('#count').textContent=visible.length;
  $('#count').title='共 '+current.items.length+' 项';
  $('#demoTag').hidden=current.id!=='demo';
  results.replaceChildren();limit=0;more();syncSelection();
  const empty=$('#empty'),has=current.items.length>0;
  empty.hidden=visible.length>0;
  if(!visible.length){
    $('#empty h3').textContent=has?'没有符合条件的资源':'该页面没有找到可下载的资源';
    $('#empty p').textContent=has?'试试其他类型或搜索词。':current.browser?'请在浏览窗口中加载目标内容后重新提取。':'需要登录或动态加载时，请尝试“打开浏览器”。';
    const b=$('#empty button');
    b.textContent=has?'清除筛选':'查看使用帮助';
    b.onclick=has?resetFilters:()=>$('#manual').showModal();
  }
}
function more(){
  if(!current)return;
  for(const i of visible.slice(limit,limit+60))results.append(card(i));
  limit+=60;$('#more').hidden=limit>=visible.length;
  $('#more').textContent='加载更多（剩余 '+Math.max(0,visible.length-limit)+' 项）';
}
$('#more').onclick=more;
search.oninput=render;
function useScan(s){
  if($('#preview').open)$('#preview').close();
  current=s;chosen.clear();search.value='';
  $('#viewCaptured').hidden=!seenScan||s.browser;
  $('#note').hidden=s.id==='demo'||(s.browser&&!s.note);
  $('#note').textContent=(s.browser?'浏览器提取 · ':'')+s.title+' · '+s.items.length+' 项'+(s.note?'　'+s.note:'');
  $('#note').title=s.page||'';
  render();
}
function updateAddress(){
  const has=!!address.value;
  $('#paste').innerHTML=icon(has?'x':'clipboard');
  $('#paste').title=has?'清空网址':'粘贴链接';
  $('#paste').setAttribute('aria-label',$('#paste').title);
}
address.oninput=()=>{warn('');updateAddress()};
function adjustPlaceholder(){
  address.placeholder=address.offsetWidth<144?'输入网址':address.offsetWidth<298?'输入或粘贴网页链接':'输入或粘贴网页链接，支持 HTTP / HTTPS';
}
new ResizeObserver(adjustPlaceholder).observe(address);
$('#paste').onclick=async()=>{
  if(address.value)address.value='';
  else try{address.value=(await navigator.clipboard.readText()).trim()}catch{toast('请使用 Ctrl + V 粘贴网址',null,null,'alert')}
  address.focus();updateAddress();warn('');
};
$('#scan').onsubmit=async e=>{
  e.preventDefault();
  if(task){task.abort();return}
  const url=address.value.trim();
  if(!url){warn('请先输入网页链接');address.focus();return}
  const btn=$('#scanButton');
  task=new AbortController();
  $('#browse').disabled=true;
  $('main').inert=true;
  $('main').setAttribute('aria-busy','true');
  warn('');btn.innerHTML=icon('spin')+'取消解析';address.readOnly=true;$('#paste').disabled=true;
  try{
    const s=await api('scan',{url,styles:$('#styles').checked},task.signal);
    useScan(s);
    if(s.items.length)toast('已找到 '+s.items.length+' 项资源');
  }catch(e){
    if(e.name!=='AbortError')warn(e.message+(current?.id==='demo'?'。下方仍为示例资源。':'。下方仍为上次解析的资源。'));
  }finally{
    $('#browse').disabled=false;
    $('main').inert=false;
    $('main').removeAttribute('aria-busy');
    task=null;btn.innerHTML=icon('scan')+'解析网页';address.readOnly=false;$('#paste').disabled=false;
  }
};
function clearViewer(){
  const media=viewer.querySelector('video,audio');
  if(media){
    media.onerror=null;
    media.pause();
    media.removeAttribute('src');
    media.load();
  }
  viewer.replaceChildren();
}

function windowState(token){
  browserToken=token;
  try{if(token)sessionStorage.setItem('shiye.window',token);else sessionStorage.removeItem('shiye.window')}catch{}
  $('#browse span').textContent=token?'回到浏览器':'打开浏览器';
  $('#browserBar').hidden=!token;
  $('#browserTitle').textContent='临时浏览窗口';
  $('#browserTip').textContent='正在启动浏览器…';
}
function clearWindow(){
  clearTimeout(browserPoll);
  watchVersion++;
  seenScan='';windowState('');
  if(current?.browser){useScan(demo);resetFilters()}
  if(!wasReady)warn('登录窗口未能启动。请检查 Microsoft Edge WebView2 运行时是否已安装。');
  else toast('临时浏览会话已结束');
  wasReady=false;
  poll();
}
async function watchWindow(){
  const version=++watchVersion;
  clearTimeout(browserPoll);
  const token=browserToken;
  if(!token)return;
  try{
    const state=await api('browser/status',{scan:seenScan});
    if(token!==browserToken||version!==watchVersion)return;
    if(state.closed){clearWindow();return}
    wasReady=wasReady||state.ready;
    if(state.ready){
      const source=state.result||(current?.browser?current:null);
      $('#browserTitle').textContent=state.scanId?(source?'浏览器提取 · '+source.title+' · '+source.items.length+' 项':'已从浏览器提取'):'临时浏览窗口已打开';
      $('#browserTip').textContent=state.notice||(state.scanId?'下载完成前请保留当前网页。跳转或关闭浏览器将使登录资源失效。':'在新窗口中登录并打开目标页，点击右上角的“提取当前页”。');
    }
    if(state.result&&!task){
      seenScan=state.scanId;
      warn('');useScan(state.result);
      toast('浏览器已提取 '+state.result.items.length+' 项资源');
    }else if(!state.scanId){
      seenScan='';$('#viewCaptured').hidden=true;
      if(current?.browser)useScan(demo);
    }
  }catch(e){$('#browserTip').textContent=e.message}
  if(token===browserToken&&version===watchVersion)browserPoll=setTimeout(watchWindow,1100);
}
async function openWindow(){
  if($('#browse').disabled)return;
  $('#browse').disabled=true;
  warn('');
  try{
    if(browserToken){
      const state=await api('browser/focus');
      if(state.closed)clearWindow();
      return;
    }
    const launched=await api('browser/open',{url:address.value.trim()});
    windowState(launched.token);
    watchWindow();
  }catch(e){warn(e.message)}
  finally{$('#browse').disabled=!!task}
}
$('#browse').onclick=openWindow;
$('#viewCaptured').onclick=()=>{seenScan='';watchWindow()};
$('#closeWindow').onclick=async()=>{
  try{
    const jobs=await api('history');
    if(jobs.some(j=>j.status==='running'&&j.scan===seenScan)&&!confirm('还有文件正在下载。现在结束会话会中断下载，仍要结束吗？'))return;
    await api('browser/close');
    $('#browserTip').textContent='正在关闭临时浏览窗口…';
  }catch(e){warn(e.message)}
};
document.addEventListener('visibilitychange',()=>{if(!document.hidden && browserToken)watchWindow()});
function showPreview(i){
  previewIndex=i;
  const a=current.items[i],p=$('#preview'),k=a.kind;
  clearViewer();
  if(['image','video','audio'].includes(k)){
    const media=document.createElement(k==='image'?'img':k);
    if(k==='image')media.alt=a.name;else{media.controls=true;media.autoplay=true;media.playsInline=true}
    media.onerror=()=>{if(media.parentNode===viewer)viewer.textContent='无法预览此资源，可以尝试下载原文件。'};
    media.src=source(i);viewer.append(media);
  }else viewer.innerHTML=art(k);
  $('.detail h3').textContent=a.name;
  $('.detail p').textContent=Array.from(new Set([kinds[k][0],format(a),size(a.size),a.info].filter(Boolean))).join('　·　');
  $('.linkRow').hidden=!a.url;$('.linkRow span').textContent=a.url;
  $('#position').textContent=(visible.indexOf(i)+1)+' / '+visible.length;
  $('#prev').disabled=visible.length<=1;$('#next').disabled=visible.length<=1;
  if(!p.open)p.showModal();
}
function shift(dir){showPreview(visible[(visible.indexOf(previewIndex)+dir+visible.length)%visible.length])}
$('#prev').onclick=()=>shift(-1);
$('#next').onclick=()=>shift(1);
$('#preview').onclose=()=>{if(!$('#preview').open)clearViewer()};
$('#copy').onclick=async()=>{
  try{await navigator.clipboard.writeText(current.items[previewIndex].url);toast('已复制链接')}catch{toast('请选中地址手动复制',null,null,'alert')}
};
$('#save').onclick=()=>{$('#preview').close();download([previewIndex],false)};
$('#help').onclick=$('#demoTag').onclick=()=>$('#manual').showModal();
$('#showDemo').onclick=()=>{
  if(!demo){toast('请重新启动拾页',null,null,'alert');return}
  task?.abort();$('#manual').close();address.value='';updateAddress();warn('');types.clear();useScan(demo);
};
$$('dialog').forEach(d=>{
  d.querySelector('.close').onclick=()=>d.close();
  d.addEventListener('click',e=>{
    const b=d.getBoundingClientRect();
    if(e.target===d&&(e.clientX<b.left||e.clientX>b.right||e.clientY<b.top||e.clientY>b.bottom))d.close();
  });
});
document.addEventListener('keydown',e=>{
  if(e.key==='Escape')menu(false);
  if($('#preview').open&&!e.target.matches('audio,video')){
    if(e.key==='ArrowRight')shift(1);
    if(e.key==='ArrowLeft')shift(-1);
  }
});
async function download(items,zip,scan=current?.id){
  menu(false);
  if(!items.length){toast('请先勾选要下载的资源',null,null,'alert');return}
  try{
    const job=await api('download',{scan,items,zip});
    pending.add(job.id);
    toast('正在下载 '+items.length+' 个文件','查看进度',historyView,'spin');
    poll();
  }catch(e){toast(e.message,null,null,'alert')}
}
$('#batch').onclick=()=>download(visible.filter(i=>chosen.has(i)),pack);
const openFolder=async(id='')=>{
  try{await api('folder',{id})}catch(e){toast(e.message,null,null,'alert')}
};
$('.openFolder').onclick=()=>openFolder();
function historyView(){
  if(!$('#records').open)$('#records').showModal();
  poll();
}
$('#history').onclick=historyView;
function renderHistory(jobs){
  const expanded=$$('#historyList details[open]').map(el=>el.dataset.id);
  const area=$('#historyList');
  area.innerHTML=jobs.length?'':'<p>还没有下载记录</p>';
  for(const j of jobs){
    const live=j.status==='running',failed=j.errors.length;
    const label=live?'正在下载':j.status==='cancelled'?'已取消':j.status==='failed'?'下载失败':failed?'部分完成':'已完成';
    const date=new Date(j.when).toLocaleTimeString('zh-CN',{hour:'2-digit',minute:'2-digit'});
    const block=document.createElement('div');block.className='job';
    block.innerHTML='<div class="jobHead"><span class="single" title="'+escapeHTML(j.label)+'">'+escapeHTML(j.label)+'</span><button>'+ (live?'取消':j.saved?'打开目录':'')+'</button></div>'+
      '<div class="jobMeta"><span>'+label+' · '+j.saved+'/'+j.count+' 项'+(j.bytes?' · '+size(j.bytes):'')+'</span><span>'+date+'</span></div>'+
      (live?'<progress max="'+j.count+'" '+(j.saved+failed?'value="'+(j.saved+failed)+'"':'')+'></progress><div class="jobMeta"><span class="single">'+escapeHTML(j.current)+'</span></div>':'')+
      (failed?'<details data-id="'+j.id+'" '+(expanded.includes(j.id)?'open':'')+'><summary>'+failed+' 项失败</summary>'+j.errors.map(err=>'<p>'+escapeHTML(err.name)+' · '+escapeHTML(err.error)+'</p>').join('')+'</details>':'');
    block.querySelector('button').onclick=async()=>{
      if(!live){openFolder(j.id);return}
      try{await api('cancel',{id:j.id});poll()}catch(e){toast(e.message,null,null,'alert')}
    };
    const retry=j.errors.filter(e=>e.index>=0).map(e=>e.index);
    if(!live&&retry.length&&j.status!=='cancelled'){
      const button=document.createElement('button');button.textContent='重试失败项';
      button.onclick=()=>download(retry,j.zip,j.scan);
      block.querySelector('details').append(button);
    }
    area.append(block);
  }
}
let pollVersion=0;
async function poll(){
  const version=++pollVersion;
  clearTimeout(historyTimer);
  try{
    const jobs=await api('history');
    if(version!==pollVersion)return;
    const active=jobs.some(j=>j.status==='running');
    $('#live').hidden=!active;
    if($('#records').open)renderHistory(jobs);
    for(const j of jobs){
      if(!pending.has(j.id)||j.status==='running')continue;
      pending.delete(j.id);
      if(j.status==='cancelled')toast('任务已取消');
      else if(j.errors.length)toast('已保存 '+j.saved+' 项，'+j.errors.length+' 项失败','查看详情',historyView,'alert');
      else toast(j.zip?'已打包 '+j.saved+' 个文件':'已保存 '+j.saved+' 个文件','打开目录',()=>openFolder(j.id));
    }
    if(active)historyTimer=setTimeout(poll,650);
  }catch(e){toast(e.message,null,null,'alert')}
}
async function init(){
  try{
    const info=await api('init');demo=info.demo;
    $('#folder').textContent=info.folder;useScan(demo);poll();
    if(browserToken){windowState(browserToken);wasReady=true;watchWindow()}
    setInterval(()=>{api('ping').catch(e=>warn(e.message))},40000);
  }catch(e){warn(e.message)}
}
init();
