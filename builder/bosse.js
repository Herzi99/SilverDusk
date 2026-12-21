// ---------- Bosse: bosses placed in the world (boss.go, boss_kampf.go) ----------
// P.bosse: [{id, name, ort ('dd:69' | 'stadt:<name>'), x, z, dir, char|design, start ('reden'|'zone'|'szene'), radius,
//   text, textVorher, bedingung, bedingungAus, gruppe | gegner:[{gegner, anzahl, hp, pp, angriff, abwehr, tempo, stufe,
//   erfahrung, muenzen, gegenstand, chance}], musik, hintergrund, flucht, nochmal, beute:[{gegenstand, anzahl, chance}],
//   muenzen, merker, zoneMerker, aus}]
// The town tab places them (tool 👹 Boss) on the map of the open place; a story scene starts a boss's fight with the
// step „Kampf beginnen“ and can follow its win („Nach Szene“ → the boss).
const BOSS_MAX_ENEMIES=5, BOSS_MAX_KIND=3, BOSS_MAX_LOOT=6;
// the field figure of a boss of the game (enemy → character), suggested when it is chosen
const BOSS_FIG={199:108,200:108,203:109,204:109,190:131,191:131,193:139,137:154,138:154,139:154,140:155,141:155,142:155,71:156,224:157,
  211:158,212:158,213:158,214:158,215:158,217:159,216:160,143:161,144:161,194:161,195:161,196:161,148:890,149:890,150:890,151:890,152:890,153:890};
// a chance in percent as the game rounds an enemy's drop (1/1, 1/2, 1/4, …)
const BOSS_WIRBEL=[['','– kein Wirbel –'],['versiegeln','Versiegelt die Psynergie'],['pp','PP-Entzug']];
const BOSS_CHANCES=[100,50,25,12.5,6.25,3.125,1.5625,0.78];
function bosse(){ if(!P.bosse) P.bosse=[]; return P.bosse; }
function curOrt(){ const c=city(); return c.dd?c.e.ort:'stadt:'+c.name; }
function bossLabel(b){ return (b&&b.name)||T('Boss'); }
function bossEnemy(id){ return (GEGNER.typen||[]).find(t=>t.id===id); }
function bossNew(p){
  const m=allocFlag(); if(!m){ toast(T('Keine Merker mehr frei')); return null; }
  const b={id:'b'+Date.now().toString(36)+Math.random().toString(36).slice(2,4),name:T('Boss')+' '+(bosse().length+1),ort:curOrt(),x:snapV(p.x),z:snapV(p.z),dir:180,
    char:typeof figChar==='number'&&figChar?figChar:108,start:'reden',merker:m,gegner:[]};
  if(typeof figChar==='string'){ b.design=figChar; delete b.char; }
  bosse().push(b); return b;
}
function bossEnsureFlags(){ for(const b of P.bosse||[]){ if(!b.merker) b.merker=allocFlag(); if(b.start==='zone'&&!b.zoneMerker) b.zoneMerker=allocFlag(); } }
function bossRadius(b){ return b.radius||2; }
function bossDraw(){
  const ort=curOrt();
  bosse().forEach((b,i)=>{ if(b.ort!==ort) return; const isSel=sel&&sel.kind==='boss'&&sel.i===i, X=sx(b.x), Y=sy(b.z), R=Math.max(7,view.s*0.9), a=(b.dir||0)*Math.PI/180;
    if(b.start==='zone'){ const Rr=Math.max(5,bossRadius(b)*view.s); ctx.save(); ctx.fillStyle='rgba(220,60,60,.15)'; ctx.strokeStyle=isSel?getCss('--sel'):'#e05050'; ctx.lineWidth=1.5; ctx.setLineDash([5,4]); ctx.beginPath(); ctx.arc(X,Y,Rr,0,7); ctx.fill(); ctx.stroke(); ctx.restore(); }
    ctx.fillStyle='rgba(120,0,0,.45)'; ctx.beginPath(); ctx.ellipse(X,Y,R*1.2,R*0.7,0,0,7); ctx.fill();
    ctx.strokeStyle=isSel?getCss('--sel'):'#ff6a6a'; ctx.lineWidth=2; ctx.beginPath(); ctx.moveTo(X,Y); ctx.lineTo(X+Math.sin(a)*R*1.7,Y-Math.cos(a)*R*1.7); ctx.stroke();
    const im=figIcon(b), S=Math.max(20,view.s*2.8); if(im&&im.complete) ctx.drawImage(im,X-S/2,Y-S*0.95,S,S);
    if(isSel){ ctx.strokeStyle=getCss('--sel'); ctx.setLineDash([4,3]); ctx.strokeRect(X-S/2,Y-S*0.95,S,S); ctx.setLineDash([]); }
    if(view.s>3) label(X,Y-S-4,'👹 '+bossLabel(b)+(b.aus?' ('+T('aus')+')':'')); });
}
function bossHit(p){ const ort=curOrt(), B=bosse(); for(let i=B.length-1;i>=0;i--){ const b=B[i]; if(b.ort===ort&&Math.hypot(p.x-b.x,p.z-b.z)<Math.max(1,9/view.s)) return {kind:'boss',i}; } return null; }
function bossDup(){ const b=JSON.parse(JSON.stringify(bosse()[sel.i])); b.id='b'+Date.now().toString(36); b.x+=2; b.z+=2; b.name=(b.name||T('Boss'))+' 2'; b.merker=allocFlag(); delete b.zoneMerker; bossEnsureFlags(); bosse().push(b); sel={kind:'boss',i:bosse().length-1}; renderRight(); changed(); }
// options for „Nach Szene“ (story.js): a boss's win
function bossNachOptions(){ return bosse().filter(b=>!b.aus).map(b=>['boss:'+b.id,'👹 '+T('Sieg über')+' '+bossLabel(b)]); }
function bossByRef(ref){ return ref&&ref.startsWith('boss:')?bosse().find(b=>b.id===ref.slice(5)):null; }
// the bosses' places, for the panel's place list
function bossPlaceLabel(ort){ return ort.startsWith('stadt:')?ort.slice(6):placeLabel(ort); }

