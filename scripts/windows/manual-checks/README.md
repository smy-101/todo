# Windows 实机手工检查助手

`uia.ps1` 是在真实 Windows 上驱动 Todo 做手工清单的共用助手（Windows PowerShell 5.1 + UIA）：
窗口枚举、UIA 树转储 / 查找、`ValuePattern` 写入、SendKeys、鼠标点击、截图、`Shell_NotifyIconGetRect`、
外部 `RegisterHotKey` 探测、`WM_SETTINGCHANGE` 广播、首启 device id 读取。票 14 的实机验证用它完成，
记录在 `.scratch/v1/issues/14-windows-installer-performance-checklist.md`。

## 用法

```powershell
# 从 WSL 调用：脚本放 Windows 本地目录（如 %TEMP%\todo-check\），用 -File 执行并包 timeout
. "$PSScriptRoot\uia.ps1"
$started = Start-Todo -ExePath "$env:LOCALAPPDATA\Programs\Todo\Todo.exe" -LogDir "$PSScriptRoot\logs"
Focus-Window -hWnd $started.Main.Handle
Send-Keys "^2"                       # Ctrl+2
$edit = Find-Uia -Root (Get-UiaRoot -hWnd $started.Main.Handle) -Name '新任务标题' -ControlType Edit
Set-UiaValue -Element $edit -Text '测试任务'   # 绕过输入法写中文
Dump-UiaTree -Root (Get-UiaRoot -hWnd $started.Main.Handle) -WithRect
Save-Screenshot -Path .\shot.png -Window $started.Main
Stop-Todo
```

从 WSL 侧：`timeout 180 /mnt/c/Windows/System32/WindowsPowerShell/v1.0/powershell.exe -NoProfile -ExecutionPolicy Bypass -File C:\...\check.ps1`。

## 这次踩到的坑（都已做进助手或需要注意）

- **BOM**：含中文的 .ps1 必须带 UTF-8 BOM，Windows PowerShell 5.1 否则按 ANSI 读，中文字节会吃掉引号。
- **GUI 进程不能继承 interop 管道**：从 WSL 调用时 `Diagnostics.Process.Start` 起的 Todo 会抓住 bash 的
  stdout/stderr，调用挂到进程退出。`Start-Todo` 用 WMI `Win32_Process.Create`（需要日志时经 `cmd /c` 把
  stderr 重定向到文件）。`scripts/windows/verify-first-run.ps1` 自己会结束进程，不受影响。
- **全局热键占用**：本机 Ctrl+1/2/3 已被别的进程注册（`Test-HotkeyTaken` 返回 1409），SendKeys 永远到不了
  窗口；验证这类组合键用 `Send-PostedChord`（按住 Ctrl 并向 `MyGoSurface` 直接投递 `WM_KEYDOWN`）。
- **窗口被别的置顶窗口盖住**：主屏被 PixPin 的贴图盖满时鼠标点不到应用窗口，`Click-Element` 会在点击前
  确认落点属于目标进程，否则抛错；需要点击时用 `Move-Window` 把窗口挪到没被盖住的屏幕区域。
- **点任务行要点行内标题文字**：ListItem 的矩形中心落在行内的「截止日」按钮上，焦点给了按钮后 Space 会
  被按钮吃掉（mygo 规则：聚焦的可点击元素先于窗口快捷键处理 Space）。
- **回收站视图不是 List**：它用 `Row + Text` 渲染，UIA 读 `Text` 而不是 `ListItem`。
- **输入法中文模式**：SendKeys 的 ASCII 字母会进拼音组合框；写文本用 `ValuePattern`，系统保存对话框的
  文件名框用向 Edit 投递 `WM_CHAR`（`WM_SETTEXT` 会被对话框忽略）。
- **UIA 轮询要慢**：紧轮询（约 2,700 次/s）会让 mygo 的可访问性提供者线性吃内存（约 1.1 KB / 请求，
  不回落）并占用约 0.6 核；等界面变化时至少间隔 50–100 ms 再读。
- **托盘图标 uID**：是 mygo 对 `TrayOptions.ID` 的 FNV-1a 32 位哈希再置最高位（`Get-TrayNumber`），
  hWnd 是隐藏的 `MyGoApp` 窗口；图标在 Win11 溢出区时 API 照样返回矩形。
- **菜单栏**：是原生 Win32 菜单，UIA 树里没有；`Get-MenuItems` 枚举、`Open-WindowMenu` 点击、
  `Get-PopupMenuItems`（带超时的 `MN_GETHMENU`）读弹出菜单。窗口在负坐标副屏时下拉菜单会弹到主屏
  （mygo 问题），点菜单栏前先把窗口放回主屏。
