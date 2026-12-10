'use strict';
(()=>{
 const container=document.getElementById('achievement-reveal');
 const chart=document.getElementById('employees-chart');
 if(!container)return;
 const STORAGE_KEY='reifenapp.achievement-reveal.v1',DISPLAY_MS=5600;
 let seen=loadSeen(),queue=[],queued=new Set(),current=null,timer=0;

 function loadSeen(){
  try{
   const raw=localStorage.getItem(STORAGE_KEY);
   if(raw===null)return null;
   const value=JSON.parse(raw);
   return value&&typeof value==='object'&&!Array.isArray(value)?value:null;
  }catch{return null}
 }
 function saveSeen(){try{localStorage.setItem(STORAGE_KEY,JSON.stringify(seen))}catch{}}
 function onStartPage(){return location.pathname==='/'||location.pathname==='/index.html'}
 function ready(){return onStartPage()&&document.visibilityState==='visible'&&!document.querySelector('dialog[open]')}
 function nameOf(employee){return typeof employee?.name==='string'&&employee.name.trim()?employee.name.trim():'Mitarbeiter'}
 function markSeen(entry){
  const employeeID=String(entry.employeeID),achievementID=Number(entry.achievement.id);
  const list=Array.isArray(seen[employeeID])?seen[employeeID].map(Number).filter(Number.isFinite):[];
  if(!list.includes(achievementID)){seen[employeeID]=list.concat(achievementID);saveSeen()}
  queued.delete(employeeID+':'+achievementID);
 }
 function observe(report){
  if(!chart||!onStartPage()||!report||report.season?.active===false)return;
  const employees=(Array.isArray(report.items)?report.items:[]).filter(employee=>employee&&Number(employee.employee_id)>0&&Array.isArray(employee.achievements));
  if(seen===null){
   seen={};
   for(const employee of employees){
    const employeeID=String(employee.employee_id);
    const unlocked=employee.achievements.filter(item=>item&&Number(item.id)>0&&item.unlocked).map(item=>Number(item.id));
    if(unlocked.length)seen[employeeID]=unlocked;
   }
   saveSeen();
   return;
  }
  if(!employees.length||!employees.some(employee=>employee.achievements.length))return;
  let changed=false;
  for(const employee of employees){
   const employeeID=String(employee.employee_id);
   const unlocked=employee.achievements.filter(item=>item&&Number(item.id)>0&&item.unlocked).map(item=>Number(item.id));
   const activeIDs=new Set(unlocked);
   const previous=Array.isArray(seen[employeeID])?seen[employeeID].map(Number).filter(Number.isFinite):[];
   const kept=previous.filter(id=>activeIDs.has(id));
   if(kept.length!==previous.length){seen[employeeID]=kept;changed=true}
   for(const achievement of employee.achievements){
    const achievementID=Number(achievement?.id);
    if(!achievement?.unlocked||!Number.isFinite(achievementID)||achievementID<=0||kept.includes(achievementID))continue;
    const key=employeeID+':'+achievementID;
    if(queued.has(key))continue;
    queue.push({employeeID,employeeName:nameOf(employee),achievement});
    queued.add(key);
   }
  }
  if(changed)saveSeen();
  schedule();
 }
 function iconFor(key){
  try{return window.ActionIcons?.create?.(key)||null}catch{return null}
 }
 function render(entry,finish){
  container.replaceChildren();
  const card=document.createElement('article');
  card.className='achievement-reveal-card';
  const iconWrap=document.createElement('span');
  iconWrap.className='achievement-reveal-icon';iconWrap.setAttribute('aria-hidden','true');
  const icon=iconFor(entry.achievement.icon);
  if(icon)iconWrap.append(icon);else iconWrap.textContent='★';
  const body=document.createElement('div');
  body.className='achievement-reveal-body';
  const eyebrow=document.createElement('span');
  eyebrow.className='achievement-reveal-eyebrow';eyebrow.textContent='Erfolg freigeschaltet';
  const title=document.createElement('strong');
  title.className='achievement-reveal-name';title.textContent=entry.achievement.name||'Erfolg';
  const employee=document.createElement('span');
  employee.className='achievement-reveal-employee';employee.textContent=entry.employeeName;
  body.append(eyebrow,title,employee);
  if(entry.achievement.description){
   const description=document.createElement('p');
   description.className='achievement-reveal-description';description.textContent=entry.achievement.description;
   body.append(description);
  }
  const close=document.createElement('button');
  close.type='button';close.className='achievement-reveal-close';close.textContent='×';close.setAttribute('aria-label','Erfolg schließen');
  close.addEventListener('click',finish);
  card.append(iconWrap,body,close);
  card.addEventListener('click',event=>{if(!event.target.closest('button'))finish()});
  container.append(card);
 }
 function display(entry,mark){
  clearTimeout(timer);
  current=entry;
  if(mark)markSeen(entry);
  let closed=false;
  const finish=()=>{
   if(closed)return;closed=true;
   clearTimeout(timer);container.replaceChildren();current=null;
   setTimeout(()=>{if(chart)schedule()},120);
  };
  render(entry,finish);
  timer=setTimeout(finish,DISPLAY_MS);
 }
 function schedule(){
  if(current||!queue.length||!ready())return;
  display(queue.shift(),true);
 }
 function preview(employeeName,achievement){
  const item=achievement&&typeof achievement==='object'?achievement:{};
  display({
   employeeID:'preview',
   employeeName:employeeName||'Test-Mitarbeiter',
   achievement:{
    id:0,
    name:item.name||'Beispiel-Erfolg',
    description:item.description||'So sieht ein freigeschalteter Erfolg auf der Startseite aus.',
    icon:item.icon||'star'
   }
  },false);
 }
 if(chart){
  document.addEventListener('visibilitychange',()=>{if(!document.hidden)schedule()});
  window.addEventListener('focus',schedule);
  window.addEventListener('pageshow',schedule);
  document.addEventListener('close',schedule,true);
 }
 window.AchievementReveal={observe,preview};
})();