// ---------- names: Dark Dawn's places and the game's music ----------
// The place names come from the ROM when the page starts (namen.go: the
// game's own list of place names and floor words, with a short table for
// the parts it has no name for); the internal map folder and area number
// are only a hint (tooltip, search). Music names come with the piece list.
let GEBIETE={}, GEB_BY_MAP={};
function namenInit(d){ GEBIETE={}; GEB_BY_MAP={}; for(const g of d.gebiete||[]){ GEBIETE[g.area]=g; if(!GEB_BY_MAP[g.map]) GEB_BY_MAP[g.map]=g; } }
function nmL(o){ return o?(o[LANG]||o.en||o.de||''):''; }
function areaOrt(area){ const g=GEBIETE[area]; return g?nmL(g.ort):T('Gebiet')+' '+area; }
function areaTeil(area){ const g=GEBIETE[area]; return g?nmL(g.teil):''; }
function areaLabel(area){ const o=areaOrt(area), t=areaTeil(area); return t?o+' – '+t:o; }
function areaHint(area){ const g=GEBIETE[area]; return (g?g.map+' · ':'')+T('Gebiet')+' '+area; }
function ddLabel(o){ return areaLabel(o.area); }
function ddOrtName(o){ return areaOrt(o.area); }
// a map folder's place (music: where it plays; the catalogue: where a thing comes from)
function folderOrt(folder){ const g=GEB_BY_MAP[folder]; return g?nmL(g.ort):''; }
// the Dark Dawn places of a list as choices: in story order, grouped by
// place; the same name twice gets its area number
function ddChoices(list){
  const out=list.map(o=>{ const g=GEBIETE[o.area]; return {v:'dd:'+o.area,area:o.area,t:areaLabel(o.area),ort:g?areaOrt(o.area):T('Weitere Gebiete'),teil:areaTeil(o.area),hint:areaHint(o.area),ord:g?g.ord:1e6,key:g?g.key:'?'}; });
  out.sort((a,b)=>a.ord-b.ord||a.key.localeCompare(b.key)||a.area-b.area);
  const n={}; for(const x of out) n[x.t]=(n[x.t]||0)+1;
  for(const x of out) if(n[x.t]>1) x.t+=' ('+T('Gebiet')+' '+x.area+')';
  return out;
}
// <optgroup>s of the choices; mark(x) adds text behind a choice
function ddOptionsHTML(ch,mark,pre){
  let h='', cur=null;
  for(const x of ch){ const grp=x.ord+'|'+x.ort; if(grp!==cur){ if(cur!==null) h+='</optgroup>'; h+=`<optgroup label="${esc((pre||'')+x.ort)}">`; cur=grp; }
    h+=`<option value="${esc(x.v)}" title="${esc(x.hint)}">${esc(x.t)}${mark?mark(x):''}</option>`; }
  return h+(cur!==null?'</optgroup>':'');
}
// the other areas of the same place (floors, rooms, sections) for switching
function ddSiblings(area){ const g=GEBIETE[area]; if(!g) return []; return ddChoices(DDORTE.filter(o=>GEBIETE[o.area]&&GEBIETE[o.area].key===g.key)); }
function ddLevelSelect(area){
  const ch=ddSiblings(area); if(ch.length<2) return null;
  const n={}; for(const x of ch) n[x.teil]=(n[x.teil]||0)+1;
  const s=document.createElement('select'); s.style.cssText='flex:1;min-width:0';
  s.innerHTML=ch.map(x=>`<option value="${esc(x.v)}" title="${esc(x.hint)}">${esc((x.teil||T('Hauptkarte'))+(n[x.teil]>1?' ('+T('Gebiet')+' '+x.area+')':''))}</option>`).join('');
  s.value='dd:'+area; s.onchange=()=>openDD(s.value); return s;
}
// a search box over a long <select>: hides what does not match (text and
// tooltip, so the map folder and area number are found too)
// below: the box goes in a row of its own under the select's row (rows
// with buttons beside the select)
function selFilter(sel,below){
  const w=document.createElement('div'); w.className='selfilter'; w.style.cssText='flex:1;min-width:0;display:flex;flex-direction:column;gap:3px';
  const i=document.createElement('input'); i.type='search'; i.placeholder='🔍 '+T('Suchen …'); i.style.cssText='width:100%;box-sizing:border-box;font-size:12.5px;padding:3px 7px';
  i.oninput=()=>{ const q=i.value.trim().toLowerCase(); let first=null;
    for(const o of sel.querySelectorAll('option')){ const hit=!q||(o.textContent+' '+(o.title||'')+' '+(o.parentNode.label||'')).toLowerCase().includes(q); o.hidden=!hit&&o.value!==sel.value; if(hit&&!first&&o.value!=='') first=o; }
    for(const g of sel.querySelectorAll('optgroup')) g.hidden=![...g.children].some(o=>!o.hidden);
    i.title=first?first.textContent:''; };
  i.onkeydown=e=>{ if(e.key==='Enter'){ const o=[...sel.querySelectorAll('option')].find(o=>!o.hidden&&o.value!==''&&o.value!==sel.value); if(o){ sel.value=o.value; sel.dispatchEvent(new Event('change')); } } };
  if(below){ const row=sel.closest('.row')||sel.parentNode; const r=document.createElement('div'); r.className='row selfilter-row'; r.innerHTML='<label></label>'; r.appendChild(i); i.style.flex='1'; i.style.width='auto';
    if(row&&row.parentNode) row.parentNode.insertBefore(r,row.nextSibling); else if(row) row.after(r); return r; }
  if(sel.parentNode) sel.parentNode.insertBefore(w,sel);
  sel.style.width='100%'; w.appendChild(i); w.appendChild(sel); return w;
}
// music: the piece in words, its group, the sound archive's name as hint
const MUS_GROUPS=[['stadt','Städte und Dörfer'],['dungeon','Höhlen, Ruinen und Wälder'],['kampf','Kämpfe'],['story','Stimmungen und Ereignisse'],['welt','Weltkarte, Titel und Vorspann'],['jingle','Kurze Melodien'],['andere','Andere']];
function musName(m){ if(!m) return ''; const n=LANG==='de'?m.de:m.en; return n||(LANG==='de'?'Stück ':'Piece ')+m.nr; }
function musLabel(m){ return musName(m); }
function musHint(m){ return m?(m.name||'')+' · #'+m.nr:''; }
function musSearchText(m){ return (musName(m)+' '+(m.name||'')+' #'+m.nr+' '+musPlaces(m).join(' ')).toLowerCase(); }
function musOptionsHTML(ml){
  let h=''; for(const [g,gn] of MUS_GROUPS){ const ms=ml.filter(m=>(m.gruppe||'andere')===g); if(!ms.length) continue;
    h+=`<optgroup label="${esc(T(gn))}">`+ms.map(m=>`<option value="${m.nr}" title="${esc(musHint(m))}">${esc(musName(m))}</option>`).join('')+'</optgroup>'; }
  return h;
}
