import MarkdownIt from 'markdown-it'
import {bare as emoji} from 'markdown-it-emoji'
import emojiNames from 'markdown-it-emoji/lib/data/full.mjs'

import hljs from 'highlight.js/lib/common'
import math from '@vscode/markdown-it-katex'

const md = new MarkdownIt({html:false,linkify:true,highlight:(code,lang)=>
  hljs.getLanguage(lang) ? hljs.highlight(code,{language:lang}).value : ''})
md.use(math.default || math,{throwOnError:false,trust:false})
// Keep native table layout. Only the wrapper scrolls when columns need more room.
md.renderer.rules.table_open=()=>'<div class="table-scroll" tabindex="0" role="region" aria-label="表格"><table>\n'
md.renderer.rules.table_close=()=>'</table></div>\n'
// Older Unicode aliases and GitHub image-only reactions.
const legacyEmoji={
  person_with_pouting_face:'🙎',person_frowning:'🙍',person_with_blond_hair:'👱',
  u5272:'🈹',u5408:'🈴',u55b6:'🈺',u6307:'🈯',u6708:'🈷️',u6709:'🈶',
  u7121:'🈚',u7533:'🈸',u7a7a:'🈳',u7981:'🈲',black_square:'⬛',white_square:'⬜',
  squirrel:'🐿️'
}
const customEmoji=Object.fromEntries([
  'bowtie','neckbeard','feelsgood','finnadie','goberserk','godmode','hurtrealbad',
  'rage1','rage2','rage3','rage4','suspect','trollface','octocat','shipit'
].map(name=>[name,':'+name+':']))
// Shortcodes only, so punctuation like :) in technical prose stays literal.
md.use(emoji,{defs:{...emojiNames,...legacyEmoji,...customEmoji}})
md.renderer.rules.emoji=(tokens,i)=>{
  const {markup,content}=tokens[i]
  if(Object.hasOwn(customEmoji,markup)){
    return '<img class="emoji" src="/assets/emoji-v1/'+markup+'.png" alt="'+content+'" title="'+content+'">'
  }
  return '<span class="emoji" title=":'+esc(markup)+':">'+esc(content)+'</span>'
}
md.linkify.set({fuzzyLink:false,fuzzyEmail:false})
// Let Chinese text touch a bold span that starts or ends with punctuation.
// Only change this inline parser state, leaving code spans and escapes intact.
md.inline.ruler.before('emphasis','han_strong',state=>{
  if(!state.hanDelimiters&&state.src.startsWith('**',state.pos)){
    const scan=state.scanDelims.bind(state)
    state.hanDelimiters=true
    state.scanDelims=(pos,split)=>{
      const result=scan(pos,split)
      if(result.length===2&&state.src[pos]==='*'){
        const before=state.src[pos-1]||'',after=state.src[pos+2]||''
        if(/\p{Script=Han}/u.test(before)&&/\S/.test(after))result.can_open=true
        if(/\p{Script=Han}/u.test(after)&&/\S/.test(before))result.can_close=true
      }
      return result
    }
  }
  return false
})
const esc=md.utils.escapeHtml
const norm=s=>s.normalize('NFC').toLowerCase()
const decode=s=>{try{return decodeURIComponent(s)}catch{return s}}
const anchor=s=>encodeURIComponent(s.trim().replace(/\s+/g,'-'))
const link=(env,key,h='')=>(env.notes.get(key)?.route||'/wiki?note='+encodeURIComponent(key))+(h?'#'+anchor(h):'')
const picture=/\.(jpg|jpeg|png|gif|webp|avif)$/i

// Parse only a balanced Notion callout. Markdown inside the block stays Markdown.
md.block.ruler.before('paragraph','notion_aside',(state,start,end,silent)=>{
 const line=i=>state.src.slice(state.bMarks[i]+state.tShift[i],state.eMarks[i]).trimEnd()
 if(!line(start).startsWith('<aside>'))return false
 let stop=start
 while(stop<end&&!line(stop).endsWith('</aside>'))stop++
 if(stop===end)return false
 if(silent)return true
 const lines=[]
 for(let i=start;i<=stop;i++)lines.push(line(i))
 const content=lines.join('\n').slice(7,-8).trim()
 state.push('notion_open','div',1).attrSet('class','notion-aside')
 const inner=[]
 md.block.parse(content,state.md,state.env,inner)
 for(const item of inner){item.level+=state.level;state.tokens.push(item)}
 state.push('notion_close','div',-1)
 state.line=stop+1
 return true
},{alt:['paragraph']})

