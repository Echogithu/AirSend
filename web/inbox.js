'use strict'
let inboxID='',inboxState='',inboxLoaded='',inboxRequest=0
function resetInbox(){
  inboxRequest++
  inboxID=inboxLoaded=inboxState=''
  $('phoneInbox').close()
  $('inboxFiles').replaceChildren()
  userText($('inboxText'),'')
  $('getAll').removeAttribute('href')
  show('inboxBtn',false)
  show('outNotice',false)
}
function inboxDisconnected(){
  show('outNotice',false)
  if($('phoneInbox').open){
    show('inboxContents',false)
    inboxState='disconnected'
    label('getNote','正在重连…')
  }
}
function downloadHint(photos){
  if(/MicroMessenger/i.test(navigator.userAgent))return '微信里找不到文件？用系统浏览器打开轻送，再发一次。'
  if(/iPhone|iPad|iPod/.test(navigator.userAgent)||(navigator.platform==='MacIntel'&&navigator.maxTouchPoints>1))
    return photos?'在「文件」App 的「下载」里查找。图片不会自动存入相册。':'在「文件」App 的「下载」里查找。'
  return '请在手机的「文件管理」里打开「下载」。'
}
function renderInbox(o){
  show('inboxBtn',true)
  const active=o&&['sending','waiting','opened','downloading','interrupted'].includes(o.State)
  if(!active){
    show('outNotice',false)
    $('inboxBtn').classList.remove('unread')
    if(!inboxID)return
    const downloaded=o?.ID===inboxID&&o.State==='sent'
    inboxRequest++
    inboxID=inboxLoaded=inboxState=''
    if(downloaded&&$('phoneInbox').open){
      show('inboxContents',true)
      // Keep the rendered original and filename until the sheet closes.
      $('inboxFiles').inert=false
      for(const row of $('inboxFiles').children)row.classList.add('received')
      show('getAll',false)
      show('declineOffer',false)
      show('finishOffer',false)
      show('getProgress',false)
      label('getNote','传输完成')
    }else{
      $('inboxFiles').replaceChildren()
      userText($('inboxText'),'')
      show('inboxContents',false)
      label('getNote',o?.State==='expired'?'分享已过期':'分享已结束')
    }
    return
  }
  if(inboxID!==o.ID){
    inboxRequest++
    inboxID=o.ID
    inboxLoaded=''
    if($('phoneInbox').open)$('phoneInbox').close()
    show('inboxContents',false)
  }
  const unread=['sending','waiting'].includes(o.State)
  $('inboxBtn').classList.toggle('unread',unread)
  show('outNotice',!$('phoneInbox').open)
  if(inboxLoaded===o.ID&&$('phoneInbox').open){
    show('inboxContents',true)
    const streaming=o.State==='downloading'
    show('getProgress',streaming)
    $('finishOffer').disabled=streaming||o.State==='interrupted'
    $('getProgress').value=o.Size?o.Done/o.Size:0
    $('inboxFiles').inert=$('getAll').inert=streaming
    if(streaming)label('getNote',o.Size?Math.floor(100*o.Done/o.Size)+'%':'正在传输…')
    else if(o.State==='interrupted')label('getNote','下载中断，请在手机重试')
    else if(inboxState==='disconnected')label('getNote','')
    else if(o.State!==inboxState&&inboxState==='downloading')label('getNote','传输完成')
  }
  inboxState=o.State
}
function downloadLink(id,index){
  return '/api/download/'+encodeURIComponent(id)+'/'+index
}
function showOffer(id,data){
  const files=data.files||[]
  inboxLoaded=id
  show('inboxContents',true)
  show('inboxText',!!data.text.trim())
  userText($('inboxText'),data.text)
  show('copyRow',!!data.text.trim())
  label('copyFromPC','复制文字')
  show('manualCopy',false)
  show('saveHint',files.length)
  label('saveHint',files.length?downloadHint(files.some(f=>f.Preview)):'')
  show('inboxFiles',files.length)
  show('getAll',files.length>1)
  label('finishOffer','完成')
  show('finishOffer',false)
  $('finishOffer').disabled=false
  show('declineOffer',true)
  show('getProgress',false)
  $('inboxFiles').inert=$('getAll').inert=false
  $('inboxFiles').replaceChildren()
  $('getAll').href=downloadLink(id,'all')
  let loadedPhotos=0
  files.forEach((file,index)=>{
    const row=document.createElement('div'),name=document.createElement('span'),link=document.createElement('a')
    row.className='inFile'
    if(file.Preview){
      const img=document.createElement('img')
      const hint=document.createElement('small')
      bindUI(hint,'长按图片，选择保存到相册')
      img.alt=file.Name
      img.loading='lazy'
      hint.hidden=true
      img.onload=()=>{
        hint.hidden=false
        loadedPhotos++
        if(id===inboxLoaded&&loadedPhotos===files.length&&img.isConnected){
          label('finishOffer','已保存，完成')
          show('finishOffer',true)
        }
      }
      img.onerror=()=>{img.remove();hint.remove()}
      row.append(img,hint)
      img.src=downloadLink(id,'preview-'+index)
    }
    userText(name,file.Name+' · '+sizeLabel(file.Size))
    link.href=downloadLink(id,index)
    link.download=file.Name
    bindUI(link,file.Received?'再次下载':file.Preview?'下载原图':'下载文件')
    row.append(name,link)
    $('inboxFiles').append(row)
  })
  label('getNote','')
}
async function openInboxOffer(){
  const id=inboxID,request=++inboxRequest
  show('inboxContents',false)
  show('outNotice',false)
  label('getNote',id?'正在加载…':'没有待接收的内容')
  $('phoneInbox').showModal()
  if(!id)return
  try{
    const data=await call('openOffer',{id})
    if(request!==inboxRequest||!$('phoneInbox').open)return
    showOffer(id,data)
    $('phoneInbox').scrollTop=0
    $('inboxBtn').classList.remove('unread')
  }catch(e){
    if(request===inboxRequest)label('getNote',e.status?e.message:'连接中断，请先核对手机再重试')
  }
}
async function finishInbox(action){
  const id=inboxLoaded
  if(!id||inboxID!==id)return
  try{
    await call(action,{id})
    if(id===inboxID){resetInbox();refresh()}
  }catch(e){
    if(id===inboxID)label('getNote',e.status?e.message:'正在重连…')
  }
}
// On LAN HTTP the async Clipboard API is usually absent. Keep the copy
// synchronous with the tap, and select only the message inside this dialog.
function copySelection(el){
  const selection=window.getSelection()
  if(!selection||!document.execCommand)return false
  const range=document.createRange()
  range.selectNodeContents(el)
  selection.removeAllRanges()
  selection.addRange(range)
  const plain=event=>{
    if(!event.clipboardData)return
    event.clipboardData.setData('text/plain',el.textContent)
    event.preventDefault()
  }
  document.addEventListener('copy',plain)
  try{
    const ok=document.execCommand('copy')
    if(ok)selection.removeAllRanges()
    return ok
  }finally{
    document.removeEventListener('copy',plain)
  }
}
function setupInbox(){
  $('outNotice').onclick=$('inboxBtn').onclick=openInboxOffer
  $('phoneInbox').onclose=()=>{
    inboxRequest++
    show('outNotice',!!inboxID)
    if(!inboxID){
      $('inboxFiles').replaceChildren()
      userText($('inboxText'),'')
    }
  }
  $('declineOffer').onclick=()=>finishInbox('declineOffer')
  $('finishOffer').onclick=()=>finishInbox('finishOffer')
  $('copyFromPC').onclick=async()=>{
    const request=inboxRequest,el=$('inboxText')
    let copied=false
    if(!el.textContent)return
    try{
      if(window.isSecureContext&&navigator.clipboard?.writeText){
        await navigator.clipboard.writeText(el.textContent)
        copied=true
      }else copied=copySelection(el)
    }catch{copied=false}
    if(request!==inboxRequest||!$('phoneInbox').open)return
    show('manualCopy',!copied)
    if($('inboxFiles').hidden)show('finishOffer',!copied)
    label('copyFromPC',copied?'文字已复制':'复制文字')
    if(copied&&$('inboxFiles').hidden){
      note('文字已复制',false,'copied')
      await finishInbox('copiedOffer')
    }
  }
}
