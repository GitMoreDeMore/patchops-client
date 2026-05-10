package testutil

import (
	"patchops/internal/gateway"
)

// MockGateway is a test double for gateway.Checker.
type MockGateway struct {
	CheckFn                func(service, action string) error
	CheckAndReportFn       func(service, action string) bool
	LogAuditFn             func(service, action string, allowed bool, ctx string)
	GetConfigFn            func() gateway.AllowedActions
	ReloadFn               func() error
	ToggleFn               func(service, action string, enabled bool) error
	GetAuditLogFn          func(limit int) ([]gateway.AuditEntry, error)
	AddSessionOverrideFn   func(service, action string)
	RemoveSessionOverrideFn func(service, action string)
}

// Compile-time check.
var _ gateway.Checker = (*MockGateway)(nil)

func (m *MockGateway) Check(service, action string) error {
	if m.CheckFn != nil { return m.CheckFn(service, action) }
	return nil // default: allow everything
}
func (m *MockGateway) CheckAndReport(service, action string) bool {
	if m.CheckAndReportFn != nil { return m.CheckAndReportFn(service, action) }
	return true // default: allow everything
}
func (m *MockGateway) LogAudit(service, action string, allowed bool, ctx string) {
	if m.LogAuditFn != nil { m.LogAuditFn(service, action, allowed, ctx) }
}
func (m *MockGateway) GetConfig() gateway.AllowedActions {
	if m.GetConfigFn != nil { return m.GetConfigFn() }
	return gateway.AllowedActions{Version: 2, Categories: map[string]gateway.Category{}}
}
func (m *MockGateway) Reload() error {
	if m.ReloadFn != nil { return m.ReloadFn() }
	return nil
}
func (m *MockGateway) Toggle(service, action string, enabled bool) error {
	if m.ToggleFn != nil { return m.ToggleFn(service, action, enabled) }
	return nil
}
func (m *MockGateway) GetAuditLog(limit int) ([]gateway.AuditEntry, error) {
	if m.GetAuditLogFn != nil { return m.GetAuditLogFn(limit) }
	return []gateway.AuditEntry{}, nil
}
func (m *MockGateway) AddSessionOverride(service, action string) {
	if m.AddSessionOverrideFn != nil { m.AddSessionOverrideFn(service, action) }
}
func (m *MockGateway) RemoveSessionOverride(service, action string) {
	if m.RemoveSessionOverrideFn != nil { m.RemoveSessionOverrideFn(service, action) }
}
