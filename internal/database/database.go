// Package database manages the SQLite cache layer.
// All AWS data is synced here so the UI can read from local cache.
package database

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	_ "github.com/mattn/go-sqlite3"

	"patchops/internal/types"
)

// DB wraps a database/sql connection to the local SQLite cache.
type DB struct {
	conn *sql.DB
}

// Open creates or opens the SQLite database next to the executable.
func Open() (*DB, error) {
	path, err := dbPath()
	if err != nil {
		return nil, err
	}

	conn, err := sql.Open("sqlite3", path+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		return nil, err
	}

	return db, nil
}

// Close closes the database connection.
func (db *DB) Close() error {
	return db.conn.Close()
}

func dbPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("failed to get exe path: %w", err)
	}
	return filepath.Join(filepath.Dir(exe), "patchops.db"), nil
}

func (db *DB) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS settings (
		key   TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS instances (
		instance_id      TEXT PRIMARY KEY,
		name             TEXT NOT NULL DEFAULT '',
		platform         TEXT NOT NULL DEFAULT '',
		platform_name    TEXT NOT NULL DEFAULT '',
		platform_version TEXT NOT NULL DEFAULT '',
		ip_address       TEXT NOT NULL DEFAULT '',
		state            TEXT NOT NULL DEFAULT '',
		instance_type    TEXT NOT NULL DEFAULT '',
		ping_status      TEXT NOT NULL DEFAULT '',
		agent_version    TEXT NOT NULL DEFAULT '',
		last_ping        TEXT NOT NULL DEFAULT '',
		launch_time      TEXT NOT NULL DEFAULT '',
		updated_at       TEXT NOT NULL DEFAULT (datetime('now'))
	);

	CREATE TABLE IF NOT EXISTS patch_states (
		instance_id       TEXT PRIMARY KEY,
		baseline_id       TEXT NOT NULL DEFAULT '',
		compliance_status TEXT NOT NULL DEFAULT 'UNKNOWN',
		installed_count   INTEGER NOT NULL DEFAULT 0,
		missing_count     INTEGER NOT NULL DEFAULT 0,
		failed_count      INTEGER NOT NULL DEFAULT 0,
		critical_count    INTEGER NOT NULL DEFAULT 0,
		important_count   INTEGER NOT NULL DEFAULT 0,
		high_count        INTEGER NOT NULL DEFAULT 0,
		medium_count      INTEGER NOT NULL DEFAULT 0,
		low_count         INTEGER NOT NULL DEFAULT 0,
		last_scan_time    TEXT,
		updated_at        TEXT NOT NULL DEFAULT (datetime('now'))
	);

	CREATE TABLE IF NOT EXISTS patches (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		instance_id     TEXT NOT NULL,
		title           TEXT NOT NULL DEFAULT '',
		kb_id           TEXT NOT NULL DEFAULT '',
		classification  TEXT NOT NULL DEFAULT '',
		severity        TEXT NOT NULL DEFAULT '',
		status          TEXT NOT NULL DEFAULT '',
		cve_ids         TEXT NOT NULL DEFAULT '',
		installed_time  TEXT,
		updated_at      TEXT NOT NULL DEFAULT (datetime('now')),
		UNIQUE(instance_id, kb_id, title)
	);

	CREATE TABLE IF NOT EXISTS maintenance_windows (
		window_id           TEXT PRIMARY KEY,
		name                TEXT NOT NULL DEFAULT '',
		schedule            TEXT NOT NULL DEFAULT '',
		duration_hours      INTEGER NOT NULL DEFAULT 0,
		cutoff_hours        INTEGER NOT NULL DEFAULT 0,
		enabled             INTEGER NOT NULL DEFAULT 0,
		next_execution_time TEXT,
		updated_at          TEXT NOT NULL DEFAULT (datetime('now'))
	);

	CREATE TABLE IF NOT EXISTS window_tasks (
		window_task_id  TEXT PRIMARY KEY,
		window_id       TEXT NOT NULL,
		name            TEXT NOT NULL DEFAULT '',
		task_arn        TEXT NOT NULL DEFAULT '',
		task_type       TEXT NOT NULL DEFAULT '',
		operation       TEXT NOT NULL DEFAULT '',
		priority        INTEGER NOT NULL DEFAULT 0,
		max_concurrency TEXT NOT NULL DEFAULT '',
		max_errors      TEXT NOT NULL DEFAULT '',
		updated_at      TEXT NOT NULL DEFAULT (datetime('now'))
	);

	CREATE TABLE IF NOT EXISTS window_targets (
		window_target_id TEXT PRIMARY KEY,
		window_id        TEXT NOT NULL,
		resource_type    TEXT NOT NULL DEFAULT '',
		targets_json     TEXT NOT NULL DEFAULT '[]',
		updated_at       TEXT NOT NULL DEFAULT (datetime('now'))
	);

	CREATE TABLE IF NOT EXISTS executions (
		window_execution_id TEXT PRIMARY KEY,
		window_id           TEXT NOT NULL,
		status              TEXT NOT NULL DEFAULT '',
		start_time          TEXT NOT NULL DEFAULT '',
		end_time            TEXT,
		updated_at          TEXT NOT NULL DEFAULT (datetime('now'))
	);

	CREATE TABLE IF NOT EXISTS execution_tasks (
		task_execution_id TEXT PRIMARY KEY,
		execution_id      TEXT NOT NULL,
		task_arn          TEXT NOT NULL DEFAULT '',
		task_type         TEXT NOT NULL DEFAULT '',
		status            TEXT NOT NULL DEFAULT '',
		start_time        TEXT NOT NULL DEFAULT '',
		end_time          TEXT,
		priority          INTEGER NOT NULL DEFAULT 0,
		command_id        TEXT NOT NULL DEFAULT '',
		updated_at        TEXT NOT NULL DEFAULT (datetime('now'))
	);

	CREATE TABLE IF NOT EXISTS task_invocations (
		invocation_id    TEXT PRIMARY KEY,
		execution_id     TEXT NOT NULL,
		instance_id      TEXT NOT NULL,
		task_execution_id TEXT NOT NULL DEFAULT '',
		command_id       TEXT NOT NULL DEFAULT '',
		document_name    TEXT NOT NULL DEFAULT '',
		status           TEXT NOT NULL DEFAULT '',
		status_detail    TEXT NOT NULL DEFAULT '',
		start_time       TEXT NOT NULL DEFAULT '',
		end_time         TEXT,
		output           TEXT NOT NULL DEFAULT '',
		updated_at       TEXT NOT NULL DEFAULT (datetime('now'))
	);

	CREATE TABLE IF NOT EXISTS baselines (
		baseline_id      TEXT PRIMARY KEY,
		name             TEXT NOT NULL DEFAULT '',
		operating_system TEXT NOT NULL DEFAULT '',
		description      TEXT NOT NULL DEFAULT '',
		is_default       INTEGER NOT NULL DEFAULT 0,
		updated_at       TEXT NOT NULL DEFAULT (datetime('now'))
	);

	CREATE TABLE IF NOT EXISTS ssm_documents (
		document_name    TEXT PRIMARY KEY,
		document_type    TEXT NOT NULL DEFAULT '',
		document_format  TEXT NOT NULL DEFAULT '',
		document_version TEXT NOT NULL DEFAULT '',
		schema_version   TEXT NOT NULL DEFAULT '',
		owner            TEXT NOT NULL DEFAULT '',
		status           TEXT NOT NULL DEFAULT '',
		description      TEXT NOT NULL DEFAULT '',
		platform_types   TEXT NOT NULL DEFAULT '[]',
		target_type      TEXT NOT NULL DEFAULT '',
		content          TEXT NOT NULL DEFAULT '',
		created_date     TEXT NOT NULL DEFAULT '',
		updated_at       TEXT NOT NULL DEFAULT (datetime('now'))
	);

	CREATE TABLE IF NOT EXISTS inventory_applications (
		instance_id    TEXT NOT NULL,
		name           TEXT NOT NULL,
		version        TEXT NOT NULL DEFAULT '',
		publisher      TEXT NOT NULL DEFAULT '',
		architecture   TEXT NOT NULL DEFAULT '',
		installed_time TEXT NOT NULL DEFAULT '',
		updated_at     TEXT NOT NULL DEFAULT (datetime('now')),
		PRIMARY KEY (instance_id, name)
	);

	CREATE TABLE IF NOT EXISTS resource_groups (
		group_name  TEXT PRIMARY KEY,
		description TEXT NOT NULL DEFAULT '',
		query       TEXT NOT NULL DEFAULT '',
		updated_at  TEXT NOT NULL DEFAULT (datetime('now'))
	);

	CREATE TABLE IF NOT EXISTS resource_group_members (
		group_name  TEXT NOT NULL,
		instance_id TEXT NOT NULL,
		PRIMARY KEY (group_name, instance_id)
	);

	CREATE TABLE IF NOT EXISTS gateway_audit (
		id        INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp TEXT NOT NULL,
		service   TEXT NOT NULL,
		action    TEXT NOT NULL,
		allowed   INTEGER NOT NULL,
		context   TEXT NOT NULL DEFAULT ''
	);
	`
	_, err := db.conn.Exec(schema)
	if err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	// Add columns that may not exist in older databases.
	alters := []string{
		"ALTER TABLE patch_states ADD COLUMN important_count INTEGER NOT NULL DEFAULT 0",
		"ALTER TABLE task_invocations ADD COLUMN task_execution_id TEXT NOT NULL DEFAULT ''",
		"ALTER TABLE task_invocations ADD COLUMN command_id TEXT NOT NULL DEFAULT ''",
		"ALTER TABLE task_invocations ADD COLUMN document_name TEXT NOT NULL DEFAULT ''",
		"ALTER TABLE window_tasks ADD COLUMN operation TEXT NOT NULL DEFAULT ''",
		"ALTER TABLE ssm_documents ADD COLUMN source TEXT NOT NULL DEFAULT 'custom'",
	}
	for _, q := range alters {
		db.conn.Exec(q) // ignore "duplicate column" errors
	}

	return nil
}


// ─── Settings ─────────────────────────────────────────────────────────────────

func (db *DB) GetSetting(key string) string {
	var val string
	err := db.conn.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&val)
	if err != nil {
		return ""
	}
	return val
}

func (db *DB) GetSettingOr(key, fallback string) string {
	val := db.GetSetting(key)
	if val == "" {
		return fallback
	}
	return val
}

func (db *DB) GetSettingInt(key string, fallback int) int {
	val := db.GetSetting(key)
	if val == "" {
		return fallback
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return n
}

func (db *DB) SetSetting(key, value string) error {
	_, err := db.conn.Exec(
		`INSERT INTO settings (key, value) VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = ?`,
		key, value, value,
	)
	return err
}

func (db *DB) SetSettingInt(key string, value int) error {
	return db.SetSetting(key, strconv.Itoa(value))
}

// ─── Instances ────────────────────────────────────────────────────────────────

func (db *DB) UpsertInstance(inst *types.ManagedInstance) error {
	_, err := db.conn.Exec(
		`INSERT INTO instances (instance_id, platform, platform_name, platform_version, ip_address, ping_status, agent_version, last_ping, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, datetime('now'))
		 ON CONFLICT(instance_id) DO UPDATE SET
		   platform = ?, platform_name = ?, platform_version = ?, ip_address = ?,
		   ping_status = ?, agent_version = ?, last_ping = ?, updated_at = datetime('now')`,
		inst.InstanceID, inst.Platform, inst.PlatformName, inst.PlatformVersion, inst.IPAddress, inst.PingStatus, inst.AgentVersion, inst.LastPing,
		inst.Platform, inst.PlatformName, inst.PlatformVersion, inst.IPAddress, inst.PingStatus, inst.AgentVersion, inst.LastPing,
	)
	return err
}

func (db *DB) UpdateInstanceName(instanceID, name, ip string) error {
	_, err := db.conn.Exec(
		"UPDATE instances SET name = ?, ip_address = ?, updated_at = datetime('now') WHERE instance_id = ?",
		name, ip, instanceID,
	)
	return err
}

func (db *DB) UpdateInstanceEC2(instanceID, name, ip, state, launchTime, instanceType string) error {
	_, err := db.conn.Exec(
		`UPDATE instances SET name = ?, ip_address = ?, state = ?, launch_time = ?, instance_type = ?, updated_at = datetime('now')
		 WHERE instance_id = ?`,
		name, ip, state, launchTime, instanceType, instanceID,
	)
	return err
}

// UpsertInstanceFromEC2 inserts a new EC2-discovered instance or updates only EC2-sourced
// fields. SSM fields (ping_status, agent_version, last_ping, platform_name, platform_version)
// are preserved for instances already known via SSM.
func (db *DB) UpsertInstanceFromEC2(instanceID, name, ip, state, launchTime, instanceType, platform string) error {
	_, err := db.conn.Exec(
		`INSERT INTO instances (instance_id, name, ip_address, state, launch_time, instance_type, platform, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, datetime('now'))
		 ON CONFLICT(instance_id) DO UPDATE SET
		   name = ?, ip_address = ?, state = ?, launch_time = ?, instance_type = ?, updated_at = datetime('now')`,
		instanceID, name, ip, state, launchTime, instanceType, platform,
		name, ip, state, launchTime, instanceType,
	)
	return err
}

func (db *DB) GetAllInstances() ([]types.ManagedInstance, error) {
	rows, err := db.conn.Query(
		`SELECT instance_id, name, platform, platform_name, platform_version, ip_address, state, instance_type, ping_status, agent_version, last_ping
		 FROM instances ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var instances []types.ManagedInstance
	for rows.Next() {
		var inst types.ManagedInstance
		err := rows.Scan(&inst.InstanceID, &inst.Name, &inst.Platform, &inst.PlatformName, &inst.PlatformVersion,
			&inst.IPAddress, &inst.State, &inst.InstanceType, &inst.PingStatus, &inst.AgentVersion, &inst.LastPing)
		if err != nil {
			return nil, err
		}
		instances = append(instances, inst)
	}
	if instances == nil {
		instances = []types.ManagedInstance{}
	}
	return instances, nil
}

