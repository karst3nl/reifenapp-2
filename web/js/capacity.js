'use strict';
(()=>{
 const $=id=>document.getElementById(id);
 const status=$('capacity-status'),dialog=$('capacity-dialog'),groupsBox=$('capacity-groups'),
  dialogStatus=$('capacity-dialog-status'),summary=$('capacity-summary'),
  reservedButton=$('capacity-reserved-button'),freeButton=$('capacity-free-button'),
  search=$('search');
 const tabs={free:$('capacity-tab-free'),reserved:$('capacity-tab-reserved')},
  totals={free:$('capacity-free-total'),reserved:$('capacity-reserved-total')},
  counters={free:$('capacity-free'),reserved:$('capacity-reserved')};
 if(!status||!dialog||!groupsBox||!reservedButton||!freeButton||!tabs.free||!tabs.reserved)return;

 const kinds=['free','reserved'],cache=new Map(),cacheTtl=60000;
 let counterGeneration=0,listGeneration=0,listRequest=null,activeKind='free',lastCapacity=null;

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

 function refreshCounters(){
  const generation=++counterGeneration;
  const request=typeof window.workshopDashboard==='function'?window.workshopDashboard():Promise.resolve(null);
  request.then(dashboard=>{
   if(generation!==counterGeneration)return;
   const capacity=dashboard?.capacity;
   if(!capacity)throw Error('Keine Kapazitätsdaten');
   lastCapacity=capacity;
   setCounter('reserved',capacity.reserved);setCounter('free',capacity.free);
   status.classList.remove('is-error');
   status.title=`${capacity.total} aktive Lagerplätze · ${capacity.occupied} belegt · ${capacity.reserved} reserviert · ${capacity.free} frei`;
   status.setAttribute('aria-label',`${capacity.reserved} reservierte und ${capacity.free} freie Lagerplätze. Zähler öffnen die gruppierte Liste.`);
   reservedButton.title=`${capacity.reserved} reservierte Lagerplätze · Liste öffnen`;
   freeButton.title=`${capacity.free} freie Lagerplätze · Liste öffnen`;
   reservedButton.setAttribute('aria-label',`Reservierte Lagerplätze: ${capacity.reserved}. Liste öffnen.`);
   freeButton.setAttribute('aria-label',`Freie Lagerplätze: ${capacity.free}. Liste öffnen.`);
   if(!dialog.open)syncTotals(capacity);
  }).catch(error=>{
   if(error?.name==='AbortError'||generation!==counterGeneration)return;
   setCounter('reserved','?');setCounter('free','?');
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
    tile.title=`Platz ${entry.place||''} in die Suche übernehmen`;
    tile.addEventListener('click',()=>{
     search.value=entry.place||'';
     search.dispatchEvent(new Event('input',{bubbles:true}));
     dialog.close();
     search.focus();
    });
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
   const badge=document.createElement('span');badge.className='capacity-place-badge place-badge';
   badge.textContent=entry.place||'Ohne Platz';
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
   ?'Alle freien Lagerplätze nach Lagerort. Ein Klick auf einen Platz übernimmt ihn in die Suche.'
   :'Alle Reservierungen nach Lagerort mit Kunde, Kennzeichen, Fahrzeug und Zeitpunkt.';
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
