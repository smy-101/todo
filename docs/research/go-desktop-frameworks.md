# Research: Go 桌面框架对比 — mygo vs Wails vs Fyne（附 Gio / webview/webview_go）

- 检索/访问日期：**2026-12-29**（所有仓库数据、版本号、issue 状态均以当日检索结果为准）
- 环境说明：本环境禁用 `fetch_content`，全部证据来自 Exa web_search 抓取并存档的官方站点 / GitHub 仓库页面内容。凡无法从一手来源确认的内容，一律标注「**未核实**」；第三方内容明确标注为「secondary」。
- 范围：mygo（github.com/egoist/mygo）、Wails v2 与 v3（github.com/wailsapp/wails）、Fyne v2（github.com/fyne-io/fyne）、Gio（gioui.org）、webview/webview_go。

---

## 摘要

- **mygo 已是三者中最贴合本项目的框架**：纯 Go 无 cgo 的桌面框架，原生 UI（GPU 自绘）与 OS webview 双模式，内置虚拟化 List/Table/Tree/GridView、列表拖拽重排（`ListElement.Reorder`）、托盘、全局快捷键、通知、文件对话框、暗色模式，且文本走系统文字引擎（Windows 上为 DirectWrite），IME 与 CJK 回退是框架级能力（https://mygo.run/ 、https://mygo.run/docs/ui/input 、https://mygo.run/docs/ui/text）。
- **mygo 很年轻且正处 1.0 beta**：仓库创建于 2026-09-26，2026-12-04 发布 1.0 beta（原生 UI 以 signal 为核心重写），12 月内连发 beta.1→beta.18（beta.18 于 2026-12-28 发布），API 仍在快速演进（https://github.com/egoist/mygo 、https://github.com/egoist/mygo/releases 、https://mygo.run/blog/introducing-mygo-1-0-beta）。
- **Wails v3 已于 2026-10-26 转正（v3.0.0 stable）**，功能最全：多窗口、system tray（可附着窗口）、原生对话框、带动作的通知、全局快捷键、file drop + HTML5 DnD（https://github.com/wailsapp/wails/releases/tag/v3.0.0）；v2 仍在维护（v2.17.6 发布于 2026-12-28，https://v2.wails.io/changelog/）。
- **Wails 的 IME/中文输入走 WebView 文本栈**（WebView2/WebKitGTK），对中文输入理论上是三者中最省心的路线之一——此为基于架构的推断，未找到官方逐字声明（标注：推断）。
- **Fyne v2.8.0（2026-07-11）是官方博客所称 "our biggest release for some time"**（1000+ commits、39 位贡献者），collection widgets（List/Table/Tree）虚拟化成熟，但 **IME 一直是历史包袱**：候选窗错位 bug 直到 2026-10 才修复，输入截断 bug 仍 open；widget 级 drag-and-drop 自 2019 年的 issue #142 至今未实现（https://github.com/fyne-io/fyne/releases/tag/v2.8.0 、https://github.com/fyne-io/fyne/issues/6606 、https://github.com/fyne-io/fyne/issues/2777 、https://github.com/fyne-io/fyne/issues/142）。
- **Fyne 默认字体不含 CJK 字形**，中文需要自带字体（自定义 Theme 或 `FYNE_FONT` 环境变量）（https://docs.fyne.io/extend/custom-theme/ ，及社区文章 secondary：https://bytecamp.cc/blog/fix-fyne-chinese-encoding-problem/）。
- **SQLite**：无 cgo 路线用 `modernc.org/sqlite`（纯 Go，官方自测 CPU 密集查询比 C 慢 1.3–2.0x），cgo 路线用 `mattn/go-sqlite3`（要求 `CGO_ENABLED=1` + gcc）（https://pkg.go.dev/modernc.org/sqlite 、https://github.com/mattn/go-sqlite3）。
- **移动端**：mygo 与 Fyne 均有文档化的 iOS/Android 出品链路；Wails v3.0.0 的兼容性契约目前**只覆盖桌面**（https://mygo.run/docs/mobile/building 、https://docs.fyne.io/started/mobile/ 、https://v3.wails.io/status/）。
- **结论（研究者意见）**：个人 todo 应用、中文 IME 为硬需求、Windows 为主 → 首选 **mygo（原生 UI 模式）**；若坚持 HTML/CSS 自由度，选 Wails（v3 新但功能全，v2 稳）；Fyne 因 IME/字体/拖拽三重风险不作为首选；Gio 与 webview/webview_go 单独采用对本项目过重或过简。

---

## 1. 项目健康度

### 1.1 mygo（github.com/egoist/mygo）

| 项 | 数据 | 来源 |
|---|---|---|
| 创建日期 | 2026-09-26 | https://github.com/egoist/mygo |
| Stars / Forks / Open issues | 9,027 / 677 / 200 | https://github.com/egoist/mygo |
| Closed issues 数 | 未核实（本次未抓到统计） | — |
| License | MIT | https://github.com/egoist/mygo |
| 最新版本 | v1.0.0-beta.18，2026-12-28（"released this 28 Dec"） | https://github.com/egoist/mygo/releases |
| 近 90 天发布数 | ≥18（仅 12 月内 beta.1→beta.18；0.x 期数量未核实） | https://github.com/egoist/mygo/releases |
| 近 30 天提交 | 未核实精确数字；旁证：12-04 至 12-28 之间 18 个 beta、PR 编号已达 #4720，极活跃（推断） | https://github.com/egoist/mygo/releases |
| 贡献者 | egoist（作者、签名提交）+ 多位 PR 作者（binyouo、FleetingEcho、joei4cm、wiptgdxv 等）；总数未核实 | https://github.com/egoist/mygo/releases |
| 治理 | 个人仓库（egoist 名下），非基金会/组织；README 中的 sponsor/赞助声明**未核实**（awesome-mygo 仅注明 "MyGo is made by egoist (MIT)"，https://github.com/yldm-tech/awesome-mygo） | 见左 |
| API 稳定性承诺 | 官方未发布正式版本政策（未核实）；实际证据：0.11 → 1.0 对原生 UI 做了推倒重写（view 只运行一次 + signal），属破坏性变更；beta.10 说明中有 "as in 0.11" 的行为回退描述，说明 1.0 期间行为在拉齐旧版（https://mygo.run/blog/introducing-mygo-1-0-beta 、https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.10） | 见左 |

### 1.2 Wails（v2 与 v3）

| 项 | v2 | v3 | 来源 |
|---|---|---|---|
| 最新版本 | v2.17.6（2026-12-28）；v2.17.0（2026-10-18） | v3.0.0 stable（2026-10-26） | https://v2.wails.io/changelog/ 、https://github.com/wailsapp/wails/releases/tag/v2.17.0 、https://github.com/wailsapp/wails/releases/tag/v3.0.0 |
| 近 90 天发布 | ≥2（v2.17.0、v2.17.6；v2.17.1–.5 是否存在未核实） | v3.0.0 及其后按官网说明"fortnightly releases"滚动（https://v3.wails.io/status/） | 见左 |
| Open issues | 未核实（本次未抓到仓库统计） | 同左 | — |
| 治理 | v2 文档页脚 "Copyright © 2025 Lea Anthony"；v3 release 由 taliesin-ai 发布 → 推断为原作者（leaanthony）主导、并有组织参与；stars/创建日期/license 本次未核实 | 同左 | https://v2.wails.io/docs/reference/runtime/draganddrop/ （页脚）、https://github.com/wailsapp/wails/releases/tag/v3.0.0 |
| 状态说明 | 2026-04 官方 FAQ："v3 is in alpha (currently v3.0.0-alpha.x)... API reasonably stable"，2026-04-29 v3 代码合入 master（PR #5272），2026-10-26 发布 v3.0.0 → "v3 长期 alpha"的叙事在 2026-10 结束 | stable 后进入 fortnightly + nightly 节奏 | https://github.com/wailsapp/wails/discussions/5139 、https://github.com/wailsapp/wails/pull/5272 、https://github.com/wailsapp/wails/releases/tag/v3.0.0 |
| 成熟度信号 | v2.17.0 含一轮安全加固（wails dev IPC WebSocket 的 origin/DNS-rebinding 防护） | 官方 FAQ（2026-04）称部分组织已在生产使用 v3 | https://github.com/wailsapp/wails/releases/tag/v2.17.0 、https://github.com/wailsapp/wails/discussions/5139 |

