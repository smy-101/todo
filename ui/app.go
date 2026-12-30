package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

// Service is the part of core the shell calls. *core.Service satisfies it.
type Service interface {
	InboxWithCompleted(ctx context.Context) ([]core.Task, error)
	Today(ctx context.Context) ([]core.Task, error)
	TodayWithCompleted(ctx context.Context) ([]core.Task, error)
	ThisWeek(ctx context.Context) ([]core.TaskSection, error)
	ThisWeekWithCompleted(ctx context.Context) ([]core.TaskSection, error)
	ThisMonth(ctx context.Context) ([]core.TaskSection, error)
	ThisMonthWithCompleted(ctx context.Context) ([]core.TaskSection, error)
	Anytime(ctx context.Context) ([]core.Task, error)
	AnytimeWithCompleted(ctx context.Context) ([]core.Task, error)
	Upcoming(ctx context.Context) ([]core.TaskSection, error)
	UpcomingWithCompleted(ctx context.Context) ([]core.TaskSection, error)
	CustomRange(ctx context.Context, start, end string) ([]core.TaskSection, error)
	CustomRangeWithCompleted(ctx context.Context, start, end string) ([]core.TaskSection, error)
	CompletedByWeek(ctx context.Context) ([]core.TaskSection, error)
	SearchTasks(ctx context.Context, tasks []core.Task, query string) ([]core.Task, error)
	WeeklyReview(ctx context.Context) (core.WeeklyReview, error)
	TodayDate() string
	TaskOverdue(task core.Task) bool
	TaskPlannedOverdue(task core.Task) bool
	TaskDeadlineOverdue(task core.Task) bool
	CreateTask(ctx context.Context, in core.NewTask) (core.Task, error)
	UpdateTask(ctx context.Context, id string, patch core.TaskPatch) (core.Task, error)
	CompleteTask(ctx context.Context, id string) (core.Task, error)
	ReopenTask(ctx context.Context, id string) (core.Task, error)
	DeleteTask(ctx context.Context, id string) (core.Task, error)
	RestoreTask(ctx context.Context, id string) (core.Task, error)
	PurgeTask(ctx context.Context, id string) error
	Trash(ctx context.Context) ([]core.Task, error)
	Reschedule(ctx context.Context, id string, days int) (core.Task, error)
	RescheduleOverdueToToday(ctx context.Context) ([]core.Task, error)
	Rollover(ctx context.Context, id string, period core.RolloverPeriod) (core.Task, error)
	RolloverOverdue(ctx context.Context, period core.RolloverPeriod) ([]core.Task, error)
	RolloverAllOverdue(ctx context.Context) ([]core.Task, error)
	Settings(ctx context.Context) (core.Settings, error)
	SetWeekStart(ctx context.Context, weekStart core.WeekStart) (core.Settings, error)
	SetGlobalHotkey(ctx context.Context, accelerator string) (core.Settings, error)
	SetAutostart(ctx context.Context, enabled bool) (core.Settings, error)
	SetDeadlineNotify(ctx context.Context, enabled bool) (core.Settings, error)
	SetSidebarViews(ctx context.Context, ids []string) (core.Settings, error)
	AddCustomView(ctx context.Context, in core.NewCustomView) (core.Settings, error)
	UpdateCustomView(ctx context.Context, view core.CustomView) (core.Settings, error)
	DeleteCustomView(ctx context.Context, id string) (core.Settings, error)
	DueDeadlineNotifications(ctx context.Context) ([]core.Task, error)
	Backup(ctx context.Context, w io.Writer) error
	CopyDataTo(ctx context.Context, dir string) error
	PreviewQuickCapture(text string) core.QuickCapturePreview
	QuickCapture(ctx context.Context, text string) (core.Task, error)

	CreateProject(ctx context.Context, in core.NewProject) (core.Project, error)
	UpdateProject(ctx context.Context, id string, patch core.ProjectPatch) (core.Project, error)
	CompleteProject(ctx context.Context, id string) (core.Project, error)
	ArchiveProject(ctx context.Context, id string) (core.Project, error)
	DeleteProject(ctx context.Context, id string) (core.Project, error)
	RestoreProject(ctx context.Context, id string) (core.Project, error)
	PurgeProject(ctx context.Context, id string) error
	Projects(ctx context.Context) ([]core.Project, error)
	TrashProjects(ctx context.Context) ([]core.Project, error)
	ProjectTasks(ctx context.Context, projectID string) ([]core.Task, error)
	ProjectCanComplete(ctx context.Context, projectID string) (bool, error)
	ProjectDeadlineOverdue(project core.Project) bool
	ProjectForTask(ctx context.Context, taskID string) (core.Project, bool, error)
	Subtasks(ctx context.Context, taskID string) ([]core.Task, error)
	ParentTask(ctx context.Context, taskID string) (core.Task, bool, error)
	ParentsOf(ctx context.Context, tasks []core.Task) (map[string]core.Task, error)
	MoveTask(ctx context.Context, id string, parent core.TaskParent) (core.Task, error)
	ReorderTasks(ctx context.Context, parent core.TaskParent, orderedIDs []string) ([]core.Task, error)

	CreateGoal(ctx context.Context, in core.NewGoal) (core.Goal, error)
	UpdateGoal(ctx context.Context, id string, patch core.GoalPatch) (core.Goal, error)
	ArchiveGoal(ctx context.Context, id string) (core.Goal, error)
	UnarchiveGoal(ctx context.Context, id string) (core.Goal, error)
	DeleteGoal(ctx context.Context, id string) (core.Goal, error)
	RestoreGoal(ctx context.Context, id string) (core.Goal, error)
	PurgeGoal(ctx context.Context, id string) error
	RestoreAllFromTrash(ctx context.Context) error
	CanPurge(deletedAt *time.Time) bool
	Goals(ctx context.Context) ([]core.Goal, error)
	ArchivedGoals(ctx context.Context) ([]core.Goal, error)
	TrashGoals(ctx context.Context) ([]core.Goal, error)
	GoalProgress(ctx context.Context, goalID string) (core.GoalProgress, error)
	GoalExpired(goal core.Goal) bool
	GoalCheckInDue(goal core.Goal) bool
	GoalTasks(ctx context.Context, goalID string) ([]core.Task, error)
	GoalProjects(ctx context.Context, goalID string) ([]core.Project, error)
	GoalLogs(ctx context.Context, goalID string) ([]core.GoalLog, error)
	LogGoalText(ctx context.Context, goalID, text string) (core.GoalLog, error)
	DeleteGoalLog(ctx context.Context, id string) (core.GoalLog, error)
	GoalForTask(ctx context.Context, taskID string) (core.Goal, bool, error)

	Attachments(ctx context.Context, taskID string) ([]core.Attachment, error)
	AddAttachment(ctx context.Context, taskID string, in core.NewAttachment) (core.Attachment, error)
	UpdateAttachmentMode(ctx context.Context, id string, mode core.AttachmentMode) (core.Attachment, error)
	AttachmentPath(ctx context.Context, id string) (string, error)
	AttachmentThumbnail(ctx context.Context, id string, maxSide int) ([]byte, error)
}

const (
	viewInbox     = "inbox"
	viewToday     = "today"
	viewWeek      = "week"
	viewMonth     = "month"
	viewUpcoming  = "upcoming"
	viewAnytime   = "anytime"
	viewCompleted = "completed"
	viewReview    = "review"
	viewTrash     = "trash"
)

var viewKeys = [...]mui.Key{
	mui.Key1, mui.Key2, mui.Key3, mui.Key4, mui.Key5, mui.Key6, mui.Key7,
}

// fixedView is one of the app's fixed Views: its id, name, the shortcut
// that opens it and its icon.
type fixedView struct {
	id, label, shortcut string
	icon                *mui.SVG
}

// fixedViews are every View the sidebar can show, in the order it lists
// them. Inbox, Today and Upcoming show by default; the others are added
// from the 自定义视图 dialog.
var fixedViews = [...]fixedView{
	{viewInbox, "收件箱", "Ctrl+1", inboxIcon},
	{viewToday, "今天", "Ctrl+2", todayIcon},
	{viewWeek, "本周", "Ctrl+3", weekIcon},
	{viewMonth, "本月", "Ctrl+4", monthIcon},
	{viewUpcoming, "未来", "Ctrl+5", upcomingIcon},
	{viewAnytime, "随时", "Ctrl+6", anytimeIcon},
	{viewReview, "周回顾", "", reviewIcon},
	{viewCompleted, "已完成", "Ctrl+7", completedIcon},
	{viewTrash, "回收站", "", trashIcon},
}

