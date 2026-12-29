# 14: Windows 安装包 + 10k 性能 + 手工验证清单 + README

**What to build:** 可交付的 v1：从 WSL 交叉编译出 Windows 安装包，安装 / 卸载正常；首次运行创建数据目录与 device id；造 10,000 个 Task 验证列表滚动流畅（虚拟化生效）；完成完整 Windows 手工验证清单并记录结果；README 写清构建、测试、运行、打包步骤与数据目录位置。

**Blocked by:** 11 Weekly Review, 12 搜索 / Completed / Trash, 13 设置 / 通知 / 自启 / Backup

**Status:** ready-for-agent

- [ ] 从 WSL 交叉编译产出 Windows 安装包；在干净的 Windows 10 与 11 上安装、启动、卸载
- [ ] 首次运行自动在 %LOCALAPPDATA% 下创建数据目录并生成 device id
- [ ] 10,000 个 Task 时 Today / This Week / Project 列表滚动流畅、无掉帧（手工记录）
- [ ] 手工清单全部通过并记录在本文件 Comments：IME 全输入框、托盘、热键、通知、文件对话框、自启、Explorer 文件拖入、暗色切换
- [x] README 覆盖：环境要求（mise、Go 版本）、构建、测试、运行、打包、数据目录、备份与恢复说明
- [x] `go test ./...` 与 `ui.NewTester` 测试全绿

## Comments

### 2026-12-29 · agent：工程部分已就绪

工程与文档部分完成；安装 / 卸载、首启、10k 实机流畅度与手工清单留给实机验证（前三项 checkbox 未勾，见文末待办）。

**构建脚本与 NSIS**：新增仓库根 `mygo.json`（`Todo` / `dev.shimy.todo` / `1.0.0` / `out: build`）与 `scripts/build-windows.sh`。PATH 里有 `makensis` 就直接用；没有则下载 Debian 的 `nsis_3.13-1_amd64.deb`（sha256 `12a93aea…75c5f06`）与 `nsis-common_3.13-1_all.deb`（`5d66cf54…7ed1c8c`，两者都与 Debian sid main 的 Packages 索引核对一致），`ar x` + `tar -xf data.tar.xz` 解到 `.tools/nsis/`（已加入 .gitignore），导出 `NSISDIR=.tools/nsis/usr/share/nsis` 与 PATH 后调用 `go tool mygo build -platform windows/amd64`。无需 root；Arch 上 `pacman -S nsis` 后同样可用。

**产物与耗时**（WSL2，Arch，Ryzen 7 9700X）：`build/windows-amd64/Todo.exe` 20,096,000 字节（20.1 MB），`build/windows-amd64/todo-setup-1.0.0-amd64.exe` 6,626,626 字节（6.6 MB，Nullsoft Installer）。`mygo build` 本身约 7 s（编译 ~0.5–1.5 s + makensis ~5.8 s）；脚本冷启动含下载约 11 s，之后约 7 s。安装包按用户安装到 `%LOCALAPPDATA%\Programs\Todo`，静默安装 `/S`，卸载 `%LOCALAPPDATA%\Programs\Todo\Uninstall.exe`（静默 `/S`）。

**seed 参数**：`Todo.exe -seed N [-seed-dir <目录>]` 用 core 创建 N 个示例任务后退出（不开窗口、不建托盘、不注热键；摘要走 stderr）。分布：收件箱 20%、逾期 10%、今天 10%、本周 15%、本月 15%、项目 20%、子任务 10%，每 2,500 个任务一个项目；收件箱里 5% 标记为已完成；标题如「写周报 · 本周 #12」。默认写正式数据目录 `%LOCALAPPDATA%\todo`，`-seed-dir` 可指到别处。Windows 上用 `scripts/windows/seed.ps1`（接管输出、等退出、超时兜底）：`-seed 10000` 实测约 2 s（12 MB todo.db），`-seed -5` 退出码 1。实机复现：`powershell -ExecutionPolicy Bypass -File scripts\windows\seed.ps1 -ExePath <Todo.exe> -Count 10000`，然后正常启动应用看 Today / 本周 / 项目视图。清理：退出应用后删 `%LOCALAPPDATA%\todo\todo.db*`。

