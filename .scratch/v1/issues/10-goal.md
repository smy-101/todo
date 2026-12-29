# 10: Goal：目标年月、量化 + Goal Log + 进度条、子项进度、过期、Check-in

**What to build:** 侧栏出现 Goal 列表。创建 Goal 时设定目标年月、可选的目标值与单位、Check-in 节奏（每月 / 每季）。Goal 详情显示进度条：量化型按全部 Goal Log 之和（允许负数）相对目标值计算，目标值可随时修改；可快速记一笔（"+5" 或 "跑了 5 km"）并查看记录历史。Project 与 Task 可以归到 Goal 下，详情同时显示子项完成比例。目标年月已过且未归档的 Goal 标为"已过期"，由使用者手动归档，不会自动完成或删除。到期 Check-in 的 Goal 被标记，供 Weekly Review 读取。

**Blocked by:** 05 Project 与 Subtask

**Status:** ready-for-agent

- [x] 新建 / 编辑 / 归档 Goal；目标年月、目标值、单位、节奏均可改
- [x] 记一笔后进度条立即更新；负数增量正确累加；记录历史可按时间查看、可删除某条记录
- [x] Project / Task 归到 Goal 后，详情显示子项完成比例；移出后比例更新
- [x] 固定时钟测试：目标年月已过的 Goal 显示"已过期"；归档后从活动列表消失
- [x] 固定时钟测试：每月节奏在上次 Check-in 满一月后标记到期；每季同理
- [x] core 测试：求和 / 负值 / 改目标值 / 到期 / 过期 / 归档；UI 测试：进度条渲染与记一笔

## Comments

### 2026-12-29 · agent：已实现

