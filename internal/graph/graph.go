// Package graph builds relationship graphs between AWS resources.
package graph

import (
	"fmt"
	"strings"

	"patchops/internal/database"
	"patchops/internal/types"
)

// GetRelationships builds a graph centered on the given node ID.
// Node IDs are prefixed: "instance:i-xxx", "baseline:pb-xxx", "window:mw-xxx", "group:name"
func GetRelationships(db database.Store, nodeID string) (types.GraphData, error) {
	parts := strings.SplitN(nodeID, ":", 2)
	if len(parts) != 2 {
		return types.GraphData{}, fmt.Errorf("invalid node ID format: %s", nodeID)
	}

	nodeType := parts[0]
	rawID := parts[1]

	graph := types.GraphData{
		CenterID: nodeID,
		Nodes:    []types.GraphNode{},
		Edges:    []types.GraphEdge{},
	}

	switch strings.ToLower(nodeType) {
	case "instance":
		buildInstanceGraph(db, rawID, &graph)
	case "baseline":
		buildBaselineGraph(db, rawID, &graph)
	case "window", "maintenance_window":
		buildWindowGraph(db, rawID, &graph)
	case "group", "resource_group":
		buildGroupGraph(db, rawID, &graph)
	case "execution":
		buildExecutionGraph(db, rawID, &graph)
	default:
		return graph, fmt.Errorf("unknown node type: %s", nodeType)
	}

	return graph, nil
}

func buildInstanceGraph(db database.Store, instanceID string, graph *types.GraphData) {
	inst, err := db.GetInstance(instanceID)
	if err != nil || inst == nil {
		return
	}

	// Center node
	graph.Nodes = append(graph.Nodes, types.GraphNode{
		ID:       "instance:" + instanceID,
		NodeType: "instance",
		Label:    nameOrID(inst.Name, instanceID),
		Subtitle: instanceID,
		Meta: map[string]string{
			"platform": inst.Platform,
			"ip":       inst.IPAddress,
			"status":   inst.PingStatus,
		},
	})

	// Find baseline for this instance
	states, _ := db.GetAllPatchStates()
	for _, s := range states {
		if s.InstanceID == instanceID && s.BaselineID != "" {
			graph.Nodes = append(graph.Nodes, types.GraphNode{
				ID:       "baseline:" + s.BaselineID,
				NodeType: "baseline",
				Label:    s.BaselineID,
				Subtitle: s.ComplianceStatus,
				Meta:     map[string]string{"compliance": s.ComplianceStatus},
			})
			graph.Edges = append(graph.Edges, types.GraphEdge{
				Source: "instance:" + instanceID,
				Target: "baseline:" + s.BaselineID,
				Label:  "uses baseline",
			})
		}
	}

	// Find resource groups containing this instance
	groups, _ := db.GetAllResourceGroups()
	instanceGroups := map[string]bool{} // track which groups this instance belongs to
	for _, g := range groups {
		for _, member := range g.Instances {
			if member.InstanceID == instanceID {
				instanceGroups[g.Name] = true
				graph.Nodes = append(graph.Nodes, types.GraphNode{
					ID:       "group:" + g.Name,
					NodeType: "resource_group",
					Label:    g.Name,
					Subtitle: fmt.Sprintf("%d instances", g.InstanceCount),
					Meta:     map[string]string{},
				})
				graph.Edges = append(graph.Edges, types.GraphEdge{
					Source: "group:" + g.Name,
					Target: "instance:" + instanceID,
					Label:  "contains",
				})
				break
			}
		}
	}

	// Find maintenance windows targeting this instance (directly or via resource group)
	windows, _ := db.GetAllMaintenanceWindows()
	for _, mw := range windows {
		targets, _ := db.GetWindowTargets(mw.WindowID)
		for _, t := range targets {
			if targetContainsInstance(t, instanceID) || targetContainsInstanceViaGroup(t, instanceGroups) {
				graph.Nodes = append(graph.Nodes, types.GraphNode{
					ID:       "window:" + mw.WindowID,
					NodeType: "maintenance_window",
					Label:    mw.Name,
					Subtitle: mw.Schedule,
					Meta:     map[string]string{"enabled": fmt.Sprintf("%v", mw.Enabled)},
				})
				graph.Edges = append(graph.Edges, types.GraphEdge{
					Source: "window:" + mw.WindowID,
					Target: "instance:" + instanceID,
					Label:  "targets",
				})
				break
			}
		}
	}
}

