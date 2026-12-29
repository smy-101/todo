# 证据审计：三份调研报告的 16 项决策关键断言

- 审计日期：2026-12-29
- 方法：独立审计员不信任报告原文，逐条对照一手来源原文判定。本审计员自身无网络访问权限
  （fetch_content 被禁、无 shell、搜索后端 429）；全部证据由父编排者于 2026-12-29 ~06:10Z
  经 curl / GitHub API 抓取并存档于 `docs/research/evidence/`，摘录为逐字原文（grep -n）。
  审计员仅依据这些存档原文裁决，并在存档缺失处如实标注。
- 判定统计：✅ 15 / ⚠️ 1 / ❌ 0 / ❓ 0

| # | 断言（简述） | 报告 cited source | 判定 | 证据摘录/说明 |
|---|---|---|---|---|
| 1 | mygo 最新 release 为 v1.0.0-beta.18（2026-12-28）；1.0 beta 于 2026-12-04 官宣（博客） | GitHub API /repos/egoist/mygo/releases；mygo.run/blog/introducing-mygo-1-0-beta | ✅ | `v1.0.0-beta.18  published=2026-12-28T19:01:42Z  prerelease=false  name=MyGo 1.0.0-beta.18`（01_mygo_releases.txt，列表首位即最新）；博客 `PublishedDec 4, 2026`（DIGEST 04）。注意：GitHub 将 beta 标为 `prerelease=false`，`go get ...@latest` 会解析到 beta 版 |
| 2 | docs 称 TextInput/TextArea 自动接入系统输入法 (IME) | mygo.run/docs/ui/input | ✅ | 02_mygo_ui_input.md：「`TextInput` and `TextArea` connect to the system's input methods (IME) automatically.」（逐字，含 automatically） |
| 3 | ListElement.Reorder 拖拽重排；win.OnFileDrop（webview 窗口）；Tray.SetFileDropEnabled；GlobalShortcut.Register；NewTray；虚拟化 List「百万行成本≈百行」 | docs/ui/drag-and-drop、docs/frontend、docs/menus、docs/native、docs/ui/list | ✅ | 「`ListElement.Reorder` lets the user drag a [list](list.md)'s rows to …」(03_mygo_ui_dnd.md:99)；「and Go, with `win.OnFileDrop`.」(03_mygo_frontend.md:535)；「`Tray.SetFileDropEnabled(true)` lets users drop files from Finder onto the icon」(03_mygo_menus.md:542)；「err := mygo.GlobalShortcut.Register("CmdOrCtrl+Shift+Space", func() {」(03_mygo_native.md §Global shortcuts)；「tray, err := mygo.NewTray(mygo.TrayOptions{」(03_mygo_menus.md:417)；「a list of millions of rows costs as much as one of a hundred」(DIGEST.md 逐字行 6-7，来自 03 批 mygo docs 文件；存档文件名为 03_mygo_ui_list.md:6-7，引文逐字) |
| 4 | 桌面端 "Pure Go, no cgo"；并裁决 OpenGL(docs) vs GTK4+Vulkan(博客) 矛盾 | docs/getting-started.md、docs/README.md、docs/ui/README.md、1.0-beta 博客 | ✅ | 「MyGo needs no cgo, so any machine builds for every platform:」(04_mygo_getting-started.md:206)。矛盾属实且已裁决：陈旧表述「MyGo draws it on the GPU, with Metal on macOS, Direct3D 11 on Windows and OpenGL on Linux.」(docs/ui/README.md:6-7)；现行口径「GTK 4.14 or later alone: they draw with Vulkan, or on the CPU without a Vulkan driver」(docs/README.md:218) + 博客「## Linux on GTK 4 and Vulkan … moves Linux from GTK 3 and WebKitGTK 4.1 to GTK 4.14 … renderer of its own: Vulkan, on a par with Metal on macOS and Direct3D 11 on Windows. Like the rest of MyGo, none of it uses cgo.」(博客 325-331)。**以 Vulkan（GTK 4.14+，无驱动时 CPU 回退）为当前事实；docs/ui/README.md 的 OpenGL 行为陈旧** |
| 5 | Wails v3.0.0 stable 于 2026-10-26 发布；notes 列 system tray、global shortcuts、file drag-and-drop、context menus、notifications with actions | GitHub API /repos/wailsapp/wails/releases (v3.0.0) | ✅ | JSON：「tag_name": "v3.0.0"」「"published_at": "2026-10-26T11:15:13Z"」「"prerelease": false」(05)。body 逐字含：「**System tray.**」「**Menus.** Application menus, context menus (including from HTML with WML attributes)…」「**Notifications.** Native desktop notifications with actions.」「**Keyboard shortcuts.** … **global shortcuts**」「file drag and drop, plus HTML drag and drop;」。补充核实：`Wails v3 requires **Go 1.26 or newer**`；「**iOS and Android (experimental).** … it isn't yet covered by the stability promise」——与报告 1「v3 兼容性契约只覆盖桌面」一致 |
| 6 | Fyne #2777 OPEN、#618 OPEN、#6606 CLOSED（~2026-10-19 修复）、#142 OPEN | GitHub API /repos/fyne-io/fyne/issues/N | ✅ | 「#2777 state=open … title=Chinese input method string truncated when typing into `widget.NewEntryWithData'」「#618 state=open … title=The input method is located outside the app」「#6606 state=closed closed_at=2026-10-19T21:15:00Z … title=Chinese IME candidate window is positioned at the top-left…」「#142 state=open … title=Add drag and drop support」(06)。四项 state/日期全部吻合；#6606 的「已修复」是从 closed 推断（API 数据无 state_reason），见备注 |
| 7 | Fyne v2.8.0 tag 2026-07-11；notes 称「v2.0.0 以来最大发布」~1000+ commits / 39 contributors | GitHub API /releases (v2.8.0)；fyne.io 博客 2026-07-13 | ⚠️ | 日期 ✅「published 2026-07-11T20:47:09Z」；数字 ✅ 博客「This is our biggest release for some time - more than 1,000 commits from 39 contributors」(07b:37)。但「biggest release **since v2.0.0**」无出处：release body 原话是「Our v2.8.0 release is huge!」，博客是「biggest release **for some time**」——两个一手来源均未提 v2.0.0 |
| 8 | modernc.org/sqlite 官方注记：CPU 密集查询比 C 慢 ~1.3x–2.0x（ORDER BY 2.0x 等） | modernc-org/sqlite README.md / doc.go | ✅ | doc.go：「The transpiled SQLite core runs slower than the same C compiled natively. The gap is in CPU-bound work…」；表：「Unindexed ORDER BY … 2.0x / GROUP BY aggregate … 1.9x / Correlated subquery … 1.3x」(08_modernc_doc.go:108-120)。注：为官方自测的三类具体负载，非普适倍率；引文出自 doc.go（README 同义） |
| 9 | MS 官方页：To Do 应用 2027-06-30 退役（web/Win/Mac/iOS/Android）；工作/学校账户迁 Planner；个人账户无 Planner 替代、可导出数据；现有任务不迁移 | support.microsoft.com/en-us/planner/to-do-to-planner | ✅ | 「Microsoft To Do apps will retire on June 30, 2027. This includes To Do on the web, Windows, Mac, iOS, and Android, for both work or school accounts and personal Microsoft accounts.」「Note for personal Microsoft accounts: … Planner is not available for these accounts.」「Existing To Do tasks and lists will not migrate to Planner.」；导出：「Microsoft will provide a way to export your To Do data before the apps retire.」——导出是承诺（说明与细则「when published」），今日尚不可操作，见备注 |
| 10 | GTD Horizon 3 = 「one- to two-year goals and objectives」 | gettingthingsdone.com/2011/01/the-6-horizons-of-focus/ | ✅ | 「Horizon 3: One- to two-year goals and objectives」（DIGEST 10:76，逐字；同页列出 H1 Projects / H2 Areas / H4 / H5 层级） |
| 11 | Things 3：Finder 分享文件进 Things 只生成链接、不附加文件 | culturedcode.com/things/support/articles/2803569/ | ✅ | 「If you share a file from Finder to Things, the file itself won't be attached to the to-do. Instead, Things creates a link to where that file lives on your Mac.」(11:62；拖拽路径同样表述 :94) |
| 12 | OmniFocus 支持任意标准 WebDAV（自托管）同步；Encrypted Sync 在设备端完成 | support.omnigroup.com OF4 database / OF3 getting-synced | ✅ | 「OmniFocus sync is compatible with any WebDAV standards-compliant server」(12_database:580)；OF3「…or hosted on your own Mac.」(getting-synced:219)；加密：「all current OmniFocus databases … are also encrypted prior to transit, and remain encrypted on the server.」(:422)、「Encryption is done by OmniFocus on your Mac, iPhone, iPad, or Apple Watch at the time the data is transmitted to the sync server.」(:429) |
| 13 | Linear Cycles：1–8 周可配；未完成 issue 自动滚入下一周期 | linear.app/docs/use-cycles | ✅ | 「Cycles can last anywhere from 1-8 weeks.」(:96)；「This rollover behavior applies to unfinished issues already assigned to the closing cycle.」「Open issues generally roll over automatically, but issues moved to backlog, triage, canceled, or completed during cooldown are not carried into the next cycle. There is no way to keep unfinished issues in a closed cycle.」(:147)。断言成立，但带「generally」限定词与例外（滚入 backlog/triage/canceled/completed 的不滚），报告未提例外，见备注 |
| 14 | loro.dev Get Started 列出社区维护的纯 Go（no cgo）包 "Deln0r/loro-go"；该仓库存在且自述纯 Go | loro.dev/docs/tutorial/get_started；GitHub API /repos/Deln0r/loro-go | ✅ | 页面：「loro-go Community-maintained pure-Go package (no cgo)」(14_get_started:100)；仓库：`"full_name": "Deln0r/loro-go"`，description「Pure-Go implementation of the Loro CRDT: … No cgo.」，`"stargazers_count": 9`，created 2026-06-07，pushed 2026-12-28。两点说明：① 页面↔仓库对应关系为推断（文本抓取剥离了链接，措辞一致，见备注）；② 9 stars 单人维护，作「可行 CRDT 路线」引用时成熟度风险显著 |
| 15 | mattn/go-sqlite3 PR #1109（SQLCipher 支持）仍 OPEN | GitHub API /repos/mattn/go-sqlite3/pulls/1109 | ✅ | `{"number":1109,"state":"open","merged":false,"title":"Add support for SQLCipher","updated":"2026-07-01T02:40:05Z"}`（逐字段） |
| 16 | SQLite How To Corrupt 列出：拷库不拷 journal；网络文件系统（尤其 NFS）锁缺陷；移动/删除/改名热日志 | sqlite.org/howtocorrupt.html | ✅ | 「Copying a database file without also copying its journal.」(:234)；「This is especially true of network filesystems and NFS in particular.」(:252)；§1.3「Deleting a hot journal」+「If the hot journal files are moved, deleted, or renamed…」(:200-211)。三点逐字齐全 |

