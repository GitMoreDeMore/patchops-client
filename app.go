package main

import (
	"context"
	"encoding/json"
	goruntime "runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ssm"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"gopkg.in/yaml.v3"

	"patchops/internal/aws"
	"patchops/internal/database"
	"patchops/internal/demo"
	"patchops/internal/gateway"
	"patchops/internal/graph"
	"patchops/internal/monitor"
	"patchops/internal/search"
	syncer "patchops/internal/sync"
	"patchops/internal/types"
)

// App is the main Wails application struct. All exported methods are bound to the frontend.
type App struct {
	ctx     context.Context
	mu      sync.Mutex
	db      database.Store
	gateway gateway.Checker
	aws     aws.AWSClient
	syncer  *syncer.Syncer
	monitor *monitor.Monitor
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Initialize database
	db, err := database.Open()
	if err != nil {
		runtime.LogFatalf(ctx, "Failed to open database: %v", err)
		return
	}
	a.db = db

	// Initialize gateway (hard gate — all AWS calls must pass through)
	gw, err := gateway.New(db)
	if err != nil {
		runtime.LogWarningf(ctx, "Gateway init warning: %v", err)
		// Gateway still creates in locked mode if config is missing
	}
	a.gateway = gw

	// Initialize AWS client (unexported methods — only accessible through gated App methods)
	a.aws = aws.NewClient()

	// Initialize syncer
	a.syncer = syncer.New(a.db, a.aws, a.gateway, func(event string, data interface{}) {
		runtime.EventsEmit(ctx, event, data)
	})

	// Initialize live monitor
	a.monitor = monitor.New(a.aws, a.gateway, func(event string, data interface{}) {
		runtime.EventsEmit(ctx, event, data)
	})

	// Check if demo mode was active
	if a.db.GetSetting("demo_mode") == "true" {
		demo.SeedDemoData(a.db)
	}
}

func (a *App) shutdown(ctx context.Context) {
	if a.monitor != nil {
		a.monitor.Stop()
	}
	if a.db != nil {
		a.db.Close()
	}
}

// GetPlatform returns the OS (darwin, windows, linux) so the frontend can adapt.
func (a *App) GetPlatform() string {
	return goruntime.GOOS
}

// emitApiCall sends an api-call event to the frontend console
func (a *App) emitApiCall(service, action string, allowed bool) {
	runtime.EventsEmit(a.ctx, "api-call", map[string]interface{}{
		"service": service,
		"action":  action,
		"allowed": allowed,
	})
}

// ─── Credentials ──────────────────────────────────────────────────────────────

func (a *App) ListAwsProfiles() ([]string, error) {
	return aws.ListProfiles()
}

func (a *App) SetAwsConfig(profile, region string) (types.ConnectionInfo, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if err := a.aws.Configure(profile, region); err != nil {
		return types.ConnectionInfo{}, err
	}

	// Verify connection via STS (gated)
	if err := a.gateway.Check("STS", "GetCallerIdentity"); err != nil {
		a.emitApiCall("STS", "GetCallerIdentity", false)
		a.gateway.LogAudit("STS", "GetCallerIdentity", false, "set_aws_config")
		return types.ConnectionInfo{}, err
	}
	a.emitApiCall("STS", "GetCallerIdentity", true)
	a.gateway.LogAudit("STS", "GetCallerIdentity", true, "set_aws_config")

	info, err := a.aws.TestConnection(context.Background(), profile, region)
	if err != nil {
		return types.ConnectionInfo{}, err
	}

	a.db.SetSetting("aws_profile", profile)
	a.db.SetSetting("aws_region", region)
	return info, nil
}

func (a *App) GetAwsConfig() (types.AwsSettings, error) {
	return types.AwsSettings{
		Profile: a.db.GetSetting("aws_profile"),
		Region:  a.db.GetSettingOr("aws_region", "us-east-1"),
	}, nil
}

func (a *App) TestConnection() (types.ConnectionInfo, error) {
	// STS GetCallerIdentity is gated
	if err := a.gateway.Check("STS", "GetCallerIdentity"); err != nil {
		a.emitApiCall("STS", "GetCallerIdentity", false)
		a.gateway.LogAudit("STS", "GetCallerIdentity", false, "test_connection")
		return types.ConnectionInfo{}, err
	}
	a.emitApiCall("STS", "GetCallerIdentity", true)
	a.gateway.LogAudit("STS", "GetCallerIdentity", true, "test_connection")

	// Use already-configured profile/region
	profile := a.db.GetSetting("aws_profile")
	region := a.db.GetSettingOr("aws_region", "us-east-1")
	return a.aws.TestConnection(context.Background(), profile, region)
}

// ─── Fleet ────────────────────────────────────────────────────────────────────

func (a *App) GetFleetSummary() (types.FleetSummary, error) {
	return a.db.GetFleetSummary()
}

func (a *App) GetFleetSummaryCached() (types.FleetSummary, error) {
	return a.db.GetFleetSummary()
}

// ─── Instances ────────────────────────────────────────────────────────────────

func (a *App) ListManagedInstances() ([]types.ManagedInstance, error) {
	return a.db.GetAllInstances()
}

func (a *App) GetInstanceDetail(instanceId string) (types.InstanceDetail, error) {
	return a.db.GetInstanceDetail(instanceId)
}

func (a *App) GetInstanceDetailCached(instanceId string) (types.InstanceDetail, error) {
	return a.db.GetInstanceDetail(instanceId)
}

// ─── Baselines ────────────────────────────────────────────────────────────────

func (a *App) ListPatchBaselines() ([]types.PatchBaseline, error) {
	return a.db.GetAllBaselines()
}

func (a *App) ListPatchBaselinesCached() ([]types.PatchBaseline, error) {
	return a.db.GetAllBaselines()
}

