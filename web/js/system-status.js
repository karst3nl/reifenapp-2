'use strict';
(()=>{
 const tile=document.getElementById('system-status');
 const alertsSection=document.getElementById('print-alerts');
 const alertsList=document.getElementById('print-alerts-list');
 const ids={
  state:'system-status-state',uptime:'system-status-uptime',ram:'system-status-ram',cpu:'system-status-cpu',
  rx:'system-status-rx',tx:'system-status-tx',network:'system-status-network',printers:'system-status-printers',hint:'system-status-hint'
 };
 const $=id=>document.getElementById(id);
 const number=new Intl.NumberFormat('de-DE',{maximumFractionDigits:0});
 let uptimeBase=null,uptimeStamp=0,request=null,generation=0;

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
   const load=Number(cpu.load1);
   const text=number.format(Number(cpu.percent))+' %'+(Number.isFinite(load)&&load>0?' · Last '+new Intl.NumberFormat('de-DE',{maximumFractionDigits:2}).format(load):'');
   setText(ids.cpu,text,'Prozessorauslastung '+Number(cpu.percent).toFixed(1)+' %');
  }else setText(ids.cpu,'–');

  const network=data.network||{};
  if(!errors.network){
   setText(ids.rx,formatBytes(network.rx_rate,1)+'/s','Empfangen gesamt: '+formatBytes(network.rx_bytes,1));
   setText(ids.tx,formatBytes(network.tx_rate,1)+'/s','Gesendet gesamt: '+formatBytes(network.tx_bytes,1));
   const whole=$('system-status-network');
   if(whole)whole.title='Empfangen gesamt: '+formatBytes(network.rx_bytes,1)+' · Gesendet gesamt: '+formatBytes(network.tx_bytes,1);
  }else{
   setText(ids.rx,'–');setText(ids.tx,'–');
  }

  const printerState=renderPrinters(data.printers);
  setText(ids.printers,printerState.text,printerState.title);

  const errorCount=Object.keys(errors).length;
  const warning=errorCount>0||printerState.state==='warn';
  setState(warning?'Prüfen':'Aktuell',warning?'warn':'ok');
  const parts=['Uptime '+formatUptime(uptimeBase||0),'RAM '+($(ids.ram)?.textContent||'–'),'CPU '+($(ids.cpu)?.textContent||'–'),'Netzwerk RX '+$(ids.rx)?.textContent+' TX '+$(ids.tx)?.textContent,'Drucker '+printerState.text];
  if(errorCount)parts.push('Hinweise: '+Object.values(errors).join(' '));
  updateHint(parts.join('. ')+'.');
 }
 function showError(message){
  uptimeBase=null;
  setText(ids.uptime,'–');setText(ids.ram,'–');setText(ids.cpu,'–');setText(ids.rx,'–');setText(ids.tx,'–');setText(ids.printers,'–');
  setState('Nicht verfügbar','error');
  updateHint((message||'Systemstatus konnte nicht geladen werden.')+' Bitte Verbindung und Server prüfen.');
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
 function alertText(item){
  if(typeof item==='string')return item;
  if(!item||typeof item!=='object')return '';
  const kind=String(item.kind||item.type||item.printer_kind||'').toLowerCase();
  const prefix=kind.includes('doc')||kind==='document'?'Dokument':kind.includes('label')||kind==='label'?'Etikett':'Druckauftrag';
  const status=String(item.status||'').toLowerCase();
  const statusLabel=status==='uncertain'?'unsicher':status==='failed'?'fehlgeschlagen':'';
  const message=item.message||item.error||item.detail||item.text||'';
  const queue=item.queue&&!String(message).includes(item.queue)?' ('+item.queue+')':'';
  const id=item.id??item.job_id;
  const parts=[prefix+(statusLabel?' ('+statusLabel+')':'')+queue];
  if(message)parts.push(String(message));
  if(id!==undefined&&id!==null&&id!=='')parts.push('Auftrag '+id);
  return parts.join(': ');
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
  }).map(alertText).filter(Boolean);
 }
 function renderAlerts(data){
  if(!alertsSection||!alertsList)return;
  const alerts=normalizeAlerts(data);
  alertsList.replaceChildren();
  if(!alerts.length){alertsSection.hidden=true;return}
  for(const text of alerts){
   const item=document.createElement('li');
   item.textContent=text;
   alertsList.append(item);
  }
  alertsSection.hidden=false;
 }
 function loadAlerts(){
  if(!alertsSection||typeof window.workshopDashboard!=='function')return;
  window.workshopDashboard().then(renderAlerts).catch(()=>{});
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
  loadAlerts();
  setInterval(()=>{if(!document.hidden)loadAlerts()},30000);
  window.addEventListener('workshop-dashboard',event=>renderAlerts(event.detail));
  window.addEventListener('workshop-data-changed',loadAlerts);
  window.addEventListener('focus',()=>{if(!document.hidden)loadAlerts()});
  document.addEventListener('visibilitychange',()=>{if(!document.hidden)loadAlerts()});
 }
})();
