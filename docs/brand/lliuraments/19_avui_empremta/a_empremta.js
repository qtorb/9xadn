const {O,org,page,svg,T,btn,top,nav,mark,FONT,INK,TQ,BOIRA,SOFT,CRIT}=require('./base.js');
const root=(w,h,bg,b)=>`<main style="position:relative;width:${w}px;height:${h}px;overflow:hidden;box-sizing:border-box;background:${bg};color:${INK};${FONT}">${b}</main>`;
const {V1,V3}=require('./dades.json');
const act=(v,n)=>{const f=v.fitxes.find(x=>x.repo.endsWith('/'+n));return {dies:f.activitat.map(d=>d.n),ci:f.ci.map(c=>c.falla)}};
const M=act(V3,'masover'),RO=act(V3,'rosmarops'),RW=act(V3,'rosmarops-web'),NW=act(V1,'9xadn-web');
const D9=[0,55,166,70,109,62,291],DR=[11,1,29,5,23,7,26]; // comptats al git, només per a B i C
const h1=(t,s=42)=>`<h1 style="margin:0;font-size:${s}px;line-height:.98;letter-spacing:-.04em;font-weight:700">${t}</h1>`;
const RUN='https://github.com/qtorb/rosmarops/actions/runs/51169792832';
const sec=b=>`<section style="position:absolute;left:24px;right:24px;bottom:76px;display:flex;flex-direction:column;gap:10px">${b}</section>`;
const p17=t=>`<p style="margin:0;font-size:17px;line-height:1.35;color:${SOFT}">${t}</p>`;
const link=(t,h)=>`<a href="${h}" style="font-size:16px;font-weight:600;min-height:44px;display:flex;align-items:center;text-underline-offset:4px">${t}</a>`;
const DESC='El teu organisme mira tres projectes. rosmarops: 30 commits o més, falla 1 de 4 comprovacions. rosmarops-web: 30 commits o més avui, 8 de 8 passen. masover: 8 commits en 7 dies, 1 de 1 passa.';
{const e=3.3,ps=[{x:262,y:160,e,nucli:13,...RW,a0:2.75,pas:.2},{x:326,y:368,e,nucli:11,...M,a0:1.2},{x:122,y:402,e,nucli:14,...RO,pal:'troballa',a0:3.5,pas:.26}];
 page('Main','Avui · amb una troballa',390,844,root(390,844,TQ,
 svg(390,620,org({W:390,H:620,ps,pal:'viu',crit:V3.trets})+`<path d="M122 402V524" stroke="#fff" stroke-width="2.5"/><circle cx="122" cy="524" r="5.5" fill="#fff"/>`+T(214,312,'rosmarops-web',15,600)+T(326,444,'masover',15,600,INK,'middle'),DESC)
 +top('','#fff')+sec(`${h1('«release» falla<br>des d’ahir')}<div style="display:flex;justify-content:space-between;align-items:center"><span style="font-size:17px;font-weight:500">A rosmarops</span>${link('Mira la prova',RUN)}</div><div style="display:grid;grid-template-columns:1fr 88px;gap:10px">${btn('Sí, obre GitHub',1)}${btn('No',0)}</div><p style="margin:0;font-size:15px;font-weight:500">L’avís ja és escrit. L’envies tu.</p>`)+nav()))}
const NONE={x:200,y:312,e:6.6,nucli:15,...NW,lw:1.4};
page('Mobil-sense-troballa','Avui · sense troballa',390,844,root(390,844,BOIRA,
 svg(390,680,org({W:390,H:680,ps:[NONE],pal:'calma',crit:V1.trets,niv:[54,36,18]}),'El teu organisme mira 9xadn-web: 26 commits en 7 dies, 15 avui. Cap troballa.')
 +top('',TQ)+sec(h1('Avui, res<br>per decidir')+p17('9xadn-web: 26 commits. En blanc, els d’avui.'))+nav()));
