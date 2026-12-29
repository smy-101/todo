# 13: 设置、Deadline 通知、开机自启、Backup

**What to build:** 一个设置窗口：周起始日、全局热键（可改键）、开机自启开关（默认开）、Deadline 通知开关、数据目录位置（只显示）。Deadline 当天早上弹一条系统通知（仅 Deadline，Planned Date 不通知）。Windows 开机自启随设置生效。菜单"备份"生成一个 zip：数据库一致快照（VACUUM INTO）+ 全部附件，这是 v1 唯一的备份手段。

**Blocked by:** 06 This Week / This Month / Anytime / Rollover, 07 Quick Capture

**Status:** ready-for-agent

- [ ] 各设置项修改后立即生效并持久化；重启应用保留
- [ ] 改热键后旧键失效、新键生效
- [ ] Deadline 为今天的任务在早上触发一条通知；关闭开关后不再触发（固定时钟 + 手工验证）
- [ ] 开机自启开 / 关在 Windows 上生效（手工验证）
- [ ] Backup 生成的 zip 内含快照数据库与 attachments 目录；解压后数据库可用 SQLite 打开并查到全部数据
- [ ] core 测试：Backup 产物结构与快照一致性

## Comments
