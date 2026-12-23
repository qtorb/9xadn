const O=require('./organisme.js'),fs=require('fs');const out=__dirname+'/pantalles/';fs.mkdirSync(out,{recursive:true});
const INK='#0b0b0b',TQ='#00a39a',BOIRA='#eef0f2',AIGUA='#d3f1ee',SOFT='#4f545b';
const CRIT=[72,38,81,24,60,33,90,45,67];
const DIES={'9xadn':{23:[0,55,166,70,109,62,291],21:[0,0,0,55,166,70,109]},'rosmarops':{23:[11,1,29,5,23,7,26],21:null}};
const PAL={ // bandes: del dia més vell a avui · l: línies de cada banda
 viu:{bg:TQ,mem:['#14aba2','#2bb4ac','#45bfb7'],a:['#073a36','#0a4a45','#0c5a54','#0b6b64','#08786f','#067d75','#ffffff'],l:['#4fd8cf','#4fd8cf','#4fd8cf','#4fd8cf','#4fd8cf','#7fe3dc','#00857d'],nucli:INK},
 troballa:{a:['#0b0b0b','#0b0b0b','#0b0b0b','#0b0b0b','#0b0b0b','#0b0b0b','#0b0b0b'],l:['#2e7f7a','#2e7f7a','#2e7f7a','#2e7f7a','#2e7f7a','#2e7f7a','#4fd8cf'],nucli:'#ffffff'},
 calma:{bg:BOIRA,mem:['#e3eeee','#d3f1ee','#bdeae6'],a:['#067d75','#00938b','#00a39a','#2bb4ac','#58c5be','#8ad7d1','#ffffff'],l:['#bdf0ec','#bdf0ec','#bdf0ec','#e2faf8','#e9fbfa','#ffffff','#00a39a'],nucli:'#073a36'},
 nit:{bg:'#0a1514',mem:['#0c1f1d','#0e2927','#103532'],a:['#07625c','#077069','#008077','#00938b','#0a5a55','#0d4a46','#d3f1ee'],l:['#4fd8cf','#4fd8cf','#7fe3dc','#a9ece7','#4fd8cf','#4fd8cf','#00857d'],nucli:'#ffffff'},
 pausa:{bg:'#dfe2e6',mem:['#d6d9de','#cdd1d6','#c3c7cd'],a:['#7d8088','#8a8d95','#989ba2','#a6a9af','#b4b7bc','#c6c8cd','#f4f5f6'],l:['#d6d9de','#d6d9de','#d6d9de','#e3e5e8','#eceef0','#f4f5f6','#9a9da4'],nucli:'#5d6168'},
};
function org({W,H,ps,pal,crit,amp=.21,niv=[46,30,14],k=54}){const f=O.contorn(crit,amp),P=PAL[pal];let s='';
 O.membrana(ps,f,niv,W,H,k).forEach((d,i)=>s+=`<path d="${d}" fill="${P.mem[i]}"/>`);
 for(const p of ps){const R=O.radis(p),q=p.pal?PAL[p.pal]:P,g=p.lw||1.1;
  if(p.falla){s+=`<path d="${O.anell(p,f,R[7]+(p.fr||16))}" fill="none" stroke="#8a5300" stroke-width="${p.fw||2.5}" stroke-dasharray="1 8" stroke-linecap="round"/>`}
  for(let d=6;d>=0;d--){if(!p.dies[d])continue;s+=`<path d="${O.anell(p,f,R[d+1])}" fill="${q.a[d]}"/>`;
   let l='';for(let c=1;c<p.dies[d];c++)l+=O.anell(p,f,R[d]+c*p.e);if(l)s+=`<path d="${l}" fill="none" stroke="${q.l[d]}" stroke-width="${g}"/>`}
  s+=`<path d="${O.anell(p,f,R[0])}" fill="${q.nucli}"/>`;
  const Ro=R[7]+(p.orb||14),m=(p.ci||[]).length;
  (p.ci||[]).forEach((falla,i)=>{const t=(p.a0||0)+(i-(m-1)/2)*(p.pas||.24),h=1+(f(t)-1)*Math.min(1,.35+Ro/110),x=p.x+Math.cos(t)*Ro*h,y=p.y+Math.sin(t)*Ro*h,r=p.rp||4;
   s+=`<circle cx="${x.toFixed(1)}" cy="${y.toFixed(1)}" r="${falla?r*1.25:r}" fill="${falla?'#fff':INK}"/>`})
 }
 return s}
const mark=(sz,x)=>`<span style="font-weight:700;font-size:${sz}px;letter-spacing:-.06em;line-height:.8">9<span style="color:${x}">x</span></span>`;
const FONT=`font-family:'Inter Tight',system-ui,-apple-system,'Segoe UI',sans-serif`;
function page(file,title,w,h,body){body=body.replace(/(font-weight:\d+)px/g,'$1');fs.writeFileSync(out+file+'.html',`<!doctype html>
<html lang="ca"><head><meta charset="utf-8"><meta name="viewport" content="width=${w}"><title>${title}</title>
<style>@font-face{font-family:'Inter Tight';src:url(../../16_portada_beta/inter-tight.woff2);font-weight:100 900}body{margin:0}a{color:#0b0b0b}</style></head>
<body>${body.replaceAll('.dc.html','.html')}</body></html>
`)}
const svg=(w,h,inner,lab,extra='')=>`<svg width="${w}" height="${h}" viewBox="0 0 ${w} ${h}" role="img" aria-label="${lab}" style="position:absolute;left:0;top:0;${extra}">${inner}</svg>`;
const T=(x,y,t,s=15,w=600,c=INK,a='start')=>`<text x="${x}" y="${y}" font-size="${s}" font-weight="${w}" fill="${c}" text-anchor="${a}" letter-spacing="-.01em">${t}</text>`;
const btn=(t,k,extra='')=>k?`<button style="font:inherit;font-weight:700;font-size:17px;min-height:56px;padding:0 24px;border:0;border-radius:28px;background:${INK};color:#fff;cursor:pointer;${extra}">${t}</button>`
 :`<button style="font:inherit;font-weight:700;font-size:17px;min-height:56px;padding:0 24px;border:0;border-radius:28px;background:transparent;box-shadow:inset 0 0 0 2px ${INK};color:${INK};cursor:pointer;${extra}">${t}</button>`;
const top=(d,x)=>`<header style="position:absolute;left:24px;right:24px;top:20px;display:flex;align-items:center;justify-content:space-between">${mark(32,x)}<a href="#compte" style="font-size:15px;font-weight:600;text-decoration:none;min-height:44px;display:flex;align-items:center">Compte</a></header>`;
const nav=(bg,on='Avui')=>`<nav aria-label="Pantalles" style="position:absolute;left:0;right:0;bottom:0;height:64px;display:grid;grid-template-columns:1fr 1fr;padding:0 24px">${['Avui','Agenda'].map(t=>`<a href="#${t.toLowerCase()}" ${t==on?'aria-current="page"':''} style="display:flex;align-items:center;${t=='Agenda'?'justify-content:flex-end;':''}text-decoration:none;font-size:16px;font-weight:${t==on?700:500};color:${INK}">${t==on?`<span style="width:8px;height:8px;border-radius:50%;background:${INK};margin-right:8px"></span>`:''}${t}</a>`).join('')}</nav>`;
module.exports={O,org,page,svg,T,btn,top,nav,mark,FONT,PAL,DIES,INK,TQ,BOIRA,AIGUA,SOFT,CRIT,out};
