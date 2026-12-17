// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(()=>{
 const $=id=>document.getElementById(id),clone=x=>JSON.parse(JSON.stringify(x));
 let csrf='',state=null,defaults=null,values={},fields=[],selected='',dirty=false,undo=[],redo=[],drag=null,previewURL='',counter=0,busy=false,loadGeneration=0;
 const status=(message,error=false)=>{$('editor-status').textContent=message;$('editor-status').classList.toggle('error',error)};
  async function api(path,options={}){
   const headers={...(options.form?{}:{'Content-Type':'application/json'}),...(options.headers||{})};if(csrf)headers['X-CSRF-Token']=csrf;
   let response;try{response=await fetch('/api/admin/'+path,{...options,headers,cache:'no-store'})}catch{throw Error('Verbindung zum Server fehlgeschlagen. Bitte erneut versuchen.');}
   if(response.status===401&&path!=='login'){showLogin();$('login-status').textContent='Sitzung abgelaufen. Bitte neu anmelden.';throw Error('Sitzung abgelaufen. Bitte neu anmelden.');}
   if(!response.ok){let data;try{data=await response.json()}catch{}const error=Error(data?.error||'Anfrage fehlgeschlagen.');error.status=response.status;throw error;}
   if(options.download){const match=/filename="([a-zA-Z0-9._-]+)"/.exec(response.headers.get('Content-Disposition')||'');return {blob:await response.blob(),filename:match?.[1]||'reifenapp-backup.zip'};}
   return options.pdf?response.blob():response.json();
  }
  window.reifenappAdminAPI=api;
  function hideSections(){for(const id of ['admin-nav','overlay-panel','areas-panel','inventory-panel','stock-records-panel','employees-panel','season-panel','achievements-panel','backup-panel','import-panel','labels-panel','document-print-panel','accessories-panel','vehicle-panel','updates-panel','system-panel','editor'])$(id).hidden=true;}
  function showLogin(){if(labelURL){URL.revokeObjectURL(labelURL);labelURL=''}window.stockRecordsReset?.();window.inventoryAdminReset?.();resetEmployeeForm();resetStartPageState();resetAchievementForm();achievements=[];$('label-preview-frame').removeAttribute('src');$('label-preview-frame').hidden=true;clearCSVImport();clearBackupLink();hideSections();document.body.classList.remove('editor-focus','admin-authenticated');$('editor-back').hidden=true;loadGeneration++;overlayGeneration++;startGeneration++;achievementGeneration++;overlayRevision=0;overlayDirty=false;seasonDirty=false;documentPrintDirty=false;areaDirty=false;labelDirty=false;accessoryDirty=false;vehicleDirty=false;softwareRepoDirty=false;employeeDirty=false;$('area-form').hidden=true;$('area-form').reset();csrf='';$('password-form').reset();$('password').value='';$('login-panel').hidden=false;$('editor').hidden=true;$('logout').hidden=true;$('change-password').hidden=true;$('password-panel').hidden=true;if(previewURL){URL.revokeObjectURL(previewURL);previewURL=''}$('pdf-preview').removeAttribute('src');}
 function selectedElement(){return state?.template.elements.find(e=>e.id===selected)}
 function remember(){undo.push(clone(state.template));if(undo.length>80)undo.shift();redo=[];dirty=true;}
 function round(n){return Math.round(n*100)/100}
 function gridStep(){return Number($('grid').value)}
 function snap(value,step){return step>0?round(Math.round(value/step)*step):round(value)}
 function gridNext(value,direction,multiple=1){const step=gridStep();if(!step)return value+direction*(multiple===2?2:0.5);const index=direction>0?Math.floor(value/step+1e-6)+multiple:Math.ceil(value/step-1e-6)-multiple;return round(index*step)}
 function fitZoom(){const scroll=$('paper-scroll');if(!scroll)return 1;const width=scroll.clientWidth-36,height=scroll.clientHeight-36;if(width<=0||height<=0)return 1;const paperWidth=210*96/25.4,paperHeight=297*96/25.4;return Math.min(1.6,Math.max(0.25,Math.min(width/paperWidth,height/paperHeight)))}
 function effectiveZoom(){return $('zoom').value==='fit'?fitZoom():Number($('zoom').value)||1}
 function fitWorkspaceHeight(){
  const scroll=$('paper-scroll'),workspace=scroll?.closest('.workspace');
  if(!scroll||!workspace||$('editor').hidden)return;
  if(document.body.classList.contains('editor-focus')){workspace.style.removeProperty('--workspace-height');return}
  const top=Math.max(0,scroll.getBoundingClientRect().top);
  const available=Math.max(320,Math.round(document.documentElement.clientHeight-top-20));
  workspace.style.setProperty('--workspace-height',available+'px');
 }
 function updateGrid(){const step=gridStep();$('paper').classList.toggle('with-grid',step>0);$('paper').style.setProperty('--grid-step',step+'mm');$('paper').style.setProperty('--grid-line',(1/effectiveZoom())+'px');}
 function alignPosition(e){const step=gridStep();e.x=snap(e.x,step);e.y=snap(e.y,step);bounded(e);}
 function bounded(e){e.width=round(Math.min(210,Math.max(1,e.width)));e.height=round(Math.min(297,Math.max(1,e.height)));e.x=round(Math.max(0,Math.min(210-e.width,e.x)));e.y=round(Math.max(0,Math.min(297-e.height,e.y)));}
 function textFor(e){return (e.text+(e.type==='field'?(values[e.field]||''):'' )).replace(/\s+/g,' ').trim()}
 function paint(){
  if(!state)return;const paper=$('paper');paper.replaceChildren();
  for(const e of state.template.elements){
   const node=document.createElement('div');node.className='item'+(e.id===selected?' selected':'');node.dataset.id=e.id;node.tabIndex=0;node.setAttribute('role','button');node.setAttribute('aria-label',e.type==='field'?(fields.find(f=>f.key===e.field)?.label||e.field):e.text||e.type);
   Object.assign(node.style,{left:e.x+'mm',top:e.y+'mm',width:e.width+'mm',height:e.height+'mm',fontSize:e.font_size+'pt',fontWeight:e.bold?'700':'400',textAlign:{L:'left',C:'center',R:'right'}[e.align],color:e.color});
   if(e.type==='line'){node.classList.add('line-item');const line=document.createElement('div');line.className='line-mark';line.style.borderTop=`${e.stroke}mm solid ${e.color}`;node.append(line)}
   else if(e.type==='image'){const image=document.createElement('img');image.src=e.image;image.alt='Firmenlogo';image.draggable=false;image.className='logo-image';node.append(image)}
   else if(e.type==='box'){node.style.background=e.background;node.style.border=`${e.stroke}mm solid ${e.color}`}
   else{node.textContent=textFor(e)}
   if(e.id===selected){const handle=document.createElement('span');handle.className='resize-handle';handle.setAttribute('aria-hidden','true');node.append(handle)}
   paper.append(node);
   if(e.type==='text'||e.type==='field'){
    let size=e.font_size;while(node.scrollHeight>node.clientHeight+1&&size>6){size-=0.5;node.style.fontSize=size+'pt'}
    node.title=node.scrollHeight>node.clientHeight+1?'Textfeld zu klein – in PDF-Vorschau prüfen.':'';
   }
  }
  properties();$('undo').disabled=!undo.length;$('redo').disabled=!redo.length;
  $('revision').textContent=(state.enabled?'Eigenes Layout aktiv':'Standardbeleg aktiv')+' · Revision '+state.revision+(dirty?' · Ungespeichert':'');
 }
 function properties(){const e=selectedElement();$('properties').hidden=!e;$('selection-hint').hidden=!!e;if(!e)return;
  for(const key of ['text','field','x','y','width','height','font_size','align','color','background','stroke'])$('prop-'+key).value=e[key];$('prop-bold').checked=e.bold;
  $('prop-field').disabled=e.type!=='field';for(const key of ['text','font_size','align','bold'])$('prop-'+key).disabled=e.type==='line'||e.type==='box'||e.type==='image';$('prop-background').disabled=e.type!=='box';$('prop-color').disabled=e.type==='image';$('prop-stroke').disabled=e.type==='image';
 }
 function zoom(){const value=$('zoom').value,z=effectiveZoom();$('paper-scroll').classList.toggle('is-fit',value==='fit');$('paper').style.transform=`scale(${z})`;$('paper-holder').style.width=210*96/25.4*z+'px';$('paper-holder').style.height=297*96/25.4*z+'px';updateGrid();}
 async function load(){
  const operation=$('operation').value,generation=++loadGeneration;const [data,sample]=await Promise.all([api('layout?operation='+operation),api('values?operation='+operation)]);
  if(generation!==loadGeneration||$('operation').value!==operation)return;state=data.layout;defaults=data.default;values=sample;selected='';dirty=false;undo=[];redo=[];paint();zoom();updateGrid();status('Elemente ziehen oder links hinzufügen. Die Vorschau nutzt die aktuellen Belegdaten.');
 }
 async function enter(){
   $('login-panel').hidden=true;$('password-panel').hidden=true;$('admin-nav').hidden=false;$('logout').hidden=false;$('change-password').hidden=false;document.body.classList.add('admin-authenticated');
  fields=await api('fields');for(const id of ['palette-field','prop-field']){$(id).replaceChildren();for(const f of fields)$(id).add(new Option(f.label,f.key))}
  if(state&&dirty){$('operation').value=state.operation;const [data,sample]=await Promise.all([api('layout?operation='+state.operation),api('values?operation='+state.operation)]);defaults=data.default;values=sample;paint();zoom();status('Sitzung erneuert. Ungespeicherter Entwurf bleibt geöffnet.');}else{await load();}await document.fonts.load('12px Receipt');await document.fonts.load('bold 12px Receipt');paint();await selectSection(activeSection);
 }
  let activeSection='areas',areaRevision=0,areaSaving=false,areaDirty=false,areaGeneration=0,overlayRevision=0,overlaySaving=false,overlayDirty=false,overlayGeneration=0,backupSaving=false,backupURL='',importBusy=false,importHash='',labelConfig=null,labelFields={},labelDefault=null,labelDirty=false,labelBusy=false,labelURL='',accessorySaving=false,accessoryDirty=false,accessoryRevision=0,vehicleSaving=false,vehicleDirty=false,vehicleRevision=0,softwareUpdateBusy=false,softwareUpdateRunning=false,softwareUpdateState='',softwareUpdateInfo=null,softwareUpdatePoll=null,softwareRepoRevision=0,softwareRepoDirty=false,employeeSaving=false,employeeEditing=0,employeeDirty=false,employeeList=[],employeeAllReport=null,employeeSeasonReport=null,employeeCurrentStat=null,employeeCurrentSeasonStat=null,seasonRevision=0,seasonDirty=false,seasonSaving=false,seasonGeneration=0,documentPrintConfig=null,documentPrintDirty=false,documentPrintSaving=false,documentPrintGeneration=0,documentPrintAvailable=false,systemMetricsRevision=0,systemMetricsSaving=false,systemMetricsGeneration=0;
 const areaMessage=(text,error=false)=>{$('area-status').textContent=text;$('area-status').classList.toggle('error',error)};
 async function selectSection(section){
     if(busy||areaSaving||overlaySaving||backupSaving||importBusy||labelBusy||accessorySaving||vehicleSaving||softwareUpdateBusy||employeeSaving||startSaving||achievementSaving||seasonSaving||documentPrintSaving||systemMetricsSaving)return;
    if(activeSection==='pdf'&&section!=='pdf'&&dirty){
      if(!confirm('Ungespeicherte PDF-Änderungen verwerfen?'))return;
      try{await load()}catch(error){status(error.message,true);return}
    }
    if(section!==activeSection&&overlayDirty&&!confirm('Ungespeicherte Overlay-Farben verwerfen?'))return;
    if(section==='overlay'&&section===activeSection&&overlayDirty&&!confirm('Ungespeicherte Overlay-Farben verwerfen?'))return;
    if(section!==activeSection&&startDirty&&!confirm('Ungespeicherte Startseiten-Buttons verwerfen?'))return;
    if(section==='overlay'&&section===activeSection&&startDirty&&!confirm('Ungespeicherte Startseiten-Buttons verwerfen?'))return;
    if(section!==activeSection&&achievementDirty&&!confirm('Ungespeicherte Erfolgsänderung verwerfen?'))return;
    if(section==='achievements'&&section===activeSection&&achievementDirty&&!confirm('Ungespeicherte Erfolgsänderung verwerfen?'))return;
    if(section!==activeSection&&accessoryDirty&&!confirm('Ungespeicherte Zubehörlisten verwerfen?'))return;
    if(section!==activeSection&&vehicleDirty&&!confirm('Ungespeicherte Fahrzeughersteller verwerfen?'))return;
    if(section!==activeSection&&softwareRepoDirty&&!confirm('Ungespeichertes GitHub-Repository verwerfen?'))return;
  if(section!==activeSection&&labelDirty&&!confirm('Ungespeicherte Etikettenänderungen verwerfen?'))return;
  if(section!==activeSection&&documentPrintDirty&&!confirm('Ungespeicherte Belegdruck-Einstellungen verwerfen?'))return;
  if(section!==activeSection&&seasonDirty&&!confirm('Ungespeicherte Saison-Einstellungen verwerfen?'))return;
  if(section!==activeSection&&areaDirty&&!confirm('Ungespeicherte Lagerplatzänderungen verwerfen?'))return;
  if(section!==activeSection&&employeeDirty&&!confirm('Ungespeicherte Mitarbeiteränderung verwerfen?'))return;
     if(section!==activeSection){overlayDirty=false;startDirty=false;achievementDirty=false;accessoryDirty=false;vehicleDirty=false;softwareRepoDirty=false;labelDirty=false;documentPrintDirty=false;seasonDirty=false;areaDirty=false;employeeDirty=false;$('area-form').hidden=true;resetEmployeeForm();resetStartPageForm();resetAchievementForm();}
      activeSection=section;$('editor').hidden=section!=='pdf';$('overlay-panel').hidden=section!=='overlay';$('system-panel').hidden=section!=='system';$('areas-panel').hidden=section!=='areas';$('inventory-panel').hidden=section!=='inventory';$('stock-records-panel').hidden=section!=='stock-records';$('employees-panel').hidden=section!=='employees';$('season-panel').hidden=section!=='season';$('achievements-panel').hidden=section!=='achievements';$('backup-panel').hidden=section!=='backup';$('import-panel').hidden=section!=='import';$('labels-panel').hidden=section!=='labels';$('document-print-panel').hidden=section!=='document-print';$('accessories-panel').hidden=section!=='accessories';$('vehicle-panel').hidden=section!=='vehicles';$('updates-panel').hidden=section!=='updates';
     const focus=section==='pdf';document.body.classList.toggle('editor-focus',focus);$('editor-back').hidden=!focus;
     if(focus)requestAnimationFrame(()=>{if(activeSection==='pdf'&&!$('editor').hidden)$('paper').focus({preventScroll:true})});
      for(const [id,name] of [['nav-areas','areas'],['nav-inventory','inventory'],['nav-overlay','overlay'],['nav-system','system'],['nav-stock-records','stock-records'],['nav-employees','employees'],['nav-season','season'],['nav-achievements','achievements'],['nav-pdf','pdf'],['nav-backup','backup'],['nav-import','import'],['nav-labels','labels'],['nav-document-print','document-print'],['nav-accessories','accessories'],['nav-vehicles','vehicles'],['nav-updates','updates']]){$(id).setAttribute('aria-pressed',String(name===section));$(id).classList.toggle('secondary',name!==section);}
      if(section==='areas')await loadAreas();else if(section==='inventory')await window.inventoryAdminLoad?.();else if(section==='overlay')await Promise.all([loadOverlay(),loadStartPage()]);else if(section==='system')await loadSystemMetrics();else if(section==='stock-records')await window.stockRecordsLoad?.();else if(section==='employees')await loadEmployees();else if(section==='season')await loadSeason();else if(section==='achievements')await loadAchievements();else if(section==='backup')await loadBackupInfo();else if(section==='import')await loadCSVImports();else if(section==='labels')await loadLabels();else if(section==='document-print')await loadDocumentPrint();else if(section==='accessories')await loadAccessories();else if(section==='vehicles')await loadVehicleBrands();else if(section==='updates')await loadSoftwareUpdates();else{fitWorkspaceHeight();zoom();paint();}
 }
 async function loadAreas(){
  loadInactivitySettings();
  const generation=++areaGeneration;$('areas-status').textContent='Lagerorte werden geladen …';
  try{const areas=await api('areas');if(generation!==areaGeneration||!csrf)return;
   $('areas-list').replaceChildren();
   for(const a of areas){const row=document.createElement('tr'),count=a.last_number-a.first_number+1;
    for(const value of [a.code,a.first_number+'–'+a.last_number,count,a.occupied,a.reserved,count-a.occupied-a.reserved]){const cell=document.createElement('td');cell.textContent=value;row.append(cell)}
    const cell=document.createElement('td'),edit=document.createElement('button');edit.type='button';edit.className='secondary';edit.textContent='Bearbeiten';edit.setAttribute('aria-label','Lagerort '+a.code+' bearbeiten');edit.onclick=()=>editArea(a);cell.append(edit);row.append(cell);$('areas-list').append(row);
   }$('areas-status').textContent=areas.length+' Lagerorte';$('areas-status').classList.remove('error');
  }catch(error){$('areas-status').textContent=error.message;$('areas-status').classList.add('error');}
 }
 function editArea(a){
  if(areaSaving)return;if(areaDirty&&!confirm('Ungespeicherte Lagerplatzänderungen verwerfen?'))return;
  areaRevision=a?.revision||0;areaDirty=false;$('area-form').reset();$('area-form').hidden=false;
  $('area-title').textContent=a?'Lagerort bearbeiten':'Lagerort anlegen';$('area-code').value=a?.code||'';$('area-code').readOnly=!!a;$('area-first').value=a?.first_number||'';$('area-last').value=a?.last_number||'';areaMessage('');areaSummary();$('area-form').scrollIntoView({behavior:matchMedia('(prefers-reduced-motion: reduce)').matches?'instant':'smooth'});$(a?'area-first':'area-code').focus();
 }
 function areaSummary(){const first=Number($('area-first').value),last=Number($('area-last').value);$('area-summary').textContent=first>0&&last>=first?`${last-first+1} Plätze · ${$('area-code').value}.${first} bis ${$('area-code').value}.${last}`:'';}
 async function loadInactivitySettings(){
  $('inactivity-months').disabled=true;$('inactivity-save').disabled=true;
  try{const settings=await api('inactivity');if(!csrf)return;$('inactivity-months').value=settings.months;$('inactivity-months').disabled=false;$('inactivity-save').disabled=false;$('inactivity-settings-status').textContent='';}
  catch(error){$('inactivity-settings-status').textContent=error.message;}
 }
 $('inactivity-settings').addEventListener('submit',async event=>{
  event.preventDefault();if(areaSaving||busy||backupSaving||importBusy||labelBusy||accessorySaving)return;
  areaSaving=true;$('inactivity-save').disabled=true;$('inactivity-months').disabled=true;
  try{const settings=await api('inactivity',{method:'POST',body:JSON.stringify({months:Number($('inactivity-months').value)})});if(!csrf)return;$('inactivity-months').value=settings.months;$('inactivity-settings-status').textContent='Gespeichert. Die Anzeige auf der Startseite wird automatisch aktualisiert.';}
  catch(error){$('inactivity-settings-status').textContent=error.message;}
  finally{areaSaving=false;$('inactivity-save').disabled=false;$('inactivity-months').disabled=false;}
 });
  $('nav-overlay').onclick=()=>{if(activeSection!=='overlay')selectSection('overlay')};$('nav-system').onclick=()=>{if(activeSection!=='system')selectSection('system')};$('nav-achievements').onclick=()=>{if(activeSection!=='achievements')selectSection('achievements')};$('nav-accessories').onclick=()=>{if(activeSection!=='accessories')selectSection('accessories')};$('nav-vehicles').onclick=()=>{if(activeSection!=='vehicles')selectSection('vehicles')};$('nav-updates').onclick=()=>{if(activeSection!=='updates')selectSection('updates')};$('nav-labels').onclick=()=>{if(activeSection!=='labels')selectSection('labels')};$('nav-document-print').onclick=()=>{if(activeSection!=='document-print')selectSection('document-print')};$('nav-season').onclick=()=>{if(activeSection!=='season')selectSection('season')};$('nav-areas').onclick=()=>{if(activeSection!=='areas')selectSection('areas')};$('nav-inventory').onclick=()=>{if(activeSection!=='inventory')selectSection('inventory')};$('nav-stock-records').onclick=()=>{if(activeSection!=='stock-records')selectSection('stock-records')};$('nav-employees').onclick=()=>{if(activeSection!=='employees')selectSection('employees')};$('nav-pdf').onclick=()=>{if(activeSection!=='pdf')selectSection('pdf')};$('nav-backup').onclick=()=>{if(activeSection!=='backup')selectSection('backup')};$('nav-import').onclick=()=>{if(activeSection!=='import')selectSection('import')};$('editor-back').onclick=async()=>{await selectSection('areas');$('nav-areas').focus();};
 $('area-new').onclick=()=>editArea(null);$('areas-reload').onclick=()=>{if(areaSaving)return;if(areaDirty&&!confirm('Ungespeicherte Lagerplatzänderungen verwerfen?'))return;areaDirty=false;$('area-form').hidden=true;loadAreas();};
 $('area-cancel').onclick=()=>{if(areaSaving)return;if(areaDirty&&!confirm('Ungespeicherte Lagerplatzänderungen verwerfen?'))return;areaDirty=false;$('area-form').hidden=true;};
 $('area-form').addEventListener('input',()=>{areaDirty=true;areaSummary()});
 $('area-form').addEventListener('submit',async event=>{
  event.preventDefault();if(areaSaving)return;
  const first=Number($('area-first').value),last=Number($('area-last').value);
  if(last<first||last-first>=10000){areaMessage('Bitte einen aufsteigenden Bereich mit höchstens 10000 Plätzen eingeben.',true);return}
  areaSaving=true;$('area-form').inert=true;$('change-password').disabled=true;$('logout').disabled=true;areaMessage('Lagerort wird gespeichert …');
  try{await api('areas',{method:'POST',body:JSON.stringify({code:$('area-code').value,first_number:first,last_number:last,revision:areaRevision})});areaDirty=false;$('area-form').hidden=true;await loadAreas();$('areas-status').textContent+=' · Änderung gespeichert.';}
  catch(error){areaMessage(error.message,true)}finally{areaSaving=false;$('area-form').inert=false;$('change-password').disabled=false;$('logout').disabled=false;}
 });
 const overlayFields=[['search_latest_border','overlay-search-border'],['search_latest_background','overlay-search-background'],['place_text','overlay-place-text'],['place_background','overlay-place-background']];
 const overlayDefaults={search_latest_border:'#a84308',search_latest_background:'#fff7ef',place_text:'#a84308',place_background:'#fff0e3'};
 const overlayVariables={search_latest_border:'--search-latest-border',search_latest_background:'--search-latest-background',place_text:'--place-text',place_background:'--place-background'};
 const overlayMessage=(text,error=false)=>{$('overlay-status').textContent=text;$('overlay-status').classList.toggle('error',error)};
 const overlayColor=value=>typeof value==='string'&&/^#[0-9a-f]{6}$/i.test(value.trim())?value.trim():'';
 function overlayValues(){return Object.fromEntries(overlayFields.map(([key,id])=>[key,$(id).value]))}
 function overlayRgb(hex){
  const match=/^#([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i.exec(hex||'');
  return match?[parseInt(match[1],16),parseInt(match[2],16),parseInt(match[3],16)]:[0,0,0];
 }
 function overlayLuminance(hex){
  const channel=value=>{const v=value/255;return v<=.03928?v/12.92:Math.pow((v+.055)/1.055,2.4)};
  const [r,g,b]=overlayRgb(hex);return .2126*channel(r)+.7152*channel(g)+.0722*channel(b);
 }
 function overlayContrast(a,b){
  const x=overlayLuminance(a),y=overlayLuminance(b);
  return (Math.max(x,y)+.05)/(Math.min(x,y)+.05);
 }
 function overlayPreview(){
  const values=overlayValues(),preview=$('overlay-preview');
  for(const [key,variable] of Object.entries(overlayVariables))preview.style.setProperty(variable,overlayColor(values[key])||overlayDefaults[key]);
  const notices=[];
  if(overlayContrast(values.place_text,values.place_background)<3)notices.push('Lagerplatz-Schrift und -Hintergrund haben wenig Kontrast.');
  if(overlayContrast('#ffffff',values.search_latest_border)<3)notices.push('Der Text „Neuester Treffer“ ist auf dieser Umrandungsfarbe schwer lesbar.');
  if(overlayContrast('#20201e',values.search_latest_background)<3)notices.push('Der Text der hervorgehobenen Karte ist auf diesem Hintergrund schwer lesbar.');
  const warning=$('overlay-contrast');if(warning){warning.hidden=!notices.length;warning.textContent=notices.length?'Kontrast-Hinweis: '+notices.join(' '):'';}
 }
 function overlayFill(data){
  for(const [key,id] of overlayFields)$(id).value=overlayColor(data?.[key])||overlayDefaults[key];
  overlayPreview();
 }
 async function loadOverlay(){
  const generation=++overlayGeneration;overlayDirty=false;
  $('overlay-form').inert=true;$('overlay-save').disabled=true;$('overlay-status').classList.remove('error');$('overlay-status').textContent='Overlay-Farben werden geladen …';
  try{
   const data=await api('appearance');if(!csrf||generation!==overlayGeneration)return;
   overlayRevision=Number(data.revision)||0;overlayFill(data);$('overlay-status').textContent='Gespeicherte Farben · Revision '+overlayRevision;
  }catch(error){if(generation!==overlayGeneration)return;overlayRevision=0;overlayMessage(error.message,true)}
  finally{if(generation===overlayGeneration){$('overlay-form').inert=false;$('overlay-save').disabled=overlayRevision<1;}}
 }
 $('overlay-form').addEventListener('input',()=>{if(overlaySaving)return;overlayDirty=true;overlayPreview();overlayMessage('Ungespeicherte Änderung.')});
 $('overlay-form').addEventListener('change',()=>{if(overlaySaving)return;overlayDirty=true;overlayPreview();overlayMessage('Ungespeicherte Änderung.')});
 $('overlay-reset').onclick=()=>{if(overlaySaving)return;overlayFill(overlayDefaults);overlayDirty=true;overlayMessage('Standardwerte im Formular gesetzt. Noch nicht gespeichert.')};
 $('overlay-reload').onclick=()=>{if(overlaySaving)return;if(overlayDirty&&!confirm('Ungespeicherte Overlay-Farben verwerfen?'))return;loadOverlay()};
 $('overlay-form').addEventListener('submit',async event=>{
  event.preventDefault();if(overlaySaving)return;
  if(overlayRevision<1){overlayMessage('Bitte zuerst die gespeicherten Farben neu laden.',true);return}
  overlaySaving=true;$('overlay-form').inert=true;$('overlay-save').disabled=true;$('logout').disabled=true;$('change-password').disabled=true;overlayMessage('Farben werden gespeichert …');
  try{
   const data=await api('appearance',{method:'POST',body:JSON.stringify({...overlayValues(),revision:overlayRevision})});if(!csrf)return;
   overlayRevision=Number(data.revision)||overlayRevision;overlayFill(data);overlayDirty=false;overlayMessage('Gespeichert · Revision '+overlayRevision+'. Die Startseite übernimmt die Farben nach dem Neuladen.');
  }catch(error){
   if(error.status===409)overlayMessage('Die Farben wurden inzwischen in einer anderen Sitzung geändert. Bitte neu laden.',true);
   else overlayMessage(error.message,true);
  }finally{overlaySaving=false;$('overlay-form').inert=false;$('overlay-save').disabled=overlayRevision<1;$('logout').disabled=false;$('change-password').disabled=false;}
 });
 const FALLBACK_ICON_KEYS=['wheel','interactive','box','release','calendar','history','admin','link','star','trophy','medal','bolt','crown'];
 const ICON_LABELS={wheel:'Rad',interactive:'Interaktiver Radwechsel',box:'Kiste',release:'Auslagerung',calendar:'Kalender',history:'Historie',admin:'Administration',link:'Link',star:'Stern',trophy:'Pokal',medal:'Medaille',bolt:'Blitz',crown:'Krone'};
 const FALLBACK_ICONS={
  wheel:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><circle cx="12" cy="12" r="8"/><circle cx="12" cy="12" r="2.5"/><path d="M12 4v5M12 15v5M4 12h5M15 12h5"/></svg>',
  interactive:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="8"/><path d="M9 12h6M13 9l3 3-3 3"/></svg>',
  box:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 8l8-4 8 4-8 4-8-4Z"/><path d="M4 8v8l8 4 8-4V8"/><path d="M12 12v8"/></svg>',
  release:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 9v8l8 4 8-4V9"/><path d="M4 9l8-4 8 4-8 4-8-4Z"/><path d="M9 13l5 5M14 13v5h-5"/></svg>',
  calendar:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="6" width="16" height="14" rx="2"/><path d="M8 4v4M16 4v4M4 10h16"/></svg>',
  history:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 5v5h5"/><path d="M5 10a8 8 0 1 1 2 8"/><path d="M12 8v4l3 2"/></svg>',
  admin:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="4" width="16" height="16" rx="3"/><path d="M9 9h6v6H9z"/><path d="M12 2v2M12 20v2M2 12h2M20 12h2"/></svg>',
  link:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1.5 1.5"/><path d="M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1.5-1.5"/></svg>',
  star:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l2.7 5.6 6.1.9-4.4 4.3 1 6.1L12 17l-5.4 2.9 1-6.1L3.2 9.5l6.1-.9L12 3Z"/></svg>',
  trophy:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M8 4h8v4a4 4 0 0 1-8 0V4Z"/><path d="M8 5H5v2a3 3 0 0 0 3 3M16 5h3v2a3 3 0 0 1-3 3M12 12v5M8 20h8M9.5 17h5"/></svg>',
  medal:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="9" r="5"/><path d="M9 13l-2 7 5-2 5 2-2-7"/></svg>',
  bolt:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M13 2 4 14h7l-1 8 9-12h-7l1-8Z"/></svg>',
  crown:'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 8l4 4 4-6 4 6 4-4v10H4V8Z"/><path d="M4 18h16"/></svg>'
 };
 function iconKeys(){
  let keys=[];try{const value=window.ActionIcons?.keys;if(Array.isArray(value))keys=value.filter(key=>typeof key==='string'&&/^[a-z0-9_-]{1,32}$/i.test(key));}catch{}
  if(!keys.length)keys=FALLBACK_ICON_KEYS.slice();if(!keys.includes('link'))keys.push('link');return [...new Set(keys)];
 }
 function iconLabel(key){
  try{const label=window.ActionIcons?.label?.(key);if(typeof label==='string'&&label.trim())return label.trim();}catch{}
  return ICON_LABELS[key]||key;
 }
 function svgFromMarkup(markup){
  if(typeof markup!=='string')return null;const value=markup.trim();
  if(!/^<svg[\s>]/i.test(value)||/<script/i.test(value))return null;
  const template=document.createElement('template');template.innerHTML=value;
  const node=template.content.firstElementChild;return node&&node.tagName.toLowerCase()==='svg'?node:null;
 }
 function iconNode(key){
  const safe=typeof key==='string'&&key?key:'link';let node=null;
  try{const made=window.ActionIcons?.create?.(safe);if(made instanceof Element)node=made.cloneNode(true);else node=svgFromMarkup(made);}catch{}
  if(!node)node=svgFromMarkup(FALLBACK_ICONS[safe]||FALLBACK_ICONS.link);
  if(!node)return document.createTextNode('');
  node.classList.add('admin-action-icon');node.setAttribute('aria-hidden','true');node.setAttribute('focusable','false');return node;
 }
 function ensureSelectOption(select,value,label){
  if(!value||[...select.options].some(option=>option.value===value))return;
  select.add(new Option(label||value,value));
 }
 const START_ACTIONS=[['storage','Neueinlagerung'],['wheel_change','Radwechsel'],['release','Auslagerung'],['relocation','Umlagerung'],['reservation','Reservierung'],['history','Historie'],['tire_run','Reifenlauf (Mini-Spiel)']];
 const START_ACTION_LABELS=Object.fromEntries(START_ACTIONS);
 const DEFAULT_START_BUTTONS=[
  {key:'wheel_change',label:'Radwechsel',icon:'wheel',kind:'builtin',action:'wheel_change',url:'',visible:true},
  {key:'storage',label:'Neueinlagerung',icon:'box',kind:'builtin',action:'storage',url:'',visible:true},
  {key:'release',label:'Auslagerung',icon:'release',kind:'builtin',action:'release',url:'',visible:true},
  {key:'reservation',label:'Reservierung',icon:'calendar',kind:'builtin',action:'reservation',url:'',visible:true},
  {key:'history',label:'Historie',icon:'history',kind:'builtin',action:'history',url:'',visible:true},
  {key:'relocation',label:'Umlagerung',icon:'relocation',kind:'builtin',action:'relocation',url:'',visible:true}
 ];
 let startButtons=[],startPageRevision=0,startDirty=false,startSaving=false,startEditing=-1,startGeneration=0,startDrag=-1,startCounter=0;
 const startPageMessage=(text,error=false)=>{$('start-page-status').textContent=text;$('start-page-status').classList.toggle('error',error)};
 function normalizeStartButton(button){
  const kind=button?.kind==='custom'?'custom':'builtin';
  return {key:typeof button?.key==='string'?button.key:'',label:typeof button?.label==='string'?button.label:'',icon:typeof button?.icon==='string'&&button.icon?button.icon:'link',kind,action:typeof button?.action==='string'?button.action:'',url:typeof button?.url==='string'?button.url:'',visible:button?.visible!==false};
 }
 function startButtonTarget(button){
  if(button.kind==='custom')return button.url||'Keine URL';
  return START_ACTION_LABELS[button.action]||button.action||'Keine Aktion';
 }
 function syncStartPageKind(){
  const custom=$('start-page-kind').value==='custom';
  $('start-page-action-label').hidden=custom;$('start-page-url-label').hidden=!custom;
  $('start-page-action').disabled=custom;$('start-page-url').disabled=!custom;
  $('start-page-action').required=!custom;$('start-page-url').required=custom;
 }
 function resetStartPageForm(){
  startEditing=-1;$('start-page-form').reset();$('start-page-editing').value='';
  $('start-page-kind').value='builtin';$('start-page-visible').checked=true;$('start-page-action').value=START_ACTIONS[0][0];
  $('start-page-cancel-edit').hidden=true;$('start-page-update').textContent='Button übernehmen';syncStartPageKind();
 }
 function resetStartPageState(){
  startGeneration++;startButtons=[];startPageRevision=0;startDirty=false;startSaving=false;startDrag=-1;startCounter=0;
  resetStartPageForm();$('start-page-list').replaceChildren();$('start-page-preview').replaceChildren();$('start-page-save').disabled=true;startPageMessage('');
 }
 async function loadStartPage(){
  const generation=++startGeneration;startDirty=false;startDrag=-1;$('start-page-save').disabled=true;
  startPageMessage('Startseiten-Buttons werden geladen …');
  try{
   const data=await api('start-page');if(!csrf||generation!==startGeneration)return;
   startPageRevision=Number(data?.revision)||0;
   startButtons=(Array.isArray(data?.buttons)?data.buttons:[]).map(normalizeStartButton).slice(0,24);
   resetStartPageForm();renderStartPage();$('start-page-save').disabled=startPageRevision<1;
   startPageMessage('Gespeicherte Buttons · Revision '+startPageRevision);
  }catch(error){
   if(generation!==startGeneration)return;
   startPageRevision=0;startButtons=[];resetStartPageForm();renderStartPage();$('start-page-save').disabled=true;startPageMessage(error.message,true);
  }
 }
 function renderStartPage(){renderStartPageList();renderStartPagePreview();}
 function renderStartPageList(){
  const list=$('start-page-list');list.replaceChildren();
  if(!startButtons.length){const empty=document.createElement('p');empty.className='hint';empty.textContent='Noch keine Buttons konfiguriert. Über das Formular hinzufügen oder die Standard-Buttons wiederherstellen.';list.append(empty);}
  startButtons.forEach((button,index)=>{
   const row=document.createElement('div');row.className='start-page-row'+(button.visible?'':' is-hidden');row.draggable=!startSaving;row.dataset.index=String(index);
   const handle=document.createElement('span');handle.className='drag-handle';handle.textContent='⠿';handle.title='Ziehen zum Sortieren';handle.setAttribute('aria-hidden','true');
   const icon=document.createElement('span');icon.className='start-page-row-icon';icon.append(iconNode(button.icon));
   const main=document.createElement('div');main.className='start-page-row-main';
   const label=document.createElement('strong');label.textContent=button.label||'(ohne Beschriftung)';
   const target=document.createElement('small');target.textContent=startButtonTarget(button)+(button.key?' · '+button.key:'');
   main.append(label,target);
   const visible=document.createElement('label');visible.className='start-page-row-visible';
   const checkbox=document.createElement('input');checkbox.type='checkbox';checkbox.checked=button.visible;checkbox.disabled=startSaving;checkbox.setAttribute('aria-label','Button '+(button.label||'')+' sichtbar');
   checkbox.addEventListener('change',()=>{
    if(!checkbox.checked&&!startButtons.some((item,itemIndex)=>itemIndex!==index&&item.visible)){checkbox.checked=true;startPageMessage('Mindestens ein Button muss sichtbar bleiben.',true);return}
    button.visible=checkbox.checked;startDirty=true;renderStartPage();startPageMessage('Ungespeicherte Sichtbarkeit. Mit „Reihenfolge speichern“ übernehmen.');
   });
   visible.append(checkbox,document.createTextNode(' sichtbar'));
   const actions=document.createElement('div');actions.className='start-page-row-actions';
   const addAction=(text,aria,handler,options={})=>{const item=document.createElement('button');item.type='button';item.className=options.danger?'danger':'secondary';item.textContent=text;item.setAttribute('aria-label',aria);item.disabled=!!options.disabled||startSaving;item.addEventListener('click',handler);actions.append(item);};
   addAction('↑','Button '+(button.label||'')+' nach oben',()=>moveStartButton(index,-1),{disabled:index===0});
   addAction('↓','Button '+(button.label||'')+' nach unten',()=>moveStartButton(index,1),{disabled:index===startButtons.length-1});
   addAction('Bearbeiten','Button '+(button.label||'')+' bearbeiten',()=>editStartButton(index));
   addAction('Löschen','Button '+(button.label||'')+' löschen',()=>deleteStartButton(index),{danger:true});
   row.append(handle,icon,main,visible,actions);list.append(row);
  });
 }
 function renderStartPagePreview(){
  const preview=$('start-page-preview');preview.replaceChildren();
  if(!startButtons.length){const empty=document.createElement('p');empty.className='hint';empty.textContent='Keine Buttons in der Vorschau.';preview.append(empty);return}
  const grid=document.createElement('div');grid.className='start-page-preview-grid';
  for(const button of startButtons){
   const tile=document.createElement('div');tile.className='start-page-preview-tile'+(button.visible?'':' is-hidden');
   const icon=document.createElement('span');icon.className='start-page-preview-icon';icon.append(iconNode(button.icon));
   const label=document.createElement('span');label.className='start-page-preview-label';label.textContent=button.label||'—';
   const state=document.createElement('small');state.textContent=button.visible?'sichtbar':'unsichtbar';
   tile.append(icon,label,state);grid.append(tile);
  }
  preview.append(grid);
 }
 function moveStartButton(index,delta){
  if(startSaving)return;const target=index+delta;if(target<0||target>=startButtons.length)return;
  const [button]=startButtons.splice(index,1);startButtons.splice(target,0,button);startDirty=true;renderStartPage();
  startPageMessage('Reihenfolge geändert. Noch nicht gespeichert.');
 }
 function deleteStartButton(index){
  if(startSaving)return;const button=startButtons[index];if(!button)return;
  if(!startButtons.some((item,itemIndex)=>itemIndex!==index&&item.visible)){startPageMessage('Mindestens ein Button muss sichtbar bleiben.',true);return}
  startButtons.splice(index,1);if(startEditing===index)resetStartPageForm();else if(startEditing>index)startEditing--;
  startDirty=true;renderStartPage();startPageMessage('Button entfernt. Noch nicht gespeichert.');
 }
 function editStartButton(index){
  if(startSaving)return;const button=startButtons[index];if(!button)return;
  startEditing=index;$('start-page-editing').value=String(index);$('start-page-label').value=button.label;
  ensureSelectOption($('start-page-icon'),button.icon,iconLabel(button.icon));$('start-page-icon').value=button.icon;
  $('start-page-kind').value=button.kind==='custom'?'custom':'builtin';
  ensureSelectOption($('start-page-action'),button.action,START_ACTION_LABELS[button.action]||button.action);
  $('start-page-action').value=button.action||START_ACTIONS[0][0];$('start-page-url').value=button.url||'';$('start-page-visible').checked=button.visible;
  $('start-page-cancel-edit').hidden=false;$('start-page-update').textContent='Änderung übernehmen';syncStartPageKind();
  $('start-page-form').scrollIntoView?.({behavior:matchMedia('(prefers-reduced-motion: reduce)').matches?'instant':'smooth'});$('start-page-label').focus({preventScroll:true});
 }
 function startUrlValid(value){
  if(!value||/[\u0000-\u001f\u007f\s]/.test(value))return false;
  if(/^https?:\/\//i.test(value))return true;
  return value.startsWith('/')&&!value.startsWith('//')&&!value.startsWith('/\\');
 }
 function initStartPageForm(){
  const icons=$('start-page-icon');icons.replaceChildren();
  for(const key of iconKeys())icons.add(new Option(iconLabel(key),key));
  const actions=$('start-page-action');actions.replaceChildren();
  for(const [value,label] of START_ACTIONS)actions.add(new Option(label,value));
  resetStartPageForm();
 }
 const systemMetricsMessage=(text,error=false)=>{$('system-metrics-status').textContent=text;$('system-metrics-status').classList.toggle('error',error)};
 const systemMetricInputs={uptime:'system-metric-uptime',ram:'system-metric-ram',cpu:'system-metric-cpu',printers:'system-metric-printers'};
 function fillSystemMetrics(metrics){
  const values=metrics&&typeof metrics==='object'?metrics:{};
  for(const [key,id] of Object.entries(systemMetricInputs))$(id).checked=values[key]!==false;
 }
 async function loadSystemMetrics(){
  const generation=++systemMetricsGeneration;
  systemMetricsMessage('Systemkachel-Einstellungen werden geladen …');$('system-metrics-save').disabled=true;$('system-metrics-reload').disabled=true;
  try{
   const data=await api('system-metrics');if(!csrf||generation!==systemMetricsGeneration)return;
   systemMetricsRevision=Number(data.revision)||0;fillSystemMetrics(data.system_metrics);
   $('system-metrics-save').disabled=systemMetricsRevision<1;
   systemMetricsMessage('Einstellungen geladen · Revision '+systemMetricsRevision);
  }catch(error){if(generation===systemMetricsGeneration)systemMetricsMessage(error.message,true);}
  finally{if(generation===systemMetricsGeneration)$('system-metrics-reload').disabled=false;}
 }
 $('system-metrics-reload').addEventListener('click',()=>{if(systemMetricsSaving)return;loadSystemMetrics()});
 $('system-metrics-form').addEventListener('submit',async event=>{
  event.preventDefault();if(systemMetricsSaving||systemMetricsRevision<1)return;
  const metrics={};for(const [key,id] of Object.entries(systemMetricInputs))metrics[key]=$(id).checked;
  if(!Object.values(metrics).some(Boolean)){systemMetricsMessage('Mindestens eine Systemkennzahl muss sichtbar bleiben.',true);return}
  systemMetricsSaving=true;$('system-metrics-save').disabled=true;$('system-metrics-reload').disabled=true;$('logout').disabled=true;$('change-password').disabled=true;systemMetricsMessage('Einstellungen werden gespeichert …');
  try{
   const data=await api('system-metrics',{method:'POST',body:JSON.stringify({revision:systemMetricsRevision,system_metrics:metrics})});if(!csrf)return;
   systemMetricsRevision=Number(data.revision)||0;fillSystemMetrics(data.system_metrics);
   systemMetricsMessage('Systemkachel gespeichert. Die Startseite lädt die neue Ansicht beim nächsten Aufruf.');
  }catch(error){systemMetricsMessage(error.message,true);}
  finally{systemMetricsSaving=false;$('system-metrics-save').disabled=systemMetricsRevision<1;$('system-metrics-reload').disabled=false;$('logout').disabled=false;$('change-password').disabled=false;}
 });
 $('start-page-kind').addEventListener('change',syncStartPageKind);
 $('start-page-form').addEventListener('input',()=>{if(startSaving)return;startDirty=true;startPageMessage('Ungespeicherte Eingabe. Mit „Button übernehmen“ in die Liste übernehmen.');});
 $('start-page-form').addEventListener('change',()=>{if(startSaving)return;startDirty=true;});
 $('start-page-form').addEventListener('submit',event=>{
  event.preventDefault();if(startSaving||!event.currentTarget.reportValidity())return;
  const label=$('start-page-label').value.trim();
  if(!label){startPageMessage('Bitte eine Beschriftung eingeben.',true);return}
  if(/[\u0000-\u001f\u007f]/.test(label)){startPageMessage('Die Beschriftung enthält ungültige Zeichen.',true);return}
  const icon=$('start-page-icon').value,kind=$('start-page-kind').value==='custom'?'custom':'builtin',visible=$('start-page-visible').checked;
  let action='',url='';
  if(kind==='builtin'){
   action=$('start-page-action').value;
   if(!START_ACTION_LABELS[action]){startPageMessage('Bitte eine gültige Built-in-Aktion wählen.',true);return}
   if(startButtons.some((button,index)=>index!==startEditing&&button.kind==='builtin'&&button.action===action)){startPageMessage('Diese Built-in-Aktion ist bereits vorhanden. Jede Aktion darf nur einmal vorkommen.',true);return}
  }else{
   url=$('start-page-url').value.trim();
   if(!startUrlValid(url)){startPageMessage('Bitte eine interne Adresse mit / oder eine http(s)-URL angeben. javascript: und andere Schemata werden abgelehnt.',true);return}
  }
  if(startEditing<0&&startButtons.length>=24){startPageMessage('Es sind höchstens 24 Buttons erlaubt.',true);return}
  const existing=startEditing>=0?startButtons[startEditing]:null;
  let key=existing?.key||'';if(!key)key=kind==='builtin'?action:'custom-'+Date.now()+'-'+(++startCounter);
  const button={key,label,icon,kind,action:kind==='builtin'?action:'',url:kind==='custom'?url:'',visible};
  if(existing)Object.assign(existing,button);else startButtons.push(button);
  startDirty=true;resetStartPageForm();renderStartPage();startPageMessage('Button übernommen. Noch nicht gespeichert.');
 });
 $('start-page-cancel-edit').onclick=()=>{if(startSaving)return;resetStartPageForm();startPageMessage('Bearbeitung abgebrochen.');};
 $('start-page-save').onclick=async()=>{
  if(startSaving||startPageRevision<1)return;
  if(!startButtons.length){startPageMessage('Mindestens ein Button muss vorhanden sein.',true);return}
  if(!startButtons.some(button=>button.visible)){startPageMessage('Mindestens ein Button muss sichtbar bleiben.',true);return}
  startSaving=true;$('start-page-form').inert=true;$('start-page-save').disabled=true;$('start-page-reload').disabled=true;$('start-page-reset').disabled=true;$('logout').disabled=true;$('change-password').disabled=true;
  startPageMessage('Startseiten-Buttons werden gespeichert …');
  try{
   const data=await api('start-page',{method:'POST',body:JSON.stringify({buttons:startButtons.map(({key,label,icon,kind,action,url,visible})=>({key,label,icon,kind,action,url,visible})),revision:startPageRevision})});
   if(!csrf)return;
   startPageRevision=Number(data?.revision)||startPageRevision;
   if(Array.isArray(data?.buttons))startButtons=data.buttons.map(normalizeStartButton);
   startDirty=false;resetStartPageForm();renderStartPage();startPageMessage('Gespeichert · Revision '+startPageRevision+'. Die Startseite übernimmt die Buttons nach dem Neuladen.');
  }catch(error){
   if(error.status===409){startPageMessage('Die Buttons wurden inzwischen in einer anderen Sitzung geändert. Das gespeicherte Layout wird neu geladen.',true);await loadStartPage();startPageMessage('Gespeicherte Buttons neu geladen · Revision '+startPageRevision+'.');}
   else startPageMessage(error.message,true);
  }finally{startSaving=false;$('start-page-form').inert=false;$('start-page-save').disabled=startPageRevision<1;$('start-page-reload').disabled=false;$('start-page-reset').disabled=false;$('logout').disabled=false;$('change-password').disabled=false;}
 };
 $('start-page-reset').onclick=()=>{if(startSaving)return;startButtons=clone(DEFAULT_START_BUTTONS);startDirty=true;resetStartPageForm();renderStartPage();startPageMessage('Standard-Layout im Editor gesetzt. Mit „Reihenfolge speichern“ übernehmen.');};
 $('start-page-reload').onclick=()=>{if(startSaving)return;if(startDirty&&!confirm('Ungespeicherte Startseiten-Buttons verwerfen?'))return;loadStartPage()};
 $('start-page-list').addEventListener('dragstart',event=>{
  if(startSaving){event.preventDefault();return}
  const row=event.target.closest('.start-page-row');if(!row)return;
  startDrag=Number(row.dataset.index);row.classList.add('dragging');
  try{event.dataTransfer.effectAllowed='move';event.dataTransfer.setData('text/plain',String(startDrag));}catch{}
 });
 $('start-page-list').addEventListener('dragover',event=>{
  if(startDrag<0||startSaving)return;const row=event.target.closest('.start-page-row');if(!row)return;event.preventDefault();try{event.dataTransfer.dropEffect='move';}catch{}
 });
 $('start-page-list').addEventListener('drop',event=>{
  if(startDrag<0||startSaving)return;const row=event.target.closest('.start-page-row');if(!row)return;event.preventDefault();
  const target=Number(row.dataset.index);
  if(Number.isInteger(target)&&target!==startDrag&&target>=0&&target<startButtons.length){const [button]=startButtons.splice(startDrag,1);startButtons.splice(target,0,button);startDirty=true;renderStartPage();startPageMessage('Reihenfolge geändert. Noch nicht gespeichert.');}
  startDrag=-1;
 });
 $('start-page-list').addEventListener('dragend',()=>{startDrag=-1;for(const row of $('start-page-list').querySelectorAll('.dragging'))row.classList.remove('dragging');});
 initStartPageForm();
 const seasonMessage=(text,error=false)=>{$('admin-season-status').textContent=text;$('admin-season-status').classList.toggle('error',error)};
 const seasonKinds={summer:'Sommer',winter:'Winter'};
 function seasonDateLabel(value){
  if(!value)return '—';
  const text=String(value),dateOnly=/^(\d{4})-(\d{2})-(\d{2})/.exec(text);
  if(dateOnly)return dateOnly[3]+'.'+dateOnly[2]+'.'+dateOnly[1];
  const date=new Date(text);return Number.isNaN(date.getTime())?text:date.toLocaleDateString('de-DE',{day:'2-digit',month:'2-digit',year:'numeric'});
 }
 function syncSeasonForm(){
  const custom=$('season-custom').checked;
  for(const id of ['admin-season-label','season-kind','season-start','season-end'])$(id).disabled=!custom;
  $('season-custom-hint').textContent=custom?'Fester Bereich: Bezeichnung, Saisonart und Datumsgrenzen gelten für Startseite und Statistiken.':'Automatischer Bereich nach Kalender: Sommer von April bis September, Winter von Oktober bis März. Start- und Enddatum werden ignoriert.';
 }
 function seasonEndLabel(value){
  const match=/^(\d{4})-(\d{2})-(\d{2})/.exec(String(value||''));
  if(!match)return seasonDateLabel(value);
  const date=new Date(Date.UTC(Number(match[1]),Number(match[2])-1,Number(match[3])));
  date.setUTCDate(date.getUTCDate()-1);
  return String(date.getUTCDate()).padStart(2,'0')+'.'+String(date.getUTCMonth()+1).padStart(2,'0')+'.'+date.getUTCFullYear();
 }
 function renderSeasonCurrent(current,settings){
  const season=current||{};
  $('season-current-label').textContent=season.label||'Aktuelle Saison';
  $('season-current-kind').textContent=seasonKinds[season.kind]||'';
  $('season-current-range').textContent=seasonDateLabel(season.start)+' – '+seasonEndLabel(season.end);
  $('season-current-source').textContent=settings?.custom?'Fest konfiguriert':'Automatisch';
 }
 function applySeasonData(data){
  const settings=data?.settings||{};
  seasonRevision=Number(settings.revision)||0;
  $('season-custom').checked=!!settings.custom;
  $('admin-season-label').value=typeof settings.label==='string'?settings.label:'';
  $('season-kind').value=settings.kind==='summer'||settings.kind==='winter'?settings.kind:'summer';
  $('season-start').value=/^\d{4}-\d{2}-\d{2}$/.test(settings.starts_on||'')?settings.starts_on:'';
  $('season-end').value=/^\d{4}-\d{2}-\d{2}$/.test(settings.ends_on||'')?settings.ends_on:'';
  renderSeasonCurrent(data?.current,settings);syncSeasonForm();$('season-save').disabled=seasonRevision<1;
 }
 async function loadSeason(){
  const generation=++seasonGeneration;seasonDirty=false;
  $('season-form').inert=true;$('season-save').disabled=true;$('admin-season-status').classList.remove('error');seasonMessage('Saison-Einstellungen werden geladen …');
  try{
   const data=await api('season');if(!csrf||generation!==seasonGeneration)return;
   applySeasonData(data);seasonMessage('Aktuell gültige Saison · Revision '+seasonRevision);
  }catch(error){
   if(generation!==seasonGeneration)return;
   seasonRevision=0;$('season-save').disabled=true;seasonMessage(error.message,true);
  }finally{if(generation===seasonGeneration){$('season-form').inert=false;$('season-save').disabled=seasonRevision<1;}}
 }
 $('season-custom').addEventListener('change',()=>{seasonDirty=true;syncSeasonForm();seasonMessage('Ungespeicherte Änderung.');});
 $('season-form').addEventListener('input',()=>{if(seasonSaving)return;seasonDirty=true;seasonMessage('Ungespeicherte Änderung.');});
 $('season-form').addEventListener('change',()=>{if(seasonSaving)return;seasonDirty=true;seasonMessage('Ungespeicherte Änderung.');});
 $('season-reload').onclick=()=>{if(seasonSaving)return;if(seasonDirty&&!confirm('Ungespeicherte Saison-Einstellungen verwerfen?'))return;loadSeason()};
 $('season-form').addEventListener('submit',async event=>{
  event.preventDefault();if(seasonSaving||seasonRevision<1)return;
  const custom=$('season-custom').checked,label=$('admin-season-label').value.trim(),kind=$('season-kind').value,starts=$('season-start').value,ends=$('season-end').value;
  if(custom){
   if(!label){seasonMessage('Bitte eine Bezeichnung für den festen Saisonbereich eingeben.',true);return}
   if(kind!=='summer'&&kind!=='winter'){seasonMessage('Bitte eine Saisonart wählen.',true);return}
   if(!starts||!ends){seasonMessage('Bitte Start- und Enddatum angeben.',true);return}
   if(starts>=ends){seasonMessage('Das Startdatum muss vor dem Enddatum liegen.',true);return}
  }
  const settings={custom,label,kind:kind==='winter'?'winter':'summer',starts_on:custom?starts:'',ends_on:custom?ends:'',revision:seasonRevision};
  seasonSaving=true;$('season-form').inert=true;$('season-save').disabled=true;$('season-reload').disabled=true;$('logout').disabled=true;$('change-password').disabled=true;seasonMessage('Saison wird gespeichert …');
  try{
   const data=await api('season',{method:'POST',body:JSON.stringify(settings)});if(!csrf)return;
   if(data?.settings)applySeasonData(data);else await loadSeason();
   seasonDirty=false;seasonMessage('Gespeichert · Revision '+seasonRevision+'. Die Saison gilt sofort für Startseite und Mitarbeiterstatistik.');
  }catch(error){
   if(error.status===409){await loadSeason();seasonMessage('Die Saison wurde inzwischen in einer anderen Sitzung geändert. Die gespeicherten Werte wurden neu geladen.',true);}
   else seasonMessage(error.status===422?'Bitte Eingaben prüfen: '+error.message:error.message,true);
  }finally{seasonSaving=false;$('season-form').inert=false;$('season-save').disabled=seasonRevision<1;$('season-reload').disabled=false;$('logout').disabled=false;$('change-password').disabled=false;}
 });
 const employeeMessage=(text,error=false)=>{$('employee-form-status').textContent=text;$('employee-form-status').classList.toggle('error',error)};
 const employeeNumber=value=>{const number=Number(value);return Number.isFinite(number)?number.toLocaleString('de-DE'):'0'};
 function employeeStatOf(report,id){
  const items=Array.isArray(report?.items)?report.items:[];
  return items.find(item=>Number(item.employee_id)===Number(id))||null;
 }
 function employeeResetLabel(value,short=false){
  if(!value)return short?'—':'Noch nicht zurückgesetzt.';
  const date=new Date(value);
  if(Number.isNaN(date.getTime()))return short?String(value):'Zurückgesetzt: '+value;
  return (short?'':'Erfolge zurückgesetzt am ')+date.toLocaleString('de-DE',short?{dateStyle:'short',timeStyle:'short'}:undefined);
 }
 function employeeTotalTitle(recorded,adjustment){
  const base=employeeNumber(recorded)+' erfasste Vorgänge';
  return adjustment?base+' '+(adjustment>0?'+ ':'− ')+employeeNumber(Math.abs(adjustment))+' Korrektur':base;
 }
 function employeeSetStats(stat){
  const item=stat||{};
  for(const [id,key] of [['employee-stat-storage','storage'],['employee-stat-wheel-change','wheel_change'],['employee-stat-reservation','reservation'],['employee-stat-release','release'],['employee-stat-relocation','relocation']])$(id).textContent=employeeNumber(item[key]??0);
  $('employee-stat-recorded').textContent=employeeNumber(item.recorded_total??0);
 }
 function updateEmployeeTotalHelp(){
  const recorded=Number(employeeCurrentStat?.recorded_total??0)||0;
  const desired=Number($('employee-total').value);
  if(!Number.isSafeInteger(desired)||desired<0){$('employee-total-help').textContent='Bitte eine nicht-negative sichere Ganzzahl als Gesamtzahl eingeben. Erfasst: '+employeeNumber(recorded)+' Vorgänge. Einzelstatistik, Saison und Erfolge bleiben unverändert.';}
  else{
   const adjustment=desired-recorded;
   $('employee-total-help').textContent='Erfasst: '+employeeNumber(recorded)+' Vorgänge. Anzeige-Korrektur: '+(adjustment>=0?'+':'−')+employeeNumber(Math.abs(adjustment))+'. Einzelstatistik, Saison und Erfolge bleiben unverändert.';
  }
  const seasonRecorded=Number(employeeCurrentSeasonStat?.recorded_total??0)||0;
  const seasonDesired=Number($('employee-season-total').value);
  if(!Number.isSafeInteger(seasonDesired)||seasonDesired<0){$('employee-season-help').textContent='Bitte eine nicht-negative sichere Ganzzahl als Saison-Anzeige eingeben. Erfasst: '+employeeNumber(seasonRecorded)+' Vorgänge in der aktuellen Saison.';}
  else{
   const adjustment=seasonDesired-seasonRecorded;
   $('employee-season-help').textContent='Nur aktuelle Saison: '+employeeNumber(seasonRecorded)+' erfasste Vorgänge, Anzeige-Korrektur '+(adjustment>=0?'+':'−')+employeeNumber(Math.abs(adjustment))+'. Allzeit- und detaillierte Zahlen bleiben unverändert.';
  }
 }
 function resetEmployeeForm(){
  employeeEditing=0;employeeDirty=false;employeeCurrentStat=null;employeeCurrentSeasonStat=null;$('employee-form').reset();
  $('employee-id').value='';$('employee-revision').value='';$('employee-total').value='0';$('employee-season-total').value='0';$('employee-season-total').disabled=false;$('employee-season-total').title='';
  $('employee-color-auto').checked=true;$('employee-color').value='#b45309';syncEmployeeColorField();
  $('employee-active').checked=true;$('employee-active-row').hidden=true;$('employee-cancel').hidden=false;$('employee-save').textContent='Mitarbeiter anlegen';
  $('employee-reset-achievements').hidden=true;$('employee-reset-section').hidden=true;$('employee-reset-achievements').disabled=false;$('employee-reset-info').textContent='Noch nicht zurückgesetzt.';
  $('employee-dialog-title').textContent='Mitarbeiter anlegen';$('employee-dialog-close').disabled=false;
  employeeSetStats(null);updateEmployeeTotalHelp();employeeMessage('');
  const dialog=$('employee-dialog');if(dialog?.open)dialog.close();
 }
 function syncEmployeeColorField(){$('employee-color').disabled=$('employee-color-auto').checked;}
 function openEmployeeDialog(item){
  if(employeeSaving)return;
  if(employeeDirty&&!confirm('Ungespeicherte Mitarbeiteränderung verwerfen?'))return;
  resetEmployeeForm();
  const stat=item?employeeStatOf(employeeAllReport,item.id):null,seasonStat=item?employeeStatOf(employeeSeasonReport,item.id):null;
  const fallback={recorded_total:0,total:Number(item?.adjustment)||0,adjustment:Number(item?.adjustment)||0};
  const seasonFallback={recorded_total:0,total:Number(item?.season_adjustment)||0,adjustment:Number(item?.season_adjustment)||0};
  employeeCurrentStat=stat||fallback;employeeCurrentSeasonStat=seasonStat||seasonFallback;
  employeeEditing=item?Number(item.id):0;employeeDirty=false;
  $('employee-dialog-title').textContent=item?'Mitarbeiter bearbeiten':'Mitarbeiter anlegen';
  $('employee-id').value=item?String(item.id):'';$('employee-revision').value=item?String(item.revision):'';
  $('employee-name').value=item?.name||'';
  const color=typeof item?.color==='string'?item.color.trim():'';
  $('employee-color-auto').checked=!color;$('employee-color').value=color||'#b45309';syncEmployeeColorField();
  $('employee-active').checked=item?item.active!==false:true;$('employee-active-row').hidden=!item;
  $('employee-save').textContent=item?'Änderung speichern':'Mitarbeiter anlegen';
  $('employee-reset-achievements').hidden=!item;$('employee-reset-section').hidden=!item;
  $('employee-reset-info').textContent=item?employeeResetLabel(stat?.achievement_reset_at):'Noch nicht zurückgesetzt.';
  $('employee-total').value=String(item?Number(stat?.total??fallback.total)||0:0);
  $('employee-season-total').value=String(item?Number(seasonStat?.total??seasonFallback.total)||0:0);
  $('employee-season-total').disabled=employeeDeleted(item);$('employee-season-total').title=employeeDeleted(item)?'Für gelöschte Mitarbeiter nicht änderbar.':'';
  employeeSetStats(employeeCurrentStat);updateEmployeeTotalHelp();
  const dialog=$('employee-dialog');
  if(typeof dialog.showModal==='function')dialog.showModal();else dialog.setAttribute('open','');
  $('employee-name').focus({preventScroll:true});
 }
 function closeEmployeeDialog(){
  if(employeeSaving)return;
  if(employeeDirty&&!confirm('Ungespeicherte Mitarbeiteränderung verwerfen?'))return;
  resetEmployeeForm();
 }
 function editEmployee(item){openEmployeeDialog(item)}
 async function employeeLifecycle(item,action){
  if(employeeSaving||!item)return;
  const remove=action==='delete',name=item.name||'Mitarbeiter';
  const message=remove
   ?'Mitarbeiter „'+name+'“ löschen? Die Historie und alle bisherigen Vorgänge bleiben vollständig erhalten. Seine Vorgänge zählen in der Statistik künftig als nicht zugeordnet.'
   :'Mitarbeiter „'+name+'“ wiederherstellen? Der Mitarbeiter erscheint danach wieder in der Mitarbeiterauswahl.';
  if(!confirm(message))return;
  employeeSaving=true;$('employees-status').classList.remove('error');$('employees-status').textContent=remove?'Mitarbeiter wird gelöscht …':'Mitarbeiter wird wiederhergestellt …';renderEmployeeList();
  try{
   await api('employees/'+item.id+'/'+action,{method:'POST',body:JSON.stringify({revision:item.revision,confirmed:true})});if(!csrf)return;
   await loadEmployees();
   $('employees-status').textContent+=(remove?' · gelöscht.':' · wiederhergestellt.');
  }catch(error){$('employees-status').textContent=error.message;$('employees-status').classList.add('error');}
  finally{employeeSaving=false;if(csrf)renderEmployeeList();}
 }
 function deleteEmployee(item){return employeeLifecycle(item,'delete')}
 function restoreEmployee(item){return employeeLifecycle(item,'restore')}
 function renderEmployeeKpis(){
  const all=employeeAllReport||{},season=employeeSeasonReport||{};
  const achievements=(Array.isArray(all.items)?all.items:[]).reduce((sum,item)=>sum+(Number(item.achievement_count)||0),0);
  $('employee-kpi-active').textContent=employeeNumber(employeeList.filter(item=>!employeeDeleted(item)&&item.active).length);
  $('employee-kpi-alltime').textContent=employeeNumber(all.total??0);
  $('employee-kpi-season').textContent=employeeNumber(season.total??0);
  $('employee-kpi-achievements').textContent=employeeNumber(achievements);
 }
 function renderEmployeeChart(){
  const report=employeeAllReport||{};
  const chartReport={...report,items:(Array.isArray(report.items)?report.items:[]).map(item=>({...item,total:Number(item.recorded_total??(Number(item.storage||0)+Number(item.wheel_change||0)+Number(item.reservation||0)+Number(item.release||0)+Number(item.relocation||0)))}))};
  window.EmployeeChart?.render($('employee-chart'),chartReport);
  const unassignedCount=Number(report.unassigned||0),unassignedHint=$('employee-chart-unassigned');
  unassignedHint.hidden=unassignedCount<=0;unassignedHint.textContent=unassignedCount>0?'Nicht zugeordnet: '+unassignedCount+' '+(unassignedCount===1?'Vorgang':'Vorgänge')+' ohne Mitarbeiter.':'';
 }
 function employeeDeleted(item){return typeof item?.deleted_at==='string'&&item.deleted_at.trim()!==''}
 function renderEmployeeList(){
  const body=$('employees-list');body.replaceChildren();
  const query=$('employee-search').value.trim().toLocaleLowerCase('de'),filter=$('employee-filter').value;
  const visible=employeeList.filter(item=>{
   const name=String(item.name||'').toLocaleLowerCase('de');
   if(query&&!name.includes(query))return false;
   const deleted=employeeDeleted(item);
   if(filter==='active')return !deleted&&item.active;
   if(filter==='inactive')return !deleted&&!item.active;
   return true;
  });
  let shown=0;
  for(const item of visible){
   const deleted=employeeDeleted(item),allStat=employeeStatOf(employeeAllReport,item.id)||{},seasonStat=employeeStatOf(employeeSeasonReport,item.id)||{};
   const row=document.createElement('tr');
   const nameCell=document.createElement('td'),nameWrap=document.createElement('span');
   nameWrap.className='employee-name-cell';
   const color=typeof item.color==='string'?item.color.trim():'',swatch=document.createElement('span');
   swatch.className='employee-color-swatch';swatch.setAttribute('aria-hidden','true');
   if(color){swatch.style.background=color;swatch.title=color;}else{swatch.classList.add('is-auto');swatch.title='Automatische Farbe';}
   const name=document.createElement('strong');name.textContent=item.name;nameWrap.append(swatch,name);nameCell.append(nameWrap);row.append(nameCell);
   const statusCell=document.createElement('td'),statusBadge=document.createElement('span');
   statusBadge.className='employee-state'+(deleted?' is-deleted':item.active?' is-active':' is-inactive');statusBadge.textContent=deleted?'Gelöscht':item.active?'Aktiv':'Inaktiv';statusCell.append(statusBadge);row.append(statusCell);
   const recorded=Number(allStat.recorded_total??0),adjustment=Number(allStat.adjustment??item.adjustment??0)||0,total=Number(allStat.total??recorded+adjustment);
   const totalCell=document.createElement('td');totalCell.textContent=deleted?'—':employeeNumber(total);totalCell.title=deleted?'Gelöscht: Vorgänge zählen in der Statistik als nicht zugeordnet.':employeeTotalTitle(recorded,adjustment);row.append(totalCell);
   const seasonCell=document.createElement('td');seasonCell.textContent=deleted?'—':employeeNumber(seasonStat.total??0);seasonCell.title=deleted?'Gelöscht: Vorgänge zählen in der Statistik als nicht zugeordnet.':'Saison: '+employeeNumber(seasonStat.recorded_total??0)+' erfasste Vorgänge';row.append(seasonCell);
   const achievements=Number(allStat.achievement_count??0)||0,totalAchievements=Array.isArray(allStat.achievements)?allStat.achievements.length:0;
   const achievementCell=document.createElement('td');achievementCell.textContent=deleted?'—':achievements+(totalAchievements?' / '+totalAchievements:'');achievementCell.title=deleted?'Gelöscht: keine Wertung in der Erfolgsstatistik.':employeeNumber(achievements)+' von '+employeeNumber(totalAchievements)+' Erfolgen freigeschaltet';row.append(achievementCell);
   const resetCell=document.createElement('td');resetCell.className='employee-reset-cell';resetCell.textContent=employeeResetLabel(allStat.achievement_reset_at,true);resetCell.title=employeeResetLabel(allStat.achievement_reset_at);row.append(resetCell);
   const actionCell=document.createElement('td'),actions=document.createElement('div');actions.className='employee-row-actions';
   const button=document.createElement('button');button.type='button';button.className='secondary';button.textContent='Bearbeiten';button.setAttribute('aria-label','Mitarbeiter '+item.name+' bearbeiten');button.disabled=employeeSaving;button.onclick=()=>editEmployee(item);actions.append(button);
   if(deleted){
    const restore=document.createElement('button');restore.type='button';restore.className='secondary';restore.textContent='Wiederherstellen';restore.setAttribute('aria-label','Mitarbeiter '+item.name+' wiederherstellen');restore.disabled=employeeSaving;restore.onclick=()=>restoreEmployee(item);actions.append(restore);
   }else{
    const remove=document.createElement('button');remove.type='button';remove.className='danger';remove.textContent='Löschen';remove.setAttribute('aria-label','Mitarbeiter '+item.name+' löschen');remove.disabled=employeeSaving;remove.onclick=()=>deleteEmployee(item);actions.append(remove);
   }
   actionCell.append(actions);row.append(actionCell);
   body.append(row);shown++;
  }
  const unassigned=Number(employeeAllReport?.unassigned||0);
  if(filter!=='inactive'&&unassigned>0&&(!query||'nicht zugeordnet'.includes(query))){
   const row=document.createElement('tr');row.className='employee-unassigned-row';
   for(const value of ['Nicht zugeordnet','—',employeeNumber(unassigned),'—','—','—','—']){const cell=document.createElement('td');cell.textContent=value;row.append(cell);}
   body.append(row);shown++;
  }
  if(!shown){const row=document.createElement('tr'),cell=document.createElement('td');cell.colSpan=7;cell.textContent=employeeList.length?'Keine Mitarbeiter für die aktuelle Auswahl.':'Noch keine Mitarbeiter angelegt. Ohne aktiven Mitarbeiter können keine Vorgänge gespeichert werden.';row.append(cell);body.append(row);}
 }
 async function loadEmployees(){
  $('employees-status').classList.remove('error');$('employees-status').textContent='Mitarbeiter werden geladen …';
  const showDeleted=$('employee-show-deleted').checked;
  try{
   const [list,allReport,seasonReport]=await Promise.all([api('employees'+(showDeleted?'?deleted=1':'')),api('employee-stats?period=all'),api('employee-stats?period=season')]);if(!csrf)return;
   employeeList=Array.isArray(list)?list:[];employeeAllReport=allReport||{};employeeSeasonReport=seasonReport||{};
   lastEmployeeStats=employeeAllReport;
   renderEmployeeKpis();renderEmployeeChart();renderEmployeeList();
   const deletedCount=employeeList.filter(employeeDeleted).length;
   $('employees-status').textContent=employeeList.length+' Mitarbeiter · '+employeeList.filter(item=>!employeeDeleted(item)&&item.active).length+' aktiv'+(deletedCount?' · '+deletedCount+' gelöscht':'');
  }catch(error){
   $('employees-status').textContent=error.message;$('employees-status').classList.add('error');
   $('employee-chart')?.replaceChildren();$('employee-chart-unassigned').hidden=true;
  }
 }
 $('employee-search').addEventListener('input',renderEmployeeList);
 $('employee-filter').addEventListener('change',renderEmployeeList);
 $('employee-show-deleted').addEventListener('change',()=>{if(employeeSaving)return;loadEmployees()});
 $('employee-new').onclick=()=>openEmployeeDialog(null);
 $('employee-dialog-close').onclick=closeEmployeeDialog;
 $('employee-cancel').onclick=closeEmployeeDialog;
 $('employee-dialog').addEventListener('cancel',event=>{event.preventDefault();closeEmployeeDialog()});
 $('employee-form').addEventListener('input',event=>{employeeDirty=true;employeeMessage('Ungespeicherte Änderung.');if(event.target.id==='employee-total'||event.target.id==='employee-season-total')updateEmployeeTotalHelp();});
 $('employee-color-auto').addEventListener('change',()=>{syncEmployeeColorField();employeeDirty=true;employeeMessage('Ungespeicherte Änderung.');});
 $('employees-reload').onclick=()=>{if(employeeSaving)return;if(employeeDirty&&!confirm('Ungespeicherte Mitarbeiteränderung verwerfen?'))return;resetEmployeeForm();loadEmployees();};
 $('employee-reset-achievements').onclick=async()=>{
  if(employeeSaving||!employeeEditing)return;
  const item=employeeList.find(entry=>Number(entry.id)===Number(employeeEditing)),name=item?.name||'Mitarbeiter';
  if(!confirm('Erfolge von „'+name+'“ zurücksetzen? Der Erfolgsfortschritt beginnt neu; Vorgänge, Einzelstatistik, Saison und Gesamt-Anzeige bleiben unverändert.'))return;
  employeeSaving=true;$('employee-reset-achievements').disabled=true;$('employee-save').disabled=true;$('employee-cancel').disabled=true;$('employee-dialog-close').disabled=true;$('logout').disabled=true;$('change-password').disabled=true;
  employeeMessage('Erfolge werden zurückgesetzt …');
  try{
   const data=await api('employees/'+employeeEditing+'/achievements/reset',{method:'POST',body:'{}'});if(!csrf)return;
   await loadEmployees();
   employeeCurrentStat=employeeStatOf(employeeAllReport,employeeEditing)||employeeCurrentStat;
   employeeSetStats(employeeCurrentStat);
   $('employee-reset-info').textContent=employeeResetLabel(data?.reset_at||employeeCurrentStat?.achievement_reset_at);
   employeeMessage(data?.message||'Erfolgsfortschritt wurde zurückgesetzt.');
  }catch(error){employeeMessage(error.message,true);}
  finally{
   employeeSaving=false;$('employee-reset-achievements').disabled=false;$('employee-save').disabled=false;$('employee-cancel').disabled=false;$('employee-dialog-close').disabled=false;$('logout').disabled=false;$('change-password').disabled=false;
  }
 };
 $('employee-form').addEventListener('submit',async event=>{
  event.preventDefault();if(employeeSaving||!event.currentTarget.reportValidity())return;
  const name=$('employee-name').value.trim(),color=$('employee-color-auto').checked?'':$('employee-color').value;
  const desired=Number($('employee-total').value),recorded=Number(employeeCurrentStat?.recorded_total??0)||0;
  const wasEditing=employeeEditing;
  const editingItem=wasEditing?employeeList.find(entry=>Number(entry.id)===Number(wasEditing)):null;
  const seasonEditable=!wasEditing||!employeeDeleted(editingItem);
  const seasonDesired=Number($('employee-season-total').value),seasonRecorded=Number(employeeCurrentSeasonStat?.recorded_total??0)||0;
  if(!name){employeeMessage('Bitte einen Namen eingeben.',true);return}
  if($('employee-total').value.trim()===''||!Number.isSafeInteger(desired)||desired<0){employeeMessage('Die Gesamt-Vorgänge müssen eine nicht-negative sichere Ganzzahl sein.',true);return}
  const adjustment=desired-recorded;
  if(!Number.isSafeInteger(adjustment)){employeeMessage('Die Anzeige-Korrektur liegt außerhalb des sicheren Zahlenbereichs.',true);return}
  if(seasonEditable&&($('employee-season-total').value.trim()===''||!Number.isSafeInteger(seasonDesired)||seasonDesired<0)){employeeMessage('Die Saison-Vorgänge müssen eine nicht-negative sichere Ganzzahl sein.',true);return}
  const seasonAdjustment=seasonDesired-seasonRecorded;
  if(seasonEditable&&!Number.isSafeInteger(seasonAdjustment)){employeeMessage('Die Saison-Anzeige-Korrektur liegt außerhalb des sicheren Zahlenbereichs.',true);return}
  employeeSaving=true;$('employee-form').inert=true;$('employee-save').disabled=true;$('employee-cancel').disabled=true;$('employee-reset-achievements').disabled=true;$('employee-dialog-close').disabled=true;$('logout').disabled=true;$('change-password').disabled=true;employeeMessage('Mitarbeiter wird gespeichert …');
  try{
   if(wasEditing)await api('employees/'+wasEditing,{method:'POST',body:JSON.stringify({name,color,adjustment,...(seasonEditable?{season_adjustment:seasonAdjustment}:{}),active:$('employee-active').checked,revision:Number($('employee-revision').value)})});
   else await api('employees',{method:'POST',body:JSON.stringify({name,color,adjustment,...(seasonEditable?{season_adjustment:seasonAdjustment}:{})})});
   if(!csrf)return;employeeDirty=false;window.workshopEmployees?.changed();await loadEmployees();resetEmployeeForm();$('employees-status').textContent+=' · gespeichert.';
  }catch(error){employeeMessage(error.message,true);}
  finally{
   employeeSaving=false;$('employee-form').inert=false;$('employee-save').disabled=false;$('employee-cancel').disabled=false;$('employee-reset-achievements').disabled=false;$('employee-dialog-close').disabled=false;$('logout').disabled=false;$('change-password').disabled=false;
  }
 });
 const ACHIEVEMENT_METRICS=[['total','Vorgänge gesamt'],['storage','Einlagerungen'],['wheel_change','Radwechsel'],['reservation','Reservierungen'],['release','Auslagerungen'],['relocation','Umlagerungen']];
 const ACHIEVEMENT_ICONS=['star','trophy','medal','wheel','box','calendar','release','bolt','crown'];
 const ACHIEVEMENT_METRIC_LABELS=Object.fromEntries(ACHIEVEMENT_METRICS);
 let achievements=[],achievementEditing=0,achievementSaving=false,achievementDirty=false,achievementGeneration=0,lastEmployeeStats=null;
 const achievementMessage=(text,error=false)=>{$('achievement-status').textContent=text;$('achievement-status').classList.toggle('error',error)};
 function normalizeAchievement(item){
  const metric=ACHIEVEMENT_METRIC_LABELS[item?.metric]?item.metric:'total';
  return {id:Number(item?.id)||0,name:typeof item?.name==='string'?item.name:'',description:typeof item?.description==='string'?item.description:'',icon:typeof item?.icon==='string'&&item.icon?item.icon:'star',metric,threshold:Math.max(1,Math.min(1000000,Math.trunc(Number(item?.threshold)||1))),sort_order:Math.max(0,Math.trunc(Number(item?.sort_order)||0)),active:item?.active!==false&&item?.active!==0,revision:Number(item?.revision)||0};
 }
 function nextAchievementSort(){return achievements.reduce((max,item)=>Math.max(max,item.sort_order),0)+10;}
 function resetAchievementForm(){
  achievementEditing=0;achievementDirty=false;$('achievement-form').reset();
  $('achievement-id').value='';$('achievement-revision').value='';$('achievement-active').checked=true;$('achievement-sort').value=String(nextAchievementSort());
  $('achievement-form').hidden=true;$('achievement-delete').hidden=true;$('achievement-cancel').hidden=true;
  $('achievement-title').textContent='Erfolg anlegen';$('achievement-preview').replaceChildren();achievementMessage('');
 }
 function updateAchievementPreview(){
  const preview=$('achievement-preview');preview.replaceChildren();
  const threshold=Math.max(1,Math.min(1000000,Math.trunc(Number($('achievement-threshold').value)||1)));
  const metric=ACHIEVEMENT_METRIC_LABELS[$('achievement-metric').value]?$('achievement-metric').value:'total';
  const value=Math.max(0,achievementSampleValue(metric));
  const percent=Math.min(100,Math.round(value/threshold*100));
  const head=document.createElement('p');head.className='achievement-preview-head';
  const title=document.createElement('strong');title.textContent=$('achievement-name').value.trim()||'Erfolg';
  const detail=document.createElement('span');detail.textContent='Mitarbeiter: '+value+' / '+threshold+' '+(ACHIEVEMENT_METRIC_LABELS[metric]||'Vorgänge')+' · '+percent+' %';
  head.append(title,detail);
  const bar=document.createElement('div');bar.className='achievement-progress';bar.setAttribute('role','progressbar');
  bar.setAttribute('aria-valuemin','0');bar.setAttribute('aria-valuemax','100');bar.setAttribute('aria-valuenow',String(percent));bar.setAttribute('aria-label','Beispielfortschritt '+percent+' Prozent');
  const fill=document.createElement('span');fill.style.width=percent+'%';bar.append(fill);
  preview.append(head,bar);
 }
 function achievementSampleValue(metric){
  const items=lastEmployeeStats?.items;
  if(Array.isArray(items)){
   let max=0;
   for(const item of items){
    if(!item||Number(item.employee_id)===0)continue;
    let value=Number(item[metric]||0);if(metric==='total')value-=Number(item.adjustment||0);
    if(value>max)max=value;
   }
   if(max>0)return max;
  }
  return Math.max(1,Math.min(12,Math.round((Number($('achievement-threshold').value)||1)*.48)));
 }
 async function loadAchievements(){
  const generation=++achievementGeneration;achievementDirty=false;
  $('achievements-status').classList.remove('error');$('achievements-status').textContent='Erfolge werden geladen …';$('achievements-restore').disabled=true;
  try{
   const data=await api('achievements');if(!csrf||generation!==achievementGeneration)return;
   const list=Array.isArray(data)?data:Array.isArray(data?.achievements)?data.achievements:Array.isArray(data?.items)?data.items:[];
   achievements=list.map(normalizeAchievement).filter(item=>item.id>0);resetAchievementForm();renderAchievements();
   $('achievements-status').textContent=achievements.length+' Erfolge · '+achievements.filter(item=>item.active).length+' aktiv';
  }catch(error){
   if(generation!==achievementGeneration)return;
   achievements=[];resetAchievementForm();renderAchievements();$('achievements-status').textContent=error.message;$('achievements-status').classList.add('error');
  }finally{if(generation===achievementGeneration)$('achievements-restore').disabled=false;}
 }
 function renderAchievements(){
  const body=$('achievements-list');body.replaceChildren();
  const sorted=[...achievements].sort((a,b)=>a.sort_order-b.sort_order||a.id-b.id);
  if(!sorted.length){
   const row=document.createElement('tr'),cell=document.createElement('td');cell.colSpan=7;cell.textContent='Noch keine Erfolge angelegt. „Standard-Erfolge ergänzen“ stellt die Standardliste wieder her.';row.append(cell);body.append(row);return;
  }
  for(const item of sorted){
   const row=document.createElement('tr');
   for(const value of [item.sort_order]){const cell=document.createElement('td');cell.textContent=value;row.append(cell);}
   const nameCell=document.createElement('td'),name=document.createElement('strong'),description=document.createElement('small');
   name.textContent=item.name;description.className='achievement-row-description';description.textContent=item.description||'';nameCell.append(name,description);row.append(nameCell);
   const iconCell=document.createElement('td');iconCell.className='achievement-icon-cell';iconCell.append(iconNode(item.icon));row.append(iconCell);
   for(const value of [ACHIEVEMENT_METRIC_LABELS[item.metric]||item.metric,item.threshold]){const cell=document.createElement('td');cell.textContent=value;row.append(cell);}
   const statusCell=document.createElement('td'),state=document.createElement('span');
   state.className='achievement-state'+(item.active?' is-active':' is-inactive');state.textContent=item.active?'Aktiv':'Inaktiv';statusCell.append(state);row.append(statusCell);
   const actionCell=document.createElement('td'),actions=document.createElement('div');actions.className='achievement-row-actions';
   const edit=document.createElement('button');edit.type='button';edit.className='secondary';edit.textContent='Bearbeiten';edit.setAttribute('aria-label','Erfolg '+item.name+' bearbeiten');edit.disabled=achievementSaving;edit.onclick=()=>editAchievement(item);
   const remove=document.createElement('button');remove.type='button';remove.className='danger';remove.textContent='Löschen';remove.setAttribute('aria-label','Erfolg '+item.name+' löschen');remove.disabled=achievementSaving;remove.onclick=()=>deleteAchievement(item);
   actions.append(edit,remove);actionCell.append(actions);row.append(actionCell);body.append(row);
  }
 }
 function newAchievement(){
  if(achievementSaving)return;
  if(achievementDirty&&!confirm('Ungespeicherte Erfolgsänderung verwerfen?'))return;
  achievementEditing=0;achievementDirty=false;$('achievement-form').reset();
  $('achievement-id').value='';$('achievement-revision').value='';$('achievement-name').value='';$('achievement-description').value='';
  $('achievement-icon').selectedIndex=0;$('achievement-metric').value='total';$('achievement-threshold').value='1';$('achievement-sort').value=String(nextAchievementSort());$('achievement-active').checked=true;
  $('achievement-form').hidden=false;$('achievement-delete').hidden=true;$('achievement-cancel').hidden=false;$('achievement-title').textContent='Neuen Erfolg anlegen';
  achievementMessage('');updateAchievementPreview();
  $('achievement-form').scrollIntoView?.({behavior:matchMedia('(prefers-reduced-motion: reduce)').matches?'instant':'smooth'});$('achievement-name').focus({preventScroll:true});
 }
 function editAchievement(item){
  if(achievementSaving||!item)return;
  if(achievementDirty&&!confirm('Ungespeicherte Erfolgsänderung verwerfen?'))return;
  achievementEditing=item.id;achievementDirty=false;
  $('achievement-id').value=String(item.id);$('achievement-revision').value=String(item.revision);
  $('achievement-name').value=item.name;$('achievement-description').value=item.description;
  ensureSelectOption($('achievement-icon'),item.icon,iconLabel(item.icon));$('achievement-icon').value=item.icon;
  $('achievement-metric').value=item.metric;$('achievement-threshold').value=String(item.threshold);$('achievement-sort').value=String(item.sort_order);$('achievement-active').checked=item.active;
  $('achievement-form').hidden=false;$('achievement-delete').hidden=false;$('achievement-cancel').hidden=false;$('achievement-title').textContent='Erfolg bearbeiten';
  achievementMessage('');updateAchievementPreview();
  $('achievement-form').scrollIntoView?.({behavior:matchMedia('(prefers-reduced-motion: reduce)').matches?'instant':'smooth'});$('achievement-name').focus({preventScroll:true});
 }
 async function deleteAchievement(item){
  if(achievementSaving||!item)return;
  if(achievementDirty&&!confirm('Ungespeicherte Erfolgsänderung verwerfen?'))return;
  if(!confirm('Erfolg „'+item.name+'“ löschen? Die Definition wird entfernt; der Fortschritt wird nicht gespeichert.'))return;
  achievementSaving=true;$('achievement-form').inert=true;$('logout').disabled=true;$('change-password').disabled=true;achievementMessage('Erfolg wird gelöscht …');
  try{
   await api('achievements/'+item.id,{method:'DELETE',body:JSON.stringify({revision:item.revision})});if(!csrf)return;
   if(achievementEditing===item.id)resetAchievementForm();
   await loadAchievements();achievementMessage('Erfolg „'+item.name+'“ gelöscht.');
  }catch(error){achievementMessage(error.message,true);}
  finally{achievementSaving=false;$('achievement-form').inert=false;$('logout').disabled=false;$('change-password').disabled=false;}
 }
 function initAchievementForm(){
  const icons=$('achievement-icon');icons.replaceChildren();
  for(const key of ACHIEVEMENT_ICONS)icons.add(new Option(iconLabel(key),key));
 }
 $('achievement-form').addEventListener('input',()=>{if(achievementSaving)return;achievementDirty=true;achievementMessage('Ungespeicherte Änderung.');updateAchievementPreview();});
 $('achievement-form').addEventListener('change',()=>{if(achievementSaving)return;achievementDirty=true;achievementMessage('Ungespeicherte Änderung.');updateAchievementPreview();});
 $('achievement-form').addEventListener('submit',async event=>{
  event.preventDefault();if(achievementSaving||!event.currentTarget.reportValidity())return;
  const name=$('achievement-name').value.trim(),description=$('achievement-description').value.trim(),icon=$('achievement-icon').value,metric=$('achievement-metric').value;
  const threshold=Number($('achievement-threshold').value),sortOrder=Number($('achievement-sort').value||0),active=$('achievement-active').checked;
  if(!name){achievementMessage('Bitte einen Namen eingeben.',true);return}
  if(!ACHIEVEMENT_METRIC_LABELS[metric]){achievementMessage('Bitte eine gültige Metrik wählen.',true);return}
  if(!Number.isInteger(threshold)||threshold<1||threshold>1000000){achievementMessage('Die Schwelle muss zwischen 1 und 1000000 liegen.',true);return}
  if(!Number.isInteger(sortOrder)||sortOrder<0||sortOrder>100000){achievementMessage('Die Reihenfolge muss zwischen 0 und 100000 liegen.',true);return}
  const wasEditing=achievementEditing;achievementSaving=true;$('achievement-form').inert=true;$('achievement-save').disabled=true;$('achievement-delete').disabled=true;$('achievement-cancel').disabled=true;$('logout').disabled=true;$('change-password').disabled=true;
  achievementMessage('Erfolg wird gespeichert …');
  try{
   const body={name,description,icon,metric,threshold,sort_order:sortOrder,active};
   if(wasEditing)await api('achievements/'+wasEditing,{method:'POST',body:JSON.stringify({...body,revision:Number($('achievement-revision').value)})});
   else await api('achievements',{method:'POST',body:JSON.stringify(body)});
   if(!csrf)return;achievementDirty=false;resetAchievementForm();await loadAchievements();
   achievementMessage(wasEditing?'Erfolg gespeichert.':'Erfolg angelegt.');
  }catch(error){
   if(error.status===409)achievementMessage('Der Erfolg wurde inzwischen in einer anderen Sitzung geändert. Bitte neu laden.',true);
   else achievementMessage(error.message,true);
  }finally{achievementSaving=false;$('achievement-form').inert=false;$('achievement-save').disabled=false;$('achievement-delete').disabled=false;$('achievement-cancel').disabled=false;$('logout').disabled=false;$('change-password').disabled=false;}
 });
 $('achievement-delete').onclick=()=>{if(achievementSaving)return;const item=achievements.find(a=>a.id===achievementEditing);if(item)deleteAchievement(item);};
 $('achievement-new').onclick=newAchievement;
 $('achievement-cancel').onclick=()=>{if(achievementSaving)return;if(achievementDirty&&!confirm('Ungespeicherte Erfolgsänderung verwerfen?'))return;resetAchievementForm();achievementMessage('Bearbeitung abgebrochen.');};
 $('achievements-reload').onclick=()=>{if(achievementSaving)return;if(achievementDirty&&!confirm('Ungespeicherte Erfolgsänderung verwerfen?'))return;loadAchievements()};
 $('achievements-restore').onclick=async()=>{
  if(achievementSaving)return;
  if(achievementDirty&&!confirm('Ungespeicherte Erfolgsänderung verwerfen?'))return;
  if(!confirm('Fehlende Standard-Erfolge ergänzen? Bestehende Erfolge bleiben erhalten; bei gleichem Namen wird der Standard übersprungen.'))return;
  achievementSaving=true;$('achievements-restore').disabled=true;$('logout').disabled=true;$('change-password').disabled=true;achievementMessage('Standard-Erfolge werden geprüft …');
  try{
   const result=await api('achievements/restore-defaults',{method:'POST',body:'{}'});if(!csrf)return;
   achievementDirty=false;await loadAchievements();
   achievementMessage(Array.isArray(result)?'Standard-Erfolge geprüft · '+result.length+' Erfolge vorhanden.':'Standard-Erfolge geprüft.');
  }catch(error){achievementMessage(error.message,true);}
  finally{achievementSaving=false;$('achievements-restore').disabled=false;$('logout').disabled=false;$('change-password').disabled=false;}
 };
 $('achievement-preview-reveal').onclick=()=>{
  if(!window.AchievementReveal?.preview){achievementMessage('Animationsvorschau ist derzeit nicht verfügbar.',true);return}
  window.AchievementReveal.preview('Test-Mitarbeiter',{
   name:$('achievement-name').value.trim()||'Beispiel-Erfolg',
   description:$('achievement-description').value.trim()||'So sieht ein freigeschalteter Erfolg auf der Startseite aus.',
   icon:$('achievement-icon').value||'star'
  });
  achievementMessage('Animationsvorschau wird angezeigt.');
 };
 initAchievementForm();
 function clearBackupLink(){if(backupURL)URL.revokeObjectURL(backupURL);backupURL='';$('backup-link').hidden=true;$('backup-link').removeAttribute('href');}
 async function loadBackupInfo(){
  $('backup-status').textContent='';$('backup-status').classList.remove('error');
  try{const info=await api('backup/info');if(!csrf)return;$('backup-database').textContent=info.database;$('backup-schema').textContent=info.schema_version;}
  catch(error){$('backup-status').textContent=error.message;$('backup-status').classList.add('error');}
 }
  $('backup-download').addEventListener('click',async()=>{
  if(backupSaving||busy||areaSaving)return;backupSaving=true;$('backup-download').disabled=true;$('logout').disabled=true;$('change-password').disabled=true;clearBackupLink();$('backup-status').classList.remove('error');$('backup-status').textContent='Konsistente Datenbanksicherung wird erstellt …';
  try{
   const result=await api('backup',{method:'POST',body:'{}',download:true});if(!csrf)return;
   backupURL=URL.createObjectURL(result.blob);const link=$('backup-link');link.href=backupURL;link.download=result.filename;link.hidden=false;link.click();
   $('backup-status').textContent='Backup erstellt. Der Download wurde gestartet. ZIP entpacken und uebersicht.html im Browser öffnen.';
  }catch(error){$('backup-status').textContent=error.message;$('backup-status').classList.add('error');}
   finally{backupSaving=false;$('backup-download').disabled=false;$('logout').disabled=false;$('change-password').disabled=false;}
  });
  $('backup-restore-file').addEventListener('change',()=>{
   const file=$('backup-restore-file').files[0];
   $('backup-restore-submit').disabled=!file||backupSaving;
   $('backup-restore-status').textContent=file?`Ausgewählt: ${file.name}`:'';
   $('backup-restore-status').classList.remove('error');
  });
  $('backup-restore-form').addEventListener('submit',async event=>{
   event.preventDefault();if(backupSaving||busy||areaSaving)return;
   const file=$('backup-restore-file').files[0];if(!file)return;
   if(!confirm('Das Backup wird geprüft und beim nächsten Neustart eingespielt. Das ist nur möglich, solange diese Installation noch keine Kundendaten oder Vorgänge enthält. Fortfahren?'))return;
   backupSaving=true;$('backup-download').disabled=true;$('backup-restore-submit').disabled=true;$('backup-restore-file').disabled=true;$('logout').disabled=true;$('change-password').disabled=true;
   $('backup-restore-status').classList.remove('error');$('backup-restore-status').textContent='Backup wird hochgeladen und geprüft …';
   const form=new FormData();form.append('backup',file);
   try{
    const result=await api('backup/restore',{method:'POST',body:form,form:true});if(!csrf)return;
    $('backup-restore-status').textContent=result.message;$('backup-restore-form').reset();
   }catch(error){$('backup-restore-status').textContent=error.message;$('backup-restore-status').classList.add('error');}
   finally{backupSaving=false;$('backup-download').disabled=false;$('backup-restore-submit').disabled=!$('backup-restore-file').files.length;$('backup-restore-file').disabled=false;$('logout').disabled=false;$('change-password').disabled=false;}
  });
  let stockRebuildReady=false;
  function clearCSVImport(){importHash='';stockRebuildReady=false;$('import-file').value='';$('import-confirm').checked=false;$('import-preview-panel').hidden=true;$('import-preview-rows').replaceChildren();$('import-commit').disabled=true;$('import-preview').disabled=true;$('stock-rebuild-commit').disabled=true;$('stock-rebuild-status').textContent='';}
 function csvMessage(message,error=false){$('import-status').textContent=message;$('import-status').classList.toggle('error',error);}
 function csvBusy(value){importBusy=value;for(const id of ['import-file','import-preview','import-confirm','logout','change-password'])$(id).disabled=value;$('import-commit').disabled=value||!importHash||!$('import-confirm').checked;}
 async function loadCSVImports(){
  try{const batches=await api('imports');if(!csrf)return;$('import-list').replaceChildren();
   for(const batch of batches){const row=document.createElement('tr');for(const value of [batch.filename,new Date(batch.imported_at).toLocaleString('de-DE'),batch.rows,batch.imported,batch.duplicates,batch.stock,batch.reservations,batch.conflicts]){const cell=document.createElement('td');cell.textContent=value;row.append(cell)}const cell=document.createElement('td'),link=document.createElement('a');link.href='/api/admin/imports/'+batch.id+'/original';link.textContent='CSV herunterladen';link.download=batch.filename;cell.append(link);row.append(cell);$('import-list').append(row)}
   if(!batches.length){const row=document.createElement('tr'),cell=document.createElement('td');cell.colSpan=9;cell.textContent='Noch keine CSV importiert.';row.append(cell);$('import-list').append(row)}
  }catch(error){csvMessage(error.message,true)}
 }
 $('import-file').addEventListener('change',()=>{importHash='';$('import-confirm').checked=false;$('import-preview-panel').hidden=true;$('import-commit').disabled=true;const file=$('import-file').files[0];$('import-preview').disabled=!file;csvMessage(file?'Datei ausgewählt. Bitte zuerst die Vorschau prüfen.':'');});
 $('import-confirm').addEventListener('change',()=>{$('import-commit').disabled=!importHash||!$('import-confirm').checked||importBusy;});
 function csvForm(){const form=new FormData();form.append('file',$('import-file').files[0]);return form;}
 $('import-preview').addEventListener('click',async()=>{
  const file=$('import-file').files[0];if(!file||importBusy)return;if(file.size>10*1024*1024){csvMessage('Die CSV darf höchstens 10 MiB groß sein.',true);return}
  importHash='';$('import-confirm').checked=false;$('import-preview-panel').hidden=true;csvBusy(true);csvMessage('CSV wird geprüft …');
  try{
   const data=await api('imports/preview',{method:'POST',body:csvForm(),form:true});if(!csrf)return;
   importHash=data.already_imported?'':data.hash;
   $('import-summary').textContent=data.filename+' · '+data.encoding+' · '+data.rows+' Vorgänge · '+data.new+' neu · '+data.duplicates+' bereits vorhanden · '+data.warning_rows+' Zeilen mit Prüfhinweisen · Bestand: '+data.stock+' belegt, '+data.reservations+' reserviert, '+data.conflicts+' Konflikte';
   $('import-preview-rows').replaceChildren();
   const labels={storage:'Neueinlagerung',wheel_change:'Radwechsel',release:'Auslagerung',reservation:'Reservierung',imported:'Sonstiger Altvorgang'};
   for(const item of data.preview){const row=document.createElement('tr');for(const value of [item.line,item.date?new Date(item.date).toLocaleString('de-DE'):'Unbekannt',labels[item.operation],item.name+' · '+item.plate,item.place,item.warnings.join(' ')||'OK']){const cell=document.createElement('td');cell.textContent=value;row.append(cell)}$('import-preview-rows').append(row)}
   $('import-preview-panel').hidden=false;csvMessage(data.already_imported?'Diese Datei wurde bereits importiert. Es werden keine weiteren Vorgänge angelegt.':'Vorschau bereit. Der letzte Vorgang pro gültigem Platz bildet den Anfangsbestand; bestehende Belegungen bleiben unverändert.');
  }catch(error){csvMessage(error.message,true)}finally{csvBusy(false);}
 });
 $('import-commit').addEventListener('click',async()=>{
  if(importBusy||!importHash||!$('import-confirm').checked||!$('import-file').files[0])return;
  const form=csvForm();form.append('confirmed','true');form.append('expected_sha256',importHash);csvBusy(true);csvMessage('Sicherung und Import werden erstellt …');
  try{
   const data=await api('imports/commit',{method:'POST',body:form,form:true});if(!csrf)return;
   importHash='';$('import-confirm').checked=false;await loadCSVImports();
   csvMessage(data.already_imported?'Datei war bereits importiert. Keine neuen Vorgänge angelegt.':'Import gespeichert: '+data.imported+' neue Vorgänge, '+data.duplicates+' bereits vorhanden, '+data.stock+' belegte Plätze, '+data.reservations+' Reservierungen, '+data.conflicts+' Konflikte. Sicherung: '+data.backup);
  }catch(error){csvMessage(error.message,true)}finally{csvBusy(false);}
 });

 function stockRebuildBusy(value){csvBusy(value);$('stock-rebuild-preview').disabled=value;$('stock-rebuild-commit').disabled=value||!stockRebuildReady;}
  function stockRebuildText(data){return data.batches+' Importe · '+data.candidates+' letzte CSV-Bestände · '+data.stock+' neue Belegungen · '+data.reservations+' neue Reservierungen · '+data.accessories_updated+' Zubehör aktualisiert · '+data.superseded+' durch neuere App-Vorgänge ersetzt · '+data.conflicts+' Konflikte · '+data.already_linked+' bereits verknüpft';}
  $('stock-rebuild-preview').addEventListener('click',async()=>{
   if(importBusy)return;stockRebuildReady=false;stockRebuildBusy(true);$('stock-rebuild-status').classList.remove('error');$('stock-rebuild-status').textContent='Gespeicherte CSV-Importe werden geprüft …';
   try{const data=await api('imports/rebuild-stock/preview',{method:'POST',body:'{}'});if(!csrf)return;stockRebuildReady=data.stock+data.reservations+data.accessories_updated>0;$('stock-rebuild-status').textContent=stockRebuildText(data)+(stockRebuildReady?'. Bitte prüfen und anschließend ergänzen.':'. Es sind keine Bestände oder Zubehörwerte zu ergänzen.');}
   catch(error){$('stock-rebuild-status').textContent=error.message;$('stock-rebuild-status').classList.add('error');}
   finally{stockRebuildBusy(false);}
  });
  $('stock-rebuild-commit').addEventListener('click',async()=>{
   if(importBusy||!stockRebuildReady||!confirm('Fehlende CSV-Bestände und Zubehörwerte nach Backup ergänzen? Plätze mit neueren App-Vorgängen, bestehenden Belegungen oder Admin-Korrekturen bleiben unverändert.'))return;
   stockRebuildBusy(true);$('stock-rebuild-status').classList.remove('error');$('stock-rebuild-status').textContent='Backup, Bestandsübernahme und Zubehörreparatur werden erstellt …';
   const form=new FormData();form.append('confirmed','true');
   try{const data=await api('imports/rebuild-stock/commit',{method:'POST',body:form,form:true});if(!csrf)return;stockRebuildReady=false;$('stock-rebuild-status').textContent=stockRebuildText(data)+(data.backup?'. Sicherung: '+data.backup:'. Keine Änderungen; keine Sicherung nötig.');await loadCSVImports();}
   catch(error){$('stock-rebuild-status').textContent=error.message;$('stock-rebuild-status').classList.add('error');}
   finally{stockRebuildBusy(false);}
  });

  function setLabelBusy(value){labelBusy=value;$('logout').disabled=value;$('change-password').disabled=value;}
 const labelMessage=(text,error=false)=>{$('label-status').textContent=text;$('label-status').classList.toggle('error',error)};
 function labelValues(){
  const s=labelConfig.settings;s.enabled=$('label-enabled').checked;s.queue=$('label-queue').value;s.copies=Number($('label-copies').value);s.storage=$('label-storage').checked;s.wheel_change=$('label-wheel-change').checked;
  s.elements=[...$('label-elements').rows].map(row=>{const value=key=>row.querySelector('[data-key="'+key+'"]');return {field:value('field').value,text:value('text').value,...Object.fromEntries(['x','y','width','height','size'].map(key=>[key,Number(value(key).value)])),bold:value('bold').checked}});return s;
 }
 function renderLabelElements(){
  $('label-elements').replaceChildren();labelConfig.settings.elements.forEach((element,index)=>{const row=document.createElement('tr');
   for(const key of ['field','text','x','y','width','height','size','bold']){const cell=document.createElement('td'),input=document.createElement(key==='field'?'select':'input');input.dataset.key=key;input.setAttribute('aria-label','Feld '+(index+1)+' '+key);
    if(key==='field'){for(const [value,label]of Object.entries(labelFields))input.add(new Option(label,value));input.value=element.field}
    else if(key==='bold'){input.type='checkbox';input.checked=element.bold}
    else{input.type=key==='text'?'text':'number';input.value=element[key];if(key==='text')input.maxLength=200;else{input.step='0.5';input.min=key==='size'?'6':(['width','height'].includes(key)?'2':'0');input.max=key==='size'?'32':(['y','height'].includes(key)?'51':'78');input.required=true}}
    cell.append(input);row.append(cell)}
   const cell=document.createElement('td');for(const [text,delta]of [['↑',-1],['↓',1],['Entfernen',0]]){const button=document.createElement('button');button.type='button';button.className='secondary';button.textContent=text;button.setAttribute('aria-label',text+' Feld '+(index+1));button.disabled=delta===-1&&index===0||delta===1&&index===labelConfig.settings.elements.length-1||delta===0&&labelConfig.settings.elements.length===1;button.onclick=()=>{const s=labelValues();if(delta){[s.elements[index],s.elements[index+delta]]=[s.elements[index+delta],s.elements[index]]}else s.elements.splice(index,1);labelDirty=true;renderLabelElements()};cell.append(button)}row.append(cell);$('label-elements').append(row);
  });
 }
 async function loadLabelPrinters(){
  const selected=labelConfig?$('label-queue').value:'';const data=await api('labels/printers');if(!csrf)return;
  $('label-queue').replaceChildren(new Option('Drucker auswählen',''));$('label-printer-list').replaceChildren();
  for(const printer of data.printers){$('label-queue').add(new Option(printer.name,printer.name));const item=document.createElement('li');item.textContent=printer.name+': '+printer.state;$('label-printer-list').append(item)}
  if(selected&&![...$('label-queue').options].some(o=>o.value===selected))$('label-queue').add(new Option(selected+' (nicht gefunden)',selected));$('label-queue').value=selected;
  $('label-printers-status').textContent=data.message+(!data.printers.length?' Keine USB-Druckerwarteschlange gefunden.':'');
 }
 async function loadLabelJobs(){const jobs=await api('labels/jobs');if(!csrf)return;$('label-jobs').replaceChildren();
  const states={pending:'Vorgemerkt',processing:'Übergabe läuft',submitted:'An CUPS übergeben',failed:'Fehlgeschlagen',uncertain:'Übergabe unklar',cancelled:'Abgebrochen'};
   for(const job of jobs){const row=document.createElement('tr');const eventLabel=job.manual?'Manueller Nachdruck · Historie #'+job.event_id:job.event_id?'Historie #'+job.event_id:'Kalibrierung';for(const value of [job.id,eventLabel,states[job.status]||job.status,job.cups_id||'—',job.message||'—']){const cell=document.createElement('td');cell.textContent=value;row.append(cell)}const pdfCell=document.createElement('td'),pdf=document.createElement('a');pdf.href='/api/label-jobs/'+job.id+'/pdf';pdf.target='_blank';pdf.rel='noopener';pdf.textContent='PDF öffnen';pdfCell.append(pdf);row.append(pdfCell);const cell=document.createElement('td');if(['failed','uncertain','pending'].includes(job.status)){const button=document.createElement('button');button.type='button';button.className='secondary';button.textContent=job.status==='pending'?'Abbrechen':'Erneut versuchen';button.onclick=async()=>{const retry=job.status!=='pending';if(!confirm(retry?'Vor erneutem Druck: CUPS und vorhandene Etiketten geprüft? Ein weiterer Ausdruck kann entstehen. Aktuelle gespeicherte Vorlage verwenden?':'Diesen noch nicht übergebenen Auftrag abbrechen?'))return;button.disabled=true;try{await api('labels/jobs/'+job.id,{method:'POST',body:JSON.stringify({action:retry?'retry':'cancel',confirmed:true})});await loadLabelJobs()}catch(error){$('label-jobs-status').textContent=error.message;button.disabled=false}};cell.append(button)}row.append(cell);$('label-jobs').append(row)}$('label-jobs-status').textContent=jobs.length?jobs.length+' letzte Aufträge.':'Noch keine Etikettenaufträge.';
 }
 async function loadLabels(){
  $('label-config-form').inert=true;try{const data=await api('labels/config');if(!csrf)return;labelConfig=data.config;labelFields=data.fields;labelDefault=data.default;labelDirty=false;const s=labelConfig.settings;$('label-enabled').checked=s.enabled;$('label-storage').checked=s.storage;$('label-wheel-change').checked=s.wheel_change;$('label-copies').value=s.copies;$('label-queue').replaceChildren(new Option(s.queue||'Drucker auswählen',s.queue));renderLabelElements();await loadLabelPrinters();await loadLabelJobs();labelMessage('Gespeicherte Vorlage. 78 × 51 mm.');}catch(error){labelMessage(error.message,true)}finally{$('label-config-form').inert=false;}
 }
 $('label-config-form').addEventListener('input',()=>{labelDirty=true;$('label-preview-frame').hidden=true;labelMessage('Ungespeicherte Änderungen. Vorschau prüfen und Einstellungen speichern.');});
 $('label-add').onclick=()=>{if(!labelConfig)return;const s=labelValues();if(s.elements.length>=20){labelMessage('Höchstens 20 Felder.',true);return}s.elements.push({field:'text',text:'Eigener Text',x:3,y:43,width:72,height:5,size:9,bold:false});labelDirty=true;renderLabelElements()};
 $('label-default').onclick=()=>{if(!labelConfig||!confirm('Etikettenlayout durch Standard ersetzen?'))return;labelValues().elements=clone(labelDefault.elements);labelDirty=true;renderLabelElements()};
 $('label-config-form').addEventListener('submit',async event=>{event.preventDefault();if(!labelConfig||labelBusy||accessorySaving)return;labelValues();setLabelBusy(true);$('label-config-form').inert=true;try{const data=await api('labels/config',{method:'POST',body:JSON.stringify(labelConfig)});if(!csrf)return;labelConfig=data.config;labelDirty=false;labelMessage('Drucker und Etikettenvorlage gespeichert.');}catch(error){labelMessage(error.message,true)}finally{setLabelBusy(false);$('label-config-form').inert=false;}});
 $('label-preview').onclick=async()=>{if(!labelConfig||labelBusy||accessorySaving)return;setLabelBusy(true);try{const blob=await api('labels/preview',{method:'POST',body:JSON.stringify(labelValues()),pdf:true});if(!csrf)return;if(labelURL)URL.revokeObjectURL(labelURL);labelURL=URL.createObjectURL(blob);$('label-preview-frame').src=labelURL;$('label-preview-frame').hidden=false;labelMessage('PDF-Vorschau der aktuellen Einstellungen. Noch nicht gespeicherte Änderungen sind enthalten.');}catch(error){labelMessage(error.message,true)}finally{setLabelBusy(false);}};
 $('label-printers-refresh').onclick=async()=>{try{await loadLabelPrinters()}catch(error){labelMessage(error.message,true)}};
 $('label-jobs-refresh').onclick=async()=>{try{await loadLabelJobs()}catch(error){$('label-jobs-status').textContent=error.message}};
 $('label-test').onclick=async()=>{if(labelDirty){labelMessage('Bitte zuerst Einstellungen speichern.',true);return}if(labelBusy||!confirm('Genau ein Kalibrierungsetikett mit den gespeicherten Einstellungen drucken?'))return;setLabelBusy(true);$('label-test').disabled=true;try{const result=await api('labels/test',{method:'POST',body:'{"confirmed":true}'});labelMessage('Kalibrierungsdruck #'+result.id+' vorgemerkt. Auftragsstatus unten aktualisieren.');await loadLabelJobs()}catch(error){labelMessage(error.message,true)}finally{setLabelBusy(false);$('label-test').disabled=false;}};
 setInterval(()=>{if(csrf&&activeSection==='labels'&&!document.hidden&&!labelBusy)loadLabelJobs().catch(()=>{$('label-jobs-status').textContent='Auftragsstatus derzeit nicht verfügbar.'})},5000);

  const documentPrintEvents=[
   {key:'storage',id:'document-print-storage'},
   {key:'wheel_change',id:'document-print-wheel-change'},
   {key:'reservation',id:'document-print-reservation'},
   {key:'release',id:'document-print-release'}
  ];
  const documentPrintMessage=(text,error=false)=>{$('document-print-status').textContent=text;$('document-print-status').classList.toggle('error',error)};
  const documentPrintJobMessage=(text,error=false)=>{$('document-print-jobs-status').textContent=text;$('document-print-jobs-status').classList.toggle('error',error)};
   const documentPrintControlIDs=['document-print-form','document-print-status','document-print-enabled','document-print-manual-enabled','document-print-queue','document-print-copies',...documentPrintEvents.map(event=>event.id),'document-print-save','document-print-test','document-print-printers-status','document-print-printer-list','document-print-jobs-refresh','document-print-jobs-status','document-print-jobs'];
  function documentPrintFormReady(){
   const missing=documentPrintControlIDs.filter(id=>!$(id));
   if(!missing.length)return true;
   const status=$('document-print-status');
   if(status){status.textContent='Belegdrucker-Formular unvollständig geladen. Fehlende Felder: '+missing.join(', ')+'. Bitte die Administration neu laden.';status.classList.add('error')}
   console.error('Fehlende Belegdrucker-Steuerelemente:',missing);
   return false;
  }
  function documentPrintQueueAvailable(queue){
   const select=$('document-print-queue');
   return !!queue&&!!select&&[...select.options].some(option=>option.value===queue);
  }
  function updateDocumentPrintTestButton(){
   const queue=documentPrintConfig?.settings?.queue||'';
   $('document-print-test').disabled=!documentPrintAvailable||documentPrintSaving||!documentPrintConfig||documentPrintConfig.revision<1||!documentPrintQueueAvailable(queue);
  }
   function documentPrintDefaultSettings(){return {version:1,enabled:false,manual_enabled:false,queue:'',copies:1,storage:false,wheel_change:false,reservation:false,release:false}}
  function documentPrintQueueSelect(value){
   const select=$('document-print-queue');value=typeof value==='string'?value:'';
   if(!select)return;
   select.value=[...select.options].some(option=>option.value===value)?value:'';
  }
  function documentPrintSettingsFromForm(){
   if(!documentPrintFormReady())return null;
    return {version:Number(documentPrintConfig?.settings?.version)||1,enabled:$('document-print-enabled').checked,manual_enabled:$('document-print-manual-enabled').checked,queue:$('document-print-queue').value,copies:Number($('document-print-copies').value),storage:$('document-print-storage').checked,wheel_change:$('document-print-wheel-change').checked,reservation:$('document-print-reservation').checked,release:$('document-print-release').checked};
  }
  function applyDocumentPrintSettings(settings,revision){
   if(!documentPrintFormReady())return false;
   const value={...documentPrintDefaultSettings(),...(settings||{})};
   documentPrintConfig={settings:value,revision:Number(revision)||0};
   $('document-print-enabled').checked=!!value.enabled;
   $('document-print-manual-enabled').checked=!!value.manual_enabled;
   $('document-print-copies').value=String(value.copies);
   for(const event of documentPrintEvents)$(event.id).checked=!!value[event.key];
   documentPrintQueueSelect(value.queue);
   return true;
  }
  async function loadDocumentPrint(){
   if(!documentPrintFormReady())return;
   const generation=++documentPrintGeneration;documentPrintDirty=false;
  $('document-print-form').inert=true;$('document-print-save').disabled=true;$('document-print-test').disabled=true;$('document-print-status').classList.remove('error');documentPrintMessage('Belegdruck-Einstellungen werden geladen …');
  try{
   const data=await api('document-print/config');if(!csrf||generation!==documentPrintGeneration)return;
    if(!applyDocumentPrintSettings(data?.config?.settings,data?.config?.revision))return;
   $('document-print-save').disabled=documentPrintConfig.revision<1;
   documentPrintMessage('Gespeicherte Einstellungen · Revision '+documentPrintConfig.revision);
  }catch(error){
   if(generation!==documentPrintGeneration)return;
   documentPrintConfig=null;$('document-print-save').disabled=true;documentPrintMessage(error.message,true);
  }finally{if(generation===documentPrintGeneration)$('document-print-form').inert=false;}
  try{await Promise.all([loadDocumentPrintPrinters(),loadDocumentPrintJobs()]);}
  catch(error){if(generation===documentPrintGeneration)documentPrintMessage(error.message,true);}
  }
  async function loadDocumentPrintPrinters(){
   if(!documentPrintFormReady())return;
   const select=$('document-print-queue'),selected=select.value,configured=documentPrintConfig?.settings?.queue||'',data=await api('document-print/printers');if(!csrf)return;
   $('document-print-printers-status').classList.remove('error');
   select.replaceChildren(new Option('USB-Drucker auswählen',''));$('document-print-printer-list').replaceChildren();
   const printers=Array.isArray(data?.printers)?data.printers:[];
   for(const printer of printers){select.add(new Option(printer.name,printer.name));const item=document.createElement('li');item.textContent=printer.name+': '+(printer.state||'unbekannt');$('document-print-printer-list').append(item)}
   documentPrintAvailable=data?.available===true&&printers.length>0;
   const names=new Set(printers.map(printer=>printer.name));
   const preferred=selected&&names.has(selected)?selected:configured;
   select.value=names.has(preferred)?preferred:'';
   const unsupportedSavedQueue=configured&&!names.has(configured);
   $('document-print-printers-status').textContent=(data?.message||'')+(unsupportedSavedQueue?' Gespeicherte Warteschlange ist keine verfügbare USB-Warteschlange und wird nicht angezeigt. Bitte einen USB-Drucker auswählen und speichern.':'');
   updateDocumentPrintTestButton();
  }
 async function loadDocumentPrintJobs(){
  const jobs=await api('document-print/jobs');if(!csrf)return;$('document-print-jobs').replaceChildren();
  const states={pending:'Vorgemerkt',processing:'Übergabe läuft',submitted:'An CUPS übergeben',failed:'Fehlgeschlagen',uncertain:'Übergabe unklar',cancelled:'Abgebrochen'};
  for(const job of Array.isArray(jobs)?jobs:[]){
   const row=document.createElement('tr');
    for(const value of [job.id,job.manual?'Manueller Nachdruck · Historie #'+job.event_id:job.event_id?'Historie #'+job.event_id:'—',states[job.status]||job.status,job.cups_id||'—',job.message||('Versuche: '+(Number(job.attempts)||0))]){const cell=document.createElement('td');cell.textContent=value;row.append(cell)}
   const pdfCell=document.createElement('td'),pdf=document.createElement('a');pdf.href='/api/document-print-jobs/'+job.id+'/pdf';pdf.target='_blank';pdf.rel='noopener';pdf.textContent='PDF öffnen';pdfCell.append(pdf);row.append(pdfCell);
   const actionCell=document.createElement('td'),actions=document.createElement('div');actions.className='document-print-row-actions';
   const addAction=(text,action)=>{const button=document.createElement('button');button.type='button';button.className=action==='cancel'?'danger':'secondary';button.textContent=text;button.onclick=()=>documentPrintJobAction(job,action);actions.append(button)};
   if(job.status==='pending')addAction('Abbrechen','cancel');
   else if(job.status==='failed'||job.status==='uncertain'){addAction('Erneut versuchen','retry');addAction('Abbrechen','cancel')}
   actionCell.append(actions);row.append(actionCell);$('document-print-jobs').append(row);
  }
  documentPrintJobMessage((Array.isArray(jobs)?jobs.length:0)?jobs.length+' letzte Belegdruck-Aufträge.':'Noch keine Belegdruck-Aufträge.');
 }
 async function documentPrintJobAction(job,action){
  if(documentPrintSaving||!job)return;
  const retry=action==='retry';
  if(!confirm(retry?'Druckauftrag erneut an CUPS übergeben? Vorher prüfen, ob bereits ein Ausdruck entstanden ist.':'Diesen noch nicht übergebenen Belegdruck-Auftrag abbrechen?'))return;
  documentPrintSaving=true;documentPrintJobMessage('Druckauftrag wird aktualisiert …');
  try{await api('document-print/jobs/'+job.id,{method:'POST',body:JSON.stringify({action:retry?'retry':'cancel',confirmed:true})});if(!csrf)return;await loadDocumentPrintJobs();}
  catch(error){documentPrintJobMessage(error.message,true);}
  finally{documentPrintSaving=false;}
 }
 $('document-print-form').addEventListener('input',()=>{if(documentPrintSaving)return;documentPrintDirty=true;documentPrintMessage('Ungespeicherte Änderung.');});
 $('document-print-form').addEventListener('change',()=>{if(documentPrintSaving)return;documentPrintDirty=true;documentPrintMessage('Ungespeicherte Änderung.');});
 $('document-print-reload').onclick=()=>{if(documentPrintSaving)return;if(documentPrintDirty&&!confirm('Ungespeicherte Belegdruck-Einstellungen verwerfen?'))return;loadDocumentPrint()};
 $('document-print-printers-refresh').onclick=async()=>{try{await loadDocumentPrintPrinters()}catch(error){$('document-print-printers-status').textContent=error.message;$('document-print-printers-status').classList.add('error')}};
 $('document-print-jobs-refresh').onclick=async()=>{try{await loadDocumentPrintJobs()}catch(error){documentPrintJobMessage(error.message,true)}};
 $('document-print-form').addEventListener('submit',async event=>{
  event.preventDefault();if(documentPrintSaving||!documentPrintConfig||documentPrintConfig.revision<1)return;
   const settings=documentPrintSettingsFromForm();if(!settings)return;
  if(!Number.isInteger(settings.copies)||settings.copies<1||settings.copies>5){documentPrintMessage('Bitte 1 bis 5 Exemplare wählen.',true);return}
    if((settings.enabled||settings.manual_enabled)&&!settings.queue){documentPrintMessage('Bitte einen USB-Drucker wählen, bevor automatischer oder manueller Belegdruck aktiviert wird.',true);return}
  documentPrintSaving=true;$('document-print-form').inert=true;$('document-print-save').disabled=true;$('document-print-test').disabled=true;$('logout').disabled=true;$('change-password').disabled=true;documentPrintMessage('Belegdruck-Einstellungen werden gespeichert …');
  try{
   const data=await api('document-print/config',{method:'POST',body:JSON.stringify({settings,revision:documentPrintConfig.revision})});if(!csrf)return;
   const config=data?.config||{settings:data?.settings||settings,revision:data?.revision||documentPrintConfig.revision};
   applyDocumentPrintSettings(config.settings,config.revision);documentPrintDirty=false;
   documentPrintMessage('Gespeichert · Revision '+documentPrintConfig.revision+'. Die Einstellungen gelten für neue Belege.');
  }catch(error){
   if(error.status===409)documentPrintMessage('Die Belegdruck-Einstellungen wurden inzwischen in einer anderen Sitzung geändert. Bitte neu laden.',true);
   else documentPrintMessage(error.status===422?'Bitte Eingaben prüfen: '+error.message:error.message,true);
   }finally{documentPrintSaving=false;$('document-print-form').inert=false;$('document-print-save').disabled=!documentPrintConfig||documentPrintConfig.revision<1;updateDocumentPrintTestButton();$('logout').disabled=false;$('change-password').disabled=false;}
  });
  $('document-print-test').onclick=async()=>{
   if(documentPrintSaving||!documentPrintConfig||documentPrintConfig.revision<1)return;
   if(documentPrintDirty){documentPrintMessage('Bitte zuerst die Einstellungen speichern.',true);return}
   if(!documentPrintQueueAvailable(documentPrintConfig.settings.queue)){documentPrintMessage('Bitte zuerst eine lokale USB-Warteschlange auswählen und speichern.',true);return}
   if(!documentPrintAvailable){documentPrintMessage('Keine lokale USB-CUPS-Warteschlange verfügbar. Bitte USB-Drucker und Status aktualisieren.',true);return}
  if(!confirm('Einen Testbeleg (DIN A4) mit den gespeicherten Einstellungen an CUPS übergeben?'))return;
  documentPrintSaving=true;$('document-print-test').disabled=true;documentPrintMessage('Testdruck wird vorgemerkt …');
  try{const result=await api('document-print/test',{method:'POST',body:JSON.stringify({confirmed:true})});if(!csrf)return;documentPrintMessage('Testdruck #'+result.id+' vorgemerkt. Auftragsstatus unten aktualisieren.');await loadDocumentPrintJobs();}
  catch(error){documentPrintMessage(error.message,true);}
   finally{documentPrintSaving=false;updateDocumentPrintTestButton();}
 };
 setInterval(()=>{if(csrf&&activeSection==='document-print'&&!document.hidden&&!documentPrintSaving)loadDocumentPrintJobs().catch(()=>{documentPrintJobMessage('Auftragsstatus derzeit nicht verfügbar.',true)})},5000);


 async function loadAccessories(){
  accessoryRevision=0;$('accessory-save').disabled=true;$('accessory-form').inert=true;$('accessory-status').textContent='Zubehörlisten werden geladen …';
  try{const config=await api('accessory-options');if(!csrf)return;accessoryRevision=config.revision;for(const key of ['hubcaps','bolts','lock'])$('accessory-'+key).value=config.locations[key].join('\n');accessoryDirty=false;$('accessory-status').textContent='Gespeicherte Listen · Revision '+accessoryRevision;$('accessory-save').disabled=false;}
  catch(error){$('accessory-status').textContent=error.message;}
  finally{$('accessory-form').inert=false;}
 }
 $('accessory-form').addEventListener('input',()=>{accessoryDirty=true;$('accessory-status').textContent='Ungespeicherte Änderungen.';});
 $('accessory-reload').onclick=()=>{if(accessorySaving||accessoryDirty&&!confirm('Ungespeicherte Zubehörlisten verwerfen?'))return;loadAccessories()};
  $('accessory-form').addEventListener('submit',async event=>{
  event.preventDefault();if(accessoryRevision<1||accessorySaving||busy||areaSaving||labelBusy||backupSaving||importBusy)return;
  const locations=Object.fromEntries(['hubcaps','bolts','lock'].map(key=>[key,$('accessory-'+key).value.split(/\r?\n/).map(v=>v.trim()).filter(Boolean)]));
  accessorySaving=true;$('accessory-form').inert=true;$('logout').disabled=true;$('change-password').disabled=true;
  try{const config=await api('accessory-options',{method:'POST',body:JSON.stringify({revision:accessoryRevision,locations})});if(!csrf)return;accessoryRevision=config.revision;for(const key of ['hubcaps','bolts','lock'])$('accessory-'+key).value=config.locations[key].join('\n');accessoryDirty=false;$('accessory-status').textContent='Gespeichert. Die Listen gelten beim nächsten Öffnen der Vorgangsformulare. Bereits gespeicherte Daten bleiben erhalten.';}
  catch(error){$('accessory-status').textContent=error.message;}
   finally{accessorySaving=false;$('accessory-form').inert=false;$('logout').disabled=false;$('change-password').disabled=false;}
  });

  async function loadVehicleBrands(){
   vehicleRevision=0;$('vehicle-brands-save').disabled=true;$('vehicle-brand-form').inert=true;$('vehicle-brands-status').textContent='Fahrzeughersteller werden geladen …';
   try{const config=await api('vehicle-brands');if(!csrf)return;vehicleRevision=config.revision;$('vehicle-brands').value=config.brands.join('\n');vehicleDirty=false;$('vehicle-brands-status').textContent='Gespeicherte Liste · Revision '+vehicleRevision;$('vehicle-brands-save').disabled=false;}
   catch(error){$('vehicle-brands-status').textContent=error.message;}
   finally{$('vehicle-brand-form').inert=false;}
  }
  $('vehicle-brand-form').addEventListener('input',()=>{vehicleDirty=true;$('vehicle-brands-status').textContent='Ungespeicherte Änderungen.';});
  $('vehicle-brands-reload').onclick=()=>{if(vehicleSaving||vehicleDirty&&!confirm('Ungespeicherte Fahrzeughersteller verwerfen?'))return;loadVehicleBrands()};
  $('vehicle-brand-form').addEventListener('submit',async event=>{
   event.preventDefault();if(vehicleRevision<1||vehicleSaving)return;
   const brands=$('vehicle-brands').value.split(/\r?\n/).map(value=>value.trim()).filter(Boolean);
   vehicleSaving=true;$('vehicle-brand-form').inert=true;$('logout').disabled=true;$('change-password').disabled=true;
   try{const config=await api('vehicle-brands',{method:'POST',body:JSON.stringify({revision:vehicleRevision,brands})});if(!csrf)return;vehicleRevision=config.revision;$('vehicle-brands').value=config.brands.join('\n');vehicleDirty=false;$('vehicle-brands-status').textContent='Gespeichert. Die Liste gilt in den Formularen beim nächsten Öffnen.';}
   catch(error){$('vehicle-brands-status').textContent=error.message;}
    finally{vehicleSaving=false;$('vehicle-brand-form').inert=false;$('logout').disabled=false;$('change-password').disabled=false;}
  });

  function showUpdateStatus(text,error=false){
   $('updates-status').textContent=text;$('updates-status').classList.toggle('error',error);
  }
  function renderUpdateInfo(info,updateStatus){
    softwareUpdateInfo=info;softwareUpdateState=updateStatus.state||'idle';softwareUpdateRunning=['queued','checking','downloading','stopping','backup','migration','installing','restarting'].includes(softwareUpdateState);
    $('updates-version').textContent='Installiert: '+info.current_version+' · Neueste stabile Version: '+info.latest_version;
    $('updates-notes').textContent=info.notes||'Für dieses Release gibt es keine Release-Hinweise.';
    $('updates-notes-panel').hidden=!info.notes;
    $('updates-install').hidden=!info.update_available;
    $('updates-install').disabled=!info.update_available||!info.updater_ready||softwareUpdateBusy||softwareUpdateRunning||softwareRepoDirty;
    $('updates-check').disabled=softwareUpdateRunning||softwareRepoDirty;
   if(updateStatus.state==='failed')showUpdateStatus(updateStatus.message||'Update fehlgeschlagen.',true);
   else if(updateStatus.state==='completed')showUpdateStatus('Letztes Update auf '+updateStatus.version+' erfolgreich. Backup: '+(updateStatus.backup||'gespeichert.'));
   else if(['queued','checking','downloading','stopping','backup','migration','installing','restarting'].includes(updateStatus.state))showUpdateStatus(updateStatus.message||'Update läuft …');
   else if(info.update_available&&!info.updater_ready)showUpdateStatus('Der geschützte Systemupdater ist nicht installiert. Diese Datei zuerst mit sudo ./reifenapp-linux-arm64 --install einrichten.',true);
   else showUpdateStatus(info.update_available?'Neue Version verfügbar. Vor der Installation wird ein vollständiges Backup erstellt.':'Die installierte Version ist aktuell.');
  }
  async function loadSoftwareUpdates(){
    $('updates-check').disabled=true;$('updates-install').disabled=true;$('updates-repository-form').inert=true;$('updates-version').textContent='GitHub-Repository wird geladen …';
    try{
     const repository=await api('updates/repository');if(!csrf)return;softwareRepoRevision=repository.revision;$('updates-repository').value=repository.repository;softwareRepoDirty=false;$('updates-repository-status').textContent='Gespeichert · Revision '+softwareRepoRevision;$('updates-repository-status').classList.remove('error');
    }catch(error){$('updates-repository-status').textContent=error.message;$('updates-repository-status').classList.add('error');}
    try{
     const updateStatus=await api('updates/status'),info=await api('updates');if(!csrf)return;renderUpdateInfo(info,updateStatus);
    }catch(error){softwareUpdateInfo=null;$('updates-version').textContent='';$('updates-notes-panel').hidden=true;$('updates-install').hidden=true;showUpdateStatus(error.message,true);}
    finally{$('updates-repository-form').inert=false;$('updates-repository-save').disabled=softwareRepoRevision<1||softwareRepoDirty||softwareUpdateRunning;$('updates-repository-reload').disabled=softwareUpdateBusy||softwareUpdateRunning;$('updates-check').disabled=softwareUpdateRunning||softwareRepoDirty;if(softwareUpdateInfo)$('updates-install').disabled=!softwareUpdateInfo.update_available||!softwareUpdateInfo.updater_ready||softwareUpdateBusy||softwareUpdateRunning||softwareRepoDirty;}
  }
  $('updates-repository-form').addEventListener('input',()=>{softwareRepoDirty=true;$('updates-repository-status').textContent='Ungespeicherte Repository-Änderung.';$('updates-repository-status').classList.remove('error');$('updates-repository-save').disabled=false;$('updates-check').disabled=true;$('updates-install').disabled=true;});
  $('updates-repository-form').addEventListener('submit',async event=>{
   event.preventDefault();if(softwareRepoRevision<1||softwareUpdateBusy||softwareUpdateRunning)return;
   softwareUpdateBusy=true;$('updates-repository-form').inert=true;$('logout').disabled=true;$('change-password').disabled=true;
   try{const settings=await api('updates/repository',{method:'POST',body:JSON.stringify({revision:softwareRepoRevision,repository:$('updates-repository').value})});if(!csrf)return;softwareRepoRevision=settings.revision;$('updates-repository').value=settings.repository;softwareRepoDirty=false;$('updates-repository-status').textContent='GitHub-Repository gespeichert · Revision '+softwareRepoRevision;$('updates-repository-status').classList.remove('error');}
   catch(error){$('updates-repository-status').textContent=error.message;$('updates-repository-status').classList.add('error');}
   finally{softwareUpdateBusy=false;$('updates-repository-form').inert=false;$('logout').disabled=false;$('change-password').disabled=false;}
   if(!softwareRepoDirty)await loadSoftwareUpdates();
  });
  $('updates-repository-reload').addEventListener('click',()=>{if(softwareUpdateBusy||softwareUpdateRunning||softwareRepoDirty&&!confirm('Ungespeicherte Repository-Änderung verwerfen?'))return;loadSoftwareUpdates()});
  async function pollSoftwareUpdate(version){
   if(softwareUpdatePoll)clearInterval(softwareUpdatePoll);
   const started=Date.now();let polling=false;
   softwareUpdatePoll=setInterval(async()=>{
    if(polling)return;polling=true;
    try{
     const healthResponse=await fetch('/api/health',{cache:'no-store'});
     if(healthResponse.ok){
      const health=await healthResponse.json();
      if(health.status==='ok'&&health.version===version){clearInterval(softwareUpdatePoll);softwareUpdatePoll=null;softwareUpdateRunning=false;showUpdateStatus('Update erfolgreich. Die neue Version wird geöffnet …');setTimeout(()=>location.reload(),1200);return;}
     }
     const response=await fetch('/api/admin/updates/status',{cache:'no-store'});
     if(response.status===401){clearInterval(softwareUpdatePoll);softwareUpdatePoll=null;location.reload();return;}
      if(response.ok){const updateStatus=await response.json();softwareUpdateState=updateStatus.state||softwareUpdateState;if(updateStatus.state==='failed'){clearInterval(softwareUpdatePoll);softwareUpdatePoll=null;softwareUpdateRunning=false;$('updates-check').disabled=false;$('updates-install').disabled=!softwareUpdateInfo?.update_available||!softwareUpdateInfo?.updater_ready;showUpdateStatus(updateStatus.message||'Update fehlgeschlagen. Vorhandenes Backup: '+(updateStatus.backup||'nicht angegeben'),true);return;}showUpdateStatus(updateStatus.message||'Update wird durchgeführt …');}
      if(Date.now()-started>300000){clearInterval(softwareUpdatePoll);softwareUpdatePoll=null;softwareUpdateRunning=false;$('updates-check').disabled=false;$('updates-install').disabled=!softwareUpdateInfo?.update_available||!softwareUpdateInfo?.updater_ready;showUpdateStatus('Update dauert länger als erwartet. Bitte Verbindung und Dienststatus prüfen.',true);}
    }catch{if(Date.now()-started>300000){clearInterval(softwareUpdatePoll);softwareUpdatePoll=null;softwareUpdateRunning=false;$('updates-check').disabled=false;$('updates-install').disabled=!softwareUpdateInfo?.update_available||!softwareUpdateInfo?.updater_ready;showUpdateStatus('Update-Status derzeit nicht abrufbar. Nach kurzer Wartezeit die Seite neu laden.',true);}}
    finally{polling=false;}
   },2000);
  }
  $('updates-check').addEventListener('click',loadSoftwareUpdates);
  $('updates-install').addEventListener('click',async()=>{
   if(!softwareUpdateInfo?.update_available||softwareUpdateBusy)return;
   if(!confirm('Version '+softwareUpdateInfo.latest_version+' installieren? Vorher wird ein vollständiges Datenbankbackup erstellt. Der Server startet anschließend neu.'))return;
   softwareUpdateBusy=true;$('updates-check').disabled=true;$('updates-install').disabled=true;$('logout').disabled=true;$('change-password').disabled=true;showUpdateStatus('Update wird an den Systemdienst übergeben …');
   try{await api('updates',{method:'POST',body:JSON.stringify({version:softwareUpdateInfo.latest_version})});softwareUpdateRunning=true;showUpdateStatus('Angefordert. Backup und Update laufen; die Verbindung kann kurz abbrechen.');pollSoftwareUpdate(softwareUpdateInfo.latest_version);}
   catch(error){showUpdateStatus(error.message,true);$('updates-check').disabled=false;$('updates-install').disabled=false;}
   finally{softwareUpdateBusy=false;$('logout').disabled=false;$('change-password').disabled=false;}
  });

  $('login-form').addEventListener('submit',async event=>{event.preventDefault();const input=$('password');const password=input.value;input.value='';$('login-status').textContent='Anmeldung …';try{const data=await api('login',{method:'POST',body:JSON.stringify({username:$('username').value,password})});csrf=data.csrf;if(data.must_change)showPasswordChange(true);else await enter();$('login-status').textContent=''}catch(error){$('login-status').textContent=error.message}});
 function showPasswordChange(required){hideSections();
   document.body.classList.remove('editor-focus','admin-authenticated');$('editor-back').hidden=true;
  loadGeneration++;$('login-panel').hidden=true;$('editor').hidden=true;$('password-panel').hidden=false;$('logout').hidden=false;$('change-password').hidden=true;
  $('current-password-label').hidden=required;$('current-password').required=!required;$('current-password').disabled=required;$('cancel-password').hidden=required;
  $('password-title').textContent=required?'Neues Admin-Passwort festlegen':'Admin-Passwort ändern';
  $('password-help').textContent=required?'Bitte das Startpasswort jetzt durch ein eigenes Passwort ersetzen. Erst danach wird die Administration freigeschaltet.':'Aktuelles Passwort eingeben und ein neues Passwort wählen (mindestens 12 Zeichen).';
  $('password-form').reset();$('password-status').textContent='';$('password-panel').scrollIntoView();(required?$('new-password'):$('current-password')).focus();
 }
  $('change-password').addEventListener('click',()=>{if((dirty||areaDirty||overlayDirty||startDirty||achievementDirty||labelDirty||documentPrintDirty||seasonDirty||accessoryDirty||vehicleDirty||softwareRepoDirty||employeeDirty||window.inventoryAdminHasUnsaved?.())&&!confirm('Ungespeicherte Änderungen verwerfen?'))return;showPasswordChange(false)});
 $('cancel-password').addEventListener('click',async()=>{try{$('password-form').reset();await enter()}catch(error){$('password-status').textContent=error.message}});
 $('password-form').addEventListener('submit',async event=>{
  event.preventDefault();if($('save-password').disabled)return;if($('new-password').value!==$('confirm-password').value){$('password-status').textContent='Die neuen Passwörter stimmen nicht überein.';return}
  const body={current_password:$('current-password').value,new_password:$('new-password').value,confirm_password:$('confirm-password').value};const enabled=[...$('password-form').elements].filter(el=>!el.disabled);enabled.forEach(el=>el.disabled=true);$('logout').disabled=true;$('password-status').textContent='Passwort wird gespeichert …';
  try{const data=await api('password',{method:'POST',body:JSON.stringify(body)});csrf=data.csrf;$('password-form').reset();await enter();status('Neues Admin-Passwort gespeichert. Bisherige Anmeldungen wurden beendet.');}
  catch(error){$('password-status').textContent=error.message}finally{enabled.forEach(el=>el.disabled=false);$('save-password').disabled=false;$('logout').disabled=false}
 });
  $('logout').addEventListener('click',async()=>{if((dirty||areaDirty||overlayDirty||startDirty||achievementDirty||labelDirty||documentPrintDirty||seasonDirty||accessoryDirty||vehicleDirty||softwareRepoDirty||employeeDirty||window.inventoryAdminHasUnsaved?.())&&!confirm('Ungespeicherte Änderungen verwerfen?'))return;if(areaSaving||busy||overlaySaving||startSaving||achievementSaving||backupSaving||importBusy||labelBusy||accessorySaving||vehicleSaving||softwareUpdateBusy||seasonSaving||documentPrintSaving)return;try{await api('logout',{method:'POST',body:'{}'});dirty=false;areaDirty=false;overlayDirty=false;startDirty=false;achievementDirty=false;labelDirty=false;documentPrintDirty=false;seasonDirty=false;accessoryDirty=false;vehicleDirty=false;softwareRepoDirty=false;state=null;showLogin()}catch(error){status(error.message,true)}});
 $('operation').addEventListener('change',async()=>{if(dirty&&!confirm('Ungespeicherte Änderungen verwerfen?')){$('operation').value=state.operation;return}try{await load()}catch(error){status(error.message,true)}});
 $('reload').addEventListener('click',async()=>{if(dirty&&!confirm('Ungespeicherte Änderungen verwerfen?'))return;try{await load()}catch(error){status(error.message,true)}});
 function add(type){if(state.template.elements.length>=100){status('Maximal 100 Elemente erlaubt.',true);return}remember();let id;do{id='element-'+Date.now()+'-'+(++counter)}while(state.template.elements.some(e=>e.id===id));
  const e={id,type,text:type==='text'?'Neuer Text':'',field:type==='field'?$('palette-field').value:'',x:25,y:25,width:type==='line'?100:60,height:type==='line'?2:15,font_size:12,bold:false,align:'L',color:'#000000',background:'#ffffff',stroke:type==='line'||type==='box'?0.3:0};alignPosition(e);state.template.elements.push(e);selected=e.id;paint();}
 for(const type of ['text','field','line','box'])$('add-'+type).addEventListener('click',()=>add(type));
 $('import-logo').addEventListener('click',()=>{if(!busy)$('logo-file').click()});
 $('logo-file').addEventListener('change',async()=>{
  const file=$('logo-file').files[0];$('logo-file').value='';if(!file||busy||!state)return;
  if(state.template.elements.length>=100){status('Maximal 100 Elemente erlaubt.',true);return}
  busy=true;$('editor').inert=true;$('logout').disabled=true;$('change-password').disabled=true;status('Logo wird lokal aufbereitet …');
  try{
   const logo=await window.importLogo(file);
   const total=state.template.elements.reduce((bytes,e)=>bytes+(e.type==='image'?Math.floor((e.image.length-22)*3/4):0),0);
   if(total+Math.floor((logo.data.length-22)*3/4)>4*1024*1024)throw Error('Logos einer Vorlage dürfen zusammen höchstens 4 MiB belegen. Bitte vorhandene Logos entfernen oder kleinere Grafiken verwenden.');
   remember();const scale=Math.min(60/logo.width,80/logo.height),width=Math.max(1,logo.width*scale),height=Math.max(1,logo.height*scale);
   const e={id:'logo-'+Date.now()+'-'+(++counter),type:'image',image:logo.data,text:'',field:'',x:25,y:15,width,height,font_size:12,bold:false,align:'L',color:'#000000',background:'#ffffff',stroke:0};
   alignPosition(e);state.template.elements.push(e);selected=e.id;paint();status('Logo importiert. Ziehen oder skalieren; das Seitenverhältnis bleibt im Rahmen erhalten. Mit „Speichern & aktivieren“ übernehmen.');
  }catch(error){status(error.message,true)}finally{busy=false;$('editor').inert=false;$('logout').disabled=false;$('change-password').disabled=false;}
 });
 $('properties').addEventListener('submit',event=>event.preventDefault());
 for(const key of ['text','field','x','y','width','height','font_size','align','color','background','stroke','bold'])$('prop-'+key).addEventListener('change',()=>{
  const e=selectedElement();if(!e)return;const control=$('prop-'+key);if(control.type==='number'&&!control.checkValidity()){status('Bitte gültige Abmessungen eingeben.',true);properties();return}
  remember();e[key]=key==='bold'?control.checked:control.type==='number'?Number(control.value):control.value;bounded(e);paint();
 });
 function remove(){const e=selectedElement();if(!e)return;if(state.template.elements.length===1){status('Mindestens ein Element behalten.',true);return}remember();state.template.elements=state.template.elements.filter(item=>item.id!==selected);selected='';paint()}
 $('delete').addEventListener('click',remove);
 $('duplicate').addEventListener('click',()=>{const e=selectedElement();if(!e||state.template.elements.length>=100)return;remember();const item={...clone(e),id:'element-'+Date.now()+'-'+(++counter),x:gridStep()?gridNext(e.x,1):e.x+3,y:gridStep()?gridNext(e.y,1):e.y+3};bounded(item);state.template.elements.push(item);selected=item.id;paint()});
 for(const [id,delta]of [['backward',-1],['forward',1]])$(id).addEventListener('click',()=>{const i=state.template.elements.findIndex(e=>e.id===selected);if(i<0||(delta<0&&i===0)||(delta>0&&i===state.template.elements.length-1))return;remember();const [item]=state.template.elements.splice(i,1);if(delta<0)state.template.elements.unshift(item);else state.template.elements.push(item);paint()});
 function history(back){const from=back?undo:redo,to=back?redo:undo;if(!from.length)return;to.push(clone(state.template));state.template=from.pop();selected='';dirty=true;paint()}
 $('undo').addEventListener('click',()=>history(true));$('redo').addEventListener('click',()=>history(false));
 $('reset').addEventListener('click',()=>{if(!confirm('Entwurf durch die Ausgangsvorlage ersetzen? Gespeichert wird erst mit „Speichern & aktivieren“.'))return;remember();state.template=clone(defaults);selected='';paint()});
 $('zoom').addEventListener('change',zoom);
 let fitFrame=0;
 function scheduleFit(){if(fitFrame)return;fitFrame=requestAnimationFrame(()=>{fitFrame=0;fitWorkspaceHeight();if($('zoom').value==='fit')zoom()});}
 if(typeof ResizeObserver==='function')new ResizeObserver(scheduleFit).observe($('paper-scroll'));
 window.addEventListener('resize',scheduleFit);
 $('grid').addEventListener('change',()=>{updateGrid();status(gridStep()?'Raster: '+gridStep()+' mm. Alt beim Ziehen erlaubt freie Bewegung.':'Raster ausgeschaltet. Freie Positionierung aktiv.');});
 $('paper').addEventListener('focusin',event=>{
  const node=event.target.closest('.item');if(!node||node.dataset.id===selected)return;
  selected=node.dataset.id;for(const item of $('paper').children){item.classList.toggle('selected',item.dataset.id===selected);item.querySelector('.resize-handle')?.remove();}
  const handle=document.createElement('span');handle.className='resize-handle';handle.setAttribute('aria-hidden','true');node.append(handle);properties();
 });
 $('paper').addEventListener('pointerdown',event=>{
  if(busy||event.button!==0)return;const node=event.target.closest('.item');if(!node){selected='';paint();return}event.preventDefault();selected=node.dataset.id;const e=selectedElement();drag={moved:false,pointer:event.pointerId,startX:event.clientX,startY:event.clientY,element:clone(e),resize:event.target.classList.contains('resize-handle')};$('paper').setPointerCapture(event.pointerId);$('paper').focus();paint();
 });
 $('paper').addEventListener('pointermove',event=>{
  if(!drag||event.pointerId!==drag.pointer)return;const e=selectedElement();if(!e)return;const scale=96/25.4*effectiveZoom(),dx=(event.clientX-drag.startX)/scale,dy=(event.clientY-drag.startY)/scale;
  if(!drag.moved){if(Math.abs(dx)+Math.abs(dy)<0.2)return;remember();drag.moved=true;}
  const step=event.altKey?0:gridStep();
  if(drag.resize){const right=snap(drag.element.x+drag.element.width+dx,step),bottom=snap(drag.element.y+drag.element.height+dy,step);e.width=Math.min(210-e.x,Math.max(1,right-e.x));e.height=Math.min(297-e.y,Math.max(1,bottom-e.y))}else{e.x=snap(drag.element.x+dx,step);e.y=snap(drag.element.y+dy,step)}bounded(e);paint();
 });
 for(const type of ['pointerup','pointercancel','lostpointercapture'])$('paper').addEventListener(type,()=>drag=null);
 document.addEventListener('keydown',event=>{
  if(busy||$('editor').hidden||event.target.matches('input,textarea,select'))return;
  if((event.ctrlKey||event.metaKey)&&event.key.toLowerCase()==='z'){event.preventDefault();history(!event.shiftKey);return}
  if((event.ctrlKey||event.metaKey)&&event.key.toLowerCase()==='y'){event.preventDefault();history(false);return}
  if(event.key==='Delete'){event.preventDefault();remove();return}
  const deltas={ArrowLeft:[-1,0],ArrowRight:[1,0],ArrowUp:[0,-1],ArrowDown:[0,1]},e=selectedElement();if(e&&deltas[event.key]){event.preventDefault();remember();const multiple=event.shiftKey?2:1;if(deltas[event.key][0])e.x=gridNext(e.x,deltas[event.key][0],multiple);if(deltas[event.key][1])e.y=gridNext(e.y,deltas[event.key][1],multiple);bounded(e);paint()}
 });
 async function persist(enabled){if(busy)return;busy=true;$('editor').inert=true;$('logout').disabled=true;$('change-password').disabled=true;$('save').disabled=true;$('standard').disabled=true;
  try{state=await api('layout',{method:'POST',body:JSON.stringify({...state,enabled})});dirty=false;paint();status(enabled?'Layout gespeichert und für neue PDF-Abrufe aktiviert.':'Standardbeleg aktiviert. Eigener Entwurf bleibt gespeichert.')}
  catch(error){status(error.message,true)}finally{busy=false;$('editor').inert=false;$('logout').disabled=false;$('change-password').disabled=false;$('save').disabled=false;$('standard').disabled=false}
 }
 $('save').addEventListener('click',()=>persist(true));$('standard').addEventListener('click',()=>persist(false));
 $('preview').addEventListener('click',async()=>{try{const blob=await api('preview',{method:'POST',body:JSON.stringify(state),pdf:true});if(previewURL)URL.revokeObjectURL(previewURL);previewURL=URL.createObjectURL(blob);$('pdf-preview').src=previewURL;$('preview-panel').hidden=false;$('preview-panel').scrollIntoView({behavior:matchMedia('(prefers-reduced-motion: reduce)').matches?'instant':'smooth'});status('Echte PDF-Vorschau erzeugt. Noch nicht gespeicherte Änderungen sind enthalten.')}catch(error){status(error.message,true)}});
 $('close-preview').addEventListener('click',()=>{$('preview-panel').hidden=true;$('pdf-preview').removeAttribute('src');if(previewURL){URL.revokeObjectURL(previewURL);previewURL=''}});
  window.addEventListener('beforeunload',event=>{if(dirty||areaDirty||overlayDirty||startDirty||achievementDirty||vehicleDirty||softwareRepoDirty||employeeDirty||seasonDirty||documentPrintDirty||labelDirty||accessoryDirty){event.preventDefault();event.returnValue=''}});
 (async()=>{try{const response=await fetch('/api/admin/session',{cache:'no-store'});const data=await response.json();if(response.ok){csrf=data.csrf;if(data.must_change)showPasswordChange(true);else await enter()}else if(response.status!==401){$('login-status').textContent=data.error||'Anmeldung derzeit nicht verfügbar.'}}catch{$('login-status').textContent='Verbindung zum Server nicht möglich.'}})();
})();
