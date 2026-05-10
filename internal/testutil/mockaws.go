package testutil

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/resourcegroups"
	"github.com/aws/aws-sdk-go-v2/service/ssm"

	awsclient "patchops/internal/aws"
	"patchops/internal/types"
)

// MockAWSClient is a test double for aws.AWSClient.
type MockAWSClient struct {
	ConfigureFn        func(profile, region string) error
	IsConfiguredFn     func() bool
	TestConnectionFn   func(ctx context.Context, profile, region string) (types.ConnectionInfo, error)
	SSMFn              func() *ssm.Client
	EC2Fn              func() *ec2.Client
	RGFn               func() *resourcegroups.Client
	GetPatchBaselineFn func(ctx context.Context, baselineID string) (types.PatchBaselineDetail, error)
	GetCommandOutputFn func(ctx context.Context, commandID, instanceID string) (string, error)
	GetCommandStepsFn  func(ctx context.Context, commandID, instanceID string) ([]types.CommandStep, error)
	GetStepOutputFn    func(ctx context.Context, commandID, instanceID, pluginName string) (string, error)
}

// Compile-time check.
var _ awsclient.AWSClient = (*MockAWSClient)(nil)

func (m *MockAWSClient) Configure(profile, region string) error {
	if m.ConfigureFn != nil { return m.ConfigureFn(profile, region) }
	return nil
}
func (m *MockAWSClient) IsConfigured() bool {
	if m.IsConfiguredFn != nil { return m.IsConfiguredFn() }
	return false
}
func (m *MockAWSClient) TestConnection(ctx context.Context, profile, region string) (types.ConnectionInfo, error) {
	if m.TestConnectionFn != nil { return m.TestConnectionFn(ctx, profile, region) }
	return types.ConnectionInfo{}, nil
}
func (m *MockAWSClient) SSM() *ssm.Client {
	if m.SSMFn != nil { return m.SSMFn() }
	return nil
}
func (m *MockAWSClient) EC2() *ec2.Client {
	if m.EC2Fn != nil { return m.EC2Fn() }
	return nil
}
func (m *MockAWSClient) RG() *resourcegroups.Client {
	if m.RGFn != nil { return m.RGFn() }
	return nil
}
func (m *MockAWSClient) GetPatchBaseline(ctx context.Context, baselineID string) (types.PatchBaselineDetail, error) {
	if m.GetPatchBaselineFn != nil { return m.GetPatchBaselineFn(ctx, baselineID) }
	return types.PatchBaselineDetail{}, nil
}
func (m *MockAWSClient) GetCommandOutput(ctx context.Context, commandID, instanceID string) (string, error) {
	if m.GetCommandOutputFn != nil { return m.GetCommandOutputFn(ctx, commandID, instanceID) }
	return "", nil
}
func (m *MockAWSClient) GetCommandSteps(ctx context.Context, commandID, instanceID string) ([]types.CommandStep, error) {
	if m.GetCommandStepsFn != nil { return m.GetCommandStepsFn(ctx, commandID, instanceID) }
	return []types.CommandStep{}, nil
}
func (m *MockAWSClient) GetStepOutput(ctx context.Context, commandID, instanceID, pluginName string) (string, error) {
	if m.GetStepOutputFn != nil { return m.GetStepOutputFn(ctx, commandID, instanceID, pluginName) }
	return "", nil
}
