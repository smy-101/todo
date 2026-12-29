<#
.SYNOPSIS
Windows 实机手工检查的共用助手：进程窗口枚举、UIA 树转储与查找、ValuePattern 写入、截图、
全局热键探测、托盘图标定位、WM_SETTINGCHANGE 广播。
.DESCRIPTION
在检查脚本里点源本文件（`. <路径>\uia.ps1`）后调用下面的函数。需要 Windows PowerShell 5.1
（UIAutomationClient / UIAutomationTypes / System.Drawing / System.Windows.Forms）。文件带 UTF-8 BOM：
Windows PowerShell 5.1 对无 BOM 的脚本按 ANSI 读，中文标签会乱码。

约定：返回 UIA 元素的函数在找不到时返回 $null，由调用方决定是否算失败；需要按键的函数用
SendKeys（SendInput），因此目标窗口必须在前台——先 Focus-Window。
#>

[Console]::OutputEncoding = [Text.Encoding]::UTF8
$OutputEncoding = [Text.Encoding]::UTF8
Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName System.Windows.Forms

if (-not ('TodoCheck.Native' -as [type])) {
	Add-Type -Namespace TodoCheck -Name Native -MemberDefinition @'
[DllImport("user32.dll", SetLastError = true)] public static extern bool RegisterHotKey(IntPtr hWnd, int id, uint fsModifiers, uint vk);
[DllImport("user32.dll", SetLastError = true)] public static extern bool UnregisterHotKey(IntPtr hWnd, int id);
[DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr hWnd);
[DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
[DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr hWnd, int cmd);
[DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr hWnd);
[DllImport("user32.dll")] public static extern bool IsIconic(IntPtr hWnd);
[DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern int GetClassName(IntPtr hWnd, System.Text.StringBuilder sb, int max);
[DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern int GetWindowText(IntPtr hWnd, System.Text.StringBuilder sb, int max);
[DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr hWnd, out uint pid);
[DllImport("user32.dll")] public static extern int GetWindowLong(IntPtr hWnd, int index);
[DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr hWnd, out RECT rect);
[DllImport("user32.dll")] public static extern bool EnumWindows(EnumProc cb, IntPtr lParam);
[DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern IntPtr SendMessageTimeout(IntPtr hWnd, uint msg, IntPtr wParam, string lParam, uint flags, uint timeout, out IntPtr result);
[DllImport("user32.dll")] public static extern uint GetDpiForSystem();
[DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
[DllImport("user32.dll")] public static extern void mouse_event(uint flags, uint dx, uint dy, uint data, UIntPtr extra);
[DllImport("user32.dll")] public static extern IntPtr GetMenu(IntPtr hWnd);
[DllImport("user32.dll")] public static extern IntPtr GetSubMenu(IntPtr hMenu, int pos);
[DllImport("user32.dll")] public static extern int GetMenuItemCount(IntPtr hMenu);
[DllImport("user32.dll")] public static extern int GetMenuItemID(IntPtr hMenu, int pos);
[DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern int GetMenuStringW(IntPtr hMenu, uint id, System.Text.StringBuilder sb, int max, uint flags);
[DllImport("user32.dll")] public static extern bool GetMenuBarInfo(IntPtr hWnd, int idObject, int idItem, ref MENUBARINFO mbi);
[DllImport("user32.dll")] public static extern IntPtr SendMessageW(IntPtr hWnd, uint msg, IntPtr wParam, IntPtr lParam);
[DllImport("user32.dll")] public static extern bool PostMessageW(IntPtr hWnd, uint msg, IntPtr wParam, IntPtr lParam);
[DllImport("user32.dll")] public static extern IntPtr SendMessageTimeoutW(IntPtr hWnd, uint msg, IntPtr wParam, IntPtr lParam, uint flags, uint timeout, out IntPtr result);
[DllImport("user32.dll")] public static extern void keybd_event(byte vk, byte scan, uint flags, UIntPtr extra);
[DllImport("user32.dll")] public static extern uint MapVirtualKeyW(uint code, uint type);
[DllImport("user32.dll")] public static extern bool AttachThreadInput(uint from, uint to, bool attach);
[DllImport("kernel32.dll")] public static extern uint GetCurrentThreadId();
[DllImport("user32.dll")] public static extern bool BringWindowToTop(IntPtr hWnd);
[DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr hWnd, IntPtr after, int x, int y, int cx, int cy, uint flags);
[DllImport("user32.dll")] public static extern IntPtr WindowFromPoint(POINT p);
[StructLayout(LayoutKind.Sequential)] public struct POINT { public int X; public int Y; }
[DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern IntPtr FindWindowExW(IntPtr parent, IntPtr after, string cls, string title);
[DllImport("user32.dll")] public static extern bool EnumChildWindows(IntPtr parent, EnumProc cb, IntPtr lParam);
public delegate bool EnumProc(IntPtr hWnd, IntPtr lParam);
[StructLayout(LayoutKind.Sequential)] public struct RECT { public int Left; public int Top; public int Right; public int Bottom; }
[StructLayout(LayoutKind.Sequential)] public struct NOTIFYICONIDENTIFIER { public uint cbSize; public IntPtr hWnd; public uint uID; public Guid guidItem; }
[StructLayout(LayoutKind.Sequential)] public struct MENUBARINFO { public int cbSize; public RECT rcBar; public IntPtr hMenu; public IntPtr hwndMenu; public uint focusFlags; }
'@
}
if (-not ('TodoCheck.Shell' -as [type])) {
	Add-Type -Namespace TodoCheck -Name Shell -MemberDefinition @'
[DllImport("shell32.dll")] public static extern int Shell_NotifyIconGetRect(ref NOTIFYICONIDENTIFIER id, out RECT rect);
[StructLayout(LayoutKind.Sequential)] public struct RECT { public int Left; public int Top; public int Right; public int Bottom; }
[StructLayout(LayoutKind.Sequential)] public struct NOTIFYICONIDENTIFIER { public uint cbSize; public IntPtr hWnd; public uint uID; public Guid guidItem; }
'@
}

# Get-ProcessWindows 列出进程的顶层窗口及样式位（Style / ExStyle 为十六进制）。
function Get-ProcessWindows {
	param([Parameter(Mandatory = $true)][int]$TargetProcessId)
	$list = New-Object System.Collections.ArrayList
	$callback = [TodoCheck.Native+EnumProc]{
		param($hWnd, $lParam)
		$owner = [uint32]0
		$null = [TodoCheck.Native]::GetWindowThreadProcessId($hWnd, [ref]$owner)
		if ($owner -eq $TargetProcessId) {
			$title = New-Object Text.StringBuilder 512
			$null = [TodoCheck.Native]::GetWindowText($hWnd, $title, 512)
			$class = New-Object Text.StringBuilder 256
			$null = [TodoCheck.Native]::GetClassName($hWnd, $class, 256)
			$rect = New-Object TodoCheck.Native+RECT
			$null = [TodoCheck.Native]::GetWindowRect($hWnd, [ref]$rect)
			$null = $list.Add([pscustomobject]@{
				Handle = [IntPtr]$hWnd
				Title = $title.ToString()
				Class = $class.ToString()
				Visible = [TodoCheck.Native]::IsWindowVisible($hWnd)
				Minimized = [TodoCheck.Native]::IsIconic($hWnd)
				Style = [TodoCheck.Native]::GetWindowLong($hWnd, -16)
				ExStyle = [TodoCheck.Native]::GetWindowLong($hWnd, -20)
				Left = $rect.Left; Top = $rect.Top
				Width = $rect.Right - $rect.Left; Height = $rect.Bottom - $rect.Top
			})
		}
		return $true
	}
	$null = [TodoCheck.Native]::EnumWindows($callback, [IntPtr]::Zero)
	return $list
}

# Get-TodoWindows 列出名为 Todo 的进程（或 -ProcessName 指定的）的窗口。
function Get-TodoWindows {
	param([string]$ProcessName = 'Todo')
	$procs = @(Get-Process -Name $ProcessName -ErrorAction SilentlyContinue)
	if ($procs.Count -eq 0) { return @() }
	$procs | ForEach-Object { Get-ProcessWindows -TargetProcessId $_.Id }
}

# Start-Todo 启动 exe 并等主窗口出现，返回 @{ Process; Main; Seconds }。
# 进程用 WMI 的 Win32_Process.Create 创建：它由 WMI 服务主机启动，不继承本脚本的句柄——用
# Diagnostics.Process.Start 起的 GUI 进程会继承调用者的 stdout / stderr，从 WSL 调用时
# 管道就一直在它手里，bash 要等到 GUI 退出才返回。
# -LocalAppData 用一个目录顶替子进程的 %LOCALAPPDATA%（隔离的数据目录）；-LogDir 给出时，
# 进程经 cmd 启动并把 stdout / stderr 重定向到该目录的 todo-out.log / todo-err.log（应用的
# log.Printf 诊断都在 stderr），Todo 进程按 exe 路径认领，所以每次只启动一个实例。
function Start-Todo {
	param([Parameter(Mandatory = $true)][string]$ExePath, [int]$TimeoutSeconds = 30, [string]$LocalAppData = '', [string]$LogDir = '')
	$ExePath = (Resolve-Path -LiteralPath $ExePath).Path
	$known = @((Get-Process -Name Todo -ErrorAction SilentlyContinue).Id)
	$arguments = @{ CommandLine = '"' + $ExePath + '"' }
	if ($LogDir) {
		if (-not (Test-Path -LiteralPath $LogDir)) { $null = New-Item -ItemType Directory -Force -Path $LogDir }
		$arguments.CommandLine = 'cmd.exe /c ""' + $ExePath + '" > "' + (Join-Path $LogDir 'todo-out.log') + '" 2> "' + (Join-Path $LogDir 'todo-err.log') + '""'
	}
	if ($LocalAppData) {
		# WMI 的 EnvironmentVariables 整体替换环境，所以把当前环境原样带上，只换 LOCALAPPDATA。
		$variables = @(Get-ChildItem env: | ForEach-Object {
			if ($_.Name -ieq 'LOCALAPPDATA') { 'LOCALAPPDATA=' + $LocalAppData } else { $_.Name + '=' + $_.Value }
		})
		$startup = New-CimInstance -ClassName Win32_ProcessStartup -ClientOnly -Property @{ EnvironmentVariables = [string[]]$variables; ShowWindow = [uint16]1 }
		$arguments.ProcessStartupInformation = $startup
	}
	$created = Invoke-CimMethod -ClassName Win32_Process -MethodName Create -Arguments $arguments
	if ($created.ReturnValue -ne 0) { throw ("Win32_Process.Create 失败：ReturnValue={0}" -f $created.ReturnValue) }
	$clock = [Diagnostics.Stopwatch]::StartNew()
	$process = $null
	do {
		Start-Sleep -Milliseconds 100
		$process = Get-Process -Name Todo -ErrorAction SilentlyContinue | Where-Object { $known -notcontains $_.Id -and $_.Path -eq $ExePath } | Select-Object -First 1
	} while ($null -eq $process -and $clock.Elapsed.TotalSeconds -lt $TimeoutSeconds)
	if ($null -eq $process) { throw ("等了 {0} 秒没有看到 {1} 的进程" -f $TimeoutSeconds, $ExePath) }
	$main = $null
	do {
		Start-Sleep -Milliseconds 100
		$main = Get-ProcessWindows -TargetProcessId $process.Id | Where-Object { $_.Title -eq 'Todo' -and $_.Visible } | Select-Object -First 1
	} while ($null -eq $main -and -not $process.HasExited -and $clock.Elapsed.TotalSeconds -lt $TimeoutSeconds)
	if ($null -eq $main) { throw ("等了 {0} 秒主窗口没有出现" -f $TimeoutSeconds) }
	$clock.Stop()
	return [pscustomobject]@{ Process = $process; Main = $main; Seconds = $clock.Elapsed.TotalSeconds }
}

# Stop-Todo 结束所有 Todo 进程（应用关闭主窗口只是隐藏，托盘常驻）。
function Stop-Todo {
	param([string]$ProcessName = 'Todo')
	Get-Process -Name $ProcessName -ErrorAction SilentlyContinue | Stop-Process -Force
	Start-Sleep -Milliseconds 500
}

# Focus-Window 把窗口还原并带到前台（Send-Keys 的前提）。直接 SetForegroundWindow 被前台锁拒绝时，
# 先把本线程的输入队列挂到当前前台线程上再试；仍不是前台就抛错，免得按键发到别的窗口去。
function Focus-Window {
	param([Parameter(Mandatory = $true)]$hWnd)
	$hWnd = [IntPtr]$hWnd
	if ([TodoCheck.Native]::IsIconic($hWnd)) { $null = [TodoCheck.Native]::ShowWindow($hWnd, 9) }
	$null = [TodoCheck.Native]::SetForegroundWindow($hWnd)
	Start-Sleep -Milliseconds 400
	if ([TodoCheck.Native]::GetForegroundWindow() -ne $hWnd) {
		$foreground = [TodoCheck.Native]::GetForegroundWindow()
		$owner = [uint32]0
		$foregroundThread = [TodoCheck.Native]::GetWindowThreadProcessId($foreground, [ref]$owner)
		$currentThread = [TodoCheck.Native]::GetCurrentThreadId()
		$attached = $foregroundThread -ne 0 -and $foregroundThread -ne $currentThread -and [TodoCheck.Native]::AttachThreadInput($currentThread, $foregroundThread, $true)
		try {
			$null = [TodoCheck.Native]::BringWindowToTop($hWnd)
			$null = [TodoCheck.Native]::SetForegroundWindow($hWnd)
		} finally {
			if ($attached) { $null = [TodoCheck.Native]::AttachThreadInput($currentThread, $foregroundThread, $false) }
		}
		Start-Sleep -Milliseconds 400
	}
	if ([TodoCheck.Native]::GetForegroundWindow() -ne $hWnd) {
		throw ('无法把窗口 {0} 带到前台（前台锁），不发按键' -f $hWnd)
	}
	return $true
}

# Get-ChildWindow 找父窗口下类名匹配的第一个子窗口（mygo 的内容窗口是主窗口的 MyGoSurface 子窗口）。
function Get-ChildWindow {
	param([Parameter(Mandatory = $true)]$Parent, [Parameter(Mandatory = $true)][string]$Class)
	return [TodoCheck.Native]::FindWindowExW([IntPtr]$Parent, [IntPtr]::Zero, $Class, $null)
}

# Send-PostedChord 把「Ctrl + Vk」直接投递给 mygo 的内容窗口：本机 Ctrl+1 / 2 / 3 被别的进程注册成了全局热键
# （RegisterHotKey 返回 1409），系统会把它们吞掉，SendKeys 永远到不了窗口。Ctrl 用 keybd_event 按住，
# 应用读 GetKeyState 时才看得到；WM_KEYDOWN / WM_KEYUP 用 PostMessage 发到 -SurfaceHwnd。
function Send-PostedChord {
	param([Parameter(Mandatory = $true)]$SurfaceHwnd, [Parameter(Mandatory = $true)][byte]$Vk, [int]$SettleMilliseconds = 800)
	$scan = [byte]([TodoCheck.Native]::MapVirtualKeyW($Vk, 0) -band 0xFF)
	[TodoCheck.Native]::keybd_event(0x11, 0x1D, 0, [UIntPtr]::Zero)
	Start-Sleep -Milliseconds 150
	try {
		$null = [TodoCheck.Native]::PostMessageW([IntPtr]$SurfaceHwnd, 0x100, [IntPtr]$Vk, [IntPtr](1 -bor ($scan -shl 16)))
		Start-Sleep -Milliseconds 100
		$null = [TodoCheck.Native]::PostMessageW([IntPtr]$SurfaceHwnd, 0x101, [IntPtr]$Vk, [IntPtr](1 -bor ($scan -shl 16) -bor (1 -shl 30) -bor (1 -shl 31)))
	} finally {
		Start-Sleep -Milliseconds 100
		[TodoCheck.Native]::keybd_event(0x11, 0x1D, 2, [UIntPtr]::Zero)
	}
	Start-Sleep -Milliseconds $SettleMilliseconds
}

# Send-Keys 向前台窗口发键（SendKeys 语法，如 "^2"、"~"、"+"），之后稍等界面稳定。
function Send-Keys {
	param([Parameter(Mandatory = $true)][string]$Keys, [int]$SettleMilliseconds = 600)
	[System.Windows.Forms.SendKeys]::SendWait($Keys)
	Start-Sleep -Milliseconds $SettleMilliseconds
}

# Get-UiaRoot 取窗口的 UIA 根元素。
function Get-UiaRoot {
	param([Parameter(Mandatory = $true)]$hWnd)
	return [System.Windows.Automation.AutomationElement]::FromHandle([IntPtr]$hWnd)
}

# Get-UiaElements 枚举 root 下全部后代（Raw 视图），按深度优先；每项带 Depth。
function Get-UiaElements {
	param([Parameter(Mandatory = $true)]$Root)
	$walker = [System.Windows.Automation.TreeWalker]::RawViewWalker
	$out = New-Object System.Collections.ArrayList
	$stack = New-Object System.Collections.Stack
	$stack.Push([pscustomobject]@{ El = $Root; Depth = 0 })
	while ($stack.Count -gt 0) {
		$pair = $stack.Pop()
		$el, $depth = $pair.El, $pair.Depth
		$null = $out.Add([pscustomobject]@{ Element = $el; Depth = $depth })
		$siblings = New-Object System.Collections.ArrayList
		$child = $walker.GetFirstChild($el)
		while ($null -ne $child) { $null = $siblings.Add($child); $child = $walker.GetNextSibling($child) }
		for ($i = $siblings.Count - 1; $i -ge 0; $i--) { $stack.Push([pscustomobject]@{ El = $siblings[$i]; Depth = ($depth + 1) }) }
	}
	return $out
}

# Get-UiaPatternStates 汇总元素支持的常用模式及其值：V=Value、T=Toggle、I=Invoke、E=ExpandCollapse、S=SelectionItem、Of=Offscreen。
function Get-UiaPatternStates {
	param([Parameter(Mandatory = $true)]$Element)
	$parts = New-Object System.Collections.ArrayList
	try {
		if ($Element.Current.IsOffscreen) { $null = $parts.Add('offscreen') }
		if ($Element.TryGetPattern([System.Windows.Automation.ValuePattern]::Pattern, [ref]$p)) {
			$null = $parts.Add('Value="' + $p.Current.Value + '"')
		}
		if ($Element.TryGetPattern([System.Windows.Automation.TogglePattern]::Pattern, [ref]$p)) {
			$null = $parts.Add('Toggle=' + $p.Current.ToggleState)
		}
		if ($Element.TryGetPattern([System.Windows.Automation.InvokePattern]::Pattern, [ref]$p)) { $null = $parts.Add('Invoke') }
		if ($Element.TryGetPattern([System.Windows.Automation.ExpandCollapsePattern]::Pattern, [ref]$p)) {
			$null = $parts.Add('Expand=' + $p.Current.ExpandCollapseState)
		}
		if ($Element.TryGetPattern([System.Windows.Automation.SelectionItemPattern]::Pattern, [ref]$p)) {
			$null = $parts.Add('Selected=' + $p.Current.IsSelected)
		}
	} catch { }
	return ($parts -join ' ')
}

# Format-UiaElement 是转储里的一行：缩进、类型、名称、AutomationId、类名、矩形、模式。
function Format-UiaElement {
	param([Parameter(Mandatory = $true)]$Element, [int]$Depth = 0, [switch]$WithRect)
	$c = $Element.Current
	$line = ('{0}{1} name="{2}" id="{3}" class="{4}"' -f (' ' * ($Depth * 2)), $c.ControlType.ProgrammaticName.Replace('ControlType.', ''), $c.Name, $c.AutomationId, $c.ClassName)
	if ($WithRect) {
		$r = $c.BoundingRectangle
		$line += (' rect=({0},{1})-({2},{3})' -f [int]$r.Left, [int]$r.Top, [int]$r.Right, [int]$r.Bottom)
	}
	$states = Get-UiaPatternStates -Element $Element
	if ($states) { $line += ' [' + $states + ']' }
	return $line
}

# Dump-UiaTree 逐行打印 root 下的全部元素。
function Dump-UiaTree {
	param([Parameter(Mandatory = $true)]$Root, [int]$MaxCount = 2000, [switch]$WithRect)
	foreach ($item in (Get-UiaElements -Root $Root)) {
		if ($item.Depth -eq 0) { continue }
		if ($item.Depth -gt $MaxCount) { break }
		Format-UiaElement -Element $item.Element -Depth $item.Depth -WithRect:$WithRect
	}
}

# Find-UiaElements 按名称（精确）与控件类型（如 Edit、Button、ListItem、Text）查找，全部返回。
function Find-UiaElements {
	param([Parameter(Mandatory = $true)]$Root, [string]$Name = '', [string]$ControlType = '', [string]$Like = '', [string]$AutomationId = '')
	$conditions = New-Object System.Collections.ArrayList
	if ($Name) { $null = $conditions.Add((New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::NameProperty, $Name))) }
	if ($ControlType) {
		$type = [System.Windows.Automation.ControlType]::$ControlType
		$null = $conditions.Add((New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::ControlTypeProperty, $type)))
	}
	if ($AutomationId) {
		$null = $conditions.Add((New-Object System.Windows.Automation.PropertyCondition([System.Windows.Automation.AutomationElement]::AutomationIdProperty, $AutomationId)))
	}
	$condition = if ($conditions.Count -eq 0) { [System.Windows.Automation.Condition]::TrueCondition } elseif ($conditions.Count -eq 1) { $conditions[0] } else { New-Object System.Windows.Automation.AndCondition([System.Windows.Automation.Condition[]]$conditions.ToArray()) }
	$found = $Root.FindAll([System.Windows.Automation.TreeScope]::Descendants, $condition)
	$result = @($found | ForEach-Object { $_ })
	if ($Like) { $result = @($result | Where-Object { $_.Current.Name -like $Like }) }
	return $result
}

# Find-Uia 返回第一个匹配元素，找不到返回 $null。
function Find-Uia {
	param([Parameter(Mandatory = $true)]$Root, [string]$Name = '', [string]$ControlType = '', [string]$Like = '', [string]$AutomationId = '')
	$all = Find-UiaElements -Root $Root -Name $Name -ControlType $ControlType -Like $Like -AutomationId $AutomationId
	if ($all.Count -eq 0) { return $null }
	return $all[0]
}

# Set-UiaValue 用 ValuePattern 写入文本（绕过输入法）。
function Set-UiaValue {
	param([Parameter(Mandatory = $true)]$Element, [Parameter(Mandatory = $true)][string]$Text)
	$pattern = $Element.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern)
	$pattern.SetValue($Text)
}

# Invoke-Uia 调用 InvokePattern。
function Invoke-Uia {
	param([Parameter(Mandatory = $true)]$Element)
	$Element.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke()
}

# Get-WindowStyleNames 把样式位翻译成可读名字（判断无边框 / 置顶）。
function Get-WindowStyleNames {
	param([Parameter(Mandatory = $true)]$Window)
	$names = New-Object System.Collections.ArrayList
	if ($Window.Style -band 0x00C00000) { $null = $names.Add('WS_CAPTION') }
	if ($Window.Style -band 0x00080000) { $null = $names.Add('WS_BORDER') }
	if ($Window.Style -band 0x00CF0000) { $null = $names.Add('WS_THICKFRAME') }
	if ($Window.Style -band 0x10000000) { $null = $names.Add('WS_VISIBLE') }
	if ($Window.Style -band 0x80000000) { $null = $names.Add('WS_POPUP') }
	if ($Window.ExStyle -band 0x00000008) { $null = $names.Add('WS_EX_TOPMOST') }
	if ($Window.ExStyle -band 0x00080000) { $null = $names.Add('WS_EX_TOOLWINDOW') }
	if ($Window.ExStyle -band 0x00040000) { $null = $names.Add('WS_EX_APPWINDOW') }
	if ($Window.ExStyle -band 0x08000000) { $null = $names.Add('WS_EX_NOACTIVATE') }
	return ($names -join ' | ')
}

# Save-Screenshot 截全屏（省略 -Window）或某窗口的矩形区域，存成 PNG，返回文件信息。
function Save-Screenshot {
	param([Parameter(Mandatory = $true)][string]$Path, $Window)
	$bmp = $null
	try {
		if ($null -ne $Window) {
			$w = [Math]::Max(1, $Window.Width); $h = [Math]::Max(1, $Window.Height)
			$bmp = New-Object Drawing.Bitmap $w, $h
			$g = [Drawing.Graphics]::FromImage($bmp)
			$g.CopyFromScreen($Window.Left, $Window.Top, 0, 0, $bmp.Size)
			$g.Dispose()
		} else {
			$bounds = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
			$bmp = New-Object Drawing.Bitmap $bounds.Width, $bounds.Height
			$g = [Drawing.Graphics]::FromImage($bmp)
			$g.CopyFromScreen($bounds.Left, $bounds.Top, 0, 0, $bmp.Size)
			$g.Dispose()
		}
		$dir = Split-Path -Parent $Path
		if ($dir -and -not (Test-Path -LiteralPath $dir)) { $null = New-Item -ItemType Directory -Force -Path $dir }
		$bmp.Save($Path, [Drawing.Imaging.ImageFormat]::Png)
	} finally {
		if ($null -ne $bmp) { $bmp.Dispose() }
	}
	return (Get-Item -LiteralPath $Path)
}

# Get-PixelArgb 读取截图里某点的颜色（ARGB），用于亮 / 暗对比。
function Get-PixelArgb {
	param([Parameter(Mandatory = $true)][string]$Path, [int]$X, [int]$Y)
	$bmp = [Drawing.Bitmap]::FromFile($Path)
	try { return $bmp.GetPixel($X, $Y).ToArgb() } finally { $bmp.Dispose() }
}

# Test-HotkeyTaken 从本进程试着注册全局热键：已被别的进程注册时返回 1409（ERROR_HOTKEY_ALREADY_REGISTERED）。
# Modifiers: Alt=1 Ctrl=2 Shift=4 Win=8；Vk 为虚拟键码（Space=0x20，K=0x4B）。
function Test-HotkeyTaken {
	param([Parameter(Mandatory = $true)][uint32]$Modifiers, [Parameter(Mandatory = $true)][uint32]$Vk)
	$ok = [TodoCheck.Native]::RegisterHotKey([IntPtr]::Zero, 0x14, $Modifiers, $Vk)
	if ($ok) {
		$null = [TodoCheck.Native]::UnregisterHotKey([IntPtr]::Zero, 0x14)
		return [pscustomobject]@{ Registered = $true; ErrorCode = 0 }
	}
	return [pscustomobject]@{ Registered = $false; ErrorCode = [Runtime.InteropServices.Marshal]::GetLastWin32Error() }
}

# Get-TrayIconRect 用 Shell_NotifyIconGetRect 查托盘图标的位置；hWnd 是注册它的窗口，uID 是图标 id。
function Get-TrayIconRect {
	param([Parameter(Mandatory = $true)]$hWnd, [uint32]$UId = 1)
	$id = New-Object TodoCheck.Shell+NOTIFYICONIDENTIFIER
	$id.cbSize = [uint32][Runtime.InteropServices.Marshal]::SizeOf([type][TodoCheck.Shell+NOTIFYICONIDENTIFIER])
	$id.hWnd = [IntPtr]$hWnd
	$id.uID = $UId
	$id.guidItem = [Guid]::Empty
	$rect = New-Object TodoCheck.Shell+RECT
	$hr = [TodoCheck.Shell]::Shell_NotifyIconGetRect([ref]$id, [ref]$rect)
	return [pscustomobject]@{ HResult = ('0x{0:X}' -f $hr); Left = $rect.Left; Top = $rect.Top; Right = $rect.Right; Bottom = $rect.Bottom }
}

# Get-TrayNumber 是 mygo 给托盘图标编号的方式：TrayOptions.ID 字符串的 FNV-1a 32 位哈希，最高位置 1
# （mygo internal/windows trayNumber）。
function Get-TrayNumber {
	param([Parameter(Mandatory = $true)][string]$Id)
	$hash = [long]2166136261
	foreach ($b in [Text.Encoding]::UTF8.GetBytes($Id)) {
		# 全程 int64：uint32 的乘法在 PowerShell 里会升成 double，超过 2^53 就丢精度。
		$hash = ((($hash -bxor [long]$b) * 16777619L) -band 0xFFFFFFFFL)
	}
	return [uint32]($hash -bor 0x80000000L)
}

# Find-TrayIconRect tries every top-level, child and message-only window of the process as the
# NOTIFYICONIDENTIFIER hWnd, and uIDs from -MinUId to -MaxUId: the tray library mygo uses names its
# icon window and id nowhere visible. Returns the first hit (hr=0), or $null.
function Find-TrayIconRect {
	param([Parameter(Mandatory = $true)][int]$TargetProcessId, [uint32]$MinUId = 0, [uint32]$MaxUId = 1200)
	$handles = New-Object System.Collections.ArrayList
	foreach ($w in (Get-ProcessWindows -TargetProcessId $TargetProcessId)) { $null = $handles.Add($w.Handle) }
	# 子窗口（如 MyGoSurface）：EnumChildWindows。
	$callback = [TodoCheck.Native+EnumProc]{
		param($hWnd, $lParam)
		$owner = [uint32]0
		$null = [TodoCheck.Native]::GetWindowThreadProcessId($hWnd, [ref]$owner)
		if ($owner -eq $TargetProcessId) { $null = $handles.Add([IntPtr]$hWnd) }
		return $true
	}
	foreach ($h in @($handles.ToArray())) { $null = [TodoCheck.Native]::EnumChildWindows($h, $callback, [IntPtr]::Zero) }
	# message-only 窗口（EnumWindows 看不到）：HWND_MESSAGE 的直接子级。
	$after = [IntPtr]::Zero
	while ($true) {
		$h = [TodoCheck.Native]::FindWindowExW([IntPtr](-3), $after, $null, $null)
		if ($h -eq [IntPtr]::Zero) { break }
		$after = $h
		$owner = [uint32]0
		$null = [TodoCheck.Native]::GetWindowThreadProcessId($h, [ref]$owner)
		if ($owner -eq $TargetProcessId) { $null = $handles.Add($h) }
	}
	foreach ($uid in $MinUId..$MaxUId) {
		foreach ($h in $handles) {
			$r = Get-TrayIconRect -hWnd $h -UId $uid
			if ($r.HResult -eq '0x0') { return [pscustomobject]@{ Handle = $h; UId = $uid; Rect = $r } }
		}
	}
	return $null
}

# Click-Point 在屏幕坐标处点一下（左键，-Right 为右键）：SetCursorPos 移过去，停一下让窗口收到 WM_MOUSEMOVE，
# 再 mouse_event 按下 / 抬起。（SendInput 的 VIRTUALDESK 绝对坐标在本进程里不动光标，勿用。）
function Click-Point {
	param([Parameter(Mandatory = $true)][int]$X, [Parameter(Mandatory = $true)][int]$Y, [switch]$Right, [int]$SettleMilliseconds = 500)
	$null = [TodoCheck.Native]::SetCursorPos($X, $Y)
	Start-Sleep -Milliseconds 120
	$down, $up = (0x0002, 0x0004)
	if ($Right) { $down, $up = (0x0008, 0x0010) }
	[TodoCheck.Native]::mouse_event($down, 0, 0, 0, [UIntPtr]::Zero)
	Start-Sleep -Milliseconds 80
	[TodoCheck.Native]::mouse_event($up, 0, 0, 0, [UIntPtr]::Zero)
	Start-Sleep -Milliseconds $SettleMilliseconds
}

# Move-Window 把窗口左上角移到屏幕坐标 (X, Y)，大小不变。本机主屏被 PixPin 的置顶贴图盖满，鼠标点击落不到
# 应用窗口上，所以把窗口挪到副屏没被盖住的地方再点。
function Move-Window {
	param([Parameter(Mandatory = $true)]$hWnd, [Parameter(Mandatory = $true)][int]$X, [Parameter(Mandatory = $true)][int]$Y, [int]$SettleMilliseconds = 500)
	# SWP_NOSIZE 0x1 | SWP_NOZORDER 0x4 | SWP_NOACTIVATE 0x10
	$null = [TodoCheck.Native]::SetWindowPos([IntPtr]$hWnd, [IntPtr]::Zero, $X, $Y, 0, 0, 0x15)
	Start-Sleep -Milliseconds $SettleMilliseconds
}

# Get-WindowAtPoint 返回屏幕坐标处的窗口句柄：点击前确认那里没有被别的窗口盖住。
function Get-WindowAtPoint {
	param([Parameter(Mandatory = $true)][int]$X, [Parameter(Mandatory = $true)][int]$Y)
	$p = New-Object TodoCheck.Native+POINT; $p.X = $X; $p.Y = $Y
	return [TodoCheck.Native]::WindowFromPoint($p)
}

# Click-Element 在 UIA 元素可见矩形中心点一下：给没有 InvokePattern 的控件（侧栏 TreeItem）用。
function Click-Element {
	param([Parameter(Mandatory = $true)]$Element, [switch]$Right, [int]$SettleMilliseconds = 500)
	$r = $Element.Current.BoundingRectangle
	$x = [int](($r.Left + $r.Right) / 2); $y = [int](($r.Top + $r.Bottom) / 2)
	# 点之前确认那个位置真的是目标元素所在进程的窗口，被别的窗口盖住时宁可不点。
	$at = Get-WindowAtPoint -X $x -Y $y
	$owner = [uint32]0
	$null = [TodoCheck.Native]::GetWindowThreadProcessId($at, [ref]$owner)
	if ($owner -ne $Element.Current.ProcessId) {
		throw ('点 ({0},{1}) 处是进程 {2} 的窗口 {3}，不是目标进程 {4} 的：被别的窗口盖住了，不点' -f $x, $y, $owner, $at, $Element.Current.ProcessId)
	}
	Click-Point -X $x -Y $y -Right:$Right -SettleMilliseconds $SettleMilliseconds
}

# Get-MenuItems 枚举窗口菜单栏：每项 Label（含 & 助记符）、CommandId、以及子菜单项的 Label / CommandId。
# mygo 在 Windows 上的菜单栏是原生 HMENU，UIA 树里没有它，所以用 GetMenu 系列读。
function Get-MenuItems {
	param([Parameter(Mandatory = $true)]$hWnd)
	$menu = [TodoCheck.Native]::GetMenu([IntPtr]$hWnd)
	if ($menu -eq [IntPtr]::Zero) { return @() }
	$items = New-Object System.Collections.ArrayList
	foreach ($pos in 0..([TodoCheck.Native]::GetMenuItemCount($menu) - 1)) {
		$sb = New-Object Text.StringBuilder 256
		$null = [TodoCheck.Native]::GetMenuStringW($menu, [uint32]$pos, $sb, 256, 0x400)
		$sub = [TodoCheck.Native]::GetSubMenu($menu, $pos)
		$children = New-Object System.Collections.ArrayList
		if ($sub -ne [IntPtr]::Zero) {
			foreach ($child in 0..([TodoCheck.Native]::GetMenuItemCount($sub) - 1)) {
				$csb = New-Object Text.StringBuilder 256
				$null = [TodoCheck.Native]::GetMenuStringW($sub, [uint32]$child, $csb, 256, 0x400)
				$id = [TodoCheck.Native]::GetMenuItemID($sub, $child)
				$null = $children.Add([pscustomobject]@{ Label = $csb.ToString(); CommandId = $id; Position = $child })
			}
		}
		$null = $items.Add([pscustomobject]@{ Label = $sb.ToString(); CommandId = [TodoCheck.Native]::GetMenuItemID($menu, $pos); Position = $pos; Items = $children })
	}
	return $items
}

# Get-PopupMenuItems 读一个已打开的弹出菜单（窗口类 #32768）的项：MN_GETHMENU 取它的 HMENU。
# 用带超时的 SendMessageTimeout：菜单在线程的模态循环里，同步 SendMessage 可能永远不返回。
function Get-PopupMenuItems {
	param([Parameter(Mandatory = $true)]$hWnd, [uint32]$TimeoutMilliseconds = 2000)
	$result = [IntPtr]::Zero
	$sent = [TodoCheck.Native]::SendMessageTimeoutW([IntPtr]$hWnd, 0x01E1, [IntPtr]::Zero, [IntPtr]::Zero, 2, $TimeoutMilliseconds, [ref]$result)
	if ($sent -eq [IntPtr]::Zero -or $result -eq [IntPtr]::Zero) { return @() }
	$menu = $result
	$labels = New-Object System.Collections.ArrayList
	foreach ($pos in 0..([TodoCheck.Native]::GetMenuItemCount($menu) - 1)) {
		$sb = New-Object Text.StringBuilder 256
		$null = [TodoCheck.Native]::GetMenuStringW($menu, [uint32]$pos, $sb, 256, 0x400)
		$null = $labels.Add($sb.ToString())
	}
	return $labels
}

# Get-MenuItemRect 返回菜单栏上第 Index 项（从 0 起）的屏幕矩形，供点击用。
function Get-MenuItemRect {
	param([Parameter(Mandatory = $true)]$hWnd, [Parameter(Mandatory = $true)][int]$Index)
	$mbi = New-Object TodoCheck.Native+MENUBARINFO
	$mbi.cbSize = [Runtime.InteropServices.Marshal]::SizeOf([type][TodoCheck.Native+MENUBARINFO])
	if (-not [TodoCheck.Native]::GetMenuBarInfo([IntPtr]$hWnd, -3, $Index + 1, [ref]$mbi)) { return $null }
	return $mbi.rcBar
}

# Open-WindowMenu 点击菜单栏第 -Index 项（如「文件」）打开下拉菜单，返回打开后的前台窗口句柄。
function Open-WindowMenu {
	param([Parameter(Mandatory = $true)]$hWnd, [int]$Index = 0)
	$rect = Get-MenuItemRect -hWnd $hWnd -Index $Index
	if ($null -eq $rect) { throw '读不到菜单栏矩形' }
	Click-Point -X ([int](($rect.Left + $rect.Right) / 2)) -Y ([int](($rect.Top + $rect.Bottom) / 2)) -SettleMilliseconds 700
}

# Send-ThemeChangeBroadcast 向所有顶层窗口广播 WM_SETTINGCHANGE "ImmersiveColorSet"（系统切主题时发的同一条）。
function Send-ThemeChangeBroadcast {
	$result = [IntPtr]::Zero
	$null = [TodoCheck.Native]::SendMessageTimeout([IntPtr]0xFFFF, 0x1A, [IntPtr]::Zero, 'ImmersiveColorSet', 2, 5000, [ref]$result)
}

# Get-LightThemeValue 读 / 设置 AppsUseLightTheme（1 亮色，0 暗色）。
function Get-LightThemeValue {
	return (Get-ItemProperty -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize' -Name AppsUseLightTheme).AppsUseLightTheme
}
function Set-LightThemeValue {
	param([Parameter(Mandatory = $true)][int]$Value)
	Set-ItemProperty -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize' -Name AppsUseLightTheme -Value $Value
}

# Get-DeviceIds 从 todo.db / todo.db-wal 的原始字节里找 device 行（UUID v4 + 机器名 + RFC 3339 时间戳），
# 与 verify-first-run.ps1 同一正则；WAL 模式下首启的行可能只在 -wal 里。应用开着时文件被锁，先退出再读。
function Get-DeviceIds {
	param([Parameter(Mandatory = $true)][string]$DbPath)
	$uuid = '[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}'
	$devicePattern = [regex](("(?<id>{0})(?<name>[\s\S]{{0,80}}?)(?<at>\d{{4}}-\d{{2}}-\d{{2}}T\d{{2}}:\d{{2}}:\d{{2}})" -f $uuid))
	$ids = @{}
	$latin1 = [Text.Encoding]::GetEncoding(28591)
	foreach ($file in @($DbPath, "$DbPath-wal")) {
		if (-not (Test-Path -LiteralPath $file)) { continue }
		$text = $latin1.GetString([IO.File]::ReadAllBytes($file))
		foreach ($m in $devicePattern.Matches($text)) {
			$ids[$m.Groups['id'].Value] = [Text.Encoding]::UTF8.GetString($latin1.GetBytes($m.Groups['name'].Value))
		}
	}
	return @($ids.GetEnumerator() | ForEach-Object { [pscustomobject]@{ Id = $_.Key; Name = $_.Value } })
}

# Get-RunTodoValue 读 HKCU Run\Todo 自启项（没有返回 $null）。
function Get-RunTodoValue {
	$entry = Get-ItemProperty -Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run' -Name 'Todo' -ErrorAction SilentlyContinue
	if ($entry) { return $entry.Todo }
	return $null
}
