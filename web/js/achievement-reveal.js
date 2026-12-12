// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(()=>{
 const container=document.getElementById('achievement-reveal');
 const chart=document.getElementById('employees-chart');
 if(!container)return;
 const STORAGE_KEY='reifenapp.achievement-reveal.v1',DISPLAY_MS=5600;
 const CONFETTI_COLORS=['#a84308','#d97706','#0f766e','#1d4ed8','#9d174d','#4d7c0f','#7c3aed','#f2c14e'];
 let seen=loadSeen(),queue=[],queued=new Set(),current=null,timer=0,confettiFrame=0,confettiCanvas=null;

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
 function launchConfetti(){
  if(window.matchMedia?.('(prefers-reduced-motion: reduce)')?.matches)return;
  if(!confettiCanvas){confettiCanvas=document.createElement('canvas');confettiCanvas.id='achievement-confetti';confettiCanvas.className='achievement-confetti';confettiCanvas.setAttribute('aria-hidden','true');document.body.append(confettiCanvas);}
  const width=window.innerWidth,height=window.innerHeight,ratio=Math.min(window.devicePixelRatio||1,2);
  confettiCanvas.width=Math.round(width*ratio);confettiCanvas.height=Math.round(height*ratio);
  const context=confettiCanvas.getContext('2d');if(!context)return;
  context.setTransform(ratio,0,0,ratio,0,0);context.clearRect(0,0,width,height);
  cancelAnimationFrame(confettiFrame);
  const particles=[],sideCount=Math.round(Math.min(150,Math.max(70,width/11)));
  for(let index=0;index<sideCount;index++){
   const left=index%2===0,angle=(left?-58-Math.random()*28:-122+Math.random()*28)*Math.PI/180,speed=15+Math.random()*12;
   particles.push({x:left?-12:width+12,y:height-24,vx:Math.cos(angle)*speed,vy:Math.sin(angle)*speed,g:0.34,size:5+Math.random()*7,rotation:Math.random()*Math.PI*2,spin:(Math.random()-0.5)*0.3,color:CONFETTI_COLORS[index%CONFETTI_COLORS.length],shape:index%3===0?'circle':'rect',top:false});
  }
  for(let index=0;index<35;index++)particles.push({x:Math.random()*width,y:-20-Math.random()*height*0.35,vx:(Math.random()-0.5)*1.4,vy:2+Math.random()*3.5,g:0.045,size:4+Math.random()*5,rotation:Math.random()*Math.PI*2,spin:(Math.random()-0.5)*0.22,color:CONFETTI_COLORS[index%CONFETTI_COLORS.length],shape:index%3===0?'circle':'rect',top:true});
  const started=performance.now();
  const draw=now=>{
   const elapsed=now-started;
   context.clearRect(0,0,width,height);
   let alive=0;
   for(const particle of particles){
    particle.vy+=particle.g;particle.vx*=0.995;particle.x+=particle.vx;particle.y+=particle.vy;particle.rotation+=particle.spin;
    if(particle.y<height+30)alive++;
    if(particle.y>height+30||particle.x<-40||particle.x>width+40)continue;
    context.save();context.translate(particle.x,particle.y);context.rotate(particle.rotation);context.globalAlpha=elapsed>2700?Math.max(0,1-(elapsed-2700)/550):1;context.fillStyle=particle.color;
    if(particle.shape==='circle'){context.beginPath();context.arc(0,0,particle.size*0.42,0,Math.PI*2);context.fill();}else{context.fillRect(-particle.size/2,-particle.size/3,particle.size,particle.size*0.66);}
    context.restore();
   }
   if(elapsed<3300&&alive)confettiFrame=requestAnimationFrame(draw);
   else{context.clearRect(0,0,width,height);confettiCanvas?.remove();confettiCanvas=null;confettiFrame=0;}
  };
  confettiFrame=requestAnimationFrame(draw);
 }
 function display(entry,mark){
  clearTimeout(timer);
  current=entry;
  if(mark)markSeen(entry);
  launchConfetti();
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