<#
.SYNOPSIS
在 Windows 上运行 Todo.exe -seed N：造 N 个示例任务（不开窗口），等进程自行退出，回显摘要。
.DESCRIPTION
Todo.exe 是 GUI 子系统程序，直接在控制台里运行不会回显输出；本脚本把它的 stdout / stderr
接过来再打印。它还兜底超时：-seed 跑完必须自行退出，若超时仍未退出就强制结束并报错
（说明 seed 路径回退到了窗口启动）。退出码沿用 Todo.exe 的：0 成功，1 失败。
.PARAMETER ExePath
Todo.exe 的路径（如 .\build\windows-amd64\Todo.exe）。
.PARAMETER Count
要创建的任务数，即 -seed N。
.PARAMETER DataDir
可选，-seed-dir：数据目录（todo.db 所在处），不存在会创建。省略时写入正式数据目录
%LOCALAPPDATA%\todo —— 窗口只读正式数据目录，要让窗口看到这些任务就得写在那里（应用退出后）。
.PARAMETER TimeoutSeconds
等待退出的上限，默认 300 秒。
.EXAMPLE
powershell -ExecutionPolicy Bypass -File scripts\windows\seed.ps1 -ExePath .\build\windows-amd64\Todo.exe -Count 10000 -DataDir C:\Temp\todo-10k
#>
[CmdletBinding()]
param(
	[Parameter(Mandatory = $true)][string]$ExePath,
	[Parameter(Mandatory = $true)][int]$Count,
	[string]$DataDir = '',
	[int]$TimeoutSeconds = 300
)

$ErrorActionPreference = 'Stop'
$exe = (Resolve-Path -LiteralPath $ExePath).Path

$arguments = @('-seed', "$Count")
if ($DataDir) { $arguments += @('-seed-dir', ('"' + $DataDir + '"')) }

# 用 .NET 的 Process 而不是 Start-Process：重定向的流能指定按 UTF-8 读（Go 的输出），
# WaitForExit 带超时之后 ExitCode 也可靠。
$startInfo = New-Object Diagnostics.ProcessStartInfo
$startInfo.FileName = $exe
$startInfo.Arguments = ($arguments -join ' ')
$startInfo.UseShellExecute = $false
$startInfo.CreateNoWindow = $true
$startInfo.RedirectStandardOutput = $true
$startInfo.RedirectStandardError = $true
$startInfo.StandardOutputEncoding = [Text.Encoding]::UTF8
$startInfo.StandardErrorEncoding = [Text.Encoding]::UTF8

$clock = [Diagnostics.Stopwatch]::StartNew()
$process = [Diagnostics.Process]::Start($startInfo)
# 先异步读流，免得输出把管道写满后互相等待。
$stdoutTask = $process.StandardOutput.ReadToEndAsync()
$stderrTask = $process.StandardError.ReadToEndAsync()
if (-not $process.WaitForExit($TimeoutSeconds * 1000)) {
	$process.Kill()
	Write-Output "FAIL: Todo.exe -seed 没有在 $TimeoutSeconds 秒内退出（seed 路径不应打开窗口）。stderr:"
	Write-Output $stderrTask.Result
	exit 1
}
$clock.Stop()

Write-Output ("exit code: {0}, elapsed: {1}s" -f $process.ExitCode, [int]$clock.Elapsed.TotalSeconds)
$stderr = $stderrTask.Result
if ($stderr) { Write-Output "stderr: $stderr" }
$stdout = $stdoutTask.Result
if ($stdout) { Write-Output "stdout: $stdout" }
exit $process.ExitCode
