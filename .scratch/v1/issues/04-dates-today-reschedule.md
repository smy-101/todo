# 04: 日期：Planned Date / Deadline / 日历弹层 / Today / Reschedule

**What to build:** 让 Task 拥有时间：在列表行与详情面板点日期位置弹出日历，可分别设置 / 清除 Planned Date 与 Deadline；Ctrl+→ / Ctrl+← 把 Planned Date 改一天。新增 Today 视图：显示 Planned Date 不晚于今天且未完成的 Task，逾期的排在最前并标红；提供"把逾期的改到今天"按钮（一次 Reschedule，不计入顺延次数）。设了 Planned Date 的任务离开 Inbox。Deadline 已过的未完成任务同样标红。

**Blocked by:** 03 UI 外壳

**Status:** ready-for-agent

- [x] 日历弹层能设 / 改 / 清除两种日期；只设其一亦可
- [x] Ctrl+→ / ← 对有 Planned Date 的任务改期一天；对没有的任务以今天为基准
- [x] 固定时钟测试：昨天、今天、未来的任务在 Today 中分别处于正确位置，逾期的置顶并带逾期样式
- [x] "把逾期的改到今天"后，所有逾期项 Planned Date 变为今天，`rollover_count` 不变
- [x] 设了 Planned Date 的任务不再出现在 Inbox；清除日期后又回到 Inbox
- [x] Deadline 已过的未完成任务在列表中标红
- [x] core 测试：Today 成员规则、逾期排序、Reschedule 不计数；UI 测试：日历弹层打开 / 选择 / 清除

## Comments

### 2026-12-29 · agent：已实现

- `core` / `store`：日期使用本地日历日 `YYYY-MM-DD`；`TaskPatch` 新增 `PlannedDate` / `Deadline`（空字符串清除，非法日期返回 `ErrInvalidDate`）。新增 `Today`（未完成且 Planned Date ≤ 今天，逾期项置顶，组内保持 Order）、`TaskOverdue` / `TaskPlannedOverdue` / `TaskDeadlineOverdue`、`Reschedule`（±1 天，无 Planned Date 以今天为基准，不改 `rollover_count`）、`RescheduleOverdueToToday`（所有逾期未完成任务 Planned Date 设为今天，不改 `rollover_count`）、`TodayDate`；`store` 新增 `TodayTasks` / `UnfinishedTasks` 查询。设了 Planned Date 的任务自动离开 Inbox，清除日期后回到 Inbox；Deadline 与 Planned Date 相互独立，只设其一亦可。
- `ui`：侧栏启用"今天"（`Ctrl+2` 切换，其余未实现视图保持禁用），今日视图显示未完成且 Planned Date ≤ 今天的任务，逾期项置顶并显示红色"逾期"标记与逾期日期；Deadline 已过的未完成任务标题、截止日期与标记均标红（`Palette.Danger`）。"把逾期的改到今天"按钮调用 core 的 Reschedule。列表行与详情面板均有"计划日" / "截止日"日期位置，点击打开 mygo 日历弹层，可分别设置 / 修改 / 清除；`Ctrl+→` / `Ctrl+←` 对选中任务改期一天。业务规则都在 `core`，`ui` 仅作薄适配。
- 测试：`core/date_test.go`（固定时钟、真 SQLite、`t.TempDir()`）覆盖日期设置 / 清除 / 校验、Today 成员规则与逾期排序、逾期标记、Reschedule 不计数与无日期基准、跨年、"把逾期的改到今天"不计数、日期重开后仍持久；`ui/dates_test.go` 以 `ui.NewTester` 覆盖 Today 视图与逾期置顶 / 标记、Deadline 逾期标记、日历弹层打开 / 选择 / 修改 / 清除（列表行与详情面板）、Planned Date 进出 Inbox / Today、`Ctrl+→` / `←` 改期、"把逾期的改到今天"按钮。`go test ./...`、`CGO_ENABLED=0 go test ./...`、`go vet ./...` 全绿。
