package database

import (
	"testing"

	"patchops/internal/types"
)

func newTestDB(t *testing.T) *DB {
	t.Helper()
	db, err := OpenAt(":memory:")
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// ─── Settings ────────────────────────────────────────────────────────────────

func TestGetSetting_Missing(t *testing.T) {
	db := newTestDB(t)
	if got := db.GetSetting("nonexistent"); got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestSetAndGetSetting(t *testing.T) {
	db := newTestDB(t)
	if err := db.SetSetting("theme", "dark"); err != nil {
		t.Fatal(err)
	}
	if got := db.GetSetting("theme"); got != "dark" {
		t.Errorf("expected dark, got %q", got)
	}
}

func TestSetSettingUpserts(t *testing.T) {
	db := newTestDB(t)
	db.SetSetting("key", "v1")
	db.SetSetting("key", "v2")
	if got := db.GetSetting("key"); got != "v2" {
		t.Errorf("expected v2, got %q", got)
	}
}

func TestGetSettingOr(t *testing.T) {
	db := newTestDB(t)
	if got := db.GetSettingOr("missing", "fallback"); got != "fallback" {
		t.Errorf("expected fallback, got %q", got)
	}
	db.SetSetting("present", "value")
	if got := db.GetSettingOr("present", "fallback"); got != "value" {
		t.Errorf("expected value, got %q", got)
	}
}

func TestGetSettingInt(t *testing.T) {
	db := newTestDB(t)
	if got := db.GetSettingInt("missing", 42); got != 42 {
		t.Errorf("expected 42, got %d", got)
	}
	db.SetSettingInt("count", 7)
	if got := db.GetSettingInt("count", 42); got != 7 {
		t.Errorf("expected 7, got %d", got)
	}
}

// ─── Instances ───────────────────────────────────────────────────────────────

func TestUpsertAndGetInstance(t *testing.T) {
	db := newTestDB(t)
	inst := &types.ManagedInstance{
		InstanceID:  "i-001",
		Platform:    "Linux",
		PingStatus:  "Online",
		AgentVersion: "3.0",
	}
	if err := db.UpsertInstance(inst); err != nil {
		t.Fatal(err)
	}

	got, err := db.GetInstance("i-001")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("expected instance, got nil")
	}
	if got.Platform != "Linux" {
		t.Errorf("expected Linux, got %q", got.Platform)
	}
}

func TestGetInstance_NotFound(t *testing.T) {
	db := newTestDB(t)
	got, err := db.GetInstance("i-nonexistent")
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Error("expected nil for nonexistent instance")
	}
}

func TestGetAllInstances_Empty(t *testing.T) {
	db := newTestDB(t)
	instances, err := db.GetAllInstances()
	if err != nil {
		t.Fatal(err)
	}
	if len(instances) != 0 {
		t.Errorf("expected 0 instances, got %d", len(instances))
	}
}

func TestGetInstanceNameMap(t *testing.T) {
	db := newTestDB(t)
	db.UpsertInstance(&types.ManagedInstance{InstanceID: "i-001"})
	db.UpdateInstanceName("i-001", "web-1", "10.0.0.1")
	db.UpsertInstance(&types.ManagedInstance{InstanceID: "i-002"})
	db.UpdateInstanceName("i-002", "web-2", "10.0.0.2")

	m, err := db.GetInstanceNameMap([]string{"i-001", "i-002", "i-999"})
	if err != nil {
		t.Fatal(err)
	}
	if m["i-001"] != "web-1" || m["i-002"] != "web-2" {
		t.Errorf("unexpected name map: %v", m)
	}
	if _, ok := m["i-999"]; ok {
		t.Error("expected i-999 to be absent")
	}
}

// ─── Patch States ────────────────────────────────────────────────────────────

