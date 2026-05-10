package types

// AwsSettings holds the current AWS configuration.
type AwsSettings struct {
	Profile string `json:"profile"`
	Region  string `json:"region"`
}

// ConnectionInfo is returned after a successful STS GetCallerIdentity call.
type ConnectionInfo struct {
	AccountID string `json:"account_id"`
	Arn       string `json:"arn"`
	UserID    string `json:"user_id"`
}

// FleetSummary aggregates fleet-wide patch compliance data.
type FleetSummary struct {
	TotalInstances       int                  `json:"total_instances"`
	CompliantCount       int                  `json:"compliant_count"`
	NonCompliantCount    int                  `json:"non_compliant_count"`
	UnmanagedCount       int                  `json:"unmanaged_count"`
	MissingPatchCount    int                  `json:"missing_patch_count"`
	ActiveWindows        int                  `json:"active_windows"`
	RecentExecutions     []ExecutionRecord    `json:"recent_executions"`
	NonCompliantInstances []PatchComplianceItem `json:"non_compliant_instances"`
}

// PatchComplianceItem represents patch state for a single instance.
type PatchComplianceItem struct {
	InstanceID       string         `json:"instance_id"`
	InstanceName     string         `json:"instance_name"`
	Platform         string         `json:"platform"`
	OperatingSystem  string         `json:"operating_system"`
	InstanceType     string         `json:"instance_type"`
	State            string         `json:"state"`
	IPAddress        string         `json:"ip_address"`
	AgentVersion     string         `json:"agent_version"`
	BaselineID       string         `json:"baseline_id"`
	BaselineName     string         `json:"baseline_name"`
	ComplianceStatus string         `json:"compliance_status"`
	SeverityCounts   SeverityCounts `json:"severity_counts"`
	InstalledCount   int            `json:"installed_count"`
	MissingCount     int            `json:"missing_count"`
	FailedCount      int            `json:"failed_count"`
	LastScanTime     *string        `json:"last_scan_time"`
	LastPatchStatus  string         `json:"last_patch_status"`
	LastPatchTime    *string        `json:"last_patch_time"`
}

// SeverityCounts breaks down non-compliant patches by severity.
type SeverityCounts struct {
	Critical      int `json:"critical"`
	Important     int `json:"important"`
	High          int `json:"high"`
	Moderate      int `json:"moderate"`
	Medium        int `json:"medium"`
	Low           int `json:"low"`
	Informational int `json:"informational"`
	Unspecified   int `json:"unspecified"`
}

// ExecutionRecord represents a maintenance window execution.
type ExecutionRecord struct {
	WindowExecutionID string  `json:"window_execution_id"`
	WindowID          string  `json:"window_id"`
	Status            string  `json:"status"`
	StartTime         string  `json:"start_time"`
	EndTime           *string `json:"end_time"`
}

// ManagedInstance represents an SSM-managed instance.
type ManagedInstance struct {
	InstanceID      string `json:"instance_id" db:"instance_id"`
	Name            string `json:"name" db:"name"`
	Platform        string `json:"platform" db:"platform"`
	PlatformName    string `json:"platform_name" db:"platform_name"`
	PlatformVersion string `json:"platform_version" db:"platform_version"`
	IPAddress       string `json:"ip_address" db:"ip_address"`
	State           string `json:"state" db:"state"`
	InstanceType    string `json:"instance_type" db:"instance_type"`
	PingStatus      string `json:"ping_status" db:"ping_status"`
	AgentVersion    string `json:"agent_version" db:"agent_version"`
	LastPing        string `json:"last_ping" db:"last_ping"`
}

// InstanceDetail includes full instance info with patch details.
type InstanceDetail struct {
	InstanceID       string        `json:"instance_id"`
	Name             string        `json:"name"`
	Platform         string        `json:"platform"`
	OperatingSystem  string        `json:"operating_system"`
	PlatformVersion  string        `json:"platform_version"`
	State            string        `json:"state"`
	InstanceType     string        `json:"instance_type"`
	IPAddress        string        `json:"ip_address"`
	LaunchTime       string        `json:"launch_time"`
	AgentVersion     string        `json:"agent_version"`
	BaselineID       string        `json:"baseline_id"`
	BaselineName     string        `json:"baseline_name"`
	ComplianceStatus string        `json:"compliance_status"`
	InstalledCount   int           `json:"installed_count"`
	MissingCount     int           `json:"missing_count"`
	FailedCount      int           `json:"failed_count"`
	Patches          []PatchDetail `json:"patches"`
}

