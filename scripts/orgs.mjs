// Run from the profile root with an authenticated GitHub CLI.
import { execFileSync } from 'node:child_process'
import { readFile, readdir, unlink, writeFile } from 'node:fs/promises'
import { pathToFileURL } from 'node:url'
import assert from 'node:assert/strict'

const login = 'mayankdev-oss'
const start = '<!-- public-orgs:start -->'
const end = '<!-- public-orgs:end -->'
const directory = 'assets/orgs'
const repoFields = `repository {
  visibility
  owner { __typename login ... on Organization { id name avatarUrl(size:80) } }
}`

function query(body, variables = {}) {
  const input = JSON.stringify({ query:body, variables:{ login, ...variables } })
  const {data,errors} = JSON.parse(execFileSync('gh',['api','graphql','--input','-'],{
    input, encoding:'utf8', timeout:60000, maxBuffer:5*1024*1024
  }))
  assert(!errors && data?.user, 'Incomplete GitHub response')
  return data.user
}

export function add(orgs, repository, kind, when, state) {
  if (repository?.visibility !== 'PUBLIC' || repository.owner?.__typename !== 'Organization') return
  const {id,login:slug,name,avatarUrl} = repository.owner
  assert(id && /^[A-Za-z0-9][A-Za-z0-9-]{0,38}$/.test(slug))
  const time = Date.parse(when)
  assert(Number.isFinite(time))
  const org = orgs.get(id) ?? {slug,name:name?.trim() || slug,avatarUrl,merged:0,open:0,last:0,kind}
  if (kind === 'pr') {
    org.merged += Number(state === 'MERGED')
    org.open += Number(state === 'OPEN')
    org.kind = 'pr'
  }
  if (time > org.last) {
    if (org.kind !== 'pr') org.kind = kind
    org.last = time
  }
  orgs.set(id,org)
}

export function rank(orgs) {
  return [...orgs.values()].sort((a,b) => b.merged-a.merged || b.open-a.open ||
    b.last-a.last || a.slug.localeCompare(b.slug,'en'))
}

export function discover(api = query) {
  const orgs = new Map(), seen = new Set()
  let cursor=null, years
  do {
    const user = api(`query($login:String!,$cursor:String){
      user(login:$login) {
        contributionsCollection { contributionYears }
        pullRequests(first:100,after:$cursor,orderBy:{field:CREATED_AT,direction:DESC}){
          pageInfo { hasNextPage endCursor }
          nodes { id state createdAt mergedAt ${repoFields} }
        }
      }
    }`,{cursor})
    years ??= user.contributionsCollection.contributionYears
    const {nodes,pageInfo} = user.pullRequests
    for (const item of nodes) {
      if (seen.has(item.id)) continue
      seen.add(item.id)
      add(orgs,item.repository,'pr',item.mergedAt || item.createdAt,item.state)
    }
    if (!pageInfo.hasNextPage) break
    assert(pageInfo.endCursor && cursor!==pageInfo.endCursor)
    cursor=pageInfo.endCursor
  } while (cursor)

  // GitHub groups contributions by repository. Split busy windows at the API cap.
  function collect(from,to) {
    const {contributionsCollection:groups} = api(`query($login:String!,$from:DateTime!,$to:DateTime!){
      user(login:$login){ contributionsCollection(from:$from,to:$to){
        commit:commitContributionsByRepository(maxRepositories:100){
          ${repoFields} contributions(first:1,orderBy:{field:OCCURRED_AT,direction:DESC}) { nodes { occurredAt } }
        }
        issue:issueContributionsByRepository(maxRepositories:100){
          ${repoFields} contributions(first:1,orderBy:{direction:DESC}) { nodes { occurredAt } }
        }
        review:pullRequestReviewContributionsByRepository(maxRepositories:100){
          ${repoFields} contributions(first:1,orderBy:{direction:DESC}) { nodes { occurredAt } }
        }
      }}
    }`,{from:new Date(from).toISOString(),to:new Date(to).toISOString()})
    if (Object.values(groups).some(list => list.length >= 100)) {
      assert(to-from>86400000,'Public activity exceeds the per-day API limit')
      const mid = Math.floor((from+to)/2)
      collect(from,mid)
      collect(mid,to)
      return
    }
    for (const [kind,list] of Object.entries(groups)) {
      for (const {repository,contributions} of list) {
        if(contributions.nodes.length) add(orgs,repository,kind,contributions.nodes[0].occurredAt)
      }
    }
  }
  for (const y of years) {
    // Half-year windows work in leap years too.
    for (const m of [0,6]) {
      const begin=Date.UTC(y,m,1), finish=Math.min(Date.now(),Date.UTC(y,m+6,1)-1)
      if (begin<finish) collect(begin,finish)
    }
  }
  assert(orgs.size,'No public organizations returned. Retaining current badges.')
  return rank(orgs)
}