### 1.3 Fyne v2（github.com/fyne-io/fyne）

| 项 | 数据 | 来源 |
|---|---|---|
| 最新版本 | v2.8.0（tag 2026-07-11，博客 2026-07-13），博客自称 "our biggest release for some time"（审计修正：原文未提 "since v2.0.0"），1000+ commits / 39 位贡献者 / 800+ 文件 | https://github.com/fyne-io/fyne/releases/tag/v2.8.0 、http://fyne.io/blog/2026/07/13/fyne-v2.8-released/ |
| 近 90 天发布 | 未核实（v2.8.0 已在 90 天窗口之外；是否有后续补丁版未抓到） | — |
| Stars | ≈28K（GitHub PR 页面元数据，近似值） | https://github.com/fyne-io/fyne/pull/3959 |
| Open issues 数 | 未核实 | — |
| License | 未核实（本次未抓到） | — |
| 治理 | fyne-io 组织运作，多维护者（andydotxyz 发版、Jacalz 合 PR、Colin Wilson 写文档；v2.8.0 有 39 位贡献者）→ 推断：组织化、非单点 | http://fyne.io/blog/2026/07/13/fyne-v2.8-released/ |
| Semver/发布纪律 | CHANGELOG 按 Keep a Changelog 风格维护；wiki 有发布路线表（"2.8 (Current)"） | https://github.com/fyne-io/fyne/blob/57f5b07179b833e781522f8a32c160312d94ede1/CHANGELOG.md 、https://github.com/fyne-io/fyne/wiki/Releases |

### 1.4 Gio 与 webview/webview_go（简）

- **Gio**：gioui.org 官网定位为 "immediate mode GUI" 库，支持 Linux、macOS、Windows、Android、iOS、FreeBSD、OpenBSD、WebAssembly；依赖极少（仅平台窗口/输入/GPU 库）（https://gioui.org/）。治理/发版统计本次未核实。
- **webview/webview_go**：C webview 库的 Go 绑定，话题标签即含 "cgo"；API 极小（Run/Navigate/SetHtml/Bind/Eval/Dispatch 等），是一个 webview 封装而非框架（https://github.com/webview/webview_go 、https://pkg.go.dev/github.com/webview/webview_go）。健康度统计未核实。

---

## 2. 架构

### 2.1 mygo

- **双模式窗口**：每个窗口既可以是 OS webview 中的网页（macOS=WKWebView，Linux=WebKitGTK，Windows=WebView2），也可以是 **原生 UI**：用 Go（`package ui`）编写、由 MyGo 在 GPU 上自绘（macOS=Metal，Windows=Direct3D 11；Linux 的 docs/ui/README.md 仍写 OpenGL，而 docs/README.md 与 1.0 beta 博客为 **GTK 4.14 + Vulkan，无 Vulkan 驱动时 CPU 回退** —— 矛盾已由 evidence-audit.md #4 裁决：以 Vulkan 为准，ui/README.md 为陈旧表述）（https://mygo.run/docs/ 、https://mygo.run/docs/ui 、https://mygo.run/blog/introducing-mygo-1-0-beta）。
- **cgo**：官网主页宣称 "one Go module with **no cgo**"（https://mygo.run/）；lobe-mygo 亦强调 "Pure Go, no cgo... cross-compiled from any machine"（https://github.com/lobehub/lobe-mygo）。**例外**：iOS 构建需要 Xcode clang 链接（文档原话 "cgo, which Go needs to link for iOS"），Android 需要 NDK clang（https://mygo.run/docs/mobile）——即"无 cgo"指桌面端。
- **官方体积/内存数据（项目自述，未独立复核）**：binary ~7 MB；native UI 内存 ~44 MB；webview 模式 ~62 MB；idle CPU 0%（https://mygo.run/）。
- **系统要求**：Go 1.27+；web 前端项目需 Bun；Linux web 页面需 GTK 4.14+ 与 WebKitGTK 6.0（`libwebkitgtk-6.0-4`）（https://mygo.run/docs/getting-started）。Windows/macOS 最低系统版本：未核实。
- **移动端**：同一代码库产出 iOS/Android：native UI 在 iOS 用 Metal、Android 用 OpenGL ES 绘制；`mygo build -platform ios|android` 产出签名 .ipa/.apk/.aab，`mygo publish` 直传 App Store Connect / Google Play（https://mygo.run/docs/mobile 、https://mygo.run/docs/mobile/building）。
- webview 模式前端通过 MyGo 生成的 **TypeScript client**（带 Go struct 类型与方法文档）做类型安全 IPC（https://mygo.run/docs）。

### 2.2 Wails

- **v2**：OS webview（Windows=WebView2，经 go-webview2；macOS=WKWebView；Linux=WebKitGTK，安装文档提及 libwebkit 版本问题）；跨平台编译 Linux→Windows 曾因 cgo 失败、v2.10 修复 → 推断 Windows 目标可免本机 C 工具链，macOS/Linux 需 cgo/本机依赖（https://github.com/wailsapp/wails/releases/tag/v2.10.2 中的 "Fixed cross compilation failed with CGO"、"Using go-webview2 v0.1.17"、"Updated installation docs ... libwebkit issue"）。
- **v3**：Windows amd64/arm64 需 WebView2 runtime；macOS/Linux 项在抓取的兼容表中被截断，细节未核实；**v3.0.0 兼容性契约只覆盖桌面应用**（"The v3.0.0 compatibility contract covers desktop applications"，https://v3.wails.io/status/）。v3 为"ground-up rework"：显式的 Application/Window/Service/Event 对象模型（https://github.com/wailsapp/wails/releases/tag/v3.0.0）。
- 体积/内存官方数字：未核实（两代文档本次均未抓到）。

### 2.3 Fyne v2

- **GPU 自绘的 Go UI 工具包**（Material 风格，非系统原生控件），v2.8.0 新增一批硬件加速 canvas 对象（ArbitraryPolygon、BezierCurve、Blur、Ellipse、Shader 等）与硬件加速阴影（https://github.com/fyne-io/fyne/releases/tag/v2.8.0）。
- **cgo 必需**：官方文档 "when using native graphics calls the use of CGo in Fyne makes this a little harder"，跨平台编译需为各目标准备 C 编译器（darwin 用 osxcross、windows 用 mingw64、linux 用 gcc/musl），或用 Docker 方案 `fyne-cross`（https://docs.fyne.io/started/cross-compiling/）。
- 移动端：`fyne package -os android` / `-os ios` 官方文档化，产 .apk/.app；iOS 编译仅限 darwin 主机（https://docs.fyne.io/started/mobile/ 、https://github.com/fyne-io/fyne-cross/）。
- 体积/内存官方数字：未核实。

