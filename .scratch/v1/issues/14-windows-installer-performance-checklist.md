# 14: Windows 安装包 + 10k 性能 + 手工验证清单 + README

**What to build:** 可交付的 v1：从 WSL 交叉编译出 Windows 安装包，安装 / 卸载正常；首次运行创建数据目录与 device id；造 10,000 个 Task 验证列表滚动流畅（虚拟化生效）；完成完整 Windows 手工验证清单并记录结果；README 写清构建、测试、运行、打包步骤与数据目录位置。

**Blocked by:** 11 Weekly Review, 12 搜索 / Completed / Trash, 13 设置 / 通知 / 自启 / Backup

**Status:** ready-for-human

- [ ] 从 WSL 交叉编译产出 Windows 安装包；在干净的 Windows 10 与 11 上安装、启动、卸载（本机 Win11 非干净机：安装 / 启动 / 卸载已通过，Win10 与干净机待做）
- [x] 首次运行自动在 %LOCALAPPDATA% 下创建数据目录并生成 device id
- [ ] 10,000 个 Task 时 Today / This Week / Project 列表滚动流畅、无掉帧（手工记录）
- [ ] 手工清单全部通过并记录在本文件 Comments：IME 全输入框、托盘、热键、通知、文件对话框、自启、Explorer 文件拖入、暗色切换
- [x] README 覆盖：环境要求（mise、Go 版本）、构建、测试、运行、打包、数据目录、备份与恢复说明
- [x] `go test ./...` 与 `ui.NewTester` 测试全绿

## Comments

### 2026-12-29 · agent：工程部分已就绪

工程与文档部分完成；安装 / 卸载、首启、10k 实机流畅度与手工清单留给实机验证（前三项 checkbox 未勾，见文末待办）。

**构建脚本与 NSIS**：新增仓库根 `mygo.json`（`Todo` / `dev.shimy.todo` / `1.0.0` / `out: build`）与 `scripts/build-windows.sh`。PATH 里有 `makensis` 就直接用；没有则下载 Debian 的 `nsis_3.13-1_amd64.deb`（sha256 `12a93aea…75c5f06`）与 `nsis-common_3.13-1_all.deb`（`5d66cf54…7ed1c8c`，两者都与 Debian sid main 的 Packages 索引核对一致），`ar x` + `tar -xf data.tar.xz` 解到 `.tools/nsis/`（已加入 .gitignore），导出 `NSISDIR=.tools/nsis/usr/share/nsis` 与 PATH 后调用 `go tool mygo build -platform windows/amd64`。无需 root；Arch 上 `pacman -S nsis` 后同样可用。

**产物与耗时**（WSL2，Arch，Ryzen 7 9700X）：`build/windows-amd64/Todo.exe` 20,096,000 字节（20.1 MB），`build/windows-amd64/todo-setup-1.0.0-amd64.exe` 6,626,626 字节（6.6 MB，Nullsoft Installer）。`mygo build` 本身约 7 s（编译 ~0.5–1.5 s + makensis ~5.8 s）；脚本冷启动含下载约 11 s，之后约 7 s。安装包按用户安装到 `%LOCALAPPDATA%\Programs\Todo`，静默安装 `/S`，卸载 `%LOCALAPPDATA%\Programs\Todo\Uninstall.exe`（静默 `/S`）。

**seed 参数**：`Todo.exe -seed N [-seed-dir <目录>]` 用 core 创建 N 个示例任务后退出（不开窗口、不建托盘、不注热键；摘要走 stderr）。分布：收件箱 20%、逾期 10%、今天 10%、本周 15%、本月 15%、项目 20%、子任务 10%，每 2,500 个任务一个项目；收件箱里 5% 标记为已完成；标题如「写周报 · 本周 #12」。默认写正式数据目录 `%LOCALAPPDATA%\todo`，`-seed-dir` 可指到别处。Windows 上用 `scripts/windows/seed.ps1`（接管输出、等退出、超时兜底）：`-seed 10000` 实测约 2 s（12 MB todo.db），`-seed -5` 退出码 1。实机复现：`powershell -ExecutionPolicy Bypass -File scripts\windows\seed.ps1 -ExePath <Todo.exe> -Count 10000`，然后正常启动应用看 Today / 本周 / 项目视图。清理：退出应用后删 `%LOCALAPPDATA%\todo\todo.db*`。

