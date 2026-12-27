import test from 'node:test'
import assert from 'node:assert/strict'
import { add, rank, discover, badge, updateReadme } from './orgs.mjs'

const repo=(login,visibility='PUBLIC',__typename='Organization')=>({
  visibility,owner:{__typename,id:login,login,name:login,avatarUrl:'https://avatars.githubusercontent.com/u/1'}
})
const day='2025-04-03T15:00:00Z'
const template='intro\r\n<!-- public-orgs:start -->\r\nold\r\n<!-- public-orgs:end -->\r\nrest'

test('requires explicitly public repos owned by organizations',()=>{
  const list=new Map()
  for(const r of [null,{},repo('a','PRIVATE'),repo('b','INTERNAL'),repo('c','PUBLIC','User')]){
    add(list,r,'pr',day,'MERGED')
  }
  assert.equal(list.size,0)
})

test('rank by merged, then open, then latest public contribution',()=>{
  const list=new Map()
  add(list,repo('recent'),'issue',day)
  add(list,repo('first'),'pr',day,'MERGED')
  add(list,repo('old'),'pr',day,'CLOSED')
  add(list,repo('recent'),'review','2025-04-04')
  for(let i=0;i<3;i++) add(list,repo('second'),'pr',day,'OPEN')
  add(list,repo('old','PRIVATE'),'commit','2025-04-05')
  assert.deepEqual(rank(list).map(x=>x.slug),['first','second','recent','old'])
})

test('pagination, deduplication, non-PR badges and a new org',()=>{
  const pr=(id,slug)=>({id,repository:repo(slug),createdAt:day,state:'MERGED'})
  const result=discover((body,vars)=>{
    if ('cursor' in vars) return {contributionsCollection:{contributionYears:[2025]},pullRequests:{
      pageInfo:{hasNextPage:!vars.cursor,endCursor:'next'},
      nodes:vars.cursor?[pr(1,'one'),pr(2,'two')]:[pr(1,'one')]
    }}
    return {contributionsCollection:{commit:[{repository:repo('three'),contributions:{nodes:[{occurredAt:day}]}}]}}
  })
  assert.deepEqual(result.map(x=>[x.slug,x.merged]),[['one',1],['two',1],['three',0]])
  const changed=updateReadme(template,result)
  assert.match(changed,/type=commits/)
  assert.match(changed,/type=pullrequests/)
  assert.equal(changed,updateReadme(changed,result))
  assert.ok(changed.startsWith('intro\r\n') && changed.endsWith('\r\nrest'))
  assert.throws(()=>updateReadme('no markers',result))
  assert.throws(()=>discover(()=>({contributionsCollection:{contributionYears:[]},pullRequests:{nodes:[],pageInfo:{hasNextPage:false}}})))
})

test('organization names render as text only',()=>{
  const org={slug:'test',name:'A & B "<test>"',kind:'review'}
  for(const text of [badge(org,''),updateReadme(template,[org])]){
    assert.ok(text.includes('A &amp; B &quot;&lt;test&gt;&quot;'))
    assert.ok(!text.includes('<test>'))
  }
})