### 2.4 Gio / webview_go

- **Gio**：immediate mode，直接对接平台窗口/输入/GPU（OpenGL ES / Direct3D 11 矢量渲染器，正向 piet-gpu 计算着色器渲染迁移）；**Windows 后端不用 cgo**（"no special compiler is needed, as we don't use CGo for Windows support"），跨平台编译建议自 Linux（https://gioui.org/ 、https://gioui.org/doc/install）。移动端经 `gogio` 工具（https://gioui.org/doc/install）。
- **webview/webview_go**：cgo 桥接 C 库；Linux=gtk+-3.0 + webkit2gtk-4.0，macOS=WebKit.framework，Windows=Edge(WebView2)（https://pkg.go.dev/github.com/webview/webview_go 的 `Window()` 文档；桥接细节见 secondary：https://deepwiki.com/webview/webview_go/2.3-cgo-bridge）。

---

## 3. 与 Todo 应用直接相关的 UI 能力

### 3.1 mygo（文档一手来源，能力齐全度最高）

| 能力 | 状态 | 证据 |
|---|---|---|
| (a) IME 中文输入 | **框架级支持**："TextInput and TextArea connect to the system's input methods (IME) automatically"；自定义编辑器经 `Element.TextClient`/`TextInputClient` 接入平台 IME；测试器可模拟 IME 预编辑（`tt.Compose(s, caret)`） | https://mygo.run/docs/ui/input 、https://mygo.run/docs/ui/text-input-client 、https://mygo.run/docs/ui/testing |
| (b) 虚拟化列表 | **有**："List shows rows of a collection of any length... a list of millions of rows costs as much as one of a hundred"；List/Table/Tree/GridView 均只挂载可见行 | https://mygo.run/docs/ui/list 、https://mygo.run/docs/ui/custom-widgets |
| (c) 嵌套/树形 | **有**：`Tree` collection（虚拟化），另有 `ui.List` 行内可再组合 | https://mygo.run/docs/ui/custom-widgets 、https://mygo.run/docs/ui |
| (d) 拖拽 | **两类都有**：窗口内重排 `ListElement.Reorder`（拖动显示插入线、多选徽标、边缘自动滚动，`ui.MoveItems` 帮助移动数据）；跨元素类型化拖放 `ui.Drag(value)` / `ui.Drop[T]` / `ui.DragOver[T]`；**OS 文件拖入**：webview 模式 `onFileDrop`/`win.OnFileDrop`（拿到绝对路径），托盘也可接收文件（`Tray.SetFileDropEnabled(true)`）；原生端 transfer 模型支持 FileList/URIList | https://mygo.run/docs/ui/drag-and-drop 、https://mygo.run/docs/frontend 、https://mygo.run/docs/menus 、https://mygo.run/docs/data-transfer |
| (e) 表格 | **有**：虚拟化 `Table`，表头/单元格可配右键菜单（`HeaderMenu`/`CellMenu`） | https://mygo.run/docs/ui/table 、https://mygo.run/docs/ui/custom-widgets |
| (f) 右键菜单 | **有**：`ContextMenu` 可挂任意元素；系统菜单或窗口内自绘两种风格 | https://mygo.run/docs/ui/context-menu |
| (g) 系统托盘 | **有**：`mygo.NewTray`（图标/菜单/tooltip，Windows 10/11 弹出行为分别适配；Linux 走 StatusNotifierItem/D-Bus） | https://mygo.run/docs/menus |
| (h) 全局快捷键 | **有**：`mygo.GlobalShortcut.Register("CmdOrCtrl+Shift+Space", fn)`；Linux Wayland 经 XDG portal，KDE Plasma 6 / GNOME 48+ 支持 | https://mygo.run/docs/native |
| (i) 通知 | **有**：`mygo.NewNotification`（点击回调、ID/Group、图片、Interruption Level 三档；Windows 为通知区 balloon） | https://mygo.run/docs/native |
| (j) 文件对话框 | **有**：`mygo.Dialog.Open/Save/Message/Error`（过滤器、多选、目录选择、MIME 过滤） | https://mygo.run/docs/native |
| (k) 剪贴板 | **有**：`mygo.Clipboard.ReadText/WriteText/WriteHTML/WriteImage` + `transfer.Data` 富模型（多格式、惰性 provider、Concealed 标记） | https://mygo.run/docs/native 、https://mygo.run/docs/data-transfer |
| (l) 暗色模式 | **有**：`mygo.Theme.SetSource(ThemeDark/Light/System)`；ui 主题成对 `SetThemes(light, dark)` 跟随系统；web 页面走 `prefers-color-scheme` + `light-dark()` | https://mygo.run/docs/native 、https://mygo.run/docs/ui/styling 、https://mygo.run/docs/frontend |
| (m) CJK 字体 | **系统文字引擎排版**（Core Text/DirectWrite/Pango），非拉丁文字回退系统字体（中文开箱即用）；可 `ui.RegisterFont` 内嵌 TTF/OTF，`ui.FontFamilies()` 列出系统+内嵌字体 | https://mygo.run/docs/ui/text |
| (n) 无障碍 | 部分证据：`Theme.Preferences()` 读系统 ReduceMotion/ReduceTransparency/HighContrast/TextScale 且 ui 默认主题跟随；测试器 `tt.AccessAll()` 提供"what assistive technology reads"；屏幕阅读器整体支持程度：未核实 | https://mygo.run/docs/native 、https://mygo.run/docs/ui/testing |

### 3.2 Wails

| 能力 | v2 | v3 |
|---|---|---|
| (a) IME | 网页跑在系统 WebView 内，文本输入由 WebView（Windows=WebView2）文本栈处理，浏览器级 IME —— **推断**（架构推论，官方未逐字声明，未找到 Windows 中文输入相关已知问题） | 同左 |
| (b) 虚拟化列表 | 前端自选方案（React/Vue/Svelte + 虚拟滚动库）——框架本身不提供 widget | 同左 |
| (c) 嵌套列表 | 前端实现 | 同左 |
| (d) 拖拽 | **文件拖入有官方 API**：Options 里 `EnableFileDrop: true` + `runtime.OnFileDrop(ctx, func(x, y int, paths []string))`（v2.9.0 起，另有 JS 端 API 与 `wails:file-drop` 事件、`CSSDropProperty` 高亮拖放目标）；列表重排 = 前端 HTML5 DnD | v3：**file drag and drop + HTML drag and drop** 官方功能（release notes）；重排仍是前端实现 |
| (e) 表格 | 前端实现 | 同左 |
| (f) 右键菜单 | 未见窗口元素级系统右键菜单 API（前端自绘）——未核实是否有原生支持 | **有**：context menus（含从 HTML 用 WML 属性触发）（https://github.com/wailsapp/wails/releases/tag/v3.0.0） |
| (g) 托盘 | **已具备**：v2.17.6 changelog 修复了"from a system tray callback"路径的崩溃，说明 v2.17.x 含托盘；引入的确切版本未核实 | **有**：`app.SystemTray.New()`，支持 OnClick/OnRightClick/菜单、把窗口附着到托盘图标（`AttachWindow`）、明暗图标（https://v3.wails.io/features/menus/systray/ 、https://v2.wails.io/changelog/） |
| (h) 全局快捷键 | 未核实（本次未见 v2 文档证据） | **有**：application key bindings + global shortcuts（https://github.com/wailsapp/wails/releases/tag/v3.0.0） |
| (i) 通知 | **有**：`CheckNotificationAuthorization` 自 v2.12.0 加入（pkg.go.dev runtime 文档）；v2.17.0 安全项提及 Windows WinRT toast（不再回退 PowerShell）（https://pkg.go.dev/github.com/wailsapp/wails/v2/pkg/runtime 、https://github.com/wailsapp/wails/releases/tag/v2.17.0） | **有且更全**：动作按钮、文本回复、分类、附件、ThreadID 分组、InterruptionLevel、定时（Windows/Linux 定时为进程内 timer）（https://v3.wails.io/features/notifications/overview/） |
| (j) 文件对话框 | **有**：v2.17.6 修复 macOS 打开/保存对话框崩溃（存在性旁证） | **有**：`app.Dialog.OpenFile/SaveFile/Info/Question/...`（https://v3.wails.io/features/dialogs/overview/ 、https://v2.wails.io/changelog/） |
| (k) 剪贴板 | 未核实 | **有**：clipboard manager（https://github.com/wailsapp/wails/releases/tag/v3.0.0） |
| (l) 暗色模式 | 由前端 CSS（`prefers-color-scheme`）驱动；框架级 API 未核实 | 同左；v3 通知侧有"Automatically handle dark/light mode"等系统主题适配（https://v3.wails.io/features/notifications/overview/） |
| (m) CJK 字体 | WebView 渲染系统字体，中文无障碍（推断） | 同左 |
| (n) 无障碍 | WebView 自带无障碍栈（推断）；框架级增强未核实 | 未核实 |

