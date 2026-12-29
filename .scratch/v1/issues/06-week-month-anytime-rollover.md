# 06: This Week / This Month / Anytime / Rollover / 周起始日

**What to build:** 三个新视图：This Week（从周起始日开始、按天分段，默认周一）、This Month（自然月、按周分段）、Anytime（已归类但没有 Planned Date 的未完成任务）。在周 / 月视图中，逾期任务置顶并提供一键 Rollover：周视图顺延到下周一、月视图到下月 1 号，每个任务的顺延次数 +1 并显示在行上。设置项"周起始日"可改为周日或周六，立即影响周视图分段。

**Blocked by:** 04 日期与 Today

**Status:** ready-for-agent

- [x] 固定时钟测试：本周 / 本月边界（跨月、跨年）的任务归属正确
- [x] 周视图按天分段、月视图按周分段，逾期段置顶
- [x] Anytime 列出没有 Planned Date 的未完成 Task，不含仍在 Inbox 的任务
- [x] Rollover 后 Planned Date 变为下周一 / 下月 1 号，`rollover_count` +1，行上显示次数
- [x] 周起始日改为周日后，周视图分段与"本周"成员随之变化
- [x] core 测试：周月归属、Rollover 目标日期与计数、周起始日参数

## Comments

### 2026-12-29 · agent：已实现

- `core` / `store`：新增 `WeekStart`（`WeekStartMonday` / `WeekStartSunday` / `WeekStartSaturday`，默认周一，`Label()` 给出中文名）、`Settings`、`Settings()` / `SetWeekStart()`（读写持久化设置，非法值返回 `ErrInvalidWeekStart`）。新增 `TaskSection`、`ThisWeek` / `ThisMonth` / `Anytime` 与 `RolloverPeriod`（`RolloverWeek` / `RolloverMonth`）、`Rollover` / `RolloverOverdue`：本周按设置的周起始日取 `planned_date` 在本周（含跨年周）的未完成 Task，按天分段；本月按自然月取成员，按与周起始日对齐的周分段（首尾周裁剪到月内）；两者都把 `Task` 的 `Overdue`（计划日或截止日已过）抽到置顶的逾期段，空分段不返回，组内保持 Order。Anytime 只返回有计划日为空且有父级归属（Project / Task）的未完成 Task，无父级的仍在 Inbox。Rollover 把 `planned_date` 设为下周一（周视图，始终坚持下一个周一，与周起始日设置无关）或下月 1 号（月视图）并 `rollover_count + 1`，不改正截止日；`RolloverOverdue` 只顺延当前周 / 月视图内的逾期项（当前周视图成员仍按周起始日计算）。设置表通过新迁移 `0003_setting.sql` 新增 `setting`（未改 `0001` / `0002`），`Store` 接口新增 `GetSetting` / `SetSetting`，设置不写 outbox；`persistence_test.go` 的表与迁移期望更新为 3。
- `ui`：侧栏启用「本周 / 本月 / 随时」（`Ctrl+3/4/5` 及点击切换），视图标题与空状态补齐中文文案。周 / 月视图以列表粘性分段头展示（逾期段置顶，红色标出；周视图为「12月29日 周二」这类按天标题，月视图为「12月14日 – 12月20日」这类按周标题），逾期任务行带逐条「顺延」按钮与行上「已顺延 N 次」计数，标题区在存在逾期项时显示「全部顺延到下周一 / 下月 1 号」一键按钮并调用 core；周 / 月视图标题区另提供临时「周起始日」下拉（周一 / 周日 / 周六），切换即调用 core 持久化并重载视图（后续 ticket 13 的设置窗口复用 core 接口）。列表行在所有视图统一显示顺延次数；业务规则仍在 `core`，`ui` 仅作薄适配。
- 测试：`core/views_test.go`（固定时钟、真 SQLite、`t.TempDir()`）覆盖本周成员与逾期置顶 / 按天分段（含跨年周）、本月成员与按周分段（含跨月 / 跨年裁剪）、周起始日周一 / 周日 / 周六切换后的成员与分段、设置持久化与重开保留、Anytime 规则、Rollover 目标日期（下周一、下月 1 号、跨年，以及周起始日为周日 / 周六时仍为下周一）与计数、周 / 月视图批量顺延边界；`ui/views_test.go` 以 `ui.NewTester` 覆盖本周 / 本月分段与逾期置顶、Anytime 渲染与过滤、三个视图空状态与 `Ctrl+3/4/5` / 侧栏切换、逐条与全部顺延后的日期 / 计数及行上次数显示、周起始日切换后分段与「本周」成员变化及重启持久。`go test -count=1 ./...`、`CGO_ENABLED=0 go test -count=1 ./...`、`go vet ./...` 全绿，`go list -deps ./core` 不含 mygo。
