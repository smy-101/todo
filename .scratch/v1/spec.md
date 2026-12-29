# Spec: Todo v1 —— 个人本地优先桌面 todo 应用

Status: ready-for-agent

- 日期：2026-12-29
- 词汇依据：`GLOSSARY.md`（本 spec 中的术语均按其定义使用）
- 决策依据：`docs/adr/0001-mygo-native-ui-as-desktop-framework.md`、`docs/adr/0002-sqlite-content-addressed-attachments-webdav-ready.md`
- 调研依据：`docs/research/README.md`

## Problem Statement

我用纸笔管理任务：能随意修改，但经常忘记写、记录不及时。纸笔也没有办法把我几种不同尺度的事情放在一起看——以年为单位的目标（"今年跑多少米"）、期望在一个月内完成的事（"这个月玩完某款游戏"）、每天要做的事、以及一个由很多子项组成、慢慢做完的项目。现有的 todo 应用要么不支持中文输入的桌面体验，要么把数据放在云端，要么对"1–2 年的量化目标"和"没有固定日期、子项会变多的项目"建模得很别扭。

## Solution

一个 Windows 优先、数据全在本地、用 Go + mygo 原生 UI 构建的桌面应用：

- **快速捕获**解决"忘记写"：托盘常驻 + 全局热键，一行文字回车即入 **Inbox**，标题里的中文日期词自动变成 **Planned Date**。
- **一套统一的模型**解决"几种尺度的事"：**Goal**（量化累计 + 可挂子项，每月 **Check-in**）→ **Project**（有终点、无固定日期、子项可增、手动完成）→ **Task** / **Subtask**（任意层级；**Planned Date** 与 **Deadline** 独立；可按 **Repeat Rule** 重复）。
- **视图而不是容器**：**Today** / **This Week** / **This Month** / **Anytime** / **Completed** / **Trash** 都是从日期和状态算出来的，逾期不消失、可 **Reschedule** 或 **Rollover**（计数）；**Weekly Review** 每周把完成、待顺延、下周计划摆在一起。
- **保留纸笔的自由**：一切可拖拽、行内编辑；**Order** 是表达轻重的唯一方式（没有标签和优先级）。
- **附件**默认复制进内容寻址的本地库，原文件移动不受影响。
- **为将来留门**：schema 第一天同步就绪，v2 首选 WebDAV；v1 不实现同步。

## User Stories

### 捕获与 Inbox

1. 作为使用者，我想在任何应用里按全局热键弹出一个置顶小窗，输入一行文字回车就创建一个 **Task** 到 **Inbox**，这样我不会忘记记录。
2. 作为使用者，我想在 **Quick Capture** 里写"周五 交报告"，系统自动把 **Planned Date** 设为本周五并高亮这段文字，这样我不用再点日历。
3. 作为使用者，我想删掉标题里的日期词后，已识别的 **Planned Date** 随之取消。
4. 作为使用者，我想按 Esc 关闭快速捕获窗而不创建任何东西。
5. 作为使用者，我想让托盘图标常驻，从托盘菜单能打开主窗口或快速捕获窗。
6. 作为使用者，我想应用默认开机自启（可在设置里关掉），这样热键随时可用。
7. 作为使用者，我想在 **Inbox** 里看到所有已捕获但尚未归类的 **Task**，并把它们拖进 **Project**、设日期、或归到 **Goal** 下。
8. 作为使用者，一旦一个 **Task** 有了 **Project** / **Goal** 归属或 **Planned Date**，它就不应再出现在 **Inbox** 里。

### Task

