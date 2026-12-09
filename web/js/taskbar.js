'use strict';
(()=>{
 const host=document.getElementById('app-taskbar');
 if(!host||host.dataset.taskbarReady==='true')return;
 host.dataset.taskbarReady='true';

 const isStartPage=Boolean(document.getElementById('capacity-dialog'));
 const dialogAttributes=isStartPage?' aria-haspopup="dialog" aria-controls="capacity-dialog"':'';
 const homeCurrent=isStartPage?' aria-current="page"':'';

 host.setAttribute('role','banner');
 host.innerHTML=`
 <div class="taskbar-main">
  <div class="taskbar-left">
   <section id="capacity-status" class="taskbar-inventory" aria-label="Lagerdaten" aria-live="polite">
    <div class="taskbar-inventory-item"><span>Gesamt</span><strong id="capacity-total">…</strong></div>
    <div class="taskbar-inventory-item"><span>Belegt</span><strong id="capacity-occupied">…</strong></div>
    <button type="button" id="capacity-free-button" class="taskbar-inventory-item taskbar-inventory-button" title="Freie Lagerplätze anzeigen"${dialogAttributes}><span>Frei</span><strong id="capacity-free">…</strong></button>
    <button type="button" id="capacity-reserved-button" class="taskbar-inventory-item taskbar-inventory-button" title="Reservierte Lagerplätze anzeigen"${dialogAttributes}><span>Reserviert</span><strong id="capacity-reserved">…</strong></button>
   </section>
  </div>
  <div class="taskbar-center">
   <a class="taskbar-home" href="/" aria-label="Zur Startseite"${homeCurrent}>
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m3 10.5 9-7 9 7"/><path d="M5 9.5V21h14V9.5"/><path d="M9.5 21v-6h5v6"/></svg>
    <span class="taskbar-home-label">Startseite</span>
   </a>
  </div>
  <div class="taskbar-right">
   <a id="system-status" class="system-status" href="/admin.html" aria-label="Systemstatus – Administration öffnen" aria-describedby="system-status-hint" data-state="loading">
    <span class="system-status-head"><span class="system-status-title">System</span><span id="system-status-state" class="system-status-state">Lädt …</span></span>
    <dl class="system-status-metrics">
     <div><dt>Uptime</dt><dd id="system-status-uptime">…</dd></div>
     <div><dt>RAM</dt><dd id="system-status-ram">…</dd></div>
     <div><dt>CPU</dt><dd id="system-status-cpu">…</dd></div>
     <div><dt>Netz</dt><dd id="system-status-network" class="system-status-network"><span>RX <strong id="system-status-rx">…</strong></span><span>TX <strong id="system-status-tx">…</strong></span></dd></div>
     <div><dt>Drucker</dt><dd id="system-status-printers">…</dd></div>
    </dl>
    <span id="system-status-hint" class="visually-hidden">Systemstatus wird geladen.</span>
   </a>
  </div>
 </div>
 ${isStartPage?`<div class="taskbar-secondary">
  <section id="season-status" class="season-status" aria-label="Saisonfortschritt" aria-live="polite"><span id="season-label">Saison wird geladen …</span><strong id="season-count">…</strong><progress id="season-progress" class="season-progress" max="1" value="0" aria-label="Saisonfortschritt" hidden></progress><small id="season-details">Aktueller Lagerbestand</small></section>
  <div class="header-warning-stack"><button id="inactivity-button" class="warnings-button inactivity-button" type="button" aria-haspopup="dialog" aria-controls="inactivity-dialog" aria-label="Lager ohne Bewegung laden"><span aria-hidden="true">◷</span> Ohne Bewegung <span id="inactivity-count" class="warnings-count">…</span></button><button id="warnings-button" class="warnings-button" type="button" aria-haspopup="dialog" aria-controls="warnings-dialog" aria-label="Reifenwarnungen laden"><span aria-hidden="true">⚠</span> Reifenwarnungen <span id="warnings-count" class="warnings-count">…</span></button></div>
 </div>`:''}`;

 document.body.classList.add('has-taskbar');

 function syncHeight(){
  const height=Math.round(host.getBoundingClientRect().height);
  if(height>0)document.documentElement.style.setProperty('--taskbar-height',height+'px');
 }
 syncHeight();
 if(typeof ResizeObserver==='function')new ResizeObserver(syncHeight).observe(host);
 else window.addEventListener('resize',syncHeight);
 window.addEventListener('load',syncHeight);

 if(isStartPage)return;

 function $(id){return document.getElementById(id);}
 const total=$('capacity-total'),occupied=$('capacity-occupied'),free=$('capacity-free'),reserved=$('capacity-reserved');
 const freeButton=$('capacity-free-button'),reservedButton=$('capacity-reserved-button');
 let generation=0;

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
  }catch{
   if(id!==generation)return;
   setError();
  }
 }

 freeButton?.addEventListener('click',()=>{window.location.assign('/?capacity=free');});
 reservedButton?.addEventListener('click',()=>{window.location.assign('/?capacity=reserved');});
 window.addEventListener('workshop-data-changed',loadCapacity);
 window.addEventListener('focus',()=>{if(!document.hidden)loadCapacity();});
 document.addEventListener('visibilitychange',()=>{if(!document.hidden)loadCapacity();});
 setInterval(()=>{if(!document.hidden)loadCapacity();},300000);
 loadCapacity();
})();
