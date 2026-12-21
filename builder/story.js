// ---------- Story-Baukasten: scenes of the story (src/story.go) ----------
// A scene belongs to one place (a town or room of the project, or one of
// Dark Dawn's places). It has a start (when it plays), the people who take
// part with their starting spots, „Kamera-Szene Start“, a list of steps and
// „Kamera-Szene Ende“. ▶ Vorschau plays it here on the map; ▶ Im Spiel
// builds a test ROM and starts Silver Dawn with a saved game in the place.
let storyIdx=0, storyStep=-1, storyPick=null, storyDrag=null, storyPrev=null, storyOpen={};
// ✏ Weg zeichnen: the walking step whose way is being drawn ({o: the step,
// n: points clicked so far; the first click starts a new way})
let storyWeg=null;
function stories(){ if(!P.story) P.story=[]; return P.story; }
function curStory(){ const s=stories(); if(storyIdx>=s.length) storyIdx=s.length-1; return storyIdx>=0?s[storyIdx]:null; }
function newStoryId(){ return 's'+Date.now().toString(36)+Math.random().toString(36).slice(2,5); }
const ST_ARTEN=[
  ['sagen','💬 Sagt etwas'],['blick','👀 Schaut zu jemandem'],['richtung','🧭 Dreht sich in eine Richtung'],['anim','🙋 Geste / Bewegung'],['blase','❗ Gefühlsblase'],
  ['gehen','🚶 Geht zu einem Punkt'],['platz','📍 Steht sofort an einem Punkt'],
  ['kamera','🎥 Kamera schaut auf einen Punkt'],['folgen','🎥 Kamera folgt einer Person'],['abstand','🎥 Kamera näher oder weiter weg'],['drehen','🎥 Kamera dreht sich'],['hoehe','🎥 Kamera schaut steiler oder flacher'],['zurueck','🎥 Kamera zurück zur Gruppe'],
  ['musik','🎵 Musik spielen'],['ortsmusik','🎵 Musik des Ortes wieder'],['musikaus','🔇 Musik ausblenden'],
  ['abblenden','🌑 Bild abblenden'],['aufblenden','🌕 Bild aufblenden'],
  ['gegenstand','🎁 Gegenstand erhalten'],['muenzen','💰 Münzen erhalten'],['warten','⏳ Warten'],['merker','🚩 Merker setzen oder löschen']];
const ST_ART=Object.fromEntries(ST_ARTEN);
// steps that may run together with the next one (szene.go: the wait word)
const ST_ZUGLEICH=new Set(['kamera','folgen','abstand','drehen','hoehe','zurueck','gehen','richtung','anim','abblenden','aufblenden']);
// the speech windows of the game ({F015}, szene.go sceneStyles)
const ST_STILE=[['','Sprechblase (normal)'],['schreien','Schreien / wütend (gezackt)'],['leise','Leise / Erinnerung (blass)'],['dunkel','Dunkel / geheimnisvoll'],['geist','Geist / Gedanke (leuchtend)'],
  ['stimme','Stimme aus dem Off (ohne Fenster, oben)'],['band','Stimme auf dunklem Band'],['kasten','Erzähler-Kasten (türkis)'],['gold','Meldung (Goldrahmen)'],['gross','Großes Fenster mit Bild'],
  ['brief','Brief'],['pergament','Pergament (groß)'],['schild','Holzschild'],['stein','Steintafel']];
const ST_LAGEN=[['','beim Sprecher'],['oben','oben'],['links','links unten'],['rechts','rechts']];
// animations most people of the game have (szene.go sceneAnims: by number)
const ST_ANIMS=['YES','NO','BIKU','KI','DO','AI','RAKU','STAND'];
const ST_ANIM_DE={YES:'Nickt',NO:'Schüttelt den Kopf',BIKU:'Zuckt erschrocken zusammen',KI:'Freut sich',DO:'Ärgert sich',AI:'Ist traurig',RAKU:'Ist fröhlich',STAND:'Steht (wieder normal)',
  IRAIRA:'Ungeduldig',LOOK:'Schaut sich um',LOOK_W:'Schaut sich um (warten)',PANPAN:'Klopft sich ab',CLENCH_HAND:'Ballt die Faust',STAND_FIRM:'Steht fest',SUPPORT:'Stützt jemanden',DOWNFALL:'Fällt hin',
  BOW:'Verbeugt sich',BOWING:'Verbeugung',BOW_KEEP:'Bleibt verbeugt',BOW_UP:'Richtet sich auf',GETUP:'Steht auf',ITEM:'Hält etwas hoch',LETTER:'Liest einen Brief',ACTION:'Wirkt Psynergie',BATTLE:'Kampfhaltung',
  TEAR_STA:'Weint',TEAR_WIPE:'Wischt Tränen weg',BIKKURI:'Erschrickt',THINK_STA:'Denkt nach',THINK_LO:'Denkt nach (schaut)',DADDY:'Ruft',ITATA:'Hat Schmerzen',GOSTAND:'Geht in Stellung',SELECT:'Wählt aus',
  ENG_STAND:'Psynergie: bereit',ENG_ACT_PUSH:'Psynergie: schieben',ENG_ACT_PULL:'Psynergie: ziehen',PUSH:'Schiebt',PULL:'Zieht',FALL:'Fällt',LAND:'Landet',SKI:'Rutscht'};
function stAnimName(a){ if(ST_ANIM_DE[a]) return T(ST_ANIM_DE[a]); return animName(a); }
const ST_PARTY=[['matthew','Matthew'],['gruppe1','2. in der Gruppe'],['gruppe2','3. in der Gruppe'],['gruppe3','4. in der Gruppe']];
const ST_STARTS=[['betreten','Beim Betreten des Ortes'],['zone','Wenn die Gruppe in einen Kreis geht'],['figur','Wenn jemand angesprochen wird']];

// ---- places ----
function storyPlaces(){
  const out=P.staedte.map(c=>({v:'stadt:'+c.name,t:c.name,grp:'own'}));
  for(const o of DDORTE) out.push({v:'dd:'+o.area,t:ddLabel(o),grp:'dd'});
  return out;
}
function storyPlaceLabel(ort){ if(!ort) return T('kein Ort'); if(ort.startsWith('stadt:')) return ort.slice(6); return placeLabel(ort); }
// opens the scene's place on the map (as the town tab does)
async function storyShowPlace(s){
  if(!s||!s.ort){ return; }
  if(s.ort.startsWith('dd:')){
    const a=+s.ort.slice(3);
    if(ddOrt!==s.ort){ ddOrt=s.ort; ddView=null; sel=null; }
    if(!DDMAPS[a]){ toast(T('Karte wird geladen …')); try{ await ddMapLoad(a); }catch(err){ toast(T('Karte ließ sich nicht laden')+': '+err); } ddView=null; }
  } else { const i=P.staedte.findIndex(c=>c.name===s.ort.slice(6)); if(i>=0){ ddOrt=null; ddView=null; cityIdx=i; sel=null; } }
  groundDirty=true; fitCity(); if(mode==='story'){ renderLeft(); renderRight(); } draw();
}
function storyPlaceOK(s){ if(!s||!s.ort) return false; if(s.ort.startsWith('stadt:')) return P.staedte.some(c=>c.name===s.ort.slice(6)); return true; }
function storyOnMap(s){ return storyPlaceOK(s)&&(s.ort.startsWith('dd:')?ddOrt===s.ort:!ddOrt&&P.staedte[cityIdx]&&P.staedte[cityIdx].name===s.ort.slice(6)); }
// the place's own people a scene can name
function storyPlacePeople(s){
  const out=[]; if(!storyOnMap(s)) return out; const c=city();
  if(c.dd){ const seen=new Set(); for(const p of ((c.map||{}).people||[])){ if(seen.has(p.char)) continue; seen.add(p.char); out.push({id:'c'+p.char,char:p.char,x:p.x,z:p.z,dir:p.dir,label:PERSON[p.char]?figLabel(PERSON[p.char]):('c'+p.char)}); } }
  (c.figuren||[]).forEach((f,i)=>{ if(f.id){ const fp=figPerson(f); out.push({id:f.id,char:f.char,design:f.design,x:f.x,z:f.z,dir:f.dir,label:figLabel(fp)+' ('+T('Figur')+' '+(i+1)+')',own:true}); } });
  return out;
}
// ---- people of the scene ----
function stFigLabel(f){ if(!f) return '?'; if(f.name) return f.name; const p=ST_PARTY.find(x=>x[0]===f.wer); if(p) return T(p[1]);
  if(f.design){ const d=figDesign(f.design); if(d) return '★ '+d.name; } const pp=PERSON[f.char]||(f.wer&&/^c\d+$/.test(f.wer)?PERSON[+f.wer.slice(1)]:null); return pp?figLabel(pp):(f.wer||'?'); }
function stFigIcon(f){ if(f.wer==='matthew'||/^gruppe/.test(f.wer||'')){ const p=LEUTE.flatMap(g=>g.leute).find(q=>/^mut00/.test(q.model)); return p?PICONS[p.char]:null; }
  if(f.design){ const d=figDesign(f.design); return d?designPreview(d):null; } if(f.char) return PICONS[f.char]; if(/^c\d+$/.test(f.wer||'')) return PICONS[+f.wer.slice(1)]; return null; }
function stFigPerson(f){ if(f.design){ const d=figDesign(f.design); return d?PERSON[d.base]:null; } if(f.char) return PERSON[f.char]; if(/^c\d+$/.test(f.wer||'')) return PERSON[+f.wer.slice(1)];
  if(f.wer==='matthew') return LEUTE.flatMap(g=>g.leute).find(q=>/^mut00/.test(q.model))||null; return null; }
// who a step can name: [value, label]
function stWho(s,withNarrator){
  const out=[]; if(withNarrator) out.push(['erzaehler','📜 '+T('Erzähler (niemand spricht)')]);
  for(const f of s.figuren||[]) out.push([f.id,'🎭 '+stFigLabel(f)]);
  const named=new Set((s.figuren||[]).map(f=>f.wer).filter(Boolean));
  for(const [v,n] of ST_PARTY) if(!named.has(v)) out.push([v,T(n)]);
  for(const p of storyPlacePeople(s)) if(!named.has(p.id)) out.push([p.id,p.label]);
  return out;
}
function stWhoLabel(s,v){ if(!v) return '?'; if(v==='erzaehler') return T('Erzähler'); const f=(s.figuren||[]).find(x=>x.id===v); if(f) return stFigLabel(f); const p=ST_PARTY.find(x=>x[0]===v); if(p) return T(p[1]); const q=storyPlacePeople(s).find(x=>x.id===v); return q?q.label:v; }
// the model's animations of who (from the catalogue of people)
function stAnimsOf(s,who){
  const f=(s.figuren||[]).find(x=>x.id===who||x.wer===who); let p=f?stFigPerson(f):null;
  if(!p){ if(who==='matthew'||/^gruppe/.test(who||'')) p=LEUTE.flatMap(g=>g.leute).find(q=>/^mut00/.test(q.model)); else { const q=storyPlacePeople(s).find(x=>x.id===who); if(q) p=q.design?(figDesign(q.design)?PERSON[figDesign(q.design).base]:null):PERSON[q.char]; } }
  return p?(p.anims||[]):null;
}
// ---- the scene simulated up to a step: where everyone stands, the camera ----
function stSim(s,upto){
  const pos={}; const party=[['matthew',0],['gruppe1',1],['gruppe2',2],['gruppe3',3]];
  const sp=storyStartSpot(s);
  party.forEach(([w,k])=>{ pos[w]={x:sp[0]-k*0.9,z:sp[1]+k*0.4,dir:180,party:true}; });
  for(const p of storyPlacePeople(s)) pos[p.id]={x:p.x,z:p.z,dir:p.dir||0,place:true};
  for(const f of s.figuren||[]){ const k=f.wer||f.id; pos[k]={x:f.x,z:f.z,dir:f.dir||0,fig:f}; if(f.wer) pos[f.id]=pos[k]; }
  const cam={x:pos.matthew.x,z:pos.matthew.z,dist:1,turn:0,steep:45,follow:'matthew'};
  if(s.kameraStart&&s.kameraStart.kamera){ cam.x=s.kameraStart.x; cam.z=s.kameraStart.z; cam.follow=null; }
  const steps=s.szene||[]; const key=w=>{ const f=(s.figuren||[]).find(x=>x.id===w); return f?(f.wer||f.id):w; };
  for(let i=0;i<=upto&&i<steps.length;i++){ const st=steps[i], w=key(st.wer);
    if((st.art==='gehen'||st.art==='platz')&&pos[w]){ const p=pos[w]; if(st.art==='gehen'){ const d=stWalkDir(stWalkPts([p.x,p.z],st)); if(d!=null) p.dir=d; } p.x=st.x; p.z=st.z; if(st.art==='platz'&&st.dir!=null) p.dir=st.dir; }
    if(st.art==='richtung'&&pos[w]) pos[w].dir=st.wert||0;
    if(st.art==='blick'&&pos[w]&&pos[key(st.wen)]){ const a=pos[w],b=pos[key(st.wen)]; a.dir=(Math.atan2(b.x-a.x,-(b.z-a.z))*180/Math.PI+360)%360; }
    if(st.art==='kamera'){ cam.x=st.x||0; cam.z=st.z||0; cam.follow=null; }
    if(st.art==='folgen'){ cam.follow=w||'matthew'; }
    if(st.art==='abstand') cam.dist=st.wert||1;
    if(st.art==='drehen') cam.turn=st.wert||0;
    if(st.art==='hoehe') cam.steep=st.wert||45;
    if(st.art==='zurueck'){ cam.follow='matthew'; cam.dist=1; cam.turn=0; cam.steep=45; }
  }
  if(cam.follow&&pos[cam.follow]){ cam.x=pos[cam.follow].x; cam.z=pos[cam.follow].z; }
  return {pos,cam};
}
// a walking step's points: where the person stands (from), the points of
// its way (weg, szene.go: one walk to each), the target
function stWalkPts(from,x){ return [from].concat((x.weg||[]).map(q=>[q[0],q[1]])).concat([[x.x||0,x.z||0]]); }
function stWalkLen(pts){ let d=0; for(let k=1;k<pts.length;k++) d+=Math.hypot(pts[k][0]-pts[k-1][0],pts[k][1]-pts[k-1][1]); return d; }
function stDirTo(a,b){ return (Math.atan2(b[0]-a[0],-(b[1]-a[1]))*180/Math.PI+360)%360; }
// the facing at the end of a walk: along its last part that moves
function stWalkDir(pts){ for(let k=pts.length-1;k>0;k--) if(pts[k][0]!==pts[k-1][0]||pts[k][1]!==pts[k-1][1]) return stDirTo(pts[k-1],pts[k]); return null; }
function stKey(s,w){ const f=(s.figuren||[]).find(x=>x.id===w); return f?(f.wer||f.id):w; }
// where the person of step i stands before it
function stFrom(s,i){ const x=(s.szene||[])[i]; const p=stSim(s,i-1).pos[stKey(s,x.wer)]; return p?[p.x,p.z]:[x.x||0,x.z||0]; }
// frames until the next step starts: a walk takes as long as its way (as
// ▶ Vorschau plays it); with „zugleich“ the next step starts with the last
// part of the way (szene.go waits at each point before it)
function stStepTime(s,x,i){
  if(x.art==='gehen'){ const pts=stWalkPts(stFrom(s,i),x); return x.zugleich?stWalkLen(pts.slice(0,-1))*20:storyDur(x,pts); }
  return x.zugleich?0:storyDur(x); }
