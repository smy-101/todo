# 12: 搜索、Completed 视图、Trash 视图、完整快捷键集

**What to build:** Ctrl+F 打开搜索框，按标题、备注、附件名做大小写不敏感的子串匹配，当前列表实时过滤。Completed 视图按完成的那一周分组展示已完成 Task。Trash 视图列出所有已软删除的 Task / Project / Goal，可逐条或全部恢复；"彻底清除"只对 deleted_at 距今 ≥30 天的项可用，清除后若附件 blob 引用清零则删除文件。补齐全部快捷键并在 `?` 浮层中列出。

**Blocked by:** 08 Attachment

**Status:** ready-for-agent

- [x] 搜索命中标题 / 备注 / 附件名中的子串；清除搜索后列表恢复
- [x] Completed 按完成周分组，跨年周归属正确（固定时钟测试）
- [x] Trash 列出三类实体；恢复后回到原处（Project 恢复级联其子任务与附件）
- [x] 30 天内的项"彻底清除"为禁用；超过后可用，清除后引用清零的 blob 文件被删除
- [x] `?` 浮层列出全部快捷键，且每个快捷键都工作
- [x] core 测试：搜索匹配规则、Completed 分组、清除与 GC 规则；UI 测试：搜索过滤

## Comments

### 2026-12-29 · agent：已实现

