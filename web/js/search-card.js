// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
function warningIcon(){
  const ns='http://www.w3.org/2000/svg',icon=document.createElementNS(ns,'svg');
  for(const [key,value] of Object.entries({viewBox:'0 0 24 24',width:'20',height:'20',fill:'none',stroke:'currentColor','stroke-width':'2','stroke-linecap':'round','stroke-linejoin':'round','aria-hidden':'true'}))icon.setAttribute(key,value);
  for(const d of ['M12 3 2 21h20L12 3Z','M12 9v5','M12 17h.01']){const path=document.createElementNS(ns,'path');path.setAttribute('d',d);icon.append(path)}return icon;
}
const ACCESSORIES=[['hubcaps','Radkappen','RADKAPPEN'],['bolts','Radschrauben','RADSCHRAUBEN'],['lock','Felgenschloss','FELGENSCHLOSS']];
function accessoryRows(item){
  const data=item?.details||{},csv=new Map();
  for(const field of data.import?.fields||[]){
    if(!field||field.missing)continue;
    const column=String(field.column||'').trim().toUpperCase();
    if(!column||csv.has(column))continue;
    csv.set(column,String(field.value??'').trim());
  }
  return ACCESSORIES.map(([key,label,column])=>{
    const accessory=data.accessories?.[key],raw=csv.get(column)||'';
    const native=accessory?(accessory.present?'Vorhanden · Lagerort: '+(accessory.location||'Nicht erfasst'):'Nicht vorhanden'):'';
    let detail=native;
    if(!detail)detail=raw?`Nicht erfasst (CSV: ${raw})`:'';
    else if(raw&&!native.toLowerCase().includes(raw.toLowerCase()))detail+=` (CSV: ${raw})`;
    return {label,detail};
  });
}