func fixedViewByID(id string) (fixedView, bool) {
	for _, v := range fixedViews {
		if v.id == id {
			return v, true
		}
	}
	return fixedView{}, false
}

var viewIDs = [...]string{
	viewInbox, viewToday, viewWeek, viewMonth, viewUpcoming, viewAnytime, viewCompleted,
}

// The styles of the shell, from the tokens in theme.go.
var (
	pageStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Palette.Background),
	)
	listPaneStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(space4, space3),
		s.Gap(space3),
		s.Background(s.Palette.Background),
	)
	detailsPaneStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(space4),
		s.Gap(space2),
		s.Background(colorLayer),
	)
	// detailsBodyStyle scrolls the details when they are taller than the
	// panel.
	detailsBodyStyle = s.Of(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Overflow(s.Scroll),
		s.Gap(space2),
	)
	detailsTitleStyle     = s.Of(s.FontSize(fontSubtitle), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
	detailsTaskTitleStyle = s.Of(s.FontSize(fontSubtitle), s.FontWeight(s.Semibold), s.NoWrap(true))
	headerRowStyle        = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space3))
	headingStyle          = s.Of(s.FontSize(fontTitle), s.FontWeight(s.Bold), s.NoWrap(true))
	summaryStyle          = s.Of(s.FontSize(fontSmall), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
	summaryDangerStyle    = s.Of(s.FontSize(fontSmall), s.TextColor(s.Palette.Danger), s.NoWrap(true))
	mutedStyle            = s.Of(s.FontSize(fontCaption), s.TextColor(s.Palette.TextMuted))
	fieldRowStyle         = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space2), s.Width(s.Fill))
	fieldLabelStyle       = s.Of(s.FontSize(fontSmall), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
	emptyStyle            = s.Of(s.FontSize(fontSmall), s.TextColor(s.Palette.TextMuted), s.Padding(space3))
	listStyle             = s.Of(s.Grow(1), s.Height(0), s.MinHeight(120))
	// rowStyle is one Task row: a compact 32 DIP line with a quiet hover
	// fill, the selected row taking the soft accent from the list.
	rowStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(space1+2),
		s.Padding(space1, space1+2),
		s.Radius(radiusRow),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	// rowControlStyle is the 24 by 24 hit box of a Task row's controls: the
	// check box, the Subtask fold and the drag handle at the row's end.
	rowControlStyle = s.Of(
		s.Width(sizeRowControl),
		s.Height(sizeRowControl),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(radiusChip),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	// emptyStateStyle holds the hint and 新建任务 button an empty list shows.
	emptyStateStyle = s.Of(s.Width(s.Fill), s.Gap(space2))
	// taskRowStyle fills the row, so that its chips and actions line up at
	// the row's end, away from where a click on the row's middle lands.
	taskRowStyle  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1+2), s.Width(s.Fill))
	draftRowStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(space1+2),
		s.Padding(space1, space1+2),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Radius(radiusRow),
	)
	// emptyActionStyle is the 新建任务 button an empty list shows: a quiet
	// bordered button, so it reads as a button without taking the accent.
	emptyActionStyle = s.Of(
		quietButtonStyle,
		s.Height(32),
		s.Padding(0, space3),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Radius(radiusControl),
		s.FontSize(fontSmall),
		s.TextColor(s.Palette.Text),
		s.Align(s.Start),
	)
	// iconButtonStyle is a square button holding one icon or one sign, such
	// as the page header's search and more buttons.
	iconButtonStyle = s.Of(
		quietButtonStyle,
		s.Width(sizeIconButton),
		s.Height(sizeIconButton),
		s.Padding(0),
	)
	countBadgeStyle  = s.Of(s.FontWeight(s.Medium))
	dangerBadgeStyle = s.Of(
		dangerChipStyle,
		s.Padding(0, space1+2),
		s.FontSize(fontMicro),
	)
	// footerStyle is the bar along the window's bottom edge: the keyboard
	// help at its start and the settings at its end, on the sidebar's
	// layer with a hairline above.
	footerStyle = s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Padding(space1, space3),
		s.Background(colorLayer),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(s.Palette.Border),
	)
	// parentChipStyle names, on a Subtask's row in a View that does not
	// show its parent above it, the Task it belongs to.
	parentChipStyle = s.Of(
		chipStyle,
		s.TextColor(s.Palette.TextMuted),
		s.MaxWidth(180),
	)
)

// sizeIconButton is the side of an icon button.
const sizeIconButton float32 = 32

// sizeRowControl is the side of a 24 by 24 hit box around a Task row's
// controls.
const sizeRowControl float32 = 24

// App is the window's model: UI state in signals and every write going
// through core. It holds no business rules of its own.
type App struct {
	svc Service

	tasks         *mui.Signal[[]core.Task]
	sections      *mui.Signal[[]core.TaskSection]
	review        *mui.Signal[core.WeeklyReview]
	projects      *mui.Signal[[]core.Project]
	selected      *mui.Signal[string]
	showCompleted *mui.Signal[bool]
	// sidebarViews are the ids of the fixed Views the sidebar shows, in
	// sidebar order; viewToggles holds the 自定义视图 dialog's check boxes.
	// customViews are the user's own free-range dated Views, listed in the
	// sidebar after the fixed Views; the customForm* signals hold the date
	// range form of the 自定义视图 dialog.
	sidebarViews     *mui.Signal[[]string]
	customViews      *mui.Signal[[]core.CustomView]
	customViewsOpen  *mui.Signal[bool]
	viewToggles      map[string]*mui.Signal[bool]
	customFormID     *mui.Signal[string]
	customFormName   *mui.Signal[string]
	customFormRange  *mui.Signal[mui.DateRange]
	customFormError  *mui.Signal[string]
	detailsOpen      *mui.Signal[bool]
	creating         *mui.Signal[bool]
	draft            *mui.Signal[string]
	notes            *mui.Signal[string]
	view             *mui.Signal[string]
	searchOpen       *mui.Signal[bool]
	searchQuery      *mui.Signal[string]
	searchMatches    *mui.Signal[[]string]
	searchInput      mui.Element
	shortcutsOpen    *mui.Signal[bool]
	trashTasks       *mui.Signal[[]core.Task]
	trashProjects    *mui.Signal[[]core.Project]
	trashGoals       *mui.Signal[[]core.Goal]
	weekStart        *mui.Signal[string]
	repeatKind       *mui.Signal[string]
	repeatInterval   *mui.Signal[string]
	repeatDayOfMonth *mui.Signal[string]
	repeatWeekdays   [7]*mui.Signal[bool]
	list             *mui.ListElement[taskRowItem, string]
	// counts are the unfinished Tasks of the sidebar's fixed Views, for
	// their badges; see refreshCounts.
	counts *mui.Signal[viewCounts]

	sidebarWidth *mui.Signal[float32]
	detailsWidth *mui.Signal[float32]

	collapsed             *mui.Signal[[]string]
	selectedProject       *mui.Signal[string]
	creatingProject       *mui.Signal[bool]
	projectDraft          *mui.Signal[string]
	renamingProject       *mui.Signal[string]
	renamingDraft         *mui.Signal[string]
	completedProjectsOpen *mui.Signal[bool]
	completePrompt        *mui.Signal[bool]
	completePromptProject *mui.Signal[string]
	completePromptTitle   *mui.Signal[string]

	// lastDraggedTask names the Task a drag started in, so a drop target
	// taking a Reorder row drag can move that Task to a Project.
	lastDraggedTask string

	host               AttachmentHost
	attachments        *mui.Signal[[]core.Attachment]
	thumbnails         map[string]*mui.Bitmap
	linkNewAttachments *mui.Signal[bool]
	largePrompt        *mui.Signal[bool]
	largePromptName    *mui.Signal[string]
	pendingLarge       []pendingAttachment
	notice             *mui.Signal[bool]
	noticeTop          *mui.Signal[string]
	noticeMsg          *mui.Signal[string]

	// system is the OS side of the settings window and Backup; nil leaves
	// those actions reporting that no host is configured.
	system         SystemHost
	settingsOpen   *mui.Signal[bool]
	settingsError  *mui.Signal[string]
	globalHotkey   *mui.Signal[mui.KeyShortcut]
	autostart      *mui.Signal[bool]
	deadlineNotify *mui.Signal[bool]
	// dataDir is the data directory shown read-only in the settings window.
	dataDir string
	// backupBusy is set while a Backup runs, so a second request does not
	// open another dialog. Main thread only.
	backupBusy bool
	// ctx is the main window's context, taken as its view is made.
	ctx *mui.Context

	goals             *mui.Signal[[]core.Goal]
	archivedGoals     *mui.Signal[[]core.Goal]
	archivedGoalsOpen *mui.Signal[bool]
	goalProgress      *mui.Signal[core.GoalProgress]
	goalLogs          *mui.Signal[[]core.GoalLog]
	goalProjects      *mui.Signal[[]core.Project]
	goalLogDraft      *mui.Signal[string]
	goalLogError      *mui.Signal[string]

	goalFormOpen    *mui.Signal[bool]
	goalFormID      *mui.Signal[string]
	goalFormTitle   *mui.Signal[string]
	goalFormMonth   *mui.Signal[string]
	goalFormValue   *mui.Signal[string]
	goalFormUnit    *mui.Signal[string]
	goalFormCadence *mui.Signal[string]
	goalFormError   *mui.Signal[string]

	selectedGoal        *mui.Signal[string]
	selectedProjectGoal *mui.Signal[string]

	// purgePrompt asks to confirm purging purgeTarget from the Trash.
	purgePrompt *mui.Signal[bool]
	purgeTarget purgeRequest

	// customDeletePrompt asks to confirm deleting customDeleteView, the
	// custom dated View named in the confirmation.
	customDeletePrompt *mui.Signal[bool]
	customDeleteView   core.CustomView

	// subtasks are the chosen Task's Subtasks, as the details panel lists
	// them; parentTask is the Task the chosen Task is a Subtask of, ""
	// when it is not one.
	subtasks   *mui.Signal[[]core.Task]
	parentTask *mui.Signal[core.Task]
	// parents maps a Subtask's id to the Task it belongs to, for the rows of
	// the current View whose parent is not itself in the list; see
	// loadParents.
	parents *mui.Signal[map[string]core.Task]

	// relocatePrompt asks to confirm copying the data set into relocateDir
	// and restarting from there; dataDirBusy is set while the copy runs.
	// Main thread only.
	relocatePrompt *mui.Signal[bool]
	relocateDir    string
	dataDirBusy    bool
}

