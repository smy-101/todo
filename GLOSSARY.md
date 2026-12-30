# Todo

个人本地优先的桌面 todo 应用，按使用者自己的习惯管理任务：以年为单位的目标、有终点但没有固定日期的项目、按日/周/月计划的任务。替代纸笔，解决纸笔"忘记写、不及时"的问题，保留纸笔"随意修改"的自由。

## Language

### 任务、容器与附件

**Task（任务）**:
一件可以完成的具体事情。可以属于一个 **Project**，也可以作为 **Subtask** 属于另一个 **Task**，也可以不属于任何容器。
_Avoid_: 待办、todo、条目、item

**Reopen（取消完成）**:
把已完成的 **Task** 恢复为未完成，使它重新出现在按未完成筛选的 **View** 里。
_Avoid_: 反勾选、uncheck、undo complete

**Subtask（子任务）**:
父级是一个 **Task** 的 **Task**；层级不限。
_Avoid_: 子项、子条目、step、checklist item

**Project（项目）**:
由多个 **Task** 组成、有终点但没有固定完成时间的工作；子项会随时间增加，可带可选的 **Deadline**，由使用者决定它何时算完成。
_Avoid_: Area、清单、List、文件夹

**Goal（目标）**:
以年为单位、靠长期积累才能达成的结果（如"今年跑 500 公里"）。它不像 **Task** 那样被勾选完成，而是被持续记录进度、定期回顾；可量化，也可由 **Project** 和 **Task** 组成。
_Avoid_: 年任务、长期任务、梦想、OKR、habit

**Goal Log（目标记录）**:
对量化型 **Goal** 的一次增量记录（如"跑了 5 km"）；量化型 **Goal** 的进度是其全部记录之和。
_Avoid_: 打卡、进度记录、entry、tracker、日志

**Check-in（定期回顾）**:
到达设定节奏（默认每月）时对某个 **Goal** 的一次回顾提醒，出现在 **Weekly Review** 里。
_Avoid_: 复盘、review、回顾记录

**Attachment（附件）**:
挂在 **Task** 上的一个文件。默认以复制的方式保存在应用内部，也可以只记录指向原文件的链接。
_Avoid_: file、文件、upload、上传

### 时间

**Planned Date（计划日）**:
使用者打算去做某个 **Task** 的那一天；它决定任务出现在 **Today**、**This Week**、**This Month** 还是 **Upcoming**。
_Avoid_: start date、when、开始日、执行日

**Deadline（截止日）**:
**Task** 或 **Project** 必须完成的最晚一天，来自外部承诺或自我要求；与 **Planned Date** 相互独立，可以只设其一。
_Avoid_: due date、到期日、期限

**Overdue（逾期）**:
**Planned Date** 或 **Deadline** 已过、却仍未完成的 **Task** 所处的状态。逾期的任务留在原地并被标记，不会被移走或清除。
_Avoid_: 过期、expired、late、拖延

**Rollover（顺延）**:
把 **Overdue** 的 **Task** 一次性重新安排到下一个周期（下周一或下月 1 号）的动作，发生在 **This Week**、**This Month** 和 **Weekly Review** 里；每次顺延都会被计数。
_Avoid_: 推迟、延期、carry over、reschedule

**Reschedule（改期）**:
修改一个 **Task** 的 **Planned Date** 或 **Deadline** 的动作，不计数。**Today** 视图里"把逾期的改到今天"就是一次 **Reschedule**。
_Avoid_: 顺延（那是 **Rollover**）、移动、改日期、replan

**Recurring Task（重复任务）**:
按 **Repeat Rule** 反复出现的 **Task**。每次只完成其中一个实例，下一个实例在完成时生成。
_Avoid_: habit、习惯、循环任务、周期任务

**Repeat Rule（重复规则）**:
定义 **Recurring Task** 如何重复的规则：每天、每周几、每月几号、或每隔 N 天。
_Avoid_: 周期、cycle、RRULE（那是存储格式）

### 视图与录入

**View（视图）**:
按日期范围、状态或归属自动计算出的任务列表。**View** 不是容器，任务不会被"移动"进去。
_Avoid_: 列表、list、filter、筛选器、智能列表、smart list

**Custom View（自定义视图）**:
由使用者命名、起止日期可自由选择的 **View**，列出 **Planned Date** 落在该区间内（含首尾）的 **Task**。配置保存在本地设置里。
_Avoid_: 筛选器、filter、智能列表、保存的筛选

**Today（今天）**:
一个 **View**：**Planned Date** 不晚于今天且未完成的 **Task**；逾期的排在最前。
_Avoid_: 今日、today list、My Day

**This Week（本周）**:
一个 **View**：**Planned Date** 落在本周（默认从周一开始）的未完成 **Task**，按天分段。
_Avoid_: 本周列表、周计划

**This Month（本月）**:
一个 **View**：**Planned Date** 落在本自然月的未完成 **Task**，按周分段。
_Avoid_: 月计划、本月列表

**Upcoming（未来）**:
一个 **View**：**Planned Date** 晚于今天的未完成 **Task**，按月分段，所以计划到下个月或更远的 **Task** 也能被找到。
_Avoid_: Later、Someday / Maybe、日历、Upcoming 列表

**Anytime（随时）**:
一个 **View**：已归类但没有 **Planned Date** 的未完成 **Task**。
_Avoid_: Someday、将来、某天、backlog、无日期

**Completed（已完成）**:
一个 **View**：已完成的 **Task**，按完成的那一周分组。
_Avoid_: Logbook、done、历史

**Trash（回收站）**:
一个 **View**：已删除的 **Task**、**Project**、**Goal**，可恢复；30 天后才允许彻底清除。
_Avoid_: 已删除、deleted、垃圾箱

**Inbox（收件箱）**:
已捕获但尚未归类的 **Task** 的默认落点。它是一个容器，不是 **View**。
_Avoid_: 待处理、unprocessed、收集箱

**Quick Capture（快速捕获）**:
不离开当前应用、用一行文字立即创建一个 **Task** 到 **Inbox** 的录入方式；文字里的中文日期词会被识别为 **Planned Date**。
_Avoid_: 快速添加、quick add、快速录入、capture

**Weekly Review（周回顾）**:
每周一次的固定回顾页，由三部分组成：本周完成、逾期待 **Rollover**、下周计划；**Goal** 的 **Check-in** 也在此出现。
_Avoid_: 复盘、周报、review

### 其他

**Order（顺序）**:
使用者通过拖拽决定的 **Task** 排列顺序，是表达轻重的唯一方式；与日期无关。
_Avoid_: 优先级、priority、排序、sort

**Backup（备份）**:
数据库的一致快照和全部 **Attachment** 打成的一个 zip 文件；v1 唯一的备份手段，不是同步。
_Avoid_: 导出、export、快照、sync、同步

**Data Directory（数据目录）**:
存放数据库和 **Attachment** 的本地目录，默认在 `%LOCALAPPDATA%\todo`，可在设置里换到别处；换目录只是把整份数据复制过去并从新位置启动，不迁移、不删除原目录。
_Avoid_: 存储位置、data folder、工作目录
