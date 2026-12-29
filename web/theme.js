'use strict'
// 首次绘制前应用偏好，存储不可用时仍可切换。
;(() => {
  const key='airsend.theme'
  const root=document.documentElement
  const system=matchMedia('(prefers-color-scheme: dark)')
  const choices=[
    ['system','跟随系统','<circle cx="12" cy="12" r="9"/><path d="M12 3a9 9 0 0 0 0 18Z" fill="currentColor"/>'],
    ['light','浅色','<circle cx="12" cy="12" r="4.5"/><path d="M12 1.5v2m0 17v2M1.5 12h2m17 0h2M4.6 4.6 6 6m12 12 1.4 1.4M4.6 19.4 6 18M18 6l1.4-1.4"/>'],
    ['dark','深色','<path d="M21 14A9.4 9.4 0 0 1 10 3a9.2 9.2 0 1 0 11 11Z"/>']
  ]
  const svg=path=>'<svg viewBox="0 0 24 24" aria-hidden="true">'+path+'</svg>'
  let mode='system', trigger, menu, options
  try{mode=localStorage.getItem(key)||mode}catch{}
  function apply(){
    if(!choices.some(([id])=>id===mode))mode='system'
    root.dataset.theme=mode==='system'?(system.matches?'dark':'light'):mode
    document.querySelector('meta[name="theme-color"]').content=getComputedStyle(root).getPropertyValue('--bg').trim()
    if(!trigger)return
    const [,text,path]=choices.find(([id])=>id===mode)
    bindUI(trigger,'外观，当前'+text,'aria-label')
    trigger.innerHTML=svg(path)
    for(const item of options)item.setAttribute('aria-checked',String(item.value===mode))
  }
  apply()
  system.addEventListener('change',apply)
  window.addEventListener('storage',event=>{
    if(event.key===key||event.key===null){mode=event.newValue||'system';apply()}
  })
  document.addEventListener('DOMContentLoaded',()=>{
    trigger=document.getElementById('theme')
    menu=document.getElementById('themeMenu')
    options=makeMenu(trigger,menu,choices,()=>mode,value=>{
      mode=value
      apply()
      try{localStorage.setItem(key,mode)}catch{}
    })
    apply()
    const language=document.getElementById('language')
    const languages=makeMenu(language,document.getElementById('languageMenu'),[
      ['system','跟随系统'],['zh','简体中文'],['en','English']
    ],()=>languageMode,value=>{
      languageMode=value
      try{localStorage.setItem(languageKey,value)}catch{}
      applyLanguage()
    })
    function sync(){
      for(const item of languages)item.setAttribute('aria-checked',String(item.value===languageMode))
    }
    document.addEventListener('airsend-language',sync)
    sync()
  })
  function makeMenu(trigger,menu,choices,getMode,select){
    const check=svg('<path d="m5 12 4.5 4.5L19 7" stroke-width="2.3"/>')
    for(const [value,text,path] of choices){
      const item=document.createElement('button')
      item.type='button'
      item.tabIndex=-1
      item.value=value
      item.setAttribute('role','menuitemradio')
      item.innerHTML=(path?svg(path):'')+'<span></span>'+check
      bindUI(item.querySelector('span'),text)
      item.onclick=()=>{select(value);close(true)}
      menu.append(item)
    }
    const options=Array.from(menu.children)
    function close(restore){
      menu.hidden=true
      trigger.setAttribute('aria-expanded','false')
      if(restore)trigger.focus({preventScroll:true})
    }
    function open(index){
      menu.hidden=false
      trigger.setAttribute('aria-expanded','true')
      options[index].focus({preventScroll:true})
    }
    trigger.onclick=()=>menu.hidden?open(options.findIndex(x=>x.value===getMode())):close(true)
    trigger.onkeydown=e=>{
      if(e.key==='ArrowDown'||e.key==='ArrowUp'){
        e.preventDefault()
        open(e.key==='ArrowDown'?0:options.length-1)
      }
    }
    menu.onkeydown=e=>{
      const i=options.indexOf(document.activeElement),n=options.length
      const next={ArrowDown:(i+1)%n,ArrowUp:(i+n-1)%n,Home:0,End:n-1}[e.key]
      if(next!==undefined){e.preventDefault();options[next].focus()}
      if(e.key==='Tab')close(true)
    }
    document.addEventListener('keydown',e=>{
      if(!menu.hidden&&e.key==='Escape'){e.preventDefault();close(true)}
    })
    // 点菜单外只收起，避免误触粘贴、退出等操作。
    document.addEventListener('click',e=>{
      if(!menu.hidden&&!trigger.parentElement.contains(e.target)){
        e.stopPropagation()
        e.preventDefault()
        close(true)
      }
    },true)
    document.addEventListener('focusin',e=>{
      if(!menu.hidden&&!trigger.parentElement.contains(e.target)&&e.target.matches(':focus-visible'))close(false)
    })
    return options
  }
})()
