# 调研综合：个人本地优先桌面 Todo 应用（Go）

- 调研日期：2026-12-29（所有版本号、issue 状态以当日为准）
- 目的：在动手之前，搞清三件事——**热门 todo 应用怎么用、长什么样**；**本地优先应用的数据模型 / 附件 / 多端同步怎么做**；**Go 桌面框架选哪个**（用户初步意向：mygo）。
- 用户需求（原始表述归纳）：(1) 桌面端；(2) Go，初步 mygo；(3) 四类任务：**a. 长期任务（1–2 年）**、**b. 月/周任务（期望在该时段内完成）**、**c. 每日任务**、**d. 项目任务（按项目为单位管理，无固定完成时间，任务会随时间变多）**；(4) 附件；(5) 以后可能多端同步。

## 文件索引

| 文件 | 内容 | 可信度 |
|---|---|---|
| [`todo-apps-survey.md`](todo-apps-survey.md) | GTD 官方定义；Things 3 / Todoist / TickTick / OmniFocus / Microsoft To Do / Apple Reminders 逐项对比；Amazing Marvin / Linear / Obsidian Tasks / Vikunja / Super Productivity；**四类任务 ↔ 产品功能映射**；12 条设计建议 | 一手官方文档；附件限额等官方自相矛盾处已如实标注 |
| [`go-desktop-frameworks.md`](go-desktop-frameworks.md) | mygo / Wails v2·v3 / Fyne / Gio / webview_go：健康度、架构、14 项 UI 能力、SQLite 驱动、DX、生态、风险、对比表、**6 项提交前原型** | 一手 docs + GitHub；无独立 benchmark |
| [`local-first-data-attachments-sync.md`](local-first-data-attachments-sync.md) | 各产品同步方案；同步就绪 schema（CloudKit / CouchDB / Replicache / PowerSync 一手依据）；附件存储；**6 条同步路线排序**；加密；v1→v2 路线 | 一手文档；部分产品附件限额未核实 |
| [`evidence-audit.md`](evidence-audit.md) | 独立审计员对 16 条决策关键断言的逐条判定：**✅ 15 / ⚠️ 1 / ❌ 0**；3 条修正已打回上述报告 | 证据由父编排者 curl / GitHub API 抓取，审计员无网络、只读原文裁决 |
| [`evidence/`](evidence/) | 审计用的原始来源快照（mygo docs 原文、GitHub API JSON、官方页面文本）与 `DIGEST.md` 摘录 | 2026-12-29 快照 |

---

## 一、核心结论（跨报告综合）

### 1. 框架：mygo 原生 UI 模式是首选，但要按"beta 项目"的方式用它

**事实**（全部经审计核实）：
- mygo（`github.com/egoist/mygo`，MIT）创建于 2026-09-26，**1.0 处于 beta**（beta.1→beta.18 全在 12 月内，beta.18 于 12-28 发布；0.11→1.0 把原生 UI 按 signal 推倒重写）。个人仓库，单主开发者。
- 它是唯一把 **列表拖拽重排（`ListElement.Reorder`）、虚拟化 List/Table/Tree、OS 文件拖入（窗口 + 托盘）、全局快捷键、托盘、通知、文件对话框**做成框架内置的候选；**IME 为框架级承诺**（文档原文："TextInput and TextArea connect to the system's input methods (IME) automatically"），文字走系统引擎（Windows = DirectWrite），CJK 开箱即用。
- **纯 Go、无 cgo**（桌面）→ 可以从 WSL 直接交叉编译 Windows 产物；Linux 现行渲染栈为 GTK 4.14 + Vulkan（无驱动时 CPU 回退）。
- 有文档化的 **iOS/Android** 出品链路（对"以后手机端同步"有用）；有 `ui.NewTester` 无窗口 UI 测试（可模拟 IME、拖放、帧预算）。
- 生态萌芽：`lobehub/lobe-mygo`（70+ 组件、含简体中文文案）、`oneo-dev/onevra`、awesome-mygo。

**结论**：对本项目（中文 IME 硬需求、列表/拖拽/附件为核心交互、Windows 为主、WSL 开发）**mygo 原生 UI 模式最贴合**。代价是 3 个月大 + 1.0 beta + 单作者，对策：
- `go get github.com/egoist/mygo@v1.0.0-beta.x` **显式锁版本**（GitHub 把这些 beta 标为 `prerelease=false`，`@latest` 会直接解析到 beta）；
- **UI 层与业务层（SQLite 模型、同步逻辑）严格解耦**，存储走 `database/sql` 标准接口，为换框架留后路；
- 提交前先做 6 项原型（见框架报告 B.3）：**Windows 中文 IME 实测**、1000+ 任务拖拽重排、Explorer 文件拖入 + 缩略图、10k 任务滚动、托盘 + 全局热键快速捕获、WSL 交叉编译 + 打包。

