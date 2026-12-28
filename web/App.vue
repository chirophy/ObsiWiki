<script setup>
import {computed,ref,shallowRef,onMounted,nextTick,watch} from 'vue'
import {Link2,ArrowRight,ArrowUpRight,ArrowLeft,Search,Sun,Moon,SunMoon,Menu,List,BookOpen,FileText,Monitor,Network,Container,HardDrive,Code,Bookmark,PenLine,Layers,Folder,ChevronRight} from '@lucide/vue'
import {relatedNotes,bannerItems,canonicalRoute,catalog,sections,recentNotes,routeOf,localLink,pageLoader,resolveRoute} from './navigation.js'
import {parseTheme,resolveDark,nextTheme,themeLabel} from './theme.js'
import Landscape from './Landscape.vue'
import SearchDialog from './SearchDialog.vue'
import Lightbox from './Lightbox.vue'
import Tree from './Tree.vue'
const appVersion=__APP_VERSION__
const route=shallowRef(routeOf(location.href))
const wiki=computed(()=>route.value.wiki)
const pending=ref(false)
const index=shallowRef({site:'ObsiWiki',list:[],images:[]})
const scheme=matchMedia('(prefers-color-scheme: dark)')
const systemDark=ref(scheme.matches)
const readTheme=()=>{try{return parseTheme(localStorage.theme)}catch{return 'system'}}
const themeMode=ref(readTheme())
const dark=computed(()=>resolveDark(themeMode.value,systemDark.value))
const themeTip=computed(()=>themeLabel(themeMode.value))
const page=shallowRef(),menu=ref(false),tocOpen=ref(false),failed=ref(false)
const dialog=ref(),viewer=ref(),active=ref(''),article=ref()
const key=computed(()=>resolveRoute(index.value,route.value))
const pos=computed(()=>index.value.list.findIndex(d=>d.key===key.value))
const current=computed(()=>index.value.list[pos.value])
const related=computed(()=>current.value?relatedNotes(index.value.list,current.value.key):[])
const copyLabel=ref('复制永久链接')
let copyTimer
watch(key,()=>{copyLabel.value='复制永久链接'})
async function copyPermanent(){
 const note=current.value
 const link=new URL(note.permalink,location.origin).href
 try{
  await navigator.clipboard.writeText(link)
  if(note!==current.value)return
  copyLabel.value='已复制'
  clearTimeout(copyTimer)
  copyTimer=setTimeout(()=>{copyLabel.value='复制永久链接'},1600)
 }catch{window.prompt('复制永久链接',link)}
}
const paths=computed(()=>new Map(index.value.list.map(n=>[n.key,n.route])))
const url=k=>paths.value.get(k)||'/wiki?note='+encodeURIComponent(k)
const groups=computed(()=>catalog(index.value.list,index.value.folders))
const folders=computed(()=>groups.value.get(''))
const home=computed(()=>index.value.home||{})
const narrow=matchMedia('(max-width:900px)')
const compact=ref(narrow.matches)
narrow.addEventListener('change',e=>{closeLinks();compact.value=e.matches})
const entries=computed(()=>{
 const items=bannerItems(index.value.banner)
 const count=compact.value?0:2
 if(items.length<=count+1)return items
 return [...items.slice(0,count),{name:count?'更多':'快捷链接',links:items.slice(count).flatMap(item=>item.links||[item])}]
})
const openMenus=()=>document.querySelectorAll('header details[open]')
const openMenu=()=>document.querySelector('header details[open]')
function closeLinks(except){
 for(const el of openMenus())if(el!==except)el.removeAttribute('open')
}
const cards=computed(()=>folders.value.children.filter(g=>g.children))
const icons=new Map(Object.entries({monitor:Monitor,network:Network,container:Container,'hard-drive':HardDrive,code:Code,bookmark:Bookmark,'pen-line':PenLine,layers:Layers}))
const icon=g=>g.key?icons.get(home.value.icons?.[g.key])||Folder:BookOpen
const recent=computed(()=>recentNotes(index.value.list,home.value.recent))
const dateText=n=>{
 const d=new Date(n.recent*1000)
 return Number.isNaN(d.getTime())?'':d.toISOString().slice(0,10)
}
const overview=computed(()=>wiki.value&&!route.value.slug&&!route.value.note)
const group=computed(()=>overview.value?groups.value.get(route.value.folder):undefined)
const rows=computed(()=>sections(group.value))
const toc=computed(()=>page.value?.toc||rows.value)
const crumbs=computed(()=>{
 const parts=group.value?.key?group.value.key.split('/'):current.value?.key.split('/').slice(0,-1)||[]
 return parts.map((_,i)=>groups.value.get(parts.slice(0,i+1).join('/')))
})
scheme.addEventListener('change',e=>{systemDark.value=e.matches})
watch(dark,v=>{document.documentElement.classList.toggle('dark',v)},{immediate:true})
function cycleTheme(){
 const next=nextTheme(themeMode.value)
 themeMode.value=next
 try{
  if(next==='system')localStorage.removeItem('theme')
  else localStorage.theme=next
 }catch{}
}
const get=async url=>{const r=await fetch(url);if(!r.ok)throw Error(r.status);return r.json()}
function open(initial){if(!document.querySelector('.viewer[open]'))dialog.value.open(initial)}
const readMinutes=n=>n?.words?Math.max(1,Math.round(n.words/300)):0
function highlight(){

 active.value=(toc.value.filter(h=>document.getElementById(h.id)?.getBoundingClientRect().top<140).pop()||toc.value[0])?.id
}
const loadPage=pageLoader(async(x,k)=>{
 const {renderNote}=await import('./render.js')
 return renderNote(x,k,id=>get('/api/note?note='+encodeURIComponent(id)))
})
const reduced=matchMedia('(prefers-reduced-motion: reduce)')
let serial=0,retry=null,transition,failedIndex=false
function addCopyButtons(){
 for(const pre of article.value?.querySelectorAll('pre')||[]){
  const code=pre.querySelector('code')
  if(!code||pre.parentElement?.classList.contains('code-block'))continue
  const wrap=document.createElement('div')
  wrap.className='code-block'
  if(pre.dataset.lang)wrap.dataset.lang=pre.dataset.lang
  pre.replaceWith(wrap)
  wrap.append(pre)
  const b=document.createElement('button')
  b.type='button'
  b.className='copy-btn'
  b.textContent='复制'
  let timer
  b.onclick=async()=>{
   try{
    await navigator.clipboard.writeText(code.textContent)
    b.textContent='已复制'
    clearTimeout(timer)
    timer=setTimeout(()=>{b.textContent='复制'},1600)
   }catch{b.textContent='请手动复制'}
  }
  wrap.append(b)
 }
}
function position(u,y,smooth){
 let target
 try{target=u.hash&&document.getElementById(decodeURIComponent(u.hash.slice(1)))}catch{}
 const behavior=smooth&&!reduced.matches?'smooth':'instant'
 if(y!=null)window.scrollTo({top:y,behavior})
 else if(target)target.scrollIntoView({behavior})
 else window.scrollTo({top:0,behavior})
}
async function navigate(href,mode='push',y){
 const token=++serial,u=new URL(href,location.href)
 const previous=route.value
 const moving=mode==='push'||mode==='pop'
 retry=null;pending.value=true;failed.value=false
 transition?.skipTransition()
 if(moving){dialog.value.close();viewer.value.close();menu.value=false;tocOpen.value=false;closeLinks()}
 try{
  const x=mode==='refresh'||!index.value.version||failedIndex?await get('/api/index'):index.value
  if(token!==serial)return
  const next=canonicalRoute(u,x)
  const changed=previous.wiki!==next.wiki||previous.note!==next.note||previous.slug!==next.slug||previous.folder!==next.folder
  if(mode!=='push'&&location.href!==u.href)history.replaceState(history.state,'',u.href)
  const k=resolveRoute(x,next)
  const rendered=next.wiki&&k?await loadPage(x,k):undefined
  if(token!==serial)return
  async function commit(){
   if(token!==serial)return
   if(mode==='push'&&location.href!==u.href){
    history.replaceState({y:window.scrollY},'',location.href)
    history.pushState({},'',u.href)
   }
   failedIndex=false
   route.value=next;page.value=rendered;index.value=x
   const title=current.value?.title||group.value?.title
   document.title=title?title+' · '+x.site:x.site
   await nextTick()
   addCopyButtons()
   article.value?.querySelectorAll('img').forEach(prepareImage)
   if(mode!=='refresh'){
    position(u,y,moving&&!changed&&mode==='push')
    if(changed){
     const nav=document.querySelector('nav')
     const selected=nav?.querySelector('.selected')
     for(let p=selected?.parentElement;p&&p!==nav;p=p.parentElement)if(p.tagName==='DETAILS')p.open=true
     if(selected&&(selected.offsetTop<nav.scrollTop||selected.offsetTop+selected.offsetHeight>nav.scrollTop+nav.clientHeight))
      nav.scrollTop=selected.offsetTop-nav.clientHeight/2
     document.querySelector('main')?.focus({preventScroll:true})
    }
   }
   highlight();dialog.value.refresh()
  }
  if(moving&&changed&&!reduced.matches){
   const el=document.documentElement
   el.dataset.move=previous.wiki===next.wiki?'note':'section'
   el.style.setProperty('--shift',next.wiki&&previous.wiki&&x.list.findIndex(d=>d.key===k)<pos.value?'-12px':'12px')
   if(document.startViewTransition){
    const t=transition=document.startViewTransition(commit)
    // An interrupted animation rejects ready, but its DOM update still completes.
    t.ready.catch(e=>{if(e.name!=='AbortError')console.warn(e)})
    const cleanup=()=>{if(transition===t){transition=null;delete el.dataset.move}}
    t.finished.then(cleanup,cleanup)
    await t.updateCallbackDone
   }else{
    await commit()
    document.querySelector('main')?.animate([{opacity:.82,transform:'translateY(6px)'},{opacity:1,transform:'none'}],{duration:180})
    delete el.dataset.move
   }
  }else await commit()
 }catch(e){
  if(token===serial){console.error(e);failedIndex=true;failed.value=true;retry=[href,mode,y]}
 }finally{if(token===serial)pending.value=false}
}
let pollTimer,pollDelay=2000
function schedulePoll(ms=pollDelay){
 clearTimeout(pollTimer)
 if(document.hidden)return
 pollTimer=setTimeout(poll,ms)
}
async function poll(){
 const token=serial
 try{
  if(document.hidden)return
  if(pending.value){schedulePoll(2000);return}
  if(retry){await navigate(...retry);pollDelay=2000;schedulePoll(2000);return}
  const v=await get('/api/version')
  if(token!==serial)return
  pollDelay=2000
  if(index.value.version!==v)await navigate(location.href,'refresh')
  else failed.value=false
 }catch{
  if(token===serial){failed.value=true;pollDelay=Math.min(30000,pollDelay*2)}
 }
 finally{schedulePoll()}
}
onMounted(()=>{
 history.scrollRestoration='manual'
 navigate(location.href,'initial',history.state?.y)
 schedulePoll(2000)
 document.addEventListener('visibilitychange',()=>{
  if(document.hidden)clearTimeout(pollTimer)
  else schedulePoll(0)
 })
 window.addEventListener('popstate',e=>navigate(location.href,'pop',e.state?.y))
 window.addEventListener('storage',e=>{if(e.key==='theme'||e.key===null)themeMode.value=parseTheme(e.newValue)})
 document.addEventListener('click',event=>{
  const inside=event.target.closest?.('header details[open]')
  if(!inside||event.target.closest('a'))closeLinks()
  else closeLinks(inside)
  const u=localLink(event)
  if(!u)return
  event.preventDefault()
  navigate(u.href)
 })
 let saveTimer
 window.addEventListener('scroll',()=>{
  highlight()
  clearTimeout(saveTimer)
  const href=location.href
  saveTimer=setTimeout(()=>{
   if(!pending.value&&href===location.href&&href===route.value.href)
    history.replaceState({y:window.scrollY},'',href)
  },120)
 },{passive:true})
 window.addEventListener('keydown',e=>{
  if((e.ctrlKey||e.metaKey)&&e.key.toLowerCase()==='k'){e.preventDefault();open()}
  if(e.key==='Escape'){
   menu.value=false
   tocOpen.value=false
   openMenu()?.querySelector('summary').focus()
   closeLinks()
  }
 })
})
function prepareImage(img){
 if(img.closest('a')||img.classList.contains('emoji')||img.getAttribute('src')==='#missing')return
 img.tabIndex=0
 img.setAttribute('role','button')
 img.setAttribute('aria-label','预览图片 '+img.alt)
 img.classList.add('previewable')
}
function previewKey(e){
 if(e.target.matches('img.previewable')&&['Enter',' '].includes(e.key)){
  e.preventDefault()
  viewer.value.open(e.target)
 }
}
function loadImage(event){
 if(event.target.matches("img.previewable"))return viewer.value.open(event.target)
 const b=event.target.closest('button.remote-image')
 if(!b||b.disabled)return
 const image=new Image()
 image.referrerPolicy='no-referrer'
 image.alt=b.dataset.alt
 b.disabled=true
 b.textContent='加载中…'
 image.onload=()=>{b.replaceWith(image);prepareImage(image)}
 image.onerror=()=>{b.textContent='图片加载失败，点击重试';b.disabled=false}
 image.src=b.dataset.src
}
</script>
<template>
<header><div class="top">
<button class="hamb" v-if="wiki" aria-label="展开导航" @click="menu=!menu"><Menu/></button>
<a v-else class="hamb" href="/wiki" aria-label="进入知识库"><BookOpen/></a>
<a class="brand" href="/"><svg viewBox="0 0 30 30" class="logo" aria-hidden="true"><circle v-for="p in 9" :key="p" :cx="5+(p-1)%3*10" :cy="5+Math.floor((p-1)/3)*10" :r="p===3?4.6:3.65" :fill="p===3?'#ff5926':'currentColor'"/></svg><span>{{index.site}}</span></a>
<div class="navlinks"><span class="indicator" :class="{inside:wiki}" aria-hidden="true"></span><a href="/" :class="{on:!wiki}">首页</a><a href="/wiki" :class="{on:wiki}">知识库</a></div>
<template v-for="(item,j) in entries" :key="j">
<a v-if="item.url" class="direct" :href="item.url" :target="item.external?'_blank':undefined" rel="noopener noreferrer" :title="item.name"><span>{{item.name}}</span><ArrowUpRight v-if="item.external"/></a>
<details v-else class="shortcuts" @focusout="!$event.currentTarget.contains($event.relatedTarget)&&closeLinks()">
 <summary :aria-label="item.name"><Link2/><span>{{item.name}}</span><ChevronRight class="arrow"/></summary>
 <div><a v-for="(link,i) in item.links" :key="i" :href="link.url" :target="link.external?'_blank':undefined" rel="noopener noreferrer">{{link.name}}<ArrowUpRight v-if="link.external"/></a></div>
