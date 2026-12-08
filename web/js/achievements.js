'use strict';
(()=>{
 const button=document.getElementById('achievements-button');
 const countNode=document.getElementById('achievements-count');
 const panel=document.getElementById('employee-achievements');
 const dialog=document.getElementById('achievements-dialog');
 const closeButton=document.getElementById('achievements-close');
 const statusNode=document.getElementById('achievements-status');
 const listNode=document.getElementById('achievements-list');
 if(!button||!panel||!dialog||!listNode)return;
 const panelRoot=button.closest('.employee-achievements-panel')||button;

 let request=null,generation=0,latestItems=[];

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

 function activeItems(report){
  return (Array.isArray(report&&report.items)?report.items:[]).filter(item=>item&&Number(item.employee_id)!==0&&item.active!==false);
 }

 function supportsAchievements(report){
  return (Array.isArray(report&&report.items)?report.items:[]).some(item=>item&&Array.isArray(item.achievements));
 }

 function achievementsOf(item){
  return Array.isArray(item&&item.achievements)?item.achievements.filter(achievement=>achievement&&typeof achievement==='object'):[];
 }

 function unlockedOf(item){
  return achievementsOf(item).filter(achievement=>achievement.unlocked);
 }

 function unlockedCount(items){
  return items.reduce((sum,item)=>{
   const count=Number(item.achievement_count);
   return sum+(Number.isFinite(count)?count:unlockedOf(item).length);
  },0);
 }

 function setPanelVisible(visible){
  button.hidden=!visible;
  panel.hidden=!visible;
  if(countNode)countNode.hidden=!visible;
  panelRoot.hidden=!visible;
 }

 function setStatus(text){
  if(statusNode)statusNode.textContent=text;
 }

 function renderBadges(items){
  panel.replaceChildren();
  const entries=[];
  for(const item of items){
   for(const achievement of unlockedOf(item)){
    entries.push({
     name:typeof achievement.name==='string'?achievement.name:'Erfolg',
     description:typeof achievement.description==='string'?achievement.description:'',
     icon:achievement.icon,
     threshold:Number(achievement.threshold)||0,
     employee:typeof item.name==='string'?item.name:'Mitarbeiter'
    });
   }
  }
  entries.sort((a,b)=>b.threshold-a.threshold||a.name.localeCompare(b.name,'de'));
  if(!entries.length){
   const note=document.createElement('p');
   note.className='hint';
   note.textContent='Noch keine Erfolge freigeschaltet.';
   panel.append(note);
   return;
  }
  const wrap=document.createElement('div');
  wrap.className='achievement-badges';
  for(const entry of entries.slice(0,6)){
   const badge=document.createElement('span');
   badge.className='achievement-badge';
   badge.title=entry.description?`${entry.employee}: ${entry.description}`:entry.employee;
   const icon=iconFor(entry.icon);
   if(icon){
    const iconWrap=document.createElement('span');
    iconWrap.className='achievement-badge-icon';
    iconWrap.append(icon);
    badge.append(iconWrap);
   }
   const text=document.createElement('span');
   text.className='achievement-badge-text';
   const name=document.createElement('strong');
   name.className='achievement-badge-name';
   name.textContent=entry.name;
   const employee=document.createElement('span');
   employee.className='achievement-badge-employee';
   employee.textContent=entry.employee;
   text.append(name,employee);
   badge.append(text);
   wrap.append(badge);
  }
  panel.append(wrap);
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
  if(!unlocked){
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
  }
  item.append(body);
  return item;
 }

 function renderDialog(items){
  const fragment=document.createDocumentFragment();
  let shown=0;
  for(const employee of items){
   const achievements=achievementsOf(employee);
   if(!achievements.length&&Number(employee.total)<=0)continue;
   const section=document.createElement('section');
   section.className='achievement-employee';
   const heading=document.createElement('h4');
   heading.className='achievement-employee-name';
   const unlocked=achievements.filter(achievement=>achievement.unlocked).length;
   heading.textContent=`${typeof employee.name==='string'?employee.name:'Mitarbeiter'} · ${unlocked} / ${achievements.length}`;
   section.append(heading);
   if(!achievements.length){
    const note=document.createElement('p');
    note.className='hint';
    note.textContent='Keine aktiven Erfolge verfügbar.';
    section.append(note);
   }else{
    const list=document.createElement('ul');
    list.className='achievement-list';
    for(const achievement of achievements)list.append(renderAchievement(achievement));
    section.append(list);
   }
   fragment.append(section);
   shown++;
  }
  if(!shown){
   const note=document.createElement('p');
   note.className='hint';
   note.textContent='Noch keine Mitarbeiter-Erfolge verfügbar.';
   fragment.append(note);
  }
  listNode.replaceChildren(fragment);
 }

 function openDialog(){
  if(typeof dialog.showModal==='function')dialog.showModal();
  else dialog.setAttribute('open','');
 }

 async function load(){
  const current=++generation;
  if(request)request.abort();
  request=new AbortController();
  try{
   const response=await fetch('/api/employee-stats?period=season',{cache:'no-store',signal:request.signal});
   if(!response.ok)throw new Error('HTTP '+response.status);
   const report=await response.json();
   if(current!==generation)return;
   if(!supportsAchievements(report)){
    latestItems=[];
    setPanelVisible(false);
    listNode.replaceChildren();
    setStatus('');
    return;
   }
   const items=activeItems(report);
   latestItems=items;
   const count=unlockedCount(items);
   setPanelVisible(true);
   if(countNode)countNode.textContent=String(count);
   button.setAttribute('aria-label',`Erfolge: ${count} freigeschaltet`);
   renderBadges(items);
   renderDialog(items);
   setStatus(count===1?'1 Erfolg freigeschaltet.':`${count} Erfolge freigeschaltet.`);
  }catch(error){
   if(error.name==='AbortError'||current!==generation)return;
   latestItems=[];
   setPanelVisible(false);
   listNode.replaceChildren();
   setStatus('');
  }
 }

 button.addEventListener('click',()=>{
  renderDialog(latestItems);
  if(!dialog.open)openDialog();
 });
 if(closeButton)closeButton.addEventListener('click',()=>dialog.close());
 dialog.addEventListener('click',event=>{
  if(event.target===dialog)dialog.close();
 });

 window.addEventListener('workshop-data-changed',load);
 window.addEventListener('focus',()=>{if(!document.hidden)load();});
 document.addEventListener('visibilitychange',()=>{if(!document.hidden)load();});
 setInterval(()=>{if(!document.hidden)load();},300000);
 load();
})();