page('Mobil-nit','Avui · sense troballa, en fosc',390,844,root(390,844,'#0a1514',
 svg(390,680,org({W:390,H:680,ps:[NONE],pal:'nit',crit:V1.trets,niv:[54,36,18]}),'El teu organisme mira 9xadn-web: 26 commits en 7 dies, 15 avui. Cap troballa.')
 +top('',TQ)+sec(h1('Avui, res<br>per decidir')+p17('9xadn-web: 26 commits. En clar, els d’avui.'))+nav()).replace('color:'+INK+';','color:#f1f2f3;').replaceAll('color:'+INK,'color:#f1f2f3').replaceAll('color:'+SOFT,'color:#a5a9b0').replace('background:'+INK+';margin','background:#4fd8cf;margin').replace('text-decoration:none;min-height:44px','color:#f1f2f3;text-decoration:none;min-height:44px'));
page('Mobil-font-fallida','Avui · font fallida',390,844,root(390,844,BOIRA,
 svg(390,680,org({W:390,H:680,ps:[{...NONE,y:290,e:8.5,dies:[0,0,1,5,2,3,0],falla:1,fr:34}],pal:'calma',crit:V1.trets,niv:[80,62,44]}),'Avui no s’ha pogut llegir 9xadn-web. El dibuix és el d’ahir.')
 +top('',TQ)+sec(h1('Avui no s’ha pogut llegir 9xadn-web',38)+p17('Veus el dibuix d’ahir. L’anell d’avui és buit.'))+nav()));
page('Mobil-pausa','Avui · en pausa',390,844,root(390,844,'#dfe2e6',
 svg(390,680,org({W:390,H:680,ps:[{...NONE,y:296}],pal:'pausa',crit:V1.trets,niv:[54,36,18]}),'El teu organisme està en pausa i no mira res.')
 +top('','#5d6168')+sec(h1('En pausa des<br>del 23 de desembre',38)+btn('Torna’l a posar en marxa',1,'margin-top:8px'))+nav()));
