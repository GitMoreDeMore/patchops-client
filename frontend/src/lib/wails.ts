// Wails runtime bridge — replaces @tauri-apps/api imports.
// At runtime, Wails injects window.runtime with these functions.

declare global {
  interface Window {
    runtime: {
      EventsOn(event: string, callback: (...args: any[]) => void): () => void;
      EventsOff(event: string): void;
      WindowMinimise(): void;
      WindowToggleMaximise(): void;
      WindowClose(): void;
      Quit(): void;
    };
    go: {
      main: {
        App: Record<string, (...args: any[]) => Promise<any>>;
      };
    };
  }
}

/**
 * Maps snake_case Tauri command names to PascalCase Go method names.
 * This allows existing frontend code to work without changing every invoke call.
 */
const COMMAND_MAP: Record<string, string> = {
  // Credentials
  list_aws_profiles: "ListAwsProfiles",
  set_aws_config: "SetAwsConfig",
  get_aws_config: "GetAwsConfig",
  test_connection: "TestConnection",
  // Fleet
  get_fleet_summary: "GetFleetSummary",
  get_fleet_summary_cached: "GetFleetSummaryCached",
  // Instances
  list_managed_instances: "ListManagedInstances",
  get_instance_detail: "GetInstanceDetail",
  get_instance_detail_cached: "GetInstanceDetailCached",
  // Baselines
  list_patch_baselines: "ListPatchBaselines",
  list_patch_baselines_cached: "ListPatchBaselinesCached",
  get_patch_baseline: "GetPatchBaseline",
  get_baseline_detail: "GetBaselineDetail",
  // SSM Documents
  list_ssm_documents_cached: "ListSSMDocumentsCached",
  get_ssm_document_cached: "GetSSMDocumentCached",
  // Resource groups
  list_resource_groups: "ListResourceGroups",
  list_resource_groups_cached: "ListResourceGroupsCached",
  // Compliance
  list_patch_compliance: "ListPatchCompliance",
  list_patch_compliance_cached: "ListPatchComplianceCached",
  get_instance_patches: "GetInstancePatches",
  // Maintenance windows
  list_maintenance_windows: "ListMaintenanceWindows",
  list_maintenance_windows_cached: "ListMaintenanceWindowsCached",
  list_window_tasks: "ListWindowTasks",
  list_window_tasks_cached: "ListWindowTasksCached",
  list_window_targets: "ListWindowTargets",
  list_window_targets_cached: "ListWindowTargetsCached",
  resolve_target_instances: "ResolveTargetInstances",
  get_window_task_parameters: "GetWindowTaskParameters",
  // Executions
  list_window_executions: "ListWindowExecutions",
  list_window_executions_cached: "ListWindowExecutionsCached",
  list_execution_tasks: "ListExecutionTasks",
  list_execution_tasks_cached: "ListExecutionTasksCached",
  list_execution_task_details: "ListExecutionTaskDetails",
  get_command_output: "GetCommandOutput",
  get_command_steps: "GetCommandSteps",
  get_step_output: "GetStepOutput",
  get_instance_patch_history: "GetInstancePatchHistory",
  get_calendar_entries: "GetCalendarEntries",
  get_active_window_name: "GetActiveWindowName",
  get_compliance_delta: "GetComplianceDelta",
  // Inventory
  get_instance_applications_cached: "GetInstanceApplicationsCached",
  // Patch Preview
  get_patch_preview: "GetPatchPreview",
  // Attention
  get_attention_items: "GetAttentionItems",
  get_attention_config: "GetAttentionConfig",
  set_attention_config: "SetAttentionConfig",
  // Search
  global_search: "GlobalSearch",
  // Graph
  get_resource_relationships: "GetResourceRelationships",
  // Sync
  start_background_sync: "StartBackgroundSync",
  sync_now: "SyncNow",
  get_last_synced: "GetLastSynced",
  get_sync_interval: "GetSyncInterval",
  set_sync_interval: "SetSyncInterval",
  // Live monitor
  start_patch_monitor: "StartPatchMonitor",
  stop_patch_monitor: "StopPatchMonitor",
  is_monitor_active: "IsMonitorActive",
  // Demo
  enable_demo_mode: "EnableDemoMode",
  disable_demo_mode: "DisableDemoMode",
  is_demo_mode: "IsDemoMode",
  // Gateway
  get_allowed_actions: "GetAllowedActions",
  reload_allowed_actions: "ReloadAllowedActions",
  get_all_possible_actions: "GetAllPossibleActions",
  toggle_action: "ToggleAction",
};

