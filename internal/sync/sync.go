// Package sync implements the background data sync from AWS to local SQLite cache.
// All AWS API calls in this package go through the gateway — if an action is blocked,
// that sync step is skipped (not aborted).
package sync

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/aws/aws-sdk-go-v2/service/resourcegroups"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	ssmtypes "github.com/aws/aws-sdk-go-v2/service/ssm/types"

	"gopkg.in/yaml.v3"

	awsclient "patchops/internal/aws"
	"patchops/internal/database"
	"patchops/internal/gateway"
	"patchops/internal/types"
)

// EmitFunc is used to send events to the frontend.
type EmitFunc func(event string, data interface{})

// Syncer handles background AWS data synchronization.
type Syncer struct {
	db      *database.DB
	aws     *awsclient.Client
	gateway *gateway.Gateway
	emit    EmitFunc
	mu      sync.Mutex
	running bool
}

// New creates a new Syncer.
func New(db *database.DB, aws *awsclient.Client, gw *gateway.Gateway, emit EmitFunc) *Syncer {
	return &Syncer{
		db:      db,
		aws:     aws,
		gateway: gw,
		emit:    emit,
	}
}

// Start kicks off a full background sync. Non-blocking — runs in a goroutine.
func (s *Syncer) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return nil
	}
	if !s.aws.IsConfigured() {
		s.mu.Unlock()
		return fmt.Errorf("AWS not configured")
	}
	s.running = true
	s.mu.Unlock()

	go func() {
		defer func() {
			s.mu.Lock()
			s.running = false
			s.mu.Unlock()
		}()
		s.runFullSync(ctx)
	}()

	return nil
}

// SyncCategories runs a targeted sync for specific data categories.
// Valid categories: instances, compliance, patches, baselines, windows, executions, resource_groups.
func (s *Syncer) SyncCategories(ctx context.Context, categories []string) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return fmt.Errorf("sync already in progress")
	}
	if !s.aws.IsConfigured() {
		s.mu.Unlock()
		return fmt.Errorf("AWS not configured")
	}
	s.running = true
	s.mu.Unlock()

	go func() {
		defer func() {
			s.mu.Lock()
			s.running = false
			s.mu.Unlock()
		}()
		s.runTargetedSync(ctx, categories)
	}()

	return nil
}

func (s *Syncer) runTargetedSync(ctx context.Context, categories []string) {
	catSet := make(map[string]bool, len(categories))
	for _, c := range categories {
		catSet[c] = true
	}

	total := len(categories)
	step := 0
	var synced []string

	if catSet["instances"] {
		step++
		s.emitStatus("syncing", "Refreshing...", "", fmt.Sprintf("%d/%d — Fetching instances...", step, total))
		if s.gateway.CheckAndReport("SSM", "DescribeInstanceInformation") {
			s.emitApiCall("SSM", "DescribeInstanceInformation", true)
			s.syncInstances(ctx)
		}
		if s.gateway.CheckAndReport("EC2", "DescribeInstances") {
			s.emitApiCall("EC2", "DescribeInstances", true)
			s.syncEC2Instances(ctx)
		}
		synced = append(synced, "instances")
	}

	if catSet["compliance"] {
		step++
		s.emitStatus("syncing", "Refreshing...", "", fmt.Sprintf("%d/%d — Fetching patch compliance...", step, total))
		if s.gateway.CheckAndReport("SSM", "DescribeInstancePatchStates") {
			s.emitApiCall("SSM", "DescribeInstancePatchStates", true)
			s.syncPatchStates(ctx)
		}
		synced = append(synced, "compliance")
	}

	if catSet["patches"] {
		step++
		s.emitStatus("syncing", "Refreshing...", "", fmt.Sprintf("%d/%d — Fetching patch details...", step, total))
		if s.gateway.CheckAndReport("SSM", "DescribeInstancePatches") {
			s.emitApiCall("SSM", "DescribeInstancePatches", true)
			s.syncInstancePatches(ctx)
		}
		synced = append(synced, "patches")
	}

	if catSet["baselines"] {
		step++
		s.emitStatus("syncing", "Refreshing...", "", fmt.Sprintf("%d/%d — Fetching baselines...", step, total))
		if s.gateway.CheckAndReport("SSM", "DescribePatchBaselines") {
			s.emitApiCall("SSM", "DescribePatchBaselines", true)
			s.syncBaselines(ctx)
		}
		synced = append(synced, "baselines")
	}

	if catSet["windows"] {
		step++
		s.emitStatus("syncing", "Refreshing...", "", fmt.Sprintf("%d/%d — Fetching maintenance windows...", step, total))
		if s.gateway.CheckAndReport("SSM", "DescribeMaintenanceWindows") {
			s.emitApiCall("SSM", "DescribeMaintenanceWindows", true)
			s.syncMaintenanceWindows(ctx)
		}
		synced = append(synced, "windows")
	}

	if catSet["executions"] {
		step++
		s.emitStatus("syncing", "Refreshing...", "", fmt.Sprintf("%d/%d — Fetching execution tasks...", step, total))
		if s.gateway.CheckAndReport("SSM", "DescribeMaintenanceWindowExecutionTasks") {
			s.emitApiCall("SSM", "DescribeMaintenanceWindowExecutionTasks", true)
			s.syncExecutionTaskHierarchy(ctx)
		}
		synced = append(synced, "executions")
	}

	if catSet["resource_groups"] {
		step++
		s.emitStatus("syncing", "Refreshing...", "", fmt.Sprintf("%d/%d — Fetching resource groups...", step, total))
		if s.gateway.CheckAndReport("ResourceGroups", "ListGroups") {
			s.emitApiCall("ResourceGroups", "ListGroups", true)
			s.syncResourceGroups(ctx)
		}
		synced = append(synced, "resource_groups")
	}
	if catSet["documents"] {
		step++
		s.emitStatus("syncing", "Refreshing...", "", fmt.Sprintf("%d/%d — Fetching SSM documents...", step, total))
		if s.gateway.CheckAndReport("SSM", "ListDocuments") {
			s.emitApiCall("SSM", "ListDocuments", true)
			s.syncSSMDocuments(ctx)
			s.syncMWReferencedDocuments(ctx)
			s.syncDistributorPackageDocs(ctx)
		}
		synced = append(synced, "documents")
	}

	if catSet["inventory"] {
		step++
		s.emitStatus("syncing", "Refreshing...", "", fmt.Sprintf("%d/%d — Fetching application inventory...", step, total))
		if s.gateway.CheckAndReport("SSM", "ListInventoryEntries") {
			s.emitApiCall("SSM", "ListInventoryEntries", true)
			s.syncInventory(ctx)
		}
		synced = append(synced, "inventory")
	}

	now := time.Now().UTC().Format(time.RFC3339)
	s.emit("sync-status", map[string]interface{}{
		"state":       "done",
		"sync_type":   "targeted",
		"message":     "Refresh complete",
		"last_synced": now,
		"progress":    fmt.Sprintf("%d/%d — Done", total, total),
		"synced":      synced,
	})
}

