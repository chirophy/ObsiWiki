import test from 'node:test'
import assert from 'node:assert/strict'
import {relatedNotes,bannerItems,bannerLinks,localLink,pageLoader,routeOf,resolveRoute} from './navigation.js'
test('单个直达、旧下拉和混合入口兼容',()=>{
 const single={label:'Docs',url:'/wiki/docs'}
 const group={label:'Tools',links:[{name:'Site',url:'https://example.org'}]}
 const direct={name:'Docs',url:single.url,external:false}
 const dropdown={name:'Tools',links:[{...group.links[0],external:true}]}
 assert.deepEqual(bannerItems(single),[direct])
 assert.deepEqual(bannerItems(group),[dropdown])
 assert.deepEqual(bannerItems({items:[group,{url:'javascript:alert(1)'},single]}),[dropdown,direct])
 assert.deepEqual(bannerItems(),[])
})
test('快捷链接按顺序保留站内路径和 HTTP(S) 地址',()=>{
 assert.deepEqual(bannerLinks(),[])
 const urls=[' /wiki/writing ','javascript:alert(1)','//example.org','/\\example.org','https://example.org','https://','']
 assert.deepEqual(bannerLinks(urls.map(url=>({name:' 示例 ',url}))),[
  {name:'示例',url:'/wiki/writing',external:false},
  {name:'示例',url:'https://example.org',external:true}
 ])
})
test('自定义路径、原始路径及旧版参数解析到同一笔记',()=>{
 const key='Linux/测试 + 示例.md',x={list:[{key,route:'/wiki/linux/intro'}]}
 for(const href of ['/wiki/linux/intro/','/wiki/Linux/测试%20+%20示例','/wiki?note='+encodeURIComponent(key)])
  assert.equal(resolveRoute(x,routeOf(href)),key)
 assert.equal(resolveRoute(x,routeOf('/wiki/invalid')),undefined)
})

globalThis.location=new URL('https://wiki.test/')
test('分类迁移后兼容旧目录、旧 slug 和旧查询参数',()=>{
 const key='开发/Gitea.md'
 const index={list:[{key,route:'/wiki/开发/git'}],aliases:{'Linux/Gitea':key,'Linux/git':key}}
 for(const href of ['/wiki/Linux/Gitea','/wiki/Linux/git','/?note=Linux/Gitea.md'])
  assert.equal(resolveRoute(index,routeOf(href)),key)
 assert.equal(resolveRoute(index,routeOf('/wiki/constructor')),undefined)
})
test('含目录的单段 slug、旧短地址和原始文件路径',()=>{
 const key='Linux/Gitea修改上传数量.md'
 const index={list:[{key,route:'/wiki/Linux/gitea-number',legacy:'gitea-number'}]}
 for(const href of ['/wiki/Linux/gitea-number','/wiki/gitea-number#设置','/wiki/Linux/Gitea修改上传数量'])
  assert.equal(resolveRoute(index,routeOf(href)),key)
})
test('首页、旧版直链、中文锚点与修饰键',()=>{
 assert.equal(routeOf('/').wiki,false)
 assert.equal(routeOf('/wiki').wiki,true)
 assert.equal(routeOf('/?note=目录/正文.md#标题').note,'目录/正文.md')
 const click=href=>({button:0,target:{closest:()=>({href,hasAttribute:()=>false})}})
 const e=click('https://wiki.test/wiki?note=x')
 assert.equal(localLink(e).pathname,'/wiki')
 for(const modifier of ['ctrlKey','metaKey','shiftKey','altKey','defaultPrevented'])
  assert.equal(localLink({...e,[modifier]:true}),undefined)
 for(const href of ['https://other.test/','https://wiki.test/asset?file=1'])
  assert.equal(localLink(click(href)),undefined)
})
test('同版本复用，目录更新作废，已下架的笔记不可用',async()=>{
 const index={version:1,list:[{key:'a'},{key:'b'}]}
 let calls=0
 const read=pageLoader(async()=>++calls)
 assert.deepEqual(await Promise.all([read(index,'a'),read(index,'a')]),[1,1])
 await read(index,'b')
 assert.equal(await read(index,'a'),1)
 assert.equal(await read({...index,version:2},'a'),3)
 assert.equal(await read({version:3,list:[]},'a'),undefined)
})
test('加载失败可以重试，淘汰最近最少使用的笔记',async()=>{
 let calls=0
 const read=pageLoader(async()=>{if(++calls===1)throw Error('offline');return calls},1)
 const index={version:1,list:[{key:'a'},{key:'b'}]}
 await assert.rejects(read(index,'a'))
 assert.equal(await read(index,'a'),2)
 await read(index,'b')
 assert.equal(await read(index,'a'),4)
})