// a scene step „Kampf beginnen“ (story.js and the scene editor of the town tab)
function bossStepFields(body,x){
  const r=document.createElement('div'); r.className='row'; r.innerHTML=`<label>${esc(T('Gegen'))}</label>`;
  const s=document.createElement('select'); s.style.cssText='flex:1;min-width:0';
  s.innerHTML=`<option value="">${esc(T('– Boss wählen –'))}</option>`+bosse().map(b=>`<option value="${esc(b.id)}">${esc(bossLabel(b)+' · '+bossPlaceLabel(b.ort))}</option>`).join('');
  s.value=x.boss||''; s.onchange=()=>{ snapshot(); if(s.value) x.boss=s.value; else delete x.boss; changed(); renderRight(); };
  r.appendChild(s); body.appendChild(r);
  const b=bosse().find(q=>q.id===x.boss);
  if(b) body.appendChild(btn('👹 '+T('Boss bearbeiten')+' →',false,()=>bossOpen(b)));
  body.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Der Kampf beginnt hier: die Musik, der Hintergrund und alles andere sind die des Bosses. Danach steht die Gruppe wieder vor dem Boss (in einem anderen Ort: wo Matthew zu Beginn der Szene steht). Schritte danach laufen nicht mehr; was nach dem Sieg geschieht, baust du als eigene Szene „Nach Szene“ → Sieg über den Boss.'))+'</p>');
}
function bossOpen(b){ const i=bosse().indexOf(b); if(i<0) return;
  if(b.ort.startsWith('dd:')){ openDD(b.ort).then(()=>{ sel={kind:'boss',i}; tool='select'; renderLeft(); renderRight(); draw(); }); return; }
  const ci=P.staedte.findIndex(c=>'stadt:'+c.name===b.ort); if(ci<0) return; ddOrt=null; cityIdx=ci; setMode('stadt'); sel={kind:'boss',i}; tool='select'; fitCity(); refreshAll(); }

