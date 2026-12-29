# 08: Attachment：拖入 / 选择 / 粘贴、复制或链接、去重、缩略图、打开

**What to build:** 任务可以带附件：把文件从 Explorer 拖到任务行或详情区、用按钮选择文件、或直接粘贴图片。默认"复制入库"——文件复制到内容寻址目录（sha256 前两位分桶），原文件之后移动不受影响；可按附件切换为"仅链接"。重复添加同一内容只存一份。详情面板附件区显示名称、大小、模式标签，图片显示缩略图；点击用系统默认程序打开。单文件超过 50 MB 时提示但仍可添加。软删除任务时附件随之不可见，恢复任务时附件可用；彻底清除且引用清零后才删除 blob。

**Blocked by:** 05 Project 与 Subtask

**Status:** ready-for-agent

- [x] 拖入 / 选择 / 粘贴三种方式都能添加附件并出现在详情区
- [x] 同一文件添加两次：目录里只有一个 blob，两条附件记录
- [x] 仅链接模式不复制文件，打开时指向原位置；原文件不存在时给出提示
- [x] 图片显示缩略图；点击任意附件用系统默认程序打开
- [x] 超过 50 MB 的文件出现提示，确认后仍可添加
- [x] 软删除任务后附件不可见；恢复后可见；彻底清除后 blob 文件被删
- [x] core 测试：blob 落盘路径、去重、模式、级联与引用清零后的 GC；UI 测试：`tt.DropFiles` 添加附件

## Comments

### 2026-12-29 · agent：已实现