function storyStartSpot(s){ const m=(s.figuren||[]).find(f=>f.wer==='matthew'); if(m) return [m.x,m.z];
  const st=s.start||{}; if(st.art==='zone') return [st.x||0,st.z||0];
  if(storyOnMap(s)){ const c=city(); const e=(c.marken||[]).find(m=>m.typ==='eingang'); if(e) return [e.x,e.z]; if(c.dd&&c.map&&c.map.people&&c.map.people.length) return [c.map.people[0].x,c.map.people[0].z+2]; }
  return [0,0]; }
// ---- walkable ground ----
function stWalkable(s,x,z){
  if(!storyOnMap(s)) return true; const c=city();
  if(c.dd){ const g=c.map&&c.map.begehbar; if(!g) return true; const i=Math.floor(x)-g.x0, j=Math.floor(z)-g.z0; const r=g.rows[j]; return !!(r&&r[i]==='1'); }
  const i=Math.floor(x)-c.x0, j=Math.floor(z)-c.z0; if(i<0||j<0||i>=c.w||j>=c.h) return false; return c.boden[j][i]!=='s';
}
// ---- checks ----
function storyChecks(s){
  const out=[], add=(lvl,t,step,more)=>out.push({lvl,t,step,more});
  if(!storyPlaceOK(s)) add('err','Die Szene hat keinen Ort.');
  const st=s.start||{};
  if(!st.art) add('err','Die Szene hat keinen Start.');
  if(st.art==='figur'&&!storyPlacePeople(s).some(p=>p.own&&p.id===st.figur)) add('err','Wähle die Figur, die angesprochen wird (eine eigene Figur des Ortes).');
  if(st.art==='figur'&&st.nach) add('err','Ein Gespräch kann nicht auf eine andere Szene warten: nimm „Kreis“ um die Figur.');
  if(st.nach&&!stories().some(x=>x.id===st.nach)&&!bossByRef(st.nach)) add('err',st.nach.startsWith('boss:')?'Den Boss davor gibt es nicht mehr.':'Die Szene davor gibt es nicht mehr.');
  if(!(s.szene||[]).length) add('warn','Die Szene hat noch keine Schritte.');
  const who=new Set(stWho(s,true).map(x=>x[0]));
  for(const f of s.figuren||[]){ if(!f.wer&&!f.char&&!f.design) add('err','„'+stFigLabel(f)+'“ hat kein Aussehen.');
    if(storyOnMap(s)&&!stWalkable(s,f.x,f.z)) add('warn','„'+stFigLabel(f)+'“ steht am Start nicht auf begehbarem Boden.'); }
  (s.szene||[]).forEach((x,i)=>{
    if(x.art==='sagen'){ if(!x.wer) add('err','Sprecher fehlt.',i); else if(!who.has(x.wer)) add('err','Den Sprecher gibt es in der Szene nicht.',i); if(!String(x.text||'').trim()) add('warn','Kein Text.',i); }
    if(['blick','richtung','anim','blase','gehen','platz','folgen'].includes(x.art)&&x.wer&&!who.has(x.wer)) add('err','Diese Person gibt es in der Szene nicht.',i);
    if(['blick','anim','gehen','platz','blase','richtung'].includes(x.art)&&!x.wer) add('err','Wer fehlt.',i);
    if(x.art==='blick'&&(!x.wen||!who.has(x.wen))) add('err','Zu wem fehlt.',i);
    if((x.art==='gehen'||x.art==='platz')&&storyOnMap(s)&&!stWalkable(s,x.x||0,x.z||0)) add('warn','Das Ziel liegt nicht auf begehbarem Boden.',i);
    if(x.art==='gehen'&&storyOnMap(s)) (x.weg||[]).forEach((q,k)=>{ if(!stWalkable(s,q[0],q[1])) add('warn','Ein Punkt des Weges liegt nicht auf begehbarem Boden.',i,' ('+T('Punkt')+' '+(k+1)+')'); });
    if(x.art==='anim'){ if(!x.anim) add('err','Keine Bewegung gewählt.',i); else { const a=stAnimsOf(s,x.wer); if(a&&!ST_ANIMS.includes(x.anim)&&!a.includes(x.anim)) add('warn','Diese Figur hat die Bewegung vielleicht nicht.',i); } }
    if(x.art==='musik'&&x.musik==null) add('err','Kein Musikstück gewählt.',i);
    if(x.art==='merker'&&!x.merker) add('err','Kein Merker.',i);
    if(x.art==='wirbel') wirbelStepCheck(s,x,i,add);
    if(x.art==='gegenstand'&&!x.gegenstand&&!(x.gegenstandNeu&&ownItems().some(g=>g.id===x.gegenstandNeu))) add('err','Kein Gegenstand gewählt.',i);
    if(x.art==='kampf'){ if(!bosse().some(b=>b.id===x.boss)) add('err','Kein Boss gewählt.',i); else if(i<(s.szene||[]).length-1) add('warn','Schritte nach dem Kampf laufen nicht mehr.',i); }
    if(x.zugleich&&!ST_ZUGLEICH.has(x.art)) delete x.zugleich;
  });
  const last=(s.szene||[]).slice(-1)[0]; if(last&&last.zugleich) add('warn','Der letzte Schritt läuft „gleichzeitig“ mit dem Ende: die Kamera fährt dann sofort zurück.',(s.szene||[]).length-1);
  if(storyModelBytes(s)>FIG_MODEL_WARN) add('warn','Die Figuren dieses Ortes sind zusammen sehr groß: das Spiel könnte sie nicht alle laden.');
  const mem=storyMemory(s); if(mem&&mem.used>mem.free) add('err','Der Platz im Speicher des Ortes reicht nicht (Szenen, Figuren und Auslöser dort zusammen).');
  else if(mem&&mem.used>mem.free*0.85) add('warn','Der Speicher des Ortes ist fast voll.');
  return out;
}
// field models of a scene's people and the project's people of its place:
// the game loads each model once; the party's models are large (Matthew
// about 500 KB with all his animations, townsfolk about 40 KB). Tested in
// the game: the party with six party members, Matthew, Kraden and two
// bosses as people of a scene in Patcher's Place (about 2.3 MB); above
// that it is untested.
const FIG_MODEL_WARN=2400000;
function storyModelBytes(s){ const seen=new Set(); let n=0; const add=p=>{ if(p&&p.bytes&&!seen.has(p.char)){ seen.add(p.char); n+=p.bytes; } };
  for(const f of s.figuren||[]) add(stFigPerson(f));
  const e=(s.ort||'').startsWith('dd:')?(P.ddOrte||[]).find(o=>o.ort===s.ort):null; for(const f of (e&&e.figuren)||[]) add(figPerson(f));
  return n; }
// overlay memory of a Dark Dawn place: an estimate of what the project's
// scenes, triggers and people there take (the build checks it exactly)
function storyCmdCount(s){ let n=(s.szene||[]).length+6+(s.figuren||[]).length*2; for(const x of s.szene||[]){ if(x.art==='platz') n++; if(x.art==='gehen') n+=(x.weg||[]).length; } return n; }
function storyMemory(s){
  if(!s||!s.ort||!s.ort.startsWith('dd:')) return null; const m=DDMAPS[+s.ort.slice(3)]; if(!m||!m.frei) return null;
  const et=m.ereignisTabellen||1; let used=0, cells=false, anyFile=false;
  const trig=(r,immer)=>{ cells=true; const n=Math.PI*(r||1.5)**2+(immer?Math.PI*((r||1.5)+1.5)**2:0); return Math.round(n)*20+16*et*(immer?2:1)+80; };
  // a script of n commands: in the overlay while small, else in a file of its
  // own (szenendatei.go: from 160 bytes on), where the overlay keeps only its
  // row and a call of the loader
  const script=n=>{ if(n*32<160) return n*32; anyFile=true; return 48; };
  for(const x of stories()){ if(x.ort!==s.ort||x.aus) continue; const st=x.start||{};
    used+=script(storyCmdCount(x));
    if(st.art==='betreten') used+=140+(m.eingaenge||4)*16*et; else if(st.art==='zone') used+=trig(st.radius,st.modus==='immer'); else used+=160; }
  const e=(P.ddOrte||[]).find(o=>o.ort===s.ort);
  if(e){ used+=(e.figuren||[]).length*(24*4+160); for(const f of e.figuren||[]) if((f.szene||[]).length) used+=script(f.szene.length+2);
    for(const a of e.ausloeser||[]) used+=script((a.szene||[]).length+4)+trig(a.radius,a.modus==='immer');
    if((e.szene||[]).length) used+=script(e.szene.length+3)+140+(m.eingaenge||4)*16*et;
    // Psynergy Vortexes (wirbel.go appendVortexes): their frame routine, as
    // built (EU and US alike, only addresses differ): 108 bytes, 432 per
    // vortex, 168 more for one that drains
    const vs=(e.objekte||[]).filter(o=>o.typ==='r:wirbel');
    if(vs.length) used+=108+vs.length*432+vs.filter(o=>(o.wirbel||{}).sog).length*168; }
  // placed bosses (bosse.js, boss.go bossPlan): a people row, the talk cases
  // with the battle's script, an entrance to come back to, the circle of a
  // boss that starts on walking in
  for(const b of P.bosse||[]){ if(b.ort!==s.ort||b.aus) continue;
    used+=24*4+160+script(8)+(m.eingaenge||4)*16*et+16*et; if(b.start==='zone') used+=trig(b.radius||2,false); }
  if(used>0) used+=(m.tabellen||0)+240+(cells?(m.zellen||0):0)+(anyFile?220:0);
  return {used,free:m.frei};
}
// ---- left: the scenes ----
function renderStoryLeft(L){
  const h=t=>{const e=document.createElement('h3'); e.textContent=T(t); L.appendChild(e);};
  h('Story-Szenen'); L.lastChild.insertAdjacentHTML('beforeend',betaTag());
  L.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Eine Szene spielt an einem Ort: wähle, wann sie beginnt, wer mitspielt und was passiert. ▶ Vorschau zeigt sie hier auf der Karte, ▶ Im Spiel startet Silver Dawn direkt in der Szene.'))+'</p>');
  const box=document.createElement('div'); box.className='list mlist'; L.appendChild(box);
  stories().forEach((s,i)=>{ const b=document.createElement('div'); if(i===storyIdx) b.className='on'; b.style.cssText='display:block';
    const bad=storyChecks(s).some(c=>c.lvl==='err');
    b.innerHTML=`🎬 ${i+1}. ${esc(s.name||T('Szene'))}${s.aus?' <span class="tag">'+esc(T('aus'))+'</span>':''}${bad?' <span style="color:var(--warn)">⚠</span>':''}<br><small style="opacity:.75">${esc(storyPlaceLabel(s.ort))} · ${esc(T((ST_STARTS.find(x=>x[0]===(s.start||{}).art)||['','?'])[1]))}${(s.start||{}).nach?' · '+esc(T('nach'))+' '+esc(((stories().find(x=>x.id===s.start.nach))||{}).name||(bossByRef(s.start.nach)?bossLabel(bossByRef(s.start.nach)):'?')):''} · ${(s.szene||[]).length} ${esc(T('Schritte'))}</small>`;
    b.onclick=()=>{ storyIdx=i; storyStep=-1; storyPick=null; storyWeg=null; storyStopPreview(); refreshAll(); storyShowPlace(s); };
    box.appendChild(b); });
  if(!stories().length) box.insertAdjacentHTML('beforeend',`<div class="hint" style="cursor:default">${esc(T('Noch keine'))}</div>`);
  const r=document.createElement('div'); r.className='row'; r.appendChild(btn('+ '+T('Neue Szene'),false,()=>storyNew()));
  r.appendChild(btn('📦 '+T('Patch fertigstellen'),false,()=>storyFinish(),T('Den fertigen Story-Patch bauen: für die europäische und die amerikanische ROM, mit Manifest und Paket für Silver Dawn. Spieler spielen ihn mit ihrem Spielstand des Originals weiter.'))); L.appendChild(r);
  renderItemsLeft(L);
  const s=curStory(); if(!s){ if(typeof teilenLeft==='function') teilenLeft(L); return; }
  const r2=document.createElement('div'); r2.className='row';
  r2.appendChild(btn('↑',false,()=>{ if(storyIdx<=0) return; snapshot(); const a=stories(); [a[storyIdx-1],a[storyIdx]]=[a[storyIdx],a[storyIdx-1]]; storyIdx--; changed(); refreshAll(); },T('Nach oben')));
  r2.appendChild(btn('↓',false,()=>{ const a=stories(); if(storyIdx>=a.length-1) return; snapshot(); [a[storyIdx+1],a[storyIdx]]=[a[storyIdx],a[storyIdx+1]]; storyIdx++; changed(); refreshAll(); },T('Nach unten')));
  r2.appendChild(btn('⧉ '+T('Kopie'),false,()=>{ snapshot(); const c=JSON.parse(JSON.stringify(s)); c.id=newStoryId(); c.name=(s.name||T('Szene'))+' 2'; c.merker=allocFlag(); c.ausMerker=allocFlag(); stories().splice(storyIdx+1,0,c); storyIdx++; changed(); refreshAll(); }));
  r2.appendChild(delBtn('✕ '+T('Löschen'),()=>{ snapshot(); stories().splice(storyIdx,1); for(const x of stories()) if(x.start&&x.start.nach===s.id) delete x.start.nach; storyIdx=Math.min(storyIdx,stories().length-1); changed(); refreshAll(); }));
  L.appendChild(r2);
  const mem=storyMemory(s);
  if(mem){ const pc=Math.min(100,Math.round(mem.used/mem.free*100)); L.insertAdjacentHTML('beforeend',`<h3>${esc(T('Speicher des Ortes'))}</h3><div style="height:10px;border-radius:5px;background:#0004;overflow:hidden"><div style="height:100%;width:${pc}%;background:${pc>100||mem.used>mem.free?'var(--warn)':pc>85?'var(--gold)':'var(--ok,#79c98a)'}"></div></div><p class="hint">${esc(T('etwa'))} ${mem.used} ${esc(T('von'))} ${mem.free} ${esc(T('Bytes für Szenen, Auslöser und Figuren an diesem Ort (geschätzt; der Bau prüft es genau).'))}</p>`); }
  if(typeof teilenLeft==='function') teilenLeft(L); // story with helpers (teilen.js)
}
function storyNew(){
  snapshot(); const m=allocFlag(), a=allocFlag(); if(!m||!a){ toast(T('Keine Merker mehr frei')); return; }
  let ort=''; if(ddOrt) ort=ddOrt; else if(P.staedte[cityIdx]) ort='stadt:'+P.staedte[cityIdx].name;
  const s={id:newStoryId(),name:T('Szene')+' '+(stories().length+1),ort,start:{art:'betreten'},merker:m,ausMerker:a,kameraStart:{abblenden:true},kameraEnde:{dauer:30},figuren:[],szene:[]};
  if(ort){ const sp=storyOnMap(s)?storyStartSpot(s):[0,0]; s.figuren.push({id:newFigId(),wer:'matthew',x:snapV(sp[0]),z:snapV(sp[1]),dir:180}); }
  stories().push(s); storyIdx=stories().length-1; storyStep=-1; changed(); refreshAll(); storyShowPlace(s);
}
// ---- right: the scene ----
function stRow(label){ const r=document.createElement('div'); r.className='row'; if(label) r.insertAdjacentHTML('beforeend',`<label>${esc(T(label))}</label>`); return r; }
function stSelect(opts,val,on,groups){ const s=document.createElement('select'); s.style.cssText='flex:1;min-width:0'; const o=x=>x.map(([v,n])=>`<option value="${esc(v)}">${esc(n)}</option>`).join('');
  s.innerHTML=o(opts)+(groups||[]).map(([l,x])=>`<optgroup label="${esc(l)}">${o(x)}</optgroup>`).join(''); s.value=val==null?'':String(val); s.onchange=()=>on(s.value); return s; }