function bossPanel(R,b,i){
  R.insertAdjacentHTML('beforeend',`<h3>👹 ${esc(T('Boss'))} ${betaTag()}</h3>`);
  const row=label=>{ const r=document.createElement('div'); r.className='row'; if(label) r.innerHTML=`<label>${esc(T(label))}</label>`; return r; };
  const sec=(title,open)=>{ const d=document.createElement('details'); d.className='sec'; d.open=open!==false; const s=document.createElement('summary'); s.textContent=T(title); d.appendChild(s); R.appendChild(d); return d; };
  const numIn=(v,min,max,ph,on,w)=>{ const e=document.createElement('input'); e.type='number'; e.min=min; e.max=max; e.style.width=(w||70)+'px'; e.value=v==null?'':v; if(ph!=null) e.placeholder=ph;
    e.onchange=()=>{ snapshot(); const t=e.value.trim(); on(t===''?null:Math.max(min,Math.min(max,Math.round(+t||0)))); changed(); renderRight(); }; return e; };
  const sel2=(opts,v,on)=>{ const s=document.createElement('select'); s.style.cssText='flex:1;min-width:0'; s.innerHTML=opts.map(([k,n])=>`<option value="${esc(String(k))}">${esc(n)}</option>`).join(''); s.value=v==null?'':String(v); s.onchange=()=>{ snapshot(); on(s.value); changed(); renderRight(); }; return s; };
  { const r=row('Name'); const n=document.createElement('input'); n.style.flex='1'; n.value=b.name||''; n.onchange=()=>{ snapshot(); if(n.value.trim()) b.name=n.value.trim(); else delete b.name; changed(); draw(); }; r.appendChild(n); R.appendChild(r); }
  { const l=document.createElement('label'); l.className='row'; l.innerHTML=`<input type="checkbox" ${b.aus?'checked':''}> <span>${esc(T('Nicht bauen (bleibt im Projekt)'))}</span>`; l.querySelector('input').onchange=e=>{ snapshot(); if(e.target.checked) b.aus=true; else delete b.aus; changed(); draw(); }; R.appendChild(l); }
  // the figure
  const fa=sec('Figur auf der Karte');
  { const p=figPerson(b), ic=figIcon(b), dsg=b.design?figDesign(b.design):null;
    fa.insertAdjacentHTML('beforeend',`<div class="row"><img src="${ic&&ic.src?ic.src:(p?p.icon:'')}" style="width:56px;image-rendering:pixelated"><span class="hint">${dsg?'★ '+esc(dsg.name):esc(p?p.model:'?')}</span></div>`);
    const r=row(''); r.appendChild(btn(T('Andere Figur …'),false,()=>figPick(b)));
    const sug=[...new Set((b.gegner||[]).map(g=>BOSS_FIG[g.gegner]).concat(b.gruppe?[]:[]).filter(c=>c&&PERSON[c]&&c!==b.char))];
    for(const c of sug.slice(0,3)) r.appendChild(btn(T('Feldmodell des Gegners'),false,()=>{ snapshot(); delete b.design; b.char=c; changed(); renderRight(); draw(); },PERSON[c].model));
    fa.appendChild(r);
    const pr=row('Position'); pr.insertAdjacentHTML('beforeend',`x <input type="number" step="0.5" value="${b.x}" style="width:64px"> z <input type="number" step="0.5" value="${b.z}" style="width:64px">`);
    const [ix,iz]=pr.querySelectorAll('input'); ix.onchange=()=>{ snapshot(); b.x=+ix.value; changed(); draw(); }; iz.onchange=()=>{ snapshot(); b.z=+iz.value; changed(); draw(); }; fa.appendChild(pr);
    const dr=row('Blickrichtung'); dr.insertAdjacentHTML('beforeend',`<input type="range" min="0" max="315" step="45" value="${b.dir||0}" style="flex:1"><span>${b.dir||0}°</span>`);
    const di=dr.querySelector('input'); di.oninput=()=>{ b.dir=+di.value; dr.querySelector('span').textContent=b.dir+'°'; draw(); }; di.onchange=()=>{ snapshot(); changed(); }; fa.appendChild(dr);
    fa.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Nach dem Kampf steht die Gruppe vor dem Boss, in seiner Blickrichtung. Nach einem Sieg ist er fort, auch nach Speichern und Laden.'))+'</p>'); }
  // how the fight starts
  const sa=sec('Wie der Kampf beginnt');
  { const r=row(''); [['reden','💬 Ansprechen'],['zone','⭕ Kreis betreten'],['szene','🎬 In einer Szene']].forEach(([v,n])=>r.appendChild(btn(T(n),(b.start||'reden')===v,()=>{ snapshot(); b.start=v; if(v==='zone'){ if(!b.radius) b.radius=2; if(!b.zoneMerker) b.zoneMerker=allocFlag(); } changed(); renderRight(); draw(); }))); sa.appendChild(r);
    if(b.start==='zone'){ const rr=row('Größe'); const v=bossRadius(b); rr.insertAdjacentHTML('beforeend',`<input type="range" min="1" max="8" step="0.5" value="${v}" style="flex:1"><span>${v}</span>`);
      const rg=rr.querySelector('input'); rg.onpointerdown=()=>snapshot(); rg.oninput=()=>{ b.radius=+rg.value; rr.querySelector('span').textContent=rg.value; changed(); draw(); }; sa.appendChild(rr); }
    sa.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T(b.start==='zone'?'Geht die Gruppe in den Kreis, sagt der Boss seinen Text und der Kampf beginnt.':b.start==='szene'?'Eine Szene im Reiter „Story“ beginnt den Kampf mit dem Schritt „⚔ Kampf beginnen“. Angesprochen sagt der Boss nur seinen Text.':'Spricht Matthew den Boss an, sagt er seinen Text und der Kampf beginnt.'))+'</p>');
    const tx=(label,key,ph)=>{ sa.insertAdjacentHTML('beforeend',`<label class="hint" style="display:block;margin-top:6px">${esc(T(label))}</label>`); const t=document.createElement('textarea'); t.className='figtext'; t.rows=2; t.style.width='100%'; sa.appendChild(langField(b,key,t,()=>changed(),ph)); sa.appendChild(t); };
    tx(b.start==='szene'?'Was der Boss sagt, wenn man ihn anspricht':'Was der Boss vor dem Kampf sagt','text',T('z. B. Du kommst hier nicht vorbei!'));
    const cr=row('Nur wenn'); cr.appendChild(numIn(b.bedingung||null,0,8191,'—',v=>{ if(v) b.bedingung=v; else { delete b.bedingung; delete b.bedingungAus; } }));
    cr.appendChild(sel2([['',T('gesetzt')],['1',T('nicht gesetzt')]],b.bedingungAus?'1':'',v=>{ if(v) b.bedingungAus=true; else delete b.bedingungAus; })); sa.appendChild(cr);
    if(b.bedingung) tx('Was er vorher sagt (solange die Bedingung nicht erfüllt ist)','textVorher','…'); }
  // the battle
  const ka=sec('Der Kampf');
  { const own=!!(b.gegner&&(b.gegner.length||!b.gruppe));
    const r=row(''); r.appendChild(btn('⚔ '+T('Eigene Gegner'),own,()=>{ snapshot(); b.gegner=b.gegner||[]; delete b.gruppe; changed(); renderRight(); }));
    r.appendChild(btn('📖 '+T('Gruppe aus dem Spiel'),!own,()=>{ snapshot(); delete b.gegner; changed(); pickFoe(b); })); ka.appendChild(r);
    if(!own){ const g=b.gruppe&&GEGNER_BY[b.gruppe], fo=document.createElement('div'); fo.className='mfoe';
      fo.innerHTML=g?`${g.bild>=0?`<img src="${GEGNER.bilder[g.bild]}">`:''}<span>${g.boss?'<span class="boss">BOSS</span> ':''}<b>${esc(foeName(g))}</b><br><small>${T('Stufe')} ${g.lv[0]===g.lv[1]?g.lv[0]:g.lv[0]+'–'+g.lv[1]} · ${g.hp} ${T('KP')}</small></span>`:`<span class="hint">${esc(T('Noch keine Gegner gewählt'))}</span>`;
      const pb=btn(T('Gegner wählen …'),!g,()=>pickFoe(b)); pb.style.marginLeft='auto'; fo.appendChild(pb); ka.appendChild(fo);
    } else bossEnemyList(ka,b);
    // music and background
    const ml=musList(); const mr=row('Musik'); const ms=document.createElement('select'); ms.style.cssText='flex:1;min-width:0';
    ms.innerHTML=`<option value="">${esc(T('wie im Spiel (Kampfmusik)'))}</option>`+ml.map(m=>`<option value="${m.nr}">${esc(musLabel(m))}</option>`).join('');
    ms.value=b.musik==null?'':String(b.musik); ms.onchange=()=>{ snapshot(); if(ms.value==='') delete b.musik; else b.musik=+ms.value; changed(); if(musPlaying!=null&&b.musik!=null) musPlay(b.musik); };
    mr.appendChild(ms); mr.appendChild(musPlayBtn(()=>b.musik==null?(ml[0]||{}).nr||0:b.musik)); ka.appendChild(mr);
    const hr=row('Hintergrund'); hr.appendChild(sel2([['',T('der des Ortes')]].concat(bossBackgrounds()),b.hintergrund||'',v=>{ if(+v) b.hintergrund=+v; else delete b.hintergrund; })); ka.appendChild(hr);
    const fl=document.createElement('label'); fl.className='row'; fl.innerHTML=`<input type="checkbox" ${b.flucht&&!b.nochmal?'checked':''} ${b.nochmal?'disabled':''}> <span>${esc(T('Die Gruppe kann fliehen'))}</span>`;
    fl.querySelector('input').onchange=e=>{ snapshot(); if(e.target.checked) b.flucht=true; else delete b.flucht; changed(); }; ka.appendChild(fl);
    const lr=row('Niederlage'); lr.appendChild(sel2([['',T('Game Over (zurück zum letzten Heiligtum)')],['1',T('Noch einmal: zurück vor den Boss')]],b.nochmal?'1':'',v=>{ if(v){ b.nochmal=true; delete b.flucht; } else delete b.nochmal; })); ka.appendChild(lr);
    ka.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T(b.nochmal?'Wie bei den Bossen des Spiels: nach einer Niederlage steht die Gruppe mit 1 KP wieder vor dem Boss; fliehen geht dann nicht.':'Wie bei gewöhnlichen Kämpfen: nach einer Niederlage geht es zum letzten Heiligtum zurück.'))+'</p>'); }
  // loot
  const la=sec('Beute nach dem Sieg',!!((b.beute||[]).length||b.muenzen));
  { const L=b.beute=b.beute||[]; const total=L.reduce((n,l)=>n+(l.anzahl||1),0);
    L.forEach((l,k)=>{ const r=row(''); const s=itemSelect(l.gegenstand,v=>{ l.gegenstand=+v; }); r.appendChild(s);
      r.appendChild(document.createTextNode('×')); r.appendChild(numIn(l.anzahl||1,1,BOSS_MAX_LOOT,null,v=>{ if(v>1) l.anzahl=v; else delete l.anzahl; },44));
      r.appendChild(sel2(BOSS_CHANCES.slice(0,6).map(c=>[c===100?'':c,c+' %']),l.chance||'',v=>{ if(+v) l.chance=+v; else delete l.chance; }));
      r.appendChild(btn('✕',false,()=>{ snapshot(); L.splice(k,1); if(!L.length) delete b.beute; changed(); renderRight(); },T('Entfernen'))); la.appendChild(r); });
    if(total<BOSS_MAX_LOOT){ const r=row(''); r.appendChild(btn('+ '+T('Gegenstand'),false,()=>{ snapshot(); const first=(GEGNER.items||[])[0]; L.push({gegenstand:first?first.id:1}); changed(); renderRight(); })); la.appendChild(r); }
    if(!L.length) delete b.beute;
    const cr=row('Münzen'); cr.appendChild(numIn(b.muenzen||null,0,99999,'0',v=>{ if(v) b.muenzen=v; else delete b.muenzen; },90)); la.appendChild(cr);
    la.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Die Gruppe bekommt die Beute am Ende des Kampfs, mit der Meldung des Spiels („… gefunden!“), höchstens sechs Gegenstände (mit dem, was die Gegner fallen lassen). Ist der Beutel voll, macht es das Spiel wie sonst.'))+'</p>'); }
  // after the win
  const wa=sec('Nach dem Sieg',false);
  wa.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Merker des Sieges'))+': <b>'+(b.merker||'?')+'</b>'+(b.zoneMerker?' · '+esc(T('Merker des Kreises'))+': '+b.zoneMerker:'')+'</p><p class="hint">'+esc(T('Eine Szene nach dem Sieg: im Reiter „Story“ bei „Nach Szene“ den Sieg über diesen Boss wählen. Am Ort des Bosses spielt sie gleich, wenn die Gruppe nach dem Kampf vor ihm steht.'))+'</p>');
  { const r=row(''); r.appendChild(btn('🎬 '+T('Neue Szene nach dem Sieg'),false,()=>{ snapshot(); const s={id:newStoryId(),name:T('Nach dem Sieg über')+' '+bossLabel(b),ort:b.ort,start:{art:'betreten',nach:'boss:'+b.id},merker:allocFlag()||undefined,szene:[]}; stories().push(s); storyIdx=stories().length-1; changed(); setMode('story'); refreshAll(); })); wa.appendChild(r); }
  R.appendChild(delBtn('Diesen Boss löschen',()=>{ snapshot(); bosse().splice(i,1); for(const s of P.story||[]) if(s.start&&s.start.nach==='boss:'+b.id) delete s.start.nach; sel=null; changed(); renderRight(); draw(); }));
  const errs=bossChecks(b); if(errs.length) R.insertAdjacentHTML('beforeend','<div class="hint" style="color:var(--warn)">'+errs.map(e=>(e.lvl==='err'?'⛔ ':'⚠ ')+esc(T(e.t))).join('<br>')+'</div>');
}
function itemSelect(v,on){ const s=document.createElement('select'); s.style.cssText='flex:1;min-width:0;max-width:200px';
  for(const x of (GEGNER.items||[]).slice().sort((a,c)=>itemName(a).localeCompare(itemName(c)))){ const o=document.createElement('option'); o.value=x.id; o.textContent=itemName(x); if(v===x.id) o.selected=true; s.appendChild(o); }
  s.onchange=()=>{ snapshot(); on(s.value); changed(); }; return s; }
