# 07: Quick Capture：托盘 + 全局热键 + 置顶小窗 + 中文日期词

**What to build:** 解决纸笔"忘记写"的核心功能：托盘图标常驻（菜单：打开主窗口 / 快速捕获 / 退出）；全局热键（默认 Alt+Space）在任何应用里弹出一个置顶、无边框的小窗，一行文字回车即在 Inbox 创建 Task，Esc 关闭不创建。标题里的中文日期词（最小集：今天、明天、后天、大后天、周X / 星期X、下周X、月底、下月X号、X月X号）被自动识别为 Planned Date，识别片段高亮显示；删掉片段即取消日期。解析在 core 内部，通过 Quick Capture 用例测试。

**Blocked by:** 04 日期与 Today

**Status:** ready-for-agent

- [x] 托盘图标出现，三个菜单项可用
- [x] 在其他应用获得焦点时按 Alt+Space 弹小窗并聚焦输入框；Esc 关闭且不创建任何东西
- [x] 回车后 Inbox 出现该任务；若含日期词则 Planned Date 已设、任务出现在对应视图
- [x] 日期词最小集每个词各一条 core 测试（固定时钟，含跨周 / 跨月边界）
- [x] 识别片段高亮；删除片段后 Planned Date 取消
- [x] UI 测试（`ui.NewTester`）：回车创建、Esc 关闭、高亮显示

## Comments

### 2026-12-29 · agent：已实现

