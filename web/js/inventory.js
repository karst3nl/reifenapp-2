// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(()=>{
 const $=id=>document.getElementById(id);
 const results={
  matches:'Stimmt',
  missing:'Radsatz fehlt',
  wrong_set:'Anderer Radsatz / Platzabweichung',
  damaged:'Beschädigt',
  unexpected:'Unerwartet belegt',
  reservation_issue:'Reservierung unklar',
  blocked:'Sonstige Belegung',
  other:'Sonstige Abweichung'
 };
 let rounds=[],round=null,index=0,busy=false,deviationsOpen=false;
 const drafts=new Map();
 const api=(path,options)=>window.reifenappAdminAPI(path,options);

 function inventoryStatus(text,error=false){
  $('inventory-work-status').textContent=text;
  $('inventory-work-status').classList.toggle('error',error);
 }
 function startStatus(text,error=false){
  $('inventory-start-status').textContent=text;
  $('inventory-start-status').classList.toggle('error',error);
 }
 function listStatus(text,error=false){
  $('inventory-rounds-status').textContent=text;
  $('inventory-rounds-status').classList.toggle('error',error);
 }
 function date(value){
  const parsed=new Date(value);
  return Number.isNaN(parsed.getTime())?value:new Intl.DateTimeFormat('de-DE',{dateStyle:'short',timeStyle:'short'}).format(parsed);
 }
 function areaLabel(value){return value||'Alle Lagerorte'}
 function expectedLabel(kind){return kind==='occupied'?'Belegt':kind==='reserved'?'Reserviert':'Frei'}
 function resultLabel(value,kind){
  if(value==='matches')return kind==='occupied'?'Vorhanden und korrekt':kind==='reserved'?'Platz frei wie reserviert':'Frei wie erwartet';
  return results[value]||'Nicht geprüft';
 }
 function itemDetails(item){
  if(item.expected_kind==='free'||!item.expected?.length)return ['Kein aktiver Bestand eingetragen.'];
  return item.expected.map(entry=>{
   const parts=[];
   if(entry.kind==='reservation')parts.push('Reservierung');
   if(entry.name)parts.push(entry.name);
   if(entry.plate)parts.push(entry.plate);
   if(entry.car)parts.push(entry.car);
   if(entry.tire_type)parts.push(entry.tire_type);
   return parts.join(' · ')||'Bestand vorhanden';
  });
 }
 function appendText(parent,tag,text,className=''){
  const node=document.createElement(tag);
  if(className)node.className=className;
  node.textContent=text;
  parent.append(node);
  return node;
 }
 function pdfLink(roundID,view,label){
  const link=document.createElement('a');
  link.className='inventory-pdf-link';
  link.href=`/api/admin/inventory/rounds/${roundID}/pdf?view=${view}`;
  link.target='_blank';
  link.rel='noopener';
  link.textContent=label;
  return link;
 }

 async function loadAreasAndEmployees(){
  const [areas,employees]=await Promise.all([api('areas'),api('employees')]);
  const areaSelect=$('inventory-area'),employeeSelect=$('inventory-employee');
  areaSelect.replaceChildren(new Option('Alle aktiven Lagerorte','*'));
  for(const area of areas)areaSelect.add(new Option(`${area.code} · ${area.first_number}–${area.last_number}`,area.code));
  employeeSelect.replaceChildren(new Option('Prüfer auswählen',''));
  for(const employee of employees){
   if(employee.active&&!employee.deleted_at)employeeSelect.add(new Option(employee.name,String(employee.id)));
  }
  const canStart=employeeSelect.options.length>1;
  $('inventory-start').disabled=!canStart;
  $('inventory-employee-hint').hidden=canStart;
 }

 function renderRounds(){
  const host=$('inventory-rounds');
  host.replaceChildren();
  if(!rounds.length){
   appendText(host,'p','Es gibt noch keine Inventurrunden.','inventory-empty');
   listStatus('');
   return;
  }
  for(const item of rounds){
   const row=document.createElement('article');
   row.className='inventory-round-row';
   const summary=document.createElement('div');
   summary.className='inventory-round-summary';
   appendText(summary,'strong',`Runde #${item.id} · ${areaLabel(item.area)}`);
   appendText(summary,'span',`${date(item.created_at)} · Prüfer: ${item.employee_name}`);
   appendText(summary,'span',`${item.checked} von ${item.total} geprüft · ${item.discrepancies} Abweichungen`);
   row.append(summary);
   const actions=document.createElement('div');
   actions.className='inventory-round-actions';
   actions.append(pdfLink(item.id,'checklist','Checkliste-PDF'));
   if(item.status==='in_progress'){
    const resume=document.createElement('button');
    resume.type='button';
    resume.textContent='Ergebnisse erfassen';
    resume.onclick=()=>loadRound(item.id);
    actions.append(resume);
   }else{
    actions.append(pdfLink(item.id,'results','Aktualisierte Checkliste-PDF'));
    const view=document.createElement('button');
    view.type='button';
    view.className='secondary';
    view.textContent='Ergebnisse ansehen';
    view.onclick=()=>loadRound(item.id);
    actions.append(view);
   }
   row.append(actions);
   host.append(row);
  }
  listStatus(`${rounds.length} Inventurrunde${rounds.length===1?'':'n'}`);
 }

 async function loadRounds(){
  rounds=await api('inventory/rounds');
  renderRounds();
 }

 function currentItem(){
  return round?.items?.[index]||null;
 }
 function currentDraft(item){
  return drafts.get(item.id)||{result:item.result||'',notes:item.notes||''};
 }
 function hasUnsavedDrafts(){
  if(!round)return false;
  return round.items.some(item=>{
   const draft=drafts.get(item.id);
   return draft&&(draft.result!==(item.result||'')||draft.notes!==(item.notes||''));
  });
 }
 function confirmDiscardDrafts(){
  return !hasUnsavedDrafts()||confirm('Ungespeicherte Inventurergebnisse verwerfen?');
 }
 function issueChoices(kind){
  if(kind==='occupied')return ['missing','wrong_set','damaged','other'];
  if(kind==='reserved')return ['unexpected','reservation_issue','other'];
  return ['unexpected','blocked','other'];
 }
 function updateProgress(){
  if(!round)return;
  const checked=round.checked||0,total=round.total||0;
  const percent=total?Math.round(checked/total*100):0;
  $('inventory-progress-text').textContent=`${checked} von ${total} geprüft`;
  $('inventory-progress-bar').style.width=percent+'%';
  const progress=$('inventory-progress-track');
  progress.setAttribute('aria-valuenow',String(percent));
  $('inventory-progress-place').textContent=currentItem()?.place||'';
 }
 function updateSelection(){
  const item=currentItem();
  if(!item)return;
  const draft=currentDraft(item);
  const isMatch=draft.result==='matches';
  const isIssue=!!draft.result&&!isMatch;
  $('inventory-match').classList.toggle('is-selected',isMatch);
  $('inventory-deviation').classList.toggle('is-selected',isIssue||deviationsOpen);
  $('inventory-save').hidden=!draft.result;
  $('inventory-save').disabled=busy||!draft.result;
  $('inventory-save').textContent=isMatch?'Ergebnis speichern und weiter':'Abweichung speichern und weiter';
  const choices=$('inventory-deviations');
  choices.hidden=!deviationsOpen;
  choices.replaceChildren();
  if(deviationsOpen){
   for(const value of issueChoices(item.expected_kind)){
    const button=document.createElement('button');
    button.type='button';
    button.className=(draft.result===value?'is-selected ':'')+'secondary';
    button.textContent=resultLabel(value,item.expected_kind);
    button.setAttribute('aria-pressed',String(draft.result===value));
    button.onclick=()=>{
     drafts.set(item.id,{...currentDraft(item),result:value});
     updateSelection();
    };
    choices.append(button);
   }
  }
 }
 function renderCard(){
  const item=currentItem();
  updateProgress();
  if(!item)return;
  const content=$('inventory-card-content');
  content.replaceChildren();
  appendText(content,'span',expectedLabel(item.expected_kind),'inventory-kind');
  appendText(content,'h3',item.place,'inventory-place');
  appendText(content,'p','Laut Reifenapp erwartet:','inventory-expected-title');
  const details=document.createElement('ul');
  details.className='inventory-expected-list';
  for(const line of itemDetails(item))appendText(details,'li',line);
  content.append(details);
  if(item.conflict)appendText(content,'p','Achtung: Der App-Bestand hat sich seit Erstellung der Checkliste geändert. Vor Abschluss bitte mit dem Papierprotokoll abgleichen.','inventory-conflict');
  const draft=currentDraft(item);
  $('inventory-note').value=draft.notes;
  $('inventory-note').disabled=busy;
  $('inventory-previous').disabled=busy||index===0;
  $('inventory-skip').disabled=busy;
  $('inventory-match').disabled=busy;
  $('inventory-deviation').disabled=busy;
  deviationsOpen=!!draft.result&&draft.result!=='matches';
  updateSelection();
  inventoryStatus(`Platz ${index+1} von ${round.items.length}. Wische nach rechts, wenn alles stimmt, oder nach links für eine Abweichung.`);
 }
 function openRoundView(){
  if(!round)return;
  $('inventory-work').hidden=false;
  $('inventory-round-meta').textContent=`Runde #${round.id} · ${areaLabel(round.area)} · ${date(round.created_at)} · Prüfer: ${round.employee_name}`;
  $('inventory-work-close').hidden=false;
  $('inventory-checklist-pdf').href=`/api/admin/inventory/rounds/${round.id}/pdf?view=checklist`;
  $('inventory-result-pdf').hidden=round.status!=='completed';
  $('inventory-result-pdf').href=`/api/admin/inventory/rounds/${round.id}/pdf?view=results`;
  updateProgress();
  if(round.status==='completed'){
   $('inventory-card').hidden=true;
   $('inventory-card-actions').hidden=true;
   $('inventory-progress').hidden=false;
   $('inventory-finish-panel').hidden=false;
   $('inventory-complete').hidden=true;
   $('inventory-result-pdf').hidden=false;
   $('inventory-finish-summary').textContent=`Abgeschlossen · ${round.checked} Plätze geprüft · ${round.discrepancies} Abweichungen · ${round.conflicts} Bestände seit Erstellung geändert. Der Bestand wurde nicht automatisch geändert.`;
   $('inventory-result-pdf').textContent='Aktualisierte Checkliste-PDF öffnen';
   inventoryStatus('');
   return;
  }
  const allChecked=round.checked===round.total;
  $('inventory-card').hidden=allChecked;
  $('inventory-card-actions').hidden=allChecked;
  $('inventory-finish-panel').hidden=!allChecked;
  $('inventory-complete').hidden=false;
  $('inventory-complete').disabled=busy||!allChecked;
  $('inventory-finish-summary').textContent=allChecked
   ?`Alle ${round.total} Lagerplätze sind geprüft${round.conflicts?`; bei ${round.conflicts} Plätzen hat sich der App-Bestand seit Erstellung geändert`:''}. Du kannst die Runde jetzt abschließen und die aktualisierte Checkliste erstellen.`
   :`${round.checked} von ${round.total} Lagerplätzen geprüft.`;
  if(!allChecked){
   if(index<0||index>=round.items.length)index=round.items.findIndex(item=>!item.result);
   if(index<0)index=0;
   renderCard();
  }
 }
 async function loadRound(id){
  if(round&&hasUnsavedDrafts()&&!confirmDiscardDrafts())return;
  try{
   round=await api(`inventory/rounds/${id}`);
   drafts.clear();
   index=round.items.findIndex(item=>!item.result);
   if(index<0)index=0;
   deviationsOpen=false;
   openRoundView();
   $('inventory-work').scrollIntoView({behavior:matchMedia('(prefers-reduced-motion: reduce)').matches?'instant':'smooth',block:'start'});
  }catch(error){inventoryStatus(error.message,true)}
 }
 function moveToNextUnchecked(){
  if(!round)return false;
  for(let offset=1;offset<round.items.length;offset++){
   const candidate=(index+offset)%round.items.length;
   if(!round.items[candidate].result){index=candidate;renderCard();return true}
  }
  return false;
 }
 async function saveCurrentResult(resultOverride=''){
  const item=currentItem();
  if(!item||busy)return;
  let draft=currentDraft(item);
  if(resultOverride){
   draft={...draft,result:resultOverride};
   drafts.set(item.id,draft);
  }
  if(!draft.result){inventoryStatus('Bitte „Stimmt“ oder eine Abweichung auswählen.',true);return}
  busy=true;
  $('inventory-save').disabled=true;
  $('inventory-match').disabled=true;
  $('inventory-deviation').disabled=true;
  $('inventory-skip').disabled=true;
  $('inventory-previous').disabled=true;
  inventoryStatus('Ergebnis wird gespeichert …');
  try{
   const updated=await api(`inventory/rounds/${round.id}/items/${item.id}`,{
    method:'POST',
    body:JSON.stringify({result:draft.result,notes:$('inventory-note').value})
   });
   round.items[index]=updated;
   drafts.delete(item.id);
   round.checked=round.items.filter(value=>!!value.result).length;
   round.discrepancies=round.items.filter(value=>value.result&&value.result!=='matches').length;
   round.conflicts=round.items.filter(value=>value.conflict).length;
   await loadRounds();
   busy=false;
   if(!moveToNextUnchecked()){
    openRoundView();
    inventoryStatus(round.checked===round.total?'Alle Lagerplätze geprüft. Bitte die Runde abschließen.':'Dieser Platz bleibt ungeprüft. Bitte später zurückkehren oder die Runde fortsetzen.');
   }
  }catch(error){
   busy=false;
   renderCard();
   inventoryStatus(error.message,true);
  }
 }
 async function completeRound(){
  if(!round||busy)return;
  busy=true;
  $('inventory-complete').disabled=true;
  inventoryStatus('Inventurrunde wird abgeschlossen …');
  try{
   round=await api(`inventory/rounds/${round.id}/complete`,{method:'POST',body:'{}'});
   await loadRounds();
   busy=false;
   openRoundView();
    inventoryStatus('Inventurrunde abgeschlossen. Die aktualisierte Checkliste ist verfügbar.');
  }catch(error){
   busy=false;
   $('inventory-complete').disabled=false;
   inventoryStatus(error.message,true);
  }
 }
 function openDeviationChoices(){
  const item=currentItem();
  if(!item||busy)return;
  deviationsOpen=true;
  const draft=currentDraft(item);
  if(draft.result==='matches')drafts.set(item.id,{...draft,result:''});
  updateSelection();
  $('inventory-deviations').scrollIntoView({behavior:'smooth',block:'nearest'});
 }

 $('inventory-start-form').addEventListener('submit',async event=>{
  event.preventDefault();
  if(busy)return;
  if(round&&!confirmDiscardDrafts())return;
  const employeeID=Number($('inventory-employee').value);
  if(!employeeID){startStatus('Bitte einen Prüfer auswählen.',true);return}
  busy=true;
  $('inventory-start').disabled=true;
  startStatus('Inventurrunde wird mit dem aktuellen Soll-Bestand vorbereitet …');
  try{
   const area=$('inventory-area').value==='*'?'':$('inventory-area').value;
   round=await api('inventory/rounds',{method:'POST',body:JSON.stringify({area,employee_id:employeeID})});
   drafts.clear();
   index=0;
   await loadRounds();
   busy=false;
   $('inventory-start').disabled=false;
   openRoundView();
   startStatus(`Runde #${round.id} mit ${round.total} Lagerplätzen vorbereitet. Die Checkliste findest du in der Rundenliste als PDF.`);
   $('inventory-work').scrollIntoView({behavior:'smooth',block:'start'});
  }catch(error){
   busy=false;
   $('inventory-start').disabled=false;
   startStatus(error.message,true);
  }
 });
 $('inventory-reload').addEventListener('click',async()=>{
  if(busy)return;
  listStatus('Inventurrunden werden geladen …');
  try{await loadRounds()}catch(error){listStatus(error.message,true)}
 });
 $('inventory-work-close').addEventListener('click',()=>{$('inventory-work').hidden=true});
 $('inventory-previous').addEventListener('click',()=>{
  if(busy||index<=0)return;
  index--;
  deviationsOpen=false;
  renderCard();
 });
 $('inventory-skip').addEventListener('click',()=>{
  if(busy)return;
  if(!moveToNextUnchecked())inventoryStatus('Es gibt keinen weiteren ungeprüften Lagerplatz. Dieser Platz bleibt offen.');
 });
 $('inventory-match').addEventListener('click',()=>saveCurrentResult('matches'));
 $('inventory-deviation').addEventListener('click',openDeviationChoices);
 $('inventory-note').addEventListener('input',()=>{
  const item=currentItem();
  if(item)drafts.set(item.id,{...currentDraft(item),notes:$('inventory-note').value});
 });
 $('inventory-save').addEventListener('click',saveCurrentResult);
 $('inventory-complete').addEventListener('click',completeRound);

 let swipeStart=null;
 $('inventory-card').addEventListener('pointerdown',event=>{
  if(event.target.closest('button,input,textarea,select')||busy)return;
  swipeStart={x:event.clientX,y:event.clientY};
 });
 $('inventory-card').addEventListener('pointerup',event=>{
  if(!swipeStart)return;
  const dx=event.clientX-swipeStart.x,dy=event.clientY-swipeStart.y;
  swipeStart=null;
  if(Math.abs(dx)<75||Math.abs(dx)<Math.abs(dy)*1.25)return;
  if(dx>0)saveCurrentResult('matches');
  else openDeviationChoices();
 });
 $('inventory-card').addEventListener('pointercancel',()=>{swipeStart=null});
 window.addEventListener('beforeunload',event=>{
  if(hasUnsavedDrafts()){event.preventDefault();event.returnValue=''}
 });

 window.inventoryAdminLoad=async()=>{
  startStatus('');
  listStatus('Inventurrunden werden geladen …');
  try{
   await Promise.all([loadAreasAndEmployees(),loadRounds()]);
  }catch(error){listStatus(error.message,true)}
 };
 window.inventoryAdminHasUnsaved=hasUnsavedDrafts;
 window.inventoryAdminReset=()=>{
  rounds=[];round=null;drafts.clear();index=0;busy=false;deviationsOpen=false;
  $('inventory-work').hidden=true;
  $('inventory-rounds').replaceChildren();
  $('inventory-area').replaceChildren();
  $('inventory-employee').replaceChildren();
 };
})();
