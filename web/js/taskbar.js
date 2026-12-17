// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(()=>{
 const host=document.getElementById('app-taskbar');
 if(!host||host.dataset.taskbarReady==='true')return;
 host.dataset.taskbarReady='true';

  const isStartPage=Boolean(document.getElementById('capacity-dialog'));
  const dialogAttributes=isStartPage?' aria-haspopup="dialog" aria-controls="capacity-dialog"':'';
  const homeCurrent=isStartPage?' aria-current="page"':'';
  const notificationCenter=`
   <button id="notification-center-toggle" class="system-status-toggle" type="button" aria-controls="print-alerts" aria-expanded="false" aria-label="Benachrichtigungscenter öffnen" title="Benachrichtigungscenter öffnen">
    <span class="system-status-toggle-handle" aria-hidden="true"></span>
   </button>
   <section id="print-alerts" class="notification-center" aria-labelledby="print-alerts-title" data-state="loading" hidden>
    <header class="notification-center-head"><h2 id="print-alerts-title">Benachrichtigungscenter</h2><p id="notification-center-summary" role="status" aria-live="polite">Druckstatus wird geladen …</p></header>
    <div class="notification-center-grid">
     <section class="notification-center-block" aria-labelledby="notification-label-title">
      <h3 id="notification-label-title">Etikettendruck</h3>
      <dl class="notification-center-counts">
       <div><dt>Wartend</dt><dd id="notification-label-pending">–</dd></div>
       <div><dt>In Bearbeitung</dt><dd id="notification-label-processing">–</dd></div>
       <div><dt>Fehler</dt><dd id="notification-label-failed">–</dd></div>
       <div><dt>Unklar</dt><dd id="notification-label-uncertain">–</dd></div>
      </dl>
      <p id="notification-label-printer" class="notification-printer">Druckerstatus wird geladen …</p>
      <ul id="notification-label-alerts" class="notification-alert-list"></ul>
     </section>
     <section class="notification-center-block" aria-labelledby="notification-document-title">
      <h3 id="notification-document-title">Belegdruck</h3>
      <dl class="notification-center-counts">
       <div><dt>Wartend</dt><dd id="notification-document-pending">–</dd></div>
       <div><dt>In Bearbeitung</dt><dd id="notification-document-processing">–</dd></div>
       <div><dt>Fehler</dt><dd id="notification-document-failed">–</dd></div>
       <div><dt>Unklar</dt><dd id="notification-document-uncertain">–</dd></div>
      </dl>
      <p id="notification-document-printer" class="notification-printer">Druckerstatus wird geladen …</p>
      <ul id="notification-document-alerts" class="notification-alert-list"></ul>
     </section>
     <section id="notification-system-block" class="notification-center-block notification-system-block" aria-labelledby="notification-system-title" hidden>
      <h3 id="notification-system-title">Systemhinweise</h3>
      <ul id="notification-system-alerts" class="notification-alert-list"></ul>
     </section>
    </div>
    <p class="notification-center-note">App-Warteschlange; „An CUPS übergeben“ bestätigt nicht den physischen Ausdruck.</p>
   </section>`;

 host.setAttribute('role','banner');
 if(!host.querySelector('.taskbar-main'))host.innerHTML=`
 <div class="taskbar-main">
  <div class="taskbar-left">
   <section id="capacity-status" class="taskbar-inventory" aria-label="Lagerdaten" aria-live="polite">
    <div class="taskbar-inventory-item"><span>Gesamt</span><strong id="capacity-total">…</strong></div>
    <div class="taskbar-inventory-item"><span>Belegt</span><strong id="capacity-occupied">…</strong></div>
    <button type="button" id="capacity-free-button" class="taskbar-inventory-item taskbar-inventory-button" title="Freie Lagerplätze anzeigen"${dialogAttributes}><span>Frei</span><strong id="capacity-free">…</strong></button>
    <button type="button" id="capacity-reserved-button" class="taskbar-inventory-item taskbar-inventory-button" title="Reservierte Lagerplätze anzeigen"${dialogAttributes}><span>Reserviert</span><strong id="capacity-reserved">…</strong></button>
   </section>
   <section id="season-status" class="season-status taskbar-season" aria-label="Saisonfortschritt" aria-live="polite">
    <span id="season-label">Saison wird geladen …</span><strong id="season-count">…</strong>
    <progress id="season-progress" class="season-progress taskbar-season-progress" max="1" value="0" aria-label="Saisonfortschritt" hidden></progress>
    <small id="season-details">Aktueller Lagerbestand</small>
   </section>
  </div>
  <div class="taskbar-center">
   <a class="taskbar-home" href="/" aria-label="Zur Startseite"${homeCurrent}>
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m3 10.5 9-7 9 7"/><path d="M5 9.5V21h14V9.5"/><path d="M9.5 21v-6h5v6"/></svg>
    <span class="taskbar-home-label">Startseite</span>
   </a>
  </div>
  <div class="taskbar-right">
   <div class="header-warning-stack taskbar-warning-stack"><button id="inactivity-button" class="warnings-button inactivity-button warnings-button-labeled" type="button" title="Ohne Bewegung" aria-haspopup="dialog" aria-controls="inactivity-dialog" aria-label="Lager ohne Bewegung laden"><span class="warnings-icon" aria-hidden="true">◷</span><span class="warnings-label">Ohne Bewegung</span><span id="inactivity-count" class="warnings-count">…</span></button><button id="warnings-button" class="warnings-button warnings-button-labeled" type="button" title="Reifenwarnungen" aria-haspopup="dialog" aria-controls="warnings-dialog" aria-label="Reifenwarnungen laden"><span class="warnings-icon" aria-hidden="true">⚠</span><span class="warnings-label">Reifenwarnungen</span><span id="warnings-count" class="warnings-count">…</span></button></div>
    <div class="system-status-wrap has-notification-toggle">
     <a id="system-status" class="system-status" href="/admin.html" aria-label="Systemstatus – Administration öffnen" aria-describedby="system-status-hint" data-state="loading">
      <span class="system-status-head"><span class="system-status-title">System</span><span id="system-status-state" class="system-status-state">Lädt …</span></span>
      <dl class="system-status-metrics">
       <div><dt>Uptime</dt><dd id="system-status-uptime">…</dd></div>
       <div><dt>RAM</dt><dd id="system-status-ram">…</dd></div>
       <div><dt>CPU</dt><dd id="system-status-cpu">…</dd></div>
       <div><dt>Drucker</dt><dd id="system-status-printers">…</dd></div>
      </dl>
      <span id="system-status-hint" class="visually-hidden">Systemstatus wird geladen.</span>
     </a>${notificationCenter}
    </div>
  </div>
 </div>`;

 document.body.classList.add('has-taskbar');

 if(isStartPage)return;

 function $(id){return document.getElementById(id);}
 const total=$('capacity-total'),occupied=$('capacity-occupied'),free=$('capacity-free'),reserved=$('capacity-reserved');
 const freeButton=$('capacity-free-button'),reservedButton=$('capacity-reserved-button');
 const inactivityButton=$('inactivity-button'),warningsButton=$('warnings-button');
 const seed=document.getElementById('taskbar-dashboard');
 let generation=0,seeded=false;
 if(seed?.dataset.json){try{const data=JSON.parse(seed.dataset.json);seeded=Boolean(data.capacity&&data.season&&data.warnings&&data.inactivity);}catch{}}

 function setSeason(progress){
  const label=$('season-label'),count=$('season-count'),bar=$('season-progress'),details=$('season-details');
  if(!label||!count||!bar||!details)return;
  const season=progress?.season||null;
  if(!season){
   label.textContent='Saisonstand';
   count.textContent='Nicht verfügbar';
   details.textContent='Wird erneut geladen';
   bar.hidden=true;bar.max=1;bar.value=0;
   return;
  }
  label.textContent=season.label||'Saisonstand';
  if(season.active===false){
   count.textContent='Kein aktiver Zeitraum';
   details.textContent='Bitte im Adminbereich unter Saison einen Zeitraum eintragen.';
   bar.hidden=true;bar.max=1;bar.value=0;
   return;
  }
  const totalCount=Number(progress.total)||0,completed=Number(progress.completed)||0;
  count.textContent=completed+' / '+totalCount+' gewechselt';
  bar.hidden=totalCount<=0;bar.max=totalCount>0?totalCount:1;bar.value=Math.max(0,Math.min(totalCount,completed));
  bar.setAttribute('aria-valuetext',completed+' von '+totalCount+' gewechselt');
  details.replaceChildren(document.createTextNode((Number(progress.open)||0)+' offen'));
  if(progress.unknown){
   details.append(document.createTextNode(' · '));
   const link=document.createElement('a');link.className='season-unknown-link';link.href='/?season=unknown';link.textContent=progress.unknown+' unklar';
   details.append(link);
  }
  if(progress.all_season)details.append(document.createTextNode(' · '+progress.all_season+' Ganzjahr'));
 }

 function setWarnings(warnings,inactivity){
  if(warnings&&typeof warnings.count==='number'){
   $('warnings-count').textContent=warnings.count;
   warningsButton?.classList.remove('is-error');
   warningsButton?.setAttribute('aria-label',`Reifenwarnungen: ${warnings.count} aktuell eingelagerte Radsätze. Übersicht öffnen.`);
   if(warningsButton)warningsButton.title='Aktuell eingelagerte Radsätze mit niedriger Profiltiefe oder erfasstem Hinweis';
  }else{
   $('warnings-count').textContent='?';
   warningsButton?.classList.add('is-error');
   warningsButton?.setAttribute('aria-label','Reifenwarnungen derzeit nicht abrufbar. Übersicht öffnen und erneut versuchen.');
   if(warningsButton)warningsButton.title='Warnungszähler derzeit nicht verfügbar';
  }
  if(inactivity&&typeof inactivity.count==='number'){
   $('inactivity-count').textContent=inactivity.count;
   inactivityButton?.classList.toggle('has-notices',inactivity.count>0);
   inactivityButton?.classList.remove('is-error');
   if(inactivityButton)inactivityButton.title='Belegte Plätze seit mindestens '+inactivity.months+' Monaten ohne erfasste Bewegung'+(inactivity.unknown?' · '+inactivity.unknown+' ohne verlässlichen Zeitpunkt':'');
   inactivityButton?.setAttribute('aria-label',inactivity.count+' Lagerplätze seit mindestens '+inactivity.months+' Monaten ohne Bewegung. '+inactivity.unknown+' ohne verlässlichen Zeitpunkt. Übersicht öffnen.');
  }else{
   $('inactivity-count').textContent='?';
   inactivityButton?.classList.add('is-error');
   if(inactivityButton)inactivityButton.title='Lagerbewegungen derzeit nicht verfügbar';
   inactivityButton?.setAttribute('aria-label','Lagerbewegungen derzeit nicht verfügbar. Übersicht öffnen und erneut versuchen.');
  }
 }

 function setValue(node,value){
  if(!node)return;
  const number=Number(value);
  node.textContent=value===null||value===undefined||value===''||!Number.isFinite(number)?'…':number.toLocaleString('de-DE');
 }
 function setError(){
  for(const node of [total,occupied,free,reserved])if(node)node.textContent='?';
 }
 function setCapacity(capacity){
  if(!capacity)throw Error('Keine Kapazitätsdaten');
  setValue(total,capacity.total);
  setValue(occupied,capacity.occupied);
  setValue(free,capacity.free);
  setValue(reserved,capacity.reserved);
 }
 async function loadCapacity(){
  const id=++generation;
  try{
   let data=null;
   if(typeof window.workshopDashboard==='function'){
    data=await window.workshopDashboard();
   }else{
    const response=await fetch('/api/dashboard',{cache:'no-store',headers:{Accept:'application/json'}});
    if(!response.ok)throw Error('Übersicht konnte nicht geladen werden.');
    data=await response.json();
   }
   if(id!==generation)return;
   setCapacity(data?.capacity);
   setSeason(data?.season);
   setWarnings(data?.warnings,data?.inactivity);
  }catch{
   if(id!==generation)return;
   setError();
   setSeason(null);
   setWarnings(null,null);
  }
 }

 freeButton?.addEventListener('click',()=>{window.location.assign('/?capacity=free');});
 reservedButton?.addEventListener('click',()=>{window.location.assign('/?capacity=reserved');});
 inactivityButton?.addEventListener('click',()=>{window.location.assign('/?inactivity=1');});
 warningsButton?.addEventListener('click',()=>{window.location.assign('/?warnings=1');});
 window.addEventListener('workshop-data-changed',loadCapacity);
 window.addEventListener('focus',()=>{if(!document.hidden)loadCapacity();});
 document.addEventListener('visibilitychange',()=>{if(!document.hidden)loadCapacity();});
 setInterval(()=>{if(!document.hidden)loadCapacity();},300000);
 if(!seeded)loadCapacity();
})();