- `core`：新增 `QuickCapturePreview`、`QuickCaptureMatch` 与 `PreviewQuickCapture(text)` / `QuickCapture(ctx, text)`。`PreviewQuickCapture` 在 `core` 内部按 `Service` 的固定时钟解析中文日期词，返回去掉首尾空白的标题、对应的 `PlannedDate`（无日期词为空）与以 **rune** 偏移表示的第一个识别片段（`Start`/`End` 左闭右开、`Fragment`），供 UI 高亮；`QuickCapture` 用一次写入在 Inbox 创建无父级的 Task（含计划日则不在 Inbox 视图、出现在 Today / This Week / This Month 等对应视图），标题保留用户输入的全部文字（包含日期词，不自动删除），空行返回 `ErrEmptyTitle`。`CreateTask` 与 `QuickCapture` 共用内部 `createTask`，日期词任务只落一行 create outbox。
- 日期词解析规则与边界取舍（最小集，固定时钟 2026-12-29 周二）：`今天` / `明天` / `后天` / `大后天` = 今天 +0/+1/+2/+3 天（`大后天` 跨月跨年）；`周X` / `星期X`（X 为 一…六、日、天，`天` 等同周日）= **不早于今天的最近一次** 该星期（今天周二时 `周五` 为 2027-01-01 跨年；周日时 `周一` 为次日，而不是已过的本周一）；`下周X` = 下一个周一开头自然周的周X（与设置里的周起始日无关，与 `RolloverWeek` 始终坚持周一一致）；`月底` = 当前自然月最后一天（当天就是月底时取当天；2 月按平年 28 / 闰年 29）；`下月X号` = 下一个自然月的 X 号（12 月跨年到次年 1 月；该月没有这一天如 2 月 31 号时不识别）；`X月X号` = 不早于今天的最近一次该月日（今年未过取今年，已过或 1 月等跨年取明年；`2月29号` 取下一个闰年；`2月30号`、`13月1号` 等不存在的日期不识别）。一段文字里出现多个日期词时取**第一个**；前置 `上` / `每` 的 `上周五`、`每星期五` 不识别，避免把不支持的表达误判成 `周五`。数字只支持 1–2 位阿拉伯数字，且不会从更长数字串中间截取。
- `core` 设置：`Settings` 增加 `GlobalHotkey`（默认 `DefaultGlobalHotkey = "Alt+Space"`），新增 `SetGlobalHotkey`（去空白后持久化到既有 `setting` 表，空值返回 `ErrInvalidGlobalHotkey`）；`SetWeekStart` / `SetGlobalHotkey` 互不覆盖对方字段，重开数据库后保留。复用了 06 的 `0003_setting.sql`，本次没有新增迁移、未改已有迁移。
- `platform`（薄包装）：`NewTray(TrayActions)` 用 mygo 托盘创建常驻图标（tooltip `Todo`，菜单恰三项：`打开主窗口` / `快速捕获` / `退出`）；`Hotkey` 包装全局快捷键的绑定/改绑/释放，生产实现为 `MygoShortcuts`（`mygo.GlobalShortcut`），测试用伪 `ShortcutRegistrar` 覆盖绑定、改绑和失败清理。托盘菜单模板与图标 PNG 生成也可在无窗口下测试。
- `ui`：新增 `Capture` 模型与 `View()`（单行 `TextInput`，沿用框架 IME，输入法组合中回车不提交；`OnTextKey` 处理 Esc，窗口快捷键兜底；`OnSubmit` 回车创建并关闭）。`TextInput.TextRanges` 用 `QuickCaptureMatch` 的 rune 范围给识别片段加不透明高亮底色（随主题明暗）；下方提示行实时显示 `计划日：YYYY-MM-DD` 或 `计划日：未设置`，删掉片段后由 core 重新解析即取消计划日。Esc 关闭且清空草稿、不创建；`Capture.Begin()` 供每次弹出前重置并聚焦。`App.Service` 接口补 `PreviewQuickCapture` / `QuickCapture`，新增 `App.Reload()` 供捕获后刷新主窗口当前视图。
- `main.go` 接线：托盘菜单分别显示主窗口、弹出捕获窗、退出；主窗口关闭改为隐藏到托盘（仅托盘创建成功时；托盘失败时保持关闭窗口即退出），`OnWindowAllClosed` 保持后台存活，`OnWillQuit` 销毁托盘并释放热键。捕获窗 `Frameless` + `AlwaysOnTop` + `SkipTaskbar`、固定大小、隐藏创建、`OnClose` 拦截为隐藏；弹出时置中、显示、聚焦窗口与输入框。全局热键从 `core.Settings` 读取 `GlobalHotkey`（默认 `Alt+Space`）后在 `WhenReady` 注册。
- 测试：`core/quickcapture_test.go`（固定时钟、真 SQLite、`t.TempDir()`）对每个日期词分别测试（今天/明天/后天/大后天；`周X` 与 `星期X` 全星期及周日跨周边界；`下周X` 全星期；`月底` 含月末当天/平年与闰年 2 月；`下月X号` 含跨年与不存在的日期；`X月X号` 含今天/已过取来年/跨年/闰日/不存在日期），并覆盖无日期词留 Inbox、含日期词离开 Inbox 且进对应视图、rune 偏移与片段、多词取首个、不支持的 `上周五`/`每星期五`、空行拒绝；`core/settings_test.go` 覆盖全局热键默认值、读写、与周起始日互不覆盖及重开持久；`ui/quick_capture_test.go`（`ui.NewTester`）覆盖聚焦、回车创建到 Inbox 并关闭、Esc 关闭不创建、含日期词回车创建并进入本周视图、高亮像素在输入框内出现且删掉日期词后消失并取消 Planned Date、输入法组合中回车不提交；`platform/platform_test.go` 覆盖托盘三项菜单与回调路由、图标 PNG、热键绑定/改绑/关闭/失败路径。Windows 上托盘图标弹出、其他应用有焦点时 `Alt+Space` 弹窗并获得焦点、中文 IME 候选窗/预编辑属票 14 手工清单；本机 Linux 下全部可编译、`platform` 纯逻辑与 `ui`/`core` 用例均可运行。
- 验证：`go test -count=1 ./...`、`CGO_ENABLED=0 go test -count=1 ./...`、`go vet ./...`、`GOOS=windows GOARCH=amd64 go build ./...` 全部通过；`go list -deps ./core` 不含 mygo。