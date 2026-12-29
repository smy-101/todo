# 12: 搜索、Completed 视图、Trash 视图、完整快捷键集

**What to build:** Ctrl+F 打开搜索框，按标题、备注、附件名做大小写不敏感的子串匹配，当前列表实时过滤。Completed 视图按完成的那一周分组展示已完成 Task。Trash 视图列出所有已软删除的 Task / Project / Goal，可逐条或全部恢复；"彻底清除"只对 deleted_at 距今 ≥30 天的项可用，清除后若附件 blob 引用清零则删除文件。补齐全部快捷键并在 `?` 浮层中列出。

**Blocked by:** 08 Attachment

**Status:** ready-for-agent

- [ ] 搜索命中标题 / 备注 / 附件名中的子串；清除搜索后列表恢复
- [ ] Completed 按完成周分组，跨年周归属正确（固定时钟测试）
- [ ] Trash 列出三类实体；恢复后回到原处（Project 恢复级联其子任务与附件）
- [ ] 30 天内的项"彻底清除"为禁用；超过后可用，清除后引用清零的 blob 文件被删除
- [ ] `?` 浮层列出全部快捷键，且每个快捷键都工作
- [ ] core 测试：搜索匹配规则、Completed 分组、清除与 GC 规则；UI 测试：搜索过滤

## Comments