func (a *App) GetPatchBaseline(baselineId string) (types.PatchBaselineDetail, error) {
	// Gated: SSM.GetPatchBaseline
	if err := a.gateway.Check("SSM", "GetPatchBaseline"); err != nil {
		a.emitApiCall("SSM", "GetPatchBaseline", false)
		a.gateway.LogAudit("SSM", "GetPatchBaseline", false, baselineId)
		return types.PatchBaselineDetail{}, err
	}
	a.emitApiCall("SSM", "GetPatchBaseline", true)
	a.gateway.LogAudit("SSM", "GetPatchBaseline", true, baselineId)
	return a.aws.GetPatchBaseline(context.Background(), baselineId)
}

func (a *App) GetBaselineDetail(baselineId string) (types.PatchBaselineDetail, error) {
	// Attempt live API call (gated) when AWS is configured; fall back to cache otherwise
	if a.aws.IsConfigured() {
		detail, err := a.GetPatchBaseline(baselineId)
		if err == nil {
			return detail, nil
		}
	}
	// Fall back to cached summary (covers demo mode and gateway-blocked scenarios)
	bl, dbErr := a.db.GetBaselineSummary(baselineId)
	if dbErr != nil || bl == nil {
		return types.PatchBaselineDetail{}, dbErr
	}
	detail := types.PatchBaselineDetail{
		BaselineID:      bl.BaselineID,
		Name:            bl.Name,
		OperatingSystem: bl.OperatingSystem,
		Description:     bl.Description,
		IsDefault:       bl.IsDefault,
		GlobalFilters:   []types.PatchFilterEntry{},
		ApprovalRules:   []types.ApprovalRule{},
		ApprovedPatches: []string{},
		RejectedPatches: []string{},
		PatchGroups:     []string{},
	}
	// Populate patch groups for demo baselines
	patchGroupMap := map[string][]string{
		"pb-0123456789abcdef0": {"WinProd"},
		"pb-0123456789abcdef1": {"WinApp"},
		"pb-fedcba9876543210f": {"LinuxDev"},
	}
	if groups, ok := patchGroupMap[baselineId]; ok {
		detail.PatchGroups = groups
	}
	return detail, nil
}

// ─── SSM Documents ───────────────────────────────────────────────────────────

func (a *App) ListSSMDocumentsCached() ([]types.SSMDocument, error) {
	return a.db.GetAllSSMDocuments()
}

func (a *App) GetSSMDocumentCached(documentName string) (*types.SSMDocumentDetail, error) {
	return a.db.GetSSMDocument(documentName)
}

func (a *App) GetInstanceApplicationsCached(instanceId string) ([]types.InventoryApplication, error) {
	apps, err := a.db.GetInstanceApplications(instanceId)
	if err != nil {
		return nil, err
	}

	// Build a map of package deployments targeting this instance from MW tasks
	pkgTargets := a.resolvePackageTargets(instanceId)
	if len(pkgTargets) == 0 {
		return apps, nil
	}

	// Enrich apps with upgrade status
	for i := range apps {
		if target, ok := pkgTargets[database.NormalizeAppName(apps[i].Name)]; ok {
			apps[i].TargetVersion = target.version
			if target.version == "" || target.version == "latest" {
				apps[i].UpgradeStatus = "unknown"
				apps[i].TargetVersion = "latest"
			} else if apps[i].Version == target.version {
				apps[i].UpgradeStatus = "up_to_date"
			} else {
				apps[i].UpgradeStatus = "outdated"
			}
		}
	}
	return apps, nil
}

type pkgTarget struct {
	name    string
	version string
}

// resolvePackageTargets finds all aws:configurePackage deployments targeting an instance.
func (a *App) resolvePackageTargets(instanceId string) map[string]pkgTarget {
	targets := map[string]pkgTarget{}
	windows, err := a.db.GetAllMaintenanceWindows()
	if err != nil {
		return targets
	}
	for _, mw := range windows {
		if !mw.Enabled {
			continue
		}
		// Check if this instance is targeted by this window
		wTargets, _ := a.db.GetWindowTargets(mw.WindowID)
		found := false
		for _, tgt := range wTargets {
			resolved, _ := a.db.ResolveTargetInstances(mw.WindowID, tgt.WindowTargetID)
			for _, inst := range resolved {
				if inst.InstanceID == instanceId {
					found = true
					break
				}
			}
			if found {
				break
			}
		}
		if !found {
			continue
		}
		// Parse package steps from window tasks
		tasks, _ := a.db.GetWindowTasks(mw.WindowID)
		for _, task := range tasks {
			docName := task.TaskArn
			if idx := strings.LastIndex(docName, "/"); idx >= 0 {
				docName = docName[idx+1:]
			}
			doc, err := a.db.GetSSMDocument(docName)
			if err != nil || doc == nil || doc.Content == "" {
				continue
			}
			for _, step := range parsePackageSteps(doc.Content) {
				version := step.Inputs.Version
				// Resolve from Distributor manifest if not pinned
				if version == "" {
					pkgDoc, err := a.db.GetSSMDocument(step.Inputs.Name)
					if err == nil && pkgDoc != nil && pkgDoc.Content != "" {
						if v := parseManifestVersion(pkgDoc.Content); v != "" {
							version = v
						}
					}
				}
				norm := database.NormalizeAppName(step.Inputs.Name)
				targets[norm] = pkgTarget{name: step.Inputs.Name, version: version}
			}
		}
	}
	return targets
}

// ─── Resource Groups ──────────────────────────────────────────────────────────

func (a *App) ListResourceGroups() ([]types.ResourceGroupDetail, error) {
	return a.db.GetAllResourceGroups()
}

