package core

import (
	"context"
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"todo/internal/uuid"
)

// CheckinCadence names how often a Goal asks for a Check-in.
type CheckinCadence string

const (
	// CheckinMonthly asks for a Check-in once a month.
	CheckinMonthly CheckinCadence = "monthly"
	// CheckinQuarterly asks for a Check-in once every three months.
	CheckinQuarterly CheckinCadence = "quarterly"
)

// Label returns the Simplified Chinese name of the cadence.
func (c CheckinCadence) Label() string {
	if c == CheckinQuarterly {
		return "每季"
	}
	return "每月"
}

// ParseCheckinCadence parses a stored cadence. Only monthly and quarterly are
// supported; anything else is refused with ErrInvalidCheckinCadence.
func ParseCheckinCadence(value string) (CheckinCadence, error) {
	switch CheckinCadence(value) {
	case CheckinMonthly, CheckinQuarterly:
		return CheckinCadence(value), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidCheckinCadence, value)
	}
}

// Goal is a year-scale outcome built up over time. It is not completed by a
// checkbox: it carries a target month, optional quantitative progress through
// Goal Logs, optional child Tasks and Projects, and a Check-in rhythm.
type Goal struct {
	ID                string
	Title             string
	Notes             string
	TargetMonth       string // YYYY-MM
	TargetValue       *float64
	Unit              string
	CheckinCadence    CheckinCadence
	LastCheckinAt     *time.Time
	ArchivedAt        *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
	UpdatedByDeviceID string
	Deleted           bool
	DeletedAt         *time.Time
}

// Equal reports whether two Goals hold the same field values.
func (g Goal) Equal(other Goal) bool {
	return g.ID == other.ID &&
		g.Title == other.Title &&
		g.Notes == other.Notes &&
		g.TargetMonth == other.TargetMonth &&
		equalFloatPtr(g.TargetValue, other.TargetValue) &&
		g.Unit == other.Unit &&
		g.CheckinCadence == other.CheckinCadence &&
		g.CreatedAt.Equal(other.CreatedAt) &&
		g.UpdatedAt.Equal(other.UpdatedAt) &&
		g.UpdatedByDeviceID == other.UpdatedByDeviceID &&
		g.Deleted == other.Deleted &&
		equalTimePtr(g.LastCheckinAt, other.LastCheckinAt) &&
		equalTimePtr(g.ArchivedAt, other.ArchivedAt) &&
		equalTimePtr(g.DeletedAt, other.DeletedAt)
}

// Quantified reports whether the Goal has a target value to measure progress
// against.
func (g Goal) Quantified() bool {
	return g.TargetValue != nil
}