**10k 自动化证据**（headless `ui.NewTester` + Go benchmark，WSL2）：

| 项 | 数字 |
|---|---|
| `ui.TestTenThousandTasksMountOnlyVisibleRows` 首帧 | Today 10.7 ms / 332 节点 / 22 行；This Week 18.8 ms / 416 / 24 行；Project 54.4 ms / 350 / 24 行（断言：行数 < 200、节点 < 20,000、滚动后出现新行且同时挂载仍 < 25 行；20 次滚动共见到约 200 个不同行） |
| `core.BenchmarkQueriesWithTenThousandTasks` | Today 6.0 ms/op；ThisWeek 14.8 ms/op；ThisMonth 15.5 ms/op；ProjectTasks 50.3 ms/op；CompletedByWeek 1.9 ms/op；SearchTasks（10,000 个 id）6.8 ms/op（`-benchmem` 见命令输出） |
| seed 10,000 | Linux 约 3.5 s；Windows 约 2 s |

复现：`go test -run TestTenThousandTasksMountOnlyVisibleRows -v ./ui`、`go test -run '^$' -bench BenchmarkQueriesWithTenThousandTasks -benchmem ./core`。无硬性阈值（测试只断言虚拟化数量级），实机滚动是否「流畅、无掉帧」由后续 agent 手工记录。

**验证脚本**：`scripts/windows/verify-first-run.ps1 -ExePath <Todo.exe> [-LocalAppData <隔离目录>]`——启动、等 `todo.db`、用正则从 `todo.db` 与 `todo.db-wal`（WAL 模式下首启数据可能只在 -wal 里）找 device 行（UUID v4 + 机器名 + 时间戳）、结束进程、删掉指向被测 exe 的 `Run\Todo` 自启项、输出 PASS/FAIL。本机（Windows 11）隔离模式实跑通过：todo.db 出现于启动后 2.2 s，device id `60a4c164-05c9-4c9c-9079-22aff8c0739b`，文件内仅 1 个 UUID；二次运行 id 不变。真实数据目录下的首启仍留给实机验证勾选。

**质量门**：`go test -count=1 ./...`、`CGO_ENABLED=0 go test -count=1 ./...`、`go vet ./...`、`GOOS=windows GOARCH=amd64 go build ./...`、`gofmt -l .` 全绿（顺手 `gofmt -w ui/trash.go`，原本就未格式化）。

**顺带发现（未改，待决定）**：

1. `store.ProjectTasks` 的递归 CTE 在 10k 任务下约 50 ms，是 Project 视图首帧 54 ms 的主因：`EXPLAIN QUERY PLAN` 显示递归步只用了 `idx_task_parent (parent_type=?)`，没把 `tree.id` 用在 `parent_id` 上，每步扫全部 ~4,000 个子任务。直接查子任务（`parent_type AND parent_id`）只要 0.2 ms。不影响滚动，只影响打开项目视图的一次性延迟；可另开票优化 SQL。
2. 开机自启项名为 `HKCU\…\Run\Todo`，而 mygo 卸载器只删以 identifier `dev.shimy.todo` 命名的 Run 值，卸载后 `Run\Todo` 会残留（指向已删除的 exe）。README 已写明；是否把值名改成 identifier 需产品决定（已装机的旧值要迁移）。
3. `SearchTasks` 走 `AttachmentNamesForTasks` 的 10,000 个占位符 `IN (…)`，modernc sqlite 可用（上限 32,766），6.8 ms；再多需要分批。

