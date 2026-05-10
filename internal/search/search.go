// Package search implements global search across all cached resources.
package search

import (
	"strings"

	"patchops/internal/database"
	"patchops/internal/types"
)

// Search performs a fuzzy search across instances, baselines, windows, and groups.
func Search(db database.Store, query string) ([]types.SearchResult, error) {
	if strings.TrimSpace(query) == "" {
		return []types.SearchResult{}, nil
	}

	q := strings.ToLower(query)
	var results []types.SearchResult

	// Search instances
	instances, _ := db.GetAllInstances()
	for _, inst := range instances {
		if matches(q, inst.Name, inst.InstanceID, inst.IPAddress, inst.Platform) {
			results = append(results, types.SearchResult{
				ID:       inst.InstanceID,
				Title:    nameOrID(inst.Name, inst.InstanceID),
				Subtitle: inst.InstanceID + " • " + inst.IPAddress,
				Category: "instance",
				NavTab:   "server-detail",
				NavCtx:   inst.InstanceID,
			})
		}
	}

	// Search baselines
	baselines, _ := db.GetAllBaselines()
	for _, bl := range baselines {
		if matches(q, bl.Name, bl.BaselineID, bl.OperatingSystem) {
			results = append(results, types.SearchResult{
				ID:       bl.BaselineID,
				Title:    bl.Name,
				Subtitle: bl.BaselineID + " • " + bl.OperatingSystem,
				Category: "baseline",
				NavTab:   "baseline-detail",
				NavCtx:   bl.BaselineID,
			})
		}
	}

	// Search maintenance windows
	windows, _ := db.GetAllMaintenanceWindows()
	for _, mw := range windows {
		if matches(q, mw.Name, mw.WindowID, mw.Schedule) {
			results = append(results, types.SearchResult{
				ID:       mw.WindowID,
				Title:    mw.Name,
				Subtitle: mw.WindowID + " • " + mw.Schedule,
				Category: "maintenance_window",
				NavTab:   "maintenance-windows",
				NavCtx:   mw.WindowID,
			})
		}
	}

	// Search resource groups
	groups, _ := db.GetAllResourceGroups()
	for _, g := range groups {
		if matches(q, g.Name, g.Description) {
			results = append(results, types.SearchResult{
				ID:       g.Name,
				Title:    g.Name,
				Subtitle: g.Description,
				Category: "resource_group",
				NavTab:   "resource-groups",
				NavCtx:   g.Name,
			})
		}
	}

	// Search SSM documents
	documents, _ := db.GetAllSSMDocuments()
	for _, doc := range documents {
		if matches(q, doc.DocumentName, doc.Description, doc.DocumentType) {
			results = append(results, types.SearchResult{
				ID:       doc.DocumentName,
				Title:    doc.DocumentName,
				Subtitle: doc.DocumentType + " • " + doc.Status,
				Category: "document",
				NavTab:   "document-detail",
				NavCtx:   doc.DocumentName,
			})
		}
	}

	if results == nil {
		results = []types.SearchResult{}
	}

	// Limit results
	if len(results) > 20 {
		results = results[:20]
	}

	return results, nil
}

func matches(query string, fields ...string) bool {
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), query) {
			return true
		}
	}
	return false
}

func nameOrID(name, id string) string {
	if name != "" {
		return name
	}
	return id
}