function textOf(children){
 return (children||[]).map(t=>t.type==='wiki'?t.meta.value.split('|').pop():t.content).join('')
}
md.core.ruler.after('inline','imported_notes',state=>{
 const blocks=state.tokens
 for(let i=0;i<blocks.length;i++){
  const t=blocks[i]
  if(t.type!=='inline')continue
  const c=t.children
  if(blocks[i-2]?.type==='list_item_open'&&c[0]?.type==='text'&&/^\[[ xX]\]\s/.test(c[0].content)){
   const check=new state.Token('check','input',0)
   check.meta=c[0].content[1]!==' '
   c[0].content=c[0].content.slice(4)
   c.unshift(check)
   blocks[i-2].attrSet('class','task')
  }
  for(let j=0;j<c.length;j++){
   if(c[j].type!=='link_open'||c[j+1]?.type!=='link_close')continue
   const href=c[j].attrGet('href')||''
   if(c[j+2]?.type==='link_open'&&c[j+2].attrGet('href')===href){
    c.splice(j,2);j--;continue
   }
   const text=new state.Token('text','',0)
   text.content=decode(href.split('?')[0])||'打开链接'
   c.splice(j+1,0,text)
  }
 }
})
md.renderer.rules.check=(ts,i)=>'<input type="checkbox" disabled'+(ts[i].meta?' checked':'')+'> '

