package core_test

import (
	"database/sql"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"todo/core"
	"todo/store"
)

// Persistence itself is the behaviour under test here: the database file must
// carry the full v1 schema from the first open, a device id, the migration
// record, and WAL mode.

func TestOpenInitializesSchemaDeviceAndWAL(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "todo.db")
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	deviceID := st.DeviceID()
	if !isUUID(deviceID) {
		t.Fatalf("device id %q is not a UUID", deviceID)
	}

	db := openInspect(t, dbPath)

	if got := pragmaString(t, db, "journal_mode"); got != "wal" {
		t.Errorf("journal_mode = %q, want wal", got)
	}

	wantTables := []string{
		"attachment", "device", "goal", "goal_log",
		"outbox", "project", "schema_migrations", "setting", "task",
	}
	if got := tables(t, db); !slices.Equal(got, wantTables) {
		t.Errorf("tables = %v, want %v", got, wantTables)
	}

	if got := intColumn(t, db, "SELECT COUNT(*) FROM schema_migrations"); got != 3 {
		t.Errorf("schema_migrations rows = %d, want 3", got)
	}
	if got := intColumn(t, db, "SELECT MAX(version) FROM schema_migrations"); got != 3 {
		t.Errorf("max schema_migrations.version = %d, want 3", got)
	}

	if got := intColumn(t, db, "SELECT COUNT(*) FROM device"); got != 1 {
		t.Errorf("device rows = %d, want 1", got)
	}
	var storedID string
	if err := db.QueryRow("SELECT device_id FROM device").Scan(&storedID); err != nil {
		t.Fatalf("select device_id: %v", err)
	}
	if storedID != deviceID {
		t.Errorf("stored device_id = %q, want %q", storedID, deviceID)
	}

	if err := st.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	// Opening the same database again reuses the device and does not re-apply
	// migrations.
	st2, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer st2.Close()
	if got := st2.DeviceID(); got != deviceID {
		t.Errorf("device id after reopen = %q, want %q", got, deviceID)
	}
	if got := intColumn(t, db, "SELECT COUNT(*) FROM schema_migrations"); got != 3 {
		t.Errorf("schema_migrations rows after reopen = %d, want 3", got)
	}
	if got := intColumn(t, db, "SELECT COUNT(*) FROM device"); got != 1 {
		t.Errorf("device rows after reopen = %d, want 1", got)
	}
}

