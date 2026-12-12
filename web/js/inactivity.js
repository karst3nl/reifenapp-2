// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(()=>{
  const $=id=>document.getElementById(id),dialog=$('inactivity-dialog'),button=$('inactivity-button');
  let listRequest,summaryGeneration=0,listGeneration=0,summaryData=null,summaryError=false,cursor='',loaded=0,hasMore=false;
  function updateStatus(){
    if(!dialog.open)return;
    const base=summaryData?(summaryData.count?(summaryData.count===1?'1 belegter Platz':summaryData.count+' belegte Plätze')+' seit mindestens '+summaryData.months+' Monaten ohne Bewegung.':'Keine belegten Plätze seit mindestens '+summaryData.months+' Monaten ohne Bewegung.'):summaryError?'Gesamtzähler derzeit nicht verfügbar.':'Bewegungsdaten werden geprüft …';
    const unknown=summaryData?.unknown?' Zusätzlich '+summaryData.unknown+(summaryData.unknown===1?' Belegung':' Belegungen')+' ohne verlässlichen Bewegungszeitpunkt; keine Frist ableitbar.':'';
    const pages=loaded?' '+loaded+' angezeigt'+(hasMore?' · weitere verfügbar':'')+'.':'';
    $('inactivity-status').textContent=base+unknown+pages;
  }
  async function refreshSummary(){
    const id=++summaryGeneration;
    try{
      const data=(await window.workshopDashboard()).inactivity;if(!data)throw Error('Lagerbewegungen konnten nicht geladen werden.');
      if(id!==summaryGeneration)return;
      summaryData=data;summaryError=false;$('inactivity-count').textContent=data.count;button.classList.remove('is-error');button.classList.toggle('has-notices',data.count>0);
      button.title='Belegte Plätze seit mindestens '+data.months+' Monaten ohne erfasste Bewegung'+(data.unknown?' · '+data.unknown+' ohne verlässlichen Zeitpunkt':'');
      button.setAttribute('aria-label',data.count+(data.count===1?' Lagerplatz':' Lagerplätze')+' seit mindestens '+data.months+' Monaten ohne Bewegung. '+data.unknown+' ohne verlässlichen Zeitpunkt. Übersicht öffnen.');
      updateStatus();
    }catch(error){if(error.name==='AbortError'||id!==summaryGeneration)return;summaryError=true;$('inactivity-count').textContent='?';button.classList.add('is-error');button.title='Lagerbewegungen derzeit nicht verfügbar';button.setAttribute('aria-label','Lagerbewegungen derzeit nicht verfügbar. Übersicht öffnen und erneut versuchen.');if(dialog.open){$('inactivity-status').textContent=error.message;$('inactivity-status').classList.add('is-error');}}
  }
  async function loadPage(append=false){
    listRequest?.abort();listRequest=new AbortController();const id=++listGeneration;
    if(!append){cursor='';loaded=0;hasMore=false;$('inactivity-list').replaceChildren();}
    $('inactivity-list').setAttribute('aria-busy','true');$('inactivity-status').classList.remove('is-error');$('inactivity-more').disabled=true;
    try{
      const params=new URLSearchParams();if(append&&cursor)params.set('cursor',cursor);
      const query=params.toString(),response=await fetch('/api/inactivity'+(query?'?'+query:''),{cache:'no-store',signal:listRequest.signal});if(!response.ok)throw Error('Lagerbewegungen konnten nicht geladen werden. Bitte erneut versuchen.');
      const data=await response.json();if(id!==listGeneration||!dialog.open)return;
      for(const item of data.items){const card=searchCard(item),notice=document.createElement('p');notice.className='result-warning';notice.textContent='Seit '+item.days+' Tagen ohne Bewegung · Letzte erfasste Bewegung: '+new Date(item.last_movement).toLocaleString('de-DE');card.querySelector('.result-summary').after(notice);$('inactivity-list').append(card);}
      loaded+=data.items.length;cursor=data.next_cursor||'';hasMore=data.has_more;$('inactivity-more').hidden=!hasMore;$('inactivity-more').textContent='Mehr anzeigen';updateStatus();
    }catch(error){if(error.name==='AbortError'||id!==listGeneration)return;$('inactivity-status').textContent=append?'Weitere Lagerplätze konnten nicht geladen werden.':error.message;$('inactivity-status').classList.add('is-error');}
    finally{if(id===listGeneration){$('inactivity-list').setAttribute('aria-busy','false');$('inactivity-more').disabled=false;}}
  }
  async function refresh(){
    const summary=refreshSummary();
    if(dialog.open){await loadPage(false);await summary;}else await summary;
  }
  button.addEventListener('click',()=>{dialog.showModal();dialog.scrollTop=0;refresh();});
  $('inactivity-close').addEventListener('click',()=>dialog.close());
  dialog.addEventListener('close',()=>{listGeneration++;listRequest?.abort();afterDialogFade(dialog,()=>{$('inactivity-list').replaceChildren();$('inactivity-more').hidden=true;});});
  $('inactivity-reload').addEventListener('click',refresh);
  $('inactivity-more').addEventListener('click',()=>loadPage(true));
  window.addEventListener('workshop-data-changed',refresh);
  window.addEventListener('focus',()=>{if(!document.hidden)refresh()});
  document.addEventListener('visibilitychange',()=>{if(!document.hidden)refresh()});
  setInterval(()=>{if(!document.hidden)refresh()},300000);refresh();
  const params=new URLSearchParams(window.location.search);
  if(params.get('inactivity')==='1'){
    params.delete('inactivity');
    try{window.history.replaceState(null,'',window.location.pathname+(params.toString()?'?'+params:'')+window.location.hash);}catch{}
    requestAnimationFrame(()=>button.click());
  }
})();
