# 存储用 SQLite + 内容寻址附件目录，并为 WebDAV 同步预留

数据存在一个 SQLite 数据库（WAL 模式）里，用纯 Go 驱动 `modernc.org/sqlite` 访问，与 mygo 无 cgo 的约束一致；**Attachment** 以 sha256 内容寻址的文件形式存在数据目录下的 `attachments/`，数据库只存元数据；所有同步候选表从第一天就带同步就绪列；数据目录放在 `%LOCALAPPDATA%\<app>\`。v1 不实现任何同步。首选的 v2 同步路线是 **WebDAV 快照 + 记录级 LWW**（OmniFocus 的模型）：WebDAV 是哑存储，同步引擎全在客户端，用户已有此意向。调研见 `docs/research/local-first-data-attachments-sync.md`。

## Considered Options

- **BLOB 存进 SQLite**：快照体积膨胀、全量扫描变慢，同步代价高。排除。
- **按任务建附件目录**：任务改名/移动要搬文件，无法去重。排除。
- **`mattn/go-sqlite3`**：需要 cgo，破坏"从 WSL 交叉编译 Windows 产物"。排除。
- **数据目录直接放进网盘 / Syncthing**：SQLite 官方文档明确网络文件系统锁缺陷、旁路文件被搬移会导致损坏。排除。
- **CRDT（Loro 等）**：范式转换为文档模型；纯 Go 实现仅 9★。搁置。

## Consequences

- 所有同步候选表用 `TEXT` UUID 主键；`INTEGER PRIMARY KEY` 只允许出现在纯本机表（如 `outbox.seq`）。
- 统一审计列：`created_at` / `updated_at`（ISO 8601 UTC）/ `updated_by_device_id` / `deleted` / `deleted_at`。应用一律软删除，不做物理 `DELETE`。
- `device` 表首启生成一次 UUID；`outbox` 表 v1 只写不读。
- 附件不可变，因此 WebDAV 同步附件只需传远端缺少的 hash 文件。
- v2 上传快照前须用 `VACUUM INTO` 或 backup API 生成一致副本——WAL 模式下不能直接拷活库文件。
- 如需加密，在上传前加密快照与 blob（OmniFocus 做法）；v1 无需预埋。
- 迁移从第一天版本化（`schema_migrations` + 编号 SQL 文件）；迁移只做加表/加列，重命名/删列推迟到同步上线之后。
