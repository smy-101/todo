# 04: 日期：Planned Date / Deadline / 日历弹层 / Today / Reschedule

**What to build:** 让 Task 拥有时间：在列表行与详情面板点日期位置弹出日历，可分别设置 / 清除 Planned Date 与 Deadline；Ctrl+→ / Ctrl+← 把 Planned Date 改一天。新增 Today 视图：显示 Planned Date 不晚于今天且未完成的 Task，逾期的排在最前并标红；提供"把逾期的改到今天"按钮（一次 Reschedule，不计入顺延次数）。设了 Planned Date 的任务离开 Inbox。Deadline 已过的未完成任务同样标红。

**Blocked by:** 03 UI 外壳

**Status:** ready-for-agent

- [ ] 日历弹层能设 / 改 / 清除两种日期；只设其一亦可
- [ ] Ctrl+→ / ← 对有 Planned Date 的任务改期一天；对没有的任务以今天为基准
- [ ] 固定时钟测试：昨天、今天、未来的任务在 Today 中分别处于正确位置，逾期的置顶并带逾期样式
- [ ] "把逾期的改到今天"后，所有逾期项 Planned Date 变为今天，`rollover_count` 不变
- [ ] 设了 Planned Date 的任务不再出现在 Inbox；清除日期后又回到 Inbox
- [ ] Deadline 已过的未完成任务在列表中标红
- [ ] core 测试：Today 成员规则、逾期排序、Reschedule 不计数；UI 测试：日历弹层打开 / 选择 / 清除

## Comments
