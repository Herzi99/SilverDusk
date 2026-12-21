// ---------- Psynergy Vortexes (src/wirbel.go) ----------
// A vortex (catalogue r:wirbel) stands in an own town or room or in one of
// Dark Dawn's places. o.wirbel: {id, groesse, merker, aus, sog, reichweite,
// hoehe}. It shows always, or only while its story flag is set (aus: clear);
// in the game it grows or shrinks with the game's corona and sound whenever
// that changes. A story step „wirbel“ makes it come or go: it sets or clears
// the vortex's flag (x.merker, x.loeschen), worked out here from the vortex.
const WIRBEL_DEF_REACH=3;
function wirbelSize(o){ const g=(o.wirbel||{}).groesse; return g>0?Math.min(g,8):1; }
function wirbelReach(o){ const w=o.wirbel||{}; return w.reichweite>0?w.reichweite:WIRBEL_DEF_REACH*wirbelSize(o); }
// every vortex of the project, with the place it is in
function wirbelAll(){ const out=[];
  for(const c of P.staedte||[]) for(const o of c.objekte||[]) if(o.typ==='r:wirbel') out.push({o,ort:'stadt:'+c.name});
  for(const e of P.ddOrte||[]) for(const o of e.objekte||[]) if(o.typ==='r:wirbel') out.push({o,ort:e.ort});
  return out; }
