 'use strict';
const input=document.getElementById('search');
const results=document.getElementById('results');
const list=document.getElementById('result-list');
const count=document.getElementById('count');
const more=document.getElementById('search-more');
let timer, controller, generation=0, cursor='', loaded=0;
function message(text){
  list.replaceChildren();
  const p=document.createElement('p');p.className='empty';p.textContent=text;list.append(p);
}
function markLatest(items){
  if(!items||!items.length)return;
  const card=list.querySelector('.result');
  if(!card)return;
  card.classList.add('is-latest');
  if(!card.hasAttribute('data-latest-label'))card.dataset.latestLabel=card.getAttribute('aria-label')||'';
  const base=card.dataset.latestLabel;
  card.setAttribute('aria-label',base?`${base} · Neuester Treffer`:'Neuester Treffer');
  const day=value=>String(value||'').slice(0,10);
  const date=day(items[0]?.date);
  const tie=date!==''&&items.filter(item=>item&&day(item.date)===date).length>1;
  if(!tie)return;
  card.classList.add('has-latest-tie');
  if(card.querySelector('.latest-badge'))return;
  const badge=document.createElement('span');badge.className='latest-badge';badge.textContent='Neuester Treffer';
  const header=card.querySelector('.result-summary');
  if(header&&header.parentElement===card)header.after(badge);
  else card.prepend(badge);
}
async function search(id,append=false){
  const q=input.value.trim();
  if(!q)return;
  if(controller)controller.abort();
  controller=new AbortController();
  results.classList.add('active');
  if(!append){cursor='';loaded=0;more.hidden=true;count.textContent='Suche läuft …';message('Daten werden geladen …');}
  else{more.disabled=true;more.textContent='Wird geladen …';}
  try {
    const params=new URLSearchParams({q});if(append&&cursor)params.set('cursor',cursor);
    const response=await fetch('/api/search?'+params,{signal:controller.signal,cache:'no-store'});
    if(!response.ok)throw new Error('HTTP '+response.status);
    const page=await response.json();
    if(id!==generation)return;
    if(!append)list.replaceChildren();
    for(const item of page.items)list.append(searchCard(item,true));
    if(!append)markLatest(page.items);
    loaded+=page.items.length;cursor=page.next_cursor||'';
    more.hidden=!page.has_more;more.textContent='Mehr laden';more.disabled=false;
    count.textContent=`${loaded} Treffer angezeigt${page.has_more?' · weitere verfügbar':''}`;
    if(!loaded)message('Keine passenden Einträge gefunden.');
  }catch(error){
    if(error.name==='AbortError'||id!==generation)return;
    more.hidden=append?!cursor:true;more.textContent=append?'Erneut versuchen':'Mehr laden';count.textContent=append?`${loaded} Treffer angezeigt · weitere Suche fehlgeschlagen`:'Suche fehlgeschlagen';
    if(append){const p=document.createElement('p');p.className='empty';p.textContent='Weitere Treffer konnten nicht geladen werden.';list.append(p);}
    else message('Suche derzeit nicht verfügbar. Bitte erneut eingeben oder die Seite neu laden.');
  }finally{
    if(id===generation){more.disabled=false;if(more.textContent==='Wird geladen …')more.textContent='Mehr laden';}
  }
}
more.addEventListener('click',()=>search(generation,true));
input.addEventListener('input',()=>{
  clearTimeout(timer);if(controller)controller.abort();const id=++generation;
  more.hidden=true;cursor='';loaded=0;
  if(!input.value.trim()){list.replaceChildren();count.textContent='';more.hidden=true;results.classList.remove('active');return;}
  timer=setTimeout(()=>search(id),180);
});
const routes={Administration:'/admin.html',Historie:'/history.html'};
document.querySelectorAll('[data-title]').forEach(button=>button.addEventListener('click',()=>{
 const title=button.dataset.title;if(routes[title]){location.assign(routes[title]);return;}
 const open={Auslagerung:window.openRelease,Radwechsel:window.openWheelChange,Reservierung:window.openReservation,Neueinlagerung:window.openStorage,'Interaktive Radwechsel':window.openWheelWizard}[title];
 if(open)open();
}));