func TestUpsertAndGetPatchStates(t *testing.T) {
	db := newTestDB(t)
	db.UpsertInstance(&types.ManagedInstance{InstanceID: "i-001"})
	db.UpsertPatchState(&types.PatchComplianceItem{
		InstanceID:       "i-001",
		BaselineID:       "pb-001",
		ComplianceStatus: "NON_COMPLIANT",
		MissingCount:     3,
		SeverityCounts:   types.SeverityCounts{Critical: 1, High: 2},
	})

	states, err := db.GetAllPatchStates()
	if err != nil {
		t.Fatal(err)
	}
	if len(states) != 1 {
		t.Fatalf("expected 1 state, got %d", len(states))
	}
	if states[0].MissingCount != 3 {
		t.Errorf("expected 3 missing, got %d", states[0].MissingCount)
	}
	if states[0].SeverityCounts.Critical != 1 {
		t.Errorf("expected 1 critical, got %d", states[0].SeverityCounts.Critical)
	}
}

// ─── Patches ─────────────────────────────────────────────────────────────────

func TestReplaceAndGetInstancePatches(t *testing.T) {
	db := newTestDB(t)
	patches := []types.PatchDetail{
		{Title: "KB001", KbID: "KB001", Severity: "Critical", Status: "Missing"},
		{Title: "KB002", KbID: "KB002", Severity: "Important", Status: "Installed"},
	}
	if err := db.ReplaceInstancePatches("i-001", patches); err != nil {
		t.Fatal(err)
	}

	got, err := db.GetInstancePatches("i-001")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 patches, got %d", len(got))
	}

	// Replace should clear old patches
	if err := db.ReplaceInstancePatches("i-001", patches[:1]); err != nil {
		t.Fatal(err)
	}
	got, _ = db.GetInstancePatches("i-001")
	if len(got) != 1 {
		t.Errorf("expected 1 patch after replace, got %d", len(got))
	}
}

// ─── Maintenance Windows ─────────────────────────────────────────────────────

func TestUpsertAndGetMaintenanceWindows(t *testing.T) {
	db := newTestDB(t)
	mw := &types.MaintenanceWindow{
		WindowID:      "mw-001",
		Name:          "Weekly Patch",
		Schedule:      "cron(0 2 ? * SUN *)",
		DurationHours: 3,
		CutoffHours:   1,
		Enabled:       true,
	}
	if err := db.UpsertMaintenanceWindow(mw); err != nil {
		t.Fatal(err)
	}

	windows, err := db.GetAllMaintenanceWindows()
	if err != nil {
		t.Fatal(err)
	}
	if len(windows) != 1 {
		t.Fatalf("expected 1 window, got %d", len(windows))
	}
	if !windows[0].Enabled {
		t.Error("expected window to be enabled")
	}
	if windows[0].DurationHours != 3 {
		t.Errorf("expected 3h duration, got %d", windows[0].DurationHours)
	}
}

// ─── Executions ──────────────────────────────────────────────────────────────

func TestExecutionCRUD(t *testing.T) {
	db := newTestDB(t)
	end := "2024-01-01T04:00:00Z"
	ex := &types.ExecutionRecord{
		WindowExecutionID: "exec-001",
		WindowID:          "mw-001",
		Status:            "SUCCESS",
		StartTime:         "2024-01-01T02:00:00Z",
		EndTime:           &end,
	}
	if err := db.UpsertExecution(ex); err != nil {
		t.Fatal(err)
	}

	got, err := db.GetExecution("exec-001")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "SUCCESS" {
		t.Errorf("expected SUCCESS, got %q", got.Status)
	}

	execs, err := db.GetWindowExecutions("mw-001")
	if err != nil {
		t.Fatal(err)
	}
	if len(execs) != 1 {
		t.Errorf("expected 1 execution, got %d", len(execs))
	}

	all, err := db.GetAllExecutionRecords()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 {
		t.Errorf("expected 1 total execution, got %d", len(all))
	}
}

