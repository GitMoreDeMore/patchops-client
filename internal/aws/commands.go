package aws

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/ssm"

	"patchops/internal/types"
)

// GetCommandSteps uses ListCommandInvocations with Details=true to dynamically
// discover all plugins/steps for a command invocation and returns them with
// truncated output (~2500 chars from AWS).
func (c *Client) GetCommandSteps(ctx context.Context, commandID, instanceID string) ([]types.CommandStep, error) {
	details := true
	result, err := c.SSM().ListCommandInvocations(ctx, &ssm.ListCommandInvocationsInput{
		CommandId:  &commandID,
		InstanceId: &instanceID,
		Details:    details,
	})
	if err != nil {
		return nil, fmt.Errorf("ListCommandInvocations: %w", err)
	}

	var steps []types.CommandStep
	for _, inv := range result.CommandInvocations {
		for _, plugin := range inv.CommandPlugins {
			step := types.CommandStep{
				Name:         derefStr(plugin.Name),
				Status:       string(plugin.Status),
				ResponseCode: int(plugin.ResponseCode),
				Output:       derefStr(plugin.Output),
			}
			steps = append(steps, step)
		}
	}
	if steps == nil {
		steps = []types.CommandStep{}
	}
	return steps, nil
}

// GetStepOutput fetches the full stdout/stderr for a single step (plugin) within
// a command invocation. Use this for lazy-loading when the truncated output from
// GetCommandSteps isn't sufficient.
func (c *Client) GetStepOutput(ctx context.Context, commandID, instanceID, pluginName string) (string, error) {
	result, err := c.SSM().GetCommandInvocation(ctx, &ssm.GetCommandInvocationInput{
		CommandId:  &commandID,
		InstanceId: &instanceID,
		PluginName: &pluginName,
	})
	if err != nil {
		return "", fmt.Errorf("GetCommandInvocation(%s): %w", pluginName, err)
	}
	return formatCommandOutput(result), nil
}

// GetCommandOutput fetches stdout/stderr for a command invocation.
// Gateway check must happen BEFORE calling this.
// For multi-step commands (e.g. AWS-RunPatchBaselineWithHooks), it tries
// common step/plugin names and returns combined output.
func (c *Client) GetCommandOutput(ctx context.Context, commandID, instanceID string) (string, error) {
	// Try without plugin name first (works for single-step commands like AWS-RunPatchBaseline)
	result, err := c.SSM().GetCommandInvocation(ctx, &ssm.GetCommandInvocationInput{
		CommandId:  &commandID,
		InstanceId: &instanceID,
	})
	if err == nil {
		output := formatCommandOutput(result)
		if output != "" {
			return output, nil
		}
	}
	// If no output or error, try known step names for multi-step documents
	return c.getMultiStepOutput(ctx, commandID, instanceID)
}

// getMultiStepOutput tries known step/plugin names for multi-step commands
// (AWS-RunPatchBaselineWithHooks, etc.) and returns combined output from all steps.
func (c *Client) getMultiStepOutput(ctx context.Context, commandID, instanceID string) (string, error) {
	stepNames := []string{
		"PreInstallScan",
		"InstallPatches",
		"PostInstallScan",
		"PreInstallHookScript",
		"PostInstallHookScript",
		"Install",
		"PatchWindows",
		"PatchLinux",
		"PatchMacOS",
	}

	var sections []string
	for _, step := range stepNames {
		result, err := c.SSM().GetCommandInvocation(ctx, &ssm.GetCommandInvocationInput{
			CommandId:  &commandID,
			InstanceId: &instanceID,
			PluginName: &step,
		})
		if err != nil {
			continue
		}
		output := formatCommandOutput(result)
		if output == "" {
			continue
		}
		header := fmt.Sprintf("── %s (%s) ──", step, string(result.Status))
		sections = append(sections, header+"\n"+output)
	}

	if len(sections) == 0 {
		return "", nil
	}
	return strings.Join(sections, "\n\n"), nil
}

func formatCommandOutput(result *ssm.GetCommandInvocationOutput) string {
	output := ""
	if result.StandardOutputContent != nil {
		output = *result.StandardOutputContent
	}
	if result.StandardErrorContent != nil && *result.StandardErrorContent != "" {
		if output != "" {
			output += "\n--- STDERR ---\n"
		}
		output += *result.StandardErrorContent
	}
	return output
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