function stNum(label,o,key,min,max,step,def,unit,after){ const r=stRow(label); const v=o[key]!=null?o[key]:def;
  r.insertAdjacentHTML('beforeend',`<input type="range" min="${min}" max="${max}" step="${step}" value="${v}" style="flex:1"><span style="min-width:44px;text-align:right">${v}${unit||''}</span>`);
  const i=r.querySelector('input'); i.oninput=()=>{ o[key]=+i.value; r.querySelector('span').textContent=i.value+(unit||''); draw(); }; i.onchange=()=>{ snapshot(); changed(); if(after) after(); }; return r; }
function stXZ(label,o,pickKind){ const r=stRow(label);
  r.insertAdjacentHTML('beforeend',`x <input type="number" step="0.5" value="${o.x||0}" style="width:56px"> z <input type="number" step="0.5" value="${o.z||0}" style="width:56px">`);
  r.style.flexWrap='nowrap';
  const [ix,iz]=r.querySelectorAll('input'); ix.onchange=()=>{ snapshot(); o.x=+ix.value; changed(); }; iz.onchange=()=>{ snapshot(); o.z=+iz.value; changed(); };
  const b=btn('📍',storyPick&&storyPick.o===o,()=>{ storyPick={o,kind:pickKind}; toast(T('Klicke auf der Karte auf den Punkt.')); renderRight(); draw(); },T('Auf der Karte wählen')); b.style.flex='none'; r.appendChild(b); return r; }
function stCheck(label,on,fn){ const l=document.createElement('label'); l.style.cssText='display:flex;gap:6px;align-items:flex-start;cursor:pointer;margin:4px 0;width:auto'; l.innerHTML=`<input type="checkbox" ${on?'checked':''}> <span>${esc(T(label))}</span>`; l.querySelector('input').onchange=e=>fn(e.target.checked); return l; }
function storyDur(x,walk){ if(x.art==='gehen'&&walk) return Math.max(20,stWalkLen(walk)*20); if(x.art==='sagen') return Math.max(90,String(x.text||'').length*3+40); if(x.art==='gegenstand'||x.art==='muenzen') return 120; if(['richtung','blick','blase','platz','merker','ortsmusik','musik','erscheinen'].includes(x.art)) return x.art==='blase'?60:x.art==='blick'?20:0;
  if(x.art==='anim') return 60; if(x.art==='gehen') return 90; return x.dauer!=null?x.dauer:(x.art==='warten'?60:30); }
function stSummary(s,x){ const w=stWhoLabel(s,x.wer);
  switch(x.art){
    case 'sagen': return w+': „'+String(x.text||'').replace(/\{F0[0-9A-F]{2}\}/g,' ').slice(0,46)+'“';
    case 'blick': return w+' → '+stWhoLabel(s,x.wen);
    case 'richtung': return w+' '+(x.wert||0)+'°';
    case 'anim': return w+': '+(x.anim?stAnimName(x.anim):'?');
    case 'blase': return w+': '+T(((SZ_BLASEN.find(b=>b[0]===(x.blase||1)))||[0,'?'])[1]);
    case 'gehen': case 'platz': { const n=x.art==='gehen'?(x.weg||[]).length:0; return w+' → '+(n?n+' '+T(n===1?'Punkt':'Punkte')+' → ':'')+(x.x||0)+' / '+(x.z||0); }
    case 'kamera': return (x.x||0)+' / '+(x.z||0);
    case 'folgen': return w;
    case 'abstand': return (x.wert||1)+'×';
    case 'drehen': return (x.wert||0)+'°';
    case 'hoehe': return (x.wert||45)+'°';
    case 'musik': { const m=musList().find(q=>q.nr===x.musik); return m?musLabel(m):'#'+x.musik; }
    case 'merker': return (x.loeschen?'− ':'+ ')+(x.merker||'?');
    case 'gegenstand': return itemLabel(x);
    case 'muenzen': return (x.wert||0)+' '+T('Münzen');
    case 'wirbel': return wirbelSummary(s,x);
    case 'kampf': return bossStepSummary(x);
  } return ''; }