**待实机验证项**（后续 agent）：① 干净 Windows 10 / 11 安装、启动、卸载（含静默 `/S`）；② 真实 `%LOCALAPPDATA%\todo` 首启（可先用 `verify-first-run.ps1`）；③ 10k 实机滚动流畅度（`seed.ps1 -Count 10000` 后看 Today / 本周 / 项目，记录掉帧情况）；④ 手工清单：IME 全输入框、托盘、热键、通知、文件对话框、自启、Explorer 文件拖入、暗色切换。

### 2026-12-29 · agent：Windows 11 实机验证（分次追加）

本机 Windows 11 10.0.26300（非干净机， zh-CN， 96 DPI），Windows PowerShell 5.1 + UIA 驱动；助手库 `scripts/windows/manual-checks/uia.ps1`（窗口 / UIA 枚举、ValuePattern 写入、SendKeys、截图、`Shell_NotifyIconGetRect`、外部 `RegisterHotKey` 探测、`WM_SETTINGCHANGE` 广播），一次性步骤脚本在 Windows 临时目录。证据截图 `.scratch/v1/evidence/14-*.png`。原 `%LOCALAPPDATA%\todo` 测试前整体移到 `todo.bak-14-20261229-204320`，结束后移回（见「收尾」）。

**三个影响验证手法的环境事实**（都不是本应用的缺陷，但记录下来备查）：

1. **本机 Ctrl+1 / Ctrl+2 / Ctrl+3 已被别的进程注册为全局热键**：没有 Todo 运行时从外部 `RegisterHotKey(MOD_CONTROL, '1'/'2'/'3')` 都返回 1409（ERROR_HOTKEY_ALREADY_REGISTERED），Ctrl+4…6 可注册。Windows 在系统层吞掉这三组键，SendKeys 永远到不了窗口（Ctrl+4/5/6 正常）。谁占的没法从 API 查（候选：PixPin、网易 UU 远程、Orca 等常驻工具）。验证时对这三组键改用「keybd_event 按住 Ctrl + 向 `MyGoSurface` 直接投递 `WM_KEYDOWN/WM_KEYUP`」绕过输入路径，证明应用自身的处理是对的。**产品侧可考虑**：视图快捷键在某台机器上被占用时用户无感知、且不可改键，只能点侧栏——可在文档里说明。
2. **主屏被 PixPin 的一张置顶贴图盖满**（`WindowFromPoint` 在 Todo 窗口矩形内命中的是 `PixPin Qt51513QWindowIcon`，topmost、不穿透）：鼠标点击落不到应用窗口上。需要点击的步骤把 Todo 窗口挪到副屏没被盖住的区域（`SetWindowPos` 到 (-1900,60)）再做；截图里窗口顶部因此多了一条黑边（副屏上 GDI 抓不到非客户区）。
3. **从 WSL 调用时 GUI 进程不能继承 interop 管道**：`Diagnostics.Process.Start` 起的 Todo 会抓住 bash 的 stdout/stderr，调用挂到进程退出；改用 WMI `Win32_Process.Create`（经 `cmd /c` 重定向 stderr 到文件，顺带收集 `log.Printf` 诊断）。