func (a *App) ListResourceGroupsCached() ([]types.ResourceGroupDetail, error) {
	return a.db.GetAllResourceGroups()
}

// ─── Compliance ───────────────────────────────────────────────────────────────

func (a *App) ListPatchCompliance() ([]types.PatchComplianceItem, error) {
	return a.db.GetAllPatchStates()
}

func (a *App) ListPatchComplianceCached() ([]types.PatchComplianceItem, error) {
	items, err := a.db.GetAllPatchStates()
	if err != nil {
		return nil, err
	}
	statusMap, _ := a.db.GetLastInvocationStatusMap()
	for i := range items {
		if entry, ok := statusMap[items[i].InstanceID]; ok {
			items[i].LastPatchStatus = entry[0]
			items[i].LastPatchTime = &entry[1]
		}
	}
	return items, nil
}

func (a *App) GetInstancePatches(instanceId string) ([]types.PatchDetail, error) {
	return a.db.GetInstancePatches(instanceId)
}

// ─── Patch Preview ───────────────────────────────────────────────────────────

func (a *App) GetPatchPreview() ([]types.PatchPreviewWindow, error) {
	windows, err := a.db.GetAllMaintenanceWindows()
	if err != nil {
		return nil, err
	}

	// Build a compliance lookup for baseline IDs
	complianceItems, _ := a.db.GetAllPatchStates()
	complianceMap := map[string]*types.PatchComplianceItem{}
	for i := range complianceItems {
		complianceMap[complianceItems[i].InstanceID] = &complianceItems[i]
	}

	// Build instance name lookup
	allInstances, _ := a.db.GetAllInstances()
	nameMap := map[string]string{}
	for _, inst := range allInstances {
		nameMap[inst.InstanceID] = inst.Name
	}

	var previews []types.PatchPreviewWindow
	for _, mw := range windows {
		if !mw.Enabled {
			continue
		}

		// Skip scan-only windows (they start with "Scan-")
		if len(mw.Name) > 5 && mw.Name[:5] == "Scan-" {
			continue
		}

		targets, _ := a.db.GetWindowTargets(mw.WindowID)
		// Collect unique instance IDs across all targets
		seen := map[string]bool{}
		var instanceIDs []string
		for _, tgt := range targets {
			resolved, _ := a.db.ResolveTargetInstances(mw.WindowID, tgt.WindowTargetID)
			for _, inst := range resolved {
				if !seen[inst.InstanceID] {
					seen[inst.InstanceID] = true
					instanceIDs = append(instanceIDs, inst.InstanceID)
				}
			}
		}

		preview := types.PatchPreviewWindow{
			WindowID:          mw.WindowID,
			WindowName:        mw.Name,
			Schedule:          mw.Schedule,
			NextExecutionTime: mw.NextExecutionTime,
		}

		// Collect package steps from window tasks that reference documents with aws:configurePackage
		var pkgSteps []packageStep
		tasks, _ := a.db.GetWindowTasks(mw.WindowID)
		for _, task := range tasks {
			docName := task.TaskArn
			// Extract doc name from ARN if needed
			if idx := strings.LastIndex(docName, "/"); idx >= 0 {
				docName = docName[idx+1:]
			}
			doc, err := a.db.GetSSMDocument(docName)
			if err != nil || doc == nil || doc.Content == "" {
				continue
			}
			steps := parsePackageSteps(doc.Content)
			pkgSteps = append(pkgSteps, steps...)
		}

		// Resolve latest Distributor package versions from cached manifests
		distributorVersions := map[string]string{} // package name → latest software version
		for _, step := range pkgSteps {
			if _, ok := distributorVersions[step.Inputs.Name]; ok {
				continue
			}
			pkgDoc, err := a.db.GetSSMDocument(step.Inputs.Name)
			if err == nil && pkgDoc != nil && pkgDoc.Content != "" {
				if v := parseManifestVersion(pkgDoc.Content); v != "" {
					distributorVersions[step.Inputs.Name] = v
				}
			}
		}

		for _, instID := range instanceIDs {
			patches, _ := a.db.GetInstancePatches(instID)
			// Filter to only Missing and Failed patches
			var pending []types.PatchDetail
			for _, p := range patches {
				if p.Status == "Missing" || p.Status == "Failed" {
					pending = append(pending, p)
				}
			}

			// Build package updates for this instance
			var pkgUpdates []types.PackageUpdate
			for _, step := range pkgSteps {
				installed := ""
				app, err := a.db.GetInstanceApplicationByName(instID, step.Inputs.Name)
				if err == nil && app != nil {
					installed = app.Version
				}
				// Resolve target version: pinned in doc step > Distributor manifest > "latest"
				targetVersion := step.Inputs.Version
				if targetVersion == "" {
					if dv, ok := distributorVersions[step.Inputs.Name]; ok {
						targetVersion = dv
					}
				}
				status := "unknown"
				if installed == "" {
					status = "not_installed"
				} else if targetVersion != "" && targetVersion != "latest" {
					if installed == targetVersion {
						status = "up_to_date"
					} else {
						status = "outdated"
					}
				}
				if targetVersion == "" {
					targetVersion = "latest"
				}
				pkgUpdates = append(pkgUpdates, types.PackageUpdate{
					PackageName:      step.Inputs.Name,
					Action:           step.Inputs.Action,
					TargetVersion:    targetVersion,
					InstalledVersion: installed,
					UpgradeStatus:    status,
				})
			}

			if len(pending) == 0 && len(pkgUpdates) == 0 {
				continue
			}

			instName := nameMap[instID]
			if instName == "" {
				instName = instID
			}
			baselineID := ""
			var lastScan *string
			if ci, ok := complianceMap[instID]; ok {
				baselineID = ci.BaselineID
				lastScan = ci.LastScanTime
			}

			missingCount := 0
			failedCount := 0
			for _, p := range pending {
				if p.Status == "Missing" {
					missingCount++
				} else {
					failedCount++
				}
				switch p.Severity {
				case "Critical":
					preview.SeverityCounts.Critical++
				case "Important":
					preview.SeverityCounts.Important++
				case "High":
					preview.SeverityCounts.High++
				case "Moderate":
					preview.SeverityCounts.Moderate++
				case "Medium":
					preview.SeverityCounts.Medium++
				case "Low":
					preview.SeverityCounts.Low++
				case "Informational":
					preview.SeverityCounts.Informational++
				default:
					preview.SeverityCounts.Unspecified++
				}
			}

			if pending == nil {
				pending = []types.PatchDetail{}
			}
			if pkgUpdates == nil {
				pkgUpdates = []types.PackageUpdate{}
			}
			preview.Instances = append(preview.Instances, types.PatchPreviewInstance{
				InstanceID:     instID,
				InstanceName:   instName,
				BaselineID:     baselineID,
				Patches:        pending,
				PackageUpdates: pkgUpdates,
				MissingCount:   missingCount,
				FailedCount:    failedCount,
				LastScanTime:   lastScan,
			})
			preview.TotalMissing += missingCount
			preview.TotalFailed += failedCount
		}

		if preview.Instances == nil {
			preview.Instances = []types.PatchPreviewInstance{}
		}
		previews = append(previews, preview)
	}

	if previews == nil {
		previews = []types.PatchPreviewWindow{}
	}
	return previews, nil
}

