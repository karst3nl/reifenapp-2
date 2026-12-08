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
  function hideSections(){for(const id of ['admin-nav','overlay-panel','areas-panel','stock-records-panel','employees-panel','backup-panel','import-panel','labels-panel','accessories-panel','vehicle-panel','updates-panel','editor'])$(id).hidden=true;}
 function showLogin(){if(labelURL){URL.revokeObjectURL(labelURL);labelURL=''}window.stockRecordsReset?.();resetEmployeeForm();$('label-preview-frame').removeAttribute('src');$('label-preview-frame').hidden=true;clearCSVImport();clearBackupLink();hideSections();document.body.classList.remove('editor-focus');$('editor-back').hidden=true;loadGeneration++;overlayGeneration++;overlayRevision=0;overlayDirty=false;csrf='';$('password-form').reset();$('password').value='';$('login-panel').hidden=false;$('editor').hidden=true;$('logout').hidden=true;$('change-password').hidden=true;$('password-panel').hidden=true;if(previewURL){URL.revokeObjectURL(previewURL);previewURL=''}$('pdf-preview').removeAttribute('src');}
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
  $('login-panel').hidden=true;$('password-panel').hidden=true;$('admin-nav').hidden=false;$('logout').hidden=false;$('change-password').hidden=false;
  fields=await api('fields');for(const id of ['palette-field','prop-field']){$(id).replaceChildren();for(const f of fields)$(id).add(new Option(f.label,f.key))}
  if(state&&dirty){$('operation').value=state.operation;const [data,sample]=await Promise.all([api('layout?operation='+state.operation),api('values?operation='+state.operation)]);defaults=data.default;values=sample;paint();zoom();status('Sitzung erneuert. Ungespeicherter Entwurf bleibt geöffnet.');}else{await load();}await document.fonts.load('12px Receipt');await document.fonts.load('bold 12px Receipt');paint();await selectSection(activeSection);
 }
  let activeSection='areas',areaRevision=0,areaSaving=false,areaDirty=false,areaGeneration=0,overlayRevision=0,overlaySaving=false,overlayDirty=false,overlayGeneration=0,backupSaving=false,backupURL='',importBusy=false,importHash='',labelConfig=null,labelFields={},labelDefault=null,labelDirty=false,labelBusy=false,labelURL='',accessorySaving=false,accessoryDirty=false,accessoryRevision=0,vehicleSaving=false,vehicleDirty=false,vehicleRevision=0,softwareUpdateBusy=false,softwareUpdateRunning=false,softwareUpdateState='',softwareUpdateInfo=null,softwareUpdatePoll=null,softwareRepoRevision=0,softwareRepoDirty=false,employeeSaving=false,employeeEditing=0,employeeDirty=false;
 const areaMessage=(text,error=false)=>{$('area-status').textContent=text;$('area-status').classList.toggle('error',error)};
 async function selectSection(section){
     if(busy||areaSaving||overlaySaving||backupSaving||importBusy||labelBusy||accessorySaving||vehicleSaving||softwareUpdateBusy||employeeSaving)return;
    if(activeSection==='pdf'&&section!=='pdf'&&dirty&&!confirm('Ungespeicherte PDF-Änderungen verwerfen?'))return;
    if(section!==activeSection&&overlayDirty&&!confirm('Ungespeicherte Overlay-Farben verwerfen?'))return;
    if(section==='overlay'&&section===activeSection&&overlayDirty&&!confirm('Ungespeicherte Overlay-Farben verwerfen?'))return;
    if(section!==activeSection&&accessoryDirty&&!confirm('Ungespeicherte Zubehörlisten verwerfen?'))return;
    if(section!==activeSection&&vehicleDirty&&!confirm('Ungespeicherte Fahrzeughersteller verwerfen?'))return;
    if(section!==activeSection&&softwareRepoDirty&&!confirm('Ungespeichertes GitHub-Repository verwerfen?'))return;
  if(section!==activeSection&&labelDirty&&!confirm('Ungespeicherte Etikettenänderungen verwerfen?'))return;
  if(section!==activeSection&&areaDirty&&!confirm('Ungespeicherte Lagerplatzänderungen verwerfen?'))return;
  if(section!==activeSection&&employeeDirty&&!confirm('Ungespeicherte Mitarbeiteränderung verwerfen?'))return;
     if(section!==activeSection){overlayDirty=false;accessoryDirty=false;vehicleDirty=false;softwareRepoDirty=false;labelDirty=false;areaDirty=false;employeeDirty=false;$('area-form').hidden=true;resetEmployeeForm();}
     activeSection=section;$('editor').hidden=section!=='pdf';$('overlay-panel').hidden=section!=='overlay';$('areas-panel').hidden=section!=='areas';$('stock-records-panel').hidden=section!=='stock-records';$('employees-panel').hidden=section!=='employees';$('backup-panel').hidden=section!=='backup';$('import-panel').hidden=section!=='import';$('labels-panel').hidden=section!=='labels';$('accessories-panel').hidden=section!=='accessories';$('vehicle-panel').hidden=section!=='vehicles';$('updates-panel').hidden=section!=='updates';
     const focus=section==='pdf';document.body.classList.toggle('editor-focus',focus);$('editor-back').hidden=!focus;
     if(focus)requestAnimationFrame(()=>{if(activeSection==='pdf'&&!$('editor').hidden)$('paper').focus({preventScroll:true})});
     for(const [id,name] of [['nav-areas','areas'],['nav-overlay','overlay'],['nav-stock-records','stock-records'],['nav-employees','employees'],['nav-pdf','pdf'],['nav-backup','backup'],['nav-import','import'],['nav-labels','labels'],['nav-accessories','accessories'],['nav-vehicles','vehicles'],['nav-updates','updates']]){$(id).setAttribute('aria-pressed',String(name===section));$(id).classList.toggle('secondary',name!==section);}
     if(section==='areas')await loadAreas();else if(section==='overlay')await loadOverlay();else if(section==='stock-records')await window.stockRecordsLoad?.();else if(section==='employees')await loadEmployees();else if(section==='backup')await loadBackupInfo();else if(section==='import')await loadCSVImports();else if(section==='labels')await loadLabels();else if(section==='accessories')await loadAccessories();else if(section==='vehicles')await loadVehicleBrands();else if(section==='updates')await loadSoftwareUpdates();else{fitWorkspaceHeight();zoom();paint();}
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
  $('nav-overlay').onclick=()=>selectSection('overlay');$('nav-accessories').onclick=()=>selectSection('accessories');$('nav-vehicles').onclick=()=>selectSection('vehicles');$('nav-updates').onclick=()=>selectSection('updates');$('nav-labels').onclick=()=>selectSection('labels');$('nav-areas').onclick=()=>selectSection('areas');$('nav-stock-records').onclick=()=>selectSection('stock-records');$('nav-employees').onclick=()=>selectSection('employees');$('nav-pdf').onclick=()=>selectSection('pdf');$('nav-backup').onclick=()=>selectSection('backup');$('nav-import').onclick=()=>selectSection('import');$('editor-back').onclick=async()=>{await selectSection('areas');$('nav-areas').focus();};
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
 const employeeMessage=(text,error=false)=>{$('employee-form-status').textContent=text;$('employee-form-status').classList.toggle('error',error)};
 function resetEmployeeForm(){
  employeeEditing=0;employeeDirty=false;$('employee-form').reset();$('employee-id').value='';$('employee-revision').value='';
  $('employee-color-auto').checked=true;$('employee-color').value='#b45309';syncEmployeeColorField();
  $('employee-active-row').hidden=true;$('employee-cancel').hidden=true;$('employee-save').textContent='Mitarbeiter anlegen';employeeMessage('');
 }
 function syncEmployeeColorField(){$('employee-color').disabled=$('employee-color-auto').checked;}
 function editEmployee(item){
  if(employeeSaving)return;
  if(employeeDirty&&!confirm('Ungespeicherte Mitarbeiteränderung verwerfen?'))return;
  employeeEditing=item.id;employeeDirty=false;$('employee-id').value=item.id;$('employee-revision').value=item.revision;$('employee-name').value=item.name;
  const color=typeof item.color==='string'?item.color.trim():'';
  $('employee-color-auto').checked=!color;$('employee-color').value=color||'#b45309';syncEmployeeColorField();
  $('employee-active').checked=item.active;$('employee-active-row').hidden=false;$('employee-cancel').hidden=false;$('employee-save').textContent='Änderung speichern';employeeMessage('');$('employee-name').focus();
 }
 async function loadEmployees(){
  $('employees-status').classList.remove('error');$('employees-status').textContent='Mitarbeiter werden geladen …';
  try{
   const [list,report]=await Promise.all([api('employees'),api('employee-stats?period=all')]);if(!csrf)return;
   const stats=new Map(report.items.map(item=>[item.employee_id,item]));$('employees-list').replaceChildren();
   window.EmployeeChart?.render($('employee-chart'),report);
   const unassignedCount=Number(report.unassigned||0),unassignedHint=$('employee-chart-unassigned');
   unassignedHint.hidden=unassignedCount<=0;unassignedHint.textContent=unassignedCount>0?`Nicht zugeordnet: ${unassignedCount} ${unassignedCount===1?'Vorgang':'Vorgänge'} ohne Mitarbeiter.`:'';
   if(!list.length){const row=document.createElement('tr'),cell=document.createElement('td');cell.colSpan=11;cell.textContent='Noch keine Mitarbeiter angelegt. Ohne aktiven Mitarbeiter können keine Vorgänge gespeichert werden.';row.append(cell);$('employees-list').append(row);}
   for(const item of list){
    const stat=stats.get(item.id)||{storage:0,wheel_change:0,reservation:0,release:0,relocation:0,correction:0,total:0},row=document.createElement('tr');
    const nameCell=document.createElement('td');nameCell.textContent=item.name;row.append(nameCell);
    const color=typeof item.color==='string'?item.color.trim():'',colorCell=document.createElement('td'),swatch=document.createElement('span');
    colorCell.className='employee-color-cell';swatch.className='employee-color-swatch';swatch.setAttribute('aria-hidden','true');
    if(color){swatch.style.background=color;swatch.title=color;}else{swatch.classList.add('is-auto');const autoLabel=document.createElement('span');autoLabel.className='employee-color-auto-label';autoLabel.textContent='Auto';colorCell.append(autoLabel);}
    colorCell.prepend(swatch);row.append(colorCell);
    for(const value of [item.active?'Aktiv':'Inaktiv',stat.storage,stat.wheel_change,stat.reservation,stat.release,stat.relocation,stat.correction,stat.total]){const cell=document.createElement('td');cell.textContent=value;row.append(cell);}
    const cell=document.createElement('td'),button=document.createElement('button');button.type='button';button.className='secondary';button.textContent='Bearbeiten';button.setAttribute('aria-label','Mitarbeiter '+item.name+' bearbeiten');button.onclick=()=>editEmployee(item);cell.append(button);row.append(cell);$('employees-list').append(row);
   }
   const unassigned=stats.get(0);
   if(unassigned?.total||unassigned?.correction){const row=document.createElement('tr');for(const value of ['Nicht zugeordnet','—','—',unassigned.storage,unassigned.wheel_change,unassigned.reservation,unassigned.release,unassigned.relocation,unassigned.correction,unassigned.total,'—']){const cell=document.createElement('td');cell.textContent=value;row.append(cell);}$('employees-list').append(row);}
   $('employees-status').textContent=list.length+' Mitarbeiter · '+list.filter(item=>item.active).length+' aktiv';
  }catch(error){$('employees-status').textContent=error.message;$('employees-status').classList.add('error');$('employee-chart')?.replaceChildren();$('employee-chart-unassigned').hidden=true;}
 }
 $('employee-form').addEventListener('input',()=>{employeeDirty=true;employeeMessage('Ungespeicherte Änderung.');});
 $('employee-color-auto').addEventListener('change',()=>{syncEmployeeColorField();employeeDirty=true;employeeMessage('Ungespeicherte Änderung.');});
 $('employee-cancel').onclick=()=>{if(employeeSaving)return;resetEmployeeForm();};
 $('employees-reload').onclick=()=>{if(employeeSaving)return;if(employeeDirty&&!confirm('Ungespeicherte Mitarbeiteränderung verwerfen?'))return;resetEmployeeForm();loadEmployees();};
 $('employee-form').addEventListener('submit',async event=>{
  event.preventDefault();if(employeeSaving||!event.currentTarget.reportValidity())return;
  const name=$('employee-name').value.trim(),color=$('employee-color-auto').checked?'':$('employee-color').value;if(!name)return;
  employeeSaving=true;$('employee-form').inert=true;$('logout').disabled=true;$('change-password').disabled=true;employeeMessage('Mitarbeiter wird gespeichert …');
  try{
   if(employeeEditing)await api('employees/'+employeeEditing,{method:'POST',body:JSON.stringify({name,color,active:$('employee-active').checked,revision:Number($('employee-revision').value)})});
   else await api('employees',{method:'POST',body:JSON.stringify({name,color})});
   if(!csrf)return;resetEmployeeForm();window.workshopEmployees?.changed();await loadEmployees();$('employees-status').textContent+=' · gespeichert.';
  }catch(error){employeeMessage(error.message,true);}
  finally{employeeSaving=false;$('employee-form').inert=false;$('logout').disabled=false;$('change-password').disabled=false;}
 });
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
   try{const data=await api('imports/rebuild-stock/commit',{method:'POST',body:form,form:true});if(!csrf)return;stockRebuildReady=false;$('stock-rebuild-status').textContent=stockRebuildText(data)+'. Sicherung: '+data.backup;await loadCSVImports();}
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
  for(const job of jobs){const row=document.createElement('tr');for(const value of [job.id,job.event_id?'Historie #'+job.event_id:'Kalibrierung',states[job.status]||job.status,job.cups_id||'—',job.message||'—']){const cell=document.createElement('td');cell.textContent=value;row.append(cell)}const cell=document.createElement('td');if(['failed','uncertain','pending'].includes(job.status)){const button=document.createElement('button');button.type='button';button.className='secondary';button.textContent=job.status==='pending'?'Abbrechen':'Erneut versuchen';button.onclick=async()=>{const retry=job.status!=='pending';if(!confirm(retry?'Vor erneutem Druck: CUPS und vorhandene Etiketten geprüft? Ein weiterer Ausdruck kann entstehen. Aktuelle gespeicherte Vorlage verwenden?':'Diesen noch nicht übergebenen Auftrag abbrechen?'))return;button.disabled=true;try{await api('labels/jobs/'+job.id,{method:'POST',body:JSON.stringify({action:retry?'retry':'cancel',confirmed:true})});await loadLabelJobs()}catch(error){$('label-jobs-status').textContent=error.message;button.disabled=false}};cell.append(button)}row.append(cell);$('label-jobs').append(row)}$('label-jobs-status').textContent=jobs.length?jobs.length+' letzte Aufträge.':'Noch keine Etikettenaufträge.';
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
  document.body.classList.remove('editor-focus');$('editor-back').hidden=true;
  loadGeneration++;$('login-panel').hidden=true;$('editor').hidden=true;$('password-panel').hidden=false;$('logout').hidden=false;$('change-password').hidden=true;
  $('current-password-label').hidden=required;$('current-password').required=!required;$('current-password').disabled=required;$('cancel-password').hidden=required;
  $('password-title').textContent=required?'Neues Admin-Passwort festlegen':'Admin-Passwort ändern';
  $('password-help').textContent=required?'Bitte das Startpasswort jetzt durch ein eigenes Passwort ersetzen. Erst danach wird die Administration freigeschaltet.':'Aktuelles Passwort eingeben und ein neues Passwort wählen (mindestens 12 Zeichen).';
  $('password-form').reset();$('password-status').textContent='';$('password-panel').scrollIntoView();(required?$('new-password'):$('current-password')).focus();
 }
 $('change-password').addEventListener('click',()=>showPasswordChange(false));
 $('cancel-password').addEventListener('click',async()=>{try{$('password-form').reset();await enter()}catch(error){$('password-status').textContent=error.message}});
 $('password-form').addEventListener('submit',async event=>{
  event.preventDefault();if($('save-password').disabled)return;if($('new-password').value!==$('confirm-password').value){$('password-status').textContent='Die neuen Passwörter stimmen nicht überein.';return}
  const body={current_password:$('current-password').value,new_password:$('new-password').value,confirm_password:$('confirm-password').value};const enabled=[...$('password-form').elements].filter(el=>!el.disabled);enabled.forEach(el=>el.disabled=true);$('logout').disabled=true;$('password-status').textContent='Passwort wird gespeichert …';
  try{const data=await api('password',{method:'POST',body:JSON.stringify(body)});csrf=data.csrf;$('password-form').reset();await enter();status('Neues Admin-Passwort gespeichert. Bisherige Anmeldungen wurden beendet.');}
  catch(error){$('password-status').textContent=error.message}finally{enabled.forEach(el=>el.disabled=false);$('save-password').disabled=false;$('logout').disabled=false}
 });
  $('logout').addEventListener('click',async()=>{if((dirty||areaDirty||overlayDirty||labelDirty||accessoryDirty||vehicleDirty||softwareRepoDirty)&&!confirm('Ungespeicherte Änderungen verwerfen?'))return;if(areaSaving||busy||overlaySaving||backupSaving||importBusy||labelBusy||accessorySaving||vehicleSaving||softwareUpdateBusy)return;try{await api('logout',{method:'POST',body:'{}'});dirty=false;areaDirty=false;overlayDirty=false;labelDirty=false;accessoryDirty=false;vehicleDirty=false;softwareRepoDirty=false;state=null;showLogin()}catch(error){status(error.message,true)}});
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
  window.addEventListener('beforeunload',event=>{if(dirty||areaDirty||overlayDirty||vehicleDirty||softwareRepoDirty){event.preventDefault();event.returnValue=''}});
 (async()=>{try{const response=await fetch('/api/admin/session',{cache:'no-store'});const data=await response.json();if(response.ok){csrf=data.csrf;if(data.must_change)showPasswordChange(true);else await enter()}else if(response.status!==401){$('login-status').textContent=data.error||'Anmeldung derzeit nicht verfügbar.'}}catch{$('login-status').textContent='Verbindung zum Server nicht möglich.'}})();
})();