// the backgrounds of the game's battle zones (the build gives the battle that one in place of the place's)
function bossBackgrounds(){ const seen=new Set(), out=[];
  for(const z of GEGNER.zonen||[]){ const bg=z.zone%100; if(!bg||seen.has(bg)) continue; seen.add(bg);
    const o=DDORTE.find(o=>z.areas.includes(o.area)); out.push([bg,(o?ddLabel(o).split(' (')[0]:T('Gebiet')+' '+z.areas[0])+' (#'+bg+')']); }
  return out.sort((a,c)=>String(a[1]).localeCompare(String(c[1]))); }
// own enemies: kind, number and values of each (empty = as in the game)
function bossEnemyList(box,b){
  const G=b.gegner, total=G.reduce((n,g)=>n+(g.anzahl||1),0);
  const types=(GEGNER.typen||[]).slice().sort((a,c)=>enemyName(a).localeCompare(enemyName(c)));
  G.forEach((g,k)=>{ const t=bossEnemy(g.gegner)||{};
    const d=document.createElement('div'); d.style.cssText='border:1px solid var(--line,#444);border-radius:6px;padding:4px 6px;margin:4px 0';
    const head=document.createElement('div'); head.className='row'; head.style.flexWrap='nowrap';
    if(g.wirbel) head.insertAdjacentHTML('beforeend','<span title="'+esc(T('Psynergie-Wirbel'))+'">🌀</span>');
    if(t.bild>=0&&GEGNER.bilder[t.bild]) head.insertAdjacentHTML('beforeend',`<img src="${GEGNER.bilder[t.bild]}" style="width:36px;height:36px">`);
    const s=document.createElement('select'); s.style.cssText='flex:1;min-width:0';
    s.innerHTML=types.map(x=>`<option value="${x.id}">${x.boss?'★ ':''}${esc(enemyName(x))} (${T('Stufe')} ${x.lv})</option>`).join(''); s.value=String(g.gegner);
    s.onchange=()=>{ snapshot(); G[k]={gegner:+s.value,anzahl:g.anzahl}; if(!G[k].anzahl) delete G[k].anzahl; changed(); renderRight(); }; head.appendChild(s);
    head.appendChild(document.createTextNode('×'));
    const n=document.createElement('select'); n.innerHTML=[1,2,3].map(v=>`<option>${v}</option>`).join(''); n.value=String(g.anzahl||1); n.onchange=()=>{ snapshot(); const v=+n.value; if(v>1) g.anzahl=v; else delete g.anzahl; changed(); renderRight(); }; head.appendChild(n);
    head.appendChild(btn('✕',false,()=>{ snapshot(); G.splice(k,1); changed(); renderRight(); },T('Entfernen'))); d.appendChild(head);
    const det=document.createElement('details'); det.open=['hp','pp','angriff','abwehr','tempo','stufe','erfahrung','muenzen','gegenstand','wirbel'].some(f=>g[f]!=null);
    det.innerHTML=`<summary class="hint">${esc(T('Werte für diesen Kampf'))}</summary>`;
    const grid=document.createElement('div'); grid.style.cssText='display:grid;grid-template-columns:auto 1fr auto 1fr;gap:3px 6px;align-items:center;margin-top:4px';
    [['hp','KP',t.hp,1,65535],['pp','PP',t.pp,0,65535],['angriff','Angriff',t.atk,0,65535],['abwehr','Abwehr',t.def,0,65535],['tempo','Tempo',t.agi,0,65535],['stufe','Stufe',t.lv,1,99],['erfahrung','Erfahrung',t.exp,0,9999999],['muenzen','Münzen',t.coins,0,65535]].forEach(([f,lab,def,min,max])=>{
      grid.insertAdjacentHTML('beforeend',`<span class="hint">${esc(T(lab))}</span>`);
      const e=document.createElement('input'); e.type='number'; e.min=min; e.max=max; e.style.width='100%'; e.placeholder=def==null?'':String(def); e.value=g[f]==null?'':g[f];
      e.onchange=()=>{ snapshot(); const v=e.value.trim(); if(v==='') delete g[f]; else g[f]=Math.max(min,Math.min(max,Math.round(+v||0))); e.value=g[f]==null?'':g[f]; changed(); }; grid.appendChild(e); });
    det.appendChild(grid);
    const dr=document.createElement('div'); dr.className='row'; dr.innerHTML=`<label>${esc(T('Lässt fallen'))}</label>`;
    const own=g.gegenstand!=null, cur=own?g.gegenstand:(t.item||0);
    const is=document.createElement('select'); is.style.cssText='flex:1;min-width:0;max-width:170px';
    is.innerHTML=`<option value="">${esc(T('wie im Spiel'))}${t.item?' ('+esc(itemName((GEGNER.items||[]).find(x=>x.id===t.item)||{en:'#'+t.item}))+')':''}</option><option value="0">${esc(T('nichts'))}</option>`+(GEGNER.items||[]).slice().sort((a,c)=>itemName(a).localeCompare(itemName(c))).map(x=>`<option value="${x.id}">${esc(itemName(x))}</option>`).join('');
    is.value=own?String(g.gegenstand):''; is.onchange=()=>{ snapshot(); if(is.value==='') { delete g.gegenstand; delete g.chance; } else g.gegenstand=+is.value; changed(); renderRight(); }; dr.appendChild(is);
    if(own&&g.gegenstand){ dr.appendChild(document.createTextNode(' ')); const cs=document.createElement('select'); cs.innerHTML=BOSS_CHANCES.map(c=>`<option value="${c===100?'':c}">${c} %</option>`).join(''); cs.value=g.chance?String(g.chance):''; cs.onchange=()=>{ snapshot(); if(+cs.value) g.chance=+cs.value; else delete g.chance; changed(); }; dr.appendChild(cs); }
    else if(!own&&t.item&&t.rate) dr.insertAdjacentHTML('beforeend',`<span class="hint">${(100/Math.pow(2,t.rate-1)).toFixed(t.rate>3?2:0)} %</span>`);
    det.appendChild(dr);
    // a Psynergy vortex: its moves seal the party's Psynergy or drain PP while it stands
    const wr=document.createElement('div'); wr.className='row'; wr.innerHTML=`<label>${esc(T('Psynergie-Wirbel'))}</label>`;
    const ws=document.createElement('select'); ws.style.cssText='flex:1;min-width:0'; ws.innerHTML=BOSS_WIRBEL.map(([v,n])=>`<option value="${v}">${esc(T(n))}</option>`).join(''); ws.value=g.wirbel||'';
    ws.onchange=()=>{ snapshot(); if(ws.value){ g.wirbel=ws.value; if(!g.wirbelStaerke) g.wirbelStaerke=2; } else { delete g.wirbel; delete g.wirbelStaerke; } changed(); renderRight(); }; wr.appendChild(ws);
    if(g.wirbel){ const st=document.createElement('select'); st.innerHTML=[[1,'selten'],[2,'oft'],[3,'immer']].map(([v,n])=>`<option value="${v}">${esc(T(n))}</option>`).join(''); st.value=String(g.wirbelStaerke||2); st.onchange=()=>{ snapshot(); g.wirbelStaerke=+st.value; changed(); }; wr.appendChild(st); }
    det.appendChild(wr);
    if(g.wirbel) det.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Solange der Wirbel steht, setzt er in seinen Zügen die Bewegung des Spiels ein: „Versiegeln“ (Bind) sperrt einem aus der Gruppe die Psynergie, „PP-Entzug“ (Psy Drain) nimmt PP. Fällt er, hört es auf; eine Versiegelung vergeht nach den Regeln des Spiels. Im Kampf sieht er aus wie der gewählte Gegner und trägt dessen Namen.'))+'</p>');
    det.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Leer: wie im Spiel. Die Werte gelten nur in diesem Kampf, der Gegner bleibt sonst überall, wie er ist. Gleiche Gegner eines Kampfs haben dieselben Werte.'))+'</p>');
    d.appendChild(det); box.appendChild(d); });
  const r=document.createElement('div'); r.className='row';
  if(total<BOSS_MAX_ENEMIES&&G.length<5&&types.length) r.appendChild(btn('+ '+T('Gegnerart'),false,()=>{ snapshot(); const used=new Set(G.map(g=>g.gegner)); const t=types.find(x=>!used.has(x.id)); G.push({gegner:t.id}); changed(); renderRight(); }));
  if(total<BOSS_MAX_ENEMIES&&G.length<5&&types.length) r.appendChild(btn('🌀 '+T('Psynergie-Wirbel'),false,()=>{ snapshot(); G.push({gegner:bossEnemy(18)?18:types[0].id,wirbel:'versiegeln',wirbelStaerke:2}); changed(); renderRight(); },T('Ein Gegner, der die Psynergie der Gruppe behindert, solange er steht')));
  r.insertAdjacentHTML('beforeend',`<span class="hint">${total} / ${BOSS_MAX_ENEMIES} ${esc(T('Gegner im Kampf'))}</span>`); box.appendChild(r);
  if(!types.length) box.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Die Liste der Gegner erscheint, sobald eine ROM geladen ist.'))+'</p>');
}
// checks of one boss ({lvl, t}); bossAllChecks: all of them for the Projekt tab
function bossChecks(b){ const out=[], add=(lvl,t)=>out.push({lvl,t});
  const ortOK=b.ort&&(b.ort.startsWith('dd:')||P.staedte.some(c=>'stadt:'+c.name===b.ort)); if(!ortOK) add('err','Den Ort des Bosses gibt es nicht mehr.');
  if(!b.design&&!(b.char>=8)) add('err','Keine Figur gewählt.');
  if(b.design&&!figDesign(b.design)) add('err','Die eigene Figur gibt es nicht mehr.');
  const own=b.gegner&&(b.gegner.length||!b.gruppe);
  if(own){ const n=b.gegner.reduce((s,g)=>s+(g.anzahl||1),0); if(!n) add('err','Keine Gegner gewählt.'); if(n>BOSS_MAX_ENEMIES) add('err','Mehr als fünf Gegner in einem Kampf.');
    const ids=b.gegner.map(g=>g.gegner); if(new Set(ids).size!==ids.length) add('err','Ein Gegner steht zweimal in der Liste: nimm die Anzahl.');
    if(b.gegner.some(g=>g.hp===0)) add('warn','Ein Gegner mit 0 KP.'); }
  else if(!(b.gruppe>0)) add('err','Keine Gegner gewählt.');
  if((b.beute||[]).reduce((n,l)=>n+(l.anzahl||1),0)>BOSS_MAX_LOOT) add('err','Mehr als sechs Gegenstände Beute.');
  if(!b.merker) add('err','Kein Merker (Projekt neu laden).');
  if(b.start==='szene'&&!bossUsedInScene(b)) add('warn','Keine Szene beginnt diesen Kampf (Schritt „⚔ Kampf beginnen“).');
  if(b.start!=='szene'&&!String(b.text||'').trim()) add('warn','Der Boss sagt nichts vor dem Kampf.');
  if(b.flucht&&b.nochmal) add('warn','Mit „Noch einmal“ kann die Gruppe nicht fliehen.');
  if(b.musik!=null&&!musList().some(m=>m.nr===b.musik)&&musList().length) add('warn','Das Musikstück gibt es in dieser ROM nicht.');
  return out; }
