// ---------- Story mit Helfern: scene packages (.sdszene) ----------
// The owner of a story hands single scenes to helpers: „Paket exportieren“
// writes the chosen scenes with all they need into one file (JSON, no data
// from the game): the scenes with their brief („Auftrag“), their places (a
// town's plan, or the own people of a Dark Dawn place the scenes name), the
// designs of their people, the story flags they use (with names and a stable
// key), the music they play, character profiles and the style rules.
// „Paket importieren“ adds the scenes to another project. Ids that are taken
// there get new ones; story flags keep their number when the package comes
// back into the project they were made in (the key names that project),
// else they are found again by their key or their name, or get new numbers.
// „Szene mit gleicher Kennung ersetzen“ puts a scene that comes back over
// the one it was made from, so owner → helper → owner keeps one scene.
//
// Package: {format:"silverdusk-szene", version:1, erstellt, projekt (the id of
// the exporting project), autor, fuerHelfer, textSprache, szenen:[scene with
// ursprung {projekt, id}], orte:[{ort, plan}|{ort, figuren}], designs:[…],
// merker:[{nr, name, key, benannt, extern}], musik:[{nr, name}],
// steckbriefe:[{id, name, spricht, worte, nie}], stilregeln, gegenstaende:[the
// project's own items the scenes give (story.js)]}. A Dark Dawn place takes
// its Psynergy Vortexes along (objekte: r:wirbel, wirbel.js); a scene keeps
// its recap (zusammenfassung).
// The project keeps: projektId, autorName, merkerNamen {nr: name} (names the
// owner gave), merkerHerkunft {nr: {key, name, benannt, extern}} (flags that
// came with a package), steckbriefe, stilregeln, fremdeStilregeln (style
// rules of packages from other projects), credits [{name, beitrag}].
const TL_FORMAT='silverdusk-szene', TL_VERSION=1, TL_EXT='.sdszene';
// (in node, for the tests: the translation helpers of uebersetzen.js)
if(typeof module!=='undefined'&&typeof ueSlots==='undefined'){ var {ueSlot,ueSlots,ueGlossUsed,ueGlossMerge}=require('./uebersetzen.js'); }
// the steps that set a story flag (a vortex's, an item's or coins' „only once“)
const TL_SETS=['merker','wirbel','gegenstand','muenzen'];
// the text fields of an own item and of a recap
const TL_ITEM_TEXTS=['name','beschreibung','brief'], TL_RECAP_TEXTS=['titel','text'];
// the project's own items the scenes give
function tlItemsOf(Q,scenes){ const ids=new Set(); for(const s of scenes) for(const x of s.szene||[]) if(x.art==='gegenstand'&&x.gegenstandNeu) ids.add(x.gegenstandNeu);
  return (Q.gegenstaende||[]).filter(g=>ids.has(g.id)); }
// the bosses (bosse.js) the scenes fight („Kampf beginnen“) or follow („Nach Szene“: boss:<id>)
function tlBossesOf(Q,scenes){ const ids=new Set();
  for(const s of scenes){ const n=s.start&&s.start.nach; if(typeof n==='string'&&n.startsWith('boss:')) ids.add(n.slice(5)); for(const x of s.szene||[]) if(x.art==='kampf'&&x.boss) ids.add(x.boss); }
  return (Q.bosse||[]).filter(b=>ids.has(b.id)); }
// the scenes and, as places only, the places of their bosses
function tlPlaceScenes(Q,scenes){ return scenes.concat(tlBossesOf(Q,scenes).map(b=>({ort:b.ort,szene:[],figuren:[]}))); }
const TL_BOSS_TEXTS=['text','textVorher'];
function tlVortexes(list){ return (list||[]).filter(o=>o&&o.typ==='r:wirbel'); }
// fields that hold a story flag, anywhere in a scene or a place's plan
const TL_FLAG_KEYS=['merker','merkerB','setzt','bedingung','ausMerker','szeneMerker','zoneMerker'];
// a person in a town's plan, as a helper's package shows it: where they stand
// and how they look, nothing of what they say
const TL_FIG_KEEP=['id','char','design','x','z','dir','laeuft','weg','warte','pose','geste'];
// only the mod's own flags are mapped; the game's flags are the same everywhere
function tlModFlag(n){ return typeof n==='number'&&((n>=0x1000&&n<0x1400)||(n>=0x1c00&&n<0x1d7f)); }
function tlClone(o){ return o==null?o:JSON.parse(JSON.stringify(o)); }
function tlRand(p){ return p+Date.now().toString(36)+Math.random().toString(36).slice(2,7); }
function tlProjId(Q){ if(!Q.projektId) Q.projektId=tlRand('pr'); return Q.projektId; }
function tlHex(n){ return '0x'+n.toString(16); }
// calls fn(value, key, obj) for every story flag field in o (deep); fn returns the new value
function tlWalkFlags(o,fn){
  if(Array.isArray(o)){ for(const x of o) tlWalkFlags(x,fn); return; }
  if(!o||typeof o!=='object') return;
  for(const k of Object.keys(o)){ const v=o[k];
    if(TL_FLAG_KEYS.includes(k)&&tlModFlag(v)) o[k]=fn(v,k,o);
    else if(v&&typeof v==='object'&&k!=='brief'&&k!=='tr') tlWalkFlags(v,fn); }
}
// the next free flag of a project (as allocFlag, for any project object)
function tlBumpFlags(Q){ let mx=0; tlWalkFlags(Q,v=>{ if(v>mx) mx=v; return v; });
  for(const k of Object.keys(Q.merkerHerkunft||{})){ const n=+k; if(tlModFlag(n)&&n>mx) mx=n; }
  if(mx&&(Q.merkerNext||0x1000)<=mx) Q.merkerNext=mx+1; }
function tlAllocFlag(Q){ let n=Q.merkerNext||0x1000; if(n>=0x1400&&n<0x1c00) n=0x1c00; if(n>=0x1d7f) return 0; Q.merkerNext=n+1; return n; }
// the name of a flag: given by the owner, brought by a package, or made from the scene it belongs to
function tlFlagName(Q,nr){
  const n=(Q.merkerNamen||{})[nr]; if(n) return {name:n,benannt:true};
  const h=(Q.merkerHerkunft||{})[nr]; if(h&&h.name) return {name:h.name,benannt:!!h.benannt,extern:!!h.extern};
  for(const s of Q.story||[]){ if(s.merker===nr) return {name:'Szene „'+(s.name||'?')+'“ gespielt'}; if(s.ausMerker===nr) return {name:'Szene „'+(s.name||'?')+'“: Auslöser'}; }
  return {name:'Merker '+tlHex(nr)};
}
function tlFlagKey(Q,nr){ const h=(Q.merkerHerkunft||{})[nr]; return h&&h.key?h.key:tlProjId(Q)+':'+nr; }
// the ids a scene names: people of the place, designs
function tlSceneRefs(s){
  const who=new Set(), designs=new Set();
  if(s.start&&s.start.figur) who.add(s.start.figur);
  for(const f of s.figuren||[]){ if(f.wer) who.add(f.wer); if(f.design) designs.add(f.design); }
  for(const x of s.szene||[]){ if(x.wer) who.add(x.wer); if(x.wen) who.add(x.wen); for(const f of x.figuren||[]) if(f.design) designs.add(f.design); }
  return {who,designs};
}
// the story flags of the chosen scenes (and of their places), with what they are for
function tlFlagsOf(Q,ids,helfer){
  const scenes=(Q.story||[]).filter(s=>ids.includes(s.id)), roles=new Map();
  const use=(n,r)=>{ if(!tlModFlag(n)) return; if(!roles.has(n)) roles.set(n,new Set()); roles.get(n).add(r); };
  for(const s of scenes){ use(s.merker,'eigen'); use(s.ausMerker,'eigen');
    if(s.start) use(s.start.bedingung,'bedingung');
    for(const x of s.szene||[]) if(TL_SETS.includes(x.art)) use(x.merker,'setzt');
    tlWalkFlags(tlClone(s),v=>{ use(v,'bedingung'); return v; }); }
  // a boss's own flags (won, its circle) go with it; its condition is read only
  for(const b of tlBossesOf(Q,scenes)){ use(b.merker,'eigen'); use(b.zoneMerker,'eigen'); use(b.bedingung,'bedingung'); }
  for(const o of tlPlaces(Q,tlPlaceScenes(Q,scenes),helfer)) tlWalkFlags(o,v=>{ use(v,'ort'); return v; });
  return [...roles.entries()].sort((a,b)=>a[0]-b[0]).map(([nr,r])=>({nr,roles:r,extern:!!helfer&&!r.has('eigen')&&!r.has('setzt')}));
}
// the places of the scenes as they go into the package
function tlStrip(f){ if(f.paketVon) return tlClone(f); const g={}; for(const k of TL_FIG_KEEP) if(f[k]!==undefined) g[k]=f[k]; return g; }
// the towns a town needs to be tested: itself, its rooms (houses with an
// inside) and the town whose door leads into it (when it is a room)
function tlStageTowns(Q,name){ const all=Q.staedte||[], out=[name];
  const add=n=>{ if(n&&!out.includes(n)&&all.some(c=>c.name===n)) out.push(n); };
  const c=all.find(t=>t.name===name);
  for(const o of (c&&c.objekte)||[]) if(o.innen&&o.innen.typ==='stadt') add(o.innen.stadt);
  for(const t of all) if((t.objekte||[]).some(o=>o.innen&&o.innen.typ==='stadt'&&o.innen.stadt===name)) add(t.name);
  return out; }