// parseManifestVersion extracts the software version from a Distributor package manifest (JSON).
func parseManifestVersion(content string) string {
	var manifest struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(content), &manifest); err != nil {
		return ""
	}
	return manifest.Version
}

// packageStep is a parsed aws:configurePackage step from an SSM document.
type packageStep struct {
	Action string `yaml:"action"`
	Name   string `yaml:"name"`
	Inputs struct {
		Action  string `yaml:"action"`
		Name    string `yaml:"name"`
		Version string `yaml:"version"`
	} `yaml:"inputs"`
}

// parsePackageSteps extracts aws:configurePackage steps from SSM document YAML content.
func parsePackageSteps(content string) []packageStep {
	// YAML forbids tabs for indentation; replace any that crept in (e.g. Go raw-string literals)
	content = strings.ReplaceAll(content, "\t", "  ")
	var doc struct {
		MainSteps []packageStep `yaml:"mainSteps"`
	}
	if err := yaml.Unmarshal([]byte(content), &doc); err != nil {
		return nil
	}
	var steps []packageStep
	for _, s := range doc.MainSteps {
		if s.Action == "aws:configurePackage" && s.Inputs.Name != "" {
			steps = append(steps, s)
		}
	}
	return steps
}

// ─── Maintenance Windows ──────────────────────────────────────────────────────

func (a *App) ListMaintenanceWindows() ([]types.MaintenanceWindow, error) {
	return a.db.GetAllMaintenanceWindows()
}

func (a *App) ListMaintenanceWindowsCached() ([]types.MaintenanceWindow, error) {
	windows, err := a.db.GetAllMaintenanceWindows()
	if err != nil {
		return nil, err
	}
	opMap, _ := a.db.GetWindowOperationMap()
	if opMap != nil {
		for i := range windows {
			if op, ok := opMap[windows[i].WindowID]; ok {
				windows[i].PatchOperation = op
			}
		}
	}
	return windows, nil
}

func (a *App) ListWindowTasks(windowId string) ([]types.WindowTask, error) {
	return a.db.GetWindowTasks(windowId)
}

func (a *App) ListWindowTasksCached(windowId string) ([]types.WindowTask, error) {
	return a.db.GetWindowTasks(windowId)
}

// GetWindowTaskParameters fetches the RunCommand parameters for a task via the live AWS API.
func (a *App) GetWindowTaskParameters(windowId, taskId string) (map[string][]string, error) {
	if err := a.gateway.Check("SSM", "GetMaintenanceWindowTask"); err != nil {
		return nil, err
	}
	if !a.aws.IsConfigured() {
		return demoTaskParameters(taskId), nil
	}
	ctx := context.Background()
	result, err := a.aws.SSM().GetMaintenanceWindowTask(ctx, &ssm.GetMaintenanceWindowTaskInput{
		WindowId:     &windowId,
		WindowTaskId: &taskId,
	})
	if err != nil {
		return nil, err
	}
	if result.TaskInvocationParameters != nil && result.TaskInvocationParameters.RunCommand != nil {
		return result.TaskInvocationParameters.RunCommand.Parameters, nil
	}
	return map[string][]string{}, nil
}

func (a *App) ListWindowTargets(windowId string) ([]types.WindowTarget, error) {
	return a.db.GetWindowTargets(windowId)
}

func (a *App) ListWindowTargetsCached(windowId string) ([]types.WindowTarget, error) {
	return a.db.GetWindowTargets(windowId)
}

func (a *App) ResolveTargetInstances(windowId, targetId string) ([]types.ManagedInstance, error) {
	// This resolves which instances a target selector matches
	return a.db.ResolveTargetInstances(windowId, targetId)
}

// ─── Executions ───────────────────────────────────────────────────────────────

func (a *App) ListWindowExecutions(windowId string) ([]types.ExecutionRecord, error) {
	return a.db.GetWindowExecutions(windowId)
}

func (a *App) ListWindowExecutionsCached(windowId string) ([]types.ExecutionRecord, error) {
	return a.db.GetWindowExecutions(windowId)
}

