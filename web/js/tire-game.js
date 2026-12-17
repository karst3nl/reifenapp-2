// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(()=>{
 const dialog=document.getElementById('tire-game-dialog');
 if(!dialog)return;
 const canvas=document.getElementById('tire-game-canvas');
 const ctx=canvas.getContext('2d');
 canvas.tabIndex=0;
 const employee=document.getElementById('tire-game-employee');
 const scoreNode=document.getElementById('tire-game-score');
 const bestNode=document.getElementById('tire-game-best');
 const status=document.getElementById('tire-game-status');
 const list=document.getElementById('tire-game-leaderboard-list');
 const startButton=document.getElementById('tire-game-start');
 const pauseButton=document.getElementById('tire-game-pause');
 const jumpButton=document.getElementById('tire-game-jump');
 const closeButton=document.getElementById('tire-game-close');
 const number=new Intl.NumberFormat('de-DE');
 const CAPITALS={
  mainz:{
   name:'Mainz',
   slides:[
    {src:'/images/tire-game/mainz-dom.webp',title:'Mainzer Dom'},
    {src:'/images/tire-game/mainz-marktbrunnen.webp',title:'Marktbrunnen bei Nacht'},
    {src:'/images/tire-game/mainz-schloss.webp',title:'Kurfürstliches Schloss'},
    {src:'/images/tire-game/mainz-marktplatz.webp',title:'Marktplatz'},
    {src:'/images/tire-game/mainz-altstadt.webp',title:'Kirschgarten'},
    {src:'/images/tire-game/mainz-dom-nacht.webp',title:'Mainzer Dom bei Nacht'},
    {src:'/images/tire-game/mainz-bruecke.webp',title:'Theodor-Heuss-Brücke'},
    {src:'/images/tire-game/mainz-rhein.webp',title:'Rhein'}
   ]
  }
 };
 const backdrop=document.getElementById('tire-game-backdrop');
 const locationNode=document.getElementById('tire-game-location');
 const capital=CAPITALS[backdrop?.dataset.capital]||CAPITALS.mainz;
 const W=960,H=320,GROUND=245,RADIUS=22,TIRE_X=110,REST_Y=GROUND-RADIUS,GRAVITY=1900,JUMP_SPEED=-690;
 let state='idle',frame=0,lastTime=0,elapsed=0,distance=0,tireY=REST_Y,verticalSpeed=0,onGround=true,spawnIn=1.1,holes=[],score=0,leaderboard=[],loadGeneration=0,selectedID=0,slides=[],slideIndex=0,slideTimer=0,backdropReady=false;

 function startSlideshow(){
  if(backdrop&&!backdropReady){
   for(const slide of capital.slides){
    const img=document.createElement('img');
    img.className='tire-game-slide';img.src=slide.src;img.alt='';img.draggable=false;img.decoding='async';
    backdrop.append(img);
   }
   slides=[...backdrop.querySelectorAll('.tire-game-slide')];backdropReady=true;
  }
  clearInterval(slideTimer);slideIndex=0;showSlide(0);
  slideTimer=setInterval(()=>{if(dialog.open&&!document.hidden&&slides.length)showSlide((slideIndex+1)%slides.length)},7000);
 }
 function showSlide(index){
  slideIndex=index;
  slides.forEach((img,item)=>img.classList.toggle('is-active',item===index));
  const title=capital.slides[index]?.title||'';
  if(locationNode)locationNode.textContent=title?`${capital.name} · ${title}`:capital.name;
 }
 function stopSlideshow(){clearInterval(slideTimer);slideTimer=0;}

 function setStatus(text,error=false){
  status.textContent=text;
  status.classList.toggle('is-error',error);
 }
 function selectedEntry(){return leaderboard.find(item=>item.employee_id===selectedID)||null;}
 function setSelected(id){
  selectedID=Number(id)||0;
  const entry=selectedEntry();
  bestNode.textContent=entry&&entry.score?number.format(entry.score)+' m':'–';
  try{localStorage.setItem('reifenapp.tire-run.employee.v1',String(selectedID));}catch{}
 }
 function renderLeaderboard(){
  list.replaceChildren();
  const previous=selectedID;
  employee.replaceChildren();
  const active=leaderboard.filter(item=>item.active);
  for(const item of active){
   const option=document.createElement('option');
   option.value=String(item.employee_id);
   option.textContent=item.name;
   employee.append(option);
  }
  employee.disabled=!active.length||state==='running'||state==='paused';
  if(active.length){
   if(!active.some(item=>item.employee_id===previous))selectedID=active[0].employee_id;
   employee.value=String(selectedID);
   setSelected(selectedID);
  }else{
   selectedID=0;bestNode.textContent='–';
   const option=document.createElement('option');option.textContent='Keine aktiven Mitarbeiter';employee.append(option);
  }
  leaderboard.forEach((item,index)=>{
   const row=document.createElement('li');
   row.className='tire-game-rank'+(item.employee_id===selectedID?' is-selected':'');
   const place=document.createElement('span');place.className='tire-game-rank-position';place.textContent=String(index+1);
   const name=document.createElement('span');name.className='tire-game-rank-name';
   const color=document.createElement('span');color.className='tire-game-rank-color';color.setAttribute('aria-hidden','true');
   if(/^#[0-9a-f]{6}$/i.test(item.color||''))color.style.background=item.color;
   const label=document.createElement('span');label.textContent=item.name+(item.active?'':' (inaktiv)');
   name.append(color,label);
   const value=document.createElement('span');value.className='tire-game-rank-score';value.textContent=item.score?number.format(item.score)+' m':'–';
   row.append(place,name,value);list.append(row);
  });
  if(!leaderboard.length){const row=document.createElement('li');row.textContent='Noch keine Mitarbeiter vorhanden.';list.append(row);}
  updateControls();
 }
 async function loadLeaderboard(){
  const generation=++loadGeneration;
  try{
   const response=await fetch('/api/tire-run/leaderboard',{cache:'no-store'});
   if(!response.ok)throw Error('Bestenliste konnte nicht geladen werden.');
   const data=await response.json();
   if(generation!==loadGeneration||!Array.isArray(data))return;
   leaderboard=data;renderLeaderboard();
  }catch(error){if(generation===loadGeneration)setStatus(error.message,true);}
 }

 function resizeCanvas(){
  const ratio=Math.min(2,window.devicePixelRatio||1);
  canvas.width=W*ratio;canvas.height=H*ratio;
  ctx.setTransform(ratio,0,0,ratio,0,0);
 }
 function updateControls(){
  employee.disabled=!leaderboard.some(item=>item.active)||state==='running'||state==='paused';
  startButton.disabled=!selectedID;
  startButton.textContent=state==='paused'?'Fortsetzen':state==='gameover'?'Nochmal':state==='running'?'Neu starten':'Start';
  pauseButton.disabled=state!=='running'&&state!=='paused';
  pauseButton.textContent=state==='paused'?'Fortsetzen':'Pause';
  jumpButton.disabled=state!=='running';
 }
 function reset(){
  cancelAnimationFrame(frame);frame=0;lastTime=0;elapsed=0;distance=0;tireY=REST_Y;verticalSpeed=0;onGround=true;spawnIn=1.1;holes=[];score=0;
  scoreNode.textContent='0 m';state='idle';dialog.dataset.state=state;updateControls();draw();
 }
 function start(){
  if(state==='paused'){resume();return;}
  if(!selectedID){setStatus('Bitte zuerst einen Mitarbeiter auswählen.',true);return;}
  reset();state='running';dialog.dataset.state=state;updateControls();setStatus('Läuft – Schlaglöchern ausweichen!');
  lastTime=performance.now();frame=requestAnimationFrame(tick);canvas.focus({preventScroll:true});
 }
 function pause(){
  if(state!=='running')return;
  state='paused';dialog.dataset.state=state;cancelAnimationFrame(frame);frame=0;updateControls();setStatus('Pausiert.');draw();
 }
 function resume(){
  if(state!=='paused')return;
  state='running';dialog.dataset.state=state;updateControls();setStatus('Läuft – Schlaglöchern ausweichen!');lastTime=performance.now();frame=requestAnimationFrame(tick);canvas.focus({preventScroll:true});
 }
 function jump(){
  if(state!=='running'||!onGround)return;
  verticalSpeed=JUMP_SPEED;onGround=false;
 }
 function gameOver(){
  state='gameover';dialog.dataset.state=state;cancelAnimationFrame(frame);frame=0;updateControls();draw();
  setStatus(`Schlagloch getroffen! ${number.format(score)} m – Punktzahl wird gespeichert …`);
  saveScore(selectedID,score);
 }
 async function saveScore(employeeID,value){
  if(!employeeID||value<1){setStatus(`Runde beendet: ${number.format(value)} m.`);return;}
  try{
   const response=await fetch('/api/tire-run/scores',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({employee_id:employeeID,score:value})});
   const result=await response.json();
   if(!response.ok)throw Error(result.error||'Punktzahl konnte nicht gespeichert werden.');
   await loadLeaderboard();
   setStatus(result.improved?`Neue Bestleistung: ${number.format(result.best.score)} m!`:`${number.format(value)} m – Bestleistung bleibt ${number.format(result.best.score)} m.`);
  }catch(error){setStatus(error.message+' Bitte erneut versuchen.',true);}
 }
 function update(dt){
  elapsed+=dt;
  const speed=Math.min(520,280+elapsed*8);
  distance+=speed*dt;
  const nextScore=Math.floor(distance/18);
  if(nextScore!==score){score=nextScore;scoreNode.textContent=number.format(score)+' m';}
  if(!onGround){verticalSpeed+=GRAVITY*dt;tireY+=verticalSpeed*dt;if(tireY>=REST_Y){tireY=REST_Y;verticalSpeed=0;onGround=true;}}
  for(const hole of holes)hole.x-=speed*dt;
  holes=holes.filter(hole=>hole.x+hole.width>-50);
  spawnIn-=dt;
  if(spawnIn<=0){
   const width=42+Math.random()*34;
   holes.push({x:W+40,width,seed:Math.random()});
   spawnIn=.95+Math.random()*.7;
  }
  const left=TIRE_X-RADIUS*.75,right=TIRE_X+RADIUS*.75;
  if(onGround&&holes.some(hole=>right>hole.x&&left<hole.x+hole.width)){gameOver();return;}
  draw();
 }
 function tick(now){
  if(state!=='running')return;
  const dt=Math.min(.033,Math.max(0,(now-lastTime)/1000));lastTime=now;
  update(dt);
  if(state==='running')frame=requestAnimationFrame(tick);
 }
 function wrap(value,period){return ((value%period)+period)%period;}
 function draw(){
  ctx.clearRect(0,0,W,H);
  ctx.fillStyle='#8b959e';ctx.fillRect(0,GROUND,W,H-GROUND);
  ctx.fillStyle='#68737d';ctx.fillRect(0,GROUND+16,W,H-GROUND-16);
  ctx.fillStyle='#aeb7bf';
  for(let x=wrap(150-distance,56)-56;x<=W+56;x+=56)ctx.fillRect(x,GROUND+47,30,3);
  ctx.strokeStyle='#5b646c';ctx.lineWidth=2;
  for(let x=wrap(150-distance,150)-150;x<=W+150;x+=150){
   ctx.beginPath();ctx.moveTo(x,GROUND+5);ctx.lineTo(x+12,GROUND+14);ctx.lineTo(x+5,GROUND+22);ctx.stroke();
  }
  for(const hole of holes){
   ctx.fillStyle='#29323a';ctx.beginPath();ctx.moveTo(hole.x-5,GROUND);ctx.lineTo(hole.x+hole.width+5,GROUND);ctx.lineTo(hole.x+hole.width-3,GROUND+25);ctx.quadraticCurveTo(hole.x+hole.width/2,GROUND+40,hole.x+3,GROUND+25);ctx.closePath();ctx.fill();
   ctx.strokeStyle='#424b53';ctx.lineWidth=3;ctx.beginPath();ctx.moveTo(hole.x-9,GROUND-2);ctx.lineTo(hole.x+4,GROUND+4);ctx.moveTo(hole.x+hole.width-3,GROUND+3);ctx.lineTo(hole.x+hole.width+11,GROUND-3);ctx.stroke();
  }
  const angle=distance/RADIUS;
  ctx.save();ctx.translate(TIRE_X,tireY);ctx.rotate(angle);
  ctx.fillStyle='#20262c';ctx.beginPath();ctx.arc(0,0,RADIUS,0,Math.PI*2);ctx.fill();
  ctx.strokeStyle='#505a64';ctx.lineWidth=3;
  for(let i=0;i<12;i++){ctx.beginPath();ctx.moveTo(0,-RADIUS+2);ctx.lineTo(0,-RADIUS+7);ctx.stroke();ctx.rotate(Math.PI/6);}
  const color=selectedEntry()?.color;
  ctx.fillStyle=/^#[0-9a-f]{6}$/i.test(color||'')?color:'#a84308';ctx.beginPath();ctx.arc(0,0,12,0,Math.PI*2);ctx.fill();
  ctx.strokeStyle='#e7edf1';ctx.lineWidth=2;
  for(let i=0;i<5;i++){ctx.beginPath();ctx.moveTo(0,0);ctx.lineTo(0,-10);ctx.stroke();ctx.rotate(Math.PI*2/5);}
  ctx.fillStyle='#e7edf1';ctx.beginPath();ctx.arc(0,0,3,0,Math.PI*2);ctx.fill();ctx.restore();
 }
 function open(){
  if(!dialog.open)dialog.showModal();
  reset();loadLeaderboard();startSlideshow();setStatus('Mitarbeiter wählen und Start drücken.');startButton.focus();
 }
 function close(){stopSlideshow();cancelAnimationFrame(frame);frame=0;state='idle';dialog.dataset.state=state;updateControls();dialog.close();}

 startButton.addEventListener('click',start);
 pauseButton.addEventListener('click',()=>state==='paused'?resume():pause());
 jumpButton.addEventListener('click',jump);
 closeButton.addEventListener('click',close);
 canvas.addEventListener('pointerdown',event=>{event.preventDefault();jump();});
 employee.addEventListener('change',()=>{setSelected(employee.value);reset();setStatus('Bereit – Start drücken.');});
 dialog.addEventListener('close',()=>{stopSlideshow();cancelAnimationFrame(frame);frame=0;state='idle';dialog.dataset.state=state;updateControls();});
 document.addEventListener('keydown',event=>{
  if(!dialog.open)return;
  if(event.code==='Escape'){event.preventDefault();close();return;}
  if((event.code==='Space'||event.code==='ArrowUp')&&!/^(INPUT|SELECT|TEXTAREA|BUTTON)$/.test(document.activeElement?.tagName||'')){event.preventDefault();jump();}
  if(event.code==='KeyP'&&!/^(INPUT|SELECT|TEXTAREA)$/.test(document.activeElement?.tagName||'')){event.preventDefault();state==='paused'?resume():pause();}
 });
 document.addEventListener('visibilitychange',()=>{if(document.hidden&&state==='running')pause();});
 window.addEventListener('tire-game-open',open);
 document.addEventListener('click',event=>{if(event.target.closest('[data-action="tire_run"]')){event.preventDefault();open();}});
 window.addEventListener('resize',()=>{resizeCanvas();draw();});
 resizeCanvas();reset();
})();
