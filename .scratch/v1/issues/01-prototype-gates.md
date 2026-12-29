# 01: 原型关：mygo IME / 1000 行拖拽重排 / 文件拖入（Windows）

**What to build:** 一个一次性的 mygo 原生 UI 原型，用来在全面开工前验证 ADR-0001 的两道门槛（外加一道顺手验证），并把结论记录下来作为后续实施的一手依据。原型放在 `prototype/mygo-gates` 分支，不进主线。原型包含：一个文本框和一个多行文本域；一个 1000 行的虚拟化列表，支持拖拽重排；一个能接收 Explorer 文件拖入的区域。同时在仓库里建立 Go 工具链与模块：用 mise 固定 Go 1.27.5，`go.mod` 模块名 `todo`，显式锁定 mygo 版本号。

**Blocked by:** None (can start immediately)

**Status:** ready-for-human

- [x] 从 WSL 交叉编译出 Windows 可执行文件并在 Windows 10 或 11 上运行
- [x] 微软拼音在文本框与多行文本域中：候选窗出现在光标下方、预编辑正确、撤销不丢字
- [x] 至少一个第三方中文输入法（搜狗 / 微信输入法等）通过同样三项
- [x] 1000 行列表：拖动单行与多行重排成功，拖到边缘自动滚动，拖后顺序反映在内存状态中
- [x] 从 Explorer 拖一个文件进窗口，界面显示出它的绝对路径
- [x] 托盘图标常驻；`Alt+Space` 弹出置顶无边框小窗，内含可输入的文本框，Esc 关闭（顺手验证，不作门槛）
- [x] 每项通过 / 失败都记录在本文件 `## Comments` 下；若 IME、拖拽重排、文件拖入任一失败，新写一条 ADR 切换到 Wails v3 并重新排序后续 ticket

## Comments

### 2026-12-29 · agent：原型已建好并在 Windows 11 上跑起来；需人手完成的项见下

分支 `prototype/mygo-gates`。工具链：`mise.toml` 固定 Go 1.27.5；`go.mod` 模块 `todo`，显式锁定 `github.com/egoist/mygo v1.0.0-beta.18`（并以 `tool` 依赖固定同版本 CLI）。原型代码在仓库根：`main.go`（三个关卡 + 托盘 + 快速捕获窗）、`main_test.go`（spec 的 Seam 2：`ui.NewTester` 无窗口测试）、`mygo.json`。截图证据：`.scratch/v1/evidence/01-prototype-gates-main.png`、`01-prototype-gates-quick-capture.png`。

构建：`go tool mygo build -platform windows/amd64` 从 WSL 交叉编译，~1 s（增量）/ 8 s（全量），无 cgo，产物 `build/windows-amd64/Todo 原型关.exe`（10.7 MB；未装 NSIS，跳过安装包）。运行中的副本：`%LOCALAPPDATA%\Temp\mygo-gates\mygo-gates.exe`。

**agent 已验证（无需人手）**：

| 项 | 结论 | 证据 |
|---|---|---|
| WSL → Windows 交叉编译并运行 | ✅ 通过 | Windows 11 (10.0.26300)，进程响应正常，~108 MB 工作集；截图 `.scratch/v1/evidence/01-prototype-gates-main.png` |
| 界面渲染 | ✅ | 三个区块齐全，中文经 DirectWrite 正常渲染，列表虚拟化（UIA 树里只有可见的 9 行，共 1000 行）；UIA 树：`Edit 单行文本框`、`Edit 多行文本域`、`List 任务列表`、`Group 拖放区` |
| IME 底层管线 | ✅（框架侧） | 进程内出现 `MSCTFIME UI` / `IME` 窗口（TSF 已接入）；无窗口测试：`TextCaret()` 落在输入框内、`Compose("ni")` 后 `Type("你")` 两个输入框的 signal 都拿到 "你" |
| 拖拽重排逻辑 | ✅（headless） | `TestListReorderWritesOrder`：单条拖到另一条下方、Ctrl 多选两条拖到顶部、按住拖到列表底边 90 帧后 `Visible()` 前移且落点超出拖动开始时的可见区间（断言 index ≥ 原可见区间末端，不断言具体落点）——三项都写进 `tasks` signal；"已选 N 行" 随选中实时更新 |
| 文件拖入逻辑 | ✅（headless） | `TestFileDropShowsPath`：`DropFiles` 后 `dropped` 为 `[C:\Users\shimy\Desktop\报告.docx]` 且界面显示该路径 |
| 托盘图标 | ✅ 已注册 | `Shell_NotifyIconGetRect(appHwnd, 1)` → `hr=0x0`，rect (1610,1032)-(1642,1080)。Win11 默认把新图标收进溢出区（^ 里），需在设置里设为常显 |
| `Alt+Space` 全局热键 | ✅ 已注册 | 外部进程 `RegisterHotKey(ALT, Space)` → `ERROR_HOTKEY_ALREADY_REGISTERED (1409)`；对照 `Alt+K` 可注册 |
| 快速捕获窗 | ✅（窗口属性实测；Esc/回车仅 headless） | UIA Invoke "快速捕获窗" 按钮 → 480×76 窗口出现，`WS_EX_TOPMOST` 置顶、无边框（截图 `01-prototype-gates-quick-capture.png` 里只有自绘圆角边框，无标题栏）、不可调整大小、`Edit 快速捕获` 持有键盘焦点；`WM_CLOSE` 后隐藏而非销毁；无窗口测试：组合中回车不提交、提交后清空并隐藏、Esc 隐藏且保留草稿（保留草稿是原型选择，spec 只要求 Esc 关闭且不创建） |
| 文本绑定（真实 Windows 路径） | ✅ | UIA `ValuePattern.SetValue` 写入两个输入框后，回显行变为 "单行 5 字：你好，世界" / "多行 5 字：你好，世界" |

