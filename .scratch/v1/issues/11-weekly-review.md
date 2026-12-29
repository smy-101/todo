# 11: Weekly Review 页

**What to build:** 侧栏新增"周回顾"入口，打开一页三块内容：本周完成（按天列出）、逾期待 Rollover（一键全部或逐条顺延到下周一）、下周计划（把任务拖进下周，即为其设定下周某天的 Planned Date）。到期的 Goal Check-in 也出现在此页，可直接进入 Goal 详情记一笔。

**Blocked by:** 06 This Week / This Month / Anytime / Rollover, 10 Goal

**Status:** ready-for-agent

- [ ] 固定时钟测试：本周完成只含按周起始日算在本周内完成的任务
- [ ] 逾期待 Rollover 列出所有 Overdue 且未完成的 Task；"全部顺延"后它们出现在下周一
- [ ] 下周计划区可把任意任务拖到下周某天，Planned Date 即为该天
- [ ] 到期 Check-in 的 Goal 显示在该页并可跳转到其详情
- [ ] core 测试：WeeklyReview 三块的成员规则；UI 测试：拖进下周写日期

## Comments
