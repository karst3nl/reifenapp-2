// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(()=>{
 const svgNS='http://www.w3.org/2000/svg';
 const icons={
  wheel:[
   ['circle',{cx:'12',cy:'12',r:'9'}],
   ['circle',{cx:'12',cy:'12',r:'3'}],
   ['path',{d:'M12 3v6m9 3h-6m-3 9v-6m-9-3h6'}]
  ],
  interactive:[
   ['path',{d:'M4 19h4v-5h4V9h4V4h4'}],
   ['circle',{cx:'4',cy:'19',r:'2'}],
   ['circle',{cx:'20',cy:'4',r:'2'}]
  ],
  box:[
   ['path',{d:'m3 8 9-5 9 5v10l-9 5-9-5zM3 8l9 5 9-5M12 13v10'}],
   ['path',{d:'M12 3v7'}]
  ],
  release:[
   ['path',{d:'M3 8 12 3l9 5v10l-9 5-9-5V8m0 0 9 5 9-5M12 13v10'}],
   ['path',{d:'m16 13 3 3-3 3m3-3h-7'}]
  ],
  relocation:[
   ['rect',{x:'3',y:'7',width:'10',height:'10',rx:'1'}],
   ['path',{d:'M13 12h8m-3-3 3 3-3 3'}]
  ],
  calendar:[
   ['rect',{x:'4',y:'5',width:'16',height:'16',rx:'2'}],
   ['path',{d:'M8 3v4m8-4v4M4 10h16m-12 5 2 2 5-5'}]
  ],
  history:[
   ['path',{d:'M3 12a9 9 0 1 0 3-6.7M3 4v5h5M12 7v5l4 2'}]
  ],
  admin:[
   ['circle',{cx:'12',cy:'12',r:'3'}],
   ['path',{d:'m19.4 15 .1.1 1.5 1.2-1.8 3.1-1.9-.7a8 8 0 0 1-2.5 1.4l-.4 2h-3.6l-.4-2a8 8 0 0 1-2.5-1.4l-1.9.7-1.8-3.1 1.5-1.2a8 8 0 0 1 0-2.8l-1.5-1.2L6 8l1.9.7a8 8 0 0 1 2.5-1.4l.4-2h3.6l.4 2a8 8 0 0 1 2.5 1.4l1.9-.7 1.8 3.1-1.5 1.2a8 8 0 0 1-.1 2.7',transform:'translate(0 -1.7) scale(.95)'}]
  ],
  link:[
   ['path',{d:'M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7'}],
   ['path',{d:'M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7'}]
  ],
  star:[
   ['path',{d:'m12 3 2.9 5.9 6.5.9-4.7 4.6 1.1 6.5-5.8-3.1-5.8 3.1 1.1-6.5-4.7-4.6 6.5-.9z'}]
  ],
  trophy:[
   ['path',{d:'M8 21h8M12 17v4M7 4h10v5a5 5 0 0 1-10 0z'}],
   ['path',{d:'M7 6H4v2a3 3 0 0 0 3 3M17 6h3v2a3 3 0 0 1-3 3'}]
  ],
  medal:[
   ['circle',{cx:'12',cy:'15',r:'5'}],
   ['path',{d:'M8 3l2 6M16 3l-2 6M9 21h6'}]
  ],
  bolt:[
   ['path',{d:'M13 2 4 14h6l-1 8 9-12h-6z'}]
  ],
  crown:[
   ['path',{d:'M3 7l4 4 5-7 5 7 4-4v10H3z'}],
   ['path',{d:'M5 21h14'}]
  ]
 };
 const labels={
  wheel:'Radwechsel',
  interactive:'Interaktive Radwechsel',
  box:'Neueinlagerung',
  release:'Auslagerung',
  relocation:'Umlagerung',
  calendar:'Reservierung',
  history:'Historie',
  admin:'Administration',
  link:'Link',
  star:'Stern',
  trophy:'Trophäe',
  medal:'Medaille',
  bolt:'Blitz',
  crown:'Krone'
 };
 function create(key){
  const definition=icons[key]||icons.link;
  const svg=document.createElementNS(svgNS,'svg');
  svg.setAttribute('width','24');
  svg.setAttribute('height','24');
  svg.setAttribute('viewBox','0 0 24 24');
  svg.setAttribute('fill','none');
  svg.setAttribute('stroke','currentColor');
  svg.setAttribute('stroke-width','1.8');
  svg.setAttribute('stroke-linecap','round');
  svg.setAttribute('stroke-linejoin','round');
  svg.setAttribute('aria-hidden','true');
  svg.setAttribute('focusable','false');
  for(const definitionPart of definition){
   const [tag,attributes]=definitionPart;
   const node=document.createElementNS(svgNS,tag);
   for(const [name,value] of Object.entries(attributes))node.setAttribute(name,value);
   svg.append(node);
  }
  return svg;
 }
 function label(key){
  return labels[key]||labels.link;
 }
 window.ActionIcons={keys:Object.keys(icons),create,label};
})();