// purgeRequest names what the Trash is asked to purge: a Task, a Project
// or a Goal and its title.
type purgeRequest struct {
	kind  string // "task", "project" or "goal"
	id    string
	title string
}

// NewApp builds the app over a core service and loads the Inbox and Projects.
// An optional AttachmentHost wires the OS side of Attachments (file dialog,
// clipboard image, default-app open); without one those actions report that
// no host is configured, so existing callers and tests keep working.
func NewApp(svc Service, hosts ...AttachmentHost) (*App, error) {
	if svc == nil {
		return nil, errors.New("ui: service is required")
	}
	ctx := context.Background()
	tasks, err := svc.InboxWithCompleted(ctx)
	if err != nil {
		return nil, fmt.Errorf("ui: load inbox: %w", err)
	}
	projects, err := svc.Projects(ctx)
	if err != nil {
		return nil, fmt.Errorf("ui: load projects: %w", err)
	}
	goals, err := svc.Goals(ctx)
	if err != nil {
		return nil, fmt.Errorf("ui: load goals: %w", err)
	}
	archivedGoals, err := svc.ArchivedGoals(ctx)
	if err != nil {
		return nil, fmt.Errorf("ui: load archived goals: %w", err)
	}
	settings, err := svc.Settings(ctx)
	if err != nil {
		return nil, fmt.Errorf("ui: load settings: %w", err)
	}
	var host AttachmentHost
	if len(hosts) > 0 {
		host = hosts[0]
	}
	a := &App{
		svc:                   svc,
		host:                  host,
		attachments:           mui.NewSignalFunc[[]core.Attachment](nil, attachmentsEqual),
		thumbnails:            map[string]*mui.Bitmap{},
		linkNewAttachments:    mui.NewSignal(false),
		largePrompt:           mui.NewSignal(false),
		largePromptName:       mui.NewSignal(""),
		notice:                mui.NewSignal(false),
		noticeTop:             mui.NewSignal(""),
		noticeMsg:             mui.NewSignal(""),
		settingsOpen:          mui.NewSignal(false),
		settingsError:         mui.NewSignal(""),
		globalHotkey:          mui.NewSignal(mui.KeyShortcut{}),
		autostart:             mui.NewSignal(settings.Autostart),
		deadlineNotify:        mui.NewSignal(settings.DeadlineNotify),
		tasks:                 mui.NewSignalFunc(tasks, tasksEqual),
		sections:              mui.NewSignalFunc[[]core.TaskSection](nil, sectionsEqual),
		review:                mui.NewSignalFunc(core.WeeklyReview{}, weeklyReviewEqual),
		projects:              mui.NewSignalFunc(projects, projectsEqual),
		goals:                 mui.NewSignalFunc(goals, goalsEqual),
		archivedGoals:         mui.NewSignalFunc(archivedGoals, goalsEqual),
		archivedGoalsOpen:     mui.NewSignal(false),
		goalProgress:          mui.NewSignalFunc(core.GoalProgress{}, func(a, b core.GoalProgress) bool { return a.Equal(b) }),
		goalLogs:              mui.NewSignalFunc(nil, goalLogsEqual),
		goalProjects:          mui.NewSignalFunc(nil, projectsEqual),
		goalLogDraft:          mui.NewSignal(""),
		goalLogError:          mui.NewSignal(""),
		goalFormOpen:          mui.NewSignal(false),
		goalFormID:            mui.NewSignal(""),
		goalFormTitle:         mui.NewSignal(""),
		goalFormMonth:         mui.NewSignal(""),
		goalFormValue:         mui.NewSignal(""),
		goalFormUnit:          mui.NewSignal(""),
		goalFormCadence:       mui.NewSignal(string(core.CheckinMonthly)),
		goalFormError:         mui.NewSignal(""),
		selectedGoal:          mui.NewSignal(""),
		selectedProjectGoal:   mui.NewSignal(""),
		selected:              mui.NewSignal(""),
		showCompleted:         mui.NewSignal(true),
		sidebarViews:          mui.NewSignalFunc(slices.Clone(settings.SidebarViews), slices.Equal),
		customViews:           mui.NewSignalFunc(slices.Clone(settings.CustomViews), slices.Equal),
		customViewsOpen:       mui.NewSignal(false),
		viewToggles:           map[string]*mui.Signal[bool]{},
		customFormID:          mui.NewSignal(""),
		customFormName:        mui.NewSignal(""),
		customFormRange:       mui.NewSignal(mui.DateRange{}),
		customFormError:       mui.NewSignal(""),
		customDeletePrompt:    mui.NewSignal(false),
		detailsOpen:           mui.NewSignal(true),
		creating:              mui.NewSignal(false),
		draft:                 mui.NewSignal(""),
		notes:                 mui.NewSignal(""),
		view:                  mui.NewSignal(viewInbox),
		searchOpen:            mui.NewSignal(false),
		searchQuery:           mui.NewSignal(""),
		searchMatches:         mui.NewSignalFunc([]string(nil), slices.Equal),
		shortcutsOpen:         mui.NewSignal(false),
		trashTasks:            mui.NewSignalFunc([]core.Task(nil), tasksEqual),
		trashProjects:         mui.NewSignalFunc([]core.Project(nil), projectsEqual),
		trashGoals:            mui.NewSignalFunc([]core.Goal(nil), goalsEqual),
		weekStart:             mui.NewSignal(string(settings.WeekStart)),
		repeatKind:            mui.NewSignal(repeatNone),
		repeatInterval:        mui.NewSignal(""),
		repeatDayOfMonth:      mui.NewSignal(""),
		list:                  nil,
		counts:                mui.NewSignalFunc(viewCounts{}, func(a, b viewCounts) bool { return a == b }),
		sidebarWidth:          mui.NewSignal[float32](200),
		detailsWidth:          mui.NewSignal[float32](300),
		collapsed:             mui.NewSignalFunc([]string{}, slices.Equal),
		selectedProject:       mui.NewSignal(""),
		creatingProject:       mui.NewSignal(false),
		projectDraft:          mui.NewSignal(""),
		renamingProject:       mui.NewSignal(""),
		renamingDraft:         mui.NewSignal(""),
		completedProjectsOpen: mui.NewSignal(false),
		completePrompt:        mui.NewSignal(false),
		completePromptProject: mui.NewSignal(""),
		completePromptTitle:   mui.NewSignal(""),
		purgePrompt:           mui.NewSignal(false),
		subtasks:              mui.NewSignalFunc(nil, tasksEqual),
		parentTask:            mui.NewSignalFunc(core.Task{}, func(a, b core.Task) bool { return a.Equal(b) }),
		parents:               mui.NewSignalFunc(map[string]core.Task{}, parentsEqual),
		relocatePrompt:        mui.NewSignal(false),
	}
	for i := range a.repeatWeekdays {
		a.repeatWeekdays[i] = mui.NewSignal(false)
	}
	for _, v := range fixedViews {
		a.viewToggles[v.id] = mui.NewSignal(slices.Contains(settings.SidebarViews, v.id))
	}
	// The sidebar counts the Inbox already loaded, and reads the other Views.
	a.refreshCounts(viewInbox, tasks, nil)
	return a, nil
}

