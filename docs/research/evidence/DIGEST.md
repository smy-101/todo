# Evidence digest — fetched by parent (bash curl / GitHub API) at 2026-12-29
Raw files in this directory (docs/research/evidence/). Excerpts below are verbatim lines from the fetched sources (grep -i -n with context).

## Claim 1 — mygo releases (GitHub API)
v1.0.0-beta.18  published=2026-12-28T19:01:42Z  prerelease=false  name=MyGo 1.0.0-beta.18
v1.0.0-beta.17  published=2026-12-26T20:42:53Z  prerelease=false  name=MyGo 1.0.0-beta.17
v1.0.0-beta.16  published=2026-12-25T00:44:05Z  prerelease=false  name=MyGo 1.0.0-beta.16
v1.0.0-beta.15  published=2026-12-22T23:27:40Z  prerelease=false  name=MyGo 1.0.0-beta.15
v1.0.0-beta.14  published=2026-12-17T19:24:32Z  prerelease=false  name=MyGo 1.0.0-beta.14
v1.0.0-beta.13  published=2026-12-13T16:13:44Z  prerelease=false  name=MyGo 1.0.0-beta.13

## Claim 1/4 — mygo 1.0 beta blog: date + Linux backend
10:MyGo 1.0 is in beta, with native UI rebuilt on views that run once and signals, frames up to hundreds of times faster than 0.11, and Linux on GTK 4 and Vulkan.
11:PublishedDec 4, 2026
17:desktop apps in Go: one small binary for macOS, Windows and Linux, whose
24:times. Around it, Linux moves to GTK 4 with a Vulkan renderer, and
325:## Linux on GTK 4 and Vulkan
327:MyGo 1.0 moves Linux from GTK 3 and WebKitGTK 4.1 to GTK 4.14 and
328:WebKitGTK 6.0, and gives native UI on Linux a renderer of its own:
329:Vulkan, on a par with Metal on macOS and Direct3D 11 on Windows. Like the
330:rest of MyGo, none of it uses cgo. GTK, Vulkan and the kernel are reached
331:through purego and system calls, so Linux builds still cross-compile from
334:A Vulkan renderer. Its shaders are compiled to SPIR-V ahead of time
341:as a DMA-BUF, with no copy through memory. On Linux 6.0 and later its
346:One GPU driver per app. MyGo has GTK draw with its own Vulkan
347:renderer and leaves GDK's OpenGL off, so an app loads the GPU's Vulkan

## Claim 2 — mygo docs/ui/input.md: IME
58:  `PointerEvent.pressure`. `Time` is when the sample was taken,
60:  compare it with the pointer's other samples, not with the time of day.
68:  `PointerCancel` has no time, pressure or angles.
213:  input method composed, runs before what the tap clicks, as a mouse's
505:## Input methods, clipboard and URLs
507:`TextInput` and `TextArea` connect to the system's input methods (IME)