### 3.3 Fyne v2

| 能力 | 状态 | 证据 |
|---|---|---|
| (a) IME 中文输入 | **高风险区**。官方 PR #4614（草稿，已关闭）原话："fyne does not currently support IME... fundamentally caused by the fact that glfw does not support IME"；候选窗定位 bug（#6606，2026-10-15 建，2026-10-19 关，已修）；IME 输入串截断 bug（#2777，2022 年至今仍 open，2026-02 有活动）；输入法窗口跑到应用外（#618，2020 年至今 open，2026-09 有活动）。中文 IME **能用但有历史 bug 尾巴** | https://github.com/fyne-io/fyne/pull/4614 、https://github.com/fyne-io/fyne/issues/6606 、https://github.com/fyne-io/fyne/issues/2777 、https://github.com/fyne-io/fyne/issues/618 |
| (b) 虚拟化列表 | **有**：`widget.List`（模板缓存/复用，1.4 起；`SetItemHeight`、`ScrollTo*` 系列），文档明确为高性能设计 | https://docs.fyne.io/collection/list/ 、https://docs.fyne.io/api/v2/widget/list/ |
| (c) 嵌套/树形 | **有**：`widget.Tree`（ChildUIDs/IsBranch/节点模板，虚拟化） | https://docs.fyne.io/collection/tree/ |
| (d) 拖拽 | **弱**：窗口级文件拖放 `Window.SetOnDropped`（v2.4.0，https://github.com/fyne-io/fyne/pull/3954）；**widget 级 DnD 自 2019 年 issue #142 至今未实现**（带 $500 bounty，2026-04 仍在更新，RFC PR #5863 挂起）；`Draggable` 接口只解决"在 UI 里拖动元素"，重排需自行拼装（StackOverflow 官方成员回答） | https://github.com/fyne-io/fyne/issues/142 、https://github.com/fyne-io/fyne/issues/5368 、https://stackoverflow.com/questions/77050936/does-fyne-support-file-drag-upload |
| (e) 表格 | **有**：`widget.Table`（虚拟化、sticky 行列、表头） | https://docs.fyne.io/collection/table/ |
| (f) 右键菜单 | 未核实（本次未抓到 per-element context menu 文档） | — |
| (g) 系统托盘 | **有**：desktop.App 的 `SetSystemTrayMenu`（包装 fyne-io/systray，后者要求 cgo） | https://github.com/fyne-io/systray |
| (h) 全局快捷键 | 未核实 | — |
| (i) 通知 | v2.8.0 加入 "Scheduled Notifications"（存在性证实）；本地通知 API 细节未核实 | https://github.com/fyne-io/fyne/releases/tag/v2.8.0 |
| (j) 文件对话框 | **有**：dialog 包（docs 示例含 `dialog.ShowInformation`；社区示例 `dialog.NewFileOpen`） | https://docs.fyne.io/extend/custom-theme/ （示例代码） |
| (k) 剪贴板 | 未核实 | — |
| (l) 暗色模式 | **有**：`theme.DarkTheme()/LightTheme()`、`ThemeVariant`、`app.Settings().SetTheme()` | https://docs.fyne.io/extend/custom-theme/ |
| (m) CJK 字体 | **默认字体无 CJK 字形**（显示豆腐块），需 `fyne bundle` 打包字体进自定义 Theme，或 `FYNE_FONT`/`FYNE_FONT_MONOSPACE` 环境变量（后者对分发不利） | https://docs.fyne.io/extend/custom-theme/ + secondary：https://bytecamp.cc/blog/fix-fyne-chinese-encoding-problem/ 、https://biuaxia.xlog.app/fyne-zhi-chi-zhong-wen-zi-ti-yong-jiu-jie-jue-fang-an-md?locale=en 、https://tonghe.xyz/2022/q4/fyne/ |
| (n) 无障碍 | v2.8.0 = "Accessibility first-steps" + Linux Wayland 无障碍测试 → 起步阶段 | https://github.com/fyne-io/fyne/releases/tag/v2.8.0 、https://github.com/fyne-io/fyne/wiki/Releases |

### 3.4 Gio / webview_go（简）

- **Gio**：提供基础 widget 集合与 immediate-mode 事件模型；表格/树/托盘/通知/对话框等**应用级能力大多需第三方库或自建**（官网仅列出核心库与平台依赖）；中文输入依赖其 `key.EditEvent` 文本编辑事件链，实际 IME 成熟度未核实（https://gioui.org/ 、https://gist.github.com/egonelbre/f458f857d95d8330cbc1fb05d638ef5c 架构说明，作者 egonelbre，secondary）。
- **webview/webview_go**：只有窗口 + webview + JS 绑定（Bind/Eval/Navigate），无托盘/通知/对话框/快捷键/暗色模式等任何桌面 API；适合作为自研底座而非应用框架（https://pkg.go.dev/github.com/webview/webview_go）。

---

## 4. 数据与存储集成（SQLite）