// View is the window's view: the three-pane shell, in the app's light and
// dark themes, which follow the desktop's appearance.
func (a *App) View() {
	// Kept for what starts outside the window's handlers, as Backup and the
	// data directory picker, and needs to post its result back to them.
	a.ctx = mui.Current()
	useAppTheme(a.ctx)
	rows := mui.NewMemoFunc(a.visibleRows, rowItemsEqual)
	a.installShortcuts()
	mui.Watch(a.selected.Get, a.onSelectedChange)
	mui.Watch(a.notes.Get, func(text, _ string) { a.persistNotes(text) })
	mui.Watch(a.selectedProject.Get, func(projectID, _ string) { a.persistSelectedProject(projectID) })
	mui.Watch(a.selectedGoal.Get, func(goalID, _ string) { a.persistSelectedGoal(goalID) })
	mui.Watch(a.selectedProjectGoal.Get, func(goalID, _ string) { a.persistProjectGoal(goalID) })
	mui.Watch(a.view.Get, func(id, _ string) { a.loadView(id) })
	mui.Watch(a.searchQuery.Get, func(query, _ string) { a.refreshSearch(query) })

	mui.Column().Style(pageStyle).Children(func() {
		mui.Split(a.sidebarWidth, a.sidebarPane, func() {
			mui.Split(a.detailsWidth, func() { a.listPane(rows) }, a.detailsPane).
				Second().
				Collapsed(func() bool { return !a.detailsOpen.Get() }).
				Limits(mui.SplitLimits{FirstMin: 360, SecondMin: 240}).
				Label("详情面板宽度").
				Style(s.Width(s.Fill), s.Height(s.Fill))
		}).
			Limits(mui.SplitLimits{FirstMin: 160, FirstMax: 280}).
			Label("侧栏宽度").
			// The panes take the room the footer along the bottom edge leaves.
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		a.windowFooter()
		a.completeProjectPrompt()
		a.attachmentDialogs()
		a.noticeDialog()
		a.goalFormDialog()
		a.customViewsDialog()
		a.customDeleteConfirmDialog()
		a.settingsDialog()
		a.relocateDialog()
		a.shortcutsDialog()
		a.purgeConfirmDialog()
	})
}

// windowFooter is the bar along the window's bottom edge, under the three
// panes: the keyboard help at its start and, at the far end, the settings,
// where the menu bar's 文件 menu stood before. Both are also keys (? and
// Ctrl+,).
func (a *App) windowFooter() {
	mui.Row().Style(footerStyle).Label("底部栏").Children(func() {
		mui.Button("快捷键").
			Tooltip("快捷键 · ?").
			OnClick(a.toggleShortcuts).
			Style(quietButtonStyle)
		mui.Spacer()
		mui.Button("").Label("设置").Tooltip("设置 · Ctrl+,").
			OnClick(a.OpenSettings).
			Style(iconButtonStyle).
			Children(func() { mui.Icon(settingsIcon).Style(s.Width(16), s.Height(16)) })
	})
}

func (a *App) installShortcuts() {
	mui.Shortcut(0, mui.KeyEnter, a.startCreating)
	mui.Shortcut(0, mui.KeySpace, a.completeSelected)
	mui.Shortcut(0, mui.KeyDelete, a.deleteSelected)
	mui.Shortcut(mui.Cmd, mui.KeyE, a.editSelected)
	mui.Shortcut(mui.Cmd, mui.KeyF, a.openSearch)
	mui.Shortcut(mui.Cmd, mui.KeyComma, a.OpenSettings)
	mui.Shortcut(mui.Cmd|mui.Alt, mui.KeyB, a.Backup)
	mui.Shortcut(mui.Shift, mui.KeySlash, a.toggleShortcuts)
	mui.Shortcut(0, mui.KeyEscape, a.closeSearch)
	mui.Shortcut(mui.Cmd, mui.KeyV, a.pasteImage)
	mui.Shortcut(mui.Cmd, mui.KeyRight, func() { a.rescheduleSelected(1) })
	mui.Shortcut(mui.Cmd, mui.KeyLeft, func() { a.rescheduleSelected(-1) })
	// Alt+Up and Alt+Down move the chosen Task among its siblings without
	// dragging, as the row's menu does.
	mui.Shortcut(mui.Alt, mui.KeyUp, func() { a.nudgeSelected(-1) })
	mui.Shortcut(mui.Alt, mui.KeyDown, func() { a.nudgeSelected(1) })
	for i, id := range viewIDs {
		key := viewKeys[i]
		mui.Shortcut(mui.Cmd, key, func() { a.selectView(id) })
	}
}

func (a *App) selectView(id string) {
	switch id {
	case viewInbox, viewToday, viewWeek, viewMonth, viewUpcoming, viewAnytime, viewCompleted, viewReview, viewTrash:
	default:
		if customID, ok := customViewIDFromView(id); ok {
			if _, exists := a.customViewByID(customID); !exists {
				return
			}
		} else {
			return
		}
	}
	if a.view.Peek() == id {
		return
	}
	a.view.Set(id)
}

func (a *App) sidebarPane() {
	mui.Sidebar(a.view, func() {
		views := mui.NewMemoFunc(func() []string { return a.sidebarViews.Get() }, slices.Equal)
		mui.SidebarSectionWith("视图", nil, mui.SidebarSectionOptions{
			Action: &mui.SidebarAction{
				Icon:    plusIcon,
				Label:   "自定义视图",
				OnClick: a.openCustomViews,
			},
		}, func() {
			mui.For(views, func(id string) string { return id }, func(id string) {
				if v, ok := fixedViewByID(id); ok {
					a.viewItem(v.id, v.icon, v.label, v.shortcut)
				}
			})
			mui.For(a.customViews, func(v core.CustomView) string { return customViewID(v.ID) }, a.customViewItem)
		})
		mui.SidebarSectionWith("目标", nil, mui.SidebarSectionOptions{
			Action: &mui.SidebarAction{
				Label:   "新建目标",
				OnClick: a.startCreatingGoal,
			},
		}, a.goalSection)
		mui.SidebarSectionWith("项目", nil, mui.SidebarSectionOptions{
			Action: &mui.SidebarAction{
				Label:   "新建项目",
				OnClick: a.startCreatingProject,
			},
		}, a.projectSection)
	}).Label("侧栏").Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(colorLayer))
}

// viewItem is one fixed View of the sidebar: its icon, its name, a tooltip
// naming its shortcut, and the count of its unfinished Tasks when it has
// any (Today also its Overdue count). The icon is made here rather than
// given to ui.SidebarItem, which would color it in the accent's text color
// over the accent once chosen; the chosen look is quietChosen's.
func (a *App) viewItem(id string, icon *mui.SVG, label, shortcut string) {
	item := mui.SidebarItem(id, nil, label)
	if shortcut != "" {
		item.Tooltip(label + " · " + shortcut)
	}
	item.Children(func() {
		a.sidebarIcon(icon, id)
		switch id {
		case viewInbox:
			a.countBadge(func(c viewCounts) int { return c.Inbox })
		case viewToday:
			a.countBadge(func(c viewCounts) int { return c.Today })
			mui.Show(func() bool { return a.counts.Get().TodayOverdue > 0 }, func() {
				mui.Badge(func() string { return strconv.Itoa(a.counts.Get().TodayOverdue) + " 逾期" }).
					Label("逾期的任务").
					Style(dangerBadgeStyle)
			})
		case viewWeek:
			a.countBadge(func(c viewCounts) int { return c.Week })
		case viewMonth:
			a.countBadge(func(c viewCounts) int { return c.Month })
		case viewUpcoming:
			a.countBadge(func(c viewCounts) int { return c.Upcoming })
		case viewAnytime:
			a.countBadge(func(c viewCounts) int { return c.Anytime })
		}
	})
	a.quietChosen(item, id)
}

