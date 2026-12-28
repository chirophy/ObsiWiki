import test from 'node:test'
import assert from 'node:assert/strict'
import {renderNote,extractSection} from './render.js'
test('二级标题不生成横线，单独的 Markdown 分隔线保留一次',async()=>{
 const x={list:[{key:'a.md'}],images:[]}
 const {html}=await renderNote(x,'a.md',()=>'## 第一节\n\n正文\n\n---\n\n## 第二节\n\n### 子节')
 assert.equal((html.match(/<hr\b/g)||[]).length,1)
 assert.match(html,/^<h2 /)
 assert.match(html,/<hr>\s*<h2 /)
})
test('Notion 提示、中文加粗、空链接、任务框和外链图片',async()=>{
 const note='## 欢迎**🎉**\n\n<aside> 💡\n**注：**内容\n</aside>\n\n[](https://example.org)\n\n- [x] 已完成\n\n![图片](https://example.org/a.png)\n\n~~~html\n<aside>example</aside>\n~~~'
 const p=await renderNote({list:[{key:'a.md'}],images:[]},'a.md',()=>note)
 assert.equal(p.toc[0].title,'欢迎🎉')
 assert.match(p.html,/class="notion-aside"/)
 assert.match(p.html,/<strong>注：<\/strong>/)
 assert.match(p.html,/>https:\/\/example.org<\/a>/)
 assert.match(p.html,/disabled checked/)
 assert.match(p.html,/class="remote-image"/)
 assert.doesNotMatch(p.html,/<img /)
 assert.match(p.html,/&lt;/)
})
test('可信图床白名单域名直接渲染 HTTPS 图片，未授权和 HTTP 仍保持隔离',async()=>{
 const note='![自有图床](https://4b5aa40.webp.li/a.png)\n\n![子域匹配](https://cdn.example.net/b.png)\n\n![未授权](https://evil.com/c.png)\n\n![HTTP](http://4b5aa40.webp.li/d.png)'
 const p=await renderNote({list:[{key:'a.md'}],images:[],trusted_image_hosts:['4b5aa40.webp.li','*.example.net']},'a.md',()=>note)
 assert.match(p.html,/<img loading="lazy" referrerpolicy="no-referrer" alt="自有图床" src="https:\/\/4b5aa40\.webp\.li\/a\.png">/)
 assert.match(p.html,/<img loading="lazy" referrerpolicy="no-referrer" alt="子域匹配" src="https:\/\/cdn\.example\.net\/b\.png">/)
 assert.match(p.html,/class="remote-image" data-src="https:\/\/evil\.com\/c\.png"/)
 assert.match(p.html,/<a rel="noopener noreferrer" target="_blank" href="http:\/\/4b5aa40\.webp\.li\/d\.png">HTTP<\/a>/)
})
test('内部短链和相对路径均使用自定义路由',async()=>{
 const p=await renderNote({list:[{key:'a.md'},{key:'b.md',route:'/wiki/docs/b'}],images:[]},'a.md',()=>'[[b]] [文档](b.md)')
 assert.equal(p.html.split('href="/wiki/docs/b"').length,3)
})
const notes={'首页.md':'[[目录/笔记|链接]] ![[图片.png|180]]\n\n![[笔记]]\n\n<script>1</script>','目录/笔记.md':'## 示例\n\n> [!TIP] 提示\n> 内容\n\n$x^2$\n\n![[首页]]'}
const index={list:Object.keys(notes).map(key=>({key})),images:['图片.png']}
test('链接、嵌入、图片、公式、HTML 转义、循环保护',async()=>{
 const page=await renderNote(index,'首页.md',k=>notes[k])
 for(const x of ['/wiki?note=','链接','width="180"','embed','callout','katex','&lt;script&gt;'])assert.ok(page.html.includes(x),x)
})
test('重名链接不自动猜测',async()=>{
 const data={list:[...index.list,{key:'其他/笔记.md'}],images:[]}
 assert.match((await renderNote(data,'首页.md',()=> '[[笔记]]')).html,/missing/)
})

test('表情短码兼容旧别名并保留代码、链接、标点和未知名称',async()=>{
 const src='|:smile: `:smile:`|:bowtie:|:u5272:|\n|---|---|---|\n|:shipit:|:person_frowning:|:not_a_real_emoji:|\n\n~~~\n:smile:\n~~~\n\n:) [链接](https://example.org/:smile:)'
 const {html}=await renderNote({list:[{key:'a.md'}],images:[]},'a.md',()=>src)
 assert.equal(html.match(/class="emoji"/g).length,5)
 for(const part of ['😄','/assets/emoji-v1/bowtie.png','🈹','/assets/emoji-v1/shipit.png','🙍','<code>:smile:</code>','<pre><code>:smile:',':not_a_real_emoji:',':)','href="https://example.org/:smile:"'])assert.ok(html.includes(part),part)
})