import {catalog,sections,recentNotes} from './navigation.js'
test('总览、特殊字符、多级文件夹、根目录笔记及最近更新',()=>{
 const list=['root.md','a & b/#/c/n.md','a & b/#/d.md'].map((key,i)=>({key,recent:i}))
 const groups=catalog(list)
 assert.equal(resolveRoute({list},routeOf('/wiki')),undefined)
 assert.equal(groups.get('a & b').count,2)
 assert.equal(routeOf(groups.get('a & b/#').route).folder,'a & b/#')
 assert.equal(sections(groups.get(''))[0].children[0],list[0])
 assert.equal(sections(groups.get('a & b/#/c'))[0].children[0],list[1])
 assert.deepEqual(recentNotes(list,{limit:1}),[list[2]])
 assert.deepEqual(recentNotes(list,{enabled:false}),[])
 assert.equal(list[0].key,'root.md')
})

import {canonicalRoute} from './navigation.js'
test('分类和文章使用英文地址，兼容中文路径、查询参数和锚点',()=>{
 const key='系统/安装.md',route='/wiki/systems/install'
 const index={folders:{系统:'systems'},list:[{key,route}]}
 assert.equal(catalog(index.list,index.folders).get('系统').route,'/wiki/systems')
 for(const path of ['/wiki/systems','/wiki?folder=系统']){
  const r=canonicalRoute(new URL(path,location),index)
  assert.equal(r.folder,'系统')
  assert.equal(r.slug,'')
  assert.equal(r.href,location.origin+'/wiki/systems')
 }
 for(const path of ['/wiki/系统/安装?x=1#h','/?note=系统/安装.md&x=1#h']){
  const r=canonicalRoute(new URL(path,location),index)
  assert.equal(r.href,location.origin+route+'?x=1#h')
  assert.equal(resolveRoute(index,r),key)
 }
})

test('永久链接跟随手动 slug，关闭跳转时保留访问地址',()=>{
 const key='笔记.md',index={list:[{key,route:'/wiki/fixed'}],aliases:{'p/abc':key}}
 const url=()=>new URL('/wiki/p/abc?ref=1#here',location)
 assert.equal(canonicalRoute(url(),index).href,location.origin+'/wiki/fixed?ref=1#here')
 index.redirect=false
 const retained=canonicalRoute(url(),index)
 assert.equal(retained.href,url().href)
 assert.equal(resolveRoute(index,retained),key)
})

test('原始目录路径保留中文、空格、百分号与井号',()=>{
 const key='技术笔记/Linux 基础/C# 100%'
 const index={folders:{[key]:key},list:[{key:key+'/文章.md'}]}
 const href=catalog(index.list,index.folders).get(key).route
 const u=new URL(href,location)
 assert.equal(u.hash,'')
 assert.equal(decodeURIComponent(u.pathname),'/wiki/'+key)
 assert.equal(canonicalRoute(u,index).folder,key)
})

test('互链只显示一次，去除自链和不存在的目标，区分同名路径',()=>{
 const list=[{key:'a',links:['a','b','b','c','gone']},{key:'b',title:'硬件',links:['a']},{key:'c',title:'硬件'},{key:'d',links:['a']},{key:'e'}]
 assert.deepEqual(relatedNotes(list,'a').map(g=>[g.title,g.notes.map(n=>n.key)]),[
  ['互相引用',['b']],['引用本文',['d']],['本文引用',['c']]
 ])
 assert.deepEqual(relatedNotes(list,'e'),[])
})

import {highlightPattern} from './navigation.js'
test('大写 .MD 扩展名的旧查询参数同样命中别名，搜索高亮正则安全处理花括号与空串',()=>{
 const index={list:[{key:'新.MD',route:'/wiki/new'}],aliases:{旧:'新.MD'}}
 assert.equal(resolveRoute(index,routeOf('/?note=旧.MD')),'新.MD')
 assert.equal(highlightPattern('   '),null)
 for(const q of ['{','}','foo {bar} [baz]']){
  const re=highlightPattern(q)
  assert.ok(re instanceof RegExp)
  assert.ok('test {bar} [baz]'.split(re).length>=3)
 }
})