function safeDocumentUrl(value){
  try{
    const url=new URL(String(value||''),location.origin);
    if(url.origin!==location.origin||!url.pathname.endsWith('.pdf'))return '';
    if(!url.pathname.startsWith('/api/receipts/')&&!url.pathname.startsWith('/api/labels/'))return '';
    return url.href;
  }catch{return ''}
}
async function enqueueManualPrint(url,label,button,status){
  if(button.disabled)return;
  button.disabled=true;
  status.classList.remove('is-error');
  status.textContent=label+' wird in die interne Druckwarteschlange eingereiht …';
  try{
    const response=await fetch(url,{method:'POST',headers:{'Content-Type':'application/json'},body:'{}',cache:'no-store'});
    let data={};try{data=await response.json()}catch{}
    if(!response.ok)throw Error(data?.error||label+' konnte nicht vorgemerkt werden.');
    status.textContent=data?.message||label+' wurde vorgemerkt.';
    window.dispatchEvent(new CustomEvent('workshop-data-changed'));
  }catch(error){
    status.textContent=error.message||label+' konnte nicht vorgemerkt werden.';
    status.classList.add('is-error');
  }finally{button.disabled=false;}
}
function searchCard(item,showActions=false){
  const card=document.createElement('article');card.className='result search-result';
  const data=item?.details||{};
  const header=document.createElement('div');header.className='result-summary';
  const info=document.createElement('div');info.className='result-info';
  const title=document.createElement('strong');
  const identity=[item.name||'Ohne Kundenzuordnung',item.plate,item.car].filter(Boolean);
  if(item.source==='legacy'&&!item.plate&&!item.car)identity.push('Keine Fahrzeugangaben im Altbestand');
  if(item.place){const place=document.createElement('span');place.className='result-place place-badge';place.textContent=item.place;title.append(place,document.createTextNode(' · '));}
  title.append(document.createTextNode(identity.join(' · ')));
  const event=document.createElement('small');
  const labels={storage:'Neueinlagerung',wheel_change:'Radwechsel',reservation:'Reservierung',release:'Auslagerung',relocation:'Umlagerung',imported:item.details?.import?.operation||'Altvorgang'};
  const state=item.source==='csv'?(item.active?(item.kind==='reservation'?'CSV-Import · Reserviert':'CSV-Import · Eingelagert'):'CSV-Archiv · historischer Vorgang'):item.operation==='release'?'Ausgelagert':item.active?(item.kind==='reservation'?'Reserviert':'Eingelagert'):item.status==='converted'?'In Einlagerung umgewandelt':'Abgeschlossen';
  const date=new Date(item.date),stamp=Number.isNaN(date.getTime())?'Zeitpunkt unbekannt':date.toLocaleString('de-DE');
  const tireType=String(data.tire_type||'').trim();
  event.textContent=`${labels[item.operation]||'Vorgang'} · ${state} · ${stamp}${item.source==='legacy'?' · Altbestand':''}${tireType?' · Reifenart: '+tireType:''}`;
  info.append(title);if(item.source==='csv'){const badge=document.createElement('span');badge.className='csv-badge';badge.textContent='CSV-Import';info.append(badge)}info.append(event);
  const pdfUrl=safeDocumentUrl(item.pdf_url),labelUrl=safeDocumentUrl(item.label_url);
  const eventID=String(item.event_id||'');
  const canPrintEvent=/^[1-9]\d*$/.test(eventID)&&item.source!=='csv';
  const printActions=document.createElement('div');printActions.className='search-result-print-actions';
  const printStatus=document.createElement('span');printStatus.className='result-print-feedback';printStatus.setAttribute('role','status');printStatus.setAttribute('aria-live','polite');
  const addPrintButton=(kind,text)=>{
    const button=document.createElement('button');button.type='button';button.textContent=text;
    button.addEventListener('click',()=>enqueueManualPrint(`/api/${kind==='label'?'labels':'receipts'}/events/${encodeURIComponent(eventID)}/print`,text,button,printStatus));
    printActions.append(button);
  };
  if(pdfUrl){const link=document.createElement('a');link.href=pdfUrl;link.target='_blank';link.rel='noopener noreferrer';link.textContent='Beleg als PDF';info.append(link);}
  if(labelUrl){const link=document.createElement('a');link.href=labelUrl;link.target='_blank';link.rel='noopener noreferrer';link.textContent='Etikett als PDF';if(pdfUrl)info.append(document.createTextNode(' · '));info.append(link);}
  if(canPrintEvent&&pdfUrl)addPrintButton('receipt','Beleg manuell drucken');
  if(canPrintEvent&&labelUrl)addPrintButton('label','Etikett manuell drucken');
  if(printActions.childElementCount)printActions.append(printStatus);
  header.append(info);
  if(showActions&&item.active&&item.kind==='occupancy'){
    const actions=document.createElement('div');actions.className='search-result-actions';
    const placeParams=(place,claimID)=>{
      const match=/^(.+)\.(\d+)$/.exec(String(place||''));
      if(!match)return '';
      return '?area='+encodeURIComponent(match[1])+'&number='+encodeURIComponent(match[2])+(Number(claimID)>0?'&claim_id='+encodeURIComponent(claimID):'');
    };
    const wheelChange=document.createElement('button');wheelChange.type='button';wheelChange.textContent='Radwechsel';
    wheelChange.addEventListener('click',()=>window.location.assign('/wheel-change.html'+placeParams(item.place)));
    const release=document.createElement('button');release.type='button';release.textContent='Auslagerung';
    release.addEventListener('click',()=>window.location.assign('/release.html'+placeParams(item.place,item.claim_id)));
    actions.append(wheelChange,release);header.append(actions);
  }
  card.append(header);
  if(printActions.childElementCount)card.append(printActions);
  const warnings=document.createElement('div');warnings.className='result-warnings';
  const warn=(text,kind)=>{const row=document.createElement('p');row.className='result-warning '+kind;const label=document.createElement('span');label.textContent=text;row.append(warningIcon(),label);warnings.append(row)};
  if(data.notes?.trim())warn('Reifenwarnung: '+data.notes,'notes-warning');
  for(const warning of item.tread_warnings||[]){
    warn(`Profiltiefe ${warning.axle}: ${warning.depth.toLocaleString('de-DE')} mm – niedrig (Warnschwelle ≤ ${warning.threshold} mm für ${data.tire_type}).`,'depth-warning');
  }
  if(warnings.childElementCount)card.append(warnings);
  const details=document.createElement('details');details.className='result-details';
  const summary=document.createElement('summary'),label=document.createElement('span');label.textContent='Alle Daten anzeigen';
  const arrow=document.createElement('span');arrow.className='result-chevron';arrow.textContent='⌄';arrow.setAttribute('aria-hidden','true');summary.append(label,arrow);
  details.addEventListener('toggle',()=>{label.textContent=details.open?'Details schließen':'Alle Daten anzeigen'});
  const grid=document.createElement('dl');grid.className='result-data';
  const add=(key,value)=>{const group=document.createElement('div'),term=document.createElement('dt'),description=document.createElement('dd');term.textContent=key;description.textContent=value===undefined||value===null||value===''?'Nicht erfasst':String(value);group.append(term,description);grid.append(group)};
  const size=axle=>{if(!axle||![axle.width,axle.ratio,axle.inches,axle.load,axle.speed].some(Boolean))return '';return `${axle.width||'?'}/${axle.ratio||'?'} R${axle.inches||'?'} ${axle.load||'?'}${axle.speed||'?'}${[axle.width,axle.ratio,axle.inches,axle.load,axle.speed].every(Boolean)?'':' (unvollständig)'}`};
  const depth=value=>typeof value==='string'&&value.trim()!==''?value.replace('.',',')+' mm':'';
  add('Kunde',item.name);add('Kennzeichen',item.plate);add('Fahrzeug',item.car);add('Marke',data.brand);add('Modell',data.model);add('Lagerplatz',item.place);if(data.relocation){add('Umlagerung von',data.relocation.from_place);add('Umlagerung nach',data.relocation.to_place)}add('Vorgang',labels[item.operation]);add('Status',state);add('Zeitpunkt',stamp);add('Reifenart',data.tire_type);add('Felgenart',data.without_rims?'Ohne Felgen (nur Reifen)':data.rim_type);
  add('Reifendaten Vorderachse',size(data.front));add('Reifendaten Hinterachse',size(data.rear));add('Profiltiefe Vorderachse',depth(data.front_depth));add('Profiltiefe Hinterachse',depth(data.rear_depth));
  for(const accessory of accessoryRows(item))add(accessory.label,accessory.detail);
  add('Mitarbeiter',item.employee);add('Hinweise',data.notes);if(data.release_notes?.trim())add('Hinweise zur Auslagerung',data.release_notes);add('Historieneintrag',item.event_id);
  if(item.source==='csv')add('Datenstand',item.active?'Aus CSV importierter aktueller Bestand. Neue Vorgänge werden mit der neuen App erfasst.':'Importierter historischer CSV-Vorgang ohne aktuelle Lagerbelegung.');
  else if(item.source==='legacy')add('Datenstand','Altbestand: Nicht mehr vorhandene Angaben können nicht rekonstruiert werden.');
  else add('Datenstand','Gespeicherte Angaben zu diesem Vorgang.');
  details.append(summary,grid);
  if(data.import){
   add('CSV-Datei',data.import.filename);add('Originalzeile',data.import.line);add('Importiert am',new Date(data.import.imported_at).toLocaleString('de-DE'));
   const original=document.createElement('details');original.className='csv-original';const heading=document.createElement('summary');heading.textContent='Alle CSV-Originalwerte anzeigen';original.append(heading);
   const fields=document.createElement('dl');fields.className='result-data';
   for(const field of data.import.fields||[]){const group=document.createElement('div'),term=document.createElement('dt'),value=document.createElement('dd');term.textContent=field.column;value.textContent=field.missing?'In dieser Zeile nicht enthalten':field.value||'(leer)';group.append(term,value);fields.append(group)}
   original.append(fields);details.append(original);
   if(data.import.warnings?.length){const notes=document.createElement('ul');notes.className='csv-notes';for(const warning of data.import.warnings){const entry=document.createElement('li');entry.textContent=warning;notes.append(entry)}details.append(notes)}
  }
  card.append(details);return card;
}
