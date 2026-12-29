# 11: Weekly Review 页

**What to build:** 侧栏新增"周回顾"入口，打开一页三块内容：本周完成（按天列出）、逾期待 Rollover（一键全部或逐条顺延到下周一）、下周计划（把任务拖进下周，即为其设定下周某天的 Planned Date）。到期的 Goal Check-in 也出现在此页，可直接进入 Goal 详情记一笔。

**Blocked by:** 06 This Week / This Month / Anytime / Rollover, 10 Goal

**Status:** ready-for-agent

- [x] 固定时钟测试：本周完成只含按周起始日算在本周内完成的任务
- [x] 逾期待 Rollover 列出所有 Overdue 且未完成的 Task；"全部顺延"后它们出现在下周一
- [x] 下周计划区可把任意任务拖到下周某天，Planned Date 即为该天
- [x] 到期 Check-in 的 Goal 显示在该页并可跳转到其详情
- [x] core 测试：WeeklyReview 三块的成员规则；UI 测试：拖进下周写日期

## Comments

### 2026-12-29 · agent：已实现

- `core`：新增 `WeeklyReview` 结构（`Completed` / `Overdue` / `NextWeek` / `Plannable` / `DueCheckIns`）与查询用例 `Service.WeeklyReview(ctx)`，以及 `RolloverAllOverdue(ctx)`。本周完成按设置里的周起始日计算本周范围（周一 / 周日 / 周六起始，跨年周同样正确），取 `completed_at` 落在本周内且未删除的 Task，按完成时刻的本地日历日分段（只返回有完成任务的天，天内按完成时刻升序）；未完成、已删除或上周完成的 Task 都不出现。逾期区返回今天所有 `Overdue`（计划日或截止日早于今天）且未完成的 Task，不限于本周或本月，组内保持 Order；只完成、已删除或未逾期的 Task 不出现。下周计划区固定返回下周的 7 天（`Start` / `End` 为当天日期），按设置里的周起始日排列（周一起始为下周一至下周日，周日起始为下周日下周六，周六起始同理；跨年 / 跨月按日历顺延），每天带上 `planned_date` 落在该天的未完成 Task（含空天，便于作为拖拽落点）；已完成、已删除和无日期 Task 不在其中。`Plannable` 列出其余未完成且尚未在 `Overdue` / `NextWeek` 展示的 Task（含 Inbox 无日期 Task、Today Task、更晚计划的 Task，组内保持 Order；已完成、已删除与已出现在逾期或下周计划中的 Task 不重复列出），与 `Overdue`、`NextWeek` 一起保证每个未完成 Task 在周回顾页都有拖拽来源。`DueCheckIns` 直接复用票 10 的 `DueCheckIns`（到期节奏、归档 / 删除排除与记一笔清除语义不变）。
- Rollover 语义：逐条顺延复用 `Rollover(id, RolloverWeek)`，`RolloverAllOverdue` 则对全库所有 Overdue 且未完成 Task 执行顺延（不再局限于本周 / 本月视图）；两者都把 `planned_date` 设为下周一（始终是下一个周一，与周起始日设置无关）、`rollover_count + 1`，截止日保持不变，与票 06 一致。计划日逾期的 Task 顺延后不再逾期并从该区消失、出现在下周一；仅截止日已过期的 Task 因截止日不变仍按 Overdue 定义留在逾期区（其计划日同样变为下周一）。
- `ui`：侧栏「视图」分组新增「周回顾」入口（视图 `review`），标题「周回顾」；列表区替换为可滚动的周回顾页，含「本周完成」（按天标题 + 已完成 Task）、「逾期待 Rollover」（每行带逐条「顺延」按钮与「已顺延 N 次」，「全部顺延到下周一」在页头）、「下周计划」（下周 7 天按周起始日排列，每天为一个拖拽落点）、「到期 Check-in」区与「可排入下周的任务」区。下周计划每天接受任务拖入：拖拽源为页面上的逾期 Task、下周计划内 Task 以及「可排入下周的任务」区内的任意其余未完成 Task（无日期 Inbox Task 标「无日期」，其他标当前计划日），拖到某天后调用 `UpdateTask` 把 `planned_date` 改为该天（属于 Reschedule，不增加顺延次数），随后重载页面使逾期行消失、任务从可排入区移到对应日期下；各类行复用拖拽手柄与 `taskDrag`。到期 Check-in 行显示 Goal 标题、目标年月、Check-in 节奏、「待 Check-in」（过期时另标「已过期」）与「查看目标」按钮（无障碍标签「打开目标：<标题>」），点击跳转到该 Goal 的详情视图记一笔；返回周回顾时重新查询 `WeeklyReview`，已记一笔的到期 Check-in 不再显示。`ui` 仅做薄适配，不新增业务规则；`ui.Service` 增加 `WeeklyReview` 与 `RolloverAllOverdue`。
- 测试：`core/weekly_review_test.go`（固定时钟、真 SQLite、`t.TempDir()`）覆盖本周完成只含本周内完成（周一 / 周日 / 周六周起始日、跨年周、已删除与未完成排除、天内按完成时刻排序）、逾期区包含所有 Overdue 未完成（跨周 / 跨月 / 无计划仅截止日逾期、已完 / 已删 / 未逾期排除）、逐条与全部顺延（目标下周一、计数 +1、截止日不变、计划日逾期项从逾期区消失并进入下周一、未来与已完成项不变）、下周 7 天按周起始日排列与任务归属（含跨年与周起始日切换）、`Plannable` 列出其余未完成 Task（含 Inbox 无日期、Today、Anytime、更晚计划，排除逾期 / 下周 / 已完成 / 已删除，并验证每个未完成 Task 至少在 Overdue / NextWeek / Plannable 之一有拖拽来源）、到期 Check-in 列表与 Goal Log / `CheckInGoal` 后清除及归档 / 删除 Goal 排除；`ui/review_test.go`（`ui.NewTester` + 真 SQLite/core）覆盖周回顾三块与下周 7 天渲染、本周完成按天展示、逐条与全部顺延后日期 / 计数与位置变化、把逾期 Task 与已排 Task 拖进下周某天写 `planned_date` 且不计数及重启持久、把 Inbox 无日期 Task 与 Today Task 从「可排入下周的任务」区拖进下周某天写 `planned_date` 并重启持久、到期 Check-in 显示并可跳转 Goal 详情记一笔后从周回顾消失。`go test -count=1 ./...`、`CGO_ENABLED=0 go test -count=1 ./...`、`go vet ./...`、`GOOS=windows GOARCH=amd64 go build ./...` 全绿；`go list -deps ./core` 不含 mygo。