**1. 安装 ✅ 自动验证通过**。`todo-setup-1.0.0-amd64.exe /S`（WMI 启动，等待退出）1.3 s 完成，安装器没有自动拉起应用。`%LOCALAPPDATA%\Programs\Todo\`：`Todo.exe`（20,096,000 字节，sha256 `0b25a911…71f2a` 与 build 产物一致）、`Uninstall.exe`、`.mygo-files`。注册项 `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\dev.shimy.todo`：DisplayName `Todo`、DisplayVersion `1.0.0`、InstallLocation `C:\Users\shimy\AppData\Local\Programs\Todo`、UninstallString `…\Uninstall.exe`、DisplayIcon `…\Todo.exe`、NoModify/NoRepair 1。开始菜单 `%APPDATA%\Microsoft\Windows\Start Menu\Programs\Todo.lnk` → 安装目录 `Todo.exe`；没有桌面快捷方式。

**2. 首启 ✅ 自动验证通过**。备份后 `%LOCALAPPDATA%\todo` 不存在；启动安装后的 exe：`todo.db` 出现于启动后 **0.20 s**，主窗口 **0.41 s**；首启 `todo.db` 4096 字节 + `todo.db-wal` 181,312 字节（WAL 模式）。device 行 `37082f97-b778-4d22-ad1f-de76f17de45e`（机器名 无光之影，created_at `2026-12-29T12:43:24Z`），文件里 UUID v4 仅 1 个；二次启动 device id 相同。stderr 无输出；默认自启开启 → `HKCU\…\Run\Todo` = `"C:\Users\shimy\AppData\Local\Programs\Todo\Todo.exe"`。首启空库工作集 55 MB。截图 `14-01-inbox.png`（空收件箱「收件箱是空的，按 Enter 新建任务」）。→ 勾选「首次运行自动在 %LOCALAPPDATA% 下创建数据目录并生成 device id」。

**3. 键盘与视图**（截图 `14-03-*.png`）：

- Enter 新建 ✅：`ValuePattern.SetValue` 写中文标题后回车，收件箱出现 `测试任务 | 删除测试 | 第三项`，最后新建的被选中（详情面板标题同步）。
- Ctrl+2 今天 / Ctrl+3 本周 / Ctrl+4 本月 / Ctrl+5 随时 / Ctrl+6 已完成：**Ctrl+4/5/6 ✅ SendKeys 直接通过**；**Ctrl+1/2/3 ⚠️ 本机被全局热键占用**（见环境事实 1），改用投递 `WM_KEYDOWN` 验证应用切换正确（收件箱 / 今天 / 本周）。侧栏点击切换 ✅（收件箱 / 今天 / 本周）。各视图标题与 UIA 行读取一致；截图 `14-03-today/week/month/anytime.png`。
- Ctrl+F ✅：搜索框出现并持有键盘焦点，输入「测试」后列表过滤为 2 行，Esc 关闭并恢复 3 行。截图 `14-03-search.png`。
- `?`（Shift+/）✅：浮层列出 19 条快捷键，Esc 关闭。截图 `14-03-shortcuts.png`。
- Space 完成 ✅：点选行内标题后按 Space，任务进「已完成」（`12月28日 – 1月3日` 段下），DB `completed_at` 已写。截图 `14-03-completed.png`。**自动化注意**：点 ListItem 的矩形中心会落在行内的「截止日」按钮上，焦点给按钮后 Space 被按钮吃掉（mygo 规则：聚焦的可点击元素先于窗口快捷键吃 Space）——要点行内标题文字；这是点击位置问题不是缺陷。
- Delete 软删除 ✅：收件箱行消失，回收站视图显示「任务 删除测试 删除于 2026-12-29 21:00」+ 恢复 / 彻底清除按钮，DB `deleted_at` 已写。截图 `14-03-trash.png`（回收站用 `Row + Text` 渲染，UIA 读 `Text` 而不是 `ListItem`）。
- 重启后任务仍在 ✅：收件箱 `测试任务 | 第三项`，已完成视图保留两条。

**4. 设置 ✅ 自动验证通过**（截图 `14-04-*.png`；设置是对话框，用 `Ctrl+,` 打开、点「关闭」按钮关）

- 打开 ✅：`Ctrl+,`（本机未被别的程序注册）打开设置对话框，UIA 树：`ComboBox 周起始日`、`Button 全局热键`（记录器，显示当前 `Alt+Space`）、`Button 开机自启` / `Button 截止日通知`（两个开关，默认都开）、`Text 数据目录 = C:\Users\shimy\AppData\Local\todo`（只读）、`Button 关闭`。截图 `14-04-settings.png`。
- 开机自启 ↔ `HKCU\Software\Microsoft\Windows\CurrentVersion\Run\Todo` ✅：点一下关 → 值消失（`14-04-settings-autostart-off.png`）；再点开 → 值恢复为 `"C:\Users\shimy\AppData\Local\Programs\Todo\Todo.exe"`；DB `setting.autostart = 1`。
- 周起始日 ✅：先在收件箱建两条任务，用 `Ctrl+→` 把计划日设到 12-30 / 1-3。周一起的「本周」分段：`12月30日 周三`（明天任务）与 `1月3日 周日`（周日任务），`14-04-week-monday.png`。设置里选「周日」（`14-04-settings-sunday.png`）→ 本周变为 12-27 – 1-2：`周日任务` 从本周消失，表头的周起始日选择器显示「周日」（`14-04-week-sunday.png`）；改回「周一」→ 两段恢复。DB `setting.week_start = monday`（已恢复）。
- 热键 ✅：点记录器（此时应用释放热键）后按 `Alt+K` → 外部 `RegisterHotKey(MOD_ALT, 'K')` 返回 **1409**（已被 Todo 占用），`Alt+Space` 变得**可注册**（旧键已释放）；记录器显示 `Alt+K`（`14-04-settings-altk.png`）。改回 `Alt+Space` → 反过来：`Alt+Space` 1409、`Alt+K` 可注册。DB `setting.global_hotkey = Alt+Space`（已恢复）。
- 顺带观察（非缺陷）：在收件箱里 `Ctrl+→` 只生效一次——任务有了计划日就离开收件箱视图，选中随之清空，再按就无事发生；要连续推日期得在「本周 / 今天」里操作。符合视图语义，但作为快捷键体验可以斟酌（例如推完后在新视图里保持选中）。

**5. 快速捕获 ✅ 自动验证通过**（截图 `14-quick-capture.png` / `14-quick-capture-typed.png` / `14-quick-capture-result.png`）

- 热键弹出 ✅：WMI 启动记事本（`无标题 - 记事本`）并带到前台，SendKeys 发 `Alt+Space` → 「快速捕获」窗出现：520×108，屏幕居中 (700,462)，`WS_EX_TOPMOST` ✓、不可调整大小 ✓、拿到前台与键盘焦点（样式字的 `WS_CAPTION` 位是置位的，但截图里只有自绘圆角边框、没有系统标题栏）。UIA：`Edit 快速捕获` + `Text 计划日：未设置`。
- 中文日期词 ✅：`ValuePattern.SetValue("明天 买牛奶")` → 「明天」高亮、提示变为 `计划日：2026-12-30`；回车 → 窗口隐藏。DB 新任务 `title = 明天 买牛奶`（core 设计：标题保留整行）、`planned_date = 2026-12-30`；主窗口「本周」`12月30日 周三` 段出现该任务，「今天」里没有（它是明天），收件箱里也没有。
- Esc ✅：再按一次 `Alt+Space` 弹出、按 Esc → 窗口隐藏，本周行不变（活跃任务仍 5 条、含「买牛奶」的 1 条）；`Alt+Space` 仍被 Todo 占用。
- 👤 人手补验：真实输入法打中文（这里用 ValuePattern 绕过了 IME）；热键在另一个显示器 / 全屏应用焦点下的弹出位置。

**6. 备份 ✅ 自动验证通过**（截图 `14-06-menu.png` / `14-06-backup-dialog.png` / `14-06-backup-done.png`）

- 菜单 ✅：「文件」是原生 Win32 菜单（`GetMenu` 枚举：`备份…\tCtrl+Alt+B`(id 1) / 分隔线 / `设置…\tCtrl+,`(id 2)），UIA 树里没有它。点菜单栏「文件」→ 下拉 (438,217) 170×83 → Down、Enter → 系统保存对话框（标题「备份」，默认文件名 `todo-backup-2026-12-29.zip`，落在「文档」）。
- 指定路径 ✅：文件名框写入 `%LOCALAPPDATA%\Temp\todo-14-verify\backup.zip` 回车 → 对话框关闭，应用内提示「备份完成 | C:\Users\shimy\AppData\Local\Temp\todo-14-verify\backup.zip」，点「知道了」关闭。
- zip 内容 ✅：6,527 字节，条目 `todo.db`（131,072 字节，文件头 `SQLite format 3\0`）与 `attachments/00/dummy0123456789abcdef.bin`（30 字节，内容一致）。说明：没有附件时 `attachments/` 目录不存在，按 core 设计不加任何条目——第一次备份（默认名、只有 todo.db）就是这种情况；为了让 `attachments/` 路径也走到，我往数据目录手工放了一个占位文件再备一次。
- `Ctrl+Alt+B` ✅ 同样打开保存对话框；Esc 取消不产生文件。
- 自动化备注（人手不受影响）：文件名框的合成键入被**中文模式的输入法**截住（SendKeys 与 Unicode `SendInput` 都进不了框），最后用向 Edit 投递 `WM_CHAR` 完成；另外 `WM_SETTEXT` 直接写文字会被对话框忽略（仍按默认名存到「文档」——那次产生的 zip 已删除）。
- 顺带观察（上游 mygo，疑似缺陷）：窗口位于副屏（x 为负的显示器）时，点「文件」的下拉菜单弹到了**主屏** (0,121)（菜单项矩形 (-1892,91)-(-1846,121)），x 像是被夹到 0；同一流程在主屏正常。副屏在左边的用户会看到菜单弹在另一块屏上。

**7. 托盘 ✅ 自动验证通过**（截图 `14-07-tray.png` / `14-07-tray-menu.png`）

- 图标注册 ✅：`Shell_NotifyIconGetRect(MyGoApp 窗口, uID)` → `hr=0x0`，rect (1566,1032)-(1598,1080)。uID 不是 1 而是 mygo 对 `TrayOptions.ID`（"todo"）的 FNV-1a 32 位哈希再置最高位 = `0xB259077D`（`Get-TrayNumber` 算出，与 mygo 源码一致；票 01 的原型没设 ID 所以是 1）。Win11 把新图标收在溢出区：点任务栏「显示隐藏的图标」后，溢出区 UIA 里有 `Button name="Todo"`（rect 1482,935 40×40）。
- 菜单 ✅：右键图标 → 弹出菜单（#32768，120×106），`MN_GETHMENU` 读到 `打开主窗口 | 快速捕获 | 退出` 三项，截图 `14-07-tray-menu.png`。
- 三项动作 ✅：对主窗口发 `WM_CLOSE`（等同点 X）→ 窗口隐藏、进程仍在（托盘常驻）；托盘「打开主窗口」→ 窗口重新可见；托盘「快速捕获」→ 捕获窗出现并置前台，Esc 关闭；托盘「退出」→ 进程 8 s 内正常退出。

**8. 暗色切换 ✅ 自动验证通过**（截图 `14-light.png` / `14-dark.png` / `14-light-restored.png`）

- 记录 `HKCU\…\Themes\Personalize\AppsUseLightTheme = 1`，改为 0 并广播 `WM_SETTINGCHANGE "ImmersiveColorSet"`，2.5 s 后截图：同一点 (300,400) 背景从 `#FFFFFF` 变为 `#18181B`，侧栏 / 列表 / 详情 / 标题栏全部切到暗色；恢复 1 再广播 → 回到 `#FFFFFF`，与原亮色截图逐像素一致。原值已恢复。

