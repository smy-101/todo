<#
.SYNOPSIS
检查 Todo.exe 的首次运行：启动它，等 %LOCALAPPDATA%\todo\todo.db 出现，从数据库文件里找出
device id，然后结束进程并报告 PASS / FAIL。
.DESCRIPTION
首次运行应当自动创建数据目录与 todo.db，并生成 device id（device 表里的一行：UUID v4、
机器名、created_at）。脚本启动 exe（主窗口会短暂出现），最多等 -TimeoutSeconds 秒让 todo.db
出现，再留 2 秒让迁移与 device 行写完，然后结束进程（托盘常驻的应用没有"正常退出"的脚本入口）。
进程是被结束而不是正常退出，数据可能还留在 todo.db-wal 里（WAL 模式），所以两个文件都搜。
device id 用正则从原始字节里找：一个 UUID v4，后面紧跟机器名与 RFC 3339 时间戳——正是
device 表一行的布局。首次运行时数据库里只有这一个 UUID。

应用默认开机自启：启动时会在 HKCU\...\CurrentVersion\Run 下写 Todo="<exe 路径>"。脚本结束时
若该值正指向被测的 exe（通常是临时副本）就删掉它，指向别处（正式安装）的则不动。

.PARAMETER ExePath
Todo.exe 的路径。
.PARAMETER LocalAppData
可选：用这个目录顶替子进程的 %LOCALAPPDATA%，在隔离目录里验证"首次运行"，不碰真实数据目录
（应用按 %LOCALAPPDATA%\todo 定位数据目录，只是取值换了）。省略时用真实的 %LOCALAPPDATA%；
若 todo.db 已存在，脚本会注明"非首次运行"并照常检查 device id。
.PARAMETER TimeoutSeconds
等 todo.db 出现的上限，默认 30 秒。
.EXAMPLE
powershell -ExecutionPolicy Bypass -File scripts\windows\verify-first-run.ps1 -ExePath .\build\windows-amd64\Todo.exe -LocalAppData C:\Temp\todo-first-run
#>
[CmdletBinding()]
param(
	[Parameter(Mandatory = $true)][string]$ExePath,
	[string]$LocalAppData = $env:LOCALAPPDATA,
	[int]$TimeoutSeconds = 30
)

$ErrorActionPreference = 'Stop'
$exe = (Resolve-Path -LiteralPath $ExePath).Path
$dataDir = Join-Path $LocalAppData 'todo'
$db = Join-Path $dataDir 'todo.db'
$isolated = ($LocalAppData -ne $env:LOCALAPPDATA)
$preexisting = Test-Path -LiteralPath $db

Write-Output "exe:        $exe"
Write-Output "data dir:   $dataDir"
if ($isolated) {
	New-Item -ItemType Directory -Force -Path $LocalAppData | Out-Null
	Write-Output "mode:       隔离（子进程的 LOCALAPPDATA 被换成上面的目录）"
} else {
	Write-Output 'mode:       真实数据目录'
}

$startInfo = New-Object Diagnostics.ProcessStartInfo
$startInfo.FileName = $exe
$startInfo.UseShellExecute = $false
$startInfo.CreateNoWindow = $true
if ($isolated) { $startInfo.EnvironmentVariables['LOCALAPPDATA'] = $LocalAppData }

$clock = [Diagnostics.Stopwatch]::StartNew()
$process = [Diagnostics.Process]::Start($startInfo)
$exited = $false
while (-not (Test-Path -LiteralPath $db)) {
	if ($process.HasExited) {
		$exited = $true
		break
	}
	if ($clock.Elapsed.TotalSeconds -ge $TimeoutSeconds) { break }
	Start-Sleep -Milliseconds 200
}
if (-not $exited) {
	# 让迁移与 device 行写完（它们在开窗前同步完成，这里只是留余量）。
	Start-Sleep -Seconds 2
	if (-not $process.HasExited) {
		$process.Kill()
	}
	$null = $process.WaitForExit(10000)
}
$clock.Stop()

if ($exited) {
	Write-Output ("FAIL: Todo.exe 在 todo.db 出现前就退出了（exit code {0}）" -f $process.ExitCode)
	exit 1
}
if (-not (Test-Path -LiteralPath $db)) {
	Write-Output "FAIL: 等了 $TimeoutSeconds 秒，$db 仍不存在"
	exit 1
}
Write-Output ("todo.db:    出现于启动后 {0:0.0}s，{1} 字节" -f $clock.Elapsed.TotalSeconds, (Get-Item -LiteralPath $db).Length)
if ($preexisting) { Write-Output '注意:        todo.db 在本次运行前已存在（非首次运行）' }

# device 行：device_id（UUID v4）后面紧跟 name 与 created_at（RFC 3339），原始字节里三者相邻。
$uuid = '[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}'
$devicePattern = [regex]("(?<id>$uuid)(?<name>[\s\S]{0,80}?)(?<at>\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})")
$anyUUID = [regex]($uuid)
$latin1 = [Text.Encoding]::GetEncoding(28591)
$devices = @{}
$allUUIDs = @{}
foreach ($file in @($db, "$db-wal")) {
	if (-not (Test-Path -LiteralPath $file)) { continue }
	$text = $latin1.GetString([IO.File]::ReadAllBytes($file))
	Write-Output ("搜索:        {0}（{1} 字节）" -f $file, (Get-Item -LiteralPath $file).Length)
	foreach ($m in $devicePattern.Matches($text)) {
		$devices[$m.Groups['id'].Value] = @{ name = $m.Groups['name'].Value; at = $m.Groups['at'].Value }
	}
	foreach ($m in $anyUUID.Matches($text)) { $allUUIDs[$m.Value] = $true }
}

if ($devices.Count -eq 0) {
	Write-Output 'FAIL: 没有在 todo.db / todo.db-wal 里找到 device 行（UUID v4 + 机器名 + 时间戳）'
	Write-Output ("文件里的 UUID v4 共 {0} 个" -f $allUUIDs.Count)
	exit 1
}
foreach ($id in $devices.Keys) {
	# 机器名是 UTF-8 文本，先按 Latin1 整体解码过，这里还原成字节再按 UTF-8 读。
	$name = [Text.Encoding]::UTF8.GetString($latin1.GetBytes($devices[$id].name))
	Write-Output ("device id:  {0}（机器名 {1}，created_at {2}）" -f $id, $name, $devices[$id].at)
}
Write-Output ("文件里的 UUID v4 共 {0} 个（首次运行应为 1）" -f $allUUIDs.Count)

# 开机自启项：指向被测 exe 的才删（临时副本测完就不该留着），指向别处的不动。
$runKey = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
$entry = Get-ItemProperty -Path $runKey -Name 'Todo' -ErrorAction SilentlyContinue
if ($entry -and $entry.Todo -ieq ('"' + $exe + '"')) {
	Remove-ItemProperty -Path $runKey -Name 'Todo'
	Write-Output 'autostart:  已删除本次运行写入的 Run\Todo（它指向被测的 exe）'
} elseif ($entry) {
	Write-Output ("autostart:  Run\Todo 指向 {0}，不是被测的 exe，未改动" -f $entry.Todo)
}

Write-Output 'PASS: 数据目录、todo.db 与 device id 就绪'
exit 0
