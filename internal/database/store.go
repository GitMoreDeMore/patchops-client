// Package database — Store defines the interface satisfied by *DB.
// Consumers accept Store so tests can substitute mock implementations.
package database

import "patchops/internal/types"

// Store is the interface for all database operations.
// The concrete *DB type satisfies this interface with zero changes.
type Store interface {
	Close() error

	// Settings
	GetSetting(key string) string
	GetSettingOr(key, fallback string) string
	GetSettingInt(key string, fallback int) int
	SetSetting(key, value string) error
	SetSettingInt(key string, value int) error

	// Instances
	UpsertInstance(inst *types.ManagedInstance) error
	UpdateInstanceName(instanceID, name, ip string) error
	UpdateInstanceEC2(instanceID, name, ip, state, launchTime, instanceType string) error
	UpsertInstanceFromEC2(instanceID, name, ip, state, launchTime, instanceType, platform string) error
	GetAllInstances() ([]types.ManagedInstance, error)
	GetInstance(instanceID string) (*types.ManagedInstance, error)
	GetInstanceNameMap(ids []string) (map[string]string, error)

	// Patch States
	UpsertPatchState(item *types.PatchComplianceItem) error
	GetAllPatchStates() ([]types.PatchComplianceItem, error)

	// Patches
	ReplaceInstancePatches(instanceID string, patches []types.PatchDetail) error
	GetInstancePatches(instanceID string) ([]types.PatchDetail, error)

	// Instance Detail
	GetInstanceDetail(instanceID string) (types.InstanceDetail, error)

	// Maintenance Windows
	UpsertMaintenanceWindow(mw *types.MaintenanceWindow) error
	GetAllMaintenanceWindows() ([]types.MaintenanceWindow, error)

	// Window Tasks
	UpsertWindowTask(t *types.WindowTask) error
	GetWindowTasks(windowID string) ([]types.WindowTask, error)
	GetWindowOperationMap() (map[string]string, error)

	// Window Targets
	UpsertWindowTarget(t *types.WindowTarget) error
	GetWindowTargets(windowID string) ([]types.WindowTarget, error)
	ResolveTargetInstances(windowID, targetID string) ([]types.ManagedInstance, error)

	// Executions
	UpsertExecution(ex *types.ExecutionRecord) error
	GetExecution(executionID string) (*types.ExecutionRecord, error)
	GetWindowExecutions(windowID string) ([]types.ExecutionRecord, error)
	GetAllExecutionRecords() ([]types.ExecutionRecord, error)
	GetRecentExecutions(limit int) ([]types.ExecutionRecord, error)

	// Execution Tasks
	HasCompletedExecutionTasks(executionID string) bool
	HasExecutionTasks(executionID string) bool
	UpsertExecutionTask(t *types.ExecutionTask) error
	GetExecutionTasks(executionID string) ([]types.ExecutionTask, error)

	// Task Invocations
	UpsertTaskInvocation(inv *types.TaskInvocation, executionID string) error
	GetTaskInvocations(executionID string) ([]types.TaskInvocation, error)
	GetLastInvocationStatusMap() (map[string][2]string, error)
	GetTaskInvocationsByTask(taskExecutionID string) ([]types.TaskInvocation, error)
	GetTaskInvocationByCommand(commandID, instanceID string) (*types.TaskInvocation, error)

	// Compliance Delta
	GetComplianceDelta(executionID string) (*types.ComplianceDelta, error)

	// Patch History
	GetInstancePatchHistory(instanceID string) ([]types.PatchHistoryRecord, error)

	// Baselines
	UpsertBaseline(bl *types.PatchBaseline) error
	GetBaselineSummary(baselineID string) (*types.PatchBaseline, error)
	GetAllBaselines() ([]types.PatchBaseline, error)

	// SSM Documents
	UpsertSSMDocument(doc types.SSMDocumentDetail) error
	UpsertMWReferencedDocument(doc types.SSMDocumentDetail) error
	GetAllSSMDocuments() ([]types.SSMDocument, error)
	GetSSMDocument(name string) (*types.SSMDocumentDetail, error)
	GetDistinctTaskDocumentNames() ([]string, error)
	SSMDocumentExists(name string) bool

	// Inventory
	UpsertInventoryApplication(app *types.InventoryApplication) error
	GetInstanceApplications(instanceID string) ([]types.InventoryApplication, error)
	GetInstanceApplicationByName(instanceID, name string) (*types.InventoryApplication, error)
	ClearInstanceInventory(instanceID string) error

	// Resource Groups
	UpsertResourceGroup(name, description, query string) error
	SetResourceGroupMembers(groupName string, instanceIDs []string) error
	GetAllResourceGroups() ([]types.ResourceGroupDetail, error)
	GetResourceGroupMembers(groupName string) ([]types.ManagedInstance, error)

	// Calendar
	GetCalendarEntries(year, month int) ([]types.CalendarEntry, error)

	// Fleet Summary
	GetFleetSummary() (types.FleetSummary, error)
	GetActiveWindowName() *[2]string

	// Maintenance
	ClearAllData()

	// Audit
	EnsureAuditTable()
	InsertAuditEntry(timestamp, service, action string, allowed bool, context string)
	GetAuditLog(limit int) ([]AuditEntry, error)
}

// Compile-time check: *DB satisfies Store.
var _ Store = (*DB)(nil)
