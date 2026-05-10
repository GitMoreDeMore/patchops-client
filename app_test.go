package main

import (
	"encoding/json"
	"testing"
	"time"

	"patchops/internal/testutil"
	"patchops/internal/types"
)

// newTestApp creates an App wired to mocks. Set function fields on the returned
// mocks before calling App methods.
func newTestApp() (*App, *testutil.MockStore, *testutil.MockAWSClient, *testutil.MockGateway) {
	db := &testutil.MockStore{}
	aws := &testutil.MockAWSClient{}
	gw := &testutil.MockGateway{}
	app := &App{
		db:      db,
		aws:     aws,
		gateway: gw,
	}
	return app, db, aws, gw
}

// ─── GetAttentionConfig ──────────────────────────────────────────────────────

func TestGetAttentionConfig_Default(t *testing.T) {
	app, _, _, _ := newTestApp()
	cfg, err := app.GetAttentionConfig()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.FailedExecutions.Enabled {
		t.Error("expected failed_executions enabled by default")
	}
	if cfg.FailedExecutions.LookbackDays != 7 {
		t.Errorf("expected 7 day lookback, got %d", cfg.FailedExecutions.LookbackDays)
	}
}

func TestGetAttentionConfig_FromDB(t *testing.T) {
	app, db, _, _ := newTestApp()
	saved := types.AttentionConfig{
		FailedExecutions: types.AttentionCategoryConfig{Enabled: false, LookbackDays: 14, Threshold: 2},
		NonCompliant:     types.AttentionCategoryConfig{Enabled: true, Threshold: 3},
		FailedPatches:    types.AttentionCategoryConfig{Enabled: true, Threshold: 1},
		OfflineInstances: types.AttentionCategoryConfig{Enabled: false, Threshold: 1},
	}
	data, _ := json.Marshal(saved)
	db.GetSettingFn = func(key string) string {
		if key == "attention_config" {
			return string(data)
		}
		return ""
	}

	cfg, err := app.GetAttentionConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.FailedExecutions.Enabled {
		t.Error("expected failed_executions disabled")
	}
	if cfg.FailedExecutions.LookbackDays != 14 {
		t.Errorf("expected 14 day lookback, got %d", cfg.FailedExecutions.LookbackDays)
	}
	if cfg.NonCompliant.Threshold != 3 {
		t.Errorf("expected threshold 3, got %d", cfg.NonCompliant.Threshold)
	}
}

// ─── SetAttentionConfig ──────────────────────────────────────────────────────

func TestSetAttentionConfig_Persists(t *testing.T) {
	app, db, _, _ := newTestApp()
	var savedKey, savedVal string
	db.SetSettingFn = func(key, value string) error {
		savedKey = key
		savedVal = value
		return nil
	}

	cfg := types.DefaultAttentionConfig()
	cfg.FailedExecutions.Enabled = false
	if err := app.SetAttentionConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if savedKey != "attention_config" {
		t.Errorf("expected key attention_config, got %q", savedKey)
	}
	var got types.AttentionConfig
	json.Unmarshal([]byte(savedVal), &got)
	if got.FailedExecutions.Enabled {
		t.Error("expected disabled in saved value")
	}
}

// ─── GetAttentionItems ───────────────────────────────────────────────────────

func TestGetAttentionItems_AllDisabled(t *testing.T) {
	app, db, _, _ := newTestApp()
	cfg := types.AttentionConfig{
		FailedExecutions: types.AttentionCategoryConfig{Enabled: false},
		NonCompliant:     types.AttentionCategoryConfig{Enabled: false},
		FailedPatches:    types.AttentionCategoryConfig{Enabled: false},
		OfflineInstances: types.AttentionCategoryConfig{Enabled: false},
	}
	data, _ := json.Marshal(cfg)
	db.GetSettingFn = func(key string) string {
		if key == "attention_config" {
			return string(data)
		}
		return ""
	}

	items, err := app.GetAttentionItems()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Errorf("expected 0 items when all disabled, got %d", len(items))
	}
}

func TestGetAttentionItems_NonCompliant(t *testing.T) {
	app, db, _, _ := newTestApp()
	db.GetAllPatchStatesFn = func() ([]types.PatchComplianceItem, error) {
		return []types.PatchComplianceItem{
			{InstanceID: "i-001", ComplianceStatus: "NON_COMPLIANT", MissingCount: 3, SeverityCounts: types.SeverityCounts{Critical: 1}},
			{InstanceID: "i-002", ComplianceStatus: "COMPLIANT"},
		}, nil
	}

	items, err := app.GetAttentionItems()
	if err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, item := range items {
		if item.Category == "compliance" {
			found = true
			if item.Severity != "critical" {
				t.Errorf("expected critical severity (has critical patches), got %q", item.Severity)
			}
			if item.NavTab != "compliance" {
				t.Errorf("expected compliance nav tab, got %q", item.NavTab)
			}
		}
	}
	if !found {
		t.Error("expected compliance attention item")
	}
}

