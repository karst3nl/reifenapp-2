'use strict';
(()=>{
 const $=id=>document.getElementById(id),dialog=$('warnings-dialog'),button=$('warnings-button');
  let scope='active',badgeRequest,listRequest,badgeGeneration=0,listGeneration=0,cursor='',loaded=0,axlesLoaded=0;
  async function fetchWarnings(scope,signal,moreCursor='',summary=false){
   const params=new URLSearchParams({scope});if(moreCursor)params.set('cursor',moreCursor);if(summary)params.set('summary','1');
   const response=await fetch('/api/warnings?'+params,{cache:'no-store',signal});
  if(!response.ok)throw Error('Reifenwarnungen konnten nicht geladen werden. Bitte erneut versuchen.');
  return response.json();
 }
 function setBadge(data){$('warnings-count').textContent=data.count;button.classList.remove('is-error');button.setAttribute('aria-label',`Reifenwarnungen: ${data.count} aktuell eingelagerte Radsätze. Übersicht öffnen.`);button.title='Aktuell eingelagerte Radsätze mit niedriger Profiltiefe';}
 async function refreshBadge(){
  const generation=++badgeGeneration;badgeRequest?.abort();badgeRequest=new AbortController();
   try{const data=await fetchWarnings('active',badgeRequest.signal,'',true);if(generation===badgeGeneration)setBadge(data)}
  catch(error){if(error.name==='AbortError'||generation!==badgeGeneration)return;$('warnings-count').textContent='?';button.classList.add('is-error');button.setAttribute('aria-label','Reifenwarnungen derzeit nicht abrufbar. Übersicht öffnen und erneut versuchen.');button.title='Warnungszähler derzeit nicht verfügbar';}
 }
  async function loadWarnings(append=false){
   const generation=++listGeneration;listRequest?.abort();listRequest=new AbortController();
   if(!append){cursor='';loaded=0;axlesLoaded=0;$('warnings-list').replaceChildren();$('warnings-status').textContent='Warnungen werden geladen …';}
   $('warnings-list').setAttribute('aria-busy','true');$('warnings-status').classList.remove('is-error');$('warnings-more').disabled=true;
   if(append)$('warnings-more').textContent='Wird geladen …';
   $('warnings-active').setAttribute('aria-pressed',String(scope==='active'));$('warnings-all').setAttribute('aria-pressed',String(scope==='all'));
   try{
    const data=await fetchWarnings(scope,listRequest.signal,append?cursor:'');if(generation!==listGeneration||!dialog.open)return;
    for(const item of data.items)$('warnings-list').append(searchCard(item));
    loaded+=data.items.length;axlesLoaded+=data.axle_count;cursor=data.next_cursor||'';
    $('warnings-more').hidden=!data.has_more;$('warnings-more').textContent='Mehr anzeigen';
    $('warnings-status').textContent=loaded?`${loaded} Warnungen geladen · ${axlesLoaded} betroffene Achsen${data.has_more?' · weitere verfügbar':''}`:(scope==='active'?'Keine Verschleißwarnungen für aktuell eingelagerte Radsätze.':'Keine gespeicherten Vorgänge mit Verschleißwarnung.');
   }catch(error){if(error.name==='AbortError'||generation!==listGeneration)return;$('warnings-status').textContent=append?'Weitere Warnungen konnten nicht geladen werden.':error.message;$('warnings-status').classList.add('is-error');}
   finally{if(generation===listGeneration){$('warnings-list').setAttribute('aria-busy','false');$('warnings-more').disabled=false;if($('warnings-more').textContent==='Wird geladen …')$('warnings-more').textContent='Mehr anzeigen';}}
 }
 button.addEventListener('click',()=>{scope='active';dialog.showModal();dialog.scrollTop=0;loadWarnings();refreshBadge();});
 $('warnings-close').addEventListener('click',()=>dialog.close());
 dialog.addEventListener('close',()=>{listGeneration++;listRequest?.abort();afterDialogFade(dialog,()=>{$('warnings-list').replaceChildren();$('warnings-list').setAttribute('aria-busy','false');});});
  for(const [id,value] of [['warnings-active','active'],['warnings-all','all']])$(id).addEventListener('click',()=>{scope=value;loadWarnings();});
  $('warnings-more').addEventListener('click',()=>loadWarnings(true));
 $('warnings-reload').addEventListener('click',()=>{loadWarnings();refreshBadge();});
 function refresh(){refreshBadge();if(dialog.open)loadWarnings();}
 window.addEventListener('workshop-data-changed',refresh);
 window.addEventListener('focus',()=>{if(!document.hidden)refresh();});
 document.addEventListener('visibilitychange',()=>{if(!document.hidden)refresh();});
 setInterval(()=>{if(!document.hidden)refreshBadge();},60000);
 refreshBadge();
})();
