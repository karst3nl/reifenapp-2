// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(()=>{
 let cached=null,cachedAt=0,pending=null,controller=null,cacheEpoch=0;
 const ttl=30000;
 const seed=document.getElementById('taskbar-dashboard');
 if(seed?.dataset.json){try{const data=JSON.parse(seed.dataset.json);if(data.capacity&&data.season&&data.warnings&&data.inactivity&&data.print_queues){cached=data;cachedAt=Date.now();}}catch{}}
 async function fetchDashboard(){
  controller?.abort();controller=new AbortController();
  const response=await fetch('/api/dashboard',{cache:'no-store',signal:controller.signal});
  if(!response.ok)throw Error('Übersicht konnte nicht geladen werden.');
  return response.json();
 }
 window.workshopDashboard=async function(){
  const now=Date.now();
  if(cached&&now-cachedAt<ttl)return cached;
  if(pending)return pending;
  const epoch=cacheEpoch;
  pending=fetchDashboard().then(data=>{if(epoch===cacheEpoch){cached=data;cachedAt=Date.now();window.dispatchEvent(new CustomEvent('workshop-dashboard',{detail:data}));}return data}).finally(()=>{if(epoch===cacheEpoch)pending=null});
  return pending;
 };
 window.addEventListener('workshop-data-changed',()=>{cacheEpoch++;cached=null;cachedAt=0;pending=null;controller?.abort();});
})();