func TestGetRecentExecutions(t *testing.T) {
	db := newTestDB(t)
	for i := 0; i < 10; i++ {
		db.UpsertExecution(&types.ExecutionRecord{
			WindowExecutionID: "exec-" + string(rune('a'+i)),
			WindowID:          "mw-001",
			Status:            "SUCCESS",
			StartTime:         "2024-01-01T0" + string(rune('0'+i)) + ":00:00Z",
		})
	}
	recent, err := db.GetRecentExecutions(3)
	if err != nil {
		t.Fatal(err)
	}
	if len(recent) != 3 {
		t.Errorf("expected 3 recent, got %d", len(recent))
	}
}

// ─── Baselines ───────────────────────────────────────────────────────────────

func TestBaselineCRUD(t *testing.T) {
	db := newTestDB(t)
	bl := &types.PatchBaseline{
		BaselineID:      "pb-001",
		Name:            "AmazonLinux2Default",
		OperatingSystem: "AMAZON_LINUX_2",
		IsDefault:       true,
	}
	if err := db.UpsertBaseline(bl); err != nil {
		t.Fatal(err)
	}

	got, err := db.GetBaselineSummary("pb-001")
	if err != nil {
		t.Fatal(err)
	}
	if !got.IsDefault {
		t.Error("expected is_default true")
	}

	all, err := db.GetAllBaselines()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 {
		t.Errorf("expected 1 baseline, got %d", len(all))
	}
}

// ─── Fleet Summary ───────────────────────────────────────────────────────────

func TestFleetSummary(t *testing.T) {
	db := newTestDB(t)

	// Add instances
	db.UpsertInstance(&types.ManagedInstance{InstanceID: "i-001", PingStatus: "Online", AgentVersion: "3.0"})
	db.UpsertInstance(&types.ManagedInstance{InstanceID: "i-002", PingStatus: "Online", AgentVersion: "3.0"})
	db.UpsertInstance(&types.ManagedInstance{InstanceID: "i-003"}) // unmanaged (no ping/agent)

	// Add patch states
	db.UpsertPatchState(&types.PatchComplianceItem{InstanceID: "i-001", ComplianceStatus: "COMPLIANT"})
	db.UpsertPatchState(&types.PatchComplianceItem{InstanceID: "i-002", ComplianceStatus: "NON_COMPLIANT", MissingCount: 5})

	// Add MW
	db.UpsertMaintenanceWindow(&types.MaintenanceWindow{WindowID: "mw-001", Enabled: true})

	summary, err := db.GetFleetSummary()
	if err != nil {
		t.Fatal(err)
	}
	if summary.TotalInstances != 3 {
		t.Errorf("expected 3 total, got %d", summary.TotalInstances)
	}
	if summary.CompliantCount != 1 {
		t.Errorf("expected 1 compliant, got %d", summary.CompliantCount)
	}
	if summary.NonCompliantCount != 1 {
		t.Errorf("expected 1 non-compliant, got %d", summary.NonCompliantCount)
	}
	if summary.UnmanagedCount != 1 {
		t.Errorf("expected 1 unmanaged, got %d", summary.UnmanagedCount)
	}
	if summary.MissingPatchCount != 5 {
		t.Errorf("expected 5 missing, got %d", summary.MissingPatchCount)
	}
	if summary.ActiveWindows != 1 {
		t.Errorf("expected 1 active window, got %d", summary.ActiveWindows)
	}
}

// ─── Attention Config Round-Trip ──────────────────────────────────────────────

func TestAttentionConfigRoundTrip(t *testing.T) {
	db := newTestDB(t)
	cfg := `{"failed_executions":{"enabled":false,"lookback_days":14,"threshold":2},"non_compliant":{"enabled":true,"threshold":1},"failed_patches":{"enabled":true,"threshold":1},"offline_instances":{"enabled":true,"threshold":1}}`
	if err := db.SetSetting("attention_config", cfg); err != nil {
		t.Fatal(err)
	}
	got := db.GetSetting("attention_config")
	if got != cfg {
		t.Errorf("round-trip failed:\ngot  %s\nwant %s", got, cfg)
	}
}

// ─── ClearAllData ────────────────────────────────────────────────────────────

