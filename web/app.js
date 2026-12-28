'use strict'
const $ = id => document.getElementById(id)
const desk = !!$('desk')
const show = (id, visible) => $(id).hidden = !visible
function buttonLabel(button,text){
  if(button.title===text)return
  button.title=text
  button.setAttribute('aria-label',text)
}
function label(id,text) {
  const el=$(id).querySelector('[data-label]')||$(id)
  if(el.textContent!==text)el.textContent=text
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
let fixed=null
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
  const pastePhotos=previewReady&&!pasted&&photos.length<=10
  const saveOnly=photos.length>0&&(!previewReady||photos.length>10)&&!preparing&&!withText
  const saveSlot=$(saveOnly?'saveFile':'fileMeta')
  if($('upload').parentNode!==saveSlot){
    saveSlot.append($('upload'))
    $('upload').className=saveOnly?'primary':'plain'
  }
  show('textActions',!pastePhotos&&!preparing&&!saveOnly)
  show('fileActions',pastePhotos)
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
  if(draft.value&&draft.value!==text&&!confirm('用这段文字替换当前草稿？'))return
  draft.value=text
  lastText=''
  save()
  draft.focus()
}
let authorized=false
let receiptDeadline=null,deskTimer
function deskReceipt(s){
  const firstPoll=receiptDeadline===null
  const deadline=s.lastUntil||0
  const remaining=deadline-Date.now()
  if(deadline===receiptDeadline&&remaining>0)return
  clearTimeout(deskTimer)
  receiptDeadline=deadline
  if(firstPoll||remaining<=0||!s.last){
    label('last','')
    return
  }
  label('last',s.last)
  deskTimer=setTimeout(()=>label('last',''),remaining)
}
let adding=location.hash==='#pair', transferID='', deviceSnapshot='',recentSnapshot=''
function deskHome(s){
  const paired=s.count>0
  if(s.pending)adding=false
  const pairingView=!paired||adding||!s.valid||!s.devices.some(d=>d.CurrentMode)
  const active=document.activeElement
  show('myDevices',!pairingView)
  show('connect',pairingView)
  show('backDevices',paired&&s.valid&&s.devices.some(d=>d.CurrentMode))
  if(active===$('addDevice')&&pairingView)$('backDevices').focus()
  if(active===$('backDevices')&&!pairingView)$('addDevice').focus()
  show('fallback',s.valid)
  if(!pairingView||!s.valid)$('fallback').open=false
  show('tips',!paired&&!s.transfer)
  show('incoming',!!s.transfer)
  show('recent',paired&&!s.pending&&!s.transfer)
  const title=document.querySelector('.intro h1'),subtitle=document.querySelector('.intro p')
  title.textContent=!s.valid?'等待网络':s.pending?'确认新设备':s.transfer?'正在接收文件':paired&&!adding?'设备与收件':'从手机发到电脑'
  subtitle.textContent=!s.valid?'请连回家庭网络，轻送会自动重连。':s.pending?'请核对手机上的数字，只允许自己发起的连接。':s.transfer?'传输时请保持手机页面打开。':paired&&!adding?'在手机打开轻送，就能粘贴文字、图片或传文件。':'用手机打字、听写，也能传照片和文件。'
  if(s.pending){
    if($('pin').textContent!==s.pending)$('trusted').checked=true
    label('approveTitle',s.pendingName+' 上的数字相同吗？')
  }
  const devices=s.devices||[]
  const snapshot=JSON.stringify(devices)
  if(snapshot!==deviceSnapshot){
    deviceSnapshot=snapshot
    $('deviceList').replaceChildren()
    for(const device of devices){
      const button=document.createElement('button'),icon=document.createElement('span'),name=document.createElement('strong'),status=document.createElement('span')
      icon.className='phoneIcon'
      name.textContent=device.Name
      status.textContent=device.Online?'在线':device.CurrentMode?'未连接':'其他连接方式'
      status.className='status'+(device.Online?' ok':'')
      button.append(icon,name,status)
      button.onclick=()=>editDevice(device)
      $('deviceList').append(button)
    }
    label('deviceHelp',devices.some(d=>d.Online)?'点设备可改名或解除配对。':'在手机打开已收藏的页面，或点「添加设备」重新扫码。')
  }
  if(s.transfer){
    const t=s.transfer
    transferID=t.ID
    label('incomingName',t.Name)
    $('incomingBar').value=t.Done/t.Size
    label('incomingSize',sizeLabel(t.Done)+' / '+sizeLabel(t.Size)+' · '+Math.floor(100*t.Done/t.Size)+'%')
  }
  const next=JSON.stringify(s.recent)
  if(recentSnapshot!==next){
    recentSnapshot=next
    const list=$('receipts')
    list.replaceChildren()
    if(!s.recent?.length)list.textContent='本次还没有收到文件'
    for(const file of s.recent||[]){
      const row=document.createElement('div'),name=document.createElement('span'),size=document.createElement('span')
      name.textContent=file.Name
      name.title=file.Name
      size.textContent=sizeLabel(file.Size)
      row.className='row'
      row.append(name,size)
      list.append(row)
    }
  }
  return pairingView
}
let editing='',loginStatus=''
function editDevice(device){
  editing=device.ID
  label('deviceMessage','')
  $('deviceName').value=device.Name
  label('expires','授权到 '+new Date(device.Expires*1000).toLocaleString())
  $('devicePanel').showModal()
}
async function adminCommand(cmd,data={},panel=null){
  if(busy||exited)return
  busy=true;generation++;controls()
  const msg=panel==='devicePanel'?'deviceMessage':'settingMessage'
  if(panel)label(msg,'')
  try{
    const result=await call(cmd,data)
    if(panel&&cmd!=='preferences'&&cmd!=='startupApps')$(panel).close()
    return result
  }catch(e){
    const text=e.status?e.message:'连接中断，请检查电脑上的轻送'
    if(panel&&$(panel).open)label(msg,text)
    else note(text,true)
  }finally{
    busy=false;controls()
    if(cmd!=='preferences')refresh()
  }
}
async function openSettings(){
  const p=await adminCommand('preferences')
  if(!p)return
  $('computerName').value=p.computer
  $('computerName').placeholder=p.defaultName
  $('folder').value=p.folder
  $('folder').title=p.inbox
  label('folderHelp','新建「AirSend 收件夹」，旧文件不动。清空路径恢复默认。')
  label('version','AirSend '+p.version)
  label('settingMessage',p.settingsError?'无法读取设置，请检查数据目录。':'')
  loginStatus=p.login
  const managed=p.login==='off'||p.login==='on'
  label('login',managed?(p.login==='on'?'关闭':'开启'):'系统设置')
  label('loginHint',managed?'仅在家庭网段 '+(p.network||'连接后可设置')+' 接收':p.login==='shortcut'?'已有启动快捷方式，可在 Windows 中管理。':p.login==='custom'?'使用了自定义启动参数。':'请在 Windows 中管理。')
  $('preferences').showModal()
}
function setupDesk(){
  $('backDevices').onclick=()=>{adding=false;refresh()}
  $('addDevice').onclick=()=>{adding=true;refresh()}
  $('stopFile').onclick=()=>adminCommand('stopFile',{id:transferID})
  $('settings').onclick=$('manage').onclick=openSettings
  $('browse').onclick=async()=>{
    const btn=$('browse')
    btn.disabled=true
    $('saveSettings').disabled=true
    label('settingMessage','请在 Windows 窗口中选择文件夹。')
    try{
      const result=await call('chooseFolder')
      if(result.folder&&$('preferences').open)$('folder').value=result.folder
      label('settingMessage','')
    }catch(e){label('settingMessage',e.status?e.message:'选择未完成，也可以粘贴文件夹路径。')}
    finally{btn.disabled=false;$('saveSettings').disabled=false}
  }
  $('settingsForm').onsubmit=async e=>{
    e.preventDefault()
    if(await adminCommand('configure',{text:$('computerName').value,folder:$('folder').value},'preferences'))note('设置已保存',false,'settings')
  }
  $('deviceForm').onsubmit=e=>{
    e.preventDefault()
    adminCommand('deviceName',{id:editing,text:$('deviceName').value},'devicePanel')
  }
  $('removeDevice').onclick=()=>{
    if(confirm('解除配对后，这台设备需要重新扫码。继续吗？'))adminCommand('removeDevice',{id:editing},'devicePanel')
  }
  $('revoke').onclick=()=>{
    if(confirm('取消所有配对？所有设备都需要重新连接。'))adminCommand('revoke',{},'preferences')
  }
  $('login').onclick=()=>{
    if(!['on','off'].includes(loginStatus))return adminCommand('startupApps',{},'preferences')
    const enable=loginStatus==='off'
    if(enable&&!confirm('登录 Windows 后自动启动当前程序？请保留程序位置，仅在可信家庭网络使用。'))return
    adminCommand('login',{enable},'preferences')
  }
  if(location.hash==='#settings')openSettings().then(refresh)
  if(location.hash)history.replaceState(null,'','/')
}
async function desktop(s){
  const pairingView=deskHome(s)
  show('qrBox',s.valid)
  label('connectTitle',s.valid?'用手机扫码':'等待网络')
  label('network',s.valid?'手机和电脑需连接同一个网络':s.notice||'网络恢复后自动重连')
  label('name',s.name||'Windows')
  show('entry',s.valid&&!!s.alias)
  show('request',s.valid&&!!s.pending)
  $('inbox').classList.toggle('primary',!(s.valid&&s.pending))
  if(fixed===null&&s.valid)fixed=!!s.alias
  const useName=fixed&&!!s.alias
  $('fixed').setAttribute('aria-pressed',String(useName))
  $('direct').setAttribute('aria-pressed',String(!useName))
  const address=useName?'http://'+s.alias+'/':s.url
  label('guide',useName?'打不开？切换到备用地址，再扫一次。':'也可以在手机浏览器里输入上面的网址。')
  state(s.paused?'已暂停':'正在接收',!s.paused)
  label('pause',s.paused?'恢复接收':'暂停接收')
  $('pause').dataset.paused=String(s.paused)
  label('count',s.count?'已配对 '+s.count+' 台设备':'还没有配对的设备')
  authorized=s.count>0
  controls()
  deskReceipt(s)
  if(!s.valid){
    show('lanNotice',false)
    show('verify',false)
    state('等待网络')
    label('address','')
    qrCode=''
    return
  }
  label('address',address)
  show('verify',!!s.fingerprint)
  show('lanNotice',!s.fingerprint)
  if(s.fingerprint){
    const fingerprint=s.fingerprint.match(/.{16}/g).map(row=>row.match(/../g).join(' ')).join('\n')
    if($('fingerprint').textContent!==fingerprint)label('fingerprint',fingerprint)
  }
  label('pin',s.pending||'')
  if(!pairingView){qrCode='';show('qr',false);label('code','');return}
  if(qrCode!==address+s.code){
    show('qr',false)
    label('code','')
    qrCode=''
    $('qrBox').setAttribute('aria-busy','true')
    let png
    try{png=await call('qr',{fixed:useName})}
    finally{$('qrBox').setAttribute('aria-busy','false')}
    if($('qr').src)URL.revokeObjectURL($('qr').src)
    $('qr').src=URL.createObjectURL(png)
    show('qr',true)
    qrCode=address+s.code
    label('code',s.code.slice(0,4)+' '+s.code.slice(4))
  }
}
function pairing(pin=''){
  show('reconnect',false)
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
    online=!s.paused
    state(s.paused?'接收已暂停':'已连接',online)
    label('host',s.name||'')
    windowStamp=s.window||''
    lock=s.lock
    modeChanged=!!previousLock&&previousLock!==lock
    if(modeChanged)show('acceptMode',true)
    else acceptMode()
    const target=s.target?'已锁定 · '+appTitle(s.target.Name)+(s.away?'（已切走）':''):s.app?'粘贴到 '+appTitle(s.app):'请先点电脑输入框'
    if((receiptAction==='send'||receiptAction==='image')&&$('current').textContent!==target)clearReceipt()
    label('current',target)
    buttonLabel($('lock'),s.target?'解除锁定':'锁定窗口')
    $('lock').dataset.action=s.target?'follow':'lock'
    controls()
  }catch(e){
    if(g!==generation)return
    if(e.status===401&&!desk){if($('historyPanel').open)$('historyPanel').close();pairing();return}
    online=false;state('正在重连…');controls()
    if(!desk){
      show('reconnect',true)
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
    if(action==='image'){
      if(data.text&&new TextEncoder().encode(data.text).length>128*1024){
        note('文字超过 128 KB，请缩短后再粘贴',true);return
      }
      note('正在准备图片…')
      file=await packImages(data)
    }
    if(transfer) {remember('unknown','1');note(action==='image'?(data.text?'正在粘贴图文…':'正在粘贴图片…'):file?'正在发送文件…':'正在发送…')}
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
      document.querySelector('.intro h1').textContent='已退出轻送'
      document.querySelector('.intro p').textContent='下次使用时，双击程序即可。'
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
    if(action==='image'){
      pasted=true
      attachmentActions()
    }else if(file)finishPhotos()
    if(action!=='pair')note(action==='send'?'已请求粘贴，请查看电脑':s.msg||'',false,action)
  }catch(e){
    if(!requested){note(e.message?.includes('64 MB')?e.message:'无法转换图片，请改用保存原图',true);return}
    if(transfer&&(!e.status||e.status===502))uncertain(true)
    const prefix=e.prefix||''
    note(prefix+(e.status||action==='saveFiles'?e.message:(transfer?'结果未知，请先核对电脑。不会自动重发。':'连接中断，请检查电脑接收端')),true)
  }finally{
    if(transfer&&!unconfirmed)remember('unknown','')
    trigger.removeAttribute('aria-busy')
    if(!exited){busy=false;controls();refresh()}
  }
}
// 使用浏览器解码照片，按显示方向转成静态 PNG。保存到电脑始终使用原文件。
async function asPNG(file,img){
  const w=img.naturalWidth,h=img.naturalHeight
  if(!w||!h)throw new Error('decode')
  const scale=Math.min(1,4096/Math.max(w,h),Math.sqrt(12000000/(w*h)))
  if(scale===1&&file.type==='image/png')return file
  const canvas=document.createElement('canvas')
  canvas.width=Math.max(1,Math.floor(w*scale))
  canvas.height=Math.max(1,Math.floor(h*scale))
  try{
    canvas.getContext('2d').drawImage(img,0,0,canvas.width,canvas.height)
    const png=await new Promise(resolve=>canvas.toBlob(resolve,'image/png'))
    if(!png||png.size>64*1024*1024)throw new Error('encode')
    return png
  }finally{canvas.width=canvas.height=0}
}
const bytesLimit=64*1024*1024
const picture=f=>!f.fromFiles&&(/^image\/(png|jpeg|jpg|webp|gif|avif|heic|heif|bmp)$/i.test(f.type)||/\.(png|jpe?g|webp|gif|avif|heic|heif|bmp)$/i.test(f.name))
let photos=[], selected=0, previewVersion=0, preparing=false
async function decoded(file,fn){
  const img=new Image(),url=URL.createObjectURL(file)
  try{
    await new Promise((ok,fail)=>{img.onload=ok;img.onerror=fail;img.src=url})
    return await fn(img)
  }finally{img.removeAttribute('src');URL.revokeObjectURL(url)}
}
async function packImages(data){
  const parts=[]
  for(const file of photos){
    note('正在准备图片 '+(parts.length+1)+' / '+photos.length+'…')
    const part=await decoded(file,img=>asPNG(file,img))
    parts.push(part)
  }
  if(parts.length>1)data.sizes=parts.map(p=>p.size).join(',')
  return new Blob(parts,{type:'application/octet-stream'})
}
function sizeLabel(n){
  if(n<1024)return n+' B'
  if(n<1024*1024)return Math.ceil(n/1024)+' KB'
  return (n/1048576).toFixed(1)+' MB'
}
let activeUpload=null, retryFile=null
function uploadFile(file,index,count,offset,total){
  return new Promise((resolve,reject)=>{
    const xhr=new XMLHttpRequest()
    activeUpload=xhr
    xhr.open('POST','/api/file?name='+encodeURIComponent(file.name))
    xhr.setRequestHeader('X-VoiceDrop','1')
    xhr.setRequestHeader('X-Request-ID',requestId())
    xhr.responseType='json'
    const update=n=>{
      const fraction=(offset+n)/total
      $('progress').value=fraction
      label('progressText',(index+1)+' / '+count+' · '+(n===file.size?'正在保存':Math.floor(fraction*100)+'%')+' · '+file.name)
    }
    update(0)
    xhr.upload.onprogress=e=>update(e.loaded)
    xhr.onload=()=>{
      if(xhr.status===200&&xhr.response?.msg)resolve(xhr.response)
      else reject(Object.assign(new Error(xhr.response?.error||'未收到保存结果'),{status:xhr.response?.error?xhr.status:0}))
    }
    xhr.onabort=()=>reject(new Error('已取消，请先核对电脑收件夹'))
    xhr.onerror=xhr.ontimeout=()=>reject(new Error('连接中断，请先核对电脑收件夹'))
    xhr.send(file)
  })
}
async function saveOriginals(){
  const count=photos.length,images=photos.every(picture)
  const total=photos.reduce((n,f)=>n+f.size,0)
  let saved=0,last,offset=0
  show('progressBox',true)
  note('')
  try{
    for(const file of photos){
      last=await uploadFile(file,saved,count,offset,total)
      saved++
      offset+=file.size
    }
    return count===1?last:{msg:'已保存 '+count+(images?' 张原图':' 个文件')+'到电脑收件夹'}
  }catch(e){
    photos=photos.slice(saved)
    retryFile=photos[0]
    selected=0
    renderPhotos()
    e.prefix=saved?'已保存 '+saved+(images?' 张':' 个')+'，剩余已保留。':''
    throw e
  }finally{
    activeUpload=null
    show('progressBox',false)
  }
}
function fileList(files){
  const queue=$('queue')
  queue.replaceChildren()
  show('queue',files.length>1)
  for(const [i,f] of files.entries()){
    const row=document.createElement('div'),name=document.createElement('span'),size=document.createElement('span'),remove=document.createElement('button')
    row.className='row'
    name.textContent=f.name
    name.title=f.name
    size.className='small'
    size.textContent=sizeLabel(f.size)
    remove.className='plain iconBtn'
    remove.append($('cancel').querySelector('.i-close').cloneNode(true))
    buttonLabel(remove,'移除 '+f.name)
    remove.disabled=busy
    remove.onclick=()=>{if(!busy){photos.splice(i,1);note('');renderPhotos()}}
    row.append(name,size,remove)
    queue.append(row)
  }
}
function zoom(){
  if(busy||preparing||!photos[selected]||!previewReady)return
  const img=$('fullPhoto')
  img.src=URL.createObjectURL(photos[selected])
  $('viewer').showModal()
}
function movable(item){
  item.draggable=true
  let x=0,y=0,timer,dragging=false,moved=false
  const index=()=>Array.from($('strip').children).indexOf(item)
  item.ondragstart=e=>{
    if(busy||preparing||pasted){e.preventDefault();return}
    choose(index())
    e.dataTransfer.setData('text/plain',String(selected))
    e.dataTransfer.effectAllowed='move'
  }
  item.ondragover=e=>e.preventDefault()
  item.ondrop=e=>{e.preventDefault();if(!pasted&&!preparing)move(index()-selected)}
  item.onpointerdown=e=>{
    moved=false
    if(e.pointerType!=='touch'||busy||preparing||pasted)return
    x=e.clientX;y=e.clientY
    timer=setTimeout(()=>{
      if(busy||preparing||pasted||!item.isConnected)return
      dragging=true;choose(index());item.classList.add('held')
    },320)
  }
  item.addEventListener('touchmove',e=>{
    const t=e.touches[0]
    if(!dragging){
      if(Math.hypot(t.clientX-x,t.clientY-y)>8)clearTimeout(timer)
      return
    }
    if(e.cancelable)e.preventDefault()
    const strip=$('strip'),bounds=strip.getBoundingClientRect()
    if(t.clientX<bounds.left+24)strip.scrollLeft-=16
    if(t.clientX>bounds.right-24)strip.scrollLeft+=16
    const hit=document.elementFromPoint(t.clientX,t.clientY)?.closest('#strip button')
    if(hit&&hit!==item){moved=true;move(Array.from(strip.children).indexOf(hit)-selected)}
  },{passive:false})
  item.ontouchend=item.ontouchcancel=()=>{clearTimeout(timer);dragging=false;item.classList.remove('held')}
  item.onclick=()=>{
    if(!busy&&!preparing&&!moved){
      if(selected===index())zoom()
      else choose(index())
    }
  }
}
function choose(index){
  selected=index
  Array.from($('strip').children).forEach((item,i)=>item.setAttribute('aria-pressed',String(i===index)))
  label('batchTitle','第 '+(index+1)+' 张 / 共 '+photos.length+' 张')
  controls()
}
function move(by){
  const next=selected+by
  if(!by||busy||preparing||pasted||next<0||next>=photos.length)return
  const item=photos.splice(selected,1)[0]
  photos.splice(next,0,item)
  const strip=$('strip'),child=strip.children[selected]
  strip.insertBefore(child,strip.children[by<0?next:next+1]||null)
  Array.from(strip.children).forEach((el,i)=>{el.lastChild.textContent=i+1;el.setAttribute('aria-label','第 '+(i+1)+' 张')})
  choose(next)
  child.scrollIntoView({block:'nearest',inline:'nearest'})
}
function attachmentActions(){
  const batch=photos.length>1&&!pasted
  show('cancel',!batch)
  $('cancel').classList.toggle('done',pasted)
  buttonLabel($('cancel'),pasted?'完成':'移除')
  show('clearPhotos',batch)
  show('order',!pasted)
}
// 追加、移除照片时复用已有缩略图，原图只在粘贴或传输时使用。
const thumbnails=new WeakMap()
async function thumbnail(file){
  if(thumbnails.has(file))return thumbnails.get(file)
  const url=await decoded(file,async img=>{
    // 首次绘制前异步解码，避免在触摸事件里同步解码大图。
    if(img.decode)await img.decode()
    const scale=Math.min(1,220/Math.max(img.naturalWidth,img.naturalHeight))
    const canvas=document.createElement('canvas')
    canvas.width=Math.max(1,Math.round(img.naturalWidth*scale))
    canvas.height=Math.max(1,Math.round(img.naturalHeight*scale))
    try{
      canvas.getContext('2d').drawImage(img,0,0,canvas.width,canvas.height)
      return canvas.toDataURL()
    }finally{canvas.width=canvas.height=0}
  })
  thumbnails.set(file,url)
  return url
}
async function renderPhotos(){
  const version=++previewVersion
  const list=photos.slice(),many=list.length>1
  const first=list[0],strip=$('strip'),preview=$('preview')
  strip.replaceChildren()
  preview.removeAttribute('src')
  show('preview',false)
  show('readyFile',!!first)
  const images=!!first&&list.every(picture)
  fileList(images?[]:list)
  show('selectionHint',images&&list.length>10)
  label('selectionHint','可保存全部原图。直接粘贴请选 10 张以内。')
  show('gallery',many&&images)
  attachmentActions()
  buttonLabel($('clearPhotos'),images?'清空图片':'清空文件')
  $('work').classList.toggle('selecting',!!first)
  previewReady=false
  preparing=images
  controls()
  if(!first)return
  const size=sizeLabel(list.reduce((sum,f)=>sum+f.size,0))
  const description=(many?list.length+(images?' 张图片':' 个文件'):first.name)+' · '+size
  label('filename',description)
  label('upload',retryFile===first?'重试未完成项':images?(many?'保存全部原图':'保存原图'):'保存文件到电脑')
  if(!preparing)return
  let failed=false
  for(let i=0;i<list.length;i++){
    const img=many?new Image():preview
    if(many){
      const item=document.createElement('button')
      item.type='button'
      item.setAttribute('aria-label','第 '+(i+1)+' 张')
      movable(item);img.draggable=false
      img.alt=list[i].name
      const number=document.createElement('b')
      number.textContent=i+1
      item.append(img,number)
      strip.append(item)
    }
    try{
      if(!thumbnails.has(list[i]))label('filename',many?'读取照片 '+(i+1)+' / '+list.length:'读取照片…')
      const url=await thumbnail(list[i])
      if(version!==previewVersion)return
      img.src=url
    }catch{
      if(version!==previewVersion)return
      failed=true
    }
  }
  label('filename',description)
  preparing=false
  previewReady=!failed
  show('preview',!many&&!failed)
  if(many)choose(selected)
  controls()
  if(failed)note('有图片无法预览，移除后可继续，也可保存原文件',true)
}
function selectFiles(incoming,fromFiles=false){
  if(busy)return
  let files=Array.from(incoming)
  if(fromFiles)for(const f of files)if(f.size>bytesLimit)f.fromFiles=true
  if(files.length&&photos.length&&!pasted)files=photos.concat(files)
  const images=files.every(picture)
  if(files.length>(images?20:10)){note(images?'一次最多 20 张，请分批选择':'一次最多 10 个文件，请分批选择',true);return}
  if(files.some(f=>!f.size)){note('无法发送空文件，请重新选择',true);return}
  if(files.some(f=>f.size>(images?bytesLimit:1024**3))){
    note(images?'每张照片最多 64 MB。超大原件请从「文件」发送。':'每个文件最多 1 GB',true);return
  }
  retryFile=null
  photos=files
  selected=0
  pasted=false
  note('')
  renderPhotos()
}
function finishPhotos(){
  photos=[];selected=0;pasted=false;retryFile=null
  renderPhotos()
}
const poll=setInterval(()=>{if(!document.hidden)refresh()},desk?1300:1900)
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
    show('reconnect',true)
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
  for(const cmd of ['approve','deny','pause','inbox','exit'])$(cmd).onclick=()=>{
    act(cmd,{code:$('pin').textContent,temporary:!$('trusted').checked})
  }
  refresh()
}else{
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
  draft.onpaste=e=>{
    if(e.clipboardData.files.length){e.preventDefault();if(!busy)selectFiles(e.clipboardData.files)}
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
      if(photos.length&&photos.length<=10&&previewReady&&!pasted)act('image',{window:windowStamp,lock,text},photos[0])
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
