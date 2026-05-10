// Package gateway implements a hard gate for all AWS API calls.
// No AWS API call can be made without passing through gateway.Check().
// The gateway manages an allowed_actions.json config file, enforces permissions,
// and logs all access attempts to an audit table.
package gateway

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"patchops/internal/database"
)

// Risk categorizes how dangerous an action is.
type Risk string

const (
	RiskRead  Risk = "read"
	RiskWrite Risk = "write"
	RiskAdmin Risk = "admin"
)

// Action represents a single AWS API action that can be gated.
type Action struct {
	Service     string `json:"service"`
	ActionName  string `json:"action"`
	Description string `json:"description"`
	Risk        Risk   `json:"risk"`
}

// Category groups actions by risk level.
type Category struct {
	Description string   `json:"description"`
	Actions     []Action `json:"actions"`
}

// AllowedActions is the v2 structured config format.
type AllowedActions struct {
	Version    int                 `json:"version"`
	Categories map[string]Category `json:"categories"`
}

// AuditEntry represents a single audit log record.
type AuditEntry struct {
	ID        int64  `json:"id" db:"id"`
	Timestamp string `json:"timestamp" db:"timestamp"`
	Service   string `json:"service" db:"service"`
	Action    string `json:"action" db:"action"`
	Allowed   bool   `json:"allowed" db:"allowed"`
	Context   string `json:"context" db:"context"`
}

// Gateway is the hard gate that all AWS API calls must pass through.
type Gateway struct {
	mu             sync.RWMutex
	config         AllowedActions
	sessionOverrides map[string]bool // "SERVICE.ACTION" -> allowed (session-only, not persisted)
	configPath     string
	db             database.Store
}

// New creates a new Gateway. If the config file is missing or invalid,
// the gateway starts in a locked state with no actions allowed.
func New(db database.Store) (*Gateway, error) {
	g := &Gateway{
		db:               db,
		sessionOverrides: make(map[string]bool),
	}

	// Determine config path (next to executable)
	configPath, err := getConfigPath()
	if err != nil {
		return g, fmt.Errorf("failed to determine config path: %w", err)
	}
	g.configPath = configPath

	// Ensure audit table exists
	db.EnsureAuditTable()

	// Load config
	if err := g.load(); err != nil {
		// Config missing or invalid — start locked (no actions allowed)
		g.config = AllowedActions{
			Version:    2,
			Categories: make(map[string]Category),
		}
		// Write default config so user can configure
		g.writeDefaultConfig()
		return g, fmt.Errorf("gateway starting in locked mode: %w", err)
	}

	return g, nil
}

// Check verifies that the given service+action is allowed.
// This is the ONLY entry point for authorizing AWS API calls.
// Returns nil if allowed, error if denied.
func (g *Gateway) Check(service, action string) error {
	g.mu.RLock()
	defer g.mu.RUnlock()

	key := strings.ToUpper(service) + "." + strings.ToUpper(action)

	// Check session overrides first
	if allowed, ok := g.sessionOverrides[key]; ok && allowed {
		return nil
	}

	// Check persistent config
	for _, cat := range g.config.Categories {
		for _, a := range cat.Actions {
			if strings.EqualFold(a.Service, service) && strings.EqualFold(a.ActionName, action) {
				return nil
			}
		}
	}

	return fmt.Errorf("BLOCKED: %s.%s is not in allowed_actions.json — enable it in Settings → API Permissions", service, action)
}

// CheckAndReport checks the action and returns a bool (for sync flows that skip rather than abort).
func (g *Gateway) CheckAndReport(service, action string) bool {
	return g.Check(service, action) == nil
}

// LogAudit writes an entry to the audit log.
func (g *Gateway) LogAudit(service, action string, allowed bool, ctx string) {
	timestamp := time.Now().UTC().Format(time.RFC3339)
	g.db.InsertAuditEntry(timestamp, service, action, allowed, ctx)
}

