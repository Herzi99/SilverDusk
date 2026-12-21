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
  const h=document.querySelector('#top h1');
  if(h){ const tag=document.getElementById('previewTag'); h.innerHTML='<span class="logo">✦</span>Silver Dawn Story Patch '; if(tag) h.appendChild(tag); h.title='Silver Dawn Story Patch: der Story-Baukasten für Silver Dawn'; }
  const h2=document.querySelector('#startDlg h2'); if(h2) h2.innerHTML='Silver Dawn Story Patch <span class="beta preview">Beta</span>';
  const st=document.getElementById('startText');
  // its own introduction above the ROM text (which the app changes while it reads the ROM)
  if(st&&!document.getElementById('spIntro')) st.insertAdjacentHTML('beforebegin','<p id="spIntro">'+esc(('Baue die Story deiner Mod: Szenen mit Kamerafahrten, Personen und Dialogen, Missionen und Auslöser, und teile einzelne Szenen mit Helfern. Die Bilder der Orte und Figuren kommen aus deinem eigenen Spiel: wähle dazu die unveränderte ROM von Golden Sun: Dark Dawn (Europa oder USA/Australien). Sie bleibt auf deinem Rechner.'))+'</p>');
  document.title=T('Silver Dawn Story Patch (Beta)');
  // open on the Story tab, also once the game's data is there
  const ready=gameDataReady; gameDataReady=function(d){ ready(d); setMode('story'); };
  try{ setMode('story'); }catch(e){}
  if(APP) fetch('/api/sp/projekt').then(r=>r.json()).then(j=>{
    if(j&&j.projekt&&j.projekt.staedte){ P=migrateProject(j.projekt); try{ localStorage.setItem(PROJ_KEY,JSON.stringify(P)); }catch(e){} storyIdx=0; try{ refreshAll(); }catch(e){} } }).catch(()=>{}).finally(()=>{ spLoaded=true; });
}
