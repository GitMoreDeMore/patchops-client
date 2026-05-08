// Package aws provides AWS SDK Go v2 clients for SSM, EC2, ResourceGroups, and STS.
// All methods in this package are unexported or require a configured client —
// they cannot be called directly from the frontend. The gateway in app.go
// ensures every call passes through Check() before reaching these methods.
package aws

import (
	"context"
	"fmt"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/resourcegroups"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

// Client holds configured AWS SDK clients.
type Client struct {
	mu     sync.RWMutex
	cfg    *aws.Config
	ssm    *ssm.Client
	ec2    *ec2.Client
	rg     *resourcegroups.Client
	sts    *sts.Client
	region string
}

// NewClient creates an unconfigured AWS client.
func NewClient() *Client {
	return &Client{}
}

// Configure sets up the AWS SDK config with the given profile and region.
func (c *Client) Configure(profile, region string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	opts := []func(*config.LoadOptions) error{
		config.WithRegion(region),
	}
	if profile != "" {
		opts = append(opts, config.WithSharedConfigProfile(profile))
	}

	cfg, err := config.LoadDefaultConfig(context.Background(), opts...)
	if err != nil {
		return fmt.Errorf("failed to load AWS config: %w", err)
	}

	c.cfg = &cfg
	c.region = region
	c.ssm = ssm.NewFromConfig(cfg)
	c.ec2 = ec2.NewFromConfig(cfg)
	c.rg = resourcegroups.NewFromConfig(cfg)
	c.sts = sts.NewFromConfig(cfg)

	return nil
}

// IsConfigured returns true if the client has been configured.
func (c *Client) IsConfigured() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cfg != nil
}

// SSM returns the SSM client (panics if not configured).
func (c *Client) SSM() *ssm.Client {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ssm
}

// EC2 returns the EC2 client.
func (c *Client) EC2() *ec2.Client {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ec2
}

// RG returns the ResourceGroups client.
func (c *Client) RG() *resourcegroups.Client {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.rg
}

// STS returns the STS client.
func (c *Client) STS() *sts.Client {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.sts
}
