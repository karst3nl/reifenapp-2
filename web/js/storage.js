'use strict';
(() => {
  const dialog=document.getElementById('storage-dialog');
  const form=document.getElementById('storage-form');
  const status=document.getElementById('storage-status');
  const save=document.getElementById('storage-save');
  const close=document.getElementById('storage-close');
  const nav=[document.getElementById('storage-back'),document.getElementById('storage-x')];
  nav.forEach(button=>button.addEventListener('click',()=>{if(!saving)dialog.close();}));
  document.getElementById('copy-front').addEventListener('click',()=>{
    for(const key of ['width','ratio','inches','load','speed']){const el=field('rear.'+key);el.value=field('front.'+key).value;if(el.hasAttribute('aria-invalid'))validateField(el);}
  });
  let storageAreas=[], ready=false, saving=false, reservationMode=false, wheelChangeMode=false;
  let nameTimer, nameRequest, nameGeneration=0;
  let activeName=-1, conflictPlace='';
  let placeTimer, placeRequest, placeGeneration=0, placePending=false, placeAllowed=null;
  const placeHint=document.getElementById('place-check');
  const suggestions=document.getElementById('customer-names');
  const nameHint=document.getElementById('customer-hint');
  const field=name=>form.elements.namedItem(name);
  function numberRange(){
    const area=storageAreas.find(a=>a.code===field('area').value);
    field('number').min=area?.first_number||1;
    field('number').max=area?.last_number||100000;
  }
  function clearFieldError(el){
    const id='error-'+el.name.replaceAll('.','-');
    document.getElementById(id)?.remove();
    el.removeAttribute('aria-invalid');
    if(el.name==='name')el.setAttribute('aria-describedby','customer-hint');
    else if(el.name==='number')el.setAttribute('aria-describedby','place-check');
    else el.removeAttribute('aria-describedby');
  }
  function markError(el,message){
    clearFieldError(el);
    const error=document.createElement('span');error.className='field-error';error.id='error-'+el.name.replaceAll('.','-');error.textContent=message;
    el.setAttribute('aria-invalid','true');el.setAttribute('aria-describedby',(el.name==='name'?'customer-hint ':el.name==='number'?'place-check ':'')+error.id);el.parentElement.append(error);
  }
  function validateField(el){
    if(!el.matches('input,select,textarea'))return true;
    if(!wheelChangeMode&&el.name==='number'&&conflictPlace===field('area').value+'.'+el.value){markError(el,'Dieser Lagerplatz ist belegt oder reserviert. Bitte einen anderen wählen.');return false;}
    clearFieldError(el);
    if(el.disabled)return true;
    if(!el.checkValidity()||(el.required&&el.type!=='checkbox'&&!el.value.trim())){
      markError(el,el.validity.valueMissing||!el.value.trim()?'Bitte dieses Pflichtfeld ausfüllen.':el.validationMessage);
      return false;
    }
    return true;
  }
  function clearErrors(){
    form.querySelectorAll('input,select,textarea').forEach(clearFieldError);
  }
  form.addEventListener('focusout',event=>validateField(event.target));
  for(const event of ['input','change'])form.addEventListener(event,event=>{
    if(event.target.hasAttribute('aria-invalid'))validateField(event.target);
  });
  function hideNames(){
    suggestions.hidden=true;activeName=-1;
    field('name').setAttribute('aria-expanded','false');
    field('name').removeAttribute('aria-activedescendant');
  }
  function activateName(index){
    const items=[...suggestions.children];if(!items.length)return;
    activeName=(index+items.length)%items.length;
    items.forEach((item,i)=>item.setAttribute('aria-selected',String(i===activeName)));
    field('name').setAttribute('aria-activedescendant',items[activeName].id);
    items[activeName].scrollIntoView({block:'nearest'});
  }
  function chooseName(){
    const item=suggestions.children[activeName];if(!item)return;
    field('name').value=item.textContent;clearTimeout(nameTimer);nameRequest?.abort();nameGeneration++;
    hideNames();validateField(field('name'));
    nameHint.textContent='Kundenname übernommen.';schedulePlaceCheck();
  }
  suggestions.addEventListener('pointerdown',event=>event.preventDefault());
  suggestions.addEventListener('click',event=>{
    const item=event.target.closest('[role=option]');if(!item)return;
    activateName([...suggestions.children].indexOf(item));chooseName();field('name').focus();
  });
  field('name').addEventListener('keydown',event=>{
    if(suggestions.hidden)return;
    if(event.key==='ArrowDown'||event.key==='ArrowUp'){
      event.preventDefault();activateName(activeName+(event.key==='ArrowDown'?1:-1));
    }else if(event.key==='Enter'){
      event.preventDefault();chooseName();
    }else if(event.key==='Tab'&&!event.shiftKey){
      chooseName(); // Keep normal Tab focus movement after accepting the suggestion.
    }else if(event.key==='Escape'){
      event.preventDefault();event.stopPropagation();hideNames();
    }
  });
  field('name').addEventListener('blur',()=>{hideNames();clearTimeout(nameTimer);nameRequest?.abort();nameGeneration++;});
  field('name').addEventListener('input',()=>{
    clearTimeout(nameTimer);nameRequest?.abort();const generation=++nameGeneration;
    hideNames();suggestions.replaceChildren();
    const q=field('name').value.trim();
    nameHint.textContent='Vorhandenen Namen auswählen oder neuen eingeben.';
    if(!q)return;
    nameTimer=setTimeout(async()=>{
      nameRequest=new AbortController();
      try{
        const response=await fetch('/api/customers?q='+encodeURIComponent(q),{signal:nameRequest.signal,cache:'no-store'});
        if(!response.ok)throw Error();
        const names=await response.json();
        if(generation!==nameGeneration||!dialog.open||document.activeElement!==field('name'))return;
        names.forEach((name,index)=>{const item=document.createElement('div');item.id='customer-option-'+index;item.setAttribute('role','option');item.textContent=name;suggestions.append(item);});
        if(names.length){suggestions.hidden=false;field('name').setAttribute('aria-expanded','true');activateName(0);}
        nameHint.textContent=names.length?'↑/↓ wählen · Tab oder Enter übernehmen · Esc schließen.':'Kein vorhandener Name gefunden. Neuer Name möglich.';
      }catch(error){if(error.name!=='AbortError'&&generation===nameGeneration)nameHint.textContent='Vorschläge nicht verfügbar. Name kann frei eingegeben werden.';}
    },180);
  });
  function resetForm(){
    clearTimeout(placeTimer);placeRequest?.abort();placeGeneration++;placePending=false;placeAllowed=null;placeHint.textContent='';placeHint.className='place-check';
    form.reset();conflictPlace='';clearErrors();status.textContent='';status.classList.remove('is-error');hideNames();numberRange();
    for(const key of ['hubcaps','bolts','lock']){field(key+'.location').required=false;field(key+'.location').disabled=true;}
    setFormMode();
    clearTimeout(nameTimer);nameRequest?.abort();nameGeneration++;suggestions.replaceChildren();
    nameHint.textContent='Vorhandenen Namen auswählen oder neuen eingeben.';
  }
  dialog.addEventListener('close',()=>afterDialogFade(dialog,resetForm));
  function setFormMode(){
    document.getElementById('storage-title').textContent=reservationMode?'Reservierung':wheelChangeMode?'Radwechsel':'Neueinlagerung';
    document.getElementById('storage-help').textContent=wheelChangeMode?'Daten des neu eingelagerten Radsatzes eingeben. Der bisherige Satz desselben Kunden und Fahrzeugs wird auf diesem Lagerplatz getauscht. Pflichtfelder sind mit * markiert.':'Pflichtfelder sind mit * markiert.';
    save.textContent=reservationMode?'Reservierung speichern':wheelChangeMode?'Radwechsel speichern':'Einlagerung speichern';
    dialog.classList.toggle('reservation-mode',reservationMode);
    placeHint.hidden=wheelChangeMode;document.getElementById('place-recheck').hidden=wheelChangeMode;
    for(const key of ['tire_type','rim_type','brand','model']){field(key).disabled=reservationMode;field(key).closest('label').hidden=reservationMode;}
    form.querySelectorAll('fieldset').forEach((section,index)=>{
      if(index===0)return;
      section.hidden=reservationMode;
      section.querySelectorAll('input,select,textarea,button').forEach(el=>{el.disabled=reservationMode;});
    });
    for(const key of ['hubcaps','bolts','lock']){const present=field(key+'.present').value==='Vorhanden';field(key+'.location').disabled=reservationMode||!present;field(key+'.location').required=!reservationMode&&present;}
  }
  window.openReservation=()=>window.openStorage(true);
  window.openWheelChange=prefill=>window.openStorage(false,true,prefill);
  function splitPlate(compact,districtLength){
    if(districtLength<1||districtLength>3)return null;
    const district=compact.slice(0,districtLength);
    if(!/^[A-ZÄÖÜ]+$/.test(district))return null;
    const rest=compact.slice(districtLength);
    for(const letterCount of [2,1]){
      const letters=rest.slice(0,letterCount),number=rest.slice(letterCount);
      if(/^[A-Z]{1,2}$/.test(letters)&&/^[1-9]\d{0,3}[EH]?$/.test(number))return {district,letters,number};
    }
    return null;
  }
  function parsePlate(raw,districts){
    const text=String(raw||'').trim().toUpperCase();
    if(text.length<4)return null;
    const compact=text.replace(/[\s-]+/g,'');
    const known=[...new Set((districts||[]).map(value=>String(value||'').trim().toUpperCase()).filter(value=>/^[A-ZÄÖÜ]{1,3}$/.test(value)))].sort((a,b)=>b.length-a.length||a.localeCompare(b,'de'));
    // A visible separator marks the district boundary reliably, e.g. "B-AB 123".
    const separated=/^([A-ZÄÖÜ]{1,3})[-\s]+([A-Z]{1,2})[-\s]*([1-9]\d{0,3}[EH]?)$/.exec(text);
    if(separated)return {district:separated[1],letters:separated[2],number:separated[3],districtKnown:known.includes(separated[1])};
    for(const district of known){
      if(!compact.startsWith(district))continue;
      const parsed=splitPlate(compact,district.length);
      if(parsed)return {...parsed,districtKnown:true};
    }
    for(const length of [2,1,3]){
      const parsed=splitPlate(compact,length);
      if(parsed)return {...parsed,districtKnown:known.includes(parsed.district)};
    }
    return null;
  }
  function applySearchPrefill(prefill,options){
    if(!prefill)return;
    const place=/^(.+)\.(\d+)$/.exec(prefill.place||'');
    if(place){
      field('area').value=place[1];numberRange();field('number').value=place[2];
    }
    field('name').value=prefill.name||'';
    const districts=options.plate_district||[];
    const plate=parsePlate(prefill.plate,districts);
    if(plate){
      if(plate.districtKnown||!districts.length)field('plate_district').value=plate.district;
      field('plate_letters').value=plate.letters;
      field('plate_number').value=plate.number;
    }
    const stored=String(prefill.tire_type||'').trim().toLowerCase();
    const counterpart={sommer:'Winter',winter:'Sommer'}[stored]||'';
    const tireType=counterpart?(options.tire_type||[]).find(value=>String(value).toLowerCase()===counterpart.toLowerCase())||'':'';
    if(tireType)field('tire_type').value=tireType;
    const car=(prefill.car||'').trim(), brands=options.brand||[];
    const inferredBrand=prefill.brand||brands.find(brand=>car.toLowerCase().startsWith(brand.toLowerCase()+' '));
    if(inferredBrand&&brands.includes(inferredBrand))field('brand').value=inferredBrand;
    const inferredModel=prefill.model||(inferredBrand&&car.toLowerCase().startsWith(inferredBrand.toLowerCase()+' ')?car.slice(inferredBrand.length).trim():'');
    field('model').value=inferredModel||'';
    const applied=[];
    if(prefill.name)applied.push('Kunde');
    if(plate)applied.push('Kennzeichen');
    if(tireType)applied.push('Reifenart ('+tireType+')');
    if(inferredBrand||inferredModel||car)applied.push('Fahrzeug');
    nameHint.textContent=applied.length?'Aus dem Suchergebnis übernommen: '+applied.join(', ')+'.':'Keine Angaben aus dem Suchergebnis übernommen.';
  }
  window.openStorage=async(reservation=false,wheelChange=false,prefill=null)=>{
    reservationMode=reservation;wheelChangeMode=wheelChange;
    resetForm();dialog.showModal();
    ready=false;
    save.disabled=true;status.textContent='Auswahllisten werden geladen …';
    try {
      const [response,employees]=await Promise.all([fetch('/api/storage/options',{cache:'no-store'}),window.workshopEmployees.load()]);
      if(!response.ok)throw Error();
      const options=await response.json();storageAreas=options.storage_areas;
      form.querySelectorAll('select').forEach(select=>{
        const key=select.dataset.options||select.name;
        select.replaceChildren(new Option(select.required||select.name.endsWith('.location')?'Bitte wählen':'Keine Angabe',''));
        for(const value of options[key]||[])select.add(new Option(value,value));
      });
      window.workshopEmployees.fill(field('employee_id'),employees);
      if(!employees.length){status.classList.add('is-error');status.textContent='Noch kein aktiver Mitarbeiter angelegt. Bitte im Adminbereich unter Mitarbeiter einen Mitarbeiter anlegen.';return;}
      if(wheelChange)applySearchPrefill(prefill,options);
      ready=true;numberRange();status.textContent='';save.disabled=false;
      if(wheelChange&&prefill)field('tire_type').focus();
    }catch{status.textContent='Auswahllisten konnten nicht geladen werden. Bitte schließen und erneut öffnen.';}
  };
  function updateSaveState(){save.disabled=!ready||saving||(!wheelChangeMode&&(placePending||placeAllowed===false));}
  function plateValue(){return field('plate_district').value+'-'+field('plate_letters').value.trim().toUpperCase()+' '+field('plate_number').value.trim().toUpperCase();}
  function schedulePlaceCheck(){
    clearTimeout(placeTimer);placeRequest?.abort();const generation=++placeGeneration;
    if(conflictPlace){conflictPlace='';clearFieldError(field('number'));status.textContent='';status.classList.remove('is-error');}
    placeAllowed=null;placePending=false;placeHint.textContent='';placeHint.className='place-check';
    if(wheelChangeMode){updateSaveState();return;}
    const area=field('area').value, number=Number(field('number').value);
    if(!dialog.open||!area||!field('number').value||!field('number').validity.valid){updateSaveState();return;}
    placePending=true;placeHint.textContent='Lagerplatz wird geprüft …';updateSaveState();
    const body={area,number,name:field('name').value.trim(),plate:plateValue(),purpose:reservationMode?'reservation':'storage'};
    placeTimer=setTimeout(async()=>{
      placeRequest=new AbortController();
      try{
        const response=await fetch('/api/storage/check',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body),signal:placeRequest.signal,cache:'no-store'});
        const result=await response.json();
        if(generation!==placeGeneration||!dialog.open)return;
        if(!response.ok)throw Error(result.error||'Lagerplatzprüfung fehlgeschlagen.');
        placeAllowed=result.allowed;placeHint.textContent=wheelChangeMode?result.message.replace('Einlagerung möglich','Radwechsel möglich'):result.message;
        placeHint.className='place-check '+(result.allowed?'is-available':'is-unavailable');
        if(!result.allowed){conflictPlace=area+'.'+number;markError(field('number'),result.message);}
      }catch(error){
        if(error.name==='AbortError'||generation!==placeGeneration)return;
        placeAllowed=false;placeHint.className='place-check is-unavailable';
        placeHint.textContent='Lagerplatzprüfung nicht möglich. Bitte Verbindung prüfen und „Erneut prüfen“ wählen.';
      }finally{if(generation===placeGeneration){placePending=false;updateSaveState();}}
    },180);
  }
  field('area').addEventListener('change',()=>{numberRange();schedulePlaceCheck();});
  for(const name of ['number','name','plate_letters','plate_number'])field(name).addEventListener('input',schedulePlaceCheck);
  field('plate_district').addEventListener('change',schedulePlaceCheck);
  document.getElementById('place-recheck').addEventListener('click',schedulePlaceCheck);
  for(const key of ['hubcaps','bolts','lock']){
    field(key+'.present').addEventListener('change',()=>{
      const present=field(key+'.present').value==='Vorhanden';
      field(key+'.location').disabled=!present;
      field(key+'.location').required=present;
      if(!present)field(key+'.location').value='';
      clearFieldError(field(key+'.location'));
    });
  }
  close.addEventListener('click',()=>{if(!saving)dialog.close();});
  dialog.addEventListener('cancel',event=>{if(saving)event.preventDefault();});
  form.addEventListener('submit',async event=>{
    event.preventDefault();if(saving||!ready||(!wheelChangeMode&&(placePending||placeAllowed===false)))return;clearErrors();
    let valid=true;
    form.querySelectorAll('input,select,textarea').forEach(el=>{if(!validateField(el))valid=false;});
    if(!valid){status.classList.add('is-error');status.textContent='Bitte die rot markierten Pflichtfelder prüfen.';form.querySelector('[aria-invalid=true]')?.focus();return;}
    const value=name=>field(name).value;
    const input={};
    for(const key of ['area','name'])input[key]=value(key);
    if(!reservationMode)for(const key of ['brand','model'])input[key]=value(key);
    if(!reservationMode)for(const key of ['tire_type','rim_type','front_depth','rear_depth','notes'])input[key]=value(key);
    input.number=Number(value('number'));
    input.plate=plateValue();
    input.employee_id=Number(value('employee_id'));
    if(!reservationMode){
    for(const axle of ['front','rear']){
      input[axle]={};for(const key of ['width','ratio','inches','load','speed'])input[axle][key]=value(axle+'.'+key);
    }
    for(const key of ['hubcaps','bolts','lock'])input[key]={present:field(key+'.present').value==='Vorhanden',location:value(key+'.location')};
    }
    const receipt=window.ReceiptTabs.prepare();
    clearTimeout(placeTimer);placeRequest?.abort();placeGeneration++;hideNames();status.classList.remove('is-error');saving=true;save.disabled=true;close.disabled=true;nav.forEach(button=>button.disabled=true);status.textContent='Wird gespeichert …';
    // Freeze the submitted snapshot until the response arrives.
    const enabled=[...form.elements].filter(el=>!el.disabled);enabled.forEach(el=>el.disabled=true);
    try {
      const response=await fetch(reservationMode?'/api/reservations':wheelChangeMode?'/api/wheel-changes':'/api/storage',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(input)});
      const data=await response.json();
      if(!response.ok){
        receipt.cancel();status.classList.add('is-error');
        for(const [key,values]of Object.entries(data.accessory_options||{})){const select=field(key+'.location'),previous=select.value;select.replaceChildren(new Option('Bitte wählen',''));for(const value of values)select.add(new Option(value,value));select.value=values.includes(previous)?previous:'';}
        if(response.status===409&&wheelChangeMode&&!data.fields){markError(field('number'),data.error||'Dieser Lagerplatz ist bereits vergeben.');}
        if(response.status===409&&!wheelChangeMode){placeAllowed=false;placeHint.textContent='Belegung oder Reservierung hat sich geändert. Bitte Eingaben prüfen und erneut prüfen.';placeHint.className='place-check is-unavailable';conflictPlace=input.area+'.'+input.number;markError(field('number'),'Lagerplatz '+conflictPlace+' ist belegt oder reserviert. Bitte einen anderen wählen.');}
        status.textContent=data.error||'Speichern fehlgeschlagen.';
        for(const [name,message] of Object.entries(data.fields||{})){
          const el=field(name==='plate'?'plate_district':name);if(!el)continue;
          markError(el,message);
        }
        return;
      }
      form.reset();numberRange();
      for(const key of ['hubcaps','bolts','lock']){field(key+'.location').required=false;}
      status.textContent=`${reservationMode?'Reservierung':wheelChangeMode?'Radwechsel':'Neueinlagerung'} auf ${data.place} gespeichert. Über die Schnellsuche auffindbar.`;
      const confirmation=document.getElementById('storage-confirmation');
      confirmation.textContent=status.textContent;confirmation.hidden=false;
      window.dispatchEvent(new Event("workshop-data-changed"));
      receipt.complete(data.pdf_url,confirmation);
      if(window.LabelPrints)window.LabelPrints.watch(data.label_job,confirmation);
      dialog.close();
      const search=document.getElementById('search');if(search.value.trim())search.dispatchEvent(new Event('input'));
    }catch{receipt.cancel();status.classList.add('is-error');status.textContent='Keine Speicherbestätigung erhalten. Bitte zuerst in der Schnellsuche prüfen, ob die Einlagerung gespeichert wurde. Ihre Eingaben bleiben erhalten.';}
    finally{
      enabled.forEach(el=>el.disabled=false);saving=false;updateSaveState();close.disabled=false;nav.forEach(button=>button.disabled=false);
      for(const key of ['hubcaps','bolts','lock'])field(key+'.location').disabled=field(key+'.present').value!=='Vorhanden';
      if(dialog.open){if(conflictPlace)field('number').focus();else status.focus();}
    }
  });
})();
