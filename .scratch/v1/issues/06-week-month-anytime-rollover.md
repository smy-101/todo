# 06: This Week / This Month / Anytime / Rollover / 周起始日

**What to build:** 三个新视图：This Week（从周起始日开始、按天分段，默认周一）、This Month（自然月、按周分段）、Anytime（已归类但没有 Planned Date 的未完成任务）。在周 / 月视图中，逾期任务置顶并提供一键 Rollover：周视图顺延到下周一、月视图到下月 1 号，每个任务的顺延次数 +1 并显示在行上。设置项"周起始日"可改为周日或周六，立即影响周视图分段。

**Blocked by:** 04 日期与 Today

**Status:** ready-for-agent

- [ ] 固定时钟测试：本周 / 本月边界（跨月、跨年）的任务归属正确
- [ ] 周视图按天分段、月视图按周分段，逾期段置顶
- [ ] Anytime 列出没有 Planned Date 的未完成 Task，不含仍在 Inbox 的任务
- [ ] Rollover 后 Planned Date 变为下周一 / 下月 1 号，`rollover_count` +1，行上显示次数
- [ ] 周起始日改为周日后，周视图分段与"本周"成员随之变化
- [ ] core 测试：周月归属、Rollover 目标日期与计数、周起始日参数

## Comments