## Claim 3 — mygo docs: Reorder / OnFileDrop / SetFileDropEnabled / GlobalShortcut / NewTray / millions
97:## Reordering a list
99:`ListElement.Reorder` lets the user drag a [list](list.md)'s rows to
110:	Reorder(func(rows []int, to int) {
307:`Reorder` ([list](list.md#moving-rows), [table](table.md), [grid
/home/shimy/workspace/todo/.scratch/audit-evidence/03_mygo_frontend.md:535:and Go, with `win.OnFileDrop`. The page's own drag and drop keeps working:
/home/shimy/workspace/todo/.scratch/audit-evidence/03_mygo_menus.md:544:are dragged over it or away, and the icon highlights meanwhile; `OnFileDrop`
542:`Tray.SetFileDropEnabled(true)` lets users drop files from Finder onto the icon
1030:err := mygo.GlobalShortcut.Register("CmdOrCtrl+Shift+Space", func() {
1059:err := mygo.GlobalShortcut.RegisterWith("CmdOrCtrl+Alt+.", mygo.GlobalShortcutOptions{
/home/shimy/workspace/todo/.scratch/audit-evidence/03_mygo_menus.md:417:	tray, err := mygo.NewTray(mygo.TrayOptions{
/home/shimy/workspace/todo/.scratch/audit-evidence/03_mygo_menus.md:488:tray, err := mygo.NewTray(mygo.TrayOptions{Icon: icon, MonospacedTitle: true})
/home/shimy/workspace/todo/.scratch/audit-evidence/03_mygo_menus.md:516:tray, _ := mygo.NewTray(mygo.TrayOptions{ID: "status", Icon: icon, Removable: true})
6:view, and a couple beyond each edge, so a list of millions of rows costs as
7:much as one of a hundred.
50:  measurement — the cheapest option for lists of millions of rows.

## Claim 4 — mygo cgo claims (docs/README.md, getting-started.md)
/home/shimy/workspace/todo/.scratch/audit-evidence/04_mygo_docs_README.md:104:  Swift, Kotlin, Rust or Zig, without cgo, for the frameworks and views of
/home/shimy/workspace/todo/.scratch/audit-evidence/04_mygo_docs_README.md:164:  and atomic transactions, without cgo.
/home/shimy/workspace/todo/.scratch/audit-evidence/04_mygo_docs_README.md:191:- [Audio Capture](plugins/audiocapture.md): zero-cgo microphone and system
/home/shimy/workspace/todo/.scratch/audit-evidence/04_mygo_docs_README.md:210:cgo, so there is no C toolchain to install, and any machine can compile the
/home/shimy/workspace/todo/.scratch/audit-evidence/04_mygo_getting-started.md:206:MyGo needs no cgo, so any machine builds for every platform:
--- docs rendering backend statements:
/home/shimy/workspace/todo/.scratch/audit-evidence/04_mygo_docs_README.md:7:  macOS, WebKitGTK on Linux, WebView2 on Windows) instead of a bundled
/home/shimy/workspace/todo/.scratch/audit-evidence/04_mygo_docs_README.md:217:| macOS 13 or later | nothing: WKWebView is part of macOS | nothing: they draw with Metal |
/home/shimy/workspace/todo/.scratch/audit-evidence/04_mygo_docs_README.md:218:| Linux (x64, arm64) | GTK 4.14 or later and WebKitGTK 6.0: `libwebkitgtk-6.0-4` on Debian and Ubuntu, `webkitgtk6.0` on Fedora, `webkitgtk-6.0` on Arch Linux | GTK 4.14 or later alone: they draw with Vulkan, or on the CPU without a Vulkan driver |
/home/shimy/workspace/todo/.scratch/audit-evidence/04_mygo_docs_README.md:219:| Windows 10 and 11 (x64, arm64) | the [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/), which Windows 11 includes | nothing: they draw with Direct3D 11 |
/home/shimy/workspace/todo/.scratch/audit-evidence/04_mygo_docs_README.md:221:An app whose windows all show native UI needs neither WebKitGTK nor the
/home/shimy/workspace/todo/.scratch/audit-evidence/04_mygo_docs_README.md:224:On Linux, MyGo turns WebKitGTK's DMA-BUF renderer off unless the app opts
/home/shimy/workspace/todo/.scratch/audit-evidence/04_mygo_getting-started.md:14:- on Linux, GTK 4.14 or later and WebKitGTK 6.0, e.g.
/home/shimy/workspace/todo/.scratch/audit-evidence/04_mygo_getting-started.md:15:  `sudo apt install libwebkitgtk-6.0-4` on Debian and Ubuntu;

## Claim 5 — Wails v3.0.0 release body (feature lines)
**Wails v3 is here.** Build desktop and mobile applications with Go and the web frontend you already know, using each platform's native WebView instead of a bundled browser.
v3 is a ground-up rework of Wails. Applications, windows, services, events and platform features are now explicit objects you create and talk to directly, so multiple windows, system trays and background services are a normal part of the model rather than workarounds. It has been nearly four years since the first v3 alpha in January 2023. Thank you to everyone who tested, reported, translated, reviewed and contributed along the way.
Wails v3 requires **Go 1.26 or newer**. We recommend Go 1.26.10 or 1.27.3 (or later), which include a `crypto/x509` security fix. Run `wails3 doctor` at any time to check your setup.
- **System tray.** Tray icons with menus, light and dark icons, macOS template icons, and the option to attach a window to the tray icon.
- **Menus.** Application menus, context menus (including from HTML with WML attributes) and tray menus, all updatable at runtime.
- **Frameless and custom windows.** Frameless windows with native corners and shadows, custom title bars, drag regions and translucency, including **native Liquid Glass on macOS 26** with a fallback on earlier versions.
- **Notifications.** Native desktop notifications with actions.
- **Keyboard shortcuts.** Window and application key bindings and **global shortcuts**; on macOS, letter accelerators follow the labelled key on AZERTY, QWERTZ, Dvorak and other layouts.
  - file drag and drop, plus HTML drag and drop;
  - a per-window **permissions** map for the camera, microphone, geolocation and notifications.
- **iOS and Android (experimental).** The same `main.go` and frontend can run on mobile. Try it and tell us what you find; it isn't yet covered by the stability promise.
- **Cross-compilation**, with platform guides for building on and for every desktop target.
- Update `github.com/klauspost/compress` to 1.18.7 (GHSA-259r-337f-4rfw) and `golang.org/x/image` to 0.45.0, and build with Go 1.26.10 to pick up the `crypto/x509` fix (GO-2026-6809)

## Claim 7 — Fyne v2.8.0 release body (headline lines)
published 2026-07-11T20:47:09Z
## New Contributors
--- first 12 lines:
Our v2.8.0 release is huge! Lots of new canvas objects, Scheduled Notifications, Linux Wayland testing of Accessibility. 
Also enhanced Form and RichText capabilities, more hardware acceleration and more APIs than we can count.

## Added

* New canvas objects: ArbitraryPolygon, BezierCurve, Blur, Ellipse & Shader (and NewShaderAnimation)
* Hardware accelerated shadow support for various canvas elements
* Add scheduled notifications API
* Adding Required support to FormItem and Validation to Form
* New RichText types and Markdown support to load tables, checkboxes & strikethrough
* Adding accessibility support (currently off by default, use -tags accessibility to test)
* New support for working with secondary monitors (for fullscreen additional content)

## Claim 8 — modernc.org/sqlite README/doc.go performance notes
/home/shimy/workspace/todo/.scratch/audit-evidence/08_modernc_doc.go:108:// The transpiled SQLite core runs slower than the same C compiled natively.
/home/shimy/workspace/todo/.scratch/audit-evidence/08_modernc_doc.go:109:// The gap is in CPU-bound work: the bytecode interpreter loop, b-tree page
/home/shimy/workspace/todo/.scratch/audit-evidence/08_modernc_doc.go:111:// system either way. The ratios below are CPU time per query, measured in
/home/shimy/workspace/todo/.scratch/audit-evidence/08_modernc_doc.go:118://	Unindexed ORDER BY ... LIMIT 100 over 584k rows of 23 columns      2.0x
/home/shimy/workspace/todo/.scratch/audit-evidence/08_modernc_doc.go:119://	GROUP BY aggregate over the same table                             1.9x
/home/shimy/workspace/todo/.scratch/audit-evidence/08_modernc_doc.go:120://	Correlated subquery walking an index with text comparisons         1.3x
/home/shimy/workspace/todo/.scratch/audit-evidence/08_modernc_doc.go:126:// SQLite, so a query that is slow in C is slower here by the ratio above and
/home/shimy/workspace/todo/.scratch/audit-evidence/08_modernc_doc.go:129:// USE TEMP B-TREE and index the columns that ORDER BY, GROUP BY and WHERE use.
/home/shimy/workspace/todo/.scratch/audit-evidence/08_modernc_doc.go:140:// vectorized memmove, and the three workloads above went from 3.0x, 2.2x and
/home/shimy/workspace/todo/.scratch/audit-evidence/08_modernc_doc.go:147:// a CPU profile taken with runtime/pprof attributes time to the transpiled

## Claim 9 — Microsoft To Do retirement page
1:Moving from Microsoft To Do to Microsoft Planner | Microsoft Support
126:Windows
253:Planner Quick Start
282:Use Planner
290:To Do vs. Planner
291:Moving from Microsoft To Do to Microsoft Planner
294:Use custom fields in Microsoft Planner
295:Filter tasks by keyword in Microsoft Planner
296:Use Goals View Microsoft Planner
297:Use Capacity View in Microsoft Planner
298:Use Custom Templates Microsoft Planner
299:Use Task Details Side Pane Microsoft Planner
302:Use connected plans in Microsoft Planner 
315:## Moving from Microsoft To Do to Microsoft Planner
319:Microsoft To Do is retiring. For work or school accounts, Microsoft Planner will be the destination for managing personal work tasks alongside assigned work. The updated My tasks experience begins rolling out in December 2026.
321:Microsoft To Do apps will retire on June 30, 2027. This includes To Do on the web, Windows, Mac, iOS, and Android, for both work or school accounts and personal Microsoft accounts.

## Claim 10 — GTD horizons
1:The 6 Horizons of Focus
54:36 Comments on The 6 Horizons of Focus® 
56:## The 6 Horizons of Focus®
58:David Allen discusses the 6 Horizons of Focus
60:Aside from the fact that the volume of what people need to organize is often light-years beyond what they imagine, there is much more to getting a grip on your “work” than most realize. Managing the flow of work can be approached from many altitudes, as there are many different levels of defining what your “work” really is. Whereas we may have some lower levels in control, there are often incomplete and unclear issues at higher levels that can and need to be addressed, to really get it all under control. And often there are issues about the nature and volume of work that cannot be resolved viewing it from an inappropriate level. We have roughly categorized “work” into six levels, or horizons of focus.
68:Horizon 1: Projects
72:Horizon 2: Areas of focus and accountability
76:Horizon 3: One- to two-year goals and objectives
80:Horizon 4: Three- to five-year vision
82:The goals and direction of the larger entity within which you operate heavily influence your job and your professional direction. Where is your company going to be, one to three years from now? How will that be affecting the scope and scale of your job, your department, and your division? What external factors (like technology) are influencing the changes? How is the definition and relationship with your customers going to be changing, etc.? Thinking at this level invariably surfaces some projects that need to be defined, and new action steps to move them forward.
84:Horizon 5: Purpose and principles
114:4. 6 month to 1 year desired outcomes

## Claim 11 — Things share sheet article
44:The Share Sheet is a feature made by Apple and is available in various places across the OS. It allows you to quickly create new to-dos that include links and text from other apps. Here’s how to enable it for Things:
62:If you share a file from Finder to Things, the file itself won’t be attached to the to-do. Instead, Things creates a link to where that file lives on your Mac. To access a file from another device, store it in a cloud-based service like Dropbox, then add the file’s URL to the notes of your to-do.
90:Not all apps support dragging content into Things, but some that do are Apple’s Mail, Safari, or Finder. If you want to see if it works for another app, just try it out!
94:If you drop a file from Finder to Things, the file itself won’t be attached to the to-do. Instead, Things creates a link to where that file lives on your Mac. To access a file from another device, store it in a cloud-based service like Dropbox, then add the file’s URL to the notes of your to-do.
102:If dropping content into Things doesn’t work, it might be because the content you’re trying to add is not supported. Things can only accept plain text as input, so dragging in files (photos, PDFs, etc.) won’t work.
108:Things allows you to convert your emails into to-dos. Simply send (or forward) an email to Things Cloud; a new to-do will appear in your Things Inbox with a link back to the original email.
116:On Mac, you can create to-dos while working in other apps by using Quick Entry. Additionally, you can enable Quick Entry’s Autofill option, which is capable of grabbing a link to a website, email, or file that you want to get back to later.
118:Quick Entry with Autofill captures links to the content you’re currently viewing. You can also immediately file to-dos into lists, even directly under headings.

## Claim 12 — OmniFocus database / WebDAV / encryption
/home/shimy/workspace/todo/.scratch/audit-evidence/12_omnifocus_database.txt:236:Advanced (WebDAV)
/home/shimy/workspace/todo/.scratch/audit-evidence/12_omnifocus_database.txt:420:## Encrypted Sync
/home/shimy/workspace/todo/.scratch/audit-evidence/12_omnifocus_database.txt:422:OmniFocus uses HTTPS to encrypt your data while communicating with sync servers that support it (including the Omni Sync Server). Additionally, all current OmniFocus databases set up to sync with remote servers are also encrypted prior to transit, and remain encrypted on the server.
/home/shimy/workspace/todo/.scratch/audit-evidence/12_omnifocus_database.txt:424:Encryption was introduced in
/home/shimy/workspace/todo/.scratch/audit-evidence/12_omnifocus_database.txt:429:Encryption is done by OmniFocus on your Mac, iPhone, iPad, or Apple Watch at the time the data is transmitted to the sync server. This means that regardless of the sync destination (Omni Sync Server or another Advanced (WebDAV) server), encryption-based security is preserved. Though your database is encrypted while on the server, OmniFocus doesn’t actively encrypt data while it is stored on your local device, instead deferring to any system-level encryption you have in place.
/home/shimy/workspace/todo/.scratch/audit-evidence/12_omnifocus_database.txt:431:Technical details of the encryption scheme for OmniFocus can be found in this forum post.
/home/shimy/workspace/todo/.scratch/audit-evidence/12_omnifocus_database.txt:433:## Setting a Separate Encryption Passphrase
/home/shimy/workspace/todo/.scratch/audit-evidence/12_omnifocus_database.txt:435:By default, OmniFocus encrypts your database on the server using the password you chose when setting up your sync account. When selecting the Encryption row of Sync Settings, the resulting view will confirm Encryption active and Passwords are linked. For an extra layer of security, you can use a distinct encryption passphrase by clicking or tapping Change Passphrase.
/home/shimy/workspace/todo/.scratch/audit-evidence/12_omnifocus_database.txt:437:When you click Change Passphrase, you are prompted to enter a new passphrase, which will be used to encrypt your database on the server. After setting a new encryption passphrase the Encryption settings will update to read Passwords are distinct. You can link them again by clicking Link Passwords, and entering your current encryption passphrase, or change the encryption passphrase to something new using Change Passphrase.
/home/shimy/workspace/todo/.scratch/audit-evidence/12_omnifocus_database.txt:439:If you change the encryption passphrase on one device, all the other devices that you are syncing will prompt you to enter the new passphrase, before that device can receive further updates from the server. This is to guarantee that your end-to-end encryption remains secure across all devices.
/home/shimy/workspace/todo/.scratch/audit-evidence/12_omnifocus_database.txt:475:Encryption
/home/shimy/workspace/todo/.scratch/audit-evidence/12_omnifocus_database.txt:480:but it is not possible to reset your encryption phrase,
/home/shimy/workspace/todo/.scratch/audit-evidence/12_omnifocus_database.txt:500:Advanced (WebDAV)
/home/shimy/workspace/todo/.scratch/audit-evidence/12_omnifocus_database.txt:513:Encryption
/home/shimy/workspace/todo/.scratch/audit-evidence/12_omnifocus_database.txt:568:## Sync: Advanced (WebDAV)
/home/shimy/workspace/todo/.scratch/audit-evidence/12_omnifocus_database.txt:574:you can configure OmniFocus to sync using another WebDAV server.

## Claim 13 — Linear cycles
86:Cycles are time-boxed periods where a team works on completing a pre-defined set of work. When enabled, Linear automatically creates upcoming cycles for your team. Unlike sprints, cycles are not tied to releases. 
90:Configure cycles under Team settings → Workflows → Cycles. Turn on the toggle for Enable cycles. Required settings will show up in the cycle setting flow with defaults. You can always edit cycle configurations in the future.
96:In the Each cycle lasts field, select the number of weeks you want each cycle to last. Cycles can last anywhere from 1-8 weeks. Cycles follow a repeating schedule rather than being configured one by one. Teams choose a shared duration and start day, and can adjust individual future cycles later if needed. The goal of cycles having repeated intervals is to help you avoid the busywork associated with optimizing cycle timing and instead focus on shipping.
102:## Starting day of the week⁠
104:Since cycles occur in regular intervals, you’ll choose a specific day of the week for your cycles to start. Cycles begin at 12:00 AM on the chosen day based on the timezone configured in Team Settings > General.
108:Select the number of future cycles to create so your team can assign issues to future cycles. The maximum number of future cycles that can be created is 15.
112:When disabling the Cycles feature, the current cycle will be marked as completed and upcoming cycles will be removed. Any completed cycle data will be preserved for reference. You can choose to reenable cycles at any stage in the future.
118:In cases where a future cycle should deviate from the schedule, its start and end dates may be moved through the overflow menu on that cycle.
145:## Issues rollover⁠
147:Cycles run on an automated schedule to reduce unnecessary date math and help create routine. This rollover behavior applies to unfinished issues already assigned to the closing cycle. It is separate from the Started and Completed issue automations below, which assign issues without a cycle. Open issues generally roll over automatically, but issues moved to backlog, triage, canceled, or completed during cooldown are not carried into the next cycle. There is no way to keep unfinished issues in a closed cycle. If you forget to update an issue before the cycle ends, completed issues can still be moved over to the previous cycle.
151:Auto-adding issues to a cycle helps to ensure all your work is captured by a cycle. You have the option to auto-add any Started or Completed issues that do not have a cycle assigned into the current cycle. If the team is in a cooldown period, completed issues without a cycle are attributed to the previous cycle. Started issues without a cycle are automatically added to the next cycle when the corresponding automation is enabled.
170:The graph displays the progress you’ve made in your cycle. Cycle graphs autogenerate once a cycle has begun and update automatically as work in the cycle changes.

## Claim 14 — Loro get_started Go packages
98:loro-go Community-maintained Go package
100:loro-go Community-maintained pure-Go package (no cgo)
304:Loro is a pure library and does not handle network protocols or storage mechanisms. It is your responsibility to manage the storage and transmission of the binary data exported by Loro.

## Claim 15 — mattn PR 1109 (GitHub API)
{"number":1109,"state":"open","merged":false,"title":"Add support for SQLCipher","updated":"2026-07-01T02:40:05Z"}

## Claim 16 — SQLite howtocorrupt
47:1.3. Deleting a hot journal
49:1.4. Mispairing database files and hot journals 
61:2.5. Unlinking or renaming a database file while in use
200:## 1.3. Deleting a hot journal
211:or power failure. If the hot journal files are moved, deleted, or renamed
218:## 1.4. Mispairing database files and hot journals 
234:Copying a database file without also copying its journal.
236:Overwriting a database file with another without also
237:deleting any hot journal associated with the original database.
252:This is especially true of network filesystems and NFS in particular.
332:be selected for use in an application that has to run on an NFS filesystem
342:## 2.5. Unlinking or renaming a database file while in use
355:A similar problem occurs if a database file is renamed while it is
358:In other words, unlinking or renaming an open database file 

## SUPPLEMENT (fetched 06:11Z)

## Claim 7b — Fyne blog 'Fyne v2.8 released' (fyne.io/blog/2026/07/13/...)
chars=5335
37:This is our biggest release for some time - more than 1,000 commits from 39 contributors,
132:Huge thanks to the 39 contributors who made this release happen, and to everyone who reported

## Claim 9b — MS To Do page: lines 315-345 (personal accounts / export)
## Moving from Microsoft To Do to Microsoft Planner



Microsoft To Do is retiring. For work or school accounts, Microsoft Planner will be the destination for managing personal work tasks alongside assigned work. The updated My tasks experience begins rolling out in December 2026.

Microsoft To Do apps will retire on June 30, 2027. This includes To Do on the web, Windows, Mac, iOS, and Android, for both work or school accounts and personal Microsoft accounts.

The underlying To Do service, APIs, and related synchronization support will retire on separate, later timelines. We’ll communicate those dates and any required preparation separately.

This article explains what’s changing, what happens to existing tasks, and how to prepare.

Note for personal Microsoft accounts: To Do apps are also retiring for personal Microsoft accounts, including Microsoft 365 Personal and Family. Planner is not available for these accounts. Follow the personal-account preparation guidance below.

If you use both work and personal accounts, review the tasks and lists in each account separately.

## Updated My Tasks in Planner

Planner is available today for work or school accounts. The updated My tasks experience will begin rolling out in December 2026, making it easier to capture, organize, and focus on your private tasks.

Preview of the updated My tasks experience in Planner for the web. Design may change.

A simpler, list-first experience: Capture and manage your private tasks, with assigned work accessible in the separate Assigned to me view.

Focus and organize your work: Star tasks to help you focus. Organize tasks to suit how you work.

Personal tasks stored directly in a private Planner plan: Newly created private tasks in Planner will start to be stored in a Planner-backed private plan. Existing To Do tasks will not be migrated.

## What happens to existing tasks and lists?

Existing To Do tasks and lists will not migrate to Planner.

## Claim 12b — OmniFocus database page: file-sharing warning
236:Advanced (WebDAV)
429:Encryption is done by OmniFocus on your Mac, iPhone, iPad, or Apple Watch at the time the data is transmitted to the sync server. This means that regardless of the sync destination (Omni Sync Server or another Advanced (WebDAV) server), encryption-based security is preserved. Though your database is encrypted while on the server, OmniFocus doesn’t actively encrypt data while it is stored on your local device, instead deferring to any system-level encryption you have in place.
500:Advanced (WebDAV)
568:## Sync: Advanced (WebDAV)
574:you can configure OmniFocus to sync using another WebDAV server.
580:OmniFocus sync is compatible with any WebDAV standards-compliant server,
593:## Cloud Storage and File Sharing
595:Though services such as Dropbox,
596:OneDrive,
597:and Google Drive
--- getting-synced (OF3) WebDAV lines:
185:Other WebDAV Options
209:The most straightforward sync option is our very own Omni Sync Server. It’s free, reliable, and supported by Omni’s ace support team. We take care of managing the servers so we are able to provide the best support possible, and help ensure your data is always available when you need it.
213:## Other WebDAV Options
215:Omni Sync Server is a great solution for most OmniFocus users. If your sync needs require that your data be kept completely within a system you control, you can alternatively configure OmniFocus to sync using another WebDAV server.
219:If you choose to go this route, OmniFocus sync is compatible with any WebDAV standards-compliant server, whether remote (there are many fine providers available) or hosted on your own Mac.
249:Encryption is done by OmniFocus on your Mac or iOS device at the time the data is transmitted to the sync server. This means that regardless of the sync destination (Omni Sync Server or another WebDAV server), encryption-based security is preserved. OmniFocus doesn’t actively encrypt data while in storage on your local device, instead deferring to any system-level encryption you have in place.

## Claim 4b — mygo docs/ui/README.md: renderer statements
6:once and uses little memory. MyGo draws it on the GPU, with Metal on macOS,
7:Direct3D 11 on Windows and OpenGL on Linux.