func (a *App) ListExecutionTasks(executionId string) ([]types.TaskInvocation, error) {
	return a.db.GetTaskInvocations(executionId)
}

func (a *App) ListExecutionTasksCached(executionId string) ([]types.TaskInvocation, error) {
	return a.db.GetTaskInvocations(executionId)
}

// ListExecutionTaskDetails returns the full task hierarchy for an execution:
// each task with its label and per-instance invocations.
func (a *App) ListExecutionTaskDetails(executionId string) ([]types.ExecutionTaskDetail, error) {
	tasks, err := a.db.GetExecutionTasks(executionId)
	if err != nil {
		return nil, err
	}

	// Build priority -> task name map from window tasks
	taskNameByPriority := map[int]string{}
	if len(tasks) > 0 {
		exec, err := a.db.GetExecution(tasks[0].ExecutionID)
		if err == nil && exec != nil {
			windowTasks, _ := a.db.GetWindowTasks(exec.WindowID)
			for _, wt := range windowTasks {
				taskNameByPriority[wt.Priority] = wt.Name
			}
		}
	}

	// Collect all invocations and instance IDs
	var details []types.ExecutionTaskDetail
	var allInstanceIDs []string
	for _, t := range tasks {
		label := taskNameByPriority[t.Priority]
		if label == "" {
			label = t.TaskArn
		}
		invocations, err := a.db.GetTaskInvocationsByTask(t.TaskExecutionID)
		if err != nil {
			invocations = []types.TaskInvocation{}
		}
		for _, inv := range invocations {
			allInstanceIDs = append(allInstanceIDs, inv.InstanceID)
		}
		details = append(details, types.ExecutionTaskDetail{
			ExecutionTask: t,
			TaskLabel:     label,
			Invocations:   invocations,
		})
	}

	// Enrich invocations with instance names
	nameMap, _ := a.db.GetInstanceNameMap(allInstanceIDs)
	for i := range details {
		for j := range details[i].Invocations {
			id := details[i].Invocations[j].InstanceID
			if name, ok := nameMap[id]; ok && name != "" {
				details[i].Invocations[j].InstanceName = name
			}
		}
	}
	if details == nil {
		details = []types.ExecutionTaskDetail{}
	}
	return details, nil
}

func (a *App) GetCommandOutput(commandId, instanceId string) (string, error) {
	// Gated: SSM.GetCommandInvocation
	if err := a.gateway.Check("SSM", "GetCommandInvocation"); err != nil {
		a.emitApiCall("SSM", "GetCommandInvocation", false)
		a.gateway.LogAudit("SSM", "GetCommandInvocation", false, commandId)
		return "", err
	}
	a.emitApiCall("SSM", "GetCommandInvocation", true)
	a.gateway.LogAudit("SSM", "GetCommandInvocation", true, commandId)
	return a.aws.GetCommandOutput(context.Background(), commandId, instanceId)
}

// GetCommandSteps returns all plugins/steps for a command invocation with truncated output.
func (a *App) GetCommandSteps(commandId, instanceId string) ([]types.CommandStep, error) {
	// No AWS connection — return cached invocation output
	if !a.aws.IsConfigured() {
		inv, err := a.db.GetTaskInvocationByCommand(commandId, instanceId)
		if err != nil || inv == nil {
			return []types.CommandStep{{Name: "(cached)", Status: "Success", ResponseCode: 0, Output: "No output available."}}, nil
		}
		return []types.CommandStep{{Name: inv.DocumentName, Status: inv.StatusDetail, ResponseCode: 0, Output: inv.Output}}, nil
	}
	// Gated: SSM.ListCommandInvocations (with Details)
	if err := a.gateway.Check("SSM", "ListCommandInvocations"); err != nil {
		a.emitApiCall("SSM", "ListCommandInvocations", false)
		a.gateway.LogAudit("SSM", "ListCommandInvocations", false, commandId)
		return nil, err
	}
	a.emitApiCall("SSM", "ListCommandInvocations", true)
	a.gateway.LogAudit("SSM", "ListCommandInvocations", true, commandId)
	return a.aws.GetCommandSteps(context.Background(), commandId, instanceId)
}

// GetStepOutput returns full output for a single step/plugin within a command invocation.
func (a *App) GetStepOutput(commandId, instanceId, pluginName string) (string, error) {
	if !a.aws.IsConfigured() {
		inv, err := a.db.GetTaskInvocationByCommand(commandId, instanceId)
		if err != nil || inv == nil {
			return "No output available.", nil
		}
		return inv.Output, nil
	}
	if err := a.gateway.Check("SSM", "GetCommandInvocation"); err != nil {
		a.emitApiCall("SSM", "GetCommandInvocation", false)
		a.gateway.LogAudit("SSM", "GetCommandInvocation", false, commandId)
		return "", err
	}
	a.emitApiCall("SSM", "GetCommandInvocation", true)
	a.gateway.LogAudit("SSM", "GetCommandInvocation", true, commandId+"/"+pluginName)
	return a.aws.GetStepOutput(context.Background(), commandId, instanceId, pluginName)
}

func (a *App) GetInstancePatchHistory(instanceId string) ([]types.PatchHistoryRecord, error) {
	return a.db.GetInstancePatchHistory(instanceId)
}

func (a *App) GetCalendarEntries(year, month int) ([]types.CalendarEntry, error) {
	entries, err := a.db.GetCalendarEntries(year, month)
	if err != nil {
		return nil, err
	}
	opMap, _ := a.db.GetWindowOperationMap()
	if opMap != nil {
		for i := range entries {
			if op, ok := opMap[entries[i].WindowID]; ok {
				entries[i].PatchOperation = op
			}
		}
	}
	return entries, nil
}

func (a *App) GetActiveWindowName() *[2]string {
	return a.db.GetActiveWindowName()
}

