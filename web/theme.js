export function parseTheme(stored){
 return stored==='light'||stored==='dark'?stored:'system'
}

export function resolveDark(mode,systemDark){
 return mode==='dark'||(mode==='system'&&Boolean(systemDark))
}

export function nextTheme(mode,systemDark){
 const opposite=systemDark?'light':'dark'
 const same=systemDark?'dark':'light'
 if(mode==='system')return opposite
 if(mode===opposite)return same
 return 'system'
}

const NAMES={system:'跟随系统',light:'浅色',dark:'深色'}
export function themeLabel(mode,systemDark){
 return `主题：${NAMES[mode]}（点击切换为${NAMES[nextTheme(mode,systemDark)]}）`
}