**9. 10,000 个 Task ⚠️ 代理指标通过；「流畅、无掉帧」👤 需人手目测**（截图 `14-10k-today.png` / `14-10k-week.png` / `14-10k-project.png`）

- seed ✅：应用退出状态下 `scripts/windows/seed.ps1 -ExePath <安装后的 Todo.exe> -Count 10000`，退出码 0，耗时 2.3 s；stderr 摘要「收件箱 2000（其中已完成 500）、逾期 1000、今天 1000、本周 1500、本月 1500、项目 2000（4 个项目）、子任务 1000」，`todo.db` 12.4 MB。加上前面的 6 条测试任务共 10,006 条（sqlite3 复核）。
- 启动与切换：主窗口 0.30 s 出现；启动 3 s 后（收件箱约 2,500 行）工作集 85 MB / private 129 MB；切到今天（逾期 2,500 + 今天 1,000 行）92 MB，本周 116 MB，「示例项目 1」118 MB；整段滚动测完 121 MB，CPU 累计 5.5 s（含启动与四次视图查询）。
- 虚拟化 ✅：三个视图里任务列表的 UIA 子元素始终只有 17–21 个可见行（整窗 UIA 元素 165 个），枚举可见行耗时 1–4 ms——没有随 10k 数据量材料化。
- 滚动响应（代理指标）：SendKeys 发 PageDown / End / Home / PageUp 后 UIA 读到首行已变化 ≤ 16 ms（多数 1–2 ms，即按键调用返回时界面已更新）；连按 30–100 次 ↓ / ↑（无间隔，约 30 ms 一键）期间工作集稳定在 90–95 MB，CPU 累计 1.0 s；PageDown ×10 无间隔 265 ms。
- 观察项（上游 mygo 的 UIA 提供者，与滚动无关）：外部脚本以约 2,700 次/s 紧轮询列表的 `GetFirstChild + Name` 时，进程内存线性上涨（约 1.1 KB / 请求：30 s 内 private 138 → 250 MB，停止轮询后不回落），CPU 约 0.6 核。读屏软件等 UIA 客户端长时间高频访问时会受影响；不开 UIA 客户端时不受影响。这是我在一次测量脚本里用「轮询等首行变化」时撞上的（那次 private 涨到 856 MB），已用受控实验定性。
- **checkbox 不勾选**：以上都是代理指标，「滚动流畅、无掉帧」须人手目测（见下方人手步骤）。

