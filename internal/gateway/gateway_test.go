package gateway

import (
	"strings"
	"testing"
)

// newTestGateway creates a gateway with an empty config (locked by default).
func newTestGateway() *Gateway {
	return &Gateway{
		config: AllowedActions{
			Version:    2,
			Categories: make(map[string]Category),
		},
		sessionOverrides: make(map[string]bool),
	}
}

func TestCheck_EmptyConfig_Blocks(t *testing.T) {
	gw := newTestGateway()
	err := gw.Check("SSM", "DescribeInstances")
	if err == nil {
		t.Error("expected blocked when config is empty")
	}
	if !strings.Contains(err.Error(), "BLOCKED") {
		t.Errorf("expected BLOCKED in error, got %q", err.Error())
	}
}

func TestCheck_AllowedAction(t *testing.T) {
	gw := newTestGateway()
	gw.config.Categories["read"] = Category{
		Actions: []Action{
			{Service: "SSM", ActionName: "DescribeInstances"},
		},
	}

	if err := gw.Check("SSM", "DescribeInstances"); err != nil {
		t.Errorf("expected allowed, got: %v", err)
	}
}

func TestCheck_CaseInsensitive(t *testing.T) {
	gw := newTestGateway()
	gw.config.Categories["read"] = Category{
		Actions: []Action{
			{Service: "ssm", ActionName: "describeinstances"},
		},
	}

	if err := gw.Check("SSM", "DescribeInstances"); err != nil {
		t.Errorf("expected case-insensitive match, got: %v", err)
	}
}

func TestCheckAndReport(t *testing.T) {
	gw := newTestGateway()
	if gw.CheckAndReport("SSM", "Anything") {
		t.Error("expected false for blocked action")
	}

	gw.config.Categories["read"] = Category{
		Actions: []Action{{Service: "SSM", ActionName: "Anything"}},
	}
	if !gw.CheckAndReport("SSM", "Anything") {
		t.Error("expected true for allowed action")
	}
}

func TestSessionOverride(t *testing.T) {
	gw := newTestGateway()

	// Blocked initially
	if err := gw.Check("SSM", "RunCommand"); err == nil {
		t.Fatal("expected blocked")
	}

	// Add session override
	gw.AddSessionOverride("SSM", "RunCommand")
	if err := gw.Check("SSM", "RunCommand"); err != nil {
		t.Errorf("expected allowed with session override, got: %v", err)
	}

	// Remove session override
	gw.RemoveSessionOverride("SSM", "RunCommand")
	if err := gw.Check("SSM", "RunCommand"); err == nil {
		t.Error("expected blocked after override removed")
	}
}

func TestToggle_AddAndRemove(t *testing.T) {
	gw := newTestGateway()
	// Override save to avoid filesystem
	gw.configPath = "" // save will fail but we can test the in-memory state

	// Toggle on (save will error but addAction still runs)
	gw.mu.Lock()
	gw.addAction("SSM", "DescribeInstances")
	gw.mu.Unlock()

	if err := gw.Check("SSM", "DescribeInstances"); err != nil {
		t.Errorf("expected allowed after add, got: %v", err)
	}

	// Remove
	gw.mu.Lock()
	gw.removeAction("SSM", "DescribeInstances")
	gw.mu.Unlock()

	if err := gw.Check("SSM", "DescribeInstances"); err == nil {
		t.Error("expected blocked after remove")
	}
}

func TestGetConfig_ReturnsCurrentState(t *testing.T) {
	gw := newTestGateway()
	gw.config.Categories["read"] = Category{
		Description: "Read-only",
		Actions:     []Action{{Service: "SSM", ActionName: "List"}},
	}

	cfg := gw.GetConfig()
	if len(cfg.Categories) != 1 {
		t.Errorf("expected 1 category, got %d", len(cfg.Categories))
	}
	if cfg.Categories["read"].Description != "Read-only" {
		t.Error("unexpected description")
	}
}