func (s *Syncer) emitStatus(state, message, lastSynced, progress string) {
	s.emit("sync-status", map[string]interface{}{
		"state":       state,
		"message":     message,
		"last_synced": lastSynced,
		"progress":    progress,
	})
}

func (s *Syncer) runFullSync(ctx context.Context) {
	totalSteps := 11
	step := 0
	var synced []string // tracks which data categories were updated

	// ─── 1. Instances ───────────────────────────────────────────
	step++
	s.emitStatus("syncing", "Syncing...", "", fmt.Sprintf("%d/%d — Fetching instances...", step, totalSteps))

	if s.gateway.CheckAndReport("SSM", "DescribeInstanceInformation") {
		s.gateway.LogAudit("SSM", "DescribeInstanceInformation", true, "sync")
		s.emitApiCall("SSM", "DescribeInstanceInformation", true)
		s.syncInstances(ctx)
		synced = append(synced, "instances")
	} else {
		s.gateway.LogAudit("SSM", "DescribeInstanceInformation", false, "sync")
		s.emitApiCall("SSM", "DescribeInstanceInformation", false)
	}

	// ─── 2. All EC2 instances (including non-SSM) ──────────────
	step++
	s.emitStatus("syncing", "Syncing...", "", fmt.Sprintf("%d/%d — Discovering all EC2 instances...", step, totalSteps))

	if s.gateway.CheckAndReport("EC2", "DescribeInstances") {
		s.gateway.LogAudit("EC2", "DescribeInstances", true, "sync")
		s.emitApiCall("EC2", "DescribeInstances", true)
		s.syncEC2Instances(ctx)
		synced = append(synced, "instances")
	} else {
		s.gateway.LogAudit("EC2", "DescribeInstances", false, "sync")
		s.emitApiCall("EC2", "DescribeInstances", false)
	}

	// ─── 3. Patch states ────────────────────────────────────────
	step++
	s.emitStatus("syncing", "Syncing...", "", fmt.Sprintf("%d/%d — Fetching patch compliance...", step, totalSteps))

	if s.gateway.CheckAndReport("SSM", "DescribeInstancePatchStates") {
		s.gateway.LogAudit("SSM", "DescribeInstancePatchStates", true, "sync")
		s.emitApiCall("SSM", "DescribeInstancePatchStates", true)
		s.syncPatchStates(ctx)
		synced = append(synced, "compliance")
	} else {
		s.gateway.LogAudit("SSM", "DescribeInstancePatchStates", false, "sync")
		s.emitApiCall("SSM", "DescribeInstancePatchStates", false)
	}

	// ─── 4. Individual patches per instance ─────────────────────
	step++
	s.emitStatus("syncing", "Syncing...", "", fmt.Sprintf("%d/%d — Fetching patch details...", step, totalSteps))

	if s.gateway.CheckAndReport("SSM", "DescribeInstancePatches") {
		s.gateway.LogAudit("SSM", "DescribeInstancePatches", true, "sync")
		s.emitApiCall("SSM", "DescribeInstancePatches", true)
		s.syncInstancePatches(ctx)
		synced = append(synced, "patches")
	} else {
		s.gateway.LogAudit("SSM", "DescribeInstancePatches", false, "sync")
		s.emitApiCall("SSM", "DescribeInstancePatches", false)
	}

	// ─── 5. Baselines ───────────────────────────────────────────
	step++
	s.emitStatus("syncing", "Syncing...", "", fmt.Sprintf("%d/%d — Fetching baselines...", step, totalSteps))

	if s.gateway.CheckAndReport("SSM", "DescribePatchBaselines") {
		s.gateway.LogAudit("SSM", "DescribePatchBaselines", true, "sync")
		s.emitApiCall("SSM", "DescribePatchBaselines", true)
		s.syncBaselines(ctx)
		synced = append(synced, "baselines")
	} else {
		s.gateway.LogAudit("SSM", "DescribePatchBaselines", false, "sync")
		s.emitApiCall("SSM", "DescribePatchBaselines", false)
	}

	// ─── 6. Maintenance windows ─────────────────────────────────
	step++
	s.emitStatus("syncing", "Syncing...", "", fmt.Sprintf("%d/%d — Fetching maintenance windows...", step, totalSteps))

	if s.gateway.CheckAndReport("SSM", "DescribeMaintenanceWindows") {
		s.gateway.LogAudit("SSM", "DescribeMaintenanceWindows", true, "sync")
		s.emitApiCall("SSM", "DescribeMaintenanceWindows", true)
		s.syncMaintenanceWindows(ctx)
		synced = append(synced, "windows")
	} else {
		s.gateway.LogAudit("SSM", "DescribeMaintenanceWindows", false, "sync")
		s.emitApiCall("SSM", "DescribeMaintenanceWindows", false)
	}

	// ─── 7. Execution task hierarchy (tasks + invocations per execution) ────
	step++
	s.emitStatus("syncing", "Syncing...", "", fmt.Sprintf("%d/%d — Fetching execution tasks...", step, totalSteps))

	if s.gateway.CheckAndReport("SSM", "DescribeMaintenanceWindowExecutionTasks") {
		s.gateway.LogAudit("SSM", "DescribeMaintenanceWindowExecutionTasks", true, "sync")
		s.emitApiCall("SSM", "DescribeMaintenanceWindowExecutionTasks", true)
		s.syncExecutionTaskHierarchy(ctx)
		synced = append(synced, "executions")
	} else {
		s.gateway.LogAudit("SSM", "DescribeMaintenanceWindowExecutionTasks", false, "sync")
		s.emitApiCall("SSM", "DescribeMaintenanceWindowExecutionTasks", false)
	}

	// ─── 8. Resource groups ─────────────────────────────────────
	step++
	s.emitStatus("syncing", "Syncing...", "", fmt.Sprintf("%d/%d — Fetching resource groups...", step, totalSteps))

	if s.gateway.CheckAndReport("ResourceGroups", "ListGroups") {
		s.gateway.LogAudit("ResourceGroups", "ListGroups", true, "sync")
		s.emitApiCall("ResourceGroups", "ListGroups", true)
		s.syncResourceGroups(ctx)
		synced = append(synced, "resource_groups")
	} else {
		s.gateway.LogAudit("ResourceGroups", "ListGroups", false, "sync")
		s.emitApiCall("ResourceGroups", "ListGroups", false)
	}

	// ─── 9. SSM Documents ──────────────────────────────────────
	step++
	s.emitStatus("syncing", "Syncing...", "", fmt.Sprintf("%d/%d — Fetching SSM documents...", step, totalSteps))

	if s.gateway.CheckAndReport("SSM", "ListDocuments") {
		s.gateway.LogAudit("SSM", "ListDocuments", true, "sync")
		s.emitApiCall("SSM", "ListDocuments", true)
		s.syncSSMDocuments(ctx)
		s.syncMWReferencedDocuments(ctx)
		s.syncDistributorPackageDocs(ctx)
		synced = append(synced, "documents")
	} else {
		s.gateway.LogAudit("SSM", "ListDocuments", false, "sync")
		s.emitApiCall("SSM", "ListDocuments", false)
	}

	// ─── 10. Inventory ────────────────────────────────────────────
	step++
	s.emitStatus("syncing", "Syncing...", "", fmt.Sprintf("%d/%d — Fetching application inventory...", step, totalSteps))

	if s.gateway.CheckAndReport("SSM", "ListInventoryEntries") {
		s.gateway.LogAudit("SSM", "ListInventoryEntries", true, "sync")
		s.emitApiCall("SSM", "ListInventoryEntries", true)
		s.syncInventory(ctx)
		synced = append(synced, "inventory")
	} else {
		s.gateway.LogAudit("SSM", "ListInventoryEntries", false, "sync")
		s.emitApiCall("SSM", "ListInventoryEntries", false)
	}

	// ─── 11. Done ───────────────────────────────────────────────
	step++
	now := time.Now().UTC().Format(time.RFC3339)
	s.db.SetSetting("last_synced_at", now)
	s.emit("sync-status", map[string]interface{}{
		"state":       "done",
		"sync_type":   "bulk",
		"message":     "Sync complete",
		"last_synced": now,
		"progress":    fmt.Sprintf("%d/%d — Done", step, totalSteps),
		"synced":      synced,
	})
}

