# 07: Quick Capture：托盘 + 全局热键 + 置顶小窗 + 中文日期词

**What to build:** 解决纸笔"忘记写"的核心功能：托盘图标常驻（菜单：打开主窗口 / 快速捕获 / 退出）；全局热键（默认 Alt+Space）在任何应用里弹出一个置顶、无边框的小窗，一行文字回车即在 Inbox 创建 Task，Esc 关闭不创建。标题里的中文日期词（最小集：今天、明天、后天、大后天、周X / 星期X、下周X、月底、下月X号、X月X号）被自动识别为 Planned Date，识别片段高亮显示；删掉片段即取消日期。解析在 core 内部，通过 Quick Capture 用例测试。

**Blocked by:** 04 日期与 Today

**Status:** ready-for-agent

- [ ] 托盘图标出现，三个菜单项可用
- [ ] 在其他应用获得焦点时按 Alt+Space 弹小窗并聚焦输入框；Esc 关闭且不创建任何东西
- [ ] 回车后 Inbox 出现该任务；若含日期词则 Planned Date 已设、任务出现在对应视图
- [ ] 日期词最小集每个词各一条 core 测试（固定时钟，含跨周 / 跨月边界）
- [ ] 识别片段高亮；删除片段后 Planned Date 取消
- [ ] UI 测试（`ui.NewTester`）：回车创建、Esc 关闭、高亮显示

## Comments