func TestGetAttentionItems_FailedExecutions(t *testing.T) {
	app, db, _, _ := newTestApp()
	recent := time.Now().Add(-24 * time.Hour).Format(time.RFC3339)
	db.GetAllExecutionRecordsFn = func() ([]types.ExecutionRecord, error) {
		return []types.ExecutionRecord{
			{WindowExecutionID: "exec-001", WindowID: "mw-001", Status: "FAILED", StartTime: recent},
		}, nil
	}
	db.GetAllMaintenanceWindowsFn = func() ([]types.MaintenanceWindow, error) {
		return []types.MaintenanceWindow{
			{WindowID: "mw-001", Name: "Weekly Patch"},
		}, nil
	}

	items, err := app.GetAttentionItems()
	if err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, item := range items {
		if item.Category == "execution" {
			found = true
			if item.Severity != "critical" {
				t.Errorf("expected critical, got %q", item.Severity)
			}
		}
	}
	if !found {
		t.Error("expected failed execution attention item")
	}
}

func TestGetAttentionItems_FailedExecution_OutsideLookback(t *testing.T) {
	app, db, _, _ := newTestApp()
	old := time.Now().AddDate(0, 0, -30).Format(time.RFC3339)
	db.GetAllExecutionRecordsFn = func() ([]types.ExecutionRecord, error) {
		return []types.ExecutionRecord{
			{WindowExecutionID: "exec-old", WindowID: "mw-001", Status: "FAILED", StartTime: old},
		}, nil
	}

	items, err := app.GetAttentionItems()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.Category == "execution" {
			t.Error("should not show failed execution outside 7-day lookback")
		}
	}
}

func TestGetAttentionItems_OfflineInstances(t *testing.T) {
	app, db, _, _ := newTestApp()
	db.GetAllInstancesFn = func() ([]types.ManagedInstance, error) {
		return []types.ManagedInstance{
			{InstanceID: "i-001", PingStatus: "Offline"},
			{InstanceID: "i-002", PingStatus: "Online"},
			{InstanceID: "i-003", State: "stopped"},
		}, nil
	}

	items, err := app.GetAttentionItems()
	if err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, item := range items {
		if item.Category == "instance" {
			found = true
		}
	}
	if !found {
		t.Error("expected offline instance attention item")
	}
}

func TestGetAttentionItems_BelowThreshold(t *testing.T) {
	app, db, _, _ := newTestApp()
	cfg := types.DefaultAttentionConfig()
	cfg.NonCompliant.Threshold = 5 // need 5 non-compliant to trigger
	data, _ := json.Marshal(cfg)
	db.GetSettingFn = func(key string) string {
		if key == "attention_config" {
			return string(data)
		}
		return ""
	}
	db.GetAllPatchStatesFn = func() ([]types.PatchComplianceItem, error) {
		return []types.PatchComplianceItem{
			{InstanceID: "i-001", ComplianceStatus: "NON_COMPLIANT", MissingCount: 1},
		}, nil
	}

	items, err := app.GetAttentionItems()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.Category == "compliance" {
			t.Error("should not show compliance item when below threshold")
		}
	}
}

// ─── GetFleetSummary ──────────────────────────────────────────────────────────

func TestGetFleetSummary_PassThrough(t *testing.T) {
	app, db, _, _ := newTestApp()
	db.GetFleetSummaryFn = func() (types.FleetSummary, error) {
		return types.FleetSummary{TotalInstances: 42}, nil
	}

	summary, err := app.GetFleetSummary()
	if err != nil {
		t.Fatal(err)
	}
	if summary.TotalInstances != 42 {
		t.Errorf("expected 42, got %d", summary.TotalInstances)
	}
}

// Note: gateway-blocked method tests are skipped because emitApiCall()
// calls runtime.EventsEmit which requires a real Wails context.
// Gateway blocking is validated through gateway_test.go instead.

// ─── Sync Interval ───────────────────────────────────────────────────────────

func TestGetSyncInterval_Default(t *testing.T) {
	app, _, _, _ := newTestApp()
	interval, err := app.GetSyncInterval()
	if err != nil {
		t.Fatal(err)
	}
	if interval != 300 {
		t.Errorf("expected default 300, got %d", interval)
	}
}

