// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(()=>{
 const container=document.getElementById('actions');
 if(!container)return;

 function safeUrl(value){
  const raw=String(value||'').trim();
  if(!raw||/[\u0000-\u0020\u007f]/.test(raw))return '';
  if(/^https?:\/\//i.test(raw)){
   try{
    const parsed=new URL(raw);
    return parsed.protocol==='http:'||parsed.protocol==='https:'?parsed.href:'';
   }catch{return ''}
  }
  if(raw.startsWith('/')&&!raw.startsWith('//')&&!raw.startsWith('/\\'))return raw;
  return '';
 }

 function navigate(action,url){
  switch(action){
   case 'wheel_change':
   case 'interactive_wheel_change':window.location.assign('/wheel-change.html');break;
   case 'storage':window.location.assign('/storage.html');break;
   case 'release':window.location.assign('/release.html');break;
   case 'relocation':window.location.assign('/relocation.html');break;
   case 'reservation':window.location.assign('/reservation.html');break;
   case 'history':window.location.assign('/history.html');break;
   case 'tire_run':window.dispatchEvent(new Event('tire-game-open'));break;
   case 'admin':window.location.assign('/admin.html');break;
   default:{
    const target=safeUrl(url);
    if(target)window.location.assign(target);
   }
  }
 }

 function createButton(configuration){
  if(!configuration||typeof configuration!=='object')return null;
  const kind=configuration.kind==='custom'?'custom':'builtin';
  const action=typeof configuration.action==='string'?configuration.action:'';
  const url=kind==='custom'?safeUrl(configuration.url):'';
  if(kind==='custom'&&!url)return null;
  if(kind==='builtin'&&!action)return null;
  const button=document.createElement('button');
  button.type='button';
  button.className='action';
  if(kind==='custom')button.dataset.url=url;
  else button.dataset.action=action;
  if(action==='tire_run'){
   button.setAttribute('aria-haspopup','dialog');
   button.setAttribute('aria-controls','tire-game-dialog');
  }
  if(typeof configuration.key==='string'&&configuration.key)button.dataset.key=configuration.key;
  const iconwrap=document.createElement('span');
  iconwrap.className='iconwrap';
  iconwrap.append(window.ActionIcons.create(typeof configuration.icon==='string'?configuration.icon:'link'));
  const label=document.createElement('strong');
  label.textContent=typeof configuration.label==='string'&&configuration.label.trim()?configuration.label.trim():window.ActionIcons.label(configuration.icon);
  button.append(iconwrap,label);
  return button;
 }

 function render(buttons){
  const next=document.createDocumentFragment();
  let count=0;
  for(const configuration of buttons){
   const button=createButton(configuration);
   if(!button)continue;
   next.append(button);
   count++;
  }
  if(!count)return false;
  container.replaceChildren(next);
  return true;
 }

 container.addEventListener('click',event=>{
  const target=event.target instanceof Element?event.target.closest('button[data-action],button[data-url]'):null;
  if(!target||!container.contains(target))return;
  event.preventDefault();
  const action=target.dataset.action||'';
  if(action)navigate(action,target.dataset.url||'');
  else navigate('',target.dataset.url||'');
 });

 fetch('/api/start-page',{cache:'no-store'})
  .then(response=>{
   if(!response.ok)throw new Error('HTTP '+response.status);
   return response.json();
  })
  .then(data=>{
   if(!data||!Array.isArray(data.buttons))return;
   const buttons=data.buttons.filter(button=>button&&button.visible!==false);
   if(buttons.length)render(buttons);
  })
  .catch(()=>{});
})();
