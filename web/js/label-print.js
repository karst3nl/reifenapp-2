// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
window.LabelPrints={
 watch(id,confirmation){
  if(!id)return;
  const status=document.createElement('span');
  const manual=()=>{
    const link=document.createElement('a');
    link.href='/api/label-jobs/'+encodeURIComponent(String(id))+'/pdf';
    link.target='_blank';
    link.rel='noopener noreferrer';
    link.textContent='Etikett manuell als PDF drucken';
    return link;
  };
  status.textContent=' · Etikett zum Druck vorgemerkt.';
  confirmation.append(status);
  let attempts=0;
  async function poll(){
   if(!status.isConnected)return;
   try{
    const response=await fetch('/api/label-jobs/'+id,{cache:'no-store'});
    if(!response.ok)throw Error();
    const job=await response.json();
    if(!status.isConnected)return;
    if(job.status==='submitted'){
     status.textContent=' · Etikett an Druckwarteschlange übergeben ('+job.cups_id+').';
     return;
    }
    if(['failed','uncertain','cancelled'].includes(job.status)){
     status.className='label-print-error';
     status.textContent=' · Vorgang gespeichert. Etikett '+(job.status==='uncertain'?'mit unklarer Druckübergabe':job.status==='cancelled'?'abgebrochen':'nicht gedruckt')+' – ';
     status.append(manual());
     return;
    }
   }catch{
    status.textContent=' · Vorgang gespeichert. Etikettendruckstatus derzeit nicht verfügbar – ';
    status.append(manual());
   }
   if(++attempts<15)setTimeout(poll,2000);
   else{
    status.textContent=' · Vorgang gespeichert. Etikettenauftrag #'+id+' – ';
    status.append(manual());
   }
  }
  poll();
 }
};