function renderStoryRight(R){
  const s=curStory();
  if(!s){ R.innerHTML='<h3>'+esc(T('Story-Baukasten'))+'</h3><p class="hint">'+esc(T('Lege links eine Szene an. Wähle dafür vorher im Reiter „Stadt“ den Ort, oder später in der Szene.'))+'</p>'; return; }
  const H=(t,extra)=>{ const e=document.createElement('h3'); e.innerHTML=esc(T(t))+(extra||''); R.appendChild(e); return e; };
  // a section that folds away (the scene's settings, when the steps matter)
  const fold=(key,t,sum,def)=>{ const open=storyOpen[key]!==undefined?storyOpen[key]:def; const e=H(t,` <small style="opacity:.7;text-transform:none;letter-spacing:0">${open?'▾':'▸ '+esc(sum)}</small>`); e.style.cursor='pointer';
    e.onclick=()=>{ storyOpen[key]=!open; renderRight(); }; return open; };
  const many=(s.szene||[]).length>0;
  // play
  const pr=document.createElement('div'); pr.className='row'; pr.style.cssText='position:sticky;top:-12px;z-index:2;background:var(--panel);padding:10px 0 6px;margin-top:-10px';
  pr.appendChild(btn(storyPrev?'⏹ '+T('Stopp'):'▶ '+T('Vorschau'),!!storyPrev,()=>storyPrev?storyStopPreview():storyPreview(s),T('Die Szene hier auf der Karte abspielen (von oben gesehen)')));
  pr.appendChild(btn('🎮 '+T('Im Spiel abspielen'),false,()=>storyPlayDlg(s),T('Testbau der ROM: Silver Dawn startet mit einem Spielstand am Ort, die Szene läuft sofort')));
  R.appendChild(pr);
  if(typeof teilenBrief==='function') teilenBrief(R,s); // the helper's brief (teilen.js)
  // scene
  if(fold('szene','Szene',(s.name||'')+' · '+storyPlaceLabel(s.ort),!many||!s.ort)){
  { const r=stRow('Name'); const i=document.createElement('input'); i.value=s.name||''; i.style.flex='1'; i.onchange=()=>{ snapshot(); s.name=i.value; changed(); renderLeft(); }; r.appendChild(i); R.appendChild(r); }
  { const r=stRow('Ort'); const pl=storyPlaces();
    const sel=document.createElement('select'); sel.style.cssText='flex:1;min-width:0';
    sel.innerHTML=`<option value="">${esc(T('– Ort wählen –'))}</option><optgroup label="${esc(T('Deine Städte und Räume'))}">`+pl.filter(p=>p.grp==='own').map(p=>`<option value="${esc(p.v)}">${esc(p.t)}</option>`).join('')+'</optgroup>'+ddOptionsHTML(ddChoices(DDORTE),null,'Dark Dawn · ');
    sel.value=s.ort||''; sel.onchange=()=>{ snapshot(); s.ort=sel.value; changed(); refreshAll(); storyShowPlace(s); }; r.appendChild(sel); selFilter(sel); R.appendChild(r);
    if(s.ort&&s.ort.startsWith('dd:')){ const lv=ddLevelSelect(+s.ort.slice(3)); if(lv){ lv.onchange=()=>{ snapshot(); s.ort=lv.value; changed(); refreshAll(); storyShowPlace(s); }; const r3=stRow('Bereich'); r3.appendChild(lv); r3.title=T('Andere Ebenen, Räume und Abschnitte dieses Ortes'); R.appendChild(r3); } }
    if(s.ort&&!storyOnMap(s)){ const r2=stRow(''); r2.appendChild(btn('🗺 '+T('Ort auf der Karte zeigen'),false,()=>storyShowPlace(s))); R.appendChild(r2); } }
  }
  // start
  const st=s.start=s.start||{art:'betreten'};
  if(fold('start','Wann sie beginnt',T((ST_STARTS.find(x=>x[0]===st.art)||['','?'])[1]),!many)){
  R.appendChild((()=>{ const r=stRow('Start'); r.appendChild(stSelect(ST_STARTS.map(([v,n])=>[v,T(n)]),st.art,v=>{ snapshot(); st.art=v; if(v==='zone'&&st.radius==null){ const sp=storyStartSpot(s); st.x=snapV(sp[0]); st.z=snapV(sp[1]); st.radius=1.5; } changed(); renderRight(); draw(); })); return r; })());
  if(st.art==='zone'){ R.appendChild(stXZ('Kreis',st,'start')); R.appendChild(stNum('Größe',st,'radius',0.5,6,0.5,1.5,'')); }
  if(st.art==='figur'){ const own=storyPlacePeople(s).filter(p=>p.own); const r=stRow('Wer');
    r.appendChild(stSelect([['',T('– eigene Figur des Ortes –')]].concat(own.map(p=>[p.id,p.label])),st.figur,v=>{ snapshot(); st.figur=v; changed(); renderRight(); }));
    R.appendChild(r); if(!own.length) R.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Setze erst im Reiter „Stadt“ eine eigene Figur an diesen Ort.'))+'</p>'); }
  if(st.art!=='figur') R.appendChild((()=>{ const r=stRow('Wie oft'); r.appendChild(stSelect([['einmal',T('Einmal')],['immer',T('Jedes Mal')]],st.modus||'einmal',v=>{ snapshot(); if(v==='immer') st.modus='immer'; else delete st.modus; changed(); })); return r; })());
  R.appendChild((()=>{ const r=stRow('Nach Szene'); r.appendChild(stSelect([['',T('– gleich –')]].concat(stories().filter(x=>x!==s).map(x=>[x.id,x.name||'?']),bossNachOptions()),st.nach||'',v=>{ snapshot(); if(v) st.nach=v; else delete st.nach; changed(); renderLeft(); })); return r; })());
  R.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('„Nach Szene“: diese Szene spielt erst, wenn die andere gespielt hat (ihr Merker gesetzt ist).'))+' '+esc(T('Merker der Szene'))+': '+(s.merker||'?')+'</p>');
  }
  // people
  if(fold('figuren','Wer mitspielt',(s.figuren||[]).map(stFigLabel).join(', '),!many)){
  const fl=document.createElement('div'); R.appendChild(fl);
  (s.figuren||[]).forEach((f,i)=>{ const d=document.createElement('div'); d.style.cssText='border:1px solid var(--line);border-radius:6px;padding:5px;margin:4px 0';
    const r=document.createElement('div'); r.className='row'; r.style.flexWrap='nowrap';
    const im=stFigIcon(f); r.insertAdjacentHTML('beforeend',`<span style="width:30px;height:30px;flex:none">${im&&im.src?`<img src="${im.src}" style="width:30px;height:30px">`:'🎭'}</span>`);
    const nm=document.createElement('input'); nm.value=f.name||''; nm.placeholder=stFigLabel(Object.assign({},f,{name:''})); nm.style.cssText='flex:1;min-width:0'; nm.title=T('Name in der Szene'); nm.onchange=()=>{ snapshot(); if(nm.value.trim()) f.name=nm.value.trim(); else delete f.name; changed(); renderRight(); }; r.appendChild(nm);
    if(!f.wer){ const b=btn('👤',false,()=>figPick(f),T('Aussehen wählen')); b.style.flex='none'; r.appendChild(b); }
    const x=btn('✕',false,()=>{ snapshot(); s.figuren.splice(i,1); changed(); renderRight(); },T('Entfernen')); x.style.flex='none'; r.appendChild(x); d.appendChild(r);
    d.insertAdjacentHTML('beforeend',`<div class="hint" style="margin:2px 0">${esc(f.wer?(ST_PARTY.some(p=>p[0]===f.wer)?T('aus der Gruppe'):T('Person des Ortes')):T('kommt nur für die Szene'))}</div>`);
    if(!f.fest){ d.appendChild(stXZ('Start',f,'fig')); d.appendChild(stNum('Blick',f,'dir',0,315,45,0,'°')); }
    if(f.wer&&!ST_PARTY.some(p=>p[0]===f.wer)) d.appendChild(stCheck('Bleibt, wo der Ort sie hinstellt',!!f.fest,v=>{ snapshot(); if(v) f.fest=true; else delete f.fest; changed(); renderRight(); }));
    fl.appendChild(d); });
  { const r=stRow(''); const opts=[['',T('+ Person hinzufügen …')],['_neu',T('Neue Person (nur für die Szene)')]];
    const named=new Set((s.figuren||[]).map(f=>f.wer).filter(Boolean));
    for(const [v,n] of ST_PARTY) if(!named.has(v)) opts.push([v,T(n)]);
    for(const p of storyPlacePeople(s)) if(!named.has(p.id)) opts.push([p.id,'🏠 '+p.label]);
    // the party (as ordinary people), the story's people and the bosses'
    // field forms come straight into the scene
    const grp=LEUTE.filter(g=>FIG_GROUPS[g.code]).map(g=>[kulturName(g),g.leute.map(p=>['p:'+p.char,figLabel(p)])]);
    r.appendChild(stSelect(opts,'',v=>{ if(!v) return; snapshot(); const sp=storyStartSpot(s); const f={id:newFigId(),x:snapV(sp[0]+1),z:snapV(sp[1]),dir:180};
      if(v==='_neu'){ s.figuren=s.figuren||[]; s.figuren.push(f); changed(); renderRight(); figPick(f); return; }
      if(v.startsWith('p:')){ f.char=+v.slice(2); (s.figuren=s.figuren||[]).push(f); changed(); renderRight(); return; }
      f.wer=v; const p=storyPlacePeople(s).find(q=>q.id===v); if(p){ f.x=p.x; f.z=p.z; f.dir=p.dir||0; }
      (s.figuren=s.figuren||[]).push(f); changed(); renderRight(); },grp)); R.appendChild(r); }
  R.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Ziehe die Personen auf der Karte an ihren Startplatz. Neue Personen erscheinen nur für die Szene und gehen danach wieder.'))+'</p>');
  }
  // camera start
  const ks=s.kameraStart=s.kameraStart||{};
  const cs=H('🎬 Kamera-Szene Start'); cs.style.cssText+=';cursor:pointer;'+(storyStep==='start'?'color:var(--sel)':''); cs.onclick=()=>{ storyStep='start'; draw(); renderRight(); };
  R.appendChild(stCheck('Bild abblenden, während alle an ihren Platz gehen',!!ks.abblenden,v=>{ snapshot(); if(v) ks.abblenden=true; else delete ks.abblenden; changed(); }));
  R.appendChild(stCheck('Kamera beginnt an einem Punkt',!!ks.kamera,v=>{ snapshot(); if(v){ ks.kamera=true; const sp=storyStartSpot(s); if(ks.x==null){ ks.x=snapV(sp[0]); ks.z=snapV(sp[1]); } } else delete ks.kamera; changed(); renderRight(); draw(); }));
  if(ks.kamera) R.appendChild(stXZ('Kamera',ks,'cam'));
  // steps
  H('Ablauf',` <span class="tag">${(s.szene||[]).length}</span>`);
  const list=document.createElement('div'); R.appendChild(list);
  const steps=s.szene=s.szene||[];
  let t=0;
  steps.forEach((x,i)=>{ list.appendChild(storyStepCard(s,x,i,t)); t+=stStepTime(s,x,i); });
  { const r=stRow(''); r.appendChild(stSelect([['',T('+ Schritt hinzufügen …')]].concat(ST_ARTEN.map(([v,n])=>[v,T(n)])),'',v=>{ if(!v) return; storyAddStep(s,v,storyStep>=0&&typeof storyStep==='number'?storyStep+1:steps.length); })); R.appendChild(r); }
  R.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Ziehe einen Schritt am Griff ⠿, um ihn zu verschieben. „Mit dem vorigen“: der Schritt beginnt zugleich mit dem davor (Kamera, Gehen, Drehen, Gesten, Blenden). 60 F sind eine Sekunde.'))+' '+esc(T('Gesamt etwa'))+' '+(t/60).toFixed(1)+' s</p>');
  // camera end
  const ke=s.kameraEnde=s.kameraEnde||{};
  const ce=H('🎬 Kamera-Szene Ende'); ce.style.cssText+=';cursor:pointer;'+(storyStep==='ende'?'color:var(--sel)':''); ce.onclick=()=>{ storyStep='ende'; draw(); renderRight(); };
  R.appendChild(stCheck('Abblenden, Kamera zurück, aufblenden',!!ke.abblenden,v=>{ snapshot(); if(v) ke.abblenden=true; else delete ke.abblenden; changed(); renderRight(); }));
  R.appendChild(stNum(ke.abblenden?'Blende':'Kamera zurück',ke,'dauer',0,120,10,ke.abblenden?20:30,' F'));
  R.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Danach gehen die neuen Personen der Szene, die Gruppe kann wieder laufen, und der Merker der Szene wird gesetzt.'))+'</p>');
  R.appendChild(recapEditor(s,'szene'));
  R.appendChild(stCheck('Szene beim Bauen weglassen',!!s.aus,v=>{ snapshot(); if(v) s.aus=true; else delete s.aus; changed(); renderLeft(); }));
  // checks
  const ch=storyChecks(s);
  if(ch.length){ H('Prüfung'); const ul=document.createElement('div'); ch.forEach(c=>{ const e=document.createElement('div'); e.className='hint'; e.style.cssText='cursor:pointer;color:'+(c.lvl==='err'?'var(--warn)':'var(--gold)');
    e.textContent=(c.lvl==='err'?'⛔ ':'⚠ ')+(c.step!=null?T('Schritt')+' '+(c.step+1)+': ':'')+T(c.t)+(c.more||''); e.onclick=()=>{ if(c.step!=null){ storyStep=c.step; renderRight(); draw(); } }; ul.appendChild(e); }); R.appendChild(ul); }
}
function storyAddStep(s,art,at){
  snapshot(); const steps=s.szene=s.szene||[]; const x={art}; const prev=steps[at-1];
  const firstGuest=(s.figuren||[]).find(f=>!f.wer)||(s.figuren||[])[0];
  if(['sagen','blick','richtung','anim','blase','gehen','platz','folgen'].includes(art)) x.wer=(prev&&prev.wer&&art!=='sagen')?prev.wer:(prev&&prev.art==='sagen'?stOther(s,prev.wer):(firstGuest?firstGuest.id:'matthew'));
  if(art==='blick'){ x.wen=stOther(s,x.wer); }
  if(art==='anim') x.anim='YES';
  if(art==='gehen'||art==='platz'||art==='kamera'){ const sim=stSim(s,at-1); const p=sim.pos[(((s.figuren||[]).find(f=>f.id===x.wer)||{}).wer)||x.wer]||{x:0,z:0}; x.x=snapV(p.x+(art==='kamera'?0:1)); x.z=snapV(p.z); }
  if(art==='musik'){ const ml=musList(); if(ml.length) x.musik=ml[0].nr; x.dauer=30; }
  if(art==='merker'||art==='gegenstand'||art==='muenzen'){ x.merker=allocFlag()||undefined; }
  if(art==='gegenstand'){ x.gegenstand=248; }
  if(art==='muenzen'){ x.wert=100; }
  if(['abblenden','aufblenden'].includes(art)) x.dauer=20;
  if(art==='blase') x.blase=1;
  if(art==='wirbel') wirbelStepInit(s,x);
  steps.splice(at,0,x); storyStep=at; changed(); renderRight(); draw();
  if(art==='gehen'||art==='platz'){ storyPick={o:x,kind:'step'}; toast(T('Klicke auf der Karte auf das Ziel.')); }
}
// ✏ Weg zeichnen: a walk through several points (weg) to the target
function stWegFields(s,x,body){
  const on=!!storyWeg&&storyWeg.o===x, n=(x.weg||[]).length;
  const r=stRow('Weg');
  r.appendChild(btn(on?'✓ '+esc(T('Fertig')):'✏ '+esc(T('Weg zeichnen')),on,()=>{ if(on){ storyWegEnd(); return; } storyPick=null; storyWeg={o:x,n:0}; toast(T('Klicke den Weg Punkt für Punkt auf die Karte.')); renderRight(); draw(); },T('Punkt für Punkt auf der Karte klicken: die Person geht der Reihe nach hindurch zum Ziel.')));
  if(n) r.appendChild(btn('✕ '+esc(T('Punkte löschen')),false,()=>{ snapshot(); delete x.weg; changed(); renderRight(); draw(); },T('Die Punkte des Weges entfernen: die Person geht geradeaus zum Ziel.')));
  body.appendChild(r);
  if(on) body.insertAdjacentHTML('beforeend','<p class="hint" style="color:var(--gold)">'+esc(T('Klicke Punkt für Punkt auf die Karte, der letzte Punkt ist das Ziel. Doppelklick, Enter oder Esc = fertig, Rücktaste = letzten Punkt weg. Der neue Weg ersetzt den alten.'))+'</p>');
  else if(n) body.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Die Person geht durch die Punkte zum Ziel. Ziehe die Punkte auf der Karte, um sie zu verschieben.'))+(x.zugleich?' '+esc(T('Mit einem Weg beginnt der nächste Schritt „zugleich“ erst mit dem letzten Stück des Weges.')):'')+'</p>');
  else body.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Für einen Weg um Ecken: „Weg zeichnen“ und Punkt für Punkt klicken.'))+'</p>');
}
function storyWegEnd(){ storyWeg=null; renderRight(); draw(); }
// keys while a way is drawn (template.html's keydown): true when used
function storyKey(e){
  if(!storyWeg) return false; const x=storyWeg.o;
  if(e.key==='Enter'||e.key==='Escape'){ e.preventDefault(); storyWegEnd(); return true; }
  if(e.key==='Backspace'||e.key==='Delete'){ e.preventDefault();
    if((x.weg||[]).length){ snapshot(); const q=x.weg.pop(); x.x=q[0]; x.z=q[1]; if(!x.weg.length) delete x.weg; changed(); renderRight(); draw(); }
    return true; }
  return false; }