**10. IME、Explorer 文件拖入、Deadline 当天 09:00 通知 👤 需人手**：后台自动化做不了——需要真实输入法组合、从资源管理器的真实指针拖放、等到第二天 09:00（或改系统时间）。本次所有中文都是经 `ValuePattern` 写入，**不能**当作 IME 的证据。

**11. 卸载 ✅ 自动验证通过**。`%LOCALAPPDATA%\Programs\Todo\Uninstall.exe /S`（WMI 启动，等待退出）1.0 s 完成；安装目录、`HKCU\…\Uninstall\dev.shimy.todo`、开始菜单 `Todo.lnk` 全部移除；`%LOCALAPPDATA%\todo` 原样保留（卸载不动用户数据）。**自启项残留**：`HKCU\…\Run\Todo` 仍指向已删除的 exe——就是本票第一条 Comments 记的已知问题（mygo 卸载器只删以 identifier 命名的 Run 值，应用写的值名是 `Todo`）。收尾时已手工删除。

**12. 收尾 ✅**。删除 `Run\Todo` 残留；`AppsUseLightTheme` 恢复为 1；周起始日 / 热键 / 自启开关的改动都在测试库里，随测试目录一起删除；`%LOCALAPPDATA%\todo` 已从 `todo.bak-14-20261229-204320` 移回，`todo.db` / `todo.db-shm` / `todo.db-wal` 三个文件的 sha256 与测试前一致，备份目录随之消失；Windows 临时目录 `%LOCALAPPDATA%\Temp\todo-14-verify`（含备份 zip）与一次误落到「文档」的备份 zip 已删除；无残留 Todo / 记事本 / 卸载器进程；`Alt+Space` 已释放（外部 `RegisterHotKey` 可注册）。