// PatchDetail represents a single patch on an instance.
type PatchDetail struct {
	Title          string  `json:"title"`
	KbID           string  `json:"kb_id"`
	Classification string  `json:"classification"`
	Severity       string  `json:"severity"`
	Status         string  `json:"status"`
	CVEIds         string  `json:"cve_ids"`
	InstalledTime  *string `json:"installed_time"`
}

// PatchBaseline is the summary view of a baseline.
type PatchBaseline struct {
	BaselineID      string `json:"baseline_id"`
	Name            string `json:"name"`
	OperatingSystem string `json:"operating_system"`
	Description     string `json:"description"`
	IsDefault       bool   `json:"is_default"`
}

// PatchFilterEntry represents a key-values filter in a baseline rule.
type PatchFilterEntry struct {
	Key    string   `json:"key"`
	Values []string `json:"values"`
}

// ApprovalRule defines auto-approval criteria for patches.
type ApprovalRule struct {
	ApproveAfterDays  *int               `json:"approve_after_days"`
	ApproveUntilDate  *string            `json:"approve_until_date"`
	ComplianceLevel   string             `json:"compliance_level"`
	EnableNonSecurity bool               `json:"enable_non_security"`
	Filters           []PatchFilterEntry `json:"filters"`
}

// PatchBaselineDetail is the full baseline with rules, filters, and patches.
type PatchBaselineDetail struct {
	BaselineID                   string             `json:"baseline_id"`
	Name                         string             `json:"name"`
	OperatingSystem              string             `json:"operating_system"`
	Description                  string             `json:"description"`
	IsDefault                    bool               `json:"is_default"`
	GlobalFilters                []PatchFilterEntry `json:"global_filters"`
	ApprovalRules                []ApprovalRule     `json:"approval_rules"`
	ApprovedPatches              []string           `json:"approved_patches"`
	ApprovedPatchesComplianceLevel string           `json:"approved_patches_compliance_level"`
	RejectedPatches              []string           `json:"rejected_patches"`
	RejectedPatchesAction        string             `json:"rejected_patches_action"`
	PatchGroups                  []string           `json:"patch_groups"`
	CreatedDate                  string             `json:"created_date"`
	ModifiedDate                 string             `json:"modified_date"`
}

// SSMDocument is the summary view of an SSM document.
type SSMDocument struct {
	DocumentName    string `json:"document_name"`
	DocumentType    string `json:"document_type"`
	DocumentFormat  string `json:"document_format"`
	DocumentVersion string `json:"document_version"`
	SchemaVersion   string `json:"schema_version"`
	Owner           string `json:"owner"`
	Status          string `json:"status"`
	Description     string `json:"description"`
	PlatformTypes   string `json:"platform_types"`
	TargetType      string `json:"target_type"`
	CreatedDate     string `json:"created_date"`
	Source          string `json:"source"`
}

// SSMDocumentDetail includes the full document content.
type SSMDocumentDetail struct {
	SSMDocument
	Content string `json:"content"`
}

// ResourceGroupDetail represents a resource group with its members.
type ResourceGroupDetail struct {
	Name          string            `json:"name"`
	Description   string            `json:"description"`
	Query         string            `json:"query"`
	InstanceCount int               `json:"instance_count"`
	Instances     []ManagedInstance `json:"instances"`
}

// MaintenanceWindow represents an SSM maintenance window.
type MaintenanceWindow struct {
	WindowID          string  `json:"window_id"`
	Name              string  `json:"name"`
	Schedule          string  `json:"schedule"`
	DurationHours     int     `json:"duration_hours"`
	CutoffHours       int     `json:"cutoff_hours"`
	Enabled           bool    `json:"enabled"`
	NextExecutionTime *string `json:"next_execution_time"`
	PatchOperation    string  `json:"patch_operation"`
}

// WindowTask represents a task registered to a maintenance window.
type WindowTask struct {
	WindowTaskID   string `json:"window_task_id" db:"window_task_id"`
	WindowID       string `json:"window_id" db:"window_id"`
	Name           string `json:"name" db:"name"`
	TaskArn        string `json:"task_arn" db:"task_arn"`
	TaskType       string `json:"task_type" db:"task_type"`
	Operation      string `json:"operation" db:"operation"`
	Priority       int    `json:"priority" db:"priority"`
	MaxConcurrency string `json:"max_concurrency" db:"max_concurrency"`
	MaxErrors      string `json:"max_errors" db:"max_errors"`
}

// WindowTarget represents a target registration for a maintenance window.
type WindowTarget struct {
	WindowTargetID string        `json:"window_target_id"`
	WindowID       string        `json:"window_id"`
	ResourceType   string        `json:"resource_type"`
	Targets        []TargetEntry `json:"targets"`
}

// TargetEntry is a key-values pair within a window target.
type TargetEntry struct {
	Key    string   `json:"key"`
	Values []string `json:"values"`
}