**10k 自动化证据**（headless `ui.NewTester` + Go benchmark，WSL2）：

| 项 | 数字 |
|---|---|
| `ui.TestTenThousandTasksMountOnlyVisibleRows` 首帧 | Today 10.7 ms / 332 节点 / 22 行；This Week 18.8 ms / 416 / 24 行；Project 54.4 ms / 350 / 24 行（断言：行数 < 200、节点 < 20,000、滚动后出现新行且同时挂载仍 < 25 行；20 次滚动共见到约 200 个不同行） |
| `core.BenchmarkQueriesWithTenThousandTasks` | Today 6.0 ms/op；ThisWeek 14.8 ms/op；ThisMonth 15.5 ms/op；ProjectTasks 50.3 ms/op；CompletedByWeek 1.9 ms/op；SearchTasks（10,000 个 id）6.8 ms/op（`-benchmem` 见命令输出） |
| seed 10,000 | Linux 约 3.5 s；Windows 约 2 s |

复现：`go test -run TestTenThousandTasksMountOnlyVisibleRows -v ./ui`、`go test -run '^$' -bench BenchmarkQueriesWithTenThousandTasks -benchmem ./core`。无硬性阈值（测试只断言虚拟化数量级），实机滚动是否「流畅、无掉帧」由后续 agent 手工记录。

**验证脚本**：`scripts/windows/verify-first-run.ps1 -ExePath <Todo.exe> [-LocalAppData <隔离目录>]`——启动、等 `todo.db`、用正则从 `todo.db` 与 `todo.db-wal`（WAL 模式下首启数据可能只在 -wal 里）找 device 行（UUID v4 + 机器名 + 时间戳）、结束进程、删掉指向被测 exe 的 `Run\Todo` 自启项、输出 PASS/FAIL。本机（Windows 11）隔离模式实跑通过：todo.db 出现于启动后 2.2 s，device id `60a4c164-05c9-4c9c-9079-22aff8c0739b`，文件内仅 1 个 UUID；二次运行 id 不变。真实数据目录下的首启仍留给实机验证勾选。

**质量门**：`go test -count=1 ./...`、`CGO_ENABLED=0 go test -count=1 ./...`、`go vet ./...`、`GOOS=windows GOARCH=amd64 go build ./...`、`gofmt -l .` 全绿（顺手 `gofmt -w ui/trash.go`，原本就未格式化）。

**顺带发现（未改，待决定）**：

1. `store.ProjectTasks` 的递归 CTE 在 10k 任务下约 50 ms，是 Project 视图首帧 54 ms 的主因：`EXPLAIN QUERY PLAN` 显示递归步只用了 `idx_task_parent (parent_type=?)`，没把 `tree.id` 用在 `parent_id` 上，每步扫全部 ~4,000 个子任务。直接查子任务（`parent_type AND parent_id`）只要 0.2 ms。不影响滚动，只影响打开项目视图的一次性延迟；可另开票优化 SQL。
2. 开机自启项名为 `HKCU\…\Run\Todo`，而 mygo 卸载器只删以 identifier `dev.shimy.todo` 命名的 Run 值，卸载后 `Run\Todo` 会残留（指向已删除的 exe）。README 已写明；是否把值名改成 identifier 需产品决定（已装机的旧值要迁移）。
3. `SearchTasks` 走 `AttachmentNamesForTasks` 的 10,000 个占位符 `IN (…)`，modernc sqlite 可用（上限 32,766），6.8 ms；再多需要分批。

**待实机验证项**（后续 agent）：① 干净 Windows 10 / 11 安装、启动、卸载（含静默 `/S`）；② 真实 `%LOCALAPPDATA%\todo` 首启（可先用 `verify-first-run.ps1`）；③ 10k 实机滚动流畅度（`seed.ps1 -Count 10000` 后看 Today / 本周 / 项目，记录掉帧情况）；④ 手工清单：IME 全输入框、托盘、热键、通知、文件对话框、自启、Explorer 文件拖入、暗色切换。
