import os,subprocess,time,win32gui as w,win32con as c,win32clipboard as clip
from pathlib import Path
def activate_window(h):
    import win32api as api,pywintypes
    if w.GetForegroundWindow()!=h:
        try:w.SetForegroundWindow(h)
        except pywintypes.error:pass
        if w.GetForegroundWindow()!=h:
            w.SetWindowPos(h,c.HWND_TOPMOST,0,0,0,0,c.SWP_NOMOVE|c.SWP_NOSIZE)
            rect=w.GetWindowRect(h)
            pt=((rect[0]+rect[2])//2,rect[1]+18)
            old=api.GetCursorPos()
            for _ in range(40):
                w.PumpWaitingMessages()
                if w.WindowFromPoint(pt)==h:break
                time.sleep(.025)
            else:raise RuntimeError("test window obscured")
            api.SetCursorPos(pt)
            api.mouse_event(c.MOUSEEVENTF_LEFTDOWN,0,0)
            api.mouse_event(c.MOUSEEVENTF_LEFTUP,0,0)
            for _ in range(20):
                w.PumpWaitingMessages()
                time.sleep(.01)
            api.SetCursorPos(old)
            w.SetWindowPos(h,c.HWND_NOTOPMOST,0,0,0,0,c.SWP_NOMOVE|c.SWP_NOSIZE)
            w.PumpWaitingMessages()
    for _ in range(15):
        w.PumpWaitingMessages()
        time.sleep(.01)
    assert w.GetForegroundWindow()==h, w.GetClassName(w.GetForegroundWindow())
def focus(h):
    activate_window(h)
    w.SetFocus(h)
def editor():
    h=w.CreateWindowEx(0,'Edit','',c.WS_OVERLAPPEDWINDOW|c.WS_VISIBLE|c.ES_MULTILINE,80,80,470,190,0,0,0,None)
    focus(h)
    return h
if __name__=='__main__':
    repo=Path(__file__).resolve().parents[1]
    binary=repo/'.checks/input.test.exe'
    binary.parent.mkdir(exist_ok=True)
    subprocess.run(['go','test','-c','-o',str(binary)],cwd=repo,check=True)
    h=editor()
    # 让编辑框在第四次粘贴后继续处理 250 ms，模拟处理期间另一个程序复制。
    pasted=0
    def receive(hwnd,msg,wp,lp):
        global pasted
        result=w.CallWindowProc(original,hwnd,msg,wp,lp)
        if msg==c.WM_PASTE:
            pasted+=1
            if pasted==4:time.sleep(.25)
        return result
    original=w.SetWindowLong(h,c.GWL_WNDPROC,receive)
    try:
        p=subprocess.Popen([str(binary),'-test.run','TestDesktop','-test.v'],env=dict(os.environ,LIGHT_HWND=str(h)))
        while p.poll() is None:
            w.PumpWaitingMessages()
            time.sleep(.01)
        assert p.returncode==0
        assert w.GetWindowText(h).replace('\r\n','\n')=='验验验验语音输入 Voice 42\n第二行 🐾',repr(w.GetWindowText(h))
        print('PASS windows native edit + target lock')
    finally:
        w.DestroyWindow(h)