// ExecutionTask represents a task within a maintenance window execution.
// This is the middle layer: Execution -> ExecutionTask -> TaskInvocation.
type ExecutionTask struct {
	TaskExecutionID string  `json:"task_execution_id"`
	ExecutionID     string  `json:"execution_id"`
	TaskArn         string  `json:"task_arn"`
	TaskType        string  `json:"task_type"`
	Status          string  `json:"status"`
	StartTime       string  `json:"start_time"`
	EndTime         *string `json:"end_time"`
	Priority        int     `json:"priority"`
	CommandID       string  `json:"command_id"`
}

// ExecutionTaskDetail is an ExecutionTask enriched with label and per-instance invocations.
type ExecutionTaskDetail struct {
	ExecutionTask
	TaskLabel   string           `json:"task_label"`
	Invocations []TaskInvocation `json:"invocations"`
}

// TaskInvocation represents a per-instance result within an execution task.
type TaskInvocation struct {
	InvocationID    string  `json:"invocation_id"`
	InstanceID      string  `json:"instance_id"`
	InstanceName    string  `json:"instance_name"`
	CommandID       string  `json:"command_id"`
	TaskExecutionID string  `json:"task_execution_id"`
	DocumentName    string  `json:"document_name"`
	Status          string  `json:"status"`
	StatusDetail    string  `json:"status_detail"`
	StartTime       string  `json:"start_time"`
	EndTime         *string `json:"end_time"`
	Output          string  `json:"output"`
}

// CommandStep represents a single plugin/step within a command invocation.
type CommandStep struct {
	Name         string `json:"name"`
	Status       string `json:"status"`
	ResponseCode int    `json:"response_code"`
	Output       string `json:"output"`
}

// CalendarEntry represents an execution or scheduled window on the calendar.
type CalendarEntry struct {
	ID             string  `json:"id"`
	WindowID       string  `json:"window_id"`
	WindowName     string  `json:"window_name"`
	Status         string  `json:"status"`
	StartTime      string  `json:"start_time"`
	EndTime        *string `json:"end_time"`
	DurationHours  int     `json:"duration_hours"`
	ExecutionID    *string `json:"execution_id"`
	PatchOperation string  `json:"patch_operation"`
}

// ─── Relationship Graph ───────────────────────────────────────────────────────

// GraphNode represents a node in the relationship graph.
type GraphNode struct {
	ID       string            `json:"id"`
	NodeType string            `json:"node_type"`
	Label    string            `json:"label"`
	Subtitle string            `json:"subtitle"`
	Meta     map[string]string `json:"meta"`
}

// GraphEdge represents a connection between two nodes.
type GraphEdge struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Label  string `json:"label"`
}

// GraphData is the full graph response with a center node.
type GraphData struct {
	CenterID string      `json:"center_id"`
	Nodes    []GraphNode `json:"nodes"`
	Edges    []GraphEdge `json:"edges"`
}

// PatchHistoryRecord represents a historical patch run for an instance.
type PatchHistoryRecord struct {
	InvocationID    string  `json:"invocation_id"`
	ExecutionID     string  `json:"execution_id"`
	WindowID        string  `json:"window_id"`
	WindowName      string  `json:"window_name"`
	Status          string  `json:"status"`
	StatusDetail    string  `json:"status_detail"`
	StartTime       string  `json:"start_time"`
	EndTime         *string `json:"end_time"`
	Output          string  `json:"output"`
	TaskExecutionID string  `json:"task_execution_id"`
	TaskLabel       string  `json:"task_label"`
	Operation       string  `json:"operation"`
	Priority        int     `json:"priority"`
	DocumentName    string  `json:"document_name"`
	CommandID       string  `json:"command_id"`
}

// PatchRunStatus is emitted as events during live monitoring.
type PatchRunStatus struct {
	State            string                `json:"state"`
	WindowID         string                `json:"window_id"`
	ExecutionID      string                `json:"execution_id"`
	InstanceStatuses []InstancePatchStatus `json:"instance_statuses"`
	Message          string                `json:"message"`
	Timestamp        string                `json:"timestamp"`
}

// InstancePatchStatus is per-instance status during a patch run.
type InstancePatchStatus struct {
	InstanceID   string `json:"instance_id"`
	InstanceName string `json:"instance_name"`
	Status       string `json:"status"`
	Detail       string `json:"detail"`
}

// PatchPreviewWindow is the patch preview for a single maintenance window.
type PatchPreviewWindow struct {
	WindowID          string                  `json:"window_id"`
	WindowName        string                  `json:"window_name"`
	Schedule          string                  `json:"schedule"`
	NextExecutionTime *string                 `json:"next_execution_time"`
	Instances         []PatchPreviewInstance  `json:"instances"`
	TotalMissing      int                     `json:"total_missing"`
	TotalFailed       int                     `json:"total_failed"`
	SeverityCounts    SeverityCounts          `json:"severity_counts"`
}

