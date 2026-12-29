'use strict'
// 静态文案在首次渲染前登记。动态文案由组件显式更新，草稿、历史、设备名和文件名不进词典。
const languageKey='airsend.language'
let languageMode='system'
try{languageMode=localStorage.getItem(languageKey)||'system'}catch{}
if(!['zh','en','system'].includes(languageMode))languageMode='system'
const english=()=>languageMode==='system'?!/^zh\b/i.test(navigator.language):languageMode==='en'
const tr=value=>english()&&typeof value==='string'?translateEnglish(value):value
const uiBindings=new WeakMap()
const staticText=[]
function userText(el,value){
  uiBindings.get(el)?.delete('textContent')
  if(el.textContent!==value)el.textContent=value
}
function bindUI(el,source,field='textContent'){
  if(!uiBindings.has(el))uiBindings.set(el,new Map())
  uiBindings.get(el).set(field,source)
  const display=tr(source)
  if(field==='textContent'){
    if(el.textContent!==display)el.textContent=display
  }else if(el.getAttribute(field)!==display)el.setAttribute(field,display)
}
function applyLanguage(){
  const en=english()
  document.documentElement.lang=en?'en':'zh-CN'
  document.title=en?'AirSend':'轻送 · AirSend'
  for(const [node,source] of staticText){
    if(node.isConnected)node.nodeValue=tr(source)
  }
  for(const el of document.querySelectorAll('body *')){
    const values=uiBindings.get(el)
    if(values)for(const [field,source] of values)bindUI(el,source,field)
  }
  document.dispatchEvent(new Event('airsend-language'))
}
const walker=document.createTreeWalker(document.body,NodeFilter.SHOW_TEXT)
while(walker.nextNode()){
  const node=walker.currentNode
  if(/[\u3400-\u9fff]/.test(node.nodeValue))staticText.push([node,node.nodeValue])
}
for(const el of document.querySelectorAll('[aria-label],[placeholder],[title],[alt]')){
  for(const field of ['aria-label','placeholder','title','alt']){
    const source=el.getAttribute(field)
    if(source&&/[\u3400-\u9fff]/.test(source))bindUI(el,source,field)
  }
}
applyLanguage()
window.addEventListener('languagechange',()=>{if(languageMode==='system')applyLanguage()})
window.addEventListener('storage',e=>{
  if(e.key===languageKey||e.key===null){
    languageMode=['en','zh'].includes(e.newValue)?e.newValue:'system'
    applyLanguage()
  }
})
