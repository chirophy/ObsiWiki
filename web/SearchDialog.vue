<script setup>
import {ref,computed,nextTick,watch,h,onUnmounted} from 'vue'
import {Search,X} from '@lucide/vue'
import {highlightPattern} from './navigation.js'
const props=defineProps({url:Function})
const emit=defineEmits(['choose'])
const box=ref(),field=ref(),query=ref(''),hits=ref([]),selected=ref(0),status=ref('')
const pattern=computed(()=>highlightPattern(query.value))
// Build text nodes so Markdown and user input never become HTML.
const Highlight=({text})=>pattern.value?text.split(pattern.value).map((s,i)=>i%2?h('mark',s):s):text
let timer,request
function cancel(){
 clearTimeout(timer)
 request?.abort()
}
function search(){
 cancel()
 hits.value=[]
 selected.value=0
 const q=query.value.trim()
 status.value=q?'正在搜索…':'输入关键词，多个词用空格分隔'
 if(new TextEncoder().encode(q).length>500){status.value='关键词太长，请缩短后再试';return}
 if(!q||!box.value?.open)return
 const controller=request=new AbortController()
 const {signal}=controller
 timer=setTimeout(async()=>{
  try{
   const r=await fetch('/api/search?q='+encodeURIComponent(q),{signal})
   if(!r.ok)throw Error(r.status)
   const data=await r.json()
   if(signal.aborted)return
   hits.value=data
   status.value=data.length?'':'没有匹配的笔记'
   if(data.length)reveal()
  }catch{
   if(!signal.aborted)status.value='搜索失败，请检查连接后重试'
  }
 },150)
}
watch(query,search)
function reveal(){
 nextTick(()=>box.value.querySelector('.chosen')?.scrollIntoView({block:'nearest'}))
}
function keys(e){
 if(e.isComposing||!hits.value.length)return
 if(e.key==='Enter'){
  e.preventDefault()
  emit('choose',props.url(hits.value[selected.value].key))
 }else if(['ArrowUp','ArrowDown'].includes(e.key)){
  e.preventDefault()
  selected.value=(selected.value+(e.key==='ArrowDown'?1:-1)+hits.value.length)%hits.value.length
  reveal()
 }
}
function open(initial){
 if(typeof initial==='string')query.value=initial
 box.value.showModal()
 nextTick(()=>{
  if(typeof initial==='string')field.value.focus()
  else field.value.select()
 })
 search()
}
onUnmounted(cancel)
defineExpose({open,close:()=>box.value.close(),refresh:()=>{if(box.value.open)search()}})
</script>
<template>
<dialog ref="box" aria-label="搜索笔记" @close="cancel" @click.self="box.close()">
 <div class="bar"><Search/><input ref="field" v-model="query" aria-label="搜索标题、拼音、标签和正文" placeholder="搜索标题、拼音、标签（#tag）和正文" @keydown="keys"><button aria-label="关闭" @click="box.close()"><X/></button></div>
 <div class="hits">
  <p v-if="status" role="status">{{status}}</p>
  <a v-for="(d,i) in hits" :key="d.key" :href="url(d.key)" :class="{chosen:i===selected}" :aria-current="i===selected" @mouseenter="selected=i">
   <strong><Highlight :text="d.title"/></strong><small><Highlight :text="d.key"/></small><Highlight :text="d.snippet"/>
  </a>
 </div>
 <div class="hint" v-if="hits.length">↑ ↓ 选择　Enter 打开　Esc 关闭</div>
</dialog>
</template>
<style scoped>
.hits a.chosen{background:var(--tint);box-shadow:inset 3px 0 var(--accent)}
.hits small{display:block;margin:2px 0}
.hits :deep(mark){background:transparent;color:var(--accent);font-weight:600}
.hint{padding:8px 20px;border-top:1px solid var(--line);font-size:12px;color:var(--muted)}
input{min-width:0}
</style>
