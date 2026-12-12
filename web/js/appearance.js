// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(function(){
  const hex=/^#[0-9a-f]{6}$/i;
  const variables={
    search_latest_border:'--search-latest-border',
    search_latest_background:'--search-latest-background',
    place_text:'--place-text',
    place_background:'--place-background'
  };
  function apply(data){
    if(!data||typeof data!=='object')return;
    const source=data.appearance&&typeof data.appearance==='object'?data.appearance:data;
    const root=document.documentElement;
    for(const key of Object.keys(variables)){
      const value=source[key];
      if(typeof value!=='string')continue;
      const color=value.trim();
      if(hex.test(color))root.style.setProperty(variables[key],color);
    }
  }
  if(typeof window.fetch!=='function')return;
  fetch('/api/appearance',{cache:'no-store',credentials:'same-origin',headers:{Accept:'application/json'}})
    .then(response=>{
      if(!response.ok)throw new Error('HTTP '+response.status);
      return response.json();
    })
    .then(apply)
    .catch(function(){});
})();