// sidebarIcon is a sidebar item's line icon, placed before its label: muted
// like secondary text, in the accent while the item is chosen. It only
// decorates: the item is named by its label, as assistive technology reads
// it.
func (a *App) sidebarIcon(icon *mui.SVG, id string) {
	mui.Icon(icon).Style(
		s.Order(-1), s.Width(16), s.Height(16),
		s.Dynamic(func() s.Attr {
			if a.view.Get() == id {
				return s.TextColor(colorAccentOnSoft)
			}
			return s.TextColor(s.Palette.TextMuted)
		}),
	)
}

// quietChosen gives a sidebar item the app's quiet chosen look over
// ui.SidebarItem's own, which fills the chosen item with the accent while
// the sidebar has the focus and with SurfacePressed otherwise. It changes
// colors alone: the item still chooses by click and by the sidebar's keys
// as before, and assistive technology still reads it as the selected one.
func (a *App) quietChosen(item mui.Element, id string) {
	item.Style(s.Dynamic(func() s.Attr {
		if a.view.Get() != id {
			return s.Attr{}
		}
		return sidebarChosenLook
	}))
}

// countBadge shows n while it is above zero.
func (a *App) countBadge(n func(viewCounts) int) {
	mui.Show(func() bool { return n(a.counts.Get()) > 0 }, func() {
		mui.Badge(func() string { return strconv.Itoa(n(a.counts.Get())) }).Style(countBadgeStyle)
	})
}

// viewCounts are the unfinished Tasks of the sidebar's fixed Views, as
// core lists them; zero for a View whose count could not be read is kept
// at its last value rather than shown wrong (refreshCounts).
type viewCounts struct {
	Inbox, Today, TodayOverdue, Week, Month, Upcoming, Anytime int
}

// refreshCounts reads the counts of the sidebar's fixed Views from core.
// loaded names the View whose Tasks or sections tasks hold, so that View
// is counted from what is loaded rather than read again; a View core
// cannot list keeps its last count, as a wrong number is worse than a
// stale one.
func (a *App) refreshCounts(loaded string, tasks []core.Task, sections []core.TaskSection) {
	ctx := context.Background()
	c := a.counts.Peek()
	if loaded == viewInbox {
		c.Inbox = countUnfinished(tasks)
	} else if inbox, err := a.svc.InboxWithCompleted(ctx); err == nil {
		c.Inbox = countUnfinished(inbox)
	} else {
		log.Printf("ui: count inbox: %v", err)
	}
	if loaded == viewToday {
		c.Today, c.TodayOverdue = countOverdue(tasks, a.svc.TaskOverdue)
	} else if today, err := a.svc.Today(ctx); err == nil {
		c.Today, c.TodayOverdue = countOverdue(today, a.svc.TaskOverdue)
	} else {
		log.Printf("ui: count today: %v", err)
	}
	if loaded == viewWeek {
		c.Week = countSections(sections)
	} else if week, err := a.svc.ThisWeek(ctx); err == nil {
		c.Week = countSections(week)
	} else {
		log.Printf("ui: count this week: %v", err)
	}
	if loaded == viewMonth {
		c.Month = countSections(sections)
	} else if month, err := a.svc.ThisMonth(ctx); err == nil {
		c.Month = countSections(month)
	} else {
		log.Printf("ui: count this month: %v", err)
	}
	if loaded == viewUpcoming {
		c.Upcoming = countSections(sections)
	} else if upcoming, err := a.svc.Upcoming(ctx); err == nil {
		c.Upcoming = countSections(upcoming)
	} else {
		log.Printf("ui: count upcoming: %v", err)
	}
	if loaded == viewAnytime {
		c.Anytime = countUnfinished(tasks)
	} else if anytime, err := a.svc.Anytime(ctx); err == nil {
		c.Anytime = countUnfinished(anytime)
	} else {
		log.Printf("ui: count anytime: %v", err)
	}
	a.counts.Set(c)
}

func countUnfinished(tasks []core.Task) int {
	n := 0
	for _, task := range tasks {
		if task.CompletedAt == nil {
			n++
		}
	}
	return n
}

func countOverdue(tasks []core.Task, overdue func(core.Task) bool) (total, overdueCount int) {
	for _, task := range tasks {
		if task.CompletedAt != nil {
			continue
		}
		total++
		if overdue(task) {
			overdueCount++
		}
	}
	return total, overdueCount
}

func countSections(sections []core.TaskSection) int {
	n := 0
	for _, section := range sections {
		n += countUnfinished(section.Tasks)
	}
	return n
}

func countAllSections(sections []core.TaskSection) int {
	n := 0
	for _, section := range sections {
		n += len(section.Tasks)
	}
	return n
}

func (a *App) listPane(rows *mui.Memo[[]taskRowItem]) {
	mui.Column().Style(listPaneStyle).Children(func() {
		a.pageHeader()
		mui.Show(func() bool { return a.view.Get() == viewReview }, func() {
			a.reviewPane()
		}, func() {
			mui.Show(func() bool { return a.view.Get() == viewTrash }, func() {
				a.trashPane()
			}, func() {
				goalIDs := mui.NewMemoFunc(func() []string {
					if id, ok := goalIDFromView(a.view.Get()); ok {
						return []string{id}
					}
					return nil
				}, slices.Equal)
				mui.For(goalIDs, func(id string) string { return id }, a.goalDetail)
				// The empty state and the inline draft row sit above the list,
				// in the flow, so neither can overlap the first Task's row.
				mui.Show(func() bool { return len(rows.Get()) == 0 && !a.creating.Get() }, func() {
					mui.Column().Style(emptyStateStyle).Children(func() {
						mui.Text(func() string { return a.emptyListText() }).Style(emptyStyle)
						// Where a Task can be created, the empty state offers the
						// button too, not just the key.
						mui.Show(func() bool { return canCreateIn(a.view.Get()) }, func() {
							mui.Button("新建任务").OnClick(a.startCreating).Style(emptyActionStyle)
						})
					})
				})
				mui.Show(a.creating, func() {
					mui.Row().Style(draftRowStyle).Children(func() {
						// The check box's 24 by 24 hit box, so the typed title lines
						// up with the titles below it.
						mui.Box().Style(rowControlStyle).Children(func() {
							mui.Box().Style(
								s.Width(16),
								s.Height(16),
								s.Radius(8),
								s.BorderWidth(1.5),
								s.BorderColor(s.Palette.Border),
							)
						})
						mui.TextInput(a.draft).
							Placeholder("新任务标题").
							OnSubmit(a.commitDraft).
							OnFocusLeave(a.commitDraft).
							Label("新任务标题").
							AutoFocus().
							Style(s.Grow(1))
					})
				})
				list := mui.List(rows, func(item taskRowItem) string { return item.key() }, a.taskRow).
					Select(a.selected).
					RowLabel(func(item taskRowItem) string {
						if item.Header != "" {
							return item.Header
						}
						return item.Task.Title
					}).
					RowStyle(rowStyle).
					Header(func(item taskRowItem) bool { return item.Header != "" }).
					OnActivate(func(item taskRowItem) {
						if item.Header == "" {
							a.list.EditChosen()
						}
					}).
					Reorder(a.reorderRows).
					SelectionColor(colorAccentSoft).
					Label("任务列表").
					Style(listStyle)
				// Enter creates a new row even while the list has focus; OnActivate is
				// left to the double-click that edits the title in place.
				list.OnKey(func(ev mui.KeyEvent) bool {
					if ev.Key == mui.KeyEnter && ev.Mods == 0 {
						a.startCreating()
						return true
					}
					return false
				})
				a.list = list
			})
		})
	})
}

// pageHeader is the head of the list pane: the View's title and a count
// summary at its start, the new Task's button, the search, the details
// toggle (while the details are hidden) and the more menu at its end; under
// it, for a Project, the Project's Deadline and Goal.
func (a *App) pageHeader() {
	mui.Row().Style(headerRowStyle).Children(func() {
		mui.Text(func() string { return a.viewHeading() }).Style(headingStyle)
		a.viewSummary()
		mui.Spacer()
		// The new Task's button, for the Views a Task can be created in; Enter
		// does the same.
		mui.Show(func() bool { return canCreateIn(a.view.Get()) }, func() {
			mui.Button("").Label("新建任务").Tooltip("新建任务 · Enter").
				OnClick(a.startCreating).
				Style(iconButtonStyle).
				Children(func() { mui.Icon(plusIcon).Style(s.Width(16), s.Height(16)) })
		})
		mui.Button("").Label("搜索当前列表").Tooltip("搜索当前列表 · Ctrl+F").
			OnClick(a.openSearch).
			Style(iconButtonStyle).
			Children(func() { mui.Icon(searchIcon).Style(s.Width(16), s.Height(16)) })
		a.searchBox()
		// The details panel has its own 隐藏详情 in its title row; here a
		// 显示详情 only while it is hidden, when the list has the room.
		mui.Show(func() bool { return !a.detailsOpen.Get() }, func() {
			mui.Button("显示详情").OnClick(func() { a.detailsOpen.Set(true) }).Style(quietButtonStyle)
		})
		a.moreMenu()
	})
	currentProject := mui.NewMemoFunc(func() []string {
		if id, ok := projectIDFromView(a.view.Get()); ok {
			return []string{id}
		}
		return nil
	}, slices.Equal)
	mui.For(currentProject, func(id string) string { return id }, func(id string) {
		mui.Row().Style(fieldRowStyle).Children(func() {
			a.projectDeadlineField(id)
			mui.Text("所属目标").Style(fieldLabelStyle)
			a.projectGoalSelect(id)
		})
	})
}