func (db *DB) GetInstance(instanceID string) (*types.ManagedInstance, error) {
	var inst types.ManagedInstance
	err := db.conn.QueryRow(
		`SELECT instance_id, name, platform, platform_name, platform_version, ip_address, state, instance_type, ping_status, agent_version, last_ping
		 FROM instances WHERE instance_id = ?`, instanceID,
	).Scan(&inst.InstanceID, &inst.Name, &inst.Platform, &inst.PlatformName, &inst.PlatformVersion,
		&inst.IPAddress, &inst.State, &inst.InstanceType, &inst.PingStatus, &inst.AgentVersion, &inst.LastPing)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &inst, nil
}

// GetInstanceNameMap returns a map of instance_id -> name for the given IDs.
func (db *DB) GetInstanceNameMap(ids []string) (map[string]string, error) {
	result := make(map[string]string, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	query := `SELECT instance_id, name FROM instances WHERE instance_id IN (?` + strings.Repeat(",?", len(ids)-1) + `)`
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err == nil {
			result[id] = name
		}
	}
	return result, nil
}

// ─── Patch States ─────────────────────────────────────────────────────────────

func (db *DB) UpsertPatchState(item *types.PatchComplianceItem) error {
	_, err := db.conn.Exec(
		`INSERT INTO patch_states (instance_id, baseline_id, compliance_status, installed_count, missing_count, failed_count, critical_count, important_count, high_count, medium_count, low_count, last_scan_time, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'))
		 ON CONFLICT(instance_id) DO UPDATE SET
		   baseline_id = ?, compliance_status = ?, installed_count = ?, missing_count = ?,
		   failed_count = ?, critical_count = ?, important_count = ?, high_count = ?, medium_count = ?, low_count = ?, last_scan_time = ?, updated_at = datetime('now')`,
		item.InstanceID, item.BaselineID, item.ComplianceStatus, item.InstalledCount, item.MissingCount, item.FailedCount,
		item.SeverityCounts.Critical, item.SeverityCounts.Important, item.SeverityCounts.High, item.SeverityCounts.Medium, item.SeverityCounts.Low, item.LastScanTime,
		item.BaselineID, item.ComplianceStatus, item.InstalledCount, item.MissingCount,
		item.FailedCount, item.SeverityCounts.Critical, item.SeverityCounts.Important, item.SeverityCounts.High, item.SeverityCounts.Medium, item.SeverityCounts.Low, item.LastScanTime,
	)
	return err
}

