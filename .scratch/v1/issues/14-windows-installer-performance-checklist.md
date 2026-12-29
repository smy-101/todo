# 14: Windows 安装包 + 10k 性能 + 手工验证清单 + README

**What to build:** 可交付的 v1：从 WSL 交叉编译出 Windows 安装包，安装 / 卸载正常；首次运行创建数据目录与 device id；造 10,000 个 Task 验证列表滚动流畅（虚拟化生效）；完成完整 Windows 手工验证清单并记录结果；README 写清构建、测试、运行、打包步骤与数据目录位置。

**Blocked by:** 11 Weekly Review, 12 搜索 / Completed / Trash, 13 设置 / 通知 / 自启 / Backup

**Status:** ready-for-agent

- [ ] 从 WSL 交叉编译产出 Windows 安装包；在干净的 Windows 10 与 11 上安装、启动、卸载
- [ ] 首次运行自动在 %LOCALAPPDATA% 下创建数据目录并生成 device id
- [ ] 10,000 个 Task 时 Today / This Week / Project 列表滚动流畅、无掉帧（手工记录）
- [ ] 手工清单全部通过并记录在本文件 Comments：IME 全输入框、托盘、热键、通知、文件对话框、自启、Explorer 文件拖入、暗色切换
- [ ] README 覆盖：环境要求（mise、Go 版本）、构建、测试、运行、打包、数据目录、备份与恢复说明
- [ ] `go test ./...` 与 `ui.NewTester` 测试全绿

## Comments