func equalFloatPtr(a, b *float64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// NewGoal is the input for creating a Goal. TargetMonth is required and is a
// local calendar month written as YYYY-MM. TargetValue is optional; when set
// it is the non-zero target the sum of Goal Logs is measured against. Unit is
// optional. CheckinCadence defaults to monthly when empty.
type NewGoal struct {
	Title          string
	Notes          string
	TargetMonth    string
	TargetValue    *float64
	Unit           string
	CheckinCadence CheckinCadence
}

// GoalPatch describes the fields of a Goal to change. Nil fields stay as they
// are. ClearTargetValue removes the target value, turning the Goal back into
// an unquantified one; Unit pointing at the empty string clears the unit.
type GoalPatch struct {
	Title            *string
	Notes            *string
	TargetMonth      *string
	TargetValue      *float64
	ClearTargetValue bool
	Unit             *string
	CheckinCadence   *CheckinCadence
}

// GoalLog is one increment recorded on a quantified Goal. Values may be
// negative; a Goal's quantitative progress is the sum of its live Goal Logs.
type GoalLog struct {
	ID                string
	GoalID            string
	Value             float64
	LoggedAt          time.Time
	Notes             string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	UpdatedByDeviceID string
	Deleted           bool
	DeletedAt         *time.Time
}

// Equal reports whether two Goal Logs hold the same field values.
func (l GoalLog) Equal(other GoalLog) bool {
	return l.ID == other.ID &&
		l.GoalID == other.GoalID &&
		l.Value == other.Value &&
		l.LoggedAt.Equal(other.LoggedAt) &&
		l.Notes == other.Notes &&
		l.CreatedAt.Equal(other.CreatedAt) &&
		l.UpdatedAt.Equal(other.UpdatedAt) &&
		l.UpdatedByDeviceID == other.UpdatedByDeviceID &&
		l.Deleted == other.Deleted &&
		equalTimePtr(l.DeletedAt, other.DeletedAt)
}

// GoalProgress is the computed progress of one Goal: quantitative progress
// from all live Goal Logs against the target value (raw ratio, not clamped;
// negative logs may make it negative), and child completion over the live
// Tasks in the Goal's own task tree plus the live, non-archived Projects
// assigned to it.
type GoalProgress struct {
	GoalID            string
	Sum               float64
	Target            *float64
	Fraction          float64
	LogCount          int
	TaskTotal         int
	TaskCompleted     int
	ProjectTotal      int
	ProjectCompleted  int
	TotalChildren     int
	CompletedChildren int
	ChildFraction     float64
}

// Equal reports whether two GoalProgress values hold the same numbers.
func (p GoalProgress) Equal(other GoalProgress) bool {
	return p.GoalID == other.GoalID &&
		p.Sum == other.Sum &&
		equalFloatPtr(p.Target, other.Target) &&
		p.Fraction == other.Fraction &&
		p.LogCount == other.LogCount &&
		p.TaskTotal == other.TaskTotal &&
		p.TaskCompleted == other.TaskCompleted &&
		p.ProjectTotal == other.ProjectTotal &&
		p.ProjectCompleted == other.ProjectCompleted &&
		p.TotalChildren == other.TotalChildren &&
		p.CompletedChildren == other.CompletedChildren &&
		p.ChildFraction == other.ChildFraction
}

// GoalLogDraft is what Quick Log parsing makes of one line of text: the
// increment and, when the line was more than a bare number, the note kept on
// the Goal Log.
type GoalLogDraft struct {
	Value float64
	Notes string
}

var goalLogNumberPattern = regexp.MustCompile(`[+-]?(?:\d+(?:\.\d+)?|\.\d+)`)

// ParseGoalLog parses a Quick Log line such as "+5", "-0.5" or "跑了 5 km".
// The first number in the line is the increment; a line that is only a number
// keeps no note, while any other line is kept in full as the note. A line
// without a number is refused with ErrInvalidGoalLogInput.
func ParseGoalLog(text string) (GoalLogDraft, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return GoalLogDraft{}, fmt.Errorf("%w: empty input", ErrInvalidGoalLogInput)
	}
	literal := goalLogNumberPattern.FindString(trimmed)
	if literal == "" {
		return GoalLogDraft{}, fmt.Errorf("%w: %q has no number", ErrInvalidGoalLogInput, trimmed)
	}
	value, err := strconv.ParseFloat(literal, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return GoalLogDraft{}, fmt.Errorf("%w: %q", ErrInvalidGoalLogInput, literal)
	}
	notes := ""
	if literal != trimmed {
		notes = trimmed
	}
	return GoalLogDraft{Value: value, Notes: notes}, nil
}

var targetMonthLayout = "2006-01"

// normalizeTargetMonth validates a Goal target month written as YYYY-MM.
func normalizeTargetMonth(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("%w: empty month", ErrInvalidTargetMonth)
	}
	month, err := time.Parse(targetMonthLayout, s)
	if err != nil || month.Format(targetMonthLayout) != s {
		return "", fmt.Errorf("%w: %q", ErrInvalidTargetMonth, s)
	}
	return s, nil
}

func validateTargetValue(v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) || v == 0 {
		return fmt.Errorf("%w: %v", ErrInvalidTargetValue, v)
	}
	return nil
}

func validateGoalValue(v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%w: %v", ErrInvalidGoalValue, v)
	}
	return nil
}

// resolveGoal validates that goalID names an existing, live Goal, or is
// empty for no Goal.
func (s *Service) resolveGoal(ctx context.Context, goalID string) (string, error) {
	goalID = strings.TrimSpace(goalID)
	if goalID == "" {
		return "", nil
	}
	goal, err := s.store.GetGoal(ctx, goalID)
	if err != nil {
		return "", fmt.Errorf("%w: goal %s: %w", ErrInvalidGoal, goalID, err)
	}
	if goal.Deleted {
		return "", fmt.Errorf("%w: goal %s is deleted", ErrInvalidGoal, goalID)
	}
	return goalID, nil
}