// the other speaker of a two-person talk
function stOther(s,w){ const all=stWho(s,false).map(x=>x[0]); const sp=new Set((s.szene||[]).filter(x=>x.art==='sagen'&&x.wer&&x.wer!=='erzaehler').map(x=>x.wer)); for(const v of sp) if(v!==w) return v; const f=(s.figuren||[]).find(q=>q.id!==w&&q.wer!==w); return f?f.id:(all.find(v=>v!==w)||'matthew'); }
let stDragFrom=-1;
function storyStepCard(s,x,i,t){
  const steps=s.szene, d=document.createElement('div'), on=storyStep===i;
  d.style.cssText='border:1px solid '+(on?'var(--sel,#ffd56a)':'var(--line,#444)')+';border-radius:6px;padding:4px 6px;margin:4px 0'+(x.zugleich?';border-bottom-style:dashed':'');
  if(i>0&&steps[i-1].zugleich) d.style.marginLeft='14px';
  d.addEventListener('dragover',e=>{ if(stDragFrom<0) return; e.preventDefault(); d.style.borderTop='3px solid var(--gold)'; });
  d.addEventListener('dragleave',()=>{ d.style.borderTop=''; });
  d.addEventListener('drop',e=>{ e.preventDefault(); d.style.borderTop=''; const from=stDragFrom; stDragFrom=-1; if(from<0||from===i) return; snapshot(); const [m]=steps.splice(from,1); steps.splice(from<i?i-1:i,0,m); storyStep=from<i?i-1:i; changed(); renderRight(); draw(); });
  const head=document.createElement('div'); head.className='row'; head.style.cssText='flex-wrap:nowrap;cursor:pointer;gap:4px';
  const grip=document.createElement('span'); grip.textContent='⠿'; grip.draggable=true; grip.title=T('Ziehen zum Verschieben'); grip.style.cssText='cursor:grab;flex:none;opacity:.7';
  grip.addEventListener('dragstart',e=>{ stDragFrom=i; e.dataTransfer.effectAllowed='move'; try{ e.dataTransfer.setData('text/plain',String(i)); }catch(_){} });
  head.appendChild(grip);
  head.insertAdjacentHTML('beforeend',`<span style="flex:none;opacity:.6;font-size:11px;width:34px">${(t/60).toFixed(1)}s</span><span style="flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap"><b>${i+1}.</b> ${esc(T(ST_ART[x.art]||x.art))}<br><small>${esc(stSummary(s,x))}</small></span>`);
  const sb=(h,f,tt)=>{ const b=btn(h,false,e=>{ e.stopPropagation(); f(); },tt); b.style.cssText='padding:1px 6px;flex:none'; return b; };
  if(on){
  head.appendChild(sb('↑',()=>{ if(!i) return; snapshot(); [steps[i-1],steps[i]]=[steps[i],steps[i-1]]; storyStep=i-1; changed(); renderRight(); draw(); },T('Nach oben')));
  head.appendChild(sb('↓',()=>{ if(i===steps.length-1) return; snapshot(); [steps[i+1],steps[i]]=[steps[i],steps[i+1]]; storyStep=i+1; changed(); renderRight(); draw(); },T('Nach unten')));
  head.appendChild(sb('⧉',()=>{ snapshot(); steps.splice(i+1,0,JSON.parse(JSON.stringify(x))); storyStep=i+1; changed(); renderRight(); draw(); },T('Verdoppeln')));
  head.appendChild(sb('✕',()=>{ snapshot(); steps.splice(i,1); storyStep=-1; changed(); renderRight(); draw(); },T('Entfernen')));
  }
  head.onclick=()=>{ storyStep=on?-1:i; storyPick=null; storyWeg=null; renderRight(); draw(); };
  d.appendChild(head);
  if(!on) return d;
  const body=document.createElement('div'); body.style.marginTop='4px'; d.appendChild(body);
  const art=document.createElement('div'); art.className='row'; art.appendChild(stSelect(ST_ARTEN.map(([v,n])=>[v,T(n)]),x.art,v=>{ snapshot(); const keep={art:v}; if(x.wer) keep.wer=x.wer; steps[i]=keep; changed(); renderRight(); draw(); })); body.appendChild(art);
  const who=(label,key,narr)=>{ const r=stRow(label); r.appendChild(stSelect([['',T('– wählen –')]].concat(stWho(s,narr)),x[key]||'',v=>{ snapshot(); if(v) x[key]=v; else delete x[key]; changed(); renderRight(); draw(); })); return r; };
  const a=x.art;
  if(a==='sagen'){ body.appendChild(who('Wer',  'wer',true));
    body.appendChild((()=>{ const r=stRow('Fenster'); r.appendChild(stSelect(ST_STILE.map(([v,n])=>[v,T(n)]),x.stil||'',v=>{ snapshot(); if(v) x.stil=v; else delete x.stil; changed(); renderRight(); })); return r; })());
    body.appendChild((()=>{ const r=stRow('Lage'); r.appendChild(stSelect(ST_LAGEN.map(([v,n])=>[v,T(n)]),x.lage||'',v=>{ snapshot(); if(v) x.lage=v; else delete x.lage; changed(); })); return r; })());
    const ta=document.createElement('textarea'); ta.className='figtext'; ta.rows=3; ta.style.width='100%'; body.appendChild(langField(x,'text',ta,()=>{ const sm=d.querySelector('small'); if(sm) sm.textContent=stSummary(s,x); },'…')); body.appendChild(ta);
    body.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Eine leere Zeile beginnt ein neues Textfenster.'))+'</p>');
    const r=stRow(''); r.appendChild(btn('💬 '+T('Antwort darunter'),false,()=>{ storyAddStep(s,'sagen',i+1); },T('Der andere Sprecher antwortet im nächsten Schritt'))); body.appendChild(r); }
  if(a==='blick'){ body.appendChild(who('Wer','wer')); body.appendChild(who('Zu wem','wen')); }
  if(a==='richtung'){ body.appendChild(who('Wer','wer')); body.appendChild(stNum('Richtung',x,'wert',0,315,45,0,'°')); body.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('0° oben (Norden), 90° rechts, 180° unten, 270° links.'))+'</p>'); }
  if(a==='anim'){ body.appendChild(who('Wer','wer'));
    const own=stAnimsOf(s,x.wer)||[]; const list=[...new Set(ST_ANIMS.concat(own.filter(n=>!/^(WALK|RUN|TALK)$/.test(n))))];
    if(x.anim&&!list.includes(x.anim)) list.push(x.anim);
    const r=stRow('Bewegung'); r.appendChild(stSelect(list.map(n=>[n,stAnimName(n)+(ST_ANIMS.includes(n)&&!own.includes(n)?' *':'')+' ('+n+')']),x.anim||'',v=>{ snapshot(); x.anim=v; changed(); renderRight(); })); body.appendChild(r);
    body.appendChild((()=>{ const r=stRow('Danach'); r.appendChild(stSelect([['',T('wieder normal stehen')],['halten',T('so stehen bleiben')],['wiederholen',T('immer wiederholen')]],x.modus||'',v=>{ snapshot(); if(v) x.modus=v; else delete x.modus; changed(); })); return r; })());
    body.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Die Liste zeigt, was das Modell der Person kann. * : die allgemeinen Bewegungen des Spiels, nicht jede Figur hat sie.'))+'</p>'); }
  if(a==='blase'){ body.appendChild(who('Über wem','wer')); const r=stRow('Blase'); r.appendChild(stSelect(SZ_BLASEN.map(([v,n])=>[v,T(n)]),x.blase||1,v=>{ snapshot(); x.blase=+v; changed(); renderRight(); })); body.appendChild(r); }
  if(a==='gehen'||a==='platz'){ body.appendChild(who('Wer','wer')); body.appendChild(stXZ(a==='gehen'?'Wohin':'Wo',x,'step'));
    if(a==='gehen') stWegFields(s,x,body);
    if(a==='platz'){ body.appendChild(stCheck('Danach in eine Richtung schauen',x.dir!=null,v=>{ snapshot(); if(v) x.dir=180; else delete x.dir; changed(); renderRight(); })); if(x.dir!=null) body.appendChild(stNum('Richtung',x,'dir',0,315,45,180,'°')); } }
  if(a==='kamera') body.appendChild(stXZ('Punkt',x,'step'));
  if(a==='folgen') body.appendChild(who('Wem','wer'));
  if(a==='abstand') body.appendChild(stNum('Abstand',x,'wert',0.3,2,0.05,1,' ×'));
  if(a==='drehen') body.appendChild(stNum('Drehung',x,'wert',-180,180,5,0,'°'));
  if(a==='hoehe') body.appendChild(stNum('Blick von oben',x,'wert',10,85,5,45,'°'));
  if(a==='musik'){ const ml=musList(); const r=stRow('Stück'); const ms=document.createElement('select'); ms.style.cssText='flex:1;min-width:0'; ms.innerHTML=musOptionsHTML(ml); ms.value=x.musik==null?'':String(x.musik);
    ms.onchange=()=>{ snapshot(); x.musik=+ms.value; changed(); if(musPlaying!=null) musPlay(x.musik); renderRight(); };
    r.appendChild(ms); r.appendChild(musPlayBtn(()=>x.musik||0)); body.appendChild(r); selFilter(ms,true);
    if(!ml.length) body.insertAdjacentHTML('beforeend','<div class="hint">'+esc(T('Die Liste der Musikstücke erscheint, sobald eine ROM geladen ist.'))+'</div>');
    body.appendChild(stNum('Einblenden',x,'dauer',0,120,10,0,' F')); }
  if(a==='ortsmusik') body.appendChild(stNum('Einblenden',x,'dauer',0,120,10,0,' F'));
  if(a==='gegenstand'){ const r=stRow('Gegenstand'); const own=x.gegenstandNeu?ownItems().find(g=>g.id===x.gegenstandNeu):null; const ic=own?ownIcon(own,()=>renderRight()):(GI_BY[x.gegenstand]||{}).icon;
    r.insertAdjacentHTML('beforeend',`${ic?`<img src="${ic}" style="width:32px;height:32px;image-rendering:pixelated">`:''}<span style="flex:1">${esc(itemLabel(x))}</span>`);
    r.appendChild(btn('📦 '+T('Wählen'),false,()=>itemPickDlg(true,p=>{ snapshot(); if(p.own){ x.gegenstandNeu=p.own; delete x.gegenstand; } else { x.gegenstand=p.id; delete x.gegenstandNeu; } changed(); renderRight(); }))); body.appendChild(r);
    body.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Das Spiel zeigt „Matthew erhält …“ und hält den Gegenstand hoch. Mit einem Merker bekommt die Gruppe ihn nur einmal.'))+'</p>'); }
  if(a==='muenzen') body.appendChild(stNum('Münzen',x,'wert',10,5000,10,100,''));
  if(a==='gegenstand'||a==='muenzen'){ const r=stRow('Merker'); r.insertAdjacentHTML('beforeend',`<input type="number" min="0" max="8191" value="${x.merker||''}" style="width:80px">`); const ip=r.querySelector('input'); ip.onchange=()=>{ snapshot(); const v=Math.max(0,Math.min(8191,Math.round(+ip.value||0))); if(v) x.merker=v; else delete x.merker; changed(); };
    r.appendChild(btn(T('Neuer Merker'),false,()=>{ const m=allocFlag(); if(!m) return; snapshot(); x.merker=m; changed(); renderRight(); })); body.appendChild(r); }
  if(a==='kampf') bossStepFields(body,x);
  if(a==='merker'){ const r=stRow('Merker'); r.insertAdjacentHTML('beforeend',`<input type="number" min="1" max="8191" value="${x.merker||''}" style="width:80px">`);
    const ip=r.querySelector('input'); ip.onchange=()=>{ snapshot(); const v=Math.max(0,Math.min(8191,Math.round(+ip.value||0))); if(v) x.merker=v; else delete x.merker; changed(); };
    r.appendChild(stSelect([['',T('setzen')],['1',T('löschen')]],x.loeschen?'1':'',v=>{ snapshot(); if(v) x.loeschen=true; else delete x.loeschen; changed(); })); body.appendChild(r); }
  if(a==='wirbel') wirbelStepBody(s,x,body);
  if(['kamera','folgen','abstand','drehen','hoehe','zurueck','warten','musikaus','abblenden','aufblenden'].includes(a)) body.appendChild(stNum('Dauer',x,'dauer',0,240,10,a==='warten'?60:30,' F'));
  if(i>0&&ST_ZUGLEICH.has(steps[i-1].art)) body.appendChild(stCheck('Mit dem vorigen Schritt zugleich beginnen',!!steps[i-1].zugleich,v=>{ snapshot(); if(v) steps[i-1].zugleich=true; else delete steps[i-1].zugleich; changed(); renderRight(); }));
  return d;
}
// ---- the map: people, ways, camera ----
function drawStory(){
  const s=curStory(); if(!s||!storyOnMap(s)) { if(s&&s.ort){ ctx.fillStyle='#fff'; ctx.font='14px system-ui'; ctx.fillText(T('Ort wird geöffnet …'),20,30); } return; }
  const upto=storyPrev?storyPrev.step:(typeof storyStep==='number'?storyStep:-1);
  const sim=storyPrev?storyPrev.sim:stSim(s,upto), st=s.start||{};
  if(st.art==='zone'){ const X=sx(st.x||0),Y=sy(st.z||0),Rr=Math.max(5,(st.radius||1.5)*view.s); ctx.save(); ctx.fillStyle='rgba(255,214,106,.15)'; ctx.strokeStyle='#ffd66a'; ctx.setLineDash([5,4]); ctx.lineWidth=1.5; ctx.beginPath(); ctx.arc(X,Y,Rr,0,7); ctx.fill(); ctx.stroke(); ctx.restore(); label(X,Y-Rr-4,'▶ '+T('Start der Szene')); }
  // the selected step's way
  const steps=s.szene||[]; const cur=!storyPrev&&typeof storyStep==='number'?steps[storyStep]:null;
  if(cur&&(cur.art==='gehen'||cur.art==='platz')){ const before=stSim(s,storyStep-1); const k=(((s.figuren||[]).find(f=>f.id===cur.wer)||{}).wer)||cur.wer; const p=before.pos[k];
    if(p){ const pts=cur.art==='gehen'?stWalkPts([p.x,p.z],cur):[[p.x,p.z],[cur.x||0,cur.z||0]];
      ctx.save(); ctx.beginPath(); pts.forEach((q,k)=>k?ctx.lineTo(sx(q[0]),sy(q[1])):ctx.moveTo(sx(q[0]),sy(q[1]))); ctx.lineJoin='round';
      ctx.strokeStyle='rgba(0,0,0,.35)'; ctx.lineWidth=5; ctx.stroke(); ctx.strokeStyle=getCss('--sel'); ctx.lineWidth=2.5; ctx.setLineDash(cur.art==='platz'?[2,4]:[7,4]); ctx.stroke(); ctx.restore();
      // the points of the way, numbered
      ctx.save(); ctx.font='bold 11px system-ui'; ctx.textAlign='center'; ctx.textBaseline='middle';
      pts.slice(1,-1).forEach((q,k)=>{ const X=sx(q[0]),Y=sy(q[1]); ctx.fillStyle=stWalkable(s,q[0],q[1])?getCss('--sel'):getCss('--warn'); ctx.strokeStyle='rgba(0,0,0,.7)'; ctx.lineWidth=1.5; ctx.beginPath(); ctx.arc(X,Y,8,0,7); ctx.fill(); ctx.stroke(); ctx.fillStyle='#000'; ctx.fillText(String(k+1),X,Y+0.5); });
      ctx.restore();
      ctx.fillStyle=stWalkable(s,cur.x||0,cur.z||0)?getCss('--sel'):getCss('--warn'); ctx.beginPath(); ctx.arc(sx(cur.x||0),sy(cur.z||0),6,0,7); ctx.fill(); } }
  if(storyWeg&&!storyPrev){ const t='✏ '+T('Weg zeichnen')+' · '+T('Doppelklick oder Enter = fertig, Rücktaste = letzten Punkt weg'); ctx.save(); ctx.font='bold 13px system-ui'; const w=ctx.measureText(t).width;
    ctx.fillStyle='rgba(30,20,10,.85)'; ctx.fillRect(8,8,w+16,26); ctx.fillStyle=getCss('--sel'); ctx.fillText(t,16,26); ctx.restore(); }
  // all ways of the scene, faint
  if(!storyPrev){ const pos0=stSim(s,-1).pos; const last={}; for(const k in pos0) last[k]=[pos0[k].x,pos0[k].z];
    steps.forEach((x,i)=>{ if(x.art!=='gehen'&&x.art!=='platz') return; const k=(((s.figuren||[]).find(f=>f.id===x.wer)||{}).wer)||x.wer; const p=last[k]; if(!p) return;
      const pts=x.art==='gehen'?stWalkPts(p,x):[p,[x.x||0,x.z||0]];
      ctx.save(); ctx.strokeStyle='rgba(255,255,255,.45)'; ctx.lineWidth=1.5; ctx.setLineDash([3,4]); ctx.beginPath(); pts.forEach((q,k)=>k?ctx.lineTo(sx(q[0]),sy(q[1])):ctx.moveTo(sx(q[0]),sy(q[1]))); ctx.stroke();
      ctx.fillStyle='rgba(255,255,255,.55)'; for(const q of pts.slice(1,-1)){ ctx.beginPath(); ctx.arc(sx(q[0]),sy(q[1]),3,0,7); ctx.fill(); } ctx.restore();
      if(view.s>4){ ctx.fillStyle='#fff'; ctx.font='10px system-ui'; ctx.fillText(String(i+1),sx(x.x||0)+5,sy(x.z||0)-5); } last[k]=[x.x||0,x.z||0]; }); }
  wirbelDrawStory(s,upto); // vortexes that come or go (wirbel.js)
  // people
  const drawn=new Set();
  const person=(key,p,lab,icon,hl)=>{ if(drawn.has(p)) return; drawn.add(p); const X=sx(p.x),Y=sy(p.z),S=Math.max(20,view.s*2.4),R=Math.max(7,view.s*0.8), a=(p.dir||0)*Math.PI/180;
    ctx.fillStyle='rgba(0,0,0,.35)'; ctx.beginPath(); ctx.ellipse(X,Y,R,R*0.55,0,0,7); ctx.fill();
    ctx.strokeStyle=hl?getCss('--sel'):'#9ef'; ctx.lineWidth=2; ctx.beginPath(); ctx.moveTo(X,Y); ctx.lineTo(X+Math.sin(a)*R*1.7,Y-Math.cos(a)*R*1.7); ctx.stroke();
    if(icon&&icon.complete) ctx.drawImage(icon,X-S/2,Y-S*0.95,S,S); else { ctx.fillStyle='#9ef'; ctx.beginPath(); ctx.arc(X,Y-S*0.4,R,0,7); ctx.fill(); }
    ctx.strokeStyle=hl?getCss('--sel'):'rgba(150,230,255,.9)'; ctx.lineWidth=hl?2.5:1.5; ctx.beginPath(); ctx.arc(X,Y-S*0.45,S*0.55,0,7); ctx.stroke();
    if(view.s>3) label(X,Y+S*0.35+12,lab); };
  const hlWho=cur?[cur.wer,cur.wen]:[];
  for(const f of s.figuren||[]){ const p=sim.pos[f.wer||f.id]; if(p) person(f.id,p,stFigLabel(f),stFigIcon(f),hlWho.includes(f.id)||hlWho.includes(f.wer)); }
  if(!(s.figuren||[]).some(f=>f.wer==='matthew')&&sim.pos.matthew) person('matthew',sim.pos.matthew,'Matthew',stFigIcon({wer:'matthew'}),hlWho.includes('matthew'));
  // the camera: what it shows (about 16 × 12 map units at the usual distance)
  const cam=sim.cam; if(cam){ const w=16*cam.dist, h=12*cam.dist*(45/Math.max(20,cam.steep||45))**0.3;
    ctx.save(); ctx.translate(sx(cam.x),sy(cam.z)); ctx.rotate((cam.turn||0)*Math.PI/180); ctx.strokeStyle='rgba(255,120,200,.9)'; ctx.lineWidth=2; ctx.setLineDash([8,5]); ctx.strokeRect(-w/2*view.s,-h/2*view.s,w*view.s,h*view.s); ctx.setLineDash([]);
    ctx.fillStyle='rgba(255,120,200,.9)'; ctx.font='14px system-ui'; ctx.fillText('🎥',-8,6); ctx.restore(); }
  // camera points of the steps
  if(!storyPrev) steps.forEach((x,i)=>{ if(x.art!=='kamera') return; const on=storyStep===i; ctx.fillStyle=on?getCss('--sel'):'rgba(255,120,200,.8)'; ctx.font=(on?'bold 16px':'12px')+' system-ui'; ctx.fillText('🎥'+(i+1),sx(x.x||0)-8,sy(x.z||0)+5); });
  const ks=s.kameraStart||{}; if(ks.kamera&&!storyPrev){ ctx.fillStyle='rgba(255,120,200,.8)'; ctx.font='12px system-ui'; ctx.fillText('🎬',sx(ks.x||0)-8,sy(ks.z||0)+5); }
  // speech of the preview
  if(storyPrev&&storyPrev.say){ const q=storyPrev.say, p=q.who&&sim.pos[q.who]; const X=p?sx(p.x):viewEl.clientWidth/2, Y=p?sy(p.z)-Math.max(20,view.s*2.4)-10:40;
    const lines=String(q.text).replace(/\{F0[0-9A-F]{2}\}/g,'').split('\n').slice(0,4); ctx.font='14px system-ui'; const w=Math.max(...lines.map(l=>ctx.measureText(l).width))+20, h=lines.length*18+12;
    ctx.save(); const jag=q.stil==='schreien'; ctx.fillStyle=q.stil==='dunkel'?'#2c2440':q.stil==='kasten'?'#11575c':'#fff8ee'; ctx.strokeStyle=jag?'#c33':'#333'; ctx.lineWidth=jag?3:1.5;
    ctx.beginPath(); ctx.rect(X-w/2,Y-h,w,h); ctx.fill(); ctx.stroke(); ctx.fillStyle=q.stil==='dunkel'||q.stil==='kasten'?'#fff':'#222';
    lines.forEach((l,k)=>ctx.fillText(l,X-w/2+10,Y-h+20+k*18)); if(q.name){ ctx.font='bold 12px system-ui'; ctx.fillStyle='#ffd56a'; ctx.fillText(q.name,X-w/2,Y-h-4); } ctx.restore(); }
  if(storyPrev&&storyPrev.fade>0){ ctx.fillStyle=`rgba(${storyPrev.fadeCol||'0,0,0'},${Math.min(1,storyPrev.fade)})`; ctx.fillRect(0,0,viewEl.clientWidth,viewEl.clientHeight); }
  if(storyPrev){ ctx.fillStyle='#fff'; ctx.font='bold 13px system-ui'; const t=T('Vorschau')+' · '+(storyPrev.phase==='start'?T('Kamera-Szene Start'):storyPrev.phase==='ende'?T('Kamera-Szene Ende'):T('Schritt')+' '+(storyPrev.step+1)+'/'+steps.length)+(storyPrev.music?' · ♪ '+storyPrev.music:''); ctx.fillText(t,12,viewEl.clientHeight-34); }
}
function storyHit(s,p){ if(!storyOnMap(s)) return null; const sim=stSim(s,-1);
  for(const f of (s.figuren||[]).slice().reverse()){ if(f.fest) continue; const q=sim.pos[f.wer||f.id]; if(q&&Math.hypot(q.x-p.x,(q.z-0.9)-p.z)<1.3) return f; } return null; }
function storyDown(e,px,py){
  const s=curStory(); if(!s) return; const p={x:wx(px),z:wz(py)};
  if(e.button===1||e.button===2||(e.button===0&&e.altKey)){ panDrag={px,py,vx:view.x,vy:view.y}; return; }
  // ✏ Weg zeichnen: each click a point; the last one is the target
  if(storyWeg&&!(s.szene||[]).includes(storyWeg.o)) storyWeg=null;
  if(storyWeg){ const x=storyWeg.o; if(e.detail>=2){ storyWegEnd(); return; }
    snapshot(); if(storyWeg.n) (x.weg=x.weg||[]).push([x.x||0,x.z||0]); else delete x.weg;
    x.x=snapV(p.x); x.z=snapV(p.z); storyWeg.n++; changed(); renderRight(); draw(); return; }
  if(storyPick){ snapshot(); storyPick.o.x=snapV(p.x); storyPick.o.z=snapV(p.z); storyPick=null; changed(); renderRight(); draw(); return; }
  // the selected walk's points and target can be dragged
  const cur=typeof storyStep==='number'?(s.szene||[])[storyStep]:null;
  if(cur&&cur.art==='gehen'){ const hs=[{o:cur,x:cur.x||0,z:cur.z||0}].concat((cur.weg||[]).map(q=>({a:q,x:q[0],z:q[1]})).reverse());
    for(const h of hs) if(Math.hypot(sx(h.x)-px,sy(h.z)-py)<9){ snapshot(); storyDrag={f:h.o,arr:h.a,dx:h.x-p.x,dz:h.z-p.z,moved:false}; return; } }
  const f=storyHit(s,p); if(f){ snapshot(); storyDrag={f,dx:f.x-p.x,dz:f.z-p.z,moved:false}; storyStep='start'; renderRight(); draw(); return; }
  if((s.start||{}).art==='zone'&&Math.hypot((s.start.x||0)-p.x,(s.start.z||0)-p.z)<(s.start.radius||1.5)){ snapshot(); storyDrag={f:s.start,dx:s.start.x-p.x,dz:s.start.z-p.z,moved:false}; return; }
}
function storyMove(px,py){ if(!storyDrag) return false; const d=storyDrag, nx=snapV(wx(px)+d.dx), nz=snapV(wz(py)+d.dz);
  if(d.arr){ if(nx!==d.arr[0]||nz!==d.arr[1]){ d.arr[0]=nx; d.arr[1]=nz; d.moved=true; changed(); } return true; } // a point of a way
  const o=d.f; if(nx!==o.x||nz!==o.z){ o.x=nx; o.z=nz; d.moved=true; changed(); } return true; }
function storyUp(){ if(!storyDrag) return false; if(!storyDrag.moved) undoS.pop(); else renderRight(); storyDrag=null; return true; }
// ---- ▶ Vorschau: the scene on the map, in real time ----
function storyStopPreview(){ if(storyPrev){ cancelAnimationFrame(storyPrev.raf); storyPrev=null; if(musPlaying!=null) musStop(); if(mode==='story'){ renderRight(); draw(); } } }
function storyPreview(s){
  if(!storyOnMap(s)){ storyShowPlace(s); toast(T('Der Ort wird geöffnet, dann noch einmal ▶')); return; }
  storyStopPreview(); storyPick=null;
  const steps=s.szene||[]; const sim=stSim(s,-1);
  const ks=s.kameraStart||{}, ke=s.kameraEnde||{};
  const pv={step:-1,sim,t:0,fade:ks.abblenden?1:0,say:null,raf:0,queue:[],music:''}; storyPrev=pv; renderRight();
  // Kamera-Szene Start and Ende around the steps, as the build makes them (story.go)
  const fadeOf=k=>k.dauer>0?k.dauer:20;
  const run=[].concat(ks.abblenden?[{art:'aufblenden',dauer:fadeOf(ks),_phase:'start'}]:[], steps,
    ke.abblenden?[{art:'abblenden',dauer:fadeOf(ke),_phase:'ende'},{art:'zurueck',dauer:1,_phase:'ende'},{art:'aufblenden',dauer:fadeOf(ke),_phase:'ende'}]:[{art:'zurueck',dauer:ke.dauer>0?ke.dauer:30,_phase:'ende'}]);
  const off=ks.abblenden?1:0;
  const key=w=>{ const f=(s.figuren||[]).find(x=>x.id===w); return f?(f.wer||f.id):w; };
  // the running steps: {st, t, dur, from}
  let i=0, last=performance.now(), active=[], waitSay=null;
  const startStep=st=>{ const a={st,t:0,dur:Math.max(1,storyDur(st))};
    const w=key(st.wer), p=pv.sim.pos[w];
    // a walk: through the points of its way at the same speed; with
    // „zugleich“ the next step waits for its last part (as szene.go builds it)
    if((st.art==='gehen')&&p){ a.pts=stWalkPts([p.x,p.z],st); a.cum=[0]; for(let k=1;k<a.pts.length;k++) a.cum.push(a.cum[k-1]+Math.hypot(a.pts[k][0]-a.pts[k-1][0],a.pts[k][1]-a.pts[k-1][1]));
      const d=a.cum[a.cum.length-1]; a.dur=storyDur(st,a.pts); if(st.zugleich&&a.pts.length>2&&d>0) a.hold=a.dur*a.cum[a.cum.length-2]/d; }
    if(st.art==='platz'&&p){ p.x=st.x||0; p.z=st.z||0; if(st.dir!=null) p.dir=st.dir; }
    if(st.art==='richtung'&&p) p.dir=st.wert||0;
    if(st.art==='blick'&&p&&pv.sim.pos[key(st.wen)]){ const b=pv.sim.pos[key(st.wen)]; p.dir=(Math.atan2(b.x-p.x,-(b.z-p.z))*180/Math.PI+360)%360; }
    if(st.art==='kamera'){ a.from=[pv.sim.cam.x,pv.sim.cam.z]; pv.sim.cam.follow=null; }
    if(st.art==='folgen') pv.sim.cam.follow=w;
    if(st.art==='abstand'){ a.from=pv.sim.cam.dist; }
    if(st.art==='drehen'){ a.from=pv.sim.cam.turn; }
    if(st.art==='zurueck'){ a.from=[pv.sim.cam.x,pv.sim.cam.z]; pv.sim.cam.dist=1; pv.sim.cam.turn=0; pv.sim.cam.follow=null; }
    if(st.art==='gegenstand'||st.art==='muenzen'){ pv.say={who:'matthew',text:T('Matthew erhält')+' '+(st.art==='muenzen'?(st.wert||0)+' '+T('Münzen'):itemLabel(st))+'.',stil:'kasten',name:''}; a.dur=120; }
    if(st.art==='sagen'){ const f=(s.figuren||[]).find(x=>x.id===st.wer); pv.say={who:st.wer==='erzaehler'?null:w,text:st.text||'',stil:st.stil,name:st.wer==='erzaehler'?'':stWhoLabel(s,st.wer)}; a.dur=storyDur(st); }
    if(st.art==='musik'){ const m=musList().find(q=>q.nr===st.musik); pv.music=m?musLabel(m):'#'+st.musik; if(APP) musPlay(st.musik); }
    if(st.art==='musikaus'||st.art==='ortsmusik'){ pv.music=st.art==='ortsmusik'?T('Musik des Ortes'):''; if(musPlaying!=null) musStop(); }
    if(st.art==='abblenden'){ a.fade=[pv.fade,1]; pv.fadeCol='0,0,0'; }
    if(st.art==='aufblenden'){ a.fade=[pv.fade,0]; }
    wirbelPreviewStart(pv,st);
    return a; };
  const tick=now=>{ if(storyPrev!==pv) return; const dt=Math.min(4,(now-last)/(1000/60)); last=now;
    // start the next steps while nothing holds them back
    while(i<run.length&&!active.some(a=>!a.st.zugleich||a.t<(a.hold||0))){ const st=run[i]; pv.step=i-off; pv.phase=st._phase||''; active.push(startStep(st)); i++; if(!st.zugleich) break; }
    for(const a of active){ a.t+=dt; const k=Math.min(1,a.t/a.dur), st=a.st, w=key(st.wer), p=pv.sim.pos[w];
      if(st.art==='gehen'&&p&&a.pts){ const L=a.cum[a.cum.length-1]*k; let j=1; while(j<a.pts.length-1&&a.cum[j]<L) j++;
        const q0=a.pts[j-1], q1=a.pts[j], seg=a.cum[j]-a.cum[j-1], f=seg>0?Math.min(1,Math.max(0,(L-a.cum[j-1])/seg)):1;
        p.x=q0[0]+(q1[0]-q0[0])*f; p.z=q0[1]+(q1[1]-q0[1])*f; if(seg>0) p.dir=stDirTo(q0,q1); }
      if(st.art==='kamera'&&a.from){ pv.sim.cam.x=a.from[0]+((st.x||0)-a.from[0])*k; pv.sim.cam.z=a.from[1]+((st.z||0)-a.from[1])*k; }
      if(st.art==='zurueck'&&a.from){ const m=pv.sim.pos.matthew; pv.sim.cam.x=a.from[0]+(m.x-a.from[0])*k; pv.sim.cam.z=a.from[1]+(m.z-a.from[1])*k; if(k>=1) pv.sim.cam.follow='matthew'; }
      if(st.art==='abstand') pv.sim.cam.dist=a.from+((st.wert||1)-a.from)*k;
      if(st.art==='drehen') pv.sim.cam.turn=a.from+((st.wert||0)-a.from)*k;
      if(a.fade) pv.fade=a.fade[0]+(a.fade[1]-a.fade[0])*k;
      if((st.art==='sagen'||st.art==='gegenstand'||st.art==='muenzen')&&k>=1) pv.say=null; }
    if(pv.sim.cam.follow&&pv.sim.pos[pv.sim.cam.follow]){ const q=pv.sim.pos[pv.sim.cam.follow]; pv.sim.cam.x=q.x; pv.sim.cam.z=q.z; }
    active=active.filter(a=>a.t<a.dur);
    draw();
    if(i>=run.length&&!active.length){ if(!pv.end){ pv.end=performance.now(); } if(performance.now()-pv.end>700){ storyStopPreview(); return; } }
    pv.raf=requestAnimationFrame(tick); };
  pv.raf=requestAnimationFrame(tick);
}
// ---- 🎮 Im Spiel abspielen ----
function storyDlg(){ let d=document.getElementById('storyDlg'); if(d) return d;
  d=document.createElement('div'); d.id='storyDlg'; d.style.cssText='position:fixed;inset:0;background:#000a;display:flex;align-items:center;justify-content:center;z-index:13';
  d.innerHTML='<div class="dlg wide" id="storyDlgBody"></div>'; document.body.appendChild(d); return d; }
async function storyPlayDlg(s){
  const bad=storyChecks(s).filter(c=>c.lvl==='err'); if(bad.length){ toast(T('Erst die Fehler der Szene beheben')+': '+T(bad[0].t)); return; }
  const d=storyDlg(); d.classList.remove('hide'); d.style.display='flex'; const B=document.getElementById('storyDlgBody');
  const close=()=>{ d.style.display='none'; };
  B.innerHTML=`<h2>🎮 ${esc(T('Szene im Spiel abspielen'))}</h2><p class="hint">${esc(T('Der Baukasten baut eine Test-ROM, in der diese Szene sofort beginnt, und einen Spielstand, der am Ort der Szene steht (eine Kopie eines deiner Spielstände: Fortschritt, Gruppe und Gegenstände bleiben). Dein eigener Spielstand wird nicht verändert.'))}</p><div id="stPlayBox"></div><pre id="stPlayLog" class="hint" style="max-height:180px;overflow:auto;white-space:pre-wrap"></pre><div class="row" id="stPlayBtns"></div>`;
  const box=document.getElementById('stPlayBox'), logEl=document.getElementById('stPlayLog'), bt=document.getElementById('stPlayBtns');
  const log=t=>{ logEl.textContent+=t+'\n'; logEl.scrollTop=logEl.scrollHeight; };
  bt.appendChild(btn(T('Schließen'),false,close));
  if(APP){
    let info={saves:[],silverDawn:''}; try{ info=await (await fetch('/api/bk/spielstaende')).json(); }catch(err){}
    const r=stRow('Spielstand'); const own=(info.saves||[]).filter(g=>!g.test);
    const sel=stSelect([['',T('der neueste')]].concat(own.map(g=>[g.path,g.name+' · '+g.time])),'',()=>{}); r.appendChild(sel); box.appendChild(r);
    if(!own.length) box.insertAdjacentHTML('beforeend','<p class="hint" style="color:var(--warn)">'+esc(T('Silver Dawn hat noch keinen Spielstand. Spiele einmal und speichere, dann geht der Test.'))+'</p>');
    const r2=stRow('Silver Dawn'); const pi=document.createElement('input'); pi.style.cssText='flex:1;min-width:0'; pi.value=info.set||''; pi.placeholder=info.silverDawn||T('silver-dawn.exe neben Silver Dusk');
    pi.onchange=async()=>{ try{ const j=await (await fetch('/api/bk/silverdawn',{method:'POST',body:JSON.stringify({path:pi.value})})).json(); note.textContent=j.silverDawn?'✓ '+j.silverDawn:T('Silver Dawn nicht gefunden'); }catch(err){} };
    r2.appendChild(pi); box.appendChild(r2);
    const note=document.createElement('p'); note.className='hint'; note.textContent=info.silverDawn?'✓ '+info.silverDawn:T('Silver Dawn nicht gefunden: trage den Pfad zu silver-dawn.exe ein. Ohne ihn liegen Test-ROM und Spielstand bereit, und du startest selbst.'); box.appendChild(note);
    const go=btn('▶ '+T('Bauen und starten'),true,async()=>{ go.disabled=true; logEl.textContent=''; log(T('Test-ROM wird gebaut …'));
      try{ const j=await (await fetch('/api/bk/szenetest',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({proj:P,id:s.id,save:sel.value})})).json();
        for(const l of j.log||[]) if(/Story|Gebiet|Fehler|Szene/.test(l)) log(l);
        if(j.error){ log('⛔ '+T(j.error)); go.disabled=false; return; }
        log('✓ '+T('Test-ROM')+': '+j.rom); log('✓ '+T('Spielstand')+': '+j.save+' ('+T('aus')+' '+j.from+')');
        log(j.started?'▶ '+T('Silver Dawn startet. Wähle „Weiter“ und lade den neuesten Spielstand: die Szene beginnt sofort.'):T('Starte Silver Dawn mit der Test-ROM und lade den neuesten Spielstand: die Szene beginnt sofort.'));
      }catch(err){ log('⛔ '+err); } go.disabled=false; });
    bt.prepend(go);
  } else {
    box.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Im Browser: wähle einen Spielstand (.sav, z. B. aus Silver Dawns Ordner „saves“ oder deinem Emulator). Du bekommst die Test-ROM und den Spielstand zum Herunterladen; lege den Spielstand unter dem angegebenen Namen zu Silver Dawns Spielständen (oder neben die ROM für einen Emulator).'))+'</p>');
    const fi=document.createElement('input'); fi.type='file'; fi.accept='.sav,.dsv,.bin'; box.appendChild(fi);
    const go=btn('▶ '+T('Test-ROM bauen'),true,async()=>{ if(!romData){ toast(T('Erst die ROM laden')); return; } const f=fi.files&&fi.files[0]; if(!f){ toast(T('Wähle einen Spielstand')); return; }
      go.disabled=true; logEl.textContent=''; log(T('Test-ROM wird gebaut …'));
      try{ const save=new Uint8Array(await f.arrayBuffer()); const r=await storyWorker(romData,JSON.stringify(P),s.id,save,t=>{ if(/Story|Gebiet|Szene/.test(t)) log(t); });
        saveBytes(r.rom,'SilverDusk_Szenentest.nds'); setTimeout(()=>saveBytes(r.save,r.saveName),600);
        log('✓ '+T('Heruntergeladen')+': SilverDusk_Szenentest.nds, '+r.saveName); }catch(err){ log('⛔ '+T(String(err))); } go.disabled=false; });
    bt.prepend(go);
  }
}
function storyWorker(rom,proj,id,save,onLog){
  return new Promise(async (resolve,reject)=>{
    const src=document.getElementById('wasmExec').textContent+'\n'+WORKER_SRC;
    const w=new Worker(URL.createObjectURL(new Blob([src],{type:'text/javascript'})));
    w.onmessage=e=>{ const d=e.data; if(d.log!==undefined) onLog(d.log); else if(d.done){ resolve(d); w.terminate(); } else if(d.error!==undefined){ reject(d.error); w.terminate(); } };
    w.onerror=e=>{ reject(e.message||'Fehler im Baukasten-Motor'); w.terminate(); };
    let gz; try{ gz=(await engineBytes()).slice(); }catch(err){ reject(String(err)); return; }
    const copy=rom.slice(); w.postMessage({op:'szenetest',gz,rom:copy,proj,id,save},[gz.buffer,copy.buffer]); });
}
// ---- all scenes' checks for the Projekt tab ----
function storyAllChecks(){ const out=[]; stories().forEach((s,i)=>{ if(s.aus) return; for(const c of storyChecks(s)) if(c.lvl==='err') out.push({t:'Story „'+(s.name||i+1)+'“: '+(c.step!=null?T('Schritt')+' '+(c.step+1)+': ':'')+T(c.t)+(c.more||''),i}); }); return out; }
// ---------- items of the story (src/gegenstand.go) ----------
// GITEMS: every item of the game (names and descriptions by language, the
// icon); P.gegenstaende: the project's new items, copies of one of them in a
// free row of the game (four rows: 269–272).
let GITEMS=[], IPAL=[]; const GI_BY={};
const ITEM_SLOTS=[269,270,271,272];
function storySetData(d){ GITEMS=d.gegenstaende||[]; IPAL=(d.itemPalette||[]).map(h=>[parseInt(h.slice(0,2),16),parseInt(h.slice(2,4),16),parseInt(h.slice(4,6),16)]); for(const g of GITEMS) GI_BY[g.id]=g; }
function ownItems(){ if(!P.gegenstaende) P.gegenstaende=[]; return P.gegenstaende; }
function giName(g){ if(!g) return '?'; const n=g.name||{}; return n[LANG]||n.de||n.en||Object.values(n)[0]||('#'+g.id); }
function giDesc(g){ const n=(g&&g.desc)||{}; return n[LANG]||n.de||n.en||''; }
// the slot each own item gets in the game (as the build gives them)
function ownItemSlots(){ const used=new Set(ownItems().filter(g=>g.slot).map(g=>g.slot)), out={};
  for(const g of ownItems()){ if(g.slot){ out[g.id]=g.slot; continue; } const s=ITEM_SLOTS.find(x=>!used.has(x)); if(s){ used.add(s); out[g.id]=s; } } return out; }
