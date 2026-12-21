// ---------- automatic translation of the project's texts (src/sptranslate.go) ----------
// A text that is missing in a language can be translated by a service the user
// sets up: Bergamot (Mozilla's engine, offline in this page, models downloaded
// once), a local language model (Ollama, LM Studio) or DeepL (online, own key).
// Nothing is sent before the user saw the texts and confirmed. Before a text
// goes out, the game's control codes ({F015}5, name codes such as {F01C}¯) are
// replaced by placeholders, and for the translation engines also the terms of
// the glossary: the game's own names in every language (read from the ROM by
// the app, glossar.go) and the project's own (P.glossar). Afterwards the codes
// and the target language's names are put back; a text that lost a
// placeholder is not taken. Results are marked „automatisch übersetzt – bitte
// prüfen“ (obj.trAuto: {field: [langs]}) until someone edits them.
//
// When a scene package comes in written in another language than the
// project, its texts are put into the right language slot: a translation into
// the project's language becomes the written text; else the text waits as
// „needs translation“ (obj.trOffen: {field: lang}) and stays in the game as
// it is until it is translated.
const UE_LANGS=['de','en','fr','it','es'];
const UE_LANG_EN={de:'German',en:'English',fr:'French',it:'Italian',es:'Spanish'};
const UE_TEXT_KEYS=['text','danach','zielText','falschText'];
// a control code of the game and its argument character, if any
const UE_CODE=/\{[0-9A-F]{4}\}[^\s\p{L}{]?/gu;
function ueHash(s){ const b=new TextEncoder().encode(String(s||'').replace(/\r/g,'').trim()); let h=0x811c9dc5; for(const x of b){ h^=x; h=Math.imul(h,0x01000193)>>>0; } return h.toString(16).padStart(8,'0'); }
// access to one text field of an object (as accOf in the page)
function ueAcc(o,key){ return { obj:o, key, src:()=>o[key]||'', setSrc:v=>{ o[key]=v; },
  map:create=>{ if(!o.tr){ if(!create) return null; o.tr={}; } if(!o.tr[key]){ if(!create) return null; o.tr[key]={}; } return o.tr[key]; } }; }
// the text fields of an object
function ueFields(o){ const f=new Set(); for(const k of UE_TEXT_KEYS) if(typeof o[k]==='string'&&o[k].trim()) f.add(k);
  for(const k of Object.keys(o.tr||{})) if(typeof o[k]==='string') f.add(k); return [...f]; }
// every text of root: fn(obj, field)
function ueWalk(root,fn){ if(Array.isArray(root)){ for(const x of root) ueWalk(x,fn); return; } if(!root||typeof root!=='object') return;
  for(const f of ueFields(root)) fn(root,f);
  for(const k of Object.keys(root)) if(!['tr','brief','trAuto','trOffen'].includes(k)&&root[k]&&typeof root[k]==='object') ueWalk(root[k],fn); }
// ---- language slots: a text written in `from` comes into a project written in `to` ----
function ueSlot(o,field,from,to){
  if(!from||!to||from===to) return '';
  const src=o[field]; if(typeof src!=='string'||!src.trim()) return '';
  o.tr=o.tr||{}; const m=o.tr[field]=o.tr[field]||{}, h0=ueHash(src);
  const have=m[to]&&m[to].trim()&&(!m['@'+to]||m['@'+to]===h0);
  if(have){ const nv=m[to], h=ueHash(nv); delete m[to]; delete m['@'+to]; m[from]=src;
    for(const k of Object.keys(m)) if(k[0]!=='@') m['@'+k]=(k===from||m['@'+k]===h0)?h:m['@'+k];
    o[field]=nv; return 'getauscht'; }
  // no translation into the project's language yet: the text stays (the game shows it) and waits
  m[from]=src; m['@'+from]=h0; o.trOffen=o.trOffen||{}; o.trOffen[field]=from;
  return 'offen'; }
function ueSlots(root,from,to){ const n={getauscht:0,offen:0}; ueWalk(root,(o,f)=>{ const r=ueSlot(o,f,from,to); if(r) n[r]++; }); return n; }
// ---- jobs: what is missing ----
// items: [{acc, label, ctx}]; written: the project's written language; langs: the languages wanted
function ueJobs(items,written,langs){ const out=[];
  for(const it of items){ const a=it.acc, o=a.obj, off=o&&o.trOffen&&o.trOffen[a.key];
    const m=a.map(false)||{}, src=off?(m[off]||a.src()):a.src(); if(!String(src).trim()) continue;
    const from=off||written, h=ueHash(a.src());
    const to=[]; if(off&&langs.includes(written)) to.push(written);
    for(const l of langs){ if(l===from||l===written) continue; const v=m[l]; if(!v||!v.trim()||(m['@'+l]&&m['@'+l]!==h)) to.push(l); }
    if(to.length) out.push({item:it,from,src,to}); }
  return out; }
// puts a translation in place and marks it
function ueApply(acc,lang,text,written){ const o=acc.obj, k=acc.key;
  if(lang===written){ const old=acc.src(), h0=ueHash(old), h=ueHash(text); acc.setSrc(text); const m=acc.map(false);
    const off=o&&o.trOffen&&o.trOffen[k];
    if(m) for(const x of Object.keys(m)) if(x[0]==='@'&&(m[x]===h0||x.slice(1)===off)) m[x]=h;
    if(o&&o.trOffen){ delete o.trOffen[k]; if(!Object.keys(o.trOffen).length) delete o.trOffen; } }
  else { const m=acc.map(true); m[lang]=text; m['@'+lang]=ueHash(acc.src()); }
  if(o){ o.trAuto=o.trAuto||{}; const a=o.trAuto[k]=o.trAuto[k]||[]; if(!a.includes(lang)) a.push(lang); } }
function ueIsAuto(acc,lang){ const o=acc&&acc.obj; return !!(o&&o.trAuto&&(o.trAuto[acc.key]||[]).includes(lang)); }
// someone edited the text in lang: no longer automatic (and written: no longer waiting)
function ueUnmark(acc,lang,written){ const o=acc&&acc.obj; if(o&&o.trOffen&&o.trOffen[acc.key]&&lang===written){ delete o.trOffen[acc.key]; if(!Object.keys(o.trOffen).length) delete o.trOffen; } if(!o||!o.trAuto||!o.trAuto[acc.key]) return; o.trAuto[acc.key]=o.trAuto[acc.key].filter(l=>l!==lang);
  if(!o.trAuto[acc.key].length) delete o.trAuto[acc.key]; if(!Object.keys(o.trAuto).length) delete o.trAuto; }
// ---- protecting codes and terms ----
function ueEscRe(s){ return s.replace(/[.*+?^${}()|[\]\\]/g,'\\$&'); }
function ueXml(s){ return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;'); }
function ueUnXml(s){ return s.replace(/&lt;/g,'<').replace(/&gt;/g,'>').replace(/&quot;/g,'"').replace(/&#39;|&apos;/g,"'").replace(/&amp;/g,'&'); }
// the glossary terms of a text in language `from`, longest first
function ueTerms(text,from,to,gloss){ const out=[], seen=new Set();
  for(const g of gloss||[]){ const n=g.namen||g, a=n[from]; if(!a||a.length<2||seen.has(a)) continue;
    if(new RegExp('(?<![\\p{L}\\p{N}])'+ueEscRe(a)+'(?![\\p{L}\\p{N}])','u').test(text)){ seen.add(a); out.push({von:a,nach:n[to]||a}); } }
  return out.sort((x,y)=>y.von.length-x.von.length); }
// mode 'tags' (translation engines, xml/html): codes, line breaks and terms become <x id="k"/>;
// mode 'llm': codes become ⟦k⟧, the terms are given to the model as a list
function ueProtect(text,from,to,gloss,mode){
  const slots=[], terms=ueTerms(text,from,to,gloss);
  const ph=k=>mode==='llm'?'⟦'+k+'⟧':'<x id="'+k+'"/>';
  const lines=text.includes('\n');
  // soft line breaks of the text window go; the result is wrapped again
  let t=String(text).replace(/\r/g,'');
  if(lines) t=t.replace(/[ \t]*\n[ \t]*/g,' ');
  const parts=[]; let last=0;
  for(const m of t.matchAll(UE_CODE)){ if(m.index>last) parts.push({s:t.slice(last,m.index)}); parts.push({code:m[0]}); last=m.index+m[0].length; }
  if(last<t.length) parts.push({s:t.slice(last)});
  let out='';
  for(const p of parts){
    if(p.code){ slots.push({orig:p.code}); out+=ph(slots.length-1); continue; }
    let s=p.s;
    if(mode!=='llm'&&terms.length){
      const re=new RegExp('(?<![\\p{L}\\p{N}])('+terms.map(x=>ueEscRe(x.von)).join('|')+')(?![\\p{L}\\p{N}])','gu');
      let o2='', l2=0; for(const m of s.matchAll(re)){ o2+=ueXml(s.slice(l2,m.index)); const tm=terms.find(x=>x.von===m[0]); slots.push({orig:tm.nach,term:true}); o2+=ph(slots.length-1); l2=m.index+m[0].length; }
      s=o2+ueXml(s.slice(l2)); }
    else if(mode!=='llm') s=ueXml(s);
    out+=s; }
  return {text:out,slots,terms,lines};
}
// width of a line in the text window (a name code counts 8, other codes 0)
function ueWidth(s){ let w=0; for(const p of String(s).split(/(\{[0-9A-F]{4}\}[^\s\p{L}{]?)/u)){ if(!p) continue; if(/^\{[0-9A-F]{4}\}/.test(p)) w+=/^\{F01C\}/.test(p)?8:0; else w+=[...p].length; } return w; }
function ueWrap(s,max){ const out=[]; let line='';
  for(const w of s.split(/ +/)){ if(!w) continue; const cand=line?line+' '+w:w; if(line&&ueWidth(cand)>max){ out.push(line); line=w; } else line=cand; }
  if(line) out.push(line); return out.join('\n'); }
// puts the codes and terms back; throws when a placeholder is lost or doubled
function ueRestore(out,prot,mode){
  let s=String(out==null?'':out).trim();
  if(mode==='llm') s=s.replace(/^["“„«»']+|["“”«»']+$/g,'').trim();
  const re=mode==='llm'?/⟦\s*(\d+)\s*⟧/g:/<x\s+id\s*=\s*["']?(\d+)["']?\s*\/?>(?:\s*<\/x>)?/g;
  const used=new Map();
  s=s.replace(re,(m,k)=>{ k=+k; used.set(k,(used.get(k)||0)+1); return '\u0000'+k+'\u0000'; });
  for(let k=0;k<prot.slots.length;k++) if(used.get(k)!==1) throw new Error('Platzhalter fehlt');
  if(mode!=='llm') s=ueUnXml(s.replace(/<\/?[a-z][^>]*>/gi,''));
  s=s.replace(/\u0000(\d+)\u0000/g,(m,k)=>prot.slots[+k].orig);
  s=s.replace(/[ \t]+/g,' ').trim();
  if(prot.lines) s=ueWrap(s,34);
  const fehlt=mode==='llm'?prot.terms.filter(x=>x.nach&&!s.includes(x.nach)).map(x=>x.nach):[];
  return {text:s,fehlt};
}
// the instruction for a local language model
function uePrompt(from,to,terms,ctx){
  const L=['You translate a line of dialogue of the video game Golden Sun: Dark Dawn from '+UE_LANG_EN[from]+' to '+UE_LANG_EN[to]+'.',
    'Keep the tone, the register and the speaker\'s voice. Keep it about as long as the original.',
    'Every placeholder like ⟦0⟧ stands for a game code: keep each one exactly once, unchanged, at the matching place.',
    'Answer with the translated text only: no quotes, no notes, no explanation.'];
  if(terms.length) L.push('Use exactly these names and terms: '+terms.map(x=>'"'+x.von+'" → "'+x.nach+'"').join('; ')+'.');
  if(ctx&&ctx.sprecher) L.push('Speaker: '+ctx.sprecher+(ctx.profil?'. How they speak: '+ctx.profil:'')+'.');
  if(ctx&&ctx.stil) L.push('Style rules of the story: '+ctx.stil);
  return L.join('\n'); }
// the glossary: the game's names and the project's own (these win)
var UE_GLOSS_ROM=[];
function ueGlossary(Q){ const own=((Q&&Q.glossar)||[]).map(e=>({namen:e}));
  return own.concat(UE_GLOSS_ROM); }
// the project's glossary entries a set of texts uses (for packages)
function ueGlossUsed(Q,root){ const g=(Q&&Q.glossar)||[]; if(!g.length) return []; const texts=[];
  ueWalk(root,(o,f)=>{ texts.push(o[f]); for(const v of Object.values((o.tr||{})[f]||{})) if(typeof v==='string') texts.push(v); });
  const all=texts.join('\n');
  return g.filter(e=>UE_LANGS.some(l=>e[l]&&new RegExp('(?<![\\p{L}\\p{N}])'+ueEscRe(e[l])+'(?![\\p{L}\\p{N}])','u').test(all))); }
function ueGlossMerge(Q,entries){ let n=0; Q.glossar=Q.glossar||[];
  for(const e of entries||[]){ if(Q.glossar.some(x=>x.id===e.id||UE_LANGS.some(l=>e[l]&&x[l]===e[l]))) continue; Q.glossar.push(JSON.parse(JSON.stringify(e))); n++; }
  return n; }

// ================= the page =================
let ueCfg=null, ueBm=null;
function ueServiceName(d){ return {bergamot:'Bergamot (offline)',ollama:'Ollama',lmstudio:'LM Studio',deepl:'DeepL (online)'}[d]||T('keiner'); }
async function ueSettings(){ if(ueCfg) return ueCfg; if(!APP){ ueCfg={}; return ueCfg; }
  try{ ueCfg=await (await fetch('/api/sp/uebersetzer')).json(); }catch(e){ ueCfg={}; } return ueCfg; }
async function ueSaveSettings(s){ ueCfg=await (await fetch('/api/sp/uebersetzer',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(s)})).json(); return ueCfg; }
async function ueLoadGlossRom(){ if(!APP||UE_GLOSS_ROM.length) return; try{ const j=await (await fetch('/api/sp/glossar')).json(); if(j.eintraege) UE_GLOSS_ROM=j.eintraege; }catch(e){} }
async function uePost(u,body){ const r=await fetch(u,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)}); const j=await r.json(); if(!r.ok||j.error) throw new Error(j.error||('Fehler '+r.status)); return j; }
// Bergamot in this page: translator.js from the program's folder
async function ueBergamot(){ if(ueBm) return ueBm;
  const mod=await import('/api/sp/bergamot/engine/translator.js');
  ueBm=new mod.BatchTranslator({registryUrl:'/api/sp/bergamot/registry.json',pivotLanguage:'en',downloadTimeout:0});
  return ueBm; }
// one text into one language with the service set up; returns {text, fehlt}
async function ueOne(svc,src,from,to,ctx){
  const gl=ueGlossary(P);
  if(svc==='ollama'||svc==='lmstudio'){ const p=ueProtect(src,from,to,gl,'llm');
    const j=await uePost('/api/sp/llm',{System:uePrompt(from,to,p.terms,ctx),Prompt:p.text}); return ueRestore(j.text,p,'llm'); }
  const p=ueProtect(src,from,to,gl,'tags');
  if(svc==='deepl'){ const j=await uePost('/api/sp/deepl',{Texts:[p.text],From:from,To:to}); return ueRestore(j.texts[0],p,'tags'); }
  if(svc==='bergamot'){ const tr=await ueBergamot(); const r=await tr.translate({from,to,text:p.text,html:true}); return ueRestore(r.target.text,p,'tags'); }
  throw new Error('Keine automatische Übersetzung eingerichtet');
}
// the items of scenes (and their people) for the translation
function ueSceneItems(scenes){ const out=[], seen=new Set();
  for(const s of scenes){ ueWalk(s.szene||[],(o,f)=>{ const w=o.wer?((s.figuren||[]).find(x=>x.id===o.wer)):null;
      const prof=w&&(P.steckbriefe||[]).find(p=>p.name&&(w.name===p.name)); out.push({acc:ueAcc(o,f),label:(s.name||'?')+' · '+(o.wer&&typeof stWhoLabel==='function'?stWhoLabel(s,o.wer):''),ctx:{sprecher:w?(w.name||''):'',profil:prof?prof.spricht:'',stil:P.stilregeln||''}}); });
    // the scene's recap of the load screen and the own items it gives (name, description, letter)
    const z=s.zusammenfassung; if(z) for(const f of ['titel','text']) if(String(z[f]||'').trim()) out.push({acc:ueAcc(z,f),label:(s.name||'?')+' · '+T('Zusammenfassung'),ctx:{stil:P.stilregeln||''}});
    // the bosses the scene fights (bosse.js): what they say
    for(const x of s.szene||[]){ const b=x.art==='kampf'&&x.boss&&(P.bosse||[]).find(q=>q.id===x.boss); if(!b||seen.has(b)) continue; seen.add(b);
      for(const f of ['text','textVorher']) if(String(b[f]||'').trim()) out.push({acc:ueAcc(b,f),label:'👹 '+(b.name||'?'),ctx:{sprecher:b.name||'',stil:P.stilregeln||''}}); }
    for(const x of s.szene||[]){ const g=x.art==='gegenstand'&&x.gegenstandNeu&&(P.gegenstaende||[]).find(q=>q.id===x.gegenstandNeu); if(!g||seen.has(g)) continue; seen.add(g);
      for(const f of ['name','beschreibung','brief']) if(String(g[f]||'').trim()) out.push({acc:ueAcc(g,f),label:'★ '+(g.name||'?')+' · '+T(f==='name'?'Name':f==='brief'?'Text des Briefes':'Beschreibung'),ctx:{stil:P.stilregeln||''}}); } }
  return out; }
function ueWritten(){ return typeof wLang==='function'?wLang():(P.textSprache||'de'); }
function ueWantLangs(){ const g=typeof GAME_LANGS!=='undefined'&&GAME_LANGS.length?GAME_LANGS:UE_LANGS; return (typeof trAll==='function'&&!trAll())?[ueWritten()]:g.slice(); }
function ueNeeds(scene){ return ueSceneItems([scene]).filter(it=>{ const o=it.acc.obj; return o&&o.trOffen&&o.trOffen[it.acc.key]; }).length; }
// the dialog: which texts would be translated (and sent where), then translate
async function ueDlg(items,title){
  const cfg=await ueSettings(); await ueLoadGlossRom();
  const written=ueWritten(); let langs=ueWantLangs(); let all=typeof trAll==='function'?trAll():true;
  const B=tlOpen(`<h2>🌐 ${esc(T(title||'Automatisch übersetzen'))}</h2><div id="ueBody"></div><pre id="ueLog" class="hint" style="max-height:160px;overflow:auto;white-space:pre-wrap"></pre><div class="row" id="ueBtns"></div>`);
  const body=document.getElementById('ueBody'), bt=document.getElementById('ueBtns'), logEl=document.getElementById('ueLog');
  const log=t=>{ logEl.textContent+=t+'\n'; logEl.scrollTop=logEl.scrollHeight; };
  let jobs=[];
  const render=()=>{ body.innerHTML=''; jobs=ueJobs(items,written,langs);
    const offen=items.filter(it=>it.acc.obj&&it.acc.obj.trOffen&&it.acc.obj.trOffen[it.acc.key]).length;
    if(offen) body.insertAdjacentHTML('beforeend','<p style="color:var(--warn)">⚠ '+offen+' '+esc(T('Texte brauchen noch eine Übersetzung in die Sprache deines Projekts'))+' ('+esc(LANG_NAMES[written]||written)+').</p>');
    const svc=cfg.dienst||'';
    body.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Dienst'))+': <b>'+esc(ueServiceName(svc))+'</b>'+(svc==='deepl'?' · '+esc(T('Die Texte gehen über das Internet an DeepL.')):svc?' · '+esc(T('Die Texte bleiben auf deinem Rechner.')):'')+' · '+esc(T('Einstellungen unter „👥 Helfer, Steckbriefe, Credits“.'))+'</p>');
    if(!all) body.appendChild(stCheck('Auch in alle anderen Sprachen des Spiels übersetzen',false,v=>{ langs=v?(typeof GAME_LANGS!=='undefined'&&GAME_LANGS.length?GAME_LANGS:UE_LANGS).slice():[written]; render(); }));
    const n=jobs.reduce((a,j)=>a+j.to.length,0);
    body.insertAdjacentHTML('beforeend','<p>'+jobs.length+' '+esc(T('Texte'))+' · '+n+' '+esc(T('Übersetzungen'))+'</p>');
    const ul=document.createElement('div'); ul.style.cssText='max-height:36vh;overflow:auto;border:1px solid var(--line);border-radius:6px;padding:6px';
    for(const j of jobs.slice(0,200)){ const e=document.createElement('div'); e.className='hint'; e.textContent=j.from.toUpperCase()+' → '+j.to.map(x=>x.toUpperCase()).join(', ')+' · '+(j.item.label?j.item.label+': ':'')+'„'+String(j.src).replace(/\n/g,' ').slice(0,90)+'“'; ul.appendChild(e); }
    if(jobs.length>200) ul.insertAdjacentHTML('beforeend','<div class="hint">… +'+(jobs.length-200)+'</div>');
    body.appendChild(ul);
    go.disabled=!svc||!jobs.length; };
  const go=btn('🌐 '+T('Übersetzen'),true,async()=>{
    const svc=cfg.dienst; if(!svc) return;
    if(svc==='deepl'&&!confirm(T('Diese Texte gehen jetzt über das Internet an DeepL')+': '+jobs.length+' '+T('Texte')+'. '+T('Weiter?'))) return;
    go.disabled=true; logEl.textContent=''; snapshot(); let ok=0, bad=0;
    for(const j of jobs){ for(const l of j.to){
      try{ const src=l===written||j.from!==written?j.src:j.item.acc.src(); const r=await ueOne(svc,src,j.from,l,j.item.ctx); ueApply(j.item.acc,l,r.text,written); ok++;
        if(r.fehlt.length) log('⚠ '+l.toUpperCase()+' '+j.item.label+': '+T('Begriffe fehlen')+': '+r.fehlt.join(', ')); }
      catch(err){ bad++; log('⛔ '+l.toUpperCase()+' '+(j.item.label||'')+': '+T(err.message||String(err))); } }
      if((ok+bad)%5===0) log('… '+ok+' ✓'); }
    log('✓ '+ok+' '+T('übersetzt – bitte prüfen')+(bad?' · ⛔ '+bad:'')); changed(); if(typeof trRefresh==='function'&&mode==='proj') try{ trRefresh(); }catch(e){} render(); go.disabled=true; });
  bt.appendChild(go); bt.appendChild(btn(T('Schließen'),false,()=>{ tlClose(); refreshAll(); }));
  render();
}
// the settings and the glossary in „👥 Helfer, Steckbriefe, Credits“
async function ueSettingsSection(body){
  const cfg=Object.assign({},await ueSettings());
  body.appendChild(tlLabel('Automatische Übersetzung'));
  if(!APP){ body.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Die automatische Übersetzung gibt es in der App (Silver Dawn Story Patch), nicht im Browser.'))+'</p>'); return; }
  const box=document.createElement('div'); body.appendChild(box);
  const save=async()=>{ try{ await ueSaveSettings(cfg); toast(T('Gespeichert')); }catch(e){ toast(String(e)); } };
  const draw=async()=>{ box.innerHTML='';
    const r=stRow('Dienst'); r.appendChild(stSelect([['',T('keiner')],['bergamot','Bergamot – offline (Mozilla)'],['ollama','Ollama – '+T('lokales Sprachmodell')],['lmstudio','LM Studio – '+T('lokales Sprachmodell')],['deepl','DeepL – online, '+T('eigener Schlüssel')]],cfg.dienst||'',async v=>{ cfg.dienst=v; await save(); draw(); })); box.appendChild(r);
    box.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Nichts wird übersetzt oder verschickt, bevor du die Texte gesehen und bestätigt hast. Spielcodes und die Namen aus dem Glossar werden geschützt.'))+'</p>');
    if(cfg.dienst==='bergamot'){ const st=document.createElement('div'); box.appendChild(st); st.textContent=T('Sprachmodelle werden gesucht …');
      try{ const j=await (await fetch('/api/sp/bergamot/status')).json(); st.innerHTML='';
        if(j.error) st.insertAdjacentHTML('beforeend','<p class="hint" style="color:var(--warn)">⛔ '+esc(T('Die Liste der Sprachmodelle ließ sich nicht laden'))+': '+esc(j.error)+'</p>');
        st.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Bergamot läuft hier im Programm, ohne Internet. Einmal herunterladen: der Übersetzer (etwa 5 MB) und je Sprachrichtung ein Modell. Andere Richtungen gehen über Englisch.'))+' '+esc(T('Lizenz: Bergamot MPL-2.0, Modelle von Mozilla (Firefox Translations).'))+'</p>');
        for(const p of j.pairs||[]){ const rr=stRow(''); rr.insertAdjacentHTML('beforeend',`<span style="flex:1">${esc((LANG_NAMES[p.from]||p.from)+' → '+(LANG_NAMES[p.to]||p.to))} · ${(p.size/1048576).toFixed(0)} MB</span>`);
          if(p.loaded) rr.insertAdjacentHTML('beforeend','<span class="hint">✓ '+esc(T('geladen'))+'</span>');
          else { const b=btn('⬇ '+T('Sprachmodell herunterladen')+' ('+(p.size/1048576).toFixed(0)+' MB)',false,async()=>{ b.disabled=true; b.textContent=T('Wird geladen …'); try{ await uePost('/api/sp/bergamot/laden',{From:p.from,To:p.to}); ueBm=null; draw(); }catch(err){ toast(String(err.message||err)); b.disabled=false; } }); rr.appendChild(b); }
          st.appendChild(rr); }
        const rf=stRow(''); rf.appendChild(btn('⟳ '+T('Liste neu laden'),false,async()=>{ await fetch('/api/sp/bergamot/status?neu=1'); draw(); })); st.appendChild(rf);
      }catch(err){ st.textContent='⛔ '+err; } }
    if(cfg.dienst==='ollama'||cfg.dienst==='lmstudio'){ const def=cfg.dienst==='lmstudio'?'http://127.0.0.1:1234':'http://127.0.0.1:11434';
      const r2=stRow('Adresse'); const i=document.createElement('input'); i.style.flex='1'; i.value=cfg.llmUrl||''; i.placeholder=def; i.onchange=async()=>{ cfg.llmUrl=i.value.trim(); await save(); }; r2.appendChild(i); box.appendChild(r2);
      const r3=stRow('Modell'); const sel=document.createElement('select'); sel.style.cssText='flex:1;min-width:0'; sel.innerHTML=cfg.modell?`<option>${esc(cfg.modell)}</option>`:''; r3.appendChild(sel);
      r3.appendChild(btn('🔎 '+T('Modelle suchen'),false,async()=>{ try{ const j=await (await fetch('/api/sp/llm/modelle?art='+cfg.dienst+'&url='+encodeURIComponent(cfg.llmUrl||''))).json(); if(j.error) throw new Error(j.error);
        sel.innerHTML=(j.modelle||[]).map(m=>`<option${m===cfg.modell?' selected':''}>${esc(m)}</option>`).join(''); if(!j.modelle.length) toast(T('Kein Modell gefunden')); else if(!cfg.modell){ cfg.modell=sel.value; await save(); } }catch(err){ toast(T('Nicht erreichbar')+': '+(err.message||err)); } }));
      sel.onchange=async()=>{ cfg.modell=sel.value; await save(); }; box.appendChild(r3);
      box.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Das Modell bekommt mit jedem Text die Begriffe aus dem Glossar, den Steckbrief des Sprechers und die Stilregeln.'))+'</p>'); }
    if(cfg.dienst==='deepl'){ const r4=stRow('Schlüssel'); const i=document.createElement('input'); i.type='password'; i.style.flex='1'; i.placeholder=cfg.deeplKey?T('gespeichert'):'xxxxxxxx-…:fx'; i.autocomplete='off';
      i.onchange=async()=>{ cfg.deeplKey=i.value.trim()||'•'; await save(); i.value=''; draw(); }; r4.appendChild(i); box.appendChild(r4);
      box.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('DeepL ist ein Dienst im Internet: die Texte gehen an DeepL. Der Schlüssel bleibt in den Einstellungen dieses Programms.'))+'</p>'); } };
  draw();
}
function ueGlossarSection(body){
  body.appendChild(tlLabel('Glossar'));
  body.insertAdjacentHTML('beforeend','<p class="hint">'+esc(T('Eigene Namen und Begriffe der Story in jeder Sprache. Die automatische Übersetzung nimmt sie (und die Namen des Spiels aus deiner ROM) genau so. Pakete nehmen die Einträge mit, die ihre Texte nutzen.'))+'</p>');
  const g=P.glossar=P.glossar||[];
  const tb=document.createElement('div'); body.appendChild(tb);
  const draw=()=>{ tb.innerHTML='';
    g.forEach((e,i)=>{ const r=stRow(''); r.style.flexWrap='nowrap';
      for(const l of UE_LANGS){ const inp=document.createElement('input'); inp.style.cssText='flex:1;min-width:0'; inp.value=e[l]||''; inp.placeholder=l.toUpperCase(); inp.onchange=()=>{ snapshot(); if(inp.value.trim()) e[l]=inp.value.trim(); else delete e[l]; changed(); }; r.appendChild(inp); }
      const x=btn('✕',false,()=>{ snapshot(); g.splice(i,1); changed(); draw(); },T('Entfernen')); x.style.flex='none'; r.appendChild(x); tb.appendChild(r); });
    const r=stRow(''); r.appendChild(btn('+ '+T('Begriff'),false,()=>{ snapshot(); g.push({id:tlRand('g')}); changed(); draw(); }));
    if(APP) r.appendChild(btn('📖 '+T('Namen des Spiels ansehen'),false,async()=>{ await ueLoadGlossRom(); toast(UE_GLOSS_ROM.length+' '+T('Namen aus der ROM im Glossar')); }));
    tb.appendChild(r); };
  draw();
}
// Projekt → Übersetzungen: a button per text and one for everything missing
function ueEntryButton(h,e,a){ if(!a||!a.obj) return; const b=document.createElement('button'); b.className='plink'; b.style.marginLeft='8px'; b.textContent='🌐'; b.title=T('Diesen Text automatisch übersetzen');
  b.onclick=()=>ueDlg([{acc:a,label:LANG==='de'?e.where:e.whereEn,ctx:{stil:P.stilregeln||''}}],'Text automatisch übersetzen'); h.appendChild(b); }
function ueAllMissing(){ if(!trData) return; const items=[]; for(const e of trData.entries){ if(e.fixed) continue; const a=trAcc(e.id); if(a&&a.obj) items.push({acc:a,label:LANG==='de'?e.where:e.whereEn,ctx:{stil:P.stilregeln||''}}); }
  ueDlg(items,'Fehlende Übersetzungen automatisch'); }
function ueInit(){ const imp=document.getElementById('trImp'); if(imp&&!document.getElementById('ueAll')){ const b=document.createElement('button'); b.id='ueAll'; b.textContent='🌐 '+'Fehlende automatisch übersetzen'; b.onclick=ueAllMissing; imp.parentNode.insertBefore(b,imp); } }
if(typeof module!=='undefined') module.exports={ueSlot,ueSlots,ueJobs,ueApply,ueProtect,ueRestore,ueTerms,ueWrap,ueWidth,ueAcc,ueHash,ueGlossUsed,ueGlossMerge,uePrompt,ueUnmark,ueIsAuto,ueWalk};
