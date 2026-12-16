import {defineConfig} from 'vite'
import vue from '@vitejs/plugin-vue'
import {pinyin} from 'pinyin-pro'
import {readFileSync} from 'node:fs'

// Emit the character table only for Go. No dictionary request in the browser.
function pinyinDictionary(){
 return {name:'pinyin-dictionary',apply:'build',generateBundle(){
  const groups=new Map()
  for(let i=0x3400;i<=0x9fff;i++){
   const ch=String.fromCodePoint(i)
   const py=pinyin(ch,{toneType:'none',v:true})
   if(/^[a-z]+$/.test(py))groups.set(py,(groups.get(py)||'')+ch)
  }
  if(groups.size<300)throw Error('Incomplete pinyin table')
  this.emitFile({type:'asset',fileName:'pinyin.txt',source:[...groups].map(([py,chars])=>py+' '+chars).join('\n')})
  this.emitFile({type:'asset',fileName:'assets/pinyin-license.txt',source:readFileSync('node_modules/pinyin-pro/LICENSE')})
 }}
}
export default defineConfig({plugins:[vue(),pinyinDictionary()],server:{proxy:{'/api':'http://127.0.0.1:8138','/asset':'http://127.0.0.1:8138'}}})
