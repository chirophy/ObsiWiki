import test from 'node:test'
import assert from 'node:assert/strict'
import {renderNote} from './render.js'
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