// mòbil · un projecte de prop
{const f=V3.fitxes.find(x=>x.repo=='qtorb/rosmarops');
 const files=f.ci.map(c=>`<div style="display:grid;grid-template-columns:118px 1fr;align-items:center;min-height:36px"><span style="font-size:16px;font-weight:${c.falla?700:500}">${c.nom}</span><span style="display:flex;gap:6px;justify-content:flex-end" role="img" aria-label="${c.historia.length} execucions, ${c.historia.filter(h=>h.falla).length} fallades">${c.historia.map(h=>`<span style="box-sizing:border-box;width:16px;height:16px;border-radius:50%;${h.falla?'background:#fff;border:4px solid '+INK:'background:'+INK}"></span>`).join('')}</span></div>`).join('');
 const xifra=(n,t)=>`<div><div style="font-size:44px;font-weight:700;letter-spacing:-.04em;line-height:1">${n}</div><div style="font-size:15px;font-weight:500;margin-top:4px">${t}</div></div>`;
 page('Mobil-projecte','Un projecte de prop',390,844,root(390,844,TQ,
 svg(390,440,org({W:390,H:440,ps:[{x:262,y:176,e:6,nucli:24,...RO,ci:[],pal:'troballa',lw:1.5}],pal:'viu',crit:V3.trets}),'rosmarops, ampliat: una línia per commit')
 +`<header style="position:absolute;left:24px;top:20px"><a href="Main.dc.html" style="font-size:17px;font-weight:600;text-decoration:none;min-height:44px;display:flex;align-items:center;gap:8px"><svg width="20" height="20" viewBox="0 0 20 20" fill="none" stroke="${INK}" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 4l-6 6 6 6"/></svg>Avui</a></header>`
 +`<section style="position:absolute;left:24px;right:24px;bottom:32px;display:flex;flex-direction:column;gap:22px">${h1('rosmarops',52)}
<div style="display:grid;grid-template-columns:1.2fr 1fr 1fr;gap:12px">${xifra('30+','commits')}${xifra(13,'PR obertes')}${xifra(6,'issues')}</div>
<div style="display:flex;flex-direction:column"><p style="margin:0 0 6px;font-size:15px;font-weight:500">Les últimes execucions. En blanc, les que fallen.</p>${files}</div></section>`))}
// ordinador
const deskTop=(x)=>`<header style="position:absolute;left:48px;right:48px;top:32px;display:flex;align-items:center;gap:36px">${mark(42,x)}<nav aria-label="Pantalles" style="display:flex;gap:28px;margin-left:12px"><a href="#avui" aria-current="page" style="font-size:18px;font-weight:700;text-decoration:none;min-height:44px;display:flex;align-items:center"><span style="width:8px;height:8px;border-radius:50%;background:${INK};margin-right:8px"></span>Avui</a><a href="#agenda" style="font-size:18px;font-weight:500;text-decoration:none;min-height:44px;display:flex;align-items:center">Agenda</a></nav><a href="#compte" style="margin-left:auto;font-size:18px;font-weight:600;text-decoration:none;min-height:44px;display:flex;align-items:center">Compte</a></header>`;
{const e=6.6,o={e,lw:1.7,rp:7,orb:26},ps=[{x:392,y:318,nucli:24,...RW,...o,a0:3.2,pas:.17},{x:300,y:716,nucli:20,...M,...o,a0:2.6},{x:756,y:614,nucli:26,...RO,...o,pal:'troballa',a0:1.9,pas:.2}];
 page('Ordinador-troballa','Avui a l’ordinador · amb una troballa',1440,900,root(1440,900,TQ,
 svg(1440,900,org({W:1440,H:900,ps,pal:'viu',crit:V3.trets,k:80,niv:[84,54,26]})+`<path d="M756 614H964" stroke="#fff" stroke-width="3.5"/><path d="M964 614H1008" stroke="#fff" stroke-width="3.5"/><circle cx="1008" cy="614" r="9" fill="#fff"/>`+T(420,600,'rosmarops-web',20,600,INK,'middle')+T(300,836,'masover',20,600,INK,'middle'),DESC)
 +deskTop('#fff')+`<section style="position:absolute;left:1032px;width:376px;top:330px;display:flex;flex-direction:column;gap:14px">${h1('«release» falla des d’ahir',76)}</section><section style="position:absolute;left:1032px;width:360px;top:590px;display:flex;flex-direction:column;gap:14px"><div style="display:flex;justify-content:space-between;align-items:center"><span style="font-size:20px;font-weight:500">A rosmarops</span>${link('Mira la prova',RUN)}</div><div style="display:grid;grid-template-columns:1fr 96px;gap:12px">${btn('Sí, obre GitHub',1)}${btn('No',0)}</div><p style="margin:0;font-size:17px;font-weight:500">L’avís ja és escrit. L’envies tu.</p></section>`))}
page('Ordinador-sense-troballa','Avui a l’ordinador · sense troballa',1440,900,root(1440,900,BOIRA,
 svg(1440,900,org({W:1440,H:900,ps:[{x:500,y:470,e:12.4,nucli:28,...NW,lw:2.2}],pal:'calma',crit:V1.trets,k:80,niv:[90,60,30]}),'El teu organisme mira 9xadn-web. Cap troballa.')
 +deskTop(TQ)+`<section style="position:absolute;left:1032px;width:376px;top:330px;display:flex;flex-direction:column;gap:18px">${h1('Avui, res per decidir',76)}${p17('9xadn-web: 26 commits.<br>En blanc, els d’avui.')}</section>`));
{const cs=[V3.trets,V1.trets,[72,38,81,24,60,33,90,45,67]];const s=cs.map((c,i)=>org({W:1440,H:560,crit:c,pal:'viu',k:44,niv:[40,20],ps:[{x:250+i*470,y:280,e:7,nucli:18,...NW,lw:1.6}]})).join('');
 page('Tres-criteris','Les mateixes dades, tres organismes',1440,560,root(1440,560,TQ,svg(1440,560,s,'Els mateixos commits dibuixats amb tres criteris inicials diferents')))}
module.exports={root,h1,sec,link,deskTop,D9,DR,RUN};