func (s *Syncer) emitApiCall(service, action string, allowed bool) {
	s.emit("api-call", map[string]interface{}{
		"service": service,
		"action":  action,
		"allowed": allowed,
	})
}

func (s *Syncer) emitApiCallDetail(service, action string, allowed bool, detail string) {
	s.emit("api-call", map[string]interface{}{
		"service": service,
		"action":  action,
		"allowed": allowed,
		"detail":  detail,
	})
}

func (s *Syncer) logSyncErr(service, action string, err error) {
	msg := fmt.Sprintf("%s:%s failed: %v", service, action, err)
	fmt.Println("[sync]", msg)
	s.emit("sync-error", map[string]interface{}{
		"service": service,
		"action":  action,
		"error":   err.Error(),
	})
}

func (s *Syncer) syncInstances(ctx context.Context) {
	var nextToken *string
	for {
		input := &ssm.DescribeInstanceInformationInput{NextToken: nextToken}
		result, err := s.aws.SSM().DescribeInstanceInformation(ctx, input)
		if err != nil {
			s.logSyncErr("SSM", "DescribeInstanceInformation", err)
			break
		}
		for _, inst := range result.InstanceInformationList {
			mi := &types.ManagedInstance{
				InstanceID:      derefStr(inst.InstanceId),
				Platform:        string(inst.PlatformType),
				PlatformName:    derefStr(inst.PlatformName),
				PlatformVersion: derefStr(inst.PlatformVersion),
				IPAddress:       derefStr(inst.IPAddress),
				PingStatus:      string(inst.PingStatus),
				AgentVersion:    derefStr(inst.AgentVersion),
			}
			if inst.LastPingDateTime != nil {
				mi.LastPing = inst.LastPingDateTime.Format(time.RFC3339)
			}
			s.db.UpsertInstance(mi)
		}
		nextToken = result.NextToken
		if nextToken == nil {
			break
		}
	}
}

func (s *Syncer) syncEC2Instances(ctx context.Context) {
	var nextToken *string
	for {
		input := &ec2.DescribeInstancesInput{NextToken: nextToken}
		result, err := s.aws.EC2().DescribeInstances(ctx, input)
		if err != nil {
			s.logSyncErr("EC2", "DescribeInstances", err)
			break
		}
		for _, res := range result.Reservations {
			for _, inst := range res.Instances {
				if inst.State != nil && inst.State.Name == ec2types.InstanceStateNameTerminated {
					continue
				}
				id := derefStr(inst.InstanceId)
				name := ""
				for _, tag := range inst.Tags {
					if derefStr(tag.Key) == "Name" {
						name = derefStr(tag.Value)
						break
					}
				}
				ip := derefStr(inst.PrivateIpAddress)
				state := ""
				if inst.State != nil {
					state = string(inst.State.Name)
				}
				launchTime := ""
				if inst.LaunchTime != nil {
					launchTime = inst.LaunchTime.Format(time.RFC3339)
				}
				instanceType := string(inst.InstanceType)
				platform := "Linux"
				if inst.Platform == ec2types.PlatformValuesWindows {
					platform = "Windows"
				} else if pd := derefStr(inst.PlatformDetails); pd != "" {
					// PlatformDetails is always populated (even for stopped instances)
					if strings.Contains(strings.ToLower(pd), "windows") {
						platform = "Windows"
					}
				}
				s.db.UpsertInstanceFromEC2(id, name, ip, state, launchTime, instanceType, platform)
			}
		}
		nextToken = result.NextToken
		if nextToken == nil {
			break
		}
	}
}

func (s *Syncer) syncPatchStates(ctx context.Context) {
	instances, _ := s.db.GetAllInstances()
	ids := make([]string, len(instances))
	for i, inst := range instances {
		ids[i] = inst.InstanceID
	}
	if len(ids) == 0 {
		return
	}

	var nextToken *string
	for {
		input := &ssm.DescribeInstancePatchStatesInput{
			InstanceIds: ids,
			NextToken:   nextToken,
		}
		result, err := s.aws.SSM().DescribeInstancePatchStates(ctx, input)
		if err != nil {
			s.logSyncErr("SSM", "DescribeInstancePatchStates", err)
			break
		}
		for _, ps := range result.InstancePatchStates {
			id := derefStr(ps.InstanceId)
			missing := int(ps.MissingCount)
			failed := int(ps.FailedCount)
			installed := int(ps.InstalledCount)
			status := "COMPLIANT"
			if missing > 0 || failed > 0 {
				status = "NON_COMPLIANT"
			}
			instName := ""
			for _, inst := range instances {
				if inst.InstanceID == id {
					instName = inst.Name
					break
				}
			}
			critCount := 0
			if ps.CriticalNonCompliantCount != nil {
				critCount = int(*ps.CriticalNonCompliantCount)
			}
			highCount := 0
			if ps.SecurityNonCompliantCount != nil {
				highCount = int(*ps.SecurityNonCompliantCount)
			}
			var lastScan *string
			if ps.OperationEndTime != nil {
				t := ps.OperationEndTime.Format("2006-01-02T15:04:05Z")
				lastScan = &t
			}
			s.db.UpsertPatchState(&types.PatchComplianceItem{
				InstanceID:       id,
				InstanceName:     instName,
				BaselineID:       derefStr(ps.BaselineId),
				ComplianceStatus: status,
				InstalledCount:   installed,
				MissingCount:     missing,
				FailedCount:      failed,
				LastScanTime:     lastScan,
				SeverityCounts: types.SeverityCounts{
					Critical: critCount,
					High:     highCount,
				},
			})
		}
		nextToken = result.NextToken
		if nextToken == nil {
			break
		}
	}
}

