// Dibuixa l'organisme a partir de dades. Funció pura: mateixes dades, mateix dibuix.
// criteri: 9 enters 0–100 (fixos). projectes: [{x,y,k,dies:[7 enters, l'últim és avui], ...}]
const TAU=Math.PI*2;
function contorn(criteri,amp=.17){           // nou punts, un cada 40°, units per una corba periòdica suau
  const n=9,a=criteri.map(v=>1+(v-50)/50*amp);
  return t=>{const u=((t/TAU)%1+1)%1*n,i=Math.floor(u),f=u-i,p=j=>a[(i+j+n)%n];
    return .5*(2*p(0)+(p(1)-p(-1))*f+(2*p(-1)-5*p(0)+4*p(1)-p(2))*f*f+(3*p(0)-p(-1)-3*p(1)+p(2))*f*f*f)}}
const r1=n=>Math.round(n*10)/10;
function tancat(p){let d='';const n=p.length;       // Catmull-Rom → Bézier
  for(let i=0;i<n;i++){const a=p[(i-1+n)%n],b=p[i],c=p[(i+1)%n],e=p[(i+2)%n];
    if(!i)d+=`M${r1(b[0])} ${r1(b[1])}`;
    d+=`C${r1(b[0]+(c[0]-a[0])/6)} ${r1(b[1]+(c[1]-a[1])/6)} ${r1(c[0]-(e[0]-b[0])/6)} ${r1(c[1]-(e[1]-b[1])/6)} ${r1(c[0])} ${r1(c[1])}`}
  return d+'Z'}
function radis(p){let r=p.nucli??16;const o=[r];for(const c of p.dies)o.push(r+=p.e*c);return o}   // e = píxels per commit
function anell(p,f,r){const o=[];for(let i=0;i<36;i++){const t=i/36*TAU,m=1+(f(t)-1)*Math.min(1,.35+r/110);o.push([p.x+Math.cos(t)*r*m,p.y+Math.sin(t)*r*m])}return tancat(o)}
function iguals(l,pas){                      // mateixos punts, a distàncies iguals
  const n=l.length,ac=[0];for(let i=0;i<n;i++){const a=l[i],b=l[(i+1)%n];ac.push(ac[i]+Math.hypot(b[0]-a[0],b[1]-a[1]))}
  const T=ac[n],N=Math.max(8,Math.round(T/pas)),o=[];let i=0;
  for(let j=0;j<N;j++){const s=j*T/N;while(ac[i+1]<s)i++;const a=l[i],b=l[(i+1)%n],u=(s-ac[i])/((ac[i+1]-ac[i])||1);o.push([a[0]+(b[0]-a[0])*u,a[1]+(b[1]-a[1])*u])}
  return o}
// membrana: corbes de nivell que envolten tots els projectes (marching squares)
function membrana(ps,f,nivells,W,H,k=46,g=9){
  const R=ps.map(p=>radis(p).at(-1)),q=(x,y)=>{let s=0;ps.forEach((p,i)=>{const dx=x-p.x,dy=y-p.y,t=Math.atan2(dy,dx);
      s+=Math.exp(-(Math.hypot(dx,dy)-R[i]*(1+(f(t)-1)*.8))/k)});return -k*Math.log(s)};
  const m=360,nx=Math.ceil((W+2*m)/g),ny=Math.ceil((H+2*m)/g),v=[];
  for(let j=0;j<=ny;j++){v.push([]);for(let i=0;i<=nx;i++)v[j].push(q(i*g-m,j*g-m))}
  // cada aresta de la quadrícula té una clau pròpia: dues cel·les veïnes hi troben el mateix punt
  const ar=(i,j,e)=>[`${i},${j},h`,`${i+1},${j},v`,`${i},${j+1},h`,`${i},${j},v`][e];
  return nivells.map(L=>{const seg=new Map(),E=k=>{const [i,j,h]=k.split(','),a=+i,b=+j,c=a+(h=='h'),d=b+(h=='v'),t=(L-v[b][a])/(v[d][c]-v[b][a]);
      return [(a+(c-a)*t)*g-m,(b+(d-b)*t)*g-m]};
    for(let j=0;j<ny;j++)for(let i=0;i<nx;i++){const s=[v[j][i],v[j][i+1],v[j+1][i+1],v[j+1][i]].map(z=>z<L),out=[],inn=[];
      for(let e=0;e<4;e++){if(s[e]&&!s[(e+1)%4])out.push(e);if(!s[e]&&s[(e+1)%4])inn.push(e)}
      out.forEach((e,n)=>seg.set(ar(i,j,e),ar(i,j,inn[n])))}
    let d='';while(seg.size){let c=seg.keys().next().value;const l=[];while(seg.has(c)){l.push(E(c));const b=seg.get(c);seg.delete(c);c=b}
      if(l.length>8)d+=tancat(iguals(l,26))}
    return d})}
module.exports={contorn,anell,radis,membrana,tancat,TAU};
