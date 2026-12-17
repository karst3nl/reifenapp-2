// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(()=>{
 const tile=document.getElementById('system-status');
 const alertsSection=document.getElementById('print-alerts');
 const centerToggle=document.getElementById('notification-center-toggle');
 const centerSummary=document.getElementById('notification-center-summary');
 const taskbarHost=document.getElementById('app-taskbar');
 const systemWrap=tile?.closest('.system-status-wrap');
 if(alertsSection&&systemWrap)systemWrap.append(alertsSection);
 const ids={
  state:'system-status-state',uptime:'system-status-uptime',ram:'system-status-ram',cpu:'system-status-cpu',
  printers:'system-status-printers',hint:'system-status-hint'
 };
 const $=id=>document.getElementById(id);
 const metrics=new Set((tile?.dataset.metrics||'uptime,ram,cpu,printers').split(',').filter(Boolean));
 const shows=key=>metrics.has(key);
 const number=new Intl.NumberFormat('de-DE',{maximumFractionDigits:0});
 let uptimeBase=null,uptimeStamp=0,request=null,generation=0,dashboardSnapshot=null,dashboardUnavailable=false,systemSnapshot=null,systemUnavailable=false;

 function pad(value){return String(value).padStart(2,'0');}
 function formatUptime(seconds){
  const total=Math.max(0,Math.floor(Number(seconds)||0));
  const days=Math.floor(total/86400),hours=Math.floor(total%86400/3600),minutes=Math.floor(total%3600/60),rest=total%60;
  return (days?days+' T ':'')+pad(hours)+':'+pad(minutes)+':'+pad(rest);
 }
 function formatBytes(value,decimals=0){
  const bytes=Number(value);
  if(!Number.isFinite(bytes)||bytes<0)return '–';
  const units=['B','KB','MB','GB','TB'];
  let scaled=bytes,index=0;
  while(scaled>=1024&&index<units.length-1){scaled/=1024;index++;}
  const digits=index===0?0:decimals;
  return new Intl.NumberFormat('de-DE',{minimumFractionDigits:digits,maximumFractionDigits:digits}).format(scaled)+' '+units[index];
 }
 function setText(id,text,title=''){
  const node=$(id);if(!node)return;
  node.textContent=text;
  if(title)node.title=title;
  else node.removeAttribute('title');
 }
 function setState(text,state){
  if(!tile)return;
  tile.dataset.state=state;
  setText(ids.state,text);
 }
 function updateHint(text){
  setText(ids.hint,text);
  if(tile)tile.setAttribute('aria-label','Systemstatus – Administration öffnen: '+text);
 }
 function renderPrinters(printers){
  if(!printers||typeof printers!=='object')return {text:'–',title:'Druckerstatus nicht verfügbar.',state:'warn'};
  const entries=[printers.label,printers.document].filter(entry=>entry&&entry.configured);
  if(!entries.length){
   return {text:printers.available===false?'Warnung':'–',title:printers.message||'Keine Drucker konfiguriert.',state:printers.available===false?'warn':'ok'};
  }
  const ready=entries.filter(entry=>entry.available).length;
  const detail=entries.map(entry=>(entry.queue?entry.queue+': ':'')+(entry.message||'Status unbekannt')).join(' · ');
  return {text:ready+'/'+entries.length,title:detail+(printers.message?' · '+printers.message:''),state:ready===entries.length?'ok':'warn'};
 }
 function apply(data){
  if(!data||typeof data!=='object')throw Error('Systemstatus ist unvollständig.');
  const errors=data.errors&&typeof data.errors==='object'?data.errors:{};
  const uptime=Number(data.uptime_seconds);
  if(Number.isFinite(uptime)&&uptime>=0){uptimeBase=uptime;uptimeStamp=Date.now();setText(ids.uptime,formatUptime(uptime));}
  else setText(ids.uptime,'–');

  const ram=data.ram||{};
  if(!errors.ram&&Number.isFinite(Number(ram.total_bytes))&&Number(ram.total_bytes)>0){
   const percent=Number(ram.percent)||0;
   setText(ids.ram,formatBytes(ram.used_bytes,1)+' / '+formatBytes(ram.total_bytes,1)+' ('+number.format(percent)+' %)','Auslastung '+percent.toFixed(1)+' %');
  }else setText(ids.ram,'–');

  const cpu=data.cpu||{};
  if(!errors.cpu&&Number.isFinite(Number(cpu.percent))){
   setText(ids.cpu,number.format(Number(cpu.percent))+' %','Prozessorauslastung '+Number(cpu.percent).toFixed(1)+' %');
  }else setText(ids.cpu,'–');

  const printerState=renderPrinters(data.printers);
  setText(ids.printers,printerState.text,printerState.title);

  const visibleErrors=Object.entries(errors).filter(([key])=>key!=='network'&&shows(key)).map(([,message])=>message).sort();
  const warning=visibleErrors.length>0||(shows('printers')&&printerState.state==='warn');
  setState(warning?'Prüfen':'Aktuell',warning?'warn':'ok');
  const parts=[];
  if(shows('uptime'))parts.push('Uptime '+formatUptime(uptimeBase||0));
  if(shows('ram'))parts.push('RAM '+($(ids.ram)?.textContent||'–'));
  if(shows('cpu'))parts.push('CPU '+($(ids.cpu)?.textContent||'–'));
  if(shows('printers'))parts.push('Drucker '+printerState.text);
  if(visibleErrors.length)parts.push('Hinweise: '+visibleErrors.join(' '));
  updateHint(parts.join('. ')+'.');
  systemSnapshot=data;
  systemUnavailable=false;
  renderNotificationCenter();
 }
 function showError(message){
  uptimeBase=null;
  setText(ids.uptime,'–');setText(ids.ram,'–');setText(ids.cpu,'–');setText(ids.printers,'–');
  setState('Nicht verfügbar','error');
  updateHint((message||'Systemstatus konnte nicht geladen werden.')+' Bitte Verbindung und Server prüfen.');
  systemSnapshot=null;
  systemUnavailable=true;
  renderNotificationCenter();
 }
 async function loadStatus(){
  const id=++generation;
  request?.abort();request=new AbortController();
  try{
   const response=await fetch('/api/system-status',{cache:'no-store',signal:request.signal});
   if(!response.ok)throw Error('Systemstatus konnte nicht geladen werden.');
   const data=await response.json();
   if(id!==generation)return;
   apply(data);
  }catch(error){
   if(error.name==='AbortError'||id!==generation)return;
   showError(error.message);
  }
 }
 function setCenterText(id,value){
  const node=$(id);if(!node)return;
  const text=String(value??'–');if(node.textContent!==text)node.textContent=text;
 }
 function alertText(item){
  if(typeof item==='string')return item;
  if(!item||typeof item!=='object')return '';
  const kind=String(item.kind||item.type||item.printer_kind||'').toLowerCase();
  const prefix=kind.includes('doc')||kind==='document'?'Beleg':'Etikett';
  const status=String(item.status||'').toLowerCase();
  const statusLabel=status==='uncertain'?'Übergabe unklar':status==='failed'?'fehlgeschlagen':'';
  const message=item.message||item.error||item.detail||item.text||'';
  const manual=item.manual?'Manueller Druck · ':'';
  const id=item.id??item.job_id;
  const date=item.created_at?new Date(item.created_at):null;
  const stamp=date&&!Number.isNaN(date.getTime())?' · '+date.toLocaleString('de-DE'):'';
  return manual+prefix+(statusLabel?' · '+statusLabel:'')+(id!==undefined&&id!==null&&id!==''?' · Auftrag '+id:'')+(message?' — '+String(message):'')+stamp;
 }
 function normalizeAlerts(data){
  const raw=data?.print_alerts;
  if(!raw)return [];
  const items=Array.isArray(raw)?raw:Array.isArray(raw.items)?raw.items:raw.message?[raw]:[];
  return items.filter(item=>{
   if(!item)return false;
   if(typeof item!=='object')return true;
   const status=String(item.status||'').toLowerCase();
   return !status||status==='failed'||status==='uncertain';
  });
 }
 function renderAlertList(id,items){
  const list=$(id);if(!list)return;
  list.replaceChildren();
  for(const item of items){
   const text=alertText(item);if(!text)continue;
   const row=document.createElement('li');row.textContent=text;list.append(row);
  }
 }
 function renderQueue(kind,counts,alerts){
  const values=counts&&typeof counts==='object'?counts:null;
  for(const key of ['pending','processing','failed','uncertain']){
   const value=values?Number(values[key]):NaN;
   setCenterText(`notification-${kind}-${key}`,Number.isFinite(value)&&value>=0?number.format(value):'–');
  }
  const queueAlerts=alerts.filter(item=>{
   const type=String(item?.kind||item?.type||'').toLowerCase();
   return kind==='document'?type.includes('doc'):type.includes('label');
  });
  renderAlertList(`notification-${kind}-alerts`,queueAlerts);
 }
 function renderPrinter(id,entry){
  const node=$(id);if(!node)return false;
  const configured=!!entry?.configured,available=!!entry?.available;
  node.dataset.state=configured?(available?'ok':'warn'):'idle';
  let message=entry?.message||'Druckerstatus nicht verfügbar.';
  if(entry?.queue)message=entry.queue+': '+message;
  setCenterText(id,message);
  return configured&&!available;
 }
 function systemAlertMessages(){
  const messages=[];
  for(const [key,message]of Object.entries(systemSnapshot?.errors||{})){
   if(key==='network'||!message)continue;
   messages.push(String(message));
  }
  const dashboardErrors=dashboardSnapshot?.errors||{};
  for(const key of ['print_queues','prints'])if(dashboardErrors[key])messages.push(String(dashboardErrors[key]));
  return [...new Set(messages)].sort();
 }
 function renderNotificationCenter(){
  if(!alertsSection)return;
  const queues=dashboardSnapshot?.print_queues||null;
  const alerts=normalizeAlerts(dashboardSnapshot||{});
  renderQueue('label',queues?.labels,alerts);
  renderQueue('document',queues?.documents,alerts);
  const printers=systemSnapshot?.printers;
  const labelPrinterWarning=renderPrinter('notification-label-printer',printers?.label);
  const documentPrinterWarning=renderPrinter('notification-document-printer',printers?.document);
  const printerWarning=printers?.available===false||labelPrinterWarning||documentPrinterWarning;
   const messages=systemAlertMessages();
   renderAlertList('notification-system-alerts',messages);
   const systemBlock=$('notification-system-block');
   if(systemBlock)systemBlock.hidden=messages.length===0;
  const failed=(Number(queues?.labels?.failed)||0)+(Number(queues?.labels?.uncertain)||0)+(Number(queues?.documents?.failed)||0)+(Number(queues?.documents?.uncertain)||0);
  const pending=(Number(queues?.labels?.pending)||0)+(Number(queues?.documents?.pending)||0);
  const processing=(Number(queues?.labels?.processing)||0)+(Number(queues?.documents?.processing)||0);
  const dashboardErrors=dashboardSnapshot?.errors||{};
  const loading=(!dashboardSnapshot&&!dashboardUnavailable)||(!systemSnapshot&&!systemUnavailable);
  const hasDataError=dashboardUnavailable||systemUnavailable||!queues||!printers||!!dashboardErrors.print_queues||!!dashboardErrors.prints;
  const hasWarning=failed>0||alerts.length>0||printerWarning||messages.length>0;
  alertsSection.dataset.state=loading?'loading':hasDataError?'error':hasWarning?'warn':'ok';
   let summary='Druckstatus wird geladen …';
   if(loading)summary='Druckstatus wird geladen …';
   else if(hasDataError)summary='Ein Teil des Druckstatus ist derzeit nicht verfügbar.';
  else if(hasWarning)summary='Aktive Drucker- oder Systemmeldung – bitte prüfen.';
  else if(pending+processing>0)summary=`${number.format(pending+processing)} Druckaufträge offen; keine aktiven Fehler.`;
   else if(dashboardSnapshot&&systemSnapshot)summary='Keine aktiven Druck- oder Systemmeldungen.';
  if(centerSummary&&centerSummary.textContent!==summary)centerSummary.textContent=summary;
 }
 function setNotificationCenterOpen(open,restoreFocus=false){
  if(!alertsSection||!centerToggle)return;
  alertsSection.hidden=!open;
  taskbarHost?.classList.toggle('notification-center-open',open);
  systemWrap?.classList.toggle('notification-center-open',open);
  centerToggle.setAttribute('aria-expanded',String(open));
  centerToggle.setAttribute('aria-label',open?'Benachrichtigungscenter schließen':'Benachrichtigungscenter öffnen');
  centerToggle.title=open?'Benachrichtigungscenter schließen':'Benachrichtigungscenter öffnen';
  if(restoreFocus)centerToggle.focus();
 }
 function loadAlerts(){
  if(!alertsSection)return;
  if(typeof window.workshopDashboard!=='function'){dashboardUnavailable=true;renderNotificationCenter();return}
  window.workshopDashboard().then(data=>{dashboardSnapshot=data;dashboardUnavailable=false;renderNotificationCenter()}).catch(()=>{dashboardUnavailable=true;renderNotificationCenter()});
 }

 let seeded=false;
 const seed=document.getElementById('system-status-seed');
 if(seed?.dataset.json){try{const data=JSON.parse(seed.dataset.json);if(data.uptime_seconds!==undefined&&data.printers?.checked_at){apply(data);seeded=true;}}catch{}}

 if(tile){
  setInterval(()=>{
   if(document.hidden||uptimeBase===null)return;
   setText(ids.uptime,formatUptime(uptimeBase+(Date.now()-uptimeStamp)/1000));
  },1000);
  if(!seeded)loadStatus();
  setInterval(()=>{if(!document.hidden)loadStatus()},20000);
  window.addEventListener('focus',()=>{if(!document.hidden)loadStatus()});
  document.addEventListener('visibilitychange',()=>{if(!document.hidden)loadStatus()});
 }
 if(alertsSection){
  if(centerToggle){
   centerToggle.addEventListener('click',()=>setNotificationCenterOpen(alertsSection.hidden));
   document.addEventListener('click',event=>{
    if(!alertsSection.hidden&&!alertsSection.contains(event.target)&&!centerToggle.contains(event.target))setNotificationCenterOpen(false);
   });
   document.addEventListener('keydown',event=>{
    if(event.key==='Escape'&&!alertsSection.hidden)setNotificationCenterOpen(false,true);
   });
  }
  loadAlerts();
  setInterval(()=>{if(!document.hidden)loadAlerts()},30000);
  window.addEventListener('workshop-dashboard',event=>{dashboardSnapshot=event.detail;dashboardUnavailable=false;renderNotificationCenter()});
  window.addEventListener('workshop-data-changed',loadAlerts);
  window.addEventListener('focus',()=>{if(!document.hidden)loadAlerts()});
  document.addEventListener('visibilitychange',()=>{if(!document.hidden)loadAlerts()});
 }
})();
