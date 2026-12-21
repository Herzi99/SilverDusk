// ---------- Silver Dawn Story Patch (storypatch.go) ----------
// The same builder under its own name: the header, the window title and the
// start page say „Silver Dawn Story Patch“, it opens on the Story tab, and in
// the app the open project is kept in the program's own folder
// (/api/sp/projekt), since the page has a new address at every start.
let spSaveBusy=false, spSaveAgain=false, spLoaded=false;
// (nothing is written before the saved project is read: it would overwrite it)
function spSave(){ if(!spLoaded) return; if(spSaveBusy){ spSaveAgain=true; return; } spSaveBusy=true;
  fetch('/api/sp/projekt',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(P)}).catch(()=>{})
    .finally(()=>{ spSaveBusy=false; if(spSaveAgain){ spSaveAgain=false; spSave(); } }); }
function storyPatchInit(){
  document.documentElement.classList.add('storypatch');
  // its own icon: a gold star on a dark round tile (tools/icon/storypatch_icon.py)
  { const svg='<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><circle cx="32" cy="32" r="29" fill="#2b1d12" stroke="#d6a848" stroke-width="3"/><path d="M32 9 L36 28 L55 32 L36 36 L32 55 L28 36 L9 32 L28 28 Z" fill="#f6ce6e"/><circle cx="32" cy="32" r="3" fill="#fff0c8"/></svg>';
    let l=document.querySelector('link[rel~="icon"]'); if(!l){ l=document.createElement('link'); l.rel='icon'; document.head.appendChild(l); } l.href='data:image/svg+xml,'+encodeURIComponent(svg); }
  const h=document.querySelector('#top h1');
  if(h){ const tag=document.getElementById('previewTag'); h.innerHTML='<span class="logo">✦</span>Silver Dawn Story Patch '; if(tag) h.appendChild(tag); h.title='Silver Dawn Story Patch: der Story-Baukasten für Silver Dawn'; }
  const h2=document.querySelector('#startDlg h2'); if(h2) h2.innerHTML='Silver Dawn Story Patch <span class="beta preview">Beta</span>';
  const st=document.getElementById('startText');
  // its own introduction above the ROM text (which the app changes while it reads the ROM)
  if(st&&!document.getElementById('spIntro')) st.insertAdjacentHTML('beforebegin','<p id="spIntro">'+esc(('Baue die Story deiner Mod: Szenen mit Kamerafahrten, Personen und Dialogen, Missionen und Auslöser, und teile einzelne Szenen mit Helfern. Die Bilder der Orte und Figuren kommen aus deinem eigenen Spiel: wähle dazu die unveränderte ROM von Golden Sun: Dark Dawn (Europa oder USA/Australien). Sie bleibt auf deinem Rechner.'))+'</p>');
  document.title=T('Silver Dawn Story Patch (Beta)');
  // five interface languages: the language buttons of the start page and the menu
  for(const box of document.querySelectorAll('.startLang')) for(const [l,n] of [['fr','Français'],['it','Italiano'],['es','Español']]){
    if(box.querySelector('button[data-l="'+l+'"]')) continue; const b=document.createElement('button'); b.dataset.l=l; b.textContent=n; b.translate=false; b.onclick=()=>pickLang(l); box.appendChild(b); }
  pickLang(LANG,true);
  // open on the Story tab, also once the game's data is there
  const ready=gameDataReady; gameDataReady=function(d){ ready(d); setMode('story'); };
  try{ setMode('story'); }catch(e){}
  if(APP) fetch('/api/sp/projekt').then(r=>r.json()).then(j=>{
    if(j&&j.projekt&&j.projekt.staedte){ P=migrateProject(j.projekt); try{ localStorage.setItem(PROJ_KEY,JSON.stringify(P)); }catch(e){} storyIdx=0; try{ refreshAll(); }catch(e){} } }).catch(()=>{}).finally(()=>{ spLoaded=true; });
}
