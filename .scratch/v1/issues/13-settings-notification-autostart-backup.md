# 13: 设置、Deadline 通知、开机自启、Backup

**What to build:** 一个设置窗口：周起始日、全局热键（可改键）、开机自启开关（默认开）、Deadline 通知开关、数据目录位置（只显示）。Deadline 当天早上弹一条系统通知（仅 Deadline，Planned Date 不通知）。Windows 开机自启随设置生效。菜单"备份"生成一个 zip：数据库一致快照（VACUUM INTO）+ 全部附件，这是 v1 唯一的备份手段。

**Blocked by:** 06 This Week / This Month / Anytime / Rollover, 07 Quick Capture

**Status:** ready-for-agent

- [x] 各设置项修改后立即生效并持久化；重启应用保留
- [x] 改热键后旧键失效、新键生效
- [x] Deadline 为今天的任务在早上触发一条通知；关闭开关后不再触发（固定时钟 + 手工验证）
- [x] 开机自启开 / 关在 Windows 上生效（手工验证）
- [x] Backup 生成的 zip 内含快照数据库与 attachments 目录；解压后数据库可用 SQLite 打开并查到全部数据
- [x] core 测试：Backup 产物结构与快照一致性

## Comments

### 2026-12-29 · agent：已实现

- `core` 设置：`Settings` 新增 `Autostart`、`DeadlineNotify`（默认均为开），新增 `SetAutostart(ctx, enabled)` / `SetDeadlineNotify(ctx, enabled)`；复用 `setting` 表（`autostart` / `deadline_notify` 存 `"1"` / `"0"`，缺省或非法值回退默认），未新增迁移、未改 `0001`–`0004`。新增 `ValidateGlobalHotkey(accelerator)`：按 mygo 加速键语法校验（已知修饰键 + 单字符 / 命名键 / `F1`–`F24`；全局热键会吞掉所有应用里的按键，因此必须带 Shift 以外的修饰键或为功能键），`SetGlobalHotkey` 改用它校验（空值、`K`、`Shift+K`、`Ctrl+`、`Foo+K` 等返回 `ErrInvalidGlobalHotkey`）；读到的非法存量值回退默认 `Alt+Space`，`Settings()` 不再因此整体失败。各设置项互不覆盖，重开数据库后保留。
- Deadline 通知语义（`core.Service.DueDeadlineNotifications(ctx)`，`DeadlineNotifyAt = 09:00` 本地时间）：开关关闭或未到 09:00 时返回空且不记录任何状态；到点后**当天第一次检查**返回所有未完成且 `deadline = 今天` 的 Task（仅 Deadline：Planned Date 为今天、已完成、已删除、截止日为昨天 / 明天的都不算，子任务与项目 / 目标下的任务一视同仁），并把当天日期写入 `setting` 表的 `deadline_notified_on`。因此同一天最多一条：之后当天再有任务到期、开关关了又开、重启应用都不再触发；应用在 09:00 之后才启动、或当天晚些时候才打开开关时，第一次检查即触发。到点时没有到期任务也算「今天已提醒」，避免用户上午后手动把某任务改成今天截止时被立刻打扰。系统通知发送失败只记日志、不重试。core 只算出「到点该通知的任务」，不 import mygo。
- 开机自启（`platform`）：`Autostart` 接口（`SetEnabled(bool) error`）。Windows 实现 `WindowsAutostart`：`HKCU\Software\Microsoft\Windows\CurrentVersion\Run` 下写 `Todo = "<当前 exe 完整路径>"`（带引号，路径含空格也安全；用 `golang.org/x/sys/windows/registry`，纯 Go，与 CGO 无关，`go.mod` 中 `golang.org/x/sys` 由间接依赖改为直接依赖），关闭即删除该值（值不存在视为已关）。`main.go` 每次启动按设置同步一次（顺带修正被移动过的 exe 路径），设置窗口切换时再同步一次。Run 项只指向 exe、不带参数，因此开机自启时主窗口照常显示。非 Windows 平台 `NewAutostart()` 返回空实现，任何修改返回 `ErrAutostartUnsupported`，可编译、可测。
- Backup：`store.Store.Snapshot(ctx, path)` 用 `VACUUM INTO ?` 生成一致快照（包含仍在 WAL、尚未 checkpoint 的行；产物是独立的单文件库，不依赖 `-wal` / `-shm`，可用 `sql.Open` 只读打开或 `store.Open` 打开）。`core.Service.Backup(ctx, w io.Writer)` 先把快照写进临时目录，再输出 zip：`todo.db`（快照）+ `attachments/<sha256 前 2 位>/<sha256>`（attachments 目录下全部文件，保持内容寻址布局；跳过正在写入的 `.tmp-*`；「仅链接」的附件文件在应用之外、不复制）。未配置附件目录返回 `ErrAttachmentDirMissing`；附件目录尚不存在时 zip 内只有 `todo.db`。v1 不做导入。
- `ui` 设置窗口：`mui.Dialog` + `mui.Form` 的「设置」窗口，由菜单「文件 › 设置…」或 `Ctrl+,` 打开，含周起始日（票 06 留在视图标题区的「周起始日」下拉予以保留并共用同一信号，两处改动同步生效；是否移除标题区下拉待定）、全局热键（`mui.ShortcutRecorder`）、开机自启开关、截止日通知开关（附说明「截止日当天 09:00 提醒一次当天到期的任务；计划日不提醒」）、数据目录（只显示）。每项修改立即生效并由 core 持久化：周起始日立刻重载当前视图；通知开关由下一次早晨检查读取；开机自启先写系统再存设置，系统拒绝（如非 Windows）时开关弹回、设置不变并显示原因。新增 `ui.SystemHost` 接口（`BindHotkey` / `PauseHotkey` / `ResumeHotkey` / `SaveFileDialog` / `SetAutostart` / `DataDir`），由 `platform.SystemHost` 实现，`App.SetSystemHost` 注入，测试用 fake。
- 改热键：录制期间 `platform.Hotkey.Pause` 先释放旧全局热键（否则系统热键会抢在录制器之前响应），录制结束 `Resume` 重新绑回；录到新键后先 `Bind`（旧键 Unregister、新键 Register）再持久化，旧键立即失效、新键立即生效；系统拒绝（被占用）时旧键自动重新注册、设置不变、输入框回到原键并显示原因；清空热键被拒绝。`Hotkey.Bind` 失败时恢复之前的绑定（此前为失败后不留任何绑定，设置里改键失败会让热键整个失效）。`Rebind` 保持原回调（快速捕获窗）。
- 菜单与快捷键：`platform.NewMainMenu` 用 mygo 原生菜单构建「文件」菜单，含「备份…」（`CmdOrCtrl+Alt+B`）与「设置…」（`CmdOrCtrl+Comma`）中文标签；Windows / Linux 挂到主窗口（`Window.SetMenu`），macOS 走 `App.SetMenu` 并保留系统角色菜单；无标题栏的快速捕获窗口不带菜单栏，托盘菜单保持三项不变。备份快捷键选 `Ctrl+Alt+B` 而非 `Ctrl+Shift+B`（避开搜狗等中文输入法的表情面板热键）。视图内同时注册 `Ctrl+,` 与 `Ctrl+Alt+B`（Windows 上菜单项先于内容响应，不会重复触发），`?` 浮层清单已补上这两项。备份流程：「备份…」弹系统保存对话框（默认文件名 `todo-backup-YYYY-MM-DD.zip`，无扩展名时补 `.zip`），在后台 goroutine 写 zip、界面不卡顿，完成后弹出「备份完成」及路径，失败弹原因且不留下半个文件，取消则什么都不做；进行中忽略重复触发。
- Deadline 通知接线：`ui.DeadlineNotifier`（`Check(ctx)`）调用 core 判定，有任务时经 `ui.Notifier` 接口发一条通知：标题「今天有 N 个任务到期」，正文列出前 5 个标题、更多时追加「等共 N 个任务」；`platform.MygoNotifier` 用 mygo 通知（Windows 为通知区域气泡），测试用 fake。`main.go` 在应用就绪后立即检查一次（应用可能在 09:00 之后才启动），之后每分钟一次，退出时停止。
- 测试：`core/settings_test.go` 覆盖自启 / 通知开关默认开与切换、互不覆盖、重开持久，热键校验的合法 / 非法清单、setter 拒绝非法值与非法存量值回退默认；`core/notify_test.go`（固定时钟）覆盖 08:59 不触发、09:00 触发、同日不重复（含到点后新增到期任务、开关关了又开）、次日再次触发、仅 Deadline（计划日 / 已完成 / 已删除 / 昨天明天截止都不算）、顺序与项目 / 目标下任务、重开数据库后同日不重复、到点时无任务也算已提醒；`core/backup_test.go` 覆盖 zip 结构（`todo.db` + `attachments/xx/sha`，跳过 `.tmp-*`，仅链接不复制，blob 内容一致）、快照一致性（确认 `-wal` 非空时备份，快照用 `sql.Open` 只读打开并与活库逐表计数相同，再用 `store.Open` + core 核对收件箱 / 项目任务 / 目标任务 / 回收站 / 项目 / 目标 / Goal Log / 进度 / 附件 / 设置 / 设备 id 全部一致）、二次备份为最新快照、无附件目录拒绝。`platform/platform_test.go` 扩展热键改绑失败恢复旧绑定、`Pause` / `Resume` / 暂停中改键 / 拒绝路径，新增 `menu_test.go`（「文件」菜单标签、快捷键、点击路由）、`autostart_test.go`（Run 命令加引号、值名、非 Windows 返回不支持）。`ui/settings_test.go` 覆盖 `Ctrl+,` 打开设置并显示全部项与默认值、改周起始日立刻影响周视图并重启保留、录制新热键调用重绑定并持久、Esc / 清空 / 绑定失败各路径、两个开关写系统并持久、系统拒绝时弹回；`ui/backup_test.go` 覆盖 `Ctrl+Alt+B` 备份出 zip（含快照与附件）、取消不写不提示、对话框失败 / 写入失败的提示且无残留文件、进行中忽略重复；`ui/notify_test.go` 覆盖 08:59 不发、09:00 一条、同日静默、关开关后次日上午静默、通知失败上报、超过 5 个任务时的正文；`?` 浮层测试补上 `Ctrl+,` / `Ctrl+Alt+B`。`go test -count=1 ./...`、`CGO_ENABLED=0 go test -count=1 ./...`、`go vet ./...`、`GOOS=windows GOARCH=amd64 go build ./...` 全绿；`go list -deps ./core` 不含 mygo。
- 留给票 14 的手工验证（Windows）：托盘 / 菜单栏「文件 › 备份… / 设置…」与 `Ctrl+,` / `Ctrl+Alt+B`；在设置里录制新热键后，其他应用里旧键不再弹出快速捕获、新键弹出（含录制期间按旧键不会触发）；通知区域在 09:00 后弹出一条到期通知、同日不再弹、关掉开关后不弹；任务管理器「启动应用」里出现 / 消失 Todo，登录后应用自动启动（当前为主窗口显示，是否改为静默到托盘待定）；备份对话框与生成的 zip 可解压、`todo.db` 可用 SQLite 工具打开。