/**
 * Maps each Go method to the ordered parameter names it expects.
 * Used to destructure Tauri-style { key: val } args into positional args.
 */
const PARAM_ORDER: Record<string, string[]> = {
  SetAwsConfig: ["profile", "region"],
  GetInstanceDetail: ["instanceId"],
  GetInstanceDetailCached: ["instanceId"],
  GetPatchBaseline: ["baselineId"],
  GetBaselineDetail: ["baselineId"],
  GetInstancePatches: ["instanceId"],
  ListWindowTasks: ["windowId"],
  ListWindowTasksCached: ["windowId"],
  ListWindowTargets: ["windowId"],
  ListWindowTargetsCached: ["windowId"],
  ResolveTargetInstances: ["windowId", "targetId"],
  GetWindowTaskParameters: ["windowId", "taskId"],
  ListWindowExecutions: ["windowId"],
  ListWindowExecutionsCached: ["windowId"],
  ListExecutionTasks: ["executionId"],
  ListExecutionTasksCached: ["executionId"],
  ListExecutionTaskDetails: ["executionId"],
  GetCommandOutput: ["commandId", "instanceId"],
  GetCommandSteps: ["commandId", "instanceId"],
  GetStepOutput: ["commandId", "instanceId", "pluginName"],
  GetInstancePatchHistory: ["instanceId"],
  GetCalendarEntries: ["year", "month"],
  GetComplianceDelta: ["executionId"],
  GetSSMDocumentCached: ["documentName"],
  GetInstanceApplicationsCached: ["instanceId"],
  GlobalSearch: ["query"],
  GetResourceRelationships: ["nodeType", "nodeId"],
  SetSyncInterval: ["seconds"],
  SetAttentionConfig: ["cfg"],
  StartPatchMonitor: ["windowId"],
  ToggleAction: ["service", "action", "enabled"],
  SyncCategories: ["categories"],
  SyncInstance: ["instanceID"],
};

/**
 * Wait for Wails runtime to inject window.go bindings.
 * Resolves immediately if already available, otherwise polls briefly.
 */
function waitForRuntime(): Promise<void> {
  if (window.go?.main?.App) return Promise.resolve();
  return new Promise((resolve, reject) => {
    let attempts = 0;
    const check = setInterval(() => {
      if (window.go?.main?.App) {
        clearInterval(check);
        resolve();
      } else if (++attempts > 50) {
        clearInterval(check);
        reject(new Error("Wails runtime not available. Is the Go backend running?"));
      }
    }, 100);
  });
}

/**
 * Call a Go backend method.
 * Accepts both snake_case Tauri names and PascalCase Go names.
 * Handles Tauri-style { key: val } args by converting to positional.
 */
export async function invoke<T = any>(method: string, ...args: any[]): Promise<T> {
  await waitForRuntime();

  // Resolve method name
  const goMethod = COMMAND_MAP[method] || method;

  const fn = window.go?.main?.App?.[goMethod];
  if (!fn) {
    throw new Error(`Backend method "${goMethod}" (from "${method}") not found.`);
  }

  // If first arg is an object (Tauri-style), convert to positional args
  if (args.length === 1 && args[0] && typeof args[0] === "object" && !Array.isArray(args[0])) {
    const paramNames = PARAM_ORDER[goMethod];
    if (paramNames) {
      const obj = args[0];
      args = paramNames.map(name => obj[name]);
    }
    // If no param order defined, pass the object as-is (single param)
  }

  return fn(...args) as Promise<T>;
}

/**
 * Listen for an event from the Go backend.
 * Returns a thenable that resolves with an unlisten function (Tauri API compat).
 */
export function listen<T = any>(
  event: string,
  handler: (data: T) => void
): { then: (fn: (unlisten: () => void) => void) => void } {
  if (!window.runtime) {
    // Runtime not yet injected (e.g. loaded in browser outside WebView)
    const noop = () => {};
    return { then(fn) { fn(noop); } };
  }

  const unlisten = window.runtime.EventsOn(event, (data: T) => {
    handler(data);
  });

  return {
    then(fn: (unlisten: () => void) => void) {
      fn(unlisten);
    },
  };
}

/**
 * Window control functions — replaces @tauri-apps/api/window
 */
export const appWindow = {
  minimize: () => window.runtime?.WindowMinimise(),
  toggleMaximize: () => window.runtime?.WindowToggleMaximise(),
  close: () => window.runtime?.Quit(),
};