const GI_KIND={0:'Gegenstand',1:'Waffe',2:'Rüstung',3:'Schild',4:'Helm',5:'Stiefel',6:'Ring',10:'Beschwörung'};
// the icon of an own item: its model's, recoloured as the game will show it
const iconCache={};
function ownIcon(g,cb){ const b=GI_BY[g.basis]; if(!b||!b.icon) return null; const f=g.farbe||{}; const key=b.id+':'+JSON.stringify(f);
  if(iconCache[key]) return iconCache[key].done?iconCache[key].url:null;
  if(!(f.ton||f.saett||f.hell||f.wie)){ iconCache[key]={done:true,url:b.icon}; return b.icon; }
  const ent=iconCache[key]={done:false}; const im=new Image(); im.onload=()=>{ const c=document.createElement('canvas'); c.width=im.width; c.height=im.height; const x=c.getContext('2d'); x.drawImage(im,0,0);
    const d=x.getImageData(0,0,c.width,c.height), px=d.data, memo={};
    for(let i=0;i<px.length;i+=4){ if(px[i+3]<128) continue; const k=px[i]<<16|px[i+1]<<8|px[i+2]; let o=memo[k];
      if(!o){ let [h,s,l]=rgbHSL([px[i],px[i+1],px[i+2]]); if(f.wie===1){ h=(f.ton||0)/360; s=Math.max(s,0.35); } else h+=(f.ton||0)/360;
        s=Math.max(0,Math.min(1,s*(1+(f.saett||0)/100))); const hl=f.hell||0; l=hl>=0?l+(1-l)*hl/100:l+l*hl/100; const c2=hslRGB(((h%1)+1)%1,s,Math.max(0,Math.min(1,l)));
        let best=null,bd=1e12; for(let q=1;q<IPAL.length;q++){ const p=IPAL[q], dr=c2[0]-p[0],dg=c2[1]-p[1],db=c2[2]-p[2], dd=dr*dr*.3+dg*dg*.59+db*db*.11; if(dd<bd){bd=dd;best=p;} }
        o=memo[k]=best||c2; }
      px[i]=o[0]; px[i+1]=o[1]; px[i+2]=o[2]; }
    x.putImageData(d,0,0); ent.url=c.toDataURL(); ent.done=true; if(cb) cb(ent.url); };
  im.src=b.icon; return null; }