// ─── Compliance Delta ────────────────────────────────────────────────────────

func (a *App) GetComplianceDelta(executionId string) (*types.ComplianceDelta, error) {
	return a.db.GetComplianceDelta(executionId)
}

// ─── Attention Items ─────────────────────────────────────────────────────────

func (a *App) GetAttentionItems() ([]types.AttentionItem, error) {
	cfg, _ := a.GetAttentionConfig()
	var items []types.AttentionItem

	// 1. Failed executions — individual since they're rare and actionable
	if cfg.FailedExecutions.Enabled {
		allExecs, _ := a.db.GetAllExecutionRecords()
		windows, _ := a.db.GetAllMaintenanceWindows()
		windowNames := map[string]string{}
		for _, w := range windows {
			windowNames[w.WindowID] = w.Name
		}
		lookback := cfg.FailedExecutions.LookbackDays
		if lookback <= 0 {
			lookback = 7
		}
		cutoff := time.Now().AddDate(0, 0, -lookback).Format(time.RFC3339)
		var failedExecs []types.AttentionItem
		for _, ex := range allExecs {
			if ex.Status == "FAILED" && ex.StartTime >= cutoff {
				wName := windowNames[ex.WindowID]
				if wName == "" {
					wName = ex.WindowID
				}
				failedExecs = append(failedExecs, types.AttentionItem{
					ID:          "exec-failed-" + ex.WindowExecutionID,
					Severity:    "critical",
					Category:    "execution",
					Title:       wName + " execution failed",
					Description: "Failed on " + ex.StartTime[:10],
					NavTab:      "maintenance-windows",
					NavContext:  ex.WindowID + "|history|" + ex.WindowExecutionID,
				})
			}
		}
		if len(failedExecs) >= cfg.FailedExecutions.Threshold {
			items = append(items, failedExecs...)
		}
	}

	// 2. Non-compliant instances — grouped into summary items
	patchStates, _ := a.db.GetAllPatchStates()
	var ncCritCount, ncOtherCount, failedInstCount, totalFailedPatches, totalMissing, totalCritical int
	for _, ps := range patchStates {
		if ps.ComplianceStatus == "NON_COMPLIANT" {
			totalMissing += ps.MissingCount
			if ps.SeverityCounts.Critical > 0 {
				ncCritCount++
				totalCritical += ps.SeverityCounts.Critical
			} else {
				ncOtherCount++
			}
		}
		if ps.FailedCount > 0 {
			failedInstCount++
			totalFailedPatches += ps.FailedCount
		}
	}
	ncTotal := ncCritCount + ncOtherCount
	if cfg.NonCompliant.Enabled && ncTotal >= cfg.NonCompliant.Threshold {
		severity := "warning"
		if ncCritCount > 0 {
			severity = "critical"
		}
		desc := itoa(totalMissing) + " patches missing"
		if totalCritical > 0 {
			desc = itoa(totalCritical) + " critical, " + desc
		}
		title := itoa(ncTotal) + " instance"
		if ncTotal > 1 {
			title += "s are"
		} else {
			title += " is"
		}
		title += " non-compliant"
		items = append(items, types.AttentionItem{
			ID:          "compliance-summary",
			Severity:    severity,
			Category:    "compliance",
			Title:       title,
			Description: desc,
			NavTab:      "compliance",
			NavContext:  "NON_COMPLIANT",
		})
	}
	if cfg.FailedPatches.Enabled && failedInstCount >= cfg.FailedPatches.Threshold {
		title := itoa(failedInstCount) + " instance"
		if failedInstCount > 1 {
			title += "s have"
		} else {
			title += " has"
		}
		title += " failed patch installs"
		items = append(items, types.AttentionItem{
			ID:          "patch-failed-summary",
			Severity:    "critical",
			Category:    "patch",
			Title:       title,
			Description: itoa(totalFailedPatches) + " patches failed to install",
			NavTab:      "compliance",
			NavContext:  "FAILED",
		})
	}

	// 3. Offline/stopped instances — grouped
	if cfg.OfflineInstances.Enabled {
		allInstances, _ := a.db.GetAllInstances()
		var offlineCount int
		for _, inst := range allInstances {
			if inst.PingStatus == "Offline" || inst.State == "stopped" {
				offlineCount++
			}
		}
		if offlineCount >= cfg.OfflineInstances.Threshold {
			title := itoa(offlineCount) + " instance"
			if offlineCount > 1 {
				title += "s are"
			} else {
				title += " is"
			}
			title += " offline"
			items = append(items, types.AttentionItem{
				ID:          "instance-offline-summary",
				Severity:    "warning",
				Category:    "instance",
				Title:       title,
				Description: "Stopped or SSM agent unreachable",
				NavTab:      "compliance",
				NavContext:  "OFFLINE",
			})
		}
	}

	if items == nil {
		items = []types.AttentionItem{}
	}
	return items, nil
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

// ─── Search ───────────────────────────────────────────────────────────────────

func (a *App) GlobalSearch(query string) ([]types.SearchResult, error) {
	return search.Search(a.db, query)
}

// ─── Graph ────────────────────────────────────────────────────────────────────

func (a *App) GetResourceRelationships(nodeType, nodeId string) (types.GraphData, error) {
	// Frontend passes type and ID separately; compose the prefixed key
	prefixedID := nodeType + ":" + nodeId
	return graph.GetRelationships(a.db, prefixedID)
}

// ─── Sync ─────────────────────────────────────────────────────────────────────

func (a *App) StartBackgroundSync() error {
	return a.syncer.Start(a.ctx)
}

func (a *App) SyncNow() error {
	return a.syncer.Start(a.ctx)
}

// SyncCategories runs a targeted sync for specific data categories.
func (a *App) SyncCategories(categories []string) error {
	return a.syncer.SyncCategories(a.ctx, categories)
}

// SyncInstance refreshes patch data for a single instance.
func (a *App) SyncInstance(instanceID string) error {
	return a.syncer.SyncInstance(a.ctx, instanceID)
}

func (a *App) GetLastSynced() (*string, error) {
	val := a.db.GetSetting("last_synced_at")
	if val == "" {
		return nil, nil
	}
	return &val, nil
}

func (a *App) GetSyncInterval() (int, error) {
	return a.db.GetSettingInt("sync_interval_secs", 300), nil
}

func (a *App) SetSyncInterval(seconds int) error {
	return a.db.SetSettingInt("sync_interval_secs", seconds)
}

func (a *App) GetAttentionConfig() (types.AttentionConfig, error) {
	raw := a.db.GetSetting("attention_config")
	if raw == "" {
		return types.DefaultAttentionConfig(), nil
	}
	var cfg types.AttentionConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return types.DefaultAttentionConfig(), nil
	}
	return cfg, nil
}