**checkbox 结论**

- 从 WSL 交叉编译产出 Windows 安装包；在干净的 Windows 10 与 11 上安装、启动、卸载 —— **不勾**：安装 / 启动 / 卸载在本机 Windows 11（非干净机）通过；Windows 10 与干净机未做。
- 首次运行自动在 %LOCALAPPDATA% 下创建数据目录并生成 device id —— **已勾**（见第 2 项）。
- 10,000 个 Task 时 Today / This Week / Project 列表滚动流畅、无掉帧 —— **不勾**：只有代理指标（可见行数、UIA 响应、内存），掉帧须人手目测。
- 手工清单全部通过 —— **不勾**：各项状态为 托盘 ✅、热键 ✅、自启 ✅、暗色切换 ✅、文件对话框 ✅（打开 / 指定路径保存 / 取消）、IME 👤、Explorer 文件拖入 👤、通知 👤。

**人手复验步骤**（在 Windows 上运行 `build\windows-amd64\Todo.exe` 或安装后的 exe；手法同票 01）

1. **IME**：切到微软拼音中文模式，依次在「新任务标题」框（Enter 新建）、详情里的「备注」多行框、快速捕获框（`Alt+Space`）、搜索框（`Ctrl+F`）里打 `nihao`：候选窗应贴在光标正下方、预编辑带下划线、空格上屏「你好」；再上屏一个词后按两次 Ctrl+Z，每次撤掉一个词、光标位置正确。换一个第三方输入法重复。
2. **Explorer 文件拖入**：从资源管理器拖任意文件到主窗口右侧详情面板（先选中一个任务），区域高亮、松手后附件列表出现该文件；拖到窗口其它位置不应生效。
3. **截止日 09:00 通知**：给一个任务设截止日 = 明天，设置里「截止日通知」保持开；第二天 09:00 后（应用一直在运行，或 09:00 之后才启动）应只收到一次系统通知；当天不再重复；只设计划日的任务不提醒。
4. **10k 目测**：先备份 `%LOCALAPPDATA%\todo`，`scripts\windows\seed.ps1 -ExePath <Todo.exe> -Count 10000` 后启动，切到今天 / 本周 / 某个项目，用滚轮与 PageDown / End 连续滚动并拖动窗口大小，目测是否掉帧、首帧是否卡顿；测完退出应用并删掉 `todo.db*` 恢复备份。
5. **干净 Windows 10 / 11**：在干净账户或虚拟机里运行 `todo-setup-1.0.0-amd64.exe`（含 `/S` 静默安装），启动、首启建库、再运行 `Uninstall.exe /S`，核对安装目录 / 注册项 / 开始菜单与 `Run\Todo` 残留。