9. 作为使用者，我想在任意视图按 Enter 新建 **Task** 并直接行内输入标题。
10. 作为使用者，我想双击标题行内编辑；点日期位置弹出日历，改 **Planned Date** 或 **Deadline**。
11. 作为使用者，我想给一个 **Task** 设 **Planned Date**、**Deadline**、两者都设、或都不设。
12. 作为使用者，我想给 **Task** 写多行纯文本备注。
13. 作为使用者，我想把 **Task** 放进 **Project**，或作为 **Subtask** 挂在另一个 **Task** 下，层级不限。
14. 作为使用者，我想拖拽调整 **Task** 的 **Order**，顺序就是我表达轻重的唯一方式。
15. 作为使用者，我想用 Space 勾选完成；完成的 **Task** 留在原处，可以一键隐藏/显示已完成的。
16. 作为使用者，当我完成一个还有未完成 **Subtask** 的 **Task** 时，我想被询问"是否连同子任务一起完成"。
17. 作为使用者，我想用 Delete 软删除 **Task**，并在 **Trash** 里恢复它。
18. 作为使用者，我想 **Trash** 里的东西 30 天后才允许彻底清除，避免误删。
19. 作为使用者，我想用 Ctrl+F 搜索标题、备注、附件名，结果实时过滤。
20. 作为使用者，我想用 Ctrl+1…6 在固定视图之间切换。

### Recurring Task

21. 作为使用者，我想把 **Task** 设为按 **Repeat Rule** 重复：每天、每周几（可多选）、每月几号、每隔 N 天；界面用中文显示规则（"每周一、三、五"）。
22. 作为使用者，我想勾选完成一个 **Recurring Task** 时自动生成下一个实例。
23. 作为使用者，我想单独改某一个实例的日期，而不影响整个序列。

### 视图与时间

24. 作为使用者，我想 **Today** 视图显示 **Planned Date** 不晚于今天且未完成的 **Task**，逾期的排在最前并标红。
25. 作为使用者，我想在 **Today** 里一键"把逾期的改到今天"——这是一次 **Reschedule**，不计入顺延次数。
26. 作为使用者，我想 **This Week** 从周一开始、按天分段显示；周起始日可以在设置里改。
27. 作为使用者，我想 **This Month** 按自然月、按周分段显示。
28. 作为使用者，我想在 **This Week** / **This Month** 里把逾期的 **Task** 一键 **Rollover** 到下周一 / 下月 1 号，并累计顺延次数。
29. 作为使用者，我想在每个 **Task** 上看到它被 **Rollover** 了几次。
30. 作为使用者，我想 **Anytime** 视图显示已归类但没有 **Planned Date** 的未完成 **Task**。
31. 作为使用者，我想 **Completed** 视图按完成的那一周分组显示已完成的 **Task**。
32. 作为使用者，我想在 **Deadline** 当天早上收到一条系统通知（可关）；**Planned Date** 不触发通知。
33. 作为使用者，我想 **Project** 也可以设可选的 **Deadline**，逾期同样被标记。

### Project

34. 作为使用者，我想创建 **Project** 并不断往里添加 **Task** / **Subtask**。
35. 作为使用者，我想手动把 **Project** 标为完成；当它的所有子项都完成时，我想被提示"是否把项目标为完成"。
36. 作为使用者，我想把 **Project** 归到一个 **Goal** 下。
37. 作为使用者，我想删除 **Project** 时连同其 **Task** 和 **Attachment** 一起进 **Trash**，恢复时一起恢复。

### Goal

38. 作为使用者，我想创建 **Goal** 并设定目标年月（如"今年 12 月"）。
39. 作为使用者，我想给 **Goal** 设目标值与单位（如 500 km），通过快速记录增量（"跑了 5 km"）累计进度，并看到进度条。
40. 作为使用者，我想 **Goal** 也能挂 **Project** / **Task**，按完成比例看进度；量化与子项可以并存。
41. 作为使用者，我想 **Goal Log** 允许负数增量（体重类），并随时修改目标值。
42. 作为使用者，我想每月收到一次 **Goal** 的 **Check-in** 提醒，节奏可改为每季。
43. 作为使用者，我想过了目标年月的 **Goal** 被标为"已过期"而不是自动完成或删除，由我手动归档。

### Weekly Review