func buildBaselineGraph(db database.Store, baselineID string, graph *types.GraphData) {
	baselines, _ := db.GetAllBaselines()
	var bl *types.PatchBaseline
	for _, b := range baselines {
		if b.BaselineID == baselineID {
			bl = &b
			break
		}
	}
	if bl == nil {
		return
	}

	graph.Nodes = append(graph.Nodes, types.GraphNode{
		ID:       "baseline:" + baselineID,
		NodeType: "baseline",
		Label:    bl.Name,
		Subtitle: baselineID,
		Meta:     map[string]string{"os": bl.OperatingSystem},
	})

	// Find instances using this baseline
	states, _ := db.GetAllPatchStates()
	for _, s := range states {
		if s.BaselineID == baselineID {
			graph.Nodes = append(graph.Nodes, types.GraphNode{
				ID:       "instance:" + s.InstanceID,
				NodeType: "instance",
				Label:    nameOrID(s.InstanceName, s.InstanceID),
				Subtitle: s.InstanceID,
				Meta:     map[string]string{"compliance": s.ComplianceStatus},
			})
			graph.Edges = append(graph.Edges, types.GraphEdge{
				Source: "instance:" + s.InstanceID,
				Target: "baseline:" + baselineID,
				Label:  "uses",
			})
		}
	}
}

func buildWindowGraph(db database.Store, windowID string, graph *types.GraphData) {
	windows, _ := db.GetAllMaintenanceWindows()
	var mw *types.MaintenanceWindow
	for _, w := range windows {
		if w.WindowID == windowID {
			mw = &w
			break
		}
	}
	if mw == nil {
		return
	}

	graph.Nodes = append(graph.Nodes, types.GraphNode{
		ID:       "window:" + windowID,
		NodeType: "maintenance_window",
		Label:    mw.Name,
		Subtitle: windowID,
		Meta:     map[string]string{"schedule": mw.Schedule},
	})

	// Add tasks
	tasks, _ := db.GetWindowTasks(windowID)
	for _, t := range tasks {
		graph.Nodes = append(graph.Nodes, types.GraphNode{
			ID:       "task:" + t.WindowTaskID,
			NodeType: "task",
			Label:    t.TaskArn,
			Subtitle: t.TaskType,
			Meta:     map[string]string{},
		})
		graph.Edges = append(graph.Edges, types.GraphEdge{
			Source: "window:" + windowID,
			Target: "task:" + t.WindowTaskID,
			Label:  "runs",
		})
	}

	// Add targeted instances (directly or via resource groups)
	targets, _ := db.GetWindowTargets(windowID)
	instances, _ := db.GetAllInstances()
	groups, _ := db.GetAllResourceGroups()
	addedInstances := map[string]bool{}

	for _, t := range targets {
		// Direct InstanceIds targets
		for _, inst := range instances {
			if targetContainsInstance(t, inst.InstanceID) && !addedInstances[inst.InstanceID] {
				addedInstances[inst.InstanceID] = true
				graph.Nodes = append(graph.Nodes, types.GraphNode{
					ID:       "instance:" + inst.InstanceID,
					NodeType: "instance",
					Label:    nameOrID(inst.Name, inst.InstanceID),
					Subtitle: inst.InstanceID,
					Meta:     map[string]string{},
				})
				graph.Edges = append(graph.Edges, types.GraphEdge{
					Source: "window:" + windowID,
					Target: "instance:" + inst.InstanceID,
					Label:  "targets",
				})
			}
		}

		// Resource group targets — resolve members
		for _, groupName := range targetGroupNames(t) {
			// Add the resource group node
			graph.Nodes = append(graph.Nodes, types.GraphNode{
				ID:       "group:" + groupName,
				NodeType: "resource_group",
				Label:    groupName,
				Meta:     map[string]string{},
			})
			graph.Edges = append(graph.Edges, types.GraphEdge{
				Source: "window:" + windowID,
				Target: "group:" + groupName,
				Label:  "targets via group",
			})

			// Add group member instances
			for _, g := range groups {
				if g.Name == groupName {
					for _, member := range g.Instances {
						if !addedInstances[member.InstanceID] {
							addedInstances[member.InstanceID] = true
							graph.Nodes = append(graph.Nodes, types.GraphNode{
								ID:       "instance:" + member.InstanceID,
								NodeType: "instance",
								Label:    nameOrID(member.Name, member.InstanceID),
								Subtitle: member.InstanceID,
								Meta:     map[string]string{},
							})
						}
						graph.Edges = append(graph.Edges, types.GraphEdge{
							Source: "group:" + groupName,
							Target: "instance:" + member.InstanceID,
							Label:  "contains",
						})
					}
					break
				}
			}
		}
	}
}