**顺带发现（本次未改代码，供决定）**

1. **`Run\Todo` 卸载后残留**（已知，第一条 Comments 第 2 点）：本次实机复现，卸载后值仍指向已删除的 exe。
2. **副屏（负坐标显示器）上菜单下拉弹到主屏**：窗口在 x=-1900 时「文件」的下拉菜单出现在 (0,121)，像是弹出位置把 x 夹到 0；疑似上游 mygo 的弹出定位问题（主屏正常）。
3. **UIA 提供者被高频轮询时内存线性增长**：约 1.1 KB / 请求、不回落，CPU 约 0.6 核（上游 mygo）。读屏软件用户长时间开着大列表时可能受影响，可用 NVDA + 10k 数据观察。
4. **视图快捷键 Ctrl+1/2/3 在本机被别的软件的全局热键占用**：应用层面无法察觉，用户只会觉得快捷键「不灵」；快捷键不可改。可在 README 里说明，或考虑让视图快捷键可配置。
5. **没有单实例保护**：两个实例能同时打开同一个库（第二个实例会在 stderr 报 `global shortcut "Alt+Space": … Hot key is already registered`，但窗口照常打开）。
6. **`Ctrl+→` 在收件箱里只生效一次**（任务一有计划日就离开收件箱视图、选中被清空）——符合视图语义，但体验上值得斟酌。
7. mygo 的日期选择器按钮、回收站的 `Row + Text` 渲染等对读屏的友好程度未评估（👤）。

**状态**：自动化能做的项都已完成并有证据；剩余的 IME、Explorer 文件拖入、09:00 通知、10k 目测流畅度、干净 Windows 10 / 11 都是只有人手能做的项，票改为 `ready-for-human`。新增文件：`scripts/windows/manual-checks/uia.ps1`（助手库）、`scripts/windows/manual-checks/README.md`（用法与坑）、`.scratch/v1/evidence/14-*.png`（30 张）。没有改 Go 代码，无需重新打包。
