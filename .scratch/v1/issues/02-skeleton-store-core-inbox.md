# 02: 骨架 + schema + store + core：Task 在 Inbox 增改完成删

**What to build:** 不依赖任何 UI 框架的应用内核：建立 core / store / ui / platform 的包骨架（ui、platform 先占位），SQLite 存储与版本化迁移一次建齐 spec 里的全部表（同步就绪列、device、只写不读的 outbox），以及 core 接口的第一组用例——一个没有归属、没有日期的 Task 可以被创建、编辑标题与备注、完成、软删除、从 Trash 恢复，30 天内不能彻底清除；Inbox 视图列出未归类未完成的 Task，Completed 视图能查到已完成项。全部用 `go test` 验证：固定时钟、`t.TempDir()` 里的真 SQLite、WAL 开启。core 不 import mygo。

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [x] `go test ./...` 在 WSL 上全绿，不需要 C 工具链
- [x] 首次打开数据库时创建全部表并写入 device id；`schema_migrations` 记录版本
- [x] 创建 Task 后 Inbox 查询能返回它；编辑标题 / 备注后再查即更新
- [x] 完成 Task 后它不再出现在 Inbox、出现在 Completed；`completed_at` 已写
- [x] 软删除后 Task 出现在 Trash，Inbox / Completed 不再返回；恢复后回到原处
- [x] `deleted_at` 距今不足 30 天时彻底清除被拒绝；超过 30 天允许
- [x] 每次写操作都在 outbox 留下一行；`updated_at` / `updated_by_device_id` 随写入更新
- [x] 同步候选表主键均为 TEXT UUID；`INTEGER` 自增只出现在 outbox 与 schema_migrations

## Comments

### 2026-12-29 · agent：已实现（分支 `02-skeleton-store-core-inbox`）

分支从 `main` 切出，cherry-pick 了工具链提交（`mise.toml`、`go.mod`、`.gitignore`），原型分支 `prototype/mygo-gates` 未动。

- 包骨架：`core/`（`Service` + `Deps` + `Store` 接口 + Task 用例）、`store/`（SQLite 适配器）、`ui/` 与 `platform/` 为占位 `doc.go`、`internal/uuid/`（标准库 crypto/rand 的 v4，保持 core/store 只依赖标准库、database/sql 与驱动）。
- 存储：`store/migrations/0001_init.sql` 一次建齐 spec 全部表（goal / project / task / goal_log / attachment / device / outbox / schema_migrations）；同步候选表统一 `TEXT` UUID 主键 + 审计列；迁移由 `schema_migrations` 版本化并内嵌执行；打开时 WAL、`busy_timeout(5000)`、`synchronous(FULL)`，并确保 device id 只生成一次。
- core 第一组用例：`CreateTask` / `UpdateTask`（局部更新：只改传入的标题或备注）/ `CompleteTask` / `DeleteTask` / `RestoreTask` / `PurgeTask`，视图 `Inbox` / `Completed` / `Trash`。每次写操作在同一事务里写 outbox；op 为 `create` / `update` / `complete` / `delete` / `restore` / `purge`。彻底清除在 Trash 满 30 天前返回 `ErrPurgeTooEarly`，非 Trash 项返回 `ErrNotInTrash`。
- 测试（Seam 1，`core/` 包外测试 `core_test`）：`task_test.go`（创建进 Inbox、创建顺序、改标题/备注、完成、进 Trash、恢复回原处、30 天边界清除、非 Trash 拒绝清除、`core.Err*`）；`persistence_test.go`（首开建全表 + WAL + device + 迁移记录、重复打开不重复迁移/不换 device、每次写操作各留一行 outbox、同步表主键与自增约束）。固定时钟 + `t.TempDir()` 里的真 SQLite；`go test ./...` 全绿（含 `CGO_ENABLED=0`），`go vet ./...` 无输出，`go list -deps ./core` 不含 mygo。
- 依赖：`go.mod` 新增 `modernc.org/sqlite v1.64.0`（纯 Go），并跑了 `go mod tidy`。

