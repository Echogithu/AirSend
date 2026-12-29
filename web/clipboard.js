'use strict'
// 文字交给输入框原生粘贴，系统交付的图片走照片预览流程。
function setupClipboard(){
  draft.onpaste=event=>{
    const files=event.clipboardData?.files
    if(!files?.length)return
    event.preventDefault()
    if(busy||preparing)note('请等当前操作完成后再粘贴',true)
    else selectFiles(files)
  }
}