// GetAuditLog returns the most recent audit entries.
func (g *Gateway) GetAuditLog(limit int) ([]AuditEntry, error) {
	dbEntries, err := g.db.GetAuditLog(limit)
	if err != nil {
		return nil, err
	}
	// Convert database.AuditEntry to gateway.AuditEntry
	entries := make([]AuditEntry, len(dbEntries))
	for i, e := range dbEntries {
		entries[i] = AuditEntry{
			ID:        e.ID,
			Timestamp: e.Timestamp,
			Service:   e.Service,
			Action:    e.Action,
			Allowed:   e.Allowed,
			Context:   e.Context,
		}
	}
	return entries, nil
}

// GetConfig returns the current allowed actions config.
func (g *Gateway) GetConfig() AllowedActions {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.config
}

// Reload re-reads the config from disk.
func (g *Gateway) Reload() error {
	return g.load()
}

// Toggle enables or disables a specific action and persists to disk.
func (g *Gateway) Toggle(service, action string, enabled bool) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if enabled {
		g.addAction(service, action)
	} else {
		g.removeAction(service, action)
	}

	return g.save()
}

// AddSessionOverride grants a temporary session-only permission (not persisted).
func (g *Gateway) AddSessionOverride(service, action string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	key := strings.ToUpper(service) + "." + strings.ToUpper(action)
	g.sessionOverrides[key] = true
}

// RemoveSessionOverride revokes a session override.
func (g *Gateway) RemoveSessionOverride(service, action string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	key := strings.ToUpper(service) + "." + strings.ToUpper(action)
	delete(g.sessionOverrides, key)
}

// ─── Internal ─────────────────────────────────────────────────────────────────

func (g *Gateway) load() error {
	data, err := os.ReadFile(g.configPath)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", g.configPath, err)
	}

	var config AllowedActions
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse %s: %w", g.configPath, err)
	}

	// Handle v1 format (flat list) by migrating to v2
	if config.Version == 0 {
		config = migrateV1(data)
	}

	// Migrate renamed actions
	migrated := false
	for catName, cat := range config.Categories {
		for i, a := range cat.Actions {
			if a.Service == "SSM" && a.ActionName == "GetInventory" {
				config.Categories[catName].Actions[i].ActionName = "ListInventoryEntries"
				config.Categories[catName].Actions[i].Description = "List application inventory per instance"
				migrated = true
			}
		}
	}

	g.mu.Lock()
	g.config = config
	g.mu.Unlock()

	if migrated {
		g.save()
	}

	return nil
}

func (g *Gateway) save() error {
	data, err := json.MarshalIndent(g.config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize config: %w", err)
	}
	return os.WriteFile(g.configPath, data, 0644)
}

func (g *Gateway) addAction(service, action string) {
	// Find which risk category this action belongs to
	master := AllPossibleActions()
	var risk Risk = RiskRead
	for _, a := range master {
		if strings.EqualFold(a.Service, service) && strings.EqualFold(a.ActionName, action) {
			risk = a.Risk
			break
		}
	}

	catName := string(risk)
	cat, ok := g.config.Categories[catName]
	if !ok {
		cat = Category{Description: catName + " operations"}
	}

	// Don't add duplicates
	for _, a := range cat.Actions {
		if strings.EqualFold(a.Service, service) && strings.EqualFold(a.ActionName, action) {
			return
		}
	}

	// Find description from master list
	desc := ""
	for _, a := range master {
		if strings.EqualFold(a.Service, service) && strings.EqualFold(a.ActionName, action) {
			desc = a.Description
			break
		}
	}

	cat.Actions = append(cat.Actions, Action{
		Service:     service,
		ActionName:  action,
		Description: desc,
		Risk:        risk,
	})
	g.config.Categories[catName] = cat
}

func (g *Gateway) removeAction(service, action string) {
	for catName, cat := range g.config.Categories {
		filtered := make([]Action, 0, len(cat.Actions))
		for _, a := range cat.Actions {
			if !(strings.EqualFold(a.Service, service) && strings.EqualFold(a.ActionName, action)) {
				filtered = append(filtered, a)
			}
		}
		cat.Actions = filtered
		g.config.Categories[catName] = cat
	}
}

