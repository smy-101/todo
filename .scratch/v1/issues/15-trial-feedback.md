# 15: 首次试用反馈：新建入口、日期视图、设置入口、存储位置、子任务、勾选框

**What to build:** 实际试用一天后报告的七个问题：

1. 应用里没有触发新建任务的按钮，只能按 Enter。
2. 在今天视图里新建任务，任务没出现在今天，跑到了收件箱。
3. 新建了「下周三去西湖」，因为是跨月（12 月里写「下周三」= 1 月 6 日），界面上找不到它。
4. 窗口上方只有一个孤零零的「文件」菜单，希望右下角有个设置图标。
5. 存储位置希望能改。
6. 给任务加了子任务，看不出关联：子任务跑到「随时」，没有任何地方显示它属于哪个主任务。
7. 没有勾选框来结束一个任务。

**Status:** ready-for-agent

- [x] 视图标题行有「新建任务」按钮（空状态里也有），点击等同 Enter；已完成 / 周回顾 / 回收站不提供
- [x] 在今天 / 本周 / 本月新建的任务计划日设为今天，在未来设为明天，留在新建它的视图里
- [x] 新增「未来」视图：计划日晚于今天的未完成任务，按月分段，行上显示计划日；`Ctrl+5`，随时与已完成顺延到 `Ctrl+6` / `Ctrl+7`
- [x] Windows / Linux 不挂菜单栏；窗口底部栏右下角是设置齿轮，左下角是快捷键入口；备份移入设置窗口
- [x] 设置窗口里数据目录可「更改…」：选择空目录 → 确认 → 复制快照与附件 → 记下新位置 → 重启
- [x] 收件箱把子任务列在主任务下面（可折叠）；详情面板列出子任务、子任务显示「所属任务」；平铺视图里子任务行在标题前标出主任务
- [x] 任务行开头是圆形勾选框，点击完成任务
- [x] core / ui 测试覆盖以上全部行为，`go test ./...`、`go vet ./...`、Windows 交叉编译全绿

## Comments

### 2026-12-30 · agent：已实现