// CreateGoal creates a Goal. The title is trimmed and must not be empty; the
// target month must be YYYY-MM; an optional target value must be non-zero;
// the Check-in cadence defaults to monthly.
func (s *Service) CreateGoal(ctx context.Context, in NewGoal) (Goal, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return Goal{}, fmt.Errorf("core: create goal: %w", ErrEmptyTitle)
	}
	targetMonth, err := normalizeTargetMonth(in.TargetMonth)
	if err != nil {
		return Goal{}, fmt.Errorf("core: create goal: %w", err)
	}
	if in.TargetValue != nil {
		if err := validateTargetValue(*in.TargetValue); err != nil {
			return Goal{}, fmt.Errorf("core: create goal: %w", err)
		}
	}
	cadence := in.CheckinCadence
	if cadence == "" {
		cadence = CheckinMonthly
	}
	if _, err := ParseCheckinCadence(string(cadence)); err != nil {
		return Goal{}, fmt.Errorf("core: create goal: %w", err)
	}
	now := s.nowUTC()
	goal := Goal{
		ID:                uuid.New(),
		Title:             title,
		Notes:             in.Notes,
		TargetMonth:       targetMonth,
		TargetValue:       in.TargetValue,
		Unit:              strings.TrimSpace(in.Unit),
		CheckinCadence:    cadence,
		CreatedAt:         now,
		UpdatedAt:         now,
		UpdatedByDeviceID: s.deviceID,
	}
	if err := s.store.CreateGoal(ctx, goal); err != nil {
		return Goal{}, fmt.Errorf("core: create goal: %w", err)
	}
	return goal, nil
}

// changeGoal loads a Goal, applies change and persists it. If change reports
// no modification, nothing is written.
func (s *Service) changeGoal(ctx context.Context, id string, op OutboxOp, change func(goal *Goal, now time.Time) bool) (Goal, error) {
	goal, err := s.store.GetGoal(ctx, id)
	if err != nil {
		return Goal{}, fmt.Errorf("core: %s goal: %w", op, err)
	}
	now := s.nowUTC()
	if !change(&goal, now) {
		return goal, nil
	}
	goal.UpdatedAt = now
	goal.UpdatedByDeviceID = s.deviceID
	if err := s.store.UpdateGoal(ctx, goal, op); err != nil {
		return Goal{}, fmt.Errorf("core: %s goal: %w", op, err)
	}
	return goal, nil
}

// UpdateGoal edits a Goal's title, notes, target month, target value, unit
// and/or Check-in cadence. A title that is empty or only whitespace is
// refused with ErrEmptyTitle; an invalid target month with
// ErrInvalidTargetMonth; a zero or non-finite target value with
// ErrInvalidTargetValue; an unknown cadence with ErrInvalidCheckinCadence.
// ClearTargetValue removes the target value; it is ignored when TargetValue is
// also given.
func (s *Service) UpdateGoal(ctx context.Context, id string, patch GoalPatch) (Goal, error) {
	if patch.Title != nil {
		title := strings.TrimSpace(*patch.Title)
		if title == "" {
			return Goal{}, fmt.Errorf("core: update goal: %w", ErrEmptyTitle)
		}
		patch.Title = &title
	}
	if patch.TargetMonth != nil {
		month, err := normalizeTargetMonth(*patch.TargetMonth)
		if err != nil {
			return Goal{}, fmt.Errorf("core: update goal: %w", err)
		}
		patch.TargetMonth = &month
	}
	if patch.TargetValue != nil {
		if err := validateTargetValue(*patch.TargetValue); err != nil {
			return Goal{}, fmt.Errorf("core: update goal: %w", err)
		}
	}
	if patch.CheckinCadence != nil {
		if _, err := ParseCheckinCadence(string(*patch.CheckinCadence)); err != nil {
			return Goal{}, fmt.Errorf("core: update goal: %w", err)
		}
	}
	if patch.Unit != nil {
		unit := strings.TrimSpace(*patch.Unit)
		patch.Unit = &unit
	}
	return s.changeGoal(ctx, id, OpUpdate, func(goal *Goal, _ time.Time) bool {
		if patch.Title != nil {
			goal.Title = *patch.Title
		}
		if patch.Notes != nil {
			goal.Notes = *patch.Notes
		}
		if patch.TargetMonth != nil {
			goal.TargetMonth = *patch.TargetMonth
		}
		if patch.TargetValue != nil {
			value := *patch.TargetValue
			goal.TargetValue = &value
		} else if patch.ClearTargetValue {
			goal.TargetValue = nil
		}
		if patch.Unit != nil {
			goal.Unit = *patch.Unit
		}
		if patch.CheckinCadence != nil {
			goal.CheckinCadence = *patch.CheckinCadence
		}
		return true
	})
}