44. 作为使用者，我想有一个 **Weekly Review** 页，列出本周完成、逾期待 **Rollover**（一键顺延到下周一）、下周计划（把 **Task** 拖进下周）。
45. 作为使用者，我想到期 **Goal** 的 **Check-in** 出现在 **Weekly Review** 里。

### Attachment

46. 作为使用者，我想把文件从 Explorer 拖进 **Task** 详情区就完成添加，默认复制入库。
47. 作为使用者，我想通过按钮选择文件、或直接粘贴图片来添加 **Attachment**。
48. 作为使用者，我想 **Attachment** 默认复制进应用内部，原文件之后移动也不受影响；也可以选择"仅链接"模式。
49. 作为使用者，我想重复添加同一文件不占两份空间（内容寻址去重）。
50. 作为使用者，我想看到附件名和大小，图片显示缩略图，点击用系统默认程序打开。
51. 作为使用者，我想单文件超过 50 MB 时得到提示，但仍可以添加。
52. 作为使用者，我想删除 **Task** 时其 **Attachment** 随之进 **Trash**，恢复 **Task** 时附件也恢复。

### 布局、设置与系统

53. 作为使用者，我想三栏布局：侧栏（固定视图、**Goal** 列表、**Project** 列表）、任务列表、可折叠的详情面板（备注、日期、附件、归属、**Goal** 的记录与进度）。
54. 作为使用者，我想暗色模式跟随系统。
55. 作为使用者，我想界面是简体中文。
56. 作为使用者，我想在设置里修改：周起始日、全局热键、开机自启、通知开关。
57. 作为使用者，我想菜单里的"备份"生成一个 zip（数据库一致快照 + 全部 **Attachment**），这是我唯一的备份手段。
58. 作为使用者，我想数据存在 `%LOCALAPPDATA%` 下，不会被 OneDrive 之类接管。
59. 作为使用者，我想有 10,000 个 **Task** 时列表滚动仍然流畅。
60. 作为使用者，我想中文输入法在所有输入框里正常工作（候选窗位置、预编辑、撤销）。
61. 作为使用者，我想在 Windows 10 和 11 上安装并运行这个应用。

## Implementation Decisions

### 模块与接缝（已与使用者确认）

- **`core`**（深模块）：小接口、大实现。接口 = UI 需要的全部用例：
  - **Task** / **Project** / **Goal** 的创建、编辑、完成、软删除、恢复、彻底清除
  - **Reschedule**（改日期，不计数）、**Rollover**（到下周一 / 下月 1 号，计数）、**Order** 调整
  - 视图查询：**Today** / **This Week** / **This Month** / **Anytime** / **Completed** / **Trash** / **Inbox**
  - **Weekly Review** 查询（本周完成、逾期待顺延、下周计划、到期 **Check-in**）
  - **Quick Capture**：解析中文日期词并创建 **Task** 到 **Inbox**
  - **Attachment** 添加（复制 / 链接）、打开、缩略图
  - **Backup** 导出
  - 设置读写
  - `core` 接受依赖而不自己创建：存储 Adapter、时钟（"今天"由调用方指定）、附件目录、设置存储。`core` 不 import mygo（ADR-0001）。
- **`store`**：`core` 的内部接缝，唯一 Adapter 是 SQLite（`modernc.org/sqlite`）。只有一个 Adapter，因此不是测试面；SQL 细节由 `core` 接口的测试间接覆盖。
- **`ui`**（薄适配器）：mygo 原生 UI。只做三栏布局、行内编辑、拖拽、快捷键、日历弹层、中文标签，所有业务都调用 `core`。可被整体替换（ADR-0001 的退路）。
- **`platform`**（薄包装）：托盘、全局热键、通知、文件对话框、用系统默认程序打开、开机自启。薄到不需要测试；Windows 手工验证。

### 数据模型（schema）

所有同步候选表（`goal`、`project`、`task`、`goal_log`、`attachment`）统一带：`id`（TEXT UUID 主键）、`created_at`、`updated_at`（ISO 8601 UTC）、`updated_by_device_id`、`deleted`、`deleted_at`。应用一律软删除。