</details>
</template>
<button class="search" aria-label="搜索笔记" @click="open"><Search/><span>搜索笔记</span><kbd>Ctrl K</kbd></button>
<button class="theme" :aria-label="themeTip" :title="themeTip" @click="cycleTheme"><SunMoon v-if="themeMode==='system'"/><Moon v-else-if="themeMode==='dark'"/><Sun v-else/></button>
</div></header>
<div v-if="pending" class="progress" aria-hidden="true"></div>
<div v-if="failed" class="error" role="status">加载失败，正在重试…</div>
<main v-if="!wiki" class="home" tabindex="-1">
<section class="hero">
<Landscape :dark="dark"/>
<div class="intro">
<div class="eyebrow"><b></b> PERSONAL KNOWLEDGE BASE</div>
<h1>{{home.title||index.site}}<em>.</em></h1>
<p>{{home.subtitle??'在这里，翻阅笔记，串联知识。'}}</p>
<a class="primary" href="/wiki">进入知识库 <ArrowRight/></a>
</div>
</section>
<section v-if="cards.length">
<div class="sectionTitle"><h2>知识分类</h2><a href="/wiki">{{index.list.length}} 篇笔记 <ArrowRight/></a></div>
<div class="cards">
<a v-for="card in cards" :key="card.key" :href="card.route">
<div><component :is="icon(card)"/><ArrowUpRight/></div>
<h3>{{card.title}}</h3><p>{{card.count}} 篇笔记</p>
</a></div>
</section>
<p v-if="index.version&&!index.list.length">暂无公开笔记</p>
<section v-if="recent.length" class="recent">
<div class="sectionTitle"><h2>最近更新</h2></div>
<a v-for="n in recent" :key="n.key" class="entry" :href="n.route">
<FileText/><span>{{n.title}}</span><small>{{n.key.includes('/')?n.key.split('/')[0]:'根目录'}}</small>
<time :datetime="dateText(n)">{{dateText(n)}}</time>
</a>
</section>
<footer><span>Powered by ObsiWiki v{{appVersion}}</span><span>Markdown · Obsidian</span></footer>
</main>
<div v-else class="layout">
<div class="shade" v-if="menu||tocOpen" @click="menu=false;tocOpen=false"></div>
<nav :class="{show:menu}">
<a href="/" class="back"><ArrowLeft/>返回首页</a>
<a href="/wiki" class="label" :class="{selected:group===folders}">知识库总览 <span>{{index.list.length}}</span></a>
<Tree :group="folders" :current="key||group?.key"/>
</nav>
<main class="reader" tabindex="-1">
<div class="crumb"><a href="/wiki">知识库</a><template v-for="part in crumbs" :key="part.key"><ChevronRight/><a :href="part.route">{{part.title}}</a></template><div class="crumb-actions"><button v-if="toc.length" class="toc-btn" aria-label="本页目录" @click="tocOpen=!tocOpen"><List/><span>目录</span></button><button v-if="current?.permalink" class="permalink" @click="copyPermanent"><Link2/>{{copyLabel}}</button></div></div>
<section v-if="group" class="overview">
<h1><component :is="icon(group)"/>{{group.title}}</h1>
<p>{{group.count}} 篇笔记 · {{group.children.filter(n=>n.children).length}} 个子分类</p>
<section v-for="row in rows" :key="row.id" :id="row.id">
<h2><a :href="row.route"><component :is="row.route?icon(row):FileText"/>{{row.title}}<small>{{row.count}}</small><ArrowUpRight v-if="row.route"/></a></h2>
<a class="entry" v-for="n in row.children" :key="n.key" :href="n.route">
<component :is="n.children?Folder:FileText"/><span>{{n.title}}</span>
<small v-if="n.children">{{n.count}} 篇笔记</small><time v-else :datetime="dateText(n)">{{dateText(n)}}</time>
</a>
</section>
<p v-if="!group.count">暂无公开笔记</p>
</section>
<template v-else>
<h1>{{current?.title||(index.version?(overview?'分类已移动或暂无公开笔记':index.list.length?'笔记已移动或未发布':'暂无公开笔记'):'正在加载…')}}</h1>
<div v-if="current&&(dateText(current)||current.words||current.tags?.length)" class="meta">
 <span v-if="dateText(current)">更新于 {{dateText(current)}}</span>
 <span v-if="current.words">{{current.words}} 字 · 约 {{readMinutes(current)}} 分钟</span>
 <div v-if="current.tags?.length" class="tags"><button v-for="t in current.tags" :key="t" class="tag" type="button" @click="open('#'+t)">#{{t}}</button></div>