## 需要修正的地方

1. **断言 7（⚠️）措辞失实，需改写**：「v2.8.0 是 v2.0.0 以来最大发布」无一手出处。修正为：官方博客称
   "This is our biggest release **for some time**"（一段时间以来最大），release notes 原话为
   "Our v2.8.0 release is huge!"；"more than 1,000 commits from 39 contributors" 属实（出自
   fyne.io 官方博客，非 release notes 本身）。报告与后续引用应删去「since v2.0.0」。
2. **断言 4（判定 ✅，但报告正文两处口径需统一）**：docs/ui/README.md 的「OpenGL on Linux」为陈旧
   表述；现行事实是 Linux 原生 UI 以 GTK 4.14+ 绘制、渲染器为 Vulkan（无 Vulkan 驱动时回退 CPU），
   自 1.0 beta（2026-12-04 博客宣布）起生效。凡引用 mygo Linux 渲染栈处应写 Vulkan 并注明 CPU 回退。
3. **断言 14（判定 ✅，引用强度需降级）**：Deln0r/loro-go 仅 9 stars、单人维护（created 2026-06-07）。
   报告 3 将其列为「可验证的 CRDT 现实选项」时应显式标注「极早期/成熟度未证」，不宜与 aholstenson
   (UniFFI+CGO) 版本并列作同等权重选项。

