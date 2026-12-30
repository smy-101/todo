# 17: GitHub issue #1 — 任务行样式优化与自定义日期范围视图

**What to build:** GitHub issue https://github.com/smy-101/todo/issues/1（作者 smy-101）：

1. 目前一个 todo 项目前面的剩余空间有点大，另外 UI 有点难看，期望调研下其他 todo 项目优化下。
2. 自定义视图，期望的是能够自定义时间范围而不是直接提供几个设定好的范围。

**Status:** ready-for-agent

- [x] 调研常见 todo 应用（Todoist / TickTick / Microsoft To Do / Apple Reminders 等）的条目样式与间距约定，记录优化依据
- [x] 减少任务行左侧多余留白：去掉叶子行的折叠占位，拖拽手柄移到行尾悬停/选中才出现，收紧行内间距与列表外边距，保留 24×24 命中区
- [x] 克制的 UI 优化：行高 32、悬停底色、选中仍用 soft accent、分区标题留白、日期 chip / 徽章沿用现有设计语言与主题
- [x] 自定义视图支持自由起止日期的日期范围视图：区间选择器 + 快捷范围（今天 / 本周 / 本月 / 未来 30 天），可命名、编辑、删除
- [x] 自定义视图配置持久化在设置（`custom_views`），按 **Planned Date** 过滤（含首尾），逾期置顶按天分段，与内置日期视图一致，支持「显示已完成」
- [x] core / ui 测试覆盖，`go test ./...`、`go vet ./...`、`gofmt -l .`、`GOOS=windows GOARCH=amd64 go build ./...` 全绿

## Comments

### 2026-12-30 · agent：已实现

- **调研与优化方案**：参考 Todoist、TickTick、Microsoft To Do、Apple Reminders 的常见条目约定——圆形勾选框 16–20 DIP 紧跟标题（间隔 8–12 DIP），拖拽手柄只在悬停/选中时出现且不占据标题左侧，行高约 36–40 DIP，悬停用轻底色，选中用单一柔和强调色；同时保持 24×24 最小命中区（WCAG 2.5.8）。据此把任务行左侧的固定「拖拽手柄 + 勾选框 + 折叠占位」三段 24 DIP 槽位（约 80 DIP）改为「勾选框（+ 仅有子任务时的折叠箭头）」，拖拽手柄移到行尾，叶子标题紧跟勾选框；行高 36→32，行/列表水平内边距 8/16→6/12，悬停加 SurfaceHover 底色，分区标题增加上留白。
- **日期范围视图**：`core` 新增 `CustomView` / `NewCustomView`、`Settings.CustomViews`、`AddCustomView` / `UpdateCustomView` / `DeleteCustomView`（校验非空、唯一名称、合法且不倒置的日期区间，JSON 存 `custom_views`，损坏值回退为空），以及 `CustomRange` / `CustomRangeWithCompleted`（计划日落在 `[Start, End]` 含首尾，与 This Week 一样逾期置顶、按天分段、支持含已完成）。`ui/viewcustom.go` 的「自定义视图」对话框保留内置视图勾选，新增「我的日期视图」列表（编辑 / 删除）和新建/编辑表单：视图名称 + mygo `DateRangeInput` 区间选择器（两月范围日历）+ 快捷范围按钮；侧栏在内置视图后列出自定义视图，视图标题/空状态/新建默认计划日/「显示已完成」/搜索都与内置日期视图一致，删除当前视图回落到侧栏第一个内置视图。
- **测试与文档**：`core/custom_views_test.go`、`ui/custom_range_test.go`；更新 `ui/feedback_test.go`（行控件新布局与左侧留白）与 `ui/project_test.go`（缩进改测勾选框列）；`screenshots_test.go` 增加自定义视图对话框页；README 与 GLOSSARY 更新。
