export interface AwsSettings {
  profile: string | null;
  region: string;
}

export interface ConnectionInfo {
  account_id: string;
  arn: string;
  user_id: string;
}

export interface FleetSummary {
  total_instances: number;
  compliant_count: number;
  non_compliant_count: number;
  unmanaged_count: number;
  missing_patch_count: number;
  active_windows: number;
  recent_executions: ExecutionRecord[];
  non_compliant_instances: PatchComplianceItem[];
}

export interface PatchBaseline {
  baseline_id: string;
  name: string;
  operating_system: string;
  description: string;
  is_default: boolean;
}

export interface PatchFilterEntry {
  key: string;
  values: string[];
}

export interface ApprovalRule {
  approve_after_days: number | null;
  approve_until_date: string | null;
  compliance_level: string;
  enable_non_security: boolean;
  filters: PatchFilterEntry[];
}

export interface PatchBaselineDetail {
  baseline_id: string;
  name: string;
  operating_system: string;
  description: string;
  is_default: boolean;
  global_filters: PatchFilterEntry[];
  approval_rules: ApprovalRule[];
  approved_patches: string[];
  approved_patches_compliance_level: string;
  rejected_patches: string[];
  rejected_patches_action: string;
  patch_groups: string[];
  created_date: string;
  modified_date: string;
}

export interface ResourceGroupInstance {
  instance_id: string;
  name: string;
  platform: string;
  state: string;
  group_name: string;
}

export interface ManagedInstance {
  instance_id: string;
  name: string;
  platform: string;
  platform_name: string;
  platform_version: string;
  ip_address: string;
  state: string;
  instance_type: string;
  ping_status: string;
  agent_version: string;
  last_ping: string;
}

export interface InstanceDetail {
  instance_id: string;
  name: string;
  platform: string;
  operating_system: string;
  platform_version: string;
  state: string;
  instance_type: string;
  ip_address: string;
  launch_time: string;
  agent_version: string;
  baseline_id: string;
  baseline_name: string;
  compliance_status: string;
  installed_count: number;
  missing_count: number;
  failed_count: number;
  patches: PatchDetail[];
}

export interface PatchDetail {
  title: string;
  kb_id: string;
  classification: string;
  severity: string;
  status: string;
  cve_ids: string;
  installed_time: string | null;
}

export interface MaintenanceWindow {
  window_id: string;
  name: string;
  schedule: string;
  duration_hours: number;
  cutoff_hours: number;
  enabled: boolean;
  next_execution_time: string | null;
  patch_operation: string;
}

export interface WindowTask {
  window_task_id: string;
  window_id: string;
  name: string;
  task_arn: string;
  task_type: string;
  operation: string;
  priority: number;
  max_concurrency: string;
  max_errors: string;
}

export interface WindowTarget {
  window_target_id: string;
  window_id: string;
  resource_type: string;
  targets: TargetEntry[];
}

export interface TargetEntry {
  key: string;
  values: string[];
}

export interface PatchComplianceItem {
  instance_id: string;
  instance_name: string;
  platform: string;
  operating_system: string;
  instance_type: string;
  state: string;
  ip_address: string;
  agent_version: string;
  baseline_id: string;
  baseline_name: string;
  compliance_status: string;
  severity_counts: SeverityCounts;
  installed_count: number;
  missing_count: number;
  failed_count: number;
  last_scan_time: string | null;
  last_patch_status: string;
  last_patch_time: string | null;
}

export interface SeverityCounts {
  critical: number;
  important: number;
  high: number;
  moderate: number;
  medium: number;
  low: number;
  informational: number;
  unspecified: number;
}

export interface ExecutionRecord {
  window_execution_id: string;
  window_id: string;
  status: string;
  start_time: string;
  end_time: string | null;
}

export interface TaskInvocation {
  invocation_id: string;
  instance_id: string;
  instance_name: string;
  command_id: string;
  task_execution_id: string;
  document_name: string;
  status: string;
  status_detail: string;
  start_time: string;
  end_time: string | null;
  output: string;
}

export interface ExecutionTask {
  task_execution_id: string;
  execution_id: string;
  task_arn: string;
  task_type: string;
  status: string;
  start_time: string;
  end_time: string | null;
  priority: number;
  command_id: string;
}

