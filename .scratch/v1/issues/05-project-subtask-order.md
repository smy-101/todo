# 05: Project 与 Subtask：树、归属、Order 拖拽、级联、Project 完成

**What to build:** 侧栏出现 Project 列表：新建、改名、手动完成、归档、可选 Deadline（逾期标记）。Task 可以在详情面板设置归属 Project，或拖进侧栏的 Project；Project 内 Task 可展开出 Subtask，层级不限（3 层内体验良好：缩进、折叠、展开）。同级之间拖拽即 Order，顺序持久化。Project 的子项全部完成时界面提示"是否把项目标为完成？"。删除 Project 级联软删除其全部 Task（含 Subtask），恢复亦级联。有归属的 Task 离开 Inbox。

**Blocked by:** 04 日期与 Today

**Status:** ready-for-agent

- [ ] 侧栏可新建 / 改名 / 完成 / 归档 Project；完成的 Project 折叠到"已完成"分组
- [ ] Task 设归属后出现在该 Project 下且不再在 Inbox；可改归属
- [ ] Subtask 至少 3 层缩进正确、可折叠 / 展开
- [ ] 拖动一行到新位置后顺序持久化，重启后不变；拖到另一个父级下即改归属
- [ ] Project 子项全部完成时出现提示；选"是"则 Project 完成，选"否"保持
- [ ] 删除 Project 后其全部 Task 与 Subtask 从各视图消失、在 Trash 中可见；恢复 Project 后全部回来
- [ ] Project 设 Deadline 后逾期标红
- [ ] core 测试：级联软删 / 恢复、Order 持久化、归属变更后离开 Inbox；UI 测试：拖拽重排写 Order

## Comments
