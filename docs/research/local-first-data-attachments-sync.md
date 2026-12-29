# 调研：本地优先 Todo 应用的数据模型、附件与多端同步方案

> 访问日期：2026-12-29（本文所有线上来源均于该日期读取）。
> 事实性陈述均附原始来源 URL；无法核实之处明确标注「未核实」。
> 标注约定：【证据】= 直接来自官方文档/README/一手来源；【推断】= 研究员基于证据的推理；【观点】= 研究员建议，非来源陈述。

---

## 摘要

- 小团队/个人产品的现实做法分三类：**专有云 + 全量本地库**（Things、OmniFocus、Todoist）、**文件层同步**（Obsidian/iCloud/Syncthing/git）、**自托管开放协议**（OmniFocus WebDAV、Vikunja API+CalDAV、org-mode+Syncthing/git）。
- SQLite 官方文档明确：**在网盘/网络文件系统上直接同步"活着的"SQLite 文件会损坏数据库**（锁语义失效、热日志/`-wal`/`-shm` 旁路文件被错误搬移）。WAL 模式加剧旁路文件问题，不能当作修复手段。
- 同步就绪 schema 的行业共同点（CloudKit、CouchDB、Replicache、PowerSync 均可佐证）：**全局唯一 ID、每记录时间戳与变更标记、软删除墓碑、设备/对端标识、按记录变更追踪**。
- 附件的可持续做法是**内容寻址 blob（sha256 文件名）+ DB 中只存 hash/size/mime**：天然去重、可校验、与任何同步传输方式解耦。
- Go 侧存储选型：`modernc.org/sqlite`（纯 Go、无 cgo，主仓库 gitlab.com/cznic/sqlite）与 `mattn/go-sqlite3`（**cgo，必须 CGO_ENABLED=1 + gcc**）二选一；已核实 **mygo（github.com/egoist/mygo，mygo.run）宣称 "Pure Go, no cgo"**，因此与 mattn 冲突，应选 modernc。
- mygo 是 2026-09 才创建的新框架，当前版本 v1.0.0-beta.18（2026-12-28），README 确认桌面三平台 + iOS/Android、系统 WebView 或 Go 原生 GPU UI、类型化 IPC；**但属于 beta，生态未成熟，需自行评估风险**。
- 现实同步路线按实施难度排序：(a) 网盘/Syncthing 直接同步 SQLite 数据目录（**不安全，仅适合纯文件型数据**）→ (b) 手动导出/导入 → (c) WebDAV/S3 快照 + 按记录 LWW → (d) 自写小 Go 服务器的 oplog 同步（Replicache/PowerSync 已验证该模式）→ (e) CRDT（Loro 有社区纯 Go 实现 Deln0r/loro-go，但仅 9★、单人维护——审计 #14 提示成熟度风险显著；Automerge/cr-sqlite 的 Go 路径未核实）→ (f) git。
- 端到端加密：OmniFocus 客户端加密后上服务器是已核实的一手范例；纯 Go 生态没有可用的完整 SQLCipher（ncruces 提供 VFS 级 Adiantum/XTS 加密并自述弱于 codec；mattn 的 SQLCipher PR 至今未合并）；**加密 blob 本身（stdlib crypto/aes）是更务实的起点**。
- v1 建议：SQLite + WAL + 本报告「启示」节中的 schema 护栏 + 内容寻址附件目录，把所有同步机制推迟到 v2；这个组合不迁移即可接入任何后续同步路线。

---

## 1. 现有产品如何做同步（小团队/个人产品的现实选择）

### 1.1 Things（Cultured Code）— 专有云，全量本地库

【证据】官方支持页「Syncing with Things Cloud」：

- Things Cloud 免费，随应用购买附带；**不支持 iCloud/Dropbox 等第三方同步**，必须用 Things Cloud 账号。（https://culturedcode.com/things/support/articles/2803586/）
- 「You can use Things offline and still access your data.」——全量本地数据库、离线可用。（同上）
- 安全：传输用 2048-bit 证书加密；服务器静态数据 256-bit AES 加密；GDPR。（同上）
- 无网页版、不支持协作共享。（同上）

【证据】产品页「Things Cloud」：Offline Mode（设备存完整库）、Local Push（同局域网广播即时通知拉取）、Background Push（APNs 被动唤醒）、「加密传输与静态存储」、冲突描述为宣传级：「With logic inspired by version control systems, conflicts resolve automatically… merges to a shared consensus」「Minor changes, major speed（只发最小变更）」「Smart text sync（细粒度文本同步）」。（https://culturedcode.com/things/cloud/）

【证据】博客：2015 年 "Nimbus" 架构用 APNs 唤醒设备、数据只在设备与 Things Cloud 之间传输（https://culturedcode.com/things/blog/2015/08/things-cloud-nimbus-released/）；2025-05-19 "A Swift Cloud" 整个服务用 Swift 重写，自述核心算法「capable of handling offline edits and resolving sync conflicts」并有 4 倍速度提升（https://culturedcode.com/things/blog/2025/05/a-swift-cloud/）。

**结论**：Things 冲突处理算法不公开（宣传语仅说明"自动解决"），无法作为实现参考。【证据】+【推断】。

### 1.2 OmniFocus（The Omni Group）— 官方自托管 WebDAV + 客户端加密

【证据】OmniFocus 4 参考手册「Managing Your Database」（https://support.omnigroup.com/documentation/omnifocus/universal/4.10.1/en/database/）：

