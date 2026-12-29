# 调研:热门 Todo 应用的用法与 UI(面向个人本地优先桌面 Todo 应用的设计参考)

访问日期:2026-12-29

**调研方法与限制说明**:本环境中 `fetch_content` 被禁用,页面内容全部通过 `web_search`(Exa,含 includeContent)获取;Exa 限流严重,多处经多次重试。所有事实均附官方来源链接;无法核实的逐条标注「未核实」。验证工具 `source_check` 与搜索共用同一限流后端,多次调用失败,已按规则改为直接引用检索到的原始页面内容,并如实披露该验证局限。二手来源(评测/报道)仅作"使用体验补充",均已标注。

---

## 摘要

1. **「有终点的 Project」vs「无终点的容器」是所有成熟应用的第一分类**:GTD 官方定义 Project 是"需要多步、可在约 12 个月内完成、有可衡量终点的成果",Area of Focus 是"无终点的责任范围";Things 的 Area/Project、OmniFocus 的 Single Actions List(明确"不设计为完成")都是对这个划分的直接实现。(gettingthingsdone.com、culturedcode.com、support.omnigroup.com)
2. **时间维度普遍拆成"开始日期"与"截止日期"两种语义**:Things 的 When(start date)与 Deadline、OmniFocus 的 Defer/Due(4.7 又加入 Planned Date)、Todoist 的 date 与 deadline 是三套官方证据;这正好覆盖用户"月/周任务按期开始、长期任务按期收尾"两类需求。
3. **每日视图有两派**:Things 的 Today 靠 start date 过滤、未完成手动顺延;Microsoft To Do 的 My Day 每晚清空、未完成自动退回 Tasks 列表并在次日建议中出现。两者都可借鉴,但机制完全不同。
4. **真正原生建模"1–2 年长期目标"的只有 Amazing Marvin 的 Goals**(End goal 可带 deadline + tracker + 周期性 check-in,Ongoing goal 对应无终点的持续目标);GTD 官方把"一到两年目标"列为 Horizon 3,但多数工具只靠带远期 deadline 的项目"假装"实现。
5. **附件能力差距很大**:OmniFocus 支持任意文件内嵌或链接(Todoist/To Do 是云端上传,各有限额);Things 明确不支持附件(Finder 分享文件只生成本地链接);Apple Reminders 已抓取的官方指南中未见附件功能。
6. **Microsoft To Do 已官宣退役**:官方支持页确认 To Do 应用(含 Windows 版)2027-06-30 退役,工作/学校账户迁往 Planner,个人账户无 Planner 替代；微软"承诺在退役前提供导出方式"，细则尚未公布（审计 #9）——对 Windows 用户是重大决策信息。
7. **回顾机制以 OmniFocus Review 最完整**:每个项目有 `Review every` 间隔(默认每周)与 `Next review date`,一键 `Mark Reviewed`;Todoist 用 Karma/streak 做游戏化激励,属另一路线。
8. **周/月节奏计划的最佳参照是 Linear 的 Cycles**(1–8 周、未完成 issue 自动滚入下一周期)与 TickTick 的 Next 7 Days / Eisenhower Matrix。
9. **开源/本地优先参照**:Vikunja(Go + Vue.js,AGPLv3,自托管,四种视图)与 Super Productivity(默认本地优先、op-based 同步、WebDAV/SuperSync 等)对"以后再做同步"最有参考价值;Vikunja 官网直接欢迎 Go 开发者贡献。
10. **本调研最大缺口**:Org-mode 官方手册因限流未能抓取,其 TODO 状态/SCHEDULED vs DEADLINE/Agenda 语义全部标注「未核实」。

---

## 一、参照系:GTD 官方定义(用户四类任务的理论底座)

来源均为 gettingthingsdone.com 官方文章:

