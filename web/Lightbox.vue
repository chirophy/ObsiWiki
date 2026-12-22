<script setup>
import {ref,computed} from 'vue'
import {X,ZoomIn,ZoomOut,RotateCcw} from '@lucide/vue'
const box=ref(),photo=ref(),src=ref(''),alt=ref('')
const scale=ref(1),x=ref(0),y=ref(0)
const transform=computed(()=>'translate('+x.value+'px,'+y.value+'px) scale('+scale.value+')')
let drag
function reset(){scale.value=1;x.value=y.value=0;drag=null}
function open(img){
 reset()
 src.value=img.currentSrc||img.src
 alt.value=img.alt
 box.value.showModal()
}
function clamp(offset,size,view){
 const limit=Math.max(0,(size*scale.value-view)/2)
 return Math.min(limit,Math.max(-limit,offset))
}
function move(dx,dy){
 if(!photo.value||!box.value)return
 x.value=clamp(dx,photo.value.width,box.value.clientWidth)
 y.value=clamp(dy,photo.value.height,box.value.clientHeight)
}
function zoom(factor,event){
 const prev=scale.value
 scale.value=Math.max(1,Math.min(8,prev*factor))
 const ratio=scale.value/prev
 const dx=event?event.clientX-innerWidth/2:0,dy=event?event.clientY-innerHeight/2:0
 move(dx+(x.value-dx)*ratio,dy+(y.value-dy)*ratio)
}
function start(e){
 if(scale.value<=1||e.button!==0)return
 photo.value.setPointerCapture(e.pointerId)
 drag={id:e.pointerId,x:e.clientX-x.value,y:e.clientY-y.value}
}
function pan(e){if(drag?.id===e.pointerId)move(e.clientX-drag.x,e.clientY-drag.y)}
function onKey(e){
 if(e.key==='+'||e.key==='=')zoom(1.25)
 else if(e.key==='-')zoom(.8)
}
defineExpose({open,close:()=>box.value.close()})
</script>
<template>
<dialog class="viewer" ref="box" aria-label="图片预览" @click.self="box.close()" @close="src='';reset()"
 @wheel.prevent="zoom($event.deltaY<0?1.2:1/1.2,$event)" @keydown="onKey">
 <img v-if="src" ref="photo" :src="src" :alt="alt" referrerpolicy="no-referrer" draggable="false" :style="{transform,cursor:scale>1?'grab':'zoom-in'}"
  @dblclick="scale>1?reset():zoom(2,$event)" @pointerdown="start" @pointermove="pan" @lostpointercapture="drag=null">
 <div class="controls">
  <button aria-label="缩小" :disabled="scale<=1" @click="zoom(.8)"><ZoomOut/></button>
  <output>{{Math.round(scale*100)}}%</output>
  <button aria-label="放大" :disabled="scale>=8" @click="zoom(1.25)"><ZoomIn/></button>
  <button aria-label="复位" @click="reset"><RotateCcw/></button>
  <button aria-label="关闭预览" autofocus @click="box.close()"><X/></button>
 </div>
</dialog>
</template>
<style scoped>
.viewer{position:fixed;inset:0;width:100%;height:100%;max-width:none;max-height:none;margin:0;border:0;border-radius:0;overflow:hidden;background:transparent;overscroll-behavior:contain}
.viewer[open]{display:grid;place-items:center}
.viewer::backdrop{background:#101014ed}
.viewer img{max-width:96vw;max-height:calc(100dvh - 132px);touch-action:none;user-select:none}
.viewer img:active{cursor:grabbing!important}
.controls{position:absolute;bottom:max(16px,env(safe-area-inset-bottom));display:flex;align-items:center;gap:4px;background:var(--bg);padding:5px;border-radius:14px;box-shadow:0 4px 24px #0004}
.controls output{font:13px monospace;text-align:center;width:5ch}
.controls button{padding:11px}
.controls button:disabled{opacity:.45}
</style>