const xml = s => s.replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;')
function labelFor(org) {
  return org.name.replace(/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/g,' ').replace(/\s+/g,' ').trim() || org.slug
}
export function badge(org,picture) {
  const label=labelFor(org)
  const units = [...label].reduce((n,c)=>n+(/[\u2e80-\uffff]|\p{Extended_Pictographic}/u.test(c)?16:/[ilIrtf .]/.test(c)?5:/[A-Zmw]/.test(c)?11:9),0)
  const width=Math.min(272,Math.max(84,56+units))
  const fit=units>216?' textLength="214" lengthAdjust="spacingAndGlyphs"':''
  return `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="${Math.round(width*40/44)}" height="40" viewBox="0 0 ${width} 44"><title>${xml(label)}</title>
 <defs><clipPath id="logo"><rect x="7" y="7" width="30" height="30" rx="7"/></clipPath></defs>
 <rect x=".5" y=".5" width="${width-1}" height="43" rx="10" fill="#11192b" stroke="#344362"/>
 <g clip-path="url(#logo)"><rect x="7" y="7" width="30" height="30" fill="white"/><image x="7" y="7" width="30" height="30" xlink:href="${picture}"/></g>
 <text x="45" y="27.5" fill="#edf3ff" font-family="system-ui,Segoe UI,Arial,sans-serif" font-size="15" font-weight="600"${fit}>${xml(label)}</text>
</svg>\n`
}

async function logo(org) {
  const url=new URL(org.avatarUrl)
  assert(url.origin==='https://avatars.githubusercontent.com' && !url.username && !url.password)
  const res=await fetch(url,{redirect:'error',signal:AbortSignal.timeout(20000)})
  const mime=res.headers.get('content-type')?.split(';')[0]
  assert(res.ok && /^image\/(png|jpeg|webp|gif)$/.test(mime), 'Invalid GitHub avatar for '+org.slug)
  const data=Buffer.from(await res.arrayBuffer())
  assert(data.length>0 && data.length<256000)
  return 'data:'+mime+';base64,'+data.toString('base64')
}

export function updateReadme(source,orgs) {
  const lines = orgs.map(org=>{
    const [type,qualifier] = {
      pr:['pullrequests','is:pr author:'],commit:['commits','author:'],
      issue:['issues','is:issue author:'],review:['pullrequests','is:pr reviewed-by:']
    }[org.kind]
    const q=encodeURIComponent(qualifier+login+' is:public org:'+org.slug)
    return `  <a href="https://github.com/search?type=${type}&amp;q=${q}"><img src="assets/orgs/${org.slug}.svg" alt="${xml(labelFor(org))}" /></a>`
  })
  assert(source.split(start).length===2 && source.split(end).length===2 && source.indexOf(start)<source.indexOf(end),'Missing or ambiguous badge block')
  const block=[start,'<p align="center">',...lines,'</p>',end].join(source.includes('\r\n')?'\r\n':'\n')
  return source.slice(0,source.indexOf(start))+block+source.slice(source.indexOf(end)+end.length)
}

async function refresh() {
  const orgs=discover()
  const old=await readFile('README.md','utf8')
  const updated=updateReadme(old,orgs)
  const badges=new Map()
  // Resolve all images before writing. A failed request never publishes a partial list.
  for (const org of orgs){
    console.log(org.slug,org.merged,'merged,',org.open,'open')
    badges.set(org.slug+'.svg',badge(org,await logo(org)))
  }
  for (const [file,svg] of badges) await writeFile(directory+'/'+file,svg)
  for (const file of await readdir(directory)) {
    if (/^[a-zA-Z0-9-]+\.svg$/.test(file) && !badges.has(file) && old.includes('src="assets/orgs/'+file+'"')) await unlink(directory+'/'+file)
  }
  if (updated!==old) await writeFile('README.md',updated)
}
if (process.argv[1] && import.meta.url===pathToFileURL(process.argv[1]).href) await refresh()

