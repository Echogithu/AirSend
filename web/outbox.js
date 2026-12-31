'use strict'
// Keep the editable draft until this batch finishes. A second dashboard
// may observe or cancel a batch, but never takes ownership of this draft.
const outgoingFiles=[]
let recipients=[],recipient='',explicitChoice=false,preparingOffer=false
let outgoingID='',draftBatch='',outTimer,recipientSnapshot=''
const shareStates={
  unconfirmed:'手机未响应，请刷新手机页面后重试',sending:'正在发送…',waiting:'等待手机查看',opened:'手机已查看',downloading:'正在传输…',interrupted:'下载中断，请在手机重试',
  sent:'传输完成，请在手机查看下载结果',viewed:'手机已查看',copied:'手机已复制',
  withdrawn:'已停止分享',declined:'手机未接收',expired:'分享已过期',offline:'手机已离线',removed:'连接已更改'
}
function outNote(text){
  clearTimeout(outTimer)
  label('outNote',text)
  outTimer=text?setTimeout(()=>{outTimer=null;label('outNote','');updateComposer()},5000):null
}
function updateComposer(){
  const target=recipients.find(d=>d.ID===recipient)
  const title=$('recipient').querySelector('span')
  if(target)userText(title,target.Name)
  else bindUI(title,'选择手机')
  $('recipient').disabled=preparingOffer||!!outgoingID
  $('outText').readOnly=preparingOffer
  $('addFiles').disabled=preparingOffer
  $('sendPhone').disabled=preparingOffer||!!outgoingID||!target?.Online||(!outgoingFiles.length&&!$('outText').value.trim())
  bindUI($('outText'),outgoingFiles.length?'写点说明（可选）':'输入文字、粘贴截图或拖入文件','placeholder')
  show('composer',!outgoingID)
  show('outPending',!!outgoingID)
  for(const btn of $('outFiles').querySelectorAll('button'))btn.disabled=preparingOffer
  const hint=target&&!target.Online?'手机离线，请在手机上打开轻送':!target&&recipients.some(d=>d.Online)?'请选择接收手机':!target?'请在手机上打开轻送':''
  if(!outTimer)label('outNote',outgoingID?'':hint)
}
function renderOutbox(s){
  if(preparingOffer)return
  const o=s.offer
  const active=o&&['sending','waiting','opened','downloading','interrupted'].includes(o.State)
  if(outgoingID&&!active){
    const done=o?.ID===outgoingID&&['sent','copied','viewed'].includes(o.State)
    if(done&&draftBatch===outgoingID){
      $('outText').value=''
      clearOutgoing()
      recipient='';explicitChoice=false
    }
    outNote(o?.ID===outgoingID?shareStates[o.State]:'分享已结束')
    outgoingID='';draftBatch=''
  }
  recipients=s.devices.filter(d=>d.CurrentMode)
  const connected=recipients.filter(d=>d.Online)
  if(active){
    outgoingID=o.ID
    recipient=o.Device
    label('outState',shareStates[o.State])
    show('outProgress',o.State==='downloading')
    $('outProgress').value=o.Size?o.Done/o.Size:0
    label('withdraw',o.State==='downloading'?'停止传输':o.State==='opened'||o.State==='interrupted'?'停止分享':'撤回')
  }else{
    if(!recipients.some(d=>d.ID===recipient)){
      if(recipient&&($('outText').value.trim()||outgoingFiles.length))explicitChoice=true
      recipient=''
    }
    if(!explicitChoice&&connected.length>1)recipient=''
    if(!recipient&&!explicitChoice&&connected.length===1)recipient=connected[0].ID
  }
  const next=JSON.stringify(recipients)
  if(next!==recipientSnapshot){
    recipientSnapshot=next
    $('recipientList').replaceChildren()
    for(const d of recipients){
      const button=document.createElement('button'),status=document.createElement('span')
      userText(button,d.Name)
      bindUI(status,d.Online?'在线':'未连接')
      status.className='status'+(d.Online?' ok':'')
      button.append(status)
      button.disabled=!d.Online
      button.onclick=()=>{
        recipient=d.ID;explicitChoice=true
        $('recipients').close()
        updateComposer()
      }
      $('recipientList').append(button)
    }
  }
  updateComposer()
}
function clearOutgoing(){
  for(const item of outgoingFiles)if(item.url)URL.revokeObjectURL(item.url)
  outgoingFiles.length=0
  $('outFiles').replaceChildren()
}
function addOutgoing(files){
  if(preparingOffer||outgoingID||!files.length)return
  const batch=outgoingFiles.map(x=>x.file).concat(Array.from(files))
  if(batch.length>limits.files)return outNote('每次最多 10 个附件')
  if(batch.reduce((n,f)=>n+f.size,0)>limits.file)return outNote('每次发送总计最多 1 GB')
  for(const file of files){
    const item={file}
    outgoingFiles.push(item)
    const row=document.createElement('div'),name=document.createElement('span'),size=document.createElement('small')
    row.className='row outFile'
    userText(name,file.name);name.title=file.name
    userText(size,sizeLabel(file.size))
    if(/^image\/(png|jpeg|gif|webp)$/i.test(file.type)&&file.size<=limits.image){
      const thumb=document.createElement('button'),img=document.createElement('img')
      item.url=URL.createObjectURL(file)
      img.alt='';img.src=item.url
      buttonLabel(thumb,'照片预览')
      thumb.append(img)
      thumb.className='outThumb'
      thumb.onclick=()=>{
        $('outPreview').querySelector('img').src=item.url
        $('outPreview').showModal()
      }
      row.append(thumb)
    }
    const remove=document.createElement('button')
    buttonLabel(remove,'移除附件')
    remove.className='round'
    remove.append($('outPreview').querySelector('svg').cloneNode(true))
    remove.onclick=()=>{
      outgoingFiles.splice(outgoingFiles.indexOf(item),1)
      if(item.url)URL.revokeObjectURL(item.url)
      row.remove()
      updateComposer()
      $('outText').focus()
    }
    row.append(name,size,remove)
    $('outFiles').append(row)
  }
  $('outFiles').scrollTop=$('outFiles').scrollHeight
  updateComposer()
  $('outText').focus({preventScroll:true})
}
async function sendToPhone(){
  if($('sendPhone').disabled)return
  const text=$('outText').value
  if(new TextEncoder().encode(text).length>limits.text)return outNote('文字太长，请分段发送')
  const form=new FormData()
  form.append('meta',JSON.stringify({device:recipient,text,names:outgoingFiles.map(item=>item.file.name)}))
  for(const item of outgoingFiles)form.append('file',item.file,'attachment')
  generation++
  preparingOffer=true
  outNote('')
  updateComposer()
  $('sendPhone').setAttribute('aria-busy','true')
  try{
    const {offer}=await call('offer',{},form)
    outgoingID=draftBatch=offer.ID
    label('outState',shareStates.sending)
    show('outProgress',false)
    label('withdraw','撤回')
  }catch(e){
    outNote(e.status?e.message:'连接中断，请先核对手机再重试')
  }finally{
    generation++
    preparingOffer=false
    $('sendPhone').removeAttribute('aria-busy')
    updateComposer()
    refresh()
  }
}
function setupOutbox(){
  $('recipient').onclick=()=>$('recipients').showModal()
  $('outPreview').onclose=()=>$('outPreview').querySelector('img').removeAttribute('src')
  $('addFiles').onclick=()=>$('pickFiles').click()
  $('pickFiles').onchange=e=>{addOutgoing(e.target.files);e.target.value=''}
  $('outText').oninput=updateComposer
  $('outText').onkeydown=e=>{
    if(!e.isComposing&&e.ctrlKey&&e.key==='Enter'){e.preventDefault();sendToPhone()}
  }
  $('sendPhone').onclick=sendToPhone
  $('withdraw').onclick=()=>adminCommand('withdraw',{id:outgoingID})
  const available=()=>!$('myDevices').hidden&&!outgoingID&&!preparingOffer&&!document.querySelector('dialog[open]')
  document.addEventListener('paste',e=>{
    if(!available()||!e.clipboardData?.files.length)return
    e.preventDefault()
    addOutgoing(e.clipboardData.files)
  })
  const clear=()=>show('dropHint',false)
  for(const event of ['dragenter','dragover'])document.addEventListener(event,e=>{
    if(!Array.from(e.dataTransfer.types).includes('Files'))return
    e.preventDefault()
    const ok=available()
    e.dataTransfer.dropEffect=ok?'copy':'none'
    show('dropHint',ok)
  })
  document.addEventListener('dragleave',e=>{if(!e.relatedTarget)clear()})
  document.addEventListener('dragend',clear)
  document.addEventListener('drop',e=>{
    clear()
    if(!Array.from(e.dataTransfer.types).includes('Files'))return
    e.preventDefault()
    if(!available())return
    if(Array.from(e.dataTransfer.items).some(item=>item.webkitGetAsEntry?.()?.isDirectory)){
      outNote('请打开文件夹，选择里面的文件再拖入')
      return
    }
    addOutgoing(e.dataTransfer.files)
  })
}