## 备注（不影响判定、但引用时应注意）

- **#1**：GitHub 上 beta 发布均标 `prerelease=false`，`go get ...@latest` 将解析到 beta.18——锁版本时须显式 `@v1.0.0-beta.x`。
- **#6**：#6606 的「已修复」是依据 state=closed + closed_at=2026-10-19 的推断；存档未含 state_reason（completed vs not_planned）。
- **#9**：导出功能是「将在退役前提供」，说明/数据范围「when published」才公布；个人账户今天没有可用的官方导出工具，也没有 Planner 替代。
- **#13**：rollover 的官方表述带例外清单（cooldown、backlog/triage/canceled/completed 不滚）。
- **#14**：get_started 页两条 loro-go 条目（普通版/纯 Go 版）到具体仓库的映射，因抓取文本无链接而属推断；仓库自述与页面措辞一致。
- **#3**：「millions of rows」引文逐字来自 DIGEST（grep 存档），存档原始文件为 03_mygo_ui_list.md（第 6–7 行；编排者补注：审计时文件名查找用了错误的名字）。
- **#8**：1.3x–2.0x 是官方对三类指定负载的自测值（CPU 时间比），不可当普适倍率引用。

## 审计局限

- 审计员无独立网络访问；全部一手证据经父编排者 curl/GitHub API 抓取（2026-12-29 ~06:10Z），摘录逐字，
  但「摘录之外」的页面上下文（如完整 release body、页面其余章节）未逐一复核。
- 报告中未列入本审计的其余断言（如 mygo 体积/内存自述、Wails v2 托盘旁证、Todoist/TickTick 附件限额
  不一致等）不在本次 16 项范围内，未审。