test('GitHub 图片表情仅使用打包的本地图标',async()=>{
 const names='bowtie neckbeard feelsgood finnadie goberserk godmode hurtrealbad rage1 rage2 rage3 rage4 suspect trollface octocat shipit'.split(' ')
 const {html}=await renderNote({list:[{key:'a.md'}],images:[]},'a.md',()=>names.map(n=>':'+n+':').join(' '))
 const {readFileSync}=await import('node:fs')
 for(const name of names){
  const path='/assets/emoji-v1/'+name+'.png'
  assert.ok(html.includes('src="'+path+'" alt=":'+name+':"'))
  assert.equal(readFileSync(new URL('../public'+path,import.meta.url)).toString('ascii',1,4),'PNG')
 }
})

test('表格独立滚动，保留 Markdown 列对齐和表格后的正文',async()=>{
 const src='|设备|位置|数量|\n|:---|:---:|---:|\n|NAS|书房|2|\n\n正文'
 const {html}=await renderNote({list:[{key:'a.md'}],images:[]},'a.md',()=>src)
 assert.match(html,/class="table-scroll"[^>]*><table>/)
 assert.match(html,/<th style="text-align:center">位置<\/th>/)
 assert.match(html,/<td style="text-align:right">2<\/td>/)
 assert.match(html,/<\/table><\/div>\s*<p>正文<\/p>/)
})

test('本地图片支持库内路径、相对路径和唯一文件名',async()=>{
 const img='附件/设备 图.png'
 const key='目录/示例.md'
 const p=await renderNote({list:[{key}],images:[img]},key,()=>'![[附件/设备 图.png|320]]\n\n![示例](../附件/设备%20图.png)\n\n![[设备 图.png]]')
 assert.equal(p.html.split('/asset?file='+encodeURIComponent(img)).length,4)
 assert.match(p.html,/width="320"/)
})

test('拦截畸形外链图片协议、拒绝不安全协议并为外链添加 noreferrer',async()=>{
 const src=[
  '![a](https:evil.com/track.png)',
  '![b](https:/evil.com/track.png)',
  '![c](http:evil.com/track.png)',
  '![d](file:///etc/passwd)',
  '![e](data:image/svg+xml;base64,PHN2Zy8+)',
  '![f](data:image/png;base64,iVBORw0KGgo=)',
  '![g](https://user:pass@evil.com/a.png)',
  '![h](ftp://evil.com/a.png)',
  '[外链](https://example.org/path)'
 ].join('\n\n')
 const {html}=await renderNote({list:[{key:'a.md'}],images:[]},'a.md',()=>src)
 assert.doesNotMatch(html,/<img[^>]+evil\.com/)
 assert.doesNotMatch(html,/<img[^>]+svg\+xml/)
 assert.doesNotMatch(html,/<img[^>]+file:/)
 assert.equal((html.match(/class="remote-image"[^>]+data-src="https:\/\/evil\.com\/track\.png"/g)||[]).length,2)
 assert.match(html,/<a rel="noopener noreferrer" target="_blank" href="http:\/\/evil\.com\/track\.png">c<\/a>/)
 assert.equal((html.match(/图片地址不可用/g)||[]).length,2)
 assert.match(html,/<img src="data:image\/png;base64,iVBORw0KGgo=" alt="f">/)
 assert.match(html,/<a href="https:\/\/example\.org\/path" rel="noopener noreferrer">外链<\/a>/)
})

test('代码块内的嵌入示例不消耗预加载预算，引用块内的 aside 不重复套嵌，相对路径边界对齐后端',async()=>{
 const list=[{key:'a.md'},{key:'real.md'},{key:'b.md'}]
 for(let i=1;i<=17;i++)list.push({key:'n'+i+'.md'})
 const body='```\n'+Array.from({length:17},(_,i)=>'![[n'+(i+1)+']]').join('\n')+'\n```\n\n![[real]]\n\n> <aside>\n> hello\n> </aside>\n\n[带参数](b.md?x=1)\n\n[越界](../b.md)'
 const fetched=[]
 const {html}=await renderNote({list,images:[]},'a.md',async k=>{
  fetched.push(k)
  return k==='a.md'?body:'BODY_'+k
 })
 assert.deepEqual(fetched,['a.md','real.md'])
 assert.match(html,/class="embed"[\s\S]*BODY_real\.md/)
 assert.equal((html.match(/<blockquote>/g)||[]).length,1)
 assert.match(html,/href="\/wiki\?note=b\.md">带参数<\/a>/)
 assert.match(html,/href="#missing">越界<\/a>/)
})