**次选 Wails v3**（2026-10-26 stable；功能最全；web 前端自由度高；IME 走 WebView2 文本栈）；**不推荐 Fyne**（IME 历史缺陷 #2777/#618 仍 open、默认字体无 CJK、widget 级拖拽自 2019 年未实现、cgo 构建摩擦）。Gio / webview_go 分别过重 / 过简。

### 2. 领域模型：你的四类任务横跨五个概念，现有产品没有一款全部覆盖

| 你的需求 | GTD / 产品里的对应 | 启示 |
|---|---|---|
| **a. 长期 1–2 年** | GTD **Horizon 3 = "One- to two-year goals and objectives"**；产品里只有 **Amazing Marvin 的 Goals**（End goal 可带 deadline + tracker + 定期 check-in）原生建模；其余都是"带远期 deadline 的项目"在假装 | 建独立 **`Goal`** 实体，而不是把它做成一个大任务 |
| **b. 月/周任务** | **Linear Cycles**（1–8 周时间盒，未完成自动滚入下一周期）最贴近"周期节奏"；Things Upcoming / TickTick Next 7 Days / OmniFocus Forecast 是"未来 7 天分段" | 给周/月一个 **周期（Cycle）视图** + "期末一键滚入"，并记录滚了几次 |
| **c. 每日任务** | 两派：**Things Today**（由 start date 驱动、拖拽顺序即计划、未完成**不**自动顺延）vs **MS To Do My Day**（每晚清空、未完成退回列表 + 次日建议） | 二选一或 hybrid：Today 由 planned date 驱动 + "一键把逾期合并进今天" |
| **d. 项目任务（无固定完成时间、会变多）** | 这在 GTD 词汇里是 **Area of Focus（无终点）**，不是 Project（有终点、~12 个月内可完成）。Things 的 **Area**、OmniFocus 的 **Single Actions List**（官方："不设计为被完成"）是两个最诚实的实现 | **`Area`（永不"完成"）与 `Project`（可完成、可归档）建成两个实体**；你说的"项目"很可能两种都要 |

贯穿五层的通用机制：
- **两个日期语义**：`start/planned date`（何时可见/可做）与 `deadline`（最迟完成）——Things / OmniFocus / Todoist 三家一致。
- **周回顾做成一等公民**：每项目/Area 可设 `Review every N`，首页一个 Review 队列（OmniFocus Review 是标杆）；1–2 年 Goal 的 check-in 复用同一队列。
- **过滤器 = 可保存的查询**（Todoist Filters / Obsidian Tasks 语法），而不是固定智能列表。
- **UI 骨架抄 Things**：侧栏顶部固定时间桶（Inbox / Today / 周 / 月 / Someday）→ 下方 Area/Project 树；信息密度做成可调（Things 留白 ↔ TickTick 密集两极）。

### 3. 附件：默认"复制入库"，可选"链接"；内容寻址 blob

- 产品对照：OmniFocus **Embed / Link 双模式**是最值得抄的；Things 只生成本地链接（文件移动即失效）；云上传模型（Todoist / TickTick / To Do 各有限额且官方数字互相矛盾）对本地应用无必要。
- 存储：**`attachments/<sha256 前 2 位>/<sha256>`，DB 只存 hash / size / mime / original_name**；天然去重、不可变、与任何同步传输解耦；**DB 内绝不存 BLOB 本体**；按引用扫描做 GC；缩略图用 `golang.org/x/image/draw` 即可。

### 4. 同步：v1 不做，但 schema 第一天就要"同步就绪"