- **modernc.org/sqlite（纯 Go，无 cgo）**："a CGo-free port of the C SQLite3 library"，driver 名 `"sqlite"`；BSD-3-Clause。官方性能注记（2026-09 在 linux/amd64、Go 1.27、libc v1.75.7 下测）：CPU 密集查询比 C 编译慢 **1.3x–2.0x**（ORDER BY 2.0x、GROUP BY 1.9x、索引相关子查询 1.3x），I/O 密集差距可忽略；注意 `modernc.org/libc` 版本必须与 go.mod 精确对齐（"Fragile modernc.org/libc dependency"）；连接池需 `SetMaxOpenConns` 上限（https://pkg.go.dev/modernc.org/sqlite 、https://github.com/modernc-org/sqlite/blob/master/README.md 、https://github.com/modernc-org/sqlite/blob/master/doc.go）。
- **mattn/go-sqlite3（cgo）**："This package requires the `CGO_ENABLED=1` environment variable ... and the presence of the `gcc` compiler"；`CGO_ENABLED=0` 编译产物在首次调用即报 stub 错误；driver 名 `"sqlite3"`；最新稳定线 v1.14（https://github.com/mattn/go-sqlite3 ；行为对照见 secondary：https://sqldocs.org/golang-sqlite/）。
- **对本项目的含义**：
  - mygo 桌面端无 cgo → 只能/最好配 `modernc.org/sqlite`（driver 名 `"sqlite"`，PRAGMA 用 `_pragma=` 语法）；单机 todo 应用的写入量级下 1.3–2.0x 的 CPU 开销无关紧要（研究者推断）。
  - Wails v2/v3：Windows 构建若可无 cgo 则同样建议 modernc；若目标含 macOS/Linux 原生构建则两驱动皆可。
  - Fyne：反正已经 cgo（CGO_ENABLED=1），用 mattn/go-sqlite3 或 modernc 均可；mattn 与工具链绑定更自然（推断）。
- **mygo 应用能否用 cgo？** 桌面端框架本身 no cgo，但 Go 项目仍可自行引入 cgo 依赖（Go 层面不禁止）；只是会失去交叉编译优势。框架是否强制 `CGO_ENABLED=0`：未核实。

---

## 5. 开发体验

### mygo
- 脚手架：`mygo init` 创建原生 UI 或 web 前端项目，同一 app 可混用两种窗口（https://mygo.run/docs/getting-started）。
- dev 循环：`mygo dev`（手机文档明言"runs the app ... as you change it"，即随改随跑；桌面 dev 细节未逐字核实）；web 前端工具链由 Bun 驱动（https://mygo.run/docs/mobile 、https://mygo.run/docs/getting-started）。
- 调试：webview 模式可用 WebView2 DevTools（`Page.setInterceptFileChooserDialog` 等）；原生 UI 侧存在 inspector（测试文档提及 `mygo_noinspector` 构建标签会关闭 "the reports"，反证有运行时检查器）（https://mygo.run/docs/windows 、https://mygo.run/docs/ui/testing）。
- **无窗口测试**："`ui.NewTester` runs a view **without a window**, as fast as a unit test"，可点击/输入/滚动/右键、模拟 IME 预编辑（`tt.Compose`）、模拟文件拖放（`tt.DropFiles`）、虚拟时钟与帧统计（`tt.Stats()` 的 Made/Painted/Reused 等工作量断言）、`tt.Untracked()` 抓漏订阅；官方示例 `examples/counter-native/main_test.go`（https://mygo.run/docs/ui/testing 、https://mygo.run/docs/ui 、https://github.com/egoist/mygo/blob/283b26f64560852438ce6a04bac6f8776f9aa04f/examples/counter-native/main_test.go）。
- 打包/分发：`mygo build` 产出各平台产物，官网宣称内置 **installers 与 signed auto-updates**；`mygo publish` 直传应用商店（iOS/Android）（https://mygo.run/ 、https://mygo.run/docs/mobile/building）。Windows 安装包/签名细节未逐字核实。

### Wails
- v2：`wails dev` 热重载（changelog 多处修复 hot reload 相关问题，存在性证实）；v2.17.0 对 dev 服务器 IPC WebSocket 做了安全加固；前端测试随所选前端栈自备（框架未提供 UI 测试器——未核实到相反证据）（https://github.com/wailsapp/wails/releases/tag/v2.17.0 、https://github.com/wailsapp/wails/releases/tag/v2.10.2）。
- v3：`wails3 init -n myapp -t vanilla` + `wails3 dev`，官网宣称 "hot reload and type-safe Go-to-JS bindings"（https://v3.wails.io/）。
- 打包/自动更新/签名：v2/v3 细节本次未逐字核实（v2 有 NSIS 等打包传统，但本次未抓到一手页面 → 未核实）。

### Fyne
- 工具链：`fyne` CLI（bundle/package/）、`fyne-cross`（Docker 交叉编译矩阵：darwin/linux/windows/android/ios/freebsd）；`fyne package -os android|ios` 移动打包（https://github.com/fyne-io/fyne-cross/ 、https://docs.fyne.io/started/mobile/）。
- `fyne test` 命令：未核实（本次未抓到该命令的文档页）。
- 打包/签名/自动更新：未逐字核实；`fyne package` 产 macOS .app/.pkg 等，发行模式打包需在对应平台主机上进行（fyne-cross 说明：macOS release 打包仅 darwin 主机、Windows release 仅 windows 主机）（https://github.com/fyne-io/fyne-cross/）。

### Gio / webview_go
- Gio：`go tool` 直接构建桌面；移动与部分桌面功能用 `gogio`；无应用级 dev 工具链（热重载/打包器需自建或社区方案，未核实）（https://gioui.org/doc/install）。
- webview_go：无工具链，`go build` 即可，Windows 需 `-ldflags="-H windowsgui"`；`Eval()/Dispatch()` 必须在 `Run()` 之后调用（https://github.com/webview/webview_go）。

---

## 6. 生态

### mygo
- **lobehub/lobe-mygo**：Lobe UI 设计语言的 MyGo 原生实现，70+ 组件（Input/Select/DatePicker/Upload/Modal/Toast/ContextMenu/SortableList/Markdown 等），内建 light/dark token 与 **简体中文文案（l10n）**，Lucide 图标全量；MIT；仓库创建 2026-11-08；搜索快照 279 stars / 2 open issues（另一快照 340 stars，时点不同）；"No release yet"（awesome-mygo 评分页，2026-12-25）（https://github.com/lobehub/lobe-mygo 、https://awesomemygo.dev/ui?lang=en）。
- **oneo-dev/onevra**：原生桌面组件库（themed controls、window shells、Lucide icons、chat/Markdown/代码高亮/图表/命令面板 + 打包器），MIT，创建 2026-10-06，≈359 stars，要求 Go 1.27.3+（https://github.com/oneo-dev/onevra）。
- **awesome-mygo**（awesomemygo.dev，仓库 yldm-tech/awesome-mygo，192 stars）：showcase/插件/组件/状态管理/模板/AI 工具聚合，五语种；其"UI components"页按评分列出 Onevra、MyGo UI、Lobe MyGo 等（https://github.com/yldm-tech/awesome-mygo 、https://awesomemygo.dev/ui?lang=en）。
- 官方文档质量：mygo.run/docs 覆盖面在本轮调研中是四个框架里最细的（每能力一个页面、跨平台行为逐条说明）（https://mygo.run/docs）。

### Wails
- 模板生态面向 React/Vue/Svelte（v2 changelog 中出现社区模板如 wails-htmx-tailwind-daisyui；v3 quickstart 用 `-t vanilla`）（https://github.com/wailsapp/wails/releases/tag/v2.10.2 、https://v3.wails.io/）。
- v3 有结构化文档站（dialogs/notifications/systray 等专页）与 `llms.txt`（面向 AI 工具的索引）（https://v3.wails.io/llms.txt）。
- 指标：v2 是 2020 年代初起步的成熟项目（讨论 #5139 显示社区 FAQ 生态）；具体 stars 未核实。

### Fyne
- 官方扩展组织 fyne-io 下有 systray、fyne-cross、xwidget 等；v2.8.0 单版本即 39 位贡献者，社区规模大（≈28K stars）；docs.fyne.io 结构完整（collection/widget/extend/started 各章）（https://github.com/fyne-io/systray 、https://github.com/fyne-io/fyne-cross/ 、http://fyne.io/blog/2026/07/13/fyne-v2.8-released/）。