function itemLabel(st){ if(st.gegenstandNeu){ const g=ownItems().find(x=>x.id===st.gegenstandNeu); return g?'★ '+(g.name||'?'):'?'; } return giName(GI_BY[st.gegenstand]); }
// a dialog: pick an item of the game (and, with own, the project's own)
function itemPickDlg(own,onPick){
  const d=storyDlg(); d.style.display='flex'; const B=document.getElementById('storyDlgBody');
  const flt={q:'',k:'key'};
  const render=()=>{ B.innerHTML=`<h2>${esc(T('Gegenstand wählen'))}</h2>`;
    const r=stRow(''); const q=document.createElement('input'); q.placeholder=T('Suchen …'); q.value=flt.q; q.style.flex='1'; q.oninput=()=>{ flt.q=q.value; clearTimeout(q._t); q._t=setTimeout(()=>{ render(); const n=B.querySelector('input'); n.focus(); n.setSelectionRange(n.value.length,n.value.length); },250); }; r.appendChild(q);
    r.appendChild(stSelect([['key',T('Schlüssel und Briefe')],['item',T('Gegenstände')],['waffe',T('Waffen')],['ruest',T('Rüstung')],['alle',T('Alle')]],flt.k,v=>{ flt.k=v; render(); })); B.appendChild(r);
    const grid=document.createElement('div'); grid.className='pgrid big'; grid.style.cssText='max-height:60vh;overflow:auto'; B.appendChild(grid);
    const cell=(icon,name,desc,fn)=>{ const b=document.createElement('button'); b.className='pcell'; b.title=desc; b.style.width='118px'; b.innerHTML=`${icon?`<img src="${icon}" style="width:48px;height:48px;image-rendering:pixelated">`:'<span style="font-size:30px">?</span>'}<small>${esc(name)}</small>`; b.onclick=fn; grid.appendChild(b); };
    if(own) ownItems().forEach(g=>cell(ownIcon(g,()=>render()),'★ '+(g.name||'?'),g.beschreibung||'',()=>{ close(); onPick({own:g.id}); }));
    const ql=flt.q.trim().toLowerCase();
    for(const g of GITEMS){ if(g.frei) continue; const n=giName(g);
      if(!/[A-Za-zÄÖÜäöüß]/.test(n)) continue;
      if(flt.k==='key'&&!g.key) continue; if(flt.k==='item'&&g.kind!==0) continue; if(flt.k==='waffe'&&g.kind!==1) continue; if(flt.k==='ruest'&&!(g.kind>=2&&g.kind<=6)) continue;
      if(ql&&!(n.toLowerCase().includes(ql)||giDesc(g).toLowerCase().includes(ql))) continue;
      cell(g.icon,n+(g.brief?' ✉':''),giDesc(g),()=>{ close(); onPick({id:g.id}); }); }
    if(!GITEMS.length) B.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Die Gegenstände erscheinen, sobald eine ROM geladen ist.'))+'</p>');
    const rb=stRow(''); rb.appendChild(btn(T('Abbrechen'),false,close)); B.appendChild(rb); };
  const close=()=>{ d.style.display='none'; };
  render();
}
// the project's own item: name, description, kind, letter, colours
function ownItemDlg(g){
  const d=storyDlg(); d.style.display='flex'; const B=document.getElementById('storyDlgBody');
  const render=()=>{ B.innerHTML=`<h2>★ ${esc(T('Eigener Gegenstand'))}</h2>`;
    const top=document.createElement('div'); top.style.cssText='display:flex;gap:14px;align-items:flex-start';
    const prev=document.createElement('div'); prev.style.cssText='flex:none;text-align:center';
    const base=GI_BY[g.basis]; const u=ownIcon(g,url=>{ const im=prev.querySelector('img.own'); if(im) im.src=url; });
    prev.innerHTML=`<img class="own" src="${u||(base&&base.icon)||''}" style="width:96px;height:96px;image-rendering:pixelated;background:#0003;border-radius:8px"><br><small>${esc(T('Vorbild'))}: ${esc(giName(base))}</small><br><img src="${(base&&base.icon)||''}" style="width:48px;height:48px;image-rendering:pixelated;opacity:.8">`;
    top.appendChild(prev); const col=document.createElement('div'); col.style.flex='1'; top.appendChild(col); B.appendChild(top);
    const rv=stRow('Vorbild'); rv.appendChild(btn('🔁 '+T('Anderes Vorbild'),false,()=>itemPickDlg(false,p=>{ snapshot(); g.basis=p.id; changed(); ownItemDlg(g); }))); col.appendChild(rv);
    const field=(label,key,rows)=>{ col.appendChild(stRow(label)); const ta=document.createElement('textarea'); ta.rows=rows; ta.style.width='100%'; if(rows===1) ta.style.resize='none'; col.appendChild(langField(g,key,ta,()=>changed(),'…')); col.appendChild(ta); };
    field('Name','name',1); field('Beschreibung','beschreibung',2);
    const ra=stRow('Art'); ra.appendChild(stSelect([['',T('wie das Vorbild')],['schluessel',T('Schlüssel-Gegenstand (nicht verkaufen, nicht wegwerfen)')],['brief',T('Brief (beim Benutzen lesen)')]],g.art||'',v=>{ snapshot(); if(v) g.art=v; else delete g.art; changed(); render(); })); col.appendChild(ra);
    if(g.art==='brief'){ const rs=stRow('Fenster'); rs.appendChild(stSelect([['',T('Brief')],['pergament',T('Pergament (groß)')]],g.stil||'',v=>{ snapshot(); if(v) g.stil=v; else delete g.stil; changed(); })); col.appendChild(rs);
      field('Text des Briefes','brief',6); col.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Eine leere Zeile beginnt ein neues Textfenster.'))+'</p>'); }
    B.insertAdjacentHTML('beforeend','<h3>'+esc(T('Farbe des Bildes'))+'</h3>');
    const f=g.farbe=g.farbe||{ton:0,saett:0,hell:0}; const re=()=>{ const im=prev.querySelector('img.own'); const u2=ownIcon(g,url=>{ im.src=url; }); if(u2) im.src=u2; };
    const rm=stRow('Wie'); rm.appendChild(stSelect([['0',T('Farben verschieben')],['1',T('Alles in einer Farbe')]],String(f.wie||0),v=>{ snapshot(); if(+v) f.wie=1; else delete f.wie; changed(); re(); })); B.appendChild(rm);
    B.appendChild(stNum('Farbton',f,'ton',-180,180,5,0,'°',re)); B.appendChild(stNum('Sättigung',f,'saett',-100,100,5,0,'%',re)); B.appendChild(stNum('Helligkeit',f,'hell',-80,80,5,0,'%',re));
    for(const i of B.querySelectorAll('input[type=range]')) i.addEventListener('input',re);
    const sw=stRow(''); [['rot',0],['gelb',50],['grün',120],['türkis',180],['blau',220],['lila',280]].forEach(([n,h])=>{ const b=btn(T(n),false,()=>{ snapshot(); f.wie=1; f.ton=h; changed(); render(); }); b.style.padding='2px 6px'; sw.appendChild(b); }); B.appendChild(sw);
    B.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Das Bild nimmt nur Farben der Palette der Gegenstände an: so sieht es im Spiel aus.'))+' '+esc(T('Platz im Spiel'))+': '+(ownItemSlots()[g.id]||'–')+' ('+ownItems().length+' '+esc(T('von'))+' '+ITEM_SLOTS.length+')</p>');
    const rb=stRow(''); rb.appendChild(btn(T('Fertig'),true,()=>{ d.style.display='none'; refreshAll(); }));
    rb.appendChild(delBtn('✕ '+T('Löschen'),()=>{ snapshot(); P.gegenstaende=ownItems().filter(x=>x!==g); if(!P.gegenstaende.length) delete P.gegenstaende; changed(); d.style.display='none'; refreshAll(); })); B.appendChild(rb); };
  render();
}
function newOwnItem(){
  if(ownItems().length>=ITEM_SLOTS.length){ toast(T('Das Spiel hat nur vier freie Plätze für neue Gegenstände')); return; }
  itemPickDlg(false,p=>{ snapshot(); const b=GI_BY[p.id]; const g={id:'g'+Date.now().toString(36),basis:p.id,name:giName(b)+' 2',beschreibung:giDesc(b),farbe:{ton:0,saett:0,hell:0}};
    if(b&&b.brief){ g.art='brief'; g.brief=''; } else if(b&&b.key) g.art='schluessel';
    ownItems().push(g); changed(); ownItemDlg(g); });
}
function renderItemsLeft(L){
  const h=document.createElement('h3'); h.textContent=T('Gegenstände der Story'); L.appendChild(h);
  const box=document.createElement('div'); box.className='list mlist'; L.appendChild(box);
  for(const g of ownItems()){ const e=document.createElement('div'); const u=ownIcon(g,()=>renderLeft());
    e.innerHTML=`<img src="${u||''}" style="width:24px;height:24px;image-rendering:pixelated;vertical-align:middle"> ★ ${esc(g.name||'?')}${g.art==='brief'?' ✉':''}`; e.onclick=()=>ownItemDlg(g); box.appendChild(e); }
  if(!ownItems().length) box.insertAdjacentHTML('beforeend',`<div class="hint" style="cursor:default">${esc(T('Noch keine'))}</div>`);
  const r=document.createElement('div'); r.className='row'; r.appendChild(btn('+ '+T('Neuer Gegenstand'),false,newOwnItem)); r.appendChild(btn('📦 '+T('Alle Gegenstände'),false,()=>itemPickDlg(true,()=>{}))); L.appendChild(r);
  L.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Neue Gegenstände sind Kopien eines Gegenstands des Spiels mit eigenem Namen, eigener Farbe und – für Briefe – eigenem Text. Eine Szene gibt sie mit „🎁 Gegenstand erhalten“.'))+'</p>');
}
// ---------- the recap of the load screen (src/zusammenfassung.go) ----------
// Main mission steps and story scenes can carry the text the game shows on
// the upper screen when a saved game is chosen, once their flag is set.
function recapEditor(o,what){
  const box=document.createElement('div'); box.className='recap'; box.style.cssText='border:1px dashed var(--line);border-radius:6px;padding:6px;margin:6px 0';
  const z=o.zusammenfassung;
  const head=document.createElement('div'); head.className='row';
  head.insertAdjacentHTML('beforeend',`<label>📜 ${esc(T('Zusammenfassung'))}</label>`);
  if(!z){ head.appendChild(btn('+ '+T('Zusammenfassung schreiben'),false,()=>{ snapshot(); o.zusammenfassung={titel:'',text:''}; changed(); refreshAll(); }));
    box.appendChild(head); box.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Was der Ladebildschirm über die Geschichte erzählt, sobald '+(what==='szene'?'die Szene gespielt hat':'dieser Schritt erledigt ist')+'.'))+'</p>'); return box; }
  head.appendChild(delBtn('✕',()=>{ snapshot(); delete o.zusammenfassung; changed(); refreshAll(); },T('Zusammenfassung entfernen'))); box.appendChild(head);
  const tt=document.createElement('textarea'); tt.rows=1; tt.style.width='100%'; tt.style.resize='none';
  const tx=document.createElement('textarea'); tx.rows=4; tx.style.width='100%';
  const prev=document.createElement('div');
  const paint=()=>{ prev.innerHTML=''; prev.appendChild(recapPreview(z)); };
  box.insertAdjacentHTML('beforeend',`<small>${esc(T('Titel'))}</small>`); box.appendChild(langField(z,'titel',tt,paint,T('z. B. Ein Bote aus Belinsk'))); box.appendChild(tt);
  box.insertAdjacentHTML('beforeend',`<small>${esc(T('Text'))}</small>`); box.appendChild(langField(z,'text',tx,paint,T('Was bisher geschah …'))); box.appendChild(tx);
  box.appendChild(prev); paint();
  box.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Schreib zuerst auf Deutsch; die anderen Sprachen kannst du später in Projekt → Übersetzungen ergänzen (bis dahin zeigt das Spiel den deutschen Text).'))+'</p>');
  return box;
}
// the recap as the load screen shows it: title, text in lines of 36
function recapLines(s){ const out=[]; for(const para of String(s||'').replace(/\r/g,'').trim().split('\n')){ let line=''; for(const w of para.split(/\s+/).filter(Boolean)){ if(line&&(line.length+1+w.length)>36){ out.push(line); line=w; } else line=line?line+' '+w:w; } out.push(line); } return out; }
function recapPreview(z){
  const lang=trEditLang||wLang(), m=z.tr||{}, pick=(k)=>lang===wLang()?z[k]:((m[k]||{})[lang]||z[k]);
  const c=document.createElement('canvas'); c.width=256; c.height=96; c.style.cssText='width:384px;max-width:100%;image-rendering:pixelated;border-radius:4px;margin-top:4px';
  const x=c.getContext('2d'); const g=x.createLinearGradient(0,0,0,96); g.addColorStop(0,'#f3e3b8'); g.addColorStop(1,'#d9bf86'); x.fillStyle=g; x.fillRect(0,0,256,96);
  x.strokeStyle='#8a5a2a'; x.lineWidth=2; x.strokeRect(2,2,252,92);
  x.fillStyle='#5a3214'; x.font='bold 11px system-ui'; x.fillText(pick('titel')||'…',8,16);
  x.fillStyle='#2a1a0c'; x.font='10px system-ui'; const ls=recapLines(pick('text')); ls.slice(0,5).forEach((l,i)=>x.fillText(l,8,32+i*13));
  if(ls.length>5){ x.fillStyle='#a02020'; x.fillText('…',240,90); }
  const w=document.createElement('div'); w.appendChild(c);
  if(ls.length>5) w.insertAdjacentHTML('beforeend','<div class="hint" style="color:var(--warn)">'+esc(T('Zu lang: der Ladebildschirm zeigt etwa 5 Zeilen.'))+'</div>');
  return w;
}

// ---- 📦 Patch fertigstellen: the finished story patch (modpaket.go, kind "story") ----
function storyFinish(){
  if(P.modArt!=='story'){
    if(!confirm(T('Als Story-Patch fertigstellen? Silver Dawn lässt Spieler ihn dann mit ihrem Spielstand des Originals weiterspielen (nicht mit Spielständen anderer Mods). Ein Story-Patch setzt nur Merker, die Dark Dawn nicht benutzt.'))) return;
    snapshot(); P.modArt='story'; changed();
  }
  if(!P.modName){ const n=prompt(T('Name des Story-Patches'),''); if(!n||!n.trim()) return; snapshot(); P.modName=n.trim(); changed(); }
  document.getElementById('romBtn').onclick();
}