- `core`：新增 `Attachment`（`ID` / `TaskID` / `SHA256` / `SizeBytes` / `MIMEType` / `OriginalName` / `Mode` / `SourcePath` / 审计列，`Equal` 与 `IsImage`）、`AttachmentMode`（`AttachmentEmbedded` / `AttachmentLinked`）与 `NewAttachment`（`Path` 或 `Data` + `OriginalName` + `Mode` + `ConfirmLarge`）；`Deps` 新增 `AttachmentsDir`（不碰附件的既有测试可不填，需要目录的操作返回 `ErrAttachmentDirMissing`）。用例：`Attachments(ctx, taskID)`（只返回存活任务的存活附件，按创建顺序）、`AddAttachment`、`UpdateAttachmentMode`、`AttachmentPath`（embedded 返回 blob 路径，linked 返回原路径，文件缺失返回 `ErrAttachmentMissing`）、`AttachmentThumbnail(ctx, id, maxSide)`（默认最长边 128，`golang.org/x/image/draw` 的 `CatmullRom.Scale` 生成 PNG 并放大保护/保持比例，内存按 `sha256:maxSide` 缓存）。embedded 流式算 sha256 后复制到 `<AttachmentsDir>/<sha256 前两位>/<sha256>`（临时文件 + rename 原子落盘），同内容只存一个 blob、每条 Attachment 仍各自有 id/task_id/名称等记录；linked 只记录绝对 `source_path` 不复制；`source_path` 对 embedded 也记录原始位置，因此 embedded ↔ linked 可以双向切换（切 linked 需原文件仍在；切 embedded 优先复用已有 blob，否则复制原文件）。MIME 先按扩展名再按内容探测并去掉 charset 参数。单文件严格大于 50 MB（`AttachmentSizeWarningThreshold = 50 MB`）且未带 `ConfirmLarge` 时返回 `ErrAttachmentTooLarge` 且不落记录/不写 blob；确认后照常添加。粘贴图片走 `Data`（默认名 `粘贴图片.png`），以 embedded 入库。
- 软删除与 GC：`DeleteTask` 在同一事务里级联软删其存活附件（`deleted` / `deleted_at` / outbox 与任务同一时间），`RestoreTask` 只带回与任务 `deleted_at` 相同的附件；`PurgeTask` 在物理删除任务时同事务物理删除其全部附件记录（含此前已软删的），随后按 `sha256` 统计 `attachment` 表剩余记录数（含 Trash 中可恢复的记录），引用清零才删除 blob 与空分桶目录，另有引用（含 Trash 中的记录）则保留。Project 级联软删/恢复沿用既有事务，附件可见性随之变化；对级联删除的 Project 任务执行 Purge 同样触发引用清零 GC。`store/attachments.go` 新增附件持久化与 `DeleteTaskCascade` / `RestoreTaskCascade` / `PurgeTask` 事务与 outbox 记录；附件表在 `0001_init.sql` 已建齐，本次未新增迁移、未改已有迁移。
- `platform`（薄包装）：新增 `AttachmentHost`（`PickFiles` 包装 `mygo.Dialog.Open`，多选文件对话框；`ReadClipboardImage` 包装 `mygo.Clipboard.ReadImage` 返回 PNG，剪贴板无图返回 `ErrNoClipboardImage`；`OpenFile` 包装 `mygo.Shell.OpenPath` 用系统默认程序打开）。mygo v1.0.0-beta.18 已原生支持文件对话框、剪贴板图片（Windows 上由 mygo 自己把 DIB/BITMAP 转 PNG）与默认程序打开，因此没有另写 Windows 原生代码，Linux 可编译可测。
- `ui`：`Service` 接口补附件用例；`NewApp(svc, hosts ...AttachmentHost)` 兼容原有调用并可注入假 host。详情面板新增附件区：`添加附件` 按钮、`粘贴图片` 按钮、`仅链接（不复制文件）` 复选框（新文件添加时的模式选择）、空态 `暂无附件`；每个附件行显示名称、大小（B / KB / MB）、模式标签（`复制入库` / `仅链接`）、图片缩略图（64 px，`mui.DecodeBitmapScaled` 自 core 缩略图 PNG 生成）以及 `改为仅链接` / `改为复制入库` 切换按钮（粘贴图片无原路径时不显示切换）；点击整行调用 core 取路径再调 host `OpenFile`，原文件缺失时弹 `AlertDialog` 提示 `原文件不存在：…`。拖入：任务行 `ListRow.Element().OnFileDrop` 与详情面板 `OnFileDrop` 均接收 Explorer 文件，自动选中目标任务并刷新附件区。超过 50 MB 时 core 返回 `ErrAttachmentTooLarge`，UI 弹 `文件过大` 确认框（`仍然添加` / `取消`，多文件逐个确认），确认后带 `ConfirmLarge` 重试添加。另加 `Ctrl+V`（mygo `Cmd+V`）全局快捷键调用粘贴图片（文本框聚焦时由文本框自身先消费粘贴，不抢文本粘贴）。业务规则与 GC 均在 `core` / `store`，`ui` 只做适配。
- 测试：`core/attachment_test.go`（固定时钟、真 SQLite、`t.TempDir()`）覆盖 embedded blob 落盘路径与内容及原文件移动后仍可打开、同内容两次添加只有一个 blob 两条记录、linked 不复制且缺失原文件返回 `ErrAttachmentMissing`、模式双向切换（含复用已有 blob、无 blob 且原文件缺失的拒绝）、>50 MB 拒绝与 `ConfirmLarge` 后成功、粘贴数据入库与缩略图尺寸/像素/缓存、非图片与缺失源缩略图错误、任务软删/恢复的附件可见性、Purge 引用清零 GC 与共享 blob 保留、Trash 中引用保留、Project 级联删除/恢复可见性与 Purge GC、重开数据库持久、输入校验；`ui/attachments_test.go`（`ui.NewTester` + 真 SQLite/core + 假 `AttachmentHost`）覆盖任务行与详情区 `tt.DropFiles`、`添加附件` 按钮与 `粘贴图片` 按钮/Ctrl+V 及空剪贴板提示、名称/大小/模式标签与缩略图像素、点击打开调用 fake host 收到 blob 路径、>50 MB 提示后确认仍添加、仅链接模式缺失源提示与切换为复制入库后从 blob 打开、软删任务后附件消失与 core 恢复后重新显示。`go test -count=1 ./...`、`CGO_ENABLED=0 go test -count=1 ./...`、`go vet ./...`、`GOOS=windows GOARCH=amd64 go build ./...` 全部通过；`go list -deps ./core` 不含 mygo。Windows 上真实 Explorer 拖入、文件对话框与默认程序打开属票 14 手工清单。