func (s *Syncer) syncBaselines(ctx context.Context) {
	var nextToken *string
	for {
		input := &ssm.DescribePatchBaselinesInput{NextToken: nextToken}
		result, err := s.aws.SSM().DescribePatchBaselines(ctx, input)
		if err != nil {
			s.logSyncErr("SSM", "DescribePatchBaselines", err)
			break
		}
		for _, bl := range result.BaselineIdentities {
			blID := derefStr(bl.BaselineId)
			// AWS-owned baselines return full ARN; extract just the pb-xxx ID
			if idx := strings.LastIndex(blID, "/"); idx >= 0 {
				blID = blID[idx+1:]
			}
			s.db.UpsertBaseline(&types.PatchBaseline{
				BaselineID:      blID,
				Name:            derefStr(bl.BaselineName),
				OperatingSystem: string(bl.OperatingSystem),
				Description:     derefStr(bl.BaselineDescription),
				IsDefault:       bl.DefaultBaseline,
			})
		}
		nextToken = result.NextToken
		if nextToken == nil {
			break
		}
	}
}

func (s *Syncer) syncSSMDocuments(ctx context.Context) {
	var nextToken *string
	for {
		input := &ssm.ListDocumentsInput{
			NextToken: nextToken,
			Filters: []ssmtypes.DocumentKeyValuesFilter{
				{Key: aws.String("Owner"), Values: []string{"Self"}},
			},
		}
		result, err := s.aws.SSM().ListDocuments(ctx, input)
		if err != nil {
			s.logSyncErr("SSM", "ListDocuments", err)
			break
		}
		for _, di := range result.DocumentIdentifiers {
			docName := derefStr(di.Name)
			if docName == "" {
				continue
			}

			// Fetch metadata
			desc, err := s.aws.SSM().DescribeDocument(ctx, &ssm.DescribeDocumentInput{Name: &docName})
			if err != nil {
				s.logSyncErr("SSM", "DescribeDocument", err)
				continue
			}

			// Fetch content
			var content string
			getResult, err := s.aws.SSM().GetDocument(ctx, &ssm.GetDocumentInput{Name: &docName, DocumentFormat: ssmtypes.DocumentFormatYaml})
			if err != nil {
				s.logSyncErr("SSM", "GetDocument", err)
			} else {
				content = derefStr(getResult.Content)
			}

			d := desc.Document
			platforms := "[]"
			if len(d.PlatformTypes) > 0 {
				parts := make([]string, len(d.PlatformTypes))
				for i, p := range d.PlatformTypes {
					parts[i] = `"` + string(p) + `"`
				}
				platforms = "[" + strings.Join(parts, ",") + "]"
			}

			doc := types.SSMDocumentDetail{
				SSMDocument: types.SSMDocument{
					DocumentName:    docName,
					DocumentType:    string(d.DocumentType),
					DocumentFormat:  string(d.DocumentFormat),
					DocumentVersion: derefStr(d.DocumentVersion),
					SchemaVersion:   derefStr(d.SchemaVersion),
					Owner:           derefStr(d.Owner),
					Status:          string(d.Status),
					Description:     derefStr(d.Description),
					PlatformTypes:   platforms,
					TargetType:      derefStr(d.TargetType),
				},
				Content: content,
			}
			if d.CreatedDate != nil {
				doc.CreatedDate = d.CreatedDate.Format("2006-01-02T15:04:05Z")
			}
			s.db.UpsertSSMDocument(doc)
		}
		nextToken = result.NextToken
		if nextToken == nil {
			break
		}
	}
}

func (s *Syncer) syncMWReferencedDocuments(ctx context.Context) {
	names, err := s.db.GetDistinctTaskDocumentNames()
	if err != nil {
		s.logSyncErr("SSM", "GetDistinctTaskDocumentNames", err)
		return
	}

	seen := make(map[string]bool)
	for _, docName := range names {
		if seen[docName] || s.db.SSMDocumentExists(docName) {
			continue
		}
		seen[docName] = true

		if !s.gateway.CheckAndReport("SSM", "DescribeDocument") {
			continue
		}
		s.emitApiCall("SSM", "DescribeDocument", true)
		desc, err := s.aws.SSM().DescribeDocument(ctx, &ssm.DescribeDocumentInput{Name: &docName})
		if err != nil {
			s.logSyncErr("SSM", "DescribeDocument", err)
			continue
		}

		var content string
		if s.gateway.CheckAndReport("SSM", "GetDocument") {
			s.emitApiCall("SSM", "GetDocument", true)
			getResult, err := s.aws.SSM().GetDocument(ctx, &ssm.GetDocumentInput{
				Name:           &docName,
				DocumentFormat: ssmtypes.DocumentFormatYaml,
			})
			if err != nil {
				s.logSyncErr("SSM", "GetDocument", err)
			} else {
				content = derefStr(getResult.Content)
			}
		}

		d := desc.Document
		platforms := "[]"
		if len(d.PlatformTypes) > 0 {
			parts := make([]string, len(d.PlatformTypes))
			for i, p := range d.PlatformTypes {
				parts[i] = `"` + string(p) + `"`
			}
			platforms = "[" + strings.Join(parts, ",") + "]"
		}

		doc := types.SSMDocumentDetail{
			SSMDocument: types.SSMDocument{
				DocumentName:    docName,
				DocumentType:    string(d.DocumentType),
				DocumentFormat:  string(d.DocumentFormat),
				DocumentVersion: derefStr(d.DocumentVersion),
				SchemaVersion:   derefStr(d.SchemaVersion),
				Owner:           derefStr(d.Owner),
				Status:          string(d.Status),
				Description:     derefStr(d.Description),
				PlatformTypes:   platforms,
				TargetType:      derefStr(d.TargetType),
				Source:          "mw-referenced",
			},
			Content: content,
		}
		if d.CreatedDate != nil {
			doc.CreatedDate = d.CreatedDate.Format("2006-01-02T15:04:05Z")
		}
		s.db.UpsertMWReferencedDocument(doc)
	}
}