- `task`：标题、备注（纯文本）、`parent_type` + `parent_id`（**Project** / **Task** / **Goal** 之一，或无父级；单亲，不做多重归属）、`planned_date`（本地日历日 YYYY-MM-DD，可空）、`deadline`（同上，可空）、`sort_order`（同一父级下的整数序号，拖拽后重排）、`completed_at`、`rollover_count`、`repeat_rule`（RRULE 字符串，可空）、`series_id`（重复序列标识）。
- `project`：标题、备注、`goal_id`（可空）、`deadline`（可空）、`completed_at`。
- `goal`：标题、备注、`target_month`（YYYY-MM）、`target_value`（可空）、`unit`（可空）、`checkin_cadence`（monthly / quarterly）、`archived_at`。
- `goal_log`：`goal_id`、`value`（可为负）、`logged_at`、备注。
- `attachment`：`task_id`、`sha256`、`size_bytes`、`mime_type`、`original_name`、`mode`（embedded / linked）、`source_path`（linked 模式的原位置）。
- `device`：`device_id`、名称、`created_at`；首次启动生成一次。
- `outbox`：`seq`（INTEGER 自增，唯一允许的自增主键）、`entity_type`、`entity_id`、`op`、`payload`、`created_at`；v1 只写不读。
- `schema_migrations`：版本号 + 执行时间；迁移只做加表 / 加列。

### 行为规则

- **Today** = 未完成 且 `planned_date ≤ 今天`；**Overdue** = `planned_date < 今天` 或 `deadline < 今天` 且未完成。逾期项排在最前并标记。
- **This Week** 以设置里的周起始日（默认周一）计算；**This Month** 为自然月。两者都把逾期段置顶。
- **Reschedule** 不改 `rollover_count`；**Rollover** 把 `planned_date` 设为下一个周一（周视图）或下月 1 号（月视图）并 `rollover_count + 1`。
- **Recurring Task**：勾选完成时，若 `repeat_rule` 非空，按规则生成下一个实例（新 id，同一 `series_id`）；对单个实例改日期不影响序列。
- 完成带未完成 **Subtask** 的 **Task** 时，接口返回"存在未完成子任务"的事实，由 UI 询问并决定是否级联。
- **Project** 手动完成；当其子项全部完成时，接口向 UI 暴露"可完成"状态供提示。删除 **Project** 级联软删除其 **Task** 与 **Attachment**；恢复亦级联。
- **Trash**：`deleted = 1` 的实体；`deleted_at` 距今不足 30 天的禁止彻底清除。
- **Goal**：量化进度 = 该 **Goal** 全部 **Goal Log** 的 `value` 之和；子项进度 = 其下 **Task** 完成比例；`target_month` 已过且未归档 → 显示"已过期"。**Check-in** 按 `checkin_cadence` 到期时出现在 **Weekly Review**。
- **Quick Capture** 日期词最小集：今天、明天、后天、大后天、周X / 星期X、下周X、月底、下月X号、X月X号；识别到的片段在捕获窗高亮，删除片段即取消 **Planned Date**。解析是 `core` 的内部实现，通过 **Quick Capture** 用例测试。
- **Attachment**：embedded 模式把文件复制到 `attachments/<sha256 前 2 位>/<sha256>`，重复内容只存一份；linked 模式只记录原位置。图片用 `golang.org/x/image/draw` 生成缩略图。单文件 > 50 MB 时 UI 提示但仍可添加。打开使用系统默认程序。
- **Backup**：用 `VACUUM INTO` 生成一致快照，与 `attachments/` 一起打成 zip。v1 不做导入。
- **通知**：仅 **Deadline** 当天早上一条系统通知，可在设置里关闭。
- **搜索**：对标题、备注、附件名做大小写不敏感的子串匹配，实时过滤当前列表。
- **快捷键**：Enter 新建、Space 完成、Ctrl+E 编辑、Delete 软删除、Ctrl+1…6 切视图、Ctrl+F 搜索、Ctrl+→ / Ctrl+← **Reschedule** 一天。