</div>
<article ref="article" @click="loadImage" @keydown="previewKey" v-html="page?.html"></article>
<section v-if="related.length" class="related" aria-label="关联笔记">
 <section v-for="section in related" :key="section.title">
  <h2><Link2/>{{section.title}} <small>{{section.notes.length}}</small></h2>
  <a v-for="n in section.notes" :key="n.key" :href="url(n.key)">
   <span>{{n.title}}</span><small>{{n.key}}</small><ArrowUpRight/>
  </a>
 </section>
</section>
<div class="pager" v-if="pos>=0"><template v-for="dir in [-1,1]"><a v-if="index.list[pos+dir]" :class="{next:dir>0}" :href="url(index.list[pos+dir].key)"><small>{{dir<0?'← 上一篇':'下一篇 →'}}</small>{{index.list[pos+dir].title}}</a></template></div>
</template>
</main>
<aside v-if="toc.length" :class="{show:tocOpen}"><div class="label"><List/>本页目录</div>
<a v-for="h in toc" :class="['lvl-'+Math.min(h.level,4),{indent:h.level>2,active:h.id===active}]" :href="'#'+encodeURIComponent(h.id)" @click="tocOpen=false">{{h.title}}</a></aside>
</div>
<SearchDialog ref="dialog" :url="url" @choose="navigate"/>
<Lightbox ref="viewer"/>
</template>