export interface ExecutionTaskDetail extends ExecutionTask {
  task_label: string;
  invocations: TaskInvocation[];
}

export interface CommandStep {
  name: string;
  status: string;
  response_code: number;
  output: string;
}

export interface PatchHistoryRecord {
  invocation_id: string;
  execution_id: string;
  window_id: string;
  window_name: string;
  status: string;
  status_detail: string;
  start_time: string;
  end_time: string | null;
  output: string;
  task_execution_id: string;
  task_label: string;
  operation: string;
  priority: number;
  document_name: string;
  command_id: string;
}

export interface PatchRunStatus {
  state: string;
  window_id: string;
  execution_id: string;
  instance_statuses: InstancePatchStatus[];
  message: string;
  timestamp: string;
}

export interface InstancePatchStatus {
  instance_id: string;
  instance_name: string;
  status: string;
  detail: string;
}

export interface CalendarEntry {
  id: string;
  window_id: string;
  window_name: string;
  status: string;
  start_time: string;
  end_time: string | null;
  duration_hours: number;
  execution_id: string | null;
  patch_operation: string;
}

export interface PatchPreviewWindow {
  window_id: string;
  window_name: string;
  schedule: string;
  next_execution_time: string | null;
  instances: PatchPreviewInstance[];
  total_missing: number;
  total_failed: number;
  severity_counts: SeverityCounts;
}

export interface PatchPreviewInstance {
  instance_id: string;
  instance_name: string;
  baseline_id: string;
  patches: PatchDetail[];
  package_updates: PackageUpdate[];
  missing_count: number;
  failed_count: number;
  last_scan_time: string | null;
}

export interface PackageUpdate {
  package_name: string;
  action: string;
  target_version: string;
  installed_version: string;
  upgrade_status: string;
}

export interface InventoryApplication {
  instance_id: string;
  name: string;
  version: string;
  publisher: string;
  architecture: string;
  installed_time: string;
  target_version?: string;
  upgrade_status?: string;
}

// ── Compliance Delta ─────────────────────────────────────────────────────────

export interface ComplianceDelta {
  execution_id: string;
  status: string;
  start_time: string;
  end_time: string | null;
  total_instances: number;
  patches_installed: number;
  before_missing: number;
  after_missing: number;
  instance_deltas: InstanceComplianceDelta[];
}

export interface InstanceComplianceDelta {
  instance_id: string;
  instance_name: string;
  patches_installed: number;
  before_missing: number;
  after_missing: number;
  patches: PatchDetail[];
}

export interface SSMDocument {
  document_name: string;
  document_type: string;
  document_format: string;
  document_version: string;
  schema_version: string;
  owner: string;
  status: string;
  description: string;
  platform_types: string;
  target_type: string;
  created_date: string;
  source: string;
}

export interface SSMDocumentDetail extends SSMDocument {
  content: string;
}

export interface AttentionItem {
  id: string;
  severity: "critical" | "warning" | "info";
  category: "execution" | "compliance" | "instance" | "patch";
  title: string;
  description: string;
  nav_tab: string;
  nav_context?: string;
}

export interface AttentionCategoryConfig {
  enabled: boolean;
  lookback_days?: number;
  threshold: number;
}

export interface AttentionConfig {
  failed_executions: AttentionCategoryConfig;
  non_compliant: AttentionCategoryConfig;
  failed_patches: AttentionCategoryConfig;
  offline_instances: AttentionCategoryConfig;
}

export type TabId =
  | "dashboard"
  | "server-detail"
  | "baseline-detail"
  | "document-detail"
  | "settings"
  | "baselines"
  | "documents"
  | "resource-groups"
  | "maintenance-windows"
  | "compliance"
  | "calendar"
  | "relationship-graph"
  | "patch-preview";

// ── Relationship graph ────────────────────────────────────────────────────────

export interface GraphNode {
  /** Prefixed unique ID, e.g. "instance:i-1234" */
  id: string;
  node_type: "instance" | "baseline" | "resource_group" | "maintenance_window" | "execution" | "task";
  label: string;
  subtitle: string;
  meta: Record<string, string>;
}

export interface GraphEdge {
  source: string;
  target: string;
  label: string;
}

export interface GraphData {
  center_id: string;
  nodes: GraphNode[];
  edges: GraphEdge[];
}
