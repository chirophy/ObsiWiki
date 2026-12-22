export function routeOf(href) {
  const address = new URL(href, location.href)
  const note = address.searchParams.get('note')
  const slug=address.pathname.startsWith('/wiki/')?decodePath(address.pathname.slice(6).replace(/\/$/,'')):''
  const folder=slug||note?'':address.searchParams.get('folder')||''
  return {note,slug,folder,wiki: address.pathname.startsWith('/wiki') || !!note, href: address.href}
}
function decodePath(s){try{return decodeURIComponent(s)}catch{return s}}
export function resolveRoute(index,route){
  const alias=s=>Object.hasOwn(index.aliases||{},s)?index.aliases[s]:undefined
  if(route.slug)return index.list.find(n=>n.route&&decodePath(n.route.slice(6))===route.slug)?.key
    ??index.list.find(n=>n.key.slice(0,-3)===route.slug)?.key
    ??index.list.find(n=>n.legacy===route.slug)?.key
    ??alias(route.slug)
  if(/\.md$/i.test(route.note||'')&&!index.list.some(n=>n.key===route.note))
    return alias(route.note.slice(0,-3))??route.note
  return route.note||undefined
}

export function bannerLinks(links = []) {
  return links.flatMap(link => {
    const name = link.name.trim(), url = link.url.trim()
    if (!name || /[\\\x00-\x1f]/.test(url)) return []
    if (/^\/(?!\/)/.test(url)) return [{name, url, external: false}]
    if (!/^https?:\/\//i.test(url) || !URL.canParse(url)) return []
    return [{name, url, external: true}]
  })
}

export function bannerItems(banner = {}) {
  return (banner.items ?? [banner]).flatMap(item => {
    const name = item.label?.trim() || '快捷链接'
    if (item.url?.trim()) return bannerLinks([{name, url:item.url}])
    const links = bannerLinks(item.links)
    return links.length ? [{name, links}] : []
  })
}

export function localLink(event) {
  if (event.defaultPrevented || event.button !== 0 || event.ctrlKey || event.metaKey ||
      event.altKey || event.shiftKey) return
  const a = event.target.closest?.('a[href]')
  if (!a || a.hasAttribute('download') || (a.target && a.target !== '_self')) return
  const u = new URL(a.href)
  if (u.origin === location.origin && (['/', '/wiki'].includes(u.pathname)||u.pathname.startsWith('/wiki/'))) return u
}

// Keep recent pages, including their embeds, only for the current vault revision.
export function pageLoader(render, limit = 12) {
  const cache = new Map()
  let version
  return (index, key) => {
    if (version !== index.version) {
      cache.clear()
      version = index.version
    }
    if (!index.list.some(note => note.key === key)) return
    let pending = cache.get(key)
    if (!pending) {
      pending = render(index, key).catch(error => {
        if (cache.get(key) === pending) cache.delete(key)
        throw error
      })
    }
    cache.delete(key)
    cache.set(key, pending)
    if (cache.size > limit) cache.delete(cache.keys().next().value)
    return pending
  }
}

export function folderRoute(key,folders){
  if(!key)return '/wiki'
  return Object.hasOwn(folders||{},key)?'/wiki/'+folders[key].split('/').map(encodeURIComponent).join('/'):'/wiki?folder='+encodeURIComponent(key)
}

export function canonicalRoute(address,index){
  const route=routeOf(address.href)
  const key=resolveRoute(index,route)
  const note=index.list.find(n=>n.key===key)
  const folder=route.slug?Object.keys(index.folders||{}).find(k=>index.folders[k]===route.slug):route.folder
  if(route.wiki&&(note||folder)){
    const target=note?.route||folderRoute(folder,index.folders)
    if(index.redirect!==false&&target.startsWith('/wiki/')){
      address.pathname=target
      address.searchParams.delete('note')
      address.searchParams.delete('folder')
    }
    if(!note)return {...routeOf(address.href),folder,slug:''}
  }
  return routeOf(address.href)
}

export function catalog(list,folders){
  const root={key:'',title:'知识库总览',route:'/wiki',children:[],count:list.length}
  const groups=new Map([['',root]])
  for(const note of list){
    let parent=root
    for(const title of note.key.split('/').slice(0,-1)){
      const key=parent.key?parent.key+'/'+title:title
      if(!groups.has(key)){
        const group={title,key,route:folderRoute(key,folders),children:[],count:0}
        groups.set(key,group)
        parent.children.push(group)
      }
      parent=groups.get(key)
      parent.count++
    }
    parent.children.push(note)
  }
  return groups
}

export function sections(group){
  if(!group)return []
  const notes=group.children.filter(n=>!n.children)
  const rows=group.children.filter(n=>n.children)
  if(notes.length)rows.unshift({title:group.key?'本目录笔记':'根目录笔记',children:notes,count:notes.length})
  return rows.map((g,i)=>({...g,id:'group-'+i,level:2}))
}

export function recentNotes(list,settings){
  if(settings?.enabled===false)return []
  const limit=settings?.limit>0?settings.limit:5
  return [...list].sort((a,b)=>b.recent-a.recent).slice(0,limit)
}

export function highlightPattern(query = '') {
  const terms = query.trim().split(/\s+/).filter(Boolean).sort((a, b) => b.length - a.length)
  if (!terms.length) return null
  return new RegExp('(' + terms.map(t => t.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('|') + ')', 'iu')
}

// A reciprocal pair belongs in one group, even with several mentions or embeds.
export function relatedNotes(list,key){
 const outgoing=new Set(list.find(n=>n.key===key)?.links)
 const mutual=[],incoming=[],other=[]
 for(const n of list){
  if(n.key===key)continue
  const back=n.links?.includes(key)
  if(outgoing.has(n.key))(back?mutual:other).push(n)
  else if(back)incoming.push(n)
 }
 return [
  {title:'互相引用',notes:mutual},
  {title:'引用本文',notes:incoming},
  {title:'本文引用',notes:other}
 ].filter(group=>group.notes.length)
}
