package aws

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sts"

	"patchops/internal/types"
)

// ListProfiles reads available AWS profiles from ~/.aws/credentials and ~/.aws/config.
func ListProfiles() ([]string, error) {
	profileSet := make(map[string]bool)

	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	// Read credentials file — sections are [profile-name]
	credPath := filepath.Join(home, ".aws", "credentials")
	for _, name := range parseSectionHeaders(credPath) {
		if name != "DEFAULT" && name != "" {
			profileSet[name] = true
		}
	}

	// Read config file — sections are [profile profile-name] or [default]
	configPath := filepath.Join(home, ".aws", "config")
	for _, name := range parseSectionHeaders(configPath) {
		if name == "DEFAULT" || name == "" {
			continue
		}
		name = strings.TrimPrefix(name, "profile ")
		profileSet[name] = true
	}

	profiles := make([]string, 0, len(profileSet))
	for p := range profileSet {
		profiles = append(profiles, p)
	}
	sort.Strings(profiles)

	return profiles, nil
}

// parseSectionHeaders reads INI section headers ([name]) from a file.
func parseSectionHeaders(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	var sections []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			sections = append(sections, line[1:len(line)-1])
		}
	}
	return sections
}

// TestConnection verifies credentials by calling STS GetCallerIdentity.
// The gateway check must happen BEFORE calling this method.
func (c *Client) TestConnection(ctx context.Context, profile, region string) (types.ConnectionInfo, error) {
	opts := []func(*config.LoadOptions) error{
		config.WithRegion(region),
	}
	if profile != "" {
		opts = append(opts, config.WithSharedConfigProfile(profile))
	}

	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return types.ConnectionInfo{}, fmt.Errorf("failed to load config: %w", err)
	}

	stsClient := sts.NewFromConfig(cfg)
	result, err := stsClient.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return types.ConnectionInfo{}, fmt.Errorf("AWS connection failed: %w", err)
	}

	return types.ConnectionInfo{
		AccountID: deref(result.Account),
		Arn:       deref(result.Arn),
		UserID:    deref(result.UserId),
	}, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
