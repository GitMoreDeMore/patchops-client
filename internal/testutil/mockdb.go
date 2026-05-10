// Package testutil provides mock implementations for testing.
package testutil

import (
	"patchops/internal/database"
	"patchops/internal/types"
)

// MockStore is a test double for database.Store.
// Set the function fields you need per-test; unset methods return safe zero values.
type MockStore struct {
	CloseFn                      func() error
	GetSettingFn                 func(key string) string
	GetSettingOrFn               func(key, fallback string) string
	GetSettingIntFn              func(key string, fallback int) int
	SetSettingFn                 func(key, value string) error
	SetSettingIntFn              func(key string, value int) error
	UpsertInstanceFn             func(inst *types.ManagedInstance) error
	UpdateInstanceNameFn         func(instanceID, name, ip string) error
	UpdateInstanceEC2Fn          func(instanceID, name, ip, state, launchTime, instanceType string) error
	UpsertInstanceFromEC2Fn      func(instanceID, name, ip, state, launchTime, instanceType, platform string) error
	GetAllInstancesFn            func() ([]types.ManagedInstance, error)
	GetInstanceFn                func(instanceID string) (*types.ManagedInstance, error)
	GetInstanceNameMapFn         func(ids []string) (map[string]string, error)
	UpsertPatchStateFn           func(item *types.PatchComplianceItem) error
	GetAllPatchStatesFn          func() ([]types.PatchComplianceItem, error)
	ReplaceInstancePatchesFn     func(instanceID string, patches []types.PatchDetail) error
	GetInstancePatchesFn         func(instanceID string) ([]types.PatchDetail, error)
	GetInstanceDetailFn          func(instanceID string) (types.InstanceDetail, error)
	UpsertMaintenanceWindowFn    func(mw *types.MaintenanceWindow) error
	GetAllMaintenanceWindowsFn   func() ([]types.MaintenanceWindow, error)
	UpsertWindowTaskFn           func(t *types.WindowTask) error
	GetWindowTasksFn             func(windowID string) ([]types.WindowTask, error)
	GetWindowOperationMapFn      func() (map[string]string, error)
	UpsertWindowTargetFn         func(t *types.WindowTarget) error
	GetWindowTargetsFn           func(windowID string) ([]types.WindowTarget, error)
	ResolveTargetInstancesFn     func(windowID, targetID string) ([]types.ManagedInstance, error)
	UpsertExecutionFn            func(ex *types.ExecutionRecord) error
	GetExecutionFn               func(executionID string) (*types.ExecutionRecord, error)
	GetWindowExecutionsFn        func(windowID string) ([]types.ExecutionRecord, error)
	GetAllExecutionRecordsFn     func() ([]types.ExecutionRecord, error)
	GetRecentExecutionsFn        func(limit int) ([]types.ExecutionRecord, error)
	HasCompletedExecutionTasksFn func(executionID string) bool
	HasExecutionTasksFn          func(executionID string) bool
	UpsertExecutionTaskFn        func(t *types.ExecutionTask) error
	GetExecutionTasksFn          func(executionID string) ([]types.ExecutionTask, error)
	UpsertTaskInvocationFn       func(inv *types.TaskInvocation, executionID string) error
	GetTaskInvocationsFn         func(executionID string) ([]types.TaskInvocation, error)
	GetLastInvocationStatusMapFn func() (map[string][2]string, error)
	GetTaskInvocationsByTaskFn   func(taskExecutionID string) ([]types.TaskInvocation, error)
	GetTaskInvocationByCommandFn func(commandID, instanceID string) (*types.TaskInvocation, error)
	GetComplianceDeltaFn         func(executionID string) (*types.ComplianceDelta, error)
	GetInstancePatchHistoryFn    func(instanceID string) ([]types.PatchHistoryRecord, error)
	UpsertBaselineFn             func(bl *types.PatchBaseline) error
	GetBaselineSummaryFn         func(baselineID string) (*types.PatchBaseline, error)
	GetAllBaselinesFn            func() ([]types.PatchBaseline, error)
	UpsertSSMDocumentFn          func(doc types.SSMDocumentDetail) error
	UpsertMWReferencedDocumentFn func(doc types.SSMDocumentDetail) error
	GetAllSSMDocumentsFn         func() ([]types.SSMDocument, error)
	GetSSMDocumentFn             func(name string) (*types.SSMDocumentDetail, error)
	GetDistinctTaskDocumentNamesFn func() ([]string, error)
	SSMDocumentExistsFn          func(name string) bool
	UpsertInventoryApplicationFn func(app *types.InventoryApplication) error
	GetInstanceApplicationsFn    func(instanceID string) ([]types.InventoryApplication, error)
	GetInstanceApplicationByNameFn func(instanceID, name string) (*types.InventoryApplication, error)
	ClearInstanceInventoryFn     func(instanceID string) error
	UpsertResourceGroupFn        func(name, description, query string) error
	SetResourceGroupMembersFn    func(groupName string, instanceIDs []string) error
	GetAllResourceGroupsFn       func() ([]types.ResourceGroupDetail, error)
	GetResourceGroupMembersFn    func(groupName string) ([]types.ManagedInstance, error)
	GetCalendarEntriesFn         func(year, month int) ([]types.CalendarEntry, error)
	GetFleetSummaryFn            func() (types.FleetSummary, error)
	GetActiveWindowNameFn        func() *[2]string
	ClearAllDataFn               func()
	EnsureAuditTableFn           func()
	InsertAuditEntryFn           func(timestamp, service, action string, allowed bool, context string)
	GetAuditLogFn                func(limit int) ([]database.AuditEntry, error)
}