function wirbelNewId(){ const used=new Set(wirbelAll().map(v=>(v.o.wirbel||{}).id)); let n=1; while(used.has('w'+n)) n++; return 'w'+n; }
function wirbelInit(o){ o.wirbel={id:wirbelNewId()}; }
function wirbelLabel(o){ const w=o.wirbel||{}; return '🌀 '+(w.name||w.id||'?'); }
// what decides whether it shows, in words
function wirbelWhen(w){ if(!w.merker) return T('immer da'); return (w.aus?T('da, solange Merker nicht gesetzt'):T('da, solange Merker gesetzt'))+' ('+w.merker+')'; }
// ---- the object's panel ----
function wirbelPanel(R,o){
  const w=o.wirbel=o.wirbel||{id:wirbelNewId()};
  R.insertAdjacentHTML('beforeend','<p class="hint">'+betaTag()+' '+esc(T('Der Psynergie-Vortex aus Dark Dawn (Modell und Wirbeln aus deiner ROM). Die Gruppe läuft um ihn herum.'))+'</p>');
  const row=l=>{ const r=document.createElement('div'); r.className='row'; if(l) r.innerHTML=`<label>${esc(T(l))}</label>`; R.appendChild(r); return r; };
  { const r=row('Name'); const i=document.createElement('input'); i.style.flex='1'; i.value=w.id||''; i.title=T('So heißt er in den Schritten der Story.');
    i.onchange=()=>{ const v=i.value.trim().replace(/\s+/g,'_'); if(!v||wirbelAll().some(q=>q.o!==o&&(q.o.wirbel||{}).id===v)){ i.value=w.id||''; toast(T('Diesen Namen hat schon ein anderer Vortex')); return; }
      snapshot(); const old=w.id; w.id=v; for(const s of (P.story||[])) for(const x of s.szene||[]) if(x.art==='wirbel'&&x.wirbel===old) x.wirbel=v; changed(); draw(); };
    r.appendChild(i); }
  const slider=(l,key,min,max,step,def,unit)=>{ const r=row(l); const v=w[key]!=null?w[key]:def;
    r.insertAdjacentHTML('beforeend',`<input type="range" min="${min}" max="${max}" step="${step}" value="${v}" style="flex:1"><span style="min-width:40px;text-align:right">${v}${unit}</span>`);
    const i=r.querySelector('input'); i.onpointerdown=()=>snapshot(); i.oninput=()=>{ w[key]=+i.value; if(w[key]===def) delete w[key]; r.querySelector('span').textContent=i.value+unit; changed(); draw(); }; };
  slider('Größe','groesse',0.5,8,0.25,1,' ×');
  slider('Schwebt über dem Boden','hoehe',0,5,0.25,0,'');
  // when it is there
  { const r=row('Da'); const s=document.createElement('select'); s.style.cssText='flex:1;min-width:0';
    s.innerHTML=[['',T('immer')],['an',T('solange ein Merker gesetzt ist')],['aus',T('solange ein Merker nicht gesetzt ist')]].map(([v,n])=>`<option value="${v}">${esc(n)}</option>`).join('');
    s.value=!w.merker?'':w.aus?'aus':'an';
    s.onchange=()=>{ snapshot(); if(!s.value){ delete w.merker; delete w.aus; } else { if(!w.merker){ const m=allocFlag(); if(!m){ toast(T('Keine Merker mehr frei')); s.value=''; return; } w.merker=m; } if(s.value==='aus') w.aus=true; else delete w.aus; }
      wirbelSyncSteps(o); changed(); renderRight(); draw(); };
    r.appendChild(s); }
  if(w.merker){ const r=row('Merker'); r.insertAdjacentHTML('beforeend',`<input type="number" min="1" max="8191" value="${w.merker}" style="width:80px">`);
    const ip=r.querySelector('input'); ip.onchange=()=>{ const v=Math.max(1,Math.min(8191,Math.round(+ip.value||0))); snapshot(); w.merker=v; wirbelSyncSteps(o); changed(); };
    r.appendChild(btn(T('Neuer Merker'),false,()=>{ const m=allocFlag(); if(!m){ toast(T('Keine Merker mehr frei')); return; } snapshot(); w.merker=m; wirbelSyncSteps(o); changed(); renderRight(); }));
    R.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Ändert sich der Merker (durch eine Szene, einen Auslöser, eine Mission), wächst der Vortex heran oder schrumpft weg, mit dem Leuchten und dem Klang aus dem Spiel. Beim Betreten des Ortes ist er gleich so, wie der Merker es sagt.'))+'</p>'); }
  // the drain
  { const l=document.createElement('label'); l.style.cssText='display:flex;gap:6px;align-items:flex-start;cursor:pointer;margin:4px 0';
    l.innerHTML=`<input type="checkbox" ${w.sog?'checked':''}> <span>${esc(T('Entzieht Psynergie (die PP der Gruppe sinken in seiner Nähe auf 0)'))}</span>`;
    l.querySelector('input').onchange=e=>{ snapshot(); if(e.target.checked) w.sog=true; else { delete w.sog; delete w.reichweite; } changed(); renderRight(); draw(); }; R.appendChild(l); }
  if(w.sog){ slider('Reichweite','reichweite',1,15,0.5,WIRBEL_DEF_REACH*wirbelSize(o),'');
    R.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Solange Matthew im Kreis steht, verliert jeder in der Gruppe einen PP pro Bild: Psynergie geht dort bald nicht mehr. Außerhalb füllen sich die PP beim Gehen wie sonst wieder auf. Im Spiel selbst entzieht ein Vortex nur in Szenen Psynergie; das hier ist eine Regel des Baukastens.'))+'</p>'); }
  const used=(P.story||[]).filter(s=>(s.szene||[]).some(x=>x.art==='wirbel'&&x.wirbel===w.id));
  if(used.length) R.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('In der Story:'))+' '+used.map(s=>esc(s.name||'?')).join(', ')+'</p>');
  else R.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Im Reiter „Story“ lässt ihn der Schritt „🌀 Psynergie-Vortex erscheint / verschwindet“ mitten in einer Szene kommen oder gehen.'))+'</p>');
}
// ---- the map ----
// the swirl a bit turned with the time, its reach (if it drains) and its name
function wirbelDrawObj(o,isSel){
  const S=wirbelSize(o)*view.s, w=o.wirbel||{};
  ctx.save(); // the swirl itself is the catalogue's icon (drawn by the caller)
  if(w.sog){ ctx.strokeStyle='rgba(190,120,255,.8)'; ctx.fillStyle='rgba(150,80,220,.10)'; ctx.lineWidth=1.5; ctx.setLineDash([4,4]); ctx.beginPath(); ctx.arc(0,0,wirbelReach(o)*view.s,0,7); ctx.fill(); ctx.stroke(); ctx.setLineDash([]); }
  if(w.merker){ ctx.strokeStyle='rgba(190,120,255,.9)'; ctx.lineWidth=1.5; ctx.setLineDash([2,3]); ctx.beginPath(); ctx.arc(0,0,S*1.08,0,7); ctx.stroke(); ctx.setLineDash([]); }
  if(isSel){ ctx.strokeStyle=getCss('--sel'); ctx.lineWidth=2; ctx.beginPath(); ctx.arc(0,0,S*1.15+2,0,7); ctx.stroke(); }
  ctx.restore();
  if(view.s>3) label(0,-S*1.15-4,wirbelLabel(o)+(w.merker?' 🚩'+w.merker+(w.aus?' ✕':''):''));
}
// ---- the story step ----
// the vortexes of a scene's place
function wirbelOfPlace(ort){ return wirbelAll().filter(v=>v.ort===ort).map(v=>v.o); }
function wirbelById(ort,id){ return wirbelOfPlace(ort).find(o=>(o.wirbel||{}).id===id)||null; }
// the step's flag from its vortex; a vortex without a flag gets one (shown
// until the step for „verschwindet“, hidden until it for „erscheint“)
function wirbelStepSync(s,x){
  const o=wirbelById(s.ort,x.wirbel); if(!o) return;
  const w=o.wirbel; const come=x.modus!=='verschwindet';
  if(!w.merker){ const m=allocFlag(); if(!m) return; w.merker=m; if(come) delete w.aus; else w.aus=true; }
  x.merker=w.merker; const setIt=come?!w.aus:!!w.aus; if(setIt) delete x.loeschen; else x.loeschen=true;
}
function wirbelSyncSteps(o){ for(const s of P.story||[]) for(const x of s.szene||[]) if(x.art==='wirbel'&&x.wirbel===(o.wirbel||{}).id&&wirbelById(s.ort,x.wirbel)===o) wirbelStepSync(s,x); }
function wirbelStepInit(s,x){ const vs=wirbelOfPlace(s.ort); x.modus='erscheint'; x.dauer=60; if(vs.length){ x.wirbel=vs[0].wirbel.id; wirbelStepSync(s,x); } }
function wirbelSummary(s,x){ const o=wirbelById(s.ort,x.wirbel); return (o?wirbelLabel(o):'🌀 ?')+' '+(x.modus==='verschwindet'?T('verschwindet'):T('erscheint')); }
function wirbelStepCheck(s,x,i,add){ const o=wirbelById(s.ort,x.wirbel);
  if(!o){ add('err',wirbelOfPlace(s.ort).length?'Kein Vortex gewählt.':'An diesem Ort steht kein Psynergie-Vortex (im Reiter „Stadt“ aus dem Katalog „Rätsel“ setzen).',i); return; }
  wirbelStepSync(s,x); if(!x.merker) add('err','Keine Merker mehr frei',i); }