- `core`：新增 `Goal`（`Title` / `Notes` / `TargetMonth` `YYYY-MM` / 可选 `TargetValue` / 可选 `Unit` / `CheckinCadence` / `LastCheckinAt` / `ArchivedAt` 与统一审计列，`Equal`、`Quantified`）、`CheckinCadence`（`CheckinMonthly` / `CheckinQuarterly`，`Label()` 为「每月」/「每季」，`ParseCheckinCadence`）、`NewGoal`、`GoalPatch`（标题、备注、目标年月、目标值、`ClearTargetValue`、单位、节奏均可改）、`GoalLog`（`GoalID` / 可负的 `Value` / `LoggedAt` / `Notes` 与审计列）与 `GoalProgress`（`Sum` / `Target` / `Fraction` / `LogCount` / `TaskTotal` / `TaskCompleted` / `ProjectTotal` / `ProjectCompleted` / `TotalChildren` / `CompletedChildren` / `ChildFraction`）。用例：`CreateGoal` / `UpdateGoal` / `ArchiveGoal` / `UnarchiveGoal` / `Goals`（仅活动）/ `ArchivedGoals` / `GoalExpired` / `GoalCheckInDue` / `DueCheckIns` / `CheckInGoal` / `AddGoalLog` / `LogGoalText` / `ParseGoalLog` / `GoalLogs` / `DeleteGoalLog` / `GoalProgress` / `GoalTasks` / `GoalProjects` / `GoalForTask` / `DeleteGoal` / `RestoreGoal` / `PurgeGoal`。新增错误 `ErrInvalidTargetMonth`、`ErrInvalidTargetValue`（目标值必须非零有限数）、`ErrInvalidGoalValue`（Goal Log 值必须有限，允许负数与 0）、`ErrInvalidCheckinCadence`、`ErrInvalidGoalLogInput`、`ErrInvalidGoal`。
- Goal 量化与子项语义：量化进度是全部存活 Goal Log 的 `value` 之和（可负，体重类可直接记负数），`Fraction = Sum / TargetValue`（不截断，目标值须非零，可随时改或清空；目标值清空后仅显示累计值）；`GoalProgress` 的子项 = Goal 自己的任务树（`parent_type='goal'` 的直属 Task 及其 Subtask，按 `completed_at` 计完成）+ `goal_id` 指向该 Goal 的存活且未归档 Project（按手动完成计；Project 内部任务不重复计入），移出 Task/Project 或改 `goal_id` 后比例立即变化。Goal Log 历史按 `logged_at` 倒序（最新在前）；删除记录为软删除，立即从求和与历史中消失。`ParseGoalLog` 取行内第一个数字，纯数字行（`+5`、`-0.5`）不保留备注，其余整行保留为备注（`跑了 5 km` → 值 5、备注 `跑了 5 km`）；`LogGoalText` 直接解析并记一笔。
- 过期与 Check-in 语义：`GoalExpired` 在目标年月早于当前本地月份且未归档时为真；过期的 Goal 留在活动列表仅标「已过期」，不会被自动完成或删除，只能由使用者手动归档（归档后从 `Goals` 活动列表消失，仍在 `ArchivedGoals` 与侧栏「已归档目标」分组可见，可取消归档）。Check-in 状态持久化在 `goal.last_checkin_at`：到期锚点取上次 Check-in（`LastCheckinAt`），从未 Check-in 时取创建时间 `CreatedAt`；每月节奏锚点满 1 个自然月（按目标月末截断，如 1/31 + 1 月 = 2/28）即到期，每季满 3 个月即到期（跨月/跨年/短月均按此规则），到点后 `GoalCheckInDue` 为真且 `DueCheckIns`（供票 11 Weekly Review 读取）列出该 Goal；`CheckInGoal` 记录一次 Check-in 把 `LastCheckinAt` 设为当前时钟；`AddGoalLog` / `LogGoalText` 记 Goal Log 同样视为一次 Check-in 并同步写 `LastCheckinAt`；归档、软删除的 Goal 永不到期。
- Task / Project 归属：`Task.ParentType` 新增 `ParentGoal = "goal"`，`resolveParent` 校验 Goal 存在且未删除（缺失包装为 `ErrInvalidParent`）；`MoveTask` 可将 Task 移入/移出 Goal；归到 Goal 的 Task 因已有父级不再出现在 Inbox（`Inbox`/`InboxWithCompleted` 仍只查 `parent_type IS NULL`），并出现在 Anytime（已归类无日期）。`NewProject.GoalID` 与 `ProjectPatch.GoalID` 扩展（空字符串移出 Goal，`ErrInvalidGoal` 校验）；`GoalForTask` 沿父链返回直属 Goal 或所属 Project 的 Goal。
- 软删除（备票 12）：`DeleteGoal` 同事务软删 Goal 与其存活 Goal Log（`deleted` / `deleted_at` / outbox 同一时间），`RestoreGoal` 只恢复与 Goal `deleted_at` 相同的 Goal Log，`PurgeGoal` 在 Trash 满 30 天后物理删除 Goal 与其 Goal Log 并逐条写 outbox；Goal 下 Project/Task 的级联 Trash 语义留待票 12 统一处理（本票只覆盖 Goal 与其 Goal Log 的基本用例）。
- `store`：新增迁移 `0004_goal_last_checkin_at.sql` 给 `goal` 加 `last_checkin_at`（未改 `0001`–`0003`）；`store/goals.go` 实现 Goal / Goal Log 持久化（`goal_log` 表已存在）、Goal 任务树递归查询（`GoalTasks`）与 `GoalProjects`、软删/恢复/清除事务；所有写操作带审计列并写 outbox（entity_type 为 `goal` / `goal_log`）。`core/persistence_test.go` 的迁移数期望更新为 4。
- `ui`：侧栏「目标」分组出现 Goal 列表与「新建目标」操作；新建/编辑用 `mui.Dialog` 表单（目标标题、目标年月 `YYYY-MM`、可选目标值、单位、Check-in 节奏下拉「每月」/「每季」），保存走 core 校验并把错误显示在表单内；右键 Goal 可「编辑」「归档」，归档后从活动列表消失并折叠进「已归档目标」分组，右键可「取消归档」；侧栏与详情对过期 Goal 标「已过期」，对到期 Check-in 标「待 Check-in」。Goal 视图在列表区显示详情卡：目标年月与节奏、状态标记、编辑/归档/取消归档按钮、量化进度条（`Label("目标进度")`，比例截断到 0–1 以适配 mygo，文本如 `进度：5 / 10 km（50%）`，负增量/改目标值/删除记录后立即刷新）、未设目标值时的累计文本、`子项完成：1/2（50%）` 文本与 `Label("子项进度")` 进度条、所属 Project 可点击打开、快速记一笔输入框（占位 `记一笔，如 +5 或 跑了 5 km`，回车或「记录」提交，解析错误显示提示）、按时间倒序的记录历史与每条「删除记录」按钮；Goal 视图下方复用任务列表显示 Goal 任务树（支持 Enter 新建直属 Goal Task、同级重排、把任务行拖到侧栏 Goal 即归属），任务行/详情面板可进入。Task 详情新增「所属目标」下拉（归属到 Goal 或移出），Project 视图头部新增「项目所属目标」下拉；`ui` 只做适配，无业务规则。
- 测试：`core/goal_test.go`（固定时钟、真 SQLite、`t.TempDir()`）覆盖创建/编辑全部字段与重开持久化、归档/取消归档与列表、输入校验、Goal Log 求和/负值/改目标值/清空目标值/删记录/排序、`ParseGoalLog` 与 `LogGoalText`、过期判定（当月/上月/次年）与归档不标过期、每月/每季 Check-in 到期与跨月/跨年/月末截断/Goal Log 视为 Check-in/归档不到期、Task 与 Project 归属及子项完成比例与移出/改 `goal_id` 更新、归到 Goal 后离开 Inbox、Goal 软删/恢复/30 天清除、outbox 记录；`ui/goal_test.go`（`ui.NewTester` + 真 SQLite/core）覆盖侧栏新建/编辑（字段与节奏）/归档/重启与取消归档、进度条渲染与记一笔（`+5`、`跑了 5 km`）与负增量/改目标值更新及重启持久、记录历史倒序与删除记录后进度更新、Task/Project 归属与子项比例及移出/完成项目更新、固定时钟过期标记与归档消失、Check-in 到期标记与记一笔清除。`go test -count=1 ./...`、`CGO_ENABLED=0 go test -count=1 ./...`、`go vet ./...`、`GOOS=windows GOARCH=amd64 go build ./...` 全部通过；`go list -deps ./core` 不含 mygo。
