# 10: Goal：目标年月、量化 + Goal Log + 进度条、子项进度、过期、Check-in

**What to build:** 侧栏出现 Goal 列表。创建 Goal 时设定目标年月、可选的目标值与单位、Check-in 节奏（每月 / 每季）。Goal 详情显示进度条：量化型按全部 Goal Log 之和（允许负数）相对目标值计算，目标值可随时修改；可快速记一笔（"+5" 或 "跑了 5 km"）并查看记录历史。Project 与 Task 可以归到 Goal 下，详情同时显示子项完成比例。目标年月已过且未归档的 Goal 标为"已过期"，由使用者手动归档，不会自动完成或删除。到期 Check-in 的 Goal 被标记，供 Weekly Review 读取。

**Blocked by:** 05 Project 与 Subtask

**Status:** ready-for-agent

- [ ] 新建 / 编辑 / 归档 Goal；目标年月、目标值、单位、节奏均可改
- [ ] 记一笔后进度条立即更新；负数增量正确累加；记录历史可按时间查看、可删除某条记录
- [ ] Project / Task 归到 Goal 后，详情显示子项完成比例；移出后比例更新
- [ ] 固定时钟测试：目标年月已过的 Goal 显示"已过期"；归档后从活动列表消失
- [ ] 固定时钟测试：每月节奏在上次 Check-in 满一月后标记到期；每季同理
- [ ] core 测试：求和 / 负值 / 改目标值 / 到期 / 过期 / 归档；UI 测试：进度条渲染与记一笔

## Comments
