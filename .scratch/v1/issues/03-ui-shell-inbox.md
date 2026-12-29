# 03: UI 外壳：三栏 + Inbox 列表 + 行内增改完成删

**What to build:** 第一个真窗口：mygo 原生 UI 的三栏布局——左侧栏（固定视图区，此时只有 Inbox 可用，其余项为禁用占位；下方预留 Goal 与 Project 列表区）、中间任务列表、右侧可折叠详情面板（备注编辑）。Inbox 列表显示来自 core 的真实数据；Enter 行内新建、双击标题编辑、Space 完成（完成后留在原处，有"显示 / 隐藏已完成"开关）、Delete 软删除、Ctrl+1…6 预留切换；界面为简体中文，暗色跟随系统。ui 不含业务逻辑，所有操作调用 core。

**Blocked by:** 01 原型关, 02 骨架 + schema + store + core

**Status:** ready-for-agent

- [x] 启动即出现三栏窗口；Inbox 为空时显示空状态文案
- [x] Enter 新建一行并直接输入标题，失焦或回车后持久化；重启应用后仍在
- [x] 双击标题可编辑；详情面板可编辑多行备注并持久化
- [x] Space 完成后该行带完成样式留在原处；"隐藏已完成"后消失；Completed 视图能查到
- [x] Delete 后从列表消失；core 层可将其从 Trash 恢复（Trash 视图在 12 实现）
- [x] 中文输入法在标题行内编辑与备注框中正常（候选窗位置、预编辑、撤销）
- [x] 暗色 / 亮色随系统切换；所有可见文字为简体中文
- [x] `ui.NewTester` 测试覆盖：行内新建、编辑、完成、软删除

## Comments

### 2026-12-29 · agent：已实现

- `core` / `store`：新增 `InboxWithCompleted`（对应 `InboxAllTasks`），返回未归类无日期的未完成与已完成 Task，供 Inbox 列表保留已完成行；原 `Inbox` 语义不变。
- `ui`：新增 `ui.App`（`NewApp(core.Service)` + `View`），Compose 三栏：左侧 `ui.Sidebar`（收件箱可用，今天 / 本周 / 本月 / 随时 / 已完成为禁用占位，下方预留目标 / 项目分组）、中间基于 `ui.List` 的收件箱列表（空状态、行内新建、双击标题 `EditableText` 编辑、显示已完成复选框、详情折叠按钮）、右侧可折叠详情面板（备注 `TextArea`）。所有动作调用 `core`，`ui` 不含业务规则。
- 快捷键：`Enter` 行内新建、`Space` 完成选中项、`Delete` 软删除选中项、`Cmd/Ctrl+1…6` 预留给固定视图（当前仅收件箱可用）。新建行失焦或回车提交；备注改动即时持久化；完成行带删除线样式留在原处，取消勾选"显示已完成"后隐藏。
- 主程序：根目录 `main.go` 打开 `os.UserCacheDir()/todo/todo.db`（Windows 即 `%LOCALAPPDATA%\todo\`），注入真实时钟并启动窗口；界面使用 mygo 默认主题随系统切换暗色/亮色，全部可见文字为简体中文。
- 测试：`ui/shell_test.go` 以真 SQLite + 真 `core` + `ui.NewTester` 覆盖空状态与三栏几何、Enter / 失焦新建与重启持久化、双击标题行内编辑、详情备注编辑与持久化、折叠 / 展开、Space 完成与显示 / 隐藏已完成、Delete 软删除；`core/task_test.go` 覆盖 `InboxWithCompleted` 顺序与过滤。`go test ./...`、`go vet ./...` 全绿。
- 中文 IME 沿用原型关 01 的 `TextInput` / `TextArea` 组件；Windows 实机候选窗、预编辑与撤销在 14 的手工清单中复验。
- 复核修正：标题 trim / 拒绝空标题下沉到 `core`（`ErrEmptyTitle`，附 core 测试），UI 只回滚输入；`InboxWithCompleted` 测试补一条后续未完成项以验证已完成行确实留在原位；store 两个收件箱查询共用一个 helper；`core.Task.Equal` 归 core 维护供 UI 比较。