### Gio / webview_go
- Gio 有 gioui.org 官网、教材与邮件列表文化；webview_go 基本无生态（绑定库本身）（https://gioui.org/ 、https://github.com/webview/webview_go）。

---

## 7. 风险

### mygo
1. **年轻 + 1.0 未定稿**：仓库仅 ~3 个月（2026-09-26 创建），v1.0 处于 beta（beta.18）；0.11 → 1.0 是重写级变更，beta 期内持续修 1.0 回归（beta.10 自述 "A stability release: ... more 1.0 regressions fixed in native UI"）（https://github.com/egoist/mygo 、https://mygo.run/blog/introducing-mygo-1-0-beta 、https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.10）。
2. **API churn**：本次未能直接扫描 CHANGELOG.md 全文与全部 release notes 中的 "breaking" 字样（未核实）；但从 0.11 行为回退说明与重写事实可断定存在破坏性变更（推断）。
3. **单主开发者**：个人仓库、由 egoist 签名发版；虽有外部 PR 作者（binyouo 等），bus factor 仍低（推断）。README sponsor 声明未核实。
4. **最热 open issue 未能取样**：200 个 open issues 的内容分布（是否集中在 Windows/IME/特定平台）本次未抓取（GitHub issues 搜索不可用）→ 未核实。
5. Linux 原生 UI 渲染栈刚经历 OpenGL→(GTK4+Vulkan) 迁移（2026-12-04），Linux 端稳定性需观察（推断，基于 https://mygo.run/blog/introducing-mygo-1-0-beta）。

### Wails
1. **v3 刚转正两个月**（2026-10-26 → 今天），fortnightly 发版节奏意味着 API 仍在微调；此前多年 alpha 的历史使其社区经验分散在 alpha 版本差异上（https://github.com/wailsapp/wails/releases/tag/v3.0.0 、https://github.com/wailsapp/wails/discussions/5139）。
2. **v2/v3 双线维护**的心智负担：v2 仍在修 bug（2026-12-28 发 v2.17.6），但 v2 文档页已出现 "no longer actively maintained" 的版本横幅（v2.15.0 页面），新项目选 v2 有长尾风险（https://v2.wails.io/docs/v2.15.0/reference/runtime/draganddrop/）。
3. webview 模式的固有代价：内存更高（参照 mygo 官方对比数字：webview ~62MB vs native ~44MB，属跨框架引用、非 Wails 官方数字）、UI 质感取决于前端水平（推断）。
4. v3 移动端未进兼容性契约（https://v3.wails.io/status/）。

### Fyne
1. **IME 长期短板**：glfw 基础导致 IME 支持靠补丁式修复；截至 2026-12 仍有输入截断（#2777）与输入窗错位（#618）open issue；对一个"中文输入为硬需求"的应用是首要风险（https://github.com/fyne-io/fyne/pull/4614 、https://github.com/fyne-io/fyne/issues/2777 、https://github.com/fyne-io/fyne/issues/618）。
2. **CJK 字体必须自带**：默认字体无中文字形，`FYNE_FONT` 环境变量方案对分发的健壮性差（https://docs.fyne.io/extend/custom-theme/ + secondary 社区文章）。
3. **拖拽能力缺口**：widget 级 DnD（含拖拽重排）自 2019 年 open（#142，带 bounty 未完成），文件拖放只有窗口级 `SetOnDropped` —— 对"拖文件进任务/拖拽重排列表"的需求意味着大量自研（https://github.com/fyne-io/fyne/issues/142 、https://stackoverflow.com/questions/77050936/does-fyne-support-file-drag-upload）。
4. **cgo 构建摩擦**：跨平台编译需各目标 C 工具链或 Docker（fyne-cross）；在 Windows+WSL 环境下构建 Windows 目标反而可能更绕（需要在 Windows 侧或容器内编）（https://docs.fyne.io/started/cross-compiling/）。
5. 非 Material/原生外观：自绘 Material 风格，与系统控件观感不一致（官网自述 "inspired by Material Design"，https://github.com/fyne-io/fyne/pull/3959 页面仓库描述）。

### Gio / webview_go
- Gio：immediate mode 学习曲线 + 应用级组件（表格/托盘/通知/安装器）生态稀薄 → 对单人 todo 应用是负资产（推断，基于 https://gioui.org/ 能力面）。
- webview_go：功能面过窄，所有桌面 API 缺位，等于自研框架（https://pkg.go.dev/github.com/webview/webview_go）。

---

## A. 对比表

说明：✅=官方文档/发布说明证实；⚠️=部分可用或有已知缺陷；❌=无此能力；? =未核实。括号内为一手来源的简写（完整 URL 见正文与来源列表）。

