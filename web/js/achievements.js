// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(()=>{
 const metricLabels={
  total:'Vorgänge',
  storage:'Einlagerungen',
  wheel_change:'Radwechsel',
  reservation:'Reservierungen',
  release:'Auslagerungen',
  relocation:'Umlagerungen'
 };

 function iconFor(key){
  return window.ActionIcons&&typeof window.ActionIcons.create==='function'?window.ActionIcons.create(key):null;
 }

 function achievementsOf(employee){
  return Array.isArray(employee&&employee.achievements)?employee.achievements.filter(achievement=>achievement&&typeof achievement==='object'):[];
 }

 function unlockedOf(employee){
  return achievementsOf(employee).filter(achievement=>achievement.unlocked);
 }

 function unlockedCount(items){
  return items.reduce((sum,employee)=>{
   const count=Number(employee&&employee.achievement_count);
   return sum+(Number.isFinite(count)?count:unlockedOf(employee).length);
  },0);
 }

 function employeeName(employee){
  return typeof employee?.name==='string'&&employee.name.trim()?employee.name:'Mitarbeiter';
 }

 function resetText(value){
  if(!value)return '';
  const date=new Date(value);
  if(Number.isNaN(date.getTime()))return 'Erfolge zurückgesetzt: '+value;
  return 'Erfolge zurückgesetzt am '+date.toLocaleString('de-DE');
 }

 function renderAchievement(achievement){
  const unlocked=Boolean(achievement.unlocked);
  const name=typeof achievement.name==='string'?achievement.name:'Erfolg';
  const description=typeof achievement.description==='string'?achievement.description:'';
  const metric=metricLabels[achievement.metric]||'Vorgänge';
  const threshold=Math.max(1,Number(achievement.threshold)||1);
  const value=Math.max(0,Number(achievement.value)||0);
  const item=document.createElement('li');
  item.className='achievement '+(unlocked?'is-unlocked':'is-locked');
  item.setAttribute('aria-label',unlocked?`${name}: freigeschaltet. ${description}`:`${name}: ${value} von ${threshold}. ${description}`);
  const icon=iconFor(achievement.icon);
  if(icon){
   const iconWrap=document.createElement('span');
   iconWrap.className='achievement-icon';
   iconWrap.append(icon);
   item.append(iconWrap);
  }
  const body=document.createElement('div');
  body.className='achievement-body';
  const heading=document.createElement('div');
  heading.className='achievement-heading';
  const title=document.createElement('strong');
  title.className='achievement-name';
  title.textContent=name;
  const meta=document.createElement('span');
  meta.className='achievement-meta';
  meta.textContent=unlocked?'Freigeschaltet':metric;
  heading.append(title,meta);
  body.append(heading);
  if(description){
   const text=document.createElement('p');
   text.className='achievement-description';
   text.textContent=description;
   body.append(text);
  }
  const progress=document.createElement('progress');
  progress.className='achievement-progress';
  progress.max=threshold;
  progress.value=Math.min(value,threshold);
  progress.setAttribute('aria-label',`${name}: ${value} von ${threshold}`);
  const progressText=document.createElement('span');
  progressText.className='achievement-progress-text';
  progressText.textContent=`${value} / ${threshold}`;
  const row=document.createElement('div');
  row.className='achievement-progress-row';
  row.append(progress,progressText);
  body.append(row);
  item.append(body);
  return item;
 }

 function employeeSection(employee,options={}){
  const achievements=achievementsOf(employee).slice().sort((a,b)=>{
   if(Boolean(a.unlocked)!==Boolean(b.unlocked))return a.unlocked?-1:1;
   return (Number(a.threshold)||0)-(Number(b.threshold)||0)||String(a.name||'').localeCompare(String(b.name||''),'de');
  });
  const section=document.createElement('section');
  section.className='achievement-employee'+(options.compact?' is-compact':'');
  if(options.heading!==false){
   const heading=document.createElement('h4');
   heading.className='achievement-employee-name';
   const unlocked=achievements.filter(achievement=>achievement.unlocked).length;
   heading.textContent=`${employeeName(employee)} · ${unlocked} / ${achievements.length}`;
   section.append(heading);
  }
  const reset=resetText(employee?.achievement_reset_at);
  if(reset){
   const note=document.createElement('p');
   note.className='achievement-reset-hint';
   note.textContent=reset;
   section.append(note);
  }
  if(!achievements.length){
   const note=document.createElement('p');
   note.className='hint';
   note.textContent=options.emptyEmployeeText||'Keine aktiven Erfolge verfügbar.';
   section.append(note);
   return section;
  }
  const list=document.createElement('ul');
  list.className='achievement-list'+(options.compact?' is-compact':'');
  for(const achievement of achievements)list.append(renderAchievement(achievement));
  section.append(list);
  return section;
 }

 function renderEmployee(container,employee,options={}){
  if(!container)return;
  container.replaceChildren(employeeSection(employee||{},options));
 }

 function render(container,report,options={}){
  if(!container)return;
  const items=(Array.isArray(report)?report:Array.isArray(report?.items)?report.items:[]).filter(employee=>employee&&Number(employee.employee_id)!==0);
  const filtered=options.activeOnly===false?items:items.filter(employee=>employee.active!==false);
  if(!filtered.length){
   const note=document.createElement('p');
   note.className='hint';
   note.textContent=options.emptyText||'Noch keine Mitarbeiter-Erfolge verfügbar.';
   container.replaceChildren(note);
   return;
  }
  const fragment=document.createDocumentFragment();
  for(const employee of filtered)fragment.append(employeeSection(employee,options));
  container.replaceChildren(fragment);
 }

 window.AchievementList={render,renderEmployee,renderAchievement,unlockedCount,metricLabels};
})();
