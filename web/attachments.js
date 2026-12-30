'use strict'
// 常见 JPEG、PNG 复用预览记录的尺寸，原样发送。其他格式或超大图才使用画布。
const directPhotos=new WeakSet()
async function asPNG(file,img){
  const w=img.naturalWidth,h=img.naturalHeight
  if(!w||!h)throw new Error('decode')
  const scale=Math.min(1,4096/Math.max(w,h),Math.sqrt(limits.pixels/(w*h)))
  if(scale===1&&file.type==='image/png')return file
  const canvas=document.createElement('canvas')
  canvas.width=Math.max(1,Math.floor(w*scale))
  canvas.height=Math.max(1,Math.floor(h*scale))
  try{
    canvas.getContext('2d').drawImage(img,0,0,canvas.width,canvas.height)
    const png=await new Promise(resolve=>canvas.toBlob(resolve,'image/png'))
    if(!png||png.size>limits.image)throw new Error('encode')
    return png
  }finally{canvas.width=canvas.height=0}
}
const bytesLimit=limits.image
const photoName=name=>/\.(png|jpe?g|webp|gif|avif|heic|heif|bmp)$/i.test(name)
const picture=f=>!f.fromFiles&&(/^image\/(png|jpeg|jpg|webp|gif|avif|heic|heif|bmp)$/i.test(f.type)||photoName(f.name))
let photos=[], selected=0, previewVersion=0, preparing=false
async function decoded(file,fn){
  const img=new Image(),url=URL.createObjectURL(file)
  try{
    await new Promise((ok,fail)=>{img.onload=ok;img.onerror=fail;img.src=url})
    return await fn(img)
  }finally{img.removeAttribute('src');URL.revokeObjectURL(url)}
}
function pasteSource(file){
  return directPhotos.has(file)?file:decoded(file,img=>asPNG(file,img))
}
async function packCopy(file,data){
  const frame=await pasteSource(file)
  data.previewBytes=frame.size
  data.name=photoName(file.name)?file.name:'Photo.'+file.type.split('/')[1]
  // 即使应用需要缩小的静态图，文件夹粘贴也保留所选文件的完整字节。
  return frame===file?file:new Blob([frame,file],{type:'application/octet-stream'})
}
async function packImages(data){
  const parts=[]
  for(const file of photos){
    note('正在准备图片 '+(parts.length+1)+' / '+photos.length+'…')
    const part=await pasteSource(file)
    parts.push(part)
  }
  if(parts.length>1)data.sizes=parts.map(p=>p.size).join(',')
  return parts.length===1?parts[0]:new Blob(parts,{type:'application/octet-stream'})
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
  Array.from(strip.children).forEach((el,i)=>{el.lastChild.textContent=i+1;bindUI(el,'第 '+(i+1)+' 张','aria-label')})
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
    const w=img.naturalWidth,h=img.naturalHeight
    if(w<=4096&&h<=4096&&w*h<=limits.pixels){
      const sig=new Uint8Array(await file.slice(0,4).arrayBuffer())
      if((sig[0]===255&&sig[1]===216&&sig[2]===255)||
         (sig[0]===137&&sig[1]===80&&sig[2]===78&&sig[3]===71))directPhotos.add(file)
    }
    const scale=Math.min(1,220/Math.max(w,h))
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
  show('upload',true)
  show('readyFile',!!first)
  const images=!!first&&list.every(picture)
  fileList(images?[]:list)
  show('selectionHint',images&&list.length>limits.paste)
  label('selectionHint','可发送全部原图。直接粘贴请选 10 张以内。')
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
  many?label('filename',description):userText($('filename'),description)
  label('upload',retryFile===first?'重试未完成项':images?(many?'发送全部原图':'发送原图'):'发送到电脑')
  if(!preparing)return
  let failed=false
  for(let i=0;i<list.length;i++){
    const img=many?new Image():preview
    if(many){
      const item=document.createElement('button')
      item.type='button'
      bindUI(item,'第 '+(i+1)+' 张','aria-label')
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
  many?label('filename',description):userText($('filename'),description)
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
  if(files.length>(images?limits.originals:limits.files)){note(images?'一次最多 20 张，请分批选择':'一次最多 10 个文件，请分批选择',true);return}
  if(files.some(f=>!f.size)){note('无法发送空文件，请重新选择',true);return}
  if(files.some(f=>f.size>(images?bytesLimit:limits.file))){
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