// PatchPreviewInstance is a single instance's pending patches within a preview.
type PatchPreviewInstance struct {
	InstanceID     string          `json:"instance_id"`
	InstanceName   string          `json:"instance_name"`
	BaselineID     string          `json:"baseline_id"`
	Patches        []PatchDetail   `json:"patches"`
	PackageUpdates []PackageUpdate `json:"package_updates"`
	MissingCount   int             `json:"missing_count"`
	FailedCount    int             `json:"failed_count"`
	LastScanTime   *string         `json:"last_scan_time"`
}

// PackageUpdate represents a 3rd party package scheduled for deployment.
type PackageUpdate struct {
	PackageName      string `json:"package_name"`
	Action           string `json:"action"`
	TargetVersion    string `json:"target_version"`
	InstalledVersion string `json:"installed_version"`
	UpgradeStatus    string `json:"upgrade_status"` // up_to_date, outdated, not_installed, unknown
}

// InventoryApplication represents an installed application from SSM Inventory.
type InventoryApplication struct {
	InstanceID    string `json:"instance_id"`
	Name          string `json:"name"`
	Version       string `json:"version"`
	Publisher     string `json:"publisher"`
	Architecture  string `json:"architecture"`
	InstalledTime string `json:"installed_time"`
	TargetVersion string `json:"target_version,omitempty"`
	UpgradeStatus string `json:"upgrade_status,omitempty"` // up_to_date, outdated, unknown (only set when managed by MW)
}

// ComplianceDelta summarizes what changed during a maintenance window execution.
type ComplianceDelta struct {
	ExecutionID      string                    `json:"execution_id"`
	Status           string                    `json:"status"`
	StartTime        string                    `json:"start_time"`
	EndTime          *string                   `json:"end_time"`
	TotalInstances   int                       `json:"total_instances"`
	PatchesInstalled int                       `json:"patches_installed"`
	BeforeMissing    int                       `json:"before_missing"`
	AfterMissing     int                       `json:"after_missing"`
	InstanceDeltas   []InstanceComplianceDelta `json:"instance_deltas"`
}

// InstanceComplianceDelta is the per-instance breakdown within a compliance delta.
type InstanceComplianceDelta struct {
	InstanceID       string        `json:"instance_id"`
	InstanceName     string        `json:"instance_name"`
	PatchesInstalled int           `json:"patches_installed"`
	BeforeMissing    int           `json:"before_missing"`
	AfterMissing     int           `json:"after_missing"`
	Patches          []PatchDetail `json:"patches"`
}

// AttentionCategoryConfig controls a single attention category.
type AttentionCategoryConfig struct {
	Enabled      bool `json:"enabled"`
	LookbackDays int  `json:"lookback_days,omitempty"` // only used by failed_executions
	Threshold    int  `json:"threshold"`               // minimum count before showing
}

// AttentionConfig holds per-category configuration for the Needs Attention section.
type AttentionConfig struct {
	FailedExecutions AttentionCategoryConfig `json:"failed_executions"`
	NonCompliant     AttentionCategoryConfig `json:"non_compliant"`
	FailedPatches    AttentionCategoryConfig `json:"failed_patches"`
	OfflineInstances AttentionCategoryConfig `json:"offline_instances"`
}

// DefaultAttentionConfig returns the default configuration.
func DefaultAttentionConfig() AttentionConfig {
	return AttentionConfig{
		FailedExecutions: AttentionCategoryConfig{Enabled: true, LookbackDays: 7, Threshold: 1},
		NonCompliant:     AttentionCategoryConfig{Enabled: true, Threshold: 1},
		FailedPatches:    AttentionCategoryConfig{Enabled: true, Threshold: 1},
		OfflineInstances: AttentionCategoryConfig{Enabled: true, Threshold: 1},
	}
}

// AttentionItem represents a single actionable item that needs user attention.
type AttentionItem struct {
	ID          string `json:"id"`
	Severity    string `json:"severity"`    // "critical", "warning", "info"
	Category    string `json:"category"`    // "execution", "compliance", "instance", "patch"
	Title       string `json:"title"`
	Description string `json:"description"`
	NavTab      string `json:"nav_tab"`
	NavContext  string `json:"nav_context,omitempty"`
}

// SearchResult is returned by the global search function.
type SearchResult struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Category string `json:"category"`
	NavTab   string `json:"nav_tab"`
	NavCtx   string `json:"nav_ctx"`
}