func buildGroupGraph(db database.Store, groupName string, graph *types.GraphData) {
	groups, _ := db.GetAllResourceGroups()
	var group *types.ResourceGroupDetail
	for _, g := range groups {
		if g.Name == groupName {
			group = &g
			break
		}
	}
	if group == nil {
		return
	}

	graph.Nodes = append(graph.Nodes, types.GraphNode{
		ID:       "group:" + groupName,
		NodeType: "resource_group",
		Label:    groupName,
		Subtitle: fmt.Sprintf("%d instances", group.InstanceCount),
		Meta:     map[string]string{},
	})

	for _, inst := range group.Instances {
		graph.Nodes = append(graph.Nodes, types.GraphNode{
			ID:       "instance:" + inst.InstanceID,
			NodeType: "instance",
			Label:    nameOrID(inst.Name, inst.InstanceID),
			Subtitle: inst.InstanceID,
			Meta:     map[string]string{},
		})
		graph.Edges = append(graph.Edges, types.GraphEdge{
			Source: "group:" + groupName,
			Target: "instance:" + inst.InstanceID,
			Label:  "contains",
		})
	}

	// Find maintenance windows that target this resource group
	windows, _ := db.GetAllMaintenanceWindows()
	for _, mw := range windows {
		targets, _ := db.GetWindowTargets(mw.WindowID)
		for _, t := range targets {
			for _, name := range targetGroupNames(t) {
				if name == groupName {
					graph.Nodes = append(graph.Nodes, types.GraphNode{
						ID:       "window:" + mw.WindowID,
						NodeType: "maintenance_window",
						Label:    mw.Name,
						Subtitle: mw.Schedule,
						Meta:     map[string]string{"enabled": fmt.Sprintf("%v", mw.Enabled)},
					})
					graph.Edges = append(graph.Edges, types.GraphEdge{
						Source: "window:" + mw.WindowID,
						Target: "group:" + groupName,
						Label:  "targets",
					})
					break
				}
			}
		}
	}
}

func buildExecutionGraph(db database.Store, executionID string, graph *types.GraphData) {
	// Center node is the execution
	exec, _ := db.GetExecution(executionID)
	if exec == nil {
		graph.Nodes = append(graph.Nodes, types.GraphNode{
			ID:       "execution:" + executionID,
			NodeType: "execution",
			Label:    executionID,
			Subtitle: "unknown",
			Meta:     map[string]string{},
		})
		return
	}

	graph.Nodes = append(graph.Nodes, types.GraphNode{
		ID:       "execution:" + executionID,
		NodeType: "execution",
		Label:    executionID,
		Subtitle: exec.Status,
		Meta:     map[string]string{"status": exec.Status, "start_time": exec.StartTime},
	})

	// Link to parent window
	windows, _ := db.GetAllMaintenanceWindows()
	for _, mw := range windows {
		if mw.WindowID == exec.WindowID {
			graph.Nodes = append(graph.Nodes, types.GraphNode{
				ID:       "window:" + mw.WindowID,
				NodeType: "maintenance_window",
				Label:    mw.Name,
				Subtitle: mw.WindowID,
				Meta:     map[string]string{},
			})
			graph.Edges = append(graph.Edges, types.GraphEdge{
				Source: "window:" + mw.WindowID,
				Target: "execution:" + executionID,
				Label:  "executed",
			})
			break
		}
	}

	// Link to task invocations
	invocations, _ := db.GetTaskInvocations(executionID)
	for _, inv := range invocations {
		nodeID := "invocation:" + inv.InvocationID
		graph.Nodes = append(graph.Nodes, types.GraphNode{
			ID:       nodeID,
			NodeType: "invocation",
			Label:    inv.InstanceID,
			Subtitle: inv.Status,
			Meta:     map[string]string{"status": inv.Status},
		})
		graph.Edges = append(graph.Edges, types.GraphEdge{
			Source: "execution:" + executionID,
			Target: nodeID,
			Label:  "invoked",
		})
	}
}

func targetContainsInstance(target types.WindowTarget, instanceID string) bool {
	for _, entry := range target.Targets {
		if entry.Key == "InstanceIds" {
			for _, v := range entry.Values {
				if v == instanceID {
					return true
				}
			}
		}
	}
	return false
}

// targetContainsInstanceViaGroup checks if a window target references a resource group
// that the instance belongs to.
func targetContainsInstanceViaGroup(target types.WindowTarget, instanceGroups map[string]bool) bool {
	for _, entry := range target.Targets {
		if entry.Key == "resource-groups:Name" || entry.Key == "ResourceGroup" {
			for _, groupName := range entry.Values {
				if instanceGroups[groupName] {
					return true
				}
			}
		}
	}
	return false
}

// targetGroupNames returns the resource group names referenced by a target.
func targetGroupNames(target types.WindowTarget) []string {
	var names []string
	for _, entry := range target.Targets {
		if entry.Key == "resource-groups:Name" || entry.Key == "ResourceGroup" {
			names = append(names, entry.Values...)
		}
	}
	return names
}

func nameOrID(name, id string) string {
	if name != "" {
		return name
	}
	return id
}