func (g *Gateway) writeDefaultConfig() {
	config := DefaultConfig()
	g.config = config
	_ = g.save()
}

// migrateV1 converts the old flat-list format to v2 categorized format.
func migrateV1(data []byte) AllowedActions {
	var v1 struct {
		Actions []Action `json:"actions"`
	}
	if err := json.Unmarshal(data, &v1); err != nil {
		return AllowedActions{Version: 2, Categories: make(map[string]Category)}
	}

	config := AllowedActions{
		Version:    2,
		Categories: make(map[string]Category),
	}

	master := AllPossibleActions()
	for _, a := range v1.Actions {
		risk := RiskRead
		for _, m := range master {
			if strings.EqualFold(m.Service, a.Service) && strings.EqualFold(m.ActionName, a.ActionName) {
				risk = m.Risk
				break
			}
		}
		a.Risk = risk
		catName := string(risk)
		cat := config.Categories[catName]
		if cat.Description == "" {
			cat.Description = catName + " operations"
		}
		cat.Actions = append(cat.Actions, a)
		config.Categories[catName] = cat
	}

	return config
}

func getConfigPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(exe), "allowed_actions.json"), nil
}

// DefaultConfig returns the default allowed actions (read-only operations).
func DefaultConfig() AllowedActions {
	return AllowedActions{
		Version: 2,
		Categories: map[string]Category{
			"read": {
				Description: "Read-only operations (safe)",
				Actions: []Action{
					{Service: "STS", ActionName: "GetCallerIdentity", Description: "Verify AWS credentials", Risk: RiskRead},
					{Service: "SSM", ActionName: "DescribeInstanceInformation", Description: "List SSM-managed instances", Risk: RiskRead},
					{Service: "SSM", ActionName: "DescribeInstancePatchStates", Description: "Get patch compliance counts", Risk: RiskRead},
					{Service: "SSM", ActionName: "DescribeInstancePatches", Description: "List patches for an instance", Risk: RiskRead},
					{Service: "SSM", ActionName: "DescribePatchBaselines", Description: "List patch baselines", Risk: RiskRead},
					{Service: "SSM", ActionName: "GetPatchBaseline", Description: "Get baseline detail", Risk: RiskRead},
					{Service: "SSM", ActionName: "DescribeMaintenanceWindows", Description: "List maintenance windows", Risk: RiskRead},
					{Service: "SSM", ActionName: "DescribeMaintenanceWindowTasks", Description: "List tasks for a window", Risk: RiskRead},
					{Service: "SSM", ActionName: "GetMaintenanceWindowTask", Description: "Get task detail (operation type)", Risk: RiskRead},
					{Service: "SSM", ActionName: "DescribeMaintenanceWindowTargets", Description: "List targets for a window", Risk: RiskRead},
					{Service: "SSM", ActionName: "DescribeMaintenanceWindowExecutions", Description: "List execution history", Risk: RiskRead},
					{Service: "SSM", ActionName: "DescribeMaintenanceWindowExecutionTasks", Description: "List task results in execution", Risk: RiskRead},
					{Service: "SSM", ActionName: "DescribeMaintenanceWindowExecutionTaskInvocations", Description: "List per-instance invocation results", Risk: RiskRead},
					{Service: "SSM", ActionName: "ListCommandInvocations", Description: "List per-instance command results", Risk: RiskRead},
					{Service: "SSM", ActionName: "GetCommandInvocation", Description: "Get command stdout/stderr", Risk: RiskRead},
					{Service: "SSM", ActionName: "ListCommands", Description: "List commands with parameters (scan vs install)", Risk: RiskRead},
					{Service: "EC2", ActionName: "DescribeInstances", Description: "Get instance metadata", Risk: RiskRead},
					{Service: "ResourceGroups", ActionName: "ListGroups", Description: "List resource groups", Risk: RiskRead},
					{Service: "ResourceGroups", ActionName: "GetGroupQuery", Description: "Get group tag query", Risk: RiskRead},
					{Service: "ResourceGroups", ActionName: "ListGroupResources", Description: "List instances in a group", Risk: RiskRead},
					{Service: "SSM", ActionName: "ListDocuments", Description: "List SSM documents", Risk: RiskRead},
					{Service: "SSM", ActionName: "DescribeDocument", Description: "Get SSM document metadata", Risk: RiskRead},
					{Service: "SSM", ActionName: "GetDocument", Description: "Get SSM document content", Risk: RiskRead},
					{Service: "SSM", ActionName: "ListInventoryEntries", Description: "List application inventory per instance", Risk: RiskRead},
				},
			},
			"write": {
				Description: "Mutating operations (use caution)",
				Actions:     []Action{},
			},
			"admin": {
				Description: "Administrative operations (dangerous)",
				Actions:     []Action{},
			},
		},
	}
}