- 同步模型：你选定的服务器保存数据库副本；每次同步「compares your local data with what's on the server and updates each as needed」。
- 自动同步节奏：联网时变更后 1 分钟内上传、开关应用时同步，至少每小时检查一次。
- **Encrypted Sync**：HTTPS 传输 + 「all current OmniFocus databases set up to sync with remote servers are also encrypted prior to transit, and remain encrypted on the server」；加密自 OF 2.6 (Mac)/2.15 (iOS) 引入；**加密在设备端完成**，因此无论用 Omni Sync Server 还是自托管 WebDAV，「encryption-based security is preserved」；本机存储不加密（交给系统级加密）；可选独立 Encryption passphrase，**丢失无法找回**。
- **明确警告不要用网盘**：「services such as Dropbox, OneDrive, and Google Drive… don't handle OmniFocus data properly. Using a file sharing service as a place to store your OmniFocus data can corrupt it.」

【证据】OmniFocus 3 手册「Getting Synced」（https://support.omnigroup.com/documentation/omnifocus/mac/3.12/en/getting-synced/）：Omni Sync Server 免费；「Other WebDAV Options」——数据必须完全自持时可用任意「WebDAV standards-compliant server」（远程或本机自托管均可），但 Omni 不提供第三方服务器支持。官方 2024-05-23 还有 WebDAVNav Server 自托管教程（https://support.omnigroup.com/omnifocus-sync-webdavnav/）。

**结论**：OmniFocus 是「专有协议跑在开放传输（WebDAV）上 + 客户端加密」的代表，其"服务器只存数据库副本、两端对比合并"的模型与快照式路线 (c) 同构。【证据】+【推断】。

### 1.3 Obsidian — 官方帮助页列出全部选项与坑

【证据】官方帮助「Sync your notes across devices」（https://obsidian.md/help/sync-notes/）列出的选项：

| 方式 | 官方态度 | 已知问题（帮助页原文要点） |
|---|---|---|
| Obsidian Sync（第一方） | 推荐，全平台 | 远端 vault 存副本；本地随时可用；按文件级传输变更；离线修改排队、重连自动同步（https://obsidian.md/help/sync/vault-types/） |
| iCloud | macOS/iOS 推荐 | 「**iCloud Drive on Windows may lead to file duplication or corruption**」；须 Keep Downloaded / 关闭 Optimize Mac Storage |
| OneDrive | Windows/macOS | Files On-Demand 卸载文件会导致 Obsidian 视为缺失；须「Always keep on this device」；Android 不佳、iOS 不支持 |
| Google Drive | 非官方支持 | iOS 不支持，需第三方方案 |
| Syncthing | Windows/macOS/Linux | 去中心化、不经云；官方 Android 应用已停维护，社区 fork（Syncthing-Fork）继续开发；需要至少一台设备常开 |
| Git | Windows/macOS/Linux | 「syncing isn't automatic. You must manually push and pull changes.」iOS 用 Working Copy（部分功能付费） |

【证据】同页及 FAQ（https://obsidian.md/help/sync/faq）：iOS 端 Dropbox/Google Drive/OneDrive/Syncthing 均属"非官方支持"，社区用 Remotely Save/LiveSync 插件「these methods aren't officially supported, and results may vary」；警告**同一 vault 混用多种同步服务会导致冲突或损坏**；FAQ 解释为何支持面窄：Obsidian 需要**整个 vault**（重命名要更新链接），逐文件同步服务难以可靠工作。【证据】「Switch to Obsidian Sync」（https://obsidian.md/help/sync/switch）还专门教用户把 vault 搬出第三方同步目录。

Obsidian Sync 的具体冲突消解机制（Troubleshoot 页面）本次未读取到正文 → **未核实**。

### 1.4 Apple Reminders / CloudKit 与 Todoist

- CloudKit 数据模型本身有一手文档（见第 2 节 CKRecord 系统字段）；**Reminders 应用如何使用 CloudKit 无公开技术文档** → 未核实。
- Todoist 为专有服务；其附件尺寸限制官方帮助文章本次未能读取 → **未核实**（见第 3 节）。API 公开文档中存在 attachment 对象（本次未读取正文）→ 未核实。

### 1.5 Vikunja 与 org-mode/纯文本 + Syncthing/git

- Vikunja：开源、可自托管，宣称支持 REST API 与 CalDAV——本次未能读取官方文档正文 → **未核实**（线索：vikunja.io）。
- org-mode / 纯文本 + Syncthing/git：文件型数据模型的代表——纯文本文件可以被任何同步工具安全搬运（Syncthing/git 均按文件为单元），Obsidian 帮助页即为这种模型的官方背书案例（见 1.3）；git 提供历史与"冲突=两个文件并存"的处理。代价：无结构化查询，全靠自己解析。【证据（Obsidian 部分）+【推断】】

### 表 1-A：产品/服务同步方式对比