// canCreateIn reports whether a new Task can be created in view: every
// View that lists Tasks, but the Completed, the Weekly Review and the
// Trash, which only show what happened.
func canCreateIn(view string) bool {
	switch view {
	case viewCompleted, viewReview, viewTrash:
		return false
	}
	return true
}

// viewSummary is the sentence after the heading: how many Tasks the View
// shows and, where any is Overdue, how many, in the Danger color. The
// counts are a memo: the heading's row reads them as they change.
func (a *App) viewSummary() {
	parts := mui.NewMemoFunc(a.summaryParts, summaryPartsEqual)
	mui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1)).Children(func() {
		mui.For(parts, func(part summaryPart) string { return part.key }, func(part summaryPart) {
			style := summaryStyle
			if part.danger {
				style = summaryDangerStyle
			}
			mui.Text(part.text).Style(style)
		})
	})
}

// summaryPart is one count of the heading's summary; a separator is the
// dot between two counts.
type summaryPart struct {
	key    string
	text   string
	danger bool
}

func summaryPartsEqual(a, b []summaryPart) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// summaryParts counts the Tasks of the current View from what it loaded:
// its unfinished Tasks, its Overdue ones, and for the Weekly Review and
// the Trash what each holds; the counts are separated by dots.
func (a *App) summaryParts() []summaryPart {
	view := a.view.Get()
	var parts []summaryPart
	countTasks := func(tasks []core.Task) {
		total, overdue := 0, 0
		for _, task := range tasks {
			if task.CompletedAt != nil {
				continue
			}
			total++
			if a.svc.TaskOverdue(task) {
				overdue++
			}
		}
		if total > 0 {
			parts = append(parts, summaryPart{text: fmt.Sprintf("%d 项", total)})
		}
		if overdue > 0 {
			parts = append(parts, summaryPart{text: fmt.Sprintf("%d 逾期", overdue), danger: true})
		}
	}
	switch view {
	case viewReview:
		review := a.review.Get()
		if completed := len(flattenSections(review.Completed)); completed > 0 {
			parts = append(parts, summaryPart{text: fmt.Sprintf("完成 %d", completed)})
		}
		if n := len(review.Overdue); n > 0 {
			parts = append(parts, summaryPart{text: fmt.Sprintf("逾期 %d", n), danger: true})
		}
		if n := countUnfinished(flattenSections(review.NextWeek)); n > 0 {
			parts = append(parts, summaryPart{text: fmt.Sprintf("下周 %d", n)})
		}
	case viewTrash:
		if n := len(a.trashTasks.Get()) + len(a.trashProjects.Get()) + len(a.trashGoals.Get()); n > 0 {
			parts = append(parts, summaryPart{text: fmt.Sprintf("%d 项", n)})
		}
	case viewWeek, viewMonth, viewUpcoming:
		countTasks(flattenSections(a.sections.Get()))
	case viewCompleted:
		if n := countAllSections(a.sections.Get()); n > 0 {
			parts = append(parts, summaryPart{text: fmt.Sprintf("%d 项", n)})
		}
	default:
		if _, ok := customViewIDFromView(view); ok {
			countTasks(flattenSections(a.sections.Get()))
		} else {
			countTasks(a.tasks.Get())
		}
	}
	withDots := make([]summaryPart, 0, 2*len(parts))
	for i, part := range parts {
		if i > 0 {
			withDots = append(withDots, summaryPart{key: fmt.Sprintf("sep%d", i), text: "·"})
		}
		part.key = fmt.Sprintf("part%d", i)
		withDots = append(withDots, part)
	}
	return withDots
}

// moreMenu is the page header's "…" button: the actions of the current View
// that are not needed often enough to be buttons, each while it has
// something to act on.
func (a *App) moreMenu() {
	mui.Button("").Label("更多").Tooltip("更多操作").
		Menu(func(m *mui.Menu) {
			view := a.view.Peek()
			switch view {
			case viewToday:
				if n := len(a.overdueTasks()); n > 0 {
					m.Item("把逾期的改到今天").OnClick(a.rescheduleOverdueToToday)
				}
			case viewWeek, viewMonth:
				if a.hasOverdue() {
					m.Item(a.rolloverAllLabel()).OnClick(a.rolloverOverdue)
				}
			case viewReview:
				if a.reviewHasOverdue() {
					m.Item(a.rolloverAllLabel()).OnClick(a.rolloverOverdue)
				}
			}
			if view == viewTrash {
				if len(a.trashTasks.Peek())+len(a.trashProjects.Peek())+len(a.trashGoals.Peek()) > 0 {
					m.Item("全部恢复").OnClick(a.restoreAllFromTrash)
				}
				return
			}
			if view != viewReview && view != viewCompleted {
				m.Item("显示已完成").Checked(a.showCompleted.Peek()).OnClick(func() {
					a.showCompleted.Set(!a.showCompleted.Peek())
				})
			}
		}).
		Style(iconButtonStyle).
		Children(func() { mui.Text("…").Style(s.FontSize(fontBody), s.LineHeight(1)) })
}

// overdueTasks are the current View's unfinished Tasks that are Overdue.
func (a *App) overdueTasks() []core.Task {
	var out []core.Task
	for _, task := range a.tasks.Peek() {
		if task.CompletedAt == nil && a.svc.TaskOverdue(task) {
			out = append(out, task)
		}
	}
	return out
}

func (a *App) detailsPane() {
	selectedIDs := mui.NewMemoFunc(func() []string {
		if id := a.selected.Get(); id != "" {
			return []string{id}
		}
		return nil
	}, slices.Equal)
	mui.Column().
		Style(detailsPaneStyle).
		OnFileDrop(func(files []string) {
			if id := a.selected.Peek(); id != "" {
				a.addFilesToTask(id, files)
			}
		}).
		Children(func() {
			// The panel's title, with the button that hides it at its end.
			mui.Row().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center)).Children(func() {
				mui.Text("详情").Style(detailsTitleStyle, s.Grow(1))
				mui.Button("").Label("隐藏详情").Tooltip("隐藏详情").
					OnClick(func() { a.detailsOpen.Set(false) }).
					Style(iconButtonStyle).
					Children(func() { mui.Icon(closeIcon).Style(s.Width(16), s.Height(16)) })
			})
			mui.Column().Style(detailsBodyStyle).Children(func() {
				mui.Show(func() bool { return a.selected.Get() != "" }, func() {
					mui.For(selectedIDs, func(id string) string { return id }, a.taskDetails)
				}, func() {
					mui.Text("选择一个任务查看和编辑详情").Style(emptyStyle)
				})
			})
		})
}