// AllPossibleActions returns the complete superset of known actions with risk levels.
func AllPossibleActions() []Action {
	return []Action{
		// Read
		{Service: "STS", ActionName: "GetCallerIdentity", Description: "Verify AWS credentials", Risk: RiskRead},
		{Service: "SSM", ActionName: "DescribeInstanceInformation", Description: "List SSM-managed instances", Risk: RiskRead},
		{Service: "SSM", ActionName: "DescribeInstancePatchStates", Description: "Get patch compliance counts", Risk: RiskRead},
		{Service: "SSM", ActionName: "DescribeInstancePatches", Description: "List patches for an instance", Risk: RiskRead},
		{Service: "SSM", ActionName: "DescribePatchBaselines", Description: "List patch baselines", Risk: RiskRead},
		{Service: "SSM", ActionName: "GetPatchBaseline", Description: "Get baseline detail", Risk: RiskRead},
		{Service: "SSM", ActionName: "DescribeMaintenanceWindows", Description: "List maintenance windows", Risk: RiskRead},
		{Service: "SSM", ActionName: "DescribeMaintenanceWindowTasks", Description: "List tasks for a window", Risk: RiskRead},
		{Service: "SSM", ActionName: "GetMaintenanceWindowTask", Description: "Get task detail (operation type)", Risk: RiskRead},
		{Service: "SSM", ActionName: "DescribeMaintenanceWindowTargets", Description: "List targets for a window", Risk: RiskRead},
		{Service: "SSM", ActionName: "DescribeMaintenanceWindowExecutions", Description: "List execution history", Risk: RiskRead},
		{Service: "SSM", ActionName: "DescribeMaintenanceWindowExecutionTasks", Description: "List task results in execution", Risk: RiskRead},
		{Service: "SSM", ActionName: "DescribeMaintenanceWindowExecutionTaskInvocations", Description: "List per-instance invocation results", Risk: RiskRead},
		{Service: "SSM", ActionName: "ListCommandInvocations", Description: "List per-instance command results", Risk: RiskRead},
		{Service: "SSM", ActionName: "GetCommandInvocation", Description: "Get command stdout/stderr", Risk: RiskRead},
		{Service: "SSM", ActionName: "ListCommands", Description: "List commands with parameters (scan vs install)", Risk: RiskRead},
		{Service: "EC2", ActionName: "DescribeInstances", Description: "Get instance metadata", Risk: RiskRead},
		{Service: "ResourceGroups", ActionName: "ListGroups", Description: "List resource groups", Risk: RiskRead},
		{Service: "ResourceGroups", ActionName: "GetGroupQuery", Description: "Get group tag query", Risk: RiskRead},
		{Service: "ResourceGroups", ActionName: "ListGroupResources", Description: "List instances in a group", Risk: RiskRead},
		{Service: "SSM", ActionName: "ListDocuments", Description: "List SSM documents", Risk: RiskRead},
		{Service: "SSM", ActionName: "DescribeDocument", Description: "Get SSM document metadata", Risk: RiskRead},
		{Service: "SSM", ActionName: "GetDocument", Description: "Get SSM document content", Risk: RiskRead},
		{Service: "SSM", ActionName: "ListInventoryEntries", Description: "List application inventory per instance", Risk: RiskRead},
	}
}
