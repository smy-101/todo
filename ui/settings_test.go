package ui_test

import (
	"errors"
	"slices"
	"sync"
	"testing"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

// fakeSystemHost stands in for the OS side of the settings window and
// Backup, so tests can see which hotkey, login item and save location the
// app asks for without a window, a registry or a dialog. The Backup runs on
// its own goroutine, so the save dialog's records are guarded.
type fakeSystemHost struct {
	dataDir string

	bound    []string
	bindErr  error
	pauses   int
	resumes  int
	resumeEr error

	autostart    []bool
	autostartErr error

	mu        sync.Mutex
	saveNames []string
	savePath  string
	saveErr   error
	// saveBlock, when set, holds the dialog open until closed.
	saveBlock chan struct{}

	// pickPath is what PickDirectory returns; pickErr its error; pickBlock,
	// when set, holds the picker open until closed.
	pickPath  string
	pickErr   error
	pickBlock chan struct{}
	// dataDirs records the directories SetDataDir was asked to remember;
	// dataDirErr makes it fail. relaunches counts Relaunch calls.
	dataDirs   []string
	dataDirErr error
	relaunches int
}

func newFakeSystemHost(dataDir string) *fakeSystemHost {
	return &fakeSystemHost{dataDir: dataDir}
}

func (f *fakeSystemHost) BindHotkey(accelerator string) error {
	if f.bindErr != nil {
		return f.bindErr
	}
	f.bound = append(f.bound, accelerator)
	return nil
}

func (f *fakeSystemHost) PauseHotkey() { f.pauses++ }

func (f *fakeSystemHost) ResumeHotkey() error {
	f.resumes++
	return f.resumeEr
}

func (f *fakeSystemHost) SaveFileDialog(name string) (string, error) {
	f.mu.Lock()
	f.saveNames = append(f.saveNames, name)
	path, err, block := f.savePath, f.saveErr, f.saveBlock
	f.mu.Unlock()
	if block != nil {
		<-block
	}
	return path, err
}

// savedNames returns the file names the Backup asked to save as, in order.
func (f *fakeSystemHost) savedNames() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.saveNames)
}

func (f *fakeSystemHost) SetAutostart(enabled bool) error {
	if f.autostartErr != nil {
		return f.autostartErr
	}
	f.autostart = append(f.autostart, enabled)
	return nil
}

func (f *fakeSystemHost) DataDir() string { return f.dataDir }

func (f *fakeSystemHost) PickDirectory() (string, error) {
	path, err, block := f.pickPath, f.pickErr, f.pickBlock
	if block != nil {
		<-block
	}
	return path, err
}

func (f *fakeSystemHost) SetDataDir(dir string) error {
	if f.dataDirErr != nil {
		return f.dataDirErr
	}
	f.dataDirs = append(f.dataDirs, dir)
	return nil
}

func (f *fakeSystemHost) Relaunch() { f.relaunches++ }

// switchChecked reports whether the switch named label is on.
func switchChecked(t *testing.T, tt *mui.Tester, label string) bool {
	t.Helper()
	info, ok := tt.AccessByRole(mui.RoleSwitch, label)
	if !ok {
		t.Fatalf("switch %q not found; texts %q", label, tt.Texts())
	}
	return info.Checked
}

// clickControl clicks the control of the given role and name, as a user
// clicks the control itself rather than its label.
func clickControl(t *testing.T, tt *mui.Tester, role mui.AccessRole, name string) {
	t.Helper()
	info, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("%v %q not found; texts %q", role, name, tt.Texts())
	}
	tt.ClickAt(info.Bounds.Center())
}

