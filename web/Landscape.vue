<script setup>
import {ref,onMounted} from 'vue'
defineProps({dark:Boolean})
const day=ref(),night=ref()
function draw(canvas,moon){
 const ctx=canvas.getContext('2d')
 ctx.clearRect(0,0,1400,800)
 const ink='#171715'
 const mist=['#778ba9','#91a5bf','#b2c6df','#cbdcef','#edf4ff']
 if(moon){
  const glow=ctx.createRadialGradient(893,212,30,893,212,211)
  glow.addColorStop(0,'rgba(146,187,255,.18)')
  glow.addColorStop(1,'rgba(116,149,220,0)')
  ctx.fillStyle=glow;ctx.fillRect(0,0,1400,800)
  for(const [x,y,r] of [[335,318,4],[487,132,7],[555,229,3],[683,82,4],[1096,227,6],[1160,98,3],[1240,290,4],[414,249,3],[630,180,3],[1019,54,3],[759,300,3],[270,225,3],[1200,190,3],[1080,145,3],[523,310,4]]){
   ctx.fillStyle='#d6e7ff'
   ctx.beginPath()
   if(r>4){
    ctx.moveTo(x,y-2.6*r)
    for(const [a,b] of [[.4,-.45],[2,0],[.4,.45],[0,2.6],[-.4,.45],[-2,0],[-.4,-.45]])ctx.lineTo(x+a*r,y+b*r)
   }else ctx.arc(x,y,r,0,Math.PI*2)
   ctx.fill()
  }
 }
 let seed=153
 function rand(){seed=seed*16807%2147483647;return seed/2147483647}
 function ridge(points,x){
  const i=Math.floor(x*(points.length-1)),t=x*(points.length-1)-i
  return points[i]*(1-t)+points[i+1]*t
 }
 const peaks=[
 [570,548,480,420,375,398,332,263,332,355,396,348,318,372,405,470,530],
 [665,567,525,475,430,401,433,476,452,408,382,344,296,340,385,450,481],
 [700,660,580,559,518,462,413,350,303,356,430,480,492,535,532,561,620],
 [745,727,675,627,600,603,619,595,544,522,481,429,391,413,458,507,557],
 [770,763,742,719,700,651,637,607,565,545,562,607,649,667,706,719,735]]
 for(let i=0;i<195;i++){
  const x=18+i*7,u=i/195
  const layers=peaks.map((p,k)=>ridge(p,u)+Math.sin(i*.56+k)*6+Math.sin(i*.17+2*k)*9+rand()*10)
  for(let j=0;j<111;j++){
   const y=12+j*7
   let size=0,color=ink
   if(moon){
    if(Math.hypot(x-889,y-204)<143&&Math.hypot(x-950,y-153)>133){
     color='#fff4d8';size=3.28
    }
   }else if(Math.hypot(x-886,y-247)<170){color='#ff5b29';size=3.13}
   for(let k=0;k<5;k++)if(y>=layers[k]){
    color=moon?mist[k]:ink
    const d=y-layers[k],light=Math.sin(i*.19+j*.08+k)+.5*Math.sin(i*.47+j*.26)
    size=(.95+k*.53+light*.48+rand()*.6)*Math.max(.13,1-d/(k===4?330:225))
   }
   size*=Math.max(0,Math.min(1,(x-20)/285,(1370-x)/180,(758-y)/120))
   if(size>.25){ctx.fillStyle=color;ctx.beginPath();ctx.arc(x,y,size,0,7);ctx.fill()}
  }
 }
}
onMounted(()=>{draw(day.value,false);draw(night.value,true)})
</script>
<template>
 <div class="landscape" :class="{night:dark}" aria-hidden="true">
  <canvas width="1400" height="800" ref="day"></canvas>
  <canvas width="1400" height="800" ref="night"></canvas>
 </div>
</template>
<style scoped>
.landscape{aspect-ratio:7/4;pointer-events:none}
canvas{position:absolute;inset:0;width:100%;height:100%;transition:opacity .36s ease,transform .48s cubic-bezier(.2,.7,.2,1)}
canvas+canvas,.night canvas:first-child{opacity:0;transform:translateY(3%)}
.night canvas+canvas{opacity:1;transform:none}
</style>
