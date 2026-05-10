// Package monitor implements live polling of maintenance window executions.
package monitor

import (
	"context"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ssm"

	awsclient "patchops/internal/aws"
	"patchops/internal/gateway"
	"patchops/internal/types"
)

// EmitFunc sends events to the frontend.
type EmitFunc func(event string, data interface{})

// Monitor polls a running maintenance window execution and emits status updates.
type Monitor struct {
	aws     awsclient.AWSClient
	gateway gateway.Checker
	emit    EmitFunc
	mu      sync.Mutex
	cancel  context.CancelFunc
	active  bool
}

// New creates a new Monitor.
func New(aws awsclient.AWSClient, gw gateway.Checker, emit EmitFunc) *Monitor {
	return &Monitor{
		aws:     aws,
		gateway: gw,
		emit:    emit,
	}
}

// Start begins polling a maintenance window execution.
func (m *Monitor) Start(parentCtx context.Context, windowID string) error {
	m.mu.Lock()
	if m.active {
		m.mu.Unlock()
		return nil
	}

	ctx, cancel := context.WithCancel(parentCtx)
	m.cancel = cancel
	m.active = true
	m.mu.Unlock()

	go m.pollLoop(ctx, windowID)
	return nil
}

// Stop halts the polling loop.
func (m *Monitor) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cancel != nil {
		m.cancel()
	}
	m.active = false
}

// IsActive returns whether the monitor is currently polling.
func (m *Monitor) IsActive() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.active
}

func (m *Monitor) pollLoop(ctx context.Context, windowID string) {
	defer func() {
		m.mu.Lock()
		m.active = false
		m.mu.Unlock()
	}()

	m.emitStatus("starting", windowID, "", "Starting monitor...", nil)

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	// Initial poll
	m.poll(ctx, windowID)

	for {
		select {
		case <-ctx.Done():
			m.emitStatus("stopped", windowID, "", "Monitor stopped", nil)
			return
		case <-ticker.C:
			m.poll(ctx, windowID)
		}
	}
}

func (m *Monitor) poll(ctx context.Context, windowID string) {
	// Check gateway permission
	if !m.gateway.CheckAndReport("SSM", "DescribeMaintenanceWindowExecutions") {
		m.emitStatus("error", windowID, "", "Permission denied: DescribeMaintenanceWindowExecutions", nil)
		return
	}

	maxResults := int32(1)
	result, err := m.aws.SSM().DescribeMaintenanceWindowExecutions(ctx, &ssm.DescribeMaintenanceWindowExecutionsInput{
		WindowId:   &windowID,
		MaxResults: &maxResults,
	})
	if err != nil {
		m.emitStatus("error", windowID, "", "Failed to fetch executions: "+err.Error(), nil)
		return
	}

	if len(result.WindowExecutions) == 0 {
		m.emitStatus("idle", windowID, "", "No recent executions", nil)
		return
	}

	exec := result.WindowExecutions[0]
	execID := derefStr(exec.WindowExecutionId)
	status := string(exec.Status)

	// Get task invocations if execution is active
	var instanceStatuses []types.InstancePatchStatus
	if status == "IN_PROGRESS" || status == "PENDING" {
		instanceStatuses = m.getInstanceStatuses(ctx, execID)
	}

	state := "polling"
	if status == "SUCCESS" || status == "FAILED" || status == "TIMED_OUT" {
		state = "completed"
	} else if status == "IN_PROGRESS" {
		state = "running"
	}

	m.emitStatus(state, windowID, execID, "Execution: "+status, instanceStatuses)

	// Stop polling if execution is done
	if state == "completed" {
		m.Stop()
	}
}

func (m *Monitor) getInstanceStatuses(ctx context.Context, executionID string) []types.InstancePatchStatus {
	if !m.gateway.CheckAndReport("SSM", "DescribeMaintenanceWindowExecutionTasks") {
		return nil
	}

	taskResult, err := m.aws.SSM().DescribeMaintenanceWindowExecutionTasks(ctx, &ssm.DescribeMaintenanceWindowExecutionTasksInput{
		WindowExecutionId: &executionID,
	})
	if err != nil || len(taskResult.WindowExecutionTaskIdentities) == 0 {
		return nil
	}

	taskID := derefStr(taskResult.WindowExecutionTaskIdentities[0].TaskExecutionId)

	if !m.gateway.CheckAndReport("SSM", "DescribeMaintenanceWindowExecutionTaskInvocations") {
		return nil
	}

	invResult, err := m.aws.SSM().DescribeMaintenanceWindowExecutionTaskInvocations(ctx, &ssm.DescribeMaintenanceWindowExecutionTaskInvocationsInput{
		WindowExecutionId: &executionID,
		TaskId:            &taskID,
	})
	if err != nil {
		return nil
	}

	var statuses []types.InstancePatchStatus
	for _, inv := range invResult.WindowExecutionTaskInvocationIdentities {
		statuses = append(statuses, types.InstancePatchStatus{
			InstanceID: derefStr(inv.WindowTargetId),
			Status:     string(inv.Status),
			Detail:     derefStr(inv.StatusDetails),
		})
	}
	return statuses
}

func (m *Monitor) emitStatus(state, windowID, executionID, message string, instanceStatuses []types.InstancePatchStatus) {
	if instanceStatuses == nil {
		instanceStatuses = []types.InstancePatchStatus{}
	}
	m.emit("patch-run-status", types.PatchRunStatus{
		State:            state,
		WindowID:         windowID,
		ExecutionID:      executionID,
		InstanceStatuses: instanceStatuses,
		Message:          message,
		Timestamp:        time.Now().UTC().Format(time.RFC3339),
	})
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