func TestCtrlCommaOpensSettingsShowingEverySettingWithDefaults(t *testing.T) {
	h := newHarness(t)

	h.tt.Key(mui.Cmd, mui.KeyComma)
	for _, label := range []string{"设置", "周起始日", "全局热键", "开机自启", "截止日通知", "数据目录", h.sys.dataDir} {
		if !h.tt.HasText(label) {
			t.Errorf("settings window is missing %q; texts %q", label, h.tt.Texts())
		}
	}
	if !h.tt.HasText("09:00") {
		t.Errorf("settings window does not say when the Deadline notification goes out; texts %q", h.tt.Texts())
	}
	if !switchChecked(t, h.tt, "开机自启") || !switchChecked(t, h.tt, "截止日通知") {
		t.Errorf("autostart / deadline notify switches are not on by default; texts %q", h.tt.Texts())
	}
	if info, ok := h.tt.AccessByRole(mui.RolePopUpButton, "周起始日"); !ok || info.Value != "周一" {
		t.Errorf("week start select = %+v, want 周一; texts %q", info, h.tt.Texts())
	}
	if info, ok := h.tt.AccessByRole(mui.RoleButton, "全局热键"); !ok || info.Value != "Alt+Space" {
		t.Errorf("hotkey recorder = %+v, want Alt+Space; texts %q", info, h.tt.Texts())
	}

	if err := h.tt.Click("关闭"); err != nil {
		t.Fatalf("close settings: %v", err)
	}
	if h.tt.HasExactText("数据目录") {
		t.Errorf("settings window still shown after closing; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestSettingsWeekStartAppliesToWeekViewAndPersists(t *testing.T) {
	h := newHarness(t)
	h.createDated("周日任务", "2026-12-27", "")
	h.createDated("今天任务", "2026-12-29", "")

	h.tt.Key(mui.Cmd, mui.KeyComma)
	clickControl(t, h.tt, mui.RolePopUpButton, "周起始日")
	if err := h.tt.Click("周日"); err != nil {
		t.Fatalf("choose Sunday week start: %v", err)
	}
	if got := h.settings().WeekStart; got != core.WeekStartSunday {
		t.Fatalf("settings week start = %q, want sunday", got)
	}
	if err := h.tt.Click("关闭"); err != nil {
		t.Fatalf("close settings: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.Key3)
	if !h.tt.HasExactText("周日任务") {
		t.Errorf("Sunday task missing from a Sunday-started week; texts %q", h.tt.Texts())
	}

	h.restart()
	if got := h.settings().WeekStart; got != core.WeekStartSunday {
		t.Errorf("week start after restart = %q, want sunday", got)
	}
	h.tt.Key(mui.Cmd, mui.KeyComma)
	if info, ok := h.tt.AccessByRole(mui.RolePopUpButton, "周起始日"); !ok || info.Value != "周日" {
		t.Errorf("week start select after restart = %+v, want 周日; texts %q", info, h.tt.Texts())
	}
	h.noUntracked()
}

func TestSettingsRecordedHotkeyRebindsAndPersists(t *testing.T) {
	h := newHarness(t)

	h.tt.Key(mui.Cmd, mui.KeyComma)
	clickControl(t, h.tt, mui.RoleButton, "全局热键")
	if pauses := h.sys.pauses; pauses != 1 {
		t.Fatalf("global hotkey paused %d times while recording, want 1", pauses)
	}
	h.tt.Key(mui.Alt, mui.KeyK)
	if want := []string{"Alt+K"}; !slices.Equal(h.sys.bound, want) {
		t.Errorf("bound hotkeys = %v, want %v", h.sys.bound, want)
	}
	if h.sys.pauses != h.sys.resumes {
		t.Errorf("pauses = %d, resumes = %d, want the shortcut bound again after recording", h.sys.pauses, h.sys.resumes)
	}
	if got := h.settings().GlobalHotkey; got != "Alt+K" {
		t.Errorf("global hotkey setting = %q, want Alt+K", got)
	}
	if info, ok := h.tt.AccessByRole(mui.RoleButton, "全局热键"); ok && info.Value != "Alt+K" {
		t.Errorf("recorder after recording = %+v, want Alt+K", info)
	}
	if h.tt.HasText("无法绑定热键") {
		t.Errorf("settings window shows a bind error; texts %q", h.tt.Texts())
	}

	// Escape while recording keeps the stored hotkey and binds it again.
	clickControl(t, h.tt, mui.RoleButton, "全局热键")
	h.tt.Key(0, mui.KeyEscape)
	if got := h.settings().GlobalHotkey; got != "Alt+K" {
		t.Errorf("global hotkey after Escape = %q, want Alt+K kept", got)
	}
	if want := []string{"Alt+K"}; !slices.Equal(h.sys.bound, want) {
		t.Errorf("Escape bound %v, want nothing new", h.sys.bound)
	}
	if pauses, resumes := h.sys.pauses, h.sys.resumes; pauses != resumes {
		t.Errorf("after Escape pauses = %d, resumes = %d, want equal", pauses, resumes)
	}

	// Clearing the hotkey is refused: the stored one stays and the window
	// says why.
	clickControl(t, h.tt, mui.RoleButton, "全局热键")
	h.tt.Key(0, mui.KeyBackspace)
	if got := h.settings().GlobalHotkey; got != "Alt+K" {
		t.Errorf("global hotkey after clearing = %q, want Alt+K kept", got)
	}
	if !h.tt.HasText("全局热键不能为空") {
		t.Errorf("clearing the hotkey is not refused; texts %q", h.tt.Texts())
	}
	if info, ok := h.tt.AccessByRole(mui.RoleButton, "全局热键"); !ok || info.Value != "Alt+K" {
		t.Errorf("recorder after clearing = %+v, want Alt+K back; texts %q", info, h.tt.Texts())
	}

	// A system that refuses the accelerator changes nothing: the stored
	// hotkey stays, the field goes back to it and the window says why.
	h.sys.bindErr = errors.New("shortcut is taken")
	clickControl(t, h.tt, mui.RoleButton, "全局热键")
	h.tt.Key(mui.Ctrl|mui.Alt, mui.KeyJ)
	if got := h.settings().GlobalHotkey; got != "Alt+K" {
		t.Errorf("global hotkey after a refused bind = %q, want Alt+K kept", got)
	}
	if !h.tt.HasText("无法绑定热键 Ctrl+Alt+J：shortcut is taken") {
		t.Errorf("refused bind is not explained; texts %q", h.tt.Texts())
	}
	if info, ok := h.tt.AccessByRole(mui.RoleButton, "全局热键"); ok && info.Value != "Alt+K" {
		t.Errorf("recorder after a refused bind = %+v, want Alt+K back", info)
	}

	h.restart()
	if got := h.settings().GlobalHotkey; got != "Alt+K" {
		t.Errorf("global hotkey after restart = %q, want Alt+K", got)
	}
	h.tt.Key(mui.Cmd, mui.KeyComma)
	if info, ok := h.tt.AccessByRole(mui.RoleButton, "全局热键"); !ok || info.Value != "Alt+K" {
		t.Errorf("recorder after restart = %+v, want Alt+K; texts %q", info, h.tt.Texts())
	}
	h.noUntracked()
}

func TestSettingsSwitchesApplyToTheSystemAndPersist(t *testing.T) {
	h := newHarness(t)
	h.tt.Key(mui.Cmd, mui.KeyComma)

	if err := h.tt.Click("开机自启"); err != nil {
		t.Fatalf("turn autostart off: %v", err)
	}
	if want := []bool{false}; !slices.Equal(h.sys.autostart, want) {
		t.Errorf("login item writes = %v, want %v", h.sys.autostart, want)
	}
	if switchChecked(t, h.tt, "开机自启") {
		t.Error("autostart switch still on")
	}
	if err := h.tt.Click("截止日通知"); err != nil {
		t.Fatalf("turn deadline notify off: %v", err)
	}
	settings := h.settings()
	if settings.Autostart || settings.DeadlineNotify {
		t.Errorf("settings after turning both off = %+v, want both off", settings)
	}

	// A system that cannot change the login item leaves the switch and the
	// setting where they were and says why.
	h.sys.autostartErr = errors.New("not supported")
	if err := h.tt.Click("开机自启"); err != nil {
		t.Fatalf("turn autostart on: %v", err)
	}
	if switchChecked(t, h.tt, "开机自启") {
		t.Error("autostart switch turned on although the system refused")
	}
	if !h.tt.HasText("无法设置开机自启：not supported") {
		t.Errorf("refused login item is not explained; texts %q", h.tt.Texts())
	}
	if settings := h.settings(); settings.Autostart {
		t.Errorf("autostart setting = %v after a refused write, want off", settings.Autostart)
	}

	h.restart()
	settings = h.settings()
	if settings.Autostart || settings.DeadlineNotify {
		t.Errorf("settings after restart = %+v, want both off", settings)
	}
	h.tt.Key(mui.Cmd, mui.KeyComma)
	if switchChecked(t, h.tt, "开机自启") || switchChecked(t, h.tt, "截止日通知") {
		t.Errorf("switches after restart are not off; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}
