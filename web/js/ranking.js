// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(()=>{
 const $=id=>document.getElementById(id);
 const list=$('ranking-list'),statusNode=$('ranking-status');
 if(!list||!statusNode)return;
 const colors=['#b45309','#0f766e','#1d4ed8','#9d174d','#4d7c0f','#7c3aed','#b91c1c','#0369a1','#a16207','#475569'];
 const colorPattern=/^#[0-9a-fA-F]{6}$/;
 const seasonButton=$('ranking-period-season'),allButton=$('ranking-period-all');
 let period='season',report=null,request=null,generation=0;

 const number=value=>{const count=Number(value);return Number.isFinite(count)?count.toLocaleString('de-DE'):'0'};
 function colorOf(item,index){
  const configured=typeof item?.color==='string'?item.color.trim():'';
  return colorPattern.test(configured)?configured:colors[index%colors.length];
 }
 function setStatus(text,error=false){
  statusNode.textContent=text;statusNode.classList.toggle('is-error',error);
 }
 function setPeriod(next){
  period=next==='all'?'all':'season';
  const season=period==='season';
  if(seasonButton)seasonButton.setAttribute('aria-pressed',String(season));
  if(allButton)allButton.setAttribute('aria-pressed',String(!season));
 }
 function periodText(){
  return period==='season'?(report?.season?.label||'aktuelle Saison'):'Allzeit';
 }
 function resetState(){
  list.replaceChildren();
  $('ranking-kpi-employees').textContent='…';$('ranking-kpi-total').textContent='…';$('ranking-kpi-achievements').textContent='…';
  $('ranking-unassigned').hidden=true;$('ranking-unassigned').textContent='';
 }
 function breakdown(item){
  const dl=document.createElement('dl');
  dl.className='ranking-breakdown';
  for(const [label,key] of [['Einlagerung','storage'],['Radwechsel','wheel_change'],['Reservierung','reservation'],['Auslagerung','release'],['Umlagerung','relocation']]){
   const wrap=document.createElement('div'),dt=document.createElement('dt'),dd=document.createElement('dd');
   dt.textContent=label;dd.textContent=number(item[key]||0);wrap.append(dt,dd);dl.append(wrap);
  }
  return dl;
 }
 function renderRow(item,index,rank){
  const row=document.createElement('article');
  row.className='ranking-row';
  const summary=document.createElement('div');
  summary.className='ranking-summary';
  const place=document.createElement('span');
  place.className='ranking-place'+(rank<=3?' is-top':'');
  place.textContent=String(rank);
  place.setAttribute('aria-label','Platz '+rank);
  const dot=document.createElement('span');
  dot.className='ranking-color';dot.style.background=colorOf(item,index);dot.setAttribute('aria-hidden','true');
  const person=document.createElement('div');
  person.className='ranking-person';
  const name=document.createElement('strong');name.textContent=typeof item.name==='string'?item.name:'Mitarbeiter';
  const meta=document.createElement('small');
  const unlocked=Number(item.achievement_count||0)||0,available=Array.isArray(item.achievements)?item.achievements.length:0;
  meta.textContent=(item.active===false?'Inaktiv':'Aktiv')+' · '+number(unlocked)+' / '+number(available)+' Erfolge';
  person.append(name,meta);
  const total=document.createElement('strong');
  total.className='ranking-total';
  total.textContent=number(item.total||0);
  const recorded=Number(item.recorded_total||0),adjustment=Number(item.adjustment||0);
  total.title=adjustment?'Erfasst: '+number(recorded)+' · Anzeige-Korrektur: '+(adjustment>0?'+':'−')+number(Math.abs(adjustment)):'Erfasste Vorgänge';
  summary.append(place,dot,person,total);

  const details=document.createElement('details');
  details.className='ranking-details';
  const summaryToggle=document.createElement('summary');
  summaryToggle.textContent='Einzelwerte & Erfolge';
  details.append(summaryToggle);
  const breakdownHeading=document.createElement('h3');
  breakdownHeading.className='ranking-section-title';breakdownHeading.textContent='Einzelwerte';
  details.append(breakdownHeading);
  details.append(breakdown(item));
  const achievements=document.createElement('div');
  achievements.className='ranking-achievements';
  const achievementHeading=document.createElement('h3');
  achievementHeading.className='ranking-section-title';achievementHeading.textContent='Erfolge';
  achievements.append(achievementHeading);
  const achievementList=document.createElement('div');
  achievements.append(achievementList);
  if(window.AchievementList&&typeof window.AchievementList.renderEmployee==='function'){
   window.AchievementList.renderEmployee(achievementList,item,{heading:false,compact:true,emptyEmployeeText:'Keine aktiven Erfolge verfügbar.'});
  }else{
   const note=document.createElement('p');note.className='hint';note.textContent='Erfolge derzeit nicht verfügbar.';achievementList.append(note);
  }
  details.append(achievements);
  row.append(summary,details);
  return row;
 }
 function render(){
  const items=(Array.isArray(report?.items)?report.items:[]).filter(item=>item&&Number(item.employee_id)!==0);
  const ranked=[...items].sort((a,b)=>Number(b.total||0)-Number(a.total||0)||String(a.name||'').localeCompare(String(b.name||''),'de'));
  const ranks=new Map(ranked.map((item,index)=>[Number(item.employee_id),index+1]));
  const query=$('ranking-search').value.trim().toLocaleLowerCase('de'),filter=$('ranking-filter').value;
  const visible=ranked.filter(item=>{
   if(query&&!String(item.name||'').toLocaleLowerCase('de').includes(query))return false;
   return filter==='all'||(filter==='active'?item.active!==false:item.active===false);
  });
  const achievements=items.reduce((sum,item)=>sum+(Number(item.achievement_count)||0),0);
  $('ranking-kpi-employees').textContent=number(items.length);
  $('ranking-kpi-total').textContent=number(report?.total??0);
  $('ranking-kpi-achievements').textContent=number(achievements);
  const unassigned=Number(report?.unassigned||0),unassignedNode=$('ranking-unassigned');
  unassignedNode.hidden=unassigned<=0;
  unassignedNode.textContent=unassigned>0?'Nicht zugeordnet: '+number(unassigned)+' '+(unassigned===1?'Vorgang':'Vorgänge')+' ohne Mitarbeiter.':'';
  list.replaceChildren();
  if(!visible.length){
   const empty=document.createElement('p');empty.className='hint';
   empty.textContent=items.length?'Keine Mitarbeiter für die aktuelle Auswahl.':'Noch keine Mitarbeiter mit Vorgängen vorhanden.';
   list.append(empty);return;
  }
  const fragment=document.createDocumentFragment();
  visible.forEach(item=>fragment.append(renderRow(item,ranks.get(Number(item.employee_id))-1,ranks.get(Number(item.employee_id)))));
  list.append(fragment);
 }
 async function load(){
  const current=++generation;
  request?.abort();request=new AbortController();
  resetState();setStatus('Rangliste wird geladen …');
  try{
   const response=await fetch('/api/employee-stats?period='+period,{cache:'no-store',signal:request.signal});
   if(!response.ok)throw Error('Rangliste konnte nicht geladen werden. Bitte erneut versuchen.');
   const data=await response.json();if(current!==generation)return;
   report=data;render();
   setStatus(number(report?.total??0)+' '+(Number(report?.total)===1?'Vorgang':'Vorgänge')+' · '+periodText()+'.');
  }catch(error){
   if(error.name==='AbortError'||current!==generation)return;
   report=null;resetState();list.replaceChildren();
   const note=document.createElement('p');note.className='hint is-error';note.textContent=error.message;list.append(note);
   setStatus(error.message,true);
  }
 }
 if(seasonButton)seasonButton.addEventListener('click',()=>{setPeriod('season');load()});
 if(allButton)allButton.addEventListener('click',()=>{setPeriod('all');load()});
 $('ranking-search').addEventListener('input',()=>{if(report)render()});
 $('ranking-filter').addEventListener('change',()=>{if(report)render()});
 $('ranking-reload').addEventListener('click',load);
 setPeriod('season');
 load();
})();