func (a *App) SetAttentionConfig(cfg types.AttentionConfig) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return a.db.SetSetting("attention_config", string(data))
}

// ─── Live Monitor ─────────────────────────────────────────────────────────────

func (a *App) StartPatchMonitor(windowId string) error {
	// Gate all monitoring — demo or live — through the gateway
	if err := a.gateway.Check("SSM", "DescribeMaintenanceWindowExecutions"); err != nil {
		a.emitApiCall("SSM", "DescribeMaintenanceWindowExecutions", false)
		a.gateway.LogAudit("SSM", "DescribeMaintenanceWindowExecutions", false, windowId)
		return err
	}
	a.emitApiCall("SSM", "DescribeMaintenanceWindowExecutions", true)
	a.gateway.LogAudit("SSM", "DescribeMaintenanceWindowExecutions", true, windowId)

	if a.db.GetSetting("demo_mode") == "true" {
		return a.startDemoMonitor(windowId)
	}
	return a.monitor.Start(a.ctx, windowId)
}

func (a *App) startDemoMonitor(windowId string) error {
	// Emit after a brief delay so the frontend has set monitoring=true and is listening
	go func() {
		time.Sleep(200 * time.Millisecond)

		execs, _ := a.db.GetWindowExecutions(windowId)
		if len(execs) == 0 {
			runtime.EventsEmit(a.ctx, "patch-run-status", map[string]interface{}{
				"state":             "idle",
				"window_id":         windowId,
				"execution_id":      "",
				"message":           "No executions found",
				"timestamp":         "",
				"instance_statuses": []interface{}{},
			})
			return
		}

		// Find an IN_PROGRESS execution, or use most recent
		var exec *types.ExecutionRecord
		for i := range execs {
			if execs[i].Status == "IN_PROGRESS" {
				exec = &execs[i]
				break
			}
		}
		if exec == nil {
			exec = &execs[0]
		}

		// Get task invocations for this execution
		invocations, _ := a.db.GetTaskInvocations(exec.WindowExecutionID)
		statuses := make([]map[string]interface{}, 0, len(invocations))
		for _, inv := range invocations {
			inst, _ := a.db.GetInstance(inv.InstanceID)
			name := inv.InstanceID
			if inst != nil && inst.Name != "" {
				name = inst.Name
			}
			statuses = append(statuses, map[string]interface{}{
				"instance_id":   inv.InstanceID,
				"instance_name": name,
				"status":        inv.Status,
				"detail":        inv.StatusDetail,
			})
		}

		state := "polling"
		if exec.Status == "IN_PROGRESS" {
			state = "running"
		} else if exec.Status == "SUCCESS" || exec.Status == "FAILED" {
			state = "completed"
		}

		runtime.EventsEmit(a.ctx, "patch-run-status", map[string]interface{}{
			"state":             state,
			"window_id":         windowId,
			"execution_id":      exec.WindowExecutionID,
			"message":           "Execution: " + exec.Status,
			"timestamp":         exec.StartTime,
			"instance_statuses": statuses,
		})
	}()
	return nil
}

func (a *App) StopPatchMonitor() error {
	a.monitor.Stop()
	return nil
}

func (a *App) IsMonitorActive() bool {
	return a.monitor.IsActive()
}

// ─── Demo Mode ────────────────────────────────────────────────────────────────

func (a *App) EnableDemoMode() error {
	if err := demo.SeedDemoData(a.db); err != nil {
		return err
	}
	a.db.SetSetting("demo_mode", "true")
	// Simulate a sync event for the frontend
	runtime.EventsEmit(a.ctx, "sync-status", map[string]interface{}{
		"state":       "done",
		"message":     "Demo data loaded",
		"last_synced": "",
		"progress":    "7/7 — Done",
	})
	return nil
}

func (a *App) DisableDemoMode() error {
	demo.ClearDemoData(a.db)
	a.db.SetSetting("demo_mode", "false")
	return nil
}

func (a *App) IsDemoMode() (bool, error) {
	return a.db.GetSetting("demo_mode") == "true", nil
}

// ─── Gateway ──────────────────────────────────────────────────────────────────

func (a *App) GetAllowedActions() (gateway.AllowedActions, error) {
	return a.gateway.GetConfig(), nil
}

func (a *App) ReloadAllowedActions() (gateway.AllowedActions, error) {
	if err := a.gateway.Reload(); err != nil {
		return gateway.AllowedActions{}, err
	}
	return a.gateway.GetConfig(), nil
}

func (a *App) GetAllPossibleActions() []gateway.Action {
	return gateway.AllPossibleActions()
}