**需人手在 Windows 上完成（agent 无法在后台做：需要真实指针 / 键盘 / 输入法）**，运行上面那个 exe 后逐项打勾；每项做完把通过 / 失败写在本文件 `## Comments` 下面：

1. **微软拼音**：切到微软拼音，分别在 "单行文本框" 和 "多行文本域" 里打 `nihao`——候选窗是否紧贴光标正下方（不是屏幕左上角 / 乱跑）；敲空格前预编辑的 `ni hao` 是否带下划线显示在光标处；上屏 "你好" 后再打一个词上屏，按 Ctrl+Z 两次——每次撤掉一个词、不多不少、光标位置正确。多行文本域里再按一次回车换行后重复一遍。
2. **第三方输入法**：切搜狗 / 微信输入法，重复第 1 项。
3. **拖拽重排**（先看一眼下方 "已选 0 行"）：拖 "任务 3" 到 "任务 6" 下方松手，"内存顺序（前 10 项）" 应变成 `1 2 4 5 6 3 7 …`。**注意上一步松手后 "任务 3" 仍是选中的**——先普通单击 "任务 2"（清掉选中，"已选 1 行"），再按住 Ctrl 点 "任务 5"（"已选 2 行"），然后把 "任务 5" 拖到 "任务 1" 顶部，应变成 `2 5 1 4 6 3 7 …`（若不清掉 3 的选中，拖的是 2、3、5 三条，结果会是 `2 5 3 1 4 …`）。再按住一条拖到列表底边停住——列表自动滚动，松手后它落在滚动后的位置。
4. **文件拖入**：从 Explorer 拖任意文件到 "把文件从 Explorer 拖到这里"，区域高亮、松手后显示绝对路径。
5. **托盘 / 热键**：点任务栏 ^ 看到图标（tooltip "Todo 原型关"），右键有菜单；在别的应用里按 `Alt+Space`——小窗置顶弹出、光标已在输入框、能输入；Esc 关闭；回车后主窗口底部显示 "快速捕获到：…"。

**任一门槛（IME、拖拽重排、文件拖入）失败**：按 ticket 要求新写一条 ADR 切换到 Wails v3，并重新排序后续 ticket。

**本 ticket 未覆盖的 B.3 验证点**（`docs/research/go-desktop-frameworks.md` B.3，属于后续 ticket 而非本关卡）：Wails 对照组（B.3.1）、嵌套列表 `Drag/Drop[T]`（B.3.2，留 ticket 05）、缩略图与 `Dialog.Open` 多选（B.3.3，留 ticket 08）、10,000 条压力（B.3.4，留 ticket 14）、托盘/热键/通知组合全测（B.3.5，留 ticket 07/13）、安装包与自动更新签名（B.3.6，未装 NSIS，留 ticket 14）。

**顺带发现**：今天 Go proxy 的 `@latest` 解析到 `v0.11.1`（不是 beta.18），与 ADR-0001 第一条后果及调研（`docs/research/README.md`、spec "平台与构建"）里 "`@latest` 会直接解析到 beta" 的说法不符——显式锁定版本号的决策不变，建议另开文档修正那三处描述。

### 2026-12-29 · 人手：Windows 上全部通过（原型关解除）

- **微软拼音**：单行文本框与多行文本域均通过——候选窗贴光标下方、预编辑显示正确、Ctrl+Z 逐词撤销不丢字（含多行换行后重复）。
- **第三方中文输入法**：同样三项均通过。
- **1000 行拖拽重排**：单条拖动、Ctrl 多选拖动、拖到列表底边自动滚动均通过，松手后顺序反映在"内存顺序"里。
- **Explorer 文件拖入**：拖放区高亮，松手后显示绝对路径。
- **托盘 / `Alt+Space`**（顺手验证，不作门槛）：托盘图标与菜单可用；`Alt+Space` 弹出置顶无边框小窗、焦点在输入框；Esc 关闭；回车后主窗口显示捕获结果。

三道门槛（IME、拖拽重排、文件拖入）全部通过，不触发 Wails v3 切换，后续 ticket 顺序不变。ticket 03 解锁。