// the places of the scenes as they go into the package. For a helper an own
// town becomes a stage set („Kulisse“): the town, its rooms, the town around
// it and their places on the world map, without texts, to build scenes in
// and test them, not to change.
function tlPlaces(Q,scenes,helfer){
  const out=[], seen=new Set(), pid=Q.projektId;
  for(const s of scenes){ const ort=s.ort; if(!ort||seen.has(ort)) continue; seen.add(ort);
    const refs=new Set(); for(const x of scenes) if(x.ort===ort) for(const w of tlSceneRefs(x).who) refs.add(w);
    if(ort.startsWith('stadt:')){
      for(const n of (helfer?tlStageTowns(Q,ort.slice(6)):[ort.slice(6)])){ const key='stadt:'+n; if(n!==ort.slice(6)&&seen.has(key)) continue; seen.add(key);
        const c=(Q.staedte||[]).find(t=>t.name===n); if(!c) continue;
        const plan=tlClone(c); delete plan.platz;
        if(helfer){ plan.figuren=(plan.figuren||[]).map(tlStrip); delete plan.ausloeser; delete plan.raetsel; if(!plan.kulisse) plan.kulisse={von:pid}; }
        out.push({ort:key,plan}); } }
    else if(ort.startsWith('dd:')){ const e=(Q.ddOrte||[]).find(o=>o.ort===ort); const figs=((e&&e.figuren)||[]).filter(f=>refs.has(f.id)).map(f=>helfer?tlStrip(f):tlClone(f));
      // the place's vortexes go along: the scenes' steps name them
      const wv=tlVortexes(e&&e.objekte).map(tlClone), ent={ort}; if(figs.length) ent.figuren=figs; if(wv.length) ent.objekte=wv;
      out.push(ent); } }
  return out;
}
// the world map places that lead into the package's towns
function tlWorld(Q,orte){ const names=new Set(orte.filter(o=>o.plan).map(o=>o.ort.slice(6))), w=Q.welt||{}, out={orte:{},neu:[]};
  const into=o=>o&&o.ziel&&o.ziel.typ==='stadt'&&names.has(o.ziel.stadt);
  for(const [k,o] of Object.entries(w.orte||{})) if(into(o)) out.orte[k]=tlClone(o);
  (w.neu||[]).forEach((o,k)=>{ if(!o.geloescht&&into(o)) out.neu.push({k,ort:tlClone(o)}); });
  return out; }
// gives the scene's own people new ids (m: old → new) and renames them in the steps
function tlRenameFigs(s,m){
  for(const f of s.figuren||[]) if(m.has(f.id)) f.id=m.get(f.id);
  for(const x of s.szene||[]){ if(m.has(x.wer)) x.wer=m.get(x.wer); if(m.has(x.wen)) x.wen=m.get(x.wen); for(const f of x.figuren||[]) if(m.has(f.id)) f.id=m.get(f.id); } }