md.inline.ruler.before('link','wiki',(state,silent)=>{
  const m=/^(!?)\[\[([^\]\n]+)\]\]/.exec(state.src.slice(state.pos))
  if(!m)return false
  if(!silent){
    const t=state.push('wiki','',0)
    t.meta={embed:!!m[1],value:m[2]}
  }
  state.pos+=m[0].length
  return true
})
md.renderer.rules.wiki=(ts,i,o,env)=>{
  const {embed,value}=ts[i].meta
  const [raw,label]=value.split('|')
  const [name,heading]=raw.split('#')
  const key=env.find(name,env.key)
  const display=esc(label||name.split('/').pop()||heading||'引用')
  if(!key)return '<span class="missing">'+display+'</span>'
  if(picture.test(key)&&embed){
    const width=/^\d{1,4}$/.test(label)?' width="'+label+'"':''
    return '<img loading="lazy" alt="'+esc(name)+'" src="/asset?file='+encodeURIComponent(key)+'"'+width+'>'
  }
  if(!env.notes.has(key))return display
  env.refs.add(key)
  const a='<a href="'+esc(link(env,key,heading))+'">'+display+'</a>'
  if(embed&&env.notes.get(key).body!=null&&!heading&&env.depth<2&&!env.chain.includes(key)&&env.budget.left-->0)
    return '<section class="embed">'+a+env.render(key,env.chain,env.budget).html+'</section>'
  return a
}
const safeDataImage=/^data:image\/(?:png|jpe?g|gif|webp|avif);base64,[a-z0-9+/=\s]+$/i
for(const type of ['image','link_open']){
  const original=md.renderer.rules[type]
  md.renderer.rules[type]=(ts,i,o,env,self)=>{
    const t=ts[i], attr=type==='image'?'src':'href', url=t.attrGet(attr)||''
    if(type==='image'&&/^(?:[a-z][a-z0-9+.-]*:|\/\/)/i.test(url)){
      if(/^data:/i.test(url)){
        if(!safeDataImage.test(url))return '图片地址不可用'
        return original?original(ts,i,o,env,self):self.renderToken(ts,i,o)
      }
      try{
        const u=url.startsWith('//')?new URL(url,'https://localhost'):new URL(url)
        if((u.protocol!=='https:'&&u.protocol!=='http:')||u.username||u.password||!u.hostname)return '图片地址不可用'
        const name=esc(textOf(t.children)||'外链图片')
        const href=esc(u.href)
        if(u.protocol==='https:')return '<button type="button" class="remote-image" data-src="'+href+'" data-alt="'+name+'">加载图片 · '+esc(u.hostname)+'</button>'
        return '<a rel="noopener noreferrer" target="_blank" href="'+href+'">'+name+'</a>'
      }catch{return '图片地址不可用'}
    }
    if(type==='link_open'&&/^\/wiki(?:[/?#]|$)/.test(url))return self.renderToken(ts,i,o)
    if(type==='link_open'&&/^(?:https?:)?\/\//i.test(url)){
      if(!t.attrGet('rel'))t.attrSet('rel','noopener noreferrer')
      return original?original(ts,i,o,env,self):self.renderToken(ts,i,o)
    }
    if(!/^(?:[a-z][a-z0-9+.-]*:|\/\/|#)/i.test(url)){
      const [pathPart,h]=url.split('#')
      const name=pathPart.split('?')[0]
      const k=env.find(decode(name),env.key)
      if(k&&env.notes.has(k)&&type==='link_open'){env.refs.add(k);t.attrSet(attr,link(env,k,decode(h||'')))}
      else if(k&&picture.test(k))t.attrSet(attr,'/asset?file='+encodeURIComponent(k))
      else t.attrSet(attr,'#missing')
    }
    return original?original(ts,i,o,env,self):self.renderToken(ts,i,o)
  }
}
md.renderer.rules.heading_open=(ts,i,o,env,self)=>{
  const title=textOf(ts[i+1].children).trim()||ts[i+1].content
  const id=anchor(title)+''
  const n=env.ids.get(id)||0
  env.ids.set(id,n+1)
  const unique=decode(id)+(n?'-'+n:'')
  if(!env.depth){
    ts[i].attrSet('id',unique)
    env.toc.push({id:unique,title,level:Number(ts[i].tag.slice(1))})
  }
  return self.renderToken(ts,i,o)
}
md.renderer.rules.blockquote_open=(ts,i,o,env,self)=>{
  const t=ts[i+2]
  const match=t?.children?.[0]?.content.match(/^\[!([\w-]+)\][+-]?\s*(.*)$/)
  if(!match)return self.renderToken(ts,i,o)
  t.children[0].content=''
  return '<blockquote class="callout"><strong>'+esc(match[2]||match[1])+'</strong>'
}
export async function renderNote(index,key,read){
  const notes=new Map(index.list.map(d=>[d.key,{...d}]))
  const assets=new Set(index.images),lookup=new Map(),pages=new Map()
  for(const k of [...notes.keys(),...assets]){
    const parts=norm(k).split('/')
    while(parts.length){
      const suffix=parts.join('/')
      lookup.set(suffix,lookup.has(suffix)?null:k)
      parts.shift()
    }
  }
  const path={posix:{
    dirname:k=>k.split('/').slice(0,-1).join('/'),
    join:(dir,k)=>{
      const out=[]
      for(const part of (dir+'/'+k).split('/')){
        if(part==='..'){if(!out.length)return null;out.pop()}
        else if(part&&part!=='.')out.push(part)
      }
      return out.join('/')
    }
  }}
  function find(name,from){
    if(!name)return from
    let k=name.trim().replace(/^\/+/,'')
    if(!picture.test(k)&&!k.toLowerCase().endsWith('.md'))k+='.md'
    const rel=path.posix.join(path.posix.dirname(from),k)
    return (!name.startsWith('/')&&rel&&(notes.has(rel)||assets.has(rel))?rel:null)||
      (notes.has(k)||assets.has(k)?k:lookup.get(norm(k)))
  }
  function render(key,parents=[],budget={left:16}){
    if(!parents.length&&pages.has(key))return pages.get(key)
    const doc=notes.get(key)
    if(!doc)return
    const env={depth:parents.length,chain:[...parents,key],budget,render,key,notes,find,toc:[],ids:new Map(),refs:new Set()}
    const html=md.render(doc.body,env)
    const page={html,toc:env.toc,refs:[...env.refs]}
    if(!parents.length)pages.set(key,page)
    return page
  }

  function extractEmbeds(body){
    const targets=[]
    for(const token of md.parse(body,{})){
      if(token.type!=='inline'||!token.children)continue
      for(const child of token.children){
        if(child.type!=='wiki'||!child.meta?.embed)continue
        const [raw]=child.meta.value.split('|')
        const [name,heading]=raw.split('#')
        if(name&&!heading)targets.push(name)
      }
    }
    return targets
  }
  let remaining=17
  async function fetchNote(k,depth){
    const doc=notes.get(k)
    if(!doc||doc.body!=null||remaining--<=0)return
    doc.body=await read(k)
    if(depth<2)for(const name of extractEmbeds(doc.body)){
      await fetchNote(find(name,k),depth+1)
    }
  }
  await fetchNote(key,0)
  return render(key)
}

