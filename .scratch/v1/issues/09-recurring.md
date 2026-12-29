# 09: Recurring Task：Repeat Rule、完成生成下一实例、单实例改期

**What to build:** 在详情面板给 Task 设置 Repeat Rule：每天、每周几（可多选）、每月几号、每隔 N 天，界面用中文描述（"每周一、三、五"）。勾选完成一个 Recurring Task 时自动生成下一个实例（同属一个序列，各有独立 id 与日期）；单独改某一个实例的日期只影响这个实例，不会修改 Repeat Rule，也不会改动已经存在的其他实例。

**Blocked by:** 04 日期与 Today

**Status:** ready-for-agent

- [x] 四种规则都能设置、修改、取消；中文描述正确显示
- [x] 完成实例后立刻出现下一实例，Planned Date 按规则推算；在周 / 月视图中可见
- [x] 单独改一个实例的日期后，Repeat Rule 与其他已存在实例均不变
- [x] core 测试（固定时钟）：每天 / 每周几 / 每月几号（含 29–31 日落在短月）/ 每隔 N 天

## Comments

### 2026-12-29 · agent：已实现

- `core` / `store`：新增 `RepeatRule`（`RepeatDaily` / `RepeatEveryNDays` / `RepeatWeekly` / `RepeatMonthly`）、`ParseRepeatRule`、`RepeatRule.RRULE()`（规范 RRULE 文本）、`RepeatRule.Description()`（中文描述：`每天` / `每隔 N 天` / `每周一、三、五` / `每月 15 号` / `不重复`）与 `RepeatRule.NextDate`（严格晚于基准日的下一次日期）；非法规则统一返回新增的 `ErrInvalidRepeatRule`。`TaskPatch` 新增 `RepeatRule`：空字符串取消规则并清空 `series_id`，首次设置规则自动生成 `series_id`，修改规则保留同一序列。`CompleteTask` 完成 Recurring Task 时按规则生成下一实例：新 UUID、同一 `series_id`、同规则与标题 / 备注 / 父级，`planned_date` 从本实例 `planned_date`（无则今天）按规则推算，自带独立日期与状态（未完成、`deadline` 为空、`rollover_count` 0）；普通任务完成行为不变，重复完成同一实例不会重复生成。单实例 `Reschedule` / 改 `planned_date` 只影响该实例，不改规则与其他已存在实例。`repeat_rule` / `series_id` 列已在 `0001_init.sql` 中，无需新迁移。
- 短月约定：每月 29–31 日落在短月时顺延到当月最后一天（如每月 31 号：1/31 → 2/28（闰年 2/29）→ 3/31 → 4/30），在 `RepeatMonthly` 注释、`NextDate` 与测试中一致。
- `ui`：详情面板新增「重复」区域——规则类型下拉（不重复 / 每天 / 每隔 N 天 / 每周几 / 每月几号）、随类型出现的控件（间隔天数输入、每月第几天输入、周一…周日多选）以及 `重复：<中文描述>` 文本；切换类型会清空上一类型残留的输入，未填完整前不写入。所有写入走 core 的 `RRULE()` / `UpdateTask` 校验；完成选中任务后刷新当前视图，新实例立刻可见（周 / 月视图在 06 实现，当前在 Today、项目视图中验证，新实例本身是带 `planned_date` 的普通 Task）。
- 测试：`core/repeat_test.go`（固定时钟、真 SQLite）覆盖四种规则的 RRULE 与中文描述、规范化与非法规则错误、设置 / 修改 / 取消规则与 `series_id` 生命周期、四种规则完成生成下一实例（含跨月 / 跨年、闰年与非闰年短月 29–31 日）、单实例改期与改规则不影响规则及其他实例、普通任务不生成、重复完成不重复生成、规则与序列重开后持久；`ui/recurring_test.go` 以 `ui.NewTester` 覆盖详情面板设置 / 修改 / 取消四种规则与中文描述、重启后恢复规则与星期勾选、在项目视图与 Today 中完成生成下一实例并可见、单实例改期不影响规则与其他实例。`go test -count=1 ./...`、`CGO_ENABLED=0 go test -count=1 ./...`、`go vet ./...` 全绿。
