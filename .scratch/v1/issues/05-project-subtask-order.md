# 05: Project 与 Subtask：树、归属、Order 拖拽、级联、Project 完成

**What to build:** 侧栏出现 Project 列表：新建、改名、手动完成、归档、可选 Deadline（逾期标记）。Task 可以在详情面板设置归属 Project，或拖进侧栏的 Project；Project 内 Task 可展开出 Subtask，层级不限（3 层内体验良好：缩进、折叠、展开）。同级之间拖拽即 Order，顺序持久化。Project 的子项全部完成时界面提示"是否把项目标为完成？"。删除 Project 级联软删除其全部 Task（含 Subtask），恢复亦级联。有归属的 Task 离开 Inbox。

**Blocked by:** 04 日期与 Today

**Status:** ready-for-agent

- [x] 侧栏可新建 / 改名 / 完成 / 归档 Project；完成的 Project 折叠到"已完成"分组
- [x] Task 设归属后出现在该 Project 下且不再在 Inbox；可改归属
- [x] Subtask 至少 3 层缩进正确、可折叠 / 展开
- [x] 拖动一行到新位置后顺序持久化，重启后不变；拖到另一个父级下即改归属
- [x] Project 子项全部完成时出现提示；选"是"则 Project 完成，选"否"保持
- [x] 删除 Project 后其全部 Task 与 Subtask 从各视图消失、在 Trash 中可见；恢复 Project 后全部回来
- [x] Project 设 Deadline 后逾期标红
- [x] core 测试：级联软删 / 恢复、Order 持久化、归属变更后离开 Inbox；UI 测试：拖拽重排写 Order

## Comments

### 2026-12-29 · agent：已实现

- `core` / `store`：新增 `Project` 实体与用例——`CreateProject` / `UpdateProject`（标题 trim、空标题 `ErrEmptyTitle`、`Deadline` 按 `YYYY-MM-DD` 校验）、`CompleteProject`（手动完成）、`ArchiveProject`、`DeleteProject` / `RestoreProject`（级联软删除与级联恢复：Project 下的 Task 与 Subtask，以及挂在它们上面的 Attachment 在同一事务里写 deleted/deleted_at 与 outbox；恢复只带回随 Project 一起删除的子项，之前单独删除的仍留在 Trash）、`Projects` / `TrashProjects`、`ProjectTasks`、`ProjectCanComplete`（暴露"全部子项已完成"事实，供 UI 询问）、`ProjectDeadlineOverdue`（固定时钟、未完成且 Deadline 早于今天）、`ProjectForTask`。Task 侧新增 `TaskParent`、`ParentProject` / `ParentTask`、`CreateTask` 的父级参数、`MoveTask`（换归属，拒绝不存在父级 `ErrInvalidParent` 与成环 `ErrCycle`，移动父任务时子树跟随）、`ReorderTasks`（写同级 `sort_order`，未知/重复兄弟 `ErrInvalidOrder`，未列出的兄弟保持相对顺序排在后面）。新增迁移 `0002_project_archived_at.sql` 给 `project` 加 `archived_at`（未改 `0001`），`store` 新增 Project 持久化、递归 `ProjectTasks`、`ChildrenTasks` 与级联事务，所有写操作照常写 outbox；`schema_migrations` 测试期望更新为 2。
- `ui`：侧栏"项目"分组支持 `+` 新建项目、右键菜单重命名 / 完成项目 / 归档 / 删除项目；完成的 Project 折叠进可展开的"已完成项目"分组；Project 可设 Deadline（列表头日历弹层），逾期在侧栏与标题处标红。详情面板新增"所属项目"下拉（可改为其他 Project 或"无项目"）与"添加子任务"输入框；有归属的 Task 离开 Inbox。Project 视图以树形平铺列表显示任意层级 Subtask：按层级缩进、三角折叠 / 展开（默认展开）；同级拖拽由 `ListElement.Reorder` 重排并调用 `core.ReorderTasks` 持久化 Order；Task 行左侧拖拽把手可拖到另一个 Task 上作为 Subtask，整行或把手拖进侧栏 Project 即改归属；在 Project 视图按 Enter 新建直属 Task。完成 Task 后 core 判定 `ProjectCanComplete` 为真时弹出"是否把项目标为完成？"（`AlertDialog`，选"是"完成项目，选"否"保持）。所有业务规则仍在 `core`，`ui` 只做适配。
- 测试：`core/project_test.go`（固定时钟、真 SQLite、`t.TempDir()`）覆盖 Project 创建 / 改名 / 完成 / 归档与重启持久化、Deadline 逾期判定、归属 Project 后离开 Inbox 与改归属、Project 可完成状态、删除 Project 级联软删 Task/Subtask/Attachment 与恢复（含单独删除项不复活）、同级 Order 持久化与重启不变、拒绝成环与非法父级、`ProjectForTask`；`ui/project_test.go` 以 `ui.NewTester` 与真 SQLite/core 覆盖侧栏新建 / 改名 / 完成折叠 / 归档、详情面板与拖进侧栏 / 拖到 Task 改归属、3 层 Subtask 缩进与折叠 / 展开、拖拽重排写 Order 且重启后顺序不变、完成提示选是 / 选否、Project Deadline 逾期标记与日历修改 / 清除、侧栏删除 Project 级联消失与 core 恢复后回来。`go test -count=1 ./...`、`CGO_ENABLED=0 go test -count=1 ./...`、`go vet ./...` 全绿。
