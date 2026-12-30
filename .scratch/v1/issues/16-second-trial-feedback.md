# 16: 第二次试用反馈：已完成可见、可取消完成、视图可自定义、任务行美化

**What to build:** 又一天试用后报告的四个问题：

1. 勾选完成任务后，虽然「⋯」菜单里「显示已完成」是打开的，但在今天 / 本周 / 本月 / 未来 / 随时等视图里看不到已完成的条目，像是凭空消失了。
2. 勾选了子任务之后，无法再点那个已填充的勾选框来取消完成。
3. 侧栏的视图太多；默认只要收件箱、今天、未来三个，其余视图通过「自定义视图」按需添加。
4. 列表顶部出现文字重叠（空列表的「新建任务」压在第一行上），勾选圆圈、拖拽手柄、子任务折叠箭头三个图标不协调；请美化助手给出重设计规格（来自 bot 美化助手）。

**Status:** ready-for-agent

- [x] 所有任务视图在「显示已完成」打开时保留已完成的条目（加删除线），关闭时隐藏；已完成视图不受这个开关影响
- [x] 已完成的勾选框再点一次可取消完成（`Space` 与右键菜单同样），子任务在列表与详情面板都能取消
- [x] 侧栏视图默认只有收件箱 / 今天 / 未来，可通过「自定义视图」对话框添加或移除其余视图，设置持久化且至少保留一个
- [x] 任务行重设计：拖拽手柄 6 点图标（悬停或选中才显示）、勾选框、SVG chevron 折叠箭头，统一 24×24 命中区与 12×12 字形
- [x] 空状态与草稿行移出列表流，草稿行在标题下方、列表上方，不再与第一行重叠
- [x] core / ui 测试覆盖以上全部行为，`go test ./...`、`go vet ./...`、`gofmt -l .` 全绿

## Comments

### 2026-12-30 · agent：已实现

- **已完成可见（1）**：`store` 新增 `TodayAllTasks`、`AllTasks`；`core` 新增 `TodayWithCompleted`、`ThisWeekWithCompleted`、`ThisMonthWithCompleted`、`UpcomingWithCompleted`、`AnytimeWithCompleted`，原有未完成视图保持原契约（周回顾 / 计数 / 通知不受影响）。`ui.viewTasks` 统一读含已完成的版本，`visibleRows` / `filterSectionsCompleted` 在「显示已完成」关闭时过滤已完成的 Task 并丢掉空分段；已完成视图始终显示全部已完成条目，且不再显示「显示已完成」开关。顺带修掉已完成视图页头计数恒为 0 的问题（`countAllSections`）。
- **取消完成（2）**：`core.ReopenTask(ctx, id)` 清空 `completed_at` 并写 `OpReopen` 出箱行；未完成的 Task 幂等不变。UI `reopenTask` 重新加载视图并 toast「已取消完成：<标题>」；`taskCheck` 未勾 → 完成、已勾 → 取消完成（行内、子任务行、详情面板子任务通用），`Space` 在已完成条目上取消完成，右键菜单对已完成条目显示「取消完成」。`taskAnywhere` 让详情面板里的子任务也能完成 / 取消完成。
- **视图自定义（3）**：`core` 设置新增 `sidebar_views`（`Settings.SidebarViews`、`SetSidebarViews`、`NormalizeSidebarViews`，默认 `inbox,today,upcoming`，非法或空列表返回 `ErrInvalidSidebarViews`）。侧栏「视图」按设置渲染并带 `+` 动作「自定义视图」；`ui/viewcustom.go` 的对话框列出全部 9 个内置视图的勾选框，改动即时持久化；隐藏当前视图时跳到第一个保留的视图；最后一个视图无法取消并 toast「至少保留一个视图」。`Ctrl+1…7` 固定快捷键仍可用，不论视图是否在侧栏显示。
- **美化助手重设计（4）**：按 bot 给出的规格把三个前置控件换成 SVG 图标（`gripIcon` 6 点抓手、`checkIcon` 线宽 1.75、`chevronDownIcon` / `chevronRightIcon`），统一 24×24 命中区、圆角 `radiusChip`、`SurfaceHover` 悬停底；顺序改为拖拽 → 勾选 → 折叠；拖拽手柄仅悬停或选中时淡入并保留占位；无子任务的行保留 24 宽折叠占位，所有标题左对齐；行高 36。空状态和草稿行从 `List.Children` 移到页头与列表之间，草稿行带对齐的占位圆，空状态按钮为带边框的 32 高按钮。与之冲突的一点：bot 规格说已完成勾选框不可反勾，但用户明确要求可取消，所以保留了反勾且 tooltip 改为「取消完成 · Space」。
- 测试与文档：`core/feedback_test.go`（含完成视图、`ReopenTask`、`sidebar_views`）、`ui/feedback_test.go`（自定义视图对话框、控件对齐不重叠、草稿行位置）；更新既有测试适配默认三视图与已完成默认可见（`showAllViews` 辅助）；README 与 GLOSSARY 更新。
