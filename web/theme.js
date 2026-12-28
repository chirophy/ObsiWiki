export function parseTheme(stored){
 return stored==='light'||stored==='dark'?stored:'system'
}

export function resolveDark(mode,systemDark){
 return mode==='dark'||(mode==='system'&&Boolean(systemDark))
}

export function nextTheme(mode){
 if(mode==='system')return 'light'
 if(mode==='light')return 'dark'
 return 'system'
}

const NAMES={system:'跟随系统',light:'浅色',dark:'深色'}
export function themeLabel(mode){
 const current=parseTheme(mode)
 return `主题：${NAMES[current]}（点击切换为${NAMES[nextTheme(current)]}）`
}