// taskDetails is the details of the selected Task, in groups: its title,
// dates, belonging (its parent Task when it is a Subtask, its Project and
// Goal), Repeat Rule, Subtasks, Attachments and notes.
func (a *App) taskDetails(id string) {
	mui.Text(func() string {
		if task, ok := a.taskByID(id); ok {
			return task.Title
		}
		return ""
	}).Style(detailsTaskTitleStyle)
	a.detailGroup("日期", func() {
		mui.Row().Style(fieldRowStyle).Children(func() {
			a.dateField(id, datePlanned, "计划日")
			a.dateField(id, dateDeadline, "截止日")
		})
	})
	a.detailGroup("归属", func() {
		// A Subtask says which Task it is one of, here where it can be
		// edited; a View that lists it flat repeats it on its row.
		mui.Show(func() bool { return a.parentTask.Get().ID != "" }, func() {
			mui.Row().Style(fieldRowStyle).Children(func() {
				mui.Text("所属任务").Style(fieldLabelStyle)
				mui.Text(func() string { return a.parentTask.Get().Title }).Style(s.NoWrap(true))
			})
		})
		mui.Row().Style(fieldRowStyle).Children(func() {
			mui.Text("所属项目").Style(fieldLabelStyle)
			a.projectSelect()
		})
		mui.Row().Style(fieldRowStyle).Children(func() {
			mui.Text("所属目标").Style(fieldLabelStyle)
			a.goalSelect()
		})
	})
	a.detailGroup("重复", func() {
		a.repeatEditor()
		// The rule itself is said once, and only while there is one: the
		// select already says 不重复.
		mui.Show(func() bool { return a.repeatDescription(id) != repeatNoneDescription }, func() {
			mui.Text(func() string { return "重复：" + a.repeatDescription(id) }).Style(mutedStyle)
		})
	})
	a.detailGroup("子任务", func() {
		mui.Column().Style(s.Width(s.Fill), s.Gap(space1)).Children(func() {
			mui.For(a.subtasks, func(task core.Task) string { return task.ID }, a.subtaskRow)
			mui.Show(func() bool { return len(a.subtasks.Get()) == 0 }, func() {
				mui.Text("还没有子任务").Style(mutedStyle)
			})
		})
		subDraft := mui.NewSignal("")
		mui.TextInput(subDraft).
			Placeholder("添加子任务…").
			OnSubmit(func() { a.createSubtask(id, subDraft) }).
			Label("添加子任务").
			Style(s.Width(s.Fill))
	})
	a.detailGroup("附件", func() {
		a.attachmentsSection()
	})
	a.detailGroup("备注", func() {
		mui.TextArea(a.notes).
			Label("备注").
			Placeholder("添加备注…").
			Style(s.Width(s.Fill), s.MinHeight(120))
	})
}

// detailGroup is a titled group of the details panel: a small muted title
// over its content, set apart from the group before it by room alone.
func (a *App) detailGroup(title string, content func()) {
	mui.Text(title).Style(groupTitleStyle, s.Padding(space2, 0, 0, 0))
	mui.Column().Style(s.Width(s.Fill), s.Gap(space2)).Children(content)
}

// subtaskRow is one of the chosen Task's Subtasks in the details panel: a
// check box that completes it and its title, edited in place.
func (a *App) subtaskRow(task core.Task) {
	title := mui.NewSignal(task.Title)
	mui.Watch(title.Get, func(value, _ string) {
		if value == task.Title {
			return
		}
		if err := a.rename(task.ID, value); err != nil {
			title.Set(task.Title)
			return
		}
		a.reloadDetails()
	})
	mui.Row().Style(hoverRowStyle).Children(func() {
		a.taskCheck(task)
		mui.EditableText(title).
			Label(task.Title).
			Style(s.Grow(1), s.MinWidth(0), s.When(task.CompletedAt != nil,
				s.Strikethrough(true),
				s.TextColor(s.Palette.TextMuted),
			))
	})
}

func (a *App) onSelectedChange(id, _ string) {
	a.loadNotesFor(id, "")
	a.loadTaskProject(id, "")
	a.loadTaskGoal(id, "")
	a.loadRepeatFor(id)
	a.loadAttachments(id)
	a.loadSubtasks(id)
	a.loadParentTask(id)
}

// loadSubtasks reads the chosen Task's Subtasks for the details panel; none
// while nothing is chosen.
func (a *App) loadSubtasks(id string) {
	if id == "" {
		a.subtasks.Set(nil)
		return
	}
	tasks, err := a.svc.Subtasks(context.Background(), id)
	if err != nil {
		log.Printf("ui: load subtasks: %v", err)
		tasks = nil
	}
	a.subtasks.Set(tasks)
}

// loadParentTask reads the Task the chosen Task is a Subtask of, for the
// details panel; none while nothing is chosen or when it is not one.
func (a *App) loadParentTask(id string) {
	if id == "" {
		a.parentTask.Set(core.Task{})
		return
	}
	parent, ok, err := a.svc.ParentTask(context.Background(), id)
	if err != nil {
		log.Printf("ui: load parent task: %v", err)
		return
	}
	if !ok {
		parent = core.Task{}
	}
	a.parentTask.Set(parent)
}

// reloadDetails rereads what the details panel shows of the chosen Task
// besides its own fields: its Subtasks, its parent Task and its
// Attachments, after a write that may have changed them.
func (a *App) reloadDetails() {
	id := a.selected.Peek()
	a.loadSubtasks(id)
	a.loadParentTask(id)
	a.loadAttachments(id)
}

func (a *App) loadNotesFor(id, _ string) {
	if id == "" {
		a.notes.Set("")
		return
	}
	task, ok := a.taskByID(id)
	if !ok {
		a.notes.Set("")
		return
	}
	a.notes.Set(task.Notes)
}

func (a *App) persistNotes(text string) {
	id := a.selected.Peek()
	if id == "" {
		return
	}
	task, ok := a.taskByID(id)
	if !ok || task.Notes == text {
		return
	}
	updated, err := a.svc.UpdateTask(context.Background(), id, core.TaskPatch{Notes: &text})
	if err != nil {
		log.Printf("ui: update notes: %v", err)
		return
	}
	a.replaceTask(updated)
}

func (a *App) rename(id, title string) error {
	updated, err := a.svc.UpdateTask(context.Background(), id, core.TaskPatch{Title: &title})
	if err != nil {
		if !errors.Is(err, core.ErrEmptyTitle) {
			log.Printf("ui: update title: %v", err)
		}
		return err
	}
	a.replaceTask(updated)
	return nil
}

func (a *App) startCreating() {
	a.draft.Set("")
	a.creating.Set(true)
}

func (a *App) commitDraft() {
	if !a.creating.Peek() {
		return
	}
	text := a.draft.Peek()
	a.creating.Set(false)
	a.draft.Set("")
	parent := core.TaskParent{}
	if projectID, ok := projectIDFromView(a.view.Peek()); ok {
		parent = core.TaskParent{Type: core.ParentProject, ID: projectID}
	}
	if goalID, ok := goalIDFromView(a.view.Peek()); ok {
		parent = core.TaskParent{Type: core.ParentGoal, ID: goalID}
	}
	task, err := a.svc.CreateTask(context.Background(), core.NewTask{
		Title:       text,
		ParentType:  parent.Type,
		ParentID:    parent.ID,
		PlannedDate: a.draftPlannedDate(),
	})
	if err != nil {
		if !errors.Is(err, core.ErrEmptyTitle) {
			log.Printf("ui: create task: %v", err)
		}
		return
	}
	a.reload()
	a.selected.Set(task.ID)
	// A Task created in Anytime has no parent yet, so it belongs to the
	// Inbox; say so, as it would not show up where it was made.
	if a.view.Peek() == viewAnytime && parent.Type == "" {
		a.toast("已加入收件箱：归到项目、目标或主任务后才会出现在随时")
	}
}

// draftPlannedDate is the Planned Date a Task created in the current View
// starts with, so that it shows up where it was made rather than falling
// into the Inbox: a dated View gives its first day that is not past, today
// for Today, This Week and This Month and tomorrow for Upcoming. In the
// Inbox, a Project and a Goal the Task starts without a date.
func (a *App) draftPlannedDate() string {
	today := a.svc.TodayDate()
	view := a.view.Peek()
	switch view {
	case viewToday, viewWeek, viewMonth:
		return today
	case viewUpcoming:
		return dayOffset(today, 1)
	}
	// A Task made in a custom dated View starts on the day of its range the
	// View is showing: today while today is in range, else the range's
	// first day, so that it stays in the View it was made in.
	if customID, ok := customViewIDFromView(view); ok {
		if custom, exists := a.customViewByID(customID); exists {
			if today >= custom.Start && today <= custom.End {
				return today
			}
			return custom.Start
		}
	}
	return ""
}

// createSubtask adds a Subtask under parentID with the typed title. The
// Subtask takes its parent's Planned Date, so it shows in the same dated
// Views as its parent; it is chosen, so the panel now shows it.
func (a *App) createSubtask(parentID string, draft *mui.Signal[string]) {
	text := draft.Peek()
	draft.Set("")
	if text == "" {
		return
	}
	planned := ""
	if parent, ok := a.taskByID(parentID); ok {
		planned = parent.PlannedDate
	}
	task, err := a.svc.CreateTask(context.Background(), core.NewTask{
		Title:       text,
		ParentType:  core.ParentTask,
		ParentID:    parentID,
		PlannedDate: planned,
	})
	if err != nil {
		if !errors.Is(err, core.ErrEmptyTitle) {
			log.Printf("ui: create subtask: %v", err)
		}
		return
	}
	a.expandTask(parentID)
	a.reload()
	a.selected.Set(task.ID)
}