- `core` 搜索：新增 `Service.SearchTasks(ctx, tasks []Task, query string) ([]Task, error)`，对传入的当前列表做过滤：标题、备注、以及 Task 上存活 Attachment 的 `original_name` 做大小写不敏感子串匹配，查询首尾空白忽略；空查询匹配传入列表中的全部未删除 Task，结果保持输入顺序，已删除 Task 不匹配。附件名通过新增 `Store.AttachmentNamesForTasks(ctx, taskIDs)` 一次查询（仅 `deleted = 0` 的 Attachment）取得；匹配规则全部在 core，UI 只做实时过滤展示。UI 侧 Ctrl+F 在列表头部打开搜索框（`TextInput` 标签「搜索」，占位「搜索标题、备注、附件名」）并自动聚焦，输入经 `mui.Watch` 调用 core 刷新命中集合，`visibleRows` 对 Inbox / Today / Anytime / Project / Goal 树（命中子任务保留祖先以维持层级）和 This Week / This Month / Completed 的周/天分组做实时过滤、隐藏空分组；「清除搜索」清空查询，Esc 关闭搜索并清空，列表随即恢复。
- Completed 视图：新增 `Service.CompletedByWeek(ctx) ([]TaskSection, error)`，按设置里的周起始日（周一 / 周日 / 周六）计算每个已完成 Task 的完成时刻本地日历日所在周，`Start` / `End` 为周首尾日期；跨年周（如 2026-12-28–2027-01-03）归属正确，按周从新到旧排序、周内按完成时刻从新到旧排序，空周不返回。原 `Completed(ctx)` 保留不变。UI 侧栏启用「已完成」并绑定 Ctrl+6，复用 `TaskSection` 行渲染周标题（`weekSectionLabel`，如 `12月28日 – 1月3日`），额外显示周起始日设置以便观察分组变化；空态为「还没有完成的任务」。
- Trash 与 Goal 级联语义：`core` 新增 `TrashGoals(ctx)`、`CanPurge(deletedAt *time.Time)`（`deleted_at` 满 30 天且非空才为真）、`RestoreAllFromTrash(ctx)`（按 Goal → Project → Task 顺序逐个调用既有恢复用例）以及 `PurgeProject(ctx, id)`；`PurgeTask` / `PurgeProject` / `PurgeGoal` 都要求实体在 Trash 且 `deleted_at` 距今 ≥30 天（不足返回 `ErrPurgeTooEarly`，不在 Trash 返回 `ErrNotInTrash`），都在同一事务内删除记录并逐条写 outbox（`entity_type` 为 `task` / `project` / `goal` / `goal_log` / `attachment`，`op = purge`，保留审计字段并写入当前 `updated_at` / `updated_by_device_id`），随后用 `purgeBlobs` 按 `CountAttachmentsBySHA` 检查引用计数，仅当引用清零时删除内容寻址 blob（共享 blob 保留）。Goal 删除 / 恢复的级联语义与 Project 对齐：`DeleteGoal` 以同一 `deleted_at` 级联软删存活的 Goal Log、`goal_id` 指向该 Goal 的存活 Project 及其整个任务树（含 Subtask）、Goal 自己任务树（`parent_type = goal` 的 Task 与 Subtask）以及这些 Task 的 Attachment；此前单独删除的项目 / Task / Goal Log 保持原 `deleted_at` 不被改写；`RestoreGoal` 只恢复与 Goal `deleted_at` 完全相同的 Goal Log、Project、Task 及对应 Attachment，单独删除的项继续留在 Trash。`PurgeGoal` 级联清除该 Goal 的 Goal Log、Project、Task、Attachment 并做同样的 blob GC；`store` 扩展 `DeleteGoalCascade` / `RestoreGoalCascade` / `PurgeGoal` 参数，新增 `PurgeProject`、`TrashGoals`、`AttachmentNamesForTasks` 及 `store/purge.go` 的批量清除 outbox 辅助函数，未改迁移 `0001`–`0004`（无需新列）。
- Trash 视图：侧栏「视图」区新增「回收站」入口（视图 `trash`，不占 Ctrl+1…6），列表区显示「任务」/「项目」/「目标」三段，逐条列出标题、删除时间、「恢复」与「彻底清除」按钮；「彻底清除」在 `CanPurge` 为假（30 天内）时禁用，30 天后可用并真正执行 `PurgeTask` / `PurgeProject` / `PurgeGoal`；「恢复」调用对应 core 恢复用例，恢复 Task 回到原列表、恢复 Project 回到侧栏并带回子任务、恢复 Goal 回到目标列表；列表头部「全部恢复」调用 `RestoreAllFromTrash`；空态为「回收站是空的」。同时给 Goal 右键菜单补上「删除目标」，使 Goal 可通过 UI 进入 Trash。UI 仍为薄适配器，所有 30 天判断与级联规则都在 core。
- 完整快捷键与 `?` 浮层：`ui` 注册并实现 Enter 新建、Space 完成、Ctrl+E 编辑选中 Task 标题（调用列表 `EditChosen`）、Delete 软删除、Ctrl+1…6 切固定视图（Ctrl+6 为已完成）、Ctrl+F 搜索、Ctrl+→ / Ctrl+← Reschedule 一天、Ctrl+V 粘贴图片为附件、?（Shift+/）打开/关闭快捷键帮助、Esc 关闭搜索或浮层。`?` 用 `mui.Dialog` 显示「快捷键」浮层，逐行列出全部快捷键（含 Ctrl+1…6 的六个视图明细、Ctrl+V 与 Esc），可点「关闭」或按 Esc 关闭；快捷键定义统一在 `ui/shortcuts.go`。
- 测试：`core/search_test.go` 覆盖标题 / 备注 / 附件名大小写不敏感子串匹配、中文标题、空与纯空白查询匹配全部未删除 Task、输入顺序保持与已删除排除；`core/completed_test.go` 覆盖按周分组、跨年周归属、周内与周间排序、空周省略、周起始日切换（周一 / 周日）与已删除排除；`core/trash_test.go` 覆盖三类实体 Trash 列表、逐条恢复与全部恢复、`CanPurge` 30 天边界与 `PurgeProject` 拒绝/成功、Task/Project/Goal 清除后的记录删除与 outbox 审计（含 Goal Log / Project / Task / Attachment）、blob GC、以及 Goal 级联删除/恢复保留单独删除的 Task / Project / Goal Log 及其 Attachment；`ui/search_test.go` 覆盖 Ctrl+F 聚焦、标题 / 备注 / 附件名过滤、清除恢复与 Esc 关闭；`ui/completed_test.go` 覆盖 Ctrl+6 进入已完成、周分组与跨年顺序、周起始日切换后重新分组；`ui/trash_test.go` 覆盖回收站三类实体渲染、恢复后回到原处（Project 带回子任务）、30 天内清除按钮禁用与 30 天后可用并清除、全部恢复；`ui/shortcuts_test.go` 覆盖 `?` 浮层列出全部快捷键并可用按钮 / Esc 关闭、Ctrl+E 行内编辑标题持久化、Goal 右键删除进入回收站；既有快捷键与 02–11 回归测试全部保留通过。`go test -count=1 ./...`、`CGO_ENABLED=0 go test -count=1 ./...`、`go vet ./...`、`GOOS=windows GOARCH=amd64 go build ./...` 全绿；`go list -deps ./core` 不含 mygo。