- **Project(项目)**:"任何需要多于一个动作步骤才能完成的成果",GTD 建议项目列表是"当前成果的目录",通常 10–100 个,且"能在未来 12 个月内标记完成"。(https://gettingthingsdone.com/2010/10/some-key-gtd-definitions/ ;https://gettingthingsdone.com/2017/05/managing-projects-with-gtd/)
- **Area of Focus / Responsibility(责任范围)**:无终点的持续责任(如"健康""家人""某职位"),是更高一层的抽象;David Allen 原话:"projects(10,000 英尺)有可衡量的终点,通常一两年内完成;areas of focus(20,000 英尺)没有"。(https://gettingthingsdone.com/2011/01/the-6-horizons-of-focus/ ;论坛回复由 GTD 官方站承载)
- **Horizon 3 = 一到两年目标**:GTD 六层视野中,Horizon 3 明确就是"one- to two-year goals and objectives"——用户的 1–2 年长期任务在 GTD 里是独立的一层,不是普通项目。(https://gettingthingsdone.com/2011/01/the-6-horizons-of-focus/)
- **Next Action / Waiting For / Someday/Maybe**:下一步行动按 context 存放;Waiting For 存等待他人的事;Someday/Maybe 是"暂不承诺但定期回顾"的条目。(https://gettingthingsdone.com/2010/10/some-key-gtd-definitions/)

> 研究员推断(非来源直述):用户的 (d) 类"项目任务——无固定截止、任务集合持续增长"其实是 Area(容器不结束)与 Project(任务有终点)的混合体,这解释了为什么单一模型的产品在这一点上都不舒服。

---

## 二、Tier 1 应用逐个调研

### 1. Things 3(Cultured Code)— Apple 生态付费买断

| 维度 | 内容(均引自官方支持文章) |
|---|---|
| 结构/层级 | Inbox → Area(可含 Project 与 Todo)→ Project → Todo(带 checklist);无更深层级。Area 是"围绕主题组织相关项目与待办"的持续容器;Project 可设 deadline、可勾选完成(Shortcuts 文档中 Deadline 仅存在于 to-do 与 project)。(https://culturedcode.com/things/support/articles/6037627/ ;https://culturedcode.com/things/support/articles/9596775/) |
| 时间维度 | 默认时间桶:**Today**(含可选 This Evening 区)、**Upcoming**(未来日程,顶部单列未来 7 天,可拖拽改期)、**Anytime**(所有"现在就能做"的活动 to-do,与 Upcoming/Someday 互斥;带 deadline 的任务留在 Anytime;Today 的任务在这里带黄星)、**Someday**(尚无计划的想法,官方建议"每隔几个月回顾一次")、**Logbook**(完成/取消的存档)。When 日期选择器 = start date("想开始的日子");Deadline 用旗子按钮另行设置("必须完成的日子,通常来自外部压力");未来 start date 的 to-do/项目"休眠"于 Upcoming,到期自动跳入 Today。另有隐藏特列表 Tomorrow 与 Deadlines(经 Quick Find 输入名字访问)。(https://culturedcode.com/things/support/articles/4001304/ ;https://culturedcode.com/things/support/articles/2803579/) |
| 未完成每日任务 | **不自动顺延**。官方原话:"如果今天没做完,可以轻松把剩余条目重新安排到另一天"——手动 reschedule。(https://culturedcode.com/things/support/articles/4001304/) |
| 视图 | 列表为主;官方页面未见 board/日历视图("未见"≠"确认没有",未核实);Today 可按项目/Area 分组(设置内开启);支持标签(tag)过滤与搜索。(https://culturedcode.com/things/support/articles/4001304/) |
| 捕获与输入 | Mac **Quick Entry(可配全局热键)**与 **Quick Entry with Autofill**(自动带入当前 app 上下文);iOS/macOS Share Sheet;**Mail to Things**(发邮件到 Things Cloud 地址生成 to-do);When 选择器内支持自然语言改期;完整键盘快捷键(Inbox/Today/Upcoming/Anytime/Someday/Logbook = ⌘1–6)。(https://culturedcode.com/things/support/articles/2249437/ ;https://culturedcode.com/things/support/articles/2803569/ ;https://culturedcode.com/things/support/articles/2803579/ ;https://culturedcode.com/things/support/articles/2939808/) |
| 回顾机制 | 无内置周回顾流程;Someday 官方建议几个月回顾一次;Inbox 建议定期清空。(https://culturedcode.com/things/support/articles/4001304/) |
| 附件 | **不支持文件附件**。官方文章明确:从 Finder 分享文件到 Things"文件本身不会被附加,而是创建指向该文件在本机位置的链接";跨设备访问需自行把文件放云盘再贴 URL。(https://culturedcode.com/things/support/articles/2803569/)二手确认:邮件转 to-do "纯文本,附件被忽略、超 2000 字符截断"(MacRumors,2017,https://www.macrumors.com/2017/12/12/things-3-3-update-mail-to-things-feature/ ,二手来源)。 |
| 同步 | **Things Cloud(自有云,买断后免费)**;官方 FAQ:不支持 iCloud/Dropbox 等第三方同步;无网页版;不提供共享/协作。(https://culturedcode.com/things/support/articles/2803586/) |
| UI 特征 | 侧栏 = 固定时间桶 + 用户 Area/Project;顶部无多余 chrome;Today 顺序手动拖拽 = 当日执行顺序;"dotted checkbox"表示 Someday 低承诺感。(https://culturedcode.com/things/support/articles/4001304/ ;App Store 编辑故事,二手,https://apps.apple.com/us/story/id1437936658) |
| 平台 | 仅 Apple 设备(官方 FAQ:"必须在受支持的 Apple 设备上安装 Things";macOS 14+/iOS 17+ 等)。(https://culturedcode.com/things/support/articles/2803586/ ;https://culturedcode.com/things/support/articles/9596775/) |

> 对本用户(Windows、Go):Things 是"UI 与信息架构"的最佳教科书,但平台不可用——这是研究员基于官方平台清单的推断结论。

### 2. Todoist — 全平台、免费档限额明确

| 维度 | 内容 |
|---|---|
| 结构/层级 | Project(个人/团队)→ **Section**(每项目上限 20)→ Task → **Sub-task**;个人项目可嵌套 **Sub-project**(团队用 Folders);硬限额:**每项目 300 个活动任务、全账户 500 个项目**;Label 每账户 500、每任务 100;Inbox 为默认收集处。(https://www.todoist.com/help/account-and-billing/plans/usage-limits-in-todoist-e5rcSY ;https://www.todoist.com/help/todoist/get-started/todoist-glossary-cA60laWMH)嵌套深度层数上限:未核实(现行文档未给出)。 |
| 时间维度 | 任务有 **date**(计划何时做)与 **deadline**(必须何时完成的紧急度追踪)两种日期;可带时刻与时长(最长 24h);**Recurring**(每天/每周/每月/自定义)与 Recurring reminders;**Today / Upcoming 为内置视图**(Upcoming = 按日期组织的未来日程,官方建议用于"计划一周");无内置 Someday 类桶,无日期任务靠 filter(`no date`)兜底;优先级最高的任务在 Today/Upcoming 中自动靠前。(https://www.todoist.com/help/todoist/get-started/todoist-glossary-cA60laWMH ;https://www.todoist.com/help/todoist/features/introduction-to-filters-V98wIH ;https://www.todoist.com/help/todoist/features/set-a-priority-in-todoist-Wy82Jp) |
| 视图 | List / **Board(Kanban 列)** / **Calendar** 三种布局(Calendar 布局对 filter 仅 Pro/Business);Display 菜单可按日期/优先级/标签等 **排序与分组**;**Filters = 保存的查询**,支持 `& | ! ( ) ,` 与 `today & p1`、`(today | overdue) & @work` 等查询语法;免费档 3 个 filter,Pro 150 个。(https://www.todoist.com/help/todoist/features/introduction-to-filters-V98wIH ;usage limits 同上) |
| 捕获与输入 | **Quick Add(Q 键)**;**自然语言日期**("tomorrow at 3 PM"被识别高亮);任务名内输入 `p1` 直接设优先级;**邮件转发到项目/任务**(Pro 起可用);文件可粘贴/拖入项目直接建任务。(https://www.todoist.com/help/todoist/features/attach-files-when-creating-tasks-in-todoist-JkTC1kJXh ;glossary 同上 ;https://www.todoist.com/help/todoist/features/forward-emails-to-todoist-JPJ1V339 ;https://www.todoist.com/pricing)桌面全局快捷键:未核实。 |
| 回顾机制 | **Karma**:完成任务/用高级功能得分,8 级(Beginner→Enlightened),每日/每周目标与 **streak**;**任务逾期 ≥5 天扣 Karma**;可设休息日、Vacation/状态暂停。(https://www.todoist.com/help/todoist/features/introduction-to-karma-OgWkWy) |
| 附件 | 附件存于**评论**;**每条评论 1 个附件**;Quick Add 支持 1 个附件(自动成为首条评论),支持 33 种文件类型;文件大小:附件文章写 **免费 5 MB / Pro 与 Business 100 MB**(2026-12 更新),而 pricing FAQ 表格写 **5 / 25 / 100 MB**,usage limits 页另写"邮件附件 5 MB(免费)/ 25 MB(Pro)、团队评论附件 5/100 MB"——**官方文档间存在不一致,见「矛盾」节**。(attach 文章、usage limits、pricing FAQ,链接同上) |
| 同步 | Todoist 服务器(专有云);API 上传接口存于官方服务器(developer.todoist.com);离线细节官方已抓取页面未描述,未核实。 |
| UI 特征 | **P1–P4 四色优先级**:🔴 P1 / 🟠 P2 / 🔵 P3 / ⚪ P4,名称与颜色不可自定义;侧栏 Favorites + 项目树;Productivity 视图展示 Karma 曲线。(https://www.todoist.com/help/todoist/features/set-a-priority-in-todoist-Wy82Jp ;https://www.todoist.com/karma) |

### 3. TickTick — 全能型(矩阵/习惯/番茄钟)

| 维度 | 内容 |
|---|---|
| 结构/层级 | 官方明确 **5 级:Folder → List → Section → Task → Subtask**,外加 **Tags 与 Filters**。(https://help.ticktick.com/articles/7055782309420597248) |
| 时间维度 | 智能列表:**Today、Tomorrow、Next 7 Days**(按到期日过滤)、Inbox、Assigned to Me,另有 All / Won't Do / Completed / Hidden 类;列表可设 Show/Hide/Show if not empty;重复任务与 Habit 并存,官方 FAQ 给出选择建议(要打卡统计用 Habit,按计划完成用 Recurring Task)。(https://help.ticktick.com/articles/7055782283059396608 ;https://help.ticktick.com/articles/7055792921664028672 ;https://help.ticktick.com/articles/7055781878401335296) |
| 视图 | 模块:Tasks、**Calendar**、**Eisenhower Matrix**、Pomodoro、Habit Tracker;Matrix 每象限规则可自定义(默认两套:按优先级;时间+优先级),**拖动任务进象限会自动改其优先级/日期**,支持按列表/标签/时间/优先级/负责人组合条件,最多 9 个自定义 Matrix 视图。(https://help.ticktick.com/articles/7054286604315131904 ;https://help.ticktick.com/articles/7055782040439881728 ;https://help.ticktick.com/articles/7519291357756653568)Timeline 视图归属:未核实。 |
| 捕获与输入 | 输入框支持快速设优先级、加附件、模板;(https://help.ticktick.com/articles/7055782422935240704)自然语言日期解析:未核实。全局快捷键:未核实。 |
| 回顾机制 | 无官方"周回顾"流程;Habit 有热力图与连续打卡统计。(habit 文章同上) |
| 附件 | 支持图片/音频/视频/文件;**单文件 免费 10 MB / Premium 20 MB**;**每日上传 免费 1 个 / Premium 199 个**(同一 FAQ 文章另一段写 99 个——官方文档不一致);每任务附件上限 FAQ 写 20 个、Task Details 文章写 39 个;上传后自动同步到各平台。(https://help.ticktick.com/articles/7055792921664028672 ;https://help.ticktick.com/articles/7055782408586526720) |
| 同步 | 自有云,"上传成功后自动同步到各平台"(attachment FAQ);全平台客户端(官方帮助中心含 Mobile/Web/Windows/macOS 指引);离线行为细节未核实。 |
| UI 特征 | 侧栏 = 智能列表 + 列表树(Folder 可折叠);四象限 Matrix 可作为独立页面;习惯热力图小组件;信息密度明显高于 Things(每任务行带日期/优先级/标签图标)。(help.ticktick.com 各文,同上) |

### 4. OmniFocus 3/4(The Omni Group)— Apple 生态、GTD 重度实现

| 维度 | 内容 |
|---|---|
| 结构/层级 | Folder → Project(类型:**Parallel / Sequential / Single Actions List**)→ Action Group(Parallel/Sequential)→ Action;**Single Actions List 官方定义:"其中的动作不属于某个整体目标,每条可视为极小的独立项目……该类列表不设计为被完成"**;另有自动生成的 Miscellaneous 单动作列表;项目可设状态 **Active / On Hold / Completed / Dropped**。(https://support.omnigroup.com/documentation/omnifocus/universal/4.10.1/en/perspectives/ ;https://support.omnigroup.com/documentation/omnifocus/universal/4.10.1/en/glossary/ ;https://support.omnigroup.com/documentation/omnifocus/universal/4.10.1/en/inspector/) |
| 时间维度 | **Defer Date**("何时变为 Available",项目管理里的 Start-No-Earlier-Than;之前不可用项在过滤视图中隐藏)、**Due Date**、OmniFocus 4.7 新增 **Planned Date**;容器日期可被继承(项目 due 继承给无 due 的动作);**Forecast 视角**:顶部一排日期瓦片("piano keys"),显示 Past/每日/Future,并把日历事件与到期/推迟/计划条目并排。(https://support.omnigroup.com/documentation/omnifocus/universal/4.10.1/en/outline/ ;https://support.omnigroup.com/documentation/omnifocus/universal/4.10.1/en/glossary/ ;https://support.omnigroup.com/documentation/omnifocus/universal/4.7.1/en/print/ ;https://support.omnigroup.com/omnifocus-strange-due-dates/) |
| 视图 | 内置视角(Inbox/Projects/Tags/Flagged/Forecast/Review 等)+ **Custom Perspectives(自定义保存视图,Pro)**;Outline 支持多级缩进;View Options 按 Status/Availability 过滤(如 Sequential 项目默认只显示首条可用动作)。(https://support.omnigroup.com/documentation/omnifocus/universal/4.10.1/en/perspectives/) |
| 捕获与输入 | Inbox 捕获;**Mail Drop**(邮件进库,附件随之入库);Web 端支持核心编辑;快捷键丰富(Review = ⌘7 等)。(https://support.omnigroup.com/documentation/omnifocus/universal/4.10.1/en/print/ ;https://support.omnigroup.com/documentation/omnifocus/universal/4.10.1/en/commands/)全局快速捕获:未核实。 |
| 回顾机制 | **Review 视角是标杆**:每项目有 `Review every` 间隔(**默认每周,自创建一周后开始**)与 `Next review date`;Review 侧栏按 Next review 排序列出待审项目,一次聚焦一个项目,**Mark Reviewed** 一键更新上次/下次回顾时间并跳到下一个;可整批走查。(https://support.omnigroup.com/documentation/omnifocus/universal/4.10.1/en/perspectives/ ;https://support.omnigroup.com/documentation/omnifocus/universal/4.10.1/en/inspector/) |
| 附件 | **任意文件类型**;Mac 上可选择 **Embed(内嵌进数据库,随同步走)或 Link(仅本机链接)**;iPhone/iPad(OF4)支持 Attach File / Take Photo / Photo Library / Scan Document / Record Audio(OF3 移动端仅图片/音频,其他类型靠拖拽或 Mail Drop);官方提醒大量/大体积内嵌附件会拖慢同步;设置里有按大小排序的附件管理页;Web 端只能查看/下载/删除。(https://support.omnigroup.com/omnifocus-attachments/ ;OF4 手册 print 页)官方未公布单文件大小上限:未核实。 |
| 同步 | **Omni Sync Server(免费,端到端加密)** 或 **Advanced (WebDAV) 自托管/第三方**;OmniFocus for the Web 仅支持 Omni Sync Server 且需订阅;设备持有完整本地数据库,联网自动同步(push 通知加速),断网可继续工作(最后半句为研究员根据"每次同步比较本地与服务器数据"机制的推断)。(https://manage.sync.omnigroup.com/about ;https://support.omnigroup.com/documentation/omnifocus/universal/4.10.1/en/print/ ;https://support.omnigroup.com/omnifocus-subscriptions-webdav/) |
| 平台 | macOS / iOS / iPadOS / watchOS / visionOS / Web(官方 specs 表);**无 Windows/Android**。(https://www.omnigroup.com/omnifocus/specs) |

### 5. Microsoft To Do — 全平台免费,但已官宣退役(决策关键!)

**官方退役公告**(support.microsoft.com):"Microsoft To Do 正在退役……**To Do 应用将于 2027 年 6 月 30 日退役**,涵盖 Web、Windows、Mac、iOS 和 Android,同时影响工作/学校账户与个人账户;工作/学校账户迁移到 Microsoft Planner(新的 My tasks 体验 2026 年 12 月起推送);**个人账户没有 Planner 替代,微软承诺在退役前提供导出方式(细则"when published"才公布)**;To Do 服务、API 与同步将'在更晚的、另行宣布的时间线'退役。" (https://support.microsoft.com/en-us/planner/to-do-to-planner)二手报道(Verge/Windows Central,2026-11)一致并附微软声明,标为体验补充。(https://www.theverge.com/tech/1037558/microsoft-to-do-shutdown-planner)

| 维度 | 内容 |
|---|---|
| 结构/层级 | List(列表)为基本容器,列表可归入 Group;任务含 **Steps(子任务)**、note、category/tag;智能列表:**My Day、Important、Planned、All、Completed、Assigned to me、Flagged Email、Due Today**。(https://support.microsoft.com/en-us/outlook/calendar/manage-tasks-with-to-do-in-outlook ;https://support.microsoft.com/en-us/todo/add-steps-importance-notes-tags-and-categories-to-your-tasks)Group 的官方帮助页未能单独抓取(二手来源描述"拖列表到另一列表上建组"):https://www.usecarly.com/blog/how-to-use-microsoft-to-do/ (二手) |
| 时间维度 | **My Day 每晚重置**:官方 FAQ——"My Day 智能列表每晚重置,给你空白的一天;**未完成的任务会被保存到你的 Tasks 列表,并出现在次日的建议里**";"凡输入 My Day 的任务同时也会存进 Tasks 列表";有 **suggestions(灯泡建议)**辅助排程;任务支持 due date、reminder、repeat。(https://support.microsoft.com/en-us/todo/my-day-and-suggestions ;https://support.microsoft.com/en-us/todo/plan-and-connect-with-microsoft-to-do ;manage-tasks-with-to-do-in-outlook 同上) |
| 视图 | 侧栏智能列表 + 用户列表;无 board/日历视图的官方证据(Outlook 端可把任务拖到日历上生成日程事件,算浅集成)。(manage-tasks-with-to-do-in-outlook 同上) |
| 捕获与输入 | 各处快速加任务;从 Outlook 标记邮件生成 Flagged Email 任务;详情面板统一编辑。(同上) |
| 回顾机制 | 无周回顾;Planned 视图按到期日组织。(同上) |
| 附件 | **支持所有文件类型,每任务上限 25 MB**;可多个附件但需逐个添加;Outlook Tasks 中加的文件在 To Do 完全可访问;Microsoft 365 文件以链接形式贴入 note。(https://support.microsoft.com/en-us/todo/add-files-to-your-tasks) |
| 同步 | **数据存于 Exchange Online**,To Do 与 Outlook 自动互通(同一账户登录)。(https://support.microsoft.com/en-us/todo/plan-and-connect-with-microsoft-to-do) |
| UI 特征 | "My Day"心智模型(每天从空白开始 + 建议池);信息密度低、风格轻;Windows 原生应用存在(退役公告列明)。(同上;https://support.microsoft.com/en-us/planner/to-do-to-planner) |

### 6. Apple Reminders — Apple 免费内置,iCloud 同步

| 维度 | 内容 |
|---|---|
| 结构/层级 | List → (Section)→ Reminder → Subtask(缩进;完成主任务会连完成子任务);**Section 可切换为 Columns 看板**;同一列表内分区可折叠/拖动/改名;Apple Intelligence 可 Auto-Categorize 自动分区。(https://support.apple.com/en-lb/guide/iphone/iph82596cb20/ios) |
| 时间维度 | 默认智能列表 **Today(今天到期 + 逾期)、Scheduled(所有按日期/时间排程的)、All、Flagged、Completed、Assigned to Me、Groceries、Siri Suggestions**;自定义 Smart List 可按 **tags、日期、时间、位置、旗标、优先级、列表** 过滤(all/any 组合);**逾期会进 Today**(官方对 Today 的定义包含 overdue items);重复规则细节与 iOS 17 early/late 通知:未核实(相应手册页未能抓取)。(https://support.apple.com/guide/iphone/use-smart-lists-iphe882772ed/ios ;https://support.apple.com/guide/iphone/create-custom-smart-lists-rticle2c1a58/mac 类同) |
| 视图 | 列表 + Columns(看板);排序:到期日/创建日期/优先级/标题;Smart List 本质是"跨列表的保存过滤查询"(任务仍留在原列表)。(https://support.apple.com/guide/reminders/create-custom-smart-lists-remnfec66479/mac ;iph82596cb20 同上) |
| 捕获与输入 | 手动与 Siri;无自然语言日期解析的官方证据:未核实。 |
| 回顾机制 | 无内置回顾。(依据已抓取指南页面;若有他页提及则未核实) |
| 附件 | **已抓取的全部官方指南页面中均未出现任何附件功能**(研究员检索性结论,非官方"不支持"声明,见「未核实」清单)。 |
| 同步 | iCloud(标签等功能**仅 iCloud 账户可用**,官方注明"其他账户类型部分功能不可用")。(https://support.apple.com/en-us/119953) |
| UI 特征 | 列表可换颜色/emoji 图标;标签浏览器在列表底部;信息密度低;纯 Apple 平台(Mac/iPhone/iPad 指南)。(同上) |

---

## 三、Tier 2 应用(约 1/3 深度)

### 7. Amazing Marvin — 策略化、可组装,唯一原生"目标"实体

- **结构**:Categories(静态文件夹,**无限嵌套**,官方明说"把 Category 当作 area of responsibility")→ Projects(多步工作)→ Tasks;Master List 为总库。(https://help.amazingmarvin.com/amazing-marvin/categories-projects-and-tasks ;https://help.amazingmarvin.com/amazing-marvin/working-with-projects)
- **策略系统** :Backburner(把 Master List 分成"当前可做"与"以后"),Week Scheduler、Planning Ahead、Time Blocking、End Dates、Start Dates、Dependencies、Importance Levels、GTD 缺失下一步警告等,按需开关。(https://intercom.help/amazing-marvin/en/collections/1139197-strategies ;https://intercom.help/amazing-marvin/en/articles/2279971-backburner)
- **Goals & Objectives(对用户最重要)**:分 **End goal(有可衡量终点,可选 deadline,Marvin 用它判断 on-track)** 与 **Ongoing goal(持续型,如"保持健康")**;goal 下可挂 Projects/Tasks/Habits(`##` 快捷关联,任务带心形图标);**Trackers**(数值型/评分型/累计型)量化进度;**每周/两周 check-in** 自定义提问(**注意官方注明 check-in 记录不持久化**);承诺契约(Commitment Contract);**Phases** 可把大目标切段;完成进 Archive。(https://help.amazingmarvin.com/amazing-marvin/goals-objectives ;https://intercom.help/amazing-marvin/en/articles/5015479-goals-objectives ;https://help.amazingmarvin.com/amazing-marvin/what-are-phases-and-how-to-use-them ;https://intercom.help/amazing-marvin/en/articles/5015912-trackers)
- 内置 **weekly review**(GTD 工作流模板的一部分);Inbox/Today/Scheduled/Someday 类桶齐备。(https://help.amazingmarvin.com/amazing-marvin/does-marvin-work-well-for-gtd-methodologies)
- 桌面/移动平台与价格:未核实(相应页面未能抓取)。

### 8. Linear — "项目任务"的工作流参照(团队工具,单人不建议直接用)

- **Cycles**:1–8 周的时间盒(常见双周),自动创建未来周期(最多 15 个),可加 cooldown;**未完成 issue 在周期结束自动滚入下一周期**(不可留在旧周期;官方表述带例外:cooldown 期间移入 backlog/triage/canceled/completed 的不滚,审计 #13);周期图形(范围线/目标线/完成线)。(https://linear.app/docs/use-cycles)
- **Triage**:团队的"新任务收件箱",集成或非成员创建的 issue 默认进 Triage,先评审再定优先级/负责人,支持 1 接受 / 2 拒绝 / 3 合并 / H 暂缓。(https://linear.app/docs/triage)
- **Projects**:带 lifecycle 状态与 **Milestones**(可选日期、按 issue 进度算百分比)、**Project Updates**(健康度 On track / At risk / Off track + 富文本,可定期提醒负责人写更新,长期不更新显示 Update Missing/变灰)、Initiative(项目群)。(https://linear.app/docs/project-milestones ;https://linear.app/docs/initiative-and-project-updates)
- 方法论:"让未完成项自动滚动,别把周期塞满"。(https://linear.app/method/introduction)

### 9. Obsidian Tasks 插件 — 纯本地 Markdown 的任务层

- 任务字段全部是行内 emoji:➕ created、⏳ scheduled、🛫 start、📅 due、✅ done、❌ cancelled。(https://publish.obsidian.md/tasks/Reference/Task+Formats/Tasks+Emoji+Format)
- 优先级 6 档 emoji(🔺⏫🔼/(无)/🔽⏬)。(https://github.com/obsidian-tasks-group/obsidian-tasks/blob/main/docs/Getting%20Started/Priority.md)
- **自定义状态**:方括号内任意字符 + 6 种类型(TODO / IN_PROGRESS / ON_HOLD / DONE / CANCELLED / NON_TASK),切换到 DONE 时打 done 日期并**生成重复任务的新副本**。(https://publish.obsidian.md/tasks/Getting+Started/Statuses ;https://github.com/obsidian-tasks-group/obsidian-tasks/blob/main/docs/Getting%20Started/Statuses/Status%20Types.md)
- **查询语言**:` ```tasks ``` ` 代码块,支持 `not done`、`due today`、布尔组合 `(a) AND (b) OR NOT (c)`、`no scheduled date`、分组/排序/隐藏列等——相当于本地版的 Todoist Filters。(https://publish.obsidian.md/tasks/Queries/Examples ;https://publish.obsidian.md/tasks/Queries/Combining+Filters)
- 数据即 vault 内 Markdown 文件,可被任何编辑器/同步盘读取(研究员对"插件读写 vault 文件"这一机制的解释)。

### 10. Org-mode — 未能抓取(限流)

orgmode.org 官方手册(TODO Basics / Deadlines and Scheduling / Agenda Views / Repeating)在本轮**全部因搜索后端限流未能获取**。按照"不得虚构"的规则,本报告不引用其具体语义;TODO 关键字状态机、SCHEDULED 与 DEADLINE 的区别、agenda 周/日聚合视图等常见能力**均标注「未核实」**,列入下一节。候选 URL(供复核):https://orgmode.org/manual/TODO-Basics.html 、https://orgmode.org/manual/Deadlines-and-Scheduling.html 、https://orgmode.org/manual/Agenda-Views.html 。

### 11. Vikunja — 开源自托管(Go + Vue.js)

- 项目可无限嵌套子项目;每用户有 Inbox 项目做快速收集;任务含子任务、标签、优先级、**任务间关系(如 subtask/blocking,可跨项目)**、due date、提醒、**重复任务**、**附件**。(https://vikunja.io/features/ ;https://vikunja.io/help/projects.md)
- 四种视图:List / Table / **Kanban**(桶可设 WIP limit、done 桶与完成联动)/ **Gantt**;每视图可带过滤;另有跨项目 **Saved Filters**。(https://vikunja.io/help/views/)
- **Quick Add Magic**:输入时自然识别日期/标签/负责人。(https://vikunja.io/features/)
- AGPLv3,可自托管(免费)或用官方云;官方首页明确欢迎"熟悉 **Go 或 Vue.js** 的开发者贡献"。(https://vikunja.io/ ;https://vikunja.io/features/)

### 12. Super Productivity — 本地优先的开源时间盒工具

- **默认全部数据在本机,无账户无遥测**;任务计时器、时间预算、日记与回顾(History 对比估算与实际)。(https://super-productivity.com/guides/the-super-productivity-handbook/)
- **同步是可选项、操作(op-based)模型**:设备持主副本,向远端发送操作;支持 WebDAV/Nextcloud/Dropbox/OneDrive(实验)/**SuperSync(官方同步服务,端到端加密,可自托管,beta)**/本地文件夹(实验,已弃用方向);明确警告不要用 Syncthing 等文件级工具同步其本地文件夹。(https://super-productivity.com/docs/explanation/integrations/ ;https://super-productivity.com/docs/tutorials/configure-data-synchronization/)
- 可选接入 Jira/GitHub/GitLab/CalDAV Todo 等 issue 源。(integrations 同上)

---

## 四、对比表(Tier 1 为主)

| 维度 | Things 3 | Todoist | TickTick | OmniFocus 4 | MS To Do | Apple Reminders |
|---|---|---|---|---|---|---|
| 容器模型 | Area(无终点)/ Project(有终点) | Project+Sub-project+Section(项目本身无强制终点) | Folder>List>Section>Task>Subtask | Folder>Project(Parallel/Sequential/**Single Actions List**)+Tag | List>Task(+Steps);列表可分组 | List>Section>Reminder(+Subtask) |
| 长期(1–2年) | 远期 start date 的项目"休眠"于 Upcoming;Someday 存想法;无目标实体 | 无目标实体;远期 date/deadline + filter 变通 | 无;靠列表+远期日期 | 项目 On Hold + Review;Defer/Due/Planned | 无 | 无 |
| 月/周计划 | Upcoming(未来 7 天分段) | Upcoming | Next 7 Days + Calendar | Forecast(piano keys) | Planned(按到期日) | Scheduled 智能列表 |
| 每日 | Today/This Evening;未完成手动顺延 | Today;逾期不消失(靠排序前置) | Today(含逾期,见智能列表定义) | Today/Forecast;逾期进 Past | **My Day 每晚清空**;未完成退回 Tasks+次日建议 | Today 含逾期项 |
| 无日期停车 | Anytime / Someday | filter `no date` | 无日期任务散在列表 | 单动作列表/项目 | Tasks 列表 | 无日期散在列表 |
| 开始/截止两种日期 | When(start) + Deadline ✅ | date + deadline ✅ | 到期日为主(未核实是否分两种) | Defer + Due + Planned ✅✅ | due date + reminder(未核实 start) | 到期日/时间/位置(未核实 start) |
| 重复任务 | 有(repeating rule) | 有(custom schedule) | 有(与 Habit 分工) | 有 | 有(repeat) | 有(细节未核实) |
| 看板/日历视图 | 未见(未核实) | Board+Calendar(Calendar 部分 Pro) | Calendar+Matrix | 无看板(未核实) | 未见 | **Columns 看板** ✅ |
| 保存的智能视图 | 无(默认桶固定) | Filters(查询语言)✅ | Smart Lists + Matrix 自定义规则 | Custom Perspectives(Pro)✅ | 固定智能列表 | Smart Lists(过滤条件)✅ |
| 捕获 | Quick Entry(热键+Autofill)、Mail to Things、Share Sheet | Quick Add(Q)、NLP 日期、邮件转发(Pro) | 输入框+模板(全局热键未核实) | Inbox+Mail Drop | 各视图快速添加 + Outlook 旗标邮件 | Siri/手动(NLP 未核实) |
| 回顾 | 无内置;Someday 定期看 | Karma+streak(游戏化) | Habit 打卡统计 | **Review 视角+每项目间隔** ✅ | 无 | 无 |
| 附件 | ❌(只生成本地链接) | ✅ 评论内,1 条/评论;5MB 起,官方数字有出入 | ✅ 10/20MB,每日/每任务限额(官方数字有出入) | ✅✅ 任意文件,内嵌/链接双模式 | ✅ 25MB/任务 | 未见(未核实) |
| 同步 | Things Cloud(买断含) | 专有云 | 专有云 | Omni Sync Server / **自托管 WebDAV** / E2E 加密 | Exchange Online(**2027-06-30 退役**) | iCloud |
| 平台 | 仅 Apple | 全平台 | 全平台(官方帮助覆盖 Mobile/Web/Win/mac) | Apple+Web | Web/Win/Mac/iOS/Android(**退役中**) | 仅 Apple |
| 价格 | 买断(各端分别购买,价格未核实) | 免费+Pro/Business(具体价未核实) | 免费+Premium(具体价未核实) | 订阅(Web 需订阅;买断选项未核实) | 免费( retiring ) | 免费 |

---

## 五、「未能核实」清单

1. **Org-mode 全部细节**(TODO 状态机、SCHEDULED vs DEADLINE 语义、agenda 视图、repeating tasks):orgmode.org 手册未能抓取(搜索后端限流),候选 URL 已列于第 10 节。
2. Todoist:子任务/子项目**嵌套层数上限**;桌面端**全局快速添加快捷键**;离线模式细节。
3. Todoist 附件大小官方三处页面互相不一致(见「矛盾」节第 1 条)。
4. Things 3:是否存在看板/日历视图(官方已抓取页面未见);各端具体价格。
5. TickTick:自然语言日期输入;桌面全局快捷键;Timeline 视图是否 Premium;平台完整清单与价格;每日附件上限(99 vs 199)与每任务上限(20 vs 39)取哪个值。
6. OmniFocus:附件单文件大小上限(官方未公布);OF4 是否保留一次性买断许可;全局快速捕获快捷键。
7. Microsoft To Do:列表分组(Group)的官方帮助页(当前仅二手来源);"开始日期"概念不存在与否。
8. Apple Reminders:重复规则细节、iOS 17 early/late 通知、"不支持附件"的官方明确声明(现为"已抓取页面未见"的检索性结论)。
9. Amazing Marvin:平台清单(桌面端是否 Windows)、价格模式。
10. Vikunja:单文件附件大小上限;官方桌面客户端形态。
11. Super Productivity:完整平台列表(桌面/Android/web 的官方清单页未抓取)。

---

## 六、矛盾记录

1. **Todoist 附件大小(官方三处不一致)**:功能文章"Attach files when creating tasks"(2026-12-21)写 Free 5 MB、Pro 与 Business 100 MB;pricing FAQ(2026-11-12)表格写 5 / 25 / 100 MB;usage limits(2026-11-11)写"邮件附件 5/25 MB、团队评论附件 5/100 MB"。三个 URL 均为官方,未做取舍,全部如实呈现。(https://www.todoist.com/help/todoist/features/attach-files-when-creating-tasks-in-todoist-JkTC1kJXh ;https://www.todoist.com/help/account-and-billing/plans/todoist-plans-pricing-and-billing-faq-Vq2z0HWL6 ;https://www.todoist.com/help/account-and-billing/plans/usage-limits-in-todoist-e5rcSY)
2. **TickTick 附件每日上限(同页不一致)**:FAQ 文章移动端段落写"Premium 199/天、免费 1/天、每任务 20 个",同文另一设备段落写"99/天";"Task Details"文章写"Premium 199/天、每任务 39 个、单文件 20M"。(https://help.ticktick.com/articles/7055792921664028672 ;https://help.ticktick.com/articles/7055782408586526720)
3. **Things"无附件"的证据类型**:官方只写"文件不会被附加,而是创建链接"(https://culturedcode.com/things/support/articles/2803569/),"完全不支持附件"由二手来源(AppCandid 2026-01、The Sweet Setup)明确陈述——直接证据(链接化)与二手陈述一致,但官方无一句"不支持附件"的原话。
4. **Microsoft To Do 退役时间线**:官方页明确应用退役日(2027-06-30),但"服务/API/同步"退役时间官方写"另行宣布";二手报道对此的解读一致,不存在事实冲突,仅提醒两段时间线勿混淆。(https://support.microsoft.com/en-us/planner/to-do-to-planner)

---

## 七、A. 用户的四类任务在现有产品中的对应

| 用户任务类型 | 最佳原生对应 | 变通(多数产品的做法) |
|---|---|---|
| (a) 长期 1–2 年 | **Amazing Marvin Goals**(End goal+deadline+tracker+check-in;Ongoing goal 无终点)——唯一原生实体;GTD 把它定义为 Horizon 3 独立层 | Things:远期 start date 项目休眠于 Upcoming;OmniFocus:项目 On Hold+Review 轮询;Todoist/TickTick/To Do/Reminders:带远期 date 的项目或纯文本列表,**都属于"假装"** |
| (b) 月/周任务 | **Linear Cycles**(周期+未完成自动滚入)最贴近"周期节奏";单人可用 **Things Upcoming / TickTick Next 7 Days / OmniFocus Forecast** 的"未来 7 天分段"模型;月任务用远期 date + 月视图/日历视图 | Todoist Upcoming 按日期分组;To Do Planned;Reminders Scheduled |
| (c) 每日任务 | **Things Today/This Evening**(start date 驱动、顺序即计划)或 **To Do My Day**(每晚清空+建议池)两种心智模型;重复任务全平台标配 | TickTick Today 含逾期聚合显示;OmniFocus Forecast 把逾期收进 Past;Todoist 靠排序把逾期前置 |
| (d) 开放式增长的项目容器 | **Things Area** / **OmniFocus Single Actions List**(官方明说"不设计为完成")是两个最诚实的实现;Marvin Categories 同理 | Todoist 项目+Section 可长期增长但**每项目 300 活动任务上限**是硬约束;Linear Projects 有 target date/status,偏"有终点";GTD 理论上这类容器属于 Area 而非 Project |

**缺口总结(研究员推断)**:没有任何一款 Tier 1 产品同时给出"目标(1–2 年)→ 项目(有终点)→ 容器(无终点)→ 周期计划 → 今日"五层齐全的模型——Marvin 有目标层但无周节律,Linear 有周节律但无个人目标层,Things 有容器/今日模型但无目标层。用户的四类任务恰好横跨这五层,自研反而有清晰空间。

---

## 八、B. 对本项目的启示(研究员建议,均区分"借鉴来源"与"自主设计")

以下建议为**研究员基于上述一手证据的设计推断**,不属于任何产品的官方主张:

1. **把 (d) 类"项目"建成双实体:`Project`(有终点,可完成归档)与 `Area/Topic`(无终点,永不"完成")**,参考 Things 的 Area/Project 与 OmniFocus 的 Single Actions List 语义;用户现有"项目任务"其实两种都要。
2. **为 (a) 类建独立 `Goal` 实体而非"远期项目"**:借 Marvin——End goal(可带目标年月,用于进度判断)与 Ongoing goal 两型,goal 之下挂 project/task;再加**每 1–3 个月的 check-in 提醒**(Marvin 是每周/两周粒度,你对 1–2 年目标用月/季更合理)。避免 Todoist 式"用标签假装目标"。
3. **日期字段拆两个语义:`planned/defer(开始可见)` 与 `deadline(最迟完成)`**,直接对标 OmniFocus(Defer/Due/Planned)与 Things(When/Deadline);月/周任务靠 planned date 进入周视图,deadline 只给真正有外部压力的事。
4. **每日视图抄 Things 的机制 + To Do 的兜底**:Today 由 planned date 驱动、顺序手动拖拽即计划;未完成**不自动顺延**(避免 Things 的"悄悄消失感"),但提供"一键把逾期合并进今天"(TickTick 的 Today 含逾期 + Linear 的 rollover 自动化是两个来源)。
5. **周/月节律:给月任务一个轻量"Cycles"视图**(1 个月/1 周时间盒,期末一键把未完成滚入下期,并记一笔"滚了几次"),来源 Linear Cycles;这比单纯日历更贴合你"每月/每周应完成"的语义。
6. **周回顾做成一等公民**:每项目/每 Area 可设 `Review every N`(周/月/季),首页一个"Review 队列",逐个 Mark Reviewed(来源 OmniFocus);1–2 年 Goal 的 check-in 可复用同一队列。
7. **捕获:全局热键 + Inbox + 行内自然语言日期**(来源 Things Quick Entry/Autofill、Todoist Quick Add、Vikunja Quick Add Magic);中文日期解析("下周三""月底")是差异化机会,各产品中文 NLP 支持均未核实。
8. **附件:默认"复制入库"(embed)+ 可选"链接模式"**,对标 OmniFocus 的 Embed/Link 双选;理由:To Do/Todoist 的云上传模型对本地应用无必要,而 Things 的纯链接在文件移动后即失效(官方与二手证据一致);给大文件加提示而非硬限制,并在库里存文件哈希防重复。
9. **UI 骨架抄 Things**:侧栏顶部固定时间桶(Today/周/月/Inbox/Someday)→ 下方 Area/Project 树;看板列视图可后置(Reminders Columns 证明看板只对 section 语义自然);信息密度做成可调(Things 留白 ↔ TickTick 密集两极供参考)。
10. **过滤器用"可保存查询"而非固定智能列表**:参考 Todoist Filters 语法与 Obsidian Tasks 的 `tasks` 查询块;但别学它的免费档 3 个 filter 限制——本地应用没有配额压力。
11. **为将来同步留数据层后路**:本地优先 + **操作日志(op-based)增量记录**,同步后端预留 WebDAV/自建服务(来源 Super Productivity 的同步架构与 OmniFocus 自托管 WebDAV 先例);不要把数据写死在专有云格式里。
12. **避免的东西**:游戏化(Karma/streak)除非你自己想要;协作/分享(所有个人模型都没做);Todoist 的硬配额思维(300 任务/项目)——你用本地 SQLite/文件,无此压力,但要注意单列表渲染性能(Todoist 配额存在的理由就是同步性能,官方 FAQ 原话)。

---

## 来源清单

**保留(一手,核心)**
- Things 官方支持:In-Depth Look at Today/Upcoming/Anytime/Someday、Scheduling To-Dos、Areas、Quick Entry、Share Sheet/链接化、Things Cloud FAQ、Keyboard Shortcuts、Shortcuts/AppleScript(culturedcode.com/things/support/articles/*)
- Todoist 官方帮助:glossary、filters、priority、Karma、usage limits、attach files、forward emails、reminders、pricing FAQ(todoist.com/help|pricing|karma)
- TickTick 官方帮助:Manage Tasks with Lists/Folders/Tags、How to Manage Numerous Tasks、Beginner's Guide、Eisenhower Matrix 规则与多视图、Focus/Pomodoro、Habits、附件 FAQ 与 Task Details(help.ticktick.com)
- OmniFocus 官方:OF4 Reference Manual(perspectives/outline/glossary/inspector/commands/print)、attachments 支持文、Omni Sync Server About、specs 表、WebDAV/订阅说明(support.omnigroup.com、manage.sync.omnigroup.com、omnigroup.com/omnifocus/specs)
- Microsoft 官方:to-do-to-planner 退役公告、My Day and suggestions、Add files、Plan and connect、Add steps、Outlook 集成(support.microsoft.com)
- Apple 官方:Reminders iPhone/iPad/Mac 指南(Smart Lists、sections/columns、tags、custom Smart Lists)(support.apple.com/guide/*)
- GTD 官方:Key GTD definitions、6 Horizons of Focus、Managing projects with GTD(gettingthingsdone.com)
- Amazing Marvin 官方帮助:Goals & Objectives、Phases、Trackers、Categories/Projects/Tasks、Backburner、Strategies、GTD 适用性(help.amazingmarvin.com、intercom.help/amazing-marvin)
- Linear 官方文档:Cycles、Triage、Project milestones、Initiative/Project updates、Concepts、Linear Method(linear.app/docs|method)
- Obsidian Tasks 官方文档:Emoji Format、Statuses/Status Types、Priority、Queries/Examples/Filters(publish.obsidian.md/tasks、GitHub obsidian-tasks-group)
- Vikunja 官方:features、help/projects.md、help/views.md、首页(vikunja.io)
- Super Productivity 官方文档:Integrations、Sync 教程、Handbook(super-productivity.com)

**二手(仅作体验补充,已标注)**
- MacRumors:Mail to Things 细节(2017)
- App Store 编辑故事:Things 3 各视图导览
- The Sweet Setup / AppCandid:Things 无附件、Apple-only 的二手确认
- The Verge / Windows Central / Neowin / windowsforum / usecarly:To Do 退役报道与使用描述
- screen cast / UPenn 等教程页:未采信为事实来源

**拒绝/降权**
- 各类 SEO 排行榜文章(如 best-of 列表)仅取其引用方向,未作为事实依据
- orgmode.org(未能抓取,不在采信列表,相应内容全部标未核实)
