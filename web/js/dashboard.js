'use strict';
(()=>{
 let cached=null,cachedAt=0,pending=null,controller=null;
 const ttl=30000;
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
  pending=fetchDashboard().then(data=>{cached=data;cachedAt=Date.now();window.dispatchEvent(new CustomEvent('workshop-dashboard',{detail:data}));return data}).finally(()=>{pending=null});
  return pending;
 };
 window.addEventListener('workshop-data-changed',()=>{cached=null;cachedAt=0;});
})();