// Compile-time check.
var _ database.Store = (*MockStore)(nil)

func (m *MockStore) Close() error {
	if m.CloseFn != nil { return m.CloseFn() }
	return nil
}
func (m *MockStore) GetSetting(key string) string {
	if m.GetSettingFn != nil { return m.GetSettingFn(key) }
	return ""
}
func (m *MockStore) GetSettingOr(key, fallback string) string {
	if m.GetSettingOrFn != nil { return m.GetSettingOrFn(key, fallback) }
	return fallback
}
func (m *MockStore) GetSettingInt(key string, fallback int) int {
	if m.GetSettingIntFn != nil { return m.GetSettingIntFn(key, fallback) }
	return fallback
}
func (m *MockStore) SetSetting(key, value string) error {
	if m.SetSettingFn != nil { return m.SetSettingFn(key, value) }
	return nil
}
func (m *MockStore) SetSettingInt(key string, value int) error {
	if m.SetSettingIntFn != nil { return m.SetSettingIntFn(key, value) }
	return nil
}
func (m *MockStore) UpsertInstance(inst *types.ManagedInstance) error {
	if m.UpsertInstanceFn != nil { return m.UpsertInstanceFn(inst) }
	return nil
}
func (m *MockStore) UpdateInstanceName(instanceID, name, ip string) error {
	if m.UpdateInstanceNameFn != nil { return m.UpdateInstanceNameFn(instanceID, name, ip) }
	return nil
}
func (m *MockStore) UpdateInstanceEC2(instanceID, name, ip, state, launchTime, instanceType string) error {
	if m.UpdateInstanceEC2Fn != nil { return m.UpdateInstanceEC2Fn(instanceID, name, ip, state, launchTime, instanceType) }
	return nil
}
func (m *MockStore) UpsertInstanceFromEC2(instanceID, name, ip, state, launchTime, instanceType, platform string) error {
	if m.UpsertInstanceFromEC2Fn != nil { return m.UpsertInstanceFromEC2Fn(instanceID, name, ip, state, launchTime, instanceType, platform) }
	return nil
}
func (m *MockStore) GetAllInstances() ([]types.ManagedInstance, error) {
	if m.GetAllInstancesFn != nil { return m.GetAllInstancesFn() }
	return []types.ManagedInstance{}, nil
}
func (m *MockStore) GetInstance(instanceID string) (*types.ManagedInstance, error) {
	if m.GetInstanceFn != nil { return m.GetInstanceFn(instanceID) }
	return nil, nil
}
func (m *MockStore) GetInstanceNameMap(ids []string) (map[string]string, error) {
	if m.GetInstanceNameMapFn != nil { return m.GetInstanceNameMapFn(ids) }
	return map[string]string{}, nil
}
func (m *MockStore) UpsertPatchState(item *types.PatchComplianceItem) error {
	if m.UpsertPatchStateFn != nil { return m.UpsertPatchStateFn(item) }
	return nil
}
func (m *MockStore) GetAllPatchStates() ([]types.PatchComplianceItem, error) {
	if m.GetAllPatchStatesFn != nil { return m.GetAllPatchStatesFn() }
	return []types.PatchComplianceItem{}, nil
}
func (m *MockStore) ReplaceInstancePatches(instanceID string, patches []types.PatchDetail) error {
	if m.ReplaceInstancePatchesFn != nil { return m.ReplaceInstancePatchesFn(instanceID, patches) }
	return nil
}
func (m *MockStore) GetInstancePatches(instanceID string) ([]types.PatchDetail, error) {
	if m.GetInstancePatchesFn != nil { return m.GetInstancePatchesFn(instanceID) }
	return []types.PatchDetail{}, nil
}
func (m *MockStore) GetInstanceDetail(instanceID string) (types.InstanceDetail, error) {
	if m.GetInstanceDetailFn != nil { return m.GetInstanceDetailFn(instanceID) }
	return types.InstanceDetail{}, nil
}
func (m *MockStore) UpsertMaintenanceWindow(mw *types.MaintenanceWindow) error {
	if m.UpsertMaintenanceWindowFn != nil { return m.UpsertMaintenanceWindowFn(mw) }
	return nil
}
func (m *MockStore) GetAllMaintenanceWindows() ([]types.MaintenanceWindow, error) {
	if m.GetAllMaintenanceWindowsFn != nil { return m.GetAllMaintenanceWindowsFn() }
	return []types.MaintenanceWindow{}, nil
}
func (m *MockStore) UpsertWindowTask(t *types.WindowTask) error {
	if m.UpsertWindowTaskFn != nil { return m.UpsertWindowTaskFn(t) }
	return nil
}
func (m *MockStore) GetWindowTasks(windowID string) ([]types.WindowTask, error) {
	if m.GetWindowTasksFn != nil { return m.GetWindowTasksFn(windowID) }
	return []types.WindowTask{}, nil
}
func (m *MockStore) GetWindowOperationMap() (map[string]string, error) {
	if m.GetWindowOperationMapFn != nil { return m.GetWindowOperationMapFn() }
	return map[string]string{}, nil
}
func (m *MockStore) UpsertWindowTarget(t *types.WindowTarget) error {
	if m.UpsertWindowTargetFn != nil { return m.UpsertWindowTargetFn(t) }
	return nil
}
func (m *MockStore) GetWindowTargets(windowID string) ([]types.WindowTarget, error) {
	if m.GetWindowTargetsFn != nil { return m.GetWindowTargetsFn(windowID) }
	return []types.WindowTarget{}, nil
}
func (m *MockStore) ResolveTargetInstances(windowID, targetID string) ([]types.ManagedInstance, error) {
	if m.ResolveTargetInstancesFn != nil { return m.ResolveTargetInstancesFn(windowID, targetID) }
	return []types.ManagedInstance{}, nil
}
func (m *MockStore) UpsertExecution(ex *types.ExecutionRecord) error {
	if m.UpsertExecutionFn != nil { return m.UpsertExecutionFn(ex) }
	return nil
}
func (m *MockStore) GetExecution(executionID string) (*types.ExecutionRecord, error) {
	if m.GetExecutionFn != nil { return m.GetExecutionFn(executionID) }
	return nil, nil
}
func (m *MockStore) GetWindowExecutions(windowID string) ([]types.ExecutionRecord, error) {
	if m.GetWindowExecutionsFn != nil { return m.GetWindowExecutionsFn(windowID) }
	return []types.ExecutionRecord{}, nil
}
func (m *MockStore) GetAllExecutionRecords() ([]types.ExecutionRecord, error) {
	if m.GetAllExecutionRecordsFn != nil { return m.GetAllExecutionRecordsFn() }
	return []types.ExecutionRecord{}, nil
}
func (m *MockStore) GetRecentExecutions(limit int) ([]types.ExecutionRecord, error) {
	if m.GetRecentExecutionsFn != nil { return m.GetRecentExecutionsFn(limit) }
	return []types.ExecutionRecord{}, nil
}
func (m *MockStore) HasCompletedExecutionTasks(executionID string) bool {
	if m.HasCompletedExecutionTasksFn != nil { return m.HasCompletedExecutionTasksFn(executionID) }
	return false
}
func (m *MockStore) HasExecutionTasks(executionID string) bool {
	if m.HasExecutionTasksFn != nil { return m.HasExecutionTasksFn(executionID) }
	return false
}
func (m *MockStore) UpsertExecutionTask(t *types.ExecutionTask) error {
	if m.UpsertExecutionTaskFn != nil { return m.UpsertExecutionTaskFn(t) }
	return nil
}
func (m *MockStore) GetExecutionTasks(executionID string) ([]types.ExecutionTask, error) {
	if m.GetExecutionTasksFn != nil { return m.GetExecutionTasksFn(executionID) }
	return []types.ExecutionTask{}, nil
}
func (m *MockStore) UpsertTaskInvocation(inv *types.TaskInvocation, executionID string) error {
	if m.UpsertTaskInvocationFn != nil { return m.UpsertTaskInvocationFn(inv, executionID) }
	return nil
}
func (m *MockStore) GetTaskInvocations(executionID string) ([]types.TaskInvocation, error) {
	if m.GetTaskInvocationsFn != nil { return m.GetTaskInvocationsFn(executionID) }
	return []types.TaskInvocation{}, nil
}
func (m *MockStore) GetLastInvocationStatusMap() (map[string][2]string, error) {
	if m.GetLastInvocationStatusMapFn != nil { return m.GetLastInvocationStatusMapFn() }
	return map[string][2]string{}, nil
}
func (m *MockStore) GetTaskInvocationsByTask(taskExecutionID string) ([]types.TaskInvocation, error) {
	if m.GetTaskInvocationsByTaskFn != nil { return m.GetTaskInvocationsByTaskFn(taskExecutionID) }
	return []types.TaskInvocation{}, nil
}
func (m *MockStore) GetTaskInvocationByCommand(commandID, instanceID string) (*types.TaskInvocation, error) {
	if m.GetTaskInvocationByCommandFn != nil { return m.GetTaskInvocationByCommandFn(commandID, instanceID) }
	return nil, nil
}
func (m *MockStore) GetComplianceDelta(executionID string) (*types.ComplianceDelta, error) {
	if m.GetComplianceDeltaFn != nil { return m.GetComplianceDeltaFn(executionID) }
	return nil, nil
}
func (m *MockStore) GetInstancePatchHistory(instanceID string) ([]types.PatchHistoryRecord, error) {
	if m.GetInstancePatchHistoryFn != nil { return m.GetInstancePatchHistoryFn(instanceID) }
	return []types.PatchHistoryRecord{}, nil
}
func (m *MockStore) UpsertBaseline(bl *types.PatchBaseline) error {
	if m.UpsertBaselineFn != nil { return m.UpsertBaselineFn(bl) }
	return nil
}
func (m *MockStore) GetBaselineSummary(baselineID string) (*types.PatchBaseline, error) {
	if m.GetBaselineSummaryFn != nil { return m.GetBaselineSummaryFn(baselineID) }
	return nil, nil
}
func (m *MockStore) GetAllBaselines() ([]types.PatchBaseline, error) {
	if m.GetAllBaselinesFn != nil { return m.GetAllBaselinesFn() }
	return []types.PatchBaseline{}, nil
}
func (m *MockStore) UpsertSSMDocument(doc types.SSMDocumentDetail) error {
	if m.UpsertSSMDocumentFn != nil { return m.UpsertSSMDocumentFn(doc) }
	return nil
}
func (m *MockStore) UpsertMWReferencedDocument(doc types.SSMDocumentDetail) error {
	if m.UpsertMWReferencedDocumentFn != nil { return m.UpsertMWReferencedDocumentFn(doc) }
	return nil
}
func (m *MockStore) GetAllSSMDocuments() ([]types.SSMDocument, error) {
	if m.GetAllSSMDocumentsFn != nil { return m.GetAllSSMDocumentsFn() }
	return []types.SSMDocument{}, nil
}
func (m *MockStore) GetSSMDocument(name string) (*types.SSMDocumentDetail, error) {
	if m.GetSSMDocumentFn != nil { return m.GetSSMDocumentFn(name) }
	return nil, nil
}
func (m *MockStore) GetDistinctTaskDocumentNames() ([]string, error) {
	if m.GetDistinctTaskDocumentNamesFn != nil { return m.GetDistinctTaskDocumentNamesFn() }
	return []string{}, nil
}
func (m *MockStore) SSMDocumentExists(name string) bool {
	if m.SSMDocumentExistsFn != nil { return m.SSMDocumentExistsFn(name) }
	return false
}
func (m *MockStore) UpsertInventoryApplication(app *types.InventoryApplication) error {
	if m.UpsertInventoryApplicationFn != nil { return m.UpsertInventoryApplicationFn(app) }
	return nil
}
func (m *MockStore) GetInstanceApplications(instanceID string) ([]types.InventoryApplication, error) {
	if m.GetInstanceApplicationsFn != nil { return m.GetInstanceApplicationsFn(instanceID) }
	return []types.InventoryApplication{}, nil
}
func (m *MockStore) GetInstanceApplicationByName(instanceID, name string) (*types.InventoryApplication, error) {
	if m.GetInstanceApplicationByNameFn != nil { return m.GetInstanceApplicationByNameFn(instanceID, name) }
	return nil, nil
}
func (m *MockStore) ClearInstanceInventory(instanceID string) error {
	if m.ClearInstanceInventoryFn != nil { return m.ClearInstanceInventoryFn(instanceID) }
	return nil
}
func (m *MockStore) UpsertResourceGroup(name, description, query string) error {
	if m.UpsertResourceGroupFn != nil { return m.UpsertResourceGroupFn(name, description, query) }
	return nil
}
func (m *MockStore) SetResourceGroupMembers(groupName string, instanceIDs []string) error {
	if m.SetResourceGroupMembersFn != nil { return m.SetResourceGroupMembersFn(groupName, instanceIDs) }
	return nil
}
func (m *MockStore) GetAllResourceGroups() ([]types.ResourceGroupDetail, error) {
	if m.GetAllResourceGroupsFn != nil { return m.GetAllResourceGroupsFn() }
	return []types.ResourceGroupDetail{}, nil
}
func (m *MockStore) GetResourceGroupMembers(groupName string) ([]types.ManagedInstance, error) {
	if m.GetResourceGroupMembersFn != nil { return m.GetResourceGroupMembersFn(groupName) }
	return []types.ManagedInstance{}, nil
}
func (m *MockStore) GetCalendarEntries(year, month int) ([]types.CalendarEntry, error) {
	if m.GetCalendarEntriesFn != nil { return m.GetCalendarEntriesFn(year, month) }
	return []types.CalendarEntry{}, nil
}
func (m *MockStore) GetFleetSummary() (types.FleetSummary, error) {
	if m.GetFleetSummaryFn != nil { return m.GetFleetSummaryFn() }
	return types.FleetSummary{}, nil
}
func (m *MockStore) GetActiveWindowName() *[2]string {
	if m.GetActiveWindowNameFn != nil { return m.GetActiveWindowNameFn() }
	return nil
}
func (m *MockStore) ClearAllData() {
	if m.ClearAllDataFn != nil { m.ClearAllDataFn() }
}
func (m *MockStore) EnsureAuditTable() {
	if m.EnsureAuditTableFn != nil { m.EnsureAuditTableFn() }
}
func (m *MockStore) InsertAuditEntry(timestamp, service, action string, allowed bool, context string) {
	if m.InsertAuditEntryFn != nil { m.InsertAuditEntryFn(timestamp, service, action, allowed, context) }
}
func (m *MockStore) GetAuditLog(limit int) ([]database.AuditEntry, error) {
	if m.GetAuditLogFn != nil { return m.GetAuditLogFn(limit) }
	return []database.AuditEntry{}, nil
}
