package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/ssm"

	"patchops/internal/types"
)

// GetPatchBaseline fetches full baseline detail from AWS.
// Gateway check must happen BEFORE calling this.
func (c *Client) GetPatchBaseline(ctx context.Context, baselineID string) (types.PatchBaselineDetail, error) {
	result, err := c.SSM().GetPatchBaseline(ctx, &ssm.GetPatchBaselineInput{
		BaselineId: &baselineID,
	})
	if err != nil {
		return types.PatchBaselineDetail{}, err
	}

	detail := types.PatchBaselineDetail{
		BaselineID:      deref(result.BaselineId),
		Name:            deref(result.Name),
		OperatingSystem: string(result.OperatingSystem),
		Description:     deref(result.Description),
		IsDefault:       false,
		ApprovedPatches: result.ApprovedPatches,
		ApprovedPatchesComplianceLevel: string(result.ApprovedPatchesComplianceLevel),
		RejectedPatches:       result.RejectedPatches,
		RejectedPatchesAction: string(result.RejectedPatchesAction),
		PatchGroups:           result.PatchGroups,
	}

	if detail.ApprovedPatches == nil {
		detail.ApprovedPatches = []string{}
	}
	if detail.RejectedPatches == nil {
		detail.RejectedPatches = []string{}
	}
	if detail.PatchGroups == nil {
		detail.PatchGroups = []string{}
	}

	// Created/Modified dates
	if result.CreatedDate != nil {
		detail.CreatedDate = result.CreatedDate.Format("2006-01-02T15:04:05Z")
	}
	if result.ModifiedDate != nil {
		detail.ModifiedDate = result.ModifiedDate.Format("2006-01-02T15:04:05Z")
	}

	// Global filters
	if result.GlobalFilters != nil {
		for _, f := range result.GlobalFilters.PatchFilters {
			detail.GlobalFilters = append(detail.GlobalFilters, types.PatchFilterEntry{
				Key:    string(f.Key),
				Values: f.Values,
			})
		}
	}
	if detail.GlobalFilters == nil {
		detail.GlobalFilters = []types.PatchFilterEntry{}
	}

	// Approval rules
	if result.ApprovalRules != nil {
		for _, rule := range result.ApprovalRules.PatchRules {
			ar := types.ApprovalRule{
				ComplianceLevel:   string(rule.ComplianceLevel),
				EnableNonSecurity: rule.EnableNonSecurity != nil && *rule.EnableNonSecurity,
			}
			if rule.ApproveAfterDays != nil {
				days := int(*rule.ApproveAfterDays)
				ar.ApproveAfterDays = &days
			}
			if rule.ApproveUntilDate != nil {
				s := *rule.ApproveUntilDate
				ar.ApproveUntilDate = &s
			}
			if rule.PatchFilterGroup != nil {
				for _, f := range rule.PatchFilterGroup.PatchFilters {
					ar.Filters = append(ar.Filters, types.PatchFilterEntry{
						Key:    string(f.Key),
						Values: f.Values,
					})
				}
			}
			if ar.Filters == nil {
				ar.Filters = []types.PatchFilterEntry{}
			}
			detail.ApprovalRules = append(detail.ApprovalRules, ar)
		}
	}
	if detail.ApprovalRules == nil {
		detail.ApprovalRules = []types.ApprovalRule{}
	}

	return detail, nil
}