function wirbelStepBody(s,x,body){
  const vs=wirbelOfPlace(s.ort);
  const r=stRow('Vortex'); r.appendChild(stSelect([['',T('– wählen –')]].concat(vs.map(o=>[o.wirbel.id,wirbelLabel(o)+' ('+Math.round(o.x)+', '+Math.round(o.z)+')'])),x.wirbel||'',v=>{ snapshot(); if(v) x.wirbel=v; else delete x.wirbel; wirbelStepSync(s,x); changed(); renderRight(); draw(); })); body.appendChild(r);
  const r2=stRow('Was'); r2.appendChild(stSelect([['erscheint',T('erscheint (wächst heran)')],['verschwindet',T('verschwindet (schrumpft weg)')]],x.modus||'erscheint',v=>{ snapshot(); x.modus=v; wirbelStepSync(s,x); changed(); renderRight(); })); body.appendChild(r2);
  body.appendChild(stNum('Warten',x,'dauer',0,180,5,60,' F'));
  const o=wirbelById(s.ort,x.wirbel);
  if(o){ const r3=stRow(''); r3.appendChild(btn('🎥 '+T('Kamera vorher auf den Vortex'),false,()=>{ snapshot(); const i=s.szene.indexOf(x); s.szene.splice(i,0,{art:'kamera',x:o.x,z:o.z,dauer:40}); storyStep=i+1; changed(); renderRight(); draw(); })); body.appendChild(r3);
    body.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Der Vortex'))+' '+esc(wirbelWhen(o.wirbel))+'. '+esc(T('Der Schritt setzt oder löscht seinen Merker; im Spiel wächst er dann heran oder schrumpft weg, mit Leuchten und Klang. „Warten“: so lange, bevor der nächste Schritt beginnt (0: gleich).'))+'</p>'); }
  else if(!vs.length) body.insertAdjacentHTML('beforeend','<p class="hint" style="color:var(--warn)">'+esc(T('An diesem Ort steht kein Psynergie-Vortex (im Reiter „Stadt“ aus dem Katalog „Rätsel“ setzen).'))+'</p>');
}
// ---- the story map: which vortexes are there at the chosen step ----
// at the scene's start a vortex with a flag counts as its flag clear
function wirbelSimState(s,upto){ const st={};
  for(const o of wirbelOfPlace(s.ort)){ const w=o.wirbel||{}; st[w.id]=!w.merker||!!w.aus; }
  (s.szene||[]).forEach((x,i)=>{ if(i<=upto&&x.art==='wirbel'&&x.wirbel in st) st[x.wirbel]=x.modus!=='verschwindet'; });
  return st; }
function wirbelPreviewStart(pv,st){ if(st.art!=='wirbel') return; pv.wirbel=pv.wirbel||{}; pv.wirbel[st.wirbel]={on:st.modus!=='verschwindet',t0:performance.now()}; }
function wirbelDrawStory(s,upto){
  if(!s||!storyOnMap(s)) return; const vs=wirbelOfPlace(s.ort); if(!vs.length) return;
  const st=storyPrev?wirbelSimState(s,-1):wirbelSimState(s,upto); const pvw=(storyPrev&&storyPrev.wirbel)||{};
  for(const o of vs){ const id=o.wirbel.id; let k=st[id]?1:0;
    if(pvw[id]){ const f=Math.min(1,(performance.now()-pvw[id].t0)/750); k=pvw[id].on?f:1-f; }
    const X=sx(o.x), Y=sy(o.z), S=wirbelSize(o)*view.s;
    ctx.save();
    if(k<1){ ctx.fillStyle='rgba(20,10,30,'+(0.6*(1-k))+')'; ctx.beginPath(); ctx.arc(X,Y,S*1.05,0,7); ctx.fill(); }
    if(k>0&&k<1){ ctx.strokeStyle='rgba(255,230,140,'+(1-k)+')'; ctx.lineWidth=3; ctx.beginPath(); ctx.arc(X,Y,S*(1+1.5*k),0,7); ctx.stroke(); }
    if(k===0){ ctx.strokeStyle='rgba(190,120,255,.9)'; ctx.setLineDash([3,3]); ctx.lineWidth=1.5; ctx.beginPath(); ctx.arc(X,Y,S,0,7); ctx.stroke(); ctx.setLineDash([]);
      if(view.s>3) label(X,Y+S+12,T('noch nicht da')); }
    ctx.restore(); }
}
// the step in the Story tab's list (story.js)
ST_ARTEN.push(['wirbel','🌀 Psynergie-Vortex erscheint / verschwindet']); ST_ART.wirbel=ST_ARTEN[ST_ARTEN.length-1][1];
