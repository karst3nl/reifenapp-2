// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(()=>{
 let cached=null,cachedAt=0,pending=null;
 window.workshopEmployees={
  async load(){
   if(cached&&Date.now()-cachedAt<30000)return cached;
   if(!pending)pending=fetch('/api/employees',{cache:'no-store'}).then(async response=>{if(!response.ok)throw Error('Mitarbeiterliste konnte nicht geladen werden.');return response.json()}).then(items=>{cached=items;cachedAt=Date.now();return items}).finally(()=>{pending=null});
   return pending;
  },
  fill(select,employees,current=0){
   const previous=current||Number(select.value)||0;
   select.replaceChildren(new Option('Bitte wählen',''));
   for(const employee of employees)select.add(new Option(employee.name,String(employee.id)));
   if(previous>0&&!employees.some(employee=>employee.id===previous))select.add(new Option('Nicht mehr aktiv',String(previous)));
   if(previous>0)select.value=String(previous);
  },
  changed(){cached=null;window.dispatchEvent(new Event('workshop-employees-changed'));}
 };
 window.addEventListener('workshop-employees-changed',()=>{cached=null});
})();