// ---- export ----
// opt: {helfer: only what the package needs, nothing of the rest of the story;
//       stil: add the style rules; autor: who exports}
function tlExport(Q,ids,opt){
  opt=opt||{}; const pid=tlProjId(Q), helfer=!!opt.helfer;
  const src=(Q.story||[]).filter(s=>ids.includes(s.id)); if(!src.length) throw new Error('Keine Szene gewählt');
  const pkg={format:TL_FORMAT,version:TL_VERSION,erstellt:new Date().toISOString(),projekt:pid,autor:opt.autor!=null?opt.autor:(Q.autorName||''),
    fuerHelfer:helfer,textSprache:Q.textSprache||'de',szenen:[],orte:tlPlaces(Q,tlPlaceScenes(Q,src),helfer),welt:null,designs:[],merker:[],musik:[],steckbriefe:[],stilregeln:''};
  const designs=new Set(), profiles=new Set(), music=new Set();
  for(const s0 of src){ const s=tlClone(s0);
    if(!s.ursprung) s.ursprung={projekt:pid,id:s.id};
    if(s.paketIds){ tlRenameFigs(s,new Map(Object.entries(s.paketIds))); delete s.paketIds; }
    if(s.paketNach){ s.start=s.start||{}; if(!s.start.nach) s.start.nach=s.paketNach; delete s.paketNach; }
    const bBack=id=>{ const b=(Q.bosse||[]).find(q=>q.id===id); return b&&b.paketId?b.paketId:id; };
    for(const x of s.szene||[]) if(x.art==='kampf'&&x.boss) x.boss=bBack(x.boss);
    if(s.start&&typeof s.start.nach==='string'&&s.start.nach.startsWith('boss:')) s.start.nach='boss:'+bBack(s.start.nach.slice(5));
    for(const x of s.szene||[]){ const g=x.art==='gegenstand'&&x.gegenstandNeu&&(Q.gegenstaende||[]).find(q=>q.id===x.gegenstandNeu); if(g&&g.paketId) x.gegenstandNeu=g.paketId; }
    // a scene before it that is not in the package stays only as its id (no name)
    for(const d of tlSceneRefs(s).designs) designs.add(d);
    for(const p of (s.brief&&s.brief.profile)||[]) profiles.add(p);
    for(const x of s.szene||[]) if(x.art==='musik'&&x.musik!=null) music.add(x.musik);
    pkg.szenen.push(s); }
  pkg.welt=tlWorld(Q,pkg.orte);
  for(const o of pkg.orte) for(const f of (o.plan?o.plan.figuren:o.figuren)||[]) if(f.design) designs.add(f.design);
  for(const b of tlBossesOf(Q,src)) if(b.design) designs.add(b.design);
  pkg.designs=(Q.figurDesigns||[]).filter(d=>designs.has(d.id)).map(tlClone);
  let ext=0;
  for(const f of tlFlagsOf(Q,ids,helfer)){ const nm=tlFlagName(Q,f.nr);
    const e={nr:f.nr,key:tlFlagKey(Q,f.nr),name:nm.name}; if(nm.benannt) e.benannt=true;
    if(f.extern||nm.extern){ e.extern=true; e.name=f.roles.has('ort')&&f.roles.size===1?'Merker des Ortes '+(++ext):'Merker von außen '+(++ext); delete e.benannt; }
    pkg.merker.push(e); }
  for(const nr of [...music].sort((a,b)=>a-b)){ const m=typeof musList==='function'?musList().find(q=>q.nr===nr):null; const de=m&&typeof MUS_DE!=='undefined'?MUS_DE[m.name]:''; pkg.musik.push(de?{nr,name:de}:{nr}); }
  pkg.steckbriefe=(Q.steckbriefe||[]).filter(p=>profiles.has(p.id)).map(tlClone);
  { const bs=tlBossesOf(Q,src).map(b=>{ const c=tlClone(b); if(c.paketId){ c.id=c.paketId; delete c.paketId; } return c; }); if(bs.length) pkg.bosse=bs; }
  { const it=tlItemsOf(Q,src).map(g=>{ const c=tlClone(g); if(c.paketId){ c.id=c.paketId; delete c.paketId; } return c; }); if(it.length) pkg.gegenstaende=it; }
  // the project's own glossary terms the texts use
  pkg.glossar=ueGlossUsed(Q,[pkg.szenen,pkg.orte,pkg.gegenstaende||[]]).map(tlClone);
  if(opt.stil&&String(Q.stilregeln||'').trim()) pkg.stilregeln=Q.stilregeln;
  if(!helfer&&Q.merkerNamen){ /* names of the package's flags are in merker[] already */ }
  return pkg;
}
function tlPackageName(pkg){ const n=pkg.szenen.length===1?(pkg.szenen[0].name||'Szene'):pkg.szenen.length+' Szenen';
  return n.replace(/[\\/:*?"<>|]+/g,'_').trim()+TL_EXT; }
// ---- import ----
// Returns {Q: the project with the package added, notes: [{art, t}], ids: the
// scenes' ids in Q}; Q0 itself is not changed. opt.ersetzen: a scene that came
// from a scene of this project (or the same scene of an earlier package)
// replaces it.
function tlParse(txt){ let pkg; try{ pkg=JSON.parse(txt); }catch(e){ throw new Error('Diese Datei ist kein Szenen-Paket'); }
  if(!pkg||pkg.format!==TL_FORMAT||!Array.isArray(pkg.szenen)) throw new Error('Diese Datei ist kein Szenen-Paket');
  if((pkg.version||0)>TL_VERSION) throw new Error('Das Paket ist von einer neueren Version von Silver Dusk');
  return pkg; }
function tlTargetOf(Q,pkg,ps){ const u=ps.ursprung||{projekt:pkg.projekt,id:ps.id};
  if(u.projekt===Q.projektId) return (Q.story||[]).findIndex(s=>s.id===u.id);
  // a scene of another project: the one an earlier package of it brought (an
  // unrelated scene that only has the same id by chance is never replaced)
  return (Q.story||[]).findIndex(s=>s.ursprung&&s.ursprung.projekt===u.projekt&&s.ursprung.id===u.id); }
function tlImport(Q0,pkg,opt){
  opt=opt||{}; const Q=tlClone(Q0); const pid=tlProjId(Q); const own=pkg.projekt===pid;
  const notes=[], note=(art,t)=>notes.push({art,t});
  Q.story=Q.story||[]; Q.figurDesigns=Q.figurDesigns||[]; Q.staedte=Q.staedte||[];
  Q.merkerHerkunft=Q.merkerHerkunft||{};
  tlBumpFlags(Q);
  if((pkg.textSprache||'de')!==(Q.textSprache||'de')) note('warn','Das Paket ist in einer anderen Sprache geschrieben ('+(pkg.textSprache||'de')+') als dein Projekt ('+(Q.textSprache||'de')+').');
  // story flags
  const fmap=new Map(); let newFlags=0;
  for(const f of pkg.merker||[]){ if(!tlModFlag(f.nr)) continue; const key=String(f.key||''); const cut=key.lastIndexOf(':');
    const kp=cut>0?key.slice(0,cut):'', kn=cut>0?+key.slice(cut+1):NaN;
    let to=0;
    if(kp===pid&&tlModFlag(kn)) to=kn;
    if(!to){ const k=Object.keys(Q.merkerHerkunft).find(n=>Q.merkerHerkunft[n].key===key); if(k) to=+k; }
    if(!to&&f.benannt&&!f.extern){ const k=Object.keys(Q.merkerNamen||{}).find(n=>Q.merkerNamen[n]===f.name)||Object.keys(Q.merkerHerkunft).find(n=>Q.merkerHerkunft[n].benannt&&Q.merkerHerkunft[n].name===f.name);
      if(k){ to=+k; note('info','Merker „'+f.name+'“ ist schon im Projekt ('+tlHex(to)+').'); } }
    if(!to){ to=tlAllocFlag(Q); if(!to) throw new Error('Keine Merker mehr frei');
      const h={key,name:f.name||''}; if(f.benannt) h.benannt=true; if(f.extern) h.extern=true; Q.merkerHerkunft[to]=h;
      if(f.benannt) note('neu','Merker „'+(f.name||tlHex(f.nr))+'“ bekommt die Nummer '+tlHex(to)+'.'); else newFlags++; }
    fmap.set(f.nr,to); }
  if(newFlags) note('neu',newFlags+' Merker der Szenen bekommen neue Nummern.');
  const mapFlag=v=>{ if(fmap.has(v)) return fmap.get(v); const n=tlAllocFlag(Q); if(!n) throw new Error('Keine Merker mehr frei'); fmap.set(v,n); return n; };
  // designs
  const dmap=new Map();
  for(const d of pkg.designs||[]){ const ex=Q.figurDesigns.find(x=>x.id===d.id);
    if(!ex){ Q.figurDesigns.push(tlClone(d)); dmap.set(d.id,d.id); note('neu','Figur-Design „'+(d.name||d.id)+'“'); }
    else if(JSON.stringify(ex)===JSON.stringify(d)) dmap.set(d.id,d.id);
    else { const c=tlClone(d); c.id=tlRand('f'); c.name=(d.name||'Design')+' ('+(pkg.autor||'Paket')+')'; Q.figurDesigns.push(c); dmap.set(d.id,c.id);
      note('info','Figur-Design „'+(d.name||d.id)+'“ ist im Projekt anders: das Paket bringt es als „'+c.name+'“ mit.'); } }
  const mapDesign=o=>{ if(o&&o.design&&dmap.has(o.design)) o.design=dmap.get(o.design); };
  // own items (story.js): one of the same id stays the project's (or is
  // updated when an earlier package of the same project brought it); the
  // game has only four free rows for them
  const imap=new Map(), newItems=[]; Q.gegenstaende=Q.gegenstaende||[];
  const itemSame=(a,b)=>{ const x=tlClone(a), y=tlClone(b); for(const k of ['slot','paketVon','paketId','trOffen','trAuto']){ delete x[k]; delete y[k]; } return JSON.stringify(x)===JSON.stringify(y); };
  for(const g of pkg.gegenstaende||[]){ const i=Q.gegenstaende.findIndex(x=>x.id===g.id), ex=i>=0?Q.gegenstaende[i]:null;
    // an item of this project that went to a helper and comes back stays as it is here
    if(ex&&(own||g.paketVon===pid||itemSame(ex,g))){ imap.set(g.id,ex.id); if(!itemSame(ex,g)) note('info','Gegenstand „'+(ex.name||ex.id)+'“ ist schon im Projekt und bleibt, wie er ist.'); continue; }
    const up=Q.gegenstaende.find(x=>x.paketVon===pkg.projekt&&x.paketId===g.id);
    if(up&&!own){ const c=Object.assign(tlClone(g),{id:up.id,paketId:g.id,paketVon:pkg.projekt}); if(up.slot) c.slot=up.slot; else delete c.slot; Q.gegenstaende[Q.gegenstaende.indexOf(up)]=c; imap.set(g.id,c.id); newItems.push(c); note('info','Gegenstand „'+(c.name||c.id)+'“ aktualisiert'); continue; }
    if(ex&&ex.paketVon===pkg.projekt){ const c=Object.assign(tlClone(g),{paketVon:pkg.projekt}); if(ex.slot) c.slot=ex.slot; else delete c.slot; Q.gegenstaende[i]=c; imap.set(g.id,c.id); newItems.push(c); note('info','Gegenstand „'+(c.name||c.id)+'“ aktualisiert'); continue; }
    if(Q.gegenstaende.length>=4){ note('warn','Gegenstand „'+(g.name||g.id)+'“: das Spiel hat nur vier freie Plätze für neue Gegenstände; die Szene gibt ihn nicht, bis einer frei ist.'); continue; }
    // an id that is taken gets a new one; the first goes back with the item (paketId)
    const c=tlClone(g); if(ex){ c.id=tlRand('g'); c.paketId=g.id; } if(c.slot&&Q.gegenstaende.some(x=>x.slot===c.slot)) delete c.slot;
    if(!own&&!c.paketVon) c.paketVon=pkg.projekt; if(c.paketVon===pid) delete c.paketVon; Q.gegenstaende.push(c); imap.set(g.id,c.id); newItems.push(c); note('neu','Gegenstand „'+(c.name||c.id)+'“'); }
  if(!Q.gegenstaende.length) delete Q.gegenstaende;
  // bosses (bosse.js): one of the same id stays the project's (it came from
  // here, or is the same); another with a taken id gets a new one (paketId:
  // it goes back with its first)
  const bmap=new Map(), newBosses=[];
  for(const g of pkg.bosse||[]){ Q.bosse=Q.bosse||[]; const ex=Q.bosse.find(x=>x.id===g.id);
    const bossSame=(a,b)=>{ const x=tlClone(a), y=tlClone(b); for(const k of ['paketVon','paketId','trOffen','trAuto']){ delete x[k]; delete y[k]; } return JSON.stringify(x)===JSON.stringify(y); };
    if(ex&&(own||g.paketVon===pid||bossSame(ex,g))){ bmap.set(g.id,ex.id); continue; }
    const up=Q.bosse.find(x=>x.paketVon===pkg.projekt&&x.paketId===g.id);
    const c=tlClone(g); tlWalkFlags(c,mapFlag); mapDesign(c);
    if(up&&!own){ Object.assign(c,{id:up.id,paketId:g.id,paketVon:pkg.projekt}); Q.bosse[Q.bosse.indexOf(up)]=c; bmap.set(g.id,c.id); newBosses.push(c); note('info','Boss „'+(c.name||c.id)+'“ aktualisiert'); continue; }
    if(ex){ c.id=tlRand('b'); c.paketId=g.id; }
    if(!own&&!c.paketVon) c.paketVon=pkg.projekt; if(c.paketVon===pid) delete c.paketVon;
    Q.bosse.push(c); bmap.set(g.id,c.id); newBosses.push(c); note('neu','Boss „'+(c.name||c.id)+'“'); }
  // places
  const added=[], vorschlaege=[];
  for(const o of pkg.orte||[]){
    if(o.ort.startsWith('stadt:')&&o.plan){ const name=o.ort.slice(6);
      // the project's own town stays as it is, with its real exits
      if(Q.staedte.some(c=>c.name===name)){ note('info','Ort „'+name+'“ ist schon im Projekt und bleibt, wie er ist.'); continue; }
      const plan=tlClone(o.plan); plan.name=name; delete plan.platz; if(plan.kulisse&&plan.kulisse.von===pid) delete plan.kulisse;
      (plan.figuren||[]).forEach(mapDesign); tlWalkFlags(plan,mapFlag);
      Q.staedte.push(plan); added.push(plan); note('neu',(plan.kulisse?'Kulisse „':'Ort „')+name+(plan.kulisse?'“ (zum Testen, nicht zum Ändern)':'“ (Plan aus dem Paket)')); }
    else if(o.ort.startsWith('dd:')&&((o.figuren||[]).length||(o.objekte||[]).length)){ Q.ddOrte=Q.ddOrte||[]; let e=Q.ddOrte.find(x=>x.ort===o.ort); if(!e){ e={ort:o.ort,figuren:[]}; Q.ddOrte.push(e); } e.figuren=e.figuren||[];
      // vortexes: one of the same name at the place is the same vortex and stays the project's
      let nv=0; for(const v of tlVortexes(o.objekte)){ const id=(v.wirbel||{}).id; if(tlVortexes(e.objekte).some(q=>(q.wirbel||{}).id===id)) continue;
        const g=tlClone(v); tlWalkFlags(g,mapFlag); e.objekte=e.objekte||[]; e.objekte.push(g); nv++; }
      if(nv) note('neu',nv+' Psynergie-Vortex am Ort '+o.ort);
      let n=0; for(const f of o.figuren||[]){ const ex=e.figuren.find(x=>x.id===f.id);
        if(ex){ if(!own){ const v=tlProposal(o.ort,ex,f,dmap); if(v){ v.lp=pkg.textSprache||'de'; v.lq=Q.textSprache||'de'; vorschlaege.push(v); } } continue; }
        const g=tlClone(f); mapDesign(g); tlWalkFlags(g,mapFlag); if(!own&&!g.paketVon) g.paketVon=pkg.projekt; if(g.paketVon===pid) delete g.paketVon; e.figuren.push(g); n++; }
      if(n) note('neu',n+' eigene Person(en) am Ort '+o.ort); } }
  if(vorschlaege.length) note('info',vorschlaege.length+' Änderung(en) an deinen Personen als Vorschlag – unten einzeln annehmen oder ablehnen.');
  // world map places of new towns (stage sets): a place that is taken stays the project's
  if(added.length&&pkg.welt){ Q.welt=Q.welt||{orte:{},neu:[]}; Q.welt.orte=Q.welt.orte||{}; Q.welt.neu=Q.welt.neu||[];
    const names=new Set(added.map(c=>c.name)), nmap=new Map();
    for(const [k,w] of Object.entries(pkg.welt.orte||{})){ if(!(w.ziel&&names.has(w.ziel.stadt))) continue;
      if(Q.welt.orte[k]) note('warn','Weltkarte: der Ort '+k+' ist in deinem Projekt schon belegt; „'+w.ziel.stadt+'“ ist im Test nur über einen Platzhalter erreichbar.'); else Q.welt.orte[k]=tlClone(w); }
    for(const {k,ort} of pkg.welt.neu||[]){ if(!(ort.ziel&&names.has(ort.ziel.stadt))) continue; nmap.set(k,Q.welt.neu.length); Q.welt.neu.push(tlClone(ort)); }
    for(const c of added) for(const m of c.marken||[]) if(m.ziel&&m.ziel.typ==='welt'&&typeof m.ziel.ort==='string'&&/^neu\d+$/.test(m.ziel.ort)){
      const k=+m.ziel.ort.slice(3); if(nmap.has(k)) m.ziel.ort='neu'+nmap.get(k); else delete m.ziel.ort; } }
  // exits of a stage set into places this project lacks lead back into the town in the test build (stadtplan.go kulisseExit)
  for(const c of added) if(c.kulisse) for(const m of c.marken||[]) if(m.ziel&&m.ziel.typ==='stadt'&&!Q.staedte.some(t=>t.name===m.ziel.stadt)) note('warn','Kulisse „'+c.name+'“: der Ausgang zu „'+m.ziel.stadt+'“ führt im Test zurück in die Stadt (Platzhalter).');
  // profiles and style rules of another project
  if(!own){ Q.steckbriefe=Q.steckbriefe||[];
    for(const p of pkg.steckbriefe||[]){ const i=Q.steckbriefe.findIndex(x=>x.id===p.id);
      const c=Object.assign(tlClone(p),{von:p.von||pkg.projekt});
      // the project's own profiles are never overwritten, only those that came with a package
      if(c.von===pid) continue;
      if(i<0){ Q.steckbriefe.push(c); note('neu','Steckbrief „'+(p.name||'?')+'“'); }
      else if(Q.steckbriefe[i].von&&JSON.stringify(Q.steckbriefe[i])!==JSON.stringify(c)){ Q.steckbriefe[i]=c; note('info','Steckbrief „'+(p.name||'?')+'“ aktualisiert'); } }
    if(String(pkg.stilregeln||'').trim()&&pkg.stilregeln!==Q.stilregeln){ Q.fremdeStilregeln=Q.fremdeStilregeln||{}; Q.fremdeStilregeln[pkg.projekt]={von:pkg.autor||'',text:pkg.stilregeln}; note('info','Stilregeln des Pakets'); } }
  // figure ids that are taken in the project (not counting the scenes that are replaced)
  const targets=pkg.szenen.map(ps=>opt.ersetzen?tlTargetOf(Q,pkg,ps):-1);
  const takenFig=new Set();
  for(const c of [...Q.staedte,...(Q.ddOrte||[])]) for(const f of c.figuren||[]) if(f.id) takenFig.add(f.id);
  Q.story.forEach((s,i)=>{ if(targets.includes(i)) return; for(const f of s.figuren||[]) takenFig.add(f.id); for(const x of s.szene||[]) for(const f of x.figuren||[]) takenFig.add(f.id); });
  const sidMap=new Map(), ids=[], mine=[];
  const takenSid=new Set(Q.story.map(s=>s.id));
  pkg.szenen.forEach((ps,k)=>{ const s=tlClone(ps); const ti=targets[k];
    const u=s.ursprung||{projekt:pkg.projekt,id:ps.id};
    tlWalkFlags(s,mapFlag);
    (s.figuren||[]).forEach(mapDesign); for(const x of s.szene||[]) (x.figuren||[]).forEach(mapDesign);
    for(const x of s.szene||[]) if(x.art==='gegenstand'&&x.gegenstandNeu&&imap.has(x.gegenstandNeu)) x.gegenstandNeu=imap.get(x.gegenstandNeu);
    for(const x of s.szene||[]) if(x.art==='kampf'&&x.boss&&bmap.has(x.boss)) x.boss=bmap.get(x.boss);
    if(s.start&&typeof s.start.nach==='string'&&s.start.nach.startsWith('boss:')&&bmap.has(s.start.nach.slice(5))) s.start.nach='boss:'+bmap.get(s.start.nach.slice(5));
    // the scene's own people: new ids where the project has them already
    const fm=new Map();
    const figIds=[...(s.figuren||[]),...(s.szene||[]).flatMap(x=>x.figuren||[])].map(f=>f.id);
    for(const id of new Set(figIds)) if(takenFig.has(id)) fm.set(id,tlRand('p'));
    for(const id of figIds) takenFig.add(fm.get(id)||id);
    if(fm.size){ tlRenameFigs(s,fm);
      // remembered so that the scene goes back with its first ids
      s.paketIds=Object.assign(s.paketIds||{},Object.fromEntries([...fm].map(([o,n])=>[n,(s.paketIds||{})[o]||o])));
      note('info','„'+(s.name||'?')+'“: '+fm.size+' Person(en) der Szene bekommen eine neue Kennung.'); }
    if(ti>=0) s.id=Q.story[ti].id;
    else if(takenSid.has(s.id)){ s.id=tlRand('s'); note('info','„'+(s.name||'?')+'“ bekommt eine neue Kennung (die alte ist im Projekt schon vergeben).'); }
    takenSid.add(s.id); sidMap.set(ps.id,s.id); if(u.id) sidMap.set(u.id,s.id);
    if(u.projekt===pid) delete s.ursprung; else s.ursprung=u;
    if(!own&&pkg.autor) s.autor=pkg.autor;
    if(ti>=0){ note('ersetzt','Szene „'+(s.name||'?')+'“ ersetzt „'+(Q.story[ti].name||'?')+'“'); Q.story[ti]=s; }
    else { Q.story.push(s); note('neu','Szene „'+(s.name||'?')+'“'); }
    ids.push(s.id); mine.push(s); });
  // „Nach Szene“: within the package, a scene of this project, or kept for the way back
  for(const s of mine){ const n=(s.start&&s.start.nach)||s.paketNach; if(!n) continue;
    if(n.startsWith('boss:')&&(Q.bosse||[]).some(b=>'boss:'+b.id===n)){ delete s.paketNach; s.start=s.start||{}; s.start.nach=n; continue; } delete s.paketNach; if(s.start) delete s.start.nach;
    let to=sidMap.get(n); if(!to&&Q.story.some(x=>x.id===n)) to=n;
    if(!to){ const x=Q.story.find(x=>x.ursprung&&x.ursprung.id===n); if(x) to=x.id; }
    if(to&&to!==s.id) s.start.nach=to; else { s.paketNach=n; note('info','„'+(s.name||'?')+'“ wartet auf eine Szene, die nicht im Paket ist: das bleibt für den Rückweg gemerkt.'); } }
  // texts written in another language: into the right language slot (uebersetzen.js)
  const lp=pkg.textSprache||'de', lq=Q.textSprache||'de';
  if(lp!==lq){ const newFigs=(Q.ddOrte||[]).flatMap(e=>(e.figuren||[]).filter(f=>f.paketVon===pkg.projekt));
    const n=ueSlots([mine.map(s=>s.szene||[]),added,newFigs],lp,lq);
    // recaps and own items: their fields by name (titel, name … are not texts everywhere)
    const more=(o,fields)=>{ if(o) for(const f of fields){ const r=ueSlot(o,f,lp,lq); if(r) n[r]++; } };
    for(const s of mine) more(s.zusammenfassung,TL_RECAP_TEXTS); for(const g of newItems) more(g,TL_ITEM_TEXTS); for(const b of newBosses) more(b,TL_BOSS_TEXTS);
    if(n.getauscht) note('info',n.getauscht+' Texte kommen in der Sprache deines Projekts (die Übersetzung aus dem Paket wird zum geschriebenen Text).');
    if(n.offen) note('warn',n.offen+' Texte brauchen eine Übersetzung in die Sprache deines Projekts: bis dahin steht im Spiel der Text des Pakets.'); }
  { const g=ueGlossMerge(Q,pkg.glossar); if(g) note('neu',g+' Begriffe für das Glossar'); }
  // credits
  if(!own&&pkg.autor&&pkg.autor!==Q.autorName) tlCreditAdd(Q,pkg.autor,mine.map(s=>s.name||'Szene'));
  return {Q,notes,ids,vorschlaege};
}
// ---- proposals: a helper's changes to the owner's people of a place ----
const TL_PROP_KEYS=['x','z','dir','text','char','design','laeuft','weg','pose','geste'];
function tlProposal(ort,mine,theirs,dmap){ const felder=[];
  for(const k of TL_PROP_KEYS){ if(!(k in theirs)&&!(k==='design'||k==='laeuft'||k==='weg')) continue; // texts a helper never had stay out
    let v=theirs[k]; if(k==='design'&&v&&dmap&&dmap.has(v)) v=dmap.get(v);
    if(JSON.stringify(v===undefined?null:v)!==JSON.stringify(mine[k]===undefined?null:mine[k])) felder.push([k,mine[k],v]); }
  if(theirs.tr&&theirs.tr.text&&JSON.stringify(theirs.tr.text)!==JSON.stringify((mine.tr||{}).text)) felder.push(['tr.text',(mine.tr||{}).text,theirs.tr.text]);
  return felder.length?{ort,id:mine.id,felder}:null; }
// takes the accepted proposals (indexes into vorschlaege) into Q
function tlApplyProposals(Q,vorschlaege,accepted){
  vorschlaege.forEach((v,i)=>{ if(!accepted.includes(i)) return; const e=(Q.ddOrte||[]).find(o=>o.ort===v.ort); const f=e&&(e.figuren||[]).find(x=>x.id===v.id); if(!f) return;
    for(const [k,,nv] of v.felder){ if(k==='tr.text'){ f.tr=f.tr||{}; f.tr.text=tlClone(nv); continue; } if(nv===undefined||nv===null) delete f[k]; else f[k]=tlClone(nv); }
    // a line written in the helper's language waits for a translation into the project's
    if(v.lp&&v.lq&&v.lp!==v.lq&&v.felder.some(x=>x[0]==='text')&&f.text) ueSlots(f,v.lp,v.lq); }); }
// ---- credits ----
function tlCreditAdd(Q,name,what){ name=String(name||'').trim(); if(!name) return; Q.credits=Q.credits||[];
  let c=Q.credits.find(x=>x.name.toLowerCase()===name.toLowerCase()); if(!c){ c={name,beitrag:''}; Q.credits.push(c); }
  const have=c.beitrag?c.beitrag.split(/,\s*/):[]; for(const w of what) if(w&&!have.includes(w)) have.push(w); c.beitrag=have.join(', '); }
// the authors of the project's scenes into the credits list
function tlCreditsCollect(Q){ const by=new Map(); for(const s of Q.story||[]) if(s.autor&&s.autor!==Q.autorName){ if(!by.has(s.autor)) by.set(s.autor,[]); by.get(s.autor).push(s.name||'Szene'); }
  for(const [n,w] of by) tlCreditAdd(Q,n,w); return by.size; }
// the technical helper, fixed in every credits list: technical help only, no part in the story
const TL_TECH_CREDIT='Claude (Anthropic) – Programmcode und Werkzeuge. An der Story und am Bau der Story-Szenen nicht beteiligt; hat keine Story geschrieben.';
function tlTr(s){ return typeof T==='function'?T(s):s; }
function tlCreditsText(Q,title){ const L=[title||'Story – Mitwirkende','']; for(const c of Q.credits||[]) if(c.name) L.push(c.beitrag?c.name+' – '+c.beitrag:c.name); L.push('',tlTr('Technik'),tlTr(TL_TECH_CREDIT)); return L.join('\n')+'\n'; }

// ================= the page =================
// (the parts above work on any project object and are tested in node)
function tlDlg(){ let d=document.getElementById('tlDlg'); if(d) return d;
  d=document.createElement('div'); d.id='tlDlg'; d.style.cssText='position:fixed;inset:0;background:#000a;display:none;align-items:center;justify-content:center;z-index:13';
  d.innerHTML='<div class="dlg wide" id="tlDlgBody"></div>'; document.body.appendChild(d);
  const fi=document.createElement('input'); fi.type='file'; fi.accept=TL_EXT+',.json'; fi.id='tlFile'; fi.className='hide'; document.body.appendChild(fi);
  fi.onchange=()=>{ const f=fi.files&&fi.files[0]; if(!f) return; const rd=new FileReader(); rd.onload=()=>{ fi.value=''; try{ tlImportDlg(tlParse(rd.result)); }catch(err){ toast(T(err.message||String(err))); } }; rd.readAsText(f); };
  return d; }
function tlOpen(html){ const d=tlDlg(); d.style.display='flex'; const B=document.getElementById('tlDlgBody'); B.innerHTML=html; return B; }
function tlClose(){ const d=document.getElementById('tlDlg'); if(d) d.style.display='none'; }
function tlTA(val,ph,on,rows){ const t=document.createElement('textarea'); t.className='figtext'; t.style.minHeight=(rows||3)*20+'px'; t.value=val||''; if(ph) t.placeholder=T(ph); t.onchange=()=>on(t.value); return t; }
function tlLabel(t){ const e=document.createElement('div'); e.className='hint'; e.style.cssText='margin:8px 0 2px;font-weight:600;opacity:.9'; e.textContent=T(t); return e; }
function tlSaveText(text,name,type){ const a=document.createElement('a'); a.href=URL.createObjectURL(new Blob([text],{type:type||'application/json'})); a.download=name; a.click(); setTimeout(()=>URL.revokeObjectURL(a.href),3000); }
function tlForeign(s){ return !!(s&&s.ursprung&&s.ursprung.projekt&&s.ursprung.projekt!==P.projektId); }
// left: the buttons under the scenes
function teilenLeft(L){
  const h=document.createElement('h3'); h.textContent=T('Mit Helfern bauen'); L.appendChild(h);
  const r=document.createElement('div'); r.className='row';
  r.appendChild(btn('📦 '+T('Paket exportieren'),false,()=>tlExportDlg(),T('Szenen als Datei für einen Helfer (oder zurück an den Besitzer der Story) speichern')));
  r.appendChild(btn('📥 '+T('Paket importieren'),false,()=>{ tlDlg(); document.getElementById('tlFile').click(); },T('Ein Szenen-Paket (.sdszene) in dieses Projekt holen')));
  L.appendChild(r);
  const r2=document.createElement('div'); r2.className='row';
  r2.appendChild(btn('👥 '+T('Helfer, Steckbriefe, Credits'),false,()=>tlProjectDlg())); L.appendChild(r2);
}
// right: the brief of the scene
const TL_BRIEF=[['wer','Wer ist in der Szene','Wer spielt mit, wer ist neu dabei …'],['stimmung','Stimmung','Wie fühlen sich die Figuren, wie ist die Lage …'],['ziel','Was die Szene erreichen muss','Was am Ende passiert sein muss, was der Spieler erfährt …'],
  ['ortZeit','Ort und Zeit','Wo und wann (Tageszeit, vor oder nach welchem Ereignis, ohne Spoiler) …'],['darf','Was du ändern darfst','z. B. Wortwahl, Kamera, Gesten, Reihenfolge der Sätze …'],['fest','Was feststeht','z. B. diese Sätze, wer zuerst spricht, die Musik …'],['notizen','Notizen','Alles andere …']];
function tlBriefEmpty(b){ return !b||!TL_BRIEF.some(([k])=>String(b[k]||'').trim())&&!(b.profile||[]).length; }
function tlProfileHtml(p){ return `<div style="border-left:3px solid var(--gold);padding:2px 8px;margin:4px 0"><b>${esc(p.name||'?')}</b>`+
  [['spricht','Wie sie spricht'],['worte','Typische Worte'],['nie','Würde nie sagen']].filter(([k])=>String(p[k]||'').trim()).map(([k,l])=>`<div class="hint"><i>${esc(T(l))}:</i> ${esc(p[k])}</div>`).join('')+'</div>'; }
function teilenBrief(R,s){
  const b=s.brief||{};
  { const need=ueNeeds(s), items=ueSceneItems([s]), miss=items.length?ueJobs(items,ueWritten(),ueWantLangs()).length:0;
    if(need||miss){ const r=document.createElement('div'); r.className='row'; r.style.alignItems='center';
      r.insertAdjacentHTML('beforeend','<span class="hint" style="flex:1;'+(need?'color:var(--warn)':'')+'">🌐 '+(need?need+' '+esc(T('Texte brauchen eine Übersetzung in die Sprache deines Projekts')):miss+' '+esc(T('Texte ohne alle Übersetzungen')))+'</span>');
      r.appendChild(btn(T('Übersetzen …'),false,()=>ueDlg(items,'Szene übersetzen'))); R.appendChild(r); } }
  if(tlForeign(s)){
    // a helper's view: the brief at the top, not to be missed
    const box=document.createElement('div'); box.style.cssText='border:2px solid var(--gold);border-radius:8px;padding:8px 10px;margin:6px 0 10px;background:#ffd56a14';
    let h=`<h3 style="margin:0 0 4px;color:var(--gold)">📋 ${esc(T('Auftrag für diese Szene'))}</h3>`;
    if(tlBriefEmpty(b)) h+=`<p class="hint">${esc(T('Zu dieser Szene gibt es keinen Auftrag.'))}</p>`;
    for(const [k,l] of TL_BRIEF) if(String(b[k]||'').trim()) h+=`<div style="margin:4px 0"><div class="hint" style="font-weight:600">${esc(T(l))}</div><div style="white-space:pre-wrap">${esc(b[k])}</div></div>`;
    const profs=(P.steckbriefe||[]).filter(p=>(b.profile||[]).includes(p.id));
    if(profs.length) h+=`<div class="hint" style="font-weight:600;margin-top:6px">${esc(T('Steckbriefe'))}</div>`+profs.map(tlProfileHtml).join('');
    const st=((P.fremdeStilregeln||{})[s.ursprung.projekt]||{}).text;
    if(st) h+=`<div class="hint" style="font-weight:600;margin-top:6px">${esc(T('Stilregeln'))}</div><div style="white-space:pre-wrap" class="hint">${esc(st)}</div>`;
    const town=s.ort&&s.ort.startsWith('stadt:')&&(P.staedte||[]).find(c=>c.name===s.ort.slice(6));
    if(town&&town.kulisse) h+=`<p class="hint" style="margin:6px 0 0">🎭 ${esc(T('Der Ort ist eine Kulisse: du kannst hier Szenen bauen und testen, die Stadt selbst bleibt, wie sie ist. Ausgänge zu Orten, die nicht im Paket sind, führen im Test zurück in die Stadt.'))}</p>`;
    box.innerHTML=h; R.appendChild(box);
    return; }
  const open=storyOpen.brief!==undefined?storyOpen.brief:false;
  const H=document.createElement('h3'); H.style.cursor='pointer';
  H.innerHTML='📋 '+esc(T('Auftrag für Helfer'))+` <small style="opacity:.7;text-transform:none;letter-spacing:0">${open?'▾':'▸ '+esc(tlBriefEmpty(b)?T('leer'):T('ausgefüllt'))}${s.autor?' · '+esc(T('gebaut von'))+' '+esc(s.autor):''}</small>`;
  H.onclick=()=>{ storyOpen.brief=!open; renderRight(); }; R.appendChild(H);
  if(!open) return;
  R.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Spoilerfreier Zusammenhang für den Helfer, der diese Szene baut. Er sieht nur, was hier steht, und keine anderen Szenen.'))+'</p>');
  const set=(k,v)=>{ snapshot(); s.brief=s.brief||{}; if(String(v).trim()) s.brief[k]=v; else delete s.brief[k]; if(tlBriefEmpty(s.brief)) delete s.brief; changed(); };
  for(const [k,l,ph] of TL_BRIEF){ R.appendChild(tlLabel(l)); R.appendChild(tlTA(b[k],ph,v=>set(k,v),k==='notizen'||k==='ziel'?3:2)); }
  const profs=P.steckbriefe||[];
  R.appendChild(tlLabel('Steckbriefe im Paket'));
  if(!profs.length) R.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Noch keine Steckbriefe: lege sie unter „👥 Helfer, Steckbriefe, Credits“ an.'))+'</p>');
  for(const p of profs) R.appendChild(stCheck(p.name||'?',(b.profile||[]).includes(p.id),v=>{ snapshot(); s.brief=s.brief||{}; const a=new Set(s.brief.profile||[]); if(v) a.add(p.id); else a.delete(p.id); s.brief.profile=[...a]; if(!s.brief.profile.length) delete s.brief.profile; if(tlBriefEmpty(s.brief)) delete s.brief; changed(); }));
  { const r=stRow('Gebaut von'); const i=document.createElement('input'); i.style.flex='1'; i.value=s.autor||''; i.placeholder=T('Name für die Credits'); i.onchange=()=>{ snapshot(); if(i.value.trim()) s.autor=i.value.trim(); else delete s.autor; changed(); renderLeft(); }; r.appendChild(i); R.appendChild(r); }
}
// ---- export dialog ----
function tlExportDlg(){
  if(!stories().length){ toast(T('Noch keine Szene')); return; }
  const cur=curStory(); const chosen=new Set(cur?[cur.id]:[]); let helfer=true, stil=!!String(P.stilregeln||'').trim();
  const B=tlOpen(`<h2>📦 ${esc(T('Szenen-Paket exportieren'))}</h2><p class="hint">${esc(T('Das Paket enthält die gewählten Szenen mit allem, was man zum Weiterbauen braucht: Ort, Personen, Designs, Merker, Musik, Texte mit Übersetzungen und den Auftrag. Nichts aus der ROM.'))}</p><div id="tlExBody"></div><div class="row" id="tlExBtns"></div>`);
  const body=document.getElementById('tlExBody'), bt=document.getElementById('tlExBtns');
  const render=()=>{ body.innerHTML='';
    { const r=stRow('Dein Name'); const i=document.createElement('input'); i.style.flex='1'; i.value=P.autorName||''; i.placeholder=T('für die Credits'); i.onchange=()=>{ P.autorName=i.value.trim(); changed(); }; r.appendChild(i); body.appendChild(r); }
    body.appendChild(tlLabel('Szenen'));
    for(const s of stories()) body.appendChild(stCheck((s.name||'?')+' · '+storyPlaceLabel(s.ort)+(tlBriefEmpty(s.brief)?'':' · 📋'),chosen.has(s.id),v=>{ if(v) chosen.add(s.id); else chosen.delete(s.id); render(); }));
    body.appendChild(stCheck('Für Helfer: nur das Paket (keine anderen Szenen, keine Namen anderer Merker, Personen des Ortes ohne ihre Texte)',helfer,v=>{ helfer=v; render(); }));
    body.appendChild(stCheck('Stilregeln mitgeben',stil,v=>{ stil=v; }));
    const ids=[...chosen]; if(!ids.length) return;
    const fl=tlFlagsOf(P,ids,helfer);
    if(fl.length){ body.appendChild(tlLabel('Merker im Paket'));
      body.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Gib Merkern, die auch andere Szenen nutzen, einen Namen: beim Import findet ein Projekt sie daran wieder. Merker von außen (nur Bedingungen) gehen im Helfer-Paket ohne Namen mit.'))+'</p>');
      for(const f of fl){ const r=stRow(''); const nm=tlFlagName(P,f.nr);
        r.insertAdjacentHTML('beforeend',`<span style="min-width:62px;font-family:monospace">${tlHex(f.nr)}</span>`);
        if(f.extern){ r.insertAdjacentHTML('beforeend',`<span class="hint" style="flex:1">${esc(T('von außen (ohne Namen)'))}</span>`); }
        else { const i=document.createElement('input'); i.style.cssText='flex:1;min-width:0'; i.value=(P.merkerNamen||{})[f.nr]||''; i.placeholder=nm.name; i.onchange=()=>{ P.merkerNamen=P.merkerNamen||{}; if(i.value.trim()) P.merkerNamen[f.nr]=i.value.trim(); else delete P.merkerNamen[f.nr]; changed(); }; r.appendChild(i); }
        body.appendChild(r); } }
    const pk=tlExport(P,ids,{helfer,stil});
    body.insertAdjacentHTML('beforeend',`<p class="hint">${esc(T('Im Paket'))}: ${pk.szenen.length} ${esc(T('Szenen'))}, ${pk.orte.length} ${esc(T('Orte'))}, ${pk.designs.length} ${esc(T('Designs'))}, ${pk.merker.length} ${esc(T('Merker'))}, ${pk.musik.length} ${esc(T('Musikstücke'))}, ${pk.steckbriefe.length} ${esc(T('Steckbriefe'))}</p>`);
  };
  render();
  bt.appendChild(btn('📦 '+T('Exportieren'),true,()=>{ const ids=[...chosen]; if(!ids.length){ toast(T('Keine Szene gewählt')); return; }
    try{ const pkg=tlExport(P,ids,{helfer,stil}); changed(); tlSaveText(JSON.stringify(pkg,null,1),tlPackageName(pkg)); toast(T('Paket gespeichert')+': '+tlPackageName(pkg)); tlClose(); }catch(err){ toast(T(err.message||String(err))); } }));
  bt.appendChild(btn(T('Schließen'),false,tlClose));
}
// ---- import dialog: what changes, then apply ----
function tlImportDlg(pkg){
  tlProjId(P);
  const canReplace=pkg.szenen.some(ps=>tlTargetOf(P,pkg,ps)>=0); let ersetzen=canReplace;
  const B=tlOpen(`<h2>📥 ${esc(T('Szenen-Paket importieren'))}</h2><div id="tlImBody"></div><div class="row" id="tlImBtns"></div>`);
  const body=document.getElementById('tlImBody'), bt=document.getElementById('tlImBtns');
  let res=null;
  const render=()=>{ body.innerHTML='';
    const own=pkg.projekt===P.projektId;
    body.insertAdjacentHTML('beforeend',`<p class="hint">${esc(T('Von'))}: <b>${esc(pkg.autor||T('unbekannt'))}</b> · ${esc((pkg.erstellt||'').slice(0,10))} · ${pkg.szenen.length} ${esc(T('Szenen'))}${pkg.fuerHelfer?' · '+esc(T('Helfer-Paket')):''}${own?' · '+esc(T('kommt aus diesem Projekt zurück')):''}</p>`);
    if(canReplace) body.appendChild(stCheck('Szene mit gleicher Kennung ersetzen (für Szenen, die vom Helfer zurückkommen)',ersetzen,v=>{ ersetzen=v; render(); }));
    try{ res=tlImport(P,pkg,{ersetzen}); }catch(err){ res=null; body.insertAdjacentHTML('beforeend','<p style="color:var(--warn)">⛔ '+esc(T(err.message||String(err)))+'</p>'); return; }
    const ic={neu:'＋',ersetzt:'⟳',info:'·',warn:'⚠'};
    const ul=document.createElement('div'); ul.style.cssText='max-height:46vh;overflow:auto;border:1px solid var(--line);border-radius:6px;padding:6px';
    for(const n of res.notes){ const e=document.createElement('div'); e.className='hint'; e.style.color=n.art==='warn'?'var(--warn)':n.art==='ersetzt'?'var(--gold)':''; e.textContent=ic[n.art]+' '+tlNoteT(n.t); ul.appendChild(e); }
    body.appendChild(ul);
    if(res.vorschlaege.length) tlProposalsView(body,res.vorschlaege,accepted);
  };
  const accepted=new Set();
  render();
  bt.appendChild(btn('✓ '+T('Übernehmen'),true,()=>{ if(!res) return; snapshot(); tlApplyProposals(res.Q,res.vorschlaege,[...accepted]); P=res.Q; const first=res.ids[0]; storyIdx=Math.max(0,stories().findIndex(s=>s.id===first)); storyStep=-1; changed(); tlClose(); refreshAll(); if(curStory()) storyShowPlace(curStory()); toast(T('Paket übernommen'));
    // texts that wait for a translation, or the languages the mod wants: offer the automatic translation
    const mine=stories().filter(s=>res.ids.includes(s.id)); const items=ueSceneItems(mine);
    if(items.length&&ueJobs(items,ueWritten(),ueWantLangs()).length) setTimeout(()=>ueDlg(items,'Texte des Pakets übersetzen'),300); }));
  bt.appendChild(btn(T('Abbrechen'),false,tlClose));
}
// a helper's changes to the owner's people, side by side, each taken or not
const TL_PROP_LABEL={x:'Platz x',z:'Platz z',dir:'Blick',text:'Text','tr.text':'Übersetzungen',char:'Aussehen',design:'Aussehen (eigenes Design)',laeuft:'Läuft umher',weg:'Weg',pose:'Haltung',geste:'Geste'};
function tlPropVal(k,v){ if(v===undefined||v===null||v==='') return '–';
  if(k==='char'){ const p=typeof PERSON!=='undefined'?PERSON[v]:null; return p?(typeof figLabel==='function'?figLabel(p):p.model):'#'+v; }
  if(k==='design'){ const d=typeof figDesign==='function'?figDesign(v):null; return d?'★ '+d.name:String(v); }
  if(k==='weg') return v.length+' '+T('Punkte'); if(k==='laeuft') return v?T('ja'):T('nein');
  if(k==='tr.text') return Object.keys(v).filter(l=>l[0]!=='@').map(l=>l+': '+v[l]).join(' · ');
  return String(v); }
function tlProposalsView(body,props,accepted){
  body.insertAdjacentHTML('beforeend',`<h3>${esc(T('Vorschläge des Helfers für deine Personen'))}</h3><p class="hint">${esc(T('Der Helfer hat Personen geändert, die dir gehören. Nichts davon gilt, bis du es annimmst.'))}</p>`);
  props.forEach((v,i)=>{ const e=(P.ddOrte||[]).find(o=>o.ort===v.ort), f=e&&(e.figuren||[]).find(x=>x.id===v.id);
    const who=f?(f.name||tlPropVal('char',f.char)):v.id;
    const d=document.createElement('div'); d.style.cssText='border:1px solid var(--line);border-radius:6px;padding:6px;margin:6px 0';
    d.innerHTML=`<b>${esc(who)}</b> <span class="hint">· ${esc(typeof storyPlaceLabel==='function'?storyPlaceLabel(v.ort):v.ort)}</span>
      <table style="width:100%;border-collapse:collapse;margin:4px 0;font-size:13px"><tr><th style="text-align:left;width:22%">${esc(T('Was'))}</th><th style="text-align:left">${esc(T('Deins'))}</th><th style="text-align:left">${esc(T('Vom Helfer'))}</th></tr>`+
      v.felder.map(([k,a,b])=>`<tr><td class="hint">${esc(T(TL_PROP_LABEL[k]||k))}</td><td style="white-space:pre-wrap">${esc(tlPropVal(k,a))}</td><td style="white-space:pre-wrap;color:var(--gold)">${esc(tlPropVal(k,b))}</td></tr>`).join('')+'</table>';
    const r=document.createElement('div'); r.className='row';
    const k=btn(T('Deins behalten'),!accepted.has(i),()=>{ accepted.delete(i); k.classList.add('on'); a.classList.remove('on'); });
    const a=btn(T('Vorschlag annehmen'),accepted.has(i),()=>{ accepted.add(i); a.classList.add('on'); k.classList.remove('on'); });
    r.appendChild(k); r.appendChild(a); d.appendChild(r); body.appendChild(d); });
}
// ---- stage sets: a town of the owner that came with a package stays as it came ----
const tlKulisseSeen=new Map();
function tlGuardKulisse(){ if(typeof P==='undefined'||!P||!P.staedte) return;
  for(const c of P.staedte){ if(!c.kulisse) continue; const j=JSON.stringify(c), was=tlKulisseSeen.get(c.name);
    if(was===undefined){ tlKulisseSeen.set(c.name,j); continue; }
    if(was!==j){ const o=JSON.parse(was); for(const k of Object.keys(c)) delete c[k]; Object.assign(c,o);
      toast('🎭 '+T('Kulisse: diese Stadt gehört zur Story des Besitzers und bleibt, wie sie ist. Szenen baust du im Reiter Story.'));
      if(typeof renderRight==='function') setTimeout(()=>{ try{ renderLeft(); renderRight(); draw(); }catch(e){} },0); } }
  for(const n of [...tlKulisseSeen.keys()]) if(!P.staedte.some(c=>c.name===n&&c.kulisse)) tlKulisseSeen.delete(n); }
// notes carry names: translate their fixed parts
function tlNoteT(t){ if(typeof storyPlaceLabel==='function') t=t.replace(/\bdd:\d+\b/g,m=>storyPlaceLabel(m)); if(LANG==='de') return t; const k={fr:0,it:1,es:2}[LANG];
  for(let i=0;i<TL_NOTES_EN.length;i++){ const [re,rep]=TL_NOTES_EN[i]; if(re.test(t)) return t.replace(re,k!==undefined&&TL_NOTES_ROM[i]?TL_NOTES_ROM[i][k]:rep); } return T(t); }
const TL_NOTES_EN=[
  [/^Merker „(.*)“ ist schon im Projekt \((.*)\)\.$/,'Flag “$1” is in the project already ($2).'],
  [/^Merker „(.*)“ bekommt die Nummer (.*)\.$/,'Flag “$1” gets the number $2.'],
  [/^Figur-Design „(.*)“ ist im Projekt anders: das Paket bringt es als „(.*)“ mit\.$/,'Character design “$1” differs in the project: the package brings it as “$2”.'],
  [/^Figur-Design „(.*)“$/,'Character design “$1”'],
  [/^Ort „(.*)“ ist schon im Projekt und bleibt, wie er ist\.$/,'Place “$1” is in the project already and stays as it is.'],
  [/^Ort „(.*)“ \(Plan aus dem Paket\)$/,'Place “$1” (plan from the package)'],
  [/^Kulisse „(.*)“ \(zum Testen, nicht zum Ändern\)$/,'Stage set “$1” (for testing, not for changing)'],
  [/^Kulisse „(.*)“: der Ausgang zu „(.*)“ führt im Test zurück in die Stadt \(Platzhalter\)\.$/,'Stage set “$1”: the exit to “$2” leads back into the town in the test (placeholder).'],
  [/^Weltkarte: der Ort (.*) ist in deinem Projekt schon belegt; „(.*)“ ist im Test nur über einen Platzhalter erreichbar\.$/,'World map: place $1 is taken in your project; “$2” can only be reached through a placeholder in the test.'],
  [/^(\d+) Änderung\(en\) an deinen Personen als Vorschlag – unten einzeln annehmen oder ablehnen\.$/,'$1 change(s) to your people as proposals – accept or reject them one by one below.'],
  [/^(\d+) eigene Person\(en\) am Ort (.*)$/,'$1 own person(s) in place $2'],
  [/^Steckbrief „(.*)“ aktualisiert$/,'Character profile “$1” updated'],
  [/^Steckbrief „(.*)“$/,'Character profile “$1”'],
  [/^„(.*)“: (\d+) Person\(en\) der Szene bekommen eine neue Kennung\.$/,'“$1”: $2 person(s) of the scene get a new id.'],
  [/^„(.*)“ bekommt eine neue Kennung \(die alte ist im Projekt schon vergeben\)\.$/,'“$1” gets a new id (the old one is taken in the project).'],
  [/^Szene „(.*)“ ersetzt „(.*)“$/,'Scene “$1” replaces “$2”'],
  [/^Szene „(.*)“$/,'Scene “$1”'],
  [/^„(.*)“ wartet auf eine Szene, die nicht im Paket ist: das bleibt für den Rückweg gemerkt\.$/,'“$1” waits for a scene that is not in the package: this is kept for the way back.'],
  [/^(\d+) Texte kommen in der Sprache deines Projekts \(die Übersetzung aus dem Paket wird zum geschriebenen Text\)\.$/,'$1 texts come in your project\'s language (the package\'s translation becomes the written text).'],
  [/^(\d+) Texte brauchen eine Übersetzung in die Sprache deines Projekts: bis dahin steht im Spiel der Text des Pakets\.$/,'$1 texts need a translation into your project\'s language: until then the game shows the package\'s text.'],
  [/^(\d+) Begriffe für das Glossar$/,'$1 terms for the glossary'],
  [/^(\d+) Merker der Szenen bekommen neue Nummern\.$/,'$1 flags of the scenes get new numbers.'],
  [/^Das Paket ist in einer anderen Sprache geschrieben \((.*)\) als dein Projekt \((.*)\)\.$/,'The package is written in another language ($1) than your project ($2).'],
  [/^(\d+) Psynergie-Vortex am Ort (.*)$/,'$1 Psynergy Vortex(es) in place $2'],
  [/^Gegenstand „(.*)“ ist schon im Projekt und bleibt, wie er ist\.$/,'Item “$1” is in the project already and stays as it is.'],
  [/^Gegenstand „(.*)“ aktualisiert$/,'Item “$1” updated'],
  [/^Boss „(.*)“ aktualisiert$/,'Boss “$1” updated'],
  [/^Boss „(.*)“$/,'Boss “$1”'],
  [/^Gegenstand „(.*)“: das Spiel hat nur vier freie Plätze für neue Gegenstände; die Szene gibt ihn nicht, bis einer frei ist\.$/,'Item “$1”: the game has only four free slots for new items; the scene does not give it until one is free.'],
  [/^Gegenstand „(.*)“$/,'Item “$1”']];
// the same notes in French, Italian and Spanish (in the order of TL_NOTES_EN)
const TL_NOTES_ROM=[["Le drapeau « $1 » est déjà dans le projet ($2).", "Il flag «$1» è già nel progetto ($2).", "La marca «$1» ya está en el proyecto ($2)."], ["Le drapeau « $1 » reçoit le numéro $2.", "Il flag «$1» riceve il numero $2.", "La marca «$1» recibe el número $2."], ["Le design « $1 » est différent dans le projet : le paquet l'apporte en tant que « $2 ».", "Il design «$1» è diverso nel progetto: il pacchetto lo porta come «$2».", "El diseño «$1» es distinto en el proyecto: el paquete lo trae como «$2»."], ["Design de personnage « $1 »", "Design del personaggio «$1»", "Diseño de personaje «$1»"], ["Le lieu « $1 » est déjà dans le projet et reste tel quel.", "Il luogo «$1» è già nel progetto e resta com'è.", "El lugar «$1» ya está en el proyecto y se queda como está."], ["Lieu « $1 » (plan du paquet)", "Luogo «$1» (pianta dal pacchetto)", "Lugar «$1» (plano del paquete)"], ["Décor « $1 » (pour tester, pas pour modifier)", "Scenografia «$1» (per provare, non per modificare)", "Decorado «$1» (para probar, no para cambiar)"], ["Décor « $1 » : la sortie vers « $2 » ramène dans la ville pendant le test (provisoire).", "Scenografia «$1»: l'uscita verso «$2» riporta in città durante il test (segnaposto).", "Decorado «$1»: la salida a «$2» vuelve a la ciudad en la prueba (provisional)."], ["Carte du monde : le lieu $1 est déjà occupé dans ton projet ; « $2 » n'est accessible en test que par un remplacement.", "Mappa del mondo: il luogo $1 è già occupato nel tuo progetto; «$2» si raggiunge nel test solo tramite un segnaposto.", "Mapa del mundo: el lugar $1 ya está ocupado en tu proyecto; «$2» solo se alcanza en la prueba mediante un sustituto."], ["$1 modification(s) de tes personnes en proposition – accepte-les ou refuse-les une par une ci-dessous.", "$1 modifiche alle tue persone come proposta – accettale o rifiutale una per una qui sotto.", "$1 cambio(s) en tus personas como propuesta – acéptalos o recházalos uno a uno abajo."], ["$1 personne(s) propre(s) au lieu $2", "$1 persona/e propria/e nel luogo $2", "$1 persona(s) propia(s) en el lugar $2"], ["Fiche « $1 » mise à jour", "Scheda «$1» aggiornata", "Ficha «$1» actualizada"], ["Fiche de personnage « $1 »", "Scheda del personaggio «$1»", "Ficha de personaje «$1»"], ["« $1 » : $2 personne(s) de la scène reçoivent un nouvel identifiant.", "«$1»: $2 persona/e della scena ricevono un nuovo ID.", "«$1»: $2 persona(s) de la escena reciben un ID nuevo."], ["« $1 » reçoit un nouvel identifiant (l'ancien est déjà pris dans le projet).", "«$1» riceve un nuovo ID (quello vecchio è già usato nel progetto).", "«$1» recibe un ID nuevo (el antiguo ya está usado en el proyecto)."], ["La scène « $1 » remplace « $2 »", "La scena «$1» sostituisce «$2»", "La escena «$1» sustituye a «$2»"], ["Scène « $1 »", "Scena «$1»", "Escena «$1»"], ["« $1 » attend une scène qui n'est pas dans le paquet : c'est gardé pour le retour.", "«$1» aspetta una scena che non è nel pacchetto: viene ricordato per il ritorno.", "«$1» espera una escena que no está en el paquete: se guarda para la vuelta."], ["$1 textes arrivent dans la langue de ton projet (la traduction du paquet devient le texte écrit).", "$1 testi arrivano nella lingua del tuo progetto (la traduzione del pacchetto diventa il testo scritto).", "$1 textos llegan en el idioma de tu proyecto (la traducción del paquete pasa a ser el texto escrito)."], ["$1 textes ont besoin d'une traduction dans la langue de ton projet : d'ici là le jeu montre le texte du paquet.", "$1 testi hanno bisogno di una traduzione nella lingua del progetto: fino ad allora il gioco mostra il testo del pacchetto.", "$1 textos necesitan una traducción al idioma de tu proyecto: hasta entonces el juego muestra el texto del paquete."], ["$1 termes pour le glossaire", "$1 termini per il glossario", "$1 términos para el glosario"], ["$1 drapeaux des scènes reçoivent de nouveaux numéros.", "$1 flag delle scene ricevono nuovi numeri.", "$1 marcas de las escenas reciben números nuevos."], ["Le paquet est écrit dans une autre langue ($1) que ton projet ($2).", "Il pacchetto è scritto in un'altra lingua ($1) rispetto al tuo progetto ($2).", "El paquete está escrito en otro idioma ($1) que tu proyecto ($2)."], ["$1 vortex de Psynergie au lieu $2", "$1 vortice/i di Psinergia nel luogo $2", "$1 vórtice(s) de Psinergía en el lugar $2"], ["L'objet « $1 » est déjà dans le projet et reste tel quel.", "L'oggetto «$1» è già nel progetto e resta com'è.", "El objeto «$1» ya está en el proyecto y se queda como está."], ["Objet « $1 » mis à jour", "Oggetto «$1» aggiornato", "Objeto «$1» actualizado"], ["Boss « $1 » mis à jour", "Boss «$1» aggiornato", "Jefe «$1» actualizado"], ["Boss « $1 »", "Boss «$1»", "Jefe «$1»"], ["Objet « $1 » : le jeu n'a que quatre places libres pour de nouveaux objets ; la scène ne le donne pas tant qu'aucune n'est libre.", "Oggetto «$1»: il gioco ha solo quattro posti liberi per nuovi oggetti; la scena non lo dà finché uno non si libera.", "Objeto «$1»: el juego solo tiene cuatro huecos libres para objetos nuevos; la escena no lo da hasta que haya uno libre."], ["Objet « $1 »", "Oggetto «$1»", "Objeto «$1»"]];
// ---- project: name, style rules, character profiles, credits ----
function tlProjectDlg(){
  const B=tlOpen(`<h2>👥 ${esc(T('Story mit Helfern bauen'))}</h2><div id="tlPjBody"></div><div class="row" id="tlPjBtns"></div>`);
  const body=document.getElementById('tlPjBody'), bt=document.getElementById('tlPjBtns');
  const render=()=>{ body.innerHTML='';
    body.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Gib einzelne Szenen als Paket an Helfer: sie bauen sie im Story-Baukasten, schicken das Paket zurück, und du holst es mit „Szene mit gleicher Kennung ersetzen“ wieder in dein Projekt.'))+'</p>');
    { const r=stRow('Dein Name'); const i=document.createElement('input'); i.style.flex='1'; i.value=P.autorName||''; i.placeholder=T('für die Credits'); i.onchange=()=>{ snapshot(); P.autorName=i.value.trim(); changed(); }; r.appendChild(i); body.appendChild(r); }
    body.appendChild(tlLabel('Stilregeln (für alle Szenen)'));
    body.appendChild(tlTA(P.stilregeln,'z. B. Matthew spricht nie, Sätze kurz, keine modernen Wörter …',v=>{ snapshot(); if(v.trim()) P.stilregeln=v; else delete P.stilregeln; changed(); },4));
    for(const [pid,f] of Object.entries(P.fremdeStilregeln||{})){ body.appendChild(tlLabel(T('Stilregeln von')+' '+(f.von||'?'))); const t=tlTA(f.text,'',()=>{}); t.readOnly=true; body.appendChild(t); }
    body.appendChild(tlLabel('Steckbriefe'));
    (P.steckbriefe=P.steckbriefe||[]).forEach((p,i)=>{ const d=document.createElement('div'); d.style.cssText='border:1px solid var(--line);border-radius:6px;padding:6px;margin:4px 0';
      const r=stRow(''); const nm=document.createElement('input'); nm.style.flex='1'; nm.value=p.name||''; nm.placeholder=T('Name der Figur'); nm.onchange=()=>{ snapshot(); p.name=nm.value; changed(); }; r.appendChild(nm);
      r.appendChild(delBtn('✕',()=>{ snapshot(); P.steckbriefe.splice(i,1); for(const s of stories()) if(s.brief&&s.brief.profile){ s.brief.profile=s.brief.profile.filter(x=>x!==p.id); if(!s.brief.profile.length) delete s.brief.profile; } changed(); render(); },T('Löschen'))); d.appendChild(r);
      for(const [k,l,ph] of [['spricht','Wie sie spricht','Ton, Satzlänge, Anrede …'],['worte','Typische Worte','Wörter und Wendungen, die sie oft benutzt …'],['nie','Würde nie sagen','Was nicht zu ihr passt …']]){ d.appendChild(tlLabel(l)); d.appendChild(tlTA(p[k],ph,v=>{ snapshot(); if(v.trim()) p[k]=v; else delete p[k]; changed(); },2)); }
      body.appendChild(d); });
    { const r=stRow(''); r.appendChild(btn('+ '+T('Steckbrief'),false,()=>{ snapshot(); P.steckbriefe.push({id:tlRand('k'),name:''}); changed(); render(); })); body.appendChild(r); }
    ueGlossarSection(body);
    const ueBox=document.createElement('div'); body.appendChild(ueBox); ueSettingsSection(ueBox);
    body.appendChild(tlLabel('Credits'));
    body.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Wer an der Story mitgebaut hat. Importierte Szenen tragen ihren Helfer hier ein; du kannst alles ändern.'))+'</p>');
    body.insertAdjacentHTML('beforeend','<p class="hint" style="border-left:3px solid var(--line);padding-left:8px"><b>'+esc(T('Technik'))+'</b> ('+esc(T('steht immer in den Credits'))+'): '+esc(T(TL_TECH_CREDIT))+'</p>');
    (P.credits=P.credits||[]).forEach((c,i)=>{ const r=stRow(''); r.style.flexWrap='nowrap';
      const n=document.createElement('input'); n.style.cssText='width:30%'; n.value=c.name||''; n.placeholder=T('Name'); n.onchange=()=>{ snapshot(); c.name=n.value; changed(); };
      const w=document.createElement('input'); w.style.cssText='flex:1;min-width:0'; w.value=c.beitrag||''; w.placeholder=T('Was sie gebaut haben'); w.onchange=()=>{ snapshot(); c.beitrag=w.value; changed(); };
      r.appendChild(n); r.appendChild(w); const x=btn('✕',false,()=>{ snapshot(); P.credits.splice(i,1); changed(); render(); },T('Entfernen')); x.style.flex='none'; r.appendChild(x); body.appendChild(r); });
    { const r=stRow(''); r.appendChild(btn('+ '+T('Eintrag'),false,()=>{ snapshot(); P.credits.push({name:'',beitrag:''}); changed(); render(); }));
      r.appendChild(btn('⟳ '+T('Aus den Szenen sammeln'),false,()=>{ snapshot(); const n=tlCreditsCollect(P); changed(); render(); toast(n+' '+T('Helfer gefunden')); }));
      r.appendChild(btn('📄 '+T('Als Text exportieren'),false,()=>{ tlSaveText(tlCreditsText(P,T('Story – Mitwirkende')),'Credits.txt','text/plain'); }));
      r.appendChild(btn('📋 '+T('Kopieren'),false,async()=>{ try{ await navigator.clipboard.writeText(tlCreditsText(P,T('Story – Mitwirkende'))); toast(T('Credits kopiert')); }catch(e){ toast(T('Kopieren ging nicht')); } }));
      body.appendChild(r); }
  };
  render();
  bt.appendChild(btn(T('Schließen'),false,()=>{ tlClose(); refreshAll(); }));
}
if(typeof module!=='undefined') module.exports={tlApplyProposals,tlStageTowns,tlExport,tlImport,tlParse,tlFlagsOf,tlTargetOf,tlCreditsCollect,tlCreditsText,tlAllocFlag,tlPackageName,TL_FORMAT,TL_VERSION};
