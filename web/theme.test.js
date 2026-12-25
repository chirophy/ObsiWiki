import test from 'node:test'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import vm from 'node:vm'
import {parseTheme,resolveDark,nextTheme,themeLabel} from './theme.js'

test('读取存储的主题偏好，空值或未知值回退到跟随系统',()=>{
 assert.equal(parseTheme(undefined),'system')
 assert.equal(parseTheme(null),'system')
 assert.equal(parseTheme(''),'system')
 assert.equal(parseTheme('system'),'system')
 assert.equal(parseTheme('auto'),'system')
 assert.equal(parseTheme('light'),'light')
 assert.equal(parseTheme('dark'),'dark')
})

test('根据主题模式和系统配色解析是否深色',()=>{
 assert.equal(resolveDark('system',false),false)
 assert.equal(resolveDark('system',true),true)
 assert.equal(resolveDark('light',false),false)
 assert.equal(resolveDark('light',true),false)
 assert.equal(resolveDark('dark',false),true)
 assert.equal(resolveDark('dark',true),true)
})

test('切换顺序：优先反转当前系统外观，再切回手动，最后恢复跟随系统',()=>{
 // 系统浅色：跟随系统 -> 深色 -> 浅色 -> 跟随系统
 assert.equal(nextTheme('system',false),'dark')
 assert.equal(nextTheme('dark',false),'light')
 assert.equal(nextTheme('light',false),'system')
 // 系统深色：跟随系统 -> 浅色 -> 深色 -> 跟随系统
 assert.equal(nextTheme('system',true),'light')
 assert.equal(nextTheme('light',true),'dark')
 assert.equal(nextTheme('dark',true),'system')
})

test('按钮提示文案反映当前模式与下一次切换目标',()=>{
 assert.equal(themeLabel('system',false),'主题：跟随系统（点击切换为深色）')
 assert.equal(themeLabel('system',true),'主题：跟随系统（点击切换为浅色）')
 assert.equal(themeLabel('dark',false),'主题：深色（点击切换为浅色）')
 assert.equal(themeLabel('light',false),'主题：浅色（点击切换为跟随系统）')
})

test('首屏 theme-init.js 按存储值或系统配色决定是否添加 dark 类',()=>{
 const code=readFileSync(new URL('../public/theme-init.js',import.meta.url),'utf8')
 const run=(stored,systemDark,blockStorage=false)=>{
  const classes=new Set()
  const storage=blockStorage
   ?new Proxy({},{get(){throw new Error('denied')}})
   :(stored===undefined?{}:{theme:stored})
  const context={
   localStorage:storage,
   matchMedia:q=>({matches:q==='(prefers-color-scheme: dark)'&&systemDark}),
   document:{documentElement:{classList:{add:c=>classes.add(c)}}}
  }
  vm.runInNewContext(code,context)
  return classes.has('dark')
 }
 assert.equal(run(undefined,false),false)
 assert.equal(run(undefined,true),true)
 assert.equal(run('light',true),false)
 assert.equal(run('dark',false),true)
 assert.equal(run('invalid',true),true)
 assert.equal(run(undefined,true,true),true)
 assert.equal(run(undefined,false,true),false)
})
