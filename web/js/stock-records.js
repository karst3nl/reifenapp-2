// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(()=>{
 const $=id=>document.getElementById(id);
 if(!$('stock-records-panel'))return;
 let csrf='',options=null,records=[],selected=null,saving=false,deleteTarget=null,deleting=false;
 const axleFields=[['width','Breite (mm)'],['ratio','Querschnitt (%)'],['inches','Zoll'],['load','Traglastindex'],['speed','Geschwindigkeitsindex']];
 const accessories=[['hubcaps','Radkappen'],['bolts','Andere Radschrauben/Muttern'],['lock','Felgenschloss']];
 async function api(path,init={}){
  if(!csrf){
   const session=await fetch('/api/admin/session',{cache:'no-store'});if(!session.ok)throw Error('Bitte als Administrator anmelden.');
   const data=await session.json();csrf=data.csrf||'';
  }
  const response=await fetch('/api/admin/'+path,{...init,headers:{'Content-Type':'application/json','X-CSRF-Token':csrf,...(init.headers||{})},cache:'no-store'});
  if(response.status===401){csrf='';throw Error('Sitzung abgelaufen. Bitte neu anmelden.');}
  const data=await response.json();if(!response.ok){const error=Error(data.error||'Anfrage fehlgeschlagen.');error.fields=data.fields;throw error;}return data;
 }
 function closeDialog(id){const dialog=$(id);if(dialog&&dialog.open)dialog.close();}
 function errorDetails(error){return error.fields?[...new Set(Object.values(error.fields))].join(' '):'';}
 async function loadOptions(){
  const [employeeResponse,optionsResponse]=await Promise.all([
   fetch('/api/employees',{cache:'no-store'}),
   fetch('/api/storage/options',{cache:'no-store'})
  ]);
  if(!employeeResponse.ok)throw Error('Mitarbeiterliste konnte nicht geladen werden.');
  if(!optionsResponse.ok)throw Error('Formularlisten konnten nicht geladen werden.');
  const employees=await employeeResponse.json(),fresh=await optionsResponse.json();
  options=fresh;buildForm();
  buildPlaceSelect();
  fillEmployeeSelect(employees);
 }
 function fillEmployeeSelect(employees){
  const employee=$('stock-record-employee'),previous=employee.value;
  employee.replaceChildren(new Option('Bitte wählen',''));
  for(const item of employees)employee.add(new Option(item.name,String(item.id)));
  if(previous&&employee.querySelector('option[value="'+previous+'"]'))employee.value=previous;
 }
 function setSelectOptions(element,values,empty='Bitte wählen'){
  element.replaceChildren(new Option(empty,''));for(const value of values||[])element.add(new Option(value,value));
 }
 function fillSelect(id,values,empty='Bitte wählen'){
  setSelectOptions($(id),values,empty);
 }
 function setValue(id,value){
  const element=$(id),text=String(value??'');
  if(text&&![...element.options].some(option=>option.value===text)){
   const number=Number(text.replace(',','.'));
   const match=Number.isFinite(number)?[...element.options].find(option=>option.value!==''&&Number(option.value)===number):null;
   if(match){element.value=match.value;return;}
   element.add(new Option(text,text));
  }
  element.value=text;
 }
 function fieldControl(name){
  const direct={area:'stock-record-area',number:'stock-record-number',name:'stock-record-name',plate:'stock-record-plate',brand:'stock-record-brand',model:'stock-record-model',tire_type:'stock-record-tire-type',rim_type:'stock-record-rim-type',front_depth:'stock-record-front-depth',rear_depth:'stock-record-rear-depth',notes:'stock-record-notes',employee_id:'stock-record-employee'}[name];
  if(direct)return $(direct);
  const axle=/^(front|rear)\.(width|ratio|inches|load|speed)$/.exec(name);
  if(axle)return $('stock-record-'+axle[1]+'-'+axle[2]);
  const accessory=/^(hubcaps|bolts|lock)\.(present|location)$/.exec(name);
  if(accessory)return $('stock-record-'+accessory[1]+'-'+accessory[2]);
  return null;
 }
 function errorId(control){return 'stock-record-error-'+control.id;}
 function clearFieldError(control){
  if(!control)return;
  const id=errorId(control);document.getElementById(id)?.remove();
  control.removeAttribute('aria-invalid');
  const described=(control.getAttribute('aria-describedby')||'').split(/\s+/).filter(token=>token&&token!==id);
  if(described.length)control.setAttribute('aria-describedby',described.join(' '));else control.removeAttribute('aria-describedby');
 }
 function clearFieldErrors(){
  const form=$('stock-record-form');
  for(const control of form.querySelectorAll('[aria-invalid="true"]'))clearFieldError(control);
  for(const error of form.querySelectorAll('.field-error'))error.remove();
 }
 function applyFieldErrors(fields){
  let first=null;
  for(const [name,message] of Object.entries(fields||{})){
   if(!message)continue;
   const control=fieldControl(name);
   if(!control)continue;
   clearFieldError(control);
   const id=errorId(control),error=document.createElement('span');
   error.className='field-error';error.id=id;error.textContent=message;
   const described=(control.getAttribute('aria-describedby')||'').split(/\s+/).filter(Boolean);
   if(!described.includes(id))described.push(id);
   control.setAttribute('aria-describedby',described.join(' '));
   control.setAttribute('aria-invalid','true');
   (control.closest('label')||control.parentElement)?.append(error);
   if(!first)first=control;
  }
  if(first)first.focus({preventScroll:false});
 }
 function buildPlaceSelect(){
  const area=$('stock-record-area'),previous=area.value;area.replaceChildren(new Option('Lagerort auswählen',''));
  for(const item of options.storage_areas||[]){const option=new Option(`${item.code} (${item.first_number}–${item.last_number})`,item.code);option.dataset.first=item.first_number;option.dataset.last=item.last_number;area.add(option);}
  if(previous&&[...area.options].some(option=>option.value===previous))area.value=previous;
 }
 function updatePlaceRange(reset=true){
  const area=$('stock-record-area').selectedOptions[0],number=$('stock-record-number');
  if(!area?.dataset.first){if(reset)number.value='';number.removeAttribute('min');number.removeAttribute('max');return;}
  number.min=area.dataset.first;number.max=area.dataset.last;
  if(reset||!number.value||Number(number.value)<Number(number.min)||Number(number.value)>Number(number.max))number.value=number.min;
 }
 function buildForm(){
  buildPlaceSelect();
  fillSelect('stock-record-brand',options.brand);fillSelect('stock-record-tire-type',options.tire_type);fillSelect('stock-record-rim-type',options.rim_type);
  const axles=$('stock-record-axles');axles.replaceChildren();
  for(const [axle,title] of [['front','Vorderachse'],['rear','Hinterachse']]){
   const fieldset=document.createElement('fieldset'),legend=document.createElement('legend');legend.textContent=title;fieldset.append(legend);
   const fields=document.createElement('div');fields.className='fields';
   for(const [key,label] of [...axleFields,['depth','Profiltiefe (mm)']]){
    const id='stock-record-'+axle+'-'+key,element=document.createElement('select');element.id=id;element.required=true;
    const option=key==='depth'?'depth':key;setSelectOptions(element,options[option]);
    const wrapper=document.createElement('label');wrapper.textContent=label;wrapper.append(element);fields.append(wrapper);
   }
   fieldset.append(fields);axles.append(fieldset);
  }
  const accessoryArea=$('stock-record-accessories');accessoryArea.replaceChildren();
  const withoutLabel=document.createElement('label');withoutLabel.className='check';
  const without=document.createElement('input');without.type='checkbox';without.id='stock-record-without-rims';
  without.addEventListener('change',syncAccessoryState);
  withoutLabel.append(without,document.createTextNode(' Ohne Felgen (nur 4 lose Reifen)'));
  accessoryArea.append(withoutLabel);
  const fieldset=document.createElement('fieldset'),legend=document.createElement('legend');legend.textContent='Zubehör';fieldset.append(legend);
  for(const [key,label] of accessories){
   const fields=document.createElement('div');fields.className='fields';
   const presenceLabel=document.createElement('label');presenceLabel.textContent=label;
   const presence=document.createElement('select');presence.id='stock-record-'+key+'-present';presence.required=true;
   presence.add(new Option('Bitte wählen',''));presence.add(new Option('Vorhanden','Vorhanden'));presence.add(new Option('Nicht vorhanden','Nicht vorhanden'));
   const locationLabel=document.createElement('label');locationLabel.textContent='Aufbewahrungsort';
   const location=document.createElement('select');location.id='stock-record-'+key+'-location';setSelectOptions(location,options[key+'.location']);
   const update=()=>{const noRims=$('stock-record-without-rims')?.checked,present=presence.value==='Vorhanden';location.disabled=noRims||!present;location.required=!noRims&&present;if(noRims||!present)location.value='';};
   presence.addEventListener('change',update);presenceLabel.append(presence);locationLabel.append(location);fields.append(presenceLabel,locationLabel);fieldset.append(fields);
  }
  accessoryArea.append(fieldset);
 }
 function syncAccessoryState(){
  const without=$('stock-record-without-rims');
  if(!without)return;
  const reservation=selected?.kind==='reservation',noRims=without.checked,rim=$('stock-record-rim-type');
  if(rim){rim.disabled=reservation||noRims;rim.required=!reservation&&!noRims;if(noRims)rim.value='';}
  for(const [key] of accessories){
   const presence=$('stock-record-'+key+'-present'),location=$('stock-record-'+key+'-location');
   if(!presence||!location)continue;
   if(noRims){presence.value='';location.value='';presence.disabled=true;location.disabled=true;presence.required=false;location.required=false;continue;}
   presence.disabled=reservation;
   const present=presence.value==='Vorhanden';
   location.disabled=reservation||!present;location.required=!reservation&&present;presence.required=!reservation;
  }
 }
 function occupancyVisibility(){
  const reservation=selected?.kind==='reservation';
  for(const area of document.querySelectorAll('.stock-occupancy-only')){area.hidden=reservation;for(const input of area.querySelectorAll('input,select,textarea'))input.disabled=reservation;}
  $('stock-record-brand').required=!reservation;$('stock-record-model').required=!reservation;
  syncAccessoryState();
 }
 function fillForm(record){
  selected=record;clearFieldErrors();const form=$('stock-record-form');form.hidden=false;$('stock-record-title').textContent=record.kind==='reservation'?'Reservierung bearbeiten':'Belegung bearbeiten';
  $('stock-record-subtitle').textContent=record.place+' · Revision '+record.revision+' · Lagerplatz änderbar; belegte oder reservierte Ziele werden abgewiesen.';
  $('stock-record-revision').value=record.revision;
  setValue('stock-record-area',record.input.area);
  $('stock-record-number').value=record.input.number||'';
  updatePlaceRange(false);
  for(const [id,value] of Object.entries({'stock-record-name':record.input.name,'stock-record-plate':record.input.plate,'stock-record-model':record.input.model,'stock-record-notes':record.input.notes}))$(id).value=value||'';
  setValue('stock-record-brand',record.input.brand);setValue('stock-record-tire-type',record.input.tire_type);setValue('stock-record-rim-type',record.input.rim_type);
  $('stock-record-without-rims').checked=!!record.input.without_rims;
  for(const axle of ['front','rear'])for(const [key] of axleFields)setValue('stock-record-'+axle+'-'+key,record.input[axle]?.[key]);
  setValue('stock-record-front-depth',record.input.front_depth);setValue('stock-record-rear-depth',record.input.rear_depth);
  for(const [key] of accessories){const accessory=record.input[key]||{present:false,location:''};setValue('stock-record-'+key+'-present',accessory.present?'Vorhanden':'Nicht vorhanden');setValue('stock-record-'+key+'-location',accessory.location);}
  const employee=$('stock-record-employee'),employeeID=String(record.input.employee_id||0),employeeKnown=employeeID!=='0'&&employee.querySelector('option[value="'+employeeID+'"]');
  employee.value=employeeKnown?employeeID:'';
  occupancyVisibility();
  $('stock-record-form-status').textContent=employeeID!=='0'&&!employeeKnown?'Der bisherige Mitarbeiter ist nicht mehr aktiv. Bitte einen aktiven Mitarbeiter auswählen.':'';
  $('stock-record-dialog').showModal();
  $('stock-record-name').focus({preventScroll:true});
 }
 function renderRecords(){
  const query=$('stock-record-filter').value.trim().toLowerCase(),body=$('stock-records-list');body.replaceChildren();
  const filtered=records.filter(record=>[record.place,record.input.name,record.input.plate,record.car,record.input.notes||'',record.kind].join(' ').toLowerCase().includes(query));
  if(!filtered.length){const row=document.createElement('tr'),cell=document.createElement('td');cell.colSpan=7;cell.textContent='Keine aktiven Bestände gefunden.';row.append(cell);body.append(row);return;}
  for(const record of filtered){
   const row=document.createElement('tr');for(const value of [record.place,record.input.name,record.input.plate,record.car]){const cell=document.createElement('td');cell.textContent=value;row.append(cell);}
   const note=document.createElement('td');note.className='stock-record-note';note.textContent=record.input.notes||'–';if(record.input.notes)note.title=record.input.notes;row.append(note);
   for(const value of [record.kind==='reservation'?'Reservierung':'Belegung']){const cell=document.createElement('td');cell.textContent=value;row.append(cell);}
   const cell=document.createElement('td'),actions=document.createElement('div');actions.className='stock-actions';
   const button=document.createElement('button');button.type='button';button.className='secondary';button.textContent='Bearbeiten';button.addEventListener('click',()=>fillForm(record));
   const remove=document.createElement('button');remove.type='button';remove.className='danger stock-delete-open';remove.textContent='×';remove.title='Bestand löschen';remove.setAttribute('aria-label','Bestand '+record.place+' löschen');remove.addEventListener('click',()=>openDelete(record));
   actions.append(button,remove);cell.append(actions);row.append(cell);body.append(row);
  }
 }
 function openDelete(record){
  deleteTarget=record;
  $('stock-delete-summary').textContent=record.place+' · '+record.input.name+' · '+record.input.plate+' · '+(record.kind==='reservation'?'Reservierung':'Belegung');
  $('stock-delete-reason').value='';$('stock-delete-status').textContent='';$('stock-delete-status').classList.remove('error');
  $('stock-delete-dialog').showModal();
  $('stock-delete-reason').focus();
 }
 async function loadCorrections(){
  const corrections=await api('stock-corrections'),body=$('stock-corrections-list');body.replaceChildren();
  if(!corrections.length){const row=document.createElement('tr'),cell=document.createElement('td');cell.colSpan=5;cell.textContent='Noch keine Admin-Korrekturen gespeichert.';row.append(cell);body.append(row);return;}
  for(const correction of corrections){const row=document.createElement('tr');for(const value of [new Date(correction.corrected_at).toLocaleString('de-DE'),correction.place,correction.name,correction.plate,correction.summary]){const cell=document.createElement('td');cell.textContent=value;row.append(cell);}body.append(row);}
 }
 async function loadDeletions(){
  const deletions=await api('stock-deletions'),body=$('stock-deletions-list');body.replaceChildren();
  if(!deletions.length){const row=document.createElement('tr'),cell=document.createElement('td');cell.colSpan=6;cell.textContent='Noch keine Löschungen gespeichert.';row.append(cell);body.append(row);return;}
  for(const item of deletions){
   const row=document.createElement('tr');for(const value of [new Date(item.deleted_at).toLocaleString('de-DE'),item.place,item.name,item.plate,item.reason||'–']){const cell=document.createElement('td');cell.textContent=value;row.append(cell);}
   const cell=document.createElement('td');
   if(item.restored_at){cell.textContent='Wiederhergestellt am '+new Date(item.restored_at).toLocaleString('de-DE');}
   else{const button=document.createElement('button');button.type='button';button.className='secondary stock-restore';button.textContent='Rückgängig';button.addEventListener('click',()=>restoreDeletion(item,button));cell.append(button);}
   row.append(cell);body.append(row);
  }
 }
 async function restoreDeletion(item,button){
  const status=$('stock-deletions-status');status.classList.remove('error');status.textContent='Löschung wird rückgängig gemacht …';button.disabled=true;
  try{
   const result=await api('stock-deletions/'+item.id+'/restore',{method:'POST',body:'{}'});
   const restored=result.restored||{};
   const [fresh]=await Promise.all([api('stock-records'),loadDeletions()]);
   records=fresh;renderRecords();
   status.classList.remove('error');status.textContent='Bestand '+(restored.place||item.place)+' wiederhergestellt.';
  }
  catch(error){
   status.textContent=error.message;status.classList.add('error');
   try{await loadDeletions();}catch(loadError){/* ursprüngliche Meldung behalten */}
  }
  finally{button.disabled=false;}
 }
 async function load(){
  $('stock-records-status').classList.remove('error');$('stock-records-status').textContent='Bestände werden geladen …';
  try{await loadOptions();const [fresh]=await Promise.all([api('stock-records'),loadCorrections(),loadDeletions()]);records=fresh;renderRecords();$('stock-records-status').textContent=records.length+' aktive Bestände.';if(selected){const current=records.find(record=>record.claim_id===selected.claim_id);if(current)selected=current;}}
  catch(error){$('stock-records-status').textContent=error.message;$('stock-records-status').classList.add('error');}
 }
 function inputValue(id){return $(id).value.trim();}
 $('stock-record-filter').addEventListener('input',renderRecords);
 $('stock-record-area').addEventListener('change',()=>updatePlaceRange(true));
 $('stock-records-reload').addEventListener('click',load);
 $('stock-record-dialog-close').addEventListener('click',()=>{selected=null;$('stock-record-form').hidden=true;closeDialog('stock-record-dialog');});
 $('stock-record-cancel').addEventListener('click',()=>{selected=null;$('stock-record-form').hidden=true;closeDialog('stock-record-dialog');});
 $('stock-record-dialog').addEventListener('close',()=>{selected=null;});
 $('stock-record-form').addEventListener('input',event=>clearFieldError(event.target));
 $('stock-record-form').addEventListener('change',event=>clearFieldError(event.target));
 $('stock-delete-dialog-close').addEventListener('click',()=>closeDialog('stock-delete-dialog'));
 $('stock-delete-cancel').addEventListener('click',()=>closeDialog('stock-delete-dialog'));
 $('stock-delete-dialog').addEventListener('close',()=>{deleteTarget=null;$('stock-delete-reason').value='';$('stock-delete-status').textContent='';$('stock-delete-status').classList.remove('error');});
 $('stock-record-form').addEventListener('submit',async event=>{
  event.preventDefault();clearFieldErrors();if(!selected||saving||!event.currentTarget.reportValidity())return;
  const input={area:inputValue('stock-record-area'),number:Number(inputValue('stock-record-number')),name:inputValue('stock-record-name'),plate:inputValue('stock-record-plate'),brand:inputValue('stock-record-brand'),model:inputValue('stock-record-model'),tire_type:'',rim_type:'',without_rims:false,front:{},rear:{},front_depth:'',rear_depth:'',hubcaps:{present:false,location:''},bolts:{present:false,location:''},lock:{present:false,location:''},mechanic:selected.input.mechanic||'',notes:inputValue('stock-record-notes')},answers={};
  if(selected.kind!=='reservation'){
   input.tire_type=inputValue('stock-record-tire-type');input.without_rims=$('stock-record-without-rims').checked;
   for(const axle of ['front','rear'])for(const [key] of axleFields)input[axle][key]=inputValue('stock-record-'+axle+'-'+key);
   input.front_depth=inputValue('stock-record-front-depth');input.rear_depth=inputValue('stock-record-rear-depth');
   if(input.without_rims){for(const [key] of accessories)answers[key]=true;}
   else{input.rim_type=inputValue('stock-record-rim-type');for(const [key] of accessories){const present=inputValue('stock-record-'+key+'-present');answers[key]=!!present;input[key]={present:present==='Vorhanden',location:inputValue('stock-record-'+key+'-location')};}}
  }
  input.employee_id=Number(inputValue('stock-record-employee')||0);
  saving=true;$('stock-record-save').disabled=true;$('stock-record-form-status').classList.remove('error');$('stock-record-form-status').textContent='Änderung wird gespeichert …';
  try{const updated=await api('stock-records/'+selected.claim_id,{method:'POST',body:JSON.stringify({revision:selected.revision,input,answers})});selected=null;$('stock-record-form').hidden=true;closeDialog('stock-record-dialog');$('stock-records-status').classList.remove('error');$('stock-records-status').textContent='Bestand '+updated.place+' gespeichert und im Korrekturprotokoll dokumentiert.';const [fresh]=await Promise.all([api('stock-records'),loadCorrections(),loadDeletions()]);records=fresh;renderRecords();}
  catch(error){const details=errorDetails(error);applyFieldErrors(error.fields);$('stock-record-form-status').textContent=error.message+(details?' '+details:'');$('stock-record-form-status').classList.add('error');}
  finally{saving=false;$('stock-record-save').disabled=false;}
 });
 $('stock-delete-confirm').addEventListener('click',async()=>{
  if(!deleteTarget||deleting)return;
  const target=deleteTarget;deleting=true;$('stock-delete-confirm').disabled=true;$('stock-delete-status').classList.remove('error');$('stock-delete-status').textContent='Löschung wird gespeichert …';
  try{const result=await api('stock-records/'+target.claim_id+'/delete',{method:'POST',body:JSON.stringify({revision:target.revision,reason:$('stock-delete-reason').value.trim()})});const deleted=result.deleted||target;closeDialog('stock-delete-dialog');const [fresh]=await Promise.all([api('stock-records'),loadCorrections(),loadDeletions()]);records=fresh;renderRecords();$('stock-records-status').classList.remove('error');$('stock-records-status').textContent='Bestand '+(deleted.place||target.place)+' gelöscht. Die Historie bleibt erhalten'+(fresh.some(record=>record.place===(deleted.place||target.place)&&record.claim_id!==target.claim_id)?'; der Platz ist weiterhin durch einen anderen Eintrag belegt.':' und der Platz ist wieder frei.');}
  catch(error){const details=errorDetails(error);$('stock-delete-status').textContent=error.message+(details?' '+details:'');$('stock-delete-status').classList.add('error');}
  finally{deleting=false;$('stock-delete-confirm').disabled=false;}
 });
 window.stockRecordsLoad=load;
 window.stockRecordsReset=()=>{csrf='';records=[];selected=null;deleteTarget=null;closeDialog('stock-record-dialog');closeDialog('stock-delete-dialog');$('stock-record-form').hidden=true;clearFieldErrors();$('stock-records-list').replaceChildren();$('stock-corrections-list').replaceChildren();$('stock-deletions-list').replaceChildren();$('stock-records-status').textContent='';$('stock-record-form-status').textContent='';$('stock-delete-status').textContent='';$('stock-deletions-status').textContent='';$('stock-deletions-status').classList.remove('error');};
})();