function bossUsedInScene(b){ const has=st=>(st||[]).some(x=>x.art==='kampf'&&x.boss===b.id);
  if((P.story||[]).some(s=>!s.aus&&has(s.szene))) return true;
  for(const o of [...(P.staedte||[]),...(P.ddOrte||[])]){ if((o.figuren||[]).some(f=>has(f.szene))||(o.ausloeser||[]).some(a=>has(a.szene))||has(o.szene)) return true; }
  return false; }
function bossAllChecks(){ const out=[]; bosse().forEach((b,i)=>{ if(b.aus) return; for(const c of bossChecks(b)) if(c.lvl==='err') out.push({t:'Boss „'+bossLabel(b)+'“: '+T(c.t),i,boss:b}); });
  if(bosse().filter(b=>!b.aus).length>59) out.push({t:T('Mehr als 59 Bosse passen nicht ins Spiel.')});
  return out; }
// checks of a place in the town tab: the bosses standing there
function bossPlaceChecks(c,out){ const ort=c.dd?c.e.ort:'stadt:'+c.name; bosse().forEach((b,i)=>{ if(b.ort!==ort||b.aus) return; for(const k of bossChecks(b)) out.push({lvl:k.lvl,t:'Boss „'+bossLabel(b)+'“: '+T(k.t),x:b.x,z:b.z,sel:{kind:'boss',i}}); }); return out; }
// scene steps: the step „Kampf beginnen“ in both step lists, a summary for story.js
if(typeof SZ_ARTEN!=='undefined') SZ_ARTEN.push(['kampf','⚔ Kampf beginnen']);
if(typeof ST_ARTEN!=='undefined'){ ST_ARTEN.push(['kampf','⚔ Kampf beginnen']); ST_ART.kampf='⚔ Kampf beginnen'; }
function bossStepSummary(x){ const b=bosse().find(q=>q.id===x.boss); return b?bossLabel(b):'?'; }