| 维度 | mygo | Wails v2 | Wails v3 | Fyne v2 | Gio | webview_go |
|---|---|---|---|---|---|---|
| 架构 | GPU 自绘原生 UI + OS webview 双模式 (docs/ui) | OS webview（WebView2/WKWebView/WebKitGTK） | OS webview，对象模型重写 (v3 release) | Go 自绘 Material 风格 toolkit | immediate mode 自绘 | OS webview 极简封装 |
| 创建/年龄 | 2026-09-26（~3 个月） (repo) | ? （老项目，v2 成熟） | 2026-10-26 转正 (release) | 老牌组织项目 | 老牌社区项目 | 老牌小型库 |
| 最新版本 | v1.0.0-beta.18（2026-12-28） (releases) | v2.17.6（2026-12-28） (changelog) | v3.0.0（2026-10-26） (release) | v2.8.0（2026-07-11） (release) | ? | ? |
| License | MIT (repo) | ? | ? | ? | ? | ? |
| cgo（桌面） | 不需要 (mygo.run) | Windows 可免（推断，changelog）；macOS/Linux 需 | ? | **需要**（docs cross-compiling） | Windows 不需要（doc/install） | 需要 |
| 官方体积/内存 | ~7MB / 44MB(native) / 62MB(webview)，自述 (mygo.run) | ? | ? | ? | ? | ? |
| 中文 IME | ✅ 框架级，系统 IME 直连 (docs/ui/input) | ⚠️ WebView 文本栈（推断） | ⚠️ 同 v2（推断） | ⚠️ 历史缺陷多：#6606 已修、#2777/#618 open | ? | ⚠️（同 webview，推断） |
| 虚拟化列表 | ✅ List/Table/Tree/GridView (docs/ui/list) | 前端自选 | 前端自选 | ✅ widget.List/Table/Tree (docs collection) | 自建 | 前端自选 |
| 树形/嵌套 | ✅ Tree (custom-widgets) | 前端 | 前端 | ✅ widget.Tree | 自建 | ❌ |
| 拖拽重排 | ✅ ListElement.Reorder (drag-and-drop) | 前端 HTML5 DnD | 前端 HTML5 DnD | ❌ 需自拼（#142 open） | 自建 | ❌ |
| OS 文件拖入 | ✅ win.OnFileDrop / 托盘亦可 (frontend, menus) | ✅ OnFileDrop（v2.9+，需 EnableFileDrop） | ✅ file drop（release） | ⚠️ 仅窗口级 SetOnDropped（v2.4+） | ? | ❌ |
| 表格 | ✅ Table + 菜单 (docs/ui/table) | 前端 | 前端 | ✅ widget.Table | 自建 | ❌ |
| 右键菜单 | ✅ ContextMenu（系统/自绘） (context-menu) | 前端自绘 | ✅ 原生 + WML (release) | ? | 自建 | ❌ |
| 系统托盘 | ✅ NewTray (menus) | ✅（v2.17.x 有托盘；引入版本 ?） | ✅ SystemTray + AttachWindow (systray docs) | ✅ SetSystemTrayMenu（经 systray，cgo） | ❌ 自建 | ❌ |
| 全局快捷键 | ✅ GlobalShortcut (native) | ? | ✅ (release) | ? | 自建 | ❌ |
| 通知 | ✅ NewNotification（3 档 level） (native) | ✅（v2.12+ 有通知） | ✅ 最全（动作/回复/定时） (notifications docs) | ⚠️ v2.8 Scheduled Notifications | ❌ 自建 | ❌ |
| 文件对话框 | ✅ Dialog.Open/Save/Message (native) | ✅ (changelog 旁证) | ✅ app.Dialog.* (dialogs docs) | ✅ dialog 包 | ❌ 自建 | ❌ |
| 剪贴板 | ✅ 富模型 transfer (data-transfer) | ? | ✅ (release) | ? | 有基础支持? | ❌ |
| 暗色模式 | ✅ 主题对 + prefers-color-scheme (styling/frontend) | 前端 CSS | 前端 CSS | ✅ DarkTheme/Variant | 自建 | CSS |
| CJK 默认字体 | ✅ 系统文字引擎回退 (docs/ui/text) | ✅（WebView 渲染系统字体，推断） | ✅（同左，推断） | ❌ 需自带字体 | ? | ✅（推断） |
| 无障碍 | ⚠️ 偏好跟随 + AccessAll；屏幕阅读器 ? | WebView 栈（推断） | ? | ⚠️ v2.8 first-steps | ? | WebView 栈 |
| 移动端 | ✅ 签名 ipa/apk/aab + 商店直传 (mobile/building) | ❌（未在契约内） | ❌（契约仅桌面） (status) | ✅ fyne package/cross | ✅ gogio | ❌ |
| 无窗口 UI 测试 | ✅ ui.NewTester（含 IME/拖放模拟、帧预算） (testing) | 前端测试栈 | 前端测试栈 | `fyne test` ? | 自建 | ❌ |
| 打包/自动更新 | ✅ installers + signed auto-updates（自述，mygo.run） | ? | ? | ⚠️ fyne-cross 打包；自动更新 ? | ❌ 自建 | ❌ |
| UI 组件生态 | lobe-mygo(70+) / onevra / awesome-mygo | 前端全家桶 | 前端全家桶 + v3 文档站 | fyne-io 官方扩展 | 少量第三方 | 无 |
| 主要风险 | 太年轻、1.0 beta、单主dev | v2 长尾、webview 内存 | 刚 stable 2 个月 | IME/字体/拖拽三缺口、cgo | 学习曲线+生态薄 | 功能面太窄 |

---

## 未能核实清单

1. **mygo**：CHANGELOG.md 全文与各 release notes 中 "breaking" 字样的系统扫描；closed issue 数；贡献者总数；近 30 天精确 commit 数；README 中的 sponsor/赞助声明；正式的 API 版本政策；macOS/Windows 最低系统版本；官方性能数字的独立复核；200 个 open issues 的主题分布（最热 issue 取样）；桌面端是否强制 `CGO_ENABLED=0`。
2. **Wails**：仓库 stars/open issues/创建日期/license；v2 托盘与剪贴板 API 的文档页（托盘存在性仅有 changelog 旁证）；v2 全局快捷键是否存在；v3 macOS/Linux 兼容表细节（抓取被截断）；v2/v3 打包、签名、自动更新的官方文档；v3 的 cgo 要求。
3. **Fyne**：open/closed issue 计数；近 90 天是否有补丁版本；license；`fyne test` 命令文档；全局快捷键支持；per-element 右键菜单；剪贴板 API；无障碍的实际可用程度（仅知 "first-steps"）。
4. **Gio / webview_go**：两者仓库健康度（stars/issues/发版/license）均未核实；Gio 的 IME/中文输入成熟度、剪贴板细节未核实。
5. **横向**：除 mygo 与 modernc.org/sqlite 的**官方自述**数字外，没有找到任何独立第三方对这些框架的性能/内存 benchmark（found none，非"未找到相关讨论"的绝对判断）。
6. **任务书中待复核项的出入**：任务称 mygo 需要 "Go 1.27.3+"，官方 getting-started 页写 "Go 1.27 or later"（1.27.3+ 出现在 onevra 的要求中）；任务称 "mygo README 注明 sponsored"，本次未能读到 README 原文，均按未核实处理。

---

## B. 对本项目的启示

> 以下小节中，凡标注（事实）的均有一手来源；标注（意见/推断）的是研究者判断。

### B.1 需求 → 能力映射（事实）

本项目硬需求：中文 IME、列表/嵌套列表/表格 + 拖拽重排、文件附件（对话框 + Explorer/Finder 拖入 + 图片预览）、托盘 + 全局快捷键快速捕获、通知、SQLite、暗色模式、未来可能的移动端；开发环境 Windows + WSL，Windows 为主目标。

| 需求 | mygo | Wails v2/v3 | Fyne |
|---|---|---|---|
| 中文 IME（硬） | 框架级直连系统 IME（事实） | WebView 文本栈（推断，风险低） | 历史缺陷集中区（事实） |
| 拖拽重排 | `ListElement.Reorder` 内置（事实） | 前端 HTML5 DnD 自建（事实：框架不管） | 缺口，自拼（事实） |
| 文件拖入 | 窗口 + 托盘两级（事实） | v2 OnFileDrop / v3 file drop（事实） | 仅窗口级（事实） |
| 托盘+全局热键+通知 | 三者官方 API 齐备（事实） | v2 托盘?热键?；v3 齐备（事实/半事实） | 托盘✅ 热键? 通知部分 |
| SQLite | 配 modernc.org/sqlite，纯 Go（事实） | 同左或 mattn | 皆可（反正 cgo） |
| 移动端 | 已文档化（事实） | 未进契约（事实） | 文档化（事实） |
| WSL→Windows 交叉编译 | no cgo → 从 WSL 直接 `GOOS=windows` 构建可行性高（推断，基于 no-cgo 宣称与 lobe-mygo "cross-compiled from any machine"） | Windows 目标历史可行（changelog 旁证） | 需 mingw/Docker，摩擦大（事实） |

### B.2 推荐（意见）

**首选：mygo 原生 UI 模式**，理由（意见，基于上述事实）：
1. 它是唯一把"列表拖拽重排 + 虚拟化 + 托盘 + 全局热键 + 通知 + 文件拖入"做成**框架内置**的候选，而这几项恰好是本应用的核心交互；
2. 中文 IME 与 CJK 字体是框架级承诺（系统文字引擎），风险从"应用层修补"降到"框架层验证"；
3. 无 cgo 使"WSL 开发 → Windows 产物"的路径最短，也顺便锁定 `modernc.org/sqlite`；
4. `ui.NewTester` 让任务列表这种状态密集 UI 可以写真正的单元测试（含拖放/IME 模拟）。