// syncDistributorPackageDocs fetches SSM documents for Distributor packages referenced
// in aws:configurePackage steps within cached MW-referenced documents. This lets us
// read the manifest "version" field to know the latest available software version.
func (s *Syncer) syncDistributorPackageDocs(ctx context.Context) {
	// Collect all unique package names from configurePackage steps in cached documents
	docSummaries, _ := s.db.GetAllSSMDocuments()
	seen := make(map[string]bool)
	var pkgNames []string
	for _, summary := range docSummaries {
		detail, err := s.db.GetSSMDocument(summary.DocumentName)
		if err != nil || detail == nil || detail.Content == "" {
			continue
		}
		content := strings.ReplaceAll(detail.Content, "\t", "  ")
		var parsed struct {
			MainSteps []struct {
				Action string `yaml:"action"`
				Inputs struct {
					Name string `yaml:"name"`
				} `yaml:"inputs"`
			} `yaml:"mainSteps"`
		}
		if err := yaml.Unmarshal([]byte(content), &parsed); err != nil {
			continue
		}
		for _, step := range parsed.MainSteps {
			if step.Action == "aws:configurePackage" && step.Inputs.Name != "" && !seen[step.Inputs.Name] {
				seen[step.Inputs.Name] = true
				pkgNames = append(pkgNames, step.Inputs.Name)
			}
		}
	}

	for _, pkgName := range pkgNames {
		if !s.gateway.CheckAndReport("SSM", "GetDocument") {
			continue
		}
		s.emitApiCall("SSM", "GetDocument", true)
		result, err := s.aws.SSM().GetDocument(ctx, &ssm.GetDocumentInput{
			Name:            aws.String(pkgName),
			DocumentVersion: aws.String("$LATEST"),
		})
		if err != nil {
			s.logSyncErr("SSM", "GetDocument", err)
			continue
		}
		content := derefStr(result.Content)
		doc := types.SSMDocumentDetail{
			SSMDocument: types.SSMDocument{
				DocumentName:    pkgName,
				DocumentType:    string(result.DocumentType),
				DocumentFormat:  string(result.DocumentFormat),
				DocumentVersion: derefStr(result.DocumentVersion),
				Owner:           "aws",
				Status:          "Active",
				Description:     fmt.Sprintf("Distributor package: %s", pkgName),
				PlatformTypes:   "[]",
				Source:          "mw-referenced",
			},
			Content: content,
		}
		s.db.UpsertMWReferencedDocument(doc)
	}
}

func (s *Syncer) syncMaintenanceWindows(ctx context.Context) {
	var windowIDs []string
	var nextToken *string

	for {
		input := &ssm.DescribeMaintenanceWindowsInput{NextToken: nextToken}
		result, err := s.aws.SSM().DescribeMaintenanceWindows(ctx, input)
		if err != nil {
			s.logSyncErr("SSM", "DescribeMaintenanceWindows", err)
			break
		}
		for _, w := range result.WindowIdentities {
			mw := &types.MaintenanceWindow{
				WindowID:      derefStr(w.WindowId),
				Name:          derefStr(w.Name),
				Schedule:      derefStr(w.Schedule),
				DurationHours: derefInt32(w.Duration),
				CutoffHours:   int(w.Cutoff),
				Enabled:       w.Enabled,
			}
			if w.NextExecutionTime != nil {
				s := *w.NextExecutionTime
				mw.NextExecutionTime = &s
			}
			windowIDs = append(windowIDs, mw.WindowID)
			s.db.UpsertMaintenanceWindow(mw)
		}
		nextToken = result.NextToken
		if nextToken == nil {
			break
		}
	}

	// Sync tasks and targets per window
	for _, wid := range windowIDs {
		if s.gateway.CheckAndReport("SSM", "DescribeMaintenanceWindowTasks") {
			s.emitApiCall("SSM", "DescribeMaintenanceWindowTasks", true)
			s.syncWindowTasks(ctx, wid)
		}
		if s.gateway.CheckAndReport("SSM", "DescribeMaintenanceWindowTargets") {
			s.emitApiCall("SSM", "DescribeMaintenanceWindowTargets", true)
			s.syncWindowTargets(ctx, wid)
		}
	}

	// Sync recent executions
	if s.gateway.CheckAndReport("SSM", "DescribeMaintenanceWindowExecutions") {
		s.emitApiCall("SSM", "DescribeMaintenanceWindowExecutions", true)
		for _, wid := range windowIDs {
			s.syncWindowExecutions(ctx, wid)
		}
	}
}

func (s *Syncer) syncWindowTasks(ctx context.Context, windowID string) {
	input := &ssm.DescribeMaintenanceWindowTasksInput{WindowId: &windowID}
	result, err := s.aws.SSM().DescribeMaintenanceWindowTasks(ctx, input)
	if err != nil {
		s.logSyncErr("SSM", "DescribeMaintenanceWindowTasks", err)
		return
	}
	for _, t := range result.Tasks {
		operation := ""
		taskID := derefStr(t.WindowTaskId)
		if taskID != "" && t.Type == ssmtypes.MaintenanceWindowTaskTypeRunCommand {
			// Try deprecated TaskParameters first (available on list response, no extra call)
			if tp, ok := t.TaskParameters["Operation"]; ok && len(tp.Values) > 0 {
				operation = tp.Values[0]
			}
			// Fall back to GetMaintenanceWindowTask for the full invocation parameters
			if operation == "" && s.gateway.CheckAndReport("SSM", "GetMaintenanceWindowTask") {
				getResult, getErr := s.aws.SSM().GetMaintenanceWindowTask(ctx, &ssm.GetMaintenanceWindowTaskInput{
					WindowId:     &windowID,
					WindowTaskId: &taskID,
				})
				if getErr != nil {
					s.logSyncErr("SSM", "GetMaintenanceWindowTask", fmt.Errorf("%s/%s: %w", windowID, taskID, getErr))
				} else {
					if getResult.TaskInvocationParameters != nil &&
						getResult.TaskInvocationParameters.RunCommand != nil {
						if ops, ok := getResult.TaskInvocationParameters.RunCommand.Parameters["Operation"]; ok && len(ops) > 0 {
							operation = ops[0]
						}
					}
					// Fall back to deprecated TaskParameters
					if operation == "" && getResult.TaskParameters != nil {
						if tp, ok := getResult.TaskParameters["Operation"]; ok && len(tp.Values) > 0 {
							operation = tp.Values[0]
						}
					}
				}
			}
		}
		s.db.UpsertWindowTask(&types.WindowTask{
			WindowTaskID:   taskID,
			WindowID:       windowID,
			Name:           derefStr(t.Name),
			TaskArn:        derefStr(t.TaskArn),
			TaskType:       string(t.Type),
			Operation:      operation,
			Priority:       int(t.Priority),
			MaxConcurrency: derefStr(t.MaxConcurrency),
			MaxErrors:      derefStr(t.MaxErrors),
		})
	}
}

