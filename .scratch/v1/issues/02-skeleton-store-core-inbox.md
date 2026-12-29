# 02: 骨架 + schema + store + core：Task 在 Inbox 增改完成删

**What to build:** 不依赖任何 UI 框架的应用内核：建立 core / store / ui / platform 的包骨架（ui、platform 先占位），SQLite 存储与版本化迁移一次建齐 spec 里的全部表（同步就绪列、device、只写不读的 outbox），以及 core 接口的第一组用例——一个没有归属、没有日期的 Task 可以被创建、编辑标题与备注、完成、软删除、从 Trash 恢复，30 天内不能彻底清除；Inbox 视图列出未归类未完成的 Task，Completed 视图能查到已完成项。全部用 `go test` 验证：固定时钟、`t.TempDir()` 里的真 SQLite、WAL 开启。core 不 import mygo。

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] `go test ./...` 在 WSL 上全绿，不需要 C 工具链
- [ ] 首次打开数据库时创建全部表并写入 device id；`schema_migrations` 记录版本
- [ ] 创建 Task 后 Inbox 查询能返回它；编辑标题 / 备注后再查即更新
- [ ] 完成 Task 后它不再出现在 Inbox、出现在 Completed；`completed_at` 已写
- [ ] 软删除后 Task 出现在 Trash，Inbox / Completed 不再返回；恢复后回到原处
- [ ] `deleted_at` 距今不足 30 天时彻底清除被拒绝；超过 30 天允许
- [ ] 每次写操作都在 outbox 留下一行；`updated_at` / `updated_by_device_id` 随写入更新
- [ ] 同步候选表主键均为 TEXT UUID；`INTEGER` 自增只出现在 outbox 与 schema_migrations

## Comments