test('语义 Callout、可折叠 Callout、小节嵌入与代码块语言标签',async()=>{
 const docs={
  '主文.md':[
   '> [!warning]- 注意事项',
   '> 折叠内容',
   '',
   '> [!info]+ 默认展开',
   '> 展开内容',
   '',
   '> [!danger] 危险提示',
   '> 红色提示',
   '',
   '![[来源#第二章]]',
   '',
   '```yaml',
   'port: 8138',
   '```'
  ].join('\n'),
  '来源.md':[
   '## 第一章',
   '不要出现的内容',
   '',
   '## 第二章',
   '嵌入正文与公式 $a+b$',
   '```sh',
   '# 代码块里的井号不应截断小节',
   'echo ok',
   '```',
   '### 子节保留',
   '子节正文',
   '',
   '## 第三章',
   '第三章不应出现'
  ].join('\n')
 }
 const list=Object.keys(docs).map(key=>({key}))
 const {html}=await renderNote({list,images:[]},'主文.md',k=>docs[k])
 assert.match(html,/<details class="callout callout-warning">\s*<summary class="callout-title">注意事项<\/summary>/)
 assert.match(html,/<details class="callout callout-info" open="">\s*<summary class="callout-title">默认展开<\/summary>/)
 assert.match(html,/<blockquote class="callout callout-danger">\s*<div class="callout-title">危险提示<\/div>/)
 assert.match(html,/class="embed"[\s\S]*嵌入正文与公式[\s\S]*katex[\s\S]*子节正文/)
 assert.doesNotMatch(html,/不要出现的内容/)
 assert.doesNotMatch(html,/第三章不应出现/)
 assert.match(html,/<pre data-lang="yaml"><code class="language-yaml">/)
})

test('链接仅放行白名单协议，拦截非标准协议、畸形外链与锚点图片，且标题提取无回溯隐患',async()=>{
 const src=[
  '[合法HTTPS](https://example.org/a)',
  '[协议相对](//example.org/b)',
  '[邮箱](mailto:test@example.org)',
  '[电话](tel:+8610086)',
  '[锚点](#section)',
  '[站内](/wiki/demo)',
  '[SMB](smb://attacker.invalid/share)',
  '[MSDT](ms-msdt:id)',
  '[Data链接](data:image/png;base64,iVBORw0KGgo=)',
  '[畸形HTTPS](https:evil.com/path)',
  '[单斜杠HTTPS](https:/evil.com/path)',
  '![锚点图](#anchor)'
 ].join('\n\n')
 const {html}=await renderNote({list:[{key:'a.md'}],images:[]},'a.md',()=>src)
 assert.match(html,/<a href="https:\/\/example\.org\/a" rel="noopener noreferrer">合法HTTPS<\/a>/)
 assert.match(html,/<a href="\/\/example\.org\/b" rel="noopener noreferrer">协议相对<\/a>/)
 assert.match(html,/<a href="mailto:test@example\.org">邮箱<\/a>/)
 assert.match(html,/<a href="tel:\+8610086">电话<\/a>/)
 assert.match(html,/<a href="#section">锚点<\/a>/)
 assert.match(html,/<a href="\/wiki\/demo">站内<\/a>/)
 for(const label of ['SMB','MSDT','Data链接','畸形HTTPS','单斜杠HTTPS']){
  assert.match(html,new RegExp('<a href="#missing">'+label+'<\\/a>'))
 }
 assert.doesNotMatch(html,/smb:|ms-msdt:|href="data:|https:evil\.com|https:\/evil\.com|<img[^>]+src="#anchor"/)
 assert.match(html,/图片地址不可用/)

 assert.equal(extractSection('## C#\n正文\n## Next ##\n下节','C#'),'## C#\n正文')
 assert.equal(extractSection('## Next ##\n下节','Next'),'## Next ##\n下节')
 const longHeading='## title'+' '.repeat(40000)+'x\nbody'
 const t0=performance.now()
 assert.equal(extractSection(longHeading,'nope'),null)
 assert.ok(performance.now()-t0<200,'extractSection took too long')
})