| 产品 | 通道/协议 | 离线优先？ | 冲突处理 | 附件含在同步内？ | 平台 | 可自托管？ |
|---|---|---|---|---|---|---|
| Things | 专有 Things Cloud（免费，禁第三方） | 是（全量本地库，[support](https://culturedcode.com/things/support/articles/2803586/)） | 自动解决、机制不公开（[cloud 页](https://culturedcode.com/things/cloud/)宣传语） | 附件支持情况未核实 | Apple 全家 | 否 |
| OmniFocus | Omni Sync Server（免费）或**任意标准 WebDAV 自托管**（[手册](https://support.omnigroup.com/documentation/omnifocus/mac/3.12/en/getting-synced/)） | 是（本地库 + 定时/推送同步，[OF4 手册](https://support.omnigroup.com/documentation/omnifocus/universal/4.10.1/en/database/)） | 两端对比后互相同步差异；细粒度算法未公开 | 同步整个数据库（含附件形态未核实） | Apple 全家 | **是（WebDAV）** |
| Obsidian | 第一方 Sync / iCloud / OneDrive / GDrive / Syncthing / git（[官方帮助](https://obsidian.md/help/sync-notes/)） | 是（vault 即本地文件夹） | Sync 有机制（细节未核实）；文件级同步服务靠"最后写入者胜/副本并存"；git 靠人工合并 | 是（附件就是 vault 内文件） | 全平台 | 仅 Sync 服务本身不可；其余方式皆可 |
| Apple Reminders | CloudKit（专有） | 是 | CloudKit 机制（change tag 等，见第 2 节） | 未核实 | Apple | 否 |
| Todoist | 专有云 | 是 | 未公开 | 是（限制未核实） | 全平台 | 否 |
| Vikunja | REST API + CalDAV（自托管）——未核实 | 预期是 | 未核实 | 未核实 | Web/移动 | **是** |
| org-mode/纯文本 + Syncthing/git | 文件同步 / git | 是 | 文件级：并存或 git 合并 | 是（就是文件） | 全平台 | 是 |

---

## 2. 为同步做准备的数据建模（v1 就该做对的 guardrails）

### 2.1 一手来源给出的共同模式

**CloudKit（Apple）**【证据】CKRecord 系统字段：`recordID`（唯一标识）、`recordType`、`creationDate`（服务器首次保存时间）、`modificationDate`（最近保存时间）、`creatorUserRecordID`、`lastModifiedUserRecordID`、`recordChangeTag`（服务器变更令牌）；官方明确：本地存库时用 `encodeSystemFields(with:)` 保存「the record ID and the change tag, which you need later to sync records in a local database」。（https://developer.apple.com/documentation/cloudkit/ckrecord 、https://developer.apple.com/documentation/cloudkit/ckrecord/creationdate 、https://developer.apple.com/documentation/cloudkit/ckrecord/modificationdate）
→ 启示：**每条记录都要有"谁在何时最后改过 + 一个变更标记"**，且同步元数据要与业务数据一起本地持久化。【推断】

**CouchDB**【证据】官方复制与冲突模型文档（https://docs.couchdb.org/en/stable/replication/conflicts.html 、https://docs.couchdb.org/en/stable/api/document/common.html 、https://docs.couchdb.org/en/stable/replication/）：

- 每文档 MVCC `_rev`；更新需带前一版本 `_rev`，过期则 **409 Conflict**（单节点乐观并发）。
- 多端并发更新时**两个版本都保留**，构成修订树；读取时用确定性算法选一个「winner」展示，其余在 `_conflicts` 中可取回；解决冲突 = 更新一个分支、把其余分支标记 `_deleted:true`。
- **删除即墓碑**：「CouchDB doesn't completely delete the specified document. Instead, it leaves a tombstone… The tombstone is required so that the delete action can be replicated across databases.」
- 复制只传输每文档的最新修订；compaction 丢弃非叶修订正文但保留修订谱系，另有 revision pruning 防止无限增长。
- 文档可带 `_attachments`（GET 返回 stub 元数据）。
→ 启示：**软删除墓碑不是可选优化，而是"删除动作能否被复制"的前提**；修订谱系是冲突解决的基础设施。【推断】

**SQLite**【证据】官方文档（https://www.sqlite.org/howtocorrupt.html 、https://www.sqlite.org/wal.html）：

- WAL 模式：写只追加进 WAL 文件，checkpoint 才合入主库；写事务"只写一次、顺序写"故更快。
- WAL 对乱序写入更宽容：「one line of defense against database corruption due to failed sync operations is to use SQLite in WAL mode and to checkpoint as infrequently as possible」；但 checkpoint 是 WAL 模式下唯一可能因 sync 失败导致损坏的时点。
- 损坏途径清单包括：移动/删除/改名热日志；**「Copying a database file without also copying its journal」**；文件系统锁实现有缺陷（「This is especially true of network filesystems and NFS in particular」）；同步失真（USB 闪存"撒谎"）；`PRAGMA synchronous=OFF`；文档为最大可靠性建议保持默认 `synchronous=FULL`。
- 文档还列出 WAL-reset 竞态 bug「existed in all versions of SQLite from 3.7.0 through 3.51.2」（按文档表述，详见其 WAL-reset bug 文档链接）。
→ 启示：**数据库与其旁路文件（`-journal`/`-wal`/`-shm`）必须作为整体对待**，任何"只拷主文件"的同步/备份都会埋雷。【推断】

**Replicache**【证据】官方文档（https://doc.replicache.dev/concepts/how-it-works 、https://doc.replicache.dev/strategies/global-version 、https://doc.replicache.dev/concepts/consistency）：

- 客户端为"git-like"持久 KV 存储；本地变更立即生效（乐观），后台 push 到服务器按顺序重放（服务器权威、恰好一次），pull 拿补丁，再把未确认的本地变更 **rebase** 到新状态上。
- push 载荷 = (clientID, mutator 名, 参数, 顺序 mutation id)；服务器为每个 client 维护 `lastMutationID` 高水位。
- 最简单的 pull 实现 = 数据库全局 `version` 单调递增，实体带 `lastModifiedVersion` 字段，pull 用 cookie 比较增量。
- 一致性模型：Causal+，「clients see progressively newer states」。
→ 启示：**"本地 oplog + 服务器权威 + 重放/rebase"是个人开发者可仿照的完整蓝本**，其最简实现只需 version 字段即可增量 pull。【推断】

**PowerSync**【证据】官方文档（https://docs.powersync.com/architecture/architecture-overview 、https://docs.powersync.com/architecture/powersync-service 、https://docs.powersync.com/architecture/client-architecture 、https://docs.powersync.com/architecture/powersync-protocol）：

- 服务端把源库变更按 bucket 分区，bucket 内是**只追加的操作历史（`PUT`/`REMOVE`）**，可压缩；按 checkpoint（时间点 ID）+ 每 bucket 校验和下发，校验失败整桶重下、断点续传（从上次 op id 继续）。
- 客户端 SDK 管理一个 SQLite：数据以 JSON 存于 `ps_data__<table>`、收到的操作进 `ps_oplog`、**本地写操作自动进上传队列 `ps_crud`（阻塞 FIFO，离线重试）**，另有 `ps_updated_rows`、`ps_buckets` 等；应用读"视图"。
→ 启示：**上传队列（oplog）可以由触发器自动维护**；下载侧用"按桶 oplog + checkpoint + 校验和"保证一致。【推断】

### 2.2 UUID 主键 vs 自增

【证据】CloudKit `recordID`、CouchDB `_id` 都是应用侧分配的全局唯一标识（见 2.1）。
【推断】自增 `INTEGER PRIMARY KEY AUTOINCREMENT` 只在本机唯一，两台设备各自产生的 id=1001 无法合并；SQLite 的 rowid 语义是单库内部的（官方文档 https://www.sqlite.org/autoinc.html，本次未抓取正文，按常识表述，此句属【推断】）。因此**同步候选表一律用 TEXT UUID（应用生成）**；自增只留给"仅本机"的队列表（如 outbox 的 seq）。
【观点】ID 用 RFC 4122 v4 随机 UUID 即可，无需引入时间有序 UUID 库——个人规模下碰撞概率可忽略。

### 2.3 时间戳、设备 ID、墓碑、LWW 与 oplog 的取舍

【证据】CloudKit 的 `creationDate/modificationDate/recordChangeTag`（服务器统一管理）与 CouchDB 的 `_rev`（内容哈希修订）说明：**"最后修改时间"或"修订标记"是冲突裁决的最低配置**。
【证据】Replicache/PowerSync 都把"每客户端顺序 oplog + 服务器高水位"作为核心（见 2.1）。
【推断/观点】对个人 2-3 台设备：按记录 LWW（`updated_at` 新者胜，同秒时用 `device_id` 字典序决胜负）实现成本最低，但会静默丢掉并发编辑的字段级合并；oplog 方式能把冲突显式化，v1 至少把 oplog 表建出来（哪怕 v1 不消费它）。

### 表 2-A：变更追踪方案对比（个人开发者视角）

| 方案 | 复杂度（solo） | 冲突语义 | 附件处理 | 一手依据 |
|---|---|---|---|---|
| 仅 `updated_at`（无 ID/设备列） | 极低 | 时间上后写者胜；时钟回拨会出错 | 需另行搬运 | 通用做法（【观点】） |
| LWW + device_id + 墓碑 | 低 | 记录级 LWW；可决出胜负但会丢并发编辑 | 每附件一行，同样 LWW | CloudKit 系统字段思路（【推断】） |
| `version/lastModifiedVersion`（全局版本） | 中 | 能增量 pull；冲突仍靠策略 | 附件行照常参与版本 | Replicache Global Version Strategy（【证据】https://doc.replicache.dev/strategies/global-version） |
| 本地 oplog/outbox + 服务器重放 | 中高 | 显式冲突点，服务器权威裁决 | op 载荷引用 blob hash，blob 走带外 | Replicache push/pull、PowerSync ps_crud（【证据】见 2.1） |
| 修订树/MVCC（CouchDB 式） | 高 | 保并发双方、确定性 winner、人工/自动合并 | `_attachments` stub 与正文分离 | CouchDB 文档（【证据】见 2.1） |
| CRDT 文档（JSON 级） | 高（换存储范式） | 自动收敛、无服务器裁决 | blob 仍需带外 | Loro/Yjs/Automerge 生态（Go 侧情况见第 4(e) 节） |

---

## 3. 附件存储

### 3.1 三种存放方式

| 方式 | 优点 | 缺点 | 适用 |
|---|---|---|---|
| BLOB 存进 SQLite | 单文件备份 | 库体积膨胀；SQL 全量扫描变慢；SQLite 官方对大 BLOB 的建议历来是外置（具体页未抓取，此句【推断】） | 小图标 |
| 按任务建目录（folder-per-task） | 直观 | 重命名/移动任务要搬文件；去重失效；同步时目录元数据噪音大 | 【观点】不推荐 |
| **内容寻址 blob（sha256 文件名）+ DB 引用** | 天然去重；写入即校验；不可变 ⇒ 可随意复制/同步/缓存；GC 简单（按引用计数扫描） | 需要 GC 与孤儿清理 | 【观点】推荐，与 CouchDB `_attachments` 的"stub 引用 + 内容分离"同构（【证据】https://docs.couchdb.org/en/stable/api/document/common.html） |

【观点】目录布局建议（见第 9 节）：`attachments/ab/<sha256>` 用前两位散列分桶。

### 3.2 现有产品的限制（官方来源，本次可核实部分）

- OmniFocus：任务支持附件（图片/文件）属常见用法，但本次未读到官方手册附件章节正文 → **未核实**。
- Things：支持文章未提及附件功能 → 附件支持情况 **未核实**。
- Apple Reminders：附件/图片无公开文档 → **未核实**。
- Obsidian：「Default location for new attachments」设置（vault 根目录/当前文件夹/指定文件夹）为常见功能，本次未抓取帮助页正文 → **未核实**。
- Todoist：附件大小限制按套餐区分——官方帮助文章本次未能读取 → **未核实**。
- TickTick：附件大小限制 → **未核实**。

> 注：本次环境网络工具受限（见文末「未能核实」清单），以上产品限制请以官方帮助中心为准；**不要**据此表写代码。

### 3.3 Go 侧工具链

**哈希与校验**【证据/事实】：`crypto/sha256` 为标准库，无需第三方。

**缩略图**：
- `github.com/disintegration/imaging`：老牌纯 Go 图像库，**维护状态本次未能经 GitHub API 核实** → 未核实。【观点】社区普遍视其为"稳定但久未更新"。
- `golang.org/x/image`【事实】：Go 官方扩展仓库，含 draw/scaling 支持（https://pkg.go.dev/golang.org/x/image，本次未抓取正文）。【观点】生成缩略图可用 x/image/draw 足够，降低第三方依赖。
- 其余（nfnt/resize、h2non/bimg 等）未核实，不展开。

**SQLite 驱动（关键决策点）**：

| 驱动 | cgo？ | 维护状态（已核实） | 备注 |
|---|---|---|---|
| `modernc.org/sqlite` | **否**（「CGo-free port of the C SQLite3 library」） | pkg.go.dev 最近发布 2026-12-01；主仓库 gitlab.com/cznic/sqlite，GitHub 镜像 modernc-org/sqlite（https://pkg.go.dev/modernc.org/sqlite 、https://github.com/modernc-org/sqlite） | 文档自述注意事项：`modernc.org/libc` 依赖版本必须与其 go.mod 完全一致（「Fragile modernc.org/libc dependency」）；Linux 可选 OFD 锁与 fdatasync 开关 |
| `mattn/go-sqlite3` | **是**（README：「This package is a cgo package… set CGO_ENABLED=1 and have a gcc compiler present」） | 活跃：v1.14.55 于 2026-12-13 发布；安全政策仅支持 v1.14.x 线（https://github.com/mattn/go-sqlite3 、https://github.com/mattn/go-sqlite3/releases 、https://github.com/mattn/go-sqlite3/security） | DSN 支持 `_journal`（含 WAL）、`_synchronous` 等；SQLCipher 支持 PR #1109 仍 open（更新至 2026-07，https://github.com/mattn/go-sqlite3/pull/1109） |
| `ncruces/go-sqlite3` | 否（WASM/wasm2go，「Go and x/sys are the only required dependencies」） | 活跃（README/issue 追踪至 2024-2026）（https://github.com/ncruces/go-sqlite3） | 自述内存占用高于其他实现；提供 VFS 级加密（见第 5 节） |

**mygo 与 cgo**【证据】mygo README（https://github.com/egoist/mygo）与文档（https://github.com/egoist/mygo/blob/main/docs/getting-started.md 、https://github.com/egoist/mygo/blob/main/docs/README.md）：

- 「**Pure Go, no cgo**: build for every desktop from any machine.」/「MyGo uses no cgo, so there is no C toolchain to install, and any machine can compile the apps of every platform」——**宣称成立，一手文档核实**。
- 形态：窗口 = 系统 WebView（WKWebView/WebKitGTK/WebView2）跑 Web 前端，或 Go 写的 GPU 原生 UI（包 `ui`）；类型化 IPC（从 Go 生成 TS client）；桌面 API（菜单/托盘/对话框/自动更新等）；iOS/Android 支持；要求 Go 1.27+；web 前端模板还需 Bun。
- 状态：仓库 2026-09-26 创建，9041 stars，MIT；最新 release **v1.0.0-beta.18（2026-12-28）**——仍为 **beta**。
- 陷阱：npm 上存在同名的无关包 `mygo`，必须用 `mygo-cli`（https://github.com/egoist/mygo/blob/main/docs/cli.md）。

【结论/推断】mygo 的 no-cgo 路线 ⇒ **选 modernc.org/sqlite（或 ncruces）而非 mattn**；任何依赖 cgo 的存储/加密方案都会破坏"任意机器交叉编译"的卖点。

---

## 4. 现实可选的同步路线（按个人开发者实施难度排序）

### (a) Syncthing/网盘直接同步数据目录 —— 不安全，仅适合纯文件

【证据】SQLite 官方「How To Corrupt」列出的机制（https://www.sqlite.org/howtocorrupt.html）：

- 热日志（`-journal`/`-wal`）被移动/删除/改名后无法自动恢复；「Copying a database file without also copying its journal」列入损坏清单。
- 网络文件系统锁缺陷：「This is especially true of network filesystems and NFS in particular. If SQLite is used on a filesystem where the locking primitives contain bugs… database corruption might result.」

WAL 是否更糟？【证据】WAL 引入 `-wal`/`-shm` 两个旁路文件且 checkpoint 时机不可控；SQLite 论坛与 OmniFocus 帮助均把"网盘上放活库"列为禁区（OmniFocus 4 手册：「Using a file sharing service as a place to store your OmniFocus data can corrupt it」，https://support.omnigroup.com/documentation/omnifocus/universal/4.10.1/en/database/）。【推断】WAL 不是"修复"，而是增加必须整体搬移的文件数量。
【结论】路线 (a) 只适用于**纯文件数据**（markdown/org/附件 blob）；对 SQLite 数据库文件应视为禁忌。

### (b) 手动导出/导入（.zip 或 .sqlite + blobs）

【证据】数据库关闭状态下整体拷贝不存在热日志问题（howtocorrupt 的损坏机制都以"打开期间被第三方动文件"为前提）。【观点】最简单的 v2 过渡：`File → Export` 生成 `data.sqlite + attachments/` 的 zip，另一端导入时全量替换或询问合并。无冲突处理，靠人工。

### (c) WebDAV/S3 快照 + 按记录 LWW

【证据】模型与 OmniFocus 同构：「a server you choose keeps a copy of your database… compares your local data with what's on the server and updates each as needed」（OF4 手册）；传输用任意标准 WebDAV 即可自托管（OF3 手册）。【推断】Go 侧仅需 HTTP 客户端 + 每表 `updated_at`/`device_id`/墓碑即可实现"双向快照 + 记录级 LWW 合并"。风险：LWW 丢字段级并发编辑；时钟偏差需以设备 ID 兜底。

### (d) oplog 同步 + 微型自托管 Go 服务器

【证据】模式蓝本（见 2.1 Replicache/PowerSync）：客户端把变更作为有序 mutation（clientID + seq + op + args）推到服务器；服务器重放到权威库并记录每客户端高水位（lastMutationID / op id）；pull 用 cookie/checkpoint 拿增量补丁；本地未确认变更 rebase 到新状态上。【观点】个人规模所需的表与协议大致是：

```
-- 每设备本地
device(device_id TEXT PK, name, created_at)
outbox(seq INTEGER PRIMARY KEY AUTOINCREMENT,  -- 仅本机序
       entity_type TEXT, entity_id TEXT, op TEXT, payload TEXT, created_at)

-- 服务器（一个极小 Go HTTP 服务即可）
sync_op(op_id INTEGER PRIMARY KEY AUTOINCREMENT,
        device_id TEXT, entity_type TEXT, entity_id TEXT,
        op TEXT, payload TEXT, op_ts TEXT, received_at TEXT)
sync_cursor(device_id TEXT, peer_device TEXT, last_op_id INTEGER)  -- 或全局 version
blob_index(sha256 TEXT PK, size INTEGER, refcount INTEGER)
```

协议 = `POST /push`（按 seq 顺序的 op 批次）+ `GET /pull?since=<op_id|version>`（返回增量 op/补丁）+ 可选 SSE/WebSocket poke（Replicache「poke」概念，https://doc.replicache.dev/concepts/how-it-works）。【观点】冲突裁决在服务器 apply 时做（LWW 或提示人工）。

### (e) CRDT 路线

- **Loro**【证据】：官方入门页同时列出两个社区 Go 包：「loro-go Community-maintained Go package（aholstenson，UniFFI 包装 Rust 核心，**需 CGO**，内含预编译静态库，对应 Loro 1.13.6，API pre-1.0）」与「loro-go Community-maintained pure-Go package (no cgo)（Deln0r/loro-go）」（https://loro.dev/docs/tutorial/get_started 、https://github.com/aholstenson/loro-go 、https://github.com/Deln0r/loro-go）。Deln0r 版自述：纯 Go、零依赖、与 loro-crdt 1.17.1 字节兼容、v1.0 进入维护模式；**不含同步服务器/持久化**；已列明已知性能限制（长并发分支合并慢等）。【结论/推断】Go 用 CRDT 现实选项是 Loro（尤其 Deln0r 纯 Go 版），但等于把任务数据从关系表改成 CRDT 文档，范式转换成本高。【审计补注】Deln0r/loro-go 在 GitHub 仅 9★、2026-06-07 创建、单人维护（见 evidence-audit.md #14）——作为"可行路线"引用时须标注为极早期，不宜与 aholstenson 版并列作同等权重。
- **Automerge**：Rust 核心 + FFI；**是否存在可用的 Go 绑定本次未核实** → 未核实。
- **Yjs**：JS 生态（另有 Rust 移植 yrs 的说法，未核实）→ 对 Go 桌面应用不可直接用。【推断】
- **cr-sqlite（vlcn-io）**：SQLite CRDT 扩展；**当前维护状态/Go 使用情况未核实** → 未核实（曾以"活跃度存疑"广为社区讨论，本次未采信二手信息）。

### (f) git-backed 同步

【证据】Obsidian 官方帮助把 Git 列为同步方式之一，但注明「Git provides strong version control, but syncing isn't automatic. You must manually push and pull changes.」（https://obsidian.md/help/sync-notes/）。Obsidian Git 插件 README（如何处理冲突）本次未读取 → 插件细节**未核实**。【推断】对结构化 SQLite + blob 的组合，git 只适合"导出的纯文本/快照文件"这一层，不适合直接管数据库文件（同 (a) 的风险）。

### 表 4-A：同步路线对比

| 路线 | 离线优先 | 冲突安全 | 附件处理 | solo 实施成本 | 外部依赖 | 风险 |
|---|---|---|---|---|---|---|
| (a) 网盘/Syncthing 直同步活库 | 是 | **差（会损坏库）** | 一并同步 | 极低（零代码） | 网盘/Syncthing | **数据损坏**（[SQLite 官方](https://www.sqlite.org/howtocorrupt.html)、[OmniFocus 官方](https://support.omnigroup.com/documentation/omnifocus/universal/4.10.1/en/database/)警告） |
| (b) 手动导出/导入 zip | 是 | 无（人工判断） | 打包在一起 | 低 | 无 | 忘记导出；覆盖丢数据 |
| (c) WebDAV/S3 快照 + 记录级 LWW | 是 | 中（记录级胜负，丢并发编辑） | blob 按需增量传 | 中 | 任一 WebDAV/S3（可自托管） | 时钟偏差；LWW 语义粗糙 |
| (d) oplog + 自写 Go 服务器 | 是 | 中高（显式冲突点，可自定裁决） | op 引用 hash，blob 带外传 | 中高 | 一台小服务器（VPS/家 NAS） | 协议边界情况（断线重放、幂等）需自测 |
| (e) CRDT（Loro） | 是 | 高（自动收敛） | blob 仍需带外 | 高（范式转换） | 无强制服务器（P2P 可） | 存储从 SQL 变 CRDT 文档；查询/迁移成本 |
| (f) git-backed | 是 | 高（文本）/差（二进制） | blob 进 LFS/裸仓 | 低中 | git 托管或自建 | 人工 push/pull；二进制冲突无用 |

---

## 5. 端到端加密（简）

- **OmniFocus（已核实范例）**：加密在设备端完成后上传，服务器上保持加密态；可选独立 Encryption passphrase（丢失不可重置）；换任何同步目的地都保加密（https://support.omnigroup.com/documentation/omnifocus/universal/4.10.1/en/database/）。
- **Things**：宣称传输 + 静态加密，属服务器端加密而非端到端（文案未宣称 zero-knowledge）（https://culturedcode.com/things/cloud/）。
- **Obsidian Sync**：官方有「Security and privacy」帮助页，疑似提供密码保护/E2EE，**本次未读取正文 → 未核实**。
- **SQLCipher 现状（已核实）**：
  - `mattn/go-sqlite3` 的 SQLCipher 支持 PR #1109 仍 open（https://github.com/mattn/go-sqlite3/pull/1109）；
  - `ncruces/go-sqlite3`（纯 Go/WASM）维护者在 issue #55 说明上游移除 `SQLITE_HAS_CODEC` 后难以做 codec，建议需要"受审计的加密"买官方 SEE，并提供 **VFS 级加密**替代：`adiantum`/`xts` 加密 VFS（自述「strictly less secure」、XTS 为确定性加密、不防篡改）（https://github.com/ncruces/go-sqlite3/issues/55 、https://github.com/ncruces/go-sqlite3/blob/main/vfs/xts/README.md）；
  - `tosuke/go-sqlcipher`（2026-12-20 新建）仅**只读**打开既有 SQLCipher 库（https://github.com/tosuke/go-sqlcipher）；
  - 结论【推断】：纯 Go 全功能 SQLCipher 不可得；个人应用更务实的是**只加密附件 blob**（stdlib `crypto/aes` + GCM），或整体加密导出文件；SQLCipher 级全库加密仅在与 cgo 决裂的约束下不建议。

---

## 对比表汇总

| 维度 | 推荐（v1 就做） | 可推迟（v2+） | 依据 |
|---|---|---|---|
| 存储 | SQLite + WAL，modernc.org/sqlite | 换 Postgres/云库 | 第 2.1/3.3 节 |
| ID | TEXT UUID | 时间有序 UUID | 第 2.2 节 |
| 变更追踪 | `updated_at` + `device_id` + 墓碑；预留 outbox 表 | 完整 oplog/服务器 | 第 2.3 节 |
| 附件 | sha256 blob 目录 + DB 元数据行 | 缩略图缓存、远端 blob 服务 | 第 3.1 节 |
| 同步 | 无（设计不阻碍即可） | (c) WebDAV 快照 LWW → (d) oplog | 第 4 节 |
| 加密 | 不做 | blob 级 AES-GCM；E2EE 全库 | 第 5 节 |

---

## 未能核实清单

1. Things 是否支持任务附件（官方支持文章未提及）。
2. OmniFocus 官方手册中附件（attachments）章节的具体限制。
3. Apple Reminders 的附件/图片能力（无公开技术文档）。
4. Todoist 附件大小限制（按套餐）——官方帮助文章未读取成功。
5. TickTick 附件大小限制。
6. Obsidian「Default location for new attachments」设置页正文。
7. Obsidian Sync 的冲突消解细节（Troubleshoot 页）与端到端加密细节（Security and privacy 页）。
8. Obsidian Git 插件 README 中对冲突的处理方式。
9. Vikunja 官方文档（REST API + CalDAV）正文。
10. Automerge 的 Go 绑定是否存在及状态。
11. cr-sqlite（vlcn-io）当前维护状态与 Go 使用情况。
12. `github.com/disintegration/imaging` 的维护状态（本环境无法调用 GitHub API/curl，搜索配额受限）。
13. SQLite `autoinc.html` 页正文（仅引用 URL，内容按常识表述并已标注【推断】）。
14. Things Cloud "consensus" 冲突算法的任何技术细节（官方未公开）。

（环境说明：本运行中 `fetch_content` 被禁用、curl/命令行不可用，`web_search` 的 Exa 免费配额多次 429；source_check 与搜索共用同一受限后端，一次调用失败后按规则改为直接核对一手来源，故部分条目仅能标注未核实。）

---

## 推荐路线（v1 → v2）

**v1（现在）**——只做三件事，全部为"同步就绪"设计：
1. SQLite（WAL）+ 现代驱动 modernc.org/sqlite（mygo no-cgo 约束决定）；从第一天启用版本化迁移（`schema_migrations` 表 + 编号 SQL 文件）。
2. schema 护栏一次性做对（见第 9 节 1–4 条）：UUID、时间戳、设备 ID、墓碑、outbox 表（可先不消费）。
3. 附件：sha256 内容寻址 blob + `attachments` 元数据表；缩略图可 v1.1 再做。

**v2（第一次同步）**——选路线 **(c) WebDAV/S3 快照 + 记录级 LWW**：
- 理由【观点】：(a) 不可行已证；(b) 不能日常用； 由 OmniFocus 验证过该模型且只需一个 dumb 服务器（甚至 S3 单桶）； (d) 的服务器与协议可以从 (c) 平滑长出来（先按表快照 diff，再升级为按 op 增量），Replicache 的 global-version 增量 pull 是现成蓝本； 附件因内容寻址而天然适配任何传输。
- 需要的 v1 铺垫仅是：`updated_at`/`device_id`/墓碑齐全 + blob 不可变。

**明确推迟**：完整 oplog 服务器 (d)、CRDT (e)、E2EE（第 5 节）、实时推送（v2 用手动/定时同步即可）、协作/共享。

---

## 对本项目的启示

> 1–9 条为【观点】（依据已在正文标注的一手来源），10–12 条为【证据】复述。

1. **主键**：所有同步候选表用 `id TEXT PRIMARY KEY`（应用生成 UUIDv4）；`INTEGER PRIMARY KEY AUTOINCREMENT` 只允许出现在纯本机表（如 `outbox.seq`）。
2. **审计列**：每张同步表统一加 `created_at TEXT NOT NULL`、`updated_at TEXT NOT NULL`、`updated_by_device_id TEXT NOT NULL`、`deleted INTEGER NOT NULL DEFAULT 0`、`deleted_at TEXT`；应用一律软删除，不做物理 DELETE（CouchDB 墓碑逻辑是删除可复制的先决条件，https://docs.couchdb.org/en/stable/api/document/common.html）。
3. **设备表**：`device(device_id TEXT PK, name TEXT, created_at TEXT)`；首次启动生成一次 UUID 持久保存；所有写路径填入当前 device_id。
4. **变更出口**：建 `outbox(seq INTEGER PRIMARY KEY AUTOINCREMENT, entity_type, entity_id, op, payload, created_at)`，v1 允许"只写不读"——PowerSync 的上传队列与 Replicache 的 push 都证明这是将来同步的最低公共设施（https://docs.powersync.com/architecture/client-architecture 、https://doc.replicache.dev/concepts/how-it-works）。
5. **附件表与目录**：`attachment(id TEXT PK, task_id TEXT, sha256 TEXT NOT NULL, size_bytes INTEGER NOT NULL, mime TEXT NOT NULL, original_name TEXT, created_at TEXT, updated_at TEXT, updated_by_device_id TEXT, deleted…)`；blob 落盘 `attachments/<sha256 前 2 位>/<sha256>`；**DB 内绝不存 BLOB 本体**；定期按引用扫描做 GC。
6. **任务/项目建模**：`project`（可完成、可归档）与 `area`（长期责任域，不"完成"）分表——这是 Things/OmniFocus 的领域概念映射（概念借鉴，【观点】）；`task(project_id NULL, parent_id NULL, …)` 支持项目内层级与长期任务；周期任务用 `repeat_rule TEXT`（建议存 RRULE 字符串）。
7. **数据库 PRAGMA**：启用 WAL + `busy_timeout`；关于 `synchronous`，官方 howtocorrupt 明言最大可靠性用默认 FULL（https://www.sqlite.org/howtocorrupt.html）——个人设备写入频率低，【观点】建议保守取 FULL（除非实测成为瓶颈）。
8. **物理布局红线**：数据目录（含 `db.sqlite`、`db.sqlite-wal`、`db.sqlite-shm`、`attachments/`）**永远不要放进 OneDrive/iCloud/Dropbox/Syncthing 管理的目录**；WSL 用户注意不要把数据放到 Windows 挂载的网盘路径下（风险机制见第 4(a) 节）。
9. **迁移策略**：`schema_migrations(version INTEGER PRIMARY KEY, applied_at TEXT)` + 嵌入式 SQL 文件按序执行；迁移只做加列/加表，重命名/删列推迟——同步系统上线后旧 op 可能引用旧结构。
10. **驱动选型（证据复述）**：mygo 官方宣称 no-cgo（https://github.com/egoist/mygo）→ 用 `modernc.org/sqlite`；若未来接受 cgo 再考虑 mattn（活跃、v1.14.55，https://github.com/mattn/go-sqlite3/releases）；ncruces（WASM）作为备选，注意其自述内存开销更高（https://github.com/ncruces/go-sqlite3）。
11. **框架风险（证据复述）**：mygo 为 beta（v1.0.0-beta.18，2026-12-28，仓库 2026-09-26 创建）；【观点】存储层用 `database/sql` 标准接口隔离框架，保留换框架/换 UI 层的退路；注意 npm 有同名无关包 `mygo`（https://github.com/egoist/mygo/blob/main/docs/cli.md）。
12. **冲突语义（证据复述 + 推断）**：v2 采用记录级 LWW 时，用 `updated_at`（ISO8601 UTC）为主键序、`device_id` 字典序为平局裁决；把"丢并发编辑"写成产品内可见行为（如冲突提示），这是 CouchDB 显式冲突列表与 LWW 隐式覆盖之间的折中（https://docs.couchdb.org/en/stable/replication/conflicts.html）。

---

## 附：来源取舍

**Kept（一手/官方，已读正文）**：Cultured Code 支持页与博客 ×4；Omni Group OF3/OF4 手册、WebDAVNav 文章；Obsidian 官方帮助（sync-notes、faq、switch、sync、vault-types）；SQLite howtocorrupt.html、wal.html；Apple CKRecord 及 creationDate/modificationDate 页（正文经 sosumi.ai/apple-docs 镜像读取，引用均指向 developer.apple.com 官方 URL）；CouchDB 官方文档 ×3；Replicache 官方文档 ×6（重点 how-it-works）；PowerSync 官方文档 ×6；modernc.org/sqlite（pkg.go.dev + GitHub）；mattn/go-sqlite3（README/releases/security/PR#1109）；mygo（README、docs/getting-started.md、docs/README.md、docs/cli.md、releases、pkg.go.dev、api.github.com 元数据）；loro.dev get_started、aholstenson/loro-go、Deln0r/loro-go；ncruces/go-sqlite3（README、issue#55、vfs/xts README）；tosuke/go-sqlcipher；hanzo.ai/sqlcipher（pkg.go.dev，用于解释 VFS 与 pager codec 差异）。

**Rejected/deprioritized**：qmetrics.net（第三方维护度统计，仅佐证不引用为事实）；deepwiki.com（AI 生成文档站，仅辅助定位）；swiftwithmayur.com、stackoverflow（二手问答，仅用于定位官方字段名）；Mastodon/论坛帖（非文档）。