func (a *App) ToggleAction(service, action string, enabled bool) (gateway.AllowedActions, error) {
	if err := a.gateway.Toggle(service, action, enabled); err != nil {
		return gateway.AllowedActions{}, err
	}
	return a.gateway.GetConfig(), nil
}

func (a *App) GetGatewayAuditLog(limit int) ([]gateway.AuditEntry, error) {
	return a.gateway.GetAuditLog(limit)
}

// demoTaskParameters returns realistic fake parameters for demo mode tasks.
func demoTaskParameters(taskId string) map[string][]string {
	switch taskId {
	case "wt-prod-001":
		return map[string][]string{
			"commands": {
				"Write-Host 'Starting pre-patch checks...'",
				"$services = @('W3SVC','MSSQLSERVER','AppPool')",
				"foreach ($svc in $services) {",
				"  $s = Get-Service -Name $svc -ErrorAction SilentlyContinue",
				"  if ($s -and $s.Status -ne 'Running') {",
				"    Write-Error \"FAIL: Service $svc is not running\"",
				"    exit 1",
				"  }",
				"}",
				"$disk = Get-WmiObject Win32_LogicalDisk -Filter \"DeviceID='C:'\"",
				"$freeGB = [math]::Round($disk.FreeSpace/1GB, 2)",
				"if ($freeGB -lt 5) {",
				"  Write-Error \"FAIL: Only ${freeGB}GB free on C: (need 5GB minimum)\"",
				"  exit 1",
				"}",
				"Write-Host \"Pre-checks passed. Free disk: ${freeGB}GB\"",
			},
			"workingDirectory":       {""},
			"executionTimeout":       {"600"},
		}
	case "wt-prod-002":
		return map[string][]string{
			"commands": {
				"Write-Host 'Validating connectivity...'",
				"$endpoints = @('wsus.internal.corp:8530','dc01.internal.corp:389')",
				"foreach ($ep in $endpoints) {",
				"  $parts = $ep -split ':'",
				"  $result = Test-NetConnection -ComputerName $parts[0] -Port $parts[1] -WarningAction SilentlyContinue",
				"  if (-not $result.TcpTestSucceeded) {",
				"    Write-Error \"FAIL: Cannot reach $ep\"",
				"    exit 1",
				"  }",
				"}",
				"Write-Host 'All connectivity checks passed'",
			},
			"workingDirectory":       {""},
			"executionTimeout":       {"300"},
		}
	case "wt-prod-003":
		return map[string][]string{
			"Operation":              {"Install"},
			"RebootOption":           {"RebootIfNeeded"},
			"BaselineOverride":       {""},
			"InstallOverrideList":    {""},
		}
	case "wt-prod-004":
		return map[string][]string{
			"commands": {
				"Write-Host 'Running post-patch validation...'",
				"$services = @('W3SVC','MSSQLSERVER','AppPool')",
				"$failed = @()",
				"foreach ($svc in $services) {",
				"  $s = Get-Service -Name $svc -ErrorAction SilentlyContinue",
				"  if ($s -and $s.Status -ne 'Running') {",
				"    Write-Warning \"Service $svc is not running, attempting start...\"",
				"    Start-Service -Name $svc -ErrorAction SilentlyContinue",
				"    Start-Sleep -Seconds 10",
				"    $s = Get-Service -Name $svc",
				"    if ($s.Status -ne 'Running') { $failed += $svc }",
				"  }",
				"}",
				"if ($failed.Count -gt 0) {",
				"  Write-Error \"FAIL: Services did not start: $($failed -join ', ')\"",
				"  exit 1",
				"}",
				"Write-Host 'All services verified running'",
			},
			"workingDirectory":       {""},
			"executionTimeout":       {"600"},
		}
	case "wt-prod-005":
		return map[string][]string{
			"commands": {
				"Write-Host 'Generating patch report...'",
				"$session = [Microsoft.Update.Session]::new()",
				"$searcher = $session.CreateUpdateSearcher()",
				"$history = $searcher.GetTotalHistoryCount()",
				"$results = $searcher.QueryHistory(0, 20)",
				"$results | Select-Object Date, Title, ResultCode |",
				"  Format-Table -AutoSize | Out-String | Write-Host",
				"Write-Host 'Patch cycle complete.'",
			},
			"workingDirectory":       {""},
			"executionTimeout":       {"300"},
		}
	case "wt-prod-006":
		return map[string][]string{
			"executionTimeout":       {"3600"},
		}
	case "wt-stag-001":
		return map[string][]string{
			"commands": {
				"#!/bin/bash",
				"echo 'Pre-patch health check...'",
				"df -h / | awk 'NR==2{if($5+0 > 85) {print \"FAIL: Disk usage \"$5; exit 1}}'",
				"systemctl is-active httpd || { echo 'FAIL: httpd not running'; exit 1; }",
				"echo 'Pre-checks passed'",
			},
			"workingDirectory":       {""},
			"executionTimeout":       {"300"},
		}
	case "wt-stag-002":
		return map[string][]string{
			"Operation":              {"Install"},
			"RebootOption":           {"NoReboot"},
		}
	case "wt-stag-003":
		return map[string][]string{
			"commands": {
				"#!/bin/bash",
				"echo 'Post-patch validation...'",
				"systemctl is-active httpd || { echo 'FAIL: httpd not running'; exit 1; }",
				"curl -sf http://localhost/health || { echo 'FAIL: health check failed'; exit 1; }",
				"echo 'All post-checks passed'",
			},
			"workingDirectory":       {""},
			"executionTimeout":       {"300"},
		}
	case "wt-dev-001":
		return map[string][]string{
			"Operation":              {"Install"},
			"RebootOption":           {"RebootIfNeeded"},
		}
	default:
		return map[string][]string{}
	}
}