func (db *DB) GetAllPatchStates() ([]types.PatchComplianceItem, error) {
	rows, err := db.conn.Query(
		`SELECT ps.instance_id, COALESCE(i.name, ''),
		        COALESCE(i.platform, ''), COALESCE(i.platform_name, ''),
		        COALESCE(i.instance_type, ''), COALESCE(i.state, ''),
		        COALESCE(i.ip_address, ''), COALESCE(i.agent_version, ''),
		        ps.baseline_id, COALESCE(b.name, ''), ps.compliance_status,
		        ps.installed_count, ps.missing_count, ps.failed_count,
		        ps.critical_count, ps.important_count, ps.high_count, ps.medium_count, ps.low_count,
		        ps.last_scan_time
		 FROM patch_states ps
		 LEFT JOIN instances i ON ps.instance_id = i.instance_id
		 LEFT JOIN baselines b ON ps.baseline_id = b.baseline_id
		 ORDER BY ps.compliance_status DESC, ps.missing_count DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []types.PatchComplianceItem
	for rows.Next() {
		var item types.PatchComplianceItem
		err := rows.Scan(
			&item.InstanceID, &item.InstanceName,
			&item.Platform, &item.OperatingSystem,
			&item.InstanceType, &item.State,
			&item.IPAddress, &item.AgentVersion,
			&item.BaselineID, &item.BaselineName, &item.ComplianceStatus,
			&item.InstalledCount, &item.MissingCount, &item.FailedCount,
			&item.SeverityCounts.Critical, &item.SeverityCounts.Important, &item.SeverityCounts.High, &item.SeverityCounts.Medium, &item.SeverityCounts.Low,
			&item.LastScanTime,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if items == nil {
		items = []types.PatchComplianceItem{}
	}
	return items, nil
}

// ─── Patches ──────────────────────────────────────────────────────────────────

func (db *DB) ReplaceInstancePatches(instanceID string, patches []types.PatchDetail) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec("DELETE FROM patches WHERE instance_id = ?", instanceID)
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare(
		`INSERT INTO patches (instance_id, title, kb_id, classification, severity, status, cve_ids, installed_time, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, datetime('now'))`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, p := range patches {
		_, err = stmt.Exec(instanceID, p.Title, p.KbID, p.Classification, p.Severity, p.Status, p.CVEIds, p.InstalledTime)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (db *DB) GetInstancePatches(instanceID string) ([]types.PatchDetail, error) {
	rows, err := db.conn.Query(
		`SELECT title, kb_id, COALESCE(classification,''), severity, status, COALESCE(cve_ids,''), installed_time
		 FROM patches WHERE instance_id = ? ORDER BY severity, title`, instanceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var patches []types.PatchDetail
	for rows.Next() {
		var p types.PatchDetail
		err := rows.Scan(&p.Title, &p.KbID, &p.Classification, &p.Severity, &p.Status, &p.CVEIds, &p.InstalledTime)
		if err != nil {
			return nil, err
		}
		patches = append(patches, p)
	}
	if patches == nil {
		patches = []types.PatchDetail{}
	}
	return patches, nil
}

// ─── Instance Detail ────────────────────────────────────────────────��─────────

func (db *DB) GetInstanceDetail(instanceID string) (types.InstanceDetail, error) {
	var detail types.InstanceDetail

	err := db.conn.QueryRow(
		`SELECT i.instance_id, i.name, i.platform, COALESCE(i.platform_name,''),
		        COALESCE(i.platform_version,''),
		        COALESCE(i.state,''), COALESCE(i.instance_type,''), i.ip_address,
		        COALESCE(i.launch_time,''), COALESCE(i.agent_version,''),
		        COALESCE(ps.baseline_id, ''), COALESCE(b.name, ''),
		        COALESCE(ps.compliance_status, 'UNKNOWN'), COALESCE(ps.installed_count, 0),
		        COALESCE(ps.missing_count, 0), COALESCE(ps.failed_count, 0)
		 FROM instances i
		 LEFT JOIN patch_states ps ON i.instance_id = ps.instance_id
		 LEFT JOIN baselines b ON ps.baseline_id = b.baseline_id
		 WHERE i.instance_id = ?`, instanceID,
	).Scan(
		&detail.InstanceID, &detail.Name, &detail.Platform, &detail.OperatingSystem,
		&detail.PlatformVersion,
		&detail.State, &detail.InstanceType, &detail.IPAddress,
		&detail.LaunchTime, &detail.AgentVersion,
		&detail.BaselineID, &detail.BaselineName,
		&detail.ComplianceStatus, &detail.InstalledCount, &detail.MissingCount, &detail.FailedCount,
	)
	if err != nil {
		return detail, err
	}

	patches, err := db.GetInstancePatches(instanceID)
	if err != nil {
		return detail, err
	}
	detail.Patches = patches

	return detail, nil
}

// ─── Maintenance Windows ──────────────────────────────────────────────────────

func (db *DB) UpsertMaintenanceWindow(mw *types.MaintenanceWindow) error {
	_, err := db.conn.Exec(
		`INSERT INTO maintenance_windows (window_id, name, schedule, duration_hours, cutoff_hours, enabled, next_execution_time, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, datetime('now'))
		 ON CONFLICT(window_id) DO UPDATE SET
		   name = ?, schedule = ?, duration_hours = ?, cutoff_hours = ?,
		   enabled = ?, next_execution_time = ?, updated_at = datetime('now')`,
		mw.WindowID, mw.Name, mw.Schedule, mw.DurationHours, mw.CutoffHours, boolToInt(mw.Enabled), mw.NextExecutionTime,
		mw.Name, mw.Schedule, mw.DurationHours, mw.CutoffHours, boolToInt(mw.Enabled), mw.NextExecutionTime,
	)
	return err
}

func (db *DB) GetAllMaintenanceWindows() ([]types.MaintenanceWindow, error) {
	rows, err := db.conn.Query(
		`SELECT window_id, name, schedule, duration_hours, cutoff_hours, enabled, next_execution_time
		 FROM maintenance_windows ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var windows []types.MaintenanceWindow
	for rows.Next() {
		var w types.MaintenanceWindow
		var enabled int
		err := rows.Scan(&w.WindowID, &w.Name, &w.Schedule, &w.DurationHours, &w.CutoffHours, &enabled, &w.NextExecutionTime)
		if err != nil {
			return nil, err
		}
		w.Enabled = enabled != 0
		windows = append(windows, w)
	}
	if windows == nil {
		windows = []types.MaintenanceWindow{}
	}
	return windows, nil
}

// ─── Window Tasks ��────────────────────────────────────────────────────────────

func (db *DB) UpsertWindowTask(t *types.WindowTask) error {
	_, err := db.conn.Exec(
		`INSERT OR REPLACE INTO window_tasks (window_task_id, window_id, name, task_arn, task_type, operation, priority, max_concurrency, max_errors, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'))`,
		t.WindowTaskID, t.WindowID, t.Name, t.TaskArn, t.TaskType, t.Operation, t.Priority, t.MaxConcurrency, t.MaxErrors,
	)
	return err
}

func (db *DB) GetWindowTasks(windowID string) ([]types.WindowTask, error) {
	rows, err := db.conn.Query(
		`SELECT window_task_id, window_id, name, task_arn, task_type, operation, priority, max_concurrency, max_errors
		 FROM window_tasks WHERE window_id = ? ORDER BY priority`, windowID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []types.WindowTask
	for rows.Next() {
		var t types.WindowTask
		err := rows.Scan(&t.WindowTaskID, &t.WindowID, &t.Name, &t.TaskArn, &t.TaskType, &t.Operation, &t.Priority, &t.MaxConcurrency, &t.MaxErrors)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	if tasks == nil {
		tasks = []types.WindowTask{}
	}
	return tasks, nil
}

// GetWindowOperationMap returns a map of window_id → patch operation (Install/Scan).
// If a window has both Install and Scan tasks, Install takes precedence.
func (db *DB) GetWindowOperationMap() (map[string]string, error) {
	rows, err := db.conn.Query(
		`SELECT window_id, operation FROM window_tasks WHERE operation != '' ORDER BY window_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]string)
	for rows.Next() {
		var wid, op string
		if err := rows.Scan(&wid, &op); err != nil {
			return nil, err
		}
		if existing, ok := result[wid]; !ok || (op == "Install" && existing != "Install") {
			result[wid] = op
		}
	}
	return result, nil
}

// ─── Window Targets ───────────────────────────────────────────────────────────

func (db *DB) UpsertWindowTarget(t *types.WindowTarget) error {
	targetsJSON, _ := json.Marshal(t.Targets)
	_, err := db.conn.Exec(
		`INSERT OR REPLACE INTO window_targets (window_target_id, window_id, resource_type, targets_json, updated_at)
		 VALUES (?, ?, ?, ?, datetime('now'))`,
		t.WindowTargetID, t.WindowID, t.ResourceType, string(targetsJSON),
	)
	return err
}

func (db *DB) GetWindowTargets(windowID string) ([]types.WindowTarget, error) {
	rows, err := db.conn.Query(
		`SELECT window_target_id, window_id, resource_type, targets_json
		 FROM window_targets WHERE window_id = ?`, windowID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var targets []types.WindowTarget
	for rows.Next() {
		var t types.WindowTarget
		var targetsJSON string
		err := rows.Scan(&t.WindowTargetID, &t.WindowID, &t.ResourceType, &targetsJSON)
		if err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(targetsJSON), &t.Targets)
		if t.Targets == nil {
			t.Targets = []types.TargetEntry{}
		}
		targets = append(targets, t)
	}
	if targets == nil {
		targets = []types.WindowTarget{}
	}
	return targets, nil
}

func (db *DB) ResolveTargetInstances(windowID, targetID string) ([]types.ManagedInstance, error) {
	// Get the target definition
	var targetsJSON string
	err := db.conn.QueryRow(
		`SELECT targets_json FROM window_targets WHERE window_target_id = ? AND window_id = ?`, targetID, windowID,
	).Scan(&targetsJSON)
	if err != nil {
		return []types.ManagedInstance{}, nil
	}

	var entries []types.TargetEntry
	_ = json.Unmarshal([]byte(targetsJSON), &entries)

	// If target uses InstanceIds, look them up directly
	for _, e := range entries {
		if e.Key == "InstanceIds" {
			var instances []types.ManagedInstance
			for _, id := range e.Values {
				inst, err := db.GetInstance(id)
				if err == nil && inst != nil {
					instances = append(instances, *inst)
				}
			}
			if instances == nil {
				instances = []types.ManagedInstance{}
			}
			return instances, nil
		}
	}

	// For resource group targets, resolve group members
	for _, e := range entries {
		if e.Key == "resource-groups:Name" || e.Key == "ResourceGroup" {
			var instances []types.ManagedInstance
			for _, groupName := range e.Values {
				members, err := db.GetResourceGroupMembers(groupName)
				if err == nil {
					instances = append(instances, members...)
				}
			}
			if instances == nil {
				instances = []types.ManagedInstance{}
			}
			return instances, nil
		}
	}

	// For tag-based targets, return all instances (simplified — full resolution requires tag matching)
	return db.GetAllInstances()
}

// ─── Executions ───────────────────────────────────────────────────────────────

func (db *DB) UpsertExecution(ex *types.ExecutionRecord) error {
	_, err := db.conn.Exec(
		`INSERT INTO executions (window_execution_id, window_id, status, start_time, end_time, updated_at)
		 VALUES (?, ?, ?, ?, ?, datetime('now'))
		 ON CONFLICT(window_execution_id) DO UPDATE SET
		   status = ?, start_time = ?, end_time = ?, updated_at = datetime('now')`,
		ex.WindowExecutionID, ex.WindowID, ex.Status, ex.StartTime, ex.EndTime,
		ex.Status, ex.StartTime, ex.EndTime,
	)
	return err
}

func (db *DB) GetExecution(executionID string) (*types.ExecutionRecord, error) {
	var ex types.ExecutionRecord
	err := db.conn.QueryRow(
		`SELECT window_execution_id, window_id, status, start_time, end_time
		 FROM executions WHERE window_execution_id = ?`, executionID,
	).Scan(&ex.WindowExecutionID, &ex.WindowID, &ex.Status, &ex.StartTime, &ex.EndTime)
	if err != nil {
		return nil, err
	}
	return &ex, nil
}

func (db *DB) GetWindowExecutions(windowID string) ([]types.ExecutionRecord, error) {
	rows, err := db.conn.Query(
		`SELECT window_execution_id, window_id, status, start_time, end_time
		 FROM executions WHERE window_id = ? ORDER BY start_time DESC`, windowID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var execs []types.ExecutionRecord
	for rows.Next() {
		var ex types.ExecutionRecord
		err := rows.Scan(&ex.WindowExecutionID, &ex.WindowID, &ex.Status, &ex.StartTime, &ex.EndTime)
		if err != nil {
			return nil, err
		}
		execs = append(execs, ex)
	}
	if execs == nil {
		execs = []types.ExecutionRecord{}
	}
	return execs, nil
}

// GetAllExecutionRecords returns all execution records (used for time-based matching).
func (db *DB) GetAllExecutionRecords() ([]types.ExecutionRecord, error) {
	rows, err := db.conn.Query(
		`SELECT window_execution_id, window_id, status, start_time, end_time
		 FROM executions ORDER BY start_time DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var execs []types.ExecutionRecord
	for rows.Next() {
		var ex types.ExecutionRecord
		err := rows.Scan(&ex.WindowExecutionID, &ex.WindowID, &ex.Status, &ex.StartTime, &ex.EndTime)
		if err != nil {
			return nil, err
		}
		execs = append(execs, ex)
	}
	if execs == nil {
		execs = []types.ExecutionRecord{}
	}
	return execs, nil
}

func (db *DB) GetRecentExecutions(limit int) ([]types.ExecutionRecord, error) {
	rows, err := db.conn.Query(
		`SELECT window_execution_id, window_id, status, start_time, end_time
		 FROM executions ORDER BY start_time DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var execs []types.ExecutionRecord
	for rows.Next() {
		var ex types.ExecutionRecord
		err := rows.Scan(&ex.WindowExecutionID, &ex.WindowID, &ex.Status, &ex.StartTime, &ex.EndTime)
		if err != nil {
			return nil, err
		}
		execs = append(execs, ex)
	}
	if execs == nil {
		execs = []types.ExecutionRecord{}
	}
	return execs, nil
}

// ─── Task Invocations ────────────────────────────────────────────���────────────

// ─── Execution Tasks ─────────────────────────────────────────────────────────


// HasCompletedExecutionTasks returns true if the execution has tasks AND all tasks are in a terminal state.
// This prevents skipping re-sync for executions whose tasks were captured mid-flight.
func (db *DB) HasCompletedExecutionTasks(executionID string) bool {
	var total, pending int
	db.conn.QueryRow("SELECT COUNT(*) FROM execution_tasks WHERE execution_id = ?", executionID).Scan(&total)
	if total == 0 {
		return false
	}
	db.conn.QueryRow(
		`SELECT COUNT(*) FROM execution_tasks WHERE execution_id = ?
		 AND status NOT IN ('SUCCESS','FAILED','TIMED_OUT','CANCELLED')`, executionID).Scan(&pending)
	return pending == 0
}

func (db *DB) HasExecutionTasks(executionID string) bool {
	var count int
	db.conn.QueryRow("SELECT COUNT(*) FROM execution_tasks WHERE execution_id = ?", executionID).Scan(&count)
	return count > 0
}

func (db *DB) UpsertExecutionTask(t *types.ExecutionTask) error {
	_, err := db.conn.Exec(
		`INSERT OR REPLACE INTO execution_tasks (task_execution_id, execution_id, task_arn, task_type, status, start_time, end_time, priority, command_id, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'))`,
		t.TaskExecutionID, t.ExecutionID, t.TaskArn, t.TaskType, t.Status, t.StartTime, t.EndTime, t.Priority, t.CommandID,
	)
	return err
}

func (db *DB) GetExecutionTasks(executionID string) ([]types.ExecutionTask, error) {
	rows, err := db.conn.Query(
		`SELECT task_execution_id, execution_id, task_arn, task_type, status, start_time, end_time, priority, command_id
		 FROM execution_tasks WHERE execution_id = ? ORDER BY priority, start_time`, executionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []types.ExecutionTask
	for rows.Next() {
		var t types.ExecutionTask
		err := rows.Scan(&t.TaskExecutionID, &t.ExecutionID, &t.TaskArn, &t.TaskType, &t.Status, &t.StartTime, &t.EndTime, &t.Priority, &t.CommandID)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	if tasks == nil {
		tasks = []types.ExecutionTask{}
	}
	return tasks, nil
}

// ─── Task Invocations ────────────────────────────────────────────────────────

func (db *DB) UpsertTaskInvocation(inv *types.TaskInvocation, executionID string) error {
	_, err := db.conn.Exec(
		`INSERT OR REPLACE INTO task_invocations (invocation_id, execution_id, instance_id, task_execution_id, command_id, document_name, status, status_detail, start_time, end_time, output, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'))`,
		inv.InvocationID, executionID, inv.InstanceID, inv.TaskExecutionID, inv.CommandID, inv.DocumentName, inv.Status, inv.StatusDetail, inv.StartTime, inv.EndTime, inv.Output,
	)
	return err
}

func (db *DB) GetTaskInvocations(executionID string) ([]types.TaskInvocation, error) {
	rows, err := db.conn.Query(
		`SELECT invocation_id, instance_id, command_id, task_execution_id, document_name, status, status_detail, start_time, end_time, output
		 FROM task_invocations WHERE execution_id = ? ORDER BY start_time`, executionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var invocations []types.TaskInvocation
	for rows.Next() {
		var inv types.TaskInvocation
		err := rows.Scan(&inv.InvocationID, &inv.InstanceID, &inv.CommandID, &inv.TaskExecutionID, &inv.DocumentName, &inv.Status, &inv.StatusDetail, &inv.StartTime, &inv.EndTime, &inv.Output)
		if err != nil {
			return nil, err
		}
		invocations = append(invocations, inv)
	}
	if invocations == nil {
		invocations = []types.TaskInvocation{}
	}
	return invocations, nil
}

// GetLastInvocationStatusMap returns the most recent Install invocation status and time per instance.
// It joins through execution_tasks → executions → window_tasks to find only Install operations.
func (db *DB) GetLastInvocationStatusMap() (map[string][2]string, error) {
	result := make(map[string][2]string)
	rows, err := db.conn.Query(
		`SELECT ti.instance_id, ti.status, ti.start_time
		 FROM task_invocations ti
		 JOIN execution_tasks et ON et.task_execution_id = ti.task_execution_id
		 JOIN executions e ON e.window_execution_id = et.execution_id
		 JOIN window_tasks wt ON wt.window_id = e.window_id AND wt.priority = et.priority
		 WHERE wt.operation = 'Install'
		   AND (ti.instance_id, ti.start_time) IN (
		     SELECT ti2.instance_id, MAX(ti2.start_time)
		     FROM task_invocations ti2
		     JOIN execution_tasks et2 ON et2.task_execution_id = ti2.task_execution_id
		     JOIN executions e2 ON e2.window_execution_id = et2.execution_id
		     JOIN window_tasks wt2 ON wt2.window_id = e2.window_id AND wt2.priority = et2.priority
		     WHERE wt2.operation = 'Install'
		     GROUP BY ti2.instance_id
		   )`)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, status, startTime string
		if err := rows.Scan(&id, &status, &startTime); err == nil {
			result[id] = [2]string{status, startTime}
		}
	}
	return result, nil
}

// GetTaskInvocationsByTask returns invocations for a specific task within an execution.
func (db *DB) GetTaskInvocationsByTask(taskExecutionID string) ([]types.TaskInvocation, error) {
	rows, err := db.conn.Query(
		`SELECT invocation_id, instance_id, command_id, task_execution_id, document_name, status, status_detail, start_time, end_time, output
		 FROM task_invocations WHERE task_execution_id = ? ORDER BY start_time`, taskExecutionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var invocations []types.TaskInvocation
	for rows.Next() {
		var inv types.TaskInvocation
		err := rows.Scan(&inv.InvocationID, &inv.InstanceID, &inv.CommandID, &inv.TaskExecutionID, &inv.DocumentName, &inv.Status, &inv.StatusDetail, &inv.StartTime, &inv.EndTime, &inv.Output)
		if err != nil {
			return nil, err
		}
		invocations = append(invocations, inv)
	}
	if invocations == nil {
		invocations = []types.TaskInvocation{}
	}
	return invocations, nil
}

// GetTaskInvocationByCommand returns a single invocation matching a command ID and instance.
func (db *DB) GetTaskInvocationByCommand(commandID, instanceID string) (*types.TaskInvocation, error) {
	var inv types.TaskInvocation
	err := db.conn.QueryRow(
		`SELECT invocation_id, instance_id, command_id, task_execution_id, document_name, status, status_detail, start_time, end_time, output
		 FROM task_invocations WHERE command_id = ? AND instance_id = ?`, commandID, instanceID,
	).Scan(&inv.InvocationID, &inv.InstanceID, &inv.CommandID, &inv.TaskExecutionID, &inv.DocumentName, &inv.Status, &inv.StatusDetail, &inv.StartTime, &inv.EndTime, &inv.Output)
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

// GetComplianceDelta derives what patches were installed during an execution window.
func (db *DB) GetComplianceDelta(executionID string) (*types.ComplianceDelta, error) {
	// 1. Get execution record
	exec, err := db.GetExecution(executionID)
	if err != nil || exec == nil {
		return nil, err
	}

	delta := &types.ComplianceDelta{
		ExecutionID: executionID,
		Status:      exec.Status,
		StartTime:   exec.StartTime,
		EndTime:     exec.EndTime,
	}

	endTime := exec.StartTime // fallback if no end_time
	if exec.EndTime != nil {
		endTime = *exec.EndTime
	}

	// 2. Get participating instance IDs
	instanceRows, err := db.conn.Query(
		`SELECT DISTINCT instance_id FROM task_invocations WHERE execution_id = ?`, executionID)
	if err != nil {
		return nil, err
	}
	defer instanceRows.Close()

	var instanceIDs []string
	for instanceRows.Next() {
		var id string
		if err := instanceRows.Scan(&id); err != nil {
			return nil, err
		}
		instanceIDs = append(instanceIDs, id)
	}
	if len(instanceIDs) == 0 {
		delta.InstanceDeltas = []types.InstanceComplianceDelta{}
		return delta, nil
	}

	// 3. Get instance names
	nameMap, _ := db.GetInstanceNameMap(instanceIDs)

	// 4. For each instance, find patches installed during the window
	for _, instID := range instanceIDs {
		patchRows, err := db.conn.Query(
			`SELECT title, kb_id, COALESCE(classification,''), COALESCE(severity,''),
			        status, COALESCE(cve_ids,''), installed_time
			 FROM patches
			 WHERE instance_id = ?
			   AND installed_time IS NOT NULL
			   AND installed_time >= ?
			   AND installed_time <= ?
			 ORDER BY installed_time`, instID, exec.StartTime, endTime)
		if err != nil {
			return nil, err
		}

		var patches []types.PatchDetail
		for patchRows.Next() {
			var p types.PatchDetail
			if err := patchRows.Scan(&p.Title, &p.KbID, &p.Classification, &p.Severity,
				&p.Status, &p.CVEIds, &p.InstalledTime); err != nil {
				patchRows.Close()
				return nil, err
			}
			patches = append(patches, p)
		}
		patchRows.Close()

		// Get current missing count from patch_states
		var currentMissing int
		db.conn.QueryRow(`SELECT COALESCE(missing_count, 0) FROM patch_states WHERE instance_id = ?`,
			instID).Scan(&currentMissing)

		installed := len(patches)
		beforeMissing := currentMissing + installed

		inst := types.InstanceComplianceDelta{
			InstanceID:       instID,
			InstanceName:     nameMap[instID],
			PatchesInstalled: installed,
			BeforeMissing:    beforeMissing,
			AfterMissing:     currentMissing,
			Patches:          patches,
		}
		if inst.Patches == nil {
			inst.Patches = []types.PatchDetail{}
		}

		delta.InstanceDeltas = append(delta.InstanceDeltas, inst)
		delta.PatchesInstalled += installed
		delta.BeforeMissing += beforeMissing
		delta.AfterMissing += currentMissing
	}

	delta.TotalInstances = len(instanceIDs)
	if delta.InstanceDeltas == nil {
		delta.InstanceDeltas = []types.InstanceComplianceDelta{}
	}
	return delta, nil
}

func (db *DB) GetInstancePatchHistory(instanceID string) ([]types.PatchHistoryRecord, error) {
	rows, err := db.conn.Query(
		`SELECT ti.invocation_id, ti.execution_id,
		        COALESCE(e.window_id, ''), COALESCE(mw.name, ''),
		        ti.status, ti.status_detail, ti.start_time, ti.end_time, ti.output,
		        ti.task_execution_id, COALESCE(et.priority, 0),
		        ti.document_name, ti.command_id,
		        COALESCE(wt.name, COALESCE(et.task_arn, '')),
		        COALESCE(wt.operation, '')
		 FROM task_invocations ti
		 LEFT JOIN executions e ON ti.execution_id = e.window_execution_id
		 LEFT JOIN maintenance_windows mw ON e.window_id = mw.window_id
		 LEFT JOIN execution_tasks et ON ti.task_execution_id = et.task_execution_id
		 LEFT JOIN window_tasks wt ON e.window_id = wt.window_id AND et.priority = wt.priority
		 WHERE ti.instance_id = ?
		 ORDER BY ti.start_time DESC`, instanceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []types.PatchHistoryRecord
	for rows.Next() {
		var r types.PatchHistoryRecord
		err := rows.Scan(&r.InvocationID, &r.ExecutionID, &r.WindowID, &r.WindowName,
			&r.Status, &r.StatusDetail, &r.StartTime, &r.EndTime, &r.Output,
			&r.TaskExecutionID, &r.Priority, &r.DocumentName, &r.CommandID,
			&r.TaskLabel, &r.Operation)
		if err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	if records == nil {
		records = []types.PatchHistoryRecord{}
	}
	return records, nil
}

// ─── Baselines ────────────────────────────────────────────────────────────────

func (db *DB) UpsertBaseline(bl *types.PatchBaseline) error {
	_, err := db.conn.Exec(
		`INSERT INTO baselines (baseline_id, name, operating_system, description, is_default, updated_at)
		 VALUES (?, ?, ?, ?, ?, datetime('now'))
		 ON CONFLICT(baseline_id) DO UPDATE SET
		   name = ?, operating_system = ?, description = ?, is_default = ?, updated_at = datetime('now')`,
		bl.BaselineID, bl.Name, bl.OperatingSystem, bl.Description, boolToInt(bl.IsDefault),
		bl.Name, bl.OperatingSystem, bl.Description, boolToInt(bl.IsDefault),
	)
	return err
}

func (db *DB) GetBaselineSummary(baselineID string) (*types.PatchBaseline, error) {
	var bl types.PatchBaseline
	var isDefault int
	err := db.conn.QueryRow(
		`SELECT baseline_id, name, operating_system, description, is_default
		 FROM baselines WHERE baseline_id = ?`, baselineID,
	).Scan(&bl.BaselineID, &bl.Name, &bl.OperatingSystem, &bl.Description, &isDefault)
	if err != nil {
		return nil, err
	}
	bl.IsDefault = isDefault != 0
	return &bl, nil
}

func (db *DB) GetAllBaselines() ([]types.PatchBaseline, error) {
	rows, err := db.conn.Query(
		`SELECT baseline_id, name, operating_system, description, is_default
		 FROM baselines ORDER BY is_default DESC, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var baselines []types.PatchBaseline
	for rows.Next() {
		var bl types.PatchBaseline
		var isDefault int
		err := rows.Scan(&bl.BaselineID, &bl.Name, &bl.OperatingSystem, &bl.Description, &isDefault)
		if err != nil {
			return nil, err
		}
		bl.IsDefault = isDefault != 0
		baselines = append(baselines, bl)
	}
	if baselines == nil {
		baselines = []types.PatchBaseline{}
	}
	return baselines, nil
}

// ─── SSM Documents ───────────────────────────────────────────────────────────

func (db *DB) UpsertSSMDocument(doc types.SSMDocumentDetail) error {
	_, err := db.conn.Exec(
		`INSERT OR REPLACE INTO ssm_documents
		 (document_name, document_type, document_format, document_version, schema_version,
		  owner, status, description, platform_types, target_type, content, created_date, source, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'custom', datetime('now'))`,
		doc.DocumentName, doc.DocumentType, doc.DocumentFormat, doc.DocumentVersion, doc.SchemaVersion,
		doc.Owner, doc.Status, doc.Description, doc.PlatformTypes, doc.TargetType, doc.Content, doc.CreatedDate,
	)
	return err
}

func (db *DB) UpsertMWReferencedDocument(doc types.SSMDocumentDetail) error {
	_, err := db.conn.Exec(
		`INSERT INTO ssm_documents
		 (document_name, document_type, document_format, document_version, schema_version,
		  owner, status, description, platform_types, target_type, content, created_date, source, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'mw-referenced', datetime('now'))
		 ON CONFLICT(document_name) DO UPDATE SET
		   document_type=excluded.document_type, document_format=excluded.document_format,
		   document_version=excluded.document_version, schema_version=excluded.schema_version,
		   owner=excluded.owner, status=excluded.status, description=excluded.description,
		   platform_types=excluded.platform_types, target_type=excluded.target_type,
		   content=excluded.content, created_date=excluded.created_date, updated_at=excluded.updated_at
		 WHERE source != 'custom'`,
		doc.DocumentName, doc.DocumentType, doc.DocumentFormat, doc.DocumentVersion, doc.SchemaVersion,
		doc.Owner, doc.Status, doc.Description, doc.PlatformTypes, doc.TargetType, doc.Content, doc.CreatedDate,
	)
	return err
}

func (db *DB) GetAllSSMDocuments() ([]types.SSMDocument, error) {
	rows, err := db.conn.Query(
		`SELECT document_name, document_type, document_format, document_version, schema_version,
		        owner, status, description, platform_types, target_type, created_date, source
		 FROM ssm_documents ORDER BY document_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var docs []types.SSMDocument
	for rows.Next() {
		var d types.SSMDocument
		err := rows.Scan(&d.DocumentName, &d.DocumentType, &d.DocumentFormat, &d.DocumentVersion,
			&d.SchemaVersion, &d.Owner, &d.Status, &d.Description, &d.PlatformTypes,
			&d.TargetType, &d.CreatedDate, &d.Source)
		if err != nil {
			return nil, err
		}
		docs = append(docs, d)
	}
	if docs == nil {
		docs = []types.SSMDocument{}
	}
	return docs, nil
}

func (db *DB) GetSSMDocument(name string) (*types.SSMDocumentDetail, error) {
	var d types.SSMDocumentDetail
	err := db.conn.QueryRow(
		`SELECT document_name, document_type, document_format, document_version, schema_version,
		        owner, status, description, platform_types, target_type, content, created_date, source
		 FROM ssm_documents WHERE document_name = ?`, name,
	).Scan(&d.DocumentName, &d.DocumentType, &d.DocumentFormat, &d.DocumentVersion,
		&d.SchemaVersion, &d.Owner, &d.Status, &d.Description, &d.PlatformTypes,
		&d.TargetType, &d.Content, &d.CreatedDate, &d.Source)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (db *DB) GetDistinctTaskDocumentNames() ([]string, error) {
	rows, err := db.conn.Query(`SELECT DISTINCT task_arn FROM window_tasks WHERE task_arn != ''`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var arn string
		if err := rows.Scan(&arn); err != nil {
			return nil, err
		}
		// Extract document name from ARN (last segment after /)
		parts := strings.Split(arn, "/")
		name := parts[len(parts)-1]
		if name != "" {
			names = append(names, name)
		}
	}
	return names, nil
}

func (db *DB) SSMDocumentExists(name string) bool {
	var count int
	db.conn.QueryRow(`SELECT COUNT(*) FROM ssm_documents WHERE document_name = ?`, name).Scan(&count)
	return count > 0
}

// ─── Inventory Applications ─────────────────────────────────────────────────

func (db *DB) UpsertInventoryApplication(app *types.InventoryApplication) error {
	_, err := db.conn.Exec(
		`INSERT OR REPLACE INTO inventory_applications
		 (instance_id, name, version, publisher, architecture, installed_time, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, datetime('now'))`,
		app.InstanceID, app.Name, app.Version, app.Publisher, app.Architecture, app.InstalledTime,
	)
	return err
}

func (db *DB) GetInstanceApplications(instanceID string) ([]types.InventoryApplication, error) {
	rows, err := db.conn.Query(
		`SELECT instance_id, name, version, publisher, architecture, installed_time
		 FROM inventory_applications WHERE instance_id = ? ORDER BY name`, instanceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []types.InventoryApplication
	for rows.Next() {
		var a types.InventoryApplication
		if err := rows.Scan(&a.InstanceID, &a.Name, &a.Version, &a.Publisher, &a.Architecture, &a.InstalledTime); err != nil {
			return nil, err
		}
		apps = append(apps, a)
	}
	if apps == nil {
		apps = []types.InventoryApplication{}
	}
	return apps, nil
}

func (db *DB) GetInstanceApplicationByName(instanceID, name string) (*types.InventoryApplication, error) {
	var a types.InventoryApplication
	// Try exact match first
	err := db.conn.QueryRow(
		`SELECT instance_id, name, version, publisher, architecture, installed_time
		 FROM inventory_applications WHERE instance_id = ? AND name = ?`, instanceID, name,
	).Scan(&a.InstanceID, &a.Name, &a.Version, &a.Publisher, &a.Architecture, &a.InstalledTime)
	if err == nil {
		return &a, nil
	}
	// Fallback: normalize both sides and compare (handles "7Zip"→"7zip" vs "7-Zip"→"7zip",
	// "NotepadPlusPlus"→"notepadplusplus" vs "Notepad++"→"notepadplusplus")
	apps, err2 := db.GetInstanceApplications(instanceID)
	if err2 != nil {
		return nil, err
	}
	norm := NormalizeAppName(name)
	for i := range apps {
		if NormalizeAppName(apps[i].Name) == norm {
			return &apps[i], nil
		}
	}
	return nil, err
}

// NormalizeAppName strips punctuation and lowercases for fuzzy matching.
// e.g. "7-Zip" → "7zip", "Notepad++" → "notepadplusplus", "NotepadPlusPlus" → "notepadplusplus"
func NormalizeAppName(name string) string {
	// Replace ++ with plusplus before stripping, so Notepad++ matches NotepadPlusPlus
	name = strings.ReplaceAll(name, "++", "plusplus")
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (db *DB) ClearInstanceInventory(instanceID string) error {
	_, err := db.conn.Exec(`DELETE FROM inventory_applications WHERE instance_id = ?`, instanceID)
	return err
}

// ─── Resource Groups ─────────────────────────────────────────────────────────

func (db *DB) UpsertResourceGroup(name, description, query string) error {
	_, err := db.conn.Exec(
		`INSERT OR REPLACE INTO resource_groups (group_name, description, query, updated_at)
		 VALUES (?, ?, ?, datetime('now'))`,
		name, description, query,
	)
	return err
}

func (db *DB) SetResourceGroupMembers(groupName string, instanceIDs []string) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec("DELETE FROM resource_group_members WHERE group_name = ?", groupName)
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare("INSERT OR REPLACE INTO resource_group_members (group_name, instance_id) VALUES (?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, id := range instanceIDs {
		_, err = stmt.Exec(groupName, id)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (db *DB) GetAllResourceGroups() ([]types.ResourceGroupDetail, error) {
	rows, err := db.conn.Query(
		`SELECT group_name, COALESCE(description,''), COALESCE(query,'') FROM resource_groups ORDER BY group_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []types.ResourceGroupDetail
	for rows.Next() {
		var g types.ResourceGroupDetail
		err := rows.Scan(&g.Name, &g.Description, &g.Query)
		if err != nil {
			return nil, err
		}

		// Get members
		memberRows, err := db.conn.Query(
			`SELECT rgm.instance_id, COALESCE(i.name, ''), COALESCE(i.platform, ''), COALESCE(i.ip_address, '')
			 FROM resource_group_members rgm
			 LEFT JOIN instances i ON rgm.instance_id = i.instance_id
			 WHERE rgm.group_name = ?`, g.Name)
		if err == nil {
			for memberRows.Next() {
				var inst types.ManagedInstance
				memberRows.Scan(&inst.InstanceID, &inst.Name, &inst.Platform, &inst.IPAddress)
				g.Instances = append(g.Instances, inst)
			}
			memberRows.Close()
		}

		if g.Instances == nil {
			g.Instances = []types.ManagedInstance{}
		}
		g.InstanceCount = len(g.Instances)
		groups = append(groups, g)
	}
	if groups == nil {
		groups = []types.ResourceGroupDetail{}
	}
	return groups, nil
}

func (db *DB) GetResourceGroupMembers(groupName string) ([]types.ManagedInstance, error) {
	rows, err := db.conn.Query(
		`SELECT i.instance_id, COALESCE(i.name,''), COALESCE(i.platform,''), COALESCE(i.platform_name,''), COALESCE(i.platform_version,''),
		        COALESCE(i.ip_address,''), COALESCE(i.ping_status,''), COALESCE(i.agent_version,''), COALESCE(i.last_ping,'')
		 FROM resource_group_members rgm
		 LEFT JOIN instances i ON rgm.instance_id = i.instance_id
		 WHERE rgm.group_name = ?`, groupName)
	if err != nil {
		return []types.ManagedInstance{}, err
	}
	defer rows.Close()
	var instances []types.ManagedInstance
	for rows.Next() {
		var inst types.ManagedInstance
		rows.Scan(&inst.InstanceID, &inst.Name, &inst.Platform, &inst.PlatformName, &inst.PlatformVersion,
			&inst.IPAddress, &inst.PingStatus, &inst.AgentVersion, &inst.LastPing)
		instances = append(instances, inst)
	}
	if instances == nil {
		instances = []types.ManagedInstance{}
	}
	return instances, nil
}

// ─── Calendar ─────────────────────────────────────────────────────────────────

func (db *DB) GetCalendarEntries(year, month int) ([]types.CalendarEntry, error) {
	start := fmt.Sprintf("%04d-%02d-01", year, month)
	endYear, endMonth := year, month+1
	if endMonth > 12 {
		endYear++
		endMonth = 1
	}
	end := fmt.Sprintf("%04d-%02d-01", endYear, endMonth)

	// Past executions
	rows, err := db.conn.Query(
		`SELECT e.window_execution_id, e.window_id, COALESCE(mw.name, ''),
		        e.status, e.start_time, e.end_time, COALESCE(mw.duration_hours, 0)
		 FROM executions e
		 LEFT JOIN maintenance_windows mw ON e.window_id = mw.window_id
		 WHERE e.start_time >= ? AND e.start_time < ?
		 ORDER BY e.start_time`, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []types.CalendarEntry
	for rows.Next() {
		var e types.CalendarEntry
		var execID string
		err := rows.Scan(&execID, &e.WindowID, &e.WindowName, &e.Status, &e.StartTime, &e.EndTime, &e.DurationHours)
		if err != nil {
			return nil, err
		}
		e.ID = execID
		e.ExecutionID = &execID
		entries = append(entries, e)
	}

	// Upcoming scheduled windows
	schedRows, err := db.conn.Query(
		`SELECT window_id, name, duration_hours, next_execution_time
		 FROM maintenance_windows
		 WHERE enabled = 1
		   AND next_execution_time IS NOT NULL
		   AND next_execution_time >= ?
		   AND next_execution_time < ?`, start, end)
	if err == nil {
		defer schedRows.Close()
		for schedRows.Next() {
			var wid, name, next string
			var dur int
			schedRows.Scan(&wid, &name, &dur, &next)
			entries = append(entries, types.CalendarEntry{
				ID:            wid + "-scheduled",
				WindowID:      wid,
				WindowName:    name,
				Status:        "SCHEDULED",
				StartTime:     next,
				DurationHours: dur,
			})
		}
	}

	if entries == nil {
		entries = []types.CalendarEntry{}
	}
	return entries, nil
}

// ─── Fleet Summary ────────────────────────────────────────────────────────────

func (db *DB) GetFleetSummary() (types.FleetSummary, error) {
	var summary types.FleetSummary

	db.conn.QueryRow("SELECT COUNT(*) FROM instances").Scan(&summary.TotalInstances)
	db.conn.QueryRow("SELECT COUNT(*) FROM patch_states WHERE compliance_status = 'COMPLIANT'").Scan(&summary.CompliantCount)
	db.conn.QueryRow("SELECT COUNT(*) FROM patch_states WHERE compliance_status = 'NON_COMPLIANT'").Scan(&summary.NonCompliantCount)
	db.conn.QueryRow("SELECT COUNT(*) FROM instances WHERE ping_status = '' AND agent_version = ''").Scan(&summary.UnmanagedCount)
	db.conn.QueryRow("SELECT COALESCE(SUM(missing_count), 0) FROM patch_states").Scan(&summary.MissingPatchCount)
	db.conn.QueryRow("SELECT COUNT(*) FROM maintenance_windows WHERE enabled = 1").Scan(&summary.ActiveWindows)

	execs, _ := db.GetRecentExecutions(5)
	summary.RecentExecutions = execs

	allStates, _ := db.GetAllPatchStates()
	for _, s := range allStates {
		if s.ComplianceStatus == "NON_COMPLIANT" {
			summary.NonCompliantInstances = append(summary.NonCompliantInstances, s)
		}
	}
	if summary.NonCompliantInstances == nil {
		summary.NonCompliantInstances = []types.PatchComplianceItem{}
	}
	if summary.RecentExecutions == nil {
		summary.RecentExecutions = []types.ExecutionRecord{}
	}

	return summary, nil
}

// ─── Active Window ────────────────────────────────────────────────────────────

func (db *DB) GetActiveWindowName() *[2]string {
	var windowID, windowName string
	err := db.conn.QueryRow(
		`SELECT e.window_id, COALESCE(mw.name, '')
		 FROM executions e
		 LEFT JOIN maintenance_windows mw ON e.window_id = mw.window_id
		 WHERE e.status IN ('IN_PROGRESS', 'PENDING')
		 ORDER BY e.start_time DESC LIMIT 1`,
	).Scan(&windowID, &windowName)
	if err != nil {
		return nil
	}
	return &[2]string{windowID, windowName}
}

// ─── Audit Log ────────────────────────────────────────────────────────────────

func (db *DB) EnsureAuditTable() {
	db.conn.Exec(`CREATE TABLE IF NOT EXISTS gateway_audit (
		id        INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp TEXT NOT NULL,
		service   TEXT NOT NULL,
		action    TEXT NOT NULL,
		allowed   INTEGER NOT NULL,
		context   TEXT NOT NULL DEFAULT ''
	)`)
}

// AuditEntry represents a gateway audit log record.
type AuditEntry struct {
	ID        int64  `json:"id"`
	Timestamp string `json:"timestamp"`
	Service   string `json:"service"`
	Action    string `json:"action"`
	Allowed   bool   `json:"allowed"`
	Context   string `json:"context"`
}

func (db *DB) InsertAuditEntry(timestamp, service, action string, allowed bool, context string) {
	a := 0
	if allowed {
		a = 1
	}
	db.conn.Exec(
		"INSERT INTO gateway_audit (timestamp, service, action, allowed, context) VALUES (?, ?, ?, ?, ?)",
		timestamp, service, action, a, context,
	)
}

func (db *DB) GetAuditLog(limit int) ([]AuditEntry, error) {
	rows, err := db.conn.Query(
		"SELECT id, timestamp, service, action, allowed, context FROM gateway_audit ORDER BY id DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []AuditEntry
	for rows.Next() {
		var e AuditEntry
		var allowed int
		rows.Scan(&e.ID, &e.Timestamp, &e.Service, &e.Action, &allowed, &e.Context)
		e.Allowed = allowed != 0
		entries = append(entries, e)
	}
	if entries == nil {
		entries = []AuditEntry{}
	}
	return entries, nil
}

// ClearAllData deletes all rows from every data table (used by demo mode).
func (db *DB) ClearAllData() {
	tables := []string{"instances", "patch_states", "patches", "maintenance_windows", "window_tasks", "window_targets", "executions", "execution_tasks", "task_invocations", "baselines", "resource_groups", "resource_group_members", "ssm_documents", "inventory_applications"}
	for _, t := range tables {
		db.conn.Exec("DELETE FROM " + t)
	}
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
