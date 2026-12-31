'use strict'
let authorized=false,listening=false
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
let canUseIP=false, viewingDevices=false
function deskHome(s){
  canUseIP=!!(s.valid&&s.alias)
  show('offlineHelp',!s.valid)
  const paired=s.devices.some(d=>d.CurrentMode)
  if(!s.count||!s.valid||s.pending||paired)viewingDevices=false
  if(s.pending)adding=false
  if(s.devices.some(d=>d.ID===$('pin').dataset.request)&&$('pin').textContent&&!s.pending)note('手机已连接。点一下电脑输入框，在手机上试试粘贴。',false,'paired')
  const pairingView=(!paired&&!viewingDevices)||adding||!s.valid
  const active=document.activeElement
  show('myDevices',!pairingView)
  document.querySelector('.intro').hidden=!pairingView&&!s.pending&&!s.transfer
  renderOutbox(s)
  show('connect',pairingView)
  show('backDevices',s.count>0&&s.valid)
  if(active===$('addDevice')&&pairingView)$('backDevices').focus()
  if(active===$('backDevices')&&!pairingView)$('addDevice').focus()
  show('fallback',s.valid)
  if(!pairingView||!s.valid)$('fallback').open=false
  show('tips',!paired&&!s.transfer)
  show('incoming',!!s.transfer)
  show('recent',paired&&!s.pending&&!s.transfer)
  const title=document.querySelector('.intro h1'),subtitle=document.querySelector('.intro p')
  bindUI(title,!s.valid?'暂未接收':s.pending?'确认新设备':s.transfer?'正在接收文件':!pairingView?'设备与收件':'手机和电脑互传')
  bindUI(subtitle,!s.valid?'恢复连接后，轻送会自动重试。':s.pending?'请核对手机上的数字，只允许自己发起的连接。':s.transfer?'传输时请保持手机页面打开。':!pairingView?'在手机打开轻送，就能粘贴文字、图片或传文件。':'手机扫码就能互传文字、照片和文件。')
  if(s.pending){
    if($('pin').dataset.request!==s.requestID){
      $('pin').dataset.request=s.requestID
      $('trusted').checked=s.rememberDefault
    }
    show('networkLabel',!!s.networkName)
    label('profileName',s.networkName)
    show('rememberOption',!s.temporaryOnly)
    bindUI($('trustHint'),s.temporaryOnly?'无法识别网络，仅本次使用，最长 8 小时。':'不勾选仅本次使用，最长 8 小时。')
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
      bindUI(status,device.Online?'在线':device.CurrentMode?'未连接':'其他连接方式')
      status.className='status'+(device.Online?' ok':'')
      button.append(icon,name,status)
      button.onclick=()=>editDevice(device)
      $('deviceList').append(button)
    }
    label('deviceHelp',devices.some(d=>d.Online)?'点设备可改名或解除配对。':'在手机打开已收藏的页面，或点「手机扫码连接」重新扫码。')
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
    if(!s.recent?.length){
      const empty=document.createElement('span')
      bindUI(empty,'本次还没有收到文件')
      list.append(empty)
    }
    for(const file of s.recent||[]){
      const row=document.createElement('button'),name=document.createElement('span'),size=document.createElement('span')
      name.textContent=file.Name
      name.title=file.Name
      size.textContent=sizeLabel(file.Size)
      row.className='row plain'
      bindUI(row,'在收件夹中定位','title')
      row.onclick=()=>openInbox(file.Name)
      const icon=$('inbox').querySelector('svg').cloneNode(true)
      row.append(icon,name,size)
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
  const msg=panel==='inboxResult'?'inboxNote':panel==='devicePanel'?'deviceMessage':'settingMessage'
  if(panel)label(msg,'')
  try{
    const result=await call(cmd,data)
    if(panel&&$(panel).open&&cmd!=='preferences'&&cmd!=='startupApps')$(panel).close()
    return result
  }catch(e){
    const text=e.status?e.message:'连接中断，请检查电脑上的轻送'
    if(panel==='inboxResult'||(panel&&$(panel).open))label(msg,text)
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
  show('launchOption',p.login==='on'&&p.supportsLoginPage)
  setLaunch(p.openAtLogin)
  $('pairedDevices').disabled=!authorized||!listening
  loginStatus=p.login==='legacy'?'on':p.login
  const managed=loginStatus==='off'||loginStatus==='on'
  label('login',managed?(loginStatus==='on'?'关闭':'开启'):'系统设置')
  label('loginHint',managed?'换到新网络后需重新配对。':p.login==='shortcut'?'已有启动快捷方式，可在 Windows 中管理。':p.login==='custom'?'使用了自定义启动参数。':'请在 Windows 中管理。')
  $('preferences').showModal()
}
function setLaunch(enabled){
  $('openAtLogin').setAttribute('aria-checked',String(enabled))
  label('openAtLogin',enabled?'开':'关')
}
async function support(action){
  const update=action==='update'
  const panel=$('support')
  label('supportTitle',update?'检查更新':'连接诊断')
  label('supportNote',update?'正在检查 GitHub 上的正式版…':'正在检查网络和保存位置…')
  for(const id of ['report','alternate','manualHelp','release'])show(id,false)
  panel.showModal()
  const request=++supportRequest
  try{
    const result=await call(action)
    if(request!==supportRequest||!panel.open)return
    if(update){
      label('supportNote',result.message)
      show('release',!!result.available)
      return
    }
    const report=$('report')
    report.replaceChildren()
    for(const [key,title] of Object.entries({network:'电脑网络',service:'接收服务',alias:'扫码地址',storage:'保存位置'})){
      const term=document.createElement('dt'),detail=document.createElement('dd')
      bindUI(term,title)
      bindUI(detail,result[key])
      report.append(term,detail)
    }
    label('supportNote','')
    show('report',true)
    show('manualHelp',true)
    show('alternate',canUseIP)
  }catch(e){
    if(request===supportRequest)label('supportNote',e.status?e.message:'检查中断，请确认电脑上的轻送仍在运行。')
  }
}
let supportRequest=0
let inboxTimer
async function openInbox(name=''){
  if(busy||exited)return
  clearTimeout(inboxTimer)
  show('inboxResult',false)
  $('inbox').setAttribute('aria-busy','true')
  try{
    const result=await adminCommand('inbox',{text:name},'inboxResult')
    if(result?.foreground)return
    if(result)label('inboxNote','没看到窗口？请点任务栏的文件夹图标。')
    userText($('inboxPath'),result?.inbox||lastInbox)
    show('inboxResult',true)
    inboxTimer=setTimeout(()=>show('inboxResult',false),10000)
  }finally{$('inbox').removeAttribute('aria-busy')}
}
let lastInbox=''
function setupDesk(){
  setupOutbox()
  $('inbox').onclick=()=>openInbox()
  $('diagnose').onclick=$('offlineHelp').onclick=()=>support('diagnose')
  $('update').onclick=()=>support('update')
  $('alternate').onclick=()=>{
    $('support').close()
    $('preferences').close()
    adding=true
    $('direct').click()
  }
  $('pairedDevices').onclick=()=>{
    $('preferences').close()
    adding=false
    viewingDevices=true
    refresh().then(()=>$('deviceList').querySelector('button')?.focus())
  }
  $('openAtLogin').onclick=async()=>{
    const enable=$('openAtLogin').getAttribute('aria-checked')!=='true'
    if(await adminCommand('openAtLogin',{enable}))setLaunch(enable)
  }
  $('backDevices').onclick=()=>{adding=false;viewingDevices=true;refresh()}
  $('addDevice').onclick=()=>{adding=true;$('direct').click()}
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
    if(confirm(tr('解除配对后，这台设备需要重新扫码。继续吗？')))adminCommand('removeDevice',{id:editing},'devicePanel')
  }
  $('revoke').onclick=()=>{
    if(confirm(tr('取消所有配对？所有设备都需要重新连接。')))adminCommand('revoke',{},'preferences')
  }
  $('login').onclick=()=>{
    if(!['on','off'].includes(loginStatus))return adminCommand('startupApps',{},'preferences')
    const enable=loginStatus==='off'
    if(enable&&!confirm(tr('登录 Windows 后自动启动当前程序？请保留程序位置，仅在可信家庭网络使用。')))return
    adminCommand('login',{enable},'preferences')
  }
  if(location.hash==='#update')support('update')
  if(location.hash==='#settings')openSettings().then(refresh)
  if(location.hash)history.replaceState(null,'','/')
}
async function desktop(s){
  const pairingView=deskHome(s)
  lastInbox=s.inbox
  show('qrBox',s.valid)
  label('connectTitle',s.valid?'用手机扫码':s.networkState==='port'?'接收端口不可用':'等待网络')
  label('network',s.valid?'相机或微信均可，请连接同一个网络':s.notice||'网络恢复后自动重连')
  label('name',s.name||'Windows')
  show('entry',s.valid&&!!s.alias)
  show('request',s.valid&&!!s.pending)
  $('inbox').classList.toggle('primary',pairingView&&s.valid&&!s.pending)
  const useName=fixed&&!!s.alias
  $('fixed').setAttribute('aria-pressed',String(useName))
  $('direct').setAttribute('aria-pressed',String(!useName))
  const address=useName?'http://'+s.alias+'/':s.url
  label('guide',useName?'打不开？切回数字地址再扫。换地址可能需要重新配对。':'微信打不开？请用手机相机扫码，或在浏览器输入上面的网址和配对码。')
  listening=s.valid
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