func (s *Syncer) syncWindowTargets(ctx context.Context, windowID string) {
	input := &ssm.DescribeMaintenanceWindowTargetsInput{WindowId: &windowID}
	result, err := s.aws.SSM().DescribeMaintenanceWindowTargets(ctx, input)
	if err != nil {
		s.logSyncErr("SSM", "DescribeMaintenanceWindowTargets", err)
		return
	}
	for _, t := range result.Targets {
		var entries []types.TargetEntry
		for _, te := range t.Targets {
			entries = append(entries, types.TargetEntry{
				Key:    derefStr(te.Key),
				Values: te.Values,
			})
		}
		if entries == nil {
			entries = []types.TargetEntry{}
		}
		s.db.UpsertWindowTarget(&types.WindowTarget{
			WindowTargetID: derefStr(t.WindowTargetId),
			WindowID:       windowID,
			ResourceType:   string(t.ResourceType),
			Targets:        entries,
		})
	}
}

func (s *Syncer) syncWindowExecutions(ctx context.Context, windowID string) {
	maxResults := int32(10)
	input := &ssm.DescribeMaintenanceWindowExecutionsInput{
		WindowId:   &windowID,
		MaxResults: &maxResults,
	}
	result, err := s.aws.SSM().DescribeMaintenanceWindowExecutions(ctx, input)
	if err != nil {
		s.logSyncErr("SSM", "DescribeMaintenanceWindowExecutions", err)
		return
	}
	for _, ex := range result.WindowExecutions {
		execID := derefStr(ex.WindowExecutionId)
		record := &types.ExecutionRecord{
			WindowExecutionID: execID,
			WindowID:          windowID,
			Status:            string(ex.Status),
		}
		if ex.StartTime != nil {
			record.StartTime = ex.StartTime.Format(time.RFC3339)
		}
		if ex.EndTime != nil {
			t := ex.EndTime.Format(time.RFC3339)
			record.EndTime = &t
		}
		s.db.UpsertExecution(record)
	}
}

// syncExecutionTaskHierarchy walks the MW execution hierarchy:
//   Execution -> Tasks -> Task Invocations -> Command Invocations
// This replaces the old time-based matching approach with proper API linkage.
func (s *Syncer) syncExecutionTaskHierarchy(ctx context.Context) {
	allExecs, err := s.db.GetAllExecutionRecords()
	if err != nil {
		s.logSyncErr("SSM", "syncExecutionTaskHierarchy", err)
		return
	}

	canGetInvocations := s.gateway.CheckAndReport("SSM", "DescribeMaintenanceWindowExecutionTaskInvocations")
	canListCmdInvocations := s.gateway.CheckAndReport("SSM", "ListCommandInvocations")

	for i, exec := range allExecs {
		// Skip completed executions that already have tasks synced
		terminal := exec.Status == "SUCCESS" || exec.Status == "FAILED" ||
			exec.Status == "TIMED_OUT" || exec.Status == "CANCELLED"
		if terminal && database.HasCompletedExecutionTasks(s.db, exec.WindowExecutionID) {
			continue
		}

		if i > 0 {
			time.Sleep(200 * time.Millisecond)
		}

		// Step 1: Get all tasks for this execution
		execID := exec.WindowExecutionID
		taskResult, err := s.aws.SSM().DescribeMaintenanceWindowExecutionTasks(ctx, &ssm.DescribeMaintenanceWindowExecutionTasksInput{
			WindowExecutionId: &execID,
		})
		if err != nil {
			s.logSyncErr("SSM", "DescribeMaintenanceWindowExecutionTasks", err)
			continue
		}

		// Build execution tasks sorted by StartTime to determine priority order.
		// AWS runs MW tasks in priority order, so start time ordering = priority ordering.
		type execTaskEntry struct {
			identity  ssmtypes.MaintenanceWindowExecutionTaskIdentity
			startTime time.Time
		}
		var entries []execTaskEntry
		for _, task := range taskResult.WindowExecutionTaskIdentities {
			var st time.Time
			if task.StartTime != nil {
				st = *task.StartTime
			}
			entries = append(entries, execTaskEntry{identity: task, startTime: st})
		}
		sort.Slice(entries, func(i, j int) bool {
			return entries[i].startTime.Before(entries[j].startTime)
		})

		// Load window tasks (sorted by priority) to zip with execution tasks
		windowTasks, _ := s.db.GetWindowTasks(exec.WindowID)

		for idx, entry := range entries {
			task := entry.identity
			taskExecID := derefStr(task.TaskExecutionId)
			taskArn := derefStr(task.TaskArn)

			// Assign priority and name from window tasks by position
			priority := idx + 1
			if idx < len(windowTasks) {
				priority = windowTasks[idx].Priority
			}

			et := &types.ExecutionTask{
				TaskExecutionID: taskExecID,
				ExecutionID:     execID,
				TaskArn:         taskArn,
				TaskType:        string(task.TaskType),
				Status:          string(task.Status),
				Priority:        priority,
			}
			if task.StartTime != nil {
				et.StartTime = task.StartTime.Format(time.RFC3339)
			}
			if task.EndTime != nil {
				t := task.EndTime.Format(time.RFC3339)
				et.EndTime = &t
			}

			// Step 2: Get task invocations to extract CommandId
			if canGetInvocations {
				invResult, err := s.aws.SSM().DescribeMaintenanceWindowExecutionTaskInvocations(ctx, &ssm.DescribeMaintenanceWindowExecutionTaskInvocationsInput{
					WindowExecutionId: &execID,
					TaskId:            &taskExecID,
				})
				if err == nil && len(invResult.WindowExecutionTaskInvocationIdentities) > 0 {
					// The ExecutionId field on the invocation identity contains the CommandId
					// for RUN_COMMAND tasks (confirmed from AWS docs)
					firstInv := invResult.WindowExecutionTaskInvocationIdentities[0]
					if firstInv.ExecutionId != nil {
						et.CommandID = *firstInv.ExecutionId
					}
				}
			}

			s.db.UpsertExecutionTask(et)

			// Step 3: For RUN_COMMAND tasks with a CommandId, get per-instance results
			if et.CommandID != "" && canListCmdInvocations {
				s.syncCommandInvocationsForTask(ctx, et)
			}
		}
	}
}

// syncCommandInvocationsForTask fetches per-instance results for a specific command
// associated with an execution task.
func (s *Syncer) syncCommandInvocationsForTask(ctx context.Context, et *types.ExecutionTask) {
	var nextToken *string
	for {
		input := &ssm.ListCommandInvocationsInput{
			CommandId: &et.CommandID,
			NextToken: nextToken,
		}
		result, err := s.aws.SSM().ListCommandInvocations(ctx, input)
		if err != nil {
			s.logSyncErr("SSM", "ListCommandInvocations", err)
			break
		}
		for _, inv := range result.CommandInvocations {
			instanceID := derefStr(inv.InstanceId)
			commandID := derefStr(inv.CommandId)
			docName := derefStr(inv.DocumentName)

			ti := &types.TaskInvocation{
				InvocationID:    commandID + ":" + instanceID,
				InstanceID:      instanceID,
				CommandID:       commandID,
				TaskExecutionID: et.TaskExecutionID,
				DocumentName:    docName,
				Status:          string(inv.Status),
				StatusDetail:    derefStr(inv.StatusDetails),
				Output:          fmt.Sprintf("Document: %s", docName),
			}
			if inv.RequestedDateTime != nil {
				ti.StartTime = inv.RequestedDateTime.Format(time.RFC3339)
			}

			s.db.UpsertTaskInvocation(ti, et.ExecutionID)
		}
		nextToken = result.NextToken
		if nextToken == nil {
			break
		}
	}
}


