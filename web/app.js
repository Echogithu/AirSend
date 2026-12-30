'use strict'
const $ = id => document.getElementById(id)
const desk = !!$('desk')
const show = (id, visible) => $(id).hidden = !visible
function buttonLabel(button,text){
  bindUI(button,text,'title')
  bindUI(button,text,'aria-label')
}
function label(id,text) {
  const el=$(id).querySelector('[data-label]')||$(id)
  if(['host','name','profileName','incomingName','address','fingerprint','pin','code','check'].includes(id)){
    userText(el,text)
  }else bindUI(el,text)
}
let noticeTimer,receiptAction=''
function note(text, bad=false, action='') {
  clearTimeout(noticeTimer)
  label('msg',text)
  $('msg').classList.toggle('bad',bad)
  receiptAction=text?action:''
  $('msg').classList.toggle('receipt',!!receiptAction)
  if(receiptAction)noticeTimer=setTimeout(()=>note(''),2800)
}
function clearReceipt(){
  if($('msg').classList.contains('receipt'))note('')
}
function state(text, ok=false) {
  label('state',text)
  $('state').classList.toggle('ok',ok)
}
async function call(action, data={}, file=null) {
  const headers = {'X-VoiceDrop':'1'}
  if (file) headers['X-Request-ID']=requestId()
  if(action==='copyImage'){
    headers['X-Photo-Name']=encodeURIComponent(data.name)
    headers['X-Preview-Bytes']=String(data.previewBytes)
  }
  if(action==='image'){
    headers['X-Window']=data.window
    headers['X-Lock']=data.lock
    if(data.sizes)headers['X-Image-Bytes']=data.sizes
    if(data.text){
      const text=new TextEncoder().encode(data.text)
      headers['X-Text-Bytes']=String(text.length)
      file=new Blob([text,file])
    }
  }
  const ac = new AbortController()
  const timer = setTimeout(()=>ac.abort(), action==='chooseFolder'?300000:file?92000:5100)
  try {
    const res = await fetch('/api/'+action,{method:'POST',headers,body:file||JSON.stringify(data),signal:ac.signal})
    if(action==='qr' && res.ok) return await res.blob()
    const out=await res.json()
    if(!res.ok)throw Object.assign(new Error(out.error),{status:res.status})
    return out
  } finally {clearTimeout(timer)}
}
const requestId=()=>Array.from(crypto.getRandomValues(new Uint32Array(4))).join('-')
let busy=false, online=false, polling=false, generation=0, qrCode='', lock='',  lastText=''
let unconfirmed=false, previousLock='', modeChanged=false
let fixed=false
let windowStamp='', previewReady=false, pasted=false
function remember(key,value){try{sessionStorage.setItem(key,value)}catch{}}
function uncertain(value){
  unconfirmed=value
  remember('unknown',value?'1':'')
  show('ack',value)
}
function acceptMode(){
  previousLock=lock
  remember('lock',lock)
  modeChanged=false
  show('acceptMode',false)
  controls()
}
const draft=$('draft')
function controls(){
  if(desk){
    for(const id of ['approve','deny','pause','inbox','exit'])$(id).disabled=busy
    $('revoke').disabled=busy||!authorized
    $('pause').disabled=busy||!listening
    return
  }
  $('codeBox').querySelector('button').disabled=busy||$('digits').value.length!==8
  $('digits').readOnly=busy
  for(const k of ['send','copy'])$(k).disabled=busy||!online||unconfirmed||(k==='send'&&modeChanged)||!draft.value.trim()
  for(const k of ['lock','upload'])$(k).disabled=busy||!online
  for(const k of ['image','file','cancel','undo'])$(k).disabled=busy
  $('upload').disabled=busy||!online||unconfirmed||preparing
  $('work').classList.toggle('processing',preparing)
  $('readyFile').setAttribute('aria-busy',String(preparing))
  $('earlier').disabled=busy||preparing||selected<=0
  $('later').disabled=busy||preparing||selected>=photos.length-1
  $('removePhoto').disabled=busy||preparing
  $('clearPhotos').disabled=busy
  $('zoom').disabled=busy||preparing||!previewReady
  $('queue').querySelectorAll('button').forEach(button=>button.disabled=busy)

  if(!windowStamp)$('send').disabled=true
  const withText=!!draft.value.trim()
  const pastePhotos=previewReady&&!pasted&&photos.length<=limits.paste
  const saveOnly=photos.length>0&&(!previewReady||photos.length>limits.paste)&&!preparing&&!withText
  const documents=photos.length>0&&!photos.every(picture)
  show('fileTarget',documents&&!withText)
  $('fileFolder').toggleAttribute('hidden',!documents||withText)
  show('current',!documents||withText)
  show('lock',!documents||withText)
  $('work').classList.toggle('documents',documents)
  bindUI(draft,documents?'文字可单独发送':'请输入','placeholder')
  const saveSlot=$(saveOnly?'saveFile':'fileMeta')
  if($('upload').parentNode!==saveSlot){
    saveSlot.append($('upload'))
    $('upload').className=saveOnly?'primary':'plain'
  }
  show('textActions',!pastePhotos&&!preparing&&!saveOnly)
  show('fileActions',pastePhotos)
  const singlePhoto=pastePhotos&&photos.length===1&&!withText
  show('copyImage',singlePhoto)
  $('copyImage').disabled=busy||!online||unconfirmed||!singlePhoto
  show('pasteBoth',withText)
  label('send',photos.length&&!pasted?'只贴文字':'直接粘贴')
  label('pasteImage',withText?'只贴图片':'粘贴图片')
  $('pasteImage').classList.toggle('primary',!withText)
  $('pasteBoth').disabled=$('pasteImage').disabled=busy||!online||unconfirmed||modeChanged||!pastePhotos||!windowStamp
  label('length',Array.from(draft.value).length+' 字')
  show('undo',!!lastText&&!draft.value)
  show('historyBtn',recentText.length>0&&!$('work').hidden)
  $('historyBtn').disabled=busy
}
function save(){
  clearReceipt()
  try{sessionStorage.setItem('draft',draft.value)}catch{note('浏览器无法暂存草稿，请勿刷新',true)}
  controls()
}
const appNames=new Map(Object.entries({weixin:'微信',wechat:'微信',msedge:'Microsoft Edge',chrome:'Chrome',notepad:'记事本',winword:'Word',code:'VS Code'}))
const appTitle=name=>appNames.get(name.toLowerCase())||name
let recentText=[]
function rememberText(text){
  recentText=[text,...recentText.filter(t=>t!==text)].slice(0,5)
  remember('recentText',JSON.stringify(recentText))
  lastText=text
}
function restoreText(text){
  if(draft.value&&draft.value!==text&&!confirm(tr('用这段文字替换当前草稿？')))return
  draft.value=text
  lastText=''
  save()
  draft.focus()
}
let guided=false
function dismissGuide(){
  guided=true
  show('firstSend',false)
  try{localStorage.setItem('firstSendDone','1')}catch{}
}
function pairing(pin=''){
  show('reconnect',false)
  show('pausedHint',false)
  show('lanWarning',location.protocol==='http:')
  online=false
  show('work',false);show('pair',true);show('codeBox',!pin)
  state(pin?'等待确认':'未配对')
  label('pairTitle',pin?'等待电脑确认':'输入配对码')
  show('phoneNetwork',!pin)
  label('hint',pin?'两边数字相同，就在电脑上点「允许配对」。':'打开电脑上的轻送，输入二维码下方的 8 位数字。')
  label('check',pin)
  controls()
}
let entryChanged=false,exited=false
async function refresh(){
  if(polling||busy||exited)return
  const g=generation
  polling=true
  try{
    const s=await call('status')
    if(g!==generation)return
    if(desk){await desktop(s);return}
    show('reconnect',false)
    if(s.pending){pairing(s.pending);return}
    if(!unconfirmed&&!$('pair').hidden)note('')
    show('pair',false);show('work',true)
    show('firstSend',!guided&&!s.paused)
    show('pausedHint',!!s.paused)
    online=!s.paused
    state(s.paused?'接收已暂停':'已连接',online)
    label('host',s.name||'')
    windowStamp=s.window||''
    lock=s.lock
    modeChanged=!!previousLock&&previousLock!==lock
    if(modeChanged)show('acceptMode',true)
    else acceptMode()
    const target=/^(lockapp|loginui)$/i.test(s.app)?'请先解锁电脑':s.target?'已锁定 · '+appTitle(s.target.Name)+(s.away?'（已切走）':''):s.app?'粘贴到 '+appTitle(s.app):'请先点电脑输入框'
    if((receiptAction==='send'||receiptAction==='image')&&$('current').textContent!==tr(target))clearReceipt()
    label('current',target)
    buttonLabel($('lock'),s.target?'解除锁定':'锁定窗口')
    $('lock').dataset.action=s.target?'follow':'lock'
    controls()
  }catch(e){
    if(g!==generation)return
    if(e.status===401&&!desk){if($('historyPanel').open)$('historyPanel').close();pairing();return}
    online=false;state('正在重连…');controls()
    if(!desk){
      show('pausedHint',false);show('reconnect',true)
      label('networkHint',navigator.onLine?'请确认电脑上的轻送已打开，两台设备连在同一网络。':'手机已离线，请连回电脑所在的 Wi-Fi。')
    }
  }finally{
    polling=false
    if(entryChanged){entryChanged=false;refresh()}
  }
}
async function act(action,data={},file=null){
  if(busy)return
  busy=true;generation++;controls()
  const trigger=action==='pair'?$('codeBox').querySelector('button'):
    action==='saveFiles'?$('upload'):action==='image'?$(data.text?'pasteBoth':'pasteImage'):
    action==='follow'?$('lock'):$(action)
  trigger.setAttribute('aria-busy','true')
  const transfer=['send','copy'].includes(action)||file
  let requested=false
  try{
    if(action==='image'||action==='copyImage'){
      if(data.text&&new TextEncoder().encode(data.text).length>limits.text){
        note('文字超过 128 KB，请缩短后再粘贴',true);return
      }
      note('正在准备图片…')
      file=action==='copyImage'?await packCopy(file,data):await packImages(data)
    }
    if(transfer) {remember('unknown','1');note(action==='image'?(data.text?'正在粘贴图文…':'正在粘贴图片…'):action==='copyImage'?'正在复制图片…':file?'正在发送文件…':'正在发送…')}
    requested=true
    const s=action==='saveFiles'?await saveOriginals():await call(action,data,file)
    if(action==='follow'||action==='lock'){lock=s.lock;acceptMode()}
    if(action==='pair'){pairing(s.pending);$('digits').value='';note('')}
    if(action==='exit'){
      exited=true
      clearInterval(poll)
      state('已退出')
      for(const id of ['qrBox','entry','request','lanNotice','verify'])show(id,false)
      document.querySelector('.grid').hidden=true
      $('settings').disabled=true
      bindUI(document.querySelector('.intro h1'),'已退出轻送')
      bindUI(document.querySelector('.intro p'),'下次使用时，双击程序即可。')
      label('connectTitle','已停止接收')
      label('address','')
      label('guide','可以关闭此页。')
      label('last','')
      note('')
      return
    }
    if(action==='send'||action==='copy'||(action==='image'&&data.text)){
      rememberText(data.text)
      if(draft.value===data.text){draft.value='';save()}
    }
    if(transfer)dismissGuide()
    if(action==='image'||action==='copyImage'){
      pasted=true
      attachmentActions()
    }else if(file)finishPhotos()
    if(s.copyFailed)note(s.msg,true)
    else if(action!=='pair')note(action==='copy'?'已复制到电脑，按 Ctrl + V 粘贴':action==='send'?'已请求粘贴，请查看电脑':s.msg||'',false,action)
  }catch(e){
    if(!requested){note(e.message?.includes('64 MB')?e.message:'无法转换图片，请改用发送原图',true);return}
    if(transfer&&(!e.status||e.status===502))uncertain(true)
    const prefix=e.prefix||''
    note(prefix+(e.status||action==='saveFiles'?e.message:(transfer?'结果未知，请先核对电脑。不会自动重发。':'连接中断，请检查电脑接收端')),true)
  }finally{
    if(transfer&&!unconfirmed)remember('unknown','')
    trigger.removeAttribute('aria-busy')
    if(!exited){busy=false;controls();refresh()}
  }
}
function sizeLabel(n){
  if(n<1024)return n+' B'
  if(n<1024*1024)return Math.ceil(n/1024)+' KB'
  return (n/1048576).toFixed(1)+' MB'
}
const poll=setInterval(()=>{if(!document.hidden)refresh()},desk?1100:1400)
function resumePage(){
  if(desk||busy)return refresh()
  // 唤醒时先复核接收端和窗口，不能用锁屏前的目标发送。
  online=false
  controls()
  if(polling){generation++;entryChanged=true}
  else refresh()
}
document.addEventListener('visibilitychange',()=>{if(!document.hidden)resumePage()})
window.addEventListener('online',refresh)
window.addEventListener('pageshow',e=>{if(e.persisted)resumePage()})
window.addEventListener('offline',()=>{
  if(!desk){
    if(!busy)generation++
    online=false
    show('pausedHint',false);show('reconnect',true)
    label('networkHint','手机已离线，请连回电脑所在的 Wi-Fi。')
    state('正在重连…')
    controls()
  }
})
if(desk){
  for(const id of ['fixed','direct'])$(id).onclick=()=>{
    fixed=id==='fixed'
    if(polling)entryChanged=true
    else refresh()
  }
  setupDesk()
  for(const cmd of ['approve','deny','pause','exit'])$(cmd).onclick=()=>{
    act(cmd,{code:$('pin').textContent,id:$('pin').dataset.request,temporary:!$('trusted').checked})
  }
  refresh()
}else{
  try{guided=localStorage.getItem('firstSendDone')==='1'}catch{}
  const standalone=navigator.standalone||matchMedia('(display-mode: standalone)').matches
  let bookmarked=false
  try{bookmarked=localStorage.getItem('bookmarkDismissed')==='1'}catch{}
  show('bookmark',!standalone&&!bookmarked)
  label('bookmarkTip',/iPhone|iPad|iPod/.test(navigator.userAgent)?
    '在 Safari 点分享，选择「添加到主屏幕」或「添加书签」。':
    '在手机浏览器菜单中选择「添加到主屏幕」或「收藏」。')
  $('dismissBookmark').onclick=()=>{
    show('bookmark',false)
    try{localStorage.setItem('bookmarkDismissed','1')}catch{}
  }
  $('skipGuide').onclick=dismissGuide
  $('info').onclick=()=>$('help').showModal()
  $('digits').oninput=()=>{
    $('digits').value=$('digits').value.replace(/\D/g,'').slice(0,8)
    controls()
  }
  try{draft.value=sessionStorage.getItem('draft')||''}catch{}
  try{previousLock=sessionStorage.getItem('lock')||'';uncertain(sessionStorage.getItem('unknown')==='1')}catch{}
  $('ack').onclick=()=>{uncertain(false);note('');controls()}
  $('acceptMode').onclick=acceptMode
  draft.oninput=save
  // Safari 的软键盘只缩小可视区域。保留输入框与操作行，允许向上滚动调整图片。
  function fitEditor(){
    const view=window.visualViewport
    if(!view||view.scale!==1)return
    $('work').classList.toggle('short',view.height<=530)
    if(document.activeElement!==draft||view.height>530)return
    const bounds=($('msg').textContent?$('msg'):document.querySelector('.compose')).getBoundingClientRect()
    const overflow=bounds.bottom-view.offsetTop-view.height
    const room=draft.getBoundingClientRect().top-view.offsetTop-8
    if(overflow>0&&room>0)window.scrollBy(0,Math.min(overflow,room))
  }
  window.visualViewport?.addEventListener('resize',fitEditor)
  draft.addEventListener('focus',()=>requestAnimationFrame(fitEditor))
  const resize=new ResizeObserver(fitEditor)
  resize.observe(document.querySelector('.compose'))
  resize.observe($('msg'))
  try{
    const items=JSON.parse(sessionStorage.getItem('recentText')||'[]')
    if(Array.isArray(items))recentText=items.filter(t=>typeof t==='string').slice(0,5)
    lastText=recentText[0]||''
  }catch{}
  $('undo').onclick=()=>restoreText(lastText)
  $('historyBtn').onclick=()=>{
    const list=$('recentText')
    list.replaceChildren()
    for(const text of recentText){
      const button=document.createElement('button')
      button.textContent=text
      button.onclick=()=>{$('historyPanel').close();restoreText(text)}
      list.append(button)
    }
    $('historyPanel').showModal()
  }
  $('forget').onclick=()=>{
    recentText=[];lastText='';remember('recentText','[]')
    $('recentText').replaceChildren()
    $('historyPanel').close();controls()
  }
  $('retryConnection').onclick=refresh
  draft.addEventListener('keydown',e=>{
    if(!e.isComposing&&e.key==='Enter'&&(e.ctrlKey||e.metaKey)&&!busy){
      e.preventDefault()
      const action=photos.length?'pasteBoth':'send'
      if($(action).getClientRects().length&&!$(action).disabled)$(action).click()
    }
  })
  $('lock').onclick=()=>act($('lock').dataset.action)
  for(const cmd of ['copy','send']){
    $(cmd).onpointerdown=e=>{if(document.activeElement===draft)e.preventDefault()}
    $(cmd).onclick=()=>act(cmd,{text:draft.value,id:requestId(),lock,window:windowStamp})
  }
  for(const id of ['image','file']){
    const picker=$(id==='file'?'files':'photos')
    $(id).onclick=()=>picker.click()
    picker.onchange=()=>{if(picker.files[0])selectFiles(picker.files,id==='file');picker.value=''}
  }
  setupClipboard()
  $('copyImage').onclick=()=>{
    if(photos.length===1&&!draft.value.trim()&&previewReady&&!pasted)act('copyImage',{},photos[0])
  }
  $('stopUpload').onclick=()=>activeUpload?.abort()
  $('viewer').onclose=()=>{URL.revokeObjectURL($('fullPhoto').src);$('fullPhoto').removeAttribute('src')}
  $('zoom').onclick=$('preview').onclick=zoom
  $('preview').tabIndex=0
  $('preview').setAttribute('role','button')
  $('preview').onkeydown=e=>{if(e.key==='Enter'||e.key===' '){e.preventDefault();zoom()}}
  $('upload').onclick=()=>{if(photos.length)act('saveFiles',{},photos[0])}
  $('earlier').onclick=()=>move(-1)
  $('later').onclick=()=>move(1)
  $('removePhoto').onclick=()=>{
    photos.splice(selected,1)
    selected=Math.max(0,Math.min(photos.length-1,selected))
    note('');renderPhotos()
  }
  for(const id of ['pasteImage','pasteBoth']){
    $(id).onpointerdown=e=>{if(document.activeElement===draft)e.preventDefault()}
    $(id).onclick=()=>{
      const text=id==='pasteBoth'?draft.value:''
      if(id==='pasteBoth'&&!text.trim())return
      if(photos.length&&photos.length<=limits.paste&&previewReady&&!pasted)act('image',{window:windowStamp,lock,text},photos[0])
    }
  }
  $('clearPhotos').onclick=$('cancel').onclick=()=>{finishPhotos();note('')}
  $('codeBox').onsubmit=e=>{e.preventDefault();act('pair',{code:$('digits').value})}
  function openEntry(){
    const code=location.hash.slice(1)
    if(code)history.replaceState(null,'','/')
    if(/^\d{8}$/.test(code)){
      call('status').then(()=>refresh()).catch(e=>e.status===401?act('pair',{code}):refresh())
    }else refresh()
  }
  // 已打开的配对页再次扫码时，浏览器可能仅更新 URL 片段。
  window.addEventListener('hashchange',openEntry)
  openEntry()
}