func TestEveryWriteLeavesAnOutboxRow(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("被审计的任务")
	wantOps := []string{"create"}
	wantTimes := []string{f.now.Format(time.RFC3339Nano)}

	advance := func(d time.Duration, op string) {
		f.advance(d)
		wantOps = append(wantOps, op)
		wantTimes = append(wantTimes, f.now.Format(time.RFC3339Nano))
	}

	advance(time.Minute, "update")
	newTitle := "改过的标题"
	if _, err := f.svc.UpdateTask(t.Context(), task.ID, core.TaskPatch{Title: &newTitle}); err != nil {
		t.Fatalf("update task: %v", err)
	}
	advance(time.Minute, "complete")
	if _, err := f.svc.CompleteTask(t.Context(), task.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}
	advance(time.Minute, "delete")
	if _, err := f.svc.DeleteTask(t.Context(), task.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	advance(time.Minute, "restore")
	if _, err := f.svc.RestoreTask(t.Context(), task.ID); err != nil {
		t.Fatalf("restore task: %v", err)
	}
	advance(time.Minute, "delete")
	if _, err := f.svc.DeleteTask(t.Context(), task.ID); err != nil {
		t.Fatalf("delete task again: %v", err)
	}
	advance(30*24*time.Hour, "purge")
	if err := f.svc.PurgeTask(t.Context(), task.ID); err != nil {
		t.Fatalf("purge task: %v", err)
	}

	db := openInspect(t, f.dbPath)
	rows, err := db.Query(`SELECT seq, entity_type, entity_id, op, payload, created_at FROM outbox ORDER BY seq`)
	if err != nil {
		t.Fatalf("query outbox: %v", err)
	}
	defer rows.Close()

	type entry struct {
		seq        int
		entityType string
		entityID   string
		op         string
		payload    string
		createdAt  string
	}
	var got []entry
	for rows.Next() {
		var e entry
		if err := rows.Scan(&e.seq, &e.entityType, &e.entityID, &e.op, &e.payload, &e.createdAt); err != nil {
			t.Fatalf("scan outbox row: %v", err)
		}
		got = append(got, e)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate outbox: %v", err)
	}

	if len(got) != len(wantOps) {
		t.Fatalf("outbox has %d rows, want %d", len(got), len(wantOps))
	}
	for i, e := range got {
		if e.entityType != "task" {
			t.Errorf("outbox row %d entity_type = %q, want task", i, e.entityType)
		}
		if e.entityID != task.ID {
			t.Errorf("outbox row %d entity_id = %q, want %q", i, e.entityID, task.ID)
		}
		if e.op != wantOps[i] {
			t.Errorf("outbox row %d op = %q, want %q", i, e.op, wantOps[i])
		}
		if e.createdAt != wantTimes[i] {
			t.Errorf("outbox row %d created_at = %q, want %q", i, e.createdAt, wantTimes[i])
		}
		if e.payload == "" {
			t.Errorf("outbox row %d has empty payload", i)
		}
		if i > 0 && e.seq <= got[i-1].seq {
			t.Errorf("outbox seq not increasing: %d after %d", e.seq, got[i-1].seq)
		}
	}
}

func TestSyncTablesUseUUIDPrimaryKeysAndAuditColumns(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "todo.db")
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	db := openInspect(t, dbPath)

	syncTables := []string{"goal", "project", "task", "goal_log", "attachment"}
	auditColumns := []string{"created_at", "updated_at", "updated_by_device_id", "deleted", "deleted_at"}
	for _, table := range syncTables {
		cols := tableColumns(t, db, table)
		idCol, ok := cols["id"]
		if !ok {
			t.Errorf("table %s has no id column", table)
		} else if idCol.typ != "TEXT" || idCol.pk == 0 {
			t.Errorf("table %s id column = %+v, want TEXT primary key", table, idCol)
		}
		for _, name := range auditColumns {
			if _, ok := cols[name]; !ok {
				t.Errorf("table %s missing audit column %s", table, name)
			}
		}
	}

	integerPKAllowed := map[string]string{
		"outbox":            "seq",
		"schema_migrations": "version",
	}
	for _, table := range tables(t, db) {
		for _, col := range tableColumns(t, db, table) {
			if col.pk == 0 {
				continue
			}
			allowed, ok := integerPKAllowed[table]
			if ok && col.name == allowed {
				if col.typ != "INTEGER" {
					t.Errorf("table %s pk %s has type %s, want INTEGER", table, col.name, col.typ)
				}
				continue
			}
			if col.typ != "TEXT" {
				t.Errorf("table %s has non-TEXT primary key %s (%s)", table, col.name, col.typ)
			}
		}
	}

	rows, err := db.Query(`SELECT name, sql FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		t.Fatalf("query schema sql: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var name, ddl string
		if err := rows.Scan(&name, &ddl); err != nil {
			t.Fatalf("scan schema sql: %v", err)
		}
		hasAutoincrement := strings.Contains(strings.ToUpper(ddl), "AUTOINCREMENT")
		if hasAutoincrement != (name == "outbox") {
			t.Errorf("table %s has AUTOINCREMENT = %v, want %v", name, hasAutoincrement, name == "outbox")
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate schema sql: %v", err)
	}
}

type columnInfo struct {
	name string
	typ  string
	pk   int
}

func tableColumns(t *testing.T, db *sql.DB, table string) map[string]columnInfo {
	t.Helper()
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		t.Fatalf("table_info %s: %v", table, err)
	}
	defer rows.Close()

	cols := make(map[string]columnInfo)
	for rows.Next() {
		var (
			cid       int
			col       columnInfo
			notNull   int
			dfltValue sql.NullString
		)
		if err := rows.Scan(&cid, &col.name, &col.typ, &notNull, &dfltValue, &col.pk); err != nil {
			t.Fatalf("scan table_info %s: %v", table, err)
		}
		cols[col.name] = col
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate table_info %s: %v", table, err)
	}
	return cols
}

func TestWritesStampUpdatedByDeviceID(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("需要重新盖章")
	db := openInspect(t, f.dbPath)
	if _, err := db.Exec(`UPDATE task SET updated_by_device_id = 'stale-device' WHERE id = ?`, task.ID); err != nil {
		t.Fatalf("seed stale device id: %v", err)
	}

	newTitle := "新标题"
	updated, err := f.svc.UpdateTask(t.Context(), task.ID, core.TaskPatch{Title: &newTitle})
	if err != nil {
		t.Fatalf("update task: %v", err)
	}
	if updated.UpdatedByDeviceID != f.store.DeviceID() {
		t.Errorf("returned updated_by_device_id = %q, want %q", updated.UpdatedByDeviceID, f.store.DeviceID())
	}
	var stored string
	if err := db.QueryRow(`SELECT updated_by_device_id FROM task WHERE id = ?`, task.ID).Scan(&stored); err != nil {
		t.Fatalf("select updated_by_device_id: %v", err)
	}
	if stored != f.store.DeviceID() {
		t.Errorf("stored updated_by_device_id = %q, want %q", stored, f.store.DeviceID())
	}
}

func openInspect(t *testing.T, dbPath string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(dbPath)+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatalf("open inspect db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func pragmaString(t *testing.T, db *sql.DB, name string) string {
	t.Helper()
	var got string
	if err := db.QueryRow("PRAGMA " + name).Scan(&got); err != nil {
		t.Fatalf("PRAGMA %s: %v", name, err)
	}
	return got
}

func tables(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'")
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan table name: %v", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("table rows: %v", err)
	}
	sort.Strings(names)
	return names
}

func intColumn(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var got int
	if err := db.QueryRow(query, args...).Scan(&got); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return got
}