- **新建入口（1）**：`ui/pageHeader` 在视图标题行里加了「+」图标按钮（`plusIcon`，标签「新建任务」，tooltip「新建任务 · Enter」），点击调用 `startCreating`，与 `Enter` 同一路径；`canCreateIn(view)` 在已完成、周回顾、回收站不显示。列表空状态在提示文字下面也放一个「新建任务」按钮，同样只在能新建的视图出现。新增 `ui/create_test.go` 覆盖按钮、空状态按钮、不可新建视图没有按钮。
- **新建落在哪个视图（2）**：`core.NewTask` 新增 `PlannedDate` 字段（`CreateTask` 原本只经 `createTask` 内部带日期，现走 `in.PlannedDate`）。`ui.commitDraft` 用 `draftPlannedDate()` 按当前视图决定默认计划日：今天 / 本周 / 本月 → 今天，未来 → 明天，其余（收件箱 / 随时 / 项目 / 目标）仍不带日期。任务行上随即显示日期 chip，点它可改期。在**随时**新建的任务还没有归类，只能进收件箱，所以新建后用 toast 说一句「已加入收件箱：归到项目、目标或主任务后才会出现在随时」。测试：`TestTaskCreatedInAnytimeJoinsTheInboxAndSaysSo`。
- **「未来」视图（3）**：`core.Service.Upcoming(ctx)` 返回计划日晚于今天（`planned_date > today`）的未完成 Task，按自然月分段（`TaskSection.Start/End` 为该月首末日），月内按计划日再按 Order，空月不返回；只读 `UnfinishedTasks`，与 10k 规模的其他视图查询同一路径。`ui` 侧新增 `viewUpcoming`（侧栏「未来」，`upcomingIcon`，`Ctrl+5`），`sectionHeader` 用 `monthSectionLabel`（当年只写「1月」，跨年写「2027年1月」），行上的计划日 chip 总是显示。为腾出 `Ctrl+5`，随时改 `Ctrl+6`、已完成改 `Ctrl+7`（`viewIDs` / `viewKeys` / 帮助浮层 / README / 侧栏 tooltip / 测试同步）；侧栏计数新增 `Upcoming`。GLOSSARY 增加 Upcoming（并修正 This Week 的 _Avoid_ 不再包含 Upcoming、Planned Date 的说明补上 Upcoming）。
- **去掉菜单栏、加设置入口（4）**：`main.go` 的 `setMainMenu` 只在 macOS 设置菜单（macOS 的菜单栏属于应用，按惯例保留）；Windows / Linux 的窗口不再挂菜单栏。`ui.View` 在三栏下面加一条 `footerStyle` 的底部栏（`windowFooter`）：左「快捷键」（`?`）右「设置」齿轮（`settingsIcon`，`Ctrl+,`），`OpenSettings` 不变。备份入口移进设置窗口「数据 › 备份 › 备份数据…」（`Ctrl+Alt+B` 仍在）。
- **数据目录可改（5）**：新包 `internal/datadir`：`Default()` = `os.UserCacheDir()/todo`，`Current()` 读默认目录下的 `data-location.json`（`{"dir": "..."}`）决定实际目录，损坏 / 相对路径记日志回落默认；`Remember(dir)` 原子写指针（临时文件 + rename），`Forget()` 删指针。`main.go` 的 `dataDir()` 改用 `datadir.Current()`（`-seed` 也走它）。`core.Service.CopyDataTo(ctx, dir)`：用与 Backup 相同的 `VACUUM INTO` 生成一致快照，连同 `attachments/` 复制到目标目录（链接附件不复制），在目标目录内的临时子目录里完成后再 rename 到位；目标已有 `todo.db` 返回 `ErrDirHasDatabase`，缺附件目录返回 `ErrAttachmentDirMissing`；原目录的数据不动。`ui.SystemHost` 新增 `PickDirectory()` / `SetDataDir(dir)` / `Relaunch()`，`platform.SystemHost` 用 `mygo.Dialog.Open{Directory: true}`、`datadir.Remember`、`mygo.App.Relaunch()` 实现。设置窗口新增「数据」组（数据目录 + 「更改…」、备份），点「更改…」在后台跑目录选择器 → `askRelocate` 校验（非绝对路径、当前目录、已有 `todo.db` 各自给提示）→ `relocateDialog` 确认（选到云盘目录时附警告）→ 后台 `CopyDataTo` + `SetDataDir` → 关设置窗口 + `Relaunch`；失败停在原目录并提示。新增 `docs/adr/0003-user-chosen-data-directory.md`。
- **子任务归属（6）**：`store.InboxAllTasks` 改为递归 CTE：仍以无父级、无计划日的任务为根，向下带出所有 `parent_type = 'task'` 的活动子任务（与 `ProjectTasks` 同形）；`core.InboxWithCompleted` 随之返回树，`core.Inbox` 仍是根任务。`ui.buildRows` 把收件箱也按树展开（`isTreeView` 含收件箱），主任务带折叠开关，`treeSearchVisible` 同样用于收件箱。`core.Service.Subtasks(ctx, id)`（`ChildrenTasks`，含已完成、不含已删）与 `ParentTask(ctx, id)`（返回父任务，父任务已删也返回；不存在返回 `ErrNotFound`）、`ParentsOf(ctx, tasks)`（批量子任务 → 父任务，供平铺视图的行用）。详情面板「子任务」组列出子任务（勾选框 + 就地改名），归属组新增「所属任务」；`ui.createSubtask` 让子任务继承父任务的计划日（父任务无日期则仍无日期），新建的子任务会被选中，所以在今天 / 本周 / 本月 / 未来也能看到它。平铺视图（今天 / 随时 / 未来 / 周 / 月 / 已完成）里深度 0 的子任务行在标题前加一个 `parentChipStyle` 的 chip 显示主任务标题（`parentOf` 先看当前列表里的父任务以便改名后即时跟着变，否则用 `loadView` 预读的 `parents` 信号）。新测试 `ui/subtasks_test.go`；`core/task_test.go` 增补 `Subtasks` / `ParentTask` / `ParentsOf` / 收件箱树 / 带计划日创建；`core/goal_test.go` 里「移出目标回收件箱」的断言改为期望带回子任务。
- **完成勾选框（7）**：`ui.taskCheck(task)`：`mui.CheckboxBase(done)` 加 `.Role(CheckBox)`、`.Label("完成：<title>")`、tooltip「完成 · Space」，自绘 16 DIP 圆形框（未完成：1.5 DIP 描边、hover 变强调色；已完成：`Text` 色填实 + `checkIcon` 对勾），放在任务行最前（缩进之后、拖拽手柄之前）；详情面板的子任务行复用同一个。只有 `Watch` 的初始回调不算点击（`on == completed` 直接返回），所以行重绘不会误完成；点击已勾选的框不会反完成（v1 不做重新打开）。`ui/subtasks_test.go`、`ui/shell_test.go` 既有 Space 测试继续通过。
- 测试与文档：新增 `ui/create_test.go`（新建按钮、空状态按钮、今天 / 本周 / 本月 / 未来新建的默认计划日、随时新建的提示）、`ui/subtasks_test.go`、`ui/datadir_test.go`（底部栏设置按钮、更改数据目录成功 / 取消 / 目标已有库 / 当前目录 / 选择器报错 / 云盘警告）、`core/views_test.go` 的 `TestUpcomingListsTasksAfterTodayByMonth`、`core/backup_test.go` 的 `CopyDataTo`、`internal/datadir/datadir_test.go`、`main_test.go` 的 `TestDataDirFollowsTheDirectoryTheUserChose`；`screenshots_test.go` 增加未来 / 随时页与子任务样例。README 更新快捷键表、数据目录、备份恢复、运行说明；GLOSSARY 增加 Upcoming 与 Data Directory。`go test -count=1 ./...`、`CGO_ENABLED=0 go test -count=1 ./...`、`go vet ./...`、`gofmt -l .`、`GOOS=windows GOARCH=amd64 go build ./...` 全绿；`go list -deps ./core` 仍不含 mygo。
- 留给 Windows 手工验证：窗口无菜单栏、底部栏齿轮与 Ctrl+, 打开设置；点勾选框 / 标题行「+」/ 空状态按钮；未来视图与 Ctrl+5/6/7；收件箱子任务树折叠与详情面板子任务列表；设置里「更改…」弹出系统目录选择器→确认→复制并重启，新实例从新目录打开、原目录保留（以及取消 / 目标已有 todo.db / 云盘目录警告各路径）。
