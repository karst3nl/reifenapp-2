// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(()=>{
 const $=id=>document.getElementById(id),dialog=$('season-unknown-dialog');
 const reasonLabels={
  reifenart_fehlt:'Reifenart fehlt oder ist unbekannt',
  csv_bestand_ohne_app_radwechsel:'CSV-Bestand ohne Radwechsel in der App',
  altbestand_ohne_radwechsel:'Altbestand ohne erfassten Radwechsel',
  kein_radwechsel_in_saison:'Kein Radwechsel in dieser Saison'
 };
 const operationLabels={storage:'Neueinlagerung',wheel_change:'Radwechsel',reservation:'Reservierung',release:'Auslagerung',relocation:'Umlagerung'};
 let generation=0,unknownRequest,unknownGeneration=0,unknownCount=0,cursor='',loaded=0,hasMore=false;
 function openUnknown(){dialog.showModal();dialog.scrollTop=0;loadUnknown(false);}
 function updateUnknownStatus(){
  if(!dialog.open)return;
  const base=unknownCount===1?'1 unklarer Bestand in dieser Saison.':unknownCount?unknownCount+' unklare Bestände in dieser Saison.':'Keine unklaren Bestände in dieser Saison.';
  const pages=loaded?' '+loaded+' angezeigt'+(hasMore?' · weitere verfügbar':'')+'.':'';
  $('season-unknown-status').textContent=base+pages;
 }
 function unknownCard(item){
  const card=document.createElement('article');card.className='result season-unknown-item';
  const info=document.createElement('div');info.className='result-info';
  const title=document.createElement('strong');
  if(item.place){const place=document.createElement('span');place.className='place-badge';place.textContent=item.place;title.append(place,document.createTextNode(' · '));}
  const identity=[item.name||'Ohne Kundenzuordnung',item.plate,item.car].filter(Boolean);
  title.append(document.createTextNode(identity.join(' · ')||'Ohne Fahrzeugangaben'));
  const date=new Date(item.date),stamp=Number.isNaN(date.getTime())?'Zeitpunkt unbekannt':date.toLocaleString('de-DE');
  const source=item.source==='csv'?'CSV-Import':item.source==='legacy'?'Altbestand':'App';
  const meta=document.createElement('small');
  meta.textContent=[operationLabels[item.operation]||'Vorgang',item.tire_type||'Reifenart unbekannt',stamp,source].join(' · ');
  const reason=document.createElement('p');reason.className='result-warning season-unknown-reason';
  reason.textContent='Unklar: '+(reasonLabels[item.reason]||'Zuordnung nicht möglich')+'.';
  info.append(title,meta,reason);card.append(info);return card;
 }
 async function loadUnknown(append=false){
  unknownRequest?.abort();unknownRequest=new AbortController();const id=++unknownGeneration;
  if(!append){cursor='';loaded=0;hasMore=false;unknownCount=0;$('season-unknown-list').replaceChildren();}
  $('season-unknown-list').setAttribute('aria-busy','true');$('season-unknown-status').classList.remove('is-error');$('season-unknown-more').disabled=true;
  try{
   const params=new URLSearchParams();if(append&&cursor)params.set('cursor',cursor);
   const query=params.toString(),response=await fetch('/api/season/unknown'+(query?'?'+query:''),{cache:'no-store',signal:unknownRequest.signal});
   if(!response.ok)throw Error('Unklare Saisonbestände konnten nicht geladen werden. Bitte erneut versuchen.');
   const data=await response.json();if(id!==unknownGeneration||!dialog.open)return;
   unknownCount=Number(data.count)||0;
   for(const item of data.items||[])$('season-unknown-list').append(unknownCard(item));
   loaded+=(data.items||[]).length;cursor=data.next_cursor||'';hasMore=Boolean(data.has_more);
   $('season-unknown-more').hidden=!hasMore;$('season-unknown-more').textContent='Mehr anzeigen';updateUnknownStatus();
  }catch(error){if(error.name==='AbortError'||id!==unknownGeneration)return;$('season-unknown-status').textContent=append?'Weitere unklare Bestände konnten nicht geladen werden.':error.message;$('season-unknown-status').classList.add('is-error');if(append&&cursor){$('season-unknown-more').hidden=false;$('season-unknown-more').textContent='Erneut versuchen';}else{$('season-unknown-more').hidden=true;}}
  finally{if(id===unknownGeneration){$('season-unknown-list').setAttribute('aria-busy','false');$('season-unknown-more').disabled=false;}}
 }
 async function refresh(){
  const id=++generation;
  try{
   const data=(await window.workshopDashboard()).season;if(!data)throw Error();
   if(id!==generation)return;
   $('season-label').textContent=data.season.label;
   if(data.season.active===false){
    $('season-count').textContent='Kein aktiver Zeitraum';
    const progress=$('season-progress');if(progress){progress.hidden=true;progress.max=1;progress.value=0;progress.removeAttribute('aria-valuetext');}
    $('season-details').textContent='Bitte im Adminbereich unter Saison einen Zeitraum eintragen.';
    $('season-status').classList.remove('is-error');
    $('season-status').title=data.season.label+': Der konfigurierte Saisonbereich enthält das heutige Datum nicht.';$('season-status').setAttribute('aria-label','Kein aktiver Saisonbereich. Bitte im Adminbereich unter Saison einen Zeitraum eintragen.');
    return;
   }
   $('season-count').textContent=data.completed+' / '+data.total+' gewechselt';
   const details=[data.open+' offen'];
   if(data.unknown)details.push(data.unknown+' unklar');
   if(data.all_season)details.push(data.all_season+' Ganzjahr');
   const progress=$('season-progress');
   if(progress){
    const total=Number(data.total)||0,completed=Number(data.completed)||0;
    progress.hidden=total<=0;
    progress.max=total>0?total:1;
    progress.value=Math.max(0,Math.min(total,completed));
    progress.setAttribute('aria-valuetext',completed+' von '+total+' gewechselt');
   }
   const container=$('season-details');container.replaceChildren(document.createTextNode(data.open+' offen'));
   if(data.unknown){
    container.append(document.createTextNode(' · '));
    const link=document.createElement('button');link.type='button';link.className='season-unknown-link';
    link.textContent=data.unknown+' unklar';link.title='Unklare Bestände anzeigen';link.setAttribute('aria-haspopup','dialog');link.setAttribute('aria-controls','season-unknown-dialog');
    link.addEventListener('click',openUnknown);container.append(link);
   }
   if(data.all_season)container.append(document.createTextNode(' · '+data.all_season+' Ganzjahr'));
   $('season-status').classList.remove('is-error');
   let explanation='Aktueller Lagerbestand. Als gewechselt zählen Radwechsel dieser Saison mit eingelagerten '+data.season.stored_type+'reifen. '+data.open+' Radsätze mit '+data.season.mounted_type+'reifen sind noch eingelagert. '+data.unknown+' unklare Bestände und '+data.all_season+' Ganzjahressätze sind nicht im Nenner enthalten.';
   if(data.csv_completed)explanation+=' Davon stammen '+data.csv_completed+' Radwechsel aus dem CSV-Import.';
   $('season-status').title=explanation;$('season-status').setAttribute('aria-label',data.season.label+': '+data.completed+' von '+data.total+' gewechselt. '+details.join(', ')+'. '+explanation);
  }catch(error){if(error.name==='AbortError'||id!==generation)return;$('season-label').textContent='Saisonstand';$('season-count').textContent='Nicht verfügbar';$('season-details').textContent='Wird erneut geladen';const progress=$('season-progress');if(progress){progress.hidden=true;progress.max=1;progress.value=0;progress.removeAttribute('aria-valuetext');}$('season-status').classList.add('is-error');$('season-status').title='Saisonstand konnte nicht geladen werden. Bitte Verbindung prüfen oder Seite neu laden.';$('season-status').setAttribute('aria-label','Saisonstand derzeit nicht verfügbar.');}
 }
 $('season-unknown-close').addEventListener('click',()=>dialog.close());
 dialog.addEventListener('close',()=>{unknownGeneration++;unknownRequest?.abort();afterDialogFade(dialog,()=>{$('season-unknown-list').replaceChildren();$('season-unknown-more').hidden=true;$('season-unknown-status').textContent='';$('season-unknown-status').classList.remove('is-error');});});
 $('season-unknown-more').addEventListener('click',()=>loadUnknown(true));
 window.addEventListener('workshop-data-changed',refresh);
 window.addEventListener('focus',()=>{if(!document.hidden)refresh()});
 document.addEventListener('visibilitychange',()=>{if(!document.hidden)refresh()});
 setInterval(()=>{if(!document.hidden)refresh()},300000);refresh();
 const params=new URLSearchParams(window.location.search);
 if(params.get('season')==='unknown'){
  params.delete('season');
  try{window.history.replaceState(null,'',window.location.pathname+(params.toString()?'?'+params:'')+window.location.hash);}catch{}
  requestAnimationFrame(openUnknown);
 }
})();