func (s *Syncer) syncResourceGroups(ctx context.Context) {
	var nextToken *string
	for {
		result, err := s.aws.RG().ListGroups(ctx, &resourcegroups.ListGroupsInput{
			NextToken: nextToken,
		})
		if err != nil {
			s.logSyncErr("ResourceGroups", "ListGroups", err)
			return
		}
		for _, g := range result.GroupIdentifiers {
			name := derefStr(g.GroupName)
			description := ""

			// Fetch the group's resource query
			query := ""
			if s.gateway.CheckAndReport("ResourceGroups", "GetGroupQuery") {
				s.emitApiCall("ResourceGroups", "GetGroupQuery", true)
				qResult, qErr := s.aws.RG().GetGroupQuery(ctx, &resourcegroups.GetGroupQueryInput{Group: &name})
				if qErr != nil {
					s.logSyncErr("ResourceGroups", "GetGroupQuery", qErr)
				} else if qResult.GroupQuery != nil && qResult.GroupQuery.ResourceQuery != nil {
					query = derefStr(qResult.GroupQuery.ResourceQuery.Query)
				}
			}

			s.db.UpsertResourceGroup(name, description, query)

			// Get members
			if s.gateway.CheckAndReport("ResourceGroups", "ListGroupResources") {
				s.emitApiCall("ResourceGroups", "ListGroupResources", true)
				s.syncGroupMembers(ctx, name)
			}
		}
		nextToken = result.NextToken
		if nextToken == nil {
			break
		}
	}
}

func (s *Syncer) syncGroupMembers(ctx context.Context, groupName string) {
	var instanceIDs []string
	var nextToken *string
	for {
		input := &resourcegroups.ListGroupResourcesInput{
			Group:     &groupName,
			NextToken: nextToken,
		}
		result, err := s.aws.RG().ListGroupResources(ctx, input)
		if err != nil {
			s.logSyncErr("ResourceGroups", "ListGroupResources", err)
			break
		}
		for _, res := range result.Resources {
			if res.Identifier != nil && res.Identifier.ResourceArn != nil {
				id := splitLast(*res.Identifier.ResourceArn, "/")
				if id != "" {
					instanceIDs = append(instanceIDs, id)
				}
			}
		}
		// Fallback: some SDK/API versions populate ResourceIdentifiers instead
		for _, ri := range result.ResourceIdentifiers {
			if ri.ResourceArn != nil {
				id := splitLast(*ri.ResourceArn, "/")
				if id != "" {
					instanceIDs = append(instanceIDs, id)
				}
			}
		}
		nextToken = result.NextToken
		if nextToken == nil {
			break
		}
	}
	s.db.SetResourceGroupMembers(groupName, instanceIDs)
}

func (s *Syncer) syncInventory(ctx context.Context) {
	instances, _ := s.db.GetAllInstances()
	delay := 1 * time.Second
	for i, inst := range instances {
		if i > 0 {
			time.Sleep(delay)
		}
		s.syncInstanceInventory(ctx, inst.InstanceID, &delay)
	}
}

// syncInstanceInventory fetches inventory for a single instance via ListInventoryEntries.
func (s *Syncer) syncInstanceInventory(ctx context.Context, instanceID string, delay *time.Duration) {
	s.db.ClearInstanceInventory(instanceID)
	var nextToken *string
	for {
		input := &ssm.ListInventoryEntriesInput{
			InstanceId: &instanceID,
			TypeName:   aws.String("AWS:Application"),
			MaxResults: aws.Int32(50),
			NextToken:  nextToken,
		}
		result, err := s.aws.SSM().ListInventoryEntries(ctx, input)
		if err != nil {
			errStr := fmt.Sprintf("%v", err)
			if strings.Contains(errStr, "ThrottlingException") || strings.Contains(errStr, "Rate exceeded") {
				if delay != nil && *delay < 5*time.Second {
					*delay = *delay * 2
				}
			}
			s.logSyncErr("SSM", "ListInventoryEntries", err)
			break
		}
		for _, entry := range result.Entries {
			s.db.UpsertInventoryApplication(&types.InventoryApplication{
				InstanceID:    instanceID,
				Name:          entry["Name"],
				Version:       entry["Version"],
				Publisher:     entry["Publisher"],
				Architecture:  entry["Architecture"],
				InstalledTime: entry["InstalledTime"],
			})
		}
		nextToken = result.NextToken
		if nextToken == nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func (s *Syncer) syncInstancePatches(ctx context.Context) {
	instances, _ := s.db.GetAllInstances()
	delay := 1 * time.Second
	for i, inst := range instances {
		if i > 0 {
			time.Sleep(delay)
		}
		var patches []types.PatchDetail
		var nextToken *string
		throttled := false
		for {
			input := &ssm.DescribeInstancePatchesInput{
				InstanceId: &inst.InstanceID,
				NextToken:  nextToken,
			}
			result, err := s.aws.SSM().DescribeInstancePatches(ctx, input)
			if err != nil {
				// Back off on throttle errors, skip this instance
				errStr := fmt.Sprintf("%v", err)
				if strings.Contains(errStr, "ThrottlingException") || strings.Contains(errStr, "Rate exceeded") {
					throttled = true
					if delay < 5*time.Second {
						delay = delay * 2
					}
				}
				s.logSyncErr("SSM", "DescribeInstancePatches", err)
				break
			}
			for _, p := range result.Patches {
				if string(p.State) == "NotApplicable" {
					continue
				}
				pd := types.PatchDetail{
					Title:          derefStr(p.Title),
					KbID:           derefStr(p.KBId),
					Classification: derefStr(p.Classification),
					Severity:       derefStr(p.Severity),
					Status:         string(p.State),
					CVEIds:         derefStr(p.CVEIds),
				}
				if p.InstalledTime != nil {
					t := p.InstalledTime.Format(time.RFC3339)
					pd.InstalledTime = &t
				}
				patches = append(patches, pd)
			}
			nextToken = result.NextToken
			if nextToken == nil {
				break
			}
			time.Sleep(200 * time.Millisecond) // pace pagination
		}
		if !throttled && len(patches) > 0 {
			s.db.ReplaceInstancePatches(inst.InstanceID, patches)
		}
	}
}

// SyncInstance refreshes data for a single instance from AWS.
func (s *Syncer) SyncInstance(ctx context.Context, instanceID string) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return fmt.Errorf("sync already in progress")
	}
	if !s.aws.IsConfigured() {
		s.mu.Unlock()
		return fmt.Errorf("AWS not configured")
	}
	s.running = true
	s.mu.Unlock()

	go func() {
		defer func() {
			s.mu.Lock()
			s.running = false
			s.mu.Unlock()
		}()
		s.syncSingleInstance(ctx, instanceID)
	}()

	return nil
}