**接受其代价**：3 个月大、1.0 beta、单主开发者 → 必须锁定版本（`go get ...@v1.0.0-beta.x`——注意 GitHub 把这些 beta 标为 prerelease=false，`@latest` 会直接解析到 beta，见 evidence-audit.md #1），跟进 release notes，UI 层与业务层（SQLite 模型、同步逻辑）严格解耦，为未来迁移留后路。

**次选**：
- 若你更看重 HTML/CSS 的自由度、或想复用 Web 组件生态：**Wails v3**（功能面最全、刚转正）优于 v2（稳定但长尾老化，且托盘/快捷键等关键能力文档本次未能完全确认）。webview 内存与包体是已知代价。
- **不推荐 Fyne 作为首选**：IME（#2777/#618 open）+ 必须自带中文字体 + 拖拽重排完全自建 + cgo 构建摩擦，四项叠加对单人项目太贵。若未来只做"纯展示型"第二客户端可再考虑。
- **Gio / webview_go**：分别过重/过简，不单独采用；webview_go 可作为理解 webview 机制的教学参考。

**mygo 内部的模式选择**（意见）：主窗口用**原生 UI**（启动快、内存低、测试可无窗口跑）；若某天需要复杂富文本编辑/网页内嵌，再用 mygo 的 webview 窗口混合——框架明确支持一 app 混两种窗口（事实，https://mygo.run/docs/ui）。

### B.3 提交前应做的原型（6 项）

1. **IME 实测（最高优先级）**：mygo 原生 `ui.TextInput`/`ui.TextArea` 在 Windows 10/11 + 中文输入法（微软拼音/搜狗）下的候选窗定位、预编辑、撤销；同一测试跑一遍 Wails v2/v3 WebView2 作为对照组。
2. **拖拽重排 + 嵌套**：1,000+ 任务的 `ui.List` + `ListElement.Reorder`（多选拖动、自动滚动），以及"分组(嵌套列表)间移动任务"的 `ui.Drag/Drop[T]` 语义验证。
3. **OS 文件拖入 + 图片预览**：从 Explorer 拖 PNG/JPG 到任务行 → `win.OnFileDrop` 拿路径 → 缩略图显示；顺带验证 `mygo.Dialog.Open` 多选附件流。
4. **虚拟化压力**：10,000 任务（含 table 视图）滚动流畅度与内存（对比官方 44MB 自述数字）；用 `tt.Stats()` 在测试中断言单次更新只重绘受影响行。
5. **托盘 + 全局热键 + 通知的 Windows 组合**：全局热键唤起置顶快速捕获小窗（Frameless/AlwaysOnTop 思路）、Esc 隐藏、通知点击回主窗；在 Windows 10 与 11 各测一遍托盘菜单弹出行为。
6. **打包链路**：在 WSL 交叉编译 Windows 产物（验证 no-cgo 路线）→ `mygo build` 安装包 + 自动更新签名流程；同口径试一遍 `wails3 build`，评估两边产物的安装/更新体验。

---

## Sources

### Kept（一手/高价值）
- MyGo 官网与文档：https://mygo.run/ 、https://mygo.run/docs 、/docs/getting-started 、/docs/app 、/docs/native 、/docs/menus 、/docs/frontend 、/docs/windows 、/docs/data-transfer 、/docs/ui（及 ui/list、ui/table、ui/tree 相关、ui/input、ui/text-input、ui/text-input-client、ui/rich-text-editor、ui/custom-widgets、ui/context-menu、ui/drag-and-drop、ui/styling、ui/text、ui/testing、ui/browsers）、/docs/mobile、/docs/mobile/building — 能力与平台行为的一手来源
- MyGo 1.0 beta 博客：https://mygo.run/blog/introducing-mygo-1-0-beta（中文版 https://mygo.run/zh/blog/introducing-mygo-1-0-beta）
- egoist/mygo 仓库与 releases：https://github.com/egoist/mygo 、https://github.com/egoist/mygo/releases 、/releases/tag/v1.0.0-beta.1 、/v1.0.0-beta.9 、/v1.0.0-beta.10
- mygo 测试示例：https://github.com/egoist/mygo/blob/283b26f64560852438ce6a04bac6f8776f9aa04f/examples/counter-native/main_test.go ；pkg.go.dev/github.com/egoist/mygo/ui
- Wails v2 changelog：https://v2.wails.io/changelog/ ；releases：/tag/v2.10.2 、/tag/v2.17.0（github.com/wailsapp/wails）
- Wails v2 拖放文档：https://v2.wails.io/docs/reference/runtime/draganddrop/ ；runtime pkg.go.dev（OnFileDrop v2.9.0、CheckNotificationAuthorization v2.12.0）；draganddrop.go 源码（v2.17.5 分支）
- Wails v3：https://github.com/wailsapp/wails/releases/tag/v3.0.0 ；https://v3.wails.io/ 、/status/ 、/features/menus/systray/ 、/features/notifications/overview/ 、/features/dialogs/overview/ 、/llms.txt ；https://wails.io/whats-new ；FAQ discussion #5139 ；PR #5272
- Fyne：https://github.com/fyne-io/fyne/releases/tag/v2.8.0 ；http://fyne.io/blog/2026/07/13/fyne-v2.8-released/ ；https://docs.fyne.io/collection/list/ 、/collection/table/ 、/collection/tree/ 、/api/v2/widget/list/ 、/api/v2/widget/table/ 、/explore/widgets/ 、/extend/custom-theme/ 、/started/cross-compiling/ 、/started/mobile/ ；wiki/Releases
- Fyne 拖拽与 IME issues：/issues/142 、/issues/5368 、/issues/5153 、/issues/896 、/pull/3954 、/pull/4614 、/issues/6606 、/issues/2777 、/issues/618 、/issues/5818 、/issues/4025
- fyne-io/systray：https://github.com/fyne-io/systray ；fyne-cross：https://github.com/fyne-io/fyne-cross/
- SQLite：https://pkg.go.dev/modernc.org/sqlite ；https://github.com/modernc-org/sqlite/blob/master/README.md 与 doc.go ；https://github.com/mattn/go-sqlite3
- Gio：https://gioui.org/ ；https://gioui.org/doc/install ；架构说明 gist（egonelbre，secondary）
- webview：https://github.com/webview/webview_go ；https://pkg.go.dev/github.com/webview/webview_go ；DeepWiki CGo 桥接（secondary）
- mygo 生态：https://github.com/lobehub/lobe-mygo ；https://oneo-dev.github.io/onevra/ 与 https://github.com/oneo-dev/onevra ；https://github.com/yldm-tech/awesome-mygo ；https://awesomemygo.dev/ui

### Rejected / 降权（secondary 或弱来源）
- https://biuaxia.xlog.app/... 、https://bytecamp.cc/blog/fix-fyne-chinese-encoding-problem/ 、https://tonghe.xyz/2022/q4/fyne/ — Fyne 中文字体社区文章（2022–2023，做法仍与官方 docs 一致，仅作字体方案佐证）
- https://stackoverflow.com/questions/77050936/... — SO 问答，但回答者为 Fyne 官方成员（andy.xyz），故仅该条按"官方成员表述"引用
- https://sqldocs.org/golang-sqlite/ 、https://datastation.multiprocess.io/blog/2022-05-12-... — SQLite 驱动对比（secondary；后者为 2022 年旧 benchmark，已被 modernc 官方 2026 数字取代，仅留作历史参照）
- https://deepwiki.com/webview/webview_go/... — AI 生成的仓库解读（secondary）
- https://newreleases.io/... — Wails 发布镜像站（用 GitHub 原始 release 替代）
