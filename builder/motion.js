// Motion: the micro-interactions of the whole Silver Dusk interface (builder
// page and editors page). One small system, the same everywhere; nothing here
// changes what a button or field does, only how it moves. Durations and
// easings are the custom properties in motion.css (read once below). Only
// transform and opacity are animated, input is never delayed, and with the
// setting "Animationen reduzieren" (localStorage sd_motion=reduced, shared by
// both pages) or the system's reduced-motion preference all of it stands still.
//
// Automatic (no hook needed, found by selector):
//   toggle squash     every checkbox and radio; .pchk .box and .sdm-switch knobs
//   tab pill glide    buttons with .on in TAB_SEL containers
//   origin-aware menu .ddmenu, #...Dlg, .modal, #texpal: grow from the element
//                     that opened them, shrink back to it on close
//   search expand     input[type=search] and the fields in SEARCH_SEL
//   skeleton images   pictures loaded from the app (not data: URLs) pulse
//                     until they are there, then fade in
//   hold to confirm   every button with a data-hold attribute (its value is
//                     the question for the fallback, see below)
// Hooks the pages call (all of them in one place each, easy to port):
//   SDM.hold(btn, fn, question)   make btn press-and-hold; fn runs when held
//   SDM.ok(question)              in a data-hold button's handler instead of
//                                 confirm(): true after a completed hold
//   SDM.busy(btn) -> job          btn turns into progress in place;
//                                 job.progress(0..1), job.done(ok)
//   SDM.skel(host, shape, n)      placeholder shaped like rows|grid|lines|map;
//                                 returns {done()} which cross-fades to the content
//   SDM.reveal(...els)            fade content in (after a skeleton elsewhere)
//   SDM.setReduced(on)            the setting; SDM.reduced() reads the state
// Hold to confirm: press and hold the mouse button, or hold Enter or Space,
// for --sdm-hold; letting go earlier cancels and shows a short hint. Screen
// readers activate a button with a plain click: then the question is asked
// with confirm() instead (the accessible fallback), and the action runs.
(function(){
if(window.SDM) return;
if(typeof SDM_CSS==='string'){ const s=document.createElement('style'); s.textContent=SDM_CSS; (document.head||document.documentElement).appendChild(s); }
const root=document.documentElement;
// texts: the builder writes German and translates with T(), the editors page
// writes English and its i18n.js translates what appears on screen
const isBk=()=>typeof T==='function'&&typeof EN==='object';
const tx=(de,en)=>isBk()?T(de):en;     // for confirm() and other text outside the page
const src=(de,en)=>isBk()?de:en;       // for text put into the page: the page's own translator takes it
const mq=window.matchMedia?matchMedia('(prefers-reduced-motion: reduce)'):{matches:false,addEventListener(){}};
function setting(){ try{ return localStorage.getItem('sd_motion')==='reduced'; }catch(e){ return false; } }
function apply(){ root.classList.toggle('sdm-reduced', setting()||mq.matches); }
apply();
mq.addEventListener&&mq.addEventListener('change',apply);
addEventListener('storage',e=>{ if(e.key==='sd_motion') apply(); });
const reduced=()=>root.classList.contains('sdm-reduced');
let TK=null;
function tk(){ if(TK) return TK; const cs=getComputedStyle(root), ms=n=>{ const v=cs.getPropertyValue(n).trim(); return v.endsWith('ms')?parseFloat(v):v.endsWith('s')?parseFloat(v)*1000:(parseFloat(v)||200); };
  const ez=(n,d)=>cs.getPropertyValue(n).trim()||d;
  TK={fast:ms('--sdm-fast'),base:ms('--sdm-base'),slow:ms('--sdm-slow'),hold:ms('--sdm-hold'),check:ms('--sdm-check'),
      spring:ez('--sdm-spring','ease-out'),out:ez('--sdm-out','ease-out'),in:ez('--sdm-in','ease-in'),move:ez('--sdm-move','ease-in-out')};
  return TK; }
function anim(el,kf,o){ if(!el||!el.animate||reduced()) return null; try{ return el.animate(kf,o); }catch(e){ return null; } }

// ---- who opened what: the last pressed control, for menus and dialogs ----
let lastAct=null, lastActT=0;
function noteAct(e){ const t=e.target&&e.target.closest&&e.target.closest('button,a,[role=button],label,select,input,.it,.pick,.mcard,.slot,.mon,.regcard,.pcell'); if(t){ lastAct=t; lastActT=performance.now(); } }
addEventListener('pointerdown',noteAct,true);
addEventListener('keydown',e=>{ if(e.key==='Enter'||e.key===' ') noteAct(e); },true);
function shown(e){ while(e&&e.nodeType===1&&!e.getClientRects().length) e=e.parentElement; return e&&e.nodeType===1&&e!==document.body?e:null; }
function opener(){ return lastAct&&lastAct.isConnected&&performance.now()-lastActT<2000?shown(lastAct):null; }

// ---- toggle squash ----
addEventListener('change',e=>{
  const i=e.target; if(!i||i.tagName!=='INPUT'||(i.type!=='checkbox'&&i.type!=='radio')) return;
  const n=i.nextElementSibling;
  if(n&&n.classList.contains('sdm-switch')){ // after the page's own handler: this switch may be the motion setting itself
    setTimeout(()=>{ n.classList.remove('sdm-sq-on','sdm-sq-off'); if(reduced()) return; void n.offsetWidth; n.classList.add(i.checked?'sdm-sq-on':'sdm-sq-off'); }); return; }
  const el=n&&n.classList.contains('box')?n:i, k=tk();
  anim(el,[{transform:'scale(1)'},{transform:'scale(1.2,.8)',offset:.35},{transform:'scale(.92,1.08)',offset:.7},{transform:'scale(1)'}],{duration:k.base,easing:k.out});
},true);

// ---- tab pill glide ----
const TAB_SEL='.tabs,.subtabs,.htabs,.ltabs,.edtabs,.startLang,#nav,#trMode,.grid,.grid3,.pal';
let tabSnap=null;
function onBtn(c){ return c.querySelector(':scope button.on, :scope > * > button.on, :scope > * > * > button.on, :scope label.pchk input:checked'); }
function boxOf(b){ return b&&b.tagName==='INPUT'?b.nextElementSibling:b; }
function snapTabs(e){ const c=e.target.closest&&e.target.closest(TAB_SEL); if(!c) return; const b=boxOf(onBtn(c));
  tabSnap=b?{c,r:b.getBoundingClientRect(),cr:c.getBoundingClientRect(),sel:c.id?'#'+c.id:null,cls:c.className}:null; }
addEventListener('pointerdown',snapTabs,true);
addEventListener('keydown',e=>{ if(e.key==='Enter'||e.key===' ') snapTabs(e); },true);
addEventListener('click',()=>{ const s=tabSnap; tabSnap=null; if(!s||reduced()) return;
  requestAnimationFrame(()=>{
    let c=s.c.isConnected?s.c:(s.sel&&document.querySelector(s.sel));
    if(!c){ const x=s.cr.left+4, y=s.cr.top+s.cr.height/2; c=(document.elementsFromPoint(x,y)||[]).find(el=>el.matches&&el.matches(TAB_SEL)&&el.className===s.cls); }
    if(!c) return; const b=boxOf(onBtn(c)); if(!b) return; const r=b.getBoundingClientRect();
    if(!r.width||(Math.abs(r.left-s.r.left)<1&&Math.abs(r.top-s.r.top)<1)) return;
    glide(s.r,r,getComputedStyle(b).borderRadius);
  }); });
function glide(a,b,radius){ const k=tk(), p=document.createElement('div'); p.className='sdm-pill';
  Object.assign(p.style,{width:b.width+'px',height:b.height+'px',borderRadius:radius||'999px',transform:`translate(${b.left}px,${b.top}px)`});
  document.body.appendChild(p);
  const from=`translate(${a.left}px,${a.top}px) scale(${a.width/b.width},${a.height/b.height})`, to=`translate(${b.left}px,${b.top}px)`;
  const an=anim(p,[{transform:from,opacity:1,transformOrigin:'0 0'},{transform:to,opacity:1,transformOrigin:'0 0',offset:.8},{transform:to,opacity:0,transformOrigin:'0 0'}],{duration:k.slow,easing:k.move});
  if(!an){ p.remove(); return; } an.onfinish=an.oncancel=()=>p.remove(); }

// ---- origin-aware menus and dialogs ----
const POP_SEL='.ddmenu,[id$="Dlg"],.modal,#texpal';
const popState=new WeakMap();
function isOpen(el){ return getComputedStyle(el).display!=='none'; }
function panelOf(el){ return el.matches('.ddmenu')?el:(el.querySelector(':scope > .dlg, :scope > .mbox')||el); }
function originIn(panel,src){ const pr=panel.getBoundingClientRect();
  if(!src) return {x:pr.width/2,y:pr.height/2};
  const r=src.getBoundingClientRect(); return {x:r.left+r.width/2-pr.left, y:r.top+r.height/2-pr.top}; }
function popOpen(el,st){ const k=tk(), panel=panelOf(el), o=originIn(panel,st.src=opener());
  if(st.out){ st.out.forEach(a=>a.cancel()); st.out=null; restore(el,st); }
  const tor=`${o.x}px ${o.y}px`, menu=panel===el;
  anim(panel,[{transform:menu?'scale(.85)':'scale(.6)',opacity:0,transformOrigin:tor},{transform:'none',opacity:1,transformOrigin:tor}],{duration:menu?k.base:k.slow,easing:k.out});
  if(!menu) anim(el,[{opacity:0},{opacity:1}],{duration:k.base,easing:'linear'});
  st.disp=getComputedStyle(el).display; }
function restore(el,st){ el.style.removeProperty('display'); if(st.prev) el.style.setProperty('display',st.prev[0],st.prev[1]); el.style.pointerEvents=st.pe||''; st.prev=null; }
function popClose(el,st){ if(reduced()||!el.animate) return; const k=tk(), panel=panelOf(el), menu=panel===el;
  st.prev=el.style.getPropertyValue('display')?[el.style.getPropertyValue('display'),el.style.getPropertyPriority('display')]:null; st.pe=el.style.pointerEvents;
  el.style.setProperty('display',st.disp||'flex','important'); el.style.pointerEvents='none';
  const src=st.src&&st.src.isConnected?shown(st.src):null, o=originIn(panel,src), tor=`${o.x}px ${o.y}px`;
  const a1=anim(panel,[{transform:'none',opacity:1,transformOrigin:tor},{transform:menu?'scale(.85)':'scale(.6)',opacity:0,transformOrigin:tor}],{duration:menu?k.fast:k.base,easing:k.in,fill:'forwards'});
  const a2=menu?null:anim(el,[{opacity:1},{opacity:0}],{duration:k.base,easing:'linear',fill:'forwards'});
  st.out=[a1,a2].filter(Boolean);
  const end=()=>{ if(!st.out) return; st.out.forEach(a=>a.cancel()); st.out=null; restore(el,st); };
  if(a1) a1.onfinish=end; else end(); }
function appOpen(el,st){ if(!st||!st.out) return isOpen(el);
  // during the closing animation the element is kept visible: ask without that
  const v=el.style.getPropertyValue('display'), pr=el.style.getPropertyPriority('display'); el.style.removeProperty('display'); if(st.prev) el.style.setProperty('display',st.prev[0],st.prev[1]);
  const o=isOpen(el); el.style.setProperty('display',v,pr); return o; }
// added: el was just put into the page; one that comes in open (a dialog
// made when it is first needed) grows in like one that was shown
let added=false;
function popCheck(el){ let st=popState.get(el); const open=appOpen(el,st);
  if(!st){ popState.set(el,st={open}); if(open&&added){ if(!reduced()) popOpen(el,st); else st.disp=getComputedStyle(el).display; } return; }
  if(open===st.open) return; st.open=open;
  if(open){ if(!reduced()) popOpen(el,st); else st.disp=getComputedStyle(el).display; } else popClose(el,st); }
function popScan(n){ if(n.nodeType!==1) return; if(n.matches(POP_SEL)) popCheck(n); n.querySelectorAll&&n.querySelectorAll(POP_SEL).forEach(popCheck); }

// ---- search expand ----
const SEARCH_SEL='input[type=search],.search input,.toolbar input:not([type=number]):not([type=checkbox]),.mh input,#texpal .top input,#foeQ';
function searchInit(i){ if(i.__sdmS||!i.matches(SEARCH_SEL)||i.type==='number'||i.type==='checkbox'||i.type==='file') return; i.__sdmS=1;
  i.classList.add('sdm-search'); let open=null;
  const set=()=>{ const o=document.activeElement===i||i.value!==''; if(o===open) return;
    const first=open===null; open=o;
    if(first||reduced()||!i.classList.contains('sdm-ready')){ i.style.removeProperty('--sdm-search-max'); i.classList.toggle('sdm-compact',!o); return; }
    if(o){ // measure the full width, then grow to it from the compact one
      i.style.transition='none'; i.classList.remove('sdm-compact'); i.style.removeProperty('--sdm-search-max'); const w=i.offsetWidth;
      i.classList.add('sdm-compact'); void i.offsetWidth; i.style.transition=''; i.style.setProperty('--sdm-search-max',w+'px'); void i.offsetWidth; i.classList.remove('sdm-compact');
    } else { i.style.setProperty('--sdm-search-max',i.offsetWidth+'px'); void i.offsetWidth; i.classList.add('sdm-compact'); } };
  i.addEventListener('transitionend',e=>{ if(e.propertyName==='max-width'&&open) i.style.removeProperty('--sdm-search-max'); });
  i.addEventListener('focus',set); i.addEventListener('blur',set); i.addEventListener('input',set);
  set(); requestAnimationFrame(()=>i.classList.add('sdm-ready')); }

// ---- pictures: pulse until loaded, then fade in ----
function imgInit(im){ if(im.__sdmI||im.complete) return; const src=im.getAttribute('src')||''; if(!src||/^(data|blob):/.test(src)) return; im.__sdmI=1;
  const t=setTimeout(()=>{ if(!im.complete) im.classList.add('sdm-wait'); },60);
  const fin=()=>{ clearTimeout(t); im.__sdmI=0; if(im.classList.contains('sdm-wait')){ im.classList.remove('sdm-wait'); anim(im,[{opacity:0},{opacity:1}],{duration:tk().base,easing:'linear'}); } };
  im.addEventListener('load',fin,{once:true}); im.addEventListener('error',fin,{once:true}); }

// ---- hold to confirm ----
let held=false;
function tip(el,text){ const r=el.getBoundingClientRect(), t=document.createElement('div'); t.className='sdm-tip'; t.textContent=text; t.setAttribute('role','status'); document.body.appendChild(t);
  const w=t.offsetWidth, x=Math.max(6,Math.min(innerWidth-w-6,r.left+r.width/2-w/2)), y=r.top-t.offsetHeight-8<4?r.bottom+8:r.top-t.offsetHeight-8;
  t.style.transform=`translate(${x}px,${y}px)`; const k=tk();
  anim(t,[{opacity:0,transform:`translate(${x}px,${y+6}px)`},{opacity:1,transform:`translate(${x}px,${y}px)`}],{duration:k.base,easing:k.out});
  setTimeout(()=>{ const a=anim(t,[{opacity:1},{opacity:0}],{duration:k.base}); if(a) a.onfinish=()=>t.remove(); else t.remove(); },1400); }
function holdInit(b){ if(b.__sdmH) return; b.__sdmH=1; b.classList.add('sdm-hold');
  const sr=document.createElement('span'); sr.className='sdm-sr'; sr.textContent=' '+src('(gedrückt halten)','(hold to confirm)'); b.appendChild(sr);
  let timer=null, armedBy=null, done=false;
  const start=by=>{ if(timer||b.disabled) return; armedBy=by; done=false; b.classList.add('sdm-holding');
    timer=setTimeout(()=>{ timer=null; done=true; b.classList.remove('sdm-holding'); b.classList.add('sdm-held');
      anim(b,[{transform:'scale(1)'},{transform:'scale(.94)'},{transform:'scale(1)'}],{duration:tk().base,easing:tk().spring});
      setTimeout(()=>b.classList.remove('sdm-held'),tk().base);
      fire(); },tk().hold); };
  const stop=quiet=>{ if(!timer) return; clearTimeout(timer); timer=null; b.classList.remove('sdm-holding'); if(!quiet) tip(b,src('Zum Bestätigen gedrückt halten','Hold to confirm')); };
  const fire=()=>{ held=true; try{ if(b.__sdmFn) b.__sdmFn.call(b); else { b.__sdmPass=true; b.click(); } } finally{ held=false; b.__sdmPass=false; } };
  b.addEventListener('pointerdown',e=>{ if(e.button===0){ e.preventDefault(); b.focus&&b.focus({preventScroll:true}); start('p'); } });
  for(const ev of ['pointerup','pointerleave','pointercancel']) b.addEventListener(ev,()=>{ if(armedBy==='p') stop(ev==='pointercancel'); });
  b.addEventListener('contextmenu',e=>{ if(timer) e.preventDefault(); });
  b.addEventListener('keydown',e=>{ if(e.key==='Enter'||e.key===' '){ e.preventDefault(); if(!e.repeat) start('k'); } });
  b.addEventListener('keyup',e=>{ if(e.key==='Enter'||e.key===' '){ e.preventDefault(); if(armedBy==='k') stop(false); } });
  b.addEventListener('blur',()=>{ if(armedBy==='k') stop(true); });
  b.addEventListener('click',e=>{ if(b.__sdmPass) return;
    // a click without a press before it comes from a screen reader or a
    // script: ask instead of holding; on yes this click goes on to the
    // button's own handler (a nested click() would be ignored by the browser)
    if(e.detail===0&&!timer&&!done&&!armedBy){ const q=b.dataset.hold||src('Wirklich?','Are you sure?');
      if(window.confirm(tx(q,q))){ if(b.__sdmFn){ e.stopImmediatePropagation(); fire(); } else { held=true; setTimeout(()=>{ held=false; }); } return; } }
    e.stopImmediatePropagation(); e.preventDefault(); armedBy=null; done=false; },true); }

// ---- button to progress ----
function busy(b){ const k=tk(); if(!b) return {progress(){},done(){}};
  if(b.__sdmJob) b.__sdmJob.finish();
  const cs=getComputedStyle(b); let p=null, bar=null, fin=false, frac=null;
  const make=()=>{ p=document.createElement('span'); p.className='sdm-prog'; p.setAttribute('aria-hidden','true');
    if(cs.backgroundColor==='rgba(0, 0, 0, 0)'&&cs.backgroundImage==='none') p.style.background='var(--parch2,#fbf3df)'; else { p.style.backgroundColor=cs.backgroundColor; p.style.backgroundImage=cs.backgroundImage; } p.style.color=cs.color;
    p.innerHTML='<span class="sdm-dots">···</span><span class="sdm-bar ind"><i></i></span>'; bar=p.querySelector('.sdm-bar'); b.appendChild(p); };
  b.classList.add('sdm-busy'); b.setAttribute('aria-busy','true'); make();
  anim(p,[{opacity:0},{opacity:1}],{duration:k.base,easing:'linear'});
  anim(p.firstChild,[{transform:'scale(.6)',opacity:0},{transform:'none',opacity:1}],{duration:k.base,easing:k.spring});
  const ensure=()=>{ if(!p.isConnected){ make(); if(frac!==null) job.progress(frac); } };
  const job={
    progress(f){ frac=Math.max(0,Math.min(1,f)); ensure(); bar.classList.remove('ind'); bar.firstChild.style.transform=`scaleX(${frac})`; },
    done(ok){ if(fin) return; fin=true; ensure(); p.classList.add(ok?'ok':'err'); p.style.color='';
      p.innerHTML=`<span class="sdm-mark">${ok?'✓':'✕'}</span>`;
      anim(p.firstChild,[{transform:'scale(.3)',opacity:0},{transform:'scale(1.15)',opacity:1,offset:.6},{transform:'none',opacity:1}],{duration:k.slow,easing:k.out});
      if(!ok){ if(!anim(b,[{transform:'none'},{transform:'translateX(-6px)'},{transform:'translateX(5px)'},{transform:'translateX(-3px)'},{transform:'translateX(2px)'},{transform:'none'}],{duration:k.slow*1.4,easing:'ease-in-out'})) b.style.outline='2px solid var(--sdm-danger)'; }
      setTimeout(()=>{ const a=anim(p,[{opacity:1},{opacity:0}],{duration:k.base,easing:'linear'}); if(a) a.onfinish=job.finish; else job.finish(); },ok?k.check:k.check*1.5); },
    finish(){ if(p) p.remove(); b.classList.remove('sdm-busy'); b.removeAttribute('aria-busy'); b.style.outline=''; if(b.__sdmJob===job) b.__sdmJob=null; }
  };
  b.__sdmJob=job; return job; }

// ---- skeletons ----
function skel(host,shape,n){ const k=tk(); if(!host) return {done(){}};
  shape=shape||'rows'; n=n||(shape==='grid'?12:shape==='lines'?5:7);
  const s=document.createElement('div'); s.className='sdm-skel '+shape; s.setAttribute('aria-hidden','true');
  const rnd=i=>[78,62,90,55,70,84,66][i%7];
  if(shape==='rows') s.innerHTML=Array.from({length:n},(_,i)=>`<div class="r"><b style="width:36px;height:36px"></b><span><b style="height:10px;width:${rnd(i)}%"></b><b style="height:8px;width:${rnd(i+3)-25}%"></b></span></div>`).join('');
  else if(shape==='grid') s.innerHTML='<div class="g">'+Array.from({length:n},()=>'<b></b>').join('')+'</div>';
  else if(shape==='map') s.innerHTML='<b></b>';
  else s.innerHTML=Array.from({length:n},(_,i)=>`<b style="height:12px;width:${rnd(i)}%"></b>`).join('');
  const pos=getComputedStyle(host).position==='static'; if(pos) host.style.position='relative';
  const mh=host.style.minHeight; host.appendChild(s);
  if(shape!=='map'){ const h=s.scrollHeight; if(host.clientHeight<h) host.style.minHeight=h+'px'; }
  const keep=new MutationObserver(()=>{ if(!s.isConnected&&!fin) host.appendChild(s); }); keep.observe(host,{childList:true});
  let fin=false;
  return {done(){ if(fin) return; fin=true; keep.disconnect();
    const kids=[...host.children].filter(c=>c!==s);
    kids.forEach(c=>anim(c,[{opacity:0},{opacity:1}],{duration:k.slow,easing:'linear'}));
    const end=()=>{ s.remove(); host.style.minHeight=mh; if(pos) host.style.position=''; };
    const a=anim(s,[{opacity:1},{opacity:0}],{duration:k.slow,easing:'linear'}); if(a) a.onfinish=end; else end(); }}; }
function reveal(...els){ const k=tk(); els.forEach((el,i)=>el&&anim(el,[{opacity:0,transform:'translateY(6px)'},{opacity:1,transform:'none'}],{duration:k.slow,delay:i*40,easing:k.out,fill:'backwards'})); }

// ---- watch the page ----
function scan(n){ if(n.nodeType!==1) return;
  if(n.matches('[data-hold]')) holdInit(n); if(n.matches(SEARCH_SEL)) searchInit(n); if(n.tagName==='IMG') imgInit(n);
  if(n.firstElementChild){ n.querySelectorAll('[data-hold]').forEach(holdInit); n.querySelectorAll(SEARCH_SEL).forEach(searchInit); n.querySelectorAll('img').forEach(imgInit); popScan(n); }
  else if(n.matches(POP_SEL)) popCheck(n); }
function start(){ scan(document.body);
  new MutationObserver(ms=>{ for(const m of ms){
    if(m.type==='attributes'){ const t=m.target; if(t.matches(POP_SEL)) popCheck(t); else if(t.tagName==='IMG') imgInit(t); }
    else { added=true; try{ m.addedNodes.forEach(scan); } finally{ added=false; } }
  } }).observe(document.body,{subtree:true,childList:true,attributes:true,attributeFilter:['class','src']}); }
if(document.body) start(); else addEventListener('DOMContentLoaded',start);

window.SDM={
  hold(b,fn,q){ if(!b) return b; if(fn) b.__sdmFn=fn; b.dataset.hold=q||b.dataset.hold||src('Wirklich?','Are you sure?'); holdInit(b); return b; },
  ok(q){ return held||window.confirm(q); },  // q as confirm() would get it
  busy, skel, reveal,
  reduced, setReduced(on){ try{ if(on) localStorage.setItem('sd_motion','reduced'); else localStorage.removeItem('sd_motion'); }catch(e){} apply(); },
  setting
};
})();
