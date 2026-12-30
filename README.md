# Todo

个人本地优先的桌面 todo 应用（Go + [mygo](https://github.com/egoist/mygo) 原生 UI + SQLite），Windows 优先，数据全部放在本机。领域词汇见 `GLOSSARY.md`，需求与决策见 `.scratch/v1/spec.md` 与 `docs/adr/`。

## 环境要求

| 项目 | 要求 | 说明 |
|---|---|---|
| mise | 任意近期版本 | 仓库根 `mise.toml` 固定工具链；`mise install` 即可装齐 |
| Go | **1.27.5**（≥ 1.27.3） | mygo 原生 UI 模式的下限；`go.mod` 里也是 `go 1.27.5` |
| mygo | **v1.0.0-beta.18**，显式锁定 | `go.mod` 里 `require github.com/egoist/mygo v1.0.0-beta.18` 并以 `tool github.com/egoist/mygo/cmd/mygo` 固定同版本 CLI。**不要用 `@latest`**：它解析到的不是这个版本 |
| 交叉编译 | WSL（或任意 Linux）→ Windows | `go tool mygo build -platform windows/amd64`，无 cgo，Windows 侧不需要 Go |
| NSIS | 仅打安装包时需要 | mygo 在 Windows 之外要 PATH 里有 `makensis` 才会产出安装包。`scripts/build-windows.sh` 会在缺少时自动下载到 `.tools/nsis/`；Arch 也可以 `pacman -S nsis` |
| PowerShell | 仅实机验证脚本需要 | `scripts/windows/*.ps1`，Windows 10 / 11 自带 |

macOS / Linux 保持可编译、可跑测试；Linux 上启动窗口需要 GTK 4（测试不需要）。

## 目录结构

```
main.go              程序入口：窗口、托盘、全局热键、通知、开机自启；开发参数 -seed
core/                领域层：Task / Project / Goal、视图查询、Backup、Quick Capture 等（不依赖 UI 与数据库）
store/               core 的 SQLite 适配器（modernc.org/sqlite，纯 Go）与迁移 SQL
ui/                  mygo 原生 UI：三栏外壳、行内编辑、拖拽、快捷键、日历浮层；ui.NewTester 无窗口测试
platform/            薄封装：托盘、全局热键、菜单、通知、开机自启、文件对话框
internal/uuid/       UUID v4 生成
internal/seed/       10k 性能验证用的示例数据生成（todo -seed）
internal/datadir/    数据目录：默认位置，以及用户改过的位置（指针文件）
scripts/build-windows.sh   Windows 交叉编译 + NSIS 安装包
scripts/windows/            实机验证脚本：seed.ps1、verify-first-run.ps1
mygo.json            打包配置：应用名 Todo、identifier dev.shimy.todo、版本 1.0.0、产物目录 build
mise.toml            Go 版本锁定
docs/                ADR、调研、agent 约定
.scratch/v1/         spec 与 tickets（issue tracker）
```

## 构建

```sh
go build -o todo .                 # 当前平台（Linux 需 GTK 4 才能启动窗口）
scripts/build-windows.sh           # WSL → Windows：build/windows-amd64/Todo.exe + todo-setup-<版本>-amd64.exe
scripts/build-windows.sh -skip-installer   # 额外参数原样传给 mygo build；这里只要 Todo.exe
```

`scripts/build-windows.sh` 的行为：PATH 里有 `makensis` 就直接用；没有就把 Debian 软件源的 `nsis_3.13-1_amd64.deb` 与 `nsis-common_3.13-1_all.deb`（固定 URL，sha256 校验后写死在脚本里）用 `ar` + `tar` 解到 `.tools/nsis/`（已加入 `.gitignore`，不要提交），导出 `NSISDIR` 与 `PATH` 后调用 `go tool mygo build -platform windows/amd64`，最后列出产物与大小。全量约 7 秒：`Todo.exe` 约 20 MB，`todo-setup-1.0.0-amd64.exe` 约 6.6 MB。

## 测试

```sh
go test -count=1 ./...                                   # 全部（含 ui.NewTester 无窗口测试）
CGO_ENABLED=0 go test -count=1 ./...                     # 与发布构建一致的 cgo 设置
go vet ./...
GOOS=windows GOARCH=amd64 go build ./...                 # 交叉编译检查
gofmt -l .                                               # 应无输出
```

10,000 个 Task 的性能证据（ticket 14）：

```sh
go test -count=1 -run TestTenThousandTasksMountOnlyVisibleRows -v ./ui   # 虚拟化：每个视图只挂载视口附近的行
go test -run '^$' -bench BenchmarkQueriesWithTenThousandTasks -benchmem ./core   # 各视图查询耗时
```

## 运行

```sh
go run .          # 或直接运行构建出的 Todo.exe
```

启动后主窗口打开、托盘常驻；关闭主窗口只是隐藏，退出用托盘菜单「退出」。默认全局热键 `Alt+Space` 打开快速捕获，默认开机自启，两者都可在设置里改。Windows 上没有菜单栏：窗口右下角的齿轮（或 `Ctrl+,`）打开设置，左下角的「快捷键」（或 `?`）列出全部快捷键，备份也在设置窗口里。

任务行开头的圆形勾选框点一下就完成任务，再点一下取消完成（`Space` 一样可以切换）；「⋯」菜单里的「显示已完成」默认打开，已完成的条目会留在原位并加删除线，关闭后隐藏。侧栏「视图」默认只有**收件箱**、**今天**、**未来**；点「视图」标题右侧的 `+` 打开「自定义视图」：可以按需添加本周、本月、随时、周回顾、已完成、回收站（至少保留一个视图），也可以新建自己的**日期范围视图**——填写名称，用区间选择器自由选择起止日期（今天 / 本周 / 本月 / 未来 30 天只是快速填入的快捷方式，填完仍可调整），保存后出现在侧栏，列出**计划日**落在该区间内的任务，之后可编辑或删除，配置保存在本地。视图标题行里的「+」（和 `Enter` 一样）新建任务，在**今天** / **本周** / **本月** 视图新建的任务会直接把**计划日**设为今天，在**未来**设为明天，所以它会留在你新建它的视图里；在**未来**里能看到计划到本月之后的任务（比如 12 月里写下的「下周三」）。**收件箱**里，有子任务的任务会像项目一样展开它们；在其它列表里，子任务的行首会标出它属于哪个任务，详情面板的「子任务」组也会列出它们。

### 开发参数：`-seed N`

```sh
./todo -seed 10000                          # 在正式数据目录创建 10,000 个示例任务后退出，不开窗口
./todo -seed 100 -seed-dir /tmp/todo-demo    # 指定数据目录（默认为正式数据目录）
```

用 core 创建 N 个任务并立即退出：收件箱 20%、逾期 10%、今天 10%、本周 15%、本月 15%、项目 20%、子任务 10%（另有一个项目每 2,500 个任务），其中收件箱的 5% 会被标记为已完成；标题形如「写周报 · 本周 #12」，能看出属于哪一类、排在多远。用来手工检查大列表的滚动。默认写入**正式数据目录**，窗口才能看到；想先试效果就用 `-seed-dir` 指到一个临时目录。清掉示例数据：退出应用后删除数据目录里的 `todo.db`（连同 `todo.db-wal`、`todo.db-shm`）。

Windows 上 `Todo.exe` 是 GUI 子系统程序，直接在控制台里跑不会回显，用脚本代劳：

```powershell
powershell -ExecutionPolicy Bypass -File scripts\windows\seed.ps1 -ExePath .\build\windows-amd64\Todo.exe -Count 10000 -DataDir C:\Temp\todo-10k
```

它接管 stdout / stderr、等进程自行退出并回显摘要（10,000 个约 2 秒），超时未退出则强制结束并报错。

## 打包

安装包由 `scripts/build-windows.sh` 产出：`build/windows-amd64/todo-setup-<版本>-amd64.exe`。

- **安装**：双击；按用户安装到 `%LOCALAPPDATA%\Programs\Todo`，不需要管理员权限。向导页：选目录 → 安装 → 完成（可选「运行应用」与「创建桌面快捷方式」）。开始菜单快捷方式 `Todo` 总会创建；「设置 › 应用」里显示为 Todo 1.0.0。安装前会先关闭正在运行的 Todo。
- **静默安装**：`todo-setup-1.0.0-amd64.exe /S`——不显示页面、不建桌面快捷方式，开始菜单快捷方式照建。
- **卸载**：「设置 › 应用」里的 Todo，或运行 `"%LOCALAPPDATA%\Programs\Todo\Uninstall.exe"`（静默加 `/S`）。卸载器先关闭正在运行的 Todo，然后删除程序目录、快捷方式和「设置 › 应用」条目。

卸载**不会**删除数据目录（见下），需要的话手动删除。已知缺口：应用的开机自启项写在 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run\Todo`，而 mygo 卸载器清理的是以 identifier（`dev.shimy.todo`）命名的项，所以卸载后 `Run\Todo` 可能残留，需在任务管理器 › 启动应用里禁用或手动删除该注册表值（见 ticket 14）。

## 数据目录

默认在 `%LOCALAPPDATA%\todo\`（不会落进 OneDrive 之类可能被云盘接管的目录；ADR-0002）。Linux / macOS 开发时是 `~/.cache/todo`、`~/Library/Caches/todo`。

可以在设置窗口的「数据目录 › 更改…」换到别处（ADR-0003）：选一个空目录，确认后应用用 `VACUUM INTO` 生成一致快照、把 `attachments\` 一并复制过去，把新路径写进默认目录下的 `data-location.json`，然后自动重启并从新位置打开。**原目录的数据保留不动**，确认新位置没问题后自己删。目标目录里已经有 `todo.db` 时会被拒绝，以免覆盖那里的数据；选到看起来由云盘同步管理的目录时确认框会警告但不禁止。下一次启动会先读这个指针文件：删掉它（或删掉整个默认目录里的 `data-location.json`）就回到默认目录；指针有效但那个目录已经不在了，应用会在那里新建一个空库。

```
%LOCALAPPDATA%\todo\                     ← 默认目录；换过之后它只剩指针文件，也可被删去
  data-location.json  仅改过数据目录才有：{"dir": "D:\\todo-data"}
  todo.db             SQLite 数据库（WAL 模式；同时会有 todo.db-wal、todo.db-shm）
  attachments\        内嵌附件，内容寻址：<sha256 前 2 位>\<sha256>
```

下文的 `%LOCALAPPDATA%\todo\` 都指当前数据目录（改过的话以设置窗口里显示的路径为准）。

- **device id**：首次启动在 `device` 表生成一行 UUID v4（连同机器名与创建时间），之后保持不变，是为将来同步准备的设备标识。
- **首启检查**：`scripts/windows/verify-first-run.ps1` 启动 exe、等待 `todo.db` 出现、从数据库文件（含 `-wal`）里用正则找出 device id、结束进程并报告 PASS / FAIL。

```powershell
# 真实数据目录
powershell -ExecutionPolicy Bypass -File scripts\windows\verify-first-run.ps1 -ExePath .\build\windows-amd64\Todo.exe
# 在隔离目录里验证"首次运行"（给子进程换一个 LOCALAPPDATA，不碰真实数据）
powershell -ExecutionPolicy Bypass -File scripts\windows\verify-first-run.ps1 -ExePath .\build\windows-amd64\Todo.exe -LocalAppData C:\Temp\todo-first-run
```

应用默认开机自启，启动时会写 `Run\Todo`；脚本结束时会删掉指向被测 exe 的那一项（通常是临时副本），指向别处的不动。

## 备份与恢复

设置窗口里的「备份数据…」（或 `Ctrl+Alt+B`）选择保存位置，生成 `todo-backup-<日期>.zip`：内含 `todo.db`（`VACUUM INTO` 的一致快照）与整个 `attachments\` 目录。仅链接的附件不会被打包。v1 没有导入功能，也没有自动备份。

**恢复** = 用 zip 里的快照数据库替换现有数据：

1. 托盘菜单「退出」，确认 Todo 没在运行（`Alt+Space` 不再弹出快速捕获）。
2. **先备份现有数据**：设置窗口「备份数据…」再做一份，或直接复制整个数据目录到别处。
3. 解压 zip，把其中的 `todo.db` 覆盖到数据目录下的 `todo.db`，并删除同目录下残留的 `todo.db-wal`、`todo.db-shm`（旧的事务日志不能配新数据库）。
4. 把 zip 里的 `attachments\` 合并回数据目录下的 `attachments\`。
5. 重新启动 Todo。

## 快捷键

与窗口里按 `?` 打开的浮层一致（Ctrl 在 macOS 上是 Cmd）。任务行开头的圆圈是勾选框，点它完成、再点取消完成（与 `Space` 一样）；视图标题行里的「+」是新建任务（与 `Enter` 一样）；不用键盘也能完成这两件事。

| 按键 | 作用 |
|---|---|
| `Enter` | 新建任务 |
| `Space` | 完成 / 取消完成选中任务 |
| `Ctrl+E` | 编辑选中任务标题 |
| `Delete` | 软删除选中任务 |
| `Ctrl+1` … `Ctrl+7` | 切换视图：收件箱 / 今天 / 本周 / 本月 / 未来 / 随时 / 已完成（即使该视图没在侧栏显示） |
| `Ctrl+F` | 搜索当前列表 |
| `Ctrl+→` / `Ctrl+←` | 计划日后移 / 前移一天 |
| `Alt+↑` / `Alt+↓` | 选中任务上移 / 下移一位（不用拖拽） |
| `Ctrl+V` | 粘贴图片为附件 |
| `Ctrl+,` | 打开设置 |
| `Ctrl+Alt+B` | 备份数据到 zip |
| `?` | 打开或关闭快捷键帮助 |
| `Esc` | 关闭搜索或浮层 |
| `Alt+Space`（全局，可改） | 快速捕获 |

## 手工验证清单

Windows 实机验证清单与结果记录在 `.scratch/v1/issues/14-windows-installer-performance-checklist.md`：安装 / 启动 / 卸载、首次运行、10,000 个 Task 的滚动流畅度、IME / 托盘 / 热键 / 通知 / 文件对话框 / 自启 / 文件拖入 / 暗色切换。