// ArchiveGoal archives a Goal, taking it out of the active Goal list without
// completing or deleting it. An already archived Goal is left as it is.
func (s *Service) ArchiveGoal(ctx context.Context, id string) (Goal, error) {
	return s.changeGoal(ctx, id, OpUpdate, func(goal *Goal, now time.Time) bool {
		if goal.ArchivedAt != nil {
			return false
		}
		goal.ArchivedAt = &now
		return true
	})
}

// UnarchiveGoal returns an archived Goal to the active list.
func (s *Service) UnarchiveGoal(ctx context.Context, id string) (Goal, error) {
	return s.changeGoal(ctx, id, OpUpdate, func(goal *Goal, _ time.Time) bool {
		if goal.ArchivedAt == nil {
			return false
		}
		goal.ArchivedAt = nil
		return true
	})
}

// Goals lists live, non-archived Goals, oldest first.
func (s *Service) Goals(ctx context.Context) ([]Goal, error) {
	all, err := s.store.Goals(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("core: list goals: %w", err)
	}
	out := make([]Goal, 0, len(all))
	for _, goal := range all {
		if goal.ArchivedAt == nil {
			out = append(out, goal)
		}
	}
	return out, nil
}

// ArchivedGoals lists live, archived Goals, most recently archived first.
func (s *Service) ArchivedGoals(ctx context.Context) ([]Goal, error) {
	all, err := s.store.Goals(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("core: list archived goals: %w", err)
	}
	out := make([]Goal, 0, len(all))
	for _, goal := range all {
		if goal.ArchivedAt != nil {
			out = append(out, goal)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].ArchivedAt.Equal(*out[j].ArchivedAt) {
			return out[i].ArchivedAt.After(*out[j].ArchivedAt)
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

// GoalExpired reports whether a Goal's target month is before the current
// month and it has not been archived. An expired Goal is only marked, never
// completed or deleted automatically.
func (s *Service) GoalExpired(goal Goal) bool {
	if goal.Deleted || goal.ArchivedAt != nil {
		return false
	}
	return goal.TargetMonth < s.now().Format(targetMonthLayout)
}

// GoalCheckInDue reports whether a live, non-archived Goal is due for a
// Check-in: one month (monthly cadence) or three months (quarterly cadence)
// have passed since its last Check-in, or since it was created when it has
// never been checked in.
func (s *Service) GoalCheckInDue(goal Goal) bool {
	if goal.Deleted || goal.ArchivedAt != nil {
		return false
	}
	anchor := goal.CreatedAt
	if goal.LastCheckinAt != nil {
		anchor = *goal.LastCheckinAt
	}
	months := 1
	if goal.CheckinCadence == CheckinQuarterly {
		months = 3
	}
	due := addMonthsClamped(anchor.UTC(), months)
	return !s.nowUTC().Before(due)
}

// addMonthsClamped adds calendar months to t, clamping the day to the last
// day of the target month (Jan 31 + one month = Feb 28/29).
func addMonthsClamped(t time.Time, months int) time.Time {
	year, month, day := t.Date()
	first := time.Date(year, month+time.Month(months), 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
	lastDay := time.Date(first.Year(), first.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(first.Year(), first.Month(), day, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
}

// DueCheckIns lists live, non-archived Goals whose Check-in is due, oldest
// anchor first, for Weekly Review to show. Recording a Goal Log or calling
// CheckInGoal clears the due state by stamping the Goal's last Check-in.
func (s *Service) DueCheckIns(ctx context.Context) ([]Goal, error) {
	goals, err := s.Goals(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: due check-ins: %w", err)
	}
	out := make([]Goal, 0, len(goals))
	for _, goal := range goals {
		if s.GoalCheckInDue(goal) {
			out = append(out, goal)
		}
	}
	return out, nil
}

// CheckInGoal records a Check-in on a Goal now, clearing its due state.
func (s *Service) CheckInGoal(ctx context.Context, id string) (Goal, error) {
	goal, err := s.changeGoal(ctx, id, OpUpdate, func(goal *Goal, now time.Time) bool {
		goal.LastCheckinAt = &now
		return true
	})
	if err != nil {
		return Goal{}, fmt.Errorf("core: check in goal: %w", err)
	}
	return goal, nil
}

// AddGoalLog records an increment on a live Goal. The value may be negative.
// Recording a Goal Log also counts as checking in on the Goal: it stamps the
// Goal's last Check-in at the same instant.
func (s *Service) AddGoalLog(ctx context.Context, goalID string, value float64, notes string) (GoalLog, error) {
	if err := validateGoalValue(value); err != nil {
		return GoalLog{}, fmt.Errorf("core: add goal log: %w", err)
	}
	goal, err := s.store.GetGoal(ctx, goalID)
	if err != nil {
		return GoalLog{}, fmt.Errorf("core: add goal log: %w", err)
	}
	if goal.Deleted {
		return GoalLog{}, fmt.Errorf("core: add goal log: goal %s: %w", goalID, ErrNotFound)
	}
	now := s.nowUTC()
	log := GoalLog{
		ID:                uuid.New(),
		GoalID:            goalID,
		Value:             value,
		LoggedAt:          now,
		Notes:             strings.TrimSpace(notes),
		CreatedAt:         now,
		UpdatedAt:         now,
		UpdatedByDeviceID: s.deviceID,
	}
	if err := s.store.CreateGoalLog(ctx, log); err != nil {
		return GoalLog{}, fmt.Errorf("core: add goal log: %w", err)
	}
	goal.LastCheckinAt = &now
	goal.UpdatedAt = now
	goal.UpdatedByDeviceID = s.deviceID
	if err := s.store.UpdateGoal(ctx, goal, OpUpdate); err != nil {
		return GoalLog{}, fmt.Errorf("core: add goal log: stamp check-in: %w", err)
	}
	return log, nil
}

// LogGoalText parses one Quick Log line with ParseGoalLog and records the
// resulting increment on the Goal.
func (s *Service) LogGoalText(ctx context.Context, goalID, text string) (GoalLog, error) {
	draft, err := ParseGoalLog(text)
	if err != nil {
		return GoalLog{}, fmt.Errorf("core: log goal text: %w", err)
	}
	return s.AddGoalLog(ctx, goalID, draft.Value, draft.Notes)
}

// GoalLogs lists a Goal's live Goal Logs, most recent first.
func (s *Service) GoalLogs(ctx context.Context, goalID string) ([]GoalLog, error) {
	logs, err := s.store.GoalLogs(ctx, goalID, false)
	if err != nil {
		return nil, fmt.Errorf("core: list goal logs: %w", err)
	}
	return logs, nil
}

// DeleteGoalLog soft-deletes a Goal Log so it no longer counts towards the
// Goal's progress. Deleting an already deleted Goal Log changes nothing.
func (s *Service) DeleteGoalLog(ctx context.Context, id string) (GoalLog, error) {
	log, err := s.store.GetGoalLog(ctx, id)
	if err != nil {
		return GoalLog{}, fmt.Errorf("core: delete goal log: %w", err)
	}
	if log.Deleted {
		return log, nil
	}
	now := s.nowUTC()
	log.Deleted = true
	log.DeletedAt = &now
	log.UpdatedAt = now
	log.UpdatedByDeviceID = s.deviceID
	if err := s.store.UpdateGoalLog(ctx, log, OpDelete); err != nil {
		return GoalLog{}, fmt.Errorf("core: delete goal log: %w", err)
	}
	return log, nil
}

// GoalProgress computes the progress of a Goal: the sum of its live Goal Logs
// relative to its target value (raw, may be negative), and completion over
// its child Tasks (the Goal's own task tree) and live, non-archived Projects
// assigned to it.
func (s *Service) GoalProgress(ctx context.Context, goalID string) (GoalProgress, error) {
	goal, err := s.store.GetGoal(ctx, goalID)
	if err != nil {
		return GoalProgress{}, fmt.Errorf("core: goal progress: %w", err)
	}
	logs, err := s.store.GoalLogs(ctx, goalID, false)
	if err != nil {
		return GoalProgress{}, fmt.Errorf("core: goal progress: %w", err)
	}
	tasks, err := s.store.GoalTasks(ctx, goalID, false)
	if err != nil {
		return GoalProgress{}, fmt.Errorf("core: goal progress: %w", err)
	}
	projects, err := s.store.GoalProjects(ctx, goalID, false)
	if err != nil {
		return GoalProgress{}, fmt.Errorf("core: goal progress: %w", err)
	}
	progress := GoalProgress{GoalID: goalID, Sum: 0, LogCount: len(logs)}
	for _, log := range logs {
		progress.Sum += log.Value
	}
	if goal.TargetValue != nil {
		target := *goal.TargetValue
		progress.Target = &target
		if target != 0 {
			progress.Fraction = progress.Sum / target
		}
	}
	progress.TaskTotal = len(tasks)
	for _, task := range tasks {
		if task.CompletedAt != nil {
			progress.TaskCompleted++
		}
	}
	for _, project := range projects {
		if project.ArchivedAt != nil {
			continue
		}
		progress.ProjectTotal++
		if project.CompletedAt != nil {
			progress.ProjectCompleted++
		}
	}
	progress.TotalChildren = progress.TaskTotal + progress.ProjectTotal
	progress.CompletedChildren = progress.TaskCompleted + progress.ProjectCompleted
	if progress.TotalChildren > 0 {
		progress.ChildFraction = float64(progress.CompletedChildren) / float64(progress.TotalChildren)
	}
	return progress, nil
}

// GoalTasks lists the live Tasks in a Goal's own task tree: Tasks whose parent
// is the Goal plus their Subtasks, completed ones included. Tasks inside a
// Project assigned to the Goal belong to that Project and are not listed here.
func (s *Service) GoalTasks(ctx context.Context, goalID string) ([]Task, error) {
	goal, err := s.store.GetGoal(ctx, goalID)
	if err != nil {
		return nil, fmt.Errorf("core: list goal tasks: %w", err)
	}
	if goal.Deleted {
		return nil, nil
	}
	tasks, err := s.store.GoalTasks(ctx, goalID, false)
	if err != nil {
		return nil, fmt.Errorf("core: list goal tasks: %w", err)
	}
	return tasks, nil
}

// GoalProjects lists the live Projects assigned to a Goal, oldest first.
func (s *Service) GoalProjects(ctx context.Context, goalID string) ([]Project, error) {
	projects, err := s.store.GoalProjects(ctx, goalID, false)
	if err != nil {
		return nil, fmt.Errorf("core: list goal projects: %w", err)
	}
	return projects, nil
}

// GoalForTask finds the Goal a Task belongs to, either directly (parent type
// goal) or through the Project it belongs to. A Task with no Goal reports
// false.
func (s *Service) GoalForTask(ctx context.Context, taskID string) (Goal, bool, error) {
	task, err := s.store.GetTask(ctx, taskID)
	if err != nil {
		return Goal{}, false, fmt.Errorf("core: goal of task: %w", err)
	}
	seen := map[string]bool{task.ID: true}
	current := task
	for {
		if current.ParentType == "" || current.ParentID == "" {
			return Goal{}, false, nil
		}
		switch current.ParentType {
		case ParentGoal:
			goal, err := s.store.GetGoal(ctx, current.ParentID)
			if errors.Is(err, ErrNotFound) {
				return Goal{}, false, nil
			}
			if err != nil {
				return Goal{}, false, fmt.Errorf("core: goal of task: %w", err)
			}
			if goal.Deleted {
				return Goal{}, false, nil
			}
			return goal, true, nil
		case ParentProject:
			project, err := s.store.GetProject(ctx, current.ParentID)
			if errors.Is(err, ErrNotFound) || project.Deleted {
				return Goal{}, false, nil
			}
			if err != nil {
				return Goal{}, false, fmt.Errorf("core: goal of task: %w", err)
			}
			if project.GoalID == "" {
				return Goal{}, false, nil
			}
			goal, err := s.store.GetGoal(ctx, project.GoalID)
			if errors.Is(err, ErrNotFound) || goal.Deleted {
				return Goal{}, false, nil
			}
			if err != nil {
				return Goal{}, false, fmt.Errorf("core: goal of task: %w", err)
			}
			return goal, true, nil
		case ParentTask:
			if seen[current.ParentID] {
				return Goal{}, false, nil
			}
			parent, err := s.store.GetTask(ctx, current.ParentID)
			if errors.Is(err, ErrNotFound) {
				return Goal{}, false, nil
			}
			if err != nil {
				return Goal{}, false, fmt.Errorf("core: goal of task: %w", err)
			}
			seen[parent.ID] = true
			current = parent
		default:
			return Goal{}, false, nil
		}
	}
}

// DeleteGoal soft-deletes a Goal together with its live Goal Logs, its live
// Projects and their Tasks and Attachments, and the Tasks in its own task tree
// (with their Subtasks and Attachments), matching Project's cascade. Items
// deleted earlier on their own keep their original deletion time and are not
// restored with the Goal. Deleting a Goal already in the Trash leaves its
// original deletion time untouched.
func (s *Service) DeleteGoal(ctx context.Context, id string) (Goal, error) {
	goal, err := s.store.GetGoal(ctx, id)
	if err != nil {
		return Goal{}, fmt.Errorf("core: delete goal: %w", err)
	}
	if goal.Deleted {
		return goal, nil
	}
	logs, err := s.store.GoalLogs(ctx, id, false)
	if err != nil {
		return Goal{}, fmt.Errorf("core: delete goal: %w", err)
	}
	projects, err := s.store.GoalProjects(ctx, id, false)
	if err != nil {
		return Goal{}, fmt.Errorf("core: delete goal: %w", err)
	}
	goalTasks, err := s.store.GoalTasks(ctx, id, false)
	if err != nil {
		return Goal{}, fmt.Errorf("core: delete goal: %w", err)
	}
	tasks := append([]Task(nil), goalTasks...)
	seenTasks := make(map[string]bool, len(tasks))
	for _, task := range tasks {
		seenTasks[task.ID] = true
	}
	for _, project := range projects {
		projectTasks, err := s.store.ProjectTasks(ctx, project.ID, false)
		if err != nil {
			return Goal{}, fmt.Errorf("core: delete goal: %w", err)
		}
		for _, task := range projectTasks {
			if seenTasks[task.ID] {
				continue
			}
			seenTasks[task.ID] = true
			tasks = append(tasks, task)
		}
	}
	now := s.nowUTC()
	goal.Deleted = true
	goal.DeletedAt = &now
	goal.UpdatedAt = now
	goal.UpdatedByDeviceID = s.deviceID
	for i := range logs {
		logs[i].Deleted = true
		logs[i].DeletedAt = &now
		logs[i].UpdatedAt = now
		logs[i].UpdatedByDeviceID = s.deviceID
	}
	for i := range projects {
		projects[i].Deleted = true
		projects[i].DeletedAt = &now
		projects[i].UpdatedAt = now
		projects[i].UpdatedByDeviceID = s.deviceID
	}
	for i := range tasks {
		tasks[i].Deleted = true
		tasks[i].DeletedAt = &now
		tasks[i].UpdatedAt = now
		tasks[i].UpdatedByDeviceID = s.deviceID
	}
	if err := s.store.DeleteGoalCascade(ctx, goal, logs, projects, tasks); err != nil {
		return Goal{}, fmt.Errorf("core: delete goal: %w", err)
	}
	return goal, nil
}

// RestoreGoal restores a soft-deleted Goal together with the Goal Logs,
// Projects, Tasks and Attachments deleted with it. Restoring a Goal that is not
// in the Trash changes nothing.
func (s *Service) RestoreGoal(ctx context.Context, id string) (Goal, error) {
	goal, err := s.store.GetGoal(ctx, id)
	if err != nil {
		return Goal{}, fmt.Errorf("core: restore goal: %w", err)
	}
	if !goal.Deleted {
		return goal, nil
	}
	var cascadeAt time.Time
	if goal.DeletedAt != nil {
		cascadeAt = *goal.DeletedAt
	}
	logs, err := s.store.GoalLogs(ctx, id, true)
	if err != nil {
		return Goal{}, fmt.Errorf("core: restore goal: %w", err)
	}
	projects, err := s.store.GoalProjects(ctx, id, true)
	if err != nil {
		return Goal{}, fmt.Errorf("core: restore goal: %w", err)
	}
	goalTasks, err := s.store.GoalTasks(ctx, id, true)
	if err != nil {
		return Goal{}, fmt.Errorf("core: restore goal: %w", err)
	}
	now := s.nowUTC()
	restoredLogs := make([]GoalLog, 0, len(logs))
	for _, log := range logs {
		if !log.Deleted || log.DeletedAt == nil || !log.DeletedAt.Equal(cascadeAt) {
			continue
		}
		log.Deleted = false
		log.DeletedAt = nil
		log.UpdatedAt = now
		log.UpdatedByDeviceID = s.deviceID
		restoredLogs = append(restoredLogs, log)
	}
	restoredProjects := make([]Project, 0, len(projects))
	for _, project := range projects {
		if !project.Deleted || project.DeletedAt == nil || !project.DeletedAt.Equal(cascadeAt) {
			continue
		}
		project.Deleted = false
		project.DeletedAt = nil
		project.UpdatedAt = now
		project.UpdatedByDeviceID = s.deviceID
		restoredProjects = append(restoredProjects, project)
	}
	restoredTasks := make([]Task, 0, len(goalTasks))
	seenTasks := make(map[string]bool)
	appendRestoredTask := func(task Task) bool {
		if seenTasks[task.ID] || !task.Deleted || task.DeletedAt == nil || !task.DeletedAt.Equal(cascadeAt) {
			return false
		}
		task.Deleted = false
		task.DeletedAt = nil
		task.UpdatedAt = now
		task.UpdatedByDeviceID = s.deviceID
		seenTasks[task.ID] = true
		restoredTasks = append(restoredTasks, task)
		return true
	}
	for _, task := range goalTasks {
		appendRestoredTask(task)
	}
	for _, project := range restoredProjects {
		projectTasks, err := s.store.ProjectTasks(ctx, project.ID, true)
		if err != nil {
			return Goal{}, fmt.Errorf("core: restore goal: %w", err)
		}
		for _, task := range projectTasks {
			appendRestoredTask(task)
		}
	}
	goal.Deleted = false
	goal.DeletedAt = nil
	goal.UpdatedAt = now
	goal.UpdatedByDeviceID = s.deviceID
	if err := s.store.RestoreGoalCascade(ctx, goal, restoredLogs, restoredProjects, restoredTasks, cascadeAt); err != nil {
		return Goal{}, fmt.Errorf("core: restore goal: %w", err)
	}
	return goal, nil
}

// PurgeGoal permanently deletes a Goal, its Goal Logs, assigned Projects, their
// Tasks and their Attachments from the Trash. It is refused until the Goal has
// spent at least 30 days in the Trash. After the records are gone, blobs no
// longer referenced by any Attachment are deleted.
func (s *Service) PurgeGoal(ctx context.Context, id string) error {
	goal, err := s.store.GetGoal(ctx, id)
	if err != nil {
		return fmt.Errorf("core: purge goal: %w", err)
	}
	if !goal.Deleted || goal.DeletedAt == nil {
		return fmt.Errorf("core: purge goal %s: %w", id, ErrNotInTrash)
	}
	now := s.nowUTC()
	if now.Before(goal.DeletedAt.Add(trashRetention)) {
		return fmt.Errorf("core: purge goal %s: %w", id, ErrPurgeTooEarly)
	}
	logs, err := s.store.GoalLogs(ctx, id, true)
	if err != nil {
		return fmt.Errorf("core: purge goal: %w", err)
	}
	projects, err := s.store.GoalProjects(ctx, id, true)
	if err != nil {
		return fmt.Errorf("core: purge goal: %w", err)
	}
	goalTasks, err := s.store.GoalTasks(ctx, id, true)
	if err != nil {
		return fmt.Errorf("core: purge goal: %w", err)
	}
	tasks := append([]Task(nil), goalTasks...)
	seenTasks := make(map[string]bool, len(tasks))
	for _, task := range tasks {
		seenTasks[task.ID] = true
	}
	for _, project := range projects {
		projectTasks, err := s.store.ProjectTasks(ctx, project.ID, true)
		if err != nil {
			return fmt.Errorf("core: purge goal: %w", err)
		}
		for _, task := range projectTasks {
			if seenTasks[task.ID] {
				continue
			}
			seenTasks[task.ID] = true
			tasks = append(tasks, task)
		}
	}
	attachments, err := s.taskAttachmentsAll(ctx, tasks)
	if err != nil {
		return fmt.Errorf("core: purge goal: %w", err)
	}
	goal.UpdatedAt = now
	goal.UpdatedByDeviceID = s.deviceID
	for i := range logs {
		logs[i].UpdatedAt = now
		logs[i].UpdatedByDeviceID = s.deviceID
	}
	for i := range projects {
		projects[i].UpdatedAt = now
		projects[i].UpdatedByDeviceID = s.deviceID
	}
	for i := range tasks {
		tasks[i].UpdatedAt = now
		tasks[i].UpdatedByDeviceID = s.deviceID
	}
	for i := range attachments {
		attachments[i].UpdatedAt = now
		attachments[i].UpdatedByDeviceID = s.deviceID
	}
	if err := s.store.PurgeGoal(ctx, goal, logs, projects, tasks, attachments); err != nil {
		return fmt.Errorf("core: purge goal: %w", err)
	}
	if err := s.purgeBlobs(ctx, attachments); err != nil {
		return fmt.Errorf("core: purge goal: %w", err)
	}
	return nil
}