func (a *App) completeSelected() {
	id := a.selected.Peek()
	if id == "" {
		return
	}
	if task, ok := a.taskByID(id); ok && task.CompletedAt != nil {
		a.reopenTask(id)
		return
	}
	a.completeTask(id)
}

func (a *App) deleteSelected() {
	a.deleteTask(a.selected.Peek())
}

// reload reads the current View from core again after a write, and the
// sidebar's counts with it, reusing what the View loaded where it can; what
// the details panel shows of the chosen Task besides its own fields is
// reread too.
func (a *App) reload() {
	a.loadView(a.view.Peek())
	a.refreshCounts(a.view.Peek(), a.tasks.Peek(), a.sections.Peek())
	a.reloadDetails()
}

// Reload refreshes the main window's current View from core, for a write
// made outside the window such as Quick Capture.
func (a *App) Reload() {
	a.reload()
	a.reloadProjects()
	a.reloadGoals()
}

func (a *App) loadView(id string) {
	if id == viewReview {
		a.loadWeeklyReview()
		return
	}
	if id == viewTrash {
		a.sections.Set(nil)
		a.tasks.Set(nil)
		a.searchMatches.Set(nil)
		a.goalProgress.Set(core.GoalProgress{})
		a.goalLogs.Set(nil)
		a.goalProjects.Set(nil)
		a.selectedProjectGoal.Set("")
		a.selected.Set("")
		a.loadTrash()
		return
	}
	tasks, sections, err := a.viewTasks(id)
	if err != nil {
		log.Printf("ui: reload view %q: %v", id, err)
		return
	}
	// A flat View's rows may include Subtasks whose parent is not in the list;
	// their parents are read before the rows are, so a row can name its
	// parent as it is made. A tree View lists each Subtask under its parent.
	if !isTreeView(id) {
		a.loadParents(tasks)
	}
	a.sections.Set(sections)
	a.tasks.Set(tasks)
	a.refreshSearch(a.searchQuery.Peek())
	if goalID, ok := goalIDFromView(id); ok {
		a.loadGoalDetail(goalID)
	} else {
		a.goalProgress.Set(core.GoalProgress{})
		a.goalLogs.Set(nil)
		a.goalProjects.Set(nil)
	}
	if projectID, ok := projectIDFromView(id); ok {
		a.loadProjectGoal(projectID)
	} else {
		a.selectedProjectGoal.Set("")
	}
	if selected := a.selected.Peek(); selected != "" {
		if !slices.ContainsFunc(tasks, func(task core.Task) bool { return task.ID == selected }) {
			a.selected.Set("")
		}
	}
}

// loadParents reads the Tasks that the Subtasks of the list belong to, for
// the rows whose parent is not itself in the list (a flat View such as
// Today or Anytime).
func (a *App) loadParents(tasks []core.Task) {
	parents, err := a.svc.ParentsOf(context.Background(), tasks)
	if err != nil {
		log.Printf("ui: load parents: %v", err)
		return
	}
	a.parents.Set(parents)
}

// parentOf returns the Task task is a Subtask of, when known: from the
// current list, where it is always fresh as it is renamed, else from what
// loadParents read.
func (a *App) parentOf(task core.Task) (core.Task, bool) {
	if task.ParentType != core.ParentTask || task.ParentID == "" {
		return core.Task{}, false
	}
	for _, candidate := range a.tasks.Get() {
		if candidate.ID == task.ParentID {
			return candidate, true
		}
	}
	parent, ok := a.parents.Get()[task.ID]
	return parent, ok
}

func (a *App) viewTasks(id string) ([]core.Task, []core.TaskSection, error) {
	ctx := context.Background()
	if customID, ok := customViewIDFromView(id); ok {
		custom, exists := a.customViewByID(customID)
		if !exists {
			return nil, nil, fmt.Errorf("ui: unknown custom view %q", id)
		}
		sections, err := a.svc.CustomRangeWithCompleted(ctx, custom.Start, custom.End)
		return flattenSections(sections), sections, err
	}
	switch id {
	case viewToday:
		tasks, err := a.svc.TodayWithCompleted(ctx)
		return tasks, nil, err
	case viewWeek:
		sections, err := a.svc.ThisWeekWithCompleted(ctx)
		return flattenSections(sections), sections, err
	case viewMonth:
		sections, err := a.svc.ThisMonthWithCompleted(ctx)
		return flattenSections(sections), sections, err
	case viewUpcoming:
		sections, err := a.svc.UpcomingWithCompleted(ctx)
		return flattenSections(sections), sections, err
	case viewCompleted:
		sections, err := a.svc.CompletedByWeek(ctx)
		return flattenSections(sections), sections, err
	case viewAnytime:
		tasks, err := a.svc.AnytimeWithCompleted(ctx)
		return tasks, nil, err
	case viewInbox:
		tasks, err := a.svc.InboxWithCompleted(ctx)
		return tasks, nil, err
	}
	if projectID, ok := projectIDFromView(id); ok {
		tasks, err := a.svc.ProjectTasks(ctx, projectID)
		return tasks, nil, err
	}
	if goalID, ok := goalIDFromView(id); ok {
		tasks, err := a.svc.GoalTasks(ctx, goalID)
		return tasks, nil, err
	}
	tasks, err := a.svc.InboxWithCompleted(ctx)
	return tasks, nil, err
}

func (a *App) viewHeading() string {
	view := a.view.Get()
	if v, ok := fixedViewByID(view); ok {
		return v.label
	}
	if customID, ok := customViewIDFromView(view); ok {
		if custom, exists := a.customViewByID(customID); exists {
			return custom.Name
		}
		return "自定义视图"
	}
	if projectID, ok := projectIDFromView(view); ok {
		for _, project := range a.projects.Get() {
			if project.ID == projectID {
				return project.Title
			}
		}
		return "项目"
	}
	if goalID, ok := goalIDFromView(view); ok {
		if goal, ok := a.goalByID(goalID); ok {
			return goal.Title
		}
		return "目标"
	}
	return "收件箱"
}

func (a *App) emptyListText() string {
	view := a.view.Get()
	if customID, ok := customViewIDFromView(view); ok {
		if custom, exists := a.customViewByID(customID); exists {
			return "「" + custom.Name + "」范围内没有任务，按 Enter 新建任务"
		}
	}
	switch view {
	case viewToday:
		return "今天没有要做的任务，按 Enter 新建任务"
	case viewWeek:
		return "本周没有任务，按 Enter 新建任务"
	case viewMonth:
		return "本月没有任务，按 Enter 新建任务"
	case viewUpcoming:
		return "还没有计划到未来的任务，按 Enter 新建任务"
	case viewAnytime:
		return "随时没有任务，按 Enter 新建任务"
	case viewCompleted:
		return "还没有完成的任务"
	}
	if _, ok := projectIDFromView(view); ok {
		return "这个项目还没有任务，按 Enter 新建任务"
	}
	if _, ok := goalIDFromView(view); ok {
		return "这个目标还没有任务，按 Enter 新建任务"
	}
	return "收件箱是空的，按 Enter 新建任务"
}

func (a *App) replaceTask(task core.Task) {
	tasks := append([]core.Task(nil), a.tasks.Peek()...)
	found := false
	for i := range tasks {
		if tasks[i].ID == task.ID {
			tasks[i] = task
			a.tasks.Set(tasks)
			found = true
			break
		}
	}
	if !found {
		return
	}
	a.refreshSearch(a.searchQuery.Peek())
	sections := a.sections.Peek()
	if len(sections) == 0 {
		return
	}
	next := make([]core.TaskSection, len(sections))
	changed := false
	for i, section := range sections {
		next[i] = section
		for j := range section.Tasks {
			if section.Tasks[j].ID == task.ID {
				copyTasks := append([]core.Task(nil), section.Tasks...)
				copyTasks[j] = task
				next[i].Tasks = copyTasks
				changed = true
				break
			}
		}
	}
	if changed {
		a.sections.Set(next)
	}
}

func (a *App) taskByID(id string) (core.Task, bool) {
	for _, task := range a.tasks.Get() {
		if task.ID == id {
			return task, true
		}
	}
	return core.Task{}, false
}

func (a *App) peekTaskByID(id string) (core.Task, bool) {
	for _, task := range a.tasks.Peek() {
		if task.ID == id {
			return task, true
		}
	}
	return core.Task{}, false
}

func tasksEqual(a, b []core.Task) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].Equal(b[i]) {
			return false
		}
	}
	return true
}

func parentsEqual(a, b map[string]core.Task) bool {
	if len(a) != len(b) {
		return false
	}
	for id, parent := range a {
		other, ok := b[id]
		if !ok || !other.Equal(parent) {
			return false
		}
	}
	return true
}