func TestClearAllData(t *testing.T) {
	db := newTestDB(t)
	db.UpsertInstance(&types.ManagedInstance{InstanceID: "i-001"})
	db.UpsertBaseline(&types.PatchBaseline{BaselineID: "pb-001"})

	db.ClearAllData()

	instances, _ := db.GetAllInstances()
	if len(instances) != 0 {
		t.Errorf("expected 0 instances after clear, got %d", len(instances))
	}
	baselines, _ := db.GetAllBaselines()
	if len(baselines) != 0 {
		t.Errorf("expected 0 baselines after clear, got %d", len(baselines))
	}
}

// ─── Window Tasks & Targets ──────────────────────────────────────────────────

func TestWindowTasksAndTargets(t *testing.T) {
	db := newTestDB(t)
	db.UpsertWindowTask(&types.WindowTask{
		WindowTaskID: "wt-001",
		WindowID:     "mw-001",
		Name:         "PatchTask",
		Operation:    "Install",
		Priority:     1,
	})

	tasks, err := db.GetWindowTasks("mw-001")
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].Operation != "Install" {
		t.Errorf("unexpected tasks: %+v", tasks)
	}

	opMap, err := db.GetWindowOperationMap()
	if err != nil {
		t.Fatal(err)
	}
	if opMap["mw-001"] != "Install" {
		t.Errorf("expected Install, got %q", opMap["mw-001"])
	}

	db.UpsertWindowTarget(&types.WindowTarget{
		WindowTargetID: "wt-tgt-001",
		WindowID:       "mw-001",
		ResourceType:   "INSTANCE",
		Targets:        []types.TargetEntry{{Key: "InstanceIds", Values: []string{"i-001"}}},
	})

	targets, err := db.GetWindowTargets("mw-001")
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 1 {
		t.Errorf("expected 1 target, got %d", len(targets))
	}
	if len(targets[0].Targets) != 1 || targets[0].Targets[0].Key != "InstanceIds" {
		t.Errorf("unexpected target entries: %+v", targets[0].Targets)
	}
}

// ─── SSM Documents ───────────────────────────────────────────────────────────

func TestSSMDocumentCRUD(t *testing.T) {
	db := newTestDB(t)
	doc := types.SSMDocumentDetail{
		SSMDocument: types.SSMDocument{
			DocumentName: "AWS-RunPatchBaseline",
			DocumentType: "Command",
			Status:       "Active",
		},
		Content: "schemaVersion: '2.2'",
	}
	if err := db.UpsertSSMDocument(doc); err != nil {
		t.Fatal(err)
	}

	if !db.SSMDocumentExists("AWS-RunPatchBaseline") {
		t.Error("expected document to exist")
	}
	if db.SSMDocumentExists("nonexistent") {
		t.Error("expected nonexistent document to not exist")
	}

	got, err := db.GetSSMDocument("AWS-RunPatchBaseline")
	if err != nil {
		t.Fatal(err)
	}
	if got.Content != "schemaVersion: '2.2'" {
		t.Errorf("unexpected content: %q", got.Content)
	}

	all, err := db.GetAllSSMDocuments()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 {
		t.Errorf("expected 1 document, got %d", len(all))
	}
}

// ─── Resource Groups ─────────────────────────────────────────────────────────

func TestResourceGroups(t *testing.T) {
	db := newTestDB(t)
	db.UpsertInstance(&types.ManagedInstance{InstanceID: "i-001"})
	db.UpdateInstanceName("i-001", "web-1", "10.0.0.1")

	db.UpsertResourceGroup("prod-servers", "Production", "")
	db.SetResourceGroupMembers("prod-servers", []string{"i-001"})

	groups, err := db.GetAllResourceGroups()
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(groups))
	}
	if groups[0].Name != "prod-servers" {
		t.Errorf("expected prod-servers, got %q", groups[0].Name)
	}

	members, err := db.GetResourceGroupMembers("prod-servers")
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 1 || members[0].InstanceID != "i-001" {
		t.Errorf("unexpected members: %+v", members)
	}
	if members[0].Name != "web-1" {
		t.Errorf("expected name web-1, got %q", members[0].Name)
	}
}