func (s *Syncer) syncSingleInstance(ctx context.Context, instanceID string) {
	s.emitStatus("syncing", "Refreshing instance...", "", "1/4 — Fetching instance state...")

	// 1. EC2 instance metadata (state, name, IP, etc.)
	if s.gateway.CheckAndReport("EC2", "DescribeInstances") {
		s.emitApiCallDetail("EC2", "DescribeInstances", true, instanceID)
		input := &ec2.DescribeInstancesInput{
			InstanceIds: []string{instanceID},
		}
		result, err := s.aws.EC2().DescribeInstances(ctx, input)
		if err != nil {
			s.logSyncErr("EC2", "DescribeInstances", err)
		} else {
			for _, res := range result.Reservations {
				for _, inst := range res.Instances {
					if inst.State != nil && inst.State.Name == ec2types.InstanceStateNameTerminated {
						continue
					}
					id := derefStr(inst.InstanceId)
					name := ""
					for _, tag := range inst.Tags {
						if derefStr(tag.Key) == "Name" {
							name = derefStr(tag.Value)
							break
						}
					}
					ip := derefStr(inst.PrivateIpAddress)
					state := ""
					if inst.State != nil {
						state = string(inst.State.Name)
					}
					launchTime := ""
					if inst.LaunchTime != nil {
						launchTime = inst.LaunchTime.Format(time.RFC3339)
					}
					instanceType := string(inst.InstanceType)
					platform := "Linux"
					if inst.Platform == ec2types.PlatformValuesWindows {
						platform = "Windows"
					} else if pd := derefStr(inst.PlatformDetails); pd != "" {
						if strings.Contains(strings.ToLower(pd), "windows") {
							platform = "Windows"
						}
					}
					s.db.UpsertInstanceFromEC2(id, name, ip, state, launchTime, instanceType, platform)
				}
			}
		}
	}

	// 2. Patch compliance state for this instance
	s.emitStatus("syncing", "Refreshing instance...", "", "2/4 — Fetching patch compliance...")
	if s.gateway.CheckAndReport("SSM", "DescribeInstancePatchStates") {
		s.emitApiCallDetail("SSM", "DescribeInstancePatchStates", true, instanceID)
		inst, _ := s.db.GetInstance(instanceID)
		instName := ""
		if inst != nil {
			instName = inst.Name
		}
		input := &ssm.DescribeInstancePatchStatesInput{
			InstanceIds: []string{instanceID},
		}
		result, err := s.aws.SSM().DescribeInstancePatchStates(ctx, input)
		if err != nil {
			s.logSyncErr("SSM", "DescribeInstancePatchStates", err)
		} else {
			for _, ps := range result.InstancePatchStates {
				id := derefStr(ps.InstanceId)
				missing := int(ps.MissingCount)
				failed := int(ps.FailedCount)
				installed := int(ps.InstalledCount)
				status := "COMPLIANT"
				if missing > 0 || failed > 0 {
					status = "NON_COMPLIANT"
				}
				critCount := 0
				if ps.CriticalNonCompliantCount != nil {
					critCount = int(*ps.CriticalNonCompliantCount)
				}
				highCount := 0
				if ps.SecurityNonCompliantCount != nil {
					highCount = int(*ps.SecurityNonCompliantCount)
				}
				var lastScan *string
				if ps.OperationEndTime != nil {
					t := ps.OperationEndTime.Format("2006-01-02T15:04:05Z")
					lastScan = &t
				}
				s.db.UpsertPatchState(&types.PatchComplianceItem{
					InstanceID:       id,
					InstanceName:     instName,
					BaselineID:       derefStr(ps.BaselineId),
					ComplianceStatus: status,
					InstalledCount:   installed,
					MissingCount:     missing,
					FailedCount:      failed,
					LastScanTime:     lastScan,
					SeverityCounts: types.SeverityCounts{
						Critical: critCount,
						High:     highCount,
					},
				})
			}
		}
	}

	// 3. Individual patches for this instance
	s.emitStatus("syncing", "Refreshing instance...", "", "3/4 — Fetching patch details...")
	if s.gateway.CheckAndReport("SSM", "DescribeInstancePatches") {
		s.emitApiCallDetail("SSM", "DescribeInstancePatches", true, instanceID)
		var patches []types.PatchDetail
		var nextToken *string
		for {
			input := &ssm.DescribeInstancePatchesInput{
				InstanceId: &instanceID,
				NextToken:  nextToken,
			}
			result, err := s.aws.SSM().DescribeInstancePatches(ctx, input)
			if err != nil {
				s.logSyncErr("SSM", "DescribeInstancePatches", err)
				break
			}
			for _, p := range result.Patches {
				if string(p.State) == "NotApplicable" {
					continue
				}
				pd := types.PatchDetail{
					Title:          derefStr(p.Title),
					KbID:           derefStr(p.KBId),
					Classification: derefStr(p.Classification),
					Severity:       derefStr(p.Severity),
					Status:         string(p.State),
					CVEIds:         derefStr(p.CVEIds),
				}
				if p.InstalledTime != nil {
					t := p.InstalledTime.Format(time.RFC3339)
					pd.InstalledTime = &t
				}
				patches = append(patches, pd)
			}
			nextToken = result.NextToken
			if nextToken == nil {
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
		if len(patches) > 0 {
			s.db.ReplaceInstancePatches(instanceID, patches)
		}
	}

	// 4. Application inventory for this instance
	s.emitStatus("syncing", "Refreshing instance...", "", "4/4 — Fetching application inventory...")
	if s.gateway.CheckAndReport("SSM", "ListInventoryEntries") {
		s.emitApiCallDetail("SSM", "ListInventoryEntries", true, instanceID)
		s.syncInstanceInventory(ctx, instanceID, nil)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	s.emit("sync-status", map[string]interface{}{
		"state":       "done",
		"sync_type":   "instance",
		"message":     "Instance refresh complete",
		"last_synced": now,
		"progress":    "4/4 — Done",
		"synced":      []string{"instance:" + instanceID},
	})
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefInt32(p *int32) int {
	if p == nil {
		return 0
	}
	return int(*p)
}

func splitLast(s, sep string) string {
	idx := len(s) - 1
	for idx >= 0 && s[idx] != sep[0] {
		idx--
	}
	if idx < 0 {
		return s
	}
	return s[idx+1:]
}
