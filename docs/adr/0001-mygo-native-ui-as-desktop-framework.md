# 用 mygo（原生 UI 模式）作为桌面框架

个人本地优先的 todo 应用需要一个 Go 桌面框架。候选是 mygo（2026-09 创建，1.0 beta，单作者）、Wails v3（2026-10 stable，OS webview + 自选前端栈）和 Fyne v2（需要 cgo）。我们选 mygo 的原生 UI 模式：它是唯一把中文 IME、列表拖拽重排、OS 文件拖入、托盘、全局快捷键做成框架内置的候选，且纯 Go 无 cgo，可以从 WSL 直接交叉编译 Windows 产物。调研见 `docs/research/go-desktop-frameworks.md`。

## Considered Options

- **Wails v3**：更成熟、功能最全，但 UI 要写 HTML/CSS/JS，需要 Bun 与前端工具链，IME 走 WebView2。保留为备选。
- **Fyne v2**：需要 C 工具链；中文 IME 有长期未修的 issue（#2777、#618）；默认字体无 CJK 字形；widget 级拖拽自 2019 年未实现。排除。

## Consequences

- mygo 的 beta 版在 GitHub 上标为 `prerelease=false`，`go get @latest` 会直接解析到 beta：必须显式锁定版本号，升级前读 release notes。
- 单作者、API 仍在演进：业务层（存储、同步）只依赖标准库和 `database/sql`，不 import mygo 的包，保留换框架的退路。
- 全面开工前先做两个原型作为门槛：Windows 中文 IME 输入框；1000 行列表拖拽重排 + 从 Explorer 拖入文件。任一不过，切换到 Wails v3。
- 只在 Windows 上验证；macOS/Linux 保持可编译，不承诺可运行。
