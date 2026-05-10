package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/resourcegroups"
	"github.com/aws/aws-sdk-go-v2/service/ssm"

	"patchops/internal/types"
)

// AWSClient is the interface satisfied by *Client.
// Consumers accept AWSClient so tests can substitute mock implementations.
type AWSClient interface {
	Configure(profile, region string) error
	IsConfigured() bool
	TestConnection(ctx context.Context, profile, region string) (types.ConnectionInfo, error)

	// SDK sub-clients (used by sync and monitor for direct API calls)
	SSM() *ssm.Client
	EC2() *ec2.Client
	RG() *resourcegroups.Client

	// Higher-level helpers
	GetPatchBaseline(ctx context.Context, baselineID string) (types.PatchBaselineDetail, error)
	GetCommandOutput(ctx context.Context, commandID, instanceID string) (string, error)
	GetCommandSteps(ctx context.Context, commandID, instanceID string) ([]types.CommandStep, error)
	GetStepOutput(ctx context.Context, commandID, instanceID, pluginName string) (string, error)
}

// Compile-time check: *Client satisfies AWSClient.
var _ AWSClient = (*Client)(nil)