- **红线**：不要把活的 SQLite 文件放进 OneDrive / iCloud / Dropbox / Syncthing（SQLite 官方 howtocorrupt：网络文件系统锁缺陷、不带 journal 拷贝、移动热日志都会损坏；OmniFocus 官方同样警告）。
- **v1 护栏**（CloudKit / CouchDB / Replicache / PowerSync 的共同模式）：所有同步候选表用 **TEXT UUID 主键**；统一审计列 `created_at / updated_at / updated_by_device_id / deleted / deleted_at`（**软删除墓碑**是"删除可被复制"的前提）；`device` 表首启生成一次 UUID；预留 `outbox` 表（v1 只写不读）；版本化迁移从第一天启用。
- **v2 路线**：(c) WebDAV/S3 快照 + 记录级 LWW（OmniFocus 验证过的模型，dumb 服务器即可）→ 需要时再长出 (d) oplog + 微型 Go 服务器（Replicache / PowerSync 是现成蓝本）。
- **明确推迟**：CRDT（纯 Go 的 Deln0r/loro-go 仅 9★）、E2EE 全库（纯 Go 无完整 SQLCipher；务实做法是只加密 blob）、实时推送、协作。
- 驱动：`modernc.org/sqlite`（纯 Go，与 mygo no-cgo 一致；官方自测 CPU 密集查询慢 1.3–2.0×，单机 todo 无感）。

### 5. 一个意外但重要的环境信息

**Microsoft To Do 应用（含 Windows 版）将于 2027-06-30 退役**；个人账户不能用 Planner，现有任务不迁移，导出方式"退役前提供、细则待公布"。对 Windows 用户来说，"先用现成的、以后再说"这条路又少了一条。

---

## 二、本机环境事实（影响选型与开工步骤）

- WSL2（Arch Linux）+ Windows interop；**两侧均未安装 Go / Bun / gcc / pkg-config**。
- mise 已就位：`mise use -g go@1.27.5` 即可满足 mygo（README：Go 1.27.3+）与 Wails v3（Go 1.26+）；若走 mygo web 前端模式还需 Bun。
- 纯 Go 路线可从 WSL 直接 `GOOS=windows` 交叉编译；cgo 路线（Fyne、`mattn/go-sqlite3`）需先装 C 工具链与 mingw。
- 工具链注意：`fetch_content` 被 TUN fake-IP 代理（198.18.0.0/15）拦截，可用 `~/.pi/agent/web-search.json` 的 `ssrf.allowRanges` 放行；免费 Exa 搜索配额有限，多 agent 并行时互相挤占。

---

## 三、开工前需要你拍板的问题（`/grill-with-docs` 的 frontier 预告）

1. **"项目"到底是 Area 还是 Project，还是两个都要？**（我倾向：两个实体都要）
2. **长期 1–2 年任务是 `Goal` 实体吗？** 需要进度/里程碑/定期 check-in 吗？（倾向：要，带月/季 check-in）
3. **月/周任务是"视图（时间桶）"还是"实体（Cycle）"？** 未完成的周期任务自动滚入还是手动？（倾向：实体 + 自动滚入 + 记滚入次数）
4. **每日未完成任务**：顺延（Things）还是清空 + 建议池（To Do）？（倾向：不自动顺延，但一键合并逾期）
5. **附件默认 embed 还是 link？** 大小/类型是否限制？（倾向：默认 embed，可选 link，不设硬限制只提示）
6. **同步的目标设备**：多台 PC？手机？（决定是否需要 mobile 以及 v2 路线）
7. **mygo 原生 UI 模式 vs webview 模式**（后者需要 Bun + 前端栈，但 HTML/CSS 自由）。（倾向：原生 UI）
8. **目标平台**：只做 Windows，还是 Windows + macOS + Linux？（倾向：Windows 优先，保持三平台可编译）
9. **快速捕获**：全局热键 + 托盘小窗？中文自然语言日期（"下周三""月底"）要不要？
10. **回顾节奏**：周回顾 / 月回顾做成一等公民吗？

---

## 四、调研缺口（未核实项，后续如需再补）

- **Org-mode** 手册未能抓取（搜索限流），其 TODO 状态机 / SCHEDULED vs DEADLINE / agenda 语义未写入。
- mygo：CHANGELOG 中 "breaking" 的系统扫描、200 个 open issues 的主题分布、贡献者总数、官方体积/内存数字的独立复核、Windows 最低版本——均未核实；**没有任何独立第三方 benchmark**（三个框架都是）。
- 各产品附件限额：Todoist / TickTick 官方页面互相矛盾处已如实列出，未做取舍。
- 独立审计只覆盖 16 条决策关键断言，报告其余细节未逐条审。

## 五、方法说明

3 个全新上下文的 `researcher` agent 并行调研（只允许一手来源，查不到必须标「未核实」，区分【证据】/【推断】/【观点】）→ 父编排者用 curl / GitHub API 抓取 16 条决策关键断言的一手来源 → 独立 `evidence-auditor` 只读原文裁决 → 3 条修正已打回原报告。本环境中 `fetch_content` 被代理拦截、Exa 免费配额限流，故部分页面未能读取，已在各报告「未能核实清单」中如实披露。
