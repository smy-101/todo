# 09: Recurring Task：Repeat Rule、完成生成下一实例、单实例改期

**What to build:** 在详情面板给 Task 设置 Repeat Rule：每天、每周几（可多选）、每月几号、每隔 N 天，界面用中文描述（"每周一、三、五"）。勾选完成一个 Recurring Task 时自动生成下一个实例（同属一个序列，各有独立 id 与日期）；单独改某一个实例的日期只影响这个实例，不会修改 Repeat Rule，也不会改动已经存在的其他实例。

**Blocked by:** 04 日期与 Today

**Status:** ready-for-agent

- [ ] 四种规则都能设置、修改、取消；中文描述正确显示
- [ ] 完成实例后立刻出现下一实例，Planned Date 按规则推算；在周 / 月视图中可见
- [ ] 单独改一个实例的日期后，Repeat Rule 与其他已存在实例均不变
- [ ] core 测试（固定时钟）：每天 / 每周几 / 每月几号（含 29–31 日落在短月）/ 每隔 N 天

## Comments
