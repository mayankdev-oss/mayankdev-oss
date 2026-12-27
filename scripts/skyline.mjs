// Use the same public calendar as the profile, never a private token.
import { readFile, writeFile } from 'node:fs/promises'
import { strict as assert } from 'node:assert'
const html = process.argv[2] ? await readFile(process.argv[2], 'utf8') : await fetch('https://github.com/users/mayankdev-oss/contributions', {
  headers: { 'User-Agent':'MayankProfile (github.com/mayankdev-oss)', 'Accept-Language':'en-US' },
  signal: AbortSignal.timeout(45000)
}).then(r => { if (!r.ok) throw Error('Calendar HTTP '+r.status); return r.text() })
const header = html.match(/id="js-contribution-activity-description"[^>]*>\s*([\d,]+)\s+contributions?\b/i)
assert(header,'Missing public total')
const total = Number(header[1].replaceAll(',',''))
const counts = new Map([...html.matchAll(/<tool-tip\b[^>]*\bfor="(contribution-day-component-[^"]+)"[^>]*>\s*(No|[\d,]+)\s+contributions?\b/gi)].map(([,key,n])=>[key,n.toLowerCase()==='no'?0:Number(n.replaceAll(',',''))]))
const dates = [...html.matchAll(/<td\b[^>]+data-date="(\d{4}-\d{2}-\d{2})"[^>]*>/g)].map(([tag,date])=>{
  const id = tag.match(/\bid="([^"]+)"/)?.[1]
  assert(counts.has(id), 'Incomplete calendar for '+date)
  return {date,count:counts.get(id)}
}).sort((a,b)=>a.date.localeCompare(b.date))
assert(dates.length >= 365 && dates.length <= 373)
for (let i=1;i<dates.length;i++) assert.equal(Date.parse(dates[i].date)-Date.parse(dates[i-1].date),86400000)
assert.equal(dates.reduce((sum,d)=>sum+d.count,0),total,'Incomplete calendar, keep last good skyline')
const active = dates.filter(d=>d.count>0).length
const weeks=[]
for(const {date,count} of dates){
 if(!weeks.length||new Date(date).getUTCDay()===0) weeks.push({date,count:0})
 weeks.at(-1).count+=count
}
const peak=Math.max(1,...weeks.map(w=>w.count))
const W=954, H=245, ground=189, dx=17, left=Math.round((W-dx*weeks.length)/2)
const title=total.toLocaleString('en-US')+' contributions · '+active+' active days · last year'
let svg=`<svg xmlns="http://www.w3.org/2000/svg" width="${W}" height="${H}" viewBox="0 0 ${W} ${H}" role="img" aria-labelledby="name desc">
<title id="name">${title}</title><desc id="desc">Each tower represents a calendar week. Taller, brighter towers mean more contributions, using a square-root scale. Dark blocks are quiet weeks. ${dates[0].date} to ${dates.at(-1).date}.</desc>
<defs>
 <linearGradient id="sky" x2="0" y2="1"><stop stop-color="#080e21"/><stop offset=".43" stop-color="#171b42"/><stop offset=".78" stop-color="#423878"/><stop offset=".78" stop-color="#182044"/><stop offset="1" stop-color="#0b1226"/></linearGradient>
 <radialGradient id="haze"><stop stop-color="#a97af4" stop-opacity=".48"/><stop offset="1" stop-color="#7357da" stop-opacity="0"/></radialGradient>
 <linearGradient id="tower" x2="0" y2="1"><stop stop-color="#335578"/><stop offset="1" stop-color="#10203d"/></linearGradient>
 <clipPath id="frame"><rect x="1" y="1" width="952" height="243" rx="17"/></clipPath>
 <path id="star" d="M0 -5h2v4h4v2H2v4H0V1h-4v-2h4Z"/>
</defs>
<style>text{font-family:system-ui,-apple-system,"Segoe UI",sans-serif} .label{font:600 15px monospace;letter-spacing:1.25px;fill:#b5c6e8}
@keyframes glint{0%,100%{opacity:.3}50%{opacity:1}}.glow{animation:glint 3s ease-in-out infinite}
@keyframes meteor{0%,72%{opacity:0;transform:translate(0,0)}78%{opacity:1}89%,100%{opacity:0;transform:translate(-170px,51px)}}.meteor{animation:meteor 10s linear infinite}
@media(prefers-reduced-motion:reduce){.glow,.meteor{animation:none}.meteor{opacity:0}}</style>
<g clip-path="url(#frame)"><rect width="954" height="245" fill="url(#sky)"/><ellipse cx="610" cy="187" rx="390" ry="120" fill="url(#haze)"/>
<g shape-rendering="crispEdges">\n`
function rect(x,y,w,h,c,attr=''){svg+='<rect x="'+x+'" y="'+y+'" width="'+w+'" height="'+h+'" fill="'+c+'" '+attr+'/>\n'}
let seed=97
const rng=()=> (seed=seed*16807%2147483647)/2147483647
for(let i=0;i<106;i++){
 const x=15+Math.floor(rng()*925),y=9+Math.floor(rng()*154)
 if((y<85&&x<435)||(x>695&&y<62)) continue
 if(i%8===0)svg+='<use href="#star" x="'+x+'" y="'+y+'" class="glow" fill="#b7e7ff" style="animation-delay:-'+(i%7)*.4+'s"/>'
 else rect(x,y,2,2,'#cde5ff','opacity="'+(.22+rng()*.6).toFixed(2)+'"')
}
svg+='<g class="meteor" opacity="0"><path d="M691 37l60 -18 -52 18Z" fill="#91ddff"/><use href="#star" x="692" y="37" fill="#fff"/></g>'
const moon=['    ####','  #####',' #####',' ####','####','####','####     #','#####   ##',' #########','  #######','    ###']
moon.forEach((row,y)=>[...row].forEach((ch,x)=>{if(ch==='#')rect(622+x*4,34+y*4,4,4,y<7?'#ffedc0':'#ffbd96')}))
for(let x=0;x<W;){
 const w=7+Math.floor(rng()*20),h=10+Math.floor(rng()*30)
 rect(x,ground-h,w,h,'#292b58')
 if(rng()>.55)rect(x+3,ground-h-6,3,7,'#292b58')
 x+=w+2
}
for(let x=0;x<W;){
 const w=6+Math.floor(rng()*14),h=5+Math.floor(rng()*17)
 rect(x,ground-h,w,h,'#191f43'); x+=w+1
}
rect(0,ground,W,55,'#0b1226')
weeks.forEach(({date,count},i)=>{
 const x=left+i*dx, h=count?22+Math.round(Math.sqrt(count/peak)*100):6
 const y=ground-h, a=count>20?'#80fbe0':count>6?'#72cfff':'#aca1ff'
 svg+='<g><title>Week of '+date+' · '+count+' contributions</title>'
 rect(x,y,14,h,count?'url(#tower)':'#38416a')
 rect(x,y,14,3,count?a:'#505780')
 if(count>0){
  rect(x+1,y+3,2,h-3,a,'opacity=".36"')
  if(count>10){rect(x+6,y-8,2,8,'#778db9');rect(x+5,y-11,4,3,'#ffacc8','class="glow"')}
  for(let r=y+7;r<ground-3;r+=6) for(const col of [5,10])rect(x+col,r,2,3,a,'opacity="'+(rng()>.3?'.97':'.28')+'"')
  for(let k=0;k<Math.min(5,Math.ceil(h/17));k++)rect(x+Math.floor(rng()*6)-2,ground+3+k*4,10-k,2,a,'opacity="'+(.49-k*.09).toFixed(2)+'"')
 }
 svg+='</g>\n'
})
svg+='</g><path d="M0 190h954" stroke="#86c1ff" opacity=".34"/>'
let lastX=-100
for(let i=0;i<dates.length;i++){
 const d=dates[i]
 if(!d.date.endsWith('-01'))continue
 const x=Math.min(W-48,left+Math.round(i*dx/7))
 if(x-lastX<50 || W-x<40)continue
 svg+='<text x="'+x+'" y="229" fill="#c0cee8" font-size="16">'+new Date(d.date).toLocaleString('en-US',{month:'short',timeZone:'UTC'})+'</text>'
 lastX=x
}
const stat=(x,n,label,c)=>'<text x="'+x+'" y="55" font-size="38" font-weight="750" fill="'+c+'">'+n+'</text><text x="'+x+'" y="79" class="label">'+label+'</text>'
svg+=stat(30,total.toLocaleString('en-US'),'CONTRIBUTIONS','#fff')+stat(229,active,'ACTIVE DAYS','#81f6d9')
svg+='<path d="M194 28v50" stroke="#697dac" opacity=".55"/><text class="label" x="919" y="24" text-anchor="end">PAST YEAR</text><text x="919" y="43" font-size="14" text-anchor="end" fill="#afbfdd">one tower per week</text></g><rect x="1" y="1" width="952" height="243" rx="17" stroke="#506392" stroke-opacity=".6" fill="none"/></svg>\n'
await writeFile('assets/skyline.svg',svg)
console.log(title,dates[0].date,dates.at(-1).date)
