'use strict';
(()=>{
 const colors=['#b45309','#0f766e','#1d4ed8','#9d174d','#4d7c0f','#7c3aed','#b91c1c','#0369a1','#a16207','#475569'];
 const svgNS='http://www.w3.org/2000/svg';
 function employeeItems(report){
  return (report.items||[]).filter(item=>item.employee_id!==0&&item.total>0).sort((a,b)=>b.total-a.total||a.name.localeCompare(b.name,'de'));
 }
 function empty(container,message,className=''){
  container.replaceChildren();
  const note=document.createElement('p');note.className='employee-chart-empty '+className;note.textContent=message;container.append(note);
 }
 function summaryText(items,total){
  if(!items.length)return 'Noch keine Vorgänge im Zeitraum.';
  return items.map(item=>`${item.name}: ${item.total} Vorgänge`).join('; ')+`. Gesamt: ${total}.`;
 }
 function detailText(item){
  return `Einlagerung ${item.storage}, Radwechsel ${item.wheel_change}, Reservierung ${item.reservation}, Auslagerung ${item.release}, Umlagerung ${item.relocation}.`;
 }
 function render(container,report,options={}){
  if(!container)return;
  const items=employeeItems(report||{});
  if(!items.length){empty(container,options.emptyText||'Noch keine Vorgänge im Zeitraum.');return}
  const total=items.reduce((sum,item)=>sum+item.total,0);
  const box=document.createElement('div');box.className='employee-chart-box';
  const svg=document.createElementNS(svgNS,'svg');
  svg.setAttribute('viewBox','0 0 220 220');svg.setAttribute('class','employee-chart-donut');
  svg.setAttribute('role','img');svg.setAttribute('aria-label',summaryText(items,total));
  const radius=82,circumference=2*Math.PI*radius,center=110;
  let offset=0;
  for(let index=0;index<items.length;index++){
   const item=items[index],length=circumference*item.total/total;
   const circle=document.createElementNS(svgNS,'circle');
   circle.setAttribute('cx',String(center));circle.setAttribute('cy',String(center));circle.setAttribute('r',String(radius));
   circle.setAttribute('fill','none');circle.setAttribute('stroke',colors[index%colors.length]);
   circle.setAttribute('stroke-width','30');
   circle.setAttribute('stroke-dasharray',`${length} ${circumference-length}`);
   circle.setAttribute('stroke-dashoffset',String(-offset));
   circle.setAttribute('transform',`rotate(-90 ${center} ${center})`);
   const title=document.createElementNS(svgNS,'title');
   title.textContent=`${item.name}: ${item.total} Vorgänge (${Math.round(item.total*100/total)} %). ${detailText(item)}`;
   circle.append(title);svg.append(circle);offset+=length;
  }
  const totalLabel=document.createElementNS(svgNS,'text');
  totalLabel.setAttribute('x',String(center));totalLabel.setAttribute('y',String(center-2));
  totalLabel.setAttribute('text-anchor','middle');totalLabel.setAttribute('class','employee-chart-total');totalLabel.textContent=String(total);
  const totalHint=document.createElementNS(svgNS,'text');
  totalHint.setAttribute('x',String(center));totalHint.setAttribute('y',String(center+22));
  totalHint.setAttribute('text-anchor','middle');totalHint.setAttribute('class','employee-chart-total-label');
  totalHint.textContent=total===1?'Vorgang':'Vorgänge';
  svg.append(totalLabel,totalHint);
  const legend=document.createElement('ul');legend.className='employee-chart-legend';
  items.forEach((item,index)=>{
   const row=document.createElement('li');row.title=detailText(item);row.tabIndex=0;
   row.setAttribute('aria-label',`${item.name}: ${item.total} Vorgänge (${Math.round(item.total*100/total)} %). ${detailText(item)}`);
   const swatch=document.createElement('span');swatch.className='employee-chart-swatch';swatch.style.background=colors[index%colors.length];swatch.setAttribute('aria-hidden','true');
   const name=document.createElement('span');name.className='employee-chart-name';name.textContent=item.name;
   const value=document.createElement('span');value.className='employee-chart-value';value.textContent=`${item.total} · ${Math.round(item.total*100/total)} %`;
   row.append(swatch,name,value);legend.append(row);
  });
  const summary=document.createElement('p');summary.className='employee-chart-summary';summary.textContent=summaryText(items,total);
  box.append(svg,legend,summary);container.replaceChildren(box);
 }
 window.EmployeeChart={render};

 const button=document.getElementById('employees-button');
 if(!button)return;
 const dialog=document.getElementById('employees-dialog');
 const chart=document.getElementById('employees-chart');
 let request=null,generation=0;
 function setStatus(text,error=false){const node=document.getElementById('employees-status');node.textContent=text;node.classList.toggle('is-error',error);}
 function setSubtitle(report){
  const node=document.getElementById('employees-subtitle');
  node.textContent=report?.scope==='season'&&report.season?`Aktuelle Saison: ${report.season.label}. Vorgänge der Mitarbeiter im aktuellen Zeitraum; Admin-Korrekturen zählen nicht.`:'Vorgänge der Mitarbeiter; Admin-Korrekturen zählen nicht.';
 }
 function setUnassigned(report){
  const node=document.getElementById('employees-unassigned');
  const count=Number(report?.unassigned||0);
  node.hidden=count<=0;node.textContent=count>0?`Nicht zugeordnet: ${count} ${count===1?'Vorgang':'Vorgänge'} ohne Mitarbeiter.`:'';
 }
 async function load(){
  const current=++generation;request?.abort();request=new AbortController();
  setStatus('Mitarbeiterstatistik wird geladen …');button.classList.remove('is-error');
  try{
   const response=await fetch('/api/employee-stats?period=season',{cache:'no-store',signal:request.signal});
   if(!response.ok)throw Error('Mitarbeiterstatistik konnte nicht geladen werden. Bitte erneut versuchen.');
   const report=await response.json();if(current!==generation||!dialog.open)return;
   setSubtitle(report);EmployeeChart.render(chart,report);setUnassigned(report);
   setStatus(report.total?`${report.total} ${report.total===1?'Vorgang':'Vorgänge'} in der aktuellen Saison.`:'Noch keine Vorgänge in der aktuellen Saison.');
  }catch(error){if(error.name==='AbortError'||current!==generation)return;empty(chart,'Mitarbeiterstatistik derzeit nicht verfügbar.','is-error');setStatus(error.message,true);setUnassigned({});button.classList.add('is-error');}
 }
 button.addEventListener('click',()=>{dialog.showModal();dialog.scrollTop=0;load();});
 document.getElementById('employees-close').addEventListener('click',()=>dialog.close());
 document.getElementById('employees-reload').addEventListener('click',load);
 dialog.addEventListener('close',()=>{generation++;request?.abort();chart.replaceChildren();});
 window.addEventListener('workshop-data-changed',()=>{if(dialog.open)load();});
 window.addEventListener('focus',()=>{if(dialog.open&&!document.hidden)load();});
 document.addEventListener('visibilitychange',()=>{if(dialog.open&&!document.hidden)load();});
})();
