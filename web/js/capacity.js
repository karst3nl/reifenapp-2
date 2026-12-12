// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(()=>{
 const $=id=>document.getElementById(id);
 const status=$('capacity-status'),dialog=$('capacity-dialog'),groupsBox=$('capacity-groups'),
  dialogStatus=$('capacity-dialog-status'),summary=$('capacity-summary'),
  reservedButton=$('capacity-reserved-button'),freeButton=$('capacity-free-button'),
  search=$('search');
 const tabs={free:$('capacity-tab-free'),reserved:$('capacity-tab-reserved')},
  totals={free:$('capacity-free-total'),reserved:$('capacity-reserved-total')},
  counters={free:$('capacity-free'),reserved:$('capacity-reserved')},
  inventory={total:$('capacity-total'),occupied:$('capacity-occupied')};
 if(!status||!dialog||!groupsBox||!reservedButton||!freeButton||!tabs.free||!tabs.reserved)return;

 const kinds=['free','reserved'],cache=new Map(),cacheTtl=60000;
 let counterGeneration=0,employeeGeneration=0,listGeneration=0,listRequest=null,activeKind='free',lastCapacity=null;
 let placeActionDialog=null,placeActionStatus=null,placeActionList=null;
 const requestedCapacity=(()=>{const value=new URLSearchParams(window.location.search).get('capacity');return value==='free'||value==='reserved'?value:null;})();
 let pendingCapacityRequest=requestedCapacity;

 const number=value=>{
  if(value===null||value===undefined||value==='')return null;
  const parsed=Number(value);
  return Number.isFinite(parsed)?parsed:null;
 };
 const formatNumber=value=>number(value)===null?'…':number(value).toLocaleString('de-DE');
 const placeNumber=value=>{const match=/\.(\d+)\s*$/.exec(String(value??''));return match?Number(match[1]):null};
 const placeArea=value=>{const text=String(value??''),index=text.lastIndexOf('.');return index>0?text.slice(0,index):''};

 function compareEntries(a,b){
  const first=placeNumber(a?.place),second=placeNumber(b?.place);
  if(first!==null&&second!==null&&first!==second)return first-second;
  return String(a?.place??'').localeCompare(String(b?.place??''),'de',{numeric:true});
 }

 function setTotal(kind,value){
  const element=totals[kind];if(!element)return;
  element.textContent=formatNumber(value);
 }

 function syncTotals(capacity){
  setTotal('free',capacity?.free);setTotal('reserved',capacity?.reserved);
 }

 function setCounter(kind,value){
  const element=counters[kind];if(!element)return;
  element.textContent=value;
 }

 function setInventoryValue(element,value){
  if(!element)return;
  element.textContent=value==='?'?'?':formatNumber(value);
 }

 function syncInventory(capacity){
  if(!capacity){setInventoryValue(inventory.total,'?');setInventoryValue(inventory.occupied,'?');return;}
  setInventoryValue(inventory.total,capacity.total);
  setInventoryValue(inventory.occupied,capacity.occupied);
 }

 function refreshCounters(){
  const generation=++counterGeneration;
  const request=typeof window.workshopDashboard==='function'?window.workshopDashboard():Promise.resolve(null);
  request.then(dashboard=>{
   if(generation!==counterGeneration)return;
   const capacity=dashboard?.capacity;
   if(!capacity)throw Error('Keine Kapazitätsdaten');
   lastCapacity=capacity;
   setCounter('reserved',capacity.reserved);setCounter('free',capacity.free);
   syncInventory(capacity);
   status.classList.remove('is-error');
   status.title=`${capacity.total} aktive Lagerplätze · ${capacity.occupied} belegt · ${capacity.reserved} reserviert · ${capacity.free} frei`;
   status.setAttribute('aria-label',`${capacity.reserved} reservierte und ${capacity.free} freie Lagerplätze. Zähler öffnen die gruppierte Liste.`);
   reservedButton.title=`${capacity.reserved} reservierte Lagerplätze · Liste öffnen`;
   freeButton.title=`${capacity.free} freie Lagerplätze · Liste öffnen`;
   reservedButton.setAttribute('aria-label',`Reservierte Lagerplätze: ${capacity.reserved}. Liste öffnen.`);
   freeButton.setAttribute('aria-label',`Freie Lagerplätze: ${capacity.free}. Liste öffnen.`);
   if(!dialog.open)syncTotals(capacity);
   if(pendingCapacityRequest){
    const requested=pendingCapacityRequest;
    pendingCapacityRequest=null;
    try{
     const url=new URL(window.location.href);
     url.searchParams.delete('capacity');
     window.history.replaceState(null,'',url.pathname+url.search+url.hash);
    }catch{}
    openDialog(requested);
   }
  }).catch(error=>{
   if(error?.name==='AbortError'||generation!==counterGeneration)return;
   pendingCapacityRequest=null;
   setCounter('reserved','?');setCounter('free','?');
   syncInventory(null);
   status.classList.add('is-error');
   status.title='Lagerplatzübersicht derzeit nicht verfügbar. Wird automatisch erneut geladen.';
   status.setAttribute('aria-label','Lagerplatzübersicht derzeit nicht verfügbar.');
   reservedButton.title='Reservierte Lagerplätze derzeit nicht verfügbar';
   freeButton.title='Freie Lagerplätze derzeit nicht verfügbar';
   reservedButton.setAttribute('aria-label','Reservierte Lagerplätze derzeit nicht abrufbar.');
   freeButton.setAttribute('aria-label','Freie Lagerplätze derzeit nicht abrufbar.');
   if(!dialog.open){setTotal('free',null);setTotal('reserved',null);}
  });
 }

 function amountText(kind,count){
  if(kind==='free')return `${count} ${count===1?'freier Platz':'freie Plätze'}`;
  return `${count} ${count===1?'Reservierung':'Reservierungen'}`;
 }

 function shortCountText(kind,count){
  return kind==='free'?`${count} frei`:`${count} reserviert`;
 }

 function normalizeGroups(kind,data){
  let raw=Array.isArray(data?.groups)?data.groups:null;
  if(!raw&&Array.isArray(data?.items))raw=[{items:data.items}];
  if(!raw)return [];
  return raw.map(group=>{
   const source=Array.isArray(group?.places)?group.places:(Array.isArray(group?.items)?group.items:[]);
   const entries=source.map(value=>typeof value==='string'?{place:value}:value)
    .filter(value=>value&&typeof value==='object').sort(compareEntries);
   return Object.assign({},group,{entries});
  }).filter(group=>group.entries.length||(number(group.count)??0)>0);
 }

 function groupArea(group){
  const area=group?.area||placeArea(group?.entries?.[0]?.place)||'';
  return String(area).trim()||'Ohne Lagerort';
 }

 function groupRange(group){
  const area=groupArea(group);
  const first=number(group.first_number),last=number(group.last_number);
  if(first!==null&&last!==null&&last>=first)return `${area}.${first}–${area}.${last}`;
  const numbers=group.entries.map(entry=>placeNumber(entry.place)).filter(value=>value!==null);
  if(!numbers.length)return '';
  const min=numbers.reduce((a,b)=>Math.min(a,b)),max=numbers.reduce((a,b)=>Math.max(a,b));
  return min===max?`${area}.${min}`:`${area}.${min}–${area}.${max}`;
 }

 function groupSize(group){
  return group.entries.length||number(group.count)||0;
 }

 function placeParams(place){
  const area=placeArea(place),number=placeNumber(place);
  if(!area||number===null)return '';
  return '?area='+encodeURIComponent(area)+'&number='+encodeURIComponent(number);
 }

 function ensurePlaceActionDialog(){
  if(placeActionDialog)return placeActionDialog;
  const element=document.createElement('dialog');
  element.className='capacity-action-dialog';
  element.setAttribute('aria-labelledby','capacity-action-title');
  const head=document.createElement('div');head.className='capacity-head';
  const titleWrap=document.createElement('div');
  const eyebrow=document.createElement('p');eyebrow.className='capacity-eyebrow';eyebrow.textContent='Lagerplatz';
  const title=document.createElement('h3');title.id='capacity-action-title';title.textContent='Aktion wählen';
  const place=document.createElement('p');place.className='capacity-help';place.id='capacity-action-place';
  titleWrap.append(eyebrow,title,place);
  const close=document.createElement('button');close.type='button';close.className='capacity-close';close.setAttribute('aria-label','Aktionsauswahl schließen');close.textContent='×';
  close.addEventListener('click',()=>element.close());
  const actions=document.createElement('div');actions.className='capacity-head-actions';actions.append(close);
  head.append(titleWrap,actions);
  const status=document.createElement('p');status.className='capacity-status-message';status.id='capacity-action-status';status.setAttribute('role','status');status.setAttribute('aria-live','polite');
  const list=document.createElement('div');list.className='capacity-action-list';
  element.append(head,status,list);
  element.addEventListener('click',event=>{if(event.target===element)element.close();});
  element.addEventListener('close',()=>{list.replaceChildren();status.textContent='';status.classList.remove('is-error');});
  document.body.append(element);
  placeActionDialog=element;placeActionStatus=status;placeActionList=list;
  return element;
 }

 function actionButton(label,detail,handler,kind=''){
  const button=document.createElement('button');button.type='button';button.className='capacity-action-button'+(kind?' '+kind:'');
  const strong=document.createElement('strong');strong.textContent=label;
  const small=document.createElement('span');small.textContent=detail;
  button.append(strong,small);button.addEventListener('click',handler);
  return button;
 }

 function showPlaceActions(kind,entry){
  const element=ensurePlaceActionDialog(),place=entry?.place||'';
  element.querySelector('#capacity-action-title').textContent=place||'Lagerplatz';
  element.querySelector('#capacity-action-place').textContent=kind==='reserved'
   ?'Reservierter Platz'+(entry?.name?' · '+entry.name:'')+(entry?.plate?' · '+entry.plate:'')
   :'Freier Platz';
  placeActionStatus.textContent='';placeActionStatus.classList.remove('is-error');
  placeActionList.replaceChildren();
  const params=placeParams(place);
  if(kind==='free'){
   placeActionList.append(
    actionButton('Neueinlagerung','Radsatz auf diesem Platz einlagern.',()=>{element.close();window.location.assign('/storage.html'+params);},'is-primary'),
    actionButton('Reservierung','Diesen Platz für einen Kunden reservieren.',()=>{element.close();window.location.assign('/reservation.html'+params);})
   );
  }else{
   placeActionList.append(
    actionButton('Neueinlagerung','Reservierung in eine Einlagerung umwandeln.',()=>{element.close();window.location.assign('/storage.html'+params);},'is-primary'),
    actionButton('Reservierung aufheben','Reservierung stornieren und den Platz freigeben.',()=>showCancelReservation(entry),'is-danger')
   );
  }
  placeActionList.append(actionButton('In Suche übernehmen','Platz in das Suchfeld übernehmen.',()=>{
   element.close();
   if(search){search.value=place;search.dispatchEvent(new Event('input',{bubbles:true}));dialog.close();search.focus();}
  },'is-secondary'));
  if(!element.open)element.showModal();
 }

 function showCancelReservation(entry){
  const element=ensurePlaceActionDialog();
  placeActionStatus.textContent='';placeActionStatus.classList.remove('is-error');
  placeActionList.replaceChildren();
  const note=document.createElement('p');note.className='capacity-help';note.textContent='Die Reservierung wird aufgehoben. Statistik und Historie bleiben unverändert.';
  const employeeLabel=document.createElement('label');employeeLabel.className='capacity-action-field';employeeLabel.textContent='Mitarbeiter *';
  const employee=document.createElement('select');employee.required=true;employeeLabel.append(employee);
  const reasonLabel=document.createElement('label');reasonLabel.className='capacity-action-field';reasonLabel.textContent='Begründung (optional)';
  const reason=document.createElement('input');reason.type='text';reason.maxLength=300;reason.autocomplete='off';reasonLabel.append(reason);
  const actions=document.createElement('div');actions.className='capacity-action-buttons';
  const cancel=document.createElement('button');cancel.type='button';cancel.className='secondary';cancel.textContent='Zurück';
  cancel.addEventListener('click',()=>showPlaceActions('reserved',entry));
  const confirm=document.createElement('button');confirm.type='button';confirm.className='is-danger';confirm.textContent='Reservierung aufheben';confirm.disabled=true;
  confirm.addEventListener('click',()=>cancelReservation(entry,employee.value,reason.value,confirm));
  employee.addEventListener('change',()=>{confirm.disabled=!employee.value;});
  actions.append(cancel,confirm);
  placeActionList.append(note,employeeLabel,reasonLabel,actions);
  placeActionStatus.textContent='Mitarbeiter auswählen und Storno bestätigen.';
  const generation=++employeeGeneration;
  if(typeof window.workshopEmployees?.load==='function'){
   window.workshopEmployees.load().then(items=>{
    if(generation!==employeeGeneration||!element.open)return;
    employee.replaceChildren(new Option('Bitte wählen',''));
    for(const item of items)employee.add(new Option(item.name,String(item.id)));
    if(!items.length){placeActionStatus.textContent='Kein aktiver Mitarbeiter vorhanden. Bitte zuerst im Adminbereich anlegen.';placeActionStatus.classList.add('is-error');}
   }).catch(()=>{if(element.open){placeActionStatus.textContent='Mitarbeiterliste konnte nicht geladen werden.';placeActionStatus.classList.add('is-error');}});
  }else{
   placeActionStatus.textContent='Mitarbeiterliste nicht verfügbar.';placeActionStatus.classList.add('is-error');
  }
 }

 async function cancelReservation(entry,employeeID,reason,button){
  const area=placeArea(entry?.place),number=placeNumber(entry?.place);
  if(!area||number===null||!employeeID)return;
  let claimID=Number(entry?.claim_id)||0;
  button.disabled=true;placeActionStatus.classList.remove('is-error');placeActionStatus.textContent='Reservierung wird aufgehoben …';
  try{
   if(!claimID){
    const context=await fetch('/api/places/context?area='+encodeURIComponent(area)+'&number='+encodeURIComponent(number),{cache:'no-store',headers:{Accept:'application/json'}});
    const data=await context.json();
    if(!context.ok)throw Error(data?.error||'Reservierung konnte nicht geladen werden.');
    claimID=Number(data?.claim_id)||0;
   }
   const response=await fetch('/api/reservations/cancel',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({area,number,claim_id:claimID,employee_id:Number(employeeID),confirmed:true,reason:String(reason||'').trim()}),cache:'no-store'});
   const data=await response.json();
   if(!response.ok)throw Error(data?.error||'Reservierung konnte nicht aufgehoben werden.');
   cache.clear();refreshCounters();window.dispatchEvent(new Event('workshop-data-changed'));
   placeActionDialog?.close();
   if(dialog.open)await load(activeKind,{force:true});
   dialogStatus.classList.remove('is-error');dialogStatus.textContent=data.message||'Reservierung aufgehoben.';
  }catch(error){
   placeActionStatus.textContent=error?.message||'Reservierung konnte nicht aufgehoben werden.';
   placeActionStatus.classList.add('is-error');
  }finally{button.disabled=false;}
 }

 function createGroup(kind,group,open){
  const section=document.createElement('section');section.className='capacity-group';
  const details=document.createElement('details');details.open=open;
  const summaryElement=document.createElement('summary');
  const title=document.createElement('span');title.className='capacity-group-title';
  const parts=['Lagerort '+groupArea(group)],range=groupRange(group);
  if(range)parts.push('Bereich '+range);
  parts.push(shortCountText(kind,groupSize(group)));
  title.textContent=parts.join(' · ');
  const chevron=document.createElement('span');chevron.className='capacity-group-chevron';
  chevron.textContent='⌄';chevron.setAttribute('aria-hidden','true');
  summaryElement.append(title,chevron);

  const body=document.createElement('div');body.className='capacity-group-body';
  body.append(kind==='free'?createFreeGrid(group.entries):createReservedGrid(group.entries));
  details.append(summaryElement,body);section.append(details);
  return section;
 }

 function createFreeGrid(entries){
  const grid=document.createElement('ul');grid.className='capacity-place-grid';
  for(const entry of entries){
   const item=document.createElement('li');
   if(search){
    const tile=document.createElement('button');tile.type='button';tile.className='capacity-place capacity-place-button place-badge';
    tile.textContent=entry.place||'Ohne Platz';
    tile.title=`Aktionen für Platz ${entry.place||''} wählen`;
    tile.setAttribute('aria-label',`Aktionen für Lagerplatz ${entry.place||''} wählen`);
    tile.addEventListener('click',()=>showPlaceActions('free',entry));
    item.append(tile);
   }else{
    const tile=document.createElement('span');tile.className='capacity-place place-badge';
    tile.textContent=entry.place||'Ohne Platz';
    item.append(tile);
   }
   grid.append(item);
  }
  return grid;
 }

 function formatDate(value){
  const date=value?new Date(value):null;
  if(!date||Number.isNaN(date.getTime()))return 'Zeitpunkt unbekannt';
  return date.toLocaleString('de-DE',{dateStyle:'medium',timeStyle:'short'});
 }

 function createReservedGrid(entries){
  const grid=document.createElement('ul');grid.className='capacity-reserved-grid';
  for(const entry of entries){
   const item=document.createElement('li');item.className='capacity-reservation';
   const head=document.createElement('div');head.className='capacity-reservation-head';
   const badge=document.createElement('button');badge.type='button';badge.className='capacity-place-badge place-badge capacity-place-button';
   badge.textContent=entry.place||'Ohne Platz';
   badge.title=`Aktionen für Platz ${entry.place||''} wählen`;
   badge.setAttribute('aria-label',`Aktionen für reservierten Lagerplatz ${entry.place||''} wählen`);
   badge.addEventListener('click',()=>showPlaceActions('reserved',entry));
   const time=document.createElement('span');time.className='capacity-reservation-time';
   time.textContent=formatDate(entry.reserved_at);
   time.setAttribute('aria-label','Reserviert am '+time.textContent);
   head.append(badge,time);

   const name=document.createElement('strong');name.className='capacity-reservation-name';
   name.textContent=entry.name||'Ohne Kundenzuordnung';

   const data=document.createElement('dl');data.className='capacity-reservation-data';
   for(const [label,value] of [['Kennzeichen',entry.plate],['Fahrzeug',entry.car]]){
    const row=document.createElement('div'),term=document.createElement('dt'),detail=document.createElement('dd');
    term.textContent=label;detail.textContent=value||'Nicht erfasst';
    row.append(term,detail);data.append(row);
   }
   item.append(head,name,data);grid.append(item);
  }
  return grid;
 }

 function render(kind,data){
  const list=normalizeGroups(kind,data);
  const total=number(data?.total)??list.reduce((sum,group)=>sum+groupSize(group),0);
  setTotal(kind,total);
  dialogStatus.classList.remove('is-error');
  groupsBox.replaceChildren();
  if(!list.length||total===0){
   const empty=document.createElement('p');empty.className='capacity-empty';
   empty.textContent=kind==='free'?'Keine freien Plätze.':'Keine Reservierungen.';
   groupsBox.append(empty);
   dialogStatus.textContent=empty.textContent;
  }else{
   const openAll=list.length<=5;
   list.forEach((group,index)=>{
    groupsBox.append(createGroup(kind,group,openAll||index===0));
   });
   dialogStatus.textContent=`${amountText(kind,total)} in ${list.length} ${list.length===1?'Lagerort':'Lagerorten'}.`;
  }
  groupsBox.setAttribute('aria-busy','false');
  groupsBox.scrollTop=0;
 }

 function showLoading(){
  groupsBox.setAttribute('aria-busy','true');
  dialogStatus.classList.remove('is-error');
  dialogStatus.textContent='Lagerplätze werden geladen …';
  const loading=document.createElement('p');loading.className='capacity-empty capacity-loading';
  loading.textContent='Daten werden geladen …';
  groupsBox.replaceChildren(loading);
 }

 function showError(message){
  groupsBox.setAttribute('aria-busy','false');
  dialogStatus.textContent=message;dialogStatus.classList.add('is-error');
  const box=document.createElement('div');box.className='capacity-empty capacity-empty-error';
  const text=document.createElement('p');text.textContent=message;
  const retry=document.createElement('button');retry.type='button';retry.className='secondary';
  retry.textContent='Erneut versuchen';
  retry.addEventListener('click',()=>load(activeKind,{force:true}));
  box.append(text,retry);groupsBox.replaceChildren(box);
 }

 async function load(kind,{force=false}={}){
  const generation=++listGeneration;
  listRequest?.abort();listRequest=new AbortController();
  const cached=cache.get(kind);
  if(!force&&cached&&Date.now()-cached.at<cacheTtl){render(kind,cached.data);return;}
  showLoading();
  try{
   const response=await fetch(`/api/capacity/places?kind=${kind}`,{cache:'no-store',signal:listRequest.signal,headers:{Accept:'application/json'}});
   let payload=null;
   try{payload=await response.json();}catch{}
   if(!response.ok)throw Error(payload?.error||`Lagerplätze konnten nicht geladen werden (HTTP ${response.status}).`);
   if(generation!==listGeneration||!dialog.open||activeKind!==kind)return;
   cache.set(kind,{data:payload,at:Date.now()});
   render(kind,payload);
  }catch(error){
   if(error?.name==='AbortError'||generation!==listGeneration)return;
   showError(error?.message||'Lagerplätze konnten nicht geladen werden.');
  }finally{
   if(generation===listGeneration)groupsBox.setAttribute('aria-busy','false');
  }
 }

 function activateTab(kind){
  activeKind=kind==='reserved'?'reserved':'free';
  for(const key of kinds){
   const selected=key===activeKind;
   tabs[key].setAttribute('aria-selected',String(selected));
   tabs[key].tabIndex=selected?0:-1;
  }
  groupsBox.setAttribute('aria-labelledby','capacity-tab-'+activeKind);
  summary.textContent=activeKind==='free'
   ?'Alle freien Lagerplätze nach Lagerort. Ein Klick auf einen Platz öffnet Neueinlagerung oder Reservierung.'
   :'Alle Reservierungen nach Lagerort. Ein Klick auf einen Platz öffnet Neueinlagerung oder Reservierung aufheben.';
  load(activeKind);
 }

 function openDialog(kind){
  refreshCounters();
  if(!dialog.open&&lastCapacity)syncTotals(lastCapacity);
  activateTab(kind);
  if(!dialog.open){
   dialog.showModal();
   dialog.scrollTop=0;
  }
  tabs[activeKind].focus();
 }

 reservedButton.addEventListener('click',()=>openDialog('reserved'));
 freeButton.addEventListener('click',()=>openDialog('free'));

 for(const kind of kinds){
  tabs[kind].addEventListener('click',()=>activateTab(kind));
  tabs[kind].addEventListener('keydown',event=>{
   const index=kinds.indexOf(activeKind);
   let next=null;
   if(event.key==='ArrowRight'||event.key==='ArrowDown')next=kinds[(index+1)%kinds.length];
   else if(event.key==='ArrowLeft'||event.key==='ArrowUp')next=kinds[(index-1+kinds.length)%kinds.length];
   else if(event.key==='Home')next=kinds[0];
   else if(event.key==='End')next=kinds[kinds.length-1];
   if(!next)return;
   event.preventDefault();
   activateTab(next);
   tabs[next].focus();
  });
 }

 $('capacity-refresh')?.addEventListener('click',()=>{load(activeKind,{force:true});refreshCounters();});
 $('capacity-close')?.addEventListener('click',()=>dialog.close());

 dialog.addEventListener('click',event=>{
  if(event.target!==dialog)return;
  const rect=dialog.getBoundingClientRect();
  if(event.clientX<rect.left||event.clientX>rect.right||event.clientY<rect.top||event.clientY>rect.bottom)dialog.close();
 });

 dialog.addEventListener('close',()=>{
  listGeneration++;
  listRequest?.abort();listRequest=null;
  const reset=()=>{
   if(dialog.open)return;
   groupsBox.replaceChildren();
   groupsBox.setAttribute('aria-busy','false');
   dialogStatus.textContent='';
   dialogStatus.classList.remove('is-error');
   summary.textContent='Wird geladen …';
   activeKind='free';
   for(const key of kinds){
    tabs[key].setAttribute('aria-selected',String(key==='free'));
    tabs[key].tabIndex=key==='free'?0:-1;
   }
  };
  if(typeof window.afterDialogFade==='function')window.afterDialogFade(dialog,reset);
  else reset();
 });

 function invalidate(){
  cache.clear();
  refreshCounters();
  if(dialog.open)load(activeKind);
 }
 window.addEventListener('workshop-data-changed',invalidate);
 window.addEventListener('focus',()=>{if(!document.hidden){cache.clear();refreshCounters();}});
 document.addEventListener('visibilitychange',()=>{if(!document.hidden){cache.clear();refreshCounters();}});
 setInterval(()=>{if(!document.hidden)refreshCounters();},300000);
 for(const key of kinds)tabs[key].tabIndex=key==='free'?0:-1;
 refreshCounters();
})();