### 平台与构建

- mygo 原生 UI 模式；显式锁定 mygo 版本号（beta 在 GitHub 上标为非预发布，`@latest` 会直接解析到 beta）。
- 从 WSL 交叉编译 Windows 产物；只在 Windows 10 / 11 上验证，macOS / Linux 保持可编译。
- 虚拟化 List / Tree 承载任务列表；`ListElement.Reorder` 承载 **Order** 拖拽；窗口与托盘均可接收 OS 文件拖入。
- 暗色模式用 mygo 的主题对跟随系统；中文标签硬编码于 `ui`（v1 不做 i18n）。
- 数据目录 `%LOCALAPPDATA%\<app>\`；SQLite 开启 WAL、`busy_timeout`、`synchronous=FULL`；绝不放进可能被云盘接管的目录（ADR-0002）。
- 开工顺序：先做 ADR-0001 的两道原型关（Windows 中文 IME 输入框；1000 行列表拖拽重排 + Explorer 文件拖入），通过后再实现 `core` → `ui` 外壳 → 视图 → 捕获 → 附件 → **Goal** → **Weekly Review** → **Backup** → 打磨。

## Testing Decisions

- **什么是好测试**：只测外部行为——通过 `core` 的接口做一件事，再通过接口观察结果。不测私有函数、不断言 SQL；唯一的例外是"持久化本身就是行为"的地方（blob 文件确实落在 sha256 路径下、**Trash** 里确实能查到墓碑）。
- **Seam 1（主接缝，`core` 的接口）**：真 SQLite 放在 `t.TempDir()`、开启 WAL、固定时钟（"今天"由测试指定）。每条行为规则至少一个测试：Today 的逾期排序、Reschedule 不计数、Rollover 计数与目标日期、重复实例生成、级联删除与恢复、30 天清除限制、Goal Log 求和与负值、Check-in 到期、Quick Capture 的每个日期词、附件去重、Backup zip 内的快照可打开。不 mock `store`。
- **Seam 2（mygo `ui.NewTester`，无窗口）**：只测 UI 层独有的行为——拖拽写 **Order**、快捷键、日历弹层、行内编辑、快速捕获窗的 Esc / 回车。数量保持很少。
- **手工验证清单（Windows）**：中文 IME（微软拼音 + 至少一个第三方输入法）在所有输入框的候选窗位置 / 预编辑 / 撤销；托盘菜单；全局热键；通知；文件对话框；开机自启；Explorer 文件拖入。ADR-0001 的两道原型关在此清单之前完成。
- **先例**：全新项目，无既有测试可参照；`ui` 测试以 mygo 官方 `counter-native` 示例的测试写法为模板。

## Out of Scope

- 多端同步（v2 首选 WebDAV；v1 只保证 schema 就绪）
- 标签、优先级 / P1–P4、**Area**、Someday / Maybe 列表、保存的过滤器
- 拖拽改期（v1.1）
- 自动备份、备份导入
- PDF / 视频内嵌预览
- **Project** / **Goal** 上的附件（附件只挂 **Task**）
- 备注的 Markdown 渲染
- 手机端、Web 端
- macOS / Linux 的运行验证
- 国际化（界面仅简体中文）
- 游戏化（Karma / streak）、协作 / 分享

## Further Notes

- 环境：开发机为 Windows + WSL（Arch），两侧均未安装 Go；用 mise 安装 Go 1.27.5 即可满足 mygo（≥ 1.27.3）。原生 UI 模式不需要 Bun、不需要 C 工具链。
- 调研与审计证据在 `docs/research/`，其中 `go-desktop-frameworks.md` B.3 节列出了原型关的具体验证点。
- 领域词汇的六个补充约定（已在 grill 中确认）：树形单亲归属；**Goal** 过期不自动处理；**Goal Log** 可负、目标值可改；附件只挂 **Task**；备注纯文本；应用名与模块名 `todo`、界面简体中文。
